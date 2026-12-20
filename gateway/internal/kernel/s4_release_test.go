package kernel

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
)

func TestS4EnqueueAfterQuota(t *testing.T) {
	path := t.TempDir() + "/disk.sqlite"
	caps := model.Capabilities{SendMessage: true, TurnLifecycleEvents: true}
	k, rt, clk, st := invariantKernelAt(t, caps, path)
	rec := model.SessionRecord{SessionID: "inv:q", AgentID: "inv", NativeID: "q", SourceID: rt.accID, Kind: model.SessionKindUser}
	if err := st.UpsertSession(&rec); err != nil {
		t.Fatal(err)
	}
	a := k.hydrateSession(rec, nil)
	a.state.Foreground = ForegroundSlot{Kind: FGActive, TurnID: "turn", ModelID: "gemini-pro", Dispatched: true}
	completeForeground(a.state, "turn", "quota_exhausted", "", "", nil, clk.NowMs(), &ReduceResult{})
	if !a.state.RuntimeBlocked || len(a.state.Queue.Items) > 0 {
		t.Fatal("setup")
	}
	r, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: rec.SessionID, Mode: model.SubmitInputModeEnqueue, Text: "later", DeviceID: "phone"})
	if err != nil {
		t.Fatal(err)
	}
	before := ShouldScheduleDequeue(a.state)
	k.Close()
	st.Close()
	k, rt, clk, st = invariantKernelAt(t, caps, path)
	if e := k.Bootstrap(t.Context()); e != nil {
		t.Fatal(e)
	}
	a, _ = k.getActor(rec.SessionID)
	if a == nil {
		t.Fatal("no actor")
	}
	a.mu.Lock()
	t.Logf("saved pause/system/quota %t/%t/%t, before %t, restored blocked=%t schedulable=%t", r.Queue.Paused, r.Queue.PausedBySystem, r.Queue.PausedForQuota, before, a.state.RuntimeBlocked, ShouldScheduleDequeue(a.state))
	sched := ShouldScheduleDequeue(a.state)
	a.mu.Unlock()
	if sched || before || !r.Queue.Paused || !r.Queue.PausedBySystem || !r.Queue.PausedForQuota {
		t.Fatalf("lost quota pause: %+v", r.Queue)
	}
	time.Sleep(2200 * time.Millisecond) // Cross a real lease reaper tick.
	if rt.sendCalls.Load() != 0 {
		t.Fatal("dispatch without recovery")
	}
	now := time.Now().UnixMilli()
	k.quotas.Push("inv", []model.QuotaWindow{{GroupLabel: "Gemini Models", RemainingPercent: 50, HasOfficialQuota: true, Source: model.QuotaSourceOfficialQuota, AsOfMs: now}}, now)
	waitForSingleSend(t, rt)
}

func waitForSingleSend(t *testing.T, rt *invFakeRuntime) {
	t.Helper()
	for i := 0; i < 200 && rt.sendCalls.Load() == 0; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	if n := rt.sendCalls.Load(); n != 1 {
		t.Fatalf("expected exactly one send, got %d", n)
	}
}

