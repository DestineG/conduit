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

func (r *Runtime) ReconcileMissingSessions(ctx context.Context, nativeIDs []string) (map[string]driver.ReconcileResult, error) {
	gen := r.currentAuthGen()
	rpc, err := r.snapshotRPC()
	if err != nil {
		return nil, err
	}
	only, ok := r.resolveAccountScope(ctx, rpc)
	if !ok || r.currentAuthGen() != gen {
		return nil, nil
	}
	var ids []string
	seen := map[string]bool{}
	for _, id := range nativeIDs {
		if id != "" && !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	results := make(map[string]driver.ReconcileResult)
	// Only a complete lookup may advance an ID to the next, less certain check.
	lookup := func(scoped, archived bool, action driver.ReconcileAction) error {
		for chunk := range slices.Chunk(ids, 100) {
			if r.currentAuthGen() != gen {
				return nil
			}
			var page threadPage
			callCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
			err := rpc.Call(callCtx, "thread/list", map[string]any{
				"archived": archived, "currentAccountOnly": scoped, "useStateDbOnly": true,
				"modelProviders": []string{}, "includedThreadIds": chunk, "limit": len(chunk),
			}, &page)
			cancel()
			if err != nil {
				return err
			}
			if page.Data == nil || page.NextCursor != "" {
				return errors.New("incomplete codex reconciliation page")
			}
			for _, th := range page.Data {
				if slices.Contains(chunk, th.ID) {
					results[th.ID] = driver.ReconcileResult{Action: action, Archived: action == driver.ReconcileArchive}
				}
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
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// Stage evidence until the generation is checked under the same lock as the streaks.
	var missing []string
	for _, id := range ids[:min(len(ids), 50)] {
		if r.currentAuthGen() != gen {
			return nil, nil
		}
		var resp struct{ Thread codexWireThread }
		callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		err := rpc.Call(callCtx, "thread/read", map[string]any{"threadId": id, "includeTurns": false}, &resp)
		cancel()
		if err != nil {
			if isCodexThreadNotFoundErr(err) {
				missing = append(missing, id)
			}
			continue
		}
		kind, _ := classifyCodexSource(resp.Thread.Source, resp.Thread.ParentThreadID)
		res := driver.ReconcileResult{Action: driver.ReconcileKeep}
		if kind == model.SessionKindSubagent || kind == model.SessionKindBackground {
			res = driver.ReconcileResult{Action: driver.ReconcileReclassify, NewKind: kind}
		}
		results[id] = res
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if gen != r.authGen {
		return nil, nil
	}
	if r.notFoundStreaks == nil {
		r.notFoundStreaks = make(map[string]int)
	}
	for id := range results {
		delete(r.notFoundStreaks, id)
	}
	for _, id := range missing {
		r.notFoundStreaks[id]++
		if r.notFoundStreaks[id] >= 2 {
			results[id] = driver.ReconcileResult{Action: driver.ReconcileDelete}
			delete(r.notFoundStreaks, id)
		}
	}
	for _, id := range ids[:min(len(ids), 50)] {
		if _, ok := results[id]; !ok {
			results[id] = driver.ReconcileResult{Action: driver.ReconcileKeep}
		}
	}
	return results, nil
}

func isCodexThreadNotFoundErr(err error) bool {
	if err == nil {
		return false
	}
	var rpcErr *RPCError
	if errors.As(err, &rpcErr) && rpcErr.Code == -32601 {
		return false
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "method not found") {
		return false
	}
	return strings.Contains(msg, "not found") || strings.Contains(msg, "no rollout found") || strings.Contains(msg, "does not exist")
}
