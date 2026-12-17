package store

import (
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestDraftEmptyAttachments(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	d := model.SessionDraft{SessionID: "draft", Rev: 2}
	if err := s.SaveDraft(&d); err != nil {
		t.Fatal(err)
	}
	var raw string
	if err := s.readDB.QueryRow("SELECT attachments_json FROM drafts WHERE session_id='draft'").Scan(&raw); err != nil || raw != "[]" {
		t.Fatal(raw, err)
	}
	if _, err := s.writeDB.Exec("UPDATE drafts SET attachments_json='null' WHERE session_id='draft'"); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetDraft(d.SessionID)
	if err != nil || got.Attachments == nil || len(got.Attachments) != 0 {
		t.Fatal(got, err)
	}
	nonempty, err := s.ListNonEmptyDraftSessions()
	if err != nil || nonempty[d.SessionID] {
		t.Fatal(nonempty, err)
	}
}
