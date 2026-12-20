package kernel

import (
	"fmt"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestObservedRolloutCompletionNotBlocked(t *testing.T) {
	for _, source := range []string{"direct", "queued"} {
		t.Run(source, func(t *testing.T) {
			k, a, rt, clk, dr := beginLifecycleDispatch(t, source)
			sent := make(chan string, 1)
			rt.onSend = func(req driver.SendTurnReq) { sent <- req.Text }
			reserved := clk.NowMs()
			// Codex publishes the item at read time, then task_complete with
			// its earlier rollout timestamp, before SendTurn can start.
			clk.Advance(10 * time.Millisecond)
			meta := model.FactMeta{SID: "s", OwnerAgentID: "inv", OwnerAccountID: rt.accID, OwnerNativeID: "s", TsMs: clk.NowMs()}
			k.IngestFact(model.FactItemUpsert{FactMeta: meta, Item: model.Item{
				ItemID: "external", Kind: model.ItemKindMarkdown, Text: "finished", StartedAtMs: reserved + 1,
			}})
			a.mu.Lock()
			fg := a.state.Foreground
			a.mu.Unlock()
			if fg.Kind != FGActive || fg.Provenance != ProvenanceObserved || fg.SendStartedAtMs != 0 || fg.StartedAtMs != clk.NowMs() {
				t.Fatal("expected observed turn to preempt reservation", fg)
			}
			meta.TsMs = reserved + 2
			k.IngestFact(model.FactActivityObserved{FactMeta: meta, State: model.ActivityIdle, SourceQuality: model.ActivityQualityLifecycle})
			k.dispatchTurnEffect(a, dr)
			a.mu.Lock()
			fg = a.state.Foreground
			a.mu.Unlock()
			if fg.Kind != FGNone || rt.sendCalls.Load() != 0 {
				t.Fatal("rollout should finish without sending the old reservation", fg, rt.sendCalls.Load())
			}
			clk.Advance(time.Second)
			k.tryDequeue("s")
			if got := waitSwitchSignal(t, sent); got != "preserve" {
				t.Fatal("unexpected resumed input", got)
			}
		})
	}
}

func TestAmbiguousDeliveryQueuePatch(t *testing.T) {
	for _, source := range []string{"direct", "queued"} {
		for _, order := range []string{"rpc-only", "rpc-first"} {
			t.Run(source+"/"+order, func(t *testing.T) {
				k, a, rt, _, dr := beginLifecycleDispatch(t, source)
				sub := a.Subscribe("live")
				defer a.Unsubscribe(sub.ID)
				a.mu.Lock()
				head := a.state.Record.HeadSeq
				a.mu.Unlock()

				rt.sendErr = &model.DomainError{Code: model.ErrorCodeAgentUnavailable, AmbiguousDelivery: true}
				k.dispatchTurnEffect(a, dr)
				if order == "rpc-first" {
					k.IngestFact(model.FactRuntimeLost{AgentID: "inv", AccountID: rt.accID})
				}
				q, err := k.st.LoadQueueState("s")
				if err != nil || !q.Paused || len(q.Items) != 1 || q.Items[0].State != model.QueueItemStateNeedsConfirm {
					t.Fatal("expected paused queue awaiting confirmation", q, err)
				}
				var live []model.SessionEvent
				for len(sub.Ch) > 0 {
					live = append(live, <-sub.Ch)
				}
				replay, err := k.AttachSession("replay", "s", head, false, 100)
				if err != nil || replay.WillSendSnapshot {
					t.Fatal("expected incremental replay", err)
				}
				defer k.DetachSession("replay", "s")
				check := func(path string, events []model.SessionEvent) {
					t.Helper()
					patches := 0
					for _, ev := range events {
						if ev.Kind != model.EventDetailPatch || ev.DetailPatch == nil || ev.DetailPatch.Queue == nil {
							continue
						}
						patches++
						got := ev.DetailPatch.Queue
						if got.Version != q.Version || !got.Paused || len(got.Items) != 1 ||
							got.Items[0].ItemID != q.Items[0].ItemID || got.Items[0].State != model.QueueItemStateNeedsConfirm {
							t.Errorf("%s queue patch = %+v, want %+v", path, got, q)
						}
					}
					if patches != 1 {
						t.Errorf("%s received %d queue patches, want 1", path, patches)
					}
				}
				check("live", live)
				check("replay", replay.ReplayEvents)
			})
		}
	}
}

func TestCancelDeadlineBetweenSweeps(t *testing.T) {
	for _, source := range []string{"direct", "queued"} {
		for _, connection := range []string{"connected", "disconnected"} {
			for _, event := range []string{"completion", "idle", "snapshot"} {
				for _, elapsed := range []int64{9999, 10000, 10500} {
					t.Run(fmt.Sprintf("%s/%s/%s/%d", source, connection, event, elapsed), func(t *testing.T) {
						checkCancelDeadline(t, source, connection, event, elapsed)
					})
				}
			}
		}
	}
}

func checkCancelDeadline(t *testing.T, source, connection, event string, elapsed int64) {
	t.Helper()
	k, a, rt, clk, dr := beginLifecycleDispatch(t, source)
	k.dispatchTurnEffect(a, dr)
	sent := make(chan string, 1)
	rt.onSend = func(req driver.SendTurnReq) { sent <- req.Text }
	meta := model.FactMeta{SID: "s", OwnerAgentID: "inv", OwnerAccountID: rt.accID, OwnerNativeID: "s", TsMs: clk.NowMs()}
	native := "nt_" + dr.TurnID
	k.IngestFact(model.FactTurnStarted{FactMeta: meta, TurnID: native, NativeTurnID: native})
	if _, _, err := k.SetQueuePaused("s", true, "manual"); err != nil {
		t.Fatal(err)
	}
	clk.Advance(time.Millisecond)
	click := clk.NowMs()
	b, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "B", Mode: model.SubmitInputModeInterruptAndSend})
	if err != nil || rt.cancelCalls.Load() != 1 {
		t.Fatal("expected one successful cancellation request", err)
	}
	if connection == "disconnected" {
		meta.TsMs = click
		k.IngestFact(model.FactActivityObserved{FactMeta: meta, State: model.ActivityUnknown})
	}
	for sec := 1; sec <= 9; sec += 2 {
		clk.Advance(time.Duration(click+int64(sec)*1000-clk.NowMs()) * time.Millisecond)
		k.reapLeases(clk.NowMs())
	}
	a.mu.Lock()
	fg := a.state.Foreground
	cancel := *fg.unwrapUnknown()
	a.mu.Unlock()
	if (fg.Kind == FGUnknown) != (connection == "disconnected") || cancel.Kind != FGCancelling || cancel.DeadlineMs != click+10000 {
		t.Fatal("cancellation lost before deadline", fg, cancel)
	}
	sub := a.Subscribe("deadline")
	defer a.Unsubscribe(sub.ID)
	clk.Advance(time.Duration(elapsed-9000) * time.Millisecond)
	// Even a fact captured before expiry must respect the receipt-time deadline.
	meta.TsMs = click + 9999
	if event == "completion" {
		k.IngestFact(model.FactTurnCompleted{FactMeta: meta, TurnID: native, NativeTurnID: native, Outcome: "completed"})
	} else {
		idle := model.FactActivityObserved{FactMeta: meta, State: model.ActivityIdle, SourceQuality: model.ActivityQualityLifecycle}
		if event == "snapshot" {
			idle.SourceQuality = model.ActivityQualitySnapshot
		}
		k.IngestFact(idle)
		if event == "snapshot" && elapsed >= 10000 {
			a.mu.Lock()
			mid := a.state.Foreground
			a.mu.Unlock()
			if mid.Kind != FGActive || mid.IdleConfirmCount != 1 {
				t.Fatal("restored turn needs a second snapshot", mid)
			}
			k.IngestFact(idle)
		}
	}
	if elapsed < 10000 {
		if got := waitSwitchSignal(t, sent); got != "B" {
			t.Fatal("expected on-time flush of B", got)
		}
		return
	}
	q, err := k.st.LoadQueueState("s")
	if err != nil || !q.Paused || len(q.Items) != 1 || q.Items[0].ItemID != b.QueueItemID ||
		q.Items[0].FlushOnIdle || q.Items[0].State != model.QueueItemStateQueued || rt.sendCalls.Load() != 1 {
		t.Fatal("expired cancellation must leave B paused", q, err, rt.sendCalls.Load())
	}
	var patches, notices, completions int
	for len(sub.Ch) > 0 {
		ev := <-sub.Ch
		if ev.DetailPatch != nil && ev.DetailPatch.Queue != nil {
			patches++
		}
		if ev.ItemUpsert != nil && ev.ItemUpsert.Kind == model.ItemKindSystemNotice {
			notices++
		}
		if ev.TurnCompleted != nil && ev.TurnCompleted.Outcome == "completed" {
			completions++
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if patches != 1 || notices != 1 || completions != 1 || a.state.Foreground.Kind != FGNone || a.state.DriverUnhealthy {
		t.Fatal("expected one timeout patch, notice and normal completion", patches, notices, completions, a.state.Foreground)
	}
}

func TestStaleIdleAfterCancelRollback(t *testing.T) {
	for _, source := range []string{"direct", "queued"} {
		for _, mode := range []string{"rpc-failure", "timeout"} {
			t.Run(source+"/"+mode, func(t *testing.T) {
				k, a, rt, clk, dr := beginLifecycleDispatch(t, source)
				reserved := clk.NowMs()
				clk.Advance(2 * time.Millisecond)
				k.dispatchTurnEffect(a, dr)
				sent := clk.NowMs()
				b, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "B", Mode: model.SubmitInputModeEnqueue})
				if err != nil {
					t.Fatal(err)
				}
				meta := model.FactMeta{SID: "s", OwnerAgentID: "inv", OwnerAccountID: rt.accID, OwnerNativeID: "s", TsMs: sent}
				native := "nt_" + dr.TurnID
				clk.Advance(time.Millisecond)
				rt.onCancelHook = func() {
					k.IngestFact(model.FactTurnStarted{FactMeta: meta, TurnID: native, NativeTurnID: native})
				}
				rt.failCancel.Store(mode == "rpc-failure")
				_, _, _, _, err = k.FlushQueueItem(t.Context(), "s", b.QueueItemID, model.SubmitInputModeInterruptAndSend)
				if (err != nil) != rt.failCancel.Load() || rt.cancelCalls.Load() != 1 {
					t.Fatal("unexpected cancellation result", err)
				}
				if mode == "timeout" {
					clk.Advance(10 * time.Second)
					k.reapLeases(clk.NowMs())
				}
				check := func() {
					t.Helper()
					a.mu.Lock()
					fg := a.state.Foreground
					a.mu.Unlock()
					if fg.Kind != FGActive || fg.TurnID != dr.TurnID || fg.StartedAtMs != reserved || fg.SendStartedAtMs != sent {
						t.Fatalf("expected restored active turn, got %+v", fg)
					}
					q, err := k.st.LoadQueueState("s")
					if err != nil || q.Paused || len(q.Items) != 1 || q.Items[0].ItemID != b.QueueItemID ||
						q.Items[0].FlushOnIdle || q.Items[0].State != model.QueueItemStateQueued || rt.sendCalls.Load() != 1 {
						t.Fatal(q, err, rt.sendCalls.Load())
					}
				}
				check()
				meta.TsMs = sent - 1
				k.IngestFact(model.FactActivityObserved{FactMeta: meta, State: model.ActivityIdle, SourceQuality: model.ActivityQualityLifecycle})
				check()
				// Run the settle callback past its deadline without a wall-clock sleep.
				clk.Advance(time.Second)
				k.tryDequeue("s")
				check()
			})
		}
	}
}

