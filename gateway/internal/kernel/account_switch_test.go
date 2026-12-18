package kernel

import (
	"testing"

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
	caps := model.Capabilities{AccountSwitchMode: model.AccountSwitchModeRebind}
	k, rt, clk, st := newInvariantKernel(t, caps)
	k.IngestFact(model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: "inv:s1", TsMs: clk.NowMs()}, AgentID: "inv", AccountID: "inv/acc1", NativeID: "s1", Capabilities: &caps})
	a, err := st.GetAccount("inv/acc2")
	if err != nil {
		t.Fatal(err)
	}
	rt.onCreate = func(driver.CreateSessionReq) driver.CreateSessionResult {
		a.State = model.AccountStateDisabled
		if err := st.UpsertAccount(a); err != nil {
			t.Fatal(err)
		}
		return driver.CreateSessionResult{NativeID: "new"}
	}
	if _, err := k.SwitchSessionAccount(t.Context(), "inv:s1", a.AccountID, model.SwitchAccountModeAfterCurrent, false, false); err == nil || a.State != model.AccountStateDisabled {
		t.Fatal(err, a.State)
	}
	rec, err := st.GetSession("inv:s1")
	if err != nil || rec.AccountID != "inv/acc1" || rec.NativeID != "s1" {
		t.Fatal(rec, err)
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
