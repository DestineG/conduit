package kernel

import (
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestDispatchAcceptedWhileDisconnected(t *testing.T) {
	for _, source := range []string{"direct", "queued"} {
		for _, mode := range []string{"no-cancel", "cancelling", "cancel-expired"} {
			t.Run(source+"/"+mode, func(t *testing.T) {
				k, a, rt, clk, dr := beginLifecycleDispatch(t, source)
				meta := model.FactMeta{SID: "s", OwnerAgentID: "inv", OwnerAccountID: rt.accID, OwnerNativeID: "s"}
				rt.onSend = func(driver.SendTurnReq) {
					if mode != "no-cancel" {
						if ok, _, err := k.CancelTurn(t.Context(), "s", ""); err != nil || !ok {
							t.Fatal(ok, err)
						}
					}
					if mode == "cancel-expired" {
						clk.Advance(10 * time.Second)
						k.reapLeases(clk.NowMs())
					}
					meta.TsMs = clk.NowMs()
					k.IngestFact(model.FactActivityObserved{FactMeta: meta, State: model.ActivityUnknown})
				}
				k.dispatchTurnEffect(a, dr)
				clk.Advance(time.Second)
				meta.TsMs = clk.NowMs()
				k.IngestFact(model.FactTurnStarted{FactMeta: meta, TurnID: "old", NativeTurnID: "old"})
				k.IngestFact(model.FactTurnCompleted{FactMeta: meta, TurnID: "old", NativeTurnID: "old", Outcome: "completed"})
				a.mu.Lock()
				disconnected := a.state.DriverUnhealthy && a.state.Foreground.Kind == FGUnknown
				fg := *a.state.Foreground.underlyingTurn()
				a.mu.Unlock()
				if !disconnected || fg.Kind != FGDispatching || !fg.Dispatched || fg.NativeTurnID != "nt_"+dr.TurnID ||
					fg.HasEvidenceAfterDispatch || fg.DeadlineMs != dr.DeadlineMs {
					t.Fatal(disconnected, fg)
				}
				clk.Advance(time.Duration(dr.DeadlineMs-clk.NowMs()) * time.Millisecond)
				k.reapLeases(clk.NowMs())
				q, err := k.st.LoadQueueState("s")
				if err != nil || !q.Paused || len(q.Items) != 1 || q.Items[0].Text != "preserve" ||
					q.Items[0].State != model.QueueItemStateNeedsConfirm || source == "queued" && q.Items[0].ItemID != "q" {
					t.Fatal(q, err)
				}
			})
		}
	}
}

func TestAcceptedDispatchDuringCancel(t *testing.T) {
	for _, source := range []string{"direct", "queued"} {
		for _, event := range []string{
			"idle", "unrelated-start", "unrelated-completion", "after-timeout",
			"old-start", "old-start-complete", "old-completion", "stale-time", "history", "disconnect",
		} {
			t.Run(source+"/accepted-"+event, func(t *testing.T) {
				k, a, rt, clk, dr := beginLifecycleDispatch(t, source)
				meta := model.FactMeta{SID: "s", TsMs: clk.NowMs(), OwnerAgentID: "inv", OwnerAccountID: rt.accID, OwnerNativeID: "s"}
				rt.onSend = func(driver.SendTurnReq) {
					if ok, _, err := k.CancelTurn(t.Context(), "s", ""); err != nil || !ok {
						t.Fatal(ok, err)
					}
					if event == "disconnect" {
						k.IngestFact(model.FactActivityObserved{FactMeta: meta, State: model.ActivityUnknown})
					}
				}
				k.dispatchTurnEffect(a, dr)
				foreground := func() ForegroundSlot {
					a.mu.Lock()
					defer a.mu.Unlock()
					return a.state.Foreground
				}
				native := "nt_" + dr.TurnID
				fg := foreground()
				if event == "disconnect" {
					if fg.Kind != FGUnknown || fg.Saved == nil {
						t.Fatal(fg)
					}
					fg = *fg.Saved
				}
				if fg.Kind != FGCancelling || !fg.Dispatched || fg.NativeTurnID != native ||
					fg.Saved == nil || !fg.Saved.Dispatched || fg.Saved.NativeTurnID != native {
					t.Fatal(fg, fg.Saved)
				}
				clk.Advance(9 * time.Second)
				meta.TsMs = clk.NowMs()
				oldStart := model.FactTurnStarted{FactMeta: meta, TurnID: "old", NativeTurnID: "old"}
				oldEnd := model.FactTurnCompleted{FactMeta: meta, TurnID: "old", NativeTurnID: "old", Outcome: "completed"}
				switch event {
				case "old-start":
					k.IngestFact(oldStart)
				case "old-start-complete":
					k.IngestFact(oldStart)
					k.IngestFact(oldEnd)
				case "old-completion":
					k.IngestFact(oldEnd)
				case "stale-time":
					stale := meta
					stale.TsMs = fg.Saved.SendStartedAtMs - 1
					k.IngestFact(model.FactTurnStarted{FactMeta: stale, TurnID: dr.TurnID, NativeTurnID: native})
					k.IngestFact(model.FactTurnCompleted{FactMeta: stale, TurnID: dr.TurnID, NativeTurnID: native, Outcome: "completed"})
					k.IngestFact(model.FactActivityObserved{FactMeta: stale, State: model.ActivityIdle})
				case "history":
					for _, kind := range []model.ItemKind{model.ItemKindUserMessage, model.ItemKindMarkdown, model.ItemKindArtifact} {
						k.IngestFact(model.FactItemUpsert{FactMeta: meta, Item: model.Item{ItemID: "past", TurnID: "old", Kind: kind, Text: "preserve", StartedAtMs: meta.TsMs}})
					}
					k.IngestFact(model.FactItemDelta{FactMeta: meta, ItemID: "past", TurnID: "old", Kind: model.ItemKindMarkdown, TextDelta: "late"})
					k.IngestFact(model.FactActivityObserved{FactMeta: meta, State: model.ActivityBusy})
				case "disconnect":
					k.IngestFact(oldStart)
					k.IngestFact(oldEnd)
					if foreground().Kind != FGUnknown {
						t.Fatal("unrelated event restored connectivity")
					}
					k.IngestFact(model.FactActivityObserved{FactMeta: meta, State: model.ActivityBusy})
				}
				if mid := foreground(); mid.Kind != FGCancelling || mid.NativeTurnID != native || mid.HasEvidenceAfterDispatch ||
					mid.Saved == nil || mid.Saved.NativeTurnID != native || mid.Saved.HasEvidenceAfterDispatch {
					t.Fatal(mid, mid.Saved)
				}
				clk.Advance(time.Second)
				k.reapLeases(clk.NowMs())
				checkDispatch := func() {
					t.Helper()
					fg := foreground()
					if fg.Kind != FGDispatching || !fg.Dispatched || fg.NativeTurnID != native ||
						fg.DeadlineMs != dr.DeadlineMs || fg.HasEvidenceAfterDispatch {
						t.Fatal(fg)
					}
				}
				checkDispatch()
				meta.TsMs = clk.NowMs()
				switch event {
				case "idle":
					k.IngestFact(model.FactActivityObserved{FactMeta: meta, State: model.ActivityIdle})
				case "unrelated-start":
					k.IngestFact(model.FactTurnStarted{FactMeta: meta, NativeTurnID: "old"})
				case "after-timeout":
					k.IngestFact(model.FactTurnStarted{FactMeta: meta, TurnID: "old", NativeTurnID: "old"})
				case "unrelated-completion":
					k.IngestFact(model.FactTurnCompleted{FactMeta: meta, TurnID: "old", NativeTurnID: "old", Outcome: "completed"})
				}
				checkDispatch()
				clk.Advance(5 * time.Second)
				k.reapLeases(clk.NowMs())
				q, err := k.st.LoadQueueState("s")
				if err != nil || foreground().Kind != FGNone || !q.Paused || len(q.Items) != 1 || q.Items[0].Text != "preserve" ||
					q.Items[0].State != model.QueueItemStateNeedsConfirm || source == "queued" && q.Items[0].ItemID != "q" {
					t.Fatal(foreground(), q, err)
				}
			})
		}
	}
}
