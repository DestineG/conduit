package account

import (
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver/antigravity"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestQuotaReportRootRollupTitleFallbackAndModelLabels(t *testing.T) {
	// #432 P1-5:
	// 1. Swarm worker usage rolls up to root session via session_lineage (handling bare UUID & agy: prefix).
	// 2. 4-level title fallback: Annotation.Title > Session.Title > "已清理对话 (<8>)".
	// 3. Empty ModelID displays "默认模型" (never blank); idempotent RecordUsage backfills missing model without double-counting.
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	now := time.Now().UnixMilli()
	rootID := "agy:f7c59567-7310-437a-82d7-c42df7297c8c"
	workerID := "agy:8742e10f-a70b-430b-8404-99380449ddab"
	orphanID := "agy:deadbeef-1111-2222-3333-444444444444"

	_ = st.UpsertSession(&model.SessionRecord{
		SessionID: rootID, AgentID: "antigravity", AccountID: "antigravity/default",
		NativeID: "f7c59567-7310-437a-82d7-c42df7297c8c", Title: "Conduit", CreatedAtMs: now, UpdatedAtMs: now,
	})
	_ = st.UpsertSessionLineage(&model.SessionLineage{
		SessionID:       workerID,
		ParentSessionID: "f7c59567-7310-437a-82d7-c42df7297c8c", // bare UUID parent!
		Kind:            model.SessionKindSubagent,
	})

	// Record root + worker usage (using old antigravity: prefix on worker to test normalization too)
	_ = st.RecordUsage(model.UsageLedgerEntry{
		ID: "u1", TsMs: now, AgentID: "antigravity", AccountID: "antigravity/default",
		SessionID: rootID, ModelID: "gemini-4-neon-medium", ModelLabel: "Gemini 4 Neon · Medium",
		ModelGroup: "gemini", InputTokens: 1000, OutputTokens: 200, Calls: 1,
	})
	_ = st.RecordUsage(model.UsageLedgerEntry{
		ID: "u2", TsMs: now, AgentID: "antigravity", AccountID: "antigravity/default",
		SessionID: "antigravity:8742e10f-a70b-430b-8404-99380449ddab",
		ModelID:   "gemini-4-neon-medium", ModelLabel: "Gemini 4 Neon · Medium",
		ModelGroup: "gemini", InputTokens: 3000, OutputTokens: 500, Calls: 2,
	})
	// Orphan session with empty model
	_ = st.RecordUsage(model.UsageLedgerEntry{
		ID: "u3", TsMs: now, AgentID: "codex", AccountID: "codex/default",
		SessionID: orphanID, ModelID: "", ModelLabel: "",
		ModelGroup: "codex", InputTokens: 500, OutputTokens: 100, Calls: 1,
	})
	// Idempotent backfill of u3 with real model name should NOT double-count tokens!
	_ = st.RecordUsage(model.UsageLedgerEntry{
		ID: "u3", TsMs: now, AgentID: "codex", AccountID: "codex/default",
		SessionID: orphanID, ModelID: "gpt-5.3-codex", ModelLabel: "gpt-5.3-codex",
		ModelGroup: "codex", InputTokens: 500, OutputTokens: 100, Calls: 1,
	})
	// #436 P1-GW-1: Existing historical worker row with no lineage in DB gets rolled up to rootID on idempotent backfill!
	_ = st.RecordUsage(model.UsageLedgerEntry{
		ID: "u4_hist", TsMs: now, AgentID: "antigravity", AccountID: "antigravity/default",
		SessionID: "agy:99999999-aaaa-bbbb-cccc-dddddddddddd", ModelID: "gemini-4-neon-medium", ModelLabel: "Gemini 4 Neon · Medium",
		ModelGroup: "gemini", InputTokens: 200, OutputTokens: 100, Calls: 1,
	})
	_ = st.RecordUsage(model.UsageLedgerEntry{
		ID: "u4_hist", TsMs: now, AgentID: "antigravity", AccountID: "antigravity/default",
		SessionID: rootID, ModelID: "gemini-4-neon-medium", ModelLabel: "Gemini 4 Neon · Medium",
		ModelGroup: "gemini", InputTokens: 200, OutputTokens: 100, Calls: 1,
	})

	ledger := NewQuotaLedger(st)
	ledger.pool = NewRuntimePool(1, time.Minute, nil)
	defer ledger.pool.Close()
	ledger.pool.RegisterDriver(antigravity.New(antigravity.Config{}))
	rep, err := ledger.BuildReport("7d", "", "")
	if err != nil {
		t.Fatalf("BuildReport: %v", err)
	}
	if len(rep.TopSessions) != 2 {
		t.Fatalf("expected 2 rolled-up sessions (root + orphan), got %d: %+v", len(rep.TopSessions), rep.TopSessions)
	}
	if rep.TopSessions[0].SessionID != rootID || rep.TopSessions[0].Title != "Conduit" || rep.TopSessions[0].TotalTokens != 5000 {
		t.Fatalf("expected Conduit rolled up to 5000 tokens, got %+v", rep.TopSessions[0])
	}
	if rep.TopSessions[1].Title != "已清理对话 (deadbeef)" {
		t.Fatalf("expected orphan fallback title '已清理对话 (deadbeef)', got %q", rep.TopSessions[1].Title)
	}
	for _, mb := range rep.ByModel {
		if strings.TrimSpace(mb.DisplayLabel) == "" {
			t.Fatalf("found blank model DisplayLabel: %+v", mb)
		}
	}
	if rep.TotalTokens != 5600 {
		t.Fatalf("expected total 5600 tokens (no double-count on idempotent model/session backfill), got %d", rep.TotalTokens)
	}
}

