package store

import (
	"path/filepath"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestSelectionCASAndBarrier(t *testing.T) {
	s, std := usageStore(t)
	state, err := s.ListDataSources("agent")
	mustOK(t, err)
	if state.ConfigRev != 1 || len(state.Sources) != 1 || !state.Sources[0].SessionsEnabled || !state.Sources[0].UsageEnabled {
		t.Fatal(state)
	}
	rec := model.SessionRecord{SessionID: "sid", AgentID: "agent", SourceID: std.SourceID, NativeID: "native", SessionGen: 1}
	mustOK(t, s.UpsertSession(&rec))
	mustOK(t, s.SaveNotification(&model.HostNotification{NotifID: "n", SessionID: "sid", Kind: model.NotificationKindNeedsInput}))
	mustOK(t, s.SaveQueueState(model.QueueState{SessionID: "sid", Version: 4, Items: []model.QueueItem{{ItemID: "q", State: model.QueueItemStateDispatching}}}))
	epoch, err := s.HostEpoch()
	mustOK(t, err)
	mustOK(t, s.AppendProjectionDelta(&model.HostDelta{HostEpoch: epoch, Rev: 21}))
	u := DataSourceUpdate{AgentID: "agent", ExpectedConfigRev: state.ConfigRev, Selections: []model.SourceSelection{{SourceID: std.SourceID, UsageEnabled: true}}}
	if _, err := s.ApplyDataSourceUpdate(u); err != ErrConflict {
		t.Fatal("disabled while dispatching", err)
	}
	execute(t, s.writeDB, "UPDATE queue_items SET state=1")
	execute(t, s.writeDB, "INSERT INTO approvals VALUES('ap','sid',1,1,1,2,0,'',X'00')")
	if _, err := s.ApplyDataSourceUpdate(u); err != ErrConflict {
		t.Fatal("disabled with pending approval", err)
	}
	execute(t, s.writeDB, "UPDATE approvals SET state=2")
	result, err := s.ApplyDataSourceUpdate(u)
	mustOK(t, err)
	if d := result.State.Sources[0]; d.SessionGen != 2 || d.UsageGen != 1 || d.SessionsEnabled || !d.UsageEnabled {
		t.Fatal(d)
	}
	if _, err := s.ApplyDataSourceUpdate(u); err != ErrConflict {
		t.Fatal("stale config")
	}
	if b, err := s.SourceBarrierRev(); err != nil || b != 21 {
		t.Fatal(b, err)
	}
	q, err := s.LoadQueueState("sid")
	mustOK(t, err)
	if !q.Paused || q.Version != 5 || q.PausedBySystem {
		t.Fatal(q)
	}
	if rows, err := s.ListSessions(false); err != nil || len(rows) != 0 {
		t.Fatal(rows, err)
	}
	if ns, err := s.ListUnreadNotifications(1); err != nil || len(ns) != 0 {
		t.Fatal(ns, err)
	}
	if ns, err := s.UnreadInputNotifications(); err != nil || len(ns) != 0 {
		t.Fatal(ns, err)
	}
	if row, err := s.GetSession("sid"); err != nil || row.DeletedAtMs != 0 || row.DetachedAtMs != 0 {
		t.Fatal(row, err)
	}
	noop := updateFlags(t, s, std.SourceID, false, true)
	if noop.State.ConfigRev != result.State.ConfigRev || noop.State.UsageRev != result.State.UsageRev {
		t.Fatal(noop)
	}
	mustOK(t, s.EnsureStandardSource(std))
	if rows, err := s.ListSessions(false); err != nil || len(rows) != 0 {
		t.Fatal(rows, err)
	}
	updateFlags(t, s, std.SourceID, true, true)
	if err := s.UpsertSession(&rec); err != ErrConflict {
		t.Fatal("stale discovery")
	}
	if rows, err := s.ListSessions(false); err != nil || len(rows) != 1 {
		t.Fatal(rows, err)
	}
}

func TestCustomSourceAndQuota(t *testing.T) {
	s, std := usageStore(t)
	custom := testSource(t, "custom")
	custom.SessionsEnabled = true
	id := custom.SourceID
	add := DataSourceUpdate{AgentID: "agent", ExpectedConfigRev: 1, Add: []model.DataSource{custom}}
	result, err := s.ApplyDataSourceUpdate(add)
	mustOK(t, err)
	if len(result.State.Sources) != 2 || result.State.Sources[1].Kind != model.SourceKindCustom {
		t.Fatal(result)
	}
	sample := model.QuotaSample{SourceID: id, Origin: "rollout", FileKey: "file", ObservedMs: 5, ActivityMs: 3, Windows: []model.QuotaWindow{{WindowID: "5h", GroupLabel: "group", Disabled: true}}}
	mustOK(t, s.UpsertQuotaSample(sample))
	desktop := sample
	desktop.SourceID = std.SourceID
	desktop.Origin = "rpc"
	desktop.FileKey = ""
	mustOK(t, s.UpsertQuotaSample(desktop))
	desktop.ObservedMs = 8
	desktop.ActivityMs = 0
	mustOK(t, s.UpsertQuotaSample(desktop))
	samples, err := s.ListEligibleQuotaSamples("agent")
	mustOK(t, err)
	if len(samples) != 2 || samples[0].ActivityMs != 3 || samples[0].ObservedMs != 8 || !samples[1].Windows[0].Disabled {
		t.Fatal(samples)
	}
	mustOK(t, s.ClearStandardQuotaSamples("agent"))
	samples, err = s.ListEligibleQuotaSamples("agent")
	mustOK(t, err)
	if len(samples) != 1 || samples[0].SourceID != id {
		t.Fatal(samples)
	}
	forget := DataSourceUpdate{AgentID: "agent", ExpectedConfigRev: result.State.ConfigRev, ForgetCustomIDs: []string{id}}
	bad := forget
	bad.Selections = []model.SourceSelection{{SourceID: id}}
	if _, err := s.ApplyDataSourceUpdate(bad); err != ErrInvalidSource {
		t.Fatal(err)
	}
	if samples, err := s.ListEligibleQuotaSamples("agent"); err != nil || len(samples) != 1 {
		t.Fatal("failed patch leaked")
	}
	result, err = s.ApplyDataSourceUpdate(forget)
	mustOK(t, err)
	if len(result.State.Sources) != 1 || s.UpsertQuotaSample(sample) != ErrConflict {
		t.Fatal(result)
	}
	if samples, err := s.ListEligibleQuotaSamples("agent"); err != nil || len(samples) != 0 {
		t.Fatal("stale sample")
	}
	mustOK(t, s.UpsertDiscoveredSources("agent", []model.DataSource{custom}))
	if state, err := s.ListDataSources("agent"); err != nil || len(state.Sources) != 1 {
		t.Fatal(state, err)
	}
	add.ExpectedConfigRev = result.State.ConfigRev
	result, err = s.ApplyDataSourceUpdate(add)
	mustOK(t, err)
	if len(result.State.Sources) != 2 || result.State.Sources[1].SourceID != id || !result.State.Sources[1].SessionsEnabled {
		t.Fatal(result)
	}
}

func TestFreshV7SelectionSurvivesReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fresh.db")
	std := testSource(t, "standard")
	opts := WithStandardRoots(map[string]string{"agent": std.RootPath})
	s, err := Open(path, opts)
	mustOK(t, err)
	backups, err := filepath.Glob(path + ".v6-*.bak")
	if err != nil || len(backups) > 0 {
		t.Fatal("unexpected fresh backup", backups, err)
	}
	if s.tableExists("accounts") || s.tableExists("usage_daily") || !s.tableExists("history_locators") {
		t.Fatal("legacy schema")
	}
	d := testSource(t, "candidate")
	d.SessionsEnabled, d.UsageEnabled = true, true
	mustOK(t, s.UpsertDiscoveredSources("agent", []model.DataSource{d}))
	mustOK(t, s.SetUsageScanState(std.SourceID, 1, model.ScanStateReady, "", 5))
	result := updateFlags(t, s, std.SourceID, false, false)
	if result.State.ConfigRev != 3 || result.State.Sources[1].SessionsEnabled || result.State.Sources[1].UsageEnabled {
		t.Fatal(result)
	}
	mustOK(t, s.Close())
	s, err = Open(path, opts)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.EnsureStandardSource(std))
	mustOK(t, s.UpsertDiscoveredSources("agent", []model.DataSource{d}))
	state, err := s.ListDataSources("agent")
	mustOK(t, err)
	if state.ConfigRev != 3 || state.Sources[0].SessionsEnabled || state.Sources[0].UsageEnabled {
		t.Fatal(state)
	}
}

