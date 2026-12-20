package kernel

import (
	"context"
	"path/filepath"
	"sync"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func s4r10Start(t *testing.T, k *Kernel, rt *invFakeRuntime) model.FactSessionDiscovered {
	t.Helper()
	f, _ := s4r6Enqueue(t, k, rt)
	if _, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "tail", Mode: model.SubmitInputModeEnqueue}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := k.SetQueuePaused("s", true, "manual"); err != nil {
		t.Fatal(err)
	}
	return f
}

func s4r10NextTurn(t *testing.T, k *Kernel, f model.FactSessionDiscovered) string {
	t.Helper()
	q := s4r9MoveTail(t, k)
	k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native", Outcome: "completed"})
	k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "other", NativeTurnID: "next"})
	return q.Items[0].ItemID
}

func TestS4R10LateStopDuringSteer(t *testing.T) {
	dir := t.TempDir()
	path, snapshot := filepath.Join(dir, "live.db"), filepath.Join(dir, "snapshot.db")
	caps := s4r9Caps()
	caps.Steer = true
	k, rt, _, st := invariantKernelAt(t, caps, path)
	f := s4r10Start(t, k, rt)
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	resume := sync.OnceFunc(func() { close(release) })
	defer resume()
	k.agents.RegisterDriver(&editingDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, func() error {
		close(entered)
		<-release
		return context.DeadlineExceeded
	}})
	rt.failCancel.Store(true)
	var id string
	rt.onCancelHook = func() {
		id = s4r10NextTurn(t, k, f)
		go func() {
			_, _, _, _, err := k.FlushQueueItem(t.Context(), "s", id, model.SubmitInputModeSteer)
			done <- err
		}()
		waitSignal(t, entered)
	}
	if _, err := s4r9Interrupt(t, k, "", SubmitInputParams{Text: "once"}); err == nil {
		t.Fatal("expected stop rejection")
	}
	q, err := st.LoadQueueState("s")
	if err != nil || len(q.Items) != 3 || q.Items[0].ItemID != id || q.Items[0].SteerRev == nil || q.Items[0].CancelRev != nil {
		t.Fatal("steer reservation lost", q, err)
	}
	if _, err := s4r6TriggerDB(t, path).Exec("VACUUM INTO ?", snapshot); err != nil {
		t.Fatal(err)
	}
	resume()
	if err := waitSignal(t, done); err == nil {
		t.Fatal("expected steer timeout")
	}
	restarted, _, _, disk := invariantKernelAt(t, caps, snapshot)
	if err := restarted.Bootstrap(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, load := range []func(string) (model.QueueState, error){st.LoadQueueState, disk.LoadQueueState} {
		q, err := load("s")
		if err != nil || len(q.Items) != 3 || q.Items[0].ItemID != id || q.Items[0].State != model.QueueItemStateNeedsConfirm {
			t.Fatal(q, err)
		}
	}
}

func TestS4R10LateStopResult(t *testing.T) {
	for _, tc := range []struct {
		route  string
		reject bool
	}{
		{"queued", false},
		{"interrupt", false}, {"interrupt", true},
		{"steer", false}, {"steer", true},
	} {
		t.Run(tc.route, func(t *testing.T) {
			caps := s4r9Caps()
			caps.Steer = true
			k, rt, _, st := newInvariantKernel(t, caps)
			f := s4r10Start(t, k, rt)
			p := SubmitInputParams{Text: "send once", DeviceID: "phone", ClearDraft: true}
			d, _, err := k.PutDraft("s", p.DeviceID, p.Text, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			p.BaseDraftRev = d.Rev
			sent := make(chan driver.SendTurnReq, 1)
			rt.onSend = func(req driver.SendTurnReq) { sent <- req }
			var wantTurn, wantItem string
			want := model.SubmitDispositionQueued
			rt.onCancelHook = func() {
				if rt.cancelCalls.Load() != 1 {
					return
				}
				id := s4r10NextTurn(t, k, f)
				switch tc.route {
				case "queued":
					wantItem = id
				case "steer":
					turn, disposition, _, _, err := k.FlushQueueItem(t.Context(), "s", id, model.SubmitInputModeSteer)
					if err != nil || turn != "next" || disposition != model.SubmitDispositionSteered {
						t.Fatal(turn, disposition, err)
					}
					wantTurn, want = turn, disposition
				case "interrupt":
					if _, err := s4r9Interrupt(t, k, id, SubmitInputParams{}); err != nil {
						t.Fatal(err)
					}
					k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "other", NativeTurnID: "next", Outcome: "cancelled"})
					req := waitSignal(t, sent)
					wantTurn, want = req.TurnID, model.SubmitDispositionDispatching
					k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: wantTurn, NativeTurnID: "sent"})
				}
				rt.failCancel.Store(tc.reject)
			}
			out, err := s4r9Interrupt(t, k, "", p)
			if err != nil || out.TurnID != wantTurn || out.Disposition != want || out.QueueItemID != wantItem {
				t.Fatal(tc, out, err)
			}
			q, err := st.LoadQueueState("s")
			if err != nil || out.Queue.Version != q.Version || len(out.Queue.Items) != len(q.Items) {
				t.Fatal(q, out, err)
			}
			saved, err := st.GetDraft("s")
			if err != nil || saved.Text != "" || saved.Rev != p.BaseDraftRev+1 || out.Draft.Rev != saved.Rev {
				t.Fatal(saved, out, err)
			}
			a, _ := k.getActor("s")
			a.mu.Lock()
			defer a.mu.Unlock()
			if len(a.state.receipts) != 0 || len(a.state.cancels) != 0 {
				t.Fatal("retired receipt or reservation retained")
			}
		})
	}
}

