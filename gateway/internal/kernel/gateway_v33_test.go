package kernel

import (
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver/antigravity"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestScrubSnapshotOnHydration(t *testing.T) {
	k, _, _, st := newInvariantKernel(t, model.Capabilities{})
	d := antigravity.New(antigravity.Config{})
	k.accounts.Pool().RegisterDriver(d)
	rec := model.SessionRecord{SessionID: "agy:test", AgentID: "antigravity", NativeID: "test", HeadSeq: 8}
	if err := st.UpsertSession(&rec); err != nil {
		t.Fatal(err)
	}
	snap := model.SessionSnapshot{SnapshotSeq: 8, Items: []model.Item{
		{ItemID: "1", Kind: model.ItemKindMarkdown, Text: "# Resuming from a compaction details"},
		{ItemID: "2", Kind: model.ItemKindMarkdown, Text: "Prose quoting \"<CONTEXT_SUMMARY>\""},
		{ItemID: "3", Kind: model.ItemKindMarkdown, Text: "[ARTIFACT:x] Path: file:///a NOTE: The output was truncated"},
		{ItemID: "4", Kind: model.ItemKindUserMessage, Text: "<CONTEXT_SUMMARY>"},
		{ItemID: "5", Kind: model.ItemKindMarkdown, Text: "ok"},
	}}
	snap.Detail.Row.SessionID = rec.SessionID
	if err := st.SaveSessionSnapshot(&snap); err != nil {
		t.Fatal(err)
	}
	a := k.hydrateSession(rec, nil)
	if a.state.Record.HeadSeq != 9 || len(a.state.Items) != 3 || a.state.Items[0].ItemID != "2" || a.state.ItemIndex["5"] != 2 {
		t.Fatal(a.state.Items)
	}
	attached, err := k.AttachSession("phone", rec.SessionID, 8, false, 100)
	if err != nil || !attached.WillSendSnapshot || attached.Snapshot == nil || len(attached.Snapshot.Items) != 3 {
		t.Fatal(attached, err)
	}
	saved, err := st.GetSessionSnapshot(rec.SessionID)
	if err != nil || saved.SnapshotSeq != 9 || len(saved.Items) != 3 {
		t.Fatal(saved, err)
	}
	persisted, err := st.GetSession(rec.SessionID)
	if err != nil || persisted.HeadSeq != 9 {
		t.Fatal(persisted, err)
	}
	if len(d.CleanSnapshotItems(saved.Items)) != 3 {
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
		cat, err := k.GetControlCatalog(t.Context(), "inv", "", id, "", "")
		if err != nil || cat.AccountID != id || len(cat.QuotaWindows) == 0 {
			t.Fatal(cat, err)
		}
		w := cat.QuotaWindows[0]
		if id == "inv/acc1" && (!w.Stale || w.RemainingPercent != 93) || id == "inv/acc2" && w.Source != model.QuotaSourceLocalTelemetry {
			t.Fatal(w)
		}
	}
}

func TestDraftCrossDeviceAndZeroBase(t *testing.T) {
	d := model.SessionDraft{Rev: 3, UpdatedByDevice: "phone"}
	for _, tc := range []struct {
		device string
		base   uint64
	}{{"desktop", 1}, {"phone", 0}, {"", 1}} {
		got, merged := MergeDraftCAS(d, "new", []model.AttachmentRef{{BlobID: "file"}}, tc.base, tc.device, 10)
		if merged || got.Rev != 4 || got.Text != "new" || len(got.Attachments) != 1 {
			t.Fatal(got)
		}
		if _, cleared := ClearDraftOnSubmit(got, true, 0, "other", "new", 11); cleared {
			t.Fatal("unseen draft cleared")
		}
	}
	d.Attachments = []model.AttachmentRef{{BlobID: "desktop"}}
	merged, ok := MergeDraftCAS(d, "local", nil, 1, "other", 10)
	if !ok {
		t.Fatal("expected attachment merge")
	}
	if _, cleared := ClearDraftOnSubmit(merged, true, 1, "other", "local", 11); cleared {
		t.Fatal("unseen merged attachment cleared")
	}
	if _, cleared := ClearDraftOnSubmit(d, true, 0, "other", "", 11); cleared {
		t.Fatal("unseen attachment cleared")
	}
}

