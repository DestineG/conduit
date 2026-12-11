package kernel

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/projection"
	"github.com/conduit-dev/conduit/gateway/internal/vfs"
)

const MaxReferencedFilesPerSession = 512

const (
	SettleWindowLifecycleMs         int64 = 800
	SettleWindowSnapshotMs          int64 = 2_000
	ExternalTurnNoEvidenceTimeoutMs int64 = 10 * 60 * 1000
	SnapshotCloseConfirm            int   = 2
	StartingTimeoutLifecycle        int64 = 15_000
	StartingTimeoutExternal         int64 = 30_000
	CancellingTimeoutMs             int64 = 10_000
)

// StartingDeadlineFor computes the DISPATCHING timeout deadline based on driver capability (#459).
func StartingDeadlineFor(caps model.Capabilities, nowMs int64) int64 {
	if caps.TurnLifecycleEvents {
		return nowMs + StartingTimeoutLifecycle
	}
	return nowMs + StartingTimeoutExternal
}

// SettleWindowFor returns max(800ms, poll) for snapshot drivers and 800ms for lifecycle drivers (#459).
func SettleWindowFor(caps model.Capabilities) int64 {
	if caps.TurnLifecycleEvents {
		return SettleWindowLifecycleMs
	}
	return SettleWindowSnapshotMs
}

// ForegroundKind represents the single authoritative foreground execution slot of a session (#459).
type ForegroundKind int

const (
	FGNone ForegroundKind = iota
	FGDispatching
	FGActive
	FGCancelling
	FGUnknown
)

// TurnProvenance distinguishes gateway-dispatched turns from externally observed desktop turns.
type TurnProvenance int

const (
	ProvenanceNone TurnProvenance = iota
	ProvenanceOurs
	ProvenanceObserved
)

// ForegroundSlot is the single unified foreground state machine replacing ActiveTurn + Runs[ExternalTurn].
type ForegroundSlot struct {
	Kind                     ForegroundKind
	Provenance               TurnProvenance
	TurnID                   string
	NativeTurnID             string
	ClientTurnToken          string
	AccountID                string
	QueueItemID              string
	UserItemID               string
	Dispatched               bool
	HasEvidenceAfterDispatch bool
	IdleConfirmCount         int
	StartedAtMs              int64
	DeadlineMs               int64 // Dispatching deadline (15s/30s) or Cancelling deadline (10s)
	LastEvidenceMs           int64
	Reason                   string
	Saved                    *ForegroundSlot // Saved prior state while in FGCancelling or FGUnknown
}

func (f ForegroundSlot) clone() *ForegroundSlot {
	cp := f
	cp.Saved = nil
	return &cp
}

// SessionState is the single-writer authoritative in-memory state of one SessionActor.
type SessionState struct {
	Record               model.SessionRecord
	Annotation           *model.SessionAnnotation
	Lineage              model.SessionLineage
	Foreground           ForegroundSlot
	ChildrenBusy         map[string]string           // childSessionID -> childDisplayName (recursively aggregated; #459)
	LiveTasks            map[string]model.LiveTask   // taskID -> non-daemon background task (display-only; #476/#478)
	ChildrenTasks        map[string][]model.LiveTask // childSessionID -> aggregated display-only tasks (5-hop; #476/#478)
	DriverUnhealthy      bool                        // true while backing driver/LS is unreachable (freezes dequeue)
	PendingApprovals     map[string]model.Approval
	PendingInputs        map[string]string
	Queue                model.QueueState
	QueuePausedBySystem  bool
	Draft                model.SessionDraft
	PendingAccountSwitch *model.PendingAccountSwitch
	Items                 []model.Item
	ItemIndex             map[string]int
	AbsorbedUserItems     map[string]bool     // #432 P0-3: tracks usr_* items already 1:1 matched to transcript USER_INPUT
	ReferencedFiles       map[string]struct{} // #557: exact normalized file paths explicitly linked in this session
	ReferencedScanMtimeNs int64               // #557: mtime cache for lazy transcript referenced-file scan
	Usage                 model.UsageMetrics
	ContextUsage         *model.ContextUsage
	SubagentGraph        *model.SubagentGraph
	History              model.HistoryWindow
	Hydrated             bool
	AccountBlocked       bool
	AccountBlockReason   string
	AccountSwitchSugg    *model.AccountSwitchSuggestion

	Phase            model.SessionPhase
	PhaseSinceMs     int64
	AttentionFlags   model.AttentionFlag
	AttentionSummary string
	SettleUntilMs    int64
	AccountLabel     string
	WorkspaceName    string
	BranchCount      int32
	PortPendingCheck bool // true after PORT switch until first turn succeeds or downgrades to REBIND
	RemotePinned     bool
	RemoteStarred    bool
	RemoteArchived   bool
}

func NewSessionState(rec model.SessionRecord) *SessionState {
	return &SessionState{
		Record:            rec,
		ChildrenBusy:      make(map[string]string),
		LiveTasks:         make(map[string]model.LiveTask),
		ChildrenTasks:     make(map[string][]model.LiveTask),
		PendingApprovals:  make(map[string]model.Approval),
		PendingInputs:     make(map[string]string),
		Queue:             model.QueueState{SessionID: rec.SessionID},
		Draft:             model.SessionDraft{SessionID: rec.SessionID},
		ItemIndex:         make(map[string]int),
		AbsorbedUserItems: make(map[string]bool),
		ReferencedFiles:   make(map[string]struct{}),
		Phase:             model.SessionPhaseIdle,
		PhaseSinceMs:      rec.UpdatedAtMs,
	}
}

// IsExternallyBusy reports whether this session should count as busy in its parent's ChildrenBusy map (#459, #466 P0a).
// Conservatively keeps FGUnknown busy when its Saved state was busy (or had ChildrenBusy) so LS flickers
// never drop a child from its parent's ChildrenBusy or trigger premature parent dequeue!
func (s *SessionState) IsExternallyBusy() bool {
	if s.Foreground.Kind == FGUnknown {
		return (s.Foreground.Saved != nil && s.Foreground.Saved.Kind != FGNone) || len(s.ChildrenBusy) > 0
	}
	if s.Foreground.Kind != FGNone {
		return true
	}
	return len(s.ChildrenBusy) > 0
}

// ReduceResult describes pure side-effect outputs produced by Reduce.
type ReduceResult struct {
	PhaseChanged       bool
	OldPhase           model.SessionPhase
	NewPhase           model.SessionPhase
	DirectoryDirty     bool
	DirectoryImmediate bool
	QueueDirty         bool
	Events             []model.SessionEvent
	Notification       *model.HostNotification
	TriggerSwitchCheck bool
	TriggerFlushOnIdle bool
}

// DerivePhase computes SessionPhase purely from authoritative facts (#459 priority):
// BLOCKED > WAITING_APPROVAL > WAITING_INPUT > UNKNOWN > CANCELLING > STARTING > RUNNING > IDLE.
// Note: SessionPhaseRunningBackground is deprecated and never emitted in v3.1.0.
func DerivePhase(s *SessionState) model.SessionPhase {
	if s.AccountBlocked {
		return model.SessionPhaseBlocked
	}
	if len(s.PendingApprovals) > 0 {
		return model.SessionPhaseWaitingApproval
	}
	if len(s.PendingInputs) > 0 {
		return model.SessionPhaseWaitingInput
	}
	switch s.Foreground.Kind {
	case FGUnknown:
		return model.SessionPhaseUnknown
	case FGCancelling:
		return model.SessionPhaseCancelling
	case FGDispatching:
		return model.SessionPhaseStarting
	case FGActive:
		return model.SessionPhaseRunning
	}
	if len(s.ChildrenBusy) > 0 {
		return model.SessionPhaseRunning
	}
	if hasDisplayTasks(s) {
		return model.SessionPhaseRunning
	}
	return model.SessionPhaseIdle
}

// Four-layer orthogonal control-plane predicates (#520 v3.1.3):
// Single source of truth shared by ComputeActionMask, ComputeActionBlockReason, and all RPC gates.
// Strictly reads ONLY T1 control-plane state (NEVER LiveTasks / ChildrenTasks).

// HardGate reports whether the session is fundamentally capable of sending turns right now.
func HardGate(s *SessionState) bool {
	return s.Record.Capabilities.SendMessage && !s.DriverUnhealthy && !s.AccountBlocked
}

// SlotFree reports whether the single foreground slot is empty (FGNone).
func SlotFree(s *SessionState) bool {
	return s.Foreground.Kind == FGNone
}

// CanAcceptForegroundTurn (ActionDispatchNow = 8): explicit user dispatch ("立即发送" / queue flush).
// Intentionally allows bypassing ChildrenBusy > 0, Queue.Paused, and len(Queue.Items) > 0!
func CanAcceptForegroundTurn(s *SessionState) bool {
	return HardGate(s) &&
		SlotFree(s) &&
		len(s.PendingApprovals) == 0 &&
		len(s.PendingInputs) == 0
}

// CanAutoDispatch (ActionSendNow = 4): single-click AUTO send dispatches immediately (without enqueueing).
// #534/#535: Intentionally does NOT block on ChildrenBusy > 0 (matches desktop behavior);
// explicit queued items still wait for ChildrenBusy == 0 via ShouldScheduleDequeue / DequeuePredicate!
func CanAutoDispatch(s *SessionState) bool {
	return CanAcceptForegroundTurn(s) &&
		!s.Queue.Paused &&
		len(s.Queue.Items) == 0
}

