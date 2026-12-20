package kernel

import (
	"context"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/clock"
)

func TestDispatchAcceptanceNeedsEvidence(t *testing.T) {
	for _, mode := range []string{"direct", "queued", "echo", "started", "busy", "completed"} {
		t.Run(mode, func(t *testing.T) {
			k, rt, clk, _ := newInvariantKernel(t, model.Capabilities{SendMessage: true})
			k.IngestFact(auditFact("s", rt.accID))
			a, _ := k.getActor("s")
			a.mu.Lock()
			spec := dispatchSpec{Text: "exact payload"}
			if mode != "direct" {
				a.state.Queue.Items = []model.QueueItem{{ItemID: "q", SessionID: "s", Text: spec.Text, State: model.QueueItemStateQueued}}
				spec = dispatchSpec{QueueItemID: "q"}
			}
			dr, err := k.beginDispatchLocked(a, spec, clk.NowMs())
			a.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			k.dispatchTurnEffect(a, dr)
			a.mu.Lock()
			defer a.mu.Unlock()
			s := a.state
			if mode == "direct" && s.Foreground.Unsent == nil || mode != "direct" && len(s.Queue.Items) != 1 {
				t.Fatal("payload lost on CLI return")
			}
			now := clk.NowMs()
			switch mode {
			case "echo":
				Reduce(s, model.FactItemUpsert{Item: model.Item{ItemID: "echo", Kind: model.ItemKindUserMessage, Text: "exact payload", StartedAtMs: now}}, now)
			case "started":
				Reduce(s, model.FactTurnStarted{TurnID: s.Foreground.TurnID}, now)
			case "busy":
				Reduce(s, model.FactActivityObserved{State: model.ActivityBusy, SourceQuality: model.ActivityQualitySnapshot}, now)
			case "completed":
				Reduce(s, model.FactTurnCompleted{TurnID: s.Foreground.TurnID, Outcome: "completed"}, now)
			default:
				CheckStartingTimeout(s, s.Foreground.DeadlineMs)
				if len(s.Queue.Items) != 1 || s.Queue.Items[0].Text != "exact payload" || s.Queue.Items[0].State != model.QueueItemStateNeedsConfirm {
					t.Fatal(s.Queue)
				}
				return
			}
			if len(s.Queue.Items) != 0 || s.Foreground.Unsent != nil {
				t.Fatal(s.Foreground, s.Queue)
			}
		})
	}
}
func TestUndatedUserInputIsDisplayOnly(t *testing.T) {
	for _, queued := range []bool{false, true} {
		s := NewSessionState(model.SessionRecord{})
		payload := model.QueueItem{ItemID: "q", Text: "repeat"}
		s.Foreground = ForegroundSlot{Kind: FGDispatching, TurnID: "new", SendStarted: true, StartedAtMs: 10, SendStartedAtMs: 20}
		if queued {
			s.Queue.Items = []model.QueueItem{payload}
			s.Foreground.QueueItemID = "q"
		} else {
			s.Foreground.Unsent = &payload
		}
		item := model.Item{ItemID: "conv-L7", Text: "repeat", Kind: model.ItemKindUserMessage}
		res := Reduce(s, model.FactItemUpsert{FactMeta: model.FactMeta{TsMs: 30}, Item: item}, 30)
		if len(s.Items) != 1 || s.Items[0].Text != item.Text || s.Items[0].StartedAtMs != 30 || res.QueueDirty ||
			s.Foreground.Kind != FGDispatching || s.Foreground.HasEvidenceAfterDispatch ||
			queued && (len(s.Queue.Items) != 1 || s.Queue.Items[0].ItemID != "q") || !queued && s.Foreground.Unsent != &payload {
			t.Fatal(s.Items, s.Foreground, s.Queue)
		}
	}
}

