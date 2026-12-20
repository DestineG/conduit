package store

import (
	"database/sql"
	"testing"
)

func TestS4R19ActiveCursor(t *testing.T) {
	db, d := usageStore(t)
	old := testBatch(d.SourceID, "file", "original", 1000)
	old.Cursor.ParserStateJSON = `{"Header":"old","Ordinal":2}`
	commitBatch(t, db, old, 1)
	mustOK(t, db.write(func(tx *sql.Tx) error {
		if _, err := tx.Exec("ALTER TABLE usage_scan_cursors DROP COLUMN active_parser_state_json; ALTER TABLE usage_scan_cursors DROP COLUMN active_line_no"); err != nil {
			return err
		}
		return ensureV7Columns(tx)
	}))
	check := func(header, key string, ordinal int64) {
		t.Helper()
		rows, err := db.RetainedDeltas("agent", "native", "other", "other")
		mustOK(t, err)
		r := rows[1000]
		if len(r) != 1 || r[0].Key != key || r[0].Header != header || r[0].Ordinal != ordinal {
			t.Fatal(rows)
		}
	}
	check("old", "original", 2)
	staged := testBatch(d.SourceID, "file", "replacement", 1000)
	staged.Previous = &old.Cursor
	staged.Cursor.ScanGeneration = 2
	staged.Cursor.LineNo = 17
	staged.Cursor.ParserStateJSON = `{"Header":"new"}`
	commitBatch(t, db, staged, 1)
	check("old", "original", 2)
	publish := UsageBatch{Previous: &staged.Cursor, Cursor: staged.Cursor}
	publish.Cursor.ActiveGeneration = 2
	execute(t, db.writeDB, "CREATE TRIGGER fail_publish BEFORE INSERT ON usage_scan_cursors BEGIN SELECT RAISE(ABORT,'rollback'); END")
	if _, err := db.CommitUsageBatch(publish); err == nil {
		t.Fatal("expected rollback")
	}
	check("old", "original", 2)
	execute(t, db.writeDB, "DROP TRIGGER fail_publish")
	commitBatch(t, db, publish, 0)
	check("new", "replacement", 17)
}