// CanDispatchNow is true when foreground + children are idle and hard gates are clear (used by dequeue).
func CanDispatchNow(s *SessionState) bool {
	return CanAcceptForegroundTurn(s) && len(s.ChildrenBusy) == 0
}

// CanSteer (ActionSteer = 2): mid-turn steering / native user-queued injection while FGActive.
// Codex (TurnLifecycleEvents=true) requires ProvenanceOurs (needs expectedTurnId);
// Antigravity (TurnLifecycleEvents=false) supports both ProvenanceOurs and ProvenanceObserved (#534/#535).
func CanSteer(s *SessionState) bool {
	return HardGate(s) &&
		len(s.PendingApprovals) == 0 &&
		len(s.PendingInputs) == 0 &&
		s.Record.Capabilities.Steer &&
		s.Foreground.Kind == FGActive &&
		(s.Foreground.Provenance == ProvenanceOurs || !s.Record.Capabilities.TurnLifecycleEvents)
}

// CanInterruptForeground (ActionInterrupt = 1): true ONLY when the foreground slot itself is interruptible.
// NEVER set when Foreground==FGNone (even if ChildrenBusy > 0) so no fake red stop button appears!
func CanInterruptForeground(s *SessionState) bool {
	if s.Record.Capabilities.Interrupt == model.InterruptCapabilityNone || s.DriverUnhealthy {
		return false
	}
	switch s.Foreground.Kind {
	case FGDispatching:
		return true
	case FGActive:
		return s.Foreground.Provenance == ProvenanceOurs || !s.Record.Capabilities.TurnLifecycleEvents
	default:
		return false
	}
}

// CanInterruptAndSend (ActionInterruptAndSend = 16): atomic cancel-then-dispatch transaction allowed.
func CanInterruptAndSend(s *SessionState) bool {
	return HardGate(s) &&
		len(s.PendingApprovals) == 0 &&
		len(s.PendingInputs) == 0 &&
		CanInterruptForeground(s)
}

// CanEnqueue (ActionEnqueue = 32): session accepts queued input (non-readonly).
func CanEnqueue(s *SessionState) bool {
	return s.Record.Capabilities.SendMessage
}

// CanSwitchAccountNow: only requires SlotFree (allows switching away from blocked/unhealthy accounts immediately!).
func CanSwitchAccountNow(s *SessionState) bool {
	return SlotFree(s)
}

// ComputeActionMask computes the 6-bit server-authoritative action bitmask for clients (#518/#519/#520).
func ComputeActionMask(s *SessionState) uint32 {
	var mask model.SessionActionFlag
	if CanInterruptForeground(s) {
		mask |= model.ActionInterrupt
	}
	if CanSteer(s) {
		mask |= model.ActionSteer
	}
	if CanAutoDispatch(s) {
		mask |= model.ActionSendNow
	}
	if CanAcceptForegroundTurn(s) {
		mask |= model.ActionDispatchNow
	}
	if CanInterruptAndSend(s) {
		mask |= model.ActionInterruptAndSend
	}
	if CanEnqueue(s) {
		mask |= model.ActionEnqueue
	}
	return uint32(mask)
}

// ComputeActionBlockReason returns a human-readable Chinese explanation when none of
// DISPATCH_NOW / STEER / INTERRUPT_AND_SEND is currently available (#520).
func ComputeActionBlockReason(s *SessionState) string {
	if CanAcceptForegroundTurn(s) || CanSteer(s) || CanInterruptAndSend(s) {
		return ""
	}
	if !s.Record.Capabilities.SendMessage {
		return firstNonEmpty(s.Record.ReadonlyHint, "只读会话，不支持发送消息")
	}
	if s.AccountBlocked {
		return firstNonEmpty(s.AccountBlockReason, "当前账号受限，请切换账号后重试")
	}
	if s.DriverUnhealthy {
		return "桌面端未连接，恢复后将自动发送"
	}
	if len(s.PendingApprovals) > 0 {
		return "请先在上方处理待审批请求"
	}
	if len(s.PendingInputs) > 0 {
		return "请先回答上方提问"
	}
	if s.Foreground.Kind == FGCancelling {
		return "正在停止当前轮次，请稍候"
	}
	if s.Foreground.Kind == FGUnknown {
		return "状态未同步，恢复后将自动发送"
	}
	return "桌面外部轮次运行中，结束后将自动发送"
}

// ShouldScheduleDequeue is the level-triggered condition for scheduling queue dispatch (#459/#520):
// CanAcceptForegroundTurn && children_busy==0 && !paused && head item is QUEUED.
func ShouldScheduleDequeue(s *SessionState) bool {
	if !CanDispatchNow(s) {
		return false
	}
	return !s.Queue.Paused &&
		len(s.Queue.Items) > 0 &&
		s.Queue.Items[0].State == model.QueueItemStateQueued
}

// DequeuePredicate controls immediate queue dispatch after settle window elapses.
func DequeuePredicate(s *SessionState, nowMs int64) bool {
	if !ShouldScheduleDequeue(s) {
		return false
	}
	return nowMs >= s.SettleUntilMs
}

// RefreshDerivedFlags recomputes dynamic attention bits (APPROVAL, QUEUE_PAUSED, NEEDS_CONFIRM)
// while preserving latched bits (ERROR, QUOTA, AUTH_REQUIRED) until cleared.
func RefreshDerivedFlags(s *SessionState) {
	if len(s.PendingApprovals) > 0 {
		s.AttentionFlags |= model.AttentionApproval
	} else {
		s.AttentionFlags &^= model.AttentionApproval
	}
	if s.Queue.Paused && len(s.Queue.Items) > 0 {
		s.AttentionFlags |= model.AttentionQueuePaused
	} else {
		s.AttentionFlags &^= model.AttentionQueuePaused
	}
	hasConfirm := false
	for _, it := range s.Queue.Items {
		if it.State == model.QueueItemStateNeedsConfirm {
			hasConfirm = true
			break
		}
	}
	if hasConfirm {
		s.AttentionFlags |= model.AttentionNeedsConfirm
	} else {
		s.AttentionFlags &^= model.AttentionNeedsConfirm
	}
}

func updatePhase(s *SessionState, nowMs int64, res *ReduceResult) {
	RefreshDerivedFlags(s)
	next := DerivePhase(s)
	if next != s.Phase {
		res.PhaseChanged = true
		res.OldPhase = s.Phase
		res.NewPhase = next
		s.Phase = next
		if next == model.SessionPhaseRunning && s.Foreground.Kind == FGNone && len(s.ChildrenBusy) == 0 && hasDisplayTasks(s) {
			if earliest := earliestDisplayTaskCreatedAt(s); earliest > 0 {
				s.PhaseSinceMs = earliest
			} else {
				s.PhaseSinceMs = nowMs
			}
		} else {
			s.PhaseSinceMs = nowMs
		}
		res.DirectoryDirty = true
		res.DirectoryImmediate = true
	}
}

func matchesForegroundTurn(fg ForegroundSlot, turnID, nativeTurnID string) bool {
	if fg.Kind == FGNone {
		return true
	}
	if turnID != "" && turnID == fg.TurnID {
		return true
	}
	if nativeTurnID != "" && fg.NativeTurnID != "" && nativeTurnID == fg.NativeTurnID {
		return true
	}
	if fg.NativeTurnID == "" && fg.Kind == FGDispatching {
		return true
	}
	return false
}