func TestCancelTimeoutPreservesUnconfirmedDispatch(t *testing.T) {
	for _, source := range []string{"direct", "queued"} {
		t.Run(source, func(t *testing.T) {
			caps := model.Capabilities{SendMessage: true, Interrupt: model.InterruptCapabilityGracefulRPC, TurnLifecycleEvents: true}
			k, rt, clk, st := newInvariantKernel(t, caps)
			f := auditFact("s", rt.accID)
			f.Capabilities = &caps
			k.IngestFact(f)
			a, _ := k.getActor("s")
			a.mu.Lock()
			spec := dispatchSpec{Text: "preserve"}
			if source == "queued" {
				a.state.Queue.Items = []model.QueueItem{{ItemID: "q", SessionID: "s", State: model.QueueItemStateQueued, Text: spec.Text}}
				spec = dispatchSpec{QueueItemID: "q"}
			}
			dr, err := k.beginDispatchLocked(a, spec, clk.NowMs())
			a.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			rt.sendErr = context.DeadlineExceeded
			rt.onSend = func(driver.SendTurnReq) {
				if ok, _, err := k.CancelTurn(t.Context(), "s", ""); err != nil || !ok || rt.cancelCalls.Load() != 1 {
					t.Fatal(ok, err)
				}
				clk.Advance(10 * time.Second)
				a.mu.Lock()
				defer a.mu.Unlock()
				s := a.state
				saved := s.Foreground.Saved
				CheckCancellingTimeout(s, clk.NowMs())
				if saved == nil || s.Foreground.Kind != FGDispatching || s.Foreground.DeadlineMs != dr.DeadlineMs ||
					s.Foreground.SendStartedAtMs != saved.SendStartedAtMs || s.Foreground.Unsent != saved.Unsent || s.Foreground.QueueItemID != saved.QueueItemID {
					t.Fatal(s.Foreground, saved)
				}
				Reduce(s, model.FactActivityObserved{State: model.ActivityIdle}, clk.NowMs())
				clk.Advance(5 * time.Second)
			}
			k.dispatchTurnEffect(a, dr)
			k.IngestFact(model.FactActivityObserved{FactMeta: model.FactMeta{SID: "s"}, State: model.ActivityIdle})
			q, err := st.LoadQueueState("s")
			if err != nil || !q.Paused || len(q.Items) != 1 || q.Items[0].Text != "preserve" ||
				q.Items[0].State != model.QueueItemStateNeedsConfirm || source == "queued" && q.Items[0].ItemID != "q" {
				t.Fatal(q, err)
			}
		})
	}
}

func beginLifecycleDispatch(t *testing.T, source string) (*Kernel, *SessionActor, *invFakeRuntime, *clock.FakeClock, dispatchResult) {
	t.Helper()
	caps := model.Capabilities{SendMessage: true, Interrupt: model.InterruptCapabilityGracefulRPC, TurnLifecycleEvents: true}
	k, rt, clk, _ := newInvariantKernel(t, caps)
	f := auditFact("s", rt.accID)
	f.Capabilities = &caps
	k.IngestFact(f)
	a, _ := k.getActor("s")
	a.mu.Lock()
	defer a.mu.Unlock()
	spec := dispatchSpec{Text: "preserve"}
	if source == "queued" {
		a.state.Queue.Items = []model.QueueItem{{ItemID: "q", SessionID: "s", State: model.QueueItemStateQueued, Text: spec.Text}}
		spec = dispatchSpec{QueueItemID: "q"}
	}
	dr, err := k.beginDispatchLocked(a, spec, clk.NowMs())
	if err != nil {
		t.Fatal(err)
	}
	return k, a, rt, clk, dr
}

func TestLifecycleCapturedBeforeCancel(t *testing.T) {
	for _, event := range []string{"start", "completion"} {
		t.Run(event, func(t *testing.T) {
			s := NewSessionState(model.SessionRecord{})
			s.Foreground = ForegroundSlot{Kind: FGDispatching, TurnID: "local", NativeTurnID: "native",
				StartedAtMs: 1000, SendStarted: true, SendStartedAtMs: 1050, Dispatched: true}
			start := model.FactTurnStarted{FactMeta: model.FactMeta{TsMs: 1050}, TurnID: "native", NativeTurnID: "native"}
			end := model.FactTurnCompleted{FactMeta: model.FactMeta{TsMs: 4999}, TurnID: "native", NativeTurnID: "native", Outcome: "completed"}
			if event == "completion" {
				Reduce(s, start, 1050)
			}
			BeginCancel(s, 5000)
			Reduce(s, model.FactActivityObserved{FactMeta: end.FactMeta, State: model.ActivityIdle}, 5001)
			if s.Foreground.Kind != FGCancelling {
				t.Fatal("pre-cancel idle acknowledged cancellation")
			}
			if event == "start" {
				Reduce(s, start, 5002)
				if fg := s.Foreground; fg.Kind != FGCancelling || !fg.HasEvidenceAfterDispatch || fg.TurnID != "local" ||
					fg.Saved == nil || fg.Saved.Kind != FGActive || !fg.Saved.HasEvidenceAfterDispatch {
					t.Fatal(fg)
				}
			}
			Reduce(s, end, 5003)
			if s.Foreground.Kind != FGNone {
				t.Fatal(s.Foreground)
			}
		})
	}
}

