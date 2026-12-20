package kernel

import (
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R2BootstrapExpiresOrphanApproval(t *testing.T) {
	k, _, clk, st := newInvariantKernel(t, model.Capabilities{})
	ap := model.Approval{ApprovalID: "orphan", SessionID: "s", State: model.ApprovalStatePending, Version: 2, ExpiresAtMs: clk.NowMs() + 60000}
	if err := st.UpsertApproval(&ap); err != nil {
		t.Fatal(err)
	}
	if err := k.Bootstrap(t.Context()); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetApproval(ap.ApprovalID)
	if err != nil || got.State != model.ApprovalStateExpired || got.Version != 3 || got.ResolvedAtMs != clk.NowMs() {
		t.Fatal(err, got)
	}
}

func TestS4R2ReviewRestoresUnsentReservation(t *testing.T) {
	for _, mode := range []string{"dequeue", "flush"} {
		t.Run(mode, func(t *testing.T) {
			caps := model.Capabilities{SendMessage: true, TurnLifecycleEvents: true}
			k, rt, clk, st := newInvariantKernel(t, caps)
			d := &blockedOpenDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, make(chan struct{}), make(chan struct{})}
			k.agents.RegisterDriver(d)
			k.IngestFact(auditFact("s", rt.accID))
			a, _ := k.getActor("s")
			a.mu.Lock()
			a.state.Queue.Items = []model.QueueItem{{SessionID: "s", ItemID: "q", Text: "before", State: model.QueueItemStateQueued, FlushOnIdle: mode == "flush"}}
			a.mu.Unlock()
			if mode == "flush" {
				k.tryFlushPendingOnIdle(a)
			} else {
				k.tryDequeue("s")
			}
			select {
			case <-d.entered:
			case <-time.After(3 * time.Second):
				close(d.resume)
				t.Fatal("no reservation")
			}
			k.reviewDesktopQueues("inv", clk.NowMs())
			close(d.resume)
			a.mu.Lock()
			idle := SlotFree(a.state)
			a.mu.Unlock()
			if !idle {
				t.Fatal("reservation not released")
			}
			q, err := st.LoadQueueState("s")
			if err != nil || !q.NeedsReview || !q.Paused || len(q.Items) != 1 || rt.sendCalls.Load() != 0 {
				t.Fatal(err, q)
			}
			it := q.Items[0]
			if it.State != model.QueueItemStateQueued || it.TurnID != "" || it.ClientTurnToken != "" || it.FlushOnIdle {
				t.Fatal(it)
			}
			if _, _, err = k.SetQueuePaused("s", false, ""); err != nil {
				t.Fatal(err)
			}
			waitForSingleSend(t, rt)
		})
	}
}

func TestS4R2FailureCannotTransferReviewToAuto(t *testing.T) {
	caps := model.Capabilities{SendMessage: true, TurnLifecycleEvents: true}
	k, rt, clk, st := newInvariantKernel(t, caps)
	f := auditFact("s", rt.accID)
	k.IngestFact(f)
	k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "old"})
	if _, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeEnqueue, Text: "before"}); err != nil {
		t.Fatal(err)
	}
	k.reviewDesktopQueues("inv", clk.NowMs())
	k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "old", Outcome: "failed"})
	clk.Advance(10 * time.Second)
	if _, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeAuto, Text: "after"}); err != nil {
		t.Fatal(err)
	}
	k.tryDequeue("s")
	q, err := st.LoadQueueState("s")
	if err != nil || !q.NeedsReview || !q.Paused || q.PausedBySystem || len(q.Items) != 2 || q.Items[0].State != model.QueueItemStateQueued {
		t.Fatal(err, q)
	}
}

func TestS4R2UnknownQuotaSurvivesRestart(t *testing.T) {
	for _, mode := range []string{"manual resume", "desktop failure"} {
		t.Run(mode, func(t *testing.T) {
			path := t.TempDir() + "/queue.db"
			caps := model.Capabilities{SendMessage: true, TurnLifecycleEvents: true}
			k, rt, _, st := invariantKernelAt(t, caps, path)
			f := auditFact("s", rt.accID)
			k.IngestFact(f)
			turn := func(id, outcome string) {
				k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: id, NativeTurnID: id})
				k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: id, NativeTurnID: id, Outcome: outcome})
			}
			turn("first", "quota_exhausted")
			if _, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeEnqueue, Text: "later"}); err != nil {
				t.Fatal(err)
			}
			if mode == "manual resume" {
				if _, _, err := k.SetQueuePaused("s", false, ""); err != nil {
					t.Fatal(err)
				}
			} else {
				turn("retry", "failed")
			}
			k.Close()
			st.Close()
			k, rt, clk, st := invariantKernelAt(t, caps, path)
			if err := k.Bootstrap(t.Context()); err != nil {
				t.Fatal(err)
			}
			k.reapLeases(clk.NowMs())
			a, _ := k.getActor("s")
			a.mu.Lock()
			blocked := a.state.RuntimeBlocked && !ShouldScheduleDequeue(a.state)
			a.mu.Unlock()
			q, err := st.LoadQueueState("s")
			if err != nil || !blocked || !q.QuotaBlocked || q.PausedForQuota || q.BlockedModel != "" || rt.sendCalls.Load() != 0 {
				t.Fatal(err, q)
			}
		})
	}
}

func TestS4R2OnlyCurrentDesktopEvidenceCanRecover(t *testing.T) {
	k, rt, _, st := newInvariantKernel(t, model.Capabilities{})
	now := time.Now().UnixMilli()
	healthy := []model.QuotaWindow{{RemainingPercent: 80, Source: model.QuotaSourceOfficialQuota, HasOfficialQuota: true}}
	rt.quota = healthy
	k.quotas.Refresh(t.Context(), "inv", false)
	readRev := k.quotas.EvidenceReader("inv")
	first := readRev()
	if first == 0 {
		t.Fatal("missing refresh revision")
	}
	if err := st.SaveQueueState(model.QueueState{SessionID: "s", QuotaBlocked: true, Paused: true, PausedBySystem: true, PausedForQuota: true}); err != nil {
		t.Fatal(err)
	}
	a := k.hydrateSession(model.SessionRecord{SessionID: "s", AgentID: "inv", SourceID: rt.accID}, nil)
	// Hold recovery on the actor while a newer update is accepted.
	at := time.Now().UnixMilli()
	done := make(chan struct{})
	a.mu.Lock()
	go func() {
		k.quotas.Push("inv", []model.QuotaWindow{{Source: model.QuotaSourceOfficialQuota, HasOfficialQuota: true}}, at)
		close(done)
	}()
	deadline := time.Now().Add(2 * time.Second)
	for readRev() == first && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	a.mu.Unlock()
	<-done
	if readRev() <= first {
		t.Fatal("missing push revision")
	}
	k.recoverQuota("inv", &model.AgentQuota{SourceID: rt.accID, ObservedMs: now, Signal: model.QuotaSignalDesktopRPC, Windows: healthy, EvidenceRev: first})
	if !a.state.RuntimeBlocked || !a.state.Queue.Paused {
		t.Fatal("superseded observation released queue")
	}
	k.quotas.Push("inv", healthy, at)
	q, err := st.LoadQueueState("s")
	if err != nil || a.state.RuntimeBlocked || q.QuotaBlocked || q.Paused {
		t.Fatal(err, q)
	}
}
