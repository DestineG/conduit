package kernel

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/workspace"
)

func TestCreateWorkspaceAndInitialTurn(t *testing.T) {
	caps := model.Capabilities{SendMessage: true, CreateSession: true}
	for _, ws := range []model.Workspace{
		{WorkspaceID: "agy-project:p", CanonicalPath: "agy-project:p", DisplayName: "Virtual", Kind: model.WorkspaceKindVirtual},
		{WorkspaceID: "ws_hash", CanonicalPath: "agy-project:p", DisplayName: "Discovered", Kind: model.WorkspaceKindVirtual},
		{WorkspaceID: "physical", CanonicalPath: t.TempDir(), DisplayName: "Physical", Kind: model.WorkspaceKindDir},
	} {
		t.Run(ws.DisplayName, func(t *testing.T) {
			k, rt, _, st := newInvariantKernel(t, caps)
			if err := st.UpsertWorkspace(&ws); err != nil {
				t.Fatal(err)
			}
			want := ws.CanonicalPath
			driverID := ws.WorkspaceID
			if ws.Kind == model.WorkspaceKindVirtual {
				want = ""
				driverID = ws.CanonicalPath
			}
			catalogCalls := 0
			rt.catalogRoot = func(root string) {
				catalogCalls++
				if root != want {
					t.Errorf("catalog root %q", root)
				}
			}
			if _, err := k.GetControlCatalog(t.Context(), "inv", "", "inv/acc1", ws.WorkspaceID, "stale"); err != nil {
				t.Fatal(err)
			}
			rt.catalog.Settings = []model.SettingDescriptor{{Key: "key", Scope: model.ControlScopeNextTurn, Options: []model.SettingOption{{Value: "yes"}}}}
			rt.onCreate = func(req driver.CreateSessionReq) driver.CreateSessionResult {
				if req.WorkspaceRoot != want || req.WorkspaceID != driverID || req.InitialPrompt != "actual" {
					t.Error(req)
				}
				return driver.CreateSessionResult{NativeID: "new", Capabilities: caps, InitialPromptDispatched: true}
			}
			out, err := k.SubmitInput(t.Context(), SubmitInputParams{Text: "actual", NewSession: &NewSessionParams{AgentID: "inv", WorkspaceID: ws.WorkspaceID, WorkspaceRoot: "stale", InitialConfig: model.SessionConfig{Settings: []model.SettingValue{{Key: "key", Value: "yes"}}}}})
			if err != nil || catalogCalls != 2 {
				t.Fatal(out, err, catalogCalls)
			}
			actor, _ := k.getActor(out.SessionID)
			actor.mu.Lock()
			defer actor.mu.Unlock()
			s := actor.state
			if s.Record.WorkspaceID != ws.WorkspaceID || s.WorkspaceName != ws.DisplayName || s.Record.WorkspaceRoot != want || len(s.Items) != 1 || s.Items[0].Text != "actual" || s.Foreground.Kind != FGActive || !s.Foreground.Dispatched || s.Phase != model.SessionPhaseRunning || rt.sendCalls.Load() != 0 || len(s.Queue.Items) != 0 {
				t.Fatal(s.Record, s.Foreground, s.Items, s.Phase)
			}
		})
	}
}

