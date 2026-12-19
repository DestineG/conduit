package kernel

import (
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestDispatchAcceptanceNeedsEvidence(t *testing.T) {
	for _, mode := range []string{"direct", "queued", "echo", "started", "busy", "completed"} {
		t.Run(mode, func(t *testing.T) {
			k, rt, clk, _ := newInvariantKernel(t, model.Capabilities{SendMessage: true})
			k.IngestFact(auditFact("s", rt.accID))
			a, _ := k.getActor("s")
			a.mu.Lock()
			spec := dispatchSpec{Text: "exact payload"}
			if mode != "direct" {
				a.state.Queue.Items = []model.QueueItem{{ItemID: "q", SessionID: "s", Text: spec.Text, State: model.QueueItemStateQueued}}
				spec = dispatchSpec{QueueItemID: "q"}
			}
			dr, err := k.beginDispatchLocked(a, spec, clk.NowMs())
			a.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			k.dispatchTurnEffect(a, dr)
			a.mu.Lock()
			defer a.mu.Unlock()
			s := a.state
			if mode == "direct" && s.Foreground.Unsent == nil || mode != "direct" && len(s.Queue.Items) != 1 {
				t.Fatal("payload lost on CLI return")
			}
			now := clk.NowMs()
			switch mode {
			case "echo":
				Reduce(s, model.FactItemUpsert{Item: model.Item{ItemID: "echo", Kind: model.ItemKindUserMessage, Text: "exact payload"}}, now)
			case "started":
				Reduce(s, model.FactTurnStarted{TurnID: s.Foreground.TurnID}, now)
			case "busy":
				Reduce(s, model.FactActivityObserved{State: model.ActivityBusy, SourceQuality: model.ActivityQualitySnapshot}, now)
			case "completed":
				Reduce(s, model.FactTurnCompleted{TurnID: s.Foreground.TurnID, Outcome: "completed"}, now)
			default:
				CheckStartingTimeout(s, s.Foreground.DeadlineMs)
				if len(s.Queue.Items) != 1 || s.Queue.Items[0].Text != "exact payload" || s.Queue.Items[0].State != model.QueueItemStateNeedsConfirm {
					t.Fatal(s.Queue)
				}
				return
			}
			if len(s.Queue.Items) != 0 || s.Foreground.Unsent != nil {
				t.Fatal(s.Foreground, s.Queue)
			}
		})
	}
}
func TestNilCatalogRejectsWithoutRevision(t *testing.T) {
	k, rt, _, _ := newInvariantKernel(t, model.Capabilities{SendMessage: true})
	k.IngestFact(auditFact("s", rt.accID))
	rt.nilCatalog = true
	a, _ := k.getActor("s")
	a.mu.Lock()
	before := a.state.Record.ActiveConfig.ConfigRev
	a.mu.Unlock()
	_, _, err := k.SetSessionConfig(t.Context(), "s", &model.ModelSelection{ModelID: "new"}, nil, 0)
	a.mu.Lock()
	defer a.mu.Unlock()
	if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeAgentUnavailable || a.state.Record.ActiveConfig.ConfigRev != before {
		t.Fatal(err)
	}
}

func TestDispatchRequiresFreshExactEcho(t *testing.T) {
	for _, queued := range []bool{false, true} {
		s := NewSessionState(model.SessionRecord{})
		payload := model.QueueItem{ItemID: "q", Text: "go", Attachments: []model.AttachmentRef{{Filename: "a", SHA256Hex: "digest"}}}
		s.Foreground = ForegroundSlot{Kind: FGDispatching, SendStarted: true, StartedAtMs: 10, SendStartedAtMs: 20, NativeTurnID: "native", TurnID: "new", UserItemID: "usr_q"}
		if queued {
			s.Queue.Items = []model.QueueItem{payload}
			s.Foreground.QueueItemID = "q"
		} else {
			s.Foreground.Unsent = &payload
		}
		s.Items = []model.Item{{ItemID: "usr_q", Kind: model.ItemKindUserMessage, Text: "go", Attachments: payload.Attachments}}
		s.ItemIndex["usr_q"] = 0
		Reduce(s, model.FactActivityObserved{FactMeta: model.FactMeta{TsMs: 15}, State: model.ActivityBusy, SourceQuality: model.ActivityQualitySnapshot}, 30)
		Reduce(s, model.FactTurnStarted{FactMeta: model.FactMeta{TsMs: 25}, TurnID: "old", NativeTurnID: "old"}, 30)
		for _, item := range []model.Item{
			{ItemID: "prefix", Text: "go later", Attachments: payload.Attachments},
			{ItemID: "count", Text: "go"},
			{ItemID: "digest", Text: "go", Attachments: []model.AttachmentRef{{Filename: "a", SHA256Hex: "other"}}},
			{ItemID: "name", Text: "go", Attachments: []model.AttachmentRef{{Filename: "b", SHA256Hex: "digest"}}},
			{ItemID: "late", Text: "go", StartedAtMs: 15, Attachments: payload.Attachments},
			{ItemID: "other", Text: "go", TurnID: "old", Attachments: payload.Attachments},
		} {
			item.Kind = model.ItemKindUserMessage
			Reduce(s, model.FactItemUpsert{Item: item}, 30)
			if s.Foreground.Kind != FGDispatching || queued && len(s.Queue.Items) != 1 || !queued && s.Foreground.Unsent == nil {
				t.Fatal(item, s.Foreground)
			}
		}
		Reduce(s, model.FactItemUpsert{Item: model.Item{ItemID: "echo", Kind: model.ItemKindUserMessage, Text: " go ", Attachments: payload.Attachments}}, 31)
		if s.Foreground.Kind != FGActive || len(s.Queue.Items) != 0 || s.Foreground.Unsent != nil {
			t.Fatal(s.Foreground)
		}
	}
}

func TestExpiredApprovalUnblocksQueue(t *testing.T) {
	s := NewSessionState(model.SessionRecord{Kind: model.SessionKindUser, Capabilities: model.Capabilities{SendMessage: true}})
	s.Queue.Items = []model.QueueItem{{ItemID: "q", State: model.QueueItemStateQueued}}
	ap := model.Approval{ApprovalID: "a", State: model.ApprovalStatePending, Version: 1}
	Reduce(s, model.FactApprovalRequested{Approval: ap}, 1)
	Reduce(s, model.FactRuntimeLost{}, 2)
	if ShouldScheduleDequeue(s) {
		t.Fatal("dequeued before expiry")
	}
	ap.State = model.ApprovalStateExpired
	ap.Version++
	Reduce(s, model.FactApprovalResolved{Approval: ap}, 3)
	if !ShouldScheduleDequeue(s) {
		t.Fatal("queue blocked after expiry")
	}
}
