package kernel

import (
	"context"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R3ReviewWithoutRestorableItem(t *testing.T) {
	path := t.TempDir() + "/queue.db"
	caps := model.Capabilities{SendMessage: true, TurnLifecycleEvents: true}
	k, rt, clk, st := invariantKernelAt(t, caps, path)
	k.IngestFact(auditFact("s", rt.accID))
	a, _ := k.getActor("s")
	a.mu.Lock()
	a.state.Queue.Items = []model.QueueItem{
		{SessionID: "s", ItemID: "first", State: model.QueueItemStateDispatching},
		{SessionID: "s", ItemID: "second", State: model.QueueItemStateQueued, Text: "next"},
	}
	a.state.Foreground = ForegroundSlot{Kind: FGDispatching, QueueItemID: "first"}
	a.mu.Unlock()
	for _, id := range []string{"first", "second"} {
		_, _, err := k.ResolveDispatchConfirmation("s", id, model.DispatchConfirmActionDiscard)
		if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeConflict {
			t.Fatal(id, err)
		}
	}
	// Independently reproduce a lost reservation even after discard is guarded.
	a.mu.Lock()
	removed := removeQueueItemByID(&a.state.Queue, "first")
	version := a.state.Queue.Version
	err := st.SaveQueueState(a.state.Queue)
	a.mu.Unlock()
	if !removed || err != nil {
		t.Fatal(removed, err)
	}
	sub := a.Subscribe("phone")
	k.reviewDesktopQueues("inv", clk.NowMs())
	ev := waitSignal(t, sub.Ch)
	if ev.DetailPatch == nil || ev.DetailPatch.Queue == nil {
		t.Fatal(ev)
	}
	q := ev.DetailPatch.Queue
	if !q.Paused || !q.NeedsReview || q.Version <= version || len(q.Items) != 1 {
		t.Fatal(q)
	}
	k.Close()
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	k, rt, clk, st = invariantKernelAt(t, caps, path)
	if err := k.Bootstrap(t.Context()); err != nil {
		t.Fatal(err)
	}
	clk.Advance(time.Minute)
	k.reapLeases(clk.NowMs())
	k.tryDequeue("s")
	saved, err := st.LoadQueueState("s")
	if err != nil || !saved.NeedsReview || !saved.Paused || saved.Version != q.Version || len(saved.Items) != 1 || saved.Items[0].State != model.QueueItemStateQueued || rt.sendCalls.Load() != 0 {
		t.Fatal(err, saved)
	}
}

func TestS4R3DispatchNowPreservesReviewedDraft(t *testing.T) {
	k, rt, clk, st := newInvariantKernel(t, model.Capabilities{SendMessage: true})
	k.IngestFact(auditFact("s", rt.accID))
	if _, _, err := k.SetQueuePaused("s", true, "manual"); err != nil {
		t.Fatal(err)
	}
	if _, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "prior", Mode: model.SubmitInputModeEnqueue}); err != nil {
		t.Fatal(err)
	}
	d, _, err := k.PutDraft("s", "phone", "now", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	k.reviewDesktopQueues("inv", clk.NowMs())
	a, _ := k.getActor("s")
	a.mu.Lock()
	mask := ComputeActionMask(a.state)
	a.mu.Unlock()
	if mask != uint32(model.ActionEnqueue) {
		t.Fatalf("unexpected actions %b", mask)
	}
	_, err = k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", DeviceID: "phone", Text: d.Text, BaseDraftRev: d.Rev, ClearDraft: true, Mode: model.SubmitInputModeDispatchNow})
	if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeConflict || !de.PreEffect {
		t.Fatal(err)
	}
	got, err := st.GetDraft("s")
	if err != nil || got == nil || got.Text != d.Text || got.Rev != d.Rev {
		t.Fatal(err, got)
	}
	q, err := st.LoadQueueState("s")
	if err != nil || len(q.Items) != 1 || q.Items[0].Text != "prior" || rt.sendCalls.Load() != 0 {
		t.Fatal(err, q)
	}
}

