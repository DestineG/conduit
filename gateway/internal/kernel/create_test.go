package kernel

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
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
		if _, err := k.SubmitInput(t.Context(), SubmitInputParams{Text: text, NewSession: &ns}); err == nil {
			t.Fatal(ns)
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