func TestRegisterManagedSessionRollback(t *testing.T) {
	s, std := usageStore(t)
	stub := model.SessionRecord{SessionID: "stub", AgentID: "agent", SourceID: std.SourceID, NativeID: "n"}
	mustOK(t, s.UpsertSession(&stub))
	rec := stub
	rec.SessionID = "managed"
	rec.Origin = model.SessionOriginManaged
	execute(t, s.writeDB, "CREATE TRIGGER reject BEFORE INSERT ON sessions BEGIN SELECT RAISE(ABORT,'rollback'); END")
	if err := s.RegisterManagedSession(&rec, "stub"); err == nil {
		t.Fatal("expected rollback")
	}
	if row, err := s.FindSessionByNative("agent", std.SourceID, "n"); err != nil || row.SessionID != "stub" {
		t.Fatal(row, err)
	}
	execute(t, s.writeDB, "DROP TRIGGER reject")
	mustOK(t, s.RegisterManagedSession(&rec, "stub"))
	if row, err := s.FindSessionByNative("agent", std.SourceID, "n"); err != nil || row.SessionID != "managed" {
		t.Fatal(row, err)
	}
}

func TestInterruptedScanningIsPendingWithoutRewritingV7(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scan.db")
	std := testSource(t, "standard")
	s, err := Open(path)
	mustOK(t, err)
	mustOK(t, s.EnsureStandardSource(std))
	mustOK(t, s.SetUsageScanState(std.SourceID, 1, model.ScanStateScanning, "", 1))
	state, err := s.ListDataSources("agent")
	mustOK(t, err)
	if state.Sources[0].ScanState != model.ScanStateScanning {
		t.Fatal(state)
	}
	mustOK(t, s.Close())
	s, err = Open(path)
	mustOK(t, err)
	defer s.Close()
	next, err := s.ListDataSources("agent")
	mustOK(t, err)
	if next.ConfigRev != state.ConfigRev || next.UsageRev != state.UsageRev || next.Sources[0].ScanState != model.ScanStatePending {
		t.Fatal(next)
	}
	if scalar[string](t, s.readDB, "SELECT scan_status FROM data_sources") != "scanning" {
		t.Fatal("rewrote v7 on open")
	}
}

