package kernel

import (
	"strings"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestReducePhasePriorityAndWaitingInput(t *testing.T) {
	s := NewSessionState(model.SessionRecord{SessionID: "codex:t1", AgentID: "codex", AccountID: "codex/default"})
	if DerivePhase(s) != model.SessionPhaseIdle {
		t.Fatalf("initial phase = %v, want IDLE", DerivePhase(s))
	}

	// Background run -> RUNNING_BACKGROUND
	Reduce(s, model.FactRunHeartbeat{
		FactMeta: model.FactMeta{SID: "codex:t1", TsMs: 1000},
		RunID:    "bg1",
		Kind:     model.RunKindSwarmMember,
		Source:   model.RunSourcePush,
	}, 1000)
	if s.Phase != model.SessionPhaseRunningBackground {
		t.Fatalf("got %v, want RUNNING_BACKGROUND", s.Phase)
	}

	// Active turn -> RUNNING
	Reduce(s, model.FactTurnStarted{
		FactMeta: model.FactMeta{SID: "codex:t1", TsMs: 1100},
		TurnID:   "turn1",
	}, 1100)
	if s.Phase != model.SessionPhaseRunning {
		t.Fatalf("got %v, want RUNNING", s.Phase)
	}

	// InputRequested -> WAITING_INPUT
	Reduce(s, model.FactInputRequested{
		FactMeta:  model.FactMeta{SID: "codex:t1", TsMs: 1200},
		RequestID: "inp1",
		Prompt:    "Choose option",
	}, 1200)
	if s.Phase != model.SessionPhaseWaitingInput {
		t.Fatalf("got %v, want WAITING_INPUT", s.Phase)
	}

	// ApprovalRequested -> WAITING_APPROVAL beats WAITING_INPUT
	Reduce(s, model.FactApprovalRequested{
		FactMeta: model.FactMeta{SID: "codex:t1", TsMs: 1300},
		Approval: model.Approval{ApprovalID: "ap1", SessionID: "codex:t1", State: model.ApprovalStatePending},
	}, 1300)
	if s.Phase != model.SessionPhaseWaitingApproval {
		t.Fatalf("got %v, want WAITING_APPROVAL", s.Phase)
	}

	// AccountBlocked -> BLOCKED beats everything
	s.AccountBlocked = true
	if DerivePhase(s) != model.SessionPhaseBlocked {
		t.Fatalf("got %v, want BLOCKED", DerivePhase(s))
	}
}

func TestReduceSnapshotHysteresisAndLease(t *testing.T) {
	s := NewSessionState(model.SessionRecord{SessionID: "antigravity:c1", AgentID: "antigravity"})
	Reduce(s, model.FactRunHeartbeat{
		FactMeta: model.FactMeta{SID: "antigravity:c1", TsMs: 1000},
		RunID:    "antigravity:c1:ext-turn",
		Kind:     model.RunKindExternalTurn,
		Source:   model.RunSourceSnapshot,
		LeaseMs:  25_000,
	}, 1000)
	if s.Phase != model.SessionPhaseRunning {
		t.Fatalf("expected RUNNING, got %v", s.Phase)
	}

	// 1st SNAPSHOT close -> must stay RUNNING (2-check hysteresis!)
	Reduce(s, model.FactRunClosed{
		FactMeta: model.FactMeta{SID: "antigravity:c1", TsMs: 6000},
		RunID:    "antigravity:c1:ext-turn",
		Source:   model.RunSourceSnapshot,
	}, 6000)
	if s.Phase != model.SessionPhaseRunning {
		t.Fatalf("expected RUNNING after 1st SNAPSHOT close (hysteresis), got %v", s.Phase)
	}

	// 2nd consecutive SNAPSHOT close -> transitions to IDLE!
	Reduce(s, model.FactRunClosed{
		FactMeta: model.FactMeta{SID: "antigravity:c1", TsMs: 11000},
		RunID:    "antigravity:c1:ext-turn",
		Source:   model.RunSourceSnapshot,
	}, 11000)
	if s.Phase != model.SessionPhaseIdle {
		t.Fatalf("expected IDLE after 2nd SNAPSHOT close, got %v", s.Phase)
	}

	// Lease expiry test
	Reduce(s, model.FactRunHeartbeat{
		FactMeta: model.FactMeta{SID: "antigravity:c1", TsMs: 20000},
		RunID:    "antigravity:c1:ext-turn",
		Kind:     model.RunKindExternalTurn,
		Source:   model.RunSourceSnapshot,
		LeaseMs:  25_000,
	}, 20000)
	ReapExpiredRuns(s, 45001)
	if s.Phase != model.SessionPhaseIdle {
		t.Fatalf("expected IDLE after 25s lease expiry, got %v", s.Phase)
	}
}

func TestReduceErrorIsOrthogonalAndDequeuePredicate(t *testing.T) {
	s := NewSessionState(model.SessionRecord{SessionID: "codex:t2", AgentID: "codex"})
	s.Queue.Items = []model.QueueItem{{ItemID: "q1", State: model.QueueItemStateQueued, Text: "follow up"}}

	Reduce(s, model.FactTurnStarted{FactMeta: model.FactMeta{SID: "codex:t2", TsMs: 1000}, TurnID: "t1"}, 1000)
	Reduce(s, model.FactTurnCompleted{
		FactMeta:     model.FactMeta{SID: "codex:t2", TsMs: 2000},
		TurnID:       "t1",
		Outcome:      "failed",
		ErrorMessage: "tool failed",
	}, 2000)

	// ERROR is orthogonal AttentionFlag, NOT a Phase -> Phase is IDLE, Queue is paused!
	if s.Phase != model.SessionPhaseIdle {
		t.Fatalf("expected IDLE after failed turn, got %v", s.Phase)
	}
	if s.AttentionFlags&model.AttentionError == 0 {
		t.Fatalf("expected AttentionError bit set")
	}
	if !s.Queue.Paused {
		t.Fatalf("expected queue auto-paused on turn failure")
	}
	if DequeuePredicate(s, 3000) {
		t.Fatalf("must not dequeue while paused")
	}

	// Unpause -> still waits for 800ms settle window (2000 + 800 = 2800)
	s.Queue.Paused = false
	if DequeuePredicate(s, 2500) {
		t.Fatalf("must not dequeue before 800ms settle window")
	}
	if !DequeuePredicate(s, 2800) {
		t.Fatalf("expected DequeuePredicate true at 2800ms")
	}
}

func TestReduceRetryConvergenceAndItemDeltaZeroDirWrite(t *testing.T) {
	s := NewSessionState(model.SessionRecord{SessionID: "antigravity:c2"})
	Reduce(s, model.FactAttemptFailed{
		FactMeta:     model.FactMeta{SID: "antigravity:c2", TsMs: 1000},
		TurnID:       "t1",
		StepID:       "st1",
		ItemID:       "it1",
		Attempt:      1,
		MaxAttempts:  3,
		ErrorMessage: "API error (attempt 1/3)",
	}, 1000)
	if len(s.Items) != 1 || s.Items[0].RetryInfo == nil || !s.Items[0].RetryInfo.IsRetrying {
		t.Fatalf("expected retrying item, got %+v", s.Items)
	}

	// Delta arrives -> marks retry recovered AND DirectoryDirty MUST be false (D10)!
	res := Reduce(s, model.FactItemDelta{
		FactMeta:  model.FactMeta{SID: "antigravity:c2", TsMs: 1500},
		TurnID:    "t1",
		ItemID:    "it1",
		Kind:      model.ItemKindMarkdown,
		TextDelta: "hello",
	}, 1500)
	if res.DirectoryDirty {
		t.Fatalf("D10 violation: ItemDelta MUST NOT mark DirectoryDirty")
	}
	if s.Items[0].RetryInfo.IsRetrying || s.Items[0].RetryInfo.RecoveredAttempts != 1 {
		t.Fatalf("expected retry recovered, got %+v", s.Items[0].RetryInfo)
	}
}

func TestDraftCASMergeAndClearRule(t *testing.T) {
	cur := model.SessionDraft{
		SessionID:   "s1",
		Text:        "from phone",
		Attachments: []model.AttachmentRef{{BlobID: "b1"}},
		Rev:         3,
	}
	// Stale baseRev -> non-destructive merge!
	merged, wasMerged := MergeDraftCAS(cur, "from tablet", []model.AttachmentRef{{BlobID: "b2"}}, 2, "dev2", 1000)
	if !wasMerged || merged.Rev != 4 {
		t.Fatalf("expected merged rev=4, got merged=%v rev=%d", wasMerged, merged.Rev)
	}
	if !strings.Contains(merged.Text, "from phone") || !strings.Contains(merged.Text, "from tablet") || len(merged.Attachments) != 2 {
		t.Fatalf("unexpected merged draft: %+v", merged)
	}

	// #363 #5: ClearDraftOnSubmit with mismatched rev keeps draft!
	kept, cleared := ClearDraftOnSubmit(merged, true, 3, "dev1", 2000)
	if cleared || kept.Rev != 4 || kept.Text != merged.Text {
		t.Fatalf("expected rev mismatch to preserve draft, got cleared=%v draft=%+v", cleared, kept)
	}
	// Matching rev clears draft!
	emptied, cleared := ClearDraftOnSubmit(merged, true, 4, "dev1", 2100)
	if !cleared || emptied.Text != "" || emptied.Rev != 5 {
		t.Fatalf("expected matching rev to clear draft, got cleared=%v draft=%+v", cleared, emptied)
	}

	// #373 P1-7: Same-device pipelined update with stale baseRev MUST overwrite directly (no self-conflict merge)!
	sameDev, wasMerged2 := MergeDraftCAS(model.SessionDraft{
		SessionID: "s1", Text: "abc", Rev: 5, UpdatedByDevice: "dev1",
	}, "abcd", nil, 4, "dev1", 2200)
	if wasMerged2 || sameDev.Text != "abcd" {
		t.Fatalf("expected same-device overwrite without merge, got merged=%v text=%q", wasMerged2, sameDev.Text)
	}
}

func TestReduceAGYExternalTurnCompletesActiveTurnAndDequeues(t *testing.T) {
	// #373 P0-1: AGY driver has TurnLifecycleEvents=false.
	s := NewSessionState(model.SessionRecord{
		SessionID:    "antigravity:c1",
		AgentID:      "antigravity",
		Kind:         model.SessionKindUser,
		Capabilities: model.Capabilities{TurnLifecycleEvents: false},
	})
	s.ActiveTurn = &ActiveTurn{
		TurnID:             "trn1",
		Starting:           true,
		StartedAtMs:        1000,
		StartingDeadlineMs: 31000,
	}
	s.Queue.Items = []model.QueueItem{{ItemID: "q1", State: model.QueueItemStateQueued, Text: "next"}}
	s.Phase = DerivePhase(s)
	if s.Phase != model.SessionPhaseStarting {
		t.Fatalf("expected STARTING, got %v", s.Phase)
	}

	// ext-turn heartbeat transitions STARTING -> RUNNING
	Reduce(s, model.FactRunHeartbeat{
		FactMeta: model.FactMeta{SID: "antigravity:c1", TsMs: 2000},
		RunID:    "antigravity:c1:ext-turn",
		Kind:     model.RunKindExternalTurn,
		Source:   model.RunSourceSnapshot,
		LeaseMs:  25000,
	}, 2000)
	if s.Phase != model.SessionPhaseRunning || s.ActiveTurn.Starting {
		t.Fatalf("expected RUNNING with Starting=false, got phase=%v starting=%v", s.Phase, s.ActiveTurn.Starting)
	}

	// 2x ext-turn close synthesizes TurnCompleted -> IDLE -> ShouldScheduleDequeue == true!
	Reduce(s, model.FactRunClosed{FactMeta: model.FactMeta{SID: "antigravity:c1", TsMs: 5000}, RunID: "antigravity:c1:ext-turn", Source: model.RunSourceSnapshot}, 5000)
	res := Reduce(s, model.FactRunClosed{FactMeta: model.FactMeta{SID: "antigravity:c1", TsMs: 8000}, RunID: "antigravity:c1:ext-turn", Source: model.RunSourceSnapshot}, 8000)
	if s.Phase != model.SessionPhaseIdle || s.ActiveTurn != nil {
		t.Fatalf("expected IDLE and ActiveTurn cleared, got phase=%v at=%+v", s.Phase, s.ActiveTurn)
	}
	if !ShouldScheduleDequeue(s) || !DequeuePredicate(s, 8800) {
		t.Fatalf("expected dequeue ready after ext-turn close + 800ms settle")
	}
	if res.Notification == nil || res.Notification.Kind != model.NotificationKindTurnDone {
		t.Fatalf("expected TurnDone notification on USER session, got %+v", res.Notification)
	}
}

func TestReduceStartingDeadlineSubagentDequeueDispatchFailureAndStaleTurn(t *testing.T) {
	// 1. #373 P0-2: Starting timeout marks queued item NEEDS_CONFIRM + AttentionError + Paused
	s1 := NewSessionState(model.SessionRecord{SessionID: "codex:t1", Capabilities: model.Capabilities{TurnLifecycleEvents: true}})
	s1.Queue.Items = []model.QueueItem{{ItemID: "q1", State: model.QueueItemStateDispatching, Text: "hi"}}
	s1.ActiveTurn = &ActiveTurn{TurnID: "trn1", QueueItemID: "q1", Starting: true, StartedAtMs: 1000, StartingDeadlineMs: 16000}
	CheckStartingTimeout(s1, 16001)
	if s1.ActiveTurn != nil || s1.Queue.Items[0].State != model.QueueItemStateNeedsConfirm || !s1.Queue.Paused || s1.AttentionFlags&model.AttentionError == 0 {
		t.Fatalf("CheckStartingTimeout failed: at=%v q=%+v att=%v", s1.ActiveTurn, s1.Queue, s1.AttentionFlags)
	}

	// 2. #373 P0-3: Subagent run closing -> RUNNING_BACKGROUND -> IDLE -> ShouldScheduleDequeue == true!
	s2 := NewSessionState(model.SessionRecord{SessionID: "antigravity:c2", Kind: model.SessionKindSubagent})
	s2.Queue.Items = []model.QueueItem{{ItemID: "q1", State: model.QueueItemStateQueued, Text: "after subagent"}}
	Reduce(s2, model.FactRunHeartbeat{FactMeta: model.FactMeta{SID: "antigravity:c2", TsMs: 1000}, RunID: "swarm:w1", Kind: model.RunKindSwarmMember, Source: model.RunSourcePush}, 1000)
	if s2.Phase != model.SessionPhaseRunningBackground || ShouldScheduleDequeue(s2) {
		t.Fatalf("expected RUNNING_BACKGROUND and no dequeue")
	}
	Reduce(s2, model.FactRunClosed{FactMeta: model.FactMeta{SID: "antigravity:c2", TsMs: 2000}, RunID: "swarm:w1", Source: model.RunSourcePush}, 2000)
	if s2.Phase != model.SessionPhaseIdle || !ShouldScheduleDequeue(s2) {
		t.Fatalf("expected IDLE + ShouldScheduleDequeue after subagent closes")
	}

	// 3. #373 P1-4: Dispatch failure (Dispatched==false) MUST keep queue item at head as QUEUED (never delete!)
	s3 := NewSessionState(model.SessionRecord{SessionID: "codex:t3"})
	s3.Queue.Items = []model.QueueItem{{ItemID: "q1", State: model.QueueItemStateDispatching, Text: "important"}}
	s3.ActiveTurn = &ActiveTurn{TurnID: "trn3", QueueItemID: "q1", Starting: true, Dispatched: false}
	Reduce(s3, model.FactTurnCompleted{FactMeta: model.FactMeta{SID: "codex:t3", TsMs: 3000}, TurnID: "trn3", Outcome: "failed", ErrorMessage: "rpc err"}, 3000)
	if len(s3.Queue.Items) != 1 || s3.Queue.Items[0].State != model.QueueItemStateQueued || !s3.Queue.Paused {
		t.Fatalf("expected failed dispatch to restore item to QUEUED at head and pause queue, got %+v", s3.Queue)
	}

	// 4. #373 P1-5: Stale cancelled TurnCompleted from old turn MUST NOT clear new ActiveTurn!
	s4 := NewSessionState(model.SessionRecord{SessionID: "codex:t4"})
	s4.ActiveTurn = &ActiveTurn{TurnID: "trn_new", NativeTurnID: "nt_new", Starting: false, Dispatched: true}
	s4.Phase = DerivePhase(s4)
	Reduce(s4, model.FactTurnCompleted{FactMeta: model.FactMeta{SID: "codex:t4", TsMs: 4000}, TurnID: "trn_old", NativeTurnID: "nt_old", Outcome: "cancelled"}, 4000)
	if s4.ActiveTurn == nil || s4.ActiveTurn.TurnID != "trn_new" || s4.Phase != model.SessionPhaseRunning {
		t.Fatalf("stale TurnCompleted cleared new ActiveTurn! at=%+v phase=%v", s4.ActiveTurn, s4.Phase)
	}

	// 5. #373 P2: Subagent TurnCompleted(completed) does NOT emit TurnDone notification
	s5 := NewSessionState(model.SessionRecord{SessionID: "antigravity:sub1", Kind: model.SessionKindSubagent})
	s5.ActiveTurn = &ActiveTurn{TurnID: "trn5", Dispatched: true}
	res5 := Reduce(s5, model.FactTurnCompleted{FactMeta: model.FactMeta{SID: "antigravity:sub1", TsMs: 5000}, TurnID: "trn5", Outcome: "completed"}, 5000)
	if res5.Notification != nil {
		t.Fatalf("expected no TurnDone notification for SUBAGENT session, got %+v", res5.Notification)
	}
}

func TestReduceAGYFastReplyWithoutHeartbeatAndInterruptOldRunGuard(t *testing.T) {
	// 1. #377 #1: Fast AGY reply with NO RUNNING heartbeat — only transcript item, then 2x IDLE -> completed (not timeout!)
	s1 := NewSessionState(model.SessionRecord{
		SessionID:    "antigravity:fast1",
		AgentID:      "antigravity",
		Kind:         model.SessionKindUser,
		Capabilities: model.Capabilities{TurnLifecycleEvents: false},
	})
	s1.ActiveTurn = &ActiveTurn{TurnID: "trn_fast", Starting: true, StartedAtMs: 1000, StartingDeadlineMs: 31000}
	s1.Phase = DerivePhase(s1)

	// Non-user transcript item arrives at 1500ms -> marks Starting=false, ExtObserved=true!
	Reduce(s1, model.FactItemUpsert{
		FactMeta: model.FactMeta{SID: "antigravity:fast1", TsMs: 1500},
		Item:     model.Item{ItemID: "it1", Kind: model.ItemKindMarkdown, Status: model.ItemStatusCompleted, Text: "Quick answer"},
	}, 1500)
	if s1.ActiveTurn.Starting || !s1.ActiveTurn.ExtObserved || s1.Phase != model.SessionPhaseRunning {
		t.Fatalf("expected Starting=false, ExtObserved=true, RUNNING; got at=%+v phase=%v", s1.ActiveTurn, s1.Phase)
	}

	// 1st IDLE snapshot -> stays RUNNING (hysteresis on ActiveTurn.IdleCloseCount)
	Reduce(s1, model.FactRunClosed{FactMeta: model.FactMeta{SID: "antigravity:fast1", TsMs: 5000}, RunID: "antigravity:fast1:ext-turn", Source: model.RunSourceSnapshot}, 5000)
	if s1.ActiveTurn == nil || s1.Phase != model.SessionPhaseRunning {
		t.Fatalf("expected RUNNING after 1st IDLE, got phase=%v at=%+v", s1.Phase, s1.ActiveTurn)
	}
	// 2nd IDLE snapshot -> synthesizes completed -> IDLE!
	Reduce(s1, model.FactRunClosed{FactMeta: model.FactMeta{SID: "antigravity:fast1", TsMs: 10000}, RunID: "antigravity:fast1:ext-turn", Source: model.RunSourceSnapshot}, 10000)
	if s1.ActiveTurn != nil || s1.Phase != model.SessionPhaseIdle {
		t.Fatalf("expected completed/IDLE after 2nd IDLE, got phase=%v at=%+v", s1.Phase, s1.ActiveTurn)
	}

	// 2. #377 #2: Old ext-turn run open when INTERRUPT_AND_SEND dispatches new ActiveTurn;
	// subsequent IDLE closes old run ONLY and MUST NOT prematurely complete the new ActiveTurn!
	s2 := NewSessionState(model.SessionRecord{
		SessionID:    "antigravity:int1",
		AgentID:      "antigravity",
		Kind:         model.SessionKindUser,
		Capabilities: model.Capabilities{TurnLifecycleEvents: false},
	})
	// Old run is open from t=1000
	Reduce(s2, model.FactRunHeartbeat{
		FactMeta: model.FactMeta{SID: "antigravity:int1", TsMs: 1000},
		RunID:    "antigravity:int1:ext-turn",
		Kind:     model.RunKindExternalTurn,
		Source:   model.RunSourceSnapshot,
	}, 1000)
	// INTERRUPT_AND_SEND writes new ActiveTurn at t=2000 (ExtObserved == false)
	s2.ActiveTurn = &ActiveTurn{TurnID: "trn_new", Starting: true, StartedAtMs: 2000, StartingDeadlineMs: 32000}
	s2.Phase = DerivePhase(s2)

	// Old run receives 2x IDLE snapshots -> closes old run, but MUST NOT touch trn_new!
	Reduce(s2, model.FactRunClosed{FactMeta: model.FactMeta{SID: "antigravity:int1", TsMs: 3000}, RunID: "antigravity:int1:ext-turn", Source: model.RunSourceSnapshot}, 3000)
	Reduce(s2, model.FactRunClosed{FactMeta: model.FactMeta{SID: "antigravity:int1", TsMs: 4000}, RunID: "antigravity:int1:ext-turn", Source: model.RunSourceSnapshot}, 4000)
	if s2.ActiveTurn == nil || s2.ActiveTurn.TurnID != "trn_new" || s2.Phase != model.SessionPhaseStarting {
		t.Fatalf("old ext-turn run prematurely completed new ActiveTurn! at=%+v phase=%v", s2.ActiveTurn, s2.Phase)
	}
}

func TestDequeuePredicateAllowsBackgroundTaskBlocksSubagent(t *testing.T) {
	// #404 design calibration:
	// - RunKindBackgroundTask alone -> phase=RUNNING_BACKGROUND, DequeuePredicate == true!
	// - RunKindSubagent open -> phase=RUNNING_BACKGROUND, DequeuePredicate == false!
	s := NewSessionState(model.SessionRecord{SessionID: "antigravity:bg1"})
	s.Queue.Items = []model.QueueItem{{ItemID: "q1", State: model.QueueItemStateQueued, Text: "next"}}

	Reduce(s, model.FactRunHeartbeat{
		FactMeta: model.FactMeta{SID: "antigravity:bg1", TsMs: 1000},
		RunID:    "antigravity:bg1:gen:c1:10",
		Kind:     model.RunKindBackgroundTask,
		Source:   model.RunSourceSnapshot,
	}, 1000)
	if s.Phase != model.SessionPhaseRunningBackground {
		t.Fatalf("expected RUNNING_BACKGROUND, got %v", s.Phase)
	}
	if !DequeuePredicate(s, 2000) {
		t.Fatalf("expected DequeuePredicate == true when ONLY BackgroundTask is open")
	}

	Reduce(s, model.FactRunHeartbeat{
		FactMeta: model.FactMeta{SID: "antigravity:bg1", TsMs: 2500},
		RunID:    "antigravity:bg1:child:sub1",
		Kind:     model.RunKindSubagent,
		Source:   model.RunSourceSnapshot,
	}, 2500)
	if DequeuePredicate(s, 3000) {
		t.Fatalf("expected DequeuePredicate == false when Subagent is open")
	}
}

func TestReduceExcludesSystemNoticeFromExtObserved(t *testing.T) {
	// #405 P1-1: ItemKindSystemNotice / RetryNotice MUST NOT set ExtObserved=true or Starting=false!
	s := NewSessionState(model.SessionRecord{
		SessionID:    "antigravity:sys1",
		AgentID:      "antigravity",
		Capabilities: model.Capabilities{TurnLifecycleEvents: false},
	})
	s.ActiveTurn = &ActiveTurn{TurnID: "trn1", Starting: true, StartedAtMs: 1000, StartingDeadlineMs: 31000}
	s.Phase = DerivePhase(s)

	Reduce(s, model.FactItemUpsert{
		FactMeta: model.FactMeta{SID: "antigravity:sys1", TsMs: 1500},
		Item:     model.Item{ItemID: "n1", Kind: model.ItemKindSystemNotice, Status: model.ItemStatusFailed, Text: "system notice"},
	}, 1500)
	if !s.ActiveTurn.Starting || s.ActiveTurn.ExtObserved || s.Phase != model.SessionPhaseStarting {
		t.Fatalf("SystemNotice MUST NOT mark ExtObserved or clear Starting! at=%+v phase=%v", s.ActiveTurn, s.Phase)
	}

	// Genuine agent output (ItemKindThinking) DOES mark ExtObserved=true and Starting=false!
	Reduce(s, model.FactItemUpsert{
		FactMeta: model.FactMeta{SID: "antigravity:sys1", TsMs: 2000},
		Item:     model.Item{ItemID: "th1", Kind: model.ItemKindThinking, Status: model.ItemStatusInProgress, Text: "thinking..."},
	}, 2000)
	if s.ActiveTurn.Starting || !s.ActiveTurn.ExtObserved || s.Phase != model.SessionPhaseRunning {
		t.Fatalf("expected ItemKindThinking to set ExtObserved=true and RUNNING, got at=%+v phase=%v", s.ActiveTurn, s.Phase)
	}
}

func TestExternalTurnNoEvidenceFallbackAndFastReplyDequeue(t *testing.T) {
	// 1. #408 P0: Fast reply with NO RUNNING heartbeat (only Markdown item) + 2x IDLE -> completed & dequeues!
	s1 := NewSessionState(model.SessionRecord{
		SessionID:    "antigravity:fast2",
		AgentID:      "antigravity",
		Kind:         model.SessionKindUser,
		Capabilities: model.Capabilities{TurnLifecycleEvents: false},
	})
	s1.ActiveTurn = &ActiveTurn{TurnID: "trn1", Starting: true, StartedAtMs: 1000, StartingDeadlineMs: 31000}
	s1.Queue.Items = []model.QueueItem{{ItemID: "q1", State: model.QueueItemStateQueued, Text: "queued follow-up"}}
	s1.Phase = DerivePhase(s1)

	Reduce(s1, model.FactItemUpsert{
		FactMeta: model.FactMeta{SID: "antigravity:fast2", TsMs: 1200},
		Item:     model.Item{ItemID: "m1", Kind: model.ItemKindMarkdown, Status: model.ItemStatusCompleted, Text: "Instant reply"},
	}, 1200)
	Reduce(s1, model.FactRunClosed{FactMeta: model.FactMeta{SID: "antigravity:fast2", TsMs: 3000}, RunID: "antigravity:fast2:ext-turn", Source: model.RunSourceSnapshot}, 3000)
	Reduce(s1, model.FactRunClosed{FactMeta: model.FactMeta{SID: "antigravity:fast2", TsMs: 5000}, RunID: "antigravity:fast2:ext-turn", Source: model.RunSourceSnapshot}, 5000)
	if s1.ActiveTurn != nil || s1.Phase != model.SessionPhaseIdle || !DequeuePredicate(s1, 5800) {
		t.Fatalf("expected completed/IDLE/DequeuePredicate=true, got at=%+v phase=%v deq=%v", s1.ActiveTurn, s1.Phase, DequeuePredicate(s1, 5800))
	}

	// 2. #408 P0: 10-minute no-evidence safety fallback completes non-Starting ActiveTurn and settles!
	s2 := NewSessionState(model.SessionRecord{
		SessionID:    "antigravity:stuck1",
		AgentID:      "antigravity",
		Kind:         model.SessionKindUser,
		Capabilities: model.Capabilities{TurnLifecycleEvents: false},
	})
	s2.ActiveTurn = &ActiveTurn{TurnID: "trn_stuck", Starting: false, ExtObserved: true, StartedAtMs: 1000, LastEvidenceMs: 2000}
	s2.Queue.Items = []model.QueueItem{{ItemID: "q2", State: model.QueueItemStateQueued, Text: "after fallback"}}
	s2.Phase = DerivePhase(s2)

	// At 9m59s -> still RUNNING
	CheckExternalTurnNoEvidenceTimeout(s2, 2000+ExternalTurnNoEvidenceTimeoutMs-1)
	if s2.ActiveTurn == nil || s2.Phase != model.SessionPhaseRunning {
		t.Fatalf("should NOT complete before 10m timeout")
	}
	// At 10m -> synthesizes completed, sets SettleUntilMs, and allows dequeue after settle!
	res := CheckExternalTurnNoEvidenceTimeout(s2, 2000+ExternalTurnNoEvidenceTimeoutMs)
	if s2.ActiveTurn != nil || s2.Phase != model.SessionPhaseIdle || !res.DirectoryDirty {
		t.Fatalf("expected 10m fallback to complete turn and transition to IDLE, got at=%+v phase=%v", s2.ActiveTurn, s2.Phase)
	}
	if !DequeuePredicate(s2, 2000+ExternalTurnNoEvidenceTimeoutMs+SettleWindowMs) {
		t.Fatalf("expected DequeuePredicate == true after 10m fallback + settle window")
	}
}

func TestReduceAttentionErrorSelfHealAndUserMessageAbsorption(t *testing.T) {
	// 1. #432 P0-2: AttentionError self-heal boundaries
	s := NewSessionState(model.SessionRecord{SessionID: "agy:heal1", AgentID: "antigravity"})
	s.AttentionFlags = model.AttentionError
	s.AttentionSummary = "启动超时"

	// SystemNotice & BackgroundTask MUST NOT clear AttentionError!
	Reduce(s, model.FactItemUpsert{
		FactMeta: model.FactMeta{SID: "agy:heal1", TsMs: 1000},
		Item:     model.Item{ItemID: "sys1", Kind: model.ItemKindSystemNotice, Status: model.ItemStatusFailed, Text: "发送失败"},
	}, 1000)
	Reduce(s, model.FactRunHeartbeat{
		FactMeta: model.FactMeta{SID: "agy:heal1", TsMs: 1100},
		RunID:    "agy:heal1:gen:1", Kind: model.RunKindBackgroundTask, Source: model.RunSourceSnapshot,
	}, 1100)
	if s.AttentionFlags&model.AttentionError == 0 {
		t.Fatalf("SystemNotice/BackgroundTask MUST NOT clear AttentionError")
	}

	// ExternalTurn heartbeat DOES clear AttentionError!
	resHB := Reduce(s, model.FactRunHeartbeat{
		FactMeta: model.FactMeta{SID: "agy:heal1", TsMs: 1200},
		RunID:    "agy:heal1:ext-turn", Kind: model.RunKindExternalTurn, Source: model.RunSourceSnapshot,
	}, 1200)
	if s.AttentionFlags&model.AttentionError != 0 || !resHB.DirectoryImmediate {
		t.Fatalf("ExternalTurn heartbeat MUST clear stale AttentionError and mark DirectoryImmediate")
	}

	// Agent Markdown output also clears AttentionError!
	s.AttentionFlags = model.AttentionError
	resMd := Reduce(s, model.FactItemUpsert{
		FactMeta: model.FactMeta{SID: "agy:heal1", TsMs: 1300},
		Item:     model.Item{ItemID: "md1", Kind: model.ItemKindMarkdown, Status: model.ItemStatusCompleted, Text: "OK"},
	}, 1300)
	if s.AttentionFlags&model.AttentionError != 0 || !resMd.DirectoryImmediate {
		t.Fatalf("ItemKindMarkdown MUST clear stale AttentionError")
	}

	// 2. #432 P0-3: 1:1 idempotent absorption of transcript USER_INPUT into gateway usr_* item
	s2 := NewSessionState(model.SessionRecord{SessionID: "agy:dup1", AgentID: "antigravity"})
	// Gateway injects usr_1 "继续"
	Reduce(s2, model.FactItemUpsert{
		FactMeta: model.FactMeta{SID: "agy:dup1", TsMs: 2000},
		Item:     model.Item{ItemID: "usr_1", Kind: model.ItemKindUserMessage, Status: model.ItemStatusCompleted, Text: "继续", StartedAtMs: 2000},
	}, 2000)
	// Transcript echo arrives with ID "conv-L1" -> absorbed 1:1 into usr_1 (still 1 item!)
	Reduce(s2, model.FactItemUpsert{
		FactMeta: model.FactMeta{SID: "agy:dup1", TsMs: 2500},
		Item:     model.Item{ItemID: "conv-L1", Kind: model.ItemKindUserMessage, Status: model.ItemStatusCompleted, Text: "继续", StartedAtMs: 2500},
	}, 2500)
	if len(s2.Items) != 1 || s2.Items[0].ItemID != "usr_1" {
		t.Fatalf("expected 1 absorbed user item usr_1, got %d: %+v", len(s2.Items), s2.Items)
	}
	// A second identical user message from desktop ("conv-L2") MUST NOT be swallowed!
	Reduce(s2, model.FactItemUpsert{
		FactMeta: model.FactMeta{SID: "agy:dup1", TsMs: 3000},
		Item:     model.Item{ItemID: "conv-L2", Kind: model.ItemKindUserMessage, Status: model.ItemStatusCompleted, Text: "继续", StartedAtMs: 3000},
	}, 3000)
	if len(s2.Items) != 2 {
		t.Fatalf("expected 2nd identical user message NOT to be swallowed, got %d items", len(s2.Items))
	}
}
