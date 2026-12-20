package kernel

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func s4r9Caps() model.Capabilities {
	return model.Capabilities{SendMessage: true, Interrupt: model.InterruptCapabilityGracefulRPC, TurnLifecycleEvents: true}
}

func s4r9Interrupt(t *testing.T, k *Kernel, id string, p SubmitInputParams) (*SubmitInputResult, error) {
	t.Helper()
	p.SessionID, p.Mode = "s", model.SubmitInputModeInterruptAndSend
	if id == "" {
		return k.SubmitInput(t.Context(), p)
	}
	turn, disposition, q, rev, err := k.FlushQueueItem(t.Context(), "s", id, p.Mode)
	return &SubmitInputResult{TurnID: turn, Disposition: disposition, Queue: q, AppliedRev: rev}, err
}

func s4r9MoveTail(t *testing.T, k *Kernel) model.QueueState {
	t.Helper()
	q, err := k.st.LoadQueueState("s")
	if err != nil || len(q.Items) < 3 || !q.Items[0].FlushOnIdle {
		t.Fatal(err, q)
	}
	moved, _, err := k.MoveQueueItem("s", q.Items[2].ItemID, 1, q.Version)
	if err != nil || moved.Items[0].ItemID != q.Items[0].ItemID || moved.Items[0].FlushOnIdle {
		t.Fatal(err, moved)
	}
	return moved
}

func TestS4R9SharedStop(t *testing.T) {
	for _, scenario := range []string{"restart", "rollback", "next turn", "next turn rollback failure"} {
		for _, kind := range []string{"new", "existing"} {
			t.Run(scenario+"/"+kind, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "live.db")
				crash := filepath.Join(t.TempDir(), "snapshot.db")
				k, rt, clk, st := invariantKernelAt(t, s4r9Caps(), path)
				f, original := s4r6Enqueue(t, k, rt)
				for _, text := range []string{"second", "third"} {
					if _, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeEnqueue, Text: text}); err != nil {
						t.Fatal(err)
					}
				}
				var id string
				if kind == "existing" {
					id = original.QueueItemID
				}
				interrupt := func() error {
					_, err := s4r9Interrupt(t, k, id, SubmitInputParams{Text: "urgent"})
					return err
				}
				complete := func() {
					k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native", Outcome: "completed"})
				}
				db := s4r6TriggerDB(t, path)
				blockRollback := func() {
					if _, err := db.Exec("CREATE TRIGGER reject_undo BEFORE DELETE ON queue_items BEGIN SELECT RAISE(ABORT,'failed rollback'); END"); err != nil {
						t.Fatal(err)
					}
				}
				rt.failCancel.Store(scenario != "restart")
				if scenario == "rollback" {
					if _, _, err := k.SetQueuePaused("s", true, "manual"); err != nil {
						t.Fatal(err)
					}
				}
				join := scenario == "restart" || scenario == "rollback"
				rt.onCancelHook = func() {
					if join {
						if err := interrupt(); err != nil {
							t.Fatal(err)
						}
					}
					if scenario == "rollback" {
						blockRollback()
						return
					}
					q := s4r9MoveTail(t, k)
					head := q.Items[0]
					if head.CancelRev == nil || *head.CancelRev != head.EditRev {
						t.Fatal("missing reservation after move", head)
					}
					if join {
						if _, err := db.Exec("VACUUM INTO ?", crash); err != nil {
							t.Fatal(err)
						}
						return
					}
					complete()
					k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "other", NativeTurnID: "next"})
					if scenario == "next turn rollback failure" {
						blockRollback()
					}
				}
				var err error
				if join {
					_, _, err = k.CancelTurn(t.Context(), "s", "native")
				} else {
					err = interrupt()
				}
				if (err != nil) != rt.failCancel.Load() || rt.cancelCalls.Load() != 1 {
					t.Fatal(err, rt.cancelCalls.Load())
				}
				if scenario == "restart" {
					recovered, _, _, disk := invariantKernelAt(t, s4r9Caps(), crash)
					if err := recovered.Bootstrap(t.Context()); err != nil {
						t.Fatal(err)
					}
					q, err := disk.LoadQueueState("s")
					if err != nil || !q.Paused || q.Items[0].State != model.QueueItemStateNeedsConfirm || q.Items[0].CancelRev != nil {
						t.Fatal(err, q)
					}
					return
				}
				if _, err := db.Exec("DROP TRIGGER IF EXISTS reject_undo"); err != nil {
					t.Fatal(err)
				}
				a, _ := k.getActor("s")
				a.mu.Lock()
				q, fg, live := cloneQueue(a.state.Queue), a.state.Foreground, len(a.state.cancels)
				a.mu.Unlock()
				if live != 0 || q.Items[0].CancelRev != nil || q.Items[0].FlushOnIdle {
					t.Fatal(live, q)
				}
				if join {
					complete()
					k.tryFlushPendingOnIdle(a)
					clk.Advance(time.Second)
					k.tryDequeue("s")
					if !q.Paused || q.PausedBySystem || rt.sendCalls.Load() != 0 {
						t.Fatal(q, rt.sendCalls.Load())
					}
					return
				}
				if fg.TurnID != "other" {
					t.Fatal("late rollback changed the foreground", fg)
				}
				if scenario == "next turn rollback failure" {
					if q.Items[0].State != model.QueueItemStateNeedsConfirm {
						t.Fatal(q)
					}
					if _, _, err := k.ResolveDispatchConfirmation("s", q.Items[0].ItemID, model.DispatchConfirmActionDiscard); err != nil {
						t.Fatal(err)
					}
					return
				}
				disk, err := st.LoadQueueState("s")
				wantHead := "original"
				if kind == "new" {
					// Removing the insertion exposes the reordered tail.
					wantHead = "second"
				}
				if err != nil || len(disk.Items) != 3 || disk.Items[0].Text != wantHead || disk.Items[0].CancelRev != nil || disk.Items[0].FlushOnIdle {
					t.Fatal(err, disk)
				}
				k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "other", NativeTurnID: "next", Outcome: "completed"})
				clk.Advance(time.Second)
				k.tryDequeue("s")
				waitForSingleSend(t, rt)
			})
		}
	}
}

