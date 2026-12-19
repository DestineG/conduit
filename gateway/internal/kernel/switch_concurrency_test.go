package kernel

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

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
			saved, saveErr := k.st.LoadQueueState("s")
			if saveErr != nil || len(saved.Items) != 1 || saved.Items[0].State != model.QueueItemStateNeedsConfirm {
				close(resume)
				t.Fatal(saved, saveErr)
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

func TestSwitchDeferredRestart(t *testing.T) {
	for _, pending := range []bool{true, false} {
		caps := model.Capabilities{SendMessage: true, AccountSwitchMode: model.AccountSwitchModeRebind}
		path := filepath.Join(t.TempDir(), "restart.db")
		k, rt, _, st := invariantKernelAt(t, caps, path)
		f := auditFact("s", rt.accID)
		f.Capabilities = &caps
		k.IngestFact(f)
		a, _ := k.getActor("s")
		a.mu.Lock()
		if pending {
			a.state.PendingAccountSwitch = &model.PendingAccountSwitch{TargetAccountID: "inv/acc2"}
		} else {
			a.state.SwitchInFlight = true
		}
		a.mu.Unlock()
		sub, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeAuto, Text: "for B"})
		if err != nil {
			t.Fatal(err)
		}
		k.Close()
		if err := st.Close(); err != nil {
			t.Fatal(err)
		}
		next, runtime, _, _ := invariantKernelAt(t, caps, path)
		if err := next.Bootstrap(t.Context()); err != nil {
			t.Fatal(err)
		}
		next.tryDequeue("s")
		restored, ok := next.getActor("s")
		if !ok {
			t.Fatal("missing session")
		}
		restored.mu.Lock()
		state := restored.state
		safe := state.Record.AccountID == rt.accID && len(state.Queue.Items) == 1 && state.Queue.Items[0].ItemID == sub.QueueItemID && state.Queue.Items[0].State == model.QueueItemStateNeedsConfirm && !ShouldScheduleDequeue(state) && SlotFree(state)
		restored.mu.Unlock()
		if !safe || runtime.sendCalls.Load() != 0 {
			t.Fatal("restart dispatched deferred input on A")
		}
	}
}

func TestExternalActivityDuringAcquire(t *testing.T) {
	meta := model.FactMeta{SID: "s"}
	for name, fact := range map[string]model.Fact{
		"busy":   model.FactActivityObserved{FactMeta: meta, State: model.ActivityBusy},
		"output": model.FactItemUpsert{FactMeta: meta, Item: model.Item{ItemID: "external", TurnID: "desktop", Kind: model.ItemKindMarkdown, Text: "desktop"}},
		"delta":  model.FactItemDelta{FactMeta: meta, ItemID: "external", Kind: model.ItemKindMarkdown, TextDelta: "desktop"},
	} {
		t.Run(name, func(t *testing.T) {
			k, a, rt := switchFixture(t)
			d := &blockedOpenDriver{&invFakeDriver{id: "inv", rt: rt}, make(chan struct{}), make(chan struct{})}
			k.accounts.Pool().RegisterDriver(d)
			sent := make(chan driver.SendTurnReq, 1)
			rt.onSend = func(req driver.SendTurnReq) {
				k.IngestFact(synchronousEvidence(fact, req.TurnID))
				sent <- req
			}
			a.mu.Lock()
			a.onSettle = nil
			a.state.Queue.Items = []model.QueueItem{{ItemID: "q", SessionID: "s", Text: "preserve", State: model.QueueItemStateQueued}}
			dr, err := k.beginDispatchLocked(a, dispatchSpec{QueueItemID: "q"}, k.clk.NowMs())
			a.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan struct{})
			go func() { defer close(done); k.dispatchTurnEffect(a, dr) }()
			waitSwitchSignal(t, d.entered)
			k.IngestFact(fact)
			close(d.resume)
			waitSwitchSignal(t, done)
			q, err := k.st.LoadQueueState("s")
			if err != nil || len(q.Items) != 1 || q.Items[0].State != model.QueueItemStateQueued || q.Items[0].ItemID != "q" || rt.sendCalls.Load() != 0 {
				t.Fatal(q, err)
			}
			a.mu.Lock()
			external := a.state.Foreground.Provenance == ProvenanceObserved && a.state.Foreground.Kind == FGActive
			a.mu.Unlock()
			if !external {
				t.Fatal("missing external turn")
			}
			if name == "output" {
				k.IngestFact(model.FactTurnCompleted{FactMeta: meta, TurnID: "desktop", Outcome: "completed"})
			} else {
				k.IngestFact(model.FactActivityObserved{FactMeta: meta, State: model.ActivityIdle})
			}
			a.mu.Lock()
			a.state.SettleUntilMs = 0
			a.mu.Unlock()
			k.tryDequeue("s")
			req := waitSwitchSignal(t, sent)
			if req.Text != "preserve" || req.TurnID == dr.TurnID || rt.sendCalls.Load() != 1 {
				t.Fatal(req)
			}
			a.mu.Lock()
			defer a.mu.Unlock()
			users := 0
			for _, it := range a.state.Items {
				if it.Kind == model.ItemKindUserMessage {
					users++
				}
			}
			if users != 1 {
				t.Fatal("retry duplicated user input", users)
			}
			if a.state.Foreground.Provenance != ProvenanceOurs || a.state.Foreground.Kind != FGActive {
				t.Fatal("synchronous evidence lost")
			}
		})
	}
}

