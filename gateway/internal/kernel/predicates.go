package kernel

import (
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// Four-layer orthogonal control-plane predicates (#520 v3.1.3):
// Single source of truth shared by ComputeActionMask, ComputeActionBlockReason, and all RPC gates.
// Strictly reads ONLY T1 control-plane state.

// HardGate reports whether the session is fundamentally capable of sending turns right now.
func HardGate(s *SessionState) bool {
	return CanEnqueue(s) && !s.AwaitingInputScan && !s.DriverUnhealthy && !s.RuntimeBlocked
}

// A local lease may expire while an independent native turn still owns the session.
func SlotFree(s *SessionState) bool {
	return s.Foreground.Kind == FGNone && len(s.liveNative) == 0
}

// CanAcceptForegroundTurn (ActionDispatchNow = 8): explicit user dispatch ("立即发送" / queue flush).
// Explicit dispatch may bypass a manual pause, queued work and busy children,
// but desktop identity changes require review even for an idle session.
func CanAcceptForegroundTurn(s *SessionState) bool {
	return HardGate(s) &&
		!s.Queue.NeedsReview && SlotFree(s) &&
		len(s.PendingApprovals) == 0 &&
		len(s.PendingInputs) == 0
}

// CanAutoDispatch (ActionSendNow = 4): single-click AUTO send dispatches immediately (without enqueueing).
// #534/#535: Intentionally does NOT block on ChildrenBusy > 0 (matches desktop behavior);
// explicit queued items still wait for ChildrenBusy == 0 via ShouldScheduleDequeue / DequeuePredicate!
func CanAutoDispatch(s *SessionState) bool {
	return canAutoDispatchWithQueue(s, s.Queue)
}

func canAutoDispatchWithQueue(s *SessionState, q model.QueueState) bool {
	return CanAcceptForegroundTurn(s) && !q.Paused && len(q.Items) == 0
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

func canAutoSteer(s *SessionState) bool {
	return CanSteer(s) && !s.Queue.Paused && !s.Queue.NeedsReview && len(s.Queue.Items) == 0
}

// CanInterruptForeground (ActionInterrupt = 1): true ONLY when the foreground slot itself is interruptible.
// NEVER set when Foreground==FGNone (even if ChildrenBusy > 0) so no fake red stop button appears!
func CanInterruptForeground(s *SessionState) bool {
	if s.Record.Kind == model.SessionKindSubagent || s.Record.Capabilities.Interrupt == model.InterruptCapabilityNone || s.DriverUnhealthy {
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
	return !s.Record.SourceReadOnly && s.Record.Kind != model.SessionKindSubagent && s.Record.Capabilities.SendMessage
}

// ComputeActionMask computes the 6-bit server-authoritative action bitmask for clients (#518/#519/#520).
func ComputeActionMask(s *SessionState) uint32 {
	if s.Record.SourceReadOnly {
		return 0
	}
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
	if s.AwaitingInputScan {
		return "正在核对桌面端待回答问题，可先排队后续消息"
	}
	if len(s.PendingInputs) > 0 && uniqueTextRequest(s) == "" {
		return "桌面端正在等待选择，请在电脑端确认（可先排队后续消息）"
	}
	if CanAcceptForegroundTurn(s) || CanSteer(s) || CanInterruptAndSend(s) {
		return ""
	}
	if !s.Record.Capabilities.SendMessage {
		return firstNonEmpty(s.Record.ReadonlyHint, "只读会话，不支持发送消息")
	}
	if s.RuntimeBlocked {
		return firstNonEmpty(s.RuntimeBlockReason, "请在桌面端检查登录和额度")
	}
	if s.Queue.NeedsReview {
		return "请先确认并恢复队列"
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

func (s *SessionState) canDispatchItem(it model.QueueItem) bool {
	// Edits are allowed during delivery, but cannot replace its reservation.
	v := queueVersion{it.ItemID, it.EditRev}
	// A late cancel reply may race a natural completion. Only a live
	// reservation permits the marked revision to follow that completion.
	if it.CancelRev != nil && *it.CancelRev == it.EditRev && s.cancels[v] == nil {
		return false
	}
	return it.State == model.QueueItemStateQueued && it.SteerRev == nil && !s.steering[v]
}

// ShouldScheduleDequeue is the level-triggered condition for scheduling queue dispatch (#459/#520):
// CanAcceptForegroundTurn && children_busy==0 && !paused && head item is QUEUED.
func ShouldScheduleDequeue(s *SessionState) bool {
	if !CanDispatchNow(s) {
		return false
	}
	return !s.Queue.Paused &&
		len(s.Queue.Items) > 0 &&
		s.canDispatchItem(s.Queue.Items[0])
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
	s.AttentionFlags &^= model.AttentionFlagInput
	if len(s.PendingInputs) > 0 {
		s.AttentionFlags |= model.AttentionFlagInput
	}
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

func uniqueTextRequest(s *SessionState) string {
	if s.Record.Capabilities.InteractiveInput != model.InputCapabilityNativeRPC || len(s.PendingInputs) != 1 {
		return ""
	}
	for id, in := range s.PendingInputs {
		if in.ReplyMode == model.InputReplyModeText && in.Source == model.InputSourceLiveRPC {
			return id
		}
	}
	return ""
}
