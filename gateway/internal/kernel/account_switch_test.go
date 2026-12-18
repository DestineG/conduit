package kernel

import (
	"errors"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestSwitchPauseAndEligibility(t *testing.T) {
	if validateSwitchTarget(&model.Account{Kind: model.AccountKindHostManaged, State: model.AccountStateReady}) == nil {
		t.Fatal("host-managed target accepted")
	}
	for _, system := range []bool{false, true} {
		caps := model.Capabilities{AccountSwitchMode: model.AccountSwitchModeRebind}
		k, _, clk, st := newInvariantKernel(t, caps)
		k.IngestFact(model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: "inv:s1", TsMs: clk.NowMs()}, AgentID: "inv", AccountID: "inv/acc1", NativeID: "s1", Capabilities: &caps})
		actor, _ := k.getActor("inv:s1")
		actor.mu.Lock()
		actor.state.Queue.Paused = true
		actor.state.setQueuePauseSource(system, system)
		actor.mu.Unlock()
		a, err := st.GetAccount("inv/acc2")
		if err != nil {
			t.Fatal(err)
		}
		a.Label = "默认账号"
		a.IdentityHint = "work"
		a.SwitchMode = model.AccountSwitchModeRebind
		for _, state := range []model.AccountState{model.AccountStateDisabled, model.AccountStateLoggedOut, model.AccountStateExpired, model.AccountStateError, model.AccountStateLoggingIn, model.AccountStateQuotaExhausted, model.AccountStateReady} {
			a.State = state
			if err := st.UpsertAccount(a); err != nil {
				t.Fatal(err)
			}
			_, err := k.SwitchSessionAccount(t.Context(), "inv:s1", a.AccountID, model.SwitchAccountModeAfterCurrent, true, false)
			if (err == nil) != (state == model.AccountStateReady) {
				t.Fatal(state, err)
			}
		}
		actor.mu.Lock()
		s := actor.state
		if s.Queue.Paused == system || s.AccountLabel != "work" || s.Items[len(s.Items)-1].Text != "已切换至 work（已在新线程继续，可能需要补充背景）" {
			t.Error(s.Queue, s.AccountLabel, s.Items)
		}
		actor.mu.Unlock()
	}
	if switchNotice(model.AccountSwitchModePort, "work") != "已切换至 work（已迁移记录，下一轮验证）" || switchNotice(model.AccountSwitchModeHot, "work") != "已切换至 work" {
		t.Fatal("incorrect switch notice")
	}
}

func TestPrivateAccountNotifications(t *testing.T) {
	for _, tc := range []struct {
		outcome, want string
		queued        bool
	}{
		{"quota_exhausted", "额度已用尽，队列已暂停", true},
		{"failed", "回复失败，队列已暂停", true},
		{"auth_required", "账号需要重新登录，队列为空", false},
	} {
		s := &SessionState{Record: model.SessionRecord{AgentID: "codex", Title: "private@example.org"}, AccountLabel: "默认账号"}
		if tc.queued {
			s.Queue.Items = []model.QueueItem{{}}
		}
		var res ReduceResult
		completeForeground(s, "turn", tc.outcome, "", "raw exception /sensitive private@example.org", nil, 123, &res)
		if n := res.Notification; n == nil || n.Title != "Codex" || n.Body != tc.want {
			t.Fatal(n)
		}
	}
}

