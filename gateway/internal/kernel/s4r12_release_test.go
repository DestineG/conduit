package kernel

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

type s4r12Driver struct {
	*invFakeDriver
	entered, release chan struct{}
}
type s4r12Runtime struct {
	*invFakeRuntime
	d    *s4r12Driver
	once sync.Once
}

func (d *s4r12Driver) OpenRuntime(context.Context, driver.RuntimeEnv) (driver.Runtime, error) {
	return &s4r12Runtime{invFakeRuntime: d.rt, d: d}, nil
}

// Gate the first reservation before SendTurn. No queue or actor fields are changed.
func (r *s4r12Runtime) SetHotSessions([]string) {
	r.once.Do(func() { close(r.d.entered); <-r.d.release })
}

func TestS4R12ReturnedToQueue(t *testing.T) {
	for _, route := range []string{"preempt", "pre-effect", "preempt-ok-control", "idle-control"} {
		t.Run(route, func(t *testing.T) {
			caps := s4r9Caps()
			k, rt, clk, st := newInvariantKernel(t, caps)
			f, _ := s4r6Enqueue(t, k, rt)
			d, _, err := k.PutDraft("s", "phone", "send once", nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			dr := &s4r12Driver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, make(chan struct{}), make(chan struct{})}
			resume := sync.OnceFunc(func() { close(dr.release) })
			defer resume()
			k.agents.RegisterDriver(dr)
			a, _ := k.getActor("s")
			sub := a.Subscribe("rollback")
			defer a.Unsubscribe(sub.ID)
			sent := make(chan driver.SendTurnReq, 3)
			rt.onSend = func(req driver.SendTurnReq) { sent <- req }
			rt.failCancel.Store(route != "preempt-ok-control")
			rt.onCancelHook = func() {
				k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native", Outcome: "completed"})
				waitSignal(t, dr.entered)
				if route == "pre-effect" || route == "idle-control" {
					rt.sendErr = &model.DomainError{Code: model.ErrorCodeAgentUnavailable, PreEffect: true}
					resume()
					old := waitSignal(t, sent).TurnID
					for {
						ev := waitSignal(t, sub.Ch)
						if ev.Kind == model.EventTurnCompleted && ev.TurnID == old {
							break
						}
					}
					rt.sendErr = nil
				}
				if route != "idle-control" {
					k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "other", NativeTurnID: "next"})
				}
				resume()
			}
			out, first := s4r9Interrupt(t, k, "", SubmitInputParams{Text: d.Text, DeviceID: "phone", BaseDraftRev: d.Rev, ClearDraft: true})
			q, e := st.LoadQueueState("s")
			if e != nil || len(q.Items) != 2 || q.Items[0].State != model.QueueItemStateQueued || q.Items[0].Text != d.Text {
				t.Fatal(e, q)
			}
			saved, e := st.GetDraft("s")
			if e != nil {
				t.Fatal(e)
			}
			if saved.Text != "" || saved.Rev != d.Rev+1 {
				t.Fatal(saved)
			}
			s4r11CheckRetired(t, k)
			if route != "idle-control" {
				k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "other", NativeTurnID: "next", Outcome: "completed"})
				if !q.Paused {
					clk.Advance(time.Second)
					k.tryDequeue("s")
					req := waitSignal(t, sent)
					if req.Text != d.Text {
						t.Fatal(req)
					}
					if first != nil {
						t.Errorf("rejected interrupt automatically sent %q after preemption with no retry", req.Text)
					}
				}
			}
			if first != nil || out.Disposition != model.SubmitDispositionQueued || out.QueueItemID != q.Items[0].ItemID || out.TurnID != "" {
				t.Errorf("the rolled-back reservation is still queued with draft cleared but original caller got %+v, %v", out, first)
			}
		})
	}
}

