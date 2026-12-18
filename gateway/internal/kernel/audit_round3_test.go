package kernel

import (
	"database/sql"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func auditFact(id, acc string) model.FactSessionDiscovered {
	return model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: id}, AgentID: "inv", AccountID: acc, NativeID: id, Kind: model.SessionKindUser, CreatedAtMs: 1}
}

func TestSwitchRefusesLiveTargetAndLostSlot(t *testing.T) {
	for _, scenario := range []string{"items", "annotation", "busy", "missing source", "hot", "draft", "queue", "managed", "unloaded snapshot"} {
		t.Run(scenario, func(t *testing.T) {
			k, rt, _, st := newInvariantKernel(t, model.Capabilities{})
			f := auditFact("old", rt.accID)
			if scenario == "hot" {
				k.accounts.Pool().RegisterDriver(portDriver{&invFakeDriver{id: "codex", rt: rt}})
				f.AgentID = "codex"
				f.AccountID = "codex/a"
				for _, id := range []string{"codex/a", "codex/b"} {
					if err := st.UpsertAccount(&model.Account{AgentID: "codex", AccountID: id, HomeDir: t.TempDir()}); err != nil {
						t.Fatal(err)
					}
				}
			}
			if scenario == "missing source" {
				f.AccountID = "absent"
			}
			k.IngestFact(f)
			a, _ := k.getActor("old")
			target, err := st.GetAccount("inv/acc2")
			if err != nil {
				t.Fatal(err)
			}
			target.SwitchMode = model.AccountSwitchModeRebind
			if scenario == "hot" {
				target, err = st.GetAccount("codex/b")
				if err != nil {
					t.Fatal(err)
				}
				target.SwitchMode = model.AccountSwitchModeHot
				b := auditFact("b", target.AccountID)
				b.AgentID = "codex"
				b.NativeID = "old"
				k.IngestFact(b)
			}
			rt.onCreate = func(driver.CreateSessionReq) driver.CreateSessionResult {
				if scenario == "missing source" {
					t.Fatal("source resolution bypassed")
				}
				if scenario == "unloaded snapshot" {
					if err := st.UpsertSession(&model.SessionRecord{SessionID: "b", NativeID: "b", AgentID: "inv", AccountID: target.AccountID}); err != nil {
						t.Fatal(err)
					}
					if err := st.SaveSessionSnapshot(&model.SessionSnapshot{Detail: model.SessionDetail{Row: model.SessionRow{SessionID: "b"}}}); err != nil {
						t.Fatal(err)
					}
					return driver.CreateSessionResult{NativeID: "b"}
				}
				if scenario == "busy" {
					a.mu.Lock()
					a.state.Foreground.Kind = FGActive
					a.mu.Unlock()
				} else {
					b := auditFact("b", target.AccountID)
					if scenario == "managed" {
						b.Origin = model.SessionOriginManaged
					}
					k.IngestFact(b)
					other, _ := k.getActor("b")
					other.mu.Lock()
					defer other.mu.Unlock()
					switch scenario {
					case "items":
						other.state.Items = []model.Item{{ItemID: "live"}}
					case "annotation":
						title := "mine"
						if err := st.UpsertAnnotation(&model.SessionAnnotation{SessionID: "b", Title: &title}); err != nil {
							t.Fatal(err)
						}
					case "draft":
						other.state.Draft.Text = "draft"
					case "queue":
						other.state.Queue.Items = []model.QueueItem{{ItemID: "queued"}}
					}
				}
				return driver.CreateSessionResult{NativeID: "b"}
			}
			if _, err := k.performAccountSwitchNow(t.Context(), a, target, false, true); err == nil {
				t.Fatal("unsafe switch")
			}
			if rec, err := st.GetSession("old"); err != nil || rec.AccountID != f.AccountID {
				t.Fatal(rec, err)
			}
			if scenario != "busy" && scenario != "missing source" {
				if rec, err := st.GetSession("b"); err != nil || rec.DeletedAtMs != 0 {
					t.Fatal(rec, err)
				}
			}
		})
	}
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
		p.state.Record.AccountID = "inv/acc2"
		p.mu.Unlock()
		return got, true
	}
	k.propagateChildBusyWithLookup("child", lookup)
	p.mu.Lock()
	p.state.Record.AccountID = rt.accID
	p.mu.Unlock()
	k.propagateChildTasksWithLookup("child", lookup)
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.state.ChildrenBusy)+len(p.state.ChildrenTasks) != 0 {
		t.Fatal("cross-account propagation")
	}
}

