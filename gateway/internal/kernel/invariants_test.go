package kernel

import (
	"context"
	"sync/atomic"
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

type invFakeDriver struct {
	id   string
	caps model.Capabilities
	rt   *invFakeRuntime
}

func (d *invFakeDriver) ID() string { return d.id }
func (d *invFakeDriver) Info() model.AgentInfo {
	return model.AgentInfo{AgentID: d.id, Available: true}
}
func (d *invFakeDriver) Capabilities() model.Capabilities { return d.caps }
func (d *invFakeDriver) ColdDiscover(context.Context, driver.AccountEnv) ([]model.FactSessionDiscovered, error) {
	return nil, nil
}
func (d *invFakeDriver) PortHistory(context.Context, driver.PortHistoryReq) (driver.PortHistoryResult, error) {
	return driver.PortHistoryResult{}, nil
}
func (d *invFakeDriver) RegisterHooks(driver.HTTPRegistrar, driver.FactSink) {}
func (d *invFakeDriver) OpenRuntime(ctx context.Context, env driver.AccountEnv) (driver.Runtime, error) {
	return d.rt, nil
}

type invFakeRuntime struct {
	epoch            atomic.Uint64
	beforeValidation func()
	onApplied        func()
	reconcile        func([]string) map[string]driver.ReconcileResult
	createRPC        func(context.Context, driver.CreateSessionReq) (driver.CreateSessionResult, error)
	nilCatalog       bool
	onSend           func(driver.SendTurnReq)
	sendErr          error
	onCreate         func(driver.CreateSessionReq) driver.CreateSessionResult
	catalogRoot      func(string)
	catalog          model.ControlCatalog
	quota            []model.QuotaWindow
	onQuota          func()
	onCatalog        func()
	accID            string
	sendCalls        atomic.Int32
	steerCalls       atomic.Int32
	cancelCalls      atomic.Int32
	respondCalls     atomic.Int32
	failCancel       atomic.Bool
	failSteer        atomic.Bool
	failSteerTimeout atomic.Bool
	failSteerQuota   atomic.Bool
	onRespond        func() error
	onCancelHook     func()
	historyPages     []driver.HistoryPageResult
	scannedRefPaths  []string
	scanCalls        atomic.Int32
}

func (r *invFakeRuntime) AccountID() string { return r.accID }
func (r *invFakeRuntime) Start(ctx context.Context, sink driver.FactSink) error {
	return nil
}
func (r *invFakeRuntime) Stop() error { return nil }
func (r *invFakeRuntime) Health(context.Context) (model.AccountState, string, string, string) {
	return model.AccountStateReady, "", "", ""
}
func (r *invFakeRuntime) Discover(context.Context) ([]model.FactSessionDiscovered, error) {
	return nil, nil
}
func (r *invFakeRuntime) CreateSession(ctx context.Context, req driver.CreateSessionReq) (driver.CreateSessionResult, error) {
	if r.createRPC != nil {
		return r.createRPC(ctx, req)
	}
	if r.onCreate != nil {
		return r.onCreate(req), nil
	}
	return driver.CreateSessionResult{SessionID: "inv:new", NativeID: "new"}, nil
}
func (r *invFakeRuntime) SendTurn(ctx context.Context, req driver.SendTurnReq) (string, error) {
	r.sendCalls.Add(1)
	if r.onSend != nil {
		r.onSend(req)
	}
	return "nt_" + req.TurnID, r.sendErr
}
func (r *invFakeRuntime) SteerTurn(ctx context.Context, req driver.SteerTurnReq) error {
	r.steerCalls.Add(1)
	if r.failSteerQuota.Load() {
		return model.NewError(model.ErrorCodeQuotaExhausted, "quota exceeded")
	}
	if r.failSteerTimeout.Load() {
		return context.DeadlineExceeded
	}
	if r.failSteer.Load() {
		return model.NewError(model.ErrorCodeConflict, "turn already ended")
	}
	return nil
}
func (r *invFakeRuntime) CancelTurn(ctx context.Context, nativeID, nativeTurnID string) error {
	r.cancelCalls.Add(1)
	if r.onCancelHook != nil {
		r.onCancelHook()
	}
	if r.failCancel.Load() {
		return model.NewError(model.ErrorCodeInternal, "cancel failed")
	}
	return nil
}
func (r *invFakeRuntime) DecideApproval(context.Context, string, model.ApprovalDecision) error {
	return nil
}
func (r *invFakeRuntime) FetchHistoryPage(ctx context.Context, req driver.HistoryPageReq) (driver.HistoryPageResult, error) {
	if len(r.historyPages) > 0 {
		idx := 0
		if req.BeforeCursor == "page2" && len(r.historyPages) > 1 {
			idx = 1
		}
		return r.historyPages[idx], nil
	}
	return driver.HistoryPageResult{}, nil
}

func (r *invFakeRuntime) ScanReferencedFiles(ctx context.Context, nativeID string, lastMtimeNs int64) ([]string, int64, bool) {
	if lastMtimeNs == 999 {
		return nil, 999, false
	}
	r.scanCalls.Add(1)
	return append([]string(nil), r.scannedRefPaths...), 999, true
}
func (r *invFakeRuntime) GetControlCatalog(_ context.Context, _, root string) (*model.ControlCatalog, error) {
	if r.catalogRoot != nil {
		r.catalogRoot(root)
	}
	if r.onCatalog != nil {
		r.onCatalog()
	}
	if r.nilCatalog {
		return nil, nil
	}
	cat := r.catalog
	cat.AgentID = "inv"
	return &cat, nil
}
func (r *invFakeRuntime) SetSessionConfig(context.Context, string, model.SessionConfig) error {
	return nil
}
func (r *invFakeRuntime) ExecuteSlashCommand(context.Context, string, string, string) (string, error) {
	return "", nil
}
func (r *invFakeRuntime) GetSubagentGraph(context.Context, string, int) (*model.SubagentGraph, error) {
	return nil, nil
}
func (r *invFakeRuntime) RefreshQuota(context.Context) ([]model.QuotaWindow, error) {
	if r.onQuota != nil {
		r.onQuota()
	}
	return r.quota, nil
}
func (r *invFakeRuntime) DeleteSession(context.Context, string) error { return nil }
func (r *invFakeRuntime) ListAutomations(context.Context) ([]model.AutomationJob, error) {
	return nil, nil
}
func (r *invFakeRuntime) TriggerAutomation(context.Context, string) (string, error) { return "", nil }
func (r *invFakeRuntime) StartLogin(context.Context, driver.LoginStartReq) (driver.LoginSession, error) {
	return nil, nil
}
func (r *invFakeRuntime) RespondInput(ctx context.Context, nativeID, requestID, answer string) error {
	r.respondCalls.Add(1)
	if r.onRespond != nil {
		return r.onRespond()
	}
	return nil
}

func newInvariantKernel(t *testing.T, caps model.Capabilities) (*Kernel, *invFakeRuntime, *clock.FakeClock, *store.Store) {
	t.Helper()
	return invariantKernelAt(t, caps, ":memory:")
}
func invariantKernelAt(t *testing.T, caps model.Capabilities, path string) (*Kernel, *invFakeRuntime, *clock.FakeClock, *store.Store) {
	t.Helper()
	st, err := store.Open(path)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	clk := clock.NewFake(time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC))
	proj, _ := projection.NewEngine(st, 10*time.Millisecond, nil)
	ledger := account.NewQuotaLedger(st)
	rt := &invFakeRuntime{accID: "inv/acc1"}
	drv := &invFakeDriver{id: "inv", caps: caps, rt: rt}
	pool := account.NewRuntimePool(4, time.Minute, nil)
	pool.RegisterDriver(drv)
	box, _ := secrets.NewEphemeralBox()
	accSvc := account.NewService(st, pool, ledger, box, t.TempDir())
	_ = st.UpsertAccount(&model.Account{
		AccountID: "inv/acc1", AgentID: "inv", Label: "Acc1", Kind: model.AccountKindAPIKey, State: model.AccountStateReady, IsDefault: true,
	})
	_ = st.UpsertAccount(&model.Account{
		AccountID: "inv/acc2", AgentID: "inv", Label: "Acc2", Kind: model.AccountKindAPIKey, State: model.AccountStateReady,
	})
	vfsSvc := vfs.NewService(st, t.TempDir())
	k := New(st, clk, workspace.NewResolver(), accSvc, proj, vfsSvc, nil)
	t.Cleanup(k.Close)
	return k, rt, clk, st
}