func TestDeletedDuringRebindFailure(t *testing.T) {
	for _, name := range []string{"immediate", "pending", "revived"} {
		t.Run(name, func(t *testing.T) {
			k, a, rt := switchFixture(t)
			entered, resume, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
			rt.createRPC = func(context.Context, driver.CreateSessionReq) (driver.CreateSessionResult, error) {
				close(entered)
				<-resume
				return driver.CreateSessionResult{}, errors.New("failed")
			}
			go func() {
				defer close(done)
				if name == "pending" {
					a.mu.Lock()
					a.state.PendingAccountSwitch = &model.PendingAccountSwitch{TargetAccountID: "inv/acc2"}
					a.mu.Unlock()
					k.executePendingAccountSwitch(a)
				} else {
					_, _ = k.SwitchSessionAccount(t.Context(), "s", "inv/acc2", model.SwitchAccountModeAfterCurrent, true, false)
				}
			}()
			waitSwitchSignal(t, entered)
			if _, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "for B", Mode: model.SubmitInputModeAuto}); err != nil {
				close(resume)
				t.Fatal(err)
			}
			wantRows := 0
			if name == "revived" {
				a.mu.Lock()
				if !k.detachSessionAndUnlock("s", k.clk.NowMs(), a) {
					close(resume)
					t.Fatal("detach")
				}
				f := auditFact("s", rt.accID)
				f.AllowRevive = true
				k.IngestFact(f)
				fresh, ok := k.getActor("s")
				if !ok || fresh == a {
					close(resume)
					t.Fatal("revival failed")
				}
				if _, _, err := k.SetQueuePaused("s", true, "revived"); err != nil {
					close(resume)
					t.Fatal(err)
				}
				wantRows = 1
			} else if _, _, err := k.DeleteSession(t.Context(), "s", true); err != nil {
				close(resume)
				t.Fatal(err)
			}
			before, err := k.st.LoadQueueState("s")
			if err != nil {
				close(resume)
				t.Fatal(err)
			}
			rev := k.proj.CurrentRev()
			a.mu.Lock()
			seq := a.state.Record.HeadSeq
			a.mu.Unlock()
			close(resume)
			waitSwitchSignal(t, done)
			after, err := k.st.LoadQueueState("s")
			if err != nil || !reflect.DeepEqual(before, after) || k.proj.CurrentRev() != rev || len(k.proj.Snapshot(false).Sessions) != wantRows {
				t.Fatal("retired actor published stale state", after, err)
			}
			a.mu.Lock()
			defer a.mu.Unlock()
			if a.state.SwitchInFlight || a.state.Record.HeadSeq != seq || a.settleTimer != nil {
				t.Fatal("retired actor emitted events or scheduled dequeue")
			}
		})
	}
}