func TestCreateValidationBeforeMutation(t *testing.T) {
	caps := model.Capabilities{SendMessage: true, CreateSession: true}
	k, rt, _, st := newInvariantKernel(t, caps)
	rt.onCreate = func(driver.CreateSessionReq) driver.CreateSessionResult {
		t.Fatal("unexpected native creation")
		return driver.CreateSessionResult{}
	}
	rt.catalog.Models = []model.ModelDescriptor{{ModelID: "valid"}}
	if err := st.UpsertWorkspace(&model.Workspace{WorkspaceID: "hidden", Hidden: true}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"hidden", "missing"} {
		if _, err := k.GetControlCatalog(t.Context(), "inv", "", "", id, "stale"); err == nil {
			t.Fatal(id)
		}
	}
	reject := func(ns NewSessionParams, text string) {
		t.Helper()
		_, err := k.SubmitInput(t.Context(), SubmitInputParams{Text: text, NewSession: &ns})
		if de, ok := err.(*model.DomainError); !ok || !de.PreEffect {
			t.Fatal(ns, err)
		}
	}
	reject(NewSessionParams{AgentID: "inv"}, "  ")
	reject(NewSessionParams{AgentID: "other", AccountID: "inv/acc1"}, "text")
	reject(NewSessionParams{AgentID: "inv", WorkspaceID: "hidden"}, "text")
	reject(NewSessionParams{AgentID: "inv", WorkspaceID: "missing"}, "text")
	reject(NewSessionParams{AgentID: "inv", InitialConfig: model.SessionConfig{Model: &model.ModelSelection{ModelID: "bad"}}}, "text")
	reject(NewSessionParams{AgentID: "inv", InitialConfig: model.SessionConfig{Settings: []model.SettingValue{{Key: "bad"}}}}, "text")
	drv, _ := k.accounts.Pool().Driver("inv")
	for _, c := range []model.Capabilities{{CreateSession: true}, {SendMessage: true}} {
		drv.(*invFakeDriver).caps = c
		reject(NewSessionParams{AgentID: "inv"}, "text")
	}
	drv.(*invFakeDriver).caps = caps
	acc, _ := st.GetAccount("inv/acc1")
	for _, state := range []model.AccountState{model.AccountStateExpired, model.AccountStateDisabled, model.AccountStateLoggedOut} {
		acc.State = state
		if err := st.UpsertAccount(acc); err != nil {
			t.Fatal(err)
		}
		reject(NewSessionParams{AgentID: "inv", AccountID: acc.AccountID}, "text")
	}
}

func TestCreateCommandDedup(t *testing.T) {
	caps := model.Capabilities{SendMessage: true, CreateSession: true}
	k, rt, _, _ := newInvariantKernel(t, caps)
	var calls atomic.Int32
	started, release := make(chan struct{}), make(chan struct{})
	rt.onCreate = func(req driver.CreateSessionReq) driver.CreateSessionResult {
		n := calls.Add(1)
		if n == 1 {
			close(started)
			<-release
		}
		return driver.CreateSessionResult{NativeID: fmt.Sprint(n), Capabilities: caps, InitialPromptDispatched: true}
	}
	p := SubmitInputParams{NewSession: &NewSessionParams{AgentID: "inv"}, DeviceID: "a", CmdID: "key", Text: "actual"}
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out, err := k.SubmitInput(t.Context(), p)
			if err != nil || out.SessionID != "inv:1" {
				t.Error(out, err)
			}
		}()
	}
	<-started
	changed := p
	changed.Text = "other"
	if _, err := k.SubmitInput(t.Context(), changed); err == nil {
		t.Error("accepted conflicting in-flight payload")
	}
	close(release)
	wg.Wait()
	p.CmdID, p.IdempotencyKey = "", "key"
	if out, err := k.SubmitInput(t.Context(), p); err != nil || out.SessionID != "inv:1" || calls.Load() != 1 {
		t.Fatal(out, err, calls.Load())
	}
	if _, err := k.SubmitInput(t.Context(), changed); err == nil {
		t.Fatal("accepted conflicting retry")
	}
	p.DeviceID = "b"
	if out, err := k.SubmitInput(t.Context(), p); err != nil || out.SessionID != "inv:2" || calls.Load() != 2 {
		t.Fatal(out, err, calls.Load())
	}
}

