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
