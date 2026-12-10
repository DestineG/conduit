package kernel

import (
	"fmt"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

const (
	SettleWindowMs                  int64 = 800
	ExternalTurnLeaseMs             int64 = 25_000
	ExternalTurnNoEvidenceTimeoutMs int64 = 10 * 60 * 1000
	DefaultRunLeaseMs               int64 = 10 * 60 * 1000
	SnapshotCloseConfirm            int   = 2
	StartingTimeoutLifecycle        int64 = 15_000
	StartingTimeoutExternal         int64 = 30_000
)

// StartingDeadlineFor computes the STARTING timeout deadline based on driver capability (#373 P0-2).
func StartingDeadlineFor(caps model.Capabilities, nowMs int64) int64 {
	if caps.TurnLifecycleEvents {
		return nowMs + StartingTimeoutLifecycle
	}
	return nowMs + StartingTimeoutExternal
}

// ActiveTurn tracks a gateway-dispatched or driver-observed foreground turn.
type ActiveTurn struct {
	TurnID             string
	NativeTurnID       string
	ClientTurnToken    string
	AccountID          string
	QueueItemID        string
	UserItemID         string
	Starting           bool
	Dispatched         bool
	ExtObserved        bool
	IdleCloseCount     int
	StartedAtMs        int64
	StartingDeadlineMs int64
	LastEvidenceMs     int64
}

// SessionState is the single-writer authoritative in-memory state of one SessionActor.
type SessionState struct {
	Record               model.SessionRecord
	Annotation           *model.SessionAnnotation
	Lineage              model.SessionLineage
	ActiveTurn           *ActiveTurn
	Runs                 map[string]*model.RunInfo
	PendingApprovals     map[string]model.Approval
	PendingInputs        map[string]string
	Queue                model.QueueState
	QueuePausedBySystem  bool
	Draft                model.SessionDraft
	PendingAccountSwitch *model.PendingAccountSwitch
	Items                []model.Item
	ItemIndex            map[string]int
	AbsorbedUserItems    map[string]bool // #432 P0-3: tracks usr_* items already 1:1 matched to transcript USER_INPUT
	Usage                model.UsageMetrics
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
		Record:           rec,
		Runs:             make(map[string]*model.RunInfo),
		PendingApprovals: make(map[string]model.Approval),
		PendingInputs:    make(map[string]string),
		Queue:            model.QueueState{SessionID: rec.SessionID},
		Draft:            model.SessionDraft{SessionID: rec.SessionID},
		ItemIndex:         make(map[string]int),
		AbsorbedUserItems: make(map[string]bool),
		Phase:             model.SessionPhaseIdle,
		PhaseSinceMs:     rec.UpdatedAtMs,
	}
}

// ReduceResult describes pure side-effect outputs produced by Reduce.
// Note (#373 P0-3): Dequeue scheduling is strictly level-triggered via ShouldScheduleDequeue,
// NOT edge-triggered via a ReduceResult flag.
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
}

// DerivePhase computes SessionPhase purely from authoritative facts (#364 priority):
// BLOCKED > WAITING_APPROVAL > WAITING_INPUT > STARTING > RUNNING > RUNNING_BACKGROUND > IDLE.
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
	if s.ActiveTurn != nil {
		if s.ActiveTurn.Starting {
			return model.SessionPhaseStarting
		}
		return model.SessionPhaseRunning
	}
	hasExternal := false
	hasBackground := false
	for _, r := range s.Runs {
		if r.State != model.RunStateOpen {
			continue
		}
		if r.Kind == model.RunKindExternalTurn {
			hasExternal = true
		} else {
			hasBackground = true
		}
	}
	if hasExternal {
		return model.SessionPhaseRunning
	}
	if hasBackground {
		return model.SessionPhaseRunningBackground
	}
	return model.SessionPhaseIdle
}