func TestS4BlockedModelAfterRestart(t *testing.T) {
	path := t.TempDir() + "/disk.sqlite"
	caps := model.Capabilities{SendMessage: true, TurnLifecycleEvents: true}
	k, rt, clk, st := invariantKernelAt(t, caps, path)
	rec := model.SessionRecord{SessionID: "inv:q", AgentID: "inv", NativeID: "q", SourceID: rt.accID, Kind: model.SessionKindUser, ActiveConfig: model.SessionConfig{Model: &model.ModelSelection{ModelID: "gemini-pro"}}}
	if err := st.UpsertSession(&rec); err != nil {
		t.Fatal(err)
	}
	a := k.hydrateSession(rec, nil)
	a.state.Foreground = ForegroundSlot{Kind: FGActive, TurnID: "turn", ModelID: "gemini-pro", Dispatched: true}
	a.state.Queue.Items = []model.QueueItem{{ItemID: "q", State: model.QueueItemStateQueued, Text: "keep", SessionID: rec.SessionID}}
	completeForeground(a.state, "turn", "quota_exhausted", "", "", nil, clk.NowMs(), &ReduceResult{})
	if err := st.SaveQueueState(a.state.Queue); err != nil {
		t.Fatal(err)
	}
	rt.catalog.Models = []model.ModelDescriptor{{ModelID: "claude-opus"}}
	if _, _, err := k.SetSessionConfig(t.Context(), rec.SessionID, &model.ModelSelection{ModelID: "claude-opus"}, nil, 0); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UnixMilli()
	q := &model.AgentQuota{SourceID: rt.accID, Signal: model.QuotaSignalDesktopRPC, ObservedMs: now, Windows: []model.QuotaWindow{{GroupLabel: "Gemini Models", RemainingPercent: 0, AsOfMs: now, HasOfficialQuota: true, Source: model.QuotaSourceOfficialQuota}, {GroupLabel: "Claude and GPT models", RemainingPercent: 80, AsOfMs: now, HasOfficialQuota: true, Source: model.QuotaSourceOfficialQuota}}}
	k.recoverQuota("inv", q)
	if !a.state.Queue.Paused {
		t.Fatal("not paused before restart")
	}
	k.Close()
	st.Close()
	k, rt, clk, st = invariantKernelAt(t, caps, path)
	rt.quota = q.Windows
	if e := k.Bootstrap(t.Context()); e != nil {
		t.Fatal(e)
	}
	a, _ = k.getActor(rec.SessionID)
	if a == nil {
		t.Fatal("no actor")
	}
	a.mu.Lock()
	blocked := a.state.BlockedModel
	a.mu.Unlock()
	if blocked != "gemini-pro" {
		t.Fatal("wrong restored model", blocked)
	}
	k.quotas.Refresh(t.Context(), "inv", false)
	k.reapLeases(clk.NowMs())
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.state.RuntimeBlocked || !a.state.Queue.Paused || rt.sendCalls.Load() > 0 {
		t.Errorf("same evidence after restart released queue, fake send calls=%d", rt.sendCalls.Load())
	}
}