func TestInterruptWithDelayedStart(t *testing.T) {
	for _, source := range []string{"direct", "queued"} {
		for _, mode := range []string{"rollback", "disconnect-rollback", "stale-idle"} {
			t.Run(source+"/"+mode, func(t *testing.T) {
				k, a, rt, clk, dr := beginLifecycleDispatch(t, source)
				k.dispatchTurnEffect(a, dr)
				meta := model.FactMeta{SID: "s", OwnerAgentID: "inv", OwnerAccountID: rt.accID, OwnerNativeID: "s", TsMs: clk.NowMs() - 1}
				oldIdle := model.FactActivityObserved{FactMeta: meta, State: model.ActivityIdle, SourceQuality: model.ActivityQualityLifecycle}
				native := "nt_" + dr.TurnID
				clk.Advance(time.Millisecond)
				meta.TsMs = clk.NowMs()
				start := model.FactTurnStarted{FactMeta: meta, TurnID: native, NativeTurnID: native}
				clk.Advance(time.Millisecond)
				click := clk.NowMs()
				rollback := mode != "stale-idle"
				if rollback {
					a.mu.Lock()
					a.state.Draft = model.SessionDraft{SessionID: "s", Text: "urgent", Rev: 1}
					a.mu.Unlock()
					rt.failCancel.Store(true)
					rt.onCancelHook = func() {
						clk.Advance(time.Millisecond)
						if mode == "disconnect-rollback" {
							k.IngestFact(model.FactActivityObserved{FactMeta: meta, State: model.ActivityUnknown})
						}
						k.IngestFact(start)
					}
				}
				_, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "urgent",
					Mode: model.SubmitInputModeInterruptAndSend, ClearDraft: rollback, BaseDraftRev: 1})
				if (err != nil) != rollback {
					t.Fatal(err)
				}
				if !rollback {
					clk.Advance(time.Millisecond)
					k.IngestFact(start)
					k.IngestFact(oldIdle)
				}
				a.mu.Lock()
				fg, draft := a.state.Foreground, a.state.Draft.Text
				turn := *fg.underlyingTurn()
				a.mu.Unlock()
				if turn.Kind != FGActive || !turn.HasEvidenceAfterDispatch || turn.Unsent != nil || turn.QueueItemID != "" ||
					turn.NativeTurnID != native || turn.LastEvidenceMs != clk.NowMs() {
					t.Fatal(turn)
				}
				q, err := k.st.LoadQueueState("s")
				if err != nil {
					t.Fatal(err)
				}
				if rollback {
					if fg.Kind != FGActive || draft != "urgent" || len(q.Items) != 0 {
						t.Fatal(fg, draft, q)
					}
				} else if fg.Kind != FGCancelling || fg.StartedAtMs != click || fg.DeadlineMs != click+CancellingTimeoutMs ||
					fg.QueueItemID != "" || len(q.Items) != 1 || !q.Items[0].FlushOnIdle || q.Items[0].Text != "urgent" {
					t.Fatal(fg, q)
				}
			})
		}
	}
}

func TestItemEvidenceDuringCancellation(t *testing.T) {
	for _, kind := range []model.ItemKind{model.ItemKindUserMessage, model.ItemKindMarkdown} {
		s := NewSessionState(model.SessionRecord{})
		s.Queue.Items = []model.QueueItem{{ItemID: "q", Text: "preserve", State: model.QueueItemStateDispatching}}
		s.Foreground = ForegroundSlot{Kind: FGDispatching, TurnID: "local", NativeTurnID: "native",
			QueueItemID: "q", SendStarted: true, SendStartedAtMs: 10, DeadlineMs: 40, Provenance: ProvenanceOurs}
		BeginCancel(s, 20)
		saved := s.Foreground.Saved
		res := Reduce(s, model.FactItemUpsert{FactMeta: model.FactMeta{TsMs: 15},
			Item: model.Item{ItemID: "live", Kind: kind, TurnID: "native", Text: "preserve", StartedAtMs: 15}}, 30)
		CheckStartingTimeout(s, 40)
		if fg := s.Foreground; fg.Kind != FGCancelling || fg.Saved != saved || saved.Kind != FGActive ||
			!fg.HasEvidenceAfterDispatch || !saved.HasEvidenceAfterDispatch || !res.QueueDirty ||
			len(s.Queue.Items) != 0 || fg.QueueItemID != "" || saved.QueueItemID != "" {
			t.Fatal(kind, fg, saved, s.Queue)
		}
	}
}