// TestZeroFakeButton14x6MatrixInvariant verifies the bidirectional contract (#513 §3, #520):
// For all 14 session states S0..S13 and all 6 action_mask bits:
//
//	mask(S) has bit A  <=>  corresponding RPC in state S is admitted and performs the expected transition!
func TestZeroFakeButton14x6MatrixInvariant(t *testing.T) {
	fullCaps := model.Capabilities{
		SendMessage:         true,
		Steer:               true,
		Interrupt:           model.InterruptCapabilityGracefulRPC,
		TurnLifecycleEvents: true,
		AccountSwitchMode:   model.AccountSwitchModeRebind,
	}
	readonlyCaps := model.Capabilities{SendMessage: false}
	agyCaps := model.Capabilities{
		SendMessage:         true,
		Steer:               true,
		Interrupt:           model.InterruptCapabilityNone,
		TurnLifecycleEvents: false,
	}

	type stateCase struct {
		name  string
		caps  model.Capabilities
		setup func(s *SessionState)
	}

	cases := []stateCase{
		{"S0_IdleEmpty", fullCaps, func(s *SessionState) {}},
		{"S1_IdleWithQueued", fullCaps, func(s *SessionState) {
			s.Queue.Items = []model.QueueItem{{ItemID: "q_head", State: model.QueueItemStateQueued, Text: "head"}}
		}},
		{"S2_IdleQueuePaused", fullCaps, func(s *SessionState) {
			s.Queue.Paused = true
			s.Queue.Items = []model.QueueItem{{ItemID: "q_head", State: model.QueueItemStateQueued, Text: "head"}}
		}},
		{"S3_IdleWithChildrenBusy", fullCaps, func(s *SessionState) {
			s.ChildrenBusy["inv:child1"] = "worker"
		}},
		{"S4_IdleWithLiveTimerTask", agyCaps, func(s *SessionState) {
			s.LiveTasks["t1"] = model.LiveTask{TaskID: "t1", Kind: model.TaskKindTimer, CreatedAtMs: 1000, TriggerAtMs: 50000, DeadlineAtMs: 80000}
		}},
		{"S5_ForegroundDispatching", fullCaps, func(s *SessionState) {
			s.Foreground = ForegroundSlot{Kind: FGDispatching, Provenance: ProvenanceOurs, TurnID: "t1", StartedAtMs: 1000}
		}},
		{"S6_ForegroundActiveOurs", fullCaps, func(s *SessionState) {
			s.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceOurs, TurnID: "t1", NativeTurnID: "nt1", StartedAtMs: 1000}
		}},
		{"S7_ForegroundActiveObservedCodex", fullCaps, func(s *SessionState) {
			s.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceObserved, StartedAtMs: 1000}
		}},
		{"S8_ForegroundActiveObservedAgy", agyCaps, func(s *SessionState) {
			s.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceObserved, StartedAtMs: 1000}
		}},
		{"S9_ForegroundCancelling", fullCaps, func(s *SessionState) {
			s.Foreground = ForegroundSlot{Kind: FGCancelling, Provenance: ProvenanceOurs, TurnID: "t1", DeadlineMs: 9999999999999}
		}},
		{"S10_ForegroundUnknown", fullCaps, func(s *SessionState) {
			s.Foreground = ForegroundSlot{Kind: FGUnknown, Reason: "桌面端未连接"}
			s.DriverUnhealthy = true
		}},
		{"S11_WaitingApprovalWhileActive", fullCaps, func(s *SessionState) {
			s.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceOurs, TurnID: "t1", NativeTurnID: "nt1", StartedAtMs: 1000}
			s.PendingApprovals["ap1"] = model.Approval{ApprovalID: "ap1"}
		}},
		{"S12_WaitingInputWhileActive", fullCaps, func(s *SessionState) {
			s.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceOurs, TurnID: "t1", NativeTurnID: "nt1", StartedAtMs: 1000}
			s.PendingInputs["inp1"] = model.PendingInput{RequestID: "inp1", Summary: "confirm?", ReplyMode: model.InputReplyModeText, Source: model.InputSourceLiveRPC}
		}},
		{"S13_AccountBlockedWritable", fullCaps, func(s *SessionState) {
			s.AccountBlocked = true
			s.AccountBlockReason = "额度耗尽"
		}},
		{"S14_Readonly", readonlyCaps, func(s *SessionState) {}},
	}

	ctx := context.Background()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			makeFresh := func() (*Kernel, *SessionActor, uint32) {
				k, _, clk, _ := newInvariantKernel(t, tc.caps)
				k.IngestFact(model.FactSessionDiscovered{
					FactMeta:     model.FactMeta{SID: "inv:s1", TsMs: clk.NowMs()},
					AgentID:      "inv",
					AccountID:    "inv/acc1",
					NativeID:     "s1",
					Title:        tc.name,
					Capabilities: &tc.caps,
				})
				act, _ := k.getActor("inv:s1")
				act.mu.Lock()
				tc.setup(act.state)
				var r ReduceResult
				updatePhase(act.state, clk.NowMs(), &r)
				row := BuildSessionRow(act.state)
				mask := ComputeActionMask(act.state)
				blockReason := ComputeActionBlockReason(act.state)
				act.mu.Unlock()
				if row.Section == model.DirectorySectionUnspecified || row.SortKey == "" {
					t.Fatalf("BuildSessionRow must always populate authoritative Section & SortKey, got section=%v sortKey=%q", row.Section, row.SortKey)
				}
				// Block reason invariant: non-empty iff DISPATCH_NOW==0 && STEER==0 && INTERRUPT_AND_SEND==0
				anyPrimary := mask&(uint32(model.ActionDispatchNow)|uint32(model.ActionSteer)|uint32(model.ActionInterruptAndSend)) != 0
				if anyPrimary && blockReason != "" {
					t.Fatalf("expected empty ActionBlockReason when primary action available, got %q", blockReason)
				}
				if !anyPrimary && blockReason == "" {
					t.Fatalf("expected non-empty ActionBlockReason when no primary action available (mask=%d)", mask)
				}
				return k, act, mask
			}

			// Bit 1: INTERRUPT
			{
				k, act, mask := makeFresh()
				hasBit := mask&uint32(model.ActionInterrupt) != 0
				act.mu.Lock()
				fgBefore := act.state.Foreground.Kind
				act.mu.Unlock()
				_, _, err := k.CancelTurn(ctx, "inv:s1", "")
				if hasBit && err != nil {
					t.Fatalf("[INTERRUPT] bit=1 but CancelTurn failed: %v", err)
				}
				if !hasBit && fgBefore != FGNone && fgBefore != FGCancelling && err == nil {
					t.Fatalf("[INTERRUPT] bit=0 (fg=%v) but CancelTurn succeeded!", fgBefore)
				}
			}

			// Bit 2: STEER
			{
				k, _, mask := makeFresh()
				hasBit := mask&uint32(model.ActionSteer) != 0
				res, err := k.SubmitInput(ctx, SubmitInputParams{SessionID: "inv:s1", Text: "steer", Mode: model.SubmitInputModeSteer})
				if hasBit {
					if err != nil || res.Disposition != model.SubmitDispositionSteered || res.Downgraded {
						t.Fatalf("[STEER] bit=1 but got res=%+v err=%v", res, err)
					}
				} else if err == nil && res.Disposition == model.SubmitDispositionSteered {
					t.Fatalf("[STEER] bit=0 but SubmitInput(STEER) returned STEERED!")
				}
			}

			// Bit 4: SEND_NOW (AUTO dispatches directly without queueing)
			{
				k, _, mask := makeFresh()
				hasBit := mask&uint32(model.ActionSendNow) != 0
				res, err := k.SubmitInput(ctx, SubmitInputParams{SessionID: "inv:s1", Text: "auto", Mode: model.SubmitInputModeAuto})
				if hasBit {
					if err != nil || res.Disposition != model.SubmitDispositionDispatching {
						t.Fatalf("[SEND_NOW] bit=1 but AUTO got res=%+v err=%v", res, err)
					}
				} else if err == nil && res.Disposition == model.SubmitDispositionDispatching {
					t.Fatalf("[SEND_NOW] bit=0 but AUTO returned DISPATCHING!")
				}
			}

			// Bit 8: DISPATCH_NOW (explicit SubmitInputModeDispatchNow)
			{
				k, _, mask := makeFresh()
				hasBit := mask&uint32(model.ActionDispatchNow) != 0
				res, err := k.SubmitInput(ctx, SubmitInputParams{SessionID: "inv:s1", Text: "now", Mode: model.SubmitInputModeDispatchNow})
				if hasBit {
					if err != nil || res.Disposition != model.SubmitDispositionDispatching {
						t.Fatalf("[DISPATCH_NOW] bit=1 but DISPATCH_NOW got res=%+v err=%v", res, err)
					}
				} else if err == nil {
					t.Fatalf("[DISPATCH_NOW] bit=0 but DISPATCH_NOW succeeded: %+v", res)
				}
			}

			// Bit 16: INTERRUPT_AND_SEND
			{
				k, act, mask := makeFresh()
				hasBit := mask&uint32(model.ActionInterruptAndSend) != 0
				res, err := k.SubmitInput(ctx, SubmitInputParams{SessionID: "inv:s1", Text: "int", Mode: model.SubmitInputModeInterruptAndSend})
				if hasBit {
					if err != nil || res.Disposition != model.SubmitDispositionQueued || res.Downgraded {
						t.Fatalf("[INTERRUPT_AND_SEND] bit=1 but got res=%+v err=%v", res, err)
					}
					act.mu.Lock()
					inCancel := act.state.Foreground.Kind == FGCancelling
					_, hasFlush := FindPendingFlushItem(act.state)
					act.mu.Unlock()
					if !inCancel || !hasFlush {
						t.Fatalf("[INTERRUPT_AND_SEND] bit=1 must enter FGCancelling + FlushOnIdle=true, got cancel=%v flush=%v", inCancel, hasFlush)
					}
				} else if err == nil && !res.Downgraded && res.Disposition == model.SubmitDispositionQueued {
					// Only S9 (already FGCancelling) legitimately queues without Downgraded flag
					if tc.name != "S9_ForegroundCancelling" {
						t.Fatalf("[INTERRUPT_AND_SEND] bit=0 but succeeded without downgrade: %+v", res)
					}
				}
			}

			// Bit 32: ENQUEUE
			{
				k, _, mask := makeFresh()
				hasBit := mask&uint32(model.ActionEnqueue) != 0
				res, err := k.SubmitInput(ctx, SubmitInputParams{SessionID: "inv:s1", Text: "enq", Mode: model.SubmitInputModeEnqueue})
				if hasBit {
					if err != nil || res.Disposition != model.SubmitDispositionQueued {
						t.Fatalf("[ENQUEUE] bit=1 but ENQUEUE got res=%+v err=%v", res, err)
					}
				} else if err == nil {
					t.Fatalf("[ENQUEUE] bit=0 (readonly) but ENQUEUE succeeded: %+v", res)
				}
			}
		})
	}
}

