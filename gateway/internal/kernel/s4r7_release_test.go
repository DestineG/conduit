package kernel

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R7AutoSteerChecksQueueAfterOpen(t *testing.T) {
	for _, mode := range []string{"pause", "enqueue", "review", "control"} {
		t.Run(mode, func(t *testing.T) {
			caps := model.Capabilities{SendMessage: true, Steer: true, TurnLifecycleEvents: true}
			k, rt, _, st := newInvariantKernel(t, caps)
			d := &blockedOpenDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, make(chan struct{}), make(chan struct{})}
			k.agents.RegisterDriver(d)
			f := auditFact("s", rt.accID)
			k.IngestFact(f)
			k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native"})
			done := make(chan error, 1)
			go func() {
				_, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "auto", Mode: model.SubmitInputModeAuto})
				done <- err
			}()
			waitSignal(t, d.entered)
			var changeErr error
			switch mode {
			case "pause":
				_, _, changeErr = k.SetQueuePaused("s", true, "manual")
			case "enqueue", "review":
				_, changeErr = k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "prior", Mode: model.SubmitInputModeEnqueue})
				if mode == "review" {
					k.IngestFact(model.FactAgentHealthChanged{FactMeta: f.FactMeta, Healthy: true})
				}
			}
			close(d.resume)
			err := waitSignal(t, done)
			q, loadErr := st.LoadQueueState("s")
			if loadErr != nil || changeErr != nil || mode == "review" && !q.NeedsReview {
				t.Fatal(loadErr, changeErr, q)
			}
			if mode == "control" {
				if err != nil || rt.steerCalls.Load() != 1 {
					t.Fatal(err, rt.steerCalls.Load())
				}
			} else if err == nil || rt.steerCalls.Load() != 0 {
				t.Fatal("AUTO bypassed queue", q, err, rt.steerCalls.Load())
			}
		})
	}
}

func TestS4R7CancelRollback(t *testing.T) {
	for _, mode := range []string{"edited", "write failure", "control"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "queue.db")
			caps := model.Capabilities{SendMessage: true, Interrupt: model.InterruptCapabilityGracefulRPC, TurnLifecycleEvents: true}
			k, rt, _, st := invariantKernelAt(t, caps, path)
			f := auditFact("s", rt.accID)
			k.IngestFact(f)
			k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native"})
			rt.failCancel.Store(true)
			if mode == "edited" {
				rt.onCancelHook = func() {
					q, err := st.LoadQueueState("s")
					if err != nil || len(q.Items) != 1 || !q.Items[0].FlushOnIdle {
						t.Fatal(err, q)
					}
					if _, _, err := k.EditQueueItem("s", q.Items[0].ItemID, q.Version, "replacement", nil, model.QueueConfigModeInherit, nil); err != nil {
						t.Fatal(err)
					}
				}
			}
			db := s4r6TriggerDB(t, path)
			if mode == "write failure" {
				if _, err := db.Exec(`CREATE TRIGGER reject_delete BEFORE DELETE ON queue_items
 WHEN OLD.flush_on_idle=1 BEGIN SELECT RAISE(ABORT,'rollback failed'); END`); err != nil {
					t.Fatal(err)
				}
			}
			_, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "urgent", Mode: model.SubmitInputModeInterruptAndSend})
			if err == nil || rt.cancelCalls.Load() != 1 {
				t.Fatal("expected rejection", err)
			}
			q, err := st.LoadQueueState("s")
			if err != nil {
				t.Fatal(err)
			}
			if mode == "control" {
				if len(q.Items) != 0 {
					t.Fatal(q)
				}
				return
			}
			if len(q.Items) != 1 {
				t.Fatal(q)
			}
			a, _ := k.getActor("s")
			a.mu.Lock()
			live := cloneQueue(a.state.Queue)
			dispatchable := a.state.canDispatchItem(q.Items[0])
			a.mu.Unlock()
			if live.Version != q.Version || len(live.Items) != 1 || live.Items[0].Text != q.Items[0].Text || live.Items[0].FlushOnIdle != q.Items[0].FlushOnIdle {
				t.Fatal("live and disk disagree", live, q)
			}
			if mode == "edited" {
				if !dispatchable || q.Items[0].Text != "replacement" || q.Items[0].EditRev != 1 || q.Items[0].FlushOnIdle {
					t.Fatal(q)
				}
				return
			}
			if dispatchable || !q.Items[0].FlushOnIdle {
				t.Fatal("failed rollback may still send", q)
			}
			if _, err := db.Exec("DROP TRIGGER reject_delete"); err != nil {
				t.Fatal(err)
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			k.Close()
			if err := st.Close(); err != nil {
				t.Fatal(err)
			}
			k, rt, _, st = invariantKernelAt(t, caps, path)
			if err := k.Bootstrap(t.Context()); err != nil {
				t.Fatal(err)
			}
			k.tryDequeue("s")
			q, err = st.LoadQueueState("s")
			if err != nil || !q.Paused || len(q.Items) != 1 || q.Items[0].State != model.QueueItemStateNeedsConfirm || q.Items[0].FlushOnIdle || rt.sendCalls.Load() != 0 {
				t.Fatal("unconfirmed restart", err, q)
			}
		})
	}
}

