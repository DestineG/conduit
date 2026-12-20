package kernel

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestQuotaRecoveryAfterDismissalAndRestart(t *testing.T) {
	for _, mode := range []string{"refresh", "push", "restart", "login"} {
		t.Run(mode, func(t *testing.T) {
			k, rt, clk, st := newInvariantKernel(t, model.Capabilities{SendMessage: true})
			rec := model.SessionRecord{SessionID: "inv:q", AgentID: "inv", SourceID: rt.accID}
			a := k.hydrateSession(rec, nil)
			a.state.Queue.Items = []model.QueueItem{{ItemID: "q", Text: "keep", State: model.QueueItemStateQueued}}
			completeForeground(a.state, "turn", "quota_exhausted", "", "", nil, clk.NowMs(), &ReduceResult{})
			if _, err := k.AckNotification("", rec.SessionID, "phone", true); err != nil {
				t.Fatal(err)
			}
			if _, _, err := k.AckAttention(rec.SessionID, 0); err != nil {
				t.Fatal(err)
			}
			if !a.state.RuntimeBlocked || a.state.AttentionFlags&model.AttentionQuota != 0 {
				t.Fatal("dismissal altered block or left badge")
			}
			if mode == "restart" {
				a.state.Queue.PausedReason = "limit reached"
				if err := st.SaveQueueState(a.state.Queue); err != nil {
					t.Fatal(err)
				}
				a = k.hydrateSession(rec, nil)
				if !a.state.RuntimeBlocked || !a.state.QueuePausedBySystem {
					t.Fatal("quota pause lost on hydration")
				}
			}
			a.onSettle = nil
			rt.quota = []model.QuotaWindow{{Source: model.QuotaSourceOfficialQuota, HasOfficialQuota: true, RemainingPercent: 50, AsOfMs: time.Now().UnixMilli()}}
			if mode == "push" {

				k.IngestFact(model.FactQuotaUpdated{Windows: rt.quota, AsOfMs: time.Now().UnixMilli(), FactMeta: model.FactMeta{AgentID: "inv", SourceID: rt.accID}})
			} else if _, _, err := k.RefreshAgentQuota(t.Context(), "inv"); err != nil {
				t.Fatal(err)
			}
			if a.state.RuntimeBlocked || a.state.RuntimeBlockKind != "" || a.state.QueuePausedBySystem || !ShouldScheduleDequeue(a.state) {
				t.Fatal("queue still blocked", a.state.Queue, a.state.RuntimeBlockKind)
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
	go func() { _, _, err := k.RefreshAgentQuota(t.Context(), "inv"); done <- err }()
	<-entered
	push := func(ts int64) {
		k.IngestFact(model.FactQuotaUpdated{AsOfMs: ts, Windows: []model.QuotaWindow{{HasOfficialQuota: true, AsOfMs: ts, RemainingPercent: 50}}, FactMeta: model.FactMeta{AgentID: "inv", SourceID: rt.accID}})
	}
	push(300)
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	push(200)
	got, err := st.ListEligibleQuotaSamples("inv")
	if err != nil || len(got) != 1 || got[0].ObservedMs != 300 || got[0].Windows[0].AsOfMs != 300 {
		t.Fatal(got, err)
	}
}

func TestPullQueueDraftCAS(t *testing.T) {
	k, rt, _, _ := newInvariantKernel(t, model.Capabilities{})
	sid := "inv:draft"
	a := k.hydrateSession(model.SessionRecord{SessionID: sid, AgentID: "inv", SourceID: rt.accID}, nil)
	a.state.Draft = model.SessionDraft{SessionID: sid, Text: "peer", Rev: 3, UpdatedByDevice: "desktop"}
	a.state.Queue.Items = []model.QueueItem{{ItemID: "q", Text: "queued"}}
	_, _, _, err := k.PullQueueItemToDraft(sid, "q", "phone", 2)
	if e, ok := err.(*model.DomainError); !ok || e.Code != model.ErrorCodeConflict || len(a.state.Queue.Items) != 1 || a.state.Draft.Rev != 3 {
		t.Fatal(err, a.state.Queue)
	}
	_, d, _, err := k.PullQueueItemToDraft(sid, "q", "phone", 3)
	if err != nil || d.Rev != 4 || d.UpdatedByDevice != "" || d.Text != "peer\nqueued" {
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
	a := k.hydrateSession(model.SessionRecord{SessionID: sid, AgentID: "inv", SourceID: rt.accID}, nil)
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

func TestManualPauseSurvivesQuotaWording(t *testing.T) {
	k, rt, _, _ := newInvariantKernel(t, model.Capabilities{SendMessage: true})
	rec := model.SessionRecord{SessionID: "inv:manual", AgentID: "inv", SourceID: rt.accID}
	k.hydrateSession(rec, nil)
	if _, _, err := k.SetQueuePaused(rec.SessionID, true, "系统额度"); err != nil {
		t.Fatal(err)
	}
	s := k.hydrateSession(rec, nil).state
	if !s.Queue.Paused || s.QueuePausedBySystem || s.RuntimeBlocked {
		t.Fatal(s.Queue, s.RuntimeBlockKind)
	}
}

func TestStaleSubmitAfterAttachmentPull(t *testing.T) {
	k, rt, _, st := newInvariantKernel(t, model.Capabilities{SendMessage: true})
	rec := model.SessionRecord{SessionID: "inv:attachment", AgentID: "inv", SourceID: rt.accID}
	a := k.hydrateSession(rec, nil)
	a.state.Draft = model.SessionDraft{SessionID: rec.SessionID, Text: "hello", Rev: 3, UpdatedByDevice: "desktop"}
	a.state.Queue.Items = []model.QueueItem{{ItemID: "q", Attachments: []model.AttachmentRef{{BlobID: "image"}}}}
	_, d, _, err := k.PullQueueItemToDraft(rec.SessionID, "q", "phone", 3)
	if err != nil || d.UpdatedByDevice != "" {
		t.Fatal(d, err)
	}
	if _, ok := ClearDraftOnSubmit(d, true, 3, "desktop", "hello", 0); ok {
		t.Fatal("stale submit cleared shared draft")
	}
	d.UpdatedByDevice = "desktop"
	if _, ok := ClearDraftOnSubmit(d, true, 3, "desktop", "hello", 0); ok {
		t.Fatal("stale same-device submit cleared attachment")
	}
	if _, ok := ClearDraftOnSubmit(d, true, d.Rev, "desktop", "hello", 0); !ok {
		t.Fatal("exact revision rejected")
	}
	a = k.hydrateSession(rec, nil)
	a.onSettle = nil
	if a.state.Draft.LastPullRev != d.Rev || a.state.Draft.UpdatedByDevice != "" {
		t.Fatal(a.state.Draft)
	}
	_, err = k.SubmitInput(t.Context(), SubmitInputParams{SessionID: rec.SessionID, Text: "hello", DeviceID: "desktop", ClearDraft: true, BaseDraftRev: 3, Mode: model.SubmitInputModeEnqueue})
	if err != nil {
		t.Fatal(err)
	}
	got, err := st.GetDraft(rec.SessionID)
	if err != nil || got == nil || got.Rev != 4 || got.Text != "hello" || len(got.Attachments) != 1 || got.Attachments[0].BlobID != "image" {
		t.Fatal(got, err)
	}
}
