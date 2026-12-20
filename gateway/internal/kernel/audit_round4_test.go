package kernel

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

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
			// Pin the registry until its writer queues. Retirement must already
			// reject writers without holding actor.mu across the registry wait.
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
			if !a.mu.TryLock() {
				t.Error("registry writer still holds actor lock")
			} else {
				if !a.retired || k.currentActorLocked(a) {
					t.Error("actor writable during unregistration")
				}
				a.mu.Unlock()
			}
			close(resume)
			close(release)
			ok := <-removed
			e, _ := (<-done).(*model.DomainError)
			if !ok || e == nil || e.Code != model.ErrorCodeNotFound {
				t.Fatal(ok, e)
			}
			assertRetiredActor(t, k, rt, a)
			if rows := k.proj.Snapshot(false).Sessions; len(rows) != 0 {
				t.Fatal("removed row republished", rows)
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
			if _, err := k.agents.AcquireRuntime(t.Context(), rt.accID); err != nil {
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
				k.reconcileTopLevelSnapshot(model.FactTopLevelSnapshot{FactMeta: model.FactMeta{TsMs: clk.NowMs(), AgentID: "inv", SourceID: rt.accID}}, &reconcileSlot{}, 0)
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

func assertRetiredActor(t *testing.T, k *Kernel, rt *invFakeRuntime, a *SessionActor) {
	t.Helper()
	check := func(err error) {
		t.Helper()
		if e, ok := err.(*model.DomainError); !ok || e.Code != model.ErrorCodeNotFound {
			t.Fatalf("expected NotFound, got %v", err)
		}
	}
	sid := a.SessionID()
	check(a.lockForWrite())
	check(k.lockForSubmit(a))
	a.mu.Lock()
	retired := a.retired
	version := a.state.Queue.Version
	_, err := k.beginDispatchLocked(a, dispatchSpec{Text: "late"}, k.clk.NowMs())
	a.mu.Unlock()
	check(err)
	for _, mode := range []model.SubmitInputMode{model.SubmitInputModeEnqueue, model.SubmitInputModeDispatchNow} {
		_, err = k.SubmitInput(t.Context(), SubmitInputParams{SessionID: sid, Text: "late", Mode: mode})
		check(err)
	}
	k.dispatchTurnEffect(a, dispatchResult{SourceID: rt.accID, SendReq: driver.SendTurnReq{SessionID: sid}})
	a.mu.Lock()
	defer a.mu.Unlock()
	if !retired || rt.sendCalls.Load() != 0 || len(a.state.Queue.Items) != 0 || a.state.Queue.Version != version || a.state.Foreground.Kind != FGNone {
		t.Fatal("retired actor accepted work")
	}
}
