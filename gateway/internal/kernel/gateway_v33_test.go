package kernel

import (
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestScrubSnapshotOnHydration(t *testing.T) {
	k, _, _, st := newInvariantKernel(t, model.Capabilities{})
	rec := model.SessionRecord{SessionID: "agy:test", AgentID: "antigravity", NativeID: "test", HeadSeq: 8}
	if err := st.UpsertSession(&rec); err != nil {
		t.Fatal(err)
	}
	snap := model.SessionSnapshot{SnapshotSeq: 8, Items: []model.Item{
		{ItemID: "1", Kind: model.ItemKindMarkdown, Text: "# Resuming from a compaction details"},
		{ItemID: "2", Kind: model.ItemKindMarkdown, Text: "a <CONTEXT_SUMMARY>"},
		{ItemID: "3", Kind: model.ItemKindMarkdown, Text: "[ARTIFACT:x] NOTE: The output was truncated"},
		{ItemID: "4", Kind: model.ItemKindUserMessage, Text: "<CONTEXT_SUMMARY>"},
		{ItemID: "5", Kind: model.ItemKindMarkdown, Text: "ok"},
	}}
	snap.Detail.Row.SessionID = rec.SessionID
	if err := st.SaveSessionSnapshot(&snap); err != nil {
		t.Fatal(err)
	}
	a := k.hydrateSession(rec, nil)
	if a.state.Record.HeadSeq != 9 || len(a.state.Items) != 2 || a.state.ItemIndex["5"] != 1 {
		t.Fatal(a.state.Items)
	}
	attached, err := k.AttachSession("phone", rec.SessionID, 8, false, 100)
	if err != nil || !attached.WillSendSnapshot || attached.Snapshot == nil || len(attached.Snapshot.Items) != 2 {
		t.Fatal(attached, err)
	}
	saved, err := st.GetSessionSnapshot(rec.SessionID)
	if err != nil || saved.SnapshotSeq != 9 || len(saved.Items) != 2 {
		t.Fatal(saved, err)
	}
	persisted, err := st.GetSession(rec.SessionID)
	if err != nil || persisted.HeadSeq != 9 {
		t.Fatal(persisted, err)
	}
	if len(scrubLeakedCompactionItems(rec.AgentID, saved.Items)) != 2 {
		t.Fatal("not idempotent")
	}
}

func TestDraftRaceTombstone(t *testing.T) {
	k, _, _, st := newInvariantKernel(t, model.Capabilities{})
	d := model.SessionDraft{SessionID: "inv:race", UpdatedByDevice: "phone", Text: "hello ", Rev: 4}
	for _, pair := range [][2]string{{"desktop", "hello"}, {"phone", "other"}} {
		if _, ok := ClearDraftOnSubmit(d, true, 3, pair[0], pair[1], 10); ok {
			t.Fatal(pair)
		}
	}
	next, ok := ClearDraftOnSubmit(d, true, 3, "phone", " hello", 10)
	if !ok || next.Rev != 5 || next.Text != "" || next.Attachments == nil {
		t.Fatal(next)
	}
	if err := st.SaveDraft(&next); err != nil {
		t.Fatal(err)
	}
	a := k.hydrateSession(model.SessionRecord{SessionID: d.SessionID, AgentID: "inv", NativeID: "race"}, nil)
	if a.state.Draft.Rev != 5 || a.state.Draft.Attachments == nil {
		t.Fatal(a.state.Draft)
	}
	got, _, err := k.PutDraft(d.SessionID, "phone", "hello", nil, 4)
	if err != nil || got.Rev != 5 || got.Text != "" {
		t.Fatal(got, err)
	}
	if empty, ok := ClearDraftOnSubmit(next, true, 5, "phone", "", 12); !ok || empty.Rev != 6 {
		t.Fatal(empty)
	}
}

func TestPostTurnQuotaThrottle(t *testing.T) {
	k, _, clk, _ := newInvariantKernel(t, model.Capabilities{})
	k.scheduleQuota("inv/acc1", true)
	first := k.quota.last["inv/acc1"]
	clk.Advance(59 * time.Second)
	k.scheduleQuota("inv/acc1", true)
	k.scheduleQuota("inv/acc2", true)
	if k.quota.last["inv/acc1"] != first || !k.quota.last["inv/acc2"].After(first) {
		t.Fatal(k.quota.last)
	}
	clk.Advance(time.Second)
	k.scheduleQuota("inv/acc1", true)
	if !k.quota.last["inv/acc1"].After(first) {
		t.Fatal("quota throttle did not expire")
	}
	k.Close()
	if k.quota.ctx.Err() == nil {
		t.Fatal("refresh context live after Close")
	}
}

func TestCatalogQuotaIsolation(t *testing.T) {
	k, _, _, st := newInvariantKernel(t, model.Capabilities{})
	acc, err := st.GetAccount("inv/acc1")
	if err != nil {
		t.Fatal(err)
	}
	acc.QuotaWindows = []model.QuotaWindow{{WindowID: "official", HasOfficialQuota: true, RemainingPercent: 93, Stale: true}}
	if err := st.UpsertAccount(acc); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"inv/acc1", "inv/acc2"} {
		cat, err := k.GetControlCatalog(t.Context(), "inv", "", id, "")
		if err != nil || cat.AccountID != id || len(cat.QuotaWindows) == 0 {
			t.Fatal(cat, err)
		}
		w := cat.QuotaWindows[0]
		if id == "inv/acc1" && (!w.Stale || w.RemainingPercent != 93) || id == "inv/acc2" && w.Source != model.QuotaSourceLocalTelemetry {
			t.Fatal(w)
		}
	}
}
