package projection

import (
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/account"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestTightestOfficialQuotaSummary(t *testing.T) {
	b := model.AccountBrief{Label: "Codex", HasH5Official: true, H5RemainingPercent: 60, HasD7Official: true, D7RemainingPercent: 10}
	if got := quotaSummaryLine([]model.AccountBrief{b}); got != "Codex 7d 剩余 10%" {
		t.Fatal(got)
	}
}

func TestWorkspaceSortKeyRecencyAndActivityFirst(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()
	eng, err := NewEngine(st, 10*time.Millisecond, nil)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	defer eng.Close()

	eng.SetWorkspace(model.Workspace{WorkspaceID: "ws_aaa", DisplayName: "1-old-alpha"})
	eng.SetWorkspace(model.Workspace{WorkspaceID: "ws_zzz", DisplayName: "z-recent"})
	eng.SetWorkspace(model.Workspace{WorkspaceID: "ws_run", DisplayName: "m-running"})
	eng.SetWorkspace(model.Workspace{WorkspaceID: "ws_ghost", DisplayName: "ghost-empty"})

	eng.UpsertSessionRow(model.SessionRow{Kind: model.SessionKindUser, SessionID: "s1", WorkspaceID: "ws_aaa", Phase: model.SessionPhaseIdle, UpdatedAtMs: 1000}, true, true)
	eng.UpsertSessionRow(model.SessionRow{Kind: model.SessionKindUser, SessionID: "s2", WorkspaceID: "ws_zzz", Phase: model.SessionPhaseIdle, UpdatedAtMs: 9000}, true, true)
	eng.UpsertSessionRow(model.SessionRow{Kind: model.SessionKindUser, SessionID: "s3", WorkspaceID: "ws_run", Phase: model.SessionPhaseRunning, UpdatedAtMs: 5000}, true, true)

	ws := eng.ListWorkspaces(false)
	if len(ws) != 3 {
		t.Fatalf("expected 3 non-empty workspaces (ghost omitted), got %d: %+v", len(ws), ws)
	}
	if ws[0].WorkspaceID != "ws_run" || ws[1].WorkspaceID != "ws_zzz" || ws[2].WorkspaceID != "ws_aaa" {
		t.Fatalf("expected order [ws_run, ws_zzz, ws_aaa], got [%s, %s, %s]", ws[0].WorkspaceID, ws[1].WorkspaceID, ws[2].WorkspaceID)
	}
}

func TestComputeSectionRunningBackgroundAndSummaryTop5(t *testing.T) {
	// #432 P1-4:
	// 1. Top-level USER session with RUNNING_BACKGROUND -> DirectorySectionAttention + VisibleInMain=true.
	// 2. Subagent with RUNNING (no approval) -> DirectorySectionBackground + VisibleInMain=false.
	// 3. Subagent with PendingApprovalCount > 0 -> DirectorySectionAttention + VisibleInMain=true.
	rParentBG := model.SessionRow{SessionID: "agy:p1", Kind: model.SessionKindUser, Phase: model.SessionPhaseRunningBackground, UpdatedAtMs: 5000}
	ComputeSection(&rParentBG, true)
	if rParentBG.Section != model.DirectorySectionAttention || !rParentBG.VisibleInMain {
		t.Fatalf("expected parent RUNNING_BACKGROUND in Attention/VisibleInMain, got %+v", rParentBG)
	}

	rSubRun := model.SessionRow{SessionID: "agy:sub1", Kind: model.SessionKindSubagent, Phase: model.SessionPhaseRunning, UpdatedAtMs: 6000}
	ComputeSection(&rSubRun, true)
	if rSubRun.Section != model.DirectorySectionBackground || rSubRun.VisibleInMain {
		t.Fatalf("expected subagent RUNNING hidden in Background, got %+v", rSubRun)
	}

	rSubAppr := model.SessionRow{SessionID: "agy:sub2", Kind: model.SessionKindSubagent, Phase: model.SessionPhaseWaitingApproval, PendingApprovalCount: 1, UpdatedAtMs: 6000}
	ComputeSection(&rSubAppr, true)
	if rSubAppr.Section != model.DirectorySectionAttention || !rSubAppr.VisibleInMain {
		t.Fatalf("expected subagent with pending approval in Attention/VisibleInMain, got %+v", rSubAppr)
	}

	// 4. HostSummary TopRows 3-tier fill (Attention > Pinned > Recent) up to 5 + 5h local fallback QuotaSummaryLine.
	st, _ := store.Open(":memory:")
	defer st.Close()
	eng, _ := NewEngine(st, 10*time.Millisecond, func(accs []model.Account) []model.AccountBrief {
		return []model.AccountBrief{{AccountID: "antigravity/default", Label: "Antigravity", H5LocalTokens: 794_400_000}}
	})
	defer eng.Close()
	eng.SetAccounts([]model.Account{{AccountID: "antigravity/default", Label: "桌面端账号"}}, nil)

	eng.UpsertSessionRow(model.SessionRow{SessionID: "s_att", Kind: model.SessionKindUser, Phase: model.SessionPhaseRunningBackground, UpdatedAtMs: 1000}, true, true)
	eng.UpsertSessionRow(model.SessionRow{SessionID: "s_pin", Kind: model.SessionKindUser, Phase: model.SessionPhaseIdle, Pinned: true, UpdatedAtMs: 2000}, true, true)
	eng.UpsertSessionRow(model.SessionRow{SessionID: "s_rec1", Kind: model.SessionKindUser, Phase: model.SessionPhaseIdle, UpdatedAtMs: 9000}, true, true)
	eng.UpsertSessionRow(model.SessionRow{SessionID: "s_rec2", Kind: model.SessionKindUser, Phase: model.SessionPhaseIdle, UpdatedAtMs: 8000}, true, true)
	eng.UpsertSessionRow(model.SessionRow{SessionID: "s_rec3", Kind: model.SessionKindUser, Phase: model.SessionPhaseIdle, UpdatedAtMs: 7000}, true, true)
	eng.UpsertSessionRow(model.SessionRow{SessionID: "s_rec4", Kind: model.SessionKindUser, Phase: model.SessionPhaseIdle, UpdatedAtMs: 6000}, true, true)

	snap := eng.Snapshot(false)
	if len(snap.Summary.TopRows) != 5 {
		t.Fatalf("expected 5 TopRows, got %+v", snap.Summary)
	}
	wantOrder := []string{"s_att", "s_pin", "s_rec1", "s_rec2", "s_rec3"}
	for i, id := range wantOrder {
		if snap.Summary.TopRows[i].SessionID != id {
			t.Fatalf("TopRows[%d] = %s, want %s", i, snap.Summary.TopRows[i].SessionID, id)
		}
	}
	if snap.Summary.QuotaSummaryLine != "Antigravity 5h 本地消耗 794.4M" {
		t.Fatalf("unexpected QuotaSummaryLine: %q", snap.Summary.QuotaSummaryLine)
	}
}

