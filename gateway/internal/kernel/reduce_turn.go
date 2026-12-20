package kernel

import (
	"fmt"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// External activity during runtime acquisition owns the slot. Undo only the
// reservation, preserving the unsent input for dequeue after external idle.
func preemptUnsent(s *SessionState, now int64, res *ReduceResult) bool {
	fg := s.Foreground
	if fg.Kind != FGDispatching || fg.SendStarted {
		return false
	}
	restoreUnsent(s, now, res)
	s.ForegroundGen++
	s.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceObserved, StartedAtMs: now, LastEvidenceMs: now}
	res.DirectoryDirty = true
	res.DirectoryImmediate = true
	return true
}

func restoreUnsent(s *SessionState, now int64, res *ReduceResult) {
	fg := s.Foreground
	if fg.Unsent != nil {
		it := *fg.Unsent
		it.UpdatedAtMs = now
		s.Queue.Items = append([]model.QueueItem{it}, s.Queue.Items...)
		for i := range s.Queue.Items {
			s.Queue.Items[i].Position = int64(i)
		}
		s.Queue.Version++
		res.QueueDirty = true
	} else if fg.QueueItemID != "" && s.restoreQueueItemQueued(fg, now) {
		res.QueueDirty = true
	}
	if res.QueueDirty {
		q := s.Queue
		q.Items = append([]model.QueueItem(nil), q.Items...)
		res.Events = append(res.Events, model.SessionEvent{TsMs: now, Kind: model.EventDetailPatch, DetailPatch: &model.SessionDetailPatch{Queue: &q}})
	}
}

func matchesForegroundTurn(fg ForegroundSlot, turnID, nativeTurnID string) bool {
	if fg.Kind == FGNone {
		return true
	}
	// Some providers acknowledge the gateway token before the final
	// native identity is available. Either identity can match that send.
	if turnID != "" && turnID == fg.TurnID {
		return true
	}
	return nativeTurnID != "" && nativeTurnID == fg.NativeTurnID
}

// Inspect the saved state without treating a disconnect as resolved.
func (fg *ForegroundSlot) unwrapUnknown() *ForegroundSlot {
	if fg.Kind == FGUnknown && fg.Saved != nil {
		return fg.Saved
	}
	return fg
}

// The original turn owns the dispatch token, payload and starting deadline.
func (fg *ForegroundSlot) underlyingTurn() *ForegroundSlot {
	return fg.unwrapUnknown().evidenceTurn()
}

// Delivery evidence updates the turn we would restore on cancel failure.
// Transcript items alone do not resolve a disconnect.
func (fg *ForegroundSlot) evidenceTurn() *ForegroundSlot {
	if fg.Kind == FGCancelling && fg.Saved != nil {
		return fg.Saved
	}
	return fg
}

func (fg *ForegroundSlot) predatesSend(ts int64) bool {
	return fg.Kind == FGDispatching && fg.SendStarted && ts > 0 && ts < max(fg.StartedAtMs, fg.SendStartedAtMs)
}