func TestCatalogUnavailableAccount(t *testing.T) {
	k, rt, _, st := newInvariantKernel(t, model.Capabilities{})
	acc, _ := st.GetAccount(rt.accID)
	acc.QuotaWindows = []model.QuotaWindow{{WindowID: "private", HasOfficialQuota: true}}
	if err := st.UpsertAccount(acc); err != nil {
		t.Fatal(err)
	}
	rt.catalog.AccountID = rt.accID
	rt.catalog.QuotaWindows = acc.QuotaWindows
	rt.catalog.Models = []model.ModelDescriptor{{ModelID: "private"}}
	if cat, err := k.GetControlCatalog(t.Context(), "inv", "", "inv/missing", "", ""); err != nil || cat == nil || cat.AccountID != "inv/missing" || len(cat.Models) != 0 || cat.ModelReadOnlyReason == "" || len(cat.QuotaWindows) != 0 {
		t.Fatal(cat, err)
	}
}

func TestConfigValidationBeforeCommit(t *testing.T) {
	k, rt, _, _ := newInvariantKernel(t, model.Capabilities{})
	a := k.hydrateSession(model.SessionRecord{SessionID: "inv:cfg", AgentID: "inv", AccountID: rt.accID}, nil)
	rt.catalog.Models = []model.ModelDescriptor{{ModelID: "fixed"}, {ModelID: "flex", ReasoningEfforts: []model.ReasoningEffortOption{{ID: "high"}}}}
	set := func(id, eff string) error {
		_, _, err := k.SetSessionConfig(t.Context(), "inv:cfg", &model.ModelSelection{ModelID: id, ReasoningEffort: eff}, nil, 0)
		return err
	}
	for _, id := range []string{"fixed", "unknown"} {
		if set(id, "high") == nil {
			t.Fatal(id)
		}
	}
	if set("flex", "") == nil || a.state.Record.ActiveConfig.ConfigRev != 0 {
		t.Fatal(a.state.Record.ActiveConfig)
	}
	if err := set("flex", "high"); err != nil {
		t.Fatal(err)
	}
	rt.onCatalog = func() { a.mu.Lock(); defer a.mu.Unlock(); a.state.Record.AccountID = "inv/acc2" }
	if set("fixed", "") == nil || a.state.Record.ActiveConfig.ConfigRev != 1 {
		t.Fatal("binding changed during validation")
	}
}

func TestLiveQuotaRecoveryAndStaleFallback(t *testing.T) {
	k, rt, _, st := newInvariantKernel(t, model.Capabilities{SendMessage: true})
	acc, _ := st.GetAccount(rt.accID)
	acc.State = model.AccountStateQuotaExhausted
	acc.AsOfMs = 200
	acc.QuotaWindows = []model.QuotaWindow{{HasOfficialQuota: true, WindowID: "live", AsOfMs: 200}}
	if err := st.UpsertAccount(acc); err != nil {
		t.Fatal(err)
	}
	sessions := map[string]*SessionState{}
	for _, id := range []string{"system", "manual", "auth", "confirm"} {
		s := k.hydrateSession(model.SessionRecord{SessionID: "inv:" + id, AgentID: "inv", AccountID: rt.accID}, nil).state
		s.AccountBlocked = true
		s.AccountBlockReason = "quota"
		s.AttentionFlags = model.AttentionQuota
		s.Queue.Paused = true
		s.QueuePausedBySystem = id != "manual"
		if id == "auth" {
			s.AttentionFlags |= model.AttentionAuthRequired
		}
		if id == "confirm" {
			s.AttentionFlags |= model.AttentionNeedsConfirm
		}
		s.Phase = model.SessionPhaseBlocked
		sessions[id] = s
	}
	rt.quota = []model.QuotaWindow{{HasOfficialQuota: true, WindowID: "historic", RemainingPercent: 60, AsOfMs: 100, Stale: true}}
	got, err := k.accounts.RefreshQuota(t.Context(), rt.accID)
	if err != nil || !got.Stale || got.AsOfMs != 200 || !got.QuotaWindows[0].Stale || got.QuotaWindows[0].WindowID != "live" || got.State != model.AccountStateQuotaExhausted || !sessions["system"].AccountBlocked {
		t.Fatal(got, err)
	}
	rt.quota = []model.QuotaWindow{{HasOfficialQuota: true, WindowID: "live", RemainingPercent: 60, AsOfMs: 300}}
	if _, err := k.accounts.RefreshQuota(t.Context(), rt.accID); err != nil {
		t.Fatal(err)
	}
	for id, s := range sessions {
		if s.AccountBlocked != (id == "auth") || s.Queue.Paused != (id != "system") || (s.Phase == model.SessionPhaseBlocked) != (id == "auth") {
			t.Fatal(id, s)
		}
		if id != "auth" && (s.AccountBlockReason != "" || s.AttentionFlags&model.AttentionQuota != 0) {
			t.Fatal(id)
		}
	}
}