func TestInterruptRollbackAfterStartThenDisconnect(t *testing.T) {
	for _, source := range []string{"direct", "queued"} {
		for _, mode := range []string{"rpc-failure", "timeout"} {
			t.Run(source+"/"+mode, func(t *testing.T) {
				k, a, rt, clk, dr := beginLifecycleDispatch(t, source)
				k.dispatchTurnEffect(a, dr)
				if _, _, err := k.SetQueuePaused("s", true, "manual"); err != nil {
					t.Fatal(err)
				}
				draft, _, err := k.PutDraft("s", "device", "B", nil, 0)
				if err != nil {
					t.Fatal(err)
				}
				native := "nt_" + dr.TurnID
				meta := model.FactMeta{SID: "s", OwnerAgentID: "inv", OwnerAccountID: rt.accID, OwnerNativeID: "s", TsMs: clk.NowMs()}
				clk.Advance(time.Millisecond)
				fail := mode == "rpc-failure"
				rt.failCancel.Store(fail)
				rt.onCancelHook = func() {
					k.IngestFact(model.FactTurnStarted{FactMeta: meta, TurnID: native, NativeTurnID: native})
					meta.TsMs = clk.NowMs()
					k.IngestFact(model.FactActivityObserved{FactMeta: meta, State: model.ActivityUnknown})
				}
				b, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", DeviceID: "device", Text: "B",
					Mode: model.SubmitInputModeInterruptAndSend, ClearDraft: true, BaseDraftRev: draft.Rev})
				if (err != nil) != fail || rt.cancelCalls.Load() != 1 {
					t.Fatal("unexpected cancellation result", err)
				}
				wantQueued := 0
				if !fail {
					wantQueued = 1
					clk.Advance(10*time.Second - time.Millisecond)
					k.reapLeases(clk.NowMs())
					q, err := k.st.LoadQueueState("s")
					if err != nil || len(q.Items) != 1 || !q.Items[0].FlushOnIdle {
						t.Fatal("flush lost before deadline", q, err)
					}
					clk.Advance(time.Millisecond)
					k.reapLeases(clk.NowMs())
				}
				a.mu.Lock()
				fg, unhealthy := a.state.Foreground, a.state.DriverUnhealthy
				inner := *fg.unwrapUnknown()
				text, queued := a.state.Draft.Text, len(a.state.Queue.Items)
				a.mu.Unlock()
				q, err := k.st.LoadQueueState("s")
				if !unhealthy || fg.Kind != FGUnknown || inner.Kind != FGActive || inner.TurnID != dr.TurnID ||
					fail && text != "B" || queued != wantQueued || err != nil || !q.Paused || len(q.Items) != wantQueued {
					t.Fatal(fg, inner, unhealthy, text, queued, q, err)
				}
				if !fail && (q.Items[0].ItemID != b.QueueItemID || q.Items[0].FlushOnIdle || q.Items[0].State != model.QueueItemStateQueued) {
					t.Fatal(q)
				}
				clk.Advance(time.Millisecond)
				meta.TsMs = clk.NowMs()
				k.IngestFact(model.FactTurnCompleted{FactMeta: meta, TurnID: native, NativeTurnID: native, Outcome: "completed"})
				k.tryFlushPendingOnIdle(a)
				clk.Advance(time.Second)
				k.tryDequeue("s")
				a.mu.Lock()
				defer a.mu.Unlock()
				if a.state.Foreground.Kind != FGNone || !a.state.Queue.Paused || len(a.state.Queue.Items) != wantQueued || rt.sendCalls.Load() != 1 {
					t.Fatal(a.state.Foreground, a.state.Queue, rt.sendCalls.Load())
				}
			})
		}
	}
}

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
