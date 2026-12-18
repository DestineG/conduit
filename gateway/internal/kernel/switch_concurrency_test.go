package kernel

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func switchFixture(t *testing.T) (*Kernel, *SessionActor, *invFakeRuntime) {
	t.Helper()
	caps := model.Capabilities{SendMessage: true, Steer: true, AccountSwitchMode: model.AccountSwitchModeRebind}
	k, rt, _, _ := newInvariantKernel(t, caps)
	f := auditFact("s", rt.accID)
	f.Capabilities = &caps
	k.IngestFact(f)
	a, _ := k.getActor("s")
	return k, a, rt
}

func waitSwitchSignal[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(4 * time.Second):
		t.Fatal("interleaving timed out")
	}
	panic("unreachable")
}

func TestSwitchDeferredAuto(t *testing.T) {
	for _, scenario := range []string{"pending failure", "inflight failure", "success"} {
		t.Run(scenario, func(t *testing.T) {
			k, a, rt := switchFixture(t)
			entered, resume := make(chan struct{}), make(chan struct{})
			rt.createRPC = func(context.Context, driver.CreateSessionReq) (driver.CreateSessionResult, error) {
				close(entered)
				<-resume
				if scenario != "success" {
					return driver.CreateSessionResult{}, errors.New("rebind failed")
				}
				return driver.CreateSessionResult{NativeID: "new-B"}, nil
			}
			sent := make(chan driver.SendTurnReq, 2)
			rt.onSend = func(req driver.SendTurnReq) { sent <- req }
			done := make(chan error, 1)
			pending := scenario == "pending failure"
			if pending {
				a.mu.Lock()
				a.state.PendingAccountSwitch = &model.PendingAccountSwitch{TargetAccountID: "inv/acc2"}
				a.mu.Unlock()
			} else {
				go func() {
					_, err := k.SwitchSessionAccount(t.Context(), "s", "inv/acc2", model.SwitchAccountModeAfterCurrent, true, false)
					done <- err
				}()
				waitSwitchSignal(t, entered)
			}
			res, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "for B", Mode: model.SubmitInputModeAuto})
			if err != nil || res.Disposition != model.SubmitDispositionQueued {
				close(resume)
				t.Fatal(res, err)
			}
			close(resume)
			if pending {
				k.executePendingAccountSwitch(a)
			} else if err := waitSwitchSignal(t, done); (err == nil) != (scenario == "success") {
				t.Fatal(err)
			}
			if scenario == "success" {
				req := waitSwitchSignal(t, sent)
				if req.NativeID != "new-B" || req.Text != "for B" {
					t.Fatal(req)
				}
				return
			}
			k.tryDequeue("s")
			q, err := k.st.LoadQueueState("s")
			if err != nil || len(q.Items) != 1 || q.Items[0].State != model.QueueItemStateNeedsConfirm || rt.sendCalls.Load() != 0 {
				t.Fatal(q, err)
			}
			a.mu.Lock()
			blocked := !ShouldScheduleDequeue(a.state) && SlotFree(a.state) && a.state.Record.AccountID == rt.accID
			a.mu.Unlock()
			if !blocked {
				t.Fatal("failed switch allowed dispatch")
			}
			action := model.DispatchConfirmActionDiscard
			if pending {
				action = model.DispatchConfirmActionResend
			}
			if _, _, err := k.ResolveDispatchConfirmation("s", res.QueueItemID, action); err != nil {
				t.Fatal(err)
			}
			if pending && waitSwitchSignal(t, sent).NativeID != "s" {
				t.Fatal("confirmed send missed A")
			}
		})
	}
}

func TestPendingSwitchDuringSteerAcquisition(t *testing.T) {
	k, a, rt := switchFixture(t)
	d := &blockedOpenDriver{&invFakeDriver{id: "inv", rt: rt}, make(chan struct{}), make(chan struct{})}
	k.accounts.Pool().RegisterDriver(d)
	a.mu.Lock()
	a.state.Foreground = ForegroundSlot{Kind: FGActive, TurnID: "turn", NativeTurnID: "native", Provenance: ProvenanceOurs}
	a.mu.Unlock()
	done := make(chan error, 1)
	go func() {
		_, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "steer", Mode: model.SubmitInputModeSteer})
		done <- err
	}()
	waitSwitchSignal(t, d.entered)
	_, err := k.SwitchSessionAccount(t.Context(), "s", "inv/acc2", model.SwitchAccountModeAfterCurrent, false, false)
	close(d.resume)
	if err != nil || waitSwitchSignal(t, done) == nil || rt.steerCalls.Load() != 0 {
		t.Fatal("steer crossed switch", err)
	}
}

type delayedSendDriver struct {
	*invFakeDriver
	entered, resume chan struct{}
}
type delayedSendRuntime struct {
	*invFakeRuntime
	d *delayedSendDriver
}

func (d *delayedSendDriver) OpenRuntime(context.Context, driver.AccountEnv) (driver.Runtime, error) {
	return &delayedSendRuntime{d.rt, d}, nil
}
func (r *delayedSendRuntime) SendTurn(context.Context, driver.SendTurnReq) (string, error) {
	r.sendCalls.Add(1)
	close(r.d.entered)
	<-r.d.resume
	return "", model.NewError(model.ErrorCodeQuotaExhausted, "late quota")
}

