package kernel

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// As in codex.syncOnce, keep requesting coverage of archives until OnApplied.
func TestS4R17ArchiveReplacement(t *testing.T) {
	for _, how := range []string{"off-on", "off-then-on", "stable-control"} {
		t.Run(how, func(t *testing.T) {
			k, rt, clk, db := newInvariantKernel(t, s4r14Caps())
			if _, e := k.agents.AcquireRuntime(t.Context(), rt.accID); e != nil {
				t.Fatal(e)
			}
			f := auditFact("s", rt.accID)
			f.NativeID = "01946a62-1978-7085-8f52-973a036ba577"
			f.HasRemoteAnnotations, f.Archived = true, true
			k.IngestFact(f)
			toggle := func(on bool) {
				if e := s4r14Toggle(t, k, rt.accID, on); e != nil {
					t.Fatal(e)
				}
			}
			var ack bool
			var calls int
			rt.onApplied = func() { ack = true }
			rt.reconcile = func(ids []string) map[string]driver.ReconcileResult {
				if len(ids) != 1 || ids[0] != f.NativeID {
					t.Fatal(ids)
				}
				calls++
				if calls == 1 && how != "stable-control" {
					toggle(false)
					if how == "off-on" {
						toggle(true)
					}
				}
				return map[string]driver.ReconcileResult{f.NativeID: {Action: driver.ReconcileDetach}}
			}
			round := func() {
				clk.Advance(time.Minute)
				k.reconcileTopLevelSnapshot(model.FactTopLevelSnapshot{FactMeta: model.FactMeta{
					AgentID: "inv", SourceID: rt.accID, TsMs: clk.NowMs()}, IncludeArchived: !ack}, &reconcileSlot{}, 0)
			}
			round()
			if how == "off-then-on" {
				toggle(true)
			}
			first := ack
			if first != (how == "stable-control") {
				t.Fatal("incorrect archive acknowledgement", first)
			}
			round()
			rec, e := db.GetSession("s")
			if e != nil {
				t.Fatal(e)
			}
			_, visible := k.getActor("s")
			t.Logf("first ack=%t, calls=%d, visible=%t, detached=%d", first, calls, visible, rec.DetachedAtMs)
			if visible || rec.DetachedAtMs == 0 || !ack {
				t.Error("archived row still visible after two rounds")
			}
		})
	}
}

func TestS4R17EchoOwnership(t *testing.T) {
	for _, route := range []string{"repeat", "prefix", "gateway-prefix", "gateway-untoggled-control", "untoggled-control", "different-control"} {
		t.Run(route, func(t *testing.T) {
			k, a, rt, clk, dr := beginLifecycleDispatch(t, "direct")
			k.dispatchTurnEffect(a, dr)
			f := auditFact("s", rt.accID)
			meta := func() model.FactMeta {
				clk.Advance(time.Millisecond)
				m := f.FactMeta
				m.TsMs = clk.NowMs()
				return m
			}
			emit := func(turn, id, text string) model.Item {
				k.IngestFact(model.FactTurnStarted{FactMeta: meta(), TurnID: turn, NativeTurnID: turn})
				m := meta()
				item := model.Item{ItemID: id, TurnID: turn, Kind: model.ItemKindUserMessage, Text: text, Status: model.ItemStatusInProgress, StartedAtMs: m.TsMs, UpdatedAtMs: m.TsMs}
				k.IngestFact(model.FactItemUpsert{FactMeta: m, Item: item})
				m = meta()
				item.UpdatedAtMs = m.TsMs
				item.Status = model.ItemStatusCompleted
				k.IngestFact(model.FactItemUpsert{FactMeta: m, Item: item})
				k.IngestFact(model.FactTurnCompleted{FactMeta: meta(), TurnID: turn, NativeTurnID: turn, Outcome: "completed"})
				return item
			}
			first := emit("nt_"+dr.TurnID, "echo-a", dr.SendReq.Text)
			rt.historyPages = []driver.HistoryPageResult{{Items: []model.Item{first}}}
			snap := func() []model.Item {
				ar, e := k.AttachSession("phone", "s", 0, true, 0)
				if e != nil || ar.Snapshot == nil {
					t.Fatal(e)
				}
				k.DetachSession("phone", "s")
				return ar.Snapshot.Items
			}
			if items := snap(); len(items) != 1 || items[0].TurnID != first.TurnID {
				t.Fatal("baseline", items)
			}
			if route != "untoggled-control" && route != "gateway-untoggled-control" {
				for _, on := range []bool{false, true} {
					if e := s4r14Toggle(t, k, rt.accID, on); e != nil {
						t.Fatal(e)
					}
				}
			}
			if items := snap(); len(items) != 1 || items[0].TurnID != first.TurnID {
				t.Fatal("before second message", items)
			}
			text := first.Text
			if route == "prefix" {
				text += " a different file"
			}
			if route == "different-control" {
				text = "unrelated text"
			}
			secondID := "next-turn"
			if route == "gateway-prefix" || route == "gateway-untoggled-control" {
				text += " a different file"
				b, _ := k.getActor("s")
				b.mu.Lock()
				step, e := k.beginDispatchLocked(b, dispatchSpec{Text: text}, clk.NowMs())
				b.mu.Unlock()
				if e != nil {
					t.Fatal(e)
				}
				k.dispatchTurnEffect(b, step)
				secondID = "nt_" + step.TurnID
			}
			second := emit(secondID, "echo-b", text)
			got := snap()
			for _, v := range got {
				t.Logf("turn=%q text=%q", v.TurnID, v.Text)
			}
			if len(got) != 2 || got[0].TurnID != first.TurnID || got[1].TurnID != second.TurnID || got[0].Text != first.Text || got[1].Text != second.Text {
				t.Error("a second real user message overwrote the first")
			}
		})
	}
}