// Snapshot the pending first stop before its error reaches the kernel.
func TestS4R12SteerRelease(t *testing.T) {
	for _, route := range []string{"stop-first", "steer-first-control", "before-steer-control"} {
		t.Run(route, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "live.db")
			snap := filepath.Join(t.TempDir(), "snap.db")
			caps := s4r9Caps()
			caps.Steer = true
			k, rt, _, st := invariantKernelAt(t, caps, path)
			f, _ := s4r6Enqueue(t, k, rt)
			if _, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "tail", Mode: model.SubmitInputModeEnqueue}); err != nil {
				t.Fatal(err)
			}
			entered, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
			resume := sync.OnceFunc(func() { close(release) })
			defer resume()
			k.agents.RegisterDriver(&editingDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, func() error { close(entered); <-release; return nil }})
			rt.failCancel.Store(true)
			rt.failSteer.Store(true)
			finish := func() {
				resume()
				if err := waitSignal(t, done); err == nil {
					t.Fatal("expected steer rejection")
				}
			}
			var id string
			rt.onCancelHook = func() {
				if rt.cancelCalls.Load() == 2 {
					s4r9MoveTail(t, k)
					k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "other", NativeTurnID: "next", Outcome: "completed"})
					k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "third", NativeTurnID: "three"})
					go func() {
						_, _, _, _, e := k.FlushQueueItem(t.Context(), "s", id, model.SubmitInputModeSteer)
						done <- e
					}()
					waitSignal(t, entered)
					if route == "steer-first-control" {
						finish()
					}
					return
				}
				id = s4r10NextTurn(t, k, f)
				if _, err := s4r9Interrupt(t, k, id, SubmitInputParams{}); err == nil {
					t.Fatal("expected peer rejection")
				}
				if route == "stop-first" {
					finish()
				}
				q, err := st.LoadQueueState("s")
				if err != nil || len(q.Items) != 3 || q.Items[0].ItemID != id {
					t.Fatal(q, err)
				}
				h := q.Items[0]
				if h.CancelRev == nil || *h.CancelRev != h.EditRev || (h.SteerRev != nil) != (route == "before-steer-control") {
					t.Fatal("missing stop fence or stale steer", h)
				}
				if _, err := s4r6TriggerDB(t, path).Exec("VACUUM INTO ?", snap); err != nil {
					t.Fatal(err)
				}
				if route == "before-steer-control" {
					finish()
				}
			}
			if _, err := s4r9Interrupt(t, k, "", SubmitInputParams{Text: "rejected"}); err == nil {
				t.Fatal("first stop should reject")
			}
			q, e := st.LoadQueueState("s")
			if e != nil || len(q.Items) != 2 {
				t.Fatal(q, e)
			}
			s4r11CheckRetired(t, k)
			restart, rt2, _, disk := invariantKernelAt(t, caps, snap)
			if err := restart.Bootstrap(t.Context()); err != nil {
				t.Fatal(err)
			}
			q, e = disk.LoadQueueState("s")
			if e != nil || len(q.Items) != 3 || q.Items[0].ItemID != id {
				t.Fatal(q, e)
			}
			if !q.Paused || q.Items[0].State != model.QueueItemStateNeedsConfirm || rt2.sendCalls.Load() != 0 {
				t.Fatal("restart must require confirmation", q)
			}
		})
	}
}