func TestStartingDeadlineDuringInterrupt(t *testing.T) {
	for _, source := range []string{"direct", "queued"} {
		t.Run(source, func(t *testing.T) {
			k, a, rt, clk, dr := beginLifecycleDispatch(t, source)
			k.dispatchTurnEffect(a, dr)
			clk.Advance(6 * time.Second)
			if _, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "urgent", Mode: model.SubmitInputModeInterruptAndSend}); err != nil {
				t.Fatal(err)
			}
			for range 6 {
				clk.Advance(2 * time.Second)
				k.reapLeases(clk.NowMs())
			}
			check := func() {
				t.Helper()
				q, err := k.st.LoadQueueState("s")
				if err != nil || !q.Paused || len(q.Items) != 2 {
					t.Fatal(q, err)
				}
				for _, it := range q.Items {
					if it.FlushOnIdle || it.Text == "preserve" && it.State != model.QueueItemStateNeedsConfirm ||
						it.Text == "urgent" && it.State != model.QueueItemStateQueued {
						t.Fatal(q)
					}
				}
			}
			check()
			clk.Advance(time.Second)
			meta := model.FactMeta{SID: "s", OwnerAgentID: "inv", OwnerAccountID: rt.accID, OwnerNativeID: "s", TsMs: clk.NowMs()}
			k.IngestFact(model.FactActivityObserved{FactMeta: meta, State: model.ActivityIdle, SourceQuality: model.ActivityQualityLifecycle})
			// Simulate restoring the stale flag persisted by older versions.
			a.mu.Lock()
			for i, it := range a.state.Queue.Items {
				if it.Text == "urgent" {
					a.state.Queue.Items[i].FlushOnIdle = true
				}
			}
			a.mu.Unlock()
			k.tryFlushPendingOnIdle(a)
			check()
		})
	}
}

func TestStaleLifecycleBeforeDispatchReply(t *testing.T) {
	for _, source := range []string{"direct", "queued"} {
		for _, mode := range []string{"sending", "unknown", "cancel", "unknown-cancel"} {
			t.Run(source+"/"+mode, func(t *testing.T) {
				k, a, rt, clk, dr := beginLifecycleDispatch(t, source)
				meta := model.FactMeta{SID: "s", OwnerAgentID: "inv", OwnerAccountID: rt.accID, OwnerNativeID: "s"}
				cancel := mode == "cancel" || mode == "unknown-cancel"
				unknown := mode == "unknown" || mode == "unknown-cancel"
				clk.Advance(2 * time.Millisecond)
				rt.onSend = func(driver.SendTurnReq) {
					old := meta
					old.TsMs = clk.NowMs() - 1
					id := "old"
					if cancel {
						id = dr.TurnID
						if ok, _, err := k.CancelTurn(t.Context(), "s", ""); !ok || err != nil {
							t.Fatal(ok, err)
						}
					}
					if unknown {
						meta.TsMs = clk.NowMs()
						k.IngestFact(model.FactActivityObserved{FactMeta: meta, State: model.ActivityUnknown})
					}
					k.IngestFact(model.FactTurnStarted{FactMeta: old, TurnID: id, NativeTurnID: "old"})
					k.IngestFact(model.FactTurnCompleted{FactMeta: old, TurnID: id, NativeTurnID: "old", Outcome: "completed"})
				}
				k.dispatchTurnEffect(a, dr)
				a.mu.Lock()
				fg, unhealthy := a.state.Foreground, a.state.DriverUnhealthy
				turn := *fg.underlyingTurn()
				a.mu.Unlock()
				if unhealthy != unknown || (fg.Kind == FGUnknown) != unknown || (fg.unwrapUnknown().Kind == FGCancelling) != cancel ||
					turn.Kind != FGDispatching || !turn.Dispatched || turn.NativeTurnID != "nt_"+dr.TurnID {
					t.Fatal(fg, turn, unhealthy)
				}
				if !cancel {
					clk.Advance(time.Second)
					meta.TsMs = clk.NowMs()
					k.IngestFact(model.FactActivityObserved{FactMeta: meta, State: model.ActivityIdle})
				}
				clk.Advance(time.Duration(dr.DeadlineMs-clk.NowMs()) * time.Millisecond)
				k.reapLeases(clk.NowMs())
				q, err := k.st.LoadQueueState("s")
				if err != nil || !q.Paused || len(q.Items) != 1 || q.Items[0].Text != "preserve" || q.Items[0].State != model.QueueItemStateNeedsConfirm {
					t.Fatal(q, err)
				}
			})
		}
	}
}