func TestCalendarReport(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	now := time.Date(2026, 1, 3, 9, 30, 0, 0, time.FixedZone("test", 8*3600))
	for _, id := range []string{"a", "b"} {
		if err := st.UpsertAccount(&model.Account{AgentID: "codex", AccountID: id, Label: "默认账号", IdentityHint: id}); err != nil {
			t.Fatal(err)
		}
	}
	for i, days := range []int{0, 0, 6, 7, 29, 30} {
		id := []string{"a", "b", "deleted", "a", "a", "b"}[i]
		if err := st.RecordUsage(model.UsageLedgerEntry{ID: string(rune('a' + i)), AgentID: "codex", AccountID: id, ModelID: "m", TsMs: midnight(now).AddDate(0, 0, -days).UnixMilli(), InputTokens: 10, Calls: 1}); err != nil {
			t.Fatal(err)
		}
	}
	q := NewQuotaLedger(st)
	for _, tc := range []struct {
		period, first, last string
		n                   int
		total               int64
	}{
		{"today", "00:00", "08:00", 5, 20}, {"7d", "12-28", "01-03", 7, 30}, {"30d", "12-05", "01-03", 30, 50}, {"all", "25-12-04", "26-01-03", 31, 60},
	} {
		r, err := q.buildReportAt(tc.period, "", "", now)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Buckets) != tc.n || r.Buckets[0].Label != tc.first || r.Buckets[tc.n-1].Label != tc.last || r.Buckets[2].TotalTokens != 0 {
			t.Fatalf("%s %+v", tc.period, r.Buckets)
		}
		var sum int64
		for _, b := range r.Buckets {
			sum += b.TotalTokens
		}
		if sum != tc.total || sum != r.TotalTokens || len(r.ByModel) != 1 || r.ByModel[0].AccountID != "" || r.ByModel[0].InputTokens != sum {
			t.Fatal(r)
		}
		for _, a := range r.AvailableAccounts {
			want := map[string]string{"a": "Codex · a", "b": "Codex · b", "deleted": "Codex · 历史配置"}[a.AccountID]
			if a.Label != want {
				t.Fatal(a)
			}
		}
	}
	r, err := q.buildReportAt("all", "", "a", now)
	if err != nil || len(r.ByModel) != 1 || r.ByModel[0].AccountID != "a" {
		t.Fatal(r, err)
	}
}