func TestS4R7EnqueueTransaction(t *testing.T) {
	for _, fail := range []string{"append", "clear", "control"} {
		t.Run(fail, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "queue.db")
			k, rt, clk, st := invariantKernelAt(t, model.Capabilities{SendMessage: true, TurnLifecycleEvents: true}, path)
			f, _ := s4r6Enqueue(t, k, rt)
			k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native", Outcome: "failed"})
			before, err := st.LoadQueueState("s")
			if err != nil || !before.Paused || !before.PausedBySystem {
				t.Fatal(err, before)
			}
			d, _, err := k.PutDraft("s", "phone", "new", nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			if fail != "control" {
				target := "queue_items WHEN NEW.text='new'"
				if fail == "clear" {
					target = "drafts WHEN NEW.text=''"
				}
				if _, err := s4r6TriggerDB(t, path).Exec("CREATE TRIGGER reject BEFORE INSERT ON " + target + " BEGIN SELECT RAISE(ABORT,'failed'); END"); err != nil {
					t.Fatal(err)
				}
			}
			r, submitErr := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: d.Text, DeviceID: "phone", BaseDraftRev: d.Rev, ClearDraft: true, Mode: model.SubmitInputModeAuto})
			q, err := st.LoadQueueState("s")
			if err != nil {
				t.Fatal(err)
			}
			dr, err := st.GetDraft("s")
			if err != nil {
				t.Fatal(err)
			}
			if fail == "control" {
				if submitErr != nil || q.Paused || len(q.Items) != 2 || dr.Text != "" || dr.Rev != d.Rev+1 || r.Draft.Rev != dr.Rev {
					t.Fatal(submitErr, q, dr)
				}
				return
			}
			clk.Advance(2 * time.Second)
			k.reapLeases(clk.NowMs())
			a, _ := k.getActor("s")
			a.mu.Lock()
			defer a.mu.Unlock()
			if submitErr == nil || !reflect.DeepEqual(q, before) || dr.Text != d.Text || dr.Rev != d.Rev || !a.state.Queue.Paused ||
				a.state.Queue.Version != before.Version || len(a.state.Queue.Items) != 1 || a.state.Draft.Text != d.Text || rt.sendCalls.Load() != 0 {
				t.Fatal(submitErr, q, dr, a.state.Queue, a.state.Draft)
			}
		})
	}
}

func TestS4R7PullSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "queue.db")
	caps := model.Capabilities{SendMessage: true, TurnLifecycleEvents: true}
	k, rt, _, st := invariantKernelAt(t, caps, path)
	_, r := s4r6Enqueue(t, k, rt)
	d, _, err := k.PutDraft("s", "phone", "prior", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	q, pulled, _, err := k.PullQueueItemToDraft("s", r.QueueItemID, "phone", d.Rev)
	if err != nil || len(q.Items) != 0 || pulled.Text != "prior\noriginal" {
		t.Fatal(err, q, pulled)
	}
	k.Close()
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	k, _, _, st = invariantKernelAt(t, caps, path)
	if err := k.Bootstrap(t.Context()); err != nil {
		t.Fatal(err)
	}
	_, merged, err := k.PutDraft("s", "phone", "late", nil, d.Rev)
	saved, loadErr := st.GetDraft("s")
	if err != nil || loadErr != nil || !merged || saved.LastPullRev != pulled.Rev || saved.Text != "prior\noriginal\n---\nlate" {
		t.Fatal(err, loadErr, merged, saved)
	}
}
