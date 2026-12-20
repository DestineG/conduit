package kernel

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R22LateDelivery(t *testing.T) {
	for _, mode := range []string{"reselect", "reopen", "same-actor-control", "unrelated-control"} {
		t.Run(mode, func(t *testing.T) {
			check := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			path := filepath.Join(t.TempDir(), "session.db")
			caps := model.Capabilities{SendMessage: true, TurnLifecycleEvents: true, HistoryPagination: true}
			k, rt, clk, db := invariantKernelAt(t, caps, path)
			f := auditFact("s", rt.accID)
			f.Capabilities = &caps
			k.IngestFact(f)
			a, _ := k.getActor("s")
			a.mu.Lock()
			dr, e := k.beginDispatchLocked(a, dispatchSpec{Text: "preserve"}, clk.NowMs())
			a.mu.Unlock()
			check(e)
			k.dispatchTurnEffect(a, dr)
			m := f.FactMeta
			id := "nt_" + dr.TurnID
			clk.Advance(time.Minute)
			m.TsMs = clk.NowMs()
			k.reapLeases(clk.NowMs())
			q, e := db.LoadQueueState("s")
			check(e)
			if len(q.Items) != 1 || q.Items[0].State != model.QueueItemStateNeedsConfirm {
				t.Fatal("missing confirmation")
			}
			if mode == "reselect" {
				s4r18Select(t, k, rt, false)
				s4r18Select(t, k, rt, true)
			}
			if mode == "reopen" {
				a.FlushEvents()
				k.Close()
				check(db.Close())
				k, rt, clk, db = invariantKernelAt(t, caps, path)
				clk.Advance(2 * time.Minute)
				check(k.Bootstrap(t.Context()))
				m.TsMs = clk.NowMs()
			}
			unrelated := mode == "unrelated-control"
			if unrelated {
				id = "unrelated"
			}
			x := model.Item{ItemID: "p", TurnID: id, Kind: model.ItemKindUserMessage, Status: model.ItemStatusCompleted, Text: "preserve", StartedAtMs: m.TsMs, UpdatedAtMs: m.TsMs, MessageOccurrence: 1}
			rt.historyPages = []driver.HistoryPageResult{{Items: []model.Item{x}, TerminalTurns: map[string]bool{id: true}}}
			snap := s4r18Snapshot(t, k)
			q, e = db.LoadQueueState("s")
			check(e)
			for _, it := range snap.Items {
				t.Logf("id=%s native=%s linked=%s text=%q", it.ItemID, it.TurnID, it.ProviderItemID, it.Text)
			}
			t.Logf("queue=%d paused=%v review=%v confirmation=%v", len(q.Items), q.Paused, q.NeedsReview, len(q.Items) > 0 && q.Items[0].State == model.QueueItemStateNeedsConfirm)
			if unrelated {
				if len(q.Items) != 1 {
					t.Error("unrelated confirmation")
				}
				return
			}
			if len(snap.Items) != 1 || snap.Items[0].ProviderItemID != "p" {
				t.Error("prompt not linked")
			}
			if len(q.Items) != 0 {
				t.Error("confirmed delivery still offers resend")
			}
		})
	}
}

func TestS4R22LateEndDuringOther(t *testing.T) {
	for _, mode := range []string{"overlap", "earlier-control", "later-control"} {
		t.Run(mode, func(t *testing.T) {
			k, a, rt, clk, dr := beginLifecycleDispatch(t, "queued")
			k.dispatchTurnEffect(a, dr)
			clk.Advance(time.Minute)
			k.reapLeases(clk.NowMs())
			m := auditFact("s", rt.accID).FactMeta
			m.TsMs = clk.NowMs()
			id := "nt_" + dr.TurnID
			start := func(id string) {
				k.IngestFact(model.FactTurnStarted{FactMeta: m, TurnID: id, NativeTurnID: id, KeyedCompletion: true})
			}
			end := func(id string) {
				k.IngestFact(model.FactTurnCompleted{FactMeta: m, TurnID: id, NativeTurnID: id, Outcome: "completed"})
			}
			if mode != "later-control" {
				start("other")
			}
			if mode == "earlier-control" {
				end("other")
			}
			start(id)
			end(id)
			if mode == "later-control" {
				start("other")
			}
			if mode != "earlier-control" {
				end("other")
			}
			q, e := k.st.LoadQueueState("s")
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("queue=%d paused=%v", len(q.Items), q.Paused)
			if len(q.Items) != 0 {
				t.Error("exact lifecycle dropped during unrelated foreground")
			}
		})
	}
}
