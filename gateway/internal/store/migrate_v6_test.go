package store

import (
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestUpgradeV5AccountScope(t *testing.T) {
	s, err := Open(":memory:")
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
	before, err := s.HostEpoch()
	check(err)
	r := model.SessionRecord{SessionID: "one", AgentID: "test", AccountID: "a", NativeID: "same"}
	check(s.UpsertSession(&r))
	_, err = s.writeDB.Exec(`DROP INDEX idx_sessions_agent_account_native;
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
	r.SessionID = "two"
	if s.UpsertSession(&r) == nil {
		t.Fatal("duplicate account/native allowed")
	}
	r.AccountID = "b"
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
	got, err = s.FindSessionByNative("test", "b", "same")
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
}
