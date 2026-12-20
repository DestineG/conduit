package kernel

import (
	"database/sql"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func s4r6Enqueue(t *testing.T, k *Kernel, rt *invFakeRuntime) (model.FactSessionDiscovered, *SubmitInputResult) {
	t.Helper()
	f := auditFact("s", rt.accID)
	k.IngestFact(f)
	k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native"})
	r, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeEnqueue, Text: "original"})
	if err != nil {
		t.Fatal(err)
	}
	return f, r
}

func TestS4R6SteerAdmissionAfterOpen(t *testing.T) {
	for _, change := range []string{"input", "approval", "subagent", "control"} {
		t.Run(change, func(t *testing.T) {
			caps := model.Capabilities{SendMessage: true, Steer: true, TurnLifecycleEvents: true}
			k, rt, _, st := newInvariantKernel(t, caps)
			d := &blockedOpenDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, make(chan struct{}), make(chan struct{})}
			k.agents.RegisterDriver(d)
			f, r := s4r6Enqueue(t, k, rt)
			done := make(chan error, 1)
			go func() {
				_, _, _, _, err := k.FlushQueueItem(t.Context(), "s", r.QueueItemID, model.SubmitInputModeSteer)
				done <- err
			}()
			waitSignal(t, d.entered)
			code := model.ErrorCodeConflict
			switch change {
			case "input":
				k.IngestFact(model.FactInputsObserved{FactMeta: f.FactMeta, Inputs: []model.PendingInput{{RequestID: "pending"}}})
			case "approval":
				k.IngestFact(model.FactApprovalRequested{FactMeta: f.FactMeta, Approval: model.Approval{SessionID: "s", TurnID: "turn", ApprovalID: "pending", State: model.ApprovalStatePending}})
			case "subagent":
				code = model.ErrorCodeForbidden
				f.Kind = model.SessionKindSubagent
				k.IngestFact(f)
			}
			close(d.resume)
			err := waitSignal(t, done)
			q, loadErr := st.LoadQueueState("s")
			if loadErr != nil {
				t.Fatal(loadErr)
			}
			if change == "control" {
				if err != nil || rt.steerCalls.Load() != 1 || len(q.Items) != 0 {
					t.Fatal(err, q)
				}
				return
			}
			if de, ok := err.(*model.DomainError); !ok || de.Code != code || rt.steerCalls.Load() != 0 ||
				len(q.Items) != 1 || q.Items[0].SteerRev != nil || q.Version != r.Queue.Version {
				t.Fatal("invalid reservation", err, rt.steerCalls.Load(), q)
			}
		})
	}
}

func TestS4R6SteerSettlementAfterDiscovery(t *testing.T) {
	for _, outcome := range []string{"accepted", "rejected", "timeout"} {
		t.Run(outcome, func(t *testing.T) {
			caps := model.Capabilities{SendMessage: true, Steer: true, TurnLifecycleEvents: true}
			k, rt, _, st := newInvariantKernel(t, caps)
			f, r := s4r6Enqueue(t, k, rt)
			rt.failSteer.Store(outcome == "rejected")
			rt.failSteerTimeout.Store(outcome == "timeout")
			k.agents.RegisterDriver(&editingDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, func() error {
				f.Kind = model.SessionKindSubagent
				k.IngestFact(f)
				return nil
			}})
			_, disposition, _, _, err := k.FlushQueueItem(t.Context(), "s", r.QueueItemID, model.SubmitInputModeSteer)
			q, e := st.LoadQueueState("s")
			if e != nil || rt.steerCalls.Load() != 1 {
				t.Fatal(e, rt.steerCalls.Load())
			}
			if outcome == "accepted" {
				if err != nil || disposition != model.SubmitDispositionSteered || len(q.Items) != 0 {
					t.Fatal(err, disposition, q)
				}
				return
			}
			want := model.QueueItemStateQueued
			if outcome == "timeout" {
				want = model.QueueItemStateNeedsConfirm
			}
			if err == nil || len(q.Items) != 1 || q.Items[0].SteerRev != nil || q.Items[0].State != want {
				t.Fatal(err, q)
			}
		})
	}
}

