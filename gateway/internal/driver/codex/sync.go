package codex

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

type accountResponse struct {
	Account            *struct{ Type, Email, PlanType, WorkspaceName string }
	RequiresOpenaiAuth bool
}

func (r *Runtime) resolveAccountScope(ctx context.Context, rpc rpcSnapshot) (only, confirmed bool) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	var resp accountResponse
	if rpc.Call(ctx, "account/read", map[string]any{}, &resp) != nil {
		return false, false
	}
	a := resp.Account
	f := model.FactAccountStatusChanged{FactMeta: model.FactMeta{TsMs: time.Now().UnixMilli()}, AgentID: AgentID, AccountID: r.env.AccountID, State: model.AccountStateReady}
	switch {
	case a != nil && strings.EqualFold(a.Type, "chatgpt"):
		only = true
		f.Plan = a.PlanType
		f.IdentityHint = firstNonEmpty(a.Email, a.WorkspaceName)
	case a != nil && strings.EqualFold(a.Type, "apiKey"):
		f.Plan = "api_key"
		f.IdentityHint = r.env.BaseURL
	default:
		if resp.RequiresOpenaiAuth {
			f.State = model.AccountStateLoggedOut
			f.Reason = "需要登录 Codex 账号"
			r.emitFact(f)
		}
		return false, false
	}
	r.emitFact(f)
	return only, true
}

func (r *Runtime) currentAuthGen() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.authGen
}

func (r *Runtime) accountChanged() {
	r.mu.Lock()
	r.authGen++
	r.evidenceEpoch++
	clear(r.notFoundStreaks)
	r.mu.Unlock()
	r.triggerSync(true)
}

func (r *Runtime) triggerSync(force bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.syncIncludeArchived = r.syncIncludeArchived || force
	select {
	case r.syncTriggerCh <- struct{}{}:
	default:
	}
}

func (r *Runtime) syncLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Minute + rand.N(3*time.Second))
	defer ticker.Stop()
	first := true
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.stopCh:
			return
		case <-ticker.C:
		case <-r.syncTriggerCh:
			if !first {
				select {
				case <-ctx.Done():
					return
				case <-r.stopCh:
					return
				case <-time.After(200 * time.Millisecond):
				}
				select {
				case <-r.syncTriggerCh:
				default:
				}
			}
		}
		first = false
		r.syncOnce(ctx)
	}
}

// Background work never acquires a new process after idle release.
func (r *Runtime) syncOnce(ctx context.Context) {
	r.syncMu.Lock()
	defer r.syncMu.Unlock()
	started := time.Now().UnixMilli()
	gen := r.currentAuthGen()
	rpc, err := r.snapshotRPC()
	if err != nil {
		return
	}
	only, ok := r.resolveAccountScope(ctx, rpc)
	if !ok {
		return
	}
	scan := &r.activeScan
	if scan.auth != gen || scan.rpc != rpc.gen || scan.only != only || scan.cursor == "" {
		*scan = activeScan{auth: gen, rpc: rpc.gen, only: only, started: started}
	}
	round, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	facts, complete, err := r.listActiveRound(round, rpc, gen, only, scan, 16)
	if err != nil {
		return
	}
	for _, f := range facts {
		if ctx.Err() != nil || r.currentAuthGen() != gen {
			scan.cursor = "" // no complete ID set if delivery was interrupted
			return
		}
		r.emitFact(f)
		if f.Kind == model.SessionKindUser && (complete || scan.cursor != "") {
			scan.ids = append(scan.ids, f.NativeID)
		}
	}
	r.mu.Lock()
	if ctx.Err() != nil || r.authGen != gen {
		r.mu.Unlock()
		return
	}
	// Keep forced archive coverage until the kernel confirms persistence.
	include := r.syncIncludeArchived || !r.hasReconciled || r.reconciledAuthGen != gen
	if len(facts) > 0 {
		r.evidenceEpoch++
	}
	for _, f := range facts {
		delete(r.notFoundStreaks, f.NativeID)
	}
	r.mu.Unlock()
	if !complete {
		return
	}
	r.emitFact(model.FactTopLevelSnapshot{
		FactMeta: model.FactMeta{TsMs: scan.started}, AuthGen: gen, RuntimeGen: rpc.gen,
		AgentID: AgentID, AccountID: r.env.AccountID,
		TopLevelNativeIDs: scan.ids, IncludeArchived: include,
	})
}

type codexWireThread struct {
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	Preview        string          `json:"preview"`
	Cwd            string          `json:"cwd"`
	ForkedFromID   string          `json:"forkedFromId"`
	ParentThreadID string          `json:"parentThreadId"`
	Source         json.RawMessage `json:"source"`
	CreatedAt      int64           `json:"createdAt"`
	UpdatedAt      int64           `json:"updatedAt"`
	RecencyAt      int64           `json:"recencyAt"`
	Ephemeral      bool            `json:"ephemeral"`
	Archived       bool            `json:"archived"`
}

type threadPage struct {
	Data       []codexWireThread
	NextCursor string
}

type activeScan struct {
	auth, rpc uint64
	only      bool
	started   int64
	cursor    string
	seen      map[string]bool
	ids       []string
}

