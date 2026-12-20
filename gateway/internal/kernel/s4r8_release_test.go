package kernel

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R8RejectedInterruptAfterQueueChange(t *testing.T) {
	for _, scenario := range []string{"restart", "reorder-others", "old-turn-fails"} {
		t.Run(scenario, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "queue.db")
			caps := model.Capabilities{SendMessage: true, Interrupt: model.InterruptCapabilityGracefulRPC, TurnLifecycleEvents: true}
			k, rt, _, st := invariantKernelAt(t, caps, path)
			f, other := s4r6Enqueue(t, k, rt)
			if _, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeEnqueue, Text: "another"}); err != nil {
				t.Fatal(err)
			}
			rt.failCancel.Store(true)
			db := s4r6TriggerDB(t, path)
			if _, err := db.Exec("CREATE TRIGGER reject_undo BEFORE DELETE ON queue_items WHEN OLD.flush_on_idle=1 BEGIN SELECT RAISE(ABORT,'rollback failed'); END"); err != nil {
				t.Fatal(err)
			}
			_, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeInterruptAndSend, Text: "rejected"})
			if err == nil || rt.cancelCalls.Load() != 1 {
				t.Fatal("expected cancel error", err)
			}
			if _, err := db.Exec("DROP TRIGGER reject_undo"); err != nil {
				t.Fatal(err)
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			q, err := st.LoadQueueState("s")
			if err != nil || len(q.Items) != 3 || q.Items[0].Text != "rejected" || !q.Items[0].FlushOnIdle {
				t.Fatal("setup", q, err)
			}
			switch scenario {
			case "reorder-others":
				if _, _, err := k.MoveQueueItem("s", other.QueueItemID, 2, q.Version); err != nil {
					t.Fatal(err)
				}
			case "old-turn-fails":
				k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native", Outcome: "failed"})
			}
			q, err = st.LoadQueueState("s")
			if err != nil || len(q.Items) != 3 || q.Items[0].Text != "rejected" ||
				q.Items[0].CancelRev == nil || *q.Items[0].CancelRev != q.Items[0].EditRev ||
				q.Items[0].FlushOnIdle != (scenario == "restart") {
				t.Fatal("interrupt reservation lost", err, q)
			}
			a, _ := k.getActor("s")
			a.mu.Lock()
			dispatchable := a.state.canDispatchItem(q.Items[0])
			a.mu.Unlock()
			if dispatchable {
				t.Fatal("rejected revision was eligible for dispatch")
			}
			k.Close()
			if err := st.Close(); err != nil {
				t.Fatal(err)
			}
			k, rt, clk, st := invariantKernelAt(t, caps, path)
			if err := k.Bootstrap(t.Context()); err != nil {
				t.Fatal(err)
			}
			q, err = st.LoadQueueState("s")
			if err != nil || !q.Paused || len(q.Items) != 3 || q.Items[0].State != model.QueueItemStateNeedsConfirm ||
				q.Items[0].CancelRev != nil || q.Items[0].FlushOnIdle {
				t.Fatal("recovery must require confirmation", err, q)
			}
			if scenario == "old-turn-fails" {
				if _, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeAuto, Text: "unrelated"}); err != nil {
					t.Fatal(err)
				}
			}
			k.reapLeases(clk.NowMs())
			k.tryDequeue("s")
			if rt.sendCalls.Load() != 0 {
				t.Fatal("sent without confirmation")
			}
		})
	}
}

func TestS4R8CancelAfterDelivery(t *testing.T) {
	for _, scenario := range []string{"new-reserved", "new-started", "new-draft", "existing-reserved", "existing-started"} {
		t.Run(scenario, func(t *testing.T) {
			caps := model.Capabilities{SendMessage: true, Interrupt: model.InterruptCapabilityGracefulRPC, TurnLifecycleEvents: true}
			k, rt, _, st := newInvariantKernel(t, caps)
			f := auditFact("s", rt.accID)
			k.IngestFact(f)
			k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native"})
			p := SubmitInputParams{SessionID: "s", Text: "send-once", Mode: model.SubmitInputModeEnqueue, DeviceID: "phone"}
			existing := scenario == "existing-reserved" || scenario == "existing-started"
			started := scenario == "new-started" || scenario == "existing-started"
			var id string
			if existing {
				r, err := k.SubmitInput(t.Context(), p)
				if err != nil {
					t.Fatal(err)
				}
				id = r.QueueItemID
			} else {
				d, _, err := k.PutDraft("s", "phone", p.Text, nil, 0)
				if err != nil {
					t.Fatal(err)
				}
				p.ClearDraft, p.BaseDraftRev = true, d.Rev
			}
			sent := make(chan driver.SendTurnReq, 1)
			rt.onSend = func(req driver.SendTurnReq) { sent <- req }
			rt.failCancel.Store(true)
			rt.onCancelHook = func() {
				// The old turn ends before the cancel RPC can report "too late".
				k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native", Outcome: "completed"})
				req := waitSignal(t, sent)
				if req.Text != p.Text {
					t.Fatal(req)
				}
				if !existing {
					d, err := st.GetDraft("s")
					if err != nil || d.Text != "" || d.Rev != p.BaseDraftRev+1 {
						t.Fatal("dispatch did not commit the draft clear", err, d)
					}
				}
				if scenario == "new-draft" {
					// The same device starts a fresh draft with identical text.
					if _, _, err := k.PutDraft("s", "phone", p.Text, nil, p.BaseDraftRev+1); err != nil {
						t.Fatal(err)
					}
				}
				if started {
					k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: req.TurnID, NativeTurnID: "nt_" + req.TurnID})
				}
			}
			p.Mode = model.SubmitInputModeInterruptAndSend
			var err error
			if existing {
				_, _, _, _, err = k.FlushQueueItem(t.Context(), "s", id, p.Mode)
			} else {
				_, err = k.SubmitInput(t.Context(), p)
			}
			q, e := st.LoadQueueState("s")
			if e != nil || rt.sendCalls.Load() != 1 || (started && len(q.Items) != 0) || (!started && (len(q.Items) != 1 || q.Items[0].State != model.QueueItemStateDispatching || q.Items[0].CancelRev != nil)) {
				t.Fatal(e, q)
			}
			d, e := st.GetDraft("s")
			if e != nil {
				t.Fatal(e)
			}
			want := ""
			if scenario == "new-draft" {
				want = p.Text
			}
			if err != nil || d.Text != want {
				t.Errorf("sent once, start=%t, queued=%d, API error=%v, draft=%q", started, len(q.Items), err, d.Text)
			}
		})
	}
}

