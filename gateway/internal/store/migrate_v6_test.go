package store

import (
	"database/sql"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestUpgradeV5SourceScope(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	s := &Store{writeDB: db, readDB: db, isMemory: true}
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	before := "before"
	_, err = db.Exec(commonSchema + legacySchema + `
INSERT INTO meta VALUES('host_epoch','before');
INSERT INTO sessions(session_id,agent_id,account_id,native_id,created_at_ms,updated_at_ms) VALUES('one','codex','a','same',1,1);
INSERT INTO accounts(account_id,agent_id,label,kind,created_at_ms,updated_at_ms) VALUES('b','codex','b',1,1,1);
CREATE UNIQUE INDEX idx_sessions_agent_native ON sessions(agent_id,native_id) WHERE native_id!='' AND deleted_at_ms=0;
ALTER TABLE sessions DROP COLUMN remote_archived;
ALTER TABLE sessions DROP COLUMN detached_at_ms;
PRAGMA user_version=5;`)
	check(err)
	check(s.migrate())
	check(s.migrate())
	after, err := s.HostEpoch()
	check(err)
	if before == after {
		t.Fatal("epoch unchanged")
	}
	got, err := s.GetSession("one")
	check(err)
	if got.RemoteArchived || got.DetachedAtMs != 0 {
		t.Fatal(got)
	}
	r := *got
	r.SessionID = "two"
	if s.UpsertSession(&r) == nil {
		t.Fatal("duplicate source/native allowed")
	}
	r.SourceID = sourceHash("history", "codex", "b\x00")
	r.RemoteArchived = true
	check(s.UpsertSession(&r))
	title, on := "saved", true
	check(s.UpsertAnnotation(&model.SessionAnnotation{SessionID: "two", Title: &title, Pinned: &on, Starred: &on, Archived: &on}))
	check(s.SetSessionDetached("two", 123))
	rows, err := s.ListSessions(false)
	check(err)
	if len(rows) != 1 || rows[0].SessionID != "one" {
		t.Fatal(rows)
	}
	got, err = s.FindSessionByNative("codex", r.SourceID, "same")
	check(err)
	if !got.RemoteArchived || got.DetachedAtMs != 123 || got.DeletedAtMs != 0 {
		t.Fatal(got)
	}
	check(s.ClearSessionDetached("two"))
	a, err := s.GetAnnotation("two")
	check(err)
	if a.Archived == nil || !*a.Archived {
		t.Fatal(a)
	}
	check(s.ClearAnnotationArchived("two"))
	a, err = s.GetAnnotation("two")
	check(err)
	if a.Archived != nil || *a.Title != title || !*a.Pinned || !*a.Starred {
		t.Fatal(a)
	}
	rows, err = s.ListSessions(false)
	check(err)
	if len(rows) != 2 {
		t.Fatal(rows)
	}
	r.AgentID = "antigravity"
	r.SessionID = "ag"
	if s.UpsertSession(&r) == nil {
		t.Fatal("mismatched source agent accepted")
	}
}
