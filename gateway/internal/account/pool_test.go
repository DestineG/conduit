package account

import (
	"context"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

type poolTestDriver struct{}

func (poolTestDriver) ID() string { return "test" }
func (poolTestDriver) Info() model.AgentInfo {
	return model.AgentInfo{AgentID: "test", Available: true}
}
func (poolTestDriver) Capabilities() model.Capabilities { return model.Capabilities{} }
func (poolTestDriver) OpenRuntime(ctx context.Context, env driver.AccountEnv) (driver.Runtime, error) {
	return &poolTestRuntime{id: env.AccountID}, nil
}
func (poolTestDriver) ColdDiscover(ctx context.Context, env driver.AccountEnv) ([]model.FactSessionDiscovered, error) {
	return nil, nil
}
func (poolTestDriver) PortHistory(ctx context.Context, req driver.PortHistoryReq) (driver.PortHistoryResult, error) {
	return driver.PortHistoryResult{}, nil
}
func (poolTestDriver) RegisterHooks(mux driver.HTTPRegistrar, sink driver.FactSink) {}

type poolTestRuntime struct {
	id       string
	stopped  bool
	startCtx context.Context
}

func (r *poolTestRuntime) AccountID() string                                    { return r.id }
func (r *poolTestRuntime) Start(ctx context.Context, sink driver.FactSink) error { r.startCtx = ctx; return nil }
func (r *poolTestRuntime) Stop() error                                          { r.stopped = true; return nil }
func (r *poolTestRuntime) Health(ctx context.Context) (model.AccountState, string, string, string) {
	return model.AccountStateReady, "", "", ""
}
func (r *poolTestRuntime) Discover(ctx context.Context) ([]model.FactSessionDiscovered, error) {
	return nil, nil
}
func (r *poolTestRuntime) CreateSession(ctx context.Context, req driver.CreateSessionReq) (driver.CreateSessionResult, error) {
	return driver.CreateSessionResult{}, nil
}
func (r *poolTestRuntime) SendTurn(ctx context.Context, req driver.SendTurnReq) (string, error) {
	return "", nil
}
func (r *poolTestRuntime) SteerTurn(ctx context.Context, req driver.SteerTurnReq) error { return nil }
func (r *poolTestRuntime) CancelTurn(ctx context.Context, nativeID, nativeTurnID string) error {
	return nil
}
func (r *poolTestRuntime) DecideApproval(ctx context.Context, approvalID string, decision model.ApprovalDecision) error {
	return nil
}
func (r *poolTestRuntime) FetchHistoryPage(ctx context.Context, req driver.HistoryPageReq) (driver.HistoryPageResult, error) {
	return driver.HistoryPageResult{}, nil
}
func (r *poolTestRuntime) GetControlCatalog(ctx context.Context, nativeID, workspaceRoot string) (*model.ControlCatalog, error) {
	return nil, nil
}
func (r *poolTestRuntime) SetSessionConfig(ctx context.Context, nativeID string, cfg model.SessionConfig) error {
	return nil
}
func (r *poolTestRuntime) ExecuteSlashCommand(ctx context.Context, nativeID, cmdName, args string) (string, error) {
	return "", nil
}
func (r *poolTestRuntime) GetSubagentGraph(ctx context.Context, nativeID string, boardLimit int) (*model.SubagentGraph, error) {
	return nil, nil
}
func (r *poolTestRuntime) RefreshQuota(ctx context.Context) ([]model.QuotaWindow, error) {
	return nil, nil
}
func (r *poolTestRuntime) DeleteSession(ctx context.Context, nativeID string) error { return nil }
func (r *poolTestRuntime) ListAutomations(ctx context.Context) ([]model.AutomationJob, error) {
	return nil, nil
}
func (r *poolTestRuntime) TriggerAutomation(ctx context.Context, automationID string) (string, error) {
	return "", nil
}
func (r *poolTestRuntime) StartLogin(ctx context.Context, req driver.LoginStartReq) (driver.LoginSession, error) {
	return nil, nil
}

func TestRuntimePoolPinProtectsActiveSlot(t *testing.T) {
	p := NewRuntimePool(2, 10*time.Millisecond, nil)
	defer p.Close()
	p.RegisterDriver(poolTestDriver{})

	ctx := context.Background()
	_, _ = p.Acquire(ctx, driver.AccountEnv{AccountID: "a1", AgentID: "test"})
	p.Pin("a1") // a1 is actively running a turn!
	time.Sleep(5 * time.Millisecond)
	_, _ = p.Acquire(ctx, driver.AccountEnv{AccountID: "a2", AgentID: "test"})

	// Acquiring a3 at capacity 2 MUST evict idle a2, NOT pinned a1!
	_, _ = p.Acquire(ctx, driver.AccountEnv{AccountID: "a3", AgentID: "test"})
	if !p.IsActive("a1") {
		t.Fatalf("pinned slot a1 was evicted!")
	}
	if p.IsActive("a2") {
		t.Fatalf("expected idle slot a2 to be evicted")
	}

	// Idle reaping must also skip pinned a1.
	time.Sleep(20 * time.Millisecond)
	p.reapIdle()
	if !p.IsActive("a1") {
		t.Fatalf("pinned slot a1 was reaped while pinned!")
	}
	p.Unpin("a1")

	// #378 P1-B: SetBusyChecker protects slots with active turns/approvals/logins from both LRU eviction & idle reap.
	_, _ = p.Acquire(ctx, driver.AccountEnv{AccountID: "a3", AgentID: "test"})
	p.SetBusyChecker(func(accountID string) bool { return accountID == "a3" })
	time.Sleep(20 * time.Millisecond)
	p.reapIdle()
	if !p.IsActive("a3") {
		t.Fatalf("busyChecker-protected slot a3 was reaped!")
	}
	_, _ = p.Acquire(ctx, driver.AccountEnv{AccountID: "a4", AgentID: "test"})
	_, _ = p.Acquire(ctx, driver.AccountEnv{AccountID: "a5", AgentID: "test"})
	if !p.IsActive("a3") {
		t.Fatalf("busyChecker-protected slot a3 was evicted by LRU!")
	}
}

func TestRuntimePoolUsesPoolCtxAndProtectsResidentSlots(t *testing.T) {
	// #432 P0-1:
	// 1. Cancelling callerCtx after Acquire MUST NOT cancel rt.Start's ctx (bound to poolCtx).
	// 2. Resident slots are never evicted by LRU or reapIdle and don't count toward maxSlots.
	p := NewRuntimePool(1, 10*time.Millisecond, nil)
	defer p.Close()
	p.RegisterDriver(poolTestDriver{})

	callerCtx, cancel := context.WithCancel(context.Background())
	rtIface, err := p.Acquire(callerCtx, driver.AccountEnv{AccountID: "agy/default", AgentID: "test", Resident: true})
	if err != nil {
		t.Fatalf("Acquire resident: %v", err)
	}
	cancel() // simulate WS disconnect!
	rt := rtIface.(*poolTestRuntime)
	if rt.startCtx == nil || rt.startCtx.Err() != nil {
		t.Fatalf("rt.Start ctx was cancelled when callerCtx cancelled! err=%v", rt.startCtx.Err())
	}

	// Resident slot must survive idle reap
	time.Sleep(20 * time.Millisecond)
	p.reapIdle()
	if !p.IsActive("agy/default") || rt.stopped {
		t.Fatalf("resident slot was reaped on idle!")
	}

	// Non-resident slots up to maxSlots=1 must NOT evict resident slot
	_, _ = p.Acquire(context.Background(), driver.AccountEnv{AccountID: "cdx/1", AgentID: "test", Resident: false})
	_, _ = p.Acquire(context.Background(), driver.AccountEnv{AccountID: "cdx/2", AgentID: "test", Resident: false})
	if !p.IsActive("agy/default") {
		t.Fatalf("resident slot was evicted by non-resident LRU pressure!")
	}
	if !p.IsActive("cdx/2") || p.IsActive("cdx/1") {
		t.Fatalf("expected cdx/2 active and cdx/1 evicted")
	}

	// Pool.Close cancels poolCtx
	p.Close()
	if rt.startCtx.Err() == nil {
		t.Fatalf("expected poolCtx cancelled on Pool.Close()")
	}
}

type poolTestReleaserDriver struct{ poolTestDriver }

func (poolTestReleaserDriver) ID() string { return "releaser" }
func (poolTestReleaserDriver) OpenRuntime(ctx context.Context, env driver.AccountEnv) (driver.Runtime, error) {
	return &poolTestReleaserRuntime{poolTestRuntime: poolTestRuntime{id: env.AccountID}}, nil
}

type poolTestReleaserRuntime struct {
	poolTestRuntime
	released int
}

func (r *poolTestReleaserRuntime) ReleaseIdle() error {
	r.released++
	return nil
}

func TestRuntimePoolIdleReleaserKeepsSlotAlive(t *testing.T) {
	// #466 P1-3: Runtimes implementing driver.IdleReleaser (e.g. Codex) have ReleaseIdle()
	// called on idle reap without Stop() or slot eviction so background rollout tailing survives!
	p := NewRuntimePool(2, 10*time.Millisecond, nil)
	defer p.Close()
	p.RegisterDriver(poolTestReleaserDriver{})

	rtIface, err := p.Acquire(context.Background(), driver.AccountEnv{AccountID: "cdx/1", AgentID: "releaser"})
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	rt := rtIface.(*poolTestReleaserRuntime)

	time.Sleep(20 * time.Millisecond)
	p.reapIdle()

	if rt.released != 1 || rt.stopped || !p.IsActive("cdx/1") {
		t.Fatalf("P1-3 VIOLATION: expected ReleaseIdle()=1, stopped=false, IsActive=true; got released=%d stopped=%v active=%v",
			rt.released, rt.stopped, p.IsActive("cdx/1"))
	}
}