func TestS4R17WithdrawalHistory(t *testing.T) {
	for _, route := range []string{"disabled-append", "restart-after-append", "journal-only", "unchanged-control", "no-toggle-control"} {
		t.Run(route, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.db")
			caps := s4r14Caps()
			caps.HistoryPagination = true
			k, rt, _, db := invariantKernelAt(t, caps, path)
			f := auditFact("s", rt.accID)
			f.HasOlderHistory = true
			k.IngestFact(f)
			old := model.Item{ItemID: "a", Kind: model.ItemKindMarkdown, Status: model.ItemStatusCompleted, Text: "before withdrawal"}
			newItem := model.Item{ItemID: "b", Kind: model.ItemKindMarkdown, Status: model.ItemStatusCompleted, Text: "new response"}
			rt.historyPages = []driver.HistoryPageResult{{Items: []model.Item{old}}}
			before, e := k.AttachSession("phone", "s", 0, true, 500)
			if e != nil || before.Snapshot == nil || len(before.Snapshot.Items) != 1 {
				t.Fatal("initial history", e)
			}
			k.DetachSession("phone", "s")
			if _, _, e = k.SetQueuePaused("s", true, "manual"); e != nil {
				t.Fatal(e)
			}
			if _, e = k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeEnqueue, Text: "queued"}); e != nil {
				t.Fatal(e)
			}
			before, e = k.AttachSession("phone", "s", 0, true, 500)
			if e != nil || before.HeadSeq == 0 {
				t.Fatal(e)
			}
			k.DetachSession("phone", "s")
			if route != "no-toggle-control" {
				if e = s4r14Toggle(t, k, rt.accID, false); e != nil {
					t.Fatal(e)
				}
				if route == "disabled-append" {
					rt.historyPages = []driver.HistoryPageResult{{Items: []model.Item{old, newItem}}}
				}
				if e = s4r14Toggle(t, k, rt.accID, true); e != nil {
					t.Fatal(e)
				}
			}
			if route == "journal-only" || route == "restart-after-append" || route == "no-toggle-control" {
				k.IngestFact(model.FactItemUpsert{FactMeta: f.FactMeta, Item: newItem})
				if route == "journal-only" {
					k.IngestFact(model.FactItemDelta{FactMeta: f.FactMeta, Kind: model.ItemKindMarkdown, ItemID: "b", TextDelta: " tail"})
				}
				a, _ := k.getActor("s")
				a.FlushEvents()
				evs, e := db.ListEventsAfter("s", before.HeadSeq, 500)
				if e != nil || len(evs) == 0 || evs[len(evs)-1].ItemID != "b" {
					t.Fatal("journal", e, evs)
				}
				k.Close()
				if e = db.Close(); e != nil {
					t.Fatal(e)
				}
				k, rt, _, db = invariantKernelAt(t, caps, path)
				rt.historyPages = []driver.HistoryPageResult{{Items: []model.Item{old, newItem}}}
				if route == "journal-only" {
					rt.historyPages = []driver.HistoryPageResult{{Items: []model.Item{old}}}
				}
				if e = k.Bootstrap(t.Context()); e != nil {
					t.Fatal(e)
				}
			}
			after, e := k.AttachSession("phone", "s", before.HeadSeq, route == "no-toggle-control", 500)
			if e != nil || after.Snapshot == nil {
				t.Fatal("snapshot", e)
			}
			if route != "no-toggle-control" && !after.Snapshot.Queue.NeedsReview {
				t.Error("review lost")
			}
			if after.HeadSeq != after.Snapshot.SnapshotSeq {
				t.Fatal("snapshot head mismatch")
			}
			if route == "journal-only" {
				items := after.Snapshot.Items
				if len(items) != 2 || items[0].ItemID != "a" || items[1].ItemID != "b" || items[1].Text != "new response tail" {
					t.Fatal(items)
				}
				return
			}
			page, e := k.FetchHistoryPage(t.Context(), "s", "", 40)
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("head %d -> %d, snapshot items=%d, provider items=%d, hasOlder=%v", before.HeadSeq, after.HeadSeq, len(after.Snapshot.Items), len(page.Items), after.Detail.History.HasOlder)
			if len(after.Snapshot.Items) != len(page.Items) || after.Snapshot.Items[len(page.Items)-1].ItemID != page.Items[len(page.Items)-1].ItemID {
				t.Error("the forced current-head snapshot omits a provider response")
			}
		})
	}
}

