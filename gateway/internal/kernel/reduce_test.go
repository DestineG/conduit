package kernel

import (
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestReducePhasePriorityV31(t *testing.T) {
	// #459 priority: BLOCKED > WAITING_APPROVAL > WAITING_INPUT > UNKNOWN > CANCELLING > STARTING > RUNNING > IDLE
	s := NewSessionState(model.SessionRecord{SessionID: "s1", AgentID: "codex", Kind: model.SessionKindUser})
	if DerivePhase(s) != model.SessionPhaseIdle {
		t.Fatalf("expected IDLE")
	}
	s.ChildrenBusy["child1"] = "architect"
	s.Phase = DerivePhase(s)
	if s.Phase != model.SessionPhaseRunning {
		t.Fatalf("expected RUNNING when ChildrenBusy > 0 (no RUNNING_BACKGROUND)")
	}
	row := BuildSessionRow(s)
	if row.PhaseLabel != "子代理运行中 (1)" || row.PhaseReason != "子代理 architect 工作中" {
		t.Fatalf("unexpected subagent row labels: label=%q reason=%q", row.PhaseLabel, row.PhaseReason)
	}
	s.Foreground = ForegroundSlot{Kind: FGDispatching}
	if DerivePhase(s) != model.SessionPhaseStarting {
		t.Fatalf("expected STARTING > RUNNING")
	}
	s.Foreground = ForegroundSlot{Kind: FGCancelling}
	if DerivePhase(s) != model.SessionPhaseCancelling {
		t.Fatalf("expected CANCELLING > STARTING")
	}
	s.Foreground = ForegroundSlot{Kind: FGUnknown}
	if DerivePhase(s) != model.SessionPhaseUnknown {
		t.Fatalf("expected UNKNOWN > CANCELLING")
	}
	s.PendingInputs["in1"] = model.PendingInput{RequestID: "in1", Summary: "choose", ReplyMode: model.InputReplyModeText, Source: model.InputSourceLiveRPC}
	if DerivePhase(s) != model.SessionPhaseWaitingInput {
		t.Fatalf("expected WAITING_INPUT > UNKNOWN")
	}
	s.PendingApprovals["ap1"] = model.Approval{ApprovalID: "ap1"}
	if DerivePhase(s) != model.SessionPhaseWaitingApproval {
		t.Fatalf("expected WAITING_APPROVAL > WAITING_INPUT")
	}
	s.RuntimeBlocked = true
	if DerivePhase(s) != model.SessionPhaseBlocked {
		t.Fatalf("expected BLOCKED > WAITING_APPROVAL")
	}
}

func TestForegroundSlotTransitionsTableDriven(t *testing.T) {
	// #459 §3: Table-driven verification of every single foreground slot transition!
	t.Run("None+Busy->Active(Observed)", func(t *testing.T) {
		s := NewSessionState(model.SessionRecord{SessionID: "agy:1", Kind: model.SessionKindUser})
		s.AttentionFlags = model.AttentionError
		Reduce(s, model.FactActivityObserved{
			FactMeta: model.FactMeta{SID: "agy:1", TsMs: 1000}, SourceQuality: model.ActivityQualitySnapshot,
			State: model.ActivityBusy, Reason: "桌面端运行中",
		}, 1000)
		if s.Foreground.Kind != FGActive || s.Foreground.Provenance != ProvenanceObserved || s.Phase != model.SessionPhaseRunning || s.AttentionFlags&model.AttentionError != 0 {
			t.Fatalf("unexpected state: fg=%+v phase=%v att=%v", s.Foreground, s.Phase, s.AttentionFlags)
		}
	})

	t.Run("Dispatching+Idle_NeverCompletesWithoutEvidence", func(t *testing.T) {
		s := NewSessionState(model.SessionRecord{SessionID: "agy:2", Kind: model.SessionKindUser})
		s.Foreground = ForegroundSlot{Kind: FGDispatching, Provenance: ProvenanceOurs, TurnID: "t1", StartedAtMs: 1000, DeadlineMs: 31000}
		s.Phase = DerivePhase(s)
		Reduce(s, model.FactActivityObserved{FactMeta: model.FactMeta{SID: "agy:2", TsMs: 2000}, SourceQuality: model.ActivityQualitySnapshot, State: model.ActivityIdle}, 2000)
		Reduce(s, model.FactActivityObserved{FactMeta: model.FactMeta{SID: "agy:2", TsMs: 4000}, SourceQuality: model.ActivityQualitySnapshot, State: model.ActivityIdle}, 4000)
		if s.Foreground.Kind != FGDispatching || s.Phase != model.SessionPhaseStarting {
			t.Fatalf("Dispatching + Idle MUST NOT prematurely complete! fg=%+v phase=%v", s.Foreground, s.Phase)
		}
	})

	t.Run("Dispatching+T2AgentOutput->Active(Ours)->2xIdle->Completed", func(t *testing.T) {
		s := NewSessionState(model.SessionRecord{SessionID: "agy:3", Kind: model.SessionKindUser, Capabilities: model.Capabilities{SendMessage: true}})
		s.Foreground = ForegroundSlot{Kind: FGDispatching, Provenance: ProvenanceOurs, TurnID: "t1", StartedAtMs: 1000, DeadlineMs: 31000, SendStarted: true}
		s.Queue.Items = []model.QueueItem{{ItemID: "q1", State: model.QueueItemStateQueued, Text: "next"}}
		// SystemNotice does NOT promote Dispatching
		Reduce(s, model.FactItemUpsert{FactMeta: model.FactMeta{SID: "agy:3", TsMs: 1100}, Item: model.Item{ItemID: "sys1", Kind: model.ItemKindSystemNotice, Text: "info"}}, 1100)
		if s.Foreground.Kind != FGDispatching {
			t.Fatalf("SystemNotice must not promote Dispatching")
		}
		// T2 Markdown promotes Dispatching -> Active(Ours)
		Reduce(s, model.FactItemUpsert{FactMeta: model.FactMeta{SID: "agy:3", TsMs: 1500}, Item: model.Item{ItemID: "m1", Kind: model.ItemKindMarkdown, Text: "OK", StartedAtMs: 1500}}, 1500)
		if s.Foreground.Kind != FGActive || s.Foreground.Provenance != ProvenanceOurs || !s.Foreground.HasEvidenceAfterDispatch {
			t.Fatalf("expected Active(Ours) after T2 Markdown, got %+v", s.Foreground)
		}
		// 1st Snapshot Idle -> still Active
		Reduce(s, model.FactActivityObserved{FactMeta: model.FactMeta{SID: "agy:3", TsMs: 3000}, SourceQuality: model.ActivityQualitySnapshot, State: model.ActivityIdle}, 3000)
		if s.Foreground.Kind != FGActive {
			t.Fatalf("expected 1st snapshot Idle to stay Active (2-check hysteresis)")
		}
		// 2nd Snapshot Idle -> None + completed + TurnDone + dequeue after 2000ms settle
		res := Reduce(s, model.FactActivityObserved{FactMeta: model.FactMeta{SID: "agy:3", TsMs: 5000}, SourceQuality: model.ActivityQualitySnapshot, State: model.ActivityIdle}, 5000)
		if s.Foreground.Kind != FGNone || s.Phase != model.SessionPhaseIdle || res.Notification == nil || res.Notification.Kind != model.NotificationKindTurnDone {
			t.Fatalf("expected completed/IDLE/TurnDone after 2nd Idle, got fg=%+v notif=%+v", s.Foreground, res.Notification)
		}
		if DequeuePredicate(s, 6999) || !DequeuePredicate(s, 7000) {
			t.Fatalf("expected 2000ms settle window for snapshot driver")
		}
	})

	t.Run("DispatchingTimeout->NEEDS_CONFIRM+Error+Paused", func(t *testing.T) {
		s := NewSessionState(model.SessionRecord{SessionID: "codex:t1", Capabilities: model.Capabilities{TurnLifecycleEvents: true}})
		s.Queue.Items = []model.QueueItem{{ItemID: "q1", State: model.QueueItemStateDispatching, Text: "hi"}}
		s.Foreground = ForegroundSlot{Kind: FGDispatching, Provenance: ProvenanceOurs, TurnID: "t1", QueueItemID: "q1", StartedAtMs: 1000, DeadlineMs: 16000}
		CheckStartingTimeout(s, 16001)
		if s.Foreground.Kind != FGNone || s.Queue.Items[0].State != model.QueueItemStateNeedsConfirm || !s.Queue.Paused || s.AttentionFlags&model.AttentionError == 0 {
			t.Fatalf("CheckStartingTimeout failed: fg=%+v q=%+v att=%v", s.Foreground, s.Queue, s.AttentionFlags)
		}
	})

	t.Run("Cancelling+Idle->Cancelled_NoNotif_And_10sTimeoutRestoresActive", func(t *testing.T) {
		s := NewSessionState(model.SessionRecord{SessionID: "agy:c1", Kind: model.SessionKindUser})
		s.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceOurs, TurnID: "t1", StartedAtMs: 1000}
		BeginCancel(s, 2000)
		if s.Foreground.Kind != FGCancelling || s.Phase != model.SessionPhaseCancelling {
			t.Fatalf("expected FGCancelling, got %+v", s.Foreground)
		}
		res := Reduce(s, model.FactActivityObserved{FactMeta: model.FactMeta{SID: "agy:c1", TsMs: 3000}, SourceQuality: model.ActivityQualitySnapshot, State: model.ActivityIdle}, 3000)
		if s.Foreground.Kind != FGNone || res.Notification != nil {
			t.Fatalf("expected cancelled with NO TurnDone notification, got fg=%+v notif=%+v", s.Foreground, res.Notification)
		}

		// 10s Cancelling timeout restores Active + SystemNotice
		s2 := NewSessionState(model.SessionRecord{SessionID: "agy:c2", Kind: model.SessionKindUser})
		s2.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceOurs, TurnID: "t2", StartedAtMs: 1000}
		BeginCancel(s2, 2000)
		CheckCancellingTimeout(s2, 12000)
		if s2.Foreground.Kind != FGActive || s2.Phase != model.SessionPhaseRunning || len(s2.Items) != 1 {
			t.Fatalf("expected 10s cancel timeout to restore Active + notice, got fg=%+v items=%d", s2.Foreground, len(s2.Items))
		}
	})

	t.Run("UnknownSavesAndRestoresOursAndFreezesDequeue", func(t *testing.T) {
		s := NewSessionState(model.SessionRecord{SessionID: "agy:u1", Kind: model.SessionKindUser, Capabilities: model.Capabilities{SendMessage: true}})
		s.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceOurs, TurnID: "t1", QueueItemID: "q0", Dispatched: true, StartedAtMs: 1000}
		s.Queue.Items = []model.QueueItem{{ItemID: "q1", State: model.QueueItemStateQueued, Text: "queued"}}
		// Unknown on busy session -> FGUnknown, no completion, no notification, dequeue frozen
		resU := Reduce(s, model.FactActivityObserved{FactMeta: model.FactMeta{SID: "agy:u1", TsMs: 2000}, State: model.ActivityUnknown, Reason: "桌面端未连接"}, 2000)
		if s.Foreground.Kind != FGUnknown || s.Phase != model.SessionPhaseUnknown || resU.Notification != nil || ShouldScheduleDequeue(s) {
			t.Fatalf("expected FGUnknown with frozen dequeue and no notif, got fg=%+v phase=%v", s.Foreground, s.Phase)
		}
		// Recovery with 2x Idle restores saved Ours turn and completes cleanly!
		Reduce(s, model.FactActivityObserved{FactMeta: model.FactMeta{SID: "agy:u1", TsMs: 4000}, SourceQuality: model.ActivityQualitySnapshot, State: model.ActivityIdle}, 4000)
		if s.Foreground.Kind != FGActive || s.Foreground.TurnID != "t1" {
			t.Fatalf("expected 1st recovery Idle to restore saved t1 and wait for 2nd Idle, got %+v", s.Foreground)
		}
		Reduce(s, model.FactActivityObserved{FactMeta: model.FactMeta{SID: "agy:u1", TsMs: 6000}, SourceQuality: model.ActivityQualitySnapshot, State: model.ActivityIdle}, 6000)
		if s.Foreground.Kind != FGNone || s.DriverUnhealthy || !ShouldScheduleDequeue(s) {
			t.Fatalf("expected recovery completion and dequeue enabled, got fg=%+v unhealthy=%v", s.Foreground, s.DriverUnhealthy)
		}
	})

	t.Run("UnknownOnIdleStaysIdleButFreezesDequeue", func(t *testing.T) {
		s := NewSessionState(model.SessionRecord{SessionID: "agy:u2", Kind: model.SessionKindUser})
		s.Queue.Items = []model.QueueItem{{ItemID: "q1", State: model.QueueItemStateQueued, Text: "wait"}}
		Reduce(s, model.FactActivityObserved{FactMeta: model.FactMeta{SID: "agy:u2", TsMs: 1000}, State: model.ActivityUnknown}, 1000)
		if s.Phase != model.SessionPhaseIdle || !s.DriverUnhealthy || ShouldScheduleDequeue(s) {
			t.Fatalf("expected IDLE + DriverUnhealthy=true + frozen dequeue, got phase=%v unhealthy=%v", s.Phase, s.DriverUnhealthy)
		}
	})

	t.Run("RuntimeLostFailsOursOnlyNotObserved", func(t *testing.T) {
		sOurs := NewSessionState(model.SessionRecord{SessionID: "codex:o1", Kind: model.SessionKindUser})
		sOurs.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceOurs, TurnID: "t1", Dispatched: true}
		Reduce(sOurs, model.FactRuntimeLost{Reason: "crashed", FactMeta: model.FactMeta{AgentID: "codex", SourceID: "codex/default"}}, 2000)
		if sOurs.Foreground.Kind != FGNone || sOurs.AttentionFlags&model.AttentionError == 0 {
			t.Fatalf("expected RuntimeLost to fail Active(Ours)")
		}

		sObs := NewSessionState(model.SessionRecord{SessionID: "codex:o2", Kind: model.SessionKindUser})
		sObs.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceObserved, StartedAtMs: 1000}
		Reduce(sObs, model.FactRuntimeLost{Reason: "crashed", FactMeta: model.FactMeta{AgentID: "codex", SourceID: "codex/default"}}, 2000)
		if sObs.Foreground.Kind != FGActive || sObs.Foreground.Provenance != ProvenanceObserved {
			t.Fatalf("RuntimeLost MUST NOT touch Active(Observed) from desktop rollout!")
		}
	})

	t.Run("ActionMaskCodexObservedNoInterruptNoSteer", func(t *testing.T) {
		codexCaps := model.Capabilities{
			SendMessage: true, Steer: true, Interrupt: model.InterruptCapabilityGracefulRPC, TurnLifecycleEvents: true,
		}
		s := NewSessionState(model.SessionRecord{SessionID: "codex:m1", Capabilities: codexCaps})
		s.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceObserved}
		mask := ComputeActionMask(s)
		if mask&uint32(model.ActionInterrupt) != 0 || mask&uint32(model.ActionSteer) != 0 || mask&uint32(model.ActionSendNow) != 0 {
			t.Fatalf("Codex Active(Observed) MUST have ActionMask==0 (no interrupt/steer/sendNow), got %d", mask)
		}
		s.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceOurs}
		mask2 := ComputeActionMask(s)
		if mask2&uint32(model.ActionInterrupt) == 0 || mask2&uint32(model.ActionSteer) == 0 {
			t.Fatalf("Codex Active(Ours) MUST have Interrupt|Steer, got %d", mask2)
		}
	})

	t.Run("NoEvidenceTimeoutTransitionsToUnknownNotIdle", func(t *testing.T) {
		// #466 P1-1: Stale FGActive with no evidence >20m MUST transition to FGUnknown("状态丢失"),
		// NEVER fabricate completion, NEVER notify, and NEVER dequeue!
		s := NewSessionState(model.SessionRecord{SessionID: "agy:stale1", Kind: model.SessionKindUser})
		s.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceObserved, StartedAtMs: 1000, LastEvidenceMs: 1000}
		s.Queue.Items = []model.QueueItem{{ItemID: "q1", State: model.QueueItemStateQueued, Text: "next"}}
		var initRes ReduceResult
		updatePhase(s, 1000, &initRes)

		res := CheckExternalTurnNoEvidenceTimeout(s, 1000+25*60*1000)
		row := BuildSessionRow(s)
		if !res.DirectoryDirty || s.Foreground.Kind != FGUnknown || s.Phase != model.SessionPhaseUnknown || s.Foreground.Reason != "状态丢失" || row.PhaseReason != "状态丢失" {
			t.Fatalf("expected FGUnknown(状态丢失), got fg=%+v phase=%v rowReason=%q", s.Foreground, s.Phase, row.PhaseReason)
		}
		if res.Notification != nil || ShouldScheduleDequeue(s) {
			t.Fatalf("no-evidence timeout MUST NOT notify or schedule dequeue!")
		}
	})
}