func TestSwitchTargetDisabledDuringCreate(t *testing.T) {
	caps := model.Capabilities{AccountSwitchMode: model.AccountSwitchModeRebind, SendMessage: true}
	k, rt, clk, st := newInvariantKernel(t, caps)
	k.IngestFact(model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: "inv:s1", TsMs: clk.NowMs()}, AgentID: "inv", AccountID: "inv/acc1", NativeID: "s1", Capabilities: &caps})
	a, err := st.GetAccount("inv/acc2")
	if err != nil {
		t.Fatal(err)
	}
	actor, _ := k.getActor("inv:s1")
	rt.onCreate = func(driver.CreateSessionReq) driver.CreateSessionResult {
		// A second switch must be rejected before target lookup during the RPC.
		second := make(chan error, 1)
		go func() {
			_, err := k.SwitchSessionAccount(t.Context(), "inv:s1", "missing", model.SwitchAccountModeAfterCurrent, false, false)
			second <- err
		}()
		err := <-second
		if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeConflict {
			t.Errorf("second switch: %v", err)
		}
		actor.mu.Lock()
		actor.state.Queue.Items = []model.QueueItem{{State: model.QueueItemStateQueued}}
		actor.state.SettleUntilMs = clk.NowMs() + 60000
		actor.mu.Unlock()
		a.Disabled = true
		a.State = model.AccountStateReady
		if err := st.UpsertAccount(a); err != nil {
			t.Fatal(err)
		}
		return driver.CreateSessionResult{NativeID: "new"}
	}
	_, err = k.SwitchSessionAccount(t.Context(), "inv:s1", a.AccountID, model.SwitchAccountModeAfterCurrent, false, false)
	var de *model.DomainError
	if !errors.As(err, &de) || de.Code != model.ErrorCodeAccountAuthRequired || !a.Disabled {
		t.Fatal(err, a)
	}
	actor.mu.Lock()
	if actor.state.SwitchInFlight || actor.settleTimer == nil {
		t.Error("failed switch did not release and reschedule queue")
	} else {
		actor.settleTimer.Stop()
	}
	actor.mu.Unlock()
	updated, err := k.accounts.UpdateHealth(model.FactAccountStatusChanged{AccountID: a.AccountID, State: model.AccountStateReady}, clk.NowMs())
	if err != nil || !updated.Disabled || updated.State != model.AccountStateDisabled {
		t.Fatal(updated, err)
	}
	rec, err := st.GetSession("inv:s1")
	if err != nil || rec.AccountID != "inv/acc1" || rec.NativeID != "s1" {
		t.Fatal(rec, err)
	}
}

func TestQuotaFallbackUsesPinnedDispatchModel(t *testing.T) {
	t.Run("specific", func(t *testing.T) { checkPinnedFallback(t, "gemini", "claude") })
	t.Run("empty", func(t *testing.T) { checkPinnedFallback(t, "claude", "") })
}
func checkPinnedFallback(t *testing.T, active, modelID string) {
	caps := model.Capabilities{SendMessage: true}
	k, _, clk, st := newInvariantKernel(t, caps)
	meta := model.FactMeta{SID: "inv:s1", TsMs: clk.NowMs()}
	k.IngestFact(model.FactSessionDiscovered{FactMeta: meta, AgentID: "inv", AccountID: "inv/acc1", NativeID: "s1", Capabilities: &caps})
	a, err := st.GetAccount("inv/acc2")
	if err != nil {
		t.Fatal(err)
	}
	a.QuotaWindows = []model.QuotaWindow{{GroupLabel: "Gemini", HasOfficialQuota: true}, {GroupLabel: "Claude", HasOfficialQuota: true, RemainingPercent: 42}}
	if err := st.UpsertAccount(a); err != nil {
		t.Fatal(err)
	}
	actor, _ := k.getActor("inv:s1")
	actor.mu.Lock()
	actor.state.Record.ActiveConfig.Model = &model.ModelSelection{ModelID: active}
	pinned := &model.SessionConfig{Model: &model.ModelSelection{ModelID: modelID}}
	actor.state.Queue.Items = []model.QueueItem{{ItemID: "q", State: model.QueueItemStateQueued, ConfigMode: model.QueueConfigModePinned, ConfigSnapshot: pinned}}
	d, err := k.beginDispatchLocked(actor, dispatchSpec{QueueItemID: "q"}, clk.NowMs())
	actor.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	k.IngestFact(model.FactTurnCompleted{FactMeta: meta, TurnID: d.TurnID, Outcome: "quota_exhausted"})
	actor.mu.Lock()
	defer actor.mu.Unlock()
	if modelID == "" {
		if actor.state.AccountSwitchSugg != nil {
			t.Fatal("recommended partially exhausted account")
		}
		return
	}
	if got := actor.state.AccountSwitchSugg; got == nil || got.RemainingPercent != 42 {
		t.Fatal(got)
	}
}