func TestV313CancelThenDispatchWaitingInputAccountSwitchAndResend(t *testing.T) {
	caps := model.Capabilities{
		InteractiveInput:    model.InputCapabilityNativeRPC,
		SendMessage:         true,
		Steer:               true,
		Interrupt:           model.InterruptCapabilityGracefulRPC,
		TurnLifecycleEvents: true,
		AccountSwitchMode:   model.AccountSwitchModeRebind,
	}
	k, rt, clk, st := newInvariantKernel(t, caps)
	ctx := context.Background()

	k.IngestFact(model.FactSessionDiscovered{
		FactMeta:     model.FactMeta{SID: "inv:s1", TsMs: clk.NowMs()},
		AgentID:      "inv",
		AccountID:    "inv/acc1",
		NativeID:     "s1",
		Title:        "Flow",
		Capabilities: &caps,
	})
	act, _ := k.getActor("inv:s1")

	// 1. Cancel-Then-Dispatch: 1st interrupt puts #1 with FlushOnIdle=true (persisted in SQLite!);
	//    2nd interrupt puts #2 at Position=1 without overwriting #1;
	//    when old turn finishes -> #1 auto-dispatches immediately!
	act.mu.Lock()
	act.state.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceOurs, TurnID: "t_old", NativeTurnID: "nt_old", StartedAtMs: clk.NowMs()}
	var r0 ReduceResult
	updatePhase(act.state, clk.NowMs(), &r0)
	act.mu.Unlock()

	sub1, err := k.SubmitInput(ctx, SubmitInputParams{SessionID: "inv:s1", Text: "Urgent 1", Mode: model.SubmitInputModeInterruptAndSend})
	if err != nil || sub1.Disposition != model.SubmitDispositionQueued || sub1.QueuePosition != 0 {
		t.Fatalf("1st InterruptAndSend: res=%+v err=%v", sub1, err)
	}
	// Verify SQLite persisted FlushOnIdle=true!
	loadedQ, _ := st.LoadQueueState("inv:s1")
	if len(loadedQ.Items) != 1 || !loadedQ.Items[0].FlushOnIdle {
		t.Fatalf("expected FlushOnIdle=true persisted in SQLite, got %+v", loadedQ.Items)
	}
	// 2nd InterruptAndSend while FGCancelling MUST NOT overwrite #1, places at position 1!
	sub2, err := k.SubmitInput(ctx, SubmitInputParams{SessionID: "inv:s1", Text: "Urgent 2", Mode: model.SubmitInputModeInterruptAndSend})
	if err != nil || sub2.Disposition != model.SubmitDispositionQueued || sub2.QueuePosition != 1 {
		t.Fatalf("2nd InterruptAndSend must land at pos 1 without overwriting #1, got res=%+v err=%v", sub2, err)
	}

	// Old turn completes -> #1 automatically dispatches!
	k.IngestFact(model.FactTurnCompleted{
		FactMeta: model.FactMeta{SID: "inv:s1", TsMs: clk.NowMs()},
		TurnID:   "t_old",
		Outcome:  "cancelled",
	})
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if rt.sendCalls.Load() >= 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	act.mu.Lock()
	if act.state.Foreground.Kind != FGDispatching || rt.sendCalls.Load() != 1 || len(act.state.Queue.Items) != 2 || act.state.Queue.Items[0].ItemID != sub1.QueueItemID || act.state.Queue.Items[1].ItemID != sub2.QueueItemID {
		act.mu.Unlock()
		t.Fatalf("expected #1 (%s) auto-dispatched (sendCalls=%d) and retained alongside #2, got fg=%+v q=%+v", sub1.QueueItemID, rt.sendCalls.Load(), act.state.Foreground, act.state.Queue.Items)
	}
	act.state.Foreground = ForegroundSlot{Kind: FGNone}
	act.state.Queue.Items = nil
	updatePhase(act.state, clk.NowMs(), &r0)
	act.mu.Unlock()

	// 2. N1 WAITING_INPUT: AUTO submit routes to RespondInput and unlocks session!
	k.IngestFact(model.FactInputRequested{
		FactMeta: model.FactMeta{SID: "inv:s1", TsMs: clk.NowMs()},
		Input:    model.PendingInput{RequestID: "inp_1", ReplyMode: model.InputReplyModeText},
		Prompt:   "Continue?",
	})
	ansRes, err := k.SubmitInput(ctx, SubmitInputParams{SessionID: "inv:s1", Text: "Yes", Mode: model.SubmitInputModeAuto})
	if err != nil || ansRes.Disposition != model.SubmitDispositionInputAnswered || rt.respondCalls.Load() != 1 {
		t.Fatalf("expected AUTO during WAITING_INPUT to answer via RespondInput, got res=%+v err=%v calls=%d", ansRes, err, rt.respondCalls.Load())
	}
	act.mu.Lock()
	if len(act.state.PendingInputs) != 0 || act.state.Phase != model.SessionPhaseIdle {
		act.mu.Unlock()
		t.Fatalf("expected WAITING_INPUT cleared after RespondInput")
	}
	act.mu.Unlock()

	// 3. N6 AccountBlocked -> SwitchSessionAccount switches IMMEDIATELY (CanSwitchAccountNow == SlotFree)!
	act.mu.Lock()
	act.state.AccountBlocked = true
	act.state.AccountBlockReason = "额度耗尽"
	updatePhase(act.state, clk.NowMs(), &r0)
	act.mu.Unlock()
	swRes, err := k.SwitchSessionAccount(ctx, "inv:s1", "inv/acc2", model.SwitchAccountModeAfterCurrent, true, false)
	if err != nil || swRes.EffectiveNextTurn {
		t.Fatalf("expected immediate account switch while AccountBlocked+SlotFree, got res=%+v err=%v", swRes, err)
	}

	// 4. N5 ResolveDispatchConfirmation(RESEND): lifts QueuePausedBySystem, clears AttentionError, dispatches immediately!
	act.mu.Lock()
	act.state.AccountBlocked = false
	act.state.Queue.Paused = true
	act.state.QueuePausedBySystem = true
	act.state.AttentionFlags |= model.AttentionError
	act.state.Queue.Items = []model.QueueItem{{ItemID: "q_nc", State: model.QueueItemStateNeedsConfirm, Text: "Retry me"}}
	updatePhase(act.state, clk.NowMs(), &r0)
	act.mu.Unlock()
	qAfterResend, _, err := k.ResolveDispatchConfirmation("inv:s1", "q_nc", model.DispatchConfirmActionResend)
	if err != nil || qAfterResend.Paused {
		t.Fatalf("RESEND failed to lift system pause: q=%+v err=%v", qAfterResend, err)
	}
	act.mu.Lock()
	if act.state.Foreground.Kind != FGDispatching || act.state.Foreground.QueueItemID != "q_nc" || act.state.AttentionFlags&model.AttentionError != 0 {
		act.mu.Unlock()
		t.Fatalf("expected RESEND to immediately dispatch q_nc and clear AttentionError")
	}
	act.mu.Unlock()
}