func TestCancellingTurnIdentity(t *testing.T) {
	for _, mode := range []string{"no-saved", "saved-only", "outer-only", "both"} {
		t.Run(mode, func(t *testing.T) {
			s := NewSessionState(model.SessionRecord{})
			s.Foreground = ForegroundSlot{Kind: FGCancelling, TurnID: "local", NativeTurnID: "native", StartedAtMs: 20, QueueItemID: "q"}
			s.Queue.Items = []model.QueueItem{{ItemID: "q"}}
			if mode != "no-saved" {
				s.Foreground.Saved = &ForegroundSlot{Kind: FGDispatching, TurnID: "local", NativeTurnID: "native",
					QueueItemID: "q", SendStarted: true, SendStartedAtMs: 15, StartedAtMs: 10}
			}
			switch mode {
			case "saved-only":
				s.Foreground.NativeTurnID = ""
			case "outer-only":
				s.Foreground.Saved.NativeTurnID = ""
			}
			s.DriverUnhealthy = true
			stale := model.FactMeta{TsMs: 14}
			for _, fact := range []model.Fact{
				model.FactTurnStarted{TurnID: "local", NativeTurnID: "other"},
				model.FactTurnCompleted{TurnID: "local", NativeTurnID: "other", Outcome: "completed"},
				model.FactTurnStarted{TurnID: "other", NativeTurnID: "native"},
				model.FactTurnCompleted{TurnID: "other", NativeTurnID: "native", Outcome: "completed"},
				model.FactTurnStarted{FactMeta: stale, TurnID: "local"},
				model.FactTurnCompleted{FactMeta: stale, TurnID: "local", Outcome: "completed"},
				model.FactActivityObserved{FactMeta: stale, State: model.ActivityIdle},
			} {
				res := Reduce(s, fact, 30)
				if s.Foreground.Kind != FGCancelling || len(s.Queue.Items) != 1 || !s.DriverUnhealthy || len(res.Events) != 0 {
					t.Fatal(fact, s.Foreground, res)
				}
			}
			Reduce(s, model.FactTurnStarted{FactMeta: model.FactMeta{TsMs: 30}, TurnID: "native", NativeTurnID: "native"}, 30)
			if fg := s.Foreground; fg.Kind != FGCancelling || !fg.HasEvidenceAfterDispatch || fg.TurnID != "local" ||
				fg.Saved == nil || fg.Saved.Kind != FGActive || fg.Saved.QueueItemID != "" || fg.QueueItemID != "" ||
				fg.NativeTurnID != "native" || len(s.Queue.Items) != 0 || s.DriverUnhealthy {
				t.Fatal(fg, s.Queue)
			}
			res := Reduce(s, model.FactTurnCompleted{FactMeta: model.FactMeta{TsMs: 41}, TurnID: "local", Outcome: "cancelled"}, 41)
			if s.Foreground.Kind != FGNone || res.Notification != nil {
				t.Fatal(s.Foreground, res)
			}
		})
	}
}

func TestCancelTimeoutMergesLateAcceptanceOnlyForSameTurn(t *testing.T) {
	for _, savedID := range []string{"current", "other"} {
		s := NewSessionState(model.SessionRecord{})
		s.Foreground = ForegroundSlot{Kind: FGCancelling, TurnID: "current", NativeTurnID: "native", Dispatched: true, DeadlineMs: 10,
			Saved: &ForegroundSlot{Kind: FGDispatching, TurnID: savedID, DeadlineMs: 15}}
		CheckCancellingTimeout(s, 10)
		wantNative := ""
		if savedID == "current" {
			wantNative = "native"
		}
		if fg := s.Foreground; fg.NativeTurnID != wantNative || fg.Dispatched != (savedID == "current") {
			t.Fatal(fg)
		}
	}
}