func TestUnknownModelRequiresAllGroups(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := NewService(st, nil, NewQuotaLedger(st), nil, t.TempDir())
	a := model.Account{AgentID: "antigravity", AccountID: "backup", State: model.AccountStateReady, QuotaWindows: []model.QuotaWindow{
		{GroupLabel: "Gemini", HasOfficialQuota: true, RemainingPercent: 80},
		{GroupLabel: "Claude", HasOfficialQuota: true},
	}}
	if err := st.UpsertAccount(&a); err != nil {
		t.Fatal(err)
	}
	if got := svc.FindFallbackAccountForModel(a.AgentID, "current", ""); got != nil {
		t.Fatal(got)
	}
	a.QuotaWindows[1].RemainingPercent = 10
	if rem, ok := quotaForModel(a.QuotaWindows, a.AgentID, ""); !ok || rem != 10 {
		t.Fatal(rem, ok)
	}
}

func TestSkippedMidnightAndSparseHistory(t *testing.T) {
	loc, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2025, 9, 9, 12, 0, 0, 0, loc)
	sunday := now.AddDate(0, 0, -2)
	b := usageBuckets("today", sunday, sunday, nil)["00:00"]
	if start := time.UnixMilli(b.BucketStartMs).In(loc); civil(start) != civil(sunday) || start.Hour() != 1 {
		t.Fatal(start)
	}
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	entries := []model.UsageLedgerEntry{{},
		{ID: "old", TsMs: now.AddDate(0, 0, -500).UnixMilli(), InputTokens: 1},
		{ID: "a", AccountID: "a", SessionID: "root", ModelID: "x", ModelLabel: "Heavy", TsMs: now.AddDate(0, 0, -1).UnixMilli(), InputTokens: 6},
		{ID: "b", AccountID: "b", SessionID: "root", ModelID: "x", ModelLabel: "Heavy", TsMs: now.Add(-time.Hour).UnixMilli(), InputTokens: 6},
		{ID: "c", AccountID: "b", SessionID: "root", ModelID: "y", ModelLabel: "Last", TsMs: now.UnixMilli(), InputTokens: 10}}
	// RecordUsage replaces zero timestamps, so exercise dirty anchors directly.
	if got := usageBuckets("all", now, now, entries[:2]); len(got) != 1 {
		t.Fatal(got)
	}
	for _, e := range entries[1:] {
		if err := st.RecordUsage(e); err != nil {
			t.Fatal(err)
		}
	}
	q := NewQuotaLedger(st)
	r, err := q.buildReportAt("7d", "", "", now)
	if err != nil || len(r.Buckets) != 7 || r.Buckets[5].Label != "09-08" || r.Buckets[5].TotalTokens != 6 {
		t.Fatal(r, err)
	}
	var sum int64
	for _, b := range r.Buckets {
		sum += b.TotalTokens
	}
	if sum != 22 || sum != r.TotalTokens || len(r.TopSessions) != 1 || r.TopSessions[0].AccountID != "" || r.TopSessions[0].ModelLabel != "Heavy" {
		t.Fatal(r)
	}
	r, err = q.buildReportAt("all", "", "", now)
	if err != nil || len(r.Buckets) != 3 || r.Buckets[0].TotalTokens != 1 || r.TotalTokens != 23 {
		t.Fatal(r, err)
	}
	if err := st.RecordUsage(model.UsageLedgerEntry{ID: "future", TsMs: now.Add(3 * time.Hour).UnixMilli(), InputTokens: 100}); err != nil {
		t.Fatal(err)
	}
	r, err = q.buildReportAt("today", "", "", now)
	if err != nil || len(r.Buckets) != 7 || r.Buckets[6].Label != "12:00" || r.TotalTokens != 16 {
		t.Fatal(r, err)
	}
}
