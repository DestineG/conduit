package kernel

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/account"
	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/clock"
	"github.com/conduit-dev/conduit/gateway/internal/platform/secrets"
	"github.com/conduit-dev/conduit/gateway/internal/projection"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/conduit-dev/conduit/gateway/internal/vfs"
	"github.com/conduit-dev/conduit/gateway/internal/workspace"
)

type stubDriver struct {
	mu           sync.Mutex
	portMode     bool
	steeredCount int
	sentTurns    int
}

func (d *stubDriver) ID() string { return "codex" }
func (d *stubDriver) Capabilities() model.Capabilities {
	return model.Capabilities{
		SendMessage:       true,
		CreateSession:     true,
		Steer:             true,
		MessageQueue:      true,
		AccountSwitchMode: model.AccountSwitchModePort,
		APIKeyProfile:     true,
	}
}
func (d *stubDriver) Info() model.AgentInfo {
	return model.AgentInfo{AgentID: "codex", DisplayName: "Codex", Available: true, DefaultCapabilities: d.Capabilities()}
}
func (d *stubDriver) OpenRuntime(ctx context.Context, env driver.AccountEnv) (driver.Runtime, error) {
	return &stubRuntime{drv: d, env: env}, nil
}
func (d *stubDriver) ColdDiscover(ctx context.Context, env driver.AccountEnv) ([]model.FactSessionDiscovered, error) {
	return nil, nil
}
func (d *stubDriver) PortHistory(ctx context.Context, req driver.PortHistoryReq) (driver.PortHistoryResult, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.portMode {
		return driver.PortHistoryResult{PortedNativeID: req.NativeID, Attempted: true, Result: "copied"}, nil
	}
	return driver.PortHistoryResult{Attempted: false, Result: "account_scoped_rebind"}, nil
}
func (d *stubDriver) RegisterHooks(mux driver.HTTPRegistrar, sink driver.FactSink) {}

type stubRuntime struct {
	drv  *stubDriver
	env  driver.AccountEnv
	sink driver.FactSink
}

func (r *stubRuntime) AccountID() string                                          { return r.env.AccountID }
func (r *stubRuntime) Start(ctx context.Context, sink driver.FactSink) error      { r.sink = sink; return nil }
func (r *stubRuntime) Stop() error                                                { return nil }
func (r *stubRuntime) Health(ctx context.Context) (model.AccountState, string, string, string) {
	return model.AccountStateReady, "", "pro", r.env.Label
}
func (r *stubRuntime) Discover(ctx context.Context) ([]model.FactSessionDiscovered, error) { return nil, nil }
func (r *stubRuntime) CreateSession(ctx context.Context, req driver.CreateSessionReq) (driver.CreateSessionResult, error) {
	return driver.CreateSessionResult{
		NativeID:     "thr_" + r.env.AccountID,
		Title:        req.Title,
		Capabilities: r.drv.Capabilities(),
	}, nil
}
func (r *stubRuntime) SendTurn(ctx context.Context, req driver.SendTurnReq) (string, error) {
	r.drv.mu.Lock()
	r.drv.sentTurns++
	r.drv.mu.Unlock()
	return "nt_" + req.TurnID, nil
}
func (r *stubRuntime) SteerTurn(ctx context.Context, req driver.SteerTurnReq) error {
	r.drv.mu.Lock()
	r.drv.steeredCount++
	r.drv.mu.Unlock()
	return nil
}
func (r *stubRuntime) CancelTurn(ctx context.Context, nativeID, nativeTurnID string) error { return nil }
func (r *stubRuntime) DecideApproval(ctx context.Context, approvalID string, decision model.ApprovalDecision) error {
	return nil
}
func (r *stubRuntime) FetchHistoryPage(ctx context.Context, req driver.HistoryPageReq) (driver.HistoryPageResult, error) {
	return driver.HistoryPageResult{}, nil
}
func (r *stubRuntime) GetControlCatalog(ctx context.Context, nativeID, workspaceRoot string) (*model.ControlCatalog, error) {
	return &model.ControlCatalog{AgentID: "codex"}, nil
}
func (r *stubRuntime) SetSessionConfig(ctx context.Context, nativeID string, cfg model.SessionConfig) error {
	return nil
}
func (r *stubRuntime) ExecuteSlashCommand(ctx context.Context, nativeID, cmdName, args string) (string, error) {
	return "ok", nil
}
func (r *stubRuntime) GetSubagentGraph(ctx context.Context, nativeID string, boardLimit int) (*model.SubagentGraph, error) {
	return nil, nil
}
func (r *stubRuntime) RefreshQuota(ctx context.Context) ([]model.QuotaWindow, error) { return nil, nil }
func (r *stubRuntime) DeleteSession(ctx context.Context, nativeID string) error      { return nil }
func (r *stubRuntime) ListAutomations(ctx context.Context) ([]model.AutomationJob, error) {
	return nil, nil
}
func (r *stubRuntime) TriggerAutomation(ctx context.Context, automationID string) (string, error) {
	return "", nil
}
func (r *stubRuntime) StartLogin(ctx context.Context, req driver.LoginStartReq) (driver.LoginSession, error) {
	return nil, nil
}

