package kernel

import (
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// Pull a queued item, then submit the exact adopted draft without any edit.
func TestS4R13ExactPull(t *testing.T) {
	for _, route := range []string{"interrupt", "dispatch-first", "enqueue-control", "stale-control"} {
		t.Run(route, func(t *testing.T) {
			k, rt, _, st := newInvariantKernel(t, s4r9Caps())
			f, en := s4r6Enqueue(t, k, rt)
			_, draft, _, err := k.PullQueueItemToDraft("s", en.QueueItemID, "phone", 0)
			if err != nil || draft.Text != "original" || draft.LastPullRev != draft.Rev {
				t.Fatal(draft, err)
			}
			p := SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeInterruptAndSend, DeviceID: "phone", Text: draft.Text, BaseDraftRev: draft.Rev, ClearDraft: true}
			if route == "enqueue-control" {
				p.Mode = model.SubmitInputModeEnqueue
			}
			if route == "stale-control" {
				p.BaseDraftRev = 0
			}
			sent := make(chan driver.SendTurnReq, 1)
			rt.onSend = func(req driver.SendTurnReq) { sent <- req }
			complete := func() {
				k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native", Outcome: "completed"})
			}
			if route == "dispatch-first" {
				rt.onCancelHook = func() {
					complete()
					waitSignal(t, sent)
				}
			}
			out, err := k.SubmitInput(t.Context(), p)
			if err != nil {
				t.Fatal(err)
			}
			if route == "interrupt" {
				complete()
				waitSignal(t, sent)
			}
			if (route == "interrupt" || route == "dispatch-first") && rt.sendCalls.Load() != 1 {
				t.Fatalf("sent %d times", rt.sendCalls.Load())
			}
			saved, err := st.GetDraft("s")
			if err != nil {
				t.Fatal(err)
			}
			want := draft.Rev + 1
			text := ""
			if route == "stale-control" {
				want = draft.Rev
				text = draft.Text
			}
			if route == "interrupt" {
				// Mobile resets the local base to zero on submit.
				next, _, e := k.PutDraft("s", "phone", "new message", nil, 0)
				if e != nil {
					t.Fatal(e)
				}
				if next.Text != "new message" {
					t.Errorf("new draft merged with sent text: %q", next.Text)
				}
			}
			if out.Draft.Text != text || out.Draft.Rev != want || saved.Rev != want || saved.Text != text {
				t.Fatalf("accepted rev=%d disposition=%v sends=%d, response draft=%q rev=%d, disk draft=%q rev=%d, want %q rev=%d", p.BaseDraftRev, out.Disposition, rt.sendCalls.Load(), out.Draft.Text, out.Draft.Rev, saved.Text, saved.Rev, text, want)
			}
		})
	}
}