func TestDraftCASMergeAndClearRule(t *testing.T) {
	cur := model.SessionDraft{SessionID: "s1", Text: "hello", Rev: 2, UpdatedByDevice: "devA"}
	merged, wasMerged := MergeDraftCAS(cur, "world", nil, 1, "devB", 1000)
	if !wasMerged || merged.Text != "hello\n---\nworld" {
		t.Fatalf("expected CAS merge, got merged=%v text=%q", wasMerged, merged.Text)
	}
	if _, cleared := ClearDraftOnSubmit(merged, true, 1, "devA", "", 2000); cleared {
		t.Fatalf("expected mismatched rev NOT to clear draft")
	}
	if _, cleared := ClearDraftOnSubmit(merged, true, 3, "devA", "", 2100); !cleared {
		t.Fatalf("expected matching rev to clear draft")
	}
}

func TestReduceUserMessageAbsorptionAndAttentionErrorSelfHeal(t *testing.T) {
	s := NewSessionState(model.SessionRecord{SessionID: "agy:dup1", AgentID: "antigravity"})
	Reduce(s, model.FactItemUpsert{
		FactMeta: model.FactMeta{SID: "agy:dup1", TsMs: 2000},
		Item:     model.Item{ItemID: "usr_1", Kind: model.ItemKindUserMessage, Status: model.ItemStatusCompleted, Text: "继续", StartedAtMs: 2000},
	}, 2000)
	Reduce(s, model.FactItemUpsert{
		FactMeta: model.FactMeta{SID: "agy:dup1", TsMs: 2500},
		Item:     model.Item{ItemID: "conv-L1", Kind: model.ItemKindUserMessage, Status: model.ItemStatusCompleted, Text: "继续", StartedAtMs: 2500},
	}, 2500)
	if len(s.Items) != 1 || s.Items[0].ItemID != "usr_1" {
		t.Fatalf("expected 1 absorbed user item usr_1, got %d", len(s.Items))
	}
	Reduce(s, model.FactItemUpsert{
		FactMeta: model.FactMeta{SID: "agy:dup1", TsMs: 3000},
		Item:     model.Item{ItemID: "conv-L2", Kind: model.ItemKindUserMessage, Status: model.ItemStatusCompleted, Text: "继续", StartedAtMs: 3000},
	}, 3000)
	if len(s.Items) != 2 {
		t.Fatalf("expected 2nd identical user message NOT swallowed, got %d", len(s.Items))
	}
}