func TestConcurrentSelectionCAS(t *testing.T) {
	s, std := usageStore(t)
	done := make(chan error, 2)
	for _, enabled := range []bool{true, false} {
		go func() {
			_, err := s.ApplyDataSourceUpdate(DataSourceUpdate{AgentID: "agent", ExpectedConfigRev: 1,
				Selections: []model.SourceSelection{{SourceID: std.SourceID, SessionsEnabled: enabled}}})
			done <- err
		}()
	}
	a, b := <-done, <-done
	if !(a == nil && b == ErrConflict || b == nil && a == ErrConflict) {
		t.Fatal(a, b)
	}
}

func TestReadyRestoresAvailabilityOnce(t *testing.T) {
	s, err := Open(":memory:")
	mustOK(t, err)
	defer s.Close()
	d := testSource(t, "standard")
	d.Available = false
	mustOK(t, s.EnsureStandardSource(d))
	before, err := s.ListDataSources(d.AgentID)
	mustOK(t, err)
	for i := range 2 {
		mustOK(t, s.SetUsageScanState(d.SourceID, before.Sources[0].UsageGen, model.ScanStateReady, "", int64(i+1)))
		after, err := s.ListDataSources(d.AgentID)
		mustOK(t, err)
		if !after.Sources[0].Available || after.ConfigRev != before.ConfigRev+1 || after.UsageRev != before.UsageRev+1 || stats(t, s, "").Incomplete {
			t.Fatal(before, after)
		}
		if after.Sources[0].PathHint != "…/"+filepath.Base(d.RootPath) {
			t.Fatal("missing or unredacted path hint")
		}
	}
}
