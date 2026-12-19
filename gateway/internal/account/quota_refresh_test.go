package account

import (
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestQuotaAcrossYears(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	for _, year := range []int{2025, 2026} {
		if err := st.RecordUsage(model.UsageLedgerEntry{ID: time.Date(year, 12, 31, 0, 0, 0, 0, time.Local).String(), AgentID: "test", AccountID: "a", TsMs: time.Date(year, 12, 31, 12, 0, 0, 0, time.Local).UnixMilli(), InputTokens: 1, Calls: 1}); err != nil {
			t.Fatal(err)
		}
	}
	rep, err := NewQuotaLedger(st).BuildReport("all", "", "")
	if err != nil || len(rep.Buckets) != 366 || rep.Buckets[0].Label != "25-12-31" || rep.Buckets[365].Label != "26-12-31" || rep.Buckets[0].BucketStartMs >= rep.Buckets[1].BucketStartMs || rep.Buckets[0].TotalTokens != 1 {
		t.Fatal(rep, err)
	}
}

func TestQuotaStaleAndGroupAvailability(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	pool := NewRuntimePool(3, time.Minute, nil)
	defer pool.Close()
	ledger := NewQuotaLedger(st)
	svc := NewService(st, pool, ledger, nil, t.TempDir())
	win := func(group, id string, remaining float64, reset int64) model.QuotaWindow {
		return model.QuotaWindow{GroupLabel: group, WindowID: id, HasOfficialQuota: true, RemainingPercent: remaining, AsOfMs: 100, ResetAtMs: reset}
	}
	a := model.Account{AccountID: "a", AgentID: "missing", State: model.AccountStateReady, AsOfMs: 100, QuotaWindows: []model.QuotaWindow{
		win("Gemini", "gemini-5h", 93, 1), win("Gemini", "gemini-weekly", 99, 2), win("Claude & GPT", "3p-5h", 0, 3), win("Claude & GPT", "3p-weekly", 0, 4), win("old", "5h", 1, 5),
	}}
	a.QuotaWindows[2].Disabled = true
	a.QuotaWindows[4].Stale = true
	if rem, ok := availableQuota(a.QuotaWindows); !ok || rem != 93 {
		t.Fatal(rem, ok)
	}
	a.State = model.AccountStateQuotaExhausted
	if quotaState(a) != model.AccountStateReady {
		t.Fatal("one group still available")
	}
	a.State = model.AccountStateReady
	a.QuotaWindows[0].RemainingPercent = 0
	if quotaState(a) != model.AccountStateQuotaExhausted {
		t.Fatal("all groups spent")
	}
	a.QuotaWindows[0].RemainingPercent = 93
	b := ledger.BuildAccountBrief(a)
	if b.H5RemainingPercent != 93 || b.H5ResetAtMs != 1 || b.HasD7Official {
		t.Fatal(b)
	}
	if err := st.UpsertAccount(&a); err != nil {
		t.Fatal(err)
	}
	if svc.FindFallbackAccount("missing", "other") != nil {
		t.Fatal("unknown model may need the exhausted group")
	}
	if svc.FindFallbackAccountForModel("missing", "other", "gemini") == nil {
		t.Fatal("healthy group ignored")
	}
	got, err := svc.RefreshQuota(t.Context(), "a")
	if err != nil || !got.Stale || got.AsOfMs != 100 || len(got.QuotaWindows) != 5 {
		t.Fatal(got, err)
	}
	for _, w := range got.QuotaWindows {
		if !w.Stale || w.AsOfMs != 100 {
			t.Fatal(w)
		}
	}
	if svc.FindFallbackAccountForModel("missing", "other", "gemini") != nil || !ledger.BuildAccountBrief(*got).Stale || !ledger.BuildAccountBrief(*got).HasH5Official {
		t.Fatal("stale quota selected")
	}
}

type completedLogin struct{ driver.LoginSession }

func (completedLogin) Updates() <-chan model.AccountLoginChallenge {
	ch := make(chan model.AccountLoginChallenge, 1)
	ch <- model.AccountLoginChallenge{Status: model.AccountLoginStatusCompleted}
	close(ch)
	return ch
}

func TestLoginHealthPreservesInterveningQuotaPush(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	pool := NewRuntimePool(2, time.Minute, nil)
	defer pool.Close()
	pool.RegisterDriver(poolTestDriver{})
	svc := NewService(st, pool, NewQuotaLedger(st), nil, t.TempDir())
	if err := st.UpsertAccount(&model.Account{AccountID: "a", AgentID: "test", State: model.AccountStateLoggingIn, Stale: true, AsOfMs: 10}); err != nil {
		t.Fatal(err)
	}
	rt, err := svc.AcquireRuntime(t.Context(), "a")
	if err != nil {
		t.Fatal(err)
	}
	rt.(*poolTestRuntime).onHealth = func() {
		if err := svc.UpdateAccountQuota(model.FactQuotaUpdated{AccountID: "a", AgentID: "test", AsOfMs: 300, Windows: []model.QuotaWindow{{HasOfficialQuota: true, RemainingPercent: 42, AsOfMs: 300}}}); err != nil {
			t.Fatal(err)
		}
	}
	svc.watchLoginSession("a", "login", completedLogin{})
	got, err := st.GetAccount("a")
	if err != nil || got.State != model.AccountStateReady || got.Stale || got.AsOfMs != 300 || len(got.QuotaWindows) != 1 || got.QuotaWindows[0].AsOfMs != 300 || got.QuotaWindows[0].RemainingPercent != 42 || got.QuotaWindows[0].Stale {
		t.Fatal(got, err)
	}
}

func TestFallbackEligibility(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := NewService(st, nil, NewQuotaLedger(st), nil, t.TempDir())
	a := model.Account{AgentID: "codex", AccountID: "backup", Label: "默认账号", IdentityHint: "work", QuotaWindows: []model.QuotaWindow{{HasOfficialQuota: true, RemainingPercent: 42, GroupLabel: "Codex"}}}
	for _, state := range []model.AccountState{model.AccountStateDisabled, model.AccountStateLoggedOut, model.AccountStateExpired, model.AccountStateQuotaExhausted, model.AccountStateError, model.AccountStateLoggingIn, model.AccountStateReady} {
		a.State = state
		if err := st.UpsertAccount(&a); err != nil {
			t.Fatal(err)
		}
		got := svc.FindFallbackAccount("codex", "current")
		if state == model.AccountStateReady {
			if got == nil || got.TargetAccountLabel != "work" || got.Summary != "可一键切换至「work」继续（剩余 42%）" {
				t.Fatal(got)
			}
		} else if got != nil {
			t.Fatal(state, got)
		}
	}
	a.QuotaWindows = []model.QuotaWindow{{HasOfficialQuota: true}}
	if err := st.UpsertAccount(&a); err != nil {
		t.Fatal(err)
	}
	if got := svc.FindFallbackAccount("codex", "current"); got != nil {
		t.Fatal(got)
	}
}

func TestFallbackModelGroup(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := NewService(st, nil, NewQuotaLedger(st), nil, t.TempDir())
	a := model.Account{AgentID: "antigravity", AccountID: "backup", State: model.AccountStateReady}
	check := func(want float64) {
		t.Helper()
		if err := st.UpsertAccount(&a); err != nil {
			t.Fatal(err)
		}
		got := svc.FindFallbackAccountForModel(a.AgentID, "current", "claude-sonnet")
		if want == 0 && got != nil || want > 0 && (got == nil || got.RemainingPercent != want) {
			t.Fatalf("got %+v want %v", got, want)
		}
	}
	check(0)
	a.QuotaWindows = []model.QuotaWindow{{GroupLabel: "Gemini 模型", HasOfficialQuota: true, RemainingPercent: 95}}
	check(0)
	a.QuotaWindows = append(a.QuotaWindows, model.QuotaWindow{GroupLabel: "第三方模型（Claude）", HasOfficialQuota: true})
	check(0)
	a.QuotaWindows[1].RemainingPercent = 34
	check(34)
	a.QuotaWindows[1].Stale = true
	check(0)
}

func TestDisabledDuringQuotaRefresh(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	pool := NewRuntimePool(2, time.Minute, nil)
	defer pool.Close()
	pool.RegisterDriver(poolTestDriver{})
	svc := NewService(st, pool, NewQuotaLedger(st), nil, t.TempDir())
	a := model.Account{AccountID: "a", AgentID: "test", State: model.AccountStateReady}
	if err := st.UpsertAccount(&a); err != nil {
		t.Fatal(err)
	}
	rt, err := svc.AcquireRuntime(t.Context(), "a")
	if err != nil {
		t.Fatal(err)
	}
	rt.(*poolTestRuntime).onHealth = func() {
		a.Disabled = true
		a.State = model.AccountStateDisabled
		if err := st.UpsertAccount(&a); err != nil {
			t.Fatal(err)
		}
	}
	got, err := svc.RefreshQuota(t.Context(), "a")
	if err != nil || got.State != model.AccountStateDisabled {
		t.Fatal(got, err)
	}
	stamp := got.AsOfMs + 1
	if err := svc.UpdateAccountQuota(model.FactQuotaUpdated{AccountID: "a", AsOfMs: stamp, Windows: []model.QuotaWindow{{HasOfficialQuota: true, AsOfMs: stamp}}}); err != nil {
		t.Fatal(err)
	}
	got, err = st.GetAccount("a")
	if err != nil || got.State != model.AccountStateDisabled || got.AsOfMs != stamp {
		t.Fatal(got, err)
	}
}

func TestBriefOnlyExactDurations(t *testing.T) {
	a := model.Account{QuotaWindows: []model.QuotaWindow{}}
	for _, id := range []string{"45m", "15h", "1d", "17d", "primary", "secondary", "weekly"} {
		a.QuotaWindows = append(a.QuotaWindows, model.QuotaWindow{WindowID: id, HasOfficialQuota: true})
	}
	q := NewQuotaLedger(nil)
	if b := q.BuildAccountBrief(a); b.HasH5Official || b.HasD7Official {
		t.Fatal(b)
	}
	a.QuotaWindows = append(a.QuotaWindows, model.QuotaWindow{WindowID: "300m", HasOfficialQuota: true}, model.QuotaWindow{WindowID: "10080m", HasOfficialQuota: true})
	if b := q.BuildAccountBrief(a); !b.HasH5Official || !b.HasD7Official {
		t.Fatal(b)
	}
}
