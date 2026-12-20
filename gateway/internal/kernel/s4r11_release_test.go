package kernel

import (
	"context"
	"path/filepath"
	"sync"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func s4r11CheckRetired(t *testing.T, k *Kernel) {
	t.Helper()
	a, _ := k.getActor("s")
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.state.receipts)+len(a.state.cancels)+len(a.state.steering) != 0 {
		t.Fatalf("retained receipts %v, cancels %v, steers %v", a.state.receipts, a.state.cancels, a.state.steering)
	}
}

func TestS4R11RejectedInsertion(t *testing.T) {
	for _, route := range []string{"steer", "steer-first", "interrupt", "interrupt-first", "interrupt-first-idle", "timeout", "rollback-error"} {
		t.Run(route, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "live.db")
			caps := s4r9Caps()
			caps.Steer = true
			k, rt, _, st := invariantKernelAt(t, caps, path)
			f, _ := s4r6Enqueue(t, k, rt)
			if _, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeEnqueue, Text: "tail"}); err != nil {
				t.Fatal(err)
			}
			d, _, err := k.PutDraft("s", "phone", "once", nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			entered, release := make(chan struct{}), make(chan struct{})
			resume := sync.OnceFunc(func() { close(release) })
			defer resume()
			block := func() { close(entered); <-release }
			k.agents.RegisterDriver(&editingDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, func() error {
				block()
				if route == "timeout" {
					return context.DeadlineExceeded
				}
				return model.NewError(model.ErrorCodeConflict, "steer rejected")
			}})
			rt.failCancel.Store(true)
			peerFirst := route == "interrupt-first" || route == "interrupt-first-idle" || route == "steer-first"
			done := make(chan error, 1)
			var peerErr error
			rt.onCancelHook = func() {
				if rt.cancelCalls.Load() == 2 {
					block()
					return
				}
				id := s4r10NextTurn(t, k, f)
				mode := model.SubmitInputModeSteer
				if route == "interrupt" || route == "interrupt-first" || route == "interrupt-first-idle" {
					mode = model.SubmitInputModeInterruptAndSend
				}
				go func() {
					_, _, _, _, err := k.FlushQueueItem(t.Context(), "s", id, mode)
					done <- err
				}()
				waitSignal(t, entered)
				if peerFirst {
					resume()
					peerErr = waitSignal(t, done)
					if route == "interrupt-first-idle" {
						k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "other", NativeTurnID: "next", Outcome: "completed"})
					}
				}
			}
			_, first := s4r9Interrupt(t, k, "", SubmitInputParams{Text: d.Text, DeviceID: "phone", ClearDraft: true, BaseDraftRev: d.Rev})
			var restoreWrites func()
			if route == "rollback-error" {
				db := s4r6TriggerDB(t, path)
				if _, err := db.Exec("CREATE TRIGGER reject_delete BEFORE DELETE ON queue_items BEGIN SELECT RAISE(ABORT,'rollback failed'); END"); err != nil {
					t.Fatal(err)
				}
				restoreWrites = func() {
					if _, err := db.Exec("DROP TRIGGER reject_delete"); err != nil {
						t.Fatal(err)
					}
				}
			}
			if !peerFirst {
				resume()
				peerErr = waitSignal(t, done)
			}
			saved, err := st.GetDraft("s")
			if first == nil || peerErr == nil || err != nil || saved.Text != d.Text || saved.Rev != d.Rev {
				t.Fatal(first, peerErr, saved, err)
			}
			q, err := st.LoadQueueState("s")
			if err != nil {
				t.Fatal(err)
			}
			if route == "rollback-error" {
				// SQLite still holds the crash fence. The live queue must
				// require explicit confirmation even if both writes failed.
				if len(q.Items) != 3 || q.Items[0].SteerRev == nil {
					t.Fatal(q)
				}
				a, _ := k.getActor("s")
				a.mu.Lock()
				q = cloneQueue(a.state.Queue)
				a.mu.Unlock()
				restoreWrites()
			}
			if route == "timeout" || route == "rollback-error" {
				if !q.Paused || len(q.Items) != 3 || q.Items[0].Text != d.Text || q.Items[0].State != model.QueueItemStateNeedsConfirm {
					t.Fatal(q)
				}
				if _, _, err := k.ResolveDispatchConfirmation("s", q.Items[0].ItemID, model.DispatchConfirmActionDiscard); err != nil {
					t.Fatal(err)
				}
			} else if q.Paused || len(q.Items) != 2 || q.Items[0].Text != "tail" || q.Items[1].Text != "original" {
				t.Fatal("rejected insertion survived or disturbed the queue", q)
			}
			s4r11CheckRetired(t, k)
		})
	}
}