func TestV313AuditP1Regressions(t *testing.T) {
	caps := model.Capabilities{
		InteractiveInput:    model.InputCapabilityNativeRPC,
		SendMessage:         true,
		Steer:               true,
		Interrupt:           model.InterruptCapabilityGracefulRPC,
		TurnLifecycleEvents: true,
		AccountSwitchMode:   model.AccountSwitchModeRebind,
	}
	k, rt, clk, _ := newInvariantKernel(t, caps)
	ctx := context.Background()
	k.IngestFact(model.FactSessionDiscovered{
		FactMeta:     model.FactMeta{SID: "inv:p1", TsMs: clk.NowMs()},
		AgentID:      "inv",
		AccountID:    "inv/acc1",
		NativeID:     "p1",
		Title:        "P1Reg",
		Capabilities: &caps,
	})
	act, _ := k.getActor("inv:p1")
	var r0 ReduceResult

	// P1-GW-2(a): FlushQueueItem(INTERRUPT_AND_SEND) while FGCancelling + AccountBlocked MUST fail with Conflict!
	act.mu.Lock()
	act.state.Foreground = ForegroundSlot{Kind: FGCancelling, DeadlineMs: clk.NowMs() + 10000}
	act.state.AccountBlocked = true
	act.state.Queue.Items = []model.QueueItem{{ItemID: "q1", State: model.QueueItemStateQueued, Text: "a"}}
	updatePhase(act.state, clk.NowMs(), &r0)
	act.mu.Unlock()
	if _, _, _, _, err := k.FlushQueueItem(ctx, "inv:p1", "q1", model.SubmitInputModeInterruptAndSend); err == nil {
		t.Fatalf("P1-GW-2(a) VIOLATION: expected Conflict when AccountBlocked + FGCancelling")
	}

	// P1-GW-2(b): Already FGCancelling with NO pending flush -> INTERRUPT_AND_SEND claims pos 0 with FlushOnIdle=true;
	//             re-triggering SAME #1 item preserves pos 0 + FlushOnIdle=true idempotently!
	act.mu.Lock()
	act.state.AccountBlocked = false
	act.state.Queue.Items = []model.QueueItem{
		{ItemID: "q1", State: model.QueueItemStateQueued, Text: "a"},
		{ItemID: "q2", State: model.QueueItemStateQueued, Text: "b"},
	}
	updatePhase(act.state, clk.NowMs(), &r0)
	act.mu.Unlock()
	_, disp, qs, _, err := k.FlushQueueItem(ctx, "inv:p1", "q2", model.SubmitInputModeInterruptAndSend)
	if err != nil || disp != model.SubmitDispositionQueued || qs.Items[0].ItemID != "q2" || !qs.Items[0].FlushOnIdle {
		t.Fatalf("P1-GW-2(b) VIOLATION: expected q2 at pos 0 with FlushOnIdle=true, got disp=%v qs=%+v err=%v", disp, qs.Items, err)
	}
	// Duplicate click on q2 MUST keep q2 at pos 0 with FlushOnIdle=true!
	_, _, qs2, _, err := k.FlushQueueItem(ctx, "inv:p1", "q2", model.SubmitInputModeInterruptAndSend)
	if err != nil || qs2.Items[0].ItemID != "q2" || !qs2.Items[0].FlushOnIdle {
		t.Fatalf("P1-GW-2(b) VIOLATION: duplicate trigger demoted q2! qs=%+v err=%v", qs2.Items, err)
	}

	// P1-GW-4: EditQueueItem and MoveQueueItem clear FlushOnIdle, and reject QueueItemStateDispatching!
	qsEdit, _, err := k.EditQueueItem("inv:p1", "q2", 0, "b-edited", nil, model.QueueConfigModeInherit, nil, "")
	if err != nil || qsEdit.Items[0].FlushOnIdle {
		t.Fatalf("P1-GW-4 VIOLATION: EditQueueItem did not clear FlushOnIdle! qs=%+v err=%v", qsEdit.Items, err)
	}
	act.mu.Lock()
	act.state.Queue.Items[0].FlushOnIdle = true
	act.mu.Unlock()
	qsMove, _, err := k.MoveQueueItem("inv:p1", "q2", 1, 0)
	if err != nil || qsMove.Items[0].FlushOnIdle || qsMove.Items[1].FlushOnIdle {
		t.Fatalf("P1-GW-4 VIOLATION: MoveQueueItem did not clear FlushOnIdle! qs=%+v err=%v", qsMove.Items, err)
	}
	act.mu.Lock()
	act.state.Queue.Items[0].State = model.QueueItemStateDispatching
	act.mu.Unlock()
	if _, _, err := k.EditQueueItem("inv:p1", act.state.Queue.Items[0].ItemID, 0, "x", nil, model.QueueConfigModeInherit, nil, ""); err == nil {
		t.Fatalf("P1-GW-4 VIOLATION: EditQueueItem allowed editing DISPATCHING item")
	}

	// P1-GW-3: RespondInput failure preserves PendingInputs, appends 0 usr_* bubbles, and preserves draft!
	act.mu.Lock()
	act.state.Foreground = ForegroundSlot{Kind: FGNone}
	act.state.Queue.Items = nil
	act.state.Items = nil
	act.state.ItemIndex = make(map[string]int)
	act.state.Draft = model.SessionDraft{SessionID: "inv:p1", Text: "My answer", Rev: 1}
	act.state.PendingInputs["inp_fail"] = model.PendingInput{RequestID: "inp_fail", Summary: "Question?", ReplyMode: model.InputReplyModeText, Source: model.InputSourceLiveRPC}
	updatePhase(act.state, clk.NowMs(), &r0)
	act.mu.Unlock()

	rt.onRespond = func() error { return model.NewError(model.ErrorCodeInternal, "respond failed") }
	if _, err := k.SubmitInput(ctx, SubmitInputParams{SessionID: "inv:p1", Text: "My answer", ClearDraft: true, Mode: model.SubmitInputModeAuto}); err == nil {
		t.Fatalf("P1-GW-3 VIOLATION: expected error when driver RespondInput fails")
	}
	rt.onRespond = nil
	act.mu.Lock()
	if len(act.state.PendingInputs) != 1 || len(act.state.Items) != 0 || act.state.Draft.Text != "My answer" {
		act.mu.Unlock()
		t.Fatalf("P1-GW-3 VIOLATION: failed RespondInput mutated state! pending=%d items=%d draft=%q",
			len(act.state.PendingInputs), len(act.state.Items), act.state.Draft.Text)
	}
	act.mu.Unlock()

	// P1-GW-6: Snapshot driver with persisted FlushOnIdle triggers TriggerFlushOnIdle on ActivityIdle!
	sSnap := NewSessionState(model.SessionRecord{
		SessionID:    "agy:snap",
		Capabilities: model.Capabilities{SendMessage: true, TurnLifecycleEvents: false},
	})
	sSnap.Queue.Items = []model.QueueItem{{ItemID: "q_snap", State: model.QueueItemStateQueued, FlushOnIdle: true, Text: "after restart"}}
	resSnap := Reduce(sSnap, model.FactActivityObserved{
		FactMeta:      model.FactMeta{SID: "agy:snap", TsMs: 5000},
		SourceQuality: model.ActivityQualitySnapshot,
		State:         model.ActivityIdle,
	}, 5000)
	if !resSnap.TriggerFlushOnIdle {
		t.Fatalf("P1-GW-6 VIOLATION: expected ActivityIdle on FGNone snapshot driver to set TriggerFlushOnIdle=true")
	}
}