func TestS4R8AutoOpenObservedTurn(t *testing.T) {
	for _, sc := range []string{"same-turn", "idle", "next-turn"} {
		t.Run(sc, func(t *testing.T) {
			caps := model.Capabilities{SendMessage: true, Steer: true, TurnLifecycleEvents: false}
			k, rt, clk, st := newInvariantKernel(t, caps)
			d := &blockedOpenDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, make(chan struct{}), make(chan struct{})}
			k.agents.RegisterDriver(d)
			f := auditFact("s", rt.accID)
			k.IngestFact(f)
			a, _ := k.getActor("s")
			activity := func(state model.ActivityState) ForegroundSlot {
				clk.Advance(time.Second)
				meta := f.FactMeta
				meta.TsMs = clk.NowMs()
				k.IngestFact(model.FactActivityObserved{FactMeta: meta, State: state, SourceQuality: model.ActivityQualitySnapshot})
				a.mu.Lock()
				defer a.mu.Unlock()
				return a.state.Foreground
			}
			first := activity(model.ActivityBusy)
			if first.Kind != FGActive {
				t.Fatal(first)
			}
			draft, _, err := k.PutDraft("s", "phone", "follow up", nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() {
				_, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeAuto, Text: draft.Text, DeviceID: "phone", ClearDraft: true, BaseDraftRev: draft.Rev})
				done <- err
			}()
			waitSignal(t, d.entered)
			if sc == "same-turn" {
				activity(model.ActivityBusy)
			} else {
				activity(model.ActivityIdle)
				if now := activity(model.ActivityIdle); now.Kind != FGNone {
					t.Fatal("old turn did not end", now)
				}
				if sc == "next-turn" {
					next := activity(model.ActivityBusy)
					if next.Kind != FGActive || next.StartedAtMs == first.StartedAtMs {
						t.Fatal(next)
					}
				}
			}
			close(d.resume)
			err = waitSignal(t, done)
			saved, e := st.GetDraft("s")
			if e != nil {
				t.Fatal(e)
			}
			if sc == "same-turn" {
				if err != nil || rt.steerCalls.Load() != 1 || saved.Text != "" {
					t.Fatal(err, rt.steerCalls.Load(), saved)
				}
			} else if rt.steerCalls.Load() != 0 || err == nil || saved.Text != draft.Text {
				t.Errorf("old AUTO crossed turn boundary: steer calls=%d, err=%v, draft=%q", rt.steerCalls.Load(), err, saved.Text)
			}
		})
	}
}

func TestS4R8AutoResumeUpdatesPeers(t *testing.T) {
	for _, scenario := range []string{"enqueued", "immediate"} {
		t.Run(scenario, func(t *testing.T) {
			k, rt, _, st := newInvariantKernel(t, model.Capabilities{SendMessage: true, Steer: true, TurnLifecycleEvents: true})
			f, r := s4r6Enqueue(t, k, rt)
			k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native", Outcome: "failed"})
			if scenario == "immediate" {
				if _, _, err := k.RemoveQueueItem("s", r.QueueItemID, 0); err != nil {
					t.Fatal(err)
				}
			}
			d, _, err := k.PutDraft("s", "phone", "resume", nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			attach, err := k.AttachSession("peer", "s", 0, true, 0)
			if err != nil || !attach.Snapshot.Queue.Paused || !attach.Snapshot.Queue.PausedBySystem {
				t.Fatal(err, attach)
			}
			defer k.DetachSession("peer", "s")
			out, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeAuto, Text: d.Text, ClearDraft: true, DeviceID: "phone", BaseDraftRev: d.Rev})
			if err != nil || out.Draft.Text != "" || out.Queue.Paused {
				t.Fatal(err, out)
			}
			if scenario == "immediate" {
				waitForSingleSend(t, rt)
			}
			q, err := st.LoadQueueState("s")
			if err != nil || q.Paused || q.Version != out.Queue.Version {
				t.Fatal(err, q)
			}
			peer := attach.Snapshot.Queue
			draft := attach.Snapshot.Draft
			for len(attach.Sub.Ch) > 0 {
				if p := (<-attach.Sub.Ch).DetailPatch; p != nil {
					if p.Queue != nil {
						peer = *p.Queue
					}
					if p.Draft != nil {
						draft = *p.Draft
					}
				}
			}
			if draft.Rev != out.Draft.Rev || draft.Text != "" {
				t.Fatal("draft did not commit", draft)
			}
			if peer.Paused || peer.Version != q.Version {
				t.Errorf("peer still paused=%t v%d while caller and disk paused=%t v%d", peer.Paused, peer.Version, q.Paused, q.Version)
			}
		})
	}
}