func TestExpiredDispatchCannotCrossSwitch(t *testing.T) {
	for _, stage := range []string{"acquire", "send"} {
		t.Run(stage, func(t *testing.T) {
			k, a, rt := switchFixture(t)
			target, _ := k.st.GetAccount("inv/acc2")
			target.SwitchMode = model.AccountSwitchModeHot
			if err := k.st.UpsertAccount(target); err != nil {
				t.Fatal(err)
			}
			entered, resume := make(chan struct{}), make(chan struct{})
			base := &invFakeDriver{id: "inv", rt: rt}
			if stage == "acquire" {
				k.accounts.Pool().RegisterDriver(&blockedOpenDriver{base, entered, resume})
			} else {
				k.accounts.Pool().RegisterDriver(&delayedSendDriver{base, entered, resume})
			}
			a.mu.Lock()
			dr, err := k.beginDispatchLocked(a, dispatchSpec{Text: "old"}, k.clk.NowMs())
			a.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan struct{})
			go func() { defer close(done); k.dispatchTurnEffect(a, dr) }()
			waitSwitchSignal(t, entered)
			a.mu.Lock()
			CheckStartingTimeout(a.state, a.state.Foreground.DeadlineMs+1)
			a.mu.Unlock()
			if _, err := k.SwitchSessionAccount(t.Context(), "s", target.AccountID, model.SwitchAccountModeAfterCurrent, false, false); err != nil {
				close(resume)
				t.Fatal(err)
			}
			a.mu.Lock()
			next, err := k.beginDispatchLocked(a, dispatchSpec{Text: "new"}, k.clk.NowMs())
			count := len(a.state.Items)
			a.mu.Unlock()
			close(resume)
			waitSwitchSignal(t, done)
			a.mu.Lock()
			defer a.mu.Unlock()
			if err != nil || a.state.Record.AccountID != target.AccountID || a.state.Foreground.TurnID != next.TurnID || a.state.AccountBlocked || len(a.state.Items) != count || (stage == "acquire" && rt.sendCalls.Load() != 0) {
				t.Fatal("stale dispatch affected B", err)
			}
		})
	}
}

func TestIdleCompletionPreservesPortCheck(t *testing.T) {
	k, a, _ := switchFixture(t)
	a.mu.Lock()
	a.state.PortPendingCheck = true
	a.mu.Unlock()
	k.IngestFact(model.FactTurnCompleted{FactMeta: model.FactMeta{SID: "s"}, TurnID: "old", Outcome: "completed"})
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.state.PortPendingCheck {
		t.Fatal("idle completion consumed PORT check")
	}
}

func TestPortCompletionReservation(t *testing.T) {
	k, a, rt := switchFixture(t)
	entered, resume := make(chan struct{}), make(chan struct{})
	rt.onCreate = func(driver.CreateSessionReq) driver.CreateSessionResult {
		close(entered)
		<-resume
		return driver.CreateSessionResult{NativeID: "rebound"}
	}
	a.mu.Lock()
	a.state.Foreground = ForegroundSlot{Kind: FGActive, TurnID: "live"}
	a.state.PortPendingCheck = true
	a.mu.Unlock()
	tc := model.FactTurnCompleted{FactMeta: model.FactMeta{SID: "s"}, TurnID: "stale", Outcome: "failed", ErrorClass: "scope"}
	k.IngestFact(tc)
	a.mu.Lock()
	intact := a.state.PortPendingCheck && !a.state.SwitchInFlight
	a.mu.Unlock()
	if !intact {
		t.Fatal("stale completion consumed PORT check")
	}
	tc.TurnID = "live"
	k.IngestFact(tc)
	a.mu.Lock()
	r := a.portReservation
	reserved := r != nil && a.state.SwitchInFlight && !a.state.PortPendingCheck && SlotFree(a.state)
	a.mu.Unlock()
	if !reserved {
		close(resume)
		t.Fatal("missing synchronous reservation")
	}
	waitSwitchSignal(t, entered)
	_, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeDispatchNow, Text: "race"})
	if err == nil {
		close(resume)
		t.Fatal("send overtook downgrade")
	}
	close(resume)
	for deadline := time.Now().Add(4 * time.Second); ; {
		a.mu.Lock()
		done := !a.state.SwitchInFlight && a.state.Record.NativeID == "rebound"
		a.mu.Unlock()
		if done {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("downgrade did not finish")
		}
		time.Sleep(time.Millisecond)
	}
	rt.onCreate = func(driver.CreateSessionReq) driver.CreateSessionResult {
		return driver.CreateSessionResult{NativeID: "winner"}
	}
	if _, err := k.SwitchSessionAccount(t.Context(), "s", "inv/acc2", model.SwitchAccountModeAfterCurrent, false, false); err != nil {
		t.Fatal(err)
	}
	rt.onCreate = func(driver.CreateSessionReq) driver.CreateSessionResult {
		t.Fatal("stale reservation reached create")
		return driver.CreateSessionResult{}
	}
	k.downgradePortToRebind(a, r)
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.state.Record.AccountID != "inv/acc2" || a.state.Record.NativeID != "winner" || a.state.SwitchInFlight {
		t.Fatal("stale reservation changed winner")
	}
}