func TestDispatchDeadlineConfirmation(t *testing.T) {
	for _, expired := range []bool{true, false} {
		k, rt, clk, _ := newInvariantKernel(t, model.Capabilities{SendMessage: true})
		k.IngestFact(auditFact("s", rt.accID))
		a, _ := k.getActor("s")
		a.mu.Lock()
		dr, err := k.beginDispatchLocked(a, dispatchSpec{Text: "keep"}, clk.NowMs())
		a.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		rt.sendErr = context.DeadlineExceeded
		if expired {
			clk.Advance(time.Minute)
		}
		k.dispatchTurnEffect(a, dr)
		a.mu.Lock()
		q := a.state.Queue
		a.mu.Unlock()
		if (rt.sendCalls.Load() == 0) != expired || len(q.Items) != 1 || q.Items[0].Text != "keep" || q.Items[0].State != model.QueueItemStateNeedsConfirm || (!expired && !q.Paused) {
			t.Fatal(expired, rt.sendCalls.Load(), q)
		}
	}
}

func TestClearInheritedSettingUnverifiedModels(t *testing.T) {
	k, rt, _, _ := newInvariantKernel(t, model.Capabilities{SendMessage: true})
	k.IngestFact(auditFact("s", rt.accID))
	a, _ := k.getActor("s")
	a.mu.Lock()
	a.state.Record.ActiveConfig = model.SessionConfig{Model: &model.ModelSelection{ModelID: "existing"}, ConfigRev: 7, Settings: []model.SettingValue{{Key: "approval_policy", Value: "never"}, {Key: "sandbox_mode", Value: "read-only"}}}
	a.mu.Unlock()
	cfg, _, err := k.SetSessionConfig(t.Context(), "s", &model.ModelSelection{ModelID: "unknown"}, []model.SettingValue{{Key: "approval_policy"}}, 7)
	if err != nil || cfg.ConfigRev != 8 || cfg.Model.ModelID != "unknown" || len(cfg.Settings) != 1 || cfg.Settings[0].Key != "sandbox_mode" {
		t.Fatal(cfg, err)
	}
}