func completeForeground(s *SessionState, turnID, outcome, errClass, errMsg string, usage *model.UsageMetrics, nowMs int64, res *ReduceResult) {
	fg := s.Foreground
	if fg.Kind == FGCancelling && fg.Saved != nil {
		if turnID == "" {
			turnID = fg.Saved.TurnID
		}
		if fg.QueueItemID == "" {
			fg.QueueItemID = fg.Saved.QueueItemID
		}
		if !fg.Dispatched {
			fg.Dispatched = fg.Saved.Dispatched
		}
	}
	if turnID == "" {
		turnID = fg.TurnID
	}

	// Only remove QueueItemID when dispatched/completed/cancelled; on dispatch failure restore to QUEUED.
	if fg.QueueItemID != "" {
		if outcome == "completed" || outcome == "cancelled" || fg.Dispatched {
			if removeQueueItemByID(&s.Queue, fg.QueueItemID) {
				res.QueueDirty = true
			}
		} else {
			if restoreQueueItemQueued(&s.Queue, fg.QueueItemID, nowMs) {
				res.QueueDirty = true
			}
		}
	}

	s.Foreground = ForegroundSlot{Kind: FGNone}
	s.SettleUntilMs = nowMs + SettleWindowFor(s.Record.Capabilities)
	s.Record.UpdatedAtMs = nowMs
	// #520 N1 safety net: clear any residual PendingInputs when the turn finishes.
	if len(s.PendingInputs) > 0 {
		s.PendingInputs = make(map[string]string)
	}

	if usage != nil {
		s.Usage.InputTokens += usage.InputTokens
		s.Usage.OutputTokens += usage.OutputTokens
		s.Usage.CachedInputTokens += usage.CachedInputTokens
		s.Usage.ReasoningTokens += usage.ReasoningTokens
	}

	switch outcome {
	case "quota_exhausted":
		resolveActiveRetryNotices(s, false, nowMs, res)
		s.AccountBlocked = true
		s.AccountBlockReason = firstNonEmpty(errMsg, "当前账号额度已耗尽")
		s.AttentionFlags |= model.AttentionQuota
		s.AttentionSummary = s.AccountBlockReason
		if len(s.Queue.Items) > 0 {
			s.Queue.Paused = true
			s.QueuePausedBySystem = true
			s.Queue.PausedReason = "账号额度受限，队列已暂停"
			s.Queue.Version++
			res.QueueDirty = true
		}
		res.Notification = &model.HostNotification{
			Kind:                    model.NotificationKindQuotaExhausted,
			SessionID:               s.Record.SessionID,
			Title:                   effectiveTitle(s),
			Body:                    s.AttentionSummary,
			CollapseKey:             "quota:" + s.Record.SessionID,
			HighPriority:            true,
			SwitchAccountSuggestion: s.AccountSwitchSugg,
			CreatedAtMs:             nowMs,
		}
	case "auth_required":
		resolveActiveRetryNotices(s, false, nowMs, res)
		s.AccountBlocked = true
		s.AccountBlockReason = firstNonEmpty(errMsg, "账号需要重新认证")
		s.AttentionFlags |= model.AttentionAuthRequired
		s.AttentionSummary = s.AccountBlockReason
		if len(s.Queue.Items) > 0 {
			s.Queue.Paused = true
			s.QueuePausedBySystem = true
			s.Queue.PausedReason = "账号认证失效，队列已暂停"
			s.Queue.Version++
			res.QueueDirty = true
		}
		res.Notification = &model.HostNotification{
			Kind:         model.NotificationKindAccountAuthRequired,
			SessionID:    s.Record.SessionID,
			Title:        effectiveTitle(s),
			Body:         s.AttentionSummary,
			CollapseKey:  "auth:" + s.Record.SessionID,
			HighPriority: true,
			CreatedAtMs:  nowMs,
		}
	case "failed":
		resolveActiveRetryNotices(s, false, nowMs, res)
		s.AttentionFlags |= model.AttentionError
		s.AttentionSummary = firstNonEmpty(errMsg, "本轮执行出错")
		if len(s.Queue.Items) > 0 {
			s.Queue.Paused = true
			s.QueuePausedBySystem = true
			s.Queue.PausedReason = "上一轮出错，队列已自动暂停"
			s.Queue.Version++
			res.QueueDirty = true
		}
		res.Notification = &model.HostNotification{
			Kind:         model.NotificationKindTurnError,
			SessionID:    s.Record.SessionID,
			Title:        effectiveTitle(s),
			Body:         s.AttentionSummary,
			CollapseKey:  "err:" + s.Record.SessionID,
			HighPriority: true,
			CreatedAtMs:  nowMs,
		}
	case "completed":
		resolveActiveRetryNotices(s, true, nowMs, res)
		s.PortPendingCheck = false
		if s.Record.Kind == model.SessionKindUser || s.Record.Kind == model.SessionKindUnspecified {
			res.Notification = &model.HostNotification{
				Kind:        model.NotificationKindTurnDone,
				SessionID:   s.Record.SessionID,
				Title:       effectiveTitle(s),
				Body:        "本轮任务已完成",
				CollapseKey: "done:" + s.Record.SessionID,
				CreatedAtMs: nowMs,
			}
		}
	case "cancelled":
		// #459: Cancelling -> None records cancelled and NEVER emits a TurnDone notification!
		s.PortPendingCheck = false
	}

	res.Events = append(res.Events, model.SessionEvent{
		SchemaVersion: 3,
		SessionID:     s.Record.SessionID,
		TsMs:          nowMs,
		TurnID:        turnID,
		Kind:          model.EventTurnCompleted,
		TurnCompleted: &model.TurnCompletedPayload{
			TurnID:       turnID,
			Outcome:      outcome,
			ErrorClass:   errClass,
			ErrorMessage: errMsg,
			Usage:        usage,
		},
	})
	if outcome == "quota_exhausted" || outcome == "auth_required" || outcome == "failed" {
		if clearFlushOnIdle(&s.Queue, nowMs) {
			res.QueueDirty = true
		}
	}
	if res.QueueDirty {
		qCopy := s.Queue
		qCopy.Items = append([]model.QueueItem(nil), s.Queue.Items...)
		res.Events = append(res.Events, model.SessionEvent{
			SchemaVersion: 3,
			SessionID:     s.Record.SessionID,
			TsMs:          nowMs,
			Kind:          model.EventDetailPatch,
			DetailPatch:   &model.SessionDetailPatch{Queue: &qCopy},
		})
	}
	res.DirectoryDirty = true
	res.DirectoryImmediate = true
	if s.PendingAccountSwitch != nil {
		res.TriggerSwitchCheck = true
	}
	if _, hasFlush := FindPendingFlushItem(s); hasFlush {
		res.TriggerFlushOnIdle = true
	}
}

// BeginCancel transitions an interruptible foreground slot into FGCancelling with a 10s deadline (#459).
func BeginCancel(s *SessionState, nowMs int64) ReduceResult {
	var res ReduceResult
	if s.Foreground.Kind == FGNone || s.Foreground.Kind == FGCancelling || s.Foreground.Kind == FGUnknown {
		return res
	}
	saved := s.Foreground.clone()
	s.Foreground = ForegroundSlot{
		Kind:        FGCancelling,
		Provenance:  saved.Provenance,
		TurnID:      saved.TurnID,
		NativeTurnID: saved.NativeTurnID,
		QueueItemID: saved.QueueItemID,
		Dispatched:  saved.Dispatched,
		StartedAtMs: nowMs,
		DeadlineMs:  nowMs + CancellingTimeoutMs,
		Reason:      "已发送停止信号",
		Saved:       saved,
	}
	res.DirectoryDirty = true
	res.DirectoryImmediate = true
	updatePhase(s, nowMs, &res)
	return res
}

