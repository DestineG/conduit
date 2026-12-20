package store

import (
	"database/sql"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R18DeltaGroupLifecycle(t *testing.T) {
	db, a := usageStore(t)
	b, c := testSource(t, "b"), testSource(t, "c")
	mustOK(t, db.UpsertDiscoveredSources("agent", []model.DataSource{b, c}))
	retained := func(d model.DataSource, key string) UsageBatch {
		updateFlags(t, db, d.SourceID, false, true)
		batch := testBatch(d.SourceID, d.Label, key, 1000)
		batch.Cursor.SourceGen = 2
		batch.Cursor.ParserVersion = 1
		commitBatch(t, db, batch, 1)
		return batch
	}
	retained(b, "shifted")
	old := retained(c, "mixed")
	online := testBatch(a.SourceID, "online", "canonical", 1000)
	online.Observations[0].DeltaAliases = []string{"shifted", "mixed"}
	online.Observations[0].DeltaGroup = "delta/group"
	commitBatch(t, db, online, 1)
	check := func(rows, groups, calls int64) {
		t.Helper()
		if n := scalar[int64](t, db.readDB, "SELECT count(*) FROM usage_ledger"); n != rows {
			t.Fatal("rows", n)
		}
		if n := scalar[int64](t, db.readDB, "SELECT count(*) FROM usage_delta_groups"); n != groups {
			t.Fatal("groups", n)
		}
		if r := stats(t, db, ""); r.Calls != calls || r.TotalTokens != 10*calls {
			t.Fatal(r)
		}
	}
	check(3, 3, 1)
	// Simulate an early v7 database with verified scanner aliases only.
	mustOK(t, db.write(func(tx *sql.Tx) error {
		if _, err := tx.Exec("DROP TABLE usage_delta_groups"); err != nil {
			return err
		}
		return ensureV7Columns(tx)
	}))
	check(3, 3, 1)
	updateFlags(t, db, a.SourceID, true, false)
	check(2, 2, 1)
	if n := scalar[int](t, db.readDB, "SELECT count(*) FROM usage_ledger WHERE copy_key IN ('shifted','mixed')"); n != 2 {
		t.Fatal("changed ledger keys")
	}
	// Same event ID in a replacement generation is a separate occurrence.
	next := testBatch(c.SourceID, c.Label, "new-header", 1000)
	next.Cursor.SourceGen = 2
	next.Cursor.ScanGeneration = 2
	next.Previous = &old.Cursor
	commitBatch(t, db, next, 1)
	check(3, 2, 1)
	publish := UsageBatch{Previous: &next.Cursor, Cursor: next.Cursor}
	publish.Cursor.ActiveGeneration = 2
	commitBatch(t, db, publish, 0)
	check(2, 1, 2)
	updateFlags(t, db, b.SourceID, false, false)
	check(1, 0, 1)
	updateFlags(t, db, c.SourceID, false, false)
	check(0, 0, 0)
}
