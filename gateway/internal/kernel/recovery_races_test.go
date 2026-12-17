package kernel

import (
	"sync/atomic"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestQuotaRecoveryAfterDismissalAndRestart(t *testing.T) {
	for _, mode := range []string{"refresh", "push", "restart"} {
		t.Run(mode, func(t *testing.T) {
			k, rt, clk, st := newInvariantKernel(t, model.Capabilities{SendMessage: true})
			rec := model.SessionRecord{SessionID: "inv:q", AgentID: "inv", AccountID: rt.accID}
			a := k.hydrateSession(rec, nil)
			a.state.Queue.Items = []model.QueueItem{{ItemID: "q", Text: "keep", State: model.QueueItemStateQueued}}
			completeForeground(a.state, "turn", "quota_exhausted", "", "", nil, clk.NowMs(), &ReduceResult{})
			if _, err := k.AckNotification("", rec.SessionID, "phone", true); err != nil {
				t.Fatal(err)
			}
			if _, _, err := k.AckAttention(rec.SessionID, 0); err != nil {
				t.Fatal(err)
			}
			if !a.state.AccountBlocked || a.state.AttentionFlags&model.AttentionQuota != 0 {
				t.Fatal("dismissal altered block or left badge")
			}
			if mode == "restart" {
				if err := st.SaveQueueState(a.state.Queue); err != nil {
					t.Fatal(err)
				}
				a = k.hydrateSession(rec, nil)
				if !a.state.AccountBlocked || !a.state.QueuePausedBySystem {
					t.Fatal("quota pause lost on hydration")
				}
			}
			a.onSettle = nil
			rt.quota = []model.QuotaWindow{{HasOfficialQuota: true, RemainingPercent: 50, AsOfMs: 200}}
			if mode == "push" {
				k.IngestFact(model.FactAccountStatusChanged{AccountID: rt.accID, AgentID: "inv", State: model.AccountStateQuotaExhausted})
				k.IngestFact(model.FactQuotaUpdated{AccountID: rt.accID, AgentID: "inv", Windows: rt.quota, AsOfMs: 200})
			} else if _, err := k.accounts.RefreshQuota(t.Context(), rt.accID); err != nil {
				t.Fatal(err)
			}
			if a.state.AccountBlocked || a.state.AccountBlockKind != "" || a.state.QueuePausedBySystem || !ShouldScheduleDequeue(a.state) {
				t.Fatal("queue still blocked", a.state.Queue, a.state.AccountBlockKind)
			}
		})
	}
}

func TestQuotaPushDuringRolloutRefresh(t *testing.T) {
	k, rt, _, st := newInvariantKernel(t, model.Capabilities{})
	entered, release := make(chan struct{}), make(chan struct{})
	rt.onQuota = func() { close(entered); <-release }
	rt.quota = []model.QuotaWindow{{HasOfficialQuota: true, Stale: true, AsOfMs: 100}}
	done := make(chan error, 1)
	go func() { _, err := k.accounts.RefreshQuota(t.Context(), rt.accID); done <- err }()
	<-entered
	push := func(ts int64) {
		k.IngestFact(model.FactQuotaUpdated{AccountID: rt.accID, AgentID: "inv", AsOfMs: ts, Windows: []model.QuotaWindow{{HasOfficialQuota: true, AsOfMs: ts, RemainingPercent: 50}}})
	}
	push(300)
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	push(200)
	got, err := st.GetAccount(rt.accID)
	if err != nil || got.AsOfMs != 300 || got.Stale || got.QuotaWindows[0].AsOfMs != 300 || got.QuotaWindows[0].Stale {
		t.Fatal(got, err)
	}
}

func TestPullQueueDraftCAS(t *testing.T) {
	k, rt, _, _ := newInvariantKernel(t, model.Capabilities{})
	sid := "inv:draft"
	a := k.hydrateSession(model.SessionRecord{SessionID: sid, AgentID: "inv", AccountID: rt.accID}, nil)
	a.state.Draft = model.SessionDraft{SessionID: sid, Text: "peer", Rev: 3, UpdatedByDevice: "desktop"}
	a.state.Queue.Items = []model.QueueItem{{ItemID: "q", Text: "queued"}}
	_, _, _, err := k.PullQueueItemToDraft(sid, "q", "phone", 2)
	if e, ok := err.(*model.DomainError); !ok || e.Code != model.ErrorCodeConflict || len(a.state.Queue.Items) != 1 || a.state.Draft.Rev != 3 {
		t.Fatal(err, a.state.Queue)
	}
	_, d, _, err := k.PullQueueItemToDraft(sid, "q", "phone", 3)
	if err != nil || d.Rev != 4 || d.UpdatedByDevice != "desktop" || d.Text != "peer\nqueued" {
		t.Fatal(d, err)
	}
	late, merged, err := k.PutDraft(sid, "desktop", "late", nil, 3)
	if err != nil || !merged || late.Text != "peer\nqueued\n---\nlate" {
		t.Fatal(late, err)
	}
}

func TestZeroRevisionConfigConcurrentSelection(t *testing.T) {
	k, rt, _, _ := newInvariantKernel(t, model.Capabilities{})
	sid := "inv:cfg"
	a := k.hydrateSession(model.SessionRecord{SessionID: sid, AgentID: "inv", AccountID: rt.accID}, nil)
	rt.catalog.Models = []model.ModelDescriptor{{ModelID: "slow"}, {ModelID: "fast"}}
	entered, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	rt.onCatalog = func() {
		if calls.Add(1) == 1 {
			close(entered)
			<-release
		}
	}
	set := func(id string) error {
		_, _, err := k.SetSessionConfig(t.Context(), sid, &model.ModelSelection{ModelID: id}, nil, 0)
		return err
	}
	done := make(chan error, 1)
	go func() { done <- set("slow") }()
	<-entered
	fastErr := set("fast")
	close(release)
	err := <-done
	if e, ok := err.(*model.DomainError); fastErr != nil || !ok || e.Code != model.ErrorCodeConflict || a.state.Record.ActiveConfig.Model.ModelID != "fast" {
		t.Fatal(fastErr, err, a.state.Record.ActiveConfig)
	}
}
