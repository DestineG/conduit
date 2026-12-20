package store

import (
	"path/filepath"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R7AliasOnlyPublication(t *testing.T) {
	s, a := usageStore(t)
	b := testSource(t, "external")
	mustOK(t, s.UpsertDiscoveredSources("agent", []model.DataSource{b}))
	updateFlags(t, s, b.SourceID, false, true)
	legacy := testBatch(b.SourceID, "retained", "step/late", 1001)
	legacy.Cursor.SourceGen, legacy.Cursor.ParserVersion = 2, 2
	commitBatch(t, s, legacy, 1)
	fresh := testBatch(a.SourceID, "live", "step/stable", 1000)
	fresh.Cursor.ParserVersion = 3
	fresh.Observations[0].LegacyCopyKey = "step/first"
	commitBatch(t, s, fresh, 1)
	before := stats(t, s, "")
	if before.Calls != 2 {
		t.Fatal(before)
	}
	late := UsageBatch{Previous: &fresh.Cursor, Cursor: fresh.Cursor, Observations: []model.UsageObservation{fresh.Observations[0]}}
	late.Cursor.CommittedOffset++
	late.Observations[0].LegacyCopyKey = "step/late"
	late.Observations[0].TsMs++
	execute(t, s.writeDB, `CREATE TRIGGER fail_cursor BEFORE INSERT ON usage_scan_cursors
 BEGIN SELECT RAISE(ABORT,'abort'); END`)
	if _, err := s.CommitUsageBatch(late); err == nil {
		t.Fatal("expected rollback")
	}
	if got := stats(t, s, ""); got.Revision != before.Revision || got.Calls != 2 || scalar[int](t, s.readDB, "SELECT count(*) FROM usage_step_aliases") != 0 {
		t.Fatal("unpublished alias leaked", got)
	}
	execute(t, s.writeDB, "DROP TRIGGER fail_cursor")
	commitBatch(t, s, late, 0)
	after := stats(t, s, "")
	if after.Calls != 1 || after.Revision != before.Revision+1 {
		t.Fatal("alias did not invalidate usage", after)
	}
	replay := late
	replay.Previous = &late.Cursor
	commitBatch(t, s, replay, 0)
	if got := stats(t, s, ""); got.Revision != after.Revision || got.Calls != 1 {
		t.Fatal("replay changed usage", got)
	}
	replacement := UsageBatch{Previous: &late.Cursor, Cursor: late.Cursor}
	replacement.Cursor.ActiveGeneration, replacement.Cursor.ScanGeneration = 2, 2
	commitBatch(t, s, replacement, 0)
	if scalar[int](t, s.readDB, "SELECT count(*) FROM usage_step_aliases") != 0 {
		t.Fatal("stale aliases after generation replacement")
	}
}

func TestS4R7ExistingDraftUpgrade(t *testing.T) {
	path := filepath.Join(t.TempDir(), "draft.db")
	s, err := Open(path)
	mustOK(t, err)
	mustOK(t, s.SaveDraft(&model.SessionDraft{SessionID: "s", Text: "prior", Rev: 7}))
	execute(t, s.writeDB, "ALTER TABLE drafts DROP COLUMN last_pull_rev")
	mustOK(t, s.Close())
	for _, want := range []uint64{0, 8} {
		s, err = Open(path)
		mustOK(t, err)
		d, err := s.GetDraft("s")
		mustOK(t, err)
		if d.LastPullRev != want || d.Text != "prior" {
			t.Fatal(d)
		}
		d.Rev, d.LastPullRev = 8, 8
		mustOK(t, s.SaveDraft(d))
		mustOK(t, s.Close())
	}
}

func TestS4R7RecoverPendingFlushesAtomically(t *testing.T) {
	s, _ := usageStore(t)
	q := model.QueueState{SessionID: "s", Version: 7, Paused: true, PausedReason: "manual",
		Items: []model.QueueItem{{SessionID: "s", ItemID: "q", State: model.QueueItemStateQueued, FlushOnIdle: true}}}
	mustOK(t, s.SaveQueueState(q))
	execute(t, s.writeDB, `CREATE TRIGGER stop_recovery BEFORE UPDATE ON queue_items
 BEGIN SELECT RAISE(ABORT,'failed restart'); END`)
	if err := s.RecoverPendingFlushes("unknown"); err == nil {
		t.Fatal("expected recovery to fail")
	}
	before, err := s.LoadQueueState("s")
	mustOK(t, err)
	if before.Version != 7 || !before.Items[0].FlushOnIdle || before.Items[0].State != model.QueueItemStateQueued {
		t.Fatal(before)
	}
	execute(t, s.writeDB, "DROP TRIGGER stop_recovery")
	for range 2 {
		mustOK(t, s.RecoverPendingFlushes("unknown"))
		after, err := s.LoadQueueState("s")
		mustOK(t, err)
		if after.Version != 8 || !after.Paused || after.PausedBySystem || after.PausedReason != "manual" ||
			after.Items[0].FlushOnIdle || after.Items[0].State != model.QueueItemStateNeedsConfirm {
			t.Fatal(after)
		}
	}
}