// An interrupt dispatches, delivery becomes uncertain and the user explicitly
// confirms a resend while another turn is busy. A later stop has its own
// result. The earlier caller still owns a committed receipt.
func TestS4R13ConfirmedRetry(t *testing.T) {
	for _, route := range []string{"reject-second", "no-second", "second-accepted", "retry-pre-effect", "pre-effect-control"} {
		t.Run(route, func(t *testing.T) {
			k, rt, clk, st := newInvariantKernel(t, s4r9Caps())
			f, _ := s4r6Enqueue(t, k, rt)
			d, _, err := k.PutDraft("s", "phone", "resume", nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			a, _ := k.getActor("s")
			sub := a.Subscribe("observe")
			defer a.Unsubscribe(sub.ID)
			sent := make(chan driver.SendTurnReq, 2)
			rt.onSend = func(req driver.SendTurnReq) { sent <- req }
			rt.failCancel.Store(true)
			rt.sendErr = &model.DomainError{Code: model.ErrorCodeAgentUnavailable, AmbiguousDelivery: route != "pre-effect-control", PreEffect: route == "pre-effect-control"}
			var firstID, id string
			waitFinished := func(turn string) {
				for {
					ev := waitSignal(t, sub.Ch)
					if ev.Kind == model.EventTurnCompleted && ev.TurnID == turn {
						break
					}
				}
				// The event may be published before SQLite commits under the actor lock.
				a.mu.Lock()
				a.mu.Unlock()
			}
			rt.onCancelHook = func() {
				if rt.cancelCalls.Load() != 1 {
					return
				}
				k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native", Outcome: "completed"})
				firstID = waitSignal(t, sent).TurnID
				waitFinished(firstID)
				rt.sendErr = nil
				q, e := st.LoadQueueState("s")
				if e != nil || !q.Paused || len(q.Items) != 2 || q.Items[0].Text != d.Text {
					t.Fatal(e, q)
				}
				id = q.Items[0].ItemID
				if route == "retry-pre-effect" {
					rt.sendErr = &model.DomainError{Code: model.ErrorCodeAgentUnavailable, PreEffect: true}
					if _, _, err := k.ResolveDispatchConfirmation("s", id, model.DispatchConfirmActionResend); err != nil {
						t.Fatal(err)
					}
					retry := waitSignal(t, sent)
					if retry.TurnID == firstID || retry.Text != d.Text {
						t.Fatal(retry)
					}
					waitFinished(retry.TurnID)
					rt.sendErr = nil
				}
				k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "other", NativeTurnID: "next"})
				if route == "pre-effect-control" || route == "retry-pre-effect" {
					q, _, e = k.SetQueuePaused("s", false, "")
				} else {
					if q.Items[0].State != model.QueueItemStateNeedsConfirm {
						t.Fatal(q)
					}
					q, _, e = k.ResolveDispatchConfirmation("s", id, model.DispatchConfirmActionResend)
				}
				if e != nil || q.Paused || len(q.Items) != 2 || q.Items[0].State != model.QueueItemStateQueued {
					t.Fatal(q, e)
				}
				if route != "no-second" {
					rt.failCancel.Store(route != "second-accepted")
					_, e = s4r9Interrupt(t, k, id, SubmitInputParams{})
					if (e == nil) != (route == "second-accepted") {
						t.Fatal(e)
					}
					rt.failCancel.Store(true)
				}
			}
			out, first := s4r9Interrupt(t, k, "", SubmitInputParams{Text: d.Text, ClearDraft: true, BaseDraftRev: d.Rev, DeviceID: "phone"})
			q, e := st.LoadQueueState("s")
			if e != nil || q.Paused || len(q.Items) != 2 || q.Items[0].ItemID != id {
				t.Fatal(e, q)
			}
			saved, e := st.GetDraft("s")
			if e != nil || saved.Text != "" || saved.Rev != d.Rev+1 {
				t.Fatal(e, saved)
			}
			k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "other", NativeTurnID: "next", Outcome: "completed"})
			clk.Advance(time.Second)
			k.tryDequeue("s")
			second := waitSignal(t, sent)
			if second.Text != d.Text || second.TurnID == firstID {
				t.Fatal(second)
			}
			if first != nil {
				t.Fatalf("first caller got %v after reservation %s, draft cleared and confirmed item %s still sent as %s", first, firstID, id, second.TurnID)
			}
			if out.Disposition != model.SubmitDispositionQueued || out.QueueItemID != id || out.TurnID != "" {
				t.Fatalf("expected committed queue receipt for %s, got %+v", id, out)
			}
			s4r11CheckRetired(t, k)
		})
	}
}

// An identical save can race with runtime acquisition, before SteerTurn.
func TestS4R13DraftDuringOpen(t *testing.T) {
	caps := s4r9Caps()
	caps.Steer = true
	k, rt, _, st := newInvariantKernel(t, caps)
	d := &blockedOpenDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, make(chan struct{}), make(chan struct{})}
	k.agents.RegisterDriver(d)
	f := auditFact("s", rt.accID)
	k.IngestFact(f)
	k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native"})
	p := SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeSteer, DeviceID: "phone", Text: "again", ClearDraft: true}
	type result struct {
		out *SubmitInputResult
		err error
	}
	done := make(chan result, 1)
	go func() {
		out, err := k.SubmitInput(t.Context(), p)
		done <- result{out, err}
	}()
	waitSignal(t, d.entered)
	fresh, _, err := k.PutDraft("s", p.DeviceID, p.Text, nil, 0)
	close(d.resume)
	if err != nil {
		t.Fatal(err)
	}
	got := waitSignal(t, done)
	if got.err != nil || got.out.Disposition != model.SubmitDispositionSteered || got.out.Draft.Rev != fresh.Rev || got.out.Draft.Text != p.Text {
		t.Fatal(got.out, got.err)
	}
	if saved, err := st.GetDraft("s"); err != nil || saved.Rev != fresh.Rev || saved.Text != p.Text {
		t.Fatal(saved, err)
	}
}

