package kernel

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R4QueuedSteerReservation(t *testing.T) {
	for _, outcome := range []string{"accepted", "timeout", "timeout after edit", "rejected"} {
		t.Run(outcome, func(t *testing.T) {
			caps := model.Capabilities{SendMessage: true, TurnLifecycleEvents: true, Steer: true}
			k, rt, clk, st := newInvariantKernel(t, caps)
			f := auditFact("s", rt.accID)
			k.IngestFact(f)
			k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native"})
			enqueue := func(text string) string {
				t.Helper()
				res, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeEnqueue, Text: text})
				if err != nil {
					t.Fatal(err)
				}
				return res.QueueItemID
			}
			id := enqueue("once")
			enqueue("next")
			entered, release := make(chan struct{}, 1), make(chan struct{})
			unblock := sync.OnceFunc(func() { close(release) })
			defer unblock()
			sent := make(chan string, 2)
			rt.onSend = func(req driver.SendTurnReq) { sent <- req.Text }
			rt.failSteerTimeout.Store(outcome == "timeout" || outcome == "timeout after edit")
			rt.failSteer.Store(outcome == "rejected")
			k.agents.RegisterDriver(&editingDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, func() error {
				entered <- struct{}{}
				<-release
				return nil
			}})
			flush := func(mode model.SubmitInputMode) error {
				_, _, _, _, err := k.FlushQueueItem(t.Context(), "s", id, mode)
				return err
			}
			done := make(chan error, 1)
			go func() { done <- flush(model.SubmitInputModeSteer) }()
			waitSignal(t, entered)
			checkConflict := func(mode model.SubmitInputMode) {
				t.Helper()
				second := make(chan error, 1)
				go func() { second <- flush(mode) }()
				err := waitSignal(t, second)
				if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeConflict {
					t.Fatal("duplicate flush", mode, err)
				}
			}
			checkConflict(model.SubmitInputModeSteer)
			k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native", Outcome: "completed"})
			clk.Advance(time.Second)
			checkConflict(model.SubmitInputModeDispatchNow)
			k.tryDequeue("s")
			q, err := st.LoadQueueState("s")
			if err != nil || len(q.Items) != 2 || q.Items[0].State != model.QueueItemStateQueued {
				t.Fatal(err, q)
			}
			if outcome == "timeout after edit" {
				if _, _, err := k.EditQueueItem("s", id, q.Version, "edited", nil, model.QueueConfigModeInherit, nil); err != nil {
					t.Fatal(err)
				}
			}
			unblock()
			if err := waitSignal(t, done); (err == nil) != (outcome == "accepted") || rt.steerCalls.Load() != 1 {
				t.Fatal(err, rt.steerCalls.Load())
			}
			if outcome == "timeout" {
				q, err = st.LoadQueueState("s")
				if err != nil || !q.Paused || len(q.Items) != 2 || q.Items[0].State != model.QueueItemStateNeedsConfirm || rt.sendCalls.Load() != 0 {
					t.Fatal(err, q)
				}
				return
			}
			want := map[string]string{"accepted": "next", "timeout after edit": "edited", "rejected": "once"}[outcome]
			if got := waitSignal(t, sent); got != want {
				t.Fatalf("sent %q, want %q", got, want)
			}
		})
	}
}

type sampledQuotaDriver struct {
	*invFakeDriver
	sample func()
}

type sampledQuotaRuntime struct {
	*invFakeRuntime
	sample func()
}

func (d *sampledQuotaDriver) OpenRuntime(context.Context, driver.RuntimeEnv) (driver.Runtime, error) {
	return &sampledQuotaRuntime{d.rt, d.sample}, nil
}

func (r *sampledQuotaRuntime) RefreshQuota(ctx context.Context) ([]model.QuotaWindow, error) {
	w, err := r.invFakeRuntime.RefreshQuota(ctx)
	r.sample()
	return w, err
}

func TestS4R4QuotaReadingMustFollowBlock(t *testing.T) {
	for _, via := range []string{"refresh", "push"} {
		t.Run(via, func(t *testing.T) {
			caps := model.Capabilities{SendMessage: true, TurnLifecycleEvents: true}
			k, rt, clk, st := newInvariantKernel(t, caps)
			f := auditFact("s", rt.accID)
			k.IngestFact(f)
			k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native"})
			healthy := []model.QuotaWindow{{RemainingPercent: 80, HasOfficialQuota: true, Source: model.QuotaSourceOfficialQuota}}
			block := func() {
				clk.Set(time.Now())
				k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native", Outcome: "quota_exhausted"})
			}
			if via == "refresh" {
				rt.quota = healthy
				k.agents.RegisterDriver(&sampledQuotaDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, func() {
					// Cross a millisecond boundary before the pending read returns.
					time.Sleep(2 * time.Millisecond)
					block()
				}})
				k.quotas.Refresh(t.Context(), "inv", false)
			} else {
				k.quotas.Refresh(t.Context(), "inv", false) // throttle the post-turn refresh
				at := time.Now().UnixMilli() - 1
				block()
				k.quotas.Push("inv", healthy, at)
			}
			q, err := st.LoadQueueState("s")
			if err != nil || !q.QuotaBlocked || !q.PausedForQuota || !q.Paused || q.BlockedAtMs != clk.NowMs() {
				t.Fatal(err, q)
			}
			k.quotas.Push("inv", healthy, max(time.Now().UnixMilli(), q.BlockedAtMs+1))
			q, err = st.LoadQueueState("s")
			if err != nil || q.QuotaBlocked || q.Paused || q.BlockedAtMs != 0 {
				t.Fatal(err, q)
			}
		})
	}
}