// Cancellation can race SendTurn's reply. Use both copies of the identity,
// including the identity accepted while waiting for cancellation.
func cancellingTurn(fg ForegroundSlot, turnID, nativeTurnID string, ts int64) (ForegroundSlot, bool) {
	floor := max(fg.StartedAtMs, fg.SendStartedAtMs)
	if saved := fg.Saved; saved != nil {
		if fg.TurnID != "" && saved.TurnID != "" && fg.TurnID != saved.TurnID ||
			fg.NativeTurnID != "" && saved.NativeTurnID != "" && fg.NativeTurnID != saved.NativeTurnID {
			return fg, false
		}
		fg.TurnID = firstNonEmpty(fg.TurnID, saved.TurnID)
		fg.NativeTurnID = firstNonEmpty(fg.NativeTurnID, saved.NativeTurnID)
		// Keyed lifecycle events can be captured before the cancel click.
		if savedFloor := max(saved.StartedAtMs, saved.SendStartedAtMs); savedFloor > 0 {
			floor = savedFloor
		}
	}
	if ts > 0 && ts < floor {
		return fg, false
	}
	// Codex reports its native ID in both fields. A matching local ID
	// cannot authorize replacing an already accepted native ID.
	if nativeTurnID != "" && fg.NativeTurnID != "" && nativeTurnID != fg.NativeTurnID ||
		turnID != "" && turnID != fg.TurnID && turnID != fg.NativeTurnID {
		return fg, false
	}
	if !matchesForegroundTurn(fg, turnID, nativeTurnID) {
		return fg, false
	}
	if saved := fg.Saved; saved != nil {
		restored := *saved
		restored.TurnID, restored.NativeTurnID = fg.TurnID, fg.NativeTurnID
		restored.Dispatched = saved.Dispatched || fg.Dispatched
		return restored, true
	}
	return fg, true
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
			if s.restoreQueueItemQueued(fg, nowMs) {
				res.QueueDirty = true
			}
		}
	}

	drainEchoes(s, nowMs, res)
	s.Foreground.takeNative()
	s.Foreground = ForegroundSlot{Kind: FGNone}
	s.SettleUntilMs = nowMs + SettleWindowFor(s.Record.Capabilities)
	s.Record.UpdatedAtMs = nowMs

	if usage != nil {
		s.Usage.InputTokens += usage.InputTokens
		s.Usage.OutputTokens += usage.OutputTokens
		s.Usage.CachedInputTokens += usage.CachedInputTokens
		s.Usage.ReasoningTokens += usage.ReasoningTokens
	}

	switch outcome {
	case "quota_exhausted":
		resolveActiveRetryNotices(s, false, nowMs, res)
		s.RuntimeBlocked = true
		s.BlockedModel = fg.ModelID
		s.RuntimeBlockKind = "quota"
		s.RuntimeBlockReason = firstNonEmpty(errMsg, "桌面额度已耗尽")
		s.AttentionFlags |= model.AttentionQuota
		s.AttentionSummary = s.RuntimeBlockReason
		// Persist the failed turn even when the first queued item arrives later.
		res.QuotaExhausted = true
		s.Queue.QuotaBlocked = true
		s.Queue.BlockedAtMs = nowMs
		s.Queue.BlockedModel = fg.ModelID
		if !s.Queue.Paused {
			s.Queue.Paused = true
			s.setQueuePauseSource(true, true)
			s.Queue.PausedReason = "桌面额度受限，队列已暂停"
		}
		s.Queue.Version++
		res.QueueDirty = true
		res.Notification = &model.HostNotification{
			Kind:         model.NotificationKindQuotaExhausted,
			SessionID:    s.Record.SessionID,
			Title:        s.Record.AgentID,
			Body:         blockedBody(s, "额度已用尽"),
			CollapseKey:  "quota:" + s.Record.SessionID,
			HighPriority: true,

			CreatedAtMs: nowMs,
		}
	case "auth_required":
		resolveActiveRetryNotices(s, false, nowMs, res)
		s.RuntimeBlocked = true
		s.RuntimeBlockKind = "auth"
		s.RuntimeBlockReason = firstNonEmpty(errMsg, "请在桌面端重新登录")
		s.AttentionFlags |= model.AttentionAuthRequired
		s.AttentionSummary = s.RuntimeBlockReason
		if len(s.Queue.Items) > 0 && !s.Queue.Paused {
			s.Queue.Paused = true
			s.setQueuePauseSource(true, false)
			s.Queue.PausedReason = "账号认证失效，队列已暂停"
			s.Queue.Version++
			res.QueueDirty = true
		}
		res.Notification = &model.HostNotification{
			Kind:         model.NotificationKindDesktopAuthRequired,
			SessionID:    s.Record.SessionID,
			Title:        s.Record.AgentID,
			Body:         blockedBody(s, "请在桌面端重新登录"),
			CollapseKey:  "auth:" + s.Record.SessionID,
			HighPriority: true,
			CreatedAtMs:  nowMs,
		}
	case "failed":
		resolveActiveRetryNotices(s, false, nowMs, res)
		s.AttentionFlags |= model.AttentionError
		s.AttentionSummary = firstNonEmpty(errMsg, "本轮执行出错")
		if len(s.Queue.Items) > 0 && !s.Queue.NeedsReview {
			s.Queue.Paused = true
			s.setQueuePauseSource(true, false)
			s.Queue.PausedReason = "上一轮出错，队列已自动暂停"
			s.Queue.Version++
			res.QueueDirty = true
		}
		res.Notification = &model.HostNotification{
			Kind:         model.NotificationKindTurnError,
			SessionID:    s.Record.SessionID,
			Title:        s.Record.AgentID,
			Body:         blockedBody(s, "回复失败"),
			CollapseKey:  "err:" + s.Record.SessionID,
			HighPriority: true,
			CreatedAtMs:  nowMs,
		}
	case "completed":
		resolveActiveRetryNotices(s, true, nowMs, res)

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
	} else {
		// A rejected stop may have failed to persist its rollback. Retry
		// the confirmation without disturbing other pending flushes.
		for i := range s.Queue.Items {
			it := &s.Queue.Items[i]
			if it.State == model.QueueItemStateNeedsConfirm && it.CancelRev != nil {
				it.CancelRev, it.FlushOnIdle, it.UpdatedAtMs = nil, false, nowMs
				s.Queue.Version++
				res.QueueDirty = true
			}
		}
	}
	// Ambiguous SendTurn failures complete directly, outside Reduce.
	ensureQueuePatch(s, nowMs, res)
	res.DirectoryDirty = true
	res.DirectoryImmediate = true

	s.restoreNative(nowMs, res)
	if _, hasFlush := FindPendingFlushItem(s); hasFlush && SlotFree(s) && len(s.PendingInputs) == 0 {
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
		Kind:         FGCancelling,
		Provenance:   saved.Provenance,
		TurnID:       saved.TurnID,
		NativeTurnID: saved.NativeTurnID,
		QueueItemID:  saved.QueueItemID,
		Dispatched:   saved.Dispatched,
		StartedAtMs:  nowMs,
		DeadlineMs:   nowMs + CancellingTimeoutMs,
		Reason:       "已发送停止信号",
		Saved:        saved,
	}
	res.DirectoryDirty = true
	res.DirectoryImmediate = true
	updatePhase(s, nowMs, &res)
	return res
}

