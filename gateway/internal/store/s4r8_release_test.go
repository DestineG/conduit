package store

import (
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R8RecoverCancelRevision(t *testing.T) {
	path := t.TempDir() + "/queue.db"
	s, err := Open(path)
	mustOK(t, err)
	execute(t, s.writeDB, "ALTER TABLE queue_items DROP COLUMN cancel_rev")
	mustOK(t, s.Close())
	s, err = Open(path)
	mustOK(t, err)
	defer s.Close()

	q := model.QueueState{SessionID: "s", Paused: true, PausedReason: "manual", Version: 7,
		Items: []model.QueueItem{
			{ItemID: "edited", State: model.QueueItemStateQueued, EditRev: 2, CancelRev: new(uint64(1))},
			{ItemID: "pending", State: model.QueueItemStateQueued, EditRev: 3, CancelRev: new(uint64(3))},
			{ItemID: "legacy", State: model.QueueItemStateQueued, FlushOnIdle: true},
		}}
	mustOK(t, s.SaveQueueState(q))
	for range 2 {
		mustOK(t, s.RecoverPendingFlushes("interrupt"))
		got, err := s.LoadQueueState("s")
		mustOK(t, err)
		if got.Version != 8 || !got.Paused || got.PausedBySystem || got.PausedReason != "manual" ||
			len(got.Items) != 3 || got.Items[0].State != model.QueueItemStateQueued {
			t.Fatal(got)
		}
		for _, it := range got.Items[1:] {
			if it.State != model.QueueItemStateNeedsConfirm || it.FlushOnIdle || it.CancelRev != nil {
				t.Fatal(it)
			}
		}
	}
}
