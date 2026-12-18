package kernel

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

type copyingDriver struct {
	*invFakeDriver
	copyHistory func() string
}

func (d copyingDriver) PortHistory(_ context.Context, r driver.PortHistoryReq) (driver.PortHistoryResult, error) {
	return driver.PortHistoryResult{Attempted: true, Result: "copied", PortedNativeID: r.NativeID, PortedPath: d.copyHistory()}, nil
}

func TestPortBindingAndRollback(t *testing.T) {
	for _, scenario := range []string{"existing", "racing", "failed", "success"} {
		t.Run(scenario, func(t *testing.T) {
			k, rt, _, st := newInvariantKernel(t, model.Capabilities{})
			for _, id := range []string{"a", "b"} {
				if err := st.UpsertAccount(&model.Account{AgentID: "codex", AccountID: id, HomeDir: t.TempDir(), SwitchMode: model.AccountSwitchModePort}); err != nil {
					t.Fatal(err)
				}
			}
			target, err := st.GetAccount("b")
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(target.HomeDir, "rollout.jsonl")
			source := auditFact("source", "a")
			source.AgentID = "codex"
			k.IngestFact(source)
			a, _ := k.getActor("source")
			a.mu.Lock()
			a.state.ChildrenBusy = map[string]string{"child": "busy"}
			a.state.ChildrenTasks = map[string][]model.LiveTask{"child": {{}}}
			a.mu.Unlock()
			bind := func() {
				f := auditFact("other", target.AccountID)
				f.AgentID = "codex"
				f.NativeID = "source"
				k.IngestFact(f)
			}
			if scenario == "existing" {
				bind()
			}
			calls := 0
			k.accounts.Pool().RegisterDriver(copyingDriver{&invFakeDriver{id: "codex", rt: rt}, func() string {
				calls++
				if err := os.WriteFile(path, []byte("history"), 0600); err != nil {
					t.Fatal(err)
				}
				if scenario == "racing" {
					bind()
				}
				if scenario == "failed" {
					if err := st.MarkSessionDeleted("source", 1); err != nil {
						t.Fatal(err)
					}
				}
				return path
			}})
			res, err := k.performAccountSwitchNow(t.Context(), a, target, false)
			if (err != nil) != (scenario == "failed") || (calls == 0) != (scenario == "existing") {
				t.Fatal(err, calls)
			}
			if _, err := os.Stat(path); scenario == "success" {
				if err != nil || res.ResolvedMode != model.AccountSwitchModePort {
					t.Fatal(err, res)
				}
			} else if !os.IsNotExist(err) {
				t.Fatal("rollout left behind", err)
			}
			if scenario == "failed" {
				return
			}
			if scenario != "success" && res.ResolvedMode != model.AccountSwitchModeRebind {
				t.Fatal(res)
			}
			a.mu.Lock()
			defer a.mu.Unlock()
			if a.state.ChildrenBusy != nil || a.state.ChildrenTasks != nil {
				t.Fatal("old child state retained")
			}
		})
	}
}

func TestUnloadedSwitchStub(t *testing.T) {
	k, _, clk, st := newInvariantKernel(t, model.Capabilities{})
	now := clk.NowMs()
	rec := &model.SessionRecord{SessionID: "stub", CreatedAtMs: now}
	if err := st.UpsertSession(rec); err != nil {
		t.Fatal(err)
	}
	eligible := func(start int64) bool { return isRetirableSwitchStub(rec, model.AccountSwitchModeRebind, start, k) }
	if !eligible(now) || eligible(now+1) {
		t.Fatal("creation cutoff")
	}
	d := &model.SessionDraft{SessionID: "stub", Text: "pending"}
	if err := st.SaveDraft(d); err != nil || eligible(now) {
		t.Fatal("draft", err)
	}
	d.Text = ""
	if err := st.SaveDraft(d); err != nil || !eligible(now) {
		t.Fatal("clear", err)
	}
	if err := st.SaveQueueState(model.QueueState{SessionID: "stub", Items: []model.QueueItem{{ItemID: "queued", SessionID: "stub"}}}); err != nil || eligible(now) {
		t.Fatal("queue", err)
	}
}