func TestS4DesktopEvidenceWhileExternalElected(t *testing.T) {
	k, rt, clk, st := newInvariantKernel(t, model.Capabilities{SendMessage: true})
	rec := model.SessionRecord{SessionID: "inv:q", AgentID: "inv", SourceID: rt.accID, NativeID: "q", Kind: model.SessionKindUser}
	a := k.hydrateSession(rec, nil)
	a.onSettle = nil
	a.state.Foreground = ForegroundSlot{Kind: FGActive, TurnID: "turn", Dispatched: true, ModelID: "gpt-model"}
	a.state.Queue.Items = []model.QueueItem{{ItemID: "queued", State: model.QueueItemStateQueued, Text: "keep", SessionID: rec.SessionID}}
	completeForeground(a.state, "turn", "quota_exhausted", "", "", nil, clk.NowMs(), &ReduceResult{})
	now := time.Now().UnixMilli()
	k.quotas.Activity("inv", now-2000, false)
	p := t.TempDir()
	if err := os.Mkdir(filepath.Join(p, "sessions"), 0700); err != nil {
		t.Fatal(err)
	}
	ext, err := sources.Resolve("inv", driver.SourceLayout{Tree: "sessions"}, sources.Candidate{Path: p, Label: "External"}, model.SourceKindDiscovered, k.agents.DataDir)
	if err != nil {
		t.Fatal(err)
	}
	if e := st.UpsertDiscoveredSources("inv", []model.DataSource{ext}); e != nil {
		t.Fatal(e)
	}
	state, _ := st.ListDataSources("inv")
	change := func(usage bool) {
		res, e := k.SetDataSources(t.Context(), "inv", state.ConfigRev, []model.SourceSelection{{SourceID: ext.SourceID, UsageEnabled: usage}}, nil, nil)
		if e != nil {
			t.Fatal(e)
		}
		state = res.State
	}
	change(true)
	w := model.QuotaWindow{RemainingPercent: 50, HasOfficialQuota: true, Source: model.QuotaSourceOfficialQuota, AsOfMs: now - 1000}
	if e := st.UpsertQuotaSample(model.QuotaSample{SourceID: ext.SourceID, Origin: "rollout", FileKey: "fixture", ObservedMs: now - 1000, ActivityMs: now - 1000, Windows: []model.QuotaWindow{w}}); e != nil {
		t.Fatal(e)
	}
	if q := k.quotas.Current(state); q == nil || q.SourceID != ext.SourceID {
		t.Fatal(q)
	}
	k.recoverQuota("inv", k.quotas.Current(state))
	if !a.state.Queue.Paused {
		t.Fatal("external caused resume")
	}
	w.AsOfMs = now
	rt.quota = []model.QuotaWindow{w}
	for _, test := range []string{"push", "refresh", "no_ext"} {
		if test != "push" {
			a.state.Foreground = ForegroundSlot{Kind: FGActive, TurnID: "next", Dispatched: true, ModelID: "gpt-model"}
			completeForeground(a.state, "next", "quota_exhausted", "", "", nil, clk.NowMs(), &ReduceResult{})
		}
		if test == "push" {
			k.quotas.Push("inv", rt.quota, now)
		} else {
			if test == "no_ext" {
				change(false)
			}
			k.quotas.Refresh(t.Context(), "inv", false)
		}
		q := k.quotas.Current(state)
		t.Logf("%s: displayed external=%v, blocked=%t, paused=%t", test, q.SourceID == ext.SourceID, a.state.RuntimeBlocked, a.state.Queue.Paused)
		if (q.SourceID == ext.SourceID) != (test != "no_ext") {
			t.Fatal("wrong display source", q)
		}
		if a.state.RuntimeBlocked || a.state.Queue.Paused {
			t.Errorf("fresh official desktop %s failed to recover", test)
		}
	}
}

func TestS4ReviewPause(t *testing.T) {
	for _, mode := range []string{"source", "generation"} {
		t.Run(mode, func(t *testing.T) {
			path := t.TempDir() + "/queue.db"
			caps := model.Capabilities{SendMessage: true, Interrupt: model.InterruptCapabilityGracefulRPC, TurnLifecycleEvents: mode == "generation"}
			k, rt, clk, st := invariantKernelAt(t, caps, path)
			meta := model.FactMeta{SID: "inv:s1", AgentID: "inv", NativeID: "s1", SourceID: rt.accID, TsMs: clk.NowMs()}
			k.IngestFact(model.FactSessionDiscovered{FactMeta: meta, Title: "fixture", Capabilities: &caps})
			a, _ := k.getActor(meta.SID)
			a.mu.Lock()
			a.state.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceOurs, TurnID: "t_old", NativeTurnID: "nt_old", StartedAtMs: clk.NowMs()}
			updatePhase(a.state, clk.NowMs(), &ReduceResult{})
			a.mu.Unlock()
			r, e := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: meta.SID, Mode: model.SubmitInputModeInterruptAndSend, Text: "later"})
			if e != nil || r.Disposition != model.SubmitDispositionQueued {
				t.Fatal(r, e)
			}
			if mode == "source" {
				k.Close()
				st.Close()
				k, rt, clk, st = invariantKernelAt(t, caps, path)
				if e = k.Bootstrap(t.Context()); e != nil {
					t.Fatal(e)
				}
				for _, flag := range []bool{false, true} {
					old, e := k.ListDataSources(t.Context(), "inv", false)
					if e != nil {
						t.Fatal(e)
					}
					_, e = k.SetDataSources(t.Context(), "inv", old.ConfigRev, []model.SourceSelection{{SourceID: rt.accID, UsageEnabled: true, SessionsEnabled: flag}}, nil, nil)
					if e != nil {
						t.Fatal(e)
					}
				}
			} else {
				k.IngestFact(model.FactAgentHealthChanged{FactMeta: model.FactMeta{AgentID: "inv", SourceID: rt.accID, TsMs: clk.NowMs()}, Healthy: true})
			}
			q, e := st.LoadQueueState(meta.SID)
			if e != nil || !q.Paused || !q.NeedsReview || len(q.Items) != 1 || q.Items[0].FlushOnIdle || rt.sendCalls.Load() > 0 {
				t.Fatal(e, q)
			}
			t.Logf("review paused=%t flush=%t before idle, sends=%d", q.Paused, q.Items[0].FlushOnIdle, rt.sendCalls.Load())
			if mode == "source" {
				// A restart leaves the interrupt unresolved. Confirming the item
				// must not release the separate desktop review pause.
				if q.Items[0].State != model.QueueItemStateNeedsConfirm {
					t.Fatal("restored interrupt needs confirmation", q)
				}
				q, _, e = k.ResolveDispatchConfirmation(meta.SID, r.QueueItemID, model.DispatchConfirmActionResend)
				if e != nil || !q.Paused || !q.NeedsReview || q.Items[0].State != model.QueueItemStateQueued {
					t.Fatal(e, q)
				}
				k.IngestFact(model.FactActivityObserved{FactMeta: meta, State: model.ActivityIdle})
			} else {
				k.IngestFact(model.FactTurnCompleted{FactMeta: meta, TurnID: "t_old", Outcome: "cancelled"})
			}
			clk.Advance(10 * time.Second)
			a, _ = k.getActor(meta.SID)
			k.tryFlushPendingOnIdle(a)
			k.reapLeases(clk.NowMs())
			if rt.sendCalls.Load() > 0 {
				t.Errorf("review was pending, fake send calls=%d", rt.sendCalls.Load())
			}
			if _, _, err := k.SetQueuePaused(meta.SID, false, ""); err != nil {
				t.Fatal(err)
			}
			waitForSingleSend(t, rt)
		})
	}
}