func s4r6TriggerDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	// Trigger changes can contend with the actor's background event flush.
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestS4R6EditRollbackDuringSteer(t *testing.T) {
	dir := t.TempDir()
	path, crash := filepath.Join(dir, "queue.db"), filepath.Join(dir, "recovery.db")
	caps := model.Capabilities{SendMessage: true, Steer: true, TurnLifecycleEvents: true}
	k, rt, _, st := invariantKernelAt(t, caps, path)
	_, r := s4r6Enqueue(t, k, rt)
	db := s4r6TriggerDB(t, path)
	if _, err := db.Exec(`CREATE TRIGGER abort_edit BEFORE INSERT ON queue_items
 WHEN NEW.edit_rev>NEW.steer_rev BEGIN SELECT RAISE(ABORT,'failed edit'); END`); err != nil {
		t.Fatal(err)
	}
	k.agents.RegisterDriver(&editingDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, func() error {
		_, _, err := k.EditQueueItem("s", r.QueueItemID, r.Queue.Version, "replacement", nil, model.QueueConfigModeInherit, nil)
		if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeInternal {
			t.Fatalf("edit returned %v", err)
		}
		a, _ := k.getActor("s")
		a.mu.Lock()
		live := cloneQueue(a.state.Queue)
		a.mu.Unlock()
		disk, err := st.LoadQueueState("s")
		if err != nil {
			t.Fatal(err)
		}
		for _, q := range []model.QueueState{live, disk} {
			if q.Version != r.Queue.Version || len(q.Items) != 1 || q.Items[0].Text != "original" ||
				q.Items[0].EditRev != 0 || q.Items[0].SteerRev == nil || *q.Items[0].SteerRev != 0 {
				t.Fatal("failed edit changed reservation", q)
			}
		}
		_, err = db.Exec("VACUUM INTO ?", crash)
		return err
	}})
	if _, _, _, _, err := k.FlushQueueItem(t.Context(), "s", r.QueueItemID, model.SubmitInputModeSteer); err != nil {
		t.Fatal(err)
	}
	if q, err := st.LoadQueueState("s"); err != nil || len(q.Items) != 0 {
		t.Fatal(err, q)
	}
	recovered, rt2, _, st2 := invariantKernelAt(t, caps, crash)
	if err := recovered.Bootstrap(t.Context()); err != nil {
		t.Fatal(err)
	}
	q, err := st2.LoadQueueState("s")
	if err != nil || len(q.Items) != 1 || q.Items[0].Text != "original" || q.Items[0].SteerRev != nil ||
		q.Items[0].State != model.QueueItemStateNeedsConfirm || rt2.sendCalls.Load() != 0 {
		t.Fatal(err, q)
	}
}

func TestS4R6QueueMutationRollbacks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "queue.db")
	k, rt, _, st := invariantKernelAt(t, model.Capabilities{SendMessage: true, Interrupt: model.InterruptCapabilityGracefulRPC}, path)
	_, r := s4r6Enqueue(t, k, rt)
	enqueue := func() error {
		_, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeEnqueue, Text: "second"})
		return err
	}
	if err := enqueue(); err != nil {
		t.Fatal(err)
	}
	db := s4r6TriggerDB(t, path)
	a, _ := k.getActor("s")
	snapshot := func() model.QueueState {
		a.mu.Lock()
		defer a.mu.Unlock()
		return cloneQueue(a.state.Queue)
	}
	before := snapshot()
	disk, err := st.LoadQueueState("s")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("CREATE TRIGGER fail_queue BEFORE INSERT ON queue_meta BEGIN SELECT RAISE(ABORT,'fail'); END"); err != nil {
		t.Fatal(err)
	}
	check := func(err error) {
		t.Helper()
		if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeInternal {
			t.Fatal(err)
		}
		saved, e := st.LoadQueueState("s")
		if e != nil || !reflect.DeepEqual(saved, disk) || !reflect.DeepEqual(snapshot(), before) {
			t.Fatal("queue changed after rollback", e, saved, snapshot())
		}
	}
	check(enqueue())
	_, _, err = k.MoveQueueItem("s", r.QueueItemID, 1, before.Version)
	check(err)
	_, _, err = k.RemoveQueueItem("s", r.QueueItemID, before.Version)
	check(err)
	_, _, err = k.SetQueuePaused("s", true, "manual")
	check(err)
	_, _, _, _, err = k.FlushQueueItem(t.Context(), "s", r.QueueItemID, model.SubmitInputModeInterruptAndSend)
	check(err)
	if _, err := db.Exec("DROP TRIGGER fail_queue; CREATE TRIGGER fail_draft BEFORE INSERT ON drafts BEGIN SELECT RAISE(ABORT,'fail'); END"); err != nil {
		t.Fatal(err)
	}
	_, _, _, err = k.PullQueueItemToDraft("s", r.QueueItemID, "phone", 0)
	check(err)
}
