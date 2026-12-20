package kernel

import (
	"context"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func hotSwitchFixture(t *testing.T) (*Kernel, *SessionActor, *invFakeRuntime) {
	t.Helper()
	k, a, rt := switchFixture(t)
	target, err := k.st.GetAccount("inv/acc2")
	if err != nil {
		t.Fatal(err)
	}
	target.SwitchMode = model.AccountSwitchModeHot
	if err = k.st.UpsertAccount(target); err != nil {
		t.Fatal(err)
	}
	return k, a, rt
}

func TestManualDispatchPublicationBeforeSwitch(t *testing.T) {
	for _, mode := range []model.SubmitInputMode{model.SubmitInputModeDispatchNow, model.SubmitInputModeInterruptAndSend, model.SubmitInputModeUnspecified} {
		name := map[model.SubmitInputMode]string{model.SubmitInputModeDispatchNow: "flush", model.SubmitInputModeInterruptAndSend: "interrupt", model.SubmitInputModeUnspecified: "resend"}[mode]
		t.Run(name, func(t *testing.T) {
			k, a, rt := hotSwitchFixture(t)
			d := &blockedOpenDriver{&invFakeDriver{id: "inv", rt: rt}, make(chan struct{}), make(chan struct{})}
			k.accounts.Pool().RegisterDriver(d)
			defer close(d.resume)
			item := model.QueueItem{ItemID: "q", SessionID: "s", Text: "keep", State: model.QueueItemStateQueued}
			if name == "resend" {
				item.State = model.QueueItemStateNeedsConfirm
			}
			a.mu.Lock()
			a.state.Queue.Items = []model.QueueItem{item}
			checked := false
			a.beforeQueuePublish = func() {
				checked = true
				if a.mu.TryLock() {
					a.mu.Unlock()
					t.Fatal("switch could acquire actor before row publication")
				}
			}
			a.mu.Unlock()
			var err error
			if name == "resend" {
				_, _, err = k.ResolveDispatchConfirmation("s", "q", model.DispatchConfirmActionResend)
			} else {
				_, _, _, _, err = k.FlushQueueItem(t.Context(), "s", "q", mode)
			}
			if err != nil || !checked {
				t.Fatal(err, checked)
			}
			waitSwitchSignal(t, d.entered)
			k.accounts.Pool().RegisterDriver(&invFakeDriver{id: "inv", rt: rt})
			if _, err = k.SwitchSessionAccount(t.Context(), "s", "inv/acc2", model.SwitchAccountModeAfterCurrent, true, false); err != nil {
				t.Fatal(err)
			}
			a.mu.Lock()
			defer a.mu.Unlock()
			rows := k.proj.Snapshot(false).Sessions
			if len(rows) != 1 || rows[0].AccountID != "inv/acc2" || rows[0].Phase == model.SessionPhaseStarting || rows[0].QueueCount != 1 || len(a.state.Queue.Items) != 1 || a.state.Queue.Items[0].State != model.QueueItemStateNeedsConfirm {
				t.Fatal(rows, a.state.Queue)
			}
		})
	}
}

func TestLateInterruptFailurePreservesNewCancel(t *testing.T) {
	k, a, rt := hotSwitchFixture(t)
	a.mu.Lock()
	a.state.Record.Capabilities.Interrupt = model.InterruptCapabilityGracefulRPC
	a.state.Foreground = ForegroundSlot{Kind: FGActive, TurnID: "A", Provenance: ProvenanceOurs}
	a.mu.Unlock()
	enteredA, resumeA := make(chan struct{}), make(chan struct{})
	enteredB, resumeB := make(chan struct{}), make(chan struct{})
	rt.failCancel.Store(true)
	rt.onCancelHook = func() {
		if rt.cancelCalls.Load() == 1 {
			close(enteredA)
			<-resumeA
		} else {
			close(enteredB)
			<-resumeB
		}
	}
	done := make(chan error, 1)
	go func() {
		_, err := k.SwitchSessionAccount(t.Context(), "s", "inv/acc2", model.SwitchAccountModeInterrupt, true, false)
		done <- err
	}()
	waitSwitchSignal(t, enteredA)
	// Drive the reducer and pending switch synchronously to control completion order.
	a.mu.Lock()
	Reduce(a.state, model.FactTurnCompleted{FactMeta: model.FactMeta{SID: "s"}, TurnID: "A", Outcome: "completed"}, k.clk.NowMs())
	a.mu.Unlock()
	k.executePendingAccountSwitch(a)
	a.mu.Lock()
	if a.state.Record.AccountID != "inv/acc2" || !SlotFree(a.state) {
		a.mu.Unlock()
		close(resumeA)
		t.Fatal("switch did not complete")
	}
	a.state.Foreground = ForegroundSlot{Kind: FGActive, TurnID: "B", Provenance: ProvenanceOurs}
	a.mu.Unlock()
	bDone := make(chan error, 1)
	go func() {
		_, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "B input", Mode: model.SubmitInputModeInterruptAndSend})
		bDone <- err
	}()
	waitSwitchSignal(t, enteredB)
	rev := k.proj.CurrentRev()
	close(resumeA)
	if err := waitSwitchSignal(t, done); err != nil {
		t.Error(err)
	}
	a.mu.Lock()
	if a.state.Foreground.Kind != FGCancelling || a.state.Foreground.TurnID != "B" || len(a.state.Queue.Items) != 1 || !a.state.Queue.Items[0].FlushOnIdle || k.proj.CurrentRev() != rev {
		t.Error("A changed B reservation", a.state.Foreground, a.state.Queue)
	}
	a.mu.Unlock()
	close(resumeB)
	err := waitSwitchSignal(t, bDone)
	a.mu.Lock()
	defer a.mu.Unlock()
	if err == nil || a.state.Foreground.Kind != FGActive || a.state.Foreground.TurnID != "B" || len(a.state.Queue.Items) != 0 {
		t.Fatal(err, a.state.Foreground, a.state.Queue)
	}
}