// Reduce applies one immutable model.Fact to SessionState purely (no IO, no locks).
func Reduce(s *SessionState, fact model.Fact, nowMs int64) ReduceResult {
	var res ReduceResult
	if nowMs == 0 {
		nowMs = fact.TimestampMs()
	}

	switch f := fact.(type) {
	case model.FactActivityObserved:
		applyActivityObserved(s, f, nowMs, &res)

	case model.FactTasksObserved:
		applyTasksObserved(s, f, nowMs, &res)

	case model.FactRuntimeLost:
		// #459 M4: Only fail Dispatching / Active(Ours) / Cancelling(Ours); NEVER touch Active(Observed)!
		failOurs := false
		switch s.Foreground.Kind {
		case FGDispatching:
			failOurs = true
		case FGActive:
			failOurs = s.Foreground.Provenance == ProvenanceOurs
		case FGCancelling:
			failOurs = s.Foreground.Provenance == ProvenanceOurs
		case FGUnknown:
			if s.Foreground.Saved != nil && (s.Foreground.Saved.Kind == FGDispatching || s.Foreground.Saved.Provenance == ProvenanceOurs) {
				s.Foreground = *s.Foreground.Saved
				failOurs = true
			}
		}
		if failOurs {
			completeForeground(s, s.Foreground.TurnID, "failed", "fatal", firstNonEmpty(f.Reason, "驱动进程意外退出"), nil, nowMs, &res)
		}

	case model.FactTurnStarted:
		// Discard stale TurnStarted that doesn't match current active foreground turn.
		if s.Foreground.Kind == FGActive && !matchesForegroundTurn(s.Foreground, f.TurnID, f.NativeTurnID) {
			return res
		}
		if s.Foreground.Kind == FGUnknown && s.Foreground.Saved != nil {
			s.Foreground = *s.Foreground.Saved
		}
		s.DriverUnhealthy = false
		if s.Foreground.Kind == FGNone {
			s.Foreground = ForegroundSlot{
				Kind:                     FGActive,
				Provenance:               ProvenanceOurs,
				TurnID:                   f.TurnID,
				NativeTurnID:             f.NativeTurnID,
				ClientTurnToken:          f.ClientTurnToken,
				AccountID:                f.AccountID,
				Dispatched:               true,
				HasEvidenceAfterDispatch: true,
				StartedAtMs:              nowMs,
				LastEvidenceMs:           nowMs,
				Reason:                   "正在回复",
			}
		} else {
			s.Foreground.Kind = FGActive
			s.Foreground.Provenance = ProvenanceOurs
			if f.NativeTurnID != "" {
				s.Foreground.NativeTurnID = f.NativeTurnID
			}
			s.Foreground.Dispatched = true
			s.Foreground.HasEvidenceAfterDispatch = true
			s.Foreground.IdleConfirmCount = 0
			s.Foreground.LastEvidenceMs = nowMs
			s.Foreground.Reason = "正在回复"
			if s.Foreground.QueueItemID != "" {
				if removeQueueItemByID(&s.Queue, s.Foreground.QueueItemID) {
					s.Foreground.QueueItemID = ""
					res.QueueDirty = true
				}
			}
		}
		s.AttentionFlags &^= (model.AttentionError | model.AttentionQuota | model.AttentionAuthRequired)
		s.AttentionSummary = ""
		s.Record.UpdatedAtMs = nowMs
		res.Events = append(res.Events, model.SessionEvent{
			SchemaVersion: 3,
			SessionID:     s.Record.SessionID,
			TsMs:          nowMs,
			TurnID:        s.Foreground.TurnID,
			Kind:          model.EventTurnStarted,
			TurnStarted: &model.TurnStartedPayload{
				TurnID:        s.Foreground.TurnID,
				AccountID:     f.AccountID,
				PromptPreview: f.PromptPreview,
			},
		})
		res.DirectoryDirty = true
		res.DirectoryImmediate = true

	case model.FactTurnCompleted:
		if s.Foreground.Kind != FGNone && !matchesForegroundTurn(s.Foreground, f.TurnID, f.NativeTurnID) {
			return res
		}
		s.DriverUnhealthy = false
		completeForeground(s, f.TurnID, f.Outcome, f.ErrorClass, f.ErrorMessage, f.Usage, nowMs, &res)

	case model.FactItemUpsert:
		item := f.Item
		if item.UpdatedAtMs == 0 {
			item.UpdatedAtMs = nowMs
		}
		if item.StartedAtMs == 0 {
			item.StartedAtMs = nowMs
		}
		if idx, ok := s.ItemIndex[item.ItemID]; ok {
			prev := s.Items[idx]
			if prev.RetryInfo != nil && prev.RetryInfo.IsRetrying && item.RetryInfo == nil {
				ri := *prev.RetryInfo
				ri.IsRetrying = false
				ri.RecoveredAttempts = ri.RetryingAttempt
				item.RetryInfo = &ri
			}
			item.ItemID = prev.ItemID
			if len(item.Attachments) == 0 && len(prev.Attachments) > 0 {
				item.Attachments = prev.Attachments
			}
			s.Items[idx] = item
		} else if absorbedIdx := findAbsorbableUserItem(s, item, nowMs); absorbedIdx >= 0 {
			prev := &s.Items[absorbedIdx]
			if s.AbsorbedUserItems == nil {
				s.AbsorbedUserItems = make(map[string]bool)
			}
			s.AbsorbedUserItems[prev.ItemID] = true
			s.ItemIndex[item.ItemID] = absorbedIdx
			if len(prev.Attachments) == 0 && len(item.Attachments) > 0 {
				prev.Attachments = item.Attachments
			}
			prev.Status = model.ItemStatusCompleted
			prev.UpdatedAtMs = nowMs
			item = *prev
		} else {
			s.ItemIndex[item.ItemID] = len(s.Items)
			s.Items = append(s.Items, item)
			// #476 #4 + #477 #3: Advance UpdatedAtMs monotonically from item's real timestamp,
			// never blindly clobbering with nowMs (prevents old artifacts from bumping recency).
			itemTs := item.UpdatedAtMs
			if item.StartedAtMs > itemTs {
				itemTs = item.StartedAtMs
			}
			if itemTs > s.Record.UpdatedAtMs {
				s.Record.UpdatedAtMs = itemTs
			}
			res.DirectoryDirty = true
		}

		// Genuine agent output clears stale latched AttentionError (never SystemNotice/RetryNotice/UserMessage)
		// and resolves any active transient API retry notices as recovered.
		if isAgentOutputItemKind(item.Kind) {
			resolveActiveRetryNotices(s, true, nowMs, &res)
			if s.AttentionFlags&model.AttentionError != 0 {
				s.AttentionFlags &^= model.AttentionError
				s.AttentionSummary = ""
				res.DirectoryDirty = true
				res.DirectoryImmediate = true
			}
			// #459 §3: T2 agent output after Dispatching promotes Dispatching -> Active(Ours)
			// and refreshes LastEvidenceMs on Active(Ours).
			if s.Foreground.Kind == FGDispatching && nowMs >= s.Foreground.StartedAtMs {
				s.Foreground.Kind = FGActive
				s.Foreground.Provenance = ProvenanceOurs
				s.Foreground.Dispatched = true
				s.Foreground.HasEvidenceAfterDispatch = true
				s.Foreground.IdleConfirmCount = 0
				s.Foreground.LastEvidenceMs = nowMs
				s.Foreground.Reason = "正在回复"
				if s.Foreground.QueueItemID != "" {
					if removeQueueItemByID(&s.Queue, s.Foreground.QueueItemID) {
						s.Foreground.QueueItemID = ""
						res.QueueDirty = true
					}
				}
			} else if s.Foreground.Kind == FGActive && nowMs >= s.Foreground.StartedAtMs {
				s.Foreground.HasEvidenceAfterDispatch = true
				s.Foreground.IdleConfirmCount = 0
				s.Foreground.LastEvidenceMs = nowMs
			}
		} else if item.Kind == model.ItemKindSystemNotice && item.Status == model.ItemStatusFailed {
			resolveActiveRetryNotices(s, false, nowMs, &res)
		}

		recordReferencedFilesFromItem(s, item)

		res.Events = append(res.Events, model.SessionEvent{
			SchemaVersion: 3,
			SessionID:     s.Record.SessionID,
			TsMs:          nowMs,
			TurnID:        item.TurnID,
			StepID:        item.StepID,
			ItemID:        item.ItemID,
			Kind:          model.EventItemUpsert,
			ItemUpsert:    &item,
		})

	case model.FactItemDelta:
		// D10: ItemDelta NEVER marks DirectoryDirty unless clearing stale AttentionError or changing phase!
		if isAgentOutputItemKind(f.Kind) {
			resolveActiveRetryNotices(s, true, nowMs, &res)
			if s.AttentionFlags&model.AttentionError != 0 {
				s.AttentionFlags &^= model.AttentionError
				s.AttentionSummary = ""
				res.DirectoryDirty = true
				res.DirectoryImmediate = true
			}
			if s.Foreground.Kind == FGDispatching && nowMs >= s.Foreground.StartedAtMs {
				s.Foreground.Kind = FGActive
				s.Foreground.Provenance = ProvenanceOurs
				s.Foreground.Dispatched = true
				s.Foreground.HasEvidenceAfterDispatch = true
				s.Foreground.IdleConfirmCount = 0
				s.Foreground.LastEvidenceMs = nowMs
				s.Foreground.Reason = "正在回复"
			} else if s.Foreground.Kind == FGActive && nowMs >= s.Foreground.StartedAtMs {
				s.Foreground.HasEvidenceAfterDispatch = true
				s.Foreground.IdleConfirmCount = 0
				s.Foreground.LastEvidenceMs = nowMs
			}
		}
		if idx, ok := s.ItemIndex[f.ItemID]; ok {
			it := &s.Items[idx]
			if f.TextDelta != "" {
				it.Text += f.TextDelta
			}
			if f.TerminalChunk != "" {
				if it.Terminal == nil {
					it.Terminal = &model.TerminalOutputData{}
				}
				it.Terminal.ChunkText += f.TerminalChunk
			}
			if it.RetryInfo != nil && it.RetryInfo.IsRetrying {
				it.RetryInfo.IsRetrying = false
				it.RetryInfo.RecoveredAttempts = it.RetryInfo.RetryingAttempt
			}
			it.UpdatedAtMs = nowMs
		} else {
			it := model.Item{
				ItemID:      f.ItemID,
				TurnID:      f.TurnID,
				StepID:      f.StepID,
				Kind:        f.Kind,
				Status:      model.ItemStatusInProgress,
				Text:        f.TextDelta,
				StartedAtMs: nowMs,
				UpdatedAtMs: nowMs,
			}
			if f.TerminalChunk != "" {
				it.Terminal = &model.TerminalOutputData{ChunkText: f.TerminalChunk}
			}
			s.ItemIndex[f.ItemID] = len(s.Items)
			s.Items = append(s.Items, it)
		}
		if f.Kind == model.ItemKindMarkdown {
			if idx, ok := s.ItemIndex[f.ItemID]; ok {
				recordReferencedFilesFromItem(s, s.Items[idx])
			}
		}
		res.Events = append(res.Events, model.SessionEvent{
			SchemaVersion: 3,
			SessionID:     s.Record.SessionID,
			TsMs:          nowMs,
			TurnID:        f.TurnID,
			StepID:        f.StepID,
			ItemID:        f.ItemID,
			Kind:          model.EventItemDelta,
			ItemDelta: &model.ItemDeltaPayload{
				ItemID:        f.ItemID,
				Kind:          f.Kind,
				TextDelta:     f.TextDelta,
				TerminalChunk: f.TerminalChunk,
			},
		})

	case model.FactAttemptFailed:
		itemID := f.ItemID
		if itemID == "" {
			itemID = fmt.Sprintf("retry:%s:%s", f.TurnID, f.StepID)
		}
		ri := &model.StepRetryInfo{
			RetryingAttempt: f.Attempt,
			MaxAttempts:     f.MaxAttempts,
			LastError:       f.ErrorMessage,
			IsRetrying:      true,
		}
		retryText := formatRetryInProgressText(f.Attempt, f.MaxAttempts)
		var item model.Item
		if idx, ok := s.ItemIndex[itemID]; ok {
			s.Items[idx].Status = model.ItemStatusInProgress
			s.Items[idx].Text = retryText
			s.Items[idx].RetryInfo = ri
			s.Items[idx].UpdatedAtMs = nowMs
			item = s.Items[idx]
		} else if activeIdx := findActiveRetryNoticeIndex(s); activeIdx >= 0 {
			s.Items[activeIdx].Status = model.ItemStatusInProgress
			s.Items[activeIdx].Text = retryText
			s.Items[activeIdx].RetryInfo = ri
			s.Items[activeIdx].UpdatedAtMs = nowMs
			s.ItemIndex[itemID] = activeIdx
			item = s.Items[activeIdx]
		} else {
			item = model.Item{
				ItemID:      itemID,
				TurnID:      f.TurnID,
				StepID:      f.StepID,
				Kind:        model.ItemKindRetryNotice,
				Status:      model.ItemStatusInProgress,
				Text:        retryText,
				RetryInfo:   ri,
				StartedAtMs: nowMs,
				UpdatedAtMs: nowMs,
			}
			s.ItemIndex[itemID] = len(s.Items)
			s.Items = append(s.Items, item)
		}
		res.Events = append(res.Events, model.SessionEvent{
			SchemaVersion: 3,
			SessionID:     s.Record.SessionID,
			TsMs:          nowMs,
			TurnID:        f.TurnID,
			StepID:        f.StepID,
			ItemID:        item.ItemID,
			Kind:          model.EventItemUpsert,
			ItemUpsert:    &item,
		})

	case model.FactApprovalRequested:
		ap := f.Approval
		s.PendingApprovals[ap.ApprovalID] = ap
		res.Events = append(res.Events, model.SessionEvent{
			SchemaVersion:     3,
			SessionID:         s.Record.SessionID,
			TsMs:              nowMs,
			TurnID:            ap.TurnID,
			Kind:              model.EventApprovalRequested,
			ApprovalRequested: &ap,
		})
		res.Notification = &model.HostNotification{
			Kind:         model.NotificationKindNeedsApproval,
			SessionID:    s.Record.SessionID,
			Title:        effectiveTitle(s),
			Body:         firstNonEmpty(ap.Title, ap.Summary, "需要审批确认"),
			CollapseKey:  "approval:" + ap.ApprovalID,
			HighPriority: true,
			CreatedAtMs:  nowMs,
		}
		res.DirectoryDirty = true
		res.DirectoryImmediate = true

	case model.FactApprovalResolved:
		ap := f.Approval
		delete(s.PendingApprovals, ap.ApprovalID)
		res.Events = append(res.Events, model.SessionEvent{
			SchemaVersion:    3,
			SessionID:        s.Record.SessionID,
			TsMs:             nowMs,
			TurnID:           ap.TurnID,
			Kind:             model.EventApprovalResolved,
			ApprovalResolved: &ap,
		})
		res.DirectoryDirty = true
		res.DirectoryImmediate = true

	case model.FactInputRequested:
		s.PendingInputs[f.RequestID] = f.Prompt
		res.DirectoryDirty = true
		res.DirectoryImmediate = true

	case model.FactInputResolved:
		delete(s.PendingInputs, f.RequestID)
		res.DirectoryDirty = true
		res.DirectoryImmediate = true

	case model.FactContextUsageUpdated:
		cu := f.Usage
		s.ContextUsage = &cu

	case model.FactSubagentGraphUpdated:
		g := f.Graph
		s.SubagentGraph = &g

	case model.FactCapabilitiesUpdated:
		s.Record.Capabilities = f.Capabilities
		s.Record.ReadonlyHint = f.ReadonlyHint
		res.DirectoryDirty = true
	}

	updatePhase(s, nowMs, &res)
	return res
}