func TestS4R3QueuedSteerRevalidatesAfterOpen(t *testing.T) {
	for _, action := range []string{"resume", "pull", "delete", "edit", "edit back", "append"} {
		t.Run(action, func(t *testing.T) {
			caps := model.Capabilities{SendMessage: true, Steer: true, TurnLifecycleEvents: true}
			k, rt, clk, st := newInvariantKernel(t, caps)
			d := &blockedOpenDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, make(chan struct{}), make(chan struct{})}
			k.agents.RegisterDriver(d)
			f := auditFact("s", rt.accID)
			k.IngestFact(f)
			k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native"})
			params := SubmitInputParams{SessionID: "s", Text: "original", Mode: model.SubmitInputModeEnqueue}
			r, err := k.SubmitInput(t.Context(), params)
			if err != nil {
				t.Fatal(err)
			}
			mode := model.SubmitInputModeSteer
			if action == "edit" || action == "resume" {
				mode = model.SubmitInputModeAuto
			}
			done := make(chan error, 1)
			go func() {
				_, _, _, _, e := k.FlushQueueItem(t.Context(), "s", r.QueueItemID, mode)
				done <- e
			}()
			waitSignal(t, d.entered)
			want := "original"
			switch action {
			case "resume":
				k.reviewDesktopQueues("inv", clk.NowMs())
				_, _, err = k.SetQueuePaused("s", false, "")
			case "pull":
				_, _, _, err = k.PullQueueItemToDraft("s", r.QueueItemID, "phone", 0)
				want = ""
			case "delete":
				_, _, err = k.RemoveQueueItem("s", r.QueueItemID, r.Queue.Version)
				want = ""
			case "edit", "edit back":
				want = "edited"
				_, _, err = k.EditQueueItem("s", r.QueueItemID, r.Queue.Version, want, nil, model.QueueConfigModeInherit, nil)
				if err == nil && action == "edit back" {
					want = "original"
					_, _, err = k.EditQueueItem("s", r.QueueItemID, 0, want, nil, model.QueueConfigModeInherit, nil)
				}
			case "append":
				want = "another"
				params.Text = want
				_, err = k.SubmitInput(t.Context(), params)
			}
			close(d.resume)
			result := waitSignal(t, done)
			if err != nil {
				t.Fatal(err)
			}
			if action == "append" {
				if result != nil || rt.steerCalls.Load() != 1 {
					t.Fatal(result, rt.steerCalls.Load())
				}
			} else if result == nil || rt.steerCalls.Load() != 0 {
				t.Fatal(result, rt.steerCalls.Load())
			}
			q, err := st.LoadQueueState("s")
			if err != nil || want == "" && len(q.Items) != 0 || want != "" && (len(q.Items) != 1 || q.Items[0].Text != want) {
				t.Fatal(err, q)
			}
		})
	}
}

type editingDriver struct {
	*invFakeDriver
	edit func() error
}
type editingRuntime struct {
	*invFakeRuntime
	edit func() error
}

func (d *editingDriver) OpenRuntime(context.Context, driver.RuntimeEnv) (driver.Runtime, error) {
	return &editingRuntime{d.rt, d.edit}, nil
}
func (r *editingRuntime) SteerTurn(ctx context.Context, req driver.SteerTurnReq) error {
	if err := r.edit(); err != nil {
		return err
	}
	return r.invFakeRuntime.SteerTurn(ctx, req)
}

func TestS4R3SteerSuccessKeepsConcurrentEdit(t *testing.T) {
	caps := model.Capabilities{SendMessage: true, Steer: true, TurnLifecycleEvents: true}
	k, rt, _, st := newInvariantKernel(t, caps)
	f := auditFact("s", rt.accID)
	k.IngestFact(f)
	k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native"})
	r, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "before", Mode: model.SubmitInputModeEnqueue})
	if err != nil {
		t.Fatal(err)
	}
	k.agents.RegisterDriver(&editingDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, func() error {
		_, _, err := k.EditQueueItem("s", r.QueueItemID, r.Queue.Version, "after", nil, model.QueueConfigModeInherit, nil)
		return err
	}})
	_, disposition, _, _, err := k.FlushQueueItem(t.Context(), "s", r.QueueItemID, model.SubmitInputModeSteer)
	if err != nil || disposition != model.SubmitDispositionSteered {
		t.Fatal(err, disposition)
	}
	q, err := st.LoadQueueState("s")
	if err != nil || len(q.Items) != 1 || q.Items[0].Text != "after" {
		t.Fatal(err, q)
	}
}

func TestS4R3ExhaustionRequiresLaterEvidence(t *testing.T) {
	k, rt, _, st := newInvariantKernel(t, model.Capabilities{SendMessage: true, TurnLifecycleEvents: true})
	f := auditFact("s", rt.accID)
	k.IngestFact(f)
	rt.quota = []model.QuotaWindow{{RemainingPercent: 80, HasOfficialQuota: true, Source: model.QuotaSourceOfficialQuota}}
	k.quotas.Refresh(t.Context(), "inv", false)
	rev := k.quotas.EvidenceReader("inv")
	for _, id := range []string{"one", "two"} {
		now := time.Now().UnixMilli()
		old := &model.AgentQuota{SourceID: rt.accID, Signal: model.QuotaSignalDesktopRPC, ObservedMs: now, Windows: rt.quota, EvidenceRev: rev()}
		k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: id, NativeTurnID: id})
		k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: id, NativeTurnID: id, Outcome: "quota_exhausted"})
		// Replay a delayed publication of the still-current healthy observation.
		k.recoverQuota("inv", old)
		q, err := st.LoadQueueState("s")
		if err != nil || !q.QuotaBlocked || !q.PausedForQuota || !q.Paused || rev() != old.EvidenceRev {
			t.Fatal(err, q, rev())
		}
		k.quotas.Push("inv", rt.quota, now)
		q, err = st.LoadQueueState("s")
		if err != nil || q.QuotaBlocked || q.Paused {
			t.Fatal(err, q)
		}
	}
}