func TestS4R9MultipleJoiners(t *testing.T) {
	for _, reply := range []string{"success", "rejected"} {
		t.Run(reply, func(t *testing.T) {
			k, rt, _, st := newInvariantKernel(t, s4r9Caps())
			f, original := s4r6Enqueue(t, k, rt)
			if _, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeEnqueue, Text: "tail"}); err != nil {
				t.Fatal(err)
			}
			rt.failCancel.Store(reply == "rejected")
			var first string
			rt.onCancelHook = func() {
				out, err := s4r9Interrupt(t, k, "", SubmitInputParams{Text: "first"})
				if err != nil {
					t.Fatal(err)
				}
				first = out.QueueItemID
				s4r9MoveTail(t, k)
				if _, err := s4r9Interrupt(t, k, original.QueueItemID, SubmitInputParams{}); err != nil {
					t.Fatal(err)
				}
			}
			_, _, err := k.CancelTurn(t.Context(), "s", "native")
			if (err != nil) != rt.failCancel.Load() || rt.cancelCalls.Load() != 1 {
				t.Fatal(err, rt.cancelCalls.Load())
			}
			if err == nil {
				k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native", Outcome: "cancelled"})
				waitForSingleSend(t, rt)
				if _, _, err := k.RemoveQueueItem("s", first, 0); err != nil {
					t.Fatal(err)
				}
			} else {
				q, e := st.LoadQueueState("s")
				if e != nil || !q.Paused || q.Items[0].CancelRev != nil || q.Items[0].FlushOnIdle ||
					q.Items[1].ItemID != first || q.Items[1].State != model.QueueItemStateNeedsConfirm || q.Items[1].CancelRev != nil {
					t.Fatal(e, q)
				}
			}
			a, _ := k.getActor("s")
			a.mu.Lock()
			defer a.mu.Unlock()
			if len(a.state.cancels) != 0 {
				t.Fatal("retired reservations", a.state.cancels)
			}
		})
	}
}