// Keep three independent RPCs open across foreground turns. The first
// acknowledgement must retire an orphaned fence immediately, even if the
// insertion's original caller is still waiting. No success means rollback.
func TestS4R12ThreeStops(t *testing.T) {
	for _, order := range []string{"321", "312", "231", "213", "132", "123"} {
		for _, success := range []string{"none", "first", "middle", "last", "all", "write-error"} {
			if success == "write-error" && order != "321" {
				continue
			}
			t.Run(order+"/"+success, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "live.db")
				k, rt, clk, st := invariantKernelAt(t, s4r9Caps(), path)
				f := s4r10Start(t, k, rt)
				entered := make(chan int, 3)
				var release [3]chan struct{}
				var done [3]chan error
				for i := range release {
					release[i], done[i] = make(chan struct{}, 1), make(chan error, 1)
				}
				rt.onCancelHook = func() {
					i := int(rt.cancelCalls.Load()) - 1
					entered <- i
					select {
					case <-release[i]:
					case <-t.Context().Done():
					}
				}
				var id string
				for i, turn := range []string{"turn", "second", "third"} {
					go func(itemID string) {
						_, err := s4r9Interrupt(t, k, itemID, SubmitInputParams{Text: "once"})
						done[i] <- err
					}(id)
					if got := waitSignal(t, entered); got != i {
						t.Fatal(got)
					}
					q := s4r9MoveTail(t, k)
					id = q.Items[0].ItemID
					native := []string{"native", "second", "third"}[i]
					next := []string{"second", "third", "fourth"}[i]
					k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: turn, NativeTurnID: native, Outcome: "completed"})
					k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: next, NativeTurnID: next})
				}

				accepted, latestSettled := false, false
				for pos, n := range order {
					i := int(n - '1')
					ok := success == "all" || success == []string{"first", "middle", "last"}[pos] || (success == "write-error" && pos == 1)
					if success == "write-error" && ok {
						db := s4r6TriggerDB(t, path)
						if _, err := db.Exec("CREATE TRIGGER reject_clear BEFORE DELETE ON queue_items BEGIN SELECT RAISE(ABORT,'clear failed'); END"); err != nil {
							t.Fatal(err)
						}
					}
					rt.failCancel.Store(!ok)
					release[i] <- struct{}{}
					if err := waitSignal(t, done[i]); (err == nil) != ok {
						t.Fatal(i, err)
					}
					accepted = accepted || ok
					latestSettled = latestSettled || i == 2
					q, err := st.LoadQueueState("s")
					if err != nil {
						t.Fatal(err)
					}
					if success == "write-error" && accepted {
						a, _ := k.getActor("s")
						a.mu.Lock()
						live := cloneQueue(a.state.Queue)
						a.mu.Unlock()
						if q.Items[0].CancelRev == nil || !live.Paused || live.Items[0].State != model.QueueItemStateNeedsConfirm {
							t.Fatal(q, live)
						}
						continue
					}
					if pos == 2 && !accepted {
						if len(q.Items) != 2 || q.Items[0].ItemID == id {
							t.Fatal(q)
						}
						continue
					}
					if len(q.Items) != 3 || q.Items[0].ItemID != id || q.Items[0].State != model.QueueItemStateQueued {
						t.Fatal(q)
					}
					wantFence := !latestSettled || !accepted
					if it := q.Items[0]; (it.CancelRev != nil) != wantFence || it.FlushOnIdle {
						t.Fatalf("after stop %d, want fence %v, got %+v", n-'0', wantFence, it)
					}
				}
				s4r11CheckRetired(t, k)
				if !accepted || success == "write-error" {
					return
				}
				k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "fourth", NativeTurnID: "fourth", Outcome: "completed"})
				clk.Advance(time.Second)
				if _, _, err := k.SetQueuePaused("s", false, ""); err != nil {
					t.Fatal(err)
				}
				k.tryDequeue("s")
				waitForSingleSend(t, rt)
			})
		}
	}
}