func TestCreatePromotesDiscovery(t *testing.T) {
	for _, id := range []string{"managed", "stub"} {
		t.Run(id, func(t *testing.T) {
			caps := model.Capabilities{CreateSession: true, SendMessage: true}
			k, rt, _, st := newInvariantKernel(t, caps)
			root := t.TempDir()
			var discovered *SessionActor
			rt.onCreate = func(driver.CreateSessionReq) driver.CreateSessionResult {
				f := auditFact(id, rt.accID)
				f.NativeID = "thread"
				f.ReadonlyHint = "temporary"
				k.IngestFact(f)
				discovered, _ = k.getActor(id)
				return driver.CreateSessionResult{SessionID: "managed", NativeID: "thread", Capabilities: caps}
			}
			a, _, err := k.createManagedSession(t.Context(), NewSessionParams{AgentID: "inv", WorkspaceRoot: root, Title: "title"}, "prompt", nil)
			if err != nil {
				t.Fatal(err)
			}
			if discovered == nil || (discovered == a) != (id == "managed") {
				t.Fatal("actor identity")
			}
			k.mu.RLock()
			single := len(k.actors) == 1 && k.actors["managed"] == a
			k.mu.RUnlock()
			rec, err := st.FindSessionByNative("inv", rt.accID, "thread")
			if err != nil || !single || rec.SessionID != "managed" || rec.WorkspaceRoot != root || rec.Origin != model.SessionOriginManaged || rec.Title != "title" || rec.ReadonlyHint != "" {
				t.Fatal(rec, err, single)
			}
			a.mu.Lock()
			defer a.mu.Unlock()
			if a.state.Record.Origin != rec.Origin || a.state.Record.WorkspaceRoot != root {
				t.Fatal(a.state.Record)
			}
		})
	}
}

func TestConfigCapturedBeforeUnload(t *testing.T) {
	for _, op := range []string{"delete", "detach"} {
		t.Run(op, func(t *testing.T) {
			k, rt, clk, st := newInvariantKernel(t, model.Capabilities{})
			k.IngestFact(auditFact("s", rt.accID))
			a, _ := k.getActor("s")
			rt.catalog.Models = []model.ModelDescriptor{{ModelID: "valid"}}
			ready, resume := make(chan struct{}), make(chan struct{})
			rt.onCatalog = func() { close(ready); <-resume }
			done := make(chan error, 1)
			go func() {
				_, _, err := k.SetSessionConfig(t.Context(), "s", &model.ModelSelection{ModelID: "valid"}, nil, 0)
				done <- err
			}()
			select {
			case <-ready:
			case err := <-done:
				t.Fatal(err)
			}
			a.mu.Lock()
			stale := a.state.Record
			unload := k.deleteSessionAndUnlock
			if op == "detach" {
				unload = k.detachSessionAndUnlock
			}
			// Pin the registry until its writer queues. The actor must still be
			// locked while unregistration waits, even after the SQLite write.
			pinned, release := make(chan struct{}), make(chan struct{})
			go func() {
				k.mu.RLock()
				close(pinned)
				<-release
				k.mu.RUnlock()
			}()
			<-pinned
			removed := make(chan bool, 1)
			go func() { removed <- unload("s", clk.NowMs(), a) }()
			deadline := time.Now().Add(3 * time.Second)
			for k.mu.TryRLock() {
				k.mu.RUnlock()
				if time.Now().After(deadline) {
					close(release)
					close(resume)
					t.Fatal("unregistration never queued")
				}
				time.Sleep(time.Millisecond)
			}
			if a.mu.TryLock() {
				a.mu.Unlock()
				t.Error("actor unlocked before unregister")
			}
			close(resume)
			close(release)
			ok := <-removed
			e, _ := (<-done).(*model.DomainError)
			if !ok || e == nil || e.Code != model.ErrorCodeConflict {
				t.Fatal(ok, e)
			}
			if _, ok := k.getActor("s"); ok {
				t.Fatal("still registered")
			}
			if op == "delete" {
				if err := st.UpsertSession(&stale); err != nil {
					t.Fatal(err)
				}
			}
			rec, err := st.GetSession("s")
			if err != nil || rec.ActiveConfig.ConfigRev != 0 || (op == "delete" && rec.DeletedAtMs == 0) || (op == "detach" && rec.DetachedAtMs == 0) {
				t.Fatal(rec, err)
			}
			a.mu.Lock()
			defer a.mu.Unlock()
			if a.state.Record.DeletedAtMs != rec.DeletedAtMs || a.state.Record.DetachedAtMs != rec.DetachedAtMs {
				t.Fatal("missing actor marker")
			}
		})
	}
}