func TestSwitchBlocksIdleFlush(t *testing.T) {
	caps := model.Capabilities{SendMessage: true}
	k, _, clk, _ := newInvariantKernel(t, caps)
	k.IngestFact(model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: "inv:s1", TsMs: clk.NowMs()}, AgentID: "inv", AccountID: "inv/acc1", NativeID: "s1", Capabilities: &caps})
	actor, _ := k.getActor("inv:s1")
	actor.mu.Lock()
	defer actor.mu.Unlock()
	s := actor.state
	s.Queue.Items = []model.QueueItem{{ItemID: "q", State: model.QueueItemStateQueued, FlushOnIdle: true, Text: "queued"}}
	for _, pending := range []bool{true, false} {
		s.PendingAccountSwitch = nil
		if pending {
			s.PendingAccountSwitch = &model.PendingAccountSwitch{TargetAccountID: "inv/acc2"}
		}
		s.SwitchInFlight = !pending
		actor.mu.Unlock()
		k.tryFlushPendingOnIdle(actor)
		actor.mu.Lock()
		if s.Foreground.Kind != FGNone || len(s.Queue.Items) != 1 || !s.Queue.Items[0].FlushOnIdle || s.Queue.Items[0].State != model.QueueItemStateQueued {
			t.Fatalf("flush during switch pending=%v", pending)
		}
	}
}

func TestPendingSwitchFailureAndIdentity(t *testing.T) {
	caps := model.Capabilities{AccountSwitchMode: model.AccountSwitchModeRebind, SendMessage: true}
	k, _, clk, st := newInvariantKernel(t, caps)
	acc, err := st.GetAccount("inv/acc1")
	if err != nil {
		t.Fatal(err)
	}
	acc.Label = ""
	acc.Kind = model.AccountKindOAuthHome
	if err := st.UpsertAccount(acc); err != nil {
		t.Fatal(err)
	}
	k.IngestFact(model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: "inv:s1", TsMs: clk.NowMs()}, AgentID: "inv", AccountID: acc.AccountID, NativeID: "s1", Capabilities: &caps})
	actor, _ := k.getActor("inv:s1")
	k.IngestFact(model.FactAccountStatusChanged{AccountID: acc.AccountID, State: model.AccountStateReady, IdentityHint: "work@example.org"})
	actor.mu.Lock()
	s := actor.state
	if s.AccountLabel != "work@example.org" {
		t.Error(s.AccountLabel)
	}
	s.Queue.Items = []model.QueueItem{{State: model.QueueItemStateQueued}}
	if !ShouldScheduleDequeue(s) {
		t.Error("expected dispatchable queue")
	}
	s.SwitchInFlight = true
	if ShouldScheduleDequeue(s) {
		t.Error("in-flight dispatch")
	}
	s.SwitchInFlight = false
	s.PendingAccountSwitch = &model.PendingAccountSwitch{TargetAccountID: "inv/acc2"}
	if ShouldScheduleDequeue(s) {
		t.Error("pending dispatch")
	}
	actor.mu.Unlock()
	k.IngestFact(model.FactAccountStatusChanged{AccountID: "inv/acc2", State: model.AccountStateExpired})
	sub := actor.Subscribe("test")
	k.executePendingAccountSwitch(actor)
	actor.mu.Lock()
	defer actor.mu.Unlock()
	if s.SwitchInFlight || s.PendingAccountSwitch != nil || s.Record.AccountID != acc.AccountID || len(s.Items) == 0 || s.Items[len(s.Items)-1].Status != model.ItemStatusFailed {
		t.Fatal("switch failure unresolved")
	}
	select {
	case ev := <-sub.Ch:
		if ev.Kind != model.EventDetailPatch || !ev.DetailPatch.PendingAccountSwitchCleared {
			t.Fatal(ev)
		}
	default:
		t.Fatal("missing clearing patch")
	}
}