func TestNilCatalogRejectsWithoutRevision(t *testing.T) {
	k, rt, _, _ := newInvariantKernel(t, model.Capabilities{SendMessage: true})
	k.IngestFact(auditFact("s", rt.accID))
	rt.nilCatalog = true
	a, _ := k.getActor("s")
	a.mu.Lock()
	before := a.state.Record.ActiveConfig.ConfigRev
	a.mu.Unlock()
	_, _, err := k.SetSessionConfig(t.Context(), "s", &model.ModelSelection{ModelID: "new"}, nil, 0)
	a.mu.Lock()
	defer a.mu.Unlock()
	if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeAgentUnavailable || a.state.Record.ActiveConfig.ConfigRev != before {
		t.Fatal(err)
	}
}

func TestDispatchRequiresFreshExactEcho(t *testing.T) {
	for _, queued := range []bool{false, true} {
		s := NewSessionState(model.SessionRecord{})
		payload := model.QueueItem{ItemID: "q", Text: "go", Attachments: []model.AttachmentRef{{Filename: "a", SHA256Hex: "digest"}}}
		s.Foreground = ForegroundSlot{Kind: FGDispatching, SendStarted: true, StartedAtMs: 10, SendStartedAtMs: 20, NativeTurnID: "native", TurnID: "new", UserItemID: "usr_q"}
		if queued {
			s.Queue.Items = []model.QueueItem{payload}
			s.Foreground.QueueItemID = "q"
		} else {
			s.Foreground.Unsent = &payload
		}
		s.Items = []model.Item{{ItemID: "usr_q", Kind: model.ItemKindUserMessage, Text: "go", Attachments: payload.Attachments}}
		s.ItemIndex["usr_q"] = 0
		Reduce(s, model.FactActivityObserved{FactMeta: model.FactMeta{TsMs: 15}, State: model.ActivityBusy, SourceQuality: model.ActivityQualitySnapshot}, 30)
		Reduce(s, model.FactTurnStarted{FactMeta: model.FactMeta{TsMs: 25}, TurnID: "old", NativeTurnID: "old"}, 30)
		for _, item := range []model.Item{
			{ItemID: "prefix", Text: "go later", Attachments: payload.Attachments},
			{ItemID: "count", Text: "go"},
			{ItemID: "digest", Text: "go", Attachments: []model.AttachmentRef{{Filename: "a", SHA256Hex: "other"}}},
			{ItemID: "name", Text: "go", Attachments: []model.AttachmentRef{{Filename: "b", SHA256Hex: "digest"}}},
			{ItemID: "late", Text: "go", StartedAtMs: 15, Attachments: payload.Attachments},
			{ItemID: "other", Text: "go", TurnID: "old", Attachments: payload.Attachments},
		} {
			item.Kind = model.ItemKindUserMessage
			item.UpdatedAtMs = 30
			Reduce(s, model.FactItemUpsert{Item: item}, 30)
			if s.Foreground.Kind != FGDispatching || queued && len(s.Queue.Items) != 1 || !queued && s.Foreground.Unsent == nil {
				t.Fatal(item, s.Foreground)
			}
		}
		Reduce(s, model.FactItemUpsert{Item: model.Item{ItemID: "echo", TurnID: "native", Kind: model.ItemKindUserMessage, Text: " go ", Attachments: payload.Attachments}}, 31)
		if s.Foreground.Kind != FGActive || len(s.Queue.Items) != 0 || s.Foreground.Unsent != nil {
			t.Fatal(s.Foreground)
		}
	}
}

func TestExpiredApprovalUnblocksQueue(t *testing.T) {
	s := NewSessionState(model.SessionRecord{Kind: model.SessionKindUser, Capabilities: model.Capabilities{SendMessage: true}})
	s.Queue.Items = []model.QueueItem{{ItemID: "q", State: model.QueueItemStateQueued}}
	ap := model.Approval{ApprovalID: "a", State: model.ApprovalStatePending, Version: 1}
	Reduce(s, model.FactApprovalRequested{Approval: ap}, 1)
	Reduce(s, model.FactRuntimeLost{}, 2)
	if ShouldScheduleDequeue(s) {
		t.Fatal("dequeued before expiry")
	}
	ap.State = model.ApprovalStateExpired
	ap.Version++
	Reduce(s, model.FactApprovalResolved{Approval: ap}, 3)
	if !ShouldScheduleDequeue(s) {
		t.Fatal("queue blocked after expiry")
	}
}

// Simulate synchronous output from the new turn after desktop activity
// preempted the previous reservation.
func synchronousEvidence(fact model.Fact, turnID string) model.Fact {
	switch reply := fact.(type) {
	case model.FactItemUpsert:
		reply.Item.ItemID, reply.Item.TurnID, reply.Item.Text = "reply", turnID, "reply"
		return reply
	case model.FactItemDelta:
		reply.ItemID, reply.TurnID, reply.TextDelta = "reply", turnID, "reply"
		return reply
	}
	return fact
}