func (r *Runtime) listActive(ctx context.Context, rpc rpcSnapshot, gen uint64, only bool) ([]model.FactSessionDiscovered, bool, error) {
	return r.listActiveRound(ctx, rpc, gen, only, &activeScan{}, 1000)
}

func (r *Runtime) listActiveRound(ctx context.Context, rpc rpcSnapshot, gen uint64, only bool, scan *activeScan, limit int) ([]model.FactSessionDiscovered, bool, error) {
	params := map[string]any{
		"archived": false, "currentAccountOnly": only,
		"modelProviders": []string{}, "sortKey": "updated_at", "limit": 100,
	}
	if scan.seen == nil {
		scan.seen = map[string]bool{}
	}
	if scan.cursor != "" {
		params["cursor"] = scan.cursor
	}
	var facts []model.FactSessionDiscovered
	now := time.Now().UnixMilli()
	for page := 0; page < limit; page++ {
		if r.currentAuthGen() != gen {
			return nil, false, errors.New("codex account changed")
		}
		var resp threadPage
		callCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		err := rpc.Call(callCtx, "thread/list", params, &resp)
		cancel()
		if r.currentAuthGen() != gen {
			return nil, false, errors.New("stale codex page")
		}
		if err != nil || resp.Data == nil {
			if scan.cursor != "" && (page == 0 || ctx.Err() == nil) {
				*scan = activeScan{}
			}
			if page > 0 {
				return facts, false, nil
			}
			if err == nil {
				err = errors.New("invalid codex thread page")
			}
			return nil, false, err
		}
		for _, th := range resp.Data {
			if th.ID != "" && !th.Ephemeral {
				facts = append(facts, r.threadToFact(th, now))
			}
		}
		scan.cursor = resp.NextCursor
		if resp.NextCursor == "" {
			return facts, true, nil
		}
		if scan.seen[resp.NextCursor] {
			*scan = activeScan{}
			return facts, false, nil
		}
		scan.seen[resp.NextCursor] = true
		params["cursor"] = resp.NextCursor
	}
	return facts, false, nil
}

func classifyCodexSource(raw json.RawMessage, parent string) (model.SessionKind, string) {
	if parent != "" {
		return model.SessionKindSubagent, parent
	}
	var source struct{ Subagent json.RawMessage }
	if json.Unmarshal(raw, &source) == nil && source.Subagent != nil {
		var sub struct {
			Spawn struct {
				Parent string `json:"parent_thread_id"`
			} `json:"thread_spawn"`
		}
		_ = json.Unmarshal(source.Subagent, &sub)
		return model.SessionKindSubagent, sub.Spawn.Parent
	}
	var name string
	if json.Unmarshal(raw, &name) == nil && name == "exec" {
		return model.SessionKindBackground, ""
	}
	return model.SessionKindUser, ""
}

func cleanSingleLine(text string, limit int) string {
	line := []rune(strings.Join(strings.Fields(text), " "))
	if len(line) > limit {
		line = line[:limit]
	}
	return string(line)
}

func (r *Runtime) threadToFact(th codexWireThread, now int64) model.FactSessionDiscovered {
	kind, parent := classifyCodexSource(th.Source, th.ParentThreadID)
	created := normalizeEpochMs(th.CreatedAt, now)
	updated := th.RecencyAt
	if updated == 0 {
		updated = th.UpdatedAt
	}
	caps := r.driver.Capabilities()
	return model.FactSessionDiscovered{
		FactMeta: r.sessionMeta(th.ID, now), HasRemoteAnnotations: true, AllowRevive: true,
		AgentID: AgentID, AccountID: r.env.AccountID, NativeID: th.ID,
		Title:              firstNonEmpty(strings.TrimSpace(th.Name), cleanSingleLine(th.Preview, 80), th.ID),
		TitleAuthoritative: true, WorkspaceRoot: th.Cwd, Origin: model.SessionOriginAttached,
		Kind: kind, ParentNativeID: parent, ForkedFromID: th.ForkedFromID,
		Capabilities: &caps, CreatedAtMs: created, UpdatedAtMs: normalizeEpochMs(updated, created),
		HasOlderHistory: true,
	}
}

var _ driver.SessionAnnotator = (*Runtime)(nil)

func (r *Runtime) UpdateSessionAnnotations(ctx context.Context, nativeID string, title *string, pinned, starred, archived *bool) error {
	if archived == nil && (title == nil || strings.TrimSpace(*title) == "") {
		return nil
	}
	rpc, err := r.acquireRPC(ctx)
	if err != nil {
		return err
	}
	if title != nil && strings.TrimSpace(*title) != "" {
		if err := rpc.Call(ctx, "thread/name/set", map[string]any{"threadId": nativeID, "name": strings.TrimSpace(*title)}, nil); err != nil {
			return err
		}
	}
	if archived != nil {
		method := "thread/archive"
		if !*archived {
			method = "thread/unarchive"
		}
		return rpc.Call(ctx, method, map[string]any{"threadId": nativeID}, nil)
	}
	return nil
}
