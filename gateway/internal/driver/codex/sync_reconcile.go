package codex

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

var _ driver.TopLevelReconciler = (*Runtime)(nil)

func (r *Runtime) ReconcileMissingSessions(ctx context.Context, req driver.ReconcileRequest) (driver.ReconcileResponse, error) {
	if !r.reconcileMu.TryLock() {
		return driver.ReconcileResponse{}, errors.New("reconciliation already running")
	}
	defer r.reconcileMu.Unlock()
	r.mu.Lock()
	gen, epoch := r.authGen, r.evidenceEpoch
	r.mu.Unlock()
	rpc, err := r.snapshotRPC()
	if err != nil {
		return driver.ReconcileResponse{}, err
	}
	if req.ExpectedAuthGen != 0 && req.ExpectedAuthGen != gen || req.ExpectedRuntimeGen != 0 && req.ExpectedRuntimeGen != rpc.gen {
		return driver.ReconcileResponse{}, nil
	}
	finished := false
	defer func() {
		if !finished {
			r.mu.Lock()
			defer r.mu.Unlock()
			if gen == r.authGen {
				clear(r.notFoundStreaks)
			}
		}
	}()
	only, ok := r.resolveAccountScope(ctx, rpc)
	if !ok || r.currentAuthGen() != gen {
		return driver.ReconcileResponse{}, nil
	}
	var ids []string
	seen := map[string]bool{}
	for _, id := range req.NativeIDs {
		if id != "" && !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	results := make(map[string]driver.ReconcileResult)
	// Only a complete lookup may advance an ID to the next, less certain check.
	lookup := func(scoped, archived bool, action driver.ReconcileAction) error {
		valid := slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return !isCodexUUID(id) })
		for chunk := range slices.Chunk(valid, 100) {
			seenCursors := map[string]bool{}
			cursor := ""
			for {
				if len(seenCursors) >= 20 {
					return errors.New("codex lookup page limit")
				}
				if r.currentAuthGen() != gen {
					return nil
				}
				var page threadPage
				callCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
				params := map[string]any{
					"archived": archived, "currentAccountOnly": scoped, "useStateDbOnly": true,
					"modelProviders": []string{}, "includedThreadIds": chunk, "limit": len(chunk),
				}
				if cursor != "" {
					params["cursor"] = cursor
				}
				err := rpc.Call(callCtx, "thread/list", params, &page)
				cancel()
				if err != nil {
					return err
				}
				if page.Data == nil || seenCursors[page.NextCursor] {
					return errors.New("incomplete codex reconciliation page")
				}
				for _, th := range page.Data {
					if slices.Contains(chunk, th.ID) {
						results[th.ID] = driver.ReconcileResult{Action: action, Archived: action == driver.ReconcileArchive}
					}
				}
				if page.NextCursor == "" {
					break
				}
				cursor = page.NextCursor
				seenCursors[cursor] = true
			}
		}
		ids = slices.DeleteFunc(ids, func(id string) bool { _, found := results[id]; return found })
		return nil
	}
	err = lookup(only, true, driver.ReconcileArchive)
	if only && err == nil {
		err = lookup(false, false, driver.ReconcileDetach)
		if err == nil {
			err = lookup(false, true, driver.ReconcileDetach)
		}
	}
	if r.currentAuthGen() != gen {
		return driver.ReconcileResponse{}, nil
	}
	if err != nil {
		return driver.ReconcileResponse{}, err
	}

	// Stage evidence until the generation is checked under the same lock as the streaks.
	complete := len(ids) <= 50
	var missing []string
	for _, id := range ids[:min(len(ids), 50)] {
		if r.currentAuthGen() != gen {
			return driver.ReconcileResponse{}, nil
		}
		var resp struct{ Thread codexWireThread }
		callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		err := rpc.Call(callCtx, "thread/read", map[string]any{"threadId": id, "includeTurns": false}, &resp)
		cancel()
		if err != nil {
			if isDefiniteThreadNotFound(err) {
				missing = append(missing, id)
				complete = false
			} else {
				complete = false
				results[id] = driver.ReconcileResult{Action: driver.ReconcileKeep}
			}
			continue
		}
		kind, parent := classifyCodexSource(resp.Thread.Source, resp.Thread.ParentThreadID)
		res := driver.ReconcileResult{Action: driver.ReconcileKeep}
		if kind == model.SessionKindSubagent || kind == model.SessionKindBackground {
			res = driver.ReconcileResult{Action: driver.ReconcileReclassify, NewKind: kind, ParentNativeID: parent}
		}
		results[id] = res
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if gen != r.authGen || rpc.gen != r.rpcGen || epoch != r.evidenceEpoch {
		return driver.ReconcileResponse{}, nil
	}
	resp := driver.ReconcileResponse{Results: results, Token: epoch}
	if complete && ctx.Err() == nil {
		resp.OnApplied = func() {
			r.mu.Lock()
			defer r.mu.Unlock()
			if r.freshLocked(req, epoch) {
				r.reconciledAuthGen = gen
				r.hasReconciled = true
				r.syncIncludeArchived = false
			}
		}
	}
	// Keep only evidence from this round. Skipped or capped IDs break a streak.
	previous := r.notFoundStreaks
	r.notFoundStreaks = make(map[string]int, len(missing))
	for _, id := range missing {
		if previous[id] > 0 {
			results[id] = driver.ReconcileResult{Action: driver.ReconcileDelete}
		} else {
			r.notFoundStreaks[id] = 1
		}
	}
	for _, id := range ids[:min(len(ids), 50)] {
		if _, ok := results[id]; !ok {
			results[id] = driver.ReconcileResult{Action: driver.ReconcileKeep}
		}
	}
	finished = true
	return resp, nil
}

func isDefiniteThreadNotFound(err error) bool {
	if err == nil {
		return false
	}
	var rpcErr *RPCError
	if errors.As(err, &rpcErr) && (rpcErr.Code == -32601 || rpcErr.Code == -32602) {
		return false
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "parent thread") || strings.Contains(msg, "method not found") {
		return false
	}

	if strings.Contains(msg, "-32602") || strings.Contains(msg, "invalid params") {
		return false
	}
	return strings.Contains(msg, "thread not found") || strings.Contains(msg, "no rollout found") || strings.Contains(msg, "conversation not found") || strings.Contains(msg, "thread does not exist")
}

func isCodexUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i := 0; i < len(s); i++ {
		switch i {
		case 8, 13, 18, 23:
			if s[i] != '-' {
				return false
			}
		default:
			if !strings.ContainsRune("0123456789abcdefABCDEF", rune(s[i])) {
				return false
			}
		}
	}
	return true
}

func (r *Runtime) IsReconcileFresh(req driver.ReconcileRequest, token uint64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.freshLocked(req, token)
}
func (r *Runtime) freshLocked(req driver.ReconcileRequest, token uint64) bool {
	return !r.stopped && (req.ExpectedAuthGen == 0 || r.authGen == req.ExpectedAuthGen) && (req.ExpectedRuntimeGen == 0 || (r.rpc != nil && r.rpcGen == req.ExpectedRuntimeGen)) && r.evidenceEpoch == token
}
