package store

import (
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R17ImmutableDeltaKeys(t *testing.T) {
	s, online := usageStore(t)
	offline := testSource(t, "retained")
	mustOK(t, s.UpsertDiscoveredSources("agent", []model.DataSource{offline}))
	updateFlags(t, s, offline.SourceID, false, true)
	b := testBatch(offline.SourceID, "retained", "first", 1000)
	b.Cursor.SourceGen, b.Cursor.ParserVersion = 2, 1
	second := b.Observations[0]
	second.EventID, second.CopyKey = "retained-2", "second"
	b.Observations = append(b.Observations, second)
	commitBatch(t, s, b, 2)
	check := func(calls int64) {
		t.Helper()
		got := scalar[string](t, s.readDB, "SELECT group_concat(copy_key,',' ORDER BY event_id) FROM usage_ledger WHERE file_key='retained'")
		if got != "first,second" {
			t.Fatalf("retained keys changed: %s", got)
		}
		if r := stats(t, s, ""); r.Calls != calls || r.TotalTokens != 10*calls {
			t.Fatal(r)
		}
	}
	check(2)
	a := testBatch(online.SourceID, "online", "other", 2000)
	a.Cursor.ParserVersion = 2
	commitBatch(t, s, a, 1)
	check(3)

	// Publish the two verified aliases only with the generation swap.
	staged := testBatch(online.SourceID, "online", "canonical", 1000)
	staged.Previous = &a.Cursor
	staged.Cursor.ParserVersion, staged.Cursor.ScanGeneration = 2, 2
	x := &staged.Observations[0]
	x.DeltaGroup, x.LegacyCopyKey, x.DeltaAliases = "delta/x", "second", []string{"first"}
	commitBatch(t, s, staged, 1)
	check(3)
	publish := UsageBatch{Previous: &staged.Cursor, Cursor: staged.Cursor}
	publish.Cursor.ActiveGeneration = 2
	commitBatch(t, s, publish, 0)
	check(2)
	if stats(t, s, online.SourceID).Calls != 1 || stats(t, s, offline.SourceID).Calls != 1 {
		t.Fatal("each occurrence needs one owner")
	}
	updateFlags(t, s, online.SourceID, true, false)
	check(2)
	if scalar[int](t, s.readDB, "SELECT count(*) FROM usage_delta_aliases") != 0 {
		t.Fatal("retired aliases survived withdrawal")
	}
}