func TestCreateSurvivesDisconnect(t *testing.T) {
	caps := model.Capabilities{SendMessage: true, CreateSession: true}
	k, rt, _, _ := newInvariantKernel(t, caps)
	p := SubmitInputParams{CmdID: "disconnect", Text: "actual", NewSession: &NewSessionParams{AgentID: "inv"}}
	started, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	rt.createRPC = func(ctx context.Context, _ driver.CreateSessionReq) (driver.CreateSessionResult, error) {
		if calls.Add(1) == 1 {
			close(started)
		}
		select {
		case <-ctx.Done():
			return driver.CreateSessionResult{}, ctx.Err()
		case <-release:
		}
		return driver.CreateSessionResult{NativeID: "one", Capabilities: caps, InitialPromptDispatched: true}, ctx.Err()
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	first := make(chan error, 1)
	go func() { _, err := k.SubmitInput(ctx, p); first <- err }()
	<-started
	cancel()
	select {
	case err := <-first:
		if err != context.Canceled {
			t.Error(err)
		}
	case <-time.After(2 * time.Second):
		t.Error("caller still blocked")
	}
	second := make(chan *SubmitInputResult, 1)
	go func() {
		out, err := k.SubmitInput(t.Context(), p)
		if err != nil {
			t.Error(err)
		}
		second <- out
	}()
	close(release)
	if out := <-second; out == nil || out.SessionID != "inv:one" || calls.Load() != 1 {
		t.Fatal(out, calls.Load())
	}
}

func TestCreateRecovery(t *testing.T) {
	for _, tc := range []struct{ status, turnID string }{
		{"pending", ""}, {"created", ""}, {"created", "unrelated"},
	} {
		t.Run(tc.status+tc.turnID, func(t *testing.T) {
			caps := model.Capabilities{SendMessage: true, CreateSession: true}
			k, rt, _, st := newInvariantKernel(t, caps)
			rt.onCreate = func(driver.CreateSessionReq) driver.CreateSessionResult {
				t.Error("duplicate creation")
				return driver.CreateSessionResult{}
			}
			p := SubmitInputParams{Text: "actual", NewSession: &NewSessionParams{AgentID: "inv"}}
			raw, _ := json.Marshal(p)
			p.CmdID = "retry"
			receipt := createReceipt{Status: tc.status, Payload: sha256.Sum256(raw)}
			if tc.status == "created" {
				receipt.SessionID = "inv:existing"
				rec := model.SessionRecord{SessionID: receipt.SessionID, AgentID: "inv", NativeID: "existing", AccountID: "inv/acc1"}
				if err := st.UpsertSession(&rec); err != nil {
					t.Fatal(err)
				}
				a := k.hydrateSession(rec, nil)
				if tc.turnID != "" {
					a.state.Foreground = ForegroundSlot{Kind: FGActive, TurnID: tc.turnID}
				}
			}
			data, _ := json.Marshal(receipt)
			if err := st.SaveIdempotency(createKey("", p.CmdID), receipt.SessionID, "create", data, k.clk.NowMs()); err != nil {
				t.Fatal(err)
			}
			out, err := k.SubmitInput(t.Context(), p)
			if rt.sendCalls.Load() != 0 {
				t.Fatal("duplicate send")
			}
			if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeConflict || out != nil || !strings.Contains(err.Error(), receipt.SessionID) {
				t.Fatal(out, err)
			}
		})
	}
}

func TestManagedRootBootstrapAndRebind(t *testing.T) {
	for _, name := range []string{"linked", "unscoped"} {
		t.Run(name, func(t *testing.T) {
			caps := model.Capabilities{SendMessage: true, CreateSession: true, AccountSwitchMode: model.AccountSwitchModeRebind}
			k, rt, _, st := newInvariantKernel(t, caps)
			home := t.TempDir()
			k.resolver = workspace.NewResolverWithPaths(home, nil)
			root := filepath.Join(home, ".codex", "worktrees", "abc", "new-chat")
			if err := os.MkdirAll(root, 0700); err != nil {
				t.Fatal(err)
			}
			wantID := ""
			if name == "linked" {
				repo := filepath.Join(home, "repo")
				gitDir := filepath.Join(repo, ".git", "worktrees", "abc")
				if err := os.MkdirAll(gitDir, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(root, ".git"), []byte("gitdir: "+gitDir+"\n"), 0600); err != nil {
					t.Fatal(err)
				}
				wantID = k.resolver.Resolve(repo).WorkspaceID
			}
			rec := model.SessionRecord{SessionID: "inv:existing", AgentID: "inv", NativeID: "existing", AccountID: "inv/acc1",
				Origin: model.SessionOriginManaged, Kind: model.SessionKindUser, WorkspaceRoot: root, WorkspaceID: "stale", Capabilities: caps}
			if err := st.UpsertSession(&rec); err != nil {
				t.Fatal(err)
			}
			var rebound string
			rt.onCreate = func(req driver.CreateSessionReq) driver.CreateSessionResult {
				rebound = req.WorkspaceRoot
				return driver.CreateSessionResult{NativeID: "rebound", Capabilities: caps}
			}
			if err := k.Bootstrap(t.Context()); err != nil {
				t.Fatal(err)
			}
			got, err := st.GetSession(rec.SessionID)
			if err != nil || got.WorkspaceRoot != root || got.WorkspaceID != wantID {
				t.Fatal(got, err, wantID)
			}
			discovered := filepath.Join(home, "other-repo")
			if err := os.MkdirAll(filepath.Join(discovered, ".git"), 0700); err != nil {
				t.Fatal(err)
			}
			k.handleSessionDiscovered(model.FactSessionDiscovered{
				FactMeta: model.FactMeta{SID: rec.SessionID}, WorkspaceRoot: discovered, TitleAuthoritative: true,
			}, k.clk.NowMs())
			got, err = st.GetSession(rec.SessionID)
			if err != nil || got.WorkspaceRoot != root || got.WorkspaceID != k.resolver.Resolve(discovered).WorkspaceID {
				t.Fatalf("after discovery: %+v, %v", got, err)
			}
			if _, err := k.SwitchSessionAccount(t.Context(), rec.SessionID, "inv/acc2", model.SwitchAccountModeAfterCurrent, false, false); err != nil {
				t.Fatal(err)
			}
			if rebound != root {
				t.Fatalf("rebind root %q, want %q", rebound, root)
			}
		})
	}
}

func TestCreateFailureClaims(t *testing.T) {
	caps := model.Capabilities{SendMessage: true, CreateSession: true}
	k, rt, _, _ := newInvariantKernel(t, caps)
	p := SubmitInputParams{CmdID: "retry", Text: "actual", NewSession: &NewSessionParams{AgentID: "inv"}}
	calls := 0
	rt.createRPC = func(context.Context, driver.CreateSessionReq) (driver.CreateSessionResult, error) {
		calls++
		if calls == 1 {
			return driver.CreateSessionResult{}, model.NewError(model.ErrorCodeInvalidArgument, "path")
		}
		return driver.CreateSessionResult{}, context.DeadlineExceeded
	}
	for i := 0; i < 3; i++ {
		if _, err := k.SubmitInput(t.Context(), p); err == nil {
			t.Fatal("expected failure")
		}
	}
	if calls != 2 {
		t.Fatal(calls)
	}
}

func TestCreateDoesNotPropagateDriverEffectProof(t *testing.T) {
	k, rt, _, _ := newInvariantKernel(t, model.Capabilities{SendMessage: true, CreateSession: true})
	shared := &model.DomainError{Code: model.ErrorCodeAgentUnavailable, PreEffect: true}
	rt.createRPC = func(context.Context, driver.CreateSessionReq) (driver.CreateSessionResult, error) {
		return driver.CreateSessionResult{}, shared
	}
	_, err := k.SubmitInput(t.Context(), SubmitInputParams{CmdID: "claimed", Text: "hello", NewSession: &NewSessionParams{AgentID: "inv"}})
	if de, ok := err.(*model.DomainError); !ok || de.Code != shared.Code || de.PreEffect || !shared.PreEffect {
		t.Fatal(err, shared.PreEffect)
	}
}

func TestCreateQuotaExhausted(t *testing.T) {
	caps := model.Capabilities{SendMessage: true, CreateSession: true}
	k, rt, _, st := newInvariantKernel(t, caps)
	acc, _ := st.GetAccount("inv/acc1")
	acc.State = model.AccountStateQuotaExhausted
	if err := st.UpsertAccount(acc); err != nil {
		t.Fatal(err)
	}
	rt.onCreate = func(driver.CreateSessionReq) driver.CreateSessionResult {
		t.Fatal("unexpected create")
		return driver.CreateSessionResult{}
	}
	_, err := k.SubmitInput(t.Context(), SubmitInputParams{Text: "actual", NewSession: &NewSessionParams{AgentID: "inv", AccountID: acc.AccountID}})
	if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeQuotaExhausted {
		t.Fatal(err)
	}
}

func TestCreateExactRootResolvedModelAndDeadline(t *testing.T) {
	caps := model.Capabilities{SendMessage: true, CreateSession: true, TurnLifecycleEvents: true}
	k, rt, clk, st := newInvariantKernel(t, caps)
	k.resolver = workspace.NewResolverWithPaths("", nil)
	repo := t.TempDir()
	sub := filepath.Join(repo, "sub")
	file := filepath.Join(repo, "file")
	for _, dir := range []string{filepath.Join(repo, ".git"), sub} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(repo, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	ns := &NewSessionParams{AgentID: "inv", InitialConfig: model.SessionConfig{Model: &model.ModelSelection{ModelID: "A", ReasoningEffort: "high"}}}
	p := SubmitInputParams{Text: "actual", NewSession: ns}
	rt.onCreate = func(req driver.CreateSessionReq) driver.CreateSessionResult {
		if req.WorkspaceRoot != sub || req.InitialConfig.Model.ModelID != "A" {
			t.Fatal(req)
		}
		clk.Advance(30 * time.Second)
		return driver.CreateSessionResult{NativeID: "new", Capabilities: caps, Model: &model.ModelSelection{ModelID: "B"}}
	}
	rt.catalogRoot = func(root string) {
		if root != sub {
			t.Fatal(root)
		}
	}
	for _, path := range []string{file, filepath.Join(repo, "missing")} {
		ns.WorkspaceRoot = path
		_, err := k.SubmitInput(t.Context(), p)
		if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeInvalidArgument {
			t.Fatal(path, err)
		}
	}
	ns.WorkspaceRoot = " " + sub + string(filepath.Separator) + " "
	sent := make(chan driver.SendTurnReq, 1)
	rt.onSend = func(req driver.SendTurnReq) { sent <- req }
	out, err := k.SubmitInput(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := st.GetSession(out.SessionID)
	group := k.resolver.Resolve(repo)
	if err != nil || group == nil || group.Kind != model.WorkspaceKindGit || rec.WorkspaceRoot != sub || rec.WorkspaceID != group.WorkspaceID {
		t.Fatal(rec, err)
	}
	actor, _ := k.getActor(out.SessionID)
	actor.mu.Lock()
	deadline := actor.state.Foreground.DeadlineMs
	actor.mu.Unlock()
	if want := StartingDeadlineFor(caps, clk.NowMs()); deadline != want {
		t.Fatalf("deadline %d want %d", deadline, want)
	}
	select {
	case req := <-sent:
		for _, m := range []*model.ModelSelection{req.Config.Model, rec.ActiveConfig.Model} {
			if m == nil || m.ModelID != "B" || m.ReasoningEffort != "high" {
				t.Fatal(m)
			}
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no first turn")
	}
}

func TestCreatePanicLeavesDurableClaim(t *testing.T) {
	caps := model.Capabilities{SendMessage: true, CreateSession: true}
	k, rt, _, st := newInvariantKernel(t, caps)
	p := SubmitInputParams{CmdID: "panic", Text: "actual", NewSession: &NewSessionParams{AgentID: "inv"}}
	key := createKey("", p.CmdID)
	calls := 0
	rt.onCreate = func(driver.CreateSessionReq) driver.CreateSessionResult {
		calls++
		data, found, err := st.GetIdempotency(key)
		var receipt createReceipt
		if err != nil || !found || json.Unmarshal(data, &receipt) != nil || receipt.Status != "pending" {
			t.Error("missing claim before native create", err)
		}
		panic("lost reply")
	}
	if _, err := k.SubmitInput(t.Context(), p); err == nil {
		t.Fatal("expected error")
	}
	if _, ok := k.creates.Load(key); ok {
		t.Fatal("in-flight entry leaked")
	}
	_, err := k.SubmitInput(t.Context(), p)
	if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeConflict || calls != 1 {
		t.Fatal(err, calls)
	}
}

func TestCreateDefersUnverifiedModel(t *testing.T) {
	caps := model.Capabilities{SendMessage: true, CreateSession: true}
	k, rt, _, _ := newInvariantKernel(t, caps)
	rt.catalog.Models = []model.ModelDescriptor{{ModelID: "old", Available: true}}
	rt.catalog.ModelScope = model.ControlScopeNextTurn
	rt.catalog.ModelReadOnlyReason = "cached"
	rt.onCreate = func(req driver.CreateSessionReq) driver.CreateSessionResult {
		if req.InitialConfig.Model == nil || req.InitialConfig.Model.ModelID != "brand-new" {
			t.Fatal(req)
		}
		return driver.CreateSessionResult{NativeID: "new", Capabilities: caps, InitialPromptDispatched: true}
	}
	_, err := k.SubmitInput(t.Context(), SubmitInputParams{Text: "hello", NewSession: &NewSessionParams{AgentID: "inv", InitialConfig: model.SessionConfig{Model: &model.ModelSelection{ModelID: "brand-new"}}}})
	if err != nil {
		t.Fatal(err)
	}
}