// applyActivityObserved implements every level-triggered foreground transition in #459 §3.
func applyActivityObserved(s *SessionState, f model.FactActivityObserved, nowMs int64, res *ReduceResult) {
	if f.State == model.ActivityHealthy {
		// #466 P0(c): Runtime-level LS recovery clears DriverUnhealthy without altering Foreground;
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
		// Keep the inner dispatch when connectivity is lost during cancellation.
		saved := s.Foreground
		s.Foreground = ForegroundSlot{
			Kind:        FGUnknown,
			StartedAtMs: nowMs,
			Reason:      firstNonEmpty(f.Reason, "桌面端未连接"),
			Saved:       &saved,
		}
		res.DirectoryDirty = true
		res.DirectoryImmediate = true
		return
	}

	// A delayed snapshot cannot establish delivery or restore a newer send.
	fg := s.Foreground.unwrapUnknown()
	if fg.Kind == FGDispatching && f.TsMs > 0 && (f.TsMs < fg.StartedAtMs || f.TsMs <= fg.SendStartedAtMs) {
		return
	}
	// Only gateway sends have a send boundary. An observed turn's local
	// StartedAtMs can be later than task_complete in the same rollout poll.
	if fg.Kind == FGActive && fg.SendStartedAtMs > 0 && f.TsMs > 0 && f.TsMs < fg.SendStartedAtMs {
		return
	}
	if fg.Kind == FGCancelling && f.TsMs > 0 {
		// A snapshot taken before cancellation cannot acknowledge it.
		sent := fg.SendStartedAtMs
		if fg.Saved != nil {
			sent = max(sent, fg.Saved.SendStartedAtMs)
		}
		if f.TsMs < fg.StartedAtMs || f.TsMs <= sent {
			return
		}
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
		if preemptUnsent(s, nowMs, res) {
			s.Foreground.NativeTurnID = f.NativeTurnID
		}
		if s.AttentionFlags&model.AttentionError != 0 {
			s.AttentionFlags &^= model.AttentionError
			s.AttentionSummary = ""
			res.DirectoryDirty = true
			res.DirectoryImmediate = true
		}
		switch s.Foreground.Kind {
		case FGNone:
			s.ForegroundGen++
			s.Foreground = ForegroundSlot{
				Kind:           FGActive,
				Provenance:     ProvenanceObserved,
				NativeTurnID:   f.NativeTurnID,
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
		if id := s.Foreground.underlyingTurn().NativeTurnID; id != "" && f.NativeTurnID != "" && id != f.NativeTurnID {
			return
		}
		// A provider without exact endings can acknowledge a single
		// local send via idle. Never infer retirement of independent work.
		if len(s.liveNative) > 0 {
			turn := s.Foreground.underlyingTurn()
			if len(s.liveNative) != 1 || s.liveNative[0].KeyedCompletion || !turn.SendStarted || s.liveNative[0].NativeTurnID != turn.NativeTurnID {
				return
			}
		}
		switch s.Foreground.Kind {
		case FGNone:
			resolveActiveRetryNotices(s, true, nowMs, res)
			if !s.Record.Capabilities.TurnLifecycleEvents {
				s.retireCoveredInputs(model.FactTurnCompleted{}, nil)
			}
			// #526 P1-GW-6: For snapshot drivers restored after restart with a persisted FlushOnIdle item,
			// trigger flush ONLY once LS confirms ActivityIdle while FGNone!
			if _, hasPending := FindPendingFlushItem(s); hasPending && len(s.PendingInputs) == 0 {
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
			s.retireNative(s.Foreground.NativeTurnID)
			completeForeground(s, s.Foreground.TurnID, "completed", "", "", nil, nowMs, res)
		case FGActive:
			if f.SourceQuality == model.ActivityQualitySnapshot {
				s.Foreground.IdleConfirmCount++
				if s.Foreground.IdleConfirmCount < SnapshotCloseConfirm {
					return
				}
			}
			s.retireNative(s.Foreground.NativeTurnID)
			completeForeground(s, s.Foreground.TurnID, "completed", "", "", nil, nowMs, res)
		case FGCancelling:
			// #459 §3: Cancelling + Idle -> None, outcome=cancelled, NO TurnDone notification!
			s.retireNative(s.Foreground.NativeTurnID)
			completeForeground(s, s.Foreground.TurnID, "cancelled", "", "", nil, nowMs, res)
		}
	}
}

// CheckStartingTimeout enforces the DISPATCHING deadline (#459 §3):
// If Foreground stays FGDispatching past DeadlineMs without Busy or T2 evidence,
// marks its queue item NEEDS_CONFIRM, clears Foreground to FGNone, sets AttentionError, and pauses queue.
func CheckStartingTimeout(s *SessionState, nowMs int64) ReduceResult {
	var res ReduceResult
	fg := s.Foreground.underlyingTurn()
	if fg.Kind != FGDispatching || fg.HasEvidenceAfterDispatch ||
		fg.DeadlineMs <= 0 || nowMs < fg.DeadlineMs {
		return res
	}
	s.Foreground = *fg
	return expireDispatch(s, nowMs)
}

func expireDispatch(s *SessionState, nowMs int64) ReduceResult {
	var res ReduceResult
	drainEchoes(s, nowMs, &res)
	s.Foreground.takeNative()
	turnID := s.Foreground.TurnID
	res.QueueDirty = preserveDispatchForConfirmation(s, nowMs)
	// The starting deadline can retire a cancellation before its own timer.
	if clearFlushOnIdle(&s.Queue, nowMs) {
		res.QueueDirty = true
	}
	s.Foreground = ForegroundSlot{Kind: FGNone}
	// Expiry releases only the local reservation. A provider with
	// keyed completion can also target the surviving turn for cancellation.
	if n := len(s.liveNative); n > 0 && s.liveNative[n-1].KeyedCompletion {
		s.restoreNative(nowMs, &res)
	}
	s.AttentionFlags |= model.AttentionError
	s.AttentionSummary = "启动超时，请确认状态后重试"
	if len(s.Queue.Items) > 0 && !s.Queue.NeedsReview {
		s.Queue.Paused = true
		s.setQueuePauseSource(true, false)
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
	if res.QueueDirty {
		res.Events = append(res.Events, confirmationPatch(s.Queue, nowMs))
	}
	res.DirectoryDirty = true
	res.DirectoryImmediate = true
	updatePhase(s, nowMs, &res)
	return res
}

// CheckCancellingTimeout enforces the 10s Cancelling deadline (#459 §3):
// Restore the saved slot without treating timeout as delivery evidence.
func CheckCancellingTimeout(s *SessionState, nowMs int64) ReduceResult {
	var res ReduceResult
	// A disconnect neither suspends the deadline nor ends when it expires.
	fg := s.Foreground.unwrapUnknown()
	if fg.Kind != FGCancelling || fg.DeadlineMs <= 0 || nowMs < fg.DeadlineMs {
		return res
	}
	if cancelling := *fg; cancelling.Saved != nil {
		*fg = *cancelling.Saved
		// SendTurn may have returned after the cancellation snapshot.
		if fg.TurnID == cancelling.TurnID {
			if fg.NativeTurnID == "" {
				fg.NativeTurnID = cancelling.NativeTurnID
			}
			fg.Dispatched = fg.Dispatched || cancelling.Dispatched
		}
		if fg.Kind == FGDispatching && fg.HasEvidenceAfterDispatch {
			fg.Kind = FGActive
		}
	} else {
		*fg = ForegroundSlot{
			Kind:           FGActive,
			Provenance:     ProvenanceObserved,
			StartedAtMs:    nowMs,
			LastEvidenceMs: nowMs,
			Reason:         "运行中",
		}
	}
	fg.IdleConfirmCount = 0
	if fg.Kind == FGActive {
		fg.LastEvidenceMs = nowMs
	}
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

func blockedBody(s *SessionState, reason string) string {
	if s.Queue.Paused {
		return reason + "，队列已暂停"
	}
	if len(s.Queue.Items) == 0 {
		return reason + "，队列为空"
	}
	return reason + "，队列未暂停"
}

func preserveDispatchForConfirmation(s *SessionState, nowMs int64) bool {
	if fg := s.Foreground; fg.QueueItemID == "" && fg.Unsent != nil {
		it := *fg.Unsent
		it.State = model.QueueItemStateNeedsConfirm
		it.UpdatedAtMs = nowMs
		s.Queue.Items = append([]model.QueueItem{it}, s.Queue.Items...)
		for i := range s.Queue.Items {
			s.Queue.Items[i].Position = int64(i)
		}
		s.Queue.Version++
		return true
	}
	if s.Foreground.QueueItemID != "" {
		for i := range s.Queue.Items {
			if s.Queue.Items[i].ItemID == s.Foreground.QueueItemID {
				s.Queue.Items[i].State = model.QueueItemStateNeedsConfirm
				s.Queue.Items[i].UpdatedAtMs = nowMs
				s.Queue.Version++
				return true
			}
		}
	}

	return false
}

func confirmationPatch(q model.QueueState, now int64) model.SessionEvent {
	q.Items = append([]model.QueueItem(nil), q.Items...)
	return model.SessionEvent{TsMs: now, Kind: model.EventDetailPatch, DetailPatch: &model.SessionDetailPatch{Queue: &q}}
}
