package store

import (
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R16WithdrawalAtomicSnapshot(t *testing.T) {
	s, std := usageStore(t)
	rec := model.SessionRecord{SessionID: "s", SourceID: std.SourceID, AgentID: std.AgentID, SessionGen: 1, NativeID: "native"}
	mustOK(t, s.UpsertSession(&rec))
	mustOK(t, s.SaveQueueState(model.QueueState{SessionID: "s", Version: 4, Items: []model.QueueItem{{ItemID: "q", State: model.QueueItemStateQueued}}}))
	snap := model.SessionSnapshot{
		Detail:      model.SessionDetail{Row: model.SessionRow{SessionID: "s", SourceID: std.SourceID}},
		SnapshotSeq: 8, Items: []model.Item{{ItemID: "failed", Status: model.ItemStatusFailed}},
	}
	u := DataSourceUpdate{
		AgentID: std.AgentID, ExpectedConfigRev: 1,
		Selections:          []model.SourceSelection{{SourceID: std.SourceID, UsageEnabled: true}},
		WithdrawalSnapshots: map[string][]model.SessionSnapshot{std.SourceID: {snap}},
	}
	execute(t, s.writeDB, `CREATE TRIGGER reject_snapshot BEFORE INSERT ON session_snapshots
 BEGIN SELECT RAISE(ABORT,'snapshot failed'); END`)
	if _, err := s.ApplyDataSourceUpdate(u); err == nil {
		t.Fatal("withdrew despite snapshot failure")
	}
	q, err := s.LoadQueueState("s")
	mustOK(t, err)
	if q.NeedsReview || q.Version != 4 {
		t.Fatal("queue changed on rollback", q)
	}
	execute(t, s.writeDB, "DROP TRIGGER reject_snapshot")
	_, err = s.ApplyDataSourceUpdate(u)
	mustOK(t, err)
	saved, err := s.GetSessionSnapshot("s")
	mustOK(t, err)
	mustOK(t, s.AppendEvents([]model.SessionEvent{{SessionID: "s", Seq: 8, Kind: model.EventDetailPatch}}))
	r, err := s.GetSession("s")
	mustOK(t, err)
	if r.HeadSeq != 9 || saved.SnapshotSeq != 8 || len(saved.Items) != 1 || saved.Items[0].ItemID != "failed" {
		t.Fatal("late commit lost the withdrawal gap or snapshot", r, saved)
	}
}