// Accept an interrupt, save a new copy of the earlier text, then finish an older RPC.
func TestS4R13LateClear(t *testing.T) {
	for _, route := range []string{"auto", "explicit", "downgrade", "answer", "different-control", "no-edit-control"} {
		t.Run(route, func(t *testing.T) {
			caps := s4r9Caps()
			caps.Steer = true
			caps.InteractiveInput = model.InputCapabilityNativeRPC
			k, rt, _, st := newInvariantKernel(t, caps)
			f := auditFact("s", rt.accID)
			k.IngestFact(f)
			k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native"})
			d, _, err := k.PutDraft("s", "phone", "follow up", nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			want := model.SessionDraft{Rev: d.Rev + 1}
			between := func() error {
				if route == "no-edit-control" {
					return nil
				}
				edit, _, err := k.PutDraft("s", "phone", "interrupt", nil, d.Rev)
				if err != nil {
					t.Fatal(err)
				}
				accepted, err := s4r9Interrupt(t, k, "", SubmitInputParams{Text: edit.Text, DeviceID: "phone", BaseDraftRev: edit.Rev, ClearDraft: true})
				if err != nil || accepted.Draft.Text != "" || accepted.Draft.Rev != edit.Rev+1 {
					t.Fatal(accepted, err)
				}
				text := d.Text
				if route == "different-control" {
					text = "newer"
				}
				want, _, err = k.PutDraft("s", "phone", text, nil, accepted.Draft.Rev)
				if err != nil || want.Text != text {
					t.Fatal(want, err)
				}
				if route == "downgrade" {
					return model.NewError(model.ErrorCodeConflict, "turn has ended")
				}
				return nil
			}
			if route == "answer" {
				in := model.PendingInput{RequestID: "input", TurnID: "turn", Source: model.InputSourceLiveRPC, ReplyMode: model.InputReplyModeText, Generation: 1}
				k.IngestFact(model.FactInputRequested{FactMeta: f.FactMeta, RequestID: in.RequestID, TurnID: in.TurnID, Input: in})
				rt.onRespond = func() error {
					k.IngestFact(model.FactInputResolved{FactMeta: f.FactMeta, RequestID: in.RequestID, Generation: in.Generation})
					return between()
				}
			} else {
				k.agents.RegisterDriver(&editingDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, between})
			}
			mode := model.SubmitInputModeAuto
			if route == "explicit" {
				mode = model.SubmitInputModeSteer
			}
			out, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: d.Text, DeviceID: "phone", Mode: mode, BaseDraftRev: d.Rev, ClearDraft: true})
			if err != nil || out.Downgraded != (route == "downgrade") {
				t.Fatal(out, err)
			}
			if route == "answer" && out.Disposition != model.SubmitDispositionInputAnswered {
				t.Fatal(out)
			}
			saved, err := st.GetDraft("s")
			if err != nil {
				t.Fatal(err)
			}
			if saved.Rev != want.Rev || saved.Text != want.Text || out.Draft.Text != want.Text || out.Draft.Rev != want.Rev {
				t.Fatalf("late result for rev %d, disposition=%v, response=%q rev=%d, disk=%q rev=%d, want %q rev=%d", d.Rev, out.Disposition, out.Draft.Text, out.Draft.Rev, saved.Text, saved.Rev, want.Text, want.Rev)
			}
		})
	}
}