func TestSwitchBlocksSubmitAndFlush(t *testing.T) {
	for _, pending := range []bool{false, true} {
		caps := model.Capabilities{SendMessage: true}
		k, _, clk, _ := newInvariantKernel(t, caps)
		meta := model.FactMeta{SID: "inv:s1", TsMs: clk.NowMs()}
		k.IngestFact(model.FactSessionDiscovered{FactMeta: meta, AgentID: "inv", AccountID: "inv/acc1", NativeID: "s1", Capabilities: &caps})
		a, _ := k.getActor(meta.SID)
		a.mu.Lock()
		a.state.SwitchInFlight = !pending
		if pending {
			a.state.PendingAccountSwitch = &model.PendingAccountSwitch{TargetAccountID: "inv/acc2"}
		}
		a.state.Draft.Text = "keep"
		a.mu.Unlock()
		var de *model.DomainError
		_, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: meta.SID, Mode: model.SubmitInputModeDispatchNow, Text: "keep", ClearDraft: true})
		if !errors.As(err, &de) || de.Code != model.ErrorCodeConflict {
			t.Fatal(err)
		}
		res, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: meta.SID, Mode: model.SubmitInputModeAuto, Text: "queued"})
		if err != nil || res.Disposition != model.SubmitDispositionQueued || res.Draft.Text != "keep" {
			t.Fatal(res, err)
		}
		_, _, _, _, err = k.FlushQueueItem(t.Context(), meta.SID, res.QueueItemID, model.SubmitInputModeAuto)
		if !errors.As(err, &de) || de.Code != model.ErrorCodeConflict {
			t.Fatal(err)
		}
		a.mu.Lock()
		if a.state.Foreground.Kind != FGNone || len(a.state.Queue.Items) != 1 || a.state.Queue.Items[0].State != model.QueueItemStateNeedsConfirm {
			t.Error("deferred input must require confirmation until switch commit")
		}
		a.mu.Unlock()
	}
}

func TestPendingSwitchWinsScopeFailure(t *testing.T) {
	caps := model.Capabilities{SendMessage: true, AccountSwitchMode: model.AccountSwitchModeRebind}
	k, _, clk, _ := newInvariantKernel(t, caps)
	meta := model.FactMeta{SID: "inv:s1", TsMs: clk.NowMs()}
	k.IngestFact(model.FactSessionDiscovered{FactMeta: meta, AgentID: "inv", AccountID: "inv/acc1", NativeID: "s1", Capabilities: &caps})
	a, _ := k.getActor(meta.SID)
	a.mu.Lock()
	a.state.PendingAccountSwitch = &model.PendingAccountSwitch{TargetAccountID: "inv/acc2"}
	a.mu.Unlock()
	k.downgradePortToRebind(a, &portReservation{"inv/acc1", "s1"})
	a.mu.Lock()
	if a.state.PendingAccountSwitch == nil {
		a.mu.Unlock()
		t.Fatal("downgrade erased pending switch")
	}
	a.state.Foreground = ForegroundSlot{Kind: FGActive, TurnID: "turn"}
	a.state.PortPendingCheck = true
	a.mu.Unlock()
	k.IngestFact(model.FactTurnCompleted{FactMeta: meta, TurnID: "turn", Outcome: "failed", ErrorClass: "scope"})
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
		a.mu.Lock()
		done := a.state.Record.AccountID == "inv/acc2" && a.state.PendingAccountSwitch == nil && !a.state.SwitchInFlight && !a.state.PortPendingCheck
		a.mu.Unlock()
		if done {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("pending switch did not complete")
}