func TestConfigConcurrentWithLookupWriterAndSwitch(t *testing.T) {
	k, rt, _, st := newInvariantKernel(t, model.Capabilities{})
	k.IngestFact(auditFact("a", rt.accID))
	a, _ := k.getActor("a")
	target, err := st.GetAccount("inv/acc2")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	start := make(chan struct{})
	rt.onCreate = func(driver.CreateSessionReq) driver.CreateSessionResult {
		f := auditFact("stub", target.AccountID)
		f.CreatedAtMs = k.clk.NowMs()
		k.IngestFact(f)
		close(start)
		return driver.CreateSessionResult{NativeID: "stub"}
	}
	wg.Add(3)
	go func() {
		defer wg.Done()
		<-start
		for range 100 {
			k.findActorByNativeAccount("inv", "inv/acc1", "a")
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for range 100 {
			k.mu.Lock()
			k.mu.Unlock()
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for range 30 {
			if _, _, err := k.SetSessionConfig(t.Context(), "a", nil, nil, 0); err != nil {
				t.Error(err)
			}
		}
	}()
	if _, err := k.performAccountSwitchNow(t.Context(), a, target, false, true); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	if rec, err := st.GetSession("a"); err != nil || rec.AccountID != target.AccountID || rec.NativeID != "stub" || rec.ActiveConfig.ConfigRev != 30 {
		t.Fatal(rec, err)
	}
}

func TestSyntheticTombstoneBlocksColdScan(t *testing.T) {
	k, rt, clk, st := newInvariantKernel(t, model.Capabilities{})
	f := auditFact("codex:t1", "inv/acc2")
	f.AgentID = "codex"
	f.NativeID = "t1"
	k.IngestFact(f)
	if err := st.UpsertSession(&model.SessionRecord{SessionID: "ses_aaa", AgentID: "codex", AccountID: rt.accID, NativeID: "t1"}); err != nil {
		t.Fatal(err)
	}
	if err := st.MarkSessionDeleted("ses_aaa", clk.NowMs()); err != nil {
		t.Fatal(err)
	}
	f.AccountID = rt.accID
	k.IngestFact(f)
	if _, ok := k.findActorByNativeAccount("codex", rt.accID, "t1"); ok {
		t.Fatal("synthetic row recreated")
	}
}

func TestReconcileCommitFreshnessAndPersistenceRetry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.db")
	k, rt, clk, st := invariantKernelAt(t, model.Capabilities{}, path)
	if _, err := k.accounts.Pool().Acquire(t.Context(), driver.AccountEnv{AgentID: "inv", AccountID: rt.accID}); err != nil {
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
	snap := model.FactTopLevelSnapshot{FactMeta: model.FactMeta{TsMs: clk.NowMs()}, AgentID: "inv", AccountID: rt.accID, TopLevelNativeIDs: []string{"discovery"}}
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
func TestConfigDuringStubRemoval(t *testing.T) {
	k, rt, _, st := newInvariantKernel(t, model.Capabilities{})
	k.IngestFact(auditFact("a", rt.accID))
	a, _ := k.getActor("a")
	target, err := st.GetAccount("inv/acc2")
	if err != nil {
		t.Fatal(err)
	}
	ready := make(chan *SessionActor, 1)
	rt.onCreate = func(driver.CreateSessionReq) driver.CreateSessionResult {
		f := auditFact("stub", target.AccountID)
		f.CreatedAtMs = k.clk.NowMs()
		k.IngestFact(f)
		stub, _ := k.getActor("stub")
		stub.commitMu.Lock()
		ready <- stub
		return driver.CreateSessionResult{NativeID: "stub"}
	}
	done := make(chan error, 1)
	go func() { _, err := k.performAccountSwitchNow(t.Context(), a, target, false, true); done <- err }()
	var stub *SessionActor
	select {
	case stub = <-ready:
	case err := <-done:
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		if _, ok := k.getActor("stub"); !ok {
			break
		}
		if time.Now().After(deadline) {
			stub.commitMu.Unlock()
			t.Fatal("stub not removed")
		}
		time.Sleep(time.Millisecond)
	}
	_, _, err = k.SetSessionConfig(t.Context(), "a", nil, nil, 0)
	stub.commitMu.Unlock()
	if switchErr := <-done; switchErr != nil || err != nil {
		t.Fatal(switchErr, err)
	}
	if rec, err := st.GetSession("a"); err != nil || rec.AccountID != target.AccountID || rec.NativeID != "stub" {
		t.Fatal(rec, err)
	}
}