// applyActivityObserved implements every level-triggered foreground transition in #459 §3.
func applyActivityObserved(s *SessionState, f model.FactActivityObserved, nowMs int64, res *ReduceResult) {
	if f.State == model.ActivityHealthy {
		// #466 P0(c): Account-level LS recovery clears DriverUnhealthy without altering Foreground;
		// FGUnknown sessions still wait for their own per-session Busy/Idle observation.
		if s.DriverUnhealthy {
			s.DriverUnhealthy = false
			res.DirectoryDirty = true
		}
		return
	}
	if f.State == model.ActivityUnknown {
		s.DriverUnhealthy = true
		// #459 §2 & §3: Only busy sessions (foreground != None || children_busy > 0) enter FGUnknown;
		// IDLE sessions remain IDLE (with DriverUnhealthy=true freezing dequeue).
		if s.Foreground.Kind == FGUnknown {
			return
		}
		if s.Foreground.Kind == FGNone && len(s.ChildrenBusy) == 0 {
			return
		}
		saved := s.Foreground.clone()
		s.Foreground = ForegroundSlot{
			Kind:        FGUnknown,
			StartedAtMs: nowMs,
			Reason:      firstNonEmpty(f.Reason, "桌面端未连接"),
			Saved:       saved,
		}
		res.DirectoryDirty = true
		res.DirectoryImmediate = true
		return
	}

	// Driver is healthy again (received Busy or Idle).
	if s.DriverUnhealthy {
		s.DriverUnhealthy = false
		res.DirectoryDirty = true
	}
	// If recovering from FGUnknown, restore saved foreground state before applying Busy/Idle (#459 §3).
	if s.Foreground.Kind == FGUnknown {
		if s.Foreground.Saved != nil {
			s.Foreground = *s.Foreground.Saved
		} else {
			s.Foreground = ForegroundSlot{Kind: FGNone}
		}
		s.Foreground.IdleConfirmCount = 0
		res.DirectoryDirty = true
		res.DirectoryImmediate = true
	}

	switch f.State {
	case model.ActivityBusy:
		if s.AttentionFlags&model.AttentionError != 0 {
			s.AttentionFlags &^= model.AttentionError
			s.AttentionSummary = ""
			res.DirectoryDirty = true
			res.DirectoryImmediate = true
		}
		switch s.Foreground.Kind {
		case FGNone:
			s.Foreground = ForegroundSlot{
				Kind:           FGActive,
				Provenance:     ProvenanceObserved,
				StartedAtMs:    nowMs,
				LastEvidenceMs: nowMs,
				Reason:         firstNonEmpty(f.Reason, "桌面端运行中"),
			}
			res.DirectoryDirty = true
			res.DirectoryImmediate = true
		case FGDispatching:
			s.Foreground.Kind = FGActive
			s.Foreground.Provenance = ProvenanceOurs
			s.Foreground.Dispatched = true
			s.Foreground.HasEvidenceAfterDispatch = true
			s.Foreground.IdleConfirmCount = 0
			s.Foreground.LastEvidenceMs = nowMs
			s.Foreground.Reason = firstNonEmpty(f.Reason, "正在回复")
			if s.Foreground.QueueItemID != "" {
				if removeQueueItemByID(&s.Queue, s.Foreground.QueueItemID) {
					s.Foreground.QueueItemID = ""
					res.QueueDirty = true
				}
			}
			res.DirectoryDirty = true
			res.DirectoryImmediate = true
		case FGActive:
			s.Foreground.IdleConfirmCount = 0
			s.Foreground.LastEvidenceMs = nowMs
			if s.Foreground.Provenance == ProvenanceOurs {
				s.Foreground.HasEvidenceAfterDispatch = true
			}
		case FGCancelling:
			// Still busy while cancelling; wait for Idle or 10s timeout.
		}

	case model.ActivityIdle:
		switch s.Foreground.Kind {
		case FGNone:
			resolveActiveRetryNotices(s, true, nowMs, res)
			// #520 N1 safety net for snapshot drivers (e.g. Antigravity): clear stale PendingInputs on Idle.
			if !s.Record.Capabilities.TurnLifecycleEvents && len(s.PendingInputs) > 0 {
				s.PendingInputs = make(map[string]string)
				res.DirectoryDirty = true
				res.DirectoryImmediate = true
			}
			// #526 P1-GW-6: For snapshot drivers restored after restart with a persisted FlushOnIdle item,
			// trigger flush ONLY once LS confirms ActivityIdle while FGNone!
			if _, hasPending := FindPendingFlushItem(s); hasPending {
				res.TriggerFlushOnIdle = true
			}
		case FGDispatching:
			// #459 §3: Dispatching + Idle MUST NOT complete unless T2 evidence was already observed!
			if !s.Foreground.HasEvidenceAfterDispatch {
				return
			}
			if f.SourceQuality == model.ActivityQualitySnapshot {
				s.Foreground.IdleConfirmCount++
				if s.Foreground.IdleConfirmCount < SnapshotCloseConfirm {
					return
				}
			}
			completeForeground(s, s.Foreground.TurnID, "completed", "", "", nil, nowMs, res)
		case FGActive:
			if f.SourceQuality == model.ActivityQualitySnapshot {
				s.Foreground.IdleConfirmCount++
				if s.Foreground.IdleConfirmCount < SnapshotCloseConfirm {
					return
				}
			}
			completeForeground(s, s.Foreground.TurnID, "completed", "", "", nil, nowMs, res)
		case FGCancelling:
			// #459 §3: Cancelling + Idle -> None, outcome=cancelled, NO TurnDone notification!
			completeForeground(s, s.Foreground.TurnID, "cancelled", "", "", nil, nowMs, res)
		}
	}
}