func TestSwitchPromotesOnlyUntouchedDeferredInput(t *testing.T) {
	k, a, rt := switchFixture(t)
	rt.onCreate = func(driver.CreateSessionReq) driver.CreateSessionResult {
		return driver.CreateSessionResult{NativeID: "new-B"}
	}
	if _, _, err := k.SetQueuePaused("s", true, "manual"); err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	a.state.PendingAccountSwitch = &model.PendingAccountSwitch{TargetAccountID: "inv/acc2"}
	a.mu.Unlock()
	submit := func(text string) string {
		res, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeAuto, Text: text})
		if err != nil {
			t.Fatal(err)
		}
		return res.QueueItemID
	}
	keep, edit, discard := submit("keep"), submit("edit"), submit("discard")
	if _, _, err := k.ResolveDispatchConfirmation("s", keep, model.DispatchConfirmActionResend); err == nil {
		t.Fatal("confirmation bypassed switch")
	}
	if _, _, err := k.EditQueueItem("s", edit, 0, "changed", nil, model.QueueConfigModeInherit, nil, ""); err != nil {
		t.Fatal(err)
	}
	if _, _, err := k.ResolveDispatchConfirmation("s", discard, model.DispatchConfirmActionDiscard); err != nil {
		t.Fatal(err)
	}
	k.executePendingAccountSwitch(a)
	q, err := k.st.LoadQueueState("s")
	if err != nil || len(q.Items) != 2 || q.Items[0].ItemID != keep || q.Items[0].State != model.QueueItemStateQueued || q.Items[1].ItemID != edit || q.Items[1].State != model.QueueItemStateNeedsConfirm || q.Items[1].Text != "changed" {
		t.Fatal(q, err)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.state.Record.AccountID != "inv/acc2" || len(a.switchDeferred) != 0 || a.state.Queue.Version != q.Version || a.state.Queue.Items[0].State != model.QueueItemStateQueued || rt.sendCalls.Load() != 0 {
		t.Fatal("unexpected switch result")
	}
}

func TestSwitchTargetReplacement(t *testing.T) {
	for _, stage := range []string{"running", "idle gap"} {
		t.Run(stage, func(t *testing.T) {
			k, a, rt := switchFixture(t)
			target, err := k.st.GetAccount("inv/acc2")
			if err != nil {
				t.Fatal(err)
			}
			target.AccountID = "inv/acc3"
			target.SwitchMode = model.AccountSwitchModeHot
			if err := k.st.UpsertAccount(target); err != nil {
				t.Fatal(err)
			}
			a.mu.Lock()
			a.state.Foreground = ForegroundSlot{Kind: FGActive, TurnID: "current"}
			a.mu.Unlock()
			request := func(id string) {
				t.Helper()
				if _, err := k.SwitchSessionAccount(t.Context(), "s", id, model.SwitchAccountModeAfterCurrent, false, false); err != nil {
					t.Fatal(err)
				}
			}
			idle := func() { a.mu.Lock(); a.state.Foreground = ForegroundSlot{Kind: FGNone}; a.mu.Unlock() }
			request("inv/acc2")
			if stage == "idle gap" {
				idle()
			}
			res, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "for B", Mode: model.SubmitInputModeAuto})
			if err != nil {
				t.Fatal(err)
			}
			request(target.AccountID)
			if stage == "running" {
				idle()
				k.executePendingAccountSwitch(a)
			}
			k.tryDequeue("s")
			q, err := k.st.LoadQueueState("s")
			a.mu.Lock()
			defer a.mu.Unlock()
			if err != nil || len(q.Items) != 1 || q.Items[0].ItemID != res.QueueItemID || q.Items[0].State != model.QueueItemStateNeedsConfirm || len(a.switchDeferred) != 0 || a.state.Record.AccountID != target.AccountID || rt.sendCalls.Load() != 0 {
				t.Fatal(q, err)
			}
		})
	}
}

