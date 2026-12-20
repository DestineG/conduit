package kernel

import (
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestTurnStartedQueueRemovalReplay(t *testing.T) {
	k, a, _ := dispatchFixture(t)
	a.mu.Lock()
	a.state.Hydrated = true
	a.state.Foreground = ForegroundSlot{Kind: FGDispatching, SendStarted: true, QueueItemID: "q", TurnID: "t"}
	a.state.Queue = model.QueueState{SessionID: "s", Version: 1, Items: []model.QueueItem{{ItemID: "q", State: model.QueueItemStateDispatching}}}
	a.appendEventsLocked([]model.SessionEvent{confirmationPatch(a.state.Queue, 1)})
	head := a.state.Record.HeadSeq
	a.mu.Unlock()
	k.IngestFact(model.FactTurnStarted{FactMeta: model.FactMeta{SID: "s", TsMs: 2}, TurnID: "t"})
	ar, err := k.AttachSession("client", "s", head, false, 100)
	if err != nil {
		t.Fatal(err)
	}
	defer k.DetachSession("client", "s")
	q, err := k.Store().LoadQueueState("s")
	if err != nil || len(q.Items) != 0 || q.Version != 2 || ar.WillSendSnapshot {
		t.Fatal("expected persisted empty queue and incremental replay", q, err)
	}
	for _, e := range ar.ReplayEvents {
		if p := e.DetailPatch; p != nil && p.Queue != nil && p.Queue.Version == q.Version && len(p.Queue.Items) == 0 {
			return
		}
	}
	t.Fatal("incremental replay left dispatching item")
}