func TestS4R12FreshDraft(t *testing.T) {
	for _, route := range []string{"ack", "ack-recreated", "retyped-before-reply", "new-draft-control", "cleared-control", "pull-control"} {
		t.Run(route, func(t *testing.T) {
			k, rt, clk, st := newInvariantKernel(t, s4r9Caps())
			f, _ := s4r6Enqueue(t, k, rt)
			d, _, err := k.PutDraft("s", "phone", "send once", nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			rt.onCancelHook = func() {
				if route == "cleared-control" {
					return
				}
				if _, _, e := k.PutDraft("s", "phone", "intervening edit", nil, d.Rev); e != nil {
					t.Fatal(e)
				}
				if route == "retyped-before-reply" {
					if _, _, e := k.PutDraft("s", "phone", d.Text, nil, d.Rev+1); e != nil {
						t.Fatal(e)
					}
				}
			}
			sent := make(chan driver.SendTurnReq, 1)
			rt.onSend = func(req driver.SendTurnReq) { sent <- req }
			out, e := s4r9Interrupt(t, k, "", SubmitInputParams{Text: d.Text, DeviceID: "phone", BaseDraftRev: d.Rev, ClearDraft: true})
			if e != nil || out.Disposition != model.SubmitDispositionQueued {
				t.Fatal(out, e)
			}
			if route == "retyped-before-reply" {
				if out.Draft.Text != d.Text || out.Draft.Rev != d.Rev+2 {
					t.Fatal(out.Draft)
				}
			} else if route != "cleared-control" && out.Draft.Text != "intervening edit" {
				t.Fatal(out.Draft)
			}
			if route == "cleared-control" && out.Draft.Text != "" {
				t.Fatal(out.Draft)
			}
			want := out.Draft
			if route == "ack-recreated" {
				// A separate, accepted enqueue owns and clears rev 2.
				second, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeEnqueue, Text: out.Draft.Text, DeviceID: "phone", ClearDraft: true, BaseDraftRev: out.Draft.Rev})
				if err != nil || second.Draft.Text != "" {
					t.Fatal(second, err)
				}
				want = second.Draft
			}
			clk.Advance(2 * time.Second)
			if route != "new-draft-control" && route != "retyped-before-reply" {
				want, _, e = k.PutDraft("s", "phone", d.Text, nil, want.Rev)
				if e != nil || want.Text != d.Text {
					t.Fatal(want, e)
				}
			}
			if route == "pull-control" {
				_, want, _, e = k.PullQueueItemToDraft("s", out.Queue.Items[1].ItemID, "phone", want.Rev)
				if e != nil {
					t.Fatal(e)
				}
			}
			k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native", Outcome: "cancelled"})
			req := waitSignal(t, sent)
			if req.Text != d.Text {
				t.Fatal(req.Text)
			}
			saved, err := st.GetDraft("s")
			if err != nil {
				t.Fatal(err)
			}
			if saved.Rev != want.Rev || saved.Text != want.Text {
				t.Errorf("old accepted stop erased a later saved draft: response rev %d %q, fresh rev %d %q, stored rev %d %q", out.Draft.Rev, out.Draft.Text, want.Rev, want.Text, saved.Rev, saved.Text)
			}
			s4r11CheckRetired(t, k)
		})
	}
}

// The newer stop is accepted, the original fails. A separate submission
// clears the first draft before a new one is saved with identical text.
func TestS4R12FreshDraftPeer(t *testing.T) {
	k, rt, clk, st := newInvariantKernel(t, s4r9Caps())
	f := s4r10Start(t, k, rt)
	d, _, err := k.PutDraft("s", "phone", "send once", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	rt.onCancelHook = func() {
		if rt.cancelCalls.Load() != 1 {
			return
		}
		id := s4r10NextTurn(t, k, f)
		if _, e := s4r9Interrupt(t, k, id, SubmitInputParams{}); e != nil {
			t.Fatal(e)
		}
		rt.failCancel.Store(true)
	}
	sent := make(chan driver.SendTurnReq, 1)
	rt.onSend = func(req driver.SendTurnReq) { sent <- req }
	p := SubmitInputParams{Text: d.Text, DeviceID: "phone", BaseDraftRev: d.Rev, ClearDraft: true}
	if _, err := s4r9Interrupt(t, k, "", p); err == nil {
		t.Fatal("expected first stop rejection")
	}
	edit, _, err := k.PutDraft("s", "phone", "different", nil, d.Rev)
	if err != nil {
		t.Fatal(err)
	}
	p.SessionID, p.Text, p.BaseDraftRev, p.Mode = "s", edit.Text, edit.Rev, model.SubmitInputModeEnqueue
	next, err := k.SubmitInput(t.Context(), p)
	if err != nil || next.Draft.Text != "" {
		t.Fatal(next, err)
	}
	clk.Advance(2 * time.Second)
	fresh, _, err := k.PutDraft("s", "phone", d.Text, nil, next.Draft.Rev)
	if err != nil || fresh.Text != d.Text {
		t.Fatal(fresh, err)
	}
	k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "other", NativeTurnID: "next", Outcome: "cancelled"})
	req := waitSignal(t, sent)
	if req.Text != d.Text {
		t.Fatal(req)
	}
	saved, err := st.GetDraft("s")
	if err != nil {
		t.Fatal(err)
	}
	s4r11CheckRetired(t, k)
	if saved.Text != fresh.Text || saved.Rev != fresh.Rev {
		t.Fatalf("peer delivery erased a separately recreated draft: rev %d %q became rev %d %q", fresh.Rev, fresh.Text, saved.Rev, saved.Text)
	}
}
