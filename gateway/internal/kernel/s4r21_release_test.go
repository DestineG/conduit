package kernel

import (
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R21AfterCompletionEcho(t *testing.T) {
	for _, mode := range []string{"read-after-end", "echo-after-end", "read-first-control", "live-first-control"} {
		t.Run(mode, func(t *testing.T) {
			k, a, rt, clk, dr := beginLifecycleDispatch(t, "queued")
			k.dispatchTurnEffect(a, dr)
			clk.Advance(time.Second)
			m := auditFact("s", rt.accID).FactMeta
			m.TsMs = clk.NowMs()
			native := "nt_" + dr.TurnID
			x := model.Item{ItemID: "p", TurnID: native, Text: dr.SendReq.Text, Kind: model.ItemKindUserMessage, Status: model.ItemStatusCompleted, StartedAtMs: m.TsMs, UpdatedAtMs: m.TsMs}
			rt.historyPages = []driver.HistoryPageResult{{Items: []model.Item{x}, TerminalTurns: map[string]bool{native: true}}}
			attach := func() {
				if _, e := k.AttachSession("watch", "s", 0, true, 0); e != nil {
					t.Fatal(e)
				}
			}
			live := func() { k.IngestFact(model.FactItemUpsert{FactMeta: m, Item: x}) }
			k.IngestFact(model.FactTurnStarted{FactMeta: m, TurnID: native, NativeTurnID: native, KeyedCompletion: true})
			if mode == "read-first-control" {
				attach()
			}
			if mode == "live-first-control" {
				live()
			}
			k.IngestFact(model.FactTurnCompleted{FactMeta: m, TurnID: native, NativeTurnID: native, Outcome: "completed"})
			if mode == "echo-after-end" {
				live()
			}
			attach()
			a.mu.Lock()
			defer a.mu.Unlock()
			for _, it := range a.state.Items {
				t.Logf("display=%s provider=%s turn=%s text=%q", it.ItemID, it.ProviderItemID, it.TurnID, it.Text)
			}
			if len(a.state.Items) != 1 || a.state.Items[0].ProviderItemID != "p" || len(a.state.Queue.Items) != 0 {
				t.Error("one acknowledged dispatch was rendered twice")
			}
		})
	}
}

func TestS4R21BlankHydration(t *testing.T) {
	for _, mode := range []string{"blank", "before-acceptance-control", "filled-control", "live-blank-control"} {
		t.Run(mode, func(t *testing.T) {
			k, a, rt, clk, dr := beginLifecycleDispatch(t, "queued")
			m := auditFact("s", rt.accID).FactMeta
			m.TsMs = clk.NowMs() + 1000
			x := model.Item{ItemID: "p", TurnID: "nt_" + dr.TurnID, Kind: model.ItemKindUserMessage, Status: model.ItemStatusInProgress, StartedAtMs: m.TsMs, UpdatedAtMs: m.TsMs}
			if mode == "filled-control" {
				x.Text = dr.SendReq.Text
			}
			rt.historyPages = []driver.HistoryPageResult{{Items: []model.Item{x}, TerminalTurns: map[string]bool{}}}
			attach := func() {
				if _, e := k.AttachSession("watch", "s", 0, true, 0); e != nil {
					t.Fatal(e)
				}
			}
			if mode == "before-acceptance-control" {
				rt.onSend = func(driver.SendTurnReq) { clk.Advance(time.Second); attach() }
			}
			k.dispatchTurnEffect(a, dr)
			if mode != "before-acceptance-control" {
				clk.Advance(time.Second)
				if mode == "live-blank-control" {
					k.IngestFact(model.FactItemUpsert{FactMeta: m, Item: x})
				} else {
					attach()
				}
			}
			a.mu.Lock()
			if len(a.state.Queue.Items) != 1 {
				a.mu.Unlock()
				t.Fatal("history confirmed dispatch")
			}
			a.mu.Unlock()
			k.IngestFact(model.FactTurnCompleted{FactMeta: m, TurnID: x.TurnID, NativeTurnID: x.TurnID, Outcome: "completed"})
			k.reapLeases(dr.DeadlineMs + 1)
			a.mu.Lock()
			defer a.mu.Unlock()
			for _, it := range a.state.Items {
				t.Logf("display=%s provider=%s turn=%s text=%q", it.ItemID, it.ProviderItemID, it.TurnID, it.Text)
			}
			if len(a.state.Items) != 1 || a.state.Items[0].Text != dr.SendReq.Text {
				t.Error("blank input displaced submitted text")
			}
			if len(a.state.Queue.Items) != 0 {
				t.Error("completion did not settle dispatch")
			}
		})
	}
}

func TestS4R21ExpiredReservation(t *testing.T) {
	for _, mode := range []string{"exact-live", "terminal-history", "edited-control", "other-turn-control", "partial-history-control"} {
		t.Run(mode, func(t *testing.T) {
			k, a, rt, clk, dr := beginLifecycleDispatch(t, "queued")
			k.dispatchTurnEffect(a, dr)
			clk.Advance(time.Minute)
			k.reapLeases(clk.NowMs())
			a.mu.Lock()
			if len(a.state.Queue.Items) != 1 || a.state.Queue.Items[0].State != model.QueueItemStateNeedsConfirm {
				a.mu.Unlock()
				t.Fatal("missing reservation")
			}
			if mode == "edited-control" {
				a.state.Queue.Items[0].EditRev++
			}
			a.mu.Unlock()
			m := auditFact("s", rt.accID).FactMeta
			m.TsMs = clk.NowMs()
			x := model.Item{ItemID: "p", TurnID: "nt_" + dr.TurnID, Text: dr.SendReq.Text, Kind: model.ItemKindUserMessage, Status: model.ItemStatusCompleted, StartedAtMs: m.TsMs, UpdatedAtMs: m.TsMs}
			if mode == "other-turn-control" {
				x.TurnID = "other"
			}
			if mode == "terminal-history" || mode == "partial-history-control" {
				rt.historyPages = []driver.HistoryPageResult{{Items: []model.Item{x}, TerminalTurns: map[string]bool{x.TurnID: mode == "terminal-history"}}}
				if _, err := k.AttachSession("watch", "s", 0, true, 0); err != nil {
					t.Fatal(err)
				}
			} else {
				k.IngestFact(model.FactItemUpsert{FactMeta: m, Item: x})
			}
			q, err := k.st.LoadQueueState("s")
			if err != nil {
				t.Fatal(err)
			}
			want := mode == "exact-live" || mode == "terminal-history"
			if (len(q.Items) == 0) != want || q.Paused == want {
				t.Fatalf("settled=%v queue=%+v", want, q)
			}
		})
	}
}

func TestS4R21EqualLiveOccurrences(t *testing.T) {
	s := NewSessionState(model.SessionRecord{})
	for i, id := range []string{"file1", "file2", "p1", "p2", "p2", "p3"} {
		it := model.Item{ItemID: id, TurnID: "same", Kind: model.ItemKindMarkdown, Status: model.ItemStatusCompleted, Text: " equal "}
		if i < 2 {
			it.FallbackID = true
			it.MessageOccurrence = i + 1
			it.Text = "equal"
		}
		Reduce(s, model.FactItemUpsert{Item: it}, int64(i+1))
	}
	if len(s.Items) != 3 || s.Items[0].ProviderItemID != "p1" || s.Items[1].ProviderItemID != "p2" || s.Items[2].ItemID != "p3" {
		t.Fatal(s.Items)
	}
}