// ShouldScheduleDequeue is the level-triggered condition for scheduling the settle/dequeue check (#373 P0-3, #404).
// RunKindBackgroundTask (e.g. long-lived dev server/watch) keeps phase=RUNNING_BACKGROUND for display
// without blocking the queue; ActiveTurn, EXTERNAL_TURN, SUBAGENT, SWARM_MEMBER, approvals, inputs,
// and AccountBlocked all block dequeue.
func ShouldScheduleDequeue(s *SessionState) bool {
	if s.AccountBlocked || len(s.PendingApprovals) > 0 || len(s.PendingInputs) > 0 || s.ActiveTurn != nil {
		return false
	}
	for _, r := range s.Runs {
		if r.State != model.RunStateOpen {
			continue
		}
		if r.Kind == model.RunKindExternalTurn || r.Kind == model.RunKindSubagent || r.Kind == model.RunKindSwarmMember {
			return false
		}
	}
	return !s.Queue.Paused &&
		len(s.Queue.Items) > 0 &&
		s.Queue.Items[0].State == model.QueueItemStateQueued
}

// DequeuePredicate is the level-triggered condition controlling immediate queue dispatch.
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
		s.PhaseSinceMs = nowMs
		res.DirectoryDirty = true
		res.DirectoryImmediate = true
	}
}

func matchesActiveTurn(at *ActiveTurn, turnID, nativeTurnID string) bool {
	if at == nil {
		return true
	}
	if turnID != "" && turnID == at.TurnID {
		return true
	}
	if nativeTurnID != "" && at.NativeTurnID != "" && nativeTurnID == at.NativeTurnID {
		return true
	}
	// If driver doesn't know our TurnID yet (e.g. external or starting turn before SendTurn returned),
	// allow matching when NativeTurnID is not set yet on ActiveTurn and TurnID matches NativeTurnID.
	if at.NativeTurnID == "" && at.Starting {
		return true
	}
	return false
}