func TestV315RetryNoticeMergeAndLifecycle(t *testing.T) {
	// 1. Consecutive FactAttemptFailed (attempt 1 -> 2 -> 3, maxAttempts=0) merge in-place into one RetryNotice
	s := NewSessionState(model.SessionRecord{SessionID: "agy:r1", AgentID: "antigravity"})
	Reduce(s, model.FactAttemptFailed{
		FactMeta: model.FactMeta{SID: "agy:r1", TsMs: 1000}, ItemID: "conv-L1", Attempt: 1, MaxAttempts: 0, ErrorMessage: "API error (attempt 1)",
	}, 1000)
	Reduce(s, model.FactAttemptFailed{
		FactMeta: model.FactMeta{SID: "agy:r1", TsMs: 2000}, ItemID: "conv-L2", Attempt: 2, MaxAttempts: 0, ErrorMessage: "API error (attempt 2)",
	}, 2000)
	res3 := Reduce(s, model.FactAttemptFailed{
		FactMeta: model.FactMeta{SID: "agy:r1", TsMs: 3000}, ItemID: "conv-L3", Attempt: 3, MaxAttempts: 0, ErrorMessage: "API error (attempt 3)",
	}, 3000)

	if len(s.Items) != 1 {
		t.Fatalf("expected 3 consecutive retries merged into 1 item, got %d", len(s.Items))
	}
	it := s.Items[0]
	if it.ItemID != "conv-L1" || it.Status != model.ItemStatusInProgress || it.RetryInfo == nil ||
		it.RetryInfo.RetryingAttempt != 3 || it.RetryInfo.MaxAttempts != 0 || !it.RetryInfo.IsRetrying {
		t.Fatalf("unexpected merged retry item: %+v (ri=%+v)", it, it.RetryInfo)
	}
	if it.Text != "正在自动重试（第 3 次）..." {
		t.Fatalf("expected no-max retry text, got %q", it.Text)
	}
	if len(res3.Events) != 1 || res3.Events[0].ItemID != "conv-L1" {
		t.Fatalf("expected EventItemUpsert targeting original ItemID conv-L1, got %+v", res3.Events)
	}

	// 2. Subsequent agent output (Markdown) resolves active retry notice to Completed + RecoveredAttempts=3
	resOk := Reduce(s, model.FactItemUpsert{
		FactMeta: model.FactMeta{SID: "agy:r1", TsMs: 4000},
		Item:     model.Item{ItemID: "conv-L4", Kind: model.ItemKindMarkdown, Status: model.ItemStatusCompleted, Text: "Recovered!"},
	}, 4000)
	it = s.Items[0]
	if it.Status != model.ItemStatusCompleted || it.RetryInfo.IsRetrying || it.RetryInfo.RecoveredAttempts != 3 || it.Text != "已自动重试恢复（3 次）" {
		t.Fatalf("expected recovered retry item, got %+v (ri=%+v)", it, it.RetryInfo)
	}
	if len(resOk.Events) != 2 || resOk.Events[0].ItemID != "conv-L1" || resOk.Events[1].ItemID != "conv-L4" {
		t.Fatalf("expected retry resolution event followed by markdown event, got %+v", resOk.Events)
	}

	// 3. New retry followed by terminal turn failure marks Failed (IsRetrying=false)
	s.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceOurs, TurnID: "t1", StartedAtMs: 5000}
	Reduce(s, model.FactAttemptFailed{
		FactMeta: model.FactMeta{SID: "agy:r1", TsMs: 5100}, ItemID: "conv-L5", Attempt: 1, MaxAttempts: 5, ErrorMessage: "API error (attempt 1/5)",
	}, 5100)
	if s.Items[len(s.Items)-1].Text != "正在自动重试 (1/5)..." {
		t.Fatalf("expected with-max retry text, got %q", s.Items[len(s.Items)-1].Text)
	}
	Reduce(s, model.FactTurnCompleted{
		FactMeta: model.FactMeta{SID: "agy:r1", TsMs: 5200}, TurnID: "t1", Outcome: "failed", ErrorMessage: "fatal",
	}, 5200)
	failedIt := s.Items[len(s.Items)-1]
	if failedIt.Status != model.ItemStatusFailed || failedIt.RetryInfo.IsRetrying || failedIt.RetryInfo.RecoveredAttempts != 0 {
		t.Fatalf("expected failed retry item after TurnCompleted(failed), got %+v (ri=%+v)", failedIt, failedIt.RetryInfo)
	}

	// 4. New retry followed by ActivityIdle (while FGNone) resolves as Completed
	Reduce(s, model.FactAttemptFailed{
		FactMeta: model.FactMeta{SID: "agy:r1", TsMs: 6000}, ItemID: "conv-L6", Attempt: 1, MaxAttempts: 0, ErrorMessage: "API error (attempt 1)",
	}, 6000)
	Reduce(s, model.FactActivityObserved{
		FactMeta: model.FactMeta{SID: "agy:r1", TsMs: 6100}, State: model.ActivityIdle, SourceQuality: model.ActivityQualitySnapshot,
	}, 6100)
	idleIt := s.Items[len(s.Items)-1]
	if idleIt.Status != model.ItemStatusCompleted || idleIt.RetryInfo.IsRetrying || idleIt.RetryInfo.RecoveredAttempts != 1 {
		t.Fatalf("expected retry resolved on ActivityIdle, got %+v (ri=%+v)", idleIt, idleIt.RetryInfo)
	}
}