func TestLateOutputIsHistoryOnly(t *testing.T) {
	for _, queued := range []bool{false, true} {
		s := NewSessionState(model.SessionRecord{})
		p := model.QueueItem{ItemID: "q", Text: "preserve"}
		s.Foreground = ForegroundSlot{Kind: FGDispatching, TurnID: "new", NativeTurnID: "native", StartedAtMs: 10, SendStarted: true, SendStartedAtMs: 20, DeadlineMs: 50}
		if queued {
			s.Foreground.QueueItemID = p.ItemID
			s.Queue.Items = []model.QueueItem{p}
		} else {
			s.Foreground.Unsent = &p
		}
		meta := model.FactMeta{TsMs: 30}
		for _, fact := range []model.Fact{
			model.FactItemUpsert{FactMeta: meta, Item: model.Item{Kind: model.ItemKindMarkdown, ItemID: "old", StartedAtMs: 15, UpdatedAtMs: 31, Text: "late"}},
			model.FactItemUpsert{FactMeta: meta, Item: model.Item{Kind: model.ItemKindArtifact, ItemID: "art", UpdatedAtMs: 9}},
			model.FactItemDelta{FactMeta: meta, Kind: model.ItemKindMarkdown, ItemID: "old", TextDelta: " delta", TurnID: "native"},
			model.FactItemDelta{FactMeta: meta, Kind: model.ItemKindMarkdown, ItemID: "other", TurnID: "previous"},
			model.FactItemUpsert{FactMeta: meta, Item: model.Item{Kind: model.ItemKindMarkdown, ItemID: "different", TurnID: "previous", StartedAtMs: 25}},
			model.FactItemUpsert{FactMeta: model.FactMeta{TsMs: 16}, Item: model.Item{Kind: model.ItemKindMarkdown, ItemID: "stale", StartedAtMs: 25}},
			model.FactItemUpsert{FactMeta: meta, Item: model.Item{Kind: model.ItemKindMarkdown, ItemID: "unknown", Text: "undated"}},
		} {
			Reduce(s, fact, 35)
			if s.Foreground.Kind != FGDispatching || queued && len(s.Queue.Items) != 1 || !queued && s.Foreground.Unsent == nil {
				t.Fatal(fact, s.Foreground)
			}
		}
		if len(s.Items) != 6 || s.Items[0].Text != "late delta" || s.Items[1].Kind != model.ItemKindArtifact || s.Items[5].Text != "undated" || s.Items[5].StartedAtMs != 0 || s.Items[5].UpdatedAtMs != 0 {
			t.Fatal(s.Items)
		}
		CheckStartingTimeout(s, 50)
		if len(s.Queue.Items) != 1 || s.Queue.Items[0].State != model.QueueItemStateNeedsConfirm {
			t.Fatal(s.Queue)
		}
	}
}

func TestRuntimeLostBeforeDispatchTimeout(t *testing.T) {
	for _, mode := range []string{"direct", "queued", "accepted", "cancelling"} {
		t.Run(mode, func(t *testing.T) {
			k, a, rt := switchFixture(t)
			lost := model.FactRuntimeLost{AgentID: "inv", AccountID: rt.accID}
			spec := dispatchSpec{Text: "preserve"}
			a.mu.Lock()
			if mode != "direct" {
				a.state.Queue.Items = []model.QueueItem{{ItemID: "q", SessionID: "s", State: model.QueueItemStateQueued, Text: spec.Text}}
				spec = dispatchSpec{QueueItemID: "q"}
			}
			dr, err := k.beginDispatchLocked(a, spec, k.clk.NowMs())
			a.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			if mode == "accepted" {
				k.dispatchTurnEffect(a, dr)
				k.IngestFact(lost)
			} else {
				rt.sendErr = context.DeadlineExceeded
				rt.onSend = func(driver.SendTurnReq) {
					if mode == "cancelling" {
						a.mu.Lock()
						BeginCancel(a.state, k.clk.NowMs())
						a.mu.Unlock()
					}
					k.IngestFact(lost)
				}
				k.dispatchTurnEffect(a, dr)
			}
			q, err := k.st.LoadQueueState("s")
			a.mu.Lock()
			defer a.mu.Unlock()
			if err != nil || !SlotFree(a.state) || !q.Paused || len(q.Items) != 1 || q.Items[0].Text != "preserve" || q.Items[0].State != model.QueueItemStateNeedsConfirm {
				t.Fatal(err, q, a.state.Foreground)
			}
		})
	}
}