// CheckStartingTimeout enforces the DISPATCHING deadline (#459 §3):
// If Foreground stays FGDispatching past DeadlineMs without Busy or T2 evidence,
// marks its queue item NEEDS_CONFIRM, clears Foreground to FGNone, sets AttentionError, and pauses queue.
func CheckStartingTimeout(s *SessionState, nowMs int64) ReduceResult {
	var res ReduceResult
	if s.Foreground.Kind != FGDispatching ||
		s.Foreground.HasEvidenceAfterDispatch ||
		s.Foreground.DeadlineMs <= 0 ||
		nowMs < s.Foreground.DeadlineMs {
		return res
	}
	turnID := s.Foreground.TurnID
	if s.Foreground.QueueItemID != "" {
		for i := range s.Queue.Items {
			if s.Queue.Items[i].ItemID == s.Foreground.QueueItemID {
				s.Queue.Items[i].State = model.QueueItemStateNeedsConfirm
				s.Queue.Items[i].UpdatedAtMs = nowMs
				s.Queue.Version++
				res.QueueDirty = true
				break
			}
		}
	}
	s.Foreground = ForegroundSlot{Kind: FGNone}
	s.AttentionFlags |= model.AttentionError
	s.AttentionSummary = "启动超时，请确认状态后重试"
	if len(s.Queue.Items) > 0 {
		s.Queue.Paused = true
		s.QueuePausedBySystem = true
		s.Queue.PausedReason = "启动超时，队列已暂停"
		s.Queue.Version++
		res.QueueDirty = true
	}
	res.Events = append(res.Events, model.SessionEvent{
		SchemaVersion: 3,
		SessionID:     s.Record.SessionID,
		TsMs:          nowMs,
		TurnID:        turnID,
		Kind:          model.EventTurnCompleted,
		TurnCompleted: &model.TurnCompletedPayload{
			TurnID:       turnID,
			Outcome:      "failed",
			ErrorClass:   "timeout",
			ErrorMessage: s.AttentionSummary,
		},
	})
	res.DirectoryDirty = true
	res.DirectoryImmediate = true
	updatePhase(s, nowMs, &res)
	return res
}

// CheckCancellingTimeout enforces the 10s Cancelling deadline (#459 §3):
// If Idle hasn't arrived within 10s, restores Active and appends a visible notice ("停止超时，会话仍在运行").
func CheckCancellingTimeout(s *SessionState, nowMs int64) ReduceResult {
	var res ReduceResult
	if s.Foreground.Kind != FGCancelling || s.Foreground.DeadlineMs <= 0 || nowMs < s.Foreground.DeadlineMs {
		return res
	}
	if s.Foreground.Saved != nil {
		s.Foreground = *s.Foreground.Saved
		if s.Foreground.Kind == FGDispatching {
			s.Foreground.Kind = FGActive
		}
	} else {
		s.Foreground = ForegroundSlot{
			Kind:           FGActive,
			Provenance:     ProvenanceObserved,
			StartedAtMs:    nowMs,
			LastEvidenceMs: nowMs,
			Reason:         "运行中",
		}
	}
	s.Foreground.IdleConfirmCount = 0
	s.Foreground.LastEvidenceMs = nowMs
	// #520 Cancel-Then-Dispatch boundary rule 6: on 10s cancel timeout, clear FlushOnIdle so the item
	// stays safely queued at #1 without unexpectedly firing later.
	if clearFlushOnIdle(&s.Queue, nowMs) {
		res.QueueDirty = true
		qCopy := s.Queue
		qCopy.Items = append([]model.QueueItem(nil), s.Queue.Items...)
		res.Events = append(res.Events, model.SessionEvent{
			SchemaVersion: 3,
			SessionID:     s.Record.SessionID,
			TsMs:          nowMs,
			Kind:          model.EventDetailPatch,
			DetailPatch:   &model.SessionDetailPatch{Queue: &qCopy},
		})
	}
	notice := model.Item{
		ItemID:      fmt.Sprintf("cancel_timeout:%d", nowMs),
		Kind:        model.ItemKindSystemNotice,
		Status:      model.ItemStatusFailed,
		Text:        "停止超时，会话仍在运行",
		StartedAtMs: nowMs,
		UpdatedAtMs: nowMs,
	}
	s.ItemIndex[notice.ItemID] = len(s.Items)
	s.Items = append(s.Items, notice)
	res.Events = append(res.Events, model.SessionEvent{
		SchemaVersion: 3,
		SessionID:     s.Record.SessionID,
		TsMs:          nowMs,
		ItemID:        notice.ItemID,
		Kind:          model.EventItemUpsert,
		ItemUpsert:    &notice,
	})
	res.DirectoryDirty = true
	res.DirectoryImmediate = true
	updatePhase(s, nowMs, &res)
	return res
}

// CheckExternalTurnNoEvidenceTimeout is the 10-minute safety guard for snapshot drivers (#466 P1-1):
// if Foreground is FGActive and healthy but receives no Busy/agent output for 10m, transition to
// FGUnknown("状态丢失") WITHOUT fabricating a completion, WITHOUT notifying, and WITHOUT dequeuing!
func CheckExternalTurnNoEvidenceTimeout(s *SessionState, nowMs int64) ReduceResult {
	var res ReduceResult
	if s.Record.Capabilities.TurnLifecycleEvents || s.DriverUnhealthy || s.Foreground.Kind != FGActive {
		return res
	}
	lastEv := s.Foreground.LastEvidenceMs
	if s.Foreground.StartedAtMs > lastEv {
		lastEv = s.Foreground.StartedAtMs
	}
	if lastEv <= 0 || nowMs-lastEv < ExternalTurnNoEvidenceTimeoutMs {
		return res
	}
	saved := s.Foreground.clone()
	s.Foreground = ForegroundSlot{
		Kind:        FGUnknown,
		StartedAtMs: nowMs,
		Reason:      "状态丢失",
		Saved:       saved,
	}
	res.DirectoryDirty = true
	res.DirectoryImmediate = true
	updatePhase(s, nowMs, &res)
	return res
}

func hasDisplayTasks(s *SessionState) bool {
	if len(s.LiveTasks) > 0 {
		return true
	}
	for _, list := range s.ChildrenTasks {
		if len(list) > 0 {
			return true
		}
	}
	return false
}

func collectDisplayTasks(s *SessionState) []model.LiveTask {
	total := len(s.LiveTasks)
	for _, list := range s.ChildrenTasks {
		total += len(list)
	}
	if total == 0 {
		return nil
	}
	out := make([]model.LiveTask, 0, total)
	seen := make(map[string]bool, total)
	for _, t := range s.LiveTasks {
		if t.TaskID != "" && !seen[t.TaskID] {
			seen[t.TaskID] = true
			out = append(out, t)
		}
	}
	for _, list := range s.ChildrenTasks {
		for _, t := range list {
			if t.TaskID != "" && !seen[t.TaskID] {
				seen[t.TaskID] = true
				out = append(out, t)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAtMs != out[j].CreatedAtMs {
			return out[i].CreatedAtMs < out[j].CreatedAtMs
		}
		return out[i].TaskID < out[j].TaskID
	})
	return out
}

func earliestDisplayTaskCreatedAt(s *SessionState) int64 {
	var minTs int64
	for _, t := range s.LiveTasks {
		if t.CreatedAtMs > 0 && (minTs == 0 || t.CreatedAtMs < minTs) {
			minTs = t.CreatedAtMs
		}
	}
	for _, list := range s.ChildrenTasks {
		for _, t := range list {
			if t.CreatedAtMs > 0 && (minTs == 0 || t.CreatedAtMs < minTs) {
				minTs = t.CreatedAtMs
			}
		}
	}
	return minTs
}

func liveTaskMapEqual(a, b map[string]model.LiveTask) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if bv, ok := b[k]; !ok || bv != v {
			return false
		}
	}
	return true
}

func liveTaskSliceEqual(a, b []model.LiveTask) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func pruneExpiredTasks(s *SessionState, nowMs int64) bool {
	changed := false
	for id, t := range s.LiveTasks {
		if t.DeadlineAtMs > 0 && nowMs >= t.DeadlineAtMs {
			delete(s.LiveTasks, id)
			changed = true
		}
	}
	for cid, list := range s.ChildrenTasks {
		kept := list[:0]
		for _, t := range list {
			if t.DeadlineAtMs > 0 && nowMs >= t.DeadlineAtMs {
				changed = true
				continue
			}
			kept = append(kept, t)
		}
		if len(kept) == 0 {
			delete(s.ChildrenTasks, cid)
		} else if len(kept) != len(list) {
			s.ChildrenTasks[cid] = kept
		}
	}
	return changed
}

// applyTasksObserved replaces s.LiveTasks with the full level-triggered task table (#476/#478).
// Display-only: NEVER emits TurnCompleted or HostNotification, NEVER touches control-plane!
func applyTasksObserved(s *SessionState, f model.FactTasksObserved, nowMs int64, res *ReduceResult) {
	pruned := pruneExpiredTasks(s, nowMs)
	next := make(map[string]model.LiveTask, len(f.Tasks))
	ownTitle := effectiveTitle(s)
	for _, t := range f.Tasks {
		if t.TaskID == "" {
			continue
		}
		if t.DeadlineAtMs > 0 && nowMs >= t.DeadlineAtMs {
			continue
		}
		if t.OwnerTitle == "" {
			t.OwnerTitle = ownTitle
		}
		next[t.TaskID] = t
	}
	if !liveTaskMapEqual(s.LiveTasks, next) || pruned {
		s.LiveTasks = next
		res.DirectoryDirty = true
		res.DirectoryImmediate = true
	}
}