func TestS4R10SubmitReturnsBeforeSecondStop(t *testing.T) {
	k, rt, _, st := newInvariantKernel(t, s4r9Caps())
	f := s4r10Start(t, k, rt)
	p := SubmitInputParams{Text: "same", DeviceID: "phone", ClearDraft: true}
	d, _, err := k.PutDraft("s", p.DeviceID, p.Text, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	p.BaseDraftRev = d.Rev
	entered, release := make(chan struct{}), make(chan struct{})
	resume := sync.OnceFunc(func() { close(release) })
	defer resume()
	done := make(chan error, 1)
	sent := make(chan driver.SendTurnReq, 1)
	rt.onSend = func(req driver.SendTurnReq) { sent <- req }
	rt.onCancelHook = func() {
		if rt.cancelCalls.Load() == 2 {
			close(entered)
			<-release
			return
		}
		id := s4r10NextTurn(t, k, f)
		go func() {
			_, _, _, _, err := k.FlushQueueItem(t.Context(), "s", id, model.SubmitInputModeInterruptAndSend)
			done <- err
		}()
		waitSignal(t, entered)
	}
	out, err := s4r9Interrupt(t, k, "", p)
	if err != nil || out.Disposition != model.SubmitDispositionQueued || out.Draft.Text != "" {
		t.Fatal(out, err)
	}
	fresh, _, err := k.PutDraft("s", p.DeviceID, p.Text, nil, out.Draft.Rev)
	if err != nil {
		t.Fatal(err)
	}
	k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "other", NativeTurnID: "next", Outcome: "cancelled"})
	waitSignal(t, sent)
	resume()
	if err := waitSignal(t, done); err != nil {
		t.Fatal(err)
	}
	saved, err := st.GetDraft("s")
	if err != nil || saved.Rev != fresh.Rev || saved.Text != fresh.Text {
		t.Fatal(saved, err)
	}
}

func TestS4R10SharedInsertion(t *testing.T) {
	for _, reorder := range []bool{false, true} {
		k, rt, _, st := newInvariantKernel(t, s4r9Caps())
		s4r10Start(t, k, rt)
		rt.failCancel.Store(true)
		var id string
		rt.onCancelHook = func() {
			q, err := st.LoadQueueState("s")
			if err != nil {
				t.Fatal(err)
			}
			if reorder {
				q = s4r9MoveTail(t, k)
			}
			id = q.Items[0].ItemID
			out, err := s4r9Interrupt(t, k, id, SubmitInputParams{})
			if err != nil || out.Disposition != model.SubmitDispositionQueued {
				t.Fatal(out, err)
			}
		}
		if _, err := s4r9Interrupt(t, k, "", SubmitInputParams{Text: "shared"}); err == nil || rt.cancelCalls.Load() != 1 {
			t.Fatal(err, rt.cancelCalls.Load())
		}
		q, err := st.LoadQueueState("s")
		if err != nil || len(q.Items) != 3 || q.Items[0].ItemID != id || q.Items[0].State != model.QueueItemStateNeedsConfirm || q.PausedBySystem {
			t.Fatal(reorder, q, err)
		}
	}
}

func TestS4R10OwnerRollbackConfirmation(t *testing.T) {
	for _, mode := range []string{"new", "existing"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "live.db")
			k, rt, _, st := invariantKernelAt(t, s4r9Caps(), path)
			f, orig := s4r6Enqueue(t, k, rt)
			db := s4r6TriggerDB(t, path)
			if _, err := db.Exec("CREATE TRIGGER reject_undo BEFORE DELETE ON queue_items WHEN OLD.flush_on_idle=1 BEGIN SELECT RAISE(ABORT,'rollback failed'); END"); err != nil {
				t.Fatal(err)
			}
			id := ""
			if mode == "existing" {
				id = orig.QueueItemID
			}
			rt.failCancel.Store(true)
			if _, err := s4r9Interrupt(t, k, id, SubmitInputParams{Text: "urgent"}); err == nil {
				t.Fatal("expected rejection")
			}
			if _, err := db.Exec("DROP TRIGGER reject_undo"); err != nil {
				t.Fatal(err)
			}
			q, err := st.LoadQueueState("s")
			if err != nil || len(q.Items) == 0 || q.Items[0].CancelRev == nil {
				t.Fatal(q, err)
			}
			id = q.Items[0].ItemID
			a, _ := k.getActor("s")
			a.mu.Lock()
			live := cloneQueue(a.state.Queue)
			a.mu.Unlock()
			if !live.Paused || !live.PausedBySystem || live.Items[0].State != model.QueueItemStateNeedsConfirm {
				t.Fatal(live)
			}
			complete := func() {
				k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native", Outcome: "completed"})
			}
			if mode == "existing" {
				complete()
			}
			if rt.sendCalls.Load() != 0 {
				t.Fatal("unconfirmed send")
			}
			q, _, err = k.ResolveDispatchConfirmation("s", id, model.DispatchConfirmActionResend)
			if err != nil || q.Paused || q.Items[0].CancelRev != nil || q.Items[0].FlushOnIdle {
				t.Fatal(q, err)
			}
			if mode == "new" {
				complete()
				// Manual dispatch after a busy resend must also be eligible.
				if _, _, _, _, err := k.FlushQueueItem(t.Context(), "s", id, model.SubmitInputModeDispatchNow); err != nil {
					t.Fatal(err)
				}
			}
			waitForSingleSend(t, rt)
		})
	}
}