func TestSwitchDuringDispatchAcquire(t *testing.T) {
	for _, stage := range []string{"direct", "queued", "timeout"} {
		t.Run(stage, func(t *testing.T) {
			k, a, rt := switchFixture(t)
			target, err := k.st.GetAccount("inv/acc2")
			if err != nil {
				t.Fatal(err)
			}
			target.SwitchMode = model.AccountSwitchModeHot
			if err := k.st.UpsertAccount(target); err != nil {
				t.Fatal(err)
			}
			d := &blockedOpenDriver{&invFakeDriver{id: "inv", rt: rt}, make(chan struct{}), make(chan struct{})}
			k.accounts.Pool().RegisterDriver(d)
			a.mu.Lock()
			spec := dispatchSpec{Text: "keep"}
			if stage == "queued" {
				spec.QueueItemID = "existing"
				a.state.Queue.Items = []model.QueueItem{{ItemID: "existing", SessionID: "s", Text: "keep", State: model.QueueItemStateQueued}}
			}
			dr, err := k.beginDispatchLocked(a, spec, k.clk.NowMs())
			fg := a.state.Foreground
			a.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan struct{})
			go func() { defer close(done); k.dispatchTurnEffect(a, dr) }()
			waitSwitchSignal(t, d.entered)
			// Only A should block. Idle on B can trigger a quota refresh.
			k.accounts.Pool().RegisterDriver(&invFakeDriver{id: "inv", rt: rt})
			want := rt.accID
			if stage == "timeout" {
				k.reapLeases(fg.DeadlineMs + 1)
			} else {
				want = target.AccountID
				if _, err := k.SwitchSessionAccount(t.Context(), "s", want, model.SwitchAccountModeAfterCurrent, true, false); err != nil {
					close(d.resume)
					t.Fatal(err)
				}
				q, err := k.st.LoadQueueState("s")
				a.mu.Lock()
				ready := SlotFree(a.state) && a.state.Record.AccountID == want && a.state.PendingAccountSwitch == nil
				a.mu.Unlock()
				if !ready || err != nil || len(q.Items) != 1 || q.Items[0].State != model.QueueItemStateNeedsConfirm {
					close(d.resume)
					t.Fatal("switch waited for runtime acquisition", ready, q, err)
				}
				meta := model.FactMeta{SID: "s"}
				k.IngestFact(model.FactActivityObserved{FactMeta: meta, State: model.ActivityBusy})
				a.mu.Lock()
				busy := a.state.Foreground.Kind == FGActive && len(a.state.Queue.Items) == 1 && a.state.Queue.Items[0].State == model.QueueItemStateNeedsConfirm
				a.mu.Unlock()
				if !busy {
					close(d.resume)
					t.Fatal("busy preempted confirmation")
				}
				k.IngestFact(model.FactActivityObserved{FactMeta: meta, State: model.ActivityIdle})
			}
			close(d.resume)
			waitSwitchSignal(t, done)
			q, err := k.st.LoadQueueState("s")
			a.mu.Lock()
			defer a.mu.Unlock()
			if err != nil || len(q.Items) != 1 || q.Items[0].Text != "keep" || q.Items[0].State != model.QueueItemStateNeedsConfirm || "usr_"+q.Items[0].ItemID != fg.UserItemID || len(a.state.Queue.Items) != 1 || ShouldScheduleDequeue(a.state) || !SlotFree(a.state) || a.state.Record.AccountID != want || rt.sendCalls.Load() != 0 {
				t.Fatal(q, err, a.state.Foreground, a.state.Record.AccountID)
			}
		})
	}
}