func TestS4R9RetiredInterruptDraft(t *testing.T) {
	for _, op := range []string{"pull", "remove", "edit"} {
		t.Run(op, func(t *testing.T) {
			k, rt, _, st := newInvariantKernel(t, s4r9Caps())
			s4r6Enqueue(t, k, rt)
			p := SubmitInputParams{Text: "keep this", DeviceID: "phone", ClearDraft: true}
			if op != "pull" {
				d, _, err := k.PutDraft("s", p.DeviceID, p.Text, nil, 0)
				if err != nil {
					t.Fatal(err)
				}
				p.BaseDraftRev = d.Rev
			}
			rt.onCancelHook = func() {
				q, err := st.LoadQueueState("s")
				if err != nil {
					t.Fatal(err)
				}
				id := q.Items[0].ItemID
				switch op {
				case "pull":
					var pulled model.SessionDraft
					_, pulled, _, err = k.PullQueueItemToDraft("s", id, p.DeviceID, 0)
					if _, ok := ClearDraftOnSubmit(pulled, true, 0, p.DeviceID, p.Text, 1); ok {
						t.Fatal("unseen pull treated as autosave")
					}
				case "remove":
					_, _, err = k.RemoveQueueItem("s", id, q.Version)
				case "edit":
					_, _, err = k.EditQueueItem("s", id, q.Version, "different", nil, model.QueueConfigModeInherit, nil)
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			out, err := s4r9Interrupt(t, k, "", p)
			d, e := st.GetDraft("s")
			if err != nil || e != nil || d.Text != p.Text || d.Rev != 1 || out.Draft.Rev != d.Rev || rt.sendCalls.Load() != 0 {
				t.Fatal(err, e, d, out)
			}
		})
	}
}

func TestS4R9InterruptReceipt(t *testing.T) {
	for _, kind := range []string{"new", "existing"} {
		for _, reply := range []string{"success", "too late"} {
			t.Run(kind+"/"+reply, func(t *testing.T) {
				k, rt, _, st := newInvariantKernel(t, s4r9Caps())
				f := auditFact("s", rt.accID)
				k.IngestFact(f)
				k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native"})
				p := SubmitInputParams{SessionID: "s", Text: "send once", DeviceID: "phone", Mode: model.SubmitInputModeEnqueue}
				var id, turn string
				if kind == "existing" {
					en, err := k.SubmitInput(t.Context(), p)
					if err != nil {
						t.Fatal(err)
					}
					id = en.QueueItemID
				} else {
					d, _, err := k.PutDraft("s", p.DeviceID, p.Text, nil, 0)
					if err != nil {
						t.Fatal(err)
					}
					p.ClearDraft, p.BaseDraftRev = true, d.Rev
				}
				sent := make(chan driver.SendTurnReq, 1)
				rt.onSend = func(req driver.SendTurnReq) { sent <- req }
				rt.failCancel.Store(reply == "too late")
				rt.onCancelHook = func() {
					k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native", Outcome: "completed"})
					req := waitSignal(t, sent)
					turn = req.TurnID
					k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: turn, NativeTurnID: "nt_" + turn})
					f.Kind = model.SessionKindSubagent
					k.IngestFact(f)
				}
				out, err := s4r9Interrupt(t, k, id, p)
				q, e := st.LoadQueueState("s")
				if err != nil || e != nil || rt.sendCalls.Load() != 1 || turn == "" || out.TurnID != turn || out.Disposition != model.SubmitDispositionDispatching ||
					len(q.Items) != 0 || len(out.Queue.Items) != 0 || out.Queue.Version != q.Version || out.AppliedRev != k.proj.CurrentRev() {
					t.Fatal(err, e, out, q, turn)
				}
				if kind == "new" && (out.Draft.Rev != p.BaseDraftRev+1 || out.Draft.Text != "") {
					t.Fatal(out.Draft)
				}
			})
		}
	}
}