func TestUpsertSessionRowIdempotentNoRevBump(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()
	eng, err := NewEngine(st, 10*time.Millisecond, nil)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	defer eng.Close()

	row := model.SessionRow{
		SessionID:   "agy:idem1",
		Kind:        model.SessionKindUser,
		Title:       "Same Row",
		Phase:       model.SessionPhaseIdle,
		UpdatedAtMs: 5000,
	}
	rev1 := eng.UpsertSessionRow(row, true, true)
	if rev1 == 0 {
		t.Fatalf("expected non-zero rev after first upsert")
	}

	// Repeating identical upsert (immediate=true and immediate=false) MUST NOT bump rev!
	rev2 := eng.UpsertSessionRow(row, true, true)
	if rev2 != rev1 {
		t.Fatalf("identical immediate upsert bumped rev from %d to %d", rev1, rev2)
	}
	rev3 := eng.UpsertSessionRow(row, true, false)
	time.Sleep(30 * time.Millisecond)
	if cur := eng.CurrentRev(); cur != rev1 || rev3 != rev1 {
		t.Fatalf("identical coalesced upsert bumped rev from %d to %d (ret=%d)", rev1, cur, rev3)
	}

	// Real change MUST bump rev
	row.Title = "Changed Row"
	rev4 := eng.UpsertSessionRow(row, true, true)
	if rev4 <= rev1 {
		t.Fatalf("expected rev bump on real row change, got %d <= %d", rev4, rev1)
	}
}

func TestQuotaSummaryPriority(t *testing.T) {
	if got := quotaSummaryLine([]model.AccountBrief{{Label: "Codex", D7LocalTokens: 12300000, Stale: true, AsOfMs: 123}}); got != "Codex 7d 本地消耗 12.3M (已过期)" {
		t.Fatal(got)
	}
	q := account.NewQuotaLedger(nil)
	local := model.Account{AgentID: "antigravity", Label: "桌面端账号", QuotaWindows: []model.QuotaWindow{{WindowID: "5h", InputTokens: 12300000}}}
	a := model.Account{AgentID: "codex", Label: "默认账号", IdentityHint: "work", QuotaWindows: []model.QuotaWindow{{WindowID: "5h", HasOfficialQuota: true, RemainingPercent: 95}}}
	check := func(want string, as ...model.Account) {
		t.Helper()
		if got := quotaSummaryLine(q.BuildAccountBriefs(as)); got != want {
			t.Fatalf("%q want %q", got, want)
		}
	}
	check("Antigravity 5h 本地消耗 12.3M", local)
	check("Codex 5h 剩余 95%", local, a)
	b := a
	b.IsDefault = true
	b.IdentityHint = "other"
	b.Stale = true
	check("Codex · other 5h 剩余 95% (已过期)", local, a, b)
	a.QuotaWindows = []model.QuotaWindow{{WindowID: "5h", HasOfficialQuota: true}}
	check("Codex · work 5h 额度已用尽", local, b, a)
	local.QuotaWindows = []model.QuotaWindow{{WindowID: "5h", GroupLabel: "A", HasOfficialQuota: true, Blocked: true, RemainingPercent: 40}, {WindowID: "5h", GroupLabel: "B", HasOfficialQuota: true, RemainingPercent: 90}}
	check("Antigravity · 1 组受限", b, local)
}