func TestKernelSubmitQueuePullAndAccountSwitch(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	clk := clock.NewFake(time.Unix(1700000000, 0))
	ledger := account.NewQuotaLedger(st)
	proj, err := projection.NewEngine(st, 10*time.Millisecond, nil)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	var k *Kernel
	pool := account.NewRuntimePool(3, time.Minute, func(f model.Fact) {
		if k != nil {
			k.IngestFact(f)
		}
	})
	drv := &stubDriver{portMode: false}
	pool.RegisterDriver(drv)

	box, _ := secrets.NewEphemeralBox()
	accSvc := account.NewService(st, pool, ledger, box, t.TempDir())
	vfsSvc := vfs.NewService(st, t.TempDir())
	k = New(st, clk, workspace.NewResolver(), accSvc, proj, vfsSvc, nil)
	defer k.Close()

	ctx := context.Background()
	if err := k.Bootstrap(ctx); err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}

	// Add a backup API_KEY account (verify secret is encrypted, never plaintext!)
	backupAcc, err := accSvc.AddAccount(ctx, account.AddAccountParams{
		AgentID: "codex",
		Label:   "备用账号",
		Kind:    model.AccountKindAPIKey,
		APIKey:  "sk-secret-test-key",
		BaseURL: "https://relay.example.com/v1",
	})
	if err != nil {
		t.Fatalf("AddAccount: %v", err)
	}
	storedAcc, _ := st.GetAccount(backupAcc.AccountID)
	if storedAcc.SecretRef == "" || storedAcc.SecretRef == "sk-secret-test-key" {
		t.Fatalf("expected encrypted secret_ref, got %q", storedAcc.SecretRef)
	}

	// 1. SubmitInput creates session and dispatches immediately (<20ms)
	sub1, err := k.SubmitInput(ctx, SubmitInputParams{
		NewSession: &NewSessionParams{AgentID: "codex", Title: "Refactor Auth"},
		Text:       "Start task 1",
		Mode:       model.SubmitInputModeAuto,
		DeviceID:   "dev1",
	})
	if err != nil || sub1.Disposition != model.SubmitDispositionDispatching {
		t.Fatalf("sub1 = %+v, %v", sub1, err)
	}
	// #388 #4: Newly created managed session MUST have History.HasOlder == false!
	if actor0, ok := k.getActor(sub1.SessionID); !ok || actor0.state.History.HasOlder {
		t.Fatalf("expected new managed session to have History.HasOlder=false")
	}

	// 2. While busy, SubmitInput(AUTO) atomically enqueues!
	sub2, err := k.SubmitInput(ctx, SubmitInputParams{
		SessionID: sub1.SessionID,
		Text:      "Queued task 2",
		Mode:      model.SubmitInputModeAuto,
		DeviceID:  "dev1",
	})
	if err != nil || sub2.Disposition != model.SubmitDispositionQueued {
		t.Fatalf("expected QUEUED while busy, got %+v, %v", sub2, err)
	}

	// 3. FlushQueueItem while busy MUST return ERROR_CODE_CONFLICT!
	if _, _, _, err := k.FlushQueueItem(sub1.SessionID, sub2.QueueItemID); err == nil {
		t.Fatalf("expected CONFLICT on FlushQueueItem while busy")
	}

	// 4. PullQueueItemToDraft deletes item and moves text to draft!
	qs, dr, _, err := k.PullQueueItemToDraft(sub1.SessionID, sub2.QueueItemID, "dev1", 0)
	if err != nil || len(qs.Items) != 0 || dr.Text != "Queued task 2" {
		t.Fatalf("PullQueueItemToDraft failed: qs=%+v dr=%+v err=%v", qs, dr, err)
	}

	// 5. SwitchSessionAccount while busy with AFTER_CURRENT schedules PendingAccountSwitch!
	sw, err := k.SwitchSessionAccount(ctx, sub1.SessionID, backupAcc.AccountID, model.SwitchAccountModeAfterCurrent, true, false)
	if err != nil || !sw.EffectiveNextTurn || sw.Detail.PendingAccountSwitch == nil {
		t.Fatalf("expected pending switch, got %+v, %v", sw, err)
	}

	// 6. Complete turn -> triggers pending account switch -> REBIND + AccountSwitchedInfo divider!
	k.IngestFact(model.FactTurnCompleted{
		FactMeta: model.FactMeta{SID: sub1.SessionID, TsMs: clk.NowMs()},
		TurnID:   sub1.TurnID,
		Outcome:  "completed",
	})
	time.Sleep(80 * time.Millisecond)

	actor, _ := k.getActor(sub1.SessionID)
	actor.mu.Lock()
	switchedAcc := actor.state.Record.AccountID
	hasDivider := false
	for _, it := range actor.state.Items {
		if it.Kind == model.ItemKindAccountSwitched && it.AccountSwitched != nil && it.AccountSwitched.ToAccountID == backupAcc.AccountID {
			hasDivider = true
		}
	}
	actor.mu.Unlock()
	if switchedAcc != backupAcc.AccountID {
		t.Fatalf("expected session switched to %s, got %s", backupAcc.AccountID, switchedAcc)
	}
	if !hasDivider {
		t.Fatalf("expected ItemKindAccountSwitched timeline divider")
	}
}