func TestS4DesktopAuthStatus(t *testing.T) {
	k, rt, _, st := newInvariantKernel(t, model.Capabilities{})
	state, err := st.ListDataSources("inv")
	if err != nil {
		t.Fatal(err)
	}
	rt.quotaErr = model.NewError(model.ErrorCodeDesktopAuthRequired, "private details")
	info, _, err := k.RefreshAgentQuota(t.Context(), "inv")
	if err != nil || info.Quota == nil || info.Quota.StatusCode != "DESKTOP_AUTH_REQUIRED" {
		t.Fatal(info.Quota, err)
	}
	k.quotas.Push("inv", []model.QuotaWindow{{RemainingPercent: 50, Source: model.QuotaSourceOfficialQuota, HasOfficialQuota: true}}, time.Now().UnixMilli())
	if q := k.quotas.Current(state); q.StatusCode != "" {
		t.Fatal(q)
	}
}

func TestS4LegacyQuotaBlockNeedsAllGroups(t *testing.T) {
	k, rt, _, st := newInvariantKernel(t, model.Capabilities{})
	rec := model.SessionRecord{SessionID: "inv:old", AgentID: "inv", SourceID: rt.accID, ActiveConfig: model.SessionConfig{Model: &model.ModelSelection{ModelID: "claude"}}}
	if err := st.SaveQueueState(model.QueueState{SessionID: rec.SessionID, Paused: true, PausedBySystem: true, PausedForQuota: true}); err != nil {
		t.Fatal(err)
	}
	a := k.hydrateSession(rec, nil)
	now := time.Now().UnixMilli()
	w := model.QuotaWindow{HasOfficialQuota: true, Source: model.QuotaSourceOfficialQuota, GroupLabel: "Claude and GPT models", RemainingPercent: 80}
	windows := []model.QuotaWindow{w}
	k.quotas.Push("inv", windows, now)
	if !a.state.RuntimeBlocked {
		t.Fatal("only next model recovered")
	}
	w.GroupLabel = "Gemini"
	k.quotas.Push("inv", append(windows, w), now)
	if a.state.RuntimeBlocked || a.state.Queue.Paused {
		t.Fatal("all groups recovered")
	}
}