func TestS4R11PeerDelivery(t *testing.T) {
	for _, route := range []string{"steer", "interrupt", "new-draft", "edit", "pull", "remove", "stop-ok", "steer-first"} {
		t.Run(route, func(t *testing.T) {
			caps := s4r9Caps()
			caps.Steer = true
			k, rt, _, st := newInvariantKernel(t, caps)
			f := s4r10Start(t, k, rt)
			d, _, err := k.PutDraft("s", "phone", "once", nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			entered, release := make(chan struct{}), make(chan struct{})
			resume := sync.OnceFunc(func() { close(release) })
			defer resume()
			k.agents.RegisterDriver(&editingDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, func() error {
				close(entered)
				<-release
				return nil
			}})
			done := make(chan error, 1)
			sent := make(chan driver.SendTurnReq, 1)
			rt.onSend = func(req driver.SendTurnReq) { sent <- req }
			var id string
			rt.onCancelHook = func() {
				if rt.cancelCalls.Load() == 2 {
					return
				}
				id = s4r10NextTurn(t, k, f)
				if route == "interrupt" {
					if _, err := s4r9Interrupt(t, k, id, SubmitInputParams{}); err != nil {
						t.Fatal(err)
					}
				} else {
					go func() {
						_, _, _, _, err := k.FlushQueueItem(t.Context(), "s", id, model.SubmitInputModeSteer)
						done <- err
					}()
					waitSignal(t, entered)
					if route == "steer-first" {
						resume()
						if err := waitSignal(t, done); err != nil {
							t.Fatal(err)
						}
					}
				}
				rt.failCancel.Store(route != "stop-ok")
			}
			_, first := s4r9Interrupt(t, k, "", SubmitInputParams{Text: d.Text, DeviceID: "phone", ClearDraft: true, BaseDraftRev: d.Rev})
			if (first == nil) != (route == "stop-ok" || route == "steer-first") {
				t.Fatal("unexpected original stop result", first)
			}
			want, rev := "", d.Rev+1
			switch route {
			case "new-draft":
				want = "replacement"
				_, _, err = k.PutDraft("s", "phone", want, nil, d.Rev)
			case "edit":
				want, rev = d.Text, d.Rev
				_, _, err = k.EditQueueItem("s", id, 0, "edited", nil, model.QueueConfigModeInherit, nil)
			case "pull":
				want = d.Text + "\n" + d.Text
				_, _, _, err = k.PullQueueItemToDraft("s", id, "phone", d.Rev)
			case "remove":
				want, rev = d.Text, d.Rev
				_, _, err = k.RemoveQueueItem("s", id, 0)
			}
			if err != nil {
				t.Fatal(err)
			}
			if route == "interrupt" {
				k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "other", NativeTurnID: "next", Outcome: "cancelled"})
				req := waitSignal(t, sent)
				if req.Text != d.Text {
					t.Fatal(req)
				}
				k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: req.TurnID, NativeTurnID: "sent"})
			} else if route != "steer-first" {
				resume()
				if err := waitSignal(t, done); err != nil {
					t.Fatal(err)
				}
			}
			saved, err := st.GetDraft("s")
			if err != nil || saved.Text != want || saved.Rev != rev {
				t.Fatal(saved, err)
			}
			s4r11CheckRetired(t, k)
		})
	}
}

func TestS4R11RolledBackDispatch(t *testing.T) {
	for _, route := range []string{"overlap", "sequential"} {
		t.Run(route, func(t *testing.T) {
			k, rt, _, st := newInvariantKernel(t, s4r9Caps())
			f, _ := s4r6Enqueue(t, k, rt)
			a, _ := k.getActor("s")
			sub := a.Subscribe("monitor")
			defer a.Unsubscribe(sub.ID)
			sent := make(chan driver.SendTurnReq, 2)
			rt.onSend = func(req driver.SendTurnReq) { sent <- req }
			rt.sendErr = &model.DomainError{Code: model.ErrorCodeAgentUnavailable, PreEffect: true}
			rt.failCancel.Store(true)
			retry := func() {
				q, _, err := k.SetQueuePaused("s", true, "manual")
				if err != nil || len(q.Items) != 2 || q.Items[0].State != model.QueueItemStateQueued || q.Items[0].Text != "retry" {
					t.Fatal(q, err)
				}
				k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "other", NativeTurnID: "next"})
				out, err := s4r9Interrupt(t, k, q.Items[0].ItemID, SubmitInputParams{})
				a.mu.Lock()
				fg := a.state.Foreground.Kind
				a.mu.Unlock()
				if err == nil || out.TurnID != "" || fg != FGActive || rt.cancelCalls.Load() != 2 {
					t.Fatal("rejected stop inherited a failed dispatch", out, fg, err)
				}
				k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "other", NativeTurnID: "next", Outcome: "completed"})
				q, err = st.LoadQueueState("s")
				if err != nil || !q.Paused || len(q.Items) != 2 || q.Items[0].FlushOnIdle || q.Items[0].State != model.QueueItemStateQueued || rt.sendCalls.Load() != 1 {
					t.Fatal(q, err)
				}
			}
			rt.onCancelHook = func() {
				if rt.cancelCalls.Load() != 1 {
					return
				}
				k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native", Outcome: "completed"})
				old := waitSignal(t, sent).TurnID
				for {
					ev := waitSignal(t, sub.Ch)
					if ev.Kind == model.EventTurnCompleted && ev.TurnID == old {
						break
					}
				}
				if route == "overlap" {
					retry()
				}
			}
			out, err := s4r9Interrupt(t, k, "", SubmitInputParams{Text: "retry"})
			if err != nil || out.TurnID != "" || out.Disposition != model.SubmitDispositionQueued {
				t.Fatal(out, err)
			}
			if route == "sequential" {
				retry()
			}
			s4r11CheckRetired(t, k)
		})
	}
}