// CheckExpiredTasks deterministically prunes tasks whose DeadlineAtMs has passed (#476/#478).
// Display-only: NEVER emits TurnCompleted or HostNotification!
func CheckExpiredTasks(s *SessionState, nowMs int64) ReduceResult {
	var res ReduceResult
	if !pruneExpiredTasks(s, nowMs) {
		return res
	}
	res.DirectoryDirty = true
	res.DirectoryImmediate = true
	updatePhase(s, nowMs, &res)
	return res
}

func formatDisplayTasksPhase(tasks []model.LiveTask, sessionTitle string) (string, string) {
	if len(tasks) == 0 {
		return model.SessionPhaseRunning.Label(), ""
	}
	var firstCmd *model.LiveTask
	for i := range tasks {
		if tasks[i].Kind == model.TaskKindCommand {
			if firstCmd == nil {
				firstCmd = &tasks[i]
			}
		}
	}
	if firstCmd != nil {
		label := "后台任务运行中"
		if len(tasks) > 1 {
			label = fmt.Sprintf("后台任务运行中 (%d)", len(tasks))
		}
		prefix := ""
		if firstCmd.OwnerTitle != "" && firstCmd.OwnerTitle != sessionTitle {
			prefix = firstCmd.OwnerTitle + " · "
		}
		return label, prefix + "后台命令执行中"
	}
	// All tasks are Timer / Cron: pick earliest TriggerAtMs > 0 (or first task).
	chosen := tasks[0]
	for _, t := range tasks {
		if t.TriggerAtMs > 0 && (chosen.TriggerAtMs == 0 || t.TriggerAtMs < chosen.TriggerAtMs) {
			chosen = t
		}
	}
	prefix := ""
	if chosen.OwnerTitle != "" && chosen.OwnerTitle != sessionTitle {
		prefix = chosen.OwnerTitle + " · "
	}
	if chosen.TriggerAtMs > 0 {
		return "定时任务待触发", fmt.Sprintf("%s%s 触发", prefix, time.UnixMilli(chosen.TriggerAtMs).Local().Format("15:04"))
	}
	return "定时任务待触发", prefix + "周期任务"
}

// MergeDraftCAS implements lockless non-destructive CAS draft merging.
func MergeDraftCAS(cur model.SessionDraft, reqText string, reqAtts []model.AttachmentRef, baseRev uint64, deviceID string, nowMs int64) (model.SessionDraft, bool) {
	next := cur
	next.Rev = cur.Rev + 1
	next.UpdatedByDevice = deviceID
	next.UpdatedAtMs = nowMs

	sameDevice := deviceID != "" && cur.UpdatedByDevice == deviceID
	if baseRev == 0 || baseRev == cur.Rev || sameDevice {
		next.Text = reqText
		next.Attachments = append([]model.AttachmentRef(nil), reqAtts...)
		return next, false
	}

	merged := true
	curT := strings.TrimSpace(cur.Text)
	reqT := strings.TrimSpace(reqText)
	switch {
	case curT == "":
		next.Text = reqText
	case reqT == "" || curT == reqT:
		next.Text = cur.Text
	default:
		next.Text = cur.Text + "\n---\n" + reqText
	}

	seen := make(map[string]bool, len(cur.Attachments)+len(reqAtts))
	union := make([]model.AttachmentRef, 0, len(cur.Attachments)+len(reqAtts))
	for _, a := range cur.Attachments {
		if !seen[a.BlobID] {
			seen[a.BlobID] = true
			union = append(union, a)
		}
	}
	for _, a := range reqAtts {
		if !seen[a.BlobID] {
			seen[a.BlobID] = true
			union = append(union, a)
		}
	}
	next.Attachments = union
	return next, merged
}

// ClearDraftOnSubmit clears draft iff clearDraft && (baseDraftRev == 0 || baseDraftRev == cur.Rev).
func ClearDraftOnSubmit(cur model.SessionDraft, clearDraft bool, baseDraftRev uint64, deviceID string, nowMs int64) (model.SessionDraft, bool) {
	if !clearDraft {
		return cur, false
	}
	if baseDraftRev != 0 && baseDraftRev != cur.Rev {
		return cur, false
	}
	if cur.Text == "" && len(cur.Attachments) == 0 {
		return cur, false
	}
	return model.SessionDraft{
		SessionID:       cur.SessionID,
		Text:            "",
		Attachments:     nil,
		Rev:             cur.Rev + 1,
		UpdatedByDevice: deviceID,
		UpdatedAtMs:     nowMs,
	}, true
}

// DeriveRunsFromChildrenBusy synthesizes display-only RunInfo entries from ChildrenBusy and display tasks (#459, #478).
func DeriveRunsFromChildrenBusy(s *SessionState) []model.RunInfo {
	tasks := collectDisplayTasks(s)
	if len(s.ChildrenBusy) == 0 && len(tasks) == 0 {
		return nil
	}
	ids := make([]string, 0, len(s.ChildrenBusy))
	for cid := range s.ChildrenBusy {
		ids = append(ids, cid)
	}
	sort.Strings(ids)
	out := make([]model.RunInfo, 0, len(ids)+len(tasks))
	for _, cid := range ids {
		out = append(out, model.RunInfo{
			RunID:          cid,
			SessionID:      s.Record.SessionID,
			Kind:           model.RunKindSubagent,
			State:          model.RunStateOpen,
			Source:         model.RunSourceSnapshot,
			Label:          s.ChildrenBusy[cid],
			ChildSessionID: cid,
		})
	}
	for _, t := range tasks {
		lbl := t.Label
		if lbl == "" {
			lbl = string(t.Kind)
		}
		if t.OwnerTitle != "" && t.OwnerTitle != effectiveTitle(s) {
			lbl = t.OwnerTitle + " · " + lbl
		}
		out = append(out, model.RunInfo{
			RunID:      t.TaskID,
			SessionID:  s.Record.SessionID,
			Kind:       model.RunKindBackgroundTask,
			State:      model.RunStateOpen,
			Source:     model.RunSourceSnapshot,
			Label:      lbl,
			OpenedAtMs: t.CreatedAtMs,
		})
	}
	return out
}

