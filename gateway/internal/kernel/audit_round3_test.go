package kernel

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func auditFact(id, acc string) model.FactSessionDiscovered {
	return model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: id, AgentID: "inv", NativeID: id, SourceID: acc}, Kind: model.SessionKindUser, CreatedAtMs: 1}
}

func TestChangedParentBetweenLookupAndMutation(t *testing.T) {
	k, rt, _, _ := newInvariantKernel(t, model.Capabilities{})
	k.IngestFact(auditFact("parent", rt.accID))
	f := auditFact("child", rt.accID)
	f.ParentNativeID = "parent"
	k.IngestFact(f)
	a, _ := k.getActor("child")
	a.mu.Lock()
	a.state.Foreground.Kind = FGActive
	a.state.LiveTasks = map[string]model.LiveTask{"task": {TaskID: "task"}}
	a.mu.Unlock()
	p, _ := k.getActor("parent")
	lookup := func(agent, acc, ref string) (*SessionActor, bool) {
		got, ok := k.findParentActor(agent, acc, ref)
		if !ok || got != p {
			t.Fatal("lookup")
		}
		p.mu.Lock()
		p.state.Record.SourceID = "inv/acc2"
		p.mu.Unlock()
		return got, true
	}
	k.propagateChildBusyWithLookup("child", lookup)
	p.mu.Lock()
	p.state.Record.SourceID = rt.accID
	p.mu.Unlock()
	k.propagateChildTasksWithLookup("child", lookup)
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.state.ChildrenBusy)+len(p.state.ChildrenTasks) != 0 {
		t.Fatal("cross-account propagation")
	}
}

func TestSyntheticTombstoneBlocksColdScan(t *testing.T) {
	k, rt, clk, st := newInvariantKernel(t, model.Capabilities{})
	f := auditFact("codex:t1", "inv/acc2")
	f.AgentID = "inv"
	f.NativeID = "t1"
	k.IngestFact(f)
	if err := st.UpsertSession(&model.SessionRecord{SessionID: "ses_aaa", AgentID: "inv", SourceID: rt.accID, NativeID: "t1"}); err != nil {
		t.Fatal(err)
	}
	if err := st.MarkSessionDeleted("ses_aaa", clk.NowMs()); err != nil {
		t.Fatal(err)
	}
	f.SourceID = rt.accID
	k.IngestFact(f)
	if _, ok := k.findActorByNativeSource("inv", rt.accID, "t1"); ok {
		t.Fatal("synthetic row recreated")
	}
}

func TestReconcileCommitFreshnessAndPersistenceRetry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.db")
	k, rt, clk, st := invariantKernelAt(t, model.Capabilities{}, path)
	if _, err := k.agents.AcquireRuntime(t.Context(), rt.accID); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	exec := func(query string) {
		t.Helper()
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	exec("PRAGMA busy_timeout = 5000")
	off := false
	if err := st.UpsertAnnotation(&model.SessionAnnotation{SessionID: "archive", Archived: &off, UpdatedAtMs: clk.NowMs()}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"archive", "branch", "discovery"} {
		k.IngestFact(auditFact(id, rt.accID))
	}
	snap := model.FactTopLevelSnapshot{FactMeta: model.FactMeta{TsMs: clk.NowMs(), AgentID: "inv", SourceID: rt.accID}, TopLevelNativeIDs: []string{"discovery"}}
	run := func() { k.reconcileTopLevelSnapshot(snap, &reconcileSlot{}, 0) }
	applied := 0
	rt.onApplied = func() { applied++ }
	rt.reconcile = func([]string) map[string]driver.ReconcileResult {
		return map[string]driver.ReconcileResult{"archive": {Action: driver.ReconcileDelete}}
	}
	rt.beforeValidation = func() { rt.epoch.Add(1) }
	run()
	if rec, err := st.GetSession("archive"); err != nil || rec.DeletedAtMs != 0 || applied != 0 {
		t.Fatal(rec, err, applied)
	}
	rt.beforeValidation = nil
	rt.reconcile = func([]string) map[string]driver.ReconcileResult {
		return map[string]driver.ReconcileResult{"archive": {Action: driver.ReconcileArchive}, "branch": {Action: driver.ReconcileReclassify, NewKind: model.SessionKindBranch}}
	}
	exec("CREATE TRIGGER fail_save BEFORE UPDATE ON sessions BEGIN SELECT RAISE(FAIL,'forced'); END")
	f := auditFact("discovery", rt.accID)
	f.HasRemoteAnnotations = true
	f.Archived = true
	k.IngestFact(f)
	run()
	if applied != 0 {
		t.Fatal("acknowledged failed writes")
	}
	for _, id := range []string{"archive", "branch", "discovery"} {
		a, _ := k.getActor(id)
		a.mu.Lock()
		if a.state.RemoteArchived || a.state.Record.RemoteArchived || a.state.Record.Kind != model.SessionKindUser {
			t.Error(id)
		}
		a.mu.Unlock()
	}
	exec("DROP TRIGGER fail_save")
	k.IngestFact(f)
	run()
	for _, id := range []string{"archive", "branch", "discovery"} {
		rec, err := st.GetSession(id)
		if err != nil || rec.RemoteArchived != (id != "branch") || (rec.Kind == model.SessionKindBranch) != (id == "branch") {
			t.Fatal(id, rec, err)
		}
	}
	if ann, err := st.GetAnnotation("archive"); err != nil || ann.Archived == nil || applied != 1 {
		t.Fatal(ann, err, applied)
	}
	clk.Advance(5001 * time.Millisecond)
	run()
	if ann, err := st.GetAnnotation("archive"); err != nil || ann.Archived != nil {
		t.Fatal(ann, err)
	}
}

// Pause Close at FlushEvents after the switch transaction and stub removal.
// A config writer at this point must already see the new in-memory owner.
