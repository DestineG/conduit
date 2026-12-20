package store

import (
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R14WithdrawalKeepsQuotaAndOtherSources(t *testing.T) {
	s, std := usageStore(t)
	other := testSource(t, "other")
	other.AgentID = "other"
	other.SourceID = SourceID(other.AgentID, other.PathKey)
	mustOK(t, s.EnsureStandardSource(other))
	for _, src := range []model.DataSource{std, other} {
		id := src.AgentID
		mustOK(t, s.UpsertSession(&model.SessionRecord{SessionID: id, AgentID: id, SourceID: src.SourceID, NativeID: "native", SessionGen: 1}))
		mustOK(t, s.SaveQueueState(model.QueueState{
			SessionID: id, Version: 4, Paused: true, PausedBySystem: true, PausedForQuota: true,
			PausedReason: "quota", QuotaBlocked: true, BlockedModel: "m", BlockedAtMs: 123,
			Items: []model.QueueItem{
				{ItemID: id + "-head", State: model.QueueItemStateQueued, FlushOnIdle: true, EditRev: 1, CancelRev: new(uint64(1))},
				{ItemID: id + "-edited", State: model.QueueItemStateQueued, EditRev: 2, CancelRev: new(uint64(1))},
			},
		}))
	}
	updateFlags(t, s, std.SourceID, false, true)
	updateFlags(t, s, std.SourceID, true, true)
	q, err := s.LoadQueueState(std.AgentID)
	mustOK(t, err)
	if !q.Paused || !q.PausedBySystem || !q.PausedForQuota || q.PausedReason != "quota" || !q.QuotaBlocked || q.BlockedModel != "m" || q.BlockedAtMs != 123 || !q.NeedsReview || q.Version != 5 {
		t.Fatal(q)
	}
	if len(q.Items) != 2 || q.Items[0].State != model.QueueItemStateNeedsConfirm || q.Items[0].CancelRev != nil || q.Items[0].FlushOnIdle || q.Items[1].State != model.QueueItemStateQueued {
		t.Fatal(q.Items)
	}
	untouched, err := s.LoadQueueState(other.AgentID)
	mustOK(t, err)
	if untouched.Version != 4 || untouched.NeedsReview || len(untouched.Items) != 2 || !untouched.Items[0].FlushOnIdle || untouched.Items[0].CancelRev == nil || untouched.Items[0].State != model.QueueItemStateQueued {
		t.Fatal(untouched)
	}
}