func TestInterruptSwitchRetiresApprovalsAndDequeues(t *testing.T) {
	caps := model.Capabilities{SendMessage: true, Interrupt: model.InterruptCapabilityGracefulRPC, AccountSwitchMode: model.AccountSwitchModeRebind}
	k, rt, clk, st := newInvariantKernel(t, caps)
	f := auditFact("s", rt.accID)
	f.Capabilities = &caps
	k.IngestFact(f)
	meta := model.FactMeta{SID: "s", OwnerAgentID: "inv", OwnerAccountID: rt.accID, OwnerNativeID: "s"}
	k.IngestFact(model.FactTurnStarted{FactMeta: meta, TurnID: "t", NativeTurnID: "t"})
	for _, id := range []string{"a", "b"} {
		k.IngestFact(model.FactApprovalRequested{FactMeta: meta, Approval: model.Approval{ApprovalID: id, TurnID: "t", Version: 1, State: model.ApprovalStatePending}})
	}
	a, _ := k.getActor("s")
	a.mu.Lock()
	a.state.Queue.Items = []model.QueueItem{{ItemID: "q", SessionID: "s", State: model.QueueItemStateQueued, Text: "next"}}
	a.mu.Unlock()
	sent := make(chan driver.SendTurnReq, 1)
	rt.onSend = func(req driver.SendTurnReq) { sent <- req }
	if _, err := k.SwitchSessionAccount(t.Context(), "s", "inv/acc2", model.SwitchAccountModeInterrupt, true, false); err != nil || rt.cancelCalls.Load() != 1 {
		t.Fatal(err)
	}
	k.IngestFact(model.FactTurnCompleted{FactMeta: meta, TurnID: "t", Outcome: "cancelled"})
	clk.Advance(time.Minute)
	req := waitSwitchSignal(t, sent)
	a.mu.Lock()
	defer a.mu.Unlock()
	if req.Text != "next" || a.state.Record.AccountID != "inv/acc2" || len(a.state.PendingApprovals) != 0 {
		t.Fatal(req, a.state.PendingApprovals)
	}
	for _, id := range []string{"a", "b"} {
		ap, err := st.GetApproval(id)
		if err != nil || ap.State != model.ApprovalStateExpired || ap.Version != 2 {
			t.Fatal(ap, err)
		}
	}
}

func TestAmbiguousDispatchLossOrdering(t *testing.T) {
	for _, source := range []string{"direct", "queued"} {
		for _, first := range []string{"loss", "error"} {
			t.Run(source+"/"+first, func(t *testing.T) {
				k, a, rt := switchFixture(t)
				lost := model.FactRuntimeLost{AgentID: "inv", AccountID: rt.accID}
				spec := dispatchSpec{Text: "preserve"}
				a.mu.Lock()
				if source == "queued" {
					a.state.Queue.Items = []model.QueueItem{{ItemID: "q", SessionID: "s", State: model.QueueItemStateQueued, Text: spec.Text}}
					spec = dispatchSpec{QueueItemID: "q"}
				}
				dr, err := k.beginDispatchLocked(a, spec, k.clk.NowMs())
				a.mu.Unlock()
				if err != nil {
					t.Fatal(err)
				}
				check := func() {
					t.Helper()
					q, err := k.st.LoadQueueState("s")
					a.mu.Lock()
					defer a.mu.Unlock()
					if err != nil || !SlotFree(a.state) || ShouldScheduleDequeue(a.state) || !q.Paused || len(q.Items) != 1 || q.Items[0].Text != "preserve" || q.Items[0].State != model.QueueItemStateNeedsConfirm || source == "queued" && q.Items[0].ItemID != "q" {
						t.Fatal(err, q, a.state.Foreground)
					}
				}
				rt.sendErr = &model.DomainError{Code: model.ErrorCodeAgentUnavailable, Message: "EOF", AmbiguousDelivery: true}
				if first == "loss" {
					rt.onSend = func(driver.SendTurnReq) { k.IngestFact(lost); check() }
				}
				k.dispatchTurnEffect(a, dr)
				check()
				if first == "error" {
					k.IngestFact(lost)
					check()
				}
				if rt.sendCalls.Load() != 1 {
					t.Fatal("unexpected retry")
				}
			})
		}
	}
}