func TestCapturedAccountStatusAfterRetirement(t *testing.T) {
	for _, action := range []string{"delete", "detach"} {
		t.Run(action, func(t *testing.T) {
			k, a, rt := switchFixture(t)
			captured := []*SessionActor{a}
			a.mu.Lock()
			a.state.Foreground = ForegroundSlot{Kind: FGActive, TurnID: "current"}
			a.mu.Unlock()
			if _, err := k.SwitchSessionAccount(t.Context(), "s", "inv/acc2", model.SwitchAccountModeAfterCurrent, false, false); err != nil {
				t.Fatal(err)
			}
			if action == "delete" {
				if _, _, err := k.DeleteSession(t.Context(), "s", true); err != nil {
					t.Fatal(err)
				}
			} else {
				a.mu.Lock()
				if !k.detachSessionAndUnlock("s", k.clk.NowMs(), a) {
					t.Fatal("detach")
				}
			}
			rev := k.proj.CurrentRev()
			k.applyAccountStatus(captured, model.FactAccountStatusChanged{AccountID: rt.accID, State: model.AccountStateLoggedOut}, k.clk.NowMs(), true, "stale", true)
			k.executePendingAccountSwitch(a)
			a.mu.Lock()
			defer a.mu.Unlock()
			if a.state.AccountBlocked || a.state.AccountLabel == "stale" || k.proj.CurrentRev() != rev || len(k.proj.Snapshot(false).Sessions) != 0 {
				t.Fatal("retired session republished")
			}
		})
	}
}

func TestInterruptFailureAfterDelete(t *testing.T) {
	k, a, rt := switchFixture(t)
	a.mu.Lock()
	a.state.Record.Capabilities.Interrupt = model.InterruptCapabilityGracefulRPC
	a.state.Foreground = ForegroundSlot{Kind: FGActive, TurnID: "turn", Provenance: ProvenanceOurs}
	a.mu.Unlock()
	entered, resume := make(chan struct{}), make(chan struct{})
	rt.onCancelHook = func() { close(entered); <-resume }
	rt.failCancel.Store(true)
	done := make(chan error, 1)
	go func() {
		_, err := k.SwitchSessionAccount(t.Context(), "s", "inv/acc2", model.SwitchAccountModeInterrupt, false, false)
		done <- err
	}()
	waitSwitchSignal(t, entered)
	_, _, err := k.DeleteSession(t.Context(), "s", true)
	rev := k.proj.CurrentRev()
	close(resume)
	if switchErr := waitSwitchSignal(t, done); err != nil || switchErr != nil {
		t.Fatal(err, switchErr)
	}
	if k.proj.CurrentRev() != rev || len(k.proj.Snapshot(false).Sessions) != 0 {
		t.Fatal("rollback republished deleted session")
	}
}

func TestPendingSwitchWhilePoolChecksBusy(t *testing.T) {
	k, a, _ := switchFixture(t)
	a.mu.Lock()
	a.state.Foreground = ForegroundSlot{Kind: FGActive, TurnID: "turn"}
	a.mu.Unlock()
	pool := k.accounts.Pool()
	acquire := func(id string) error {
		_, err := pool.Acquire(t.Context(), driver.AccountEnv{AgentID: "inv", AccountID: id})
		return err
	}
	for _, id := range []string{"a", "b", "c", "d"} {
		if err := acquire(id); err != nil {
			t.Fatal(err)
		}
	}
	entered, resume := make(chan struct{}), make(chan struct{})
	// Eviction holds pool.mu. A pending switch must finish before the checker takes actor.mu.
	first := true
	aborted := false
	pool.SetBusyChecker(func(string) bool {
		if first {
			first = false
			close(entered)
			_, aborted = <-resume
		}
		if aborted {
			return true
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		return !SlotFree(a.state)
	})
	evicted, switched := make(chan error, 1), make(chan error, 1)
	go func() { evicted <- acquire("e") }()
	waitSwitchSignal(t, entered)
	go func() {
		_, err := k.SwitchSessionAccount(t.Context(), "s", "inv/acc2", model.SwitchAccountModeAfterCurrent, false, false)
		switched <- err
	}()
	select {
	case err := <-switched:
		close(resume)
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(4 * time.Second):
		resume <- struct{}{}
		t.Fatal("pending switch waited for pool lock")
	}
	if err := waitSwitchSignal(t, evicted); err != nil {
		t.Fatal(err)
	}
}