func TestReconcileRemovalAndLineageRetry(t *testing.T) {
	for _, op := range []string{"delete", "detach", "lineage"} {
		t.Run(op, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "test.db")
			k, rt, clk, st := invariantKernelAt(t, model.Capabilities{}, path)
			if _, err := k.accounts.AcquireRuntime(t.Context(), rt.accID); err != nil {
				t.Fatal(err)
			}
			k.IngestFact(auditFact("s", rt.accID))
			db, err := sql.Open("sqlite", path)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			exec := func(q string) {
				t.Helper()
				if _, err := db.Exec(q); err != nil {
					t.Fatal(err)
				}
			}
			exec("PRAGMA busy_timeout=5000")
			result := driver.ReconcileResult{Action: driver.ReconcileDelete}
			trigger := "UPDATE ON sessions"
			switch op {
			case "detach":
				result.Action = driver.ReconcileDetach
			case "lineage":
				trigger = "INSERT ON session_lineage"
				result = driver.ReconcileResult{Action: driver.ReconcileReclassify, ParentNativeID: "parent", NewKind: model.SessionKindBranch}
			}
			exec("CREATE TRIGGER fail BEFORE " + trigger + " BEGIN SELECT RAISE(FAIL,'forced'); END")
			applied := 0
			rt.onApplied = func() { applied++ }
			rt.reconcile = func([]string) map[string]driver.ReconcileResult {
				return map[string]driver.ReconcileResult{"s": result}
			}
			run := func() {
				k.reconcileTopLevelSnapshot(model.FactTopLevelSnapshot{FactMeta: model.FactMeta{TsMs: clk.NowMs()}, AgentID: "inv", AccountID: rt.accID}, &reconcileSlot{}, 0)
			}
			run()
			a, ok := k.getActor("s")
			rec, err := st.GetSession("s")
			if !ok || applied != 0 || err != nil || rec.Kind != model.SessionKindUser || rec.DeletedAtMs != 0 || rec.DetachedAtMs != 0 {
				t.Fatal(rec, err, applied)
			}
			a.mu.Lock()
			changed := a.state.Record.Kind != model.SessionKindUser || a.state.Lineage.ParentSessionID != ""
			a.mu.Unlock()
			if changed {
				t.Fatal("premature mutation")
			}
			exec("DROP TRIGGER fail")
			run()
			rec, err = st.GetSession("s")
			if err != nil || applied != 1 {
				t.Fatal(err, applied)
			}
			if op == "lineage" {
				lin, err := st.GetSessionLineage("s")
				if err != nil || lin.ParentSessionID != "parent" || rec.Kind != model.SessionKindBranch {
					t.Fatal(lin, err, rec)
				}
			} else if _, ok := k.getActor("s"); ok || (op == "delete" && rec.DeletedAtMs == 0) || (op == "detach" && rec.DetachedAtMs == 0) {
				t.Fatal(rec)
			}
		})
	}
}
