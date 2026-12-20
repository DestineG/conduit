package kernel

import (
	"fmt"
	"maps"
	"reflect"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/projection"
)

// DerivePhase computes SessionPhase purely from authoritative facts (#459 priority):
// BLOCKED > WAITING_APPROVAL > WAITING_INPUT > UNKNOWN > CANCELLING > STARTING > RUNNING > IDLE.
// Note: SessionPhaseRunningBackground is deprecated and never emitted in v3.1.0.
func DerivePhase(s *SessionState) model.SessionPhase {
	if s.RuntimeBlocked {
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
	if len(s.liveNative) > 0 || len(s.ChildrenBusy) > 0 {
		return model.SessionPhaseRunning
	}
	if hasDisplayTasks(s) {
		return model.SessionPhaseRunning
	}
	return model.SessionPhaseIdle
}

func updatePhase(s *SessionState, nowMs int64, res *ReduceResult) {
	if s.Foreground.Kind == FGNone && s.observed != nil {
		f := *s.observed
		s.observed = nil
		applyActivityObserved(s, f, nowMs, res)
	}
	RefreshDerivedFlags(s)
	next := DerivePhase(s)
	if next != s.Phase {
		// Inline cancellation expiry can change phase before the fact does.
		if !res.PhaseChanged {
			res.OldPhase = s.Phase
		}
		res.PhaseChanged = true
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

// Both the RPC error and runtime loss can arrive first. Detach the
// preserved queue entry before normal turn cleanup can restore or drop it.
func failLostForeground(s *SessionState, reason string, nowMs int64, res *ReduceResult) {
	paused := s.Queue.Paused
	fg := s.Foreground
	if fg.Kind == FGCancelling && fg.Saved != nil {
		fg = *fg.Saved
	}
	if !fg.HasEvidenceAfterDispatch && (fg.Unsent != nil || fg.QueueItemID != "") {
		s.Foreground = fg
		res.QueueDirty = preserveDispatchForConfirmation(s, nowMs)
		s.Foreground.QueueItemID = ""
	}
	completeForeground(s, s.Foreground.TurnID, "failed", "fatal", firstNonEmpty(reason, "驱动进程意外退出"), nil, nowMs, res)
	s.rememberAccepted(fg, !paused && !fg.HasEvidenceAfterDispatch)
}

// Reduce applies one immutable model.Fact to SessionState purely (no IO, no locks).
func Reduce(s *SessionState, fact model.Fact, nowMs int64) ReduceResult {
	var res ReduceResult
	replay, replaying := fact.(replayedNative)
	if replaying {
		fact = replay.Fact
	}
	rejection, rejected := fact.(localRejection)
	if rejected {
		fact = rejection.FactTurnCompleted
	}
	var before map[string]model.PendingInput
	if len(s.PendingInputs) > 0 {
		before = maps.Clone(s.PendingInputs)
	}
	// A completion can beat the next reaper sweep. Expire cancellation at
	// receipt time, retaining its effects even if the fact is later rejected.
	if nowMs > 0 {
		switch fact.(type) {
		case model.FactTurnCompleted, model.FactActivityObserved:
			res = CheckCancellingTimeout(s, nowMs)
		}
	}
	if nowMs == 0 {
		nowMs = fact.TimestampMs()
	}

	// Exact lifecycle evidence settles even if another turn owns the foreground.
	switch fact.(type) {
	case model.FactTurnStarted, model.FactTurnCompleted:
		s.settleExpired(fact, &res)
		if res.QueueDirty {
			ensureQueuePatch(s, nowMs, &res)
			updatePhase(s, nowMs, &res)
		}
	}
	switch f := fact.(type) {
	case model.FactActivityObserved:
		if f.Superseded.Retired() {
			return res
		}
		// A queued reply can release the poller before SendTurn publishes
		// its native identity. Compare keyed activity only after that reply.
		if !replaying && s.Foreground.underlyingTurn().deferNative("", f.NativeTurnID, f) {
			return res
		}
		applyActivityObserved(s, f, nowMs, &res)

	case model.FactTasksObserved:
		applyTasksObserved(s, f, nowMs, &res)

	case model.FactRuntimeLost:
		// A replacement start may already be waiting behind the old
		// foreground. Keep it available to restore after failing that owner.
		live := s.liveNative[:0]
		current := false
		for _, start := range s.liveNative {
			if f.Connection != nil && start.Connection != nil && start.Connection != f.Connection && !start.Connection.Retired() {
				live = append(live, start)
				current = current || start.NativeTurnID == s.Foreground.underlyingTurn().NativeTurnID
			}
		}
		s.liveNative = live
		for id, input := range s.PendingInputs {
			if input.Source == model.InputSourceLiveRPC && (f.Connection == nil || input.Generation == f.Generation) {
				delete(s.PendingInputs, id)
			}
		}
		fg := s.Foreground.underlyingTurn()
		// Until the transport is selected the dispatch has made no write.
		// A retiring stream owns neither that reservation nor another stream.
		if current || f.Connection != nil && fg.Connection != f.Connection && (fg.Kind == FGDispatching || fg.Connection != nil) {
			break
		}
		clear(s.provisional)
		s.streamFloor = s.Record.HeadSeq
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
			failLostForeground(s, f.Reason, nowMs, &res)
		}

	case model.FactTurnStarted:
		if f.NativeTurnID != "" {
			s.retireObserved(f.NativeTurnID)
		}
		if !replaying && f.NativeTurnID != "" {
			s.retireNative(f.NativeTurnID)
			s.liveNative = append(s.liveNative, f)
		}
		if s.Foreground.underlyingTurn().deferNative(f.TurnID, f.NativeTurnID, f) {
			return res
		}
		// Pre-send activity still preempts a reservation. Once sending, do
		// not bind a delayed start to a different, already known native turn.
		fg := s.Foreground.unwrapUnknown()
		if fg.predatesSend(f.TsMs) {
			return res
		}
		if (fg.Kind == FGActive || fg.Kind == FGDispatching && fg.SendStarted) && !matchesForegroundTurn(*fg, f.TurnID, f.NativeTurnID) {
			return res
		}
		if fg.Kind == FGCancelling {
			turn, ok := cancellingTurn(*fg, f.TurnID, f.NativeTurnID, f.TsMs)
			if !ok {
				return res
			}
			// A start confirms delivery, not cancellation. Keep the click
			// timestamp and deadline until completion, rollback or timeout.
			s.Foreground = *fg
			// cancelTurnSync identifies this reservation by its Saved pointer.
			if s.Foreground.Saved == nil {
				s.Foreground.Saved = &turn
			} else {
				*s.Foreground.Saved = turn
			}
		} else if s.Foreground.Kind == FGUnknown && s.Foreground.Saved != nil {
			s.Foreground = *fg
		}
		applyTurnStart(s, f, nowMs, &res)

	case model.FactTurnCompleted:
		// The file already closed this turn. Classify the first authoritative
		// outcome without completing a subsequent foreground or its requests.
		if f.AfterFileEnd && s.Foreground.underlyingTurn().NativeTurnID != f.NativeTurnID {
			if f.Outcome == "quota_exhausted" {
				applyQuotaBlock(s, s.fileEndModels[f.NativeTurnID], f.ErrorMessage, nowMs, &res)
			}
			delete(s.fileEndModels, f.NativeTurnID)
			break
		}
		if f.NativeTurnID != "" {
			s.retireObserved(f.NativeTurnID)
		}
		if !replaying {
			for id, it := range s.provisional {
				if it.TurnID == f.NativeTurnID || it.TurnID == f.TurnID {
					delete(s.provisional, id)
				}
			}
			s.retireNative(f.NativeTurnID)
		}
		turn := s.Foreground.underlyingTurn()
		if turn.deferEvent(f.TurnID, f.NativeTurnID, f, s.PendingInputs) {
			return res
		}
		fg := s.Foreground.unwrapUnknown()
		if fg.predatesSend(f.TsMs) {
			return res
		}
		if fg.Kind == FGCancelling {
			turn, ok := cancellingTurn(*fg, f.TurnID, f.NativeTurnID, f.TsMs)
			if !ok {
				return res
			}
			s.Foreground = turn
		} else if !matchesForegroundTurn(*fg, f.TurnID, f.NativeTurnID) {
			return res
		} else {
			// Completion needs the saved queue item and dispatch status.
			s.Foreground = *fg
		}
		s.DriverUnhealthy = false
		if !rejected {
			if f.NativeTurnID == "" && f.TurnID != "" && f.TurnID == s.Foreground.TurnID {
				// Providers can report the matching local ID alone.
				s.retireNative(s.Foreground.NativeTurnID)
			}
			s.retireCoveredInputs(f, replay.covered)
		}
		completeForeground(s, f.TurnID, f.Outcome, f.ErrorClass, f.ErrorMessage, f.Usage, nowMs, &res)

	case model.FactItemUpsert:
		if !deferUserEcho(s, f) {
			reduceItems(s, f, nowMs, &res)
		}
	case model.FactItemDelta, model.FactAttemptFailed:
		reduceItems(s, fact, nowMs, &res)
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
		in := f.Input
		if in.RequestID == "" {
			in = model.PendingInput{RequestID: f.RequestID, TurnID: f.TurnID, Summary: f.Prompt, ReplyMode: model.InputReplyModeDesktopOnly, CreatedAtMs: nowMs}
		}
		if in.TurnID == "" && !in.ExactResolution {
			in.TurnID = f.TurnID
			if in.TurnID == "" {
				fg := s.Foreground.underlyingTurn()
				in.TurnID = fg.NativeTurnID
				if n := len(s.liveNative); n > 0 {
					in.TurnID = s.liveNative[n-1].NativeTurnID
				}
			}
		}
		in.Source = model.InputSourceLiveRPC
		if in.RequestID != "" {
			s.PendingInputs[in.RequestID] = cloneInput(in)
		}
	case model.FactInputsObserved:
		if s.AwaitingInputScan {
			s.AwaitingInputScan = false
			res.DirectoryDirty, res.DirectoryImmediate = true, true
		}
		clearInputs(s, model.InputSourceTranscript)
		for _, in := range f.Inputs {
			if in.RequestID == "" {
				continue
			}
			if prev, ok := s.PendingInputs[in.RequestID]; ok && prev.Source == model.InputSourceLiveRPC {
				continue
			}
			in.Source = model.InputSourceTranscript
			s.PendingInputs[in.RequestID] = cloneInput(in)
		}
	case model.FactInputResolved:
		if in, ok := s.PendingInputs[f.RequestID]; ok && in.Source == model.InputSourceLiveRPC && in.Generation == f.Generation {
			delete(s.PendingInputs, f.RequestID)
		}
	case model.FactContextUsageUpdated:
		cu := f.Usage
		s.ContextUsage = &cu

	case model.FactSubagentGraphUpdated:
		g := f.Graph
		s.SubagentGraph = &g

	case model.FactCapabilitiesUpdated:
		s.Record.Capabilities = f.Capabilities.ForSessionKind(s.Record.Kind)
		s.Record.ReadonlyHint = f.ReadonlyHint
		res.DirectoryDirty = true
	}

	switch fact.(type) {
	case model.FactActivityObserved, model.FactItemUpsert:
		s.settleExpired(fact, &res)
	}
	if turn := s.Foreground.evidenceTurn(); turn.Kind == FGActive && turn.HasEvidenceAfterDispatch {
		turn.Unsent = nil
		if id := turn.QueueItemID; id != "" {
			if removeQueueItemByID(&s.Queue, id) {
				res.QueueDirty = true
				res.DirectoryDirty = true
			}
			turn.QueueItemID = ""
		}
		if fg := &s.Foreground; fg.Kind == FGCancelling {
			fg.TurnID, fg.NativeTurnID = turn.TurnID, turn.NativeTurnID
			fg.Dispatched, fg.HasEvidenceAfterDispatch = turn.Dispatched, true
			fg.Unsent, fg.QueueItemID = nil, ""
		}
	}
	// Turn or item evidence may also finish dispatch before SendTurn returns.
	ensureQueuePatch(s, nowMs, &res)
	updatePhase(s, nowMs, &res)
	if (len(before) > 0 || len(s.PendingInputs) > 0) && !reflect.DeepEqual(before, s.PendingInputs) {
		if before == nil {
			before = map[string]model.PendingInput{}
		}
		res.DirectoryDirty = true
		res.DirectoryImmediate = true
		res.PreviousInputs = before
		detail := sessionDetail(s)
		detail.HeadSeq += uint64(len(res.Events) + 1)
		res.Events = append(res.Events, model.SessionEvent{TsMs: nowMs, Kind: model.EventDetailPatch, DetailPatch: &model.SessionDetailPatch{Detail: &detail}})
	}
	return res
}

// Cancellation expiry, preemption or foreground completion may already have emitted this queue.
func ensureQueuePatch(s *SessionState, nowMs int64, res *ReduceResult) {
	if res.QueueDirty {
		patched := false
		for _, ev := range res.Events {
			if p := ev.DetailPatch; p != nil && p.Queue != nil && p.Queue.Version == s.Queue.Version {
				patched = true
				break
			}
		}
		if !patched {
			res.Events = append(res.Events, confirmationPatch(s.Queue, nowMs))
		}
	}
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
		SessionID:     s.Record.SessionID,
		WorkspaceID:   s.Record.WorkspaceID,
		WorkspaceName: s.WorkspaceName,
		AgentID:       s.Record.AgentID,
		SourceID:      s.Record.SourceID,
		SourceLabel:   s.Record.SourceLabel, SourceReadOnly: s.Record.SourceReadOnly,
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
