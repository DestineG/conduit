package kernel

import (
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// Only the order of acceptance and the initial history read varies.
// A real input echo follows both. No independent start is injected.
func TestS4R20HydrateEcho(t *testing.T) {
	for _, mode := range []string{"read-after", "read-before-control", "live-first-control"} {
		t.Run(mode, func(t *testing.T) {
			k, a, rt, clk, dr := beginLifecycleDispatch(t, "queued")
			m := auditFact("s", rt.accID).FactMeta
			m.TsMs = clk.NowMs()
			it := model.Item{ItemID: "p", TurnID: "nt_" + dr.TurnID, Kind: model.ItemKindUserMessage, Text: dr.SendReq.Text, Status: model.ItemStatusCompleted, StartedAtMs: m.TsMs, UpdatedAtMs: m.TsMs}
			rt.historyPages = []driver.HistoryPageResult{{Items: []model.Item{it}}}
			attach := func() {
				if _, e := k.AttachSession("phone", "s", 0, true, 10); e != nil {
					t.Fatal(e)
				}
			}
			live := func() { k.IngestFact(model.FactItemUpsert{FactMeta: m, Item: it}) }
			if mode == "read-before-control" {
				rt.onSend = func(driver.SendTurnReq) { attach() }
			}
			k.dispatchTurnEffect(a, dr)
			if mode == "live-first-control" {
				live()
			}
			if mode != "read-before-control" {
				attach()
			}
			if mode != "live-first-control" {
				a.mu.Lock()
				if len(a.state.Queue.Items) != 1 {
					t.Error("history alone acknowledged dispatch")
				}
				a.mu.Unlock()
				live()
			}
			k.reapLeases(dr.DeadlineMs + 1)
			a.mu.Lock()
			defer a.mu.Unlock()
			for _, x := range a.state.Items {
				t.Logf("display=%s provider=%s text=%s turn=%s", x.ItemID, x.ProviderItemID, x.Text, x.TurnID)
			}
			q := a.state.Queue
			t.Logf("remaining=%d needs-confirm=%v", len(q.Items), len(q.Items) > 0 && q.Items[0].State == model.QueueItemStateNeedsConfirm)
			if len(a.state.Items) != 1 || a.state.Items[0].ProviderItemID != it.ItemID || len(q.Items) > 0 {
				t.Error("one live echo should bind once and settle the dispatch")
			}
		})
	}
}
