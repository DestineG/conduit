package kernel

import (
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R23BusyResend(t *testing.T) {
	k, rt, _, db := newInvariantKernel(t, s4r9Caps())
	f, r := s4r6Enqueue(t, k, rt)
	a, _ := k.getActor("s")
	a.mu.Lock()
	it := &a.state.Queue.Items[0]
	it.State = model.QueueItemStateNeedsConfirm
	it.TurnID = "original"
	it.Accepted = &model.AcceptedSend{NativeID: "old", TurnID: it.TurnID, EditRev: it.EditRev}
	a.mu.Unlock()
	q, _, err := k.ResolveDispatchConfirmation("s", r.QueueItemID, model.DispatchConfirmActionResend)
	if err != nil || len(q.Items) != 1 || q.Items[0].State != model.QueueItemStateQueued || q.Items[0].Accepted != nil {
		t.Fatal(q, err)
	}
	saved, err := db.LoadQueueState("s")
	if err != nil || len(saved.Items) != 1 || saved.Items[0].Accepted != nil {
		t.Fatal(saved, err)
	}
	a.mu.Lock()
	k.requireQueueConfirmationLocked(a, 0, "attachment unavailable", k.clk.NowMs())
	a.mu.Unlock()
	k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "old", NativeTurnID: "old", Outcome: "completed"})
	saved, err = db.LoadQueueState("s")
	if err != nil || len(saved.Items) != 1 || saved.Items[0].State != model.QueueItemStateNeedsConfirm {
		t.Fatal(saved, err)
	}
}

func TestS4R23AttachmentEcho(t *testing.T) {
	s := &SessionState{Items: []model.Item{{ItemID: "usr_local", TurnID: "t", Kind: model.ItemKindUserMessage, Text: "read", Status: model.ItemStatusCompleted}}, ItemIndex: map[string]int{"usr_local": 0}, AbsorbedUserItems: make(map[string]bool)}
	it := model.Item{ItemID: "file", TurnID: "t", Kind: model.ItemKindUserMessage, Text: "read\n\n<attachments>\n[]\n</attachments>", MessageOccurrence: 1, FallbackID: true, Status: model.ItemStatusCompleted}
	reduceItems(s, model.FactItemUpsert{Item: it, Rollout: true}, 1, &ReduceResult{})
	it.ItemID, it.FallbackID = "provider", false
	reduceItems(s, model.FactItemUpsert{Item: it}, 2, &ReduceResult{})
	if len(s.Items) != 1 || s.Items[0].ProviderItemID != "provider" {
		t.Fatal(s.Items)
	}
	it.ItemID, it.MessageOccurrence = "another", 2
	reduceItems(s, model.FactItemUpsert{Item: it}, 3, &ReduceResult{})
	if len(s.Items) != 2 {
		t.Fatal("distinct occurrence collapsed")
	}
}

func TestS4R23LossOnlyRetiresOwnInput(t *testing.T) {
	old, next := make(chan struct{}), make(chan struct{})
	close(old)
	s := &SessionState{Foreground: ForegroundSlot{Kind: FGDispatching, Connection: next}, PendingInputs: map[string]model.PendingInput{
		"old":  {Source: model.InputSourceLiveRPC, Generation: 1},
		"next": {Source: model.InputSourceLiveRPC, Generation: 2},
	}}
	res := Reduce(s, model.FactRuntimeLost{Generation: 1, Connection: old}, 42)
	if _, ok := s.PendingInputs["next"]; !ok || len(s.PendingInputs) != 1 || len(res.PreviousInputs) != 2 || s.Foreground.Connection != next {
		t.Fatal(s.PendingInputs, s.Foreground)
	}
}