// A native request and its new turn follow the accepted turn's end in wire
// order. Only the delivery time of the turn/start reply changes.
func TestS4R17LaterInput(t *testing.T) {
	for _, route := range []string{"early", "reply-first-control"} {
		t.Run(route, func(t *testing.T) {
			k, a, rt, clk, dr := beginLifecycleDispatch(t, "queued")
			caps := s4r14Caps()
			f := auditFact("s", rt.accID)
			f.Capabilities = &caps
			k.IngestFact(f)
			next := func() model.FactMeta {
				clk.Advance(time.Millisecond)
				m := f.FactMeta
				m.TsMs = clk.NowMs()
				return m
			}
			events := func() {
				native := "nt_" + dr.TurnID
				k.IngestFact(model.FactTurnCompleted{FactMeta: next(), TurnID: native, NativeTurnID: native, Outcome: "completed"})
				k.IngestFact(model.FactTurnStarted{FactMeta: next(), TurnID: "second", NativeTurnID: "second"})
				in := model.PendingInput{RequestID: "ask", TurnID: "second", Generation: 12, ReplyMode: model.InputReplyModeText, Questions: []model.InputQuestion{{ID: "q", Prompt: "Go?"}}}
				k.IngestFact(model.FactInputRequested{FactMeta: next(), RequestID: in.RequestID, TurnID: in.TurnID, Input: in})
				a.mu.Lock()
				defer a.mu.Unlock()
				if len(a.state.PendingInputs) != 1 {
					t.Fatal("request never entered the actor")
				}
			}
			if route == "early" {
				rt.onSend = func(driver.SendTurnReq) { events() }
			}
			k.dispatchTurnEffect(a, dr)
			if route != "early" {
				events()
			}
			a.mu.Lock()
			n, id := len(a.state.PendingInputs), a.state.Foreground.NativeTurnID
			a.mu.Unlock()
			_, _, e := k.RespondInput(t.Context(), "s", "ask", "yes")
			toggle := s4r14Toggle(t, k, rt.accID, false)
			t.Logf("native=%q pending=%d answer=%v RPCs=%d disable=%v", id, n, e, rt.respondCalls.Load(), toggle)
			if n != 1 || id != "second" || e != nil || rt.respondCalls.Load() != 1 || toggle == nil {
				t.Error("lost the following live turn and its question")
			}
		})
	}
}

func TestS4R17SavedCancellation(t *testing.T) {
	fg := ForegroundSlot{TurnID: "local", pendingNative: &pendingNativeTurns{}}
	for i := range maxDeferredNative + 8 {
		id := fmt.Sprint(i)
		fg.deferNative(id, id, model.FactTurnCompleted{TurnID: id, NativeTurnID: id})
	}
	if len(fg.takeNative()) != maxDeferredNative {
		t.Fatal("unbounded native window")
	}
	for _, route := range []string{"rejected", "lost", "timeout", "accepted", "ambiguous"} {
		t.Run(route, func(t *testing.T) {
			k, a, rt, clk, dr := beginLifecycleDispatch(t, "direct")
			var held *pendingNativeTurns
			if route == "rejected" {
				rt.sendErr = model.NewError(model.ErrorCodeQuotaExhausted, "quota")
			}
			if route == "ambiguous" {
				rt.sendErr = &model.DomainError{Code: model.ErrorCodeAgentUnavailable, AmbiguousDelivery: true}
			}
			rt.onSend = func(req driver.SendTurnReq) {
				meta := auditFact("s", rt.accID).FactMeta
				meta.TsMs = clk.NowMs()
				for i := range 8 {
					id := fmt.Sprint(i)
					k.IngestFact(model.FactTurnCompleted{FactMeta: meta, TurnID: id, NativeTurnID: id, Outcome: "completed"})
				}
				if _, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "interrupt", Mode: model.SubmitInputModeInterruptAndSend}); err != nil {
					t.Fatal(err)
				}
				a.mu.Lock()
				a.state.AwaitingInputScan = true
				held = a.state.Foreground.Saved.pendingNative
				n := len(held.events)
				a.mu.Unlock()
				if n != 8 {
					t.Fatal(n)
				}
				switch route {
				case "lost":
					k.IngestFact(model.FactRuntimeLost{FactMeta: meta})
				case "timeout":
					k.reapLeases(dr.DeadlineMs + 1)
				case "accepted":
					id := "nt_" + req.TurnID
					k.IngestFact(model.FactTurnCompleted{FactMeta: meta, TurnID: id, NativeTurnID: id, Outcome: "cancelled"})
				}
			}
			k.dispatchTurnEffect(a, dr)
			a.mu.Lock()
			defer a.mu.Unlock()
			if held == nil || held.events != nil || a.inFlightWrites != 0 {
				t.Fatal("deferred facts survived settlement")
			}
		})
	}
}
