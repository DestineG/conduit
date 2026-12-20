package store

import (
	"errors"
	"fmt"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func testSource(t *testing.T, name string) model.DataSource {
	t.Helper()
	p := t.TempDir()
	return model.DataSource{AgentID: "agent", SourceID: SourceID("agent", pathKey(p)), PathKey: pathKey(p), RootPath: p, Label: name, Available: true}
}

func usageStore(t *testing.T) (*Store, model.DataSource) {
	t.Helper()
	s, err := Open(":memory:")
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	std := testSource(t, "standard")
	mustOK(t, s.EnsureStandardSource(std))
	return s, std
}

func updateFlags(t *testing.T, s *Store, id string, sessions, usage bool) DataSourceResult {
	t.Helper()
	state, err := s.AgentDataState("agent")
	mustOK(t, err)
	result, err := s.ApplyDataSourceUpdate(DataSourceUpdate{AgentID: "agent", ExpectedConfigRev: state.ConfigRev, Selections: []model.SourceSelection{
		{SourceID: id, SessionsEnabled: sessions, UsageEnabled: usage},
	}})
	mustOK(t, err)
	return result
}

func testBatch(source, file, copyKey string, ts int64) UsageBatch {
	return UsageBatch{
		Cursor: model.UsageScanCursor{SourceID: source, FileKey: file, FileIdentity: file, Purpose: "usage", CommittedOffset: 40,
			NativeID: "native", ScanGeneration: 1, ActiveGeneration: 1, SourceGen: 1, ParserStateJSON: "{}"},
		Observations: []model.UsageObservation{{AgentID: "agent", SourceID: source, NativeID: "native", EventID: file + "-1",
			CopyKey: copyKey, TsMs: ts, ModelID: "m", ModelLabel: "model", InputTokens: 6, CacheReadTokens: 2, OutputTokens: 2, ReasoningTokens: 1, Calls: 1}},
	}
}

func commitBatch(t *testing.T, s *Store, b UsageBatch, want int64) {
	t.Helper()
	n, err := s.CommitUsageBatch(b)
	mustOK(t, err)
	if n != want {
		t.Fatalf("committed %d, expected %d", n, want)
	}
}

func stats(t *testing.T, s *Store, source string) *model.UsageStatsReport {
	t.Helper()
	r, err := s.QueryUsageStats("all", "", source, time.Now())
	mustOK(t, err)
	return r
}

func TestCopyPromotionAndRetraction(t *testing.T) {
	s, std := usageStore(t)
	external := testSource(t, "external")
	mustOK(t, s.UpsertDiscoveredSources("agent", []model.DataSource{external}))
	result := updateFlags(t, s, external.SourceID, true, true)
	if !result.State.Sources[1].ReadOnly || result.State.Sources[1].UsageGen != 2 {
		t.Fatal(result)
	}
	for _, d := range []model.DataSource{std, external} {
		mustOK(t, s.UpsertSession(&model.SessionRecord{AgentID: "agent", SourceID: d.SourceID, SessionID: d.Label, Title: d.Label, NativeID: "native"}))
	}
	updateFlags(t, s, external.SourceID, false, true)
	b := testBatch(external.SourceID, "external", "copy", 1000)
	b.Cursor.SourceGen = 2
	commitBatch(t, s, b, 1)
	if r := stats(t, s, ""); r.TotalTokens != 10 || len(r.TopSessions) != 0 {
		t.Fatal(r)
	}
	b = testBatch(std.SourceID, "standard", "copy", 1000)
	commitBatch(t, s, b, 1)
	r := stats(t, s, "")
	if r.TotalTokens != 10 || len(r.BySource) != 1 || r.BySource[0].SourceID != std.SourceID || len(r.TopSessions) != 1 ||
		r.TopSessions[0].SessionID != "standard" || r.TopSessions[0].SourceID != std.SourceID || r.CacheHitRate != 0.25 || len(r.ByModel) != 1 || r.ByModel[0].Calls != 1 {
		t.Fatal(r)
	}
	if stats(t, s, external.SourceID).TotalTokens != 0 {
		t.Fatal("copy filter counted a losing copy")
	}
	limits := b
	limits.Cursor.Purpose = "limits"
	limits.Observations = nil
	commitBatch(t, s, limits, 0)
	execute(t, s.writeDB, "CREATE TRIGGER refuse BEFORE DELETE ON usage_scan_cursors BEGIN SELECT RAISE(ABORT,'rollback'); END")
	state, err := s.AgentDataState("agent")
	mustOK(t, err)
	_, err = s.ApplyDataSourceUpdate(DataSourceUpdate{AgentID: "agent", ExpectedConfigRev: state.ConfigRev, Selections: []model.SourceSelection{{SourceID: std.SourceID, SessionsEnabled: true}}})
	if err == nil || stats(t, s, std.SourceID).TotalTokens != 10 {
		t.Fatal("partial retraction")
	}
	execute(t, s.writeDB, "DROP TRIGGER refuse")
	result = updateFlags(t, s, std.SourceID, true, false)
	if result.RetractedUsageRows != 1 || result.State.UsageRev <= r.Revision || result.State.Sources[0].SessionGen != 1 || result.State.Sources[0].UsageGen != 2 {
		t.Fatal(result)
	}
	if _, err = s.GetUsageScanCursor(std.SourceID, "standard", "usage"); err != ErrNotFound {
		t.Fatal(err)
	}
	_, err = s.GetUsageScanCursor(std.SourceID, "standard", "limits")
	mustOK(t, err)
	r = stats(t, s, "")
	if r.TotalTokens != 10 || r.BySource[0].SourceID != external.SourceID || len(r.TopSessions) != 0 {
		t.Fatal(r)
	}
	if _, err = s.CommitUsageBatch(b); err != ErrConflict {
		t.Fatal(err)
	}
	updateFlags(t, s, std.SourceID, true, true)
	if _, err = s.CommitUsageBatch(b); err != ErrConflict {
		t.Fatal("old generation accepted")
	}
}

func TestRPCDiskArrivalOrder(t *testing.T) {
	for _, rpcFirst := range []bool{true, false} {
		t.Run(fmt.Sprint(rpcFirst), func(t *testing.T) {
			s, std := usageStore(t)
			rpc := testBatch(std.SourceID, "@rpc/hash", "temporary", 100)
			rpc.Observations[0].OutputTokens = 12
			disk := testBatch(std.SourceID, "rollout", "verified", 200)
			if rpcFirst {
				commitBatch(t, s, rpc, 1)
				if r := stats(t, s, ""); !r.Incomplete || r.TotalTokens != 20 {
					t.Fatal(r)
				}
			}
			commitBatch(t, s, disk, 1)
			commitBatch(t, s, rpc, 0)
			if r := stats(t, s, ""); r.Incomplete || r.TotalTokens != 10 || r.Calls != 1 {
				t.Fatal(r)
			}
			if scalar[int](t, s.readDB, "SELECT count(*) FROM usage_ledger") != 1 {
				t.Fatal("double counted")
			}
		})
	}
}

func TestCursorFencingAndStagedReplacement(t *testing.T) {
	s, std := usageStore(t)
	a := testBatch(std.SourceID, "file", "a", 1)
	commitBatch(t, s, a, 1)
	r := stats(t, s, "")
	b := testBatch(std.SourceID, "file", "b", 2)
	b.Previous = &a.Cursor
	b.Cursor.FileIdentity = "replacement"
	if _, err := s.CommitUsageBatch(b); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	b.Cursor.ScanGeneration = 2
	b.Observations[0].InputTokens = 9
	b.Cursor.CommittedOffset = 20
	commitBatch(t, s, b, 1)
	if v := stats(t, s, ""); v.Revision != r.Revision || v.TotalTokens != 10 {
		t.Fatal(v)
	}
	if _, err := s.CommitUsageBatch(b); err != ErrConflict {
		t.Fatal("stale cursor")
	}
	last := UsageBatch{Previous: &b.Cursor, Cursor: b.Cursor}
	last.Cursor.ActiveGeneration = 2
	commitBatch(t, s, last, 0)
	if v := stats(t, s, ""); v.Revision <= r.Revision || v.TotalTokens != 13 {
		t.Fatal(v)
	}
	if scalar[int](t, s.readDB, "SELECT count(*) FROM usage_ledger") != 1 {
		t.Fatal("superseded generation")
	}
	stale := last.Cursor
	stale.CommittedOffset--
	last.Previous = &stale
	if _, err := s.CommitUsageBatch(last); err != ErrConflict {
		t.Fatal("wrong prior offset")
	}
	bad := testBatch(std.SourceID, "new", "bad", 3)
	bad.Observations[0].AgentID = "other"
	if _, err := s.CommitUsageBatch(bad); err != ErrConflict {
		t.Fatal("wrong agent")
	}
	if _, err := s.GetUsageScanCursor(std.SourceID, "new", "usage"); err != ErrNotFound {
		t.Fatal("advanced after rejection")
	}
}

func TestUsageCivilAndRolling(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	mustOK(t, err)
	for _, now := range []time.Time{time.Date(2025, 3, 10, 12, 0, 0, 0, loc), time.Date(2025, 11, 3, 12, 0, 0, 0, loc)} {
		s, std := usageStore(t)
		for i, at := range []time.Time{now, now.Add(-5 * time.Hour), now.Add(-6 * time.Hour), now.Add(-13 * time.Hour), now.AddDate(0, 0, -6), now.Add(-167 * time.Hour), now.Add(-169 * time.Hour), now.Add(time.Second)} {
			k := fmt.Sprint(i)
			commitBatch(t, s, testBatch(std.SourceID, k, k, at.UnixMilli()), 1)
		}
		for period, calls := range map[string]int64{"today": 3, "24h": 3, "1d": 3, "7d": 5, "30d": 7, "all": 7} {
			r, err := s.QueryUsageStats(period, "agent", "", now)
			mustOK(t, err)
			if r.Calls != calls {
				t.Fatal(now, period, r)
			}
			if period == "7d" && (len(r.Buckets) != 7 || r.Buckets[6].BucketStartMs-r.Buckets[5].BucketStartMs == 86400000) {
				t.Fatal(r.Buckets)
			}
			if period == "today" && (len(r.Buckets) != 7 || r.Buckets[6].Calls != 1) {
				t.Fatal(r.Buckets)
			}
		}
		windows, err := s.LocalUsageWindows("agent", now)
		mustOK(t, err)
		if windows[0].Calls != 2 || windows[1].Calls != 6 || windows[1].HasOfficialQuota {
			t.Fatal(windows)
		}
	}
}

func TestUsageTopSessionsAndScopedLineage(t *testing.T) {
	s, std := usageStore(t)
	other := testSource(t, "other")
	other.SessionsEnabled = true
	_, err := s.ApplyDataSourceUpdate(DataSourceUpdate{AgentID: "agent", ExpectedConfigRev: 1, Add: []model.DataSource{other}})
	mustOK(t, err)
	mustOK(t, s.UpsertSession(&model.SessionRecord{AgentID: "agent", SessionID: "foreign", SourceID: other.SourceID, NativeID: "parent", Title: "private"}))
	for i := range 25 {
		id := fmt.Sprintf("s%02d", i)
		mustOK(t, s.UpsertSession(&model.SessionRecord{AgentID: "agent", SessionID: id, SourceID: std.SourceID, NativeID: id, Title: id}))
		b := testBatch(std.SourceID, id, id, 1)
		b.Cursor.NativeID = id
		b.Observations[0].NativeID = id
		b.Observations[0].InputTokens = int64(i)
		commitBatch(t, s, b, 1)
	}
	mustOK(t, s.UpsertSessionLineage(&model.SessionLineage{SessionID: "s24", RootSessionID: "s23"}))
	mustOK(t, s.UpsertSessionLineage(&model.SessionLineage{SessionID: "s23", RootSessionID: "foreign"}))
	mustOK(t, s.MarkSessionDeleted("s22", 2))
	mustOK(t, s.SetSessionDetached("s21", 2))
	title := "edited"
	mustOK(t, s.UpsertAnnotation(&model.SessionAnnotation{SessionID: "s23", Title: &title}))
	r := stats(t, s, "")
	if len(r.TopSessions) != 20 || r.Calls != 25 || r.TopSessions[0].Title != title || r.TopSessions[0].Calls != 2 || r.TopSessions[1].SessionID != "s20" {
		t.Fatal(r)
	}
}

func TestLimitsAndCursorCommitTogether(t *testing.T) {
	s, d := usageStore(t)
	b := testBatch(d.SourceID, "file", "copy", 1000)
	b.ReplaceLimits = true
	b.Sample = &model.QuotaSample{SourceID: d.SourceID, Origin: "rollout", FileKey: "file", ObservedMs: 1000, Windows: []model.QuotaWindow{{RemainingPercent: 22}}}
	commitBatch(t, s, b, 1)
	b.Sample = nil
	if _, err := s.CommitUsageBatch(b); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	rows, err := s.ListEligibleQuotaSamples(d.AgentID)
	if err != nil || len(rows) != 1 || rows[0].Windows[0].RemainingPercent != 22 {
		t.Fatal(err, rows)
	}
	prev := b.Cursor
	b.Previous = &prev
	b.Cursor.CommittedOffset++
	b.Observations = nil
	commitBatch(t, s, b, 0)
	if rows, err = s.ListEligibleQuotaSamples(d.AgentID); err != nil || len(rows) != 0 {
		t.Fatal(err, rows)
	}
}

func TestSameSourceStepUsesCompactBeforeCopyRanking(t *testing.T) {
	s, d := usageStore(t)
	for _, file := range []string{"transcript_full.jsonl", "transcript.jsonl"} {
		b := testBatch(d.SourceID, file, file, 1000)
		b.Cursor.RelPath = file
		b.Observations[0].EventID = "step"
		if file == "transcript_full.jsonl" {
			b.Observations[0].InputTokens = 9
		}
		commitBatch(t, s, b, 1)
	}
	if r := stats(t, s, ""); r.TotalTokens != 10 {
		t.Fatal(r)
	}
}

func TestDesktopGenerationInvalidatesCatalog(t *testing.T) {
	s, d := usageStore(t)
	before, err := s.AgentDataState(d.AgentID)
	mustOK(t, err)
	mustOK(t, s.ClearStandardQuotaSamples(d.AgentID))
	after, err := s.AgentDataState(d.AgentID)
	mustOK(t, err)
	if after.CatalogRev != before.CatalogRev+1 || after.ConfigRev != before.ConfigRev {
		t.Fatal(before, after)
	}
}