func formatChildrenReason(children map[string]string) string {
	if len(children) == 0 {
		return ""
	}
	names := make([]string, 0, len(children))
	for _, n := range children {
		n = strings.TrimSpace(n)
		if n != "" {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		return fmt.Sprintf("%d 个子代理工作中", len(children))
	}
	if len(names) <= 2 {
		return "子代理 " + strings.Join(names, ", ") + " 工作中"
	}
	return fmt.Sprintf("子代理 %s 等 %d 个工作中", strings.Join(names[:2], ", "), len(names))
}

// BuildSessionRow projects a compact SessionRow from SessionState (#459).
// PhaseReason NEVER includes ticking elapsed seconds (D10 compliant).
func BuildSessionRow(s *SessionState) model.SessionRow {
	title := effectiveTitle(s)
	pinned, starred, archived := s.RemotePinned, s.RemoteStarred, s.RemoteArchived
	if s.Annotation != nil {
		if s.Annotation.Pinned != nil {
			pinned = *s.Annotation.Pinned
		}
		if s.Annotation.Starred != nil {
			starred = *s.Annotation.Starred
		}
		if s.Annotation.Archived != nil {
			archived = *s.Annotation.Archived
		}
	}

	activeChildren := int32(len(s.ChildrenBusy))
	displayTasks := collectDisplayTasks(s)
	// #485 P2-GW-1: ActiveRuns counts ONLY active foreground + subagent reasoning (never display-only tasks)
	// so projection.ComputeSection can distinguish tier-1 active reasoning from tier-2 pending tasks cleanly.
	activeRuns := activeChildren
	if s.Foreground.Kind == FGActive || s.Foreground.Kind == FGDispatching || s.Foreground.Kind == FGCancelling {
		activeRuns++
	}

	phaseLabel := s.Phase.Label()
	phaseReason := ""
	switch s.Phase {
	case model.SessionPhaseRunning:
		if s.Foreground.Kind == FGNone && activeChildren == 0 && len(displayTasks) > 0 {
			phaseLabel, phaseReason = formatDisplayTasksPhase(displayTasks, title)
		} else if s.Foreground.Kind == FGNone && activeChildren > 0 {
			phaseLabel = fmt.Sprintf("子代理运行中 (%d)", activeChildren)
			phaseReason = formatChildrenReason(s.ChildrenBusy)
			if len(displayTasks) > 0 {
				phaseReason = fmt.Sprintf("%s · %d 项待触发任务", phaseReason, len(displayTasks))
			}
		} else {
			base := firstNonEmpty(s.Foreground.Reason, "正在回复")
			if activeChildren > 0 {
				phaseReason = fmt.Sprintf("%s · %d 个子代理工作中", base, activeChildren)
			} else {
				phaseReason = base
			}
			if len(displayTasks) > 0 {
				phaseReason = fmt.Sprintf("%s · %d 项任务", phaseReason, len(displayTasks))
			}
		}
	case model.SessionPhaseStarting:
		phaseReason = "正在启动"
	case model.SessionPhaseCancelling:
		phaseReason = firstNonEmpty(s.Foreground.Reason, "已发送停止信号")
	case model.SessionPhaseUnknown:
		phaseReason = firstNonEmpty(s.Foreground.Reason, "桌面端未连接")
	}

	modelLabel := ""
	if s.Record.ActiveConfig.Model != nil {
		modelLabel = firstNonEmpty(s.Record.ActiveConfig.Model.DisplayLabel, s.Record.ActiveConfig.Model.ModelID)
	}
	row := model.SessionRow{
		SessionID:            s.Record.SessionID,
		WorkspaceID:          s.Record.WorkspaceID,
		WorkspaceName:        s.WorkspaceName,
		AgentID:              s.Record.AgentID,
		AccountID:            s.Record.AccountID,
		AccountLabel:         s.AccountLabel,
		Title:                title,
		Phase:                s.Phase,
		PhaseLabel:           phaseLabel,
		PhaseSinceMs:         s.PhaseSinceMs,
		PhaseReason:          phaseReason,
		ActionMask:           ComputeActionMask(s),
		ActionBlockReason:    ComputeActionBlockReason(s),
		AttentionFlags:       s.AttentionFlags,
		AttentionSummary:     s.AttentionSummary,
		PendingApprovalCount: int32(len(s.PendingApprovals)),
		PendingInputCount:    int32(len(s.PendingInputs)),
		QueueCount:           int32(len(s.Queue.Items)),
		QueuePaused:          s.Queue.Paused,
		ActiveChildren:       activeChildren,
		ActiveRuns:           activeRuns,
		ActiveModelLabel:     modelLabel,
		HasDraft:             strings.TrimSpace(s.Draft.Text) != "" || len(s.Draft.Attachments) > 0,
		Pinned:               pinned,
		Starred:              starred,
		Archived:             archived,
		Kind:                 s.Record.Kind,
		Origin:               s.Record.Origin,
		ParentSessionID:      s.Lineage.ParentSessionID,
		BranchCount:          s.BranchCount,
		CreatedAtMs:          s.Record.CreatedAtMs,
		UpdatedAtMs:          s.Record.UpdatedAtMs,
	}
	projection.ComputeSection(&row, s.Record.Capabilities.SendMessage)
	return row
}

func effectiveTitle(s *SessionState) string {
	if s.Annotation != nil && s.Annotation.Title != nil && strings.TrimSpace(*s.Annotation.Title) != "" {
		return *s.Annotation.Title
	}
	return firstNonEmpty(s.Record.Title, s.Record.NativeID, s.Record.SessionID)
}

func removeQueueItemByID(q *model.QueueState, itemID string) bool {
	for i, it := range q.Items {
		if it.ItemID == itemID {
			q.Items = append(q.Items[:i], q.Items[i+1:]...)
			for j := range q.Items {
				q.Items[j].Position = int64(j)
			}
			q.Version++
			return true
		}
	}
	return false
}

func restoreQueueItemQueued(q *model.QueueState, itemID string, nowMs int64) bool {
	for i := range q.Items {
		if q.Items[i].ItemID == itemID {
			q.Items[i].State = model.QueueItemStateQueued
			q.Items[i].TurnID = ""
			q.Items[i].UpdatedAtMs = nowMs
			q.Version++
			return true
		}
	}
	return false
}

func formatRetryInProgressText(attempt, maxAttempts int32) string {
	if maxAttempts > 0 {
		return fmt.Sprintf("正在自动重试 (%d/%d)...", attempt, maxAttempts)
	}
	return fmt.Sprintf("正在自动重试（第 %d 次）...", attempt)
}

func findActiveRetryNoticeIndex(s *SessionState) int {
	for i := len(s.Items) - 1; i >= 0; i-- {
		it := s.Items[i]
		if it.Kind == model.ItemKindRetryNotice && it.RetryInfo != nil && it.RetryInfo.IsRetrying {
			return i
		}
		if it.Kind == model.ItemKindUserMessage {
			break
		}
	}
	return -1
}

func resolveActiveRetryNotices(s *SessionState, recovered bool, nowMs int64, res *ReduceResult) {
	for i := range s.Items {
		it := &s.Items[i]
		if it.Kind != model.ItemKindRetryNotice || it.RetryInfo == nil || !it.RetryInfo.IsRetrying {
			continue
		}
		ri := *it.RetryInfo
		ri.IsRetrying = false
		if recovered {
			ri.RecoveredAttempts = ri.RetryingAttempt
			it.Status = model.ItemStatusCompleted
			it.Text = fmt.Sprintf("已自动重试恢复（%d 次）", ri.RetryingAttempt)
		} else {
			it.Status = model.ItemStatusFailed
			it.Text = fmt.Sprintf("自动重试失败（共 %d 次）", ri.RetryingAttempt)
		}
		it.RetryInfo = &ri
		it.UpdatedAtMs = nowMs
		cp := *it
		res.Events = append(res.Events, model.SessionEvent{
			SchemaVersion: 3,
			SessionID:     s.Record.SessionID,
			TsMs:          nowMs,
			TurnID:        cp.TurnID,
			StepID:        cp.StepID,
			ItemID:        cp.ItemID,
			Kind:          model.EventItemUpsert,
			ItemUpsert:    &cp,
		})
	}
}

func isAgentOutputItemKind(k model.ItemKind) bool {
	switch k {
	case model.ItemKindMarkdown,
		model.ItemKindThinking,
		model.ItemKindToolCall,
		model.ItemKindTerminalOutput,
		model.ItemKindFileDiff,
		model.ItemKindArtifact,
		model.ItemKindSubagentSpawn:
		return true
	default:
		return false
	}
}

// findAbsorbableUserItem locates the earliest unmatched gateway usr_* item within 15m
// that corresponds to an incoming transcript USER_INPUT item (1:1 absorption; #432 P0-3, #534/#535).
func findAbsorbableUserItem(s *SessionState, incoming model.Item, nowMs int64) int {
	if incoming.Kind != model.ItemKindUserMessage || strings.HasPrefix(incoming.ItemID, "usr_") {
		return -1
	}
	incText := strings.TrimSpace(incoming.Text)
	const windowMs int64 = 15 * 60_000
	for i, existing := range s.Items {
		if existing.Kind != model.ItemKindUserMessage || !strings.HasPrefix(existing.ItemID, "usr_") {
			continue
		}
		if s.AbsorbedUserItems != nil && s.AbsorbedUserItems[existing.ItemID] {
			continue
		}
		if existing.StartedAtMs > 0 && nowMs-existing.StartedAtMs > windowMs {
			continue
		}
		exText := strings.TrimSpace(existing.Text)
		if exText != "" {
			if incText == exText || strings.HasPrefix(incText, exText) {
				return i
			}
		} else if incText == "" && len(existing.Attachments) > 0 && len(existing.Attachments) == len(incoming.Attachments) {
			return i
		}
	}
	return -1
}

func clearFlushOnIdle(q *model.QueueState, nowMs int64) bool {
	changed := false
	for i := range q.Items {
		if q.Items[i].FlushOnIdle {
			q.Items[i].FlushOnIdle = false
			q.Items[i].UpdatedAtMs = nowMs
			changed = true
		}
	}
	if changed {
		q.Version++
	}
	return changed
}

// FindPendingFlushItem returns the index of the first QUEUED item marked FlushOnIdle (#520).
func FindPendingFlushItem(s *SessionState) (int, bool) {
	for i, it := range s.Queue.Items {
		if it.FlushOnIdle && it.State == model.QueueItemStateQueued {
			return i, true
		}
	}
	return -1, false
}

func recordReferencedFile(s *SessionState, raw string) bool {
	if s == nil {
		return false
	}
	norm, ok := vfs.NormalizeFileURI(raw)
	if !ok {
		return false
	}
	if s.ReferencedFiles == nil {
		s.ReferencedFiles = make(map[string]struct{})
	}
	if _, exists := s.ReferencedFiles[norm]; exists {
		return false
	}
	if len(s.ReferencedFiles) >= MaxReferencedFilesPerSession {
		return false
	}
	s.ReferencedFiles[norm] = struct{}{}
	return true
}

// recordReferencedFilesFromItem collects explicitly referenced file paths ONLY from
// ItemKindMarkdown (file:// links), ItemKindArtifact (absolute RelativePath), and
// ItemKindUserMessage (Attachments[].FilePath + file:// links). NEVER scans tool/terminal/thinking/system output (#557).
func recordReferencedFilesFromItem(s *SessionState, item model.Item) {
	if s == nil {
		return
	}
	switch item.Kind {
	case model.ItemKindMarkdown:
		for _, p := range vfs.ExtractReferencedFilePaths(item.Text) {
			recordReferencedFile(s, p)
		}
	case model.ItemKindArtifact:
		if item.Artifact != nil && item.Artifact.RelativePath != "" {
			recordReferencedFile(s, item.Artifact.RelativePath)
		}
	case model.ItemKindUserMessage:
		for _, att := range item.Attachments {
			if att.FilePath != "" {
				recordReferencedFile(s, att.FilePath)
			}
		}
		for _, p := range vfs.ExtractReferencedFilePaths(item.Text) {
			recordReferencedFile(s, p)
		}
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