type switchWaitContext struct {
	context.Context
	waiting chan struct{}
}

func (c switchWaitContext) Done() <-chan struct{} {
	select {
	case c.waiting <- struct{}{}:
	default:
	}
	return c.Context.Done()
}

func TestSwitchWaitsForApprovalAfterTurnCompletion(t *testing.T) {
	k, a, rt := switchFixture(t)
	meta := model.FactMeta{SID: "s", OwnerAgentID: "inv", OwnerAccountID: rt.accID, OwnerNativeID: "s"}
	k.IngestFact(model.FactTurnStarted{FactMeta: meta, TurnID: "t", NativeTurnID: "t"})
	k.IngestFact(model.FactApprovalRequested{FactMeta: meta, Approval: model.Approval{ApprovalID: "ap", TurnID: "t", State: model.ApprovalStatePending, Version: 1}})
	written, resume := make(chan struct{}), make(chan struct{})
	base := &invFakeDriver{id: "inv", caps: model.Capabilities{AccountSwitchMode: model.AccountSwitchModeRebind}, rt: rt}
	k.accounts.Pool().RegisterDriver(&delayedSendDriver{base, written, resume})
	decision := make(chan bool, 1)
	go func() {
		ap, conflict, _, err := k.DecideApproval(t.Context(), model.ApprovalDecision{SessionID: "s", ApprovalID: "ap", ExpectedVersion: 1, Action: model.ApprovalActionApproveOnce}, "phone")
		decision <- err == nil && !conflict && ap.State == model.ApprovalStateApproved
	}()
	waitSwitchSignal(t, written)
	k.IngestFact(model.FactTurnCompleted{FactMeta: meta, TurnID: "t", Outcome: "completed"})
	ctx := switchWaitContext{t.Context(), make(chan struct{}, 1)}
	switched := make(chan error, 1)
	go func() {
		_, err := k.SwitchSessionAccount(ctx, "s", "inv/acc2", model.SwitchAccountModeAfterCurrent, false, false)
		switched <- err
	}()
	waitSwitchSignal(t, ctx.waiting)
	close(resume)
	if !waitSwitchSignal(t, decision) {
		t.Fatal("admitted approval did not commit")
	}
	if err := waitSwitchSignal(t, switched); err != nil {
		t.Fatal(err)
	}
	ap, err := k.st.GetApproval("ap")
	a.mu.Lock()
	defer a.mu.Unlock()
	if err != nil || ap.State != model.ApprovalStateApproved || ap.Version != 2 || ap.ResolvedBy != "phone" || a.state.Record.AccountID != "inv/acc2" {
		t.Fatal(ap, err, a.state.Record.AccountID)
	}
}