func completeActiveTurn(s *SessionState, turnID, outcome, errClass, errMsg string, usage *model.UsageMetrics, nowMs int64, res *ReduceResult) {
	if s.ActiveTurn != nil && turnID == "" {
		turnID = s.ActiveTurn.TurnID
	}

	// #373 P1-4: Only remove QueueItemID when dispatched or completed; on dispatch failure,
	// restore item to QUEUED at the head of the queue so user messages are never lost!
	if s.ActiveTurn != nil && s.ActiveTurn.QueueItemID != "" {
		if outcome == "completed" || outcome == "cancelled" || s.ActiveTurn.Dispatched {
			if removeQueueItemByID(&s.Queue, s.ActiveTurn.QueueItemID) {
				res.QueueDirty = true
			}
		} else {
			if restoreQueueItemQueued(&s.Queue, s.ActiveTurn.QueueItemID, nowMs) {
				res.QueueDirty = true
			}
		}
	}
	s.ActiveTurn = nil
	s.SettleUntilMs = nowMs + SettleWindowMs
	s.Record.UpdatedAtMs = nowMs

	if usage != nil {
		s.Usage.InputTokens += usage.InputTokens
		s.Usage.OutputTokens += usage.OutputTokens
		s.Usage.CachedInputTokens += usage.CachedInputTokens
		s.Usage.ReasoningTokens += usage.ReasoningTokens
	}

	switch outcome {
	case "quota_exhausted":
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
		s.PortPendingCheck = false
		// #373 P2: Only notify TurnDone for root USER sessions (avoid subagent/background spam).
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
}

// Reduce applies one immutable model.Fact to SessionState purely (no IO, no locks).
func Reduce(s *SessionState, fact model.Fact, nowMs int64) ReduceResult {
	var res ReduceResult
	if nowMs == 0 {
		nowMs = fact.TimestampMs()
	}

	switch f := fact.(type) {
	case model.FactTurnStarted:
		// #373 P1-5: Discard stale TurnStarted that doesn't match current non-starting ActiveTurn.
		if s.ActiveTurn != nil && !matchesActiveTurn(s.ActiveTurn, f.TurnID, f.NativeTurnID) {
			return res
		}
		if s.ActiveTurn == nil {
			s.ActiveTurn = &ActiveTurn{
				TurnID:          f.TurnID,
				NativeTurnID:    f.NativeTurnID,
				ClientTurnToken: f.ClientTurnToken,
				AccountID:       f.AccountID,
				Dispatched:      true,
				StartedAtMs:     nowMs,
			}
		} else {
			if f.NativeTurnID != "" {
				s.ActiveTurn.NativeTurnID = f.NativeTurnID
			}
			s.ActiveTurn.Starting = false
			s.ActiveTurn.Dispatched = true
			// #373 P1-4: Once TurnStarted arrives, queued item is durably dispatched -> remove from visible queue.
			if s.ActiveTurn.QueueItemID != "" {
				if removeQueueItemByID(&s.Queue, s.ActiveTurn.QueueItemID) {
					s.ActiveTurn.QueueItemID = ""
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
			TurnID:        s.ActiveTurn.TurnID,
			Kind:          model.EventTurnStarted,
			TurnStarted: &model.TurnStartedPayload{
				TurnID:        s.ActiveTurn.TurnID,
				AccountID:     f.AccountID,
				PromptPreview: f.PromptPreview,
			},
		})
		res.DirectoryDirty = true
		res.DirectoryImmediate = true

	case model.FactTurnCompleted:
		// #373 P1-5: Discard stale TurnCompleted from a previous interrupted turn!
		if s.ActiveTurn != nil && !matchesActiveTurn(s.ActiveTurn, f.TurnID, f.NativeTurnID) {
			return res
		}
		completeActiveTurn(s, f.TurnID, f.Outcome, f.ErrorClass, f.ErrorMessage, f.Usage, nowMs, &res)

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
			// Preserve original canonical ItemID if this transcript ID was absorbed into a usr_* slot.
			item.ItemID = prev.ItemID
			if len(item.Attachments) == 0 && len(prev.Attachments) > 0 {
				item.Attachments = prev.Attachments
			}
			s.Items[idx] = item
		} else if absorbedIdx := findAbsorbableUserItem(s, item, nowMs); absorbedIdx >= 0 {
			// #432 P0-3: 1:1 idempotent absorption of transcript USER_INPUT into gateway's recent usr_* item!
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
			s.Record.UpdatedAtMs = nowMs
			res.DirectoryDirty = true
		}
		// #432 P0-2: Genuine agent output clears stale latched AttentionError (never SystemNotice/RetryNotice/UserMessage).
		if isAgentOutputItemKind(item.Kind) && s.AttentionFlags&model.AttentionError != 0 {
			s.AttentionFlags &^= model.AttentionError
			s.AttentionSummary = ""
			res.DirectoryDirty = true
			res.DirectoryImmediate = true
		}
		// #377 #1, #405 P1-1: For drivers without TurnLifecycleEvents, only genuine agent output items
		// (never UserMessage, SystemNotice, RetryNotice, AccountSwitched) count as execution evidence.
		if !s.Record.Capabilities.TurnLifecycleEvents && s.ActiveTurn != nil && isAgentOutputItemKind(item.Kind) && nowMs >= s.ActiveTurn.StartedAtMs {
			s.ActiveTurn.Starting = false
			s.ActiveTurn.Dispatched = true
			s.ActiveTurn.ExtObserved = true
			s.ActiveTurn.IdleCloseCount = 0
			s.ActiveTurn.LastEvidenceMs = nowMs
			if s.ActiveTurn.QueueItemID != "" {
				if removeQueueItemByID(&s.Queue, s.ActiveTurn.QueueItemID) {
					s.ActiveTurn.QueueItemID = ""
					res.QueueDirty = true
				}
			}
		}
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
		// D10: ItemDelta NEVER marks DirectoryDirty and NEVER writes projection_log!
		if !s.Record.Capabilities.TurnLifecycleEvents && s.ActiveTurn != nil && isAgentOutputItemKind(f.Kind) && nowMs >= s.ActiveTurn.StartedAtMs {
			s.ActiveTurn.Starting = false
			s.ActiveTurn.Dispatched = true
			s.ActiveTurn.ExtObserved = true
			s.ActiveTurn.IdleCloseCount = 0
			s.ActiveTurn.LastEvidenceMs = nowMs
		}
		if isAgentOutputItemKind(f.Kind) && s.AttentionFlags&model.AttentionError != 0 {
			s.AttentionFlags &^= model.AttentionError
			s.AttentionSummary = ""
			res.DirectoryDirty = true
			res.DirectoryImmediate = true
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
		var item model.Item
		if idx, ok := s.ItemIndex[itemID]; ok {
			s.Items[idx].RetryInfo = ri
			s.Items[idx].UpdatedAtMs = nowMs
			item = s.Items[idx]
		} else {
			item = model.Item{
				ItemID:      itemID,
				TurnID:      f.TurnID,
				StepID:      f.StepID,
				Kind:        model.ItemKindRetryNotice,
				Status:      model.ItemStatusInProgress,
				Text:        fmt.Sprintf("正在自动重试 (%d/%d)...", f.Attempt, f.MaxAttempts),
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
			ItemID:        itemID,
			Kind:          model.EventItemUpsert,
			ItemUpsert:    &item,
		})

	case model.FactRunHeartbeat:
		leaseMs := f.LeaseMs
		if leaseMs <= 0 {
			if f.Kind == model.RunKindExternalTurn {
				leaseMs = ExternalTurnLeaseMs
			} else {
				leaseMs = DefaultRunLeaseMs
			}
		}
		r, exists := s.Runs[f.RunID]
		if !exists {
			r = &model.RunInfo{
				RunID:          f.RunID,
				SessionID:      s.Record.SessionID,
				Kind:           f.Kind,
				State:          model.RunStateOpen,
				Source:         f.Source,
				Label:          f.Label,
				ChildSessionID: f.ChildSessionID,
				OpenedAtMs:     nowMs,
			}
			s.Runs[f.RunID] = r
		}
		r.State = model.RunStateOpen
		r.LastSeenAtMs = nowMs
		r.LeaseExpiresAtMs = nowMs + leaseMs
		r.PendingCloseCount = 0
		if f.Label != "" {
			r.Label = f.Label
		}
		if f.ChildSessionID != "" {
			r.ChildSessionID = f.ChildSessionID
		}
		// #432 P0-2: Active ExternalTurn / Subagent / SwarmMember heartbeat clears stale AttentionError
		// (explicitly excluding long-lived BackgroundTask such as dev servers).
		if (f.Kind == model.RunKindExternalTurn || f.Kind == model.RunKindSubagent || f.Kind == model.RunKindSwarmMember) &&
			s.AttentionFlags&model.AttentionError != 0 {
			s.AttentionFlags &^= model.AttentionError
			s.AttentionSummary = ""
			res.DirectoryDirty = true
			res.DirectoryImmediate = true
		}
		// #373 P0-1 & #377 #2: For drivers without TurnLifecycleEvents (e.g. AGY), an ext-turn heartbeat
		// at or after ActiveTurn.StartedAtMs confirms the turn is running (ExtObserved = true).
		if f.Kind == model.RunKindExternalTurn && !s.Record.Capabilities.TurnLifecycleEvents && s.ActiveTurn != nil && nowMs >= s.ActiveTurn.StartedAtMs {
			s.ActiveTurn.Starting = false
			s.ActiveTurn.Dispatched = true
			s.ActiveTurn.ExtObserved = true
			s.ActiveTurn.IdleCloseCount = 0
			s.ActiveTurn.LastEvidenceMs = nowMs
			if s.ActiveTurn.QueueItemID != "" {
				if removeQueueItemByID(&s.Queue, s.ActiveTurn.QueueItemID) {
					s.ActiveTurn.QueueItemID = ""
					res.QueueDirty = true
				}
			}
		}

	case model.FactRunClosed:
		r, exists := s.Runs[f.RunID]
		if exists && r.State == model.RunStateOpen {
			if f.Source == model.RunSourceSnapshot {
				r.PendingCloseCount++
				if r.PendingCloseCount < SnapshotCloseConfirm {
					break
				}
			}
			if f.Failed {
				r.State = model.RunStateFailed
			} else {
				r.State = model.RunStateClosed
			}
			r.ClosedAtMs = nowMs
			if r.Kind == model.RunKindExternalTurn {
				s.SettleUntilMs = nowMs + SettleWindowMs
				// #377 #2: Only synthesize TurnCompleted if ExtObserved is true (evidence observed after StartedAtMs),
				// so closing a stale pre-interrupt run NEVER prematurely completes a newly dispatched turn!
				if !s.Record.Capabilities.TurnLifecycleEvents && s.ActiveTurn != nil && s.ActiveTurn.ExtObserved {
					completeActiveTurn(s, s.ActiveTurn.TurnID, "completed", "", "", nil, nowMs, &res)
				}
			}
		} else if !s.Record.Capabilities.TurnLifecycleEvents &&
			s.ActiveTurn != nil &&
			s.ActiveTurn.ExtObserved &&
			!s.ActiveTurn.Starting &&
			strings.HasSuffix(f.RunID, ":ext-turn") {
			// #377 #1: Fast reply where no ext-turn run was ever opened (only transcript items observed):
			// apply 2-check hysteresis directly on ActiveTurn.IdleCloseCount!
			if f.Source == model.RunSourceSnapshot {
				s.ActiveTurn.IdleCloseCount++
				if s.ActiveTurn.IdleCloseCount < SnapshotCloseConfirm {
					break
				}
			}
			completeActiveTurn(s, s.ActiveTurn.TurnID, "completed", "", "", nil, nowMs, &res)
		}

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

// ReapExpiredRuns marks any open run whose lease has expired as STALE and re-derives SessionPhase.
// For drivers without TurnLifecycleEvents, reaping an expired EXTERNAL_TURN synthesizes TurnCompleted (#373 P0-1).
func ReapExpiredRuns(s *SessionState, nowMs int64) ReduceResult {
	var res ReduceResult
	changed := false
	for _, r := range s.Runs {
		if r.State == model.RunStateOpen && r.LeaseExpiresAtMs > 0 && nowMs >= r.LeaseExpiresAtMs {
			r.State = model.RunStateStale
			r.ClosedAtMs = nowMs
			changed = true
			if r.Kind == model.RunKindExternalTurn {
				s.SettleUntilMs = nowMs + SettleWindowMs
				if !s.Record.Capabilities.TurnLifecycleEvents && s.ActiveTurn != nil && s.ActiveTurn.ExtObserved {
					completeActiveTurn(s, s.ActiveTurn.TurnID, "completed", "", "", nil, nowMs, &res)
				}
			}
		}
	}
	if changed {
		updatePhase(s, nowMs, &res)
	}
	return res
}

// CheckStartingTimeout enforces the STARTING deadline (#373 P0-2):
// If ActiveTurn stays Starting past StartingDeadlineMs, marks its queue item NEEDS_CONFIRM,
// clears ActiveTurn, sets AttentionError, and pauses the queue.
func CheckStartingTimeout(s *SessionState, nowMs int64) ReduceResult {
	var res ReduceResult
	if s.ActiveTurn == nil || !s.ActiveTurn.Starting || s.ActiveTurn.StartingDeadlineMs <= 0 || nowMs < s.ActiveTurn.StartingDeadlineMs {
		return res
	}
	turnID := s.ActiveTurn.TurnID
	if s.ActiveTurn.QueueItemID != "" {
		for i := range s.Queue.Items {
			if s.Queue.Items[i].ItemID == s.ActiveTurn.QueueItemID {
				s.Queue.Items[i].State = model.QueueItemStateNeedsConfirm
				s.Queue.Items[i].UpdatedAtMs = nowMs
				s.Queue.Version++
				res.QueueDirty = true
				break
			}
		}
	}
	s.ActiveTurn = nil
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

// CheckExternalTurnNoEvidenceTimeout is the 10-minute safety fallback (#408 P0):
// For drivers without TurnLifecycleEvents (e.g. AGY), if ActiveTurn is non-Starting
// and receives neither agent output nor ext-turn heartbeat for 10 minutes, synthesize
// completed and settle so the session can never stay permanently stuck in RUNNING.
func CheckExternalTurnNoEvidenceTimeout(s *SessionState, nowMs int64) ReduceResult {
	var res ReduceResult
	if s.Record.Capabilities.TurnLifecycleEvents || s.ActiveTurn == nil || s.ActiveTurn.Starting {
		return res
	}
	lastEv := s.ActiveTurn.LastEvidenceMs
	if s.ActiveTurn.StartedAtMs > lastEv {
		lastEv = s.ActiveTurn.StartedAtMs
	}
	if lastEv <= 0 || nowMs-lastEv < ExternalTurnNoEvidenceTimeoutMs {
		return res
	}
	completeActiveTurn(s, s.ActiveTurn.TurnID, "completed", "", "", nil, nowMs, &res)
	updatePhase(s, nowMs, &res)
	return res
}

// MergeDraftCAS implements lockless non-destructive CAS draft merging.
// #373 P1-7: Same-device pipelined updates overwrite directly without self-conflict merging.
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

	// Cross-device CAS conflict merge: preserve both texts and union attachments by BlobID.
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

// ClearDraftOnSubmit implements #363 #5:
// Clears draft iff clearDraft && (baseDraftRev == 0 || baseDraftRev == cur.Rev).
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

// BuildSessionRow projects a compact ~200B SessionRow from SessionState.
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
	var activeRuns, activeChildren int32
	for _, r := range s.Runs {
		if r.State == model.RunStateOpen {
			activeRuns++
			if r.Kind == model.RunKindSubagent || r.Kind == model.RunKindSwarmMember {
				activeChildren++
			}
		}
	}
	modelLabel := ""
	if s.Record.ActiveConfig.Model != nil {
		modelLabel = firstNonEmpty(s.Record.ActiveConfig.Model.DisplayLabel, s.Record.ActiveConfig.Model.ModelID)
	}
	return model.SessionRow{
		SessionID:            s.Record.SessionID,
		WorkspaceID:          s.Record.WorkspaceID,
		WorkspaceName:        s.WorkspaceName,
		AgentID:              s.Record.AgentID,
		AccountID:            s.Record.AccountID,
		AccountLabel:         s.AccountLabel,
		Title:                title,
		Phase:                s.Phase,
		PhaseLabel:           s.Phase.Label(),
		PhaseSinceMs:         s.PhaseSinceMs,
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

func isAgentOutputItemKind(k model.ItemKind) bool {
	switch k {
	case model.ItemKindMarkdown,
		model.ItemKindThinking,
		model.ItemKindToolCall,
		model.ItemKindTerminalOutput,
		model.ItemKindFileDiff,
		model.ItemKindArtifact:
		return true
	default:
		return false
	}
}

// findAbsorbableUserItem locates the earliest unmatched gateway usr_* item within 120s
// that corresponds to an incoming transcript USER_INPUT item (1:1 absorption; #432 P0-3).
func findAbsorbableUserItem(s *SessionState, incoming model.Item, nowMs int64) int {
	if incoming.Kind != model.ItemKindUserMessage || strings.HasPrefix(incoming.ItemID, "usr_") {
		return -1
	}
	incText := strings.TrimSpace(incoming.Text)
	const windowMs int64 = 120_000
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

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
