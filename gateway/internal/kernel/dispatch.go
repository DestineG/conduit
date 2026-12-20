package kernel

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/clock"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
)

type dispatchSpec struct {
	Resend       *model.QueueState // prepared confirmation, committed with the dispatch reservation
	QueueItemID  string
	QueueResumed bool
	Text         string
	Attachments  []model.AttachmentRef
	Draft        *model.SessionDraft
	SkipUserItem bool
}

type dispatchResult struct {
	DeadlineMs             int64
	Generation             uint64
	DesktopGeneration      uint64
	AgentID, OwnerSourceID string
	TurnID                 string
	SourceID               string
	SendReq                driver.SendTurnReq
	Queue                  model.QueueState
	Row                    model.SessionRow
	CanSend                bool
}

// beginDispatchLocked is the SOLE primitive in internal/kernel allowed to construct FGDispatching (#520 Rule 8).
// Caller MUST hold actor.mu.
func (k *Kernel) beginDispatchLocked(actor *SessionActor, spec dispatchSpec, now int64) (dispatchResult, error) {
	if !k.currentActorLocked(actor) {
		return dispatchResult{}, model.NewError(model.ErrorCodeNotFound, "session unavailable")
	}
	if actor.state.Record.SourceReadOnly {
		return dispatchResult{}, model.NewError(model.ErrorCodeForbidden, "read-only history")
	}
	turnID := ids.NewPrefixed("trn")
	clientToken := ids.NewPrefixed("ctt")
	cfg := actor.state.Record.ActiveConfig
	sourceID := actor.state.Record.SourceID
	text := spec.Text
	atts := spec.Attachments

	if spec.QueueItemID != "" {
		var q model.QueueState
		if spec.Resend != nil {
			q = *spec.Resend
		} else {
			q = cloneQueue(actor.state.Queue)
		}
		idx := slices.IndexFunc(q.Items, func(it model.QueueItem) bool { return it.ItemID == spec.QueueItemID })
		if idx < 0 {
			return dispatchResult{}, model.NewError(model.ErrorCodeNotFound, "queue item not found")
		}
		if !actor.state.canDispatchItem(q.Items[idx]) {
			return dispatchResult{}, model.NewError(model.ErrorCodeConflict, "该排队消息已在发送或等待确认中")
		}
		item := q.Items[idx]
		// Manual flush and RESEND already validated under this same actor lock.
		if atts == nil {
			var err error
			atts, err = k.refreshAttachments(actor.state.Record.SessionID, item.Attachments)
			if err != nil {
				return dispatchResult{}, err
			}
		}
		copy(q.Items[1:idx+1], q.Items[:idx])
		q.Items[0] = item
		q.Items[0].State = model.QueueItemStateDispatching
		q.Items[0].FlushOnIdle = false
		q.Items[0].CancelRev = nil
		q.Items[0].Accepted = nil
		q.Items[0].TurnID = turnID
		q.Items[0].ClientTurnToken = clientToken
		q.Items[0].UpdatedAtMs = now
		for i := range q.Items {
			q.Items[i].Position = int64(i)
		}
		q.Version++
		receipt := actor.state.receipts[queueVersion{item.ItemID, item.EditRev}]
		if draft := receipt.draftClear(actor.state.Draft, item.Text, now); draft != nil {
			spec.Draft = draft
		}
		if err := k.saveQueueWithDraftLocked(actor, q, spec.Draft); err != nil {
			return dispatchResult{}, err
		}
		if spec.Resend != nil {
			receipt.resetDelivery()
		}
		receipt.record(model.SubmitDispositionDispatching, turnID)

		head := actor.state.Queue.Items[0]
		if head.ConfigMode == model.QueueConfigModePinned && head.ConfigSnapshot != nil {
			cfg = *head.ConfigSnapshot
		}

		text = head.Text
	}

	actor.state.ForegroundGen++
	actor.state.Foreground = ForegroundSlot{
		Kind:                 FGDispatching,
		DispatchedModelKnown: true,
		Provenance:           ProvenanceOurs,
		TurnID:               turnID,
		ClientTurnToken:      clientToken,
		SourceID:             sourceID,
		QueueItemID:          spec.QueueItemID,
		StartedAtMs:          now,
		DeadlineMs:           StartingDeadlineFor(actor.state.Record.Capabilities, now),
		Reason:               "正在启动",
	}
	if spec.QueueItemID != "" {
		actor.state.Foreground.queueRev = actor.state.Queue.Items[0].EditRev
	}
	inputID := spec.QueueItemID
	if inputID == "" {
		inputID = ids.NewPrefixed("qi")
		actor.state.Foreground.Unsent = &model.QueueItem{
			ItemID: inputID, SessionID: actor.state.Record.SessionID,
			Text: text, Attachments: atts, ConfigMode: model.QueueConfigModeInherit,
			State: model.QueueItemStateQueued, CreatedAtMs: now,
		}
	}
	if cfg.Model != nil {
		actor.state.Foreground.ModelID = cfg.Model.ModelID
	}
	if actor.state.AttentionFlags&model.AttentionError != 0 {
		actor.state.AttentionFlags &^= model.AttentionError
		actor.state.AttentionSummary = ""
	}
	if !spec.SkipUserItem {
		userItem := model.Item{
			ItemID:      "usr_" + inputID,
			TurnID:      turnID,
			Kind:        model.ItemKindUserMessage,
			Status:      model.ItemStatusCompleted,
			Text:        text,
			Attachments: atts,
			StartedAtMs: now,
			UpdatedAtMs: now,
		}
		actor.state.Foreground.UserItemID = userItem.ItemID
		// A preempted reservation already published this optimistic input.
		if idx, ok := actor.state.ItemIndex[userItem.ItemID]; ok {
			actor.state.Items[idx] = userItem
		} else {
			actor.state.ItemIndex[userItem.ItemID] = len(actor.state.Items)
			actor.state.Items = append(actor.state.Items, userItem)
		}
		actor.appendEventsLocked([]model.SessionEvent{{
			TsMs:       now,
			TurnID:     turnID,
			ItemID:     userItem.ItemID,
			Kind:       model.EventItemUpsert,
			ItemUpsert: &userItem,
		}})
	}

	qCopy := actor.state.Queue
	qCopy.Items = append([]model.QueueItem(nil), actor.state.Queue.Items...)
	if spec.QueueItemID != "" || spec.QueueResumed || spec.Draft != nil {
		patch := &model.SessionDetailPatch{Draft: spec.Draft}
		if spec.QueueItemID != "" || spec.QueueResumed {
			patch.Queue = &qCopy
		}
		actor.appendEventsLocked([]model.SessionEvent{{
			TsMs:        now,
			Kind:        model.EventDetailPatch,
			DetailPatch: patch,
		}})
	}

	var phRes ReduceResult
	updatePhase(actor.state, now, &phRes)
	actor.state.Record.UpdatedAtMs = now

	return dispatchResult{
		DeadlineMs:        actor.state.Foreground.DeadlineMs,
		Generation:        actor.generation,
		DesktopGeneration: actor.desktopGeneration,
		AgentID:           actor.state.Record.AgentID,
		OwnerSourceID:     actor.state.Record.SourceID,
		TurnID:            turnID,
		SourceID:          sourceID,
		SendReq: driver.SendTurnReq{
			SessionID:       actor.state.Record.SessionID,
			NativeID:        actor.state.Record.NativeID,
			TurnID:          turnID,
			ClientTurnToken: clientToken,
			Text:            text,
			Attachments:     atts,
			Config:          cfg,
			WorkspaceRoot:   actor.state.Record.WorkspaceRoot,
		},
		Queue:   qCopy,
		Row:     BuildSessionRow(actor.state),
		CanSend: actor.state.Record.Capabilities.SendMessage,
	}, nil
}

func (k *Kernel) tryFlushPendingOnIdle(actor *SessionActor) {
	now := k.clk.NowMs()
	if k.lockForSubmit(actor) != nil {
		return
	}

	idx, ok := FindPendingFlushItem(actor.state)
	if ok && actor.state.AwaitingInputScan {
		actor.deferredIdleFlush = true
		actor.mu.Unlock()
		return
	}
	if !ok || actor.state.Record.Kind == model.SessionKindSubagent || len(actor.state.PendingInputs) > 0 {
		actor.mu.Unlock()
		return
	}
	// Boundary rule 1 (#515): re-check CanAcceptForegroundTurn before dispatching!
	// An explicit interrupt may bypass a manual pause, but a pending
	// confirmation must also stop a persisted flush restored after restart.
	needsConfirm := actor.state.Queue.Paused && slices.ContainsFunc(actor.state.Queue.Items, func(it model.QueueItem) bool {
		return it.State == model.QueueItemStateNeedsConfirm
	})
	if needsConfirm || !CanAcceptForegroundTurn(actor.state) {
		if clearFlushOnIdle(&actor.state.Queue, now) {
			_ = k.st.SaveQueueState(actor.state.Queue)
			qCopy := actor.state.Queue
			qCopy.Items = append([]model.QueueItem(nil), actor.state.Queue.Items...)
			actor.appendEventsLocked([]model.SessionEvent{{
				TsMs:        now,
				Kind:        model.EventDetailPatch,
				DetailPatch: &model.SessionDetailPatch{Queue: &qCopy},
			}})
		}
		row := BuildSessionRow(actor.state)
		canSend := actor.state.Record.Capabilities.SendMessage
		k.proj.UpsertSessionRow(row, canSend, true)
		actor.mu.Unlock()
		return
	}
	k.autoDispatchAndUnlock(actor, idx, now)
}

func (k *Kernel) steerSync(ctx context.Context, actor *SessionActor, foregroundGen uint64, sourceID, nativeID, nativeTurnID, turnID, text string, atts []model.AttachmentRef, cfg model.SessionConfig, isLifecycle bool, target *queuedSteer, mode model.SubmitInputMode, draft draftSubmission, skipUserItem bool, now int64) (model.QueueState, model.SessionDraft, uint64, bool, error) {
	timeout := 10 * time.Second // CLI snapshot drivers (e.g. Antigravity agentapi cold start)
	if isLifecycle {
		timeout = 5 * time.Second
	}
	steerCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	rt, err := k.agents.AcquireRuntime(steerCtx, sourceID)
	if err == nil {
		if err := k.lockForSubmit(actor); err != nil {
			return model.QueueState{}, model.SessionDraft{}, 0, false, err
		}
		s := actor.state
		sid := s.Record.SessionID
		if s.Record.SourceID != sourceID || s.Record.NativeID != nativeID || k.agents.Standard(s.Record.AgentID) != sourceID {
			actor.mu.Unlock()
			return model.QueueState{}, model.SessionDraft{}, 0, false, model.NewError(model.ErrorCodeNotFound, "session unavailable")
		}
		eligible := CanSteer(s)
		if mode == model.SubmitInputModeAuto {
			eligible = canAutoSteer(s)
		}
		if !eligible || s.ForegroundGen != foregroundGen || s.Foreground.TurnID != turnID || s.Foreground.NativeTurnID != nativeTurnID {
			reason := firstNonEmpty(ComputeActionBlockReason(s), "active turn changed")
			actor.mu.Unlock()
			return model.QueueState{}, model.SessionDraft{}, 0, false, model.NewError(model.ErrorCodeConflict, reason)
		}
		if target != nil {
			idx := target.matchIndex(s.Queue)
			if actor.desktopGeneration != target.generation || s.Queue.NeedsReview || idx < 0 || s.Queue.Items[idx].SteerRev != nil {
				actor.mu.Unlock()
				return model.QueueState{}, model.SessionDraft{}, 0, false, model.NewError(model.ErrorCodeConflict, "排队消息已变更，请重新确认")
			}
			// Runtime acquisition is reversible. From here on a crash can
			// leave delivery unknown, so commit before releasing the lock.
			q := cloneQueue(s.Queue)
			q.Items[idx].SteerRev = new(target.item.EditRev)
			if err := k.saveQueueLocked(actor, q); err != nil {
				actor.mu.Unlock()
				return model.QueueState{}, model.SessionDraft{}, 0, false, err
			}
		}
		actor.mu.Unlock()
		err = rt.SteerTurn(steerCtx, driver.SteerTurnReq{
			SessionID:            sid,
			NativeID:             nativeID,
			ExpectedNativeTurnID: nativeTurnID,
			Text:                 text,
			Attachments:          atts,
			Config:               cfg,
		})
		if target != nil && err != nil {
			k.resolveSteerFailure(actor, target, err)
		}
	}
	if err != nil {
		// #534/#535/#539 P1-GW4-1: Three-way error classification:
		// 1. Explicit Conflict/Unsupported -> safe downgrade to AUTO/enqueue.
		// 2. DeadlineExceeded/Canceled -> explicit timeout warning (never auto-enqueue, never clear draft).
		// 3. Any other error (QuotaExhausted/AuthRequired/CLI stderr) -> pass through real err untouched!
		if isSteerDowngradeable(err) {
			return model.QueueState{}, model.SessionDraft{}, 0, true, nil
		}
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return model.QueueState{}, model.SessionDraft{}, 0, false, model.NewRetryableError(model.ErrorCodeTimeout, "发送超时，请核对时间轴确认是否已送达（未自动重发以防重复）")
		}
		return model.QueueState{}, model.SessionDraft{}, 0, false, err
	}
	// The driver has accepted this revision. Only actor replacement or
	// removal can invalidate the owner, even if new submissions are blocked.
	if err := k.lockForSettlement(actor, sourceID, nativeID); err != nil {
		return model.QueueState{}, model.SessionDraft{}, 0, false, err
	}
	draftPatch := k.clearAcceptedDraftLocked(actor, draft, text, now)
	// A successful RPC consumes only the version actually submitted.
	removed := false
	if target != nil {
		v := queueVersion{target.item.ItemID, target.item.EditRev}
		receipt := actor.state.receipts[v]
		idx, released := target.release(actor.state.Queue)
		removed = idx >= 0 && removeQueueItemByID(&actor.state.Queue, target.item.ItemID)
		if removed {
			delete(actor.state.cancels, v)
			draftPatch = receipt.draftClear(actor.state.Draft, text, now)
		}
		receipt.record(model.SubmitDispositionSteered, firstNonEmpty(nativeTurnID, turnID))
		actor.state.releaseReceipt(v)
		if released {
			if err := k.saveQueueWithDraftLocked(actor, actor.state.Queue, draftPatch); err != nil {
				// Keep the acknowledged revision out of the live queue. The
				// durable reservation still forces confirmation on restart.
				k.logger.Printf("persist queued steer acknowledgment: %v", err)
				if draftPatch != nil {
					// A queue write failure need not leave a delivered draft
					// available for a duplicate submission.
					if err := k.st.SaveDraft(draftPatch); err != nil {
						k.logger.Printf("persist steered draft clear: %v", err)
						draftPatch = nil
					} else {
						actor.state.Draft = *draftPatch
					}
				}
			}
		}
	}
	draftCopy := actor.state.Draft
	if !skipUserItem {
		userItem := model.Item{
			ItemID:      ids.NewPrefixed("usr"),
			TurnID:      turnID,
			Kind:        model.ItemKindUserMessage,
			Status:      model.ItemStatusCompleted,
			Text:        text,
			Attachments: atts,
			StartedAtMs: now,
			UpdatedAtMs: now,
		}
		actor.state.ItemIndex[userItem.ItemID] = len(actor.state.Items)
		actor.state.Items = append(actor.state.Items, userItem)
		actor.appendEventsLocked([]model.SessionEvent{{
			TsMs:       now,
			TurnID:     turnID,
			ItemID:     userItem.ItemID,
			Kind:       model.EventItemUpsert,
			ItemUpsert: &userItem,
		}})
	}
	qCopy := actor.state.Queue
	qCopy.Items = append([]model.QueueItem(nil), actor.state.Queue.Items...)
	if removed || draftPatch != nil {
		patch := &model.SessionDetailPatch{Draft: draftPatch}
		if removed {
			patch.Queue = &qCopy
		}
		actor.appendEventsLocked([]model.SessionEvent{{
			TsMs:        now,
			Kind:        model.EventDetailPatch,
			DetailPatch: patch,
		}})
	}
	RefreshDerivedFlags(actor.state)
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	rev := k.proj.UpsertSessionRow(row, canSend, true)
	actor.mu.Unlock()
	return qCopy, draftCopy, rev, false, nil
}

func (k *Kernel) dispatchTurnEffect(actor *SessionActor, dr dispatchResult) {
	sourceID, req := dr.SourceID, dr.SendReq
	matches := func(a *SessionActor) bool {
		s := a.state
		fg := s.Foreground.underlyingTurn()
		return a == actor && a.generation == dr.Generation && k.currentActorLocked(a) &&
			s.Record.AgentID == dr.AgentID && s.Record.SourceID == dr.OwnerSourceID &&
			s.Record.NativeID == req.NativeID && (fg.Kind == FGDispatching || fg.Kind == FGActive) &&
			fg.TurnID == req.TurnID && fg.ClientTurnToken == req.ClientTurnToken
	}
	k.syncHotSessions()
	failTurn := func(err error, outcome, errClass string) {
		now := k.clk.NowMs()
		// #400 #5: Explicitly mark userItem as FAILED and append a visible SystemNotice error bubble!
		if k.lockForSettlement(actor, dr.OwnerSourceID, req.NativeID) != nil {
			return
		}
		if !matches(actor) {
			actor.mu.Unlock()
			return
		}
		// Settle and restore independent work under one lock. No competing
		// dispatch can observe a free slot between these operations.
		var effects []func()
		emit := func(f model.Fact) { effects = append(effects, k.applyFactLocked(actor, f, now)) }
		var userItemCopy *model.Item
		if id := actor.state.Foreground.underlyingTurn().UserItemID; id != "" {
			if idx, ok := actor.state.ItemIndex[id]; ok {
				cp := actor.state.Items[idx]
				cp.Status = model.ItemStatusFailed
				cp.UpdatedAtMs = now
				userItemCopy = &cp
			}
		}
		if userItemCopy != nil {
			emit(model.FactItemUpsert{
				FactMeta: model.FactMeta{SID: req.SessionID, TsMs: now},
				Item:     *userItemCopy,
			})
		}
		emit(model.FactItemUpsert{
			FactMeta: model.FactMeta{SID: req.SessionID, TsMs: now},
			Item: model.Item{
				ItemID:      ids.NewPrefixed("err"),
				TurnID:      req.TurnID,
				Kind:        model.ItemKindSystemNotice,
				Status:      model.ItemStatusFailed,
				Text:        "发送失败: " + err.Error(),
				StartedAtMs: now,
				UpdatedAtMs: now,
			},
		})
		emit(localRejection{model.FactTurnCompleted{
			FactMeta:     model.FactMeta{SID: req.SessionID, TsMs: now},
			TurnID:       req.TurnID,
			Outcome:      outcome,
			ErrorClass:   errClass,
			ErrorMessage: err.Error(),
		}})
		actor.mu.Unlock()
		for _, run := range effects {
			run()
		}
	}

	deadline := time.UnixMilli(dr.DeadlineMs)
	if _, simulated := k.clk.(*clock.FakeClock); simulated {
		deadline = time.Now().Add(deadline.Sub(k.clk.Now()))
	}
	ctx, cancel := context.WithDeadline(k.baseCtx, deadline)
	defer cancel()
	rt, err := k.agents.AcquireRuntime(ctx, sourceID)

	if k.lockForSubmit(actor) != nil {
		return
	}
	s := actor.state
	// Only a live reservation may initiate a send. Wrappers can still receive
	// the result of a send that was already committed under this lock.
	valid := matches(actor) && s.Foreground.Kind == FGDispatching && !s.Foreground.SendStarted
	// Queue edits may append unrelated work. Only a change of desktop
	// generation or a review invalidates this live reservation.
	review := actor.desktopGeneration != dr.DesktopGeneration || s.Queue.NeedsReview
	if valid && (review || ctx.Err() != nil || k.clk.NowMs() >= dr.DeadlineMs) {
		changed := k.releaseUnsentDispatchLocked(actor, review)

		actor.mu.Unlock()
		if changed {
			k.propagateChildBusy(req.SessionID)
		}

		return
	}
	if valid && err == nil {
		defer actor.beginWriteLocked()()
		actor.state.Foreground.pendingNative = &pendingNativeTurns{}
		actor.state.Foreground.SendStarted = true
		actor.state.Foreground.SendStartedAtMs = k.clk.NowMs()
	}
	actor.mu.Unlock()
	if !valid {
		return
	}
	if err != nil {
		failTurn(err, "failed", "fatal")
		return
	}
	nativeTurnID, err := rt.SendTurn(ctx, req)
	if err != nil {
		var delivery *model.DomainError
		errors.As(err, &delivery)
		ambiguous := delivery != nil && delivery.AmbiguousDelivery
		timedOut := errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil
		if ambiguous || timedOut && (delivery == nil || !delivery.PreEffect) {
			actor.mu.Lock()
			if !matches(actor) {
				actor.mu.Unlock()
				return
			}
			actor.drainEchoesLocked(k.clk.NowMs())
			s.Foreground.takeNative()
			fg := *s.Foreground.underlyingTurn()
			if fg.Kind == FGDispatching && !fg.HasEvidenceAfterDispatch {
				now := k.clk.NowMs()
				s.Foreground = fg
				var res ReduceResult
				if ambiguous {
					failLostForeground(s, "连接中断，请确认消息是否已送达后再重试", now, &res)
					updatePhase(s, now, &res)
				} else {
					res = expireDispatch(s, now)
				}
				if res.QueueDirty {
					_ = k.st.SaveQueueState(s.Queue)
				}
				actor.appendEventsLocked(res.Events)
				k.proj.UpsertSessionRow(BuildSessionRow(s), s.Record.Capabilities.SendMessage, true)
			}
			actor.mu.Unlock()
			k.propagateChildBusy(req.SessionID)
			k.syncHotSessions()
			return
		}
		outcome := "failed"
		errClass := "fatal"
		if de, ok := err.(*model.DomainError); ok {
			if de.Code == model.ErrorCodeQuotaExhausted {
				outcome = "quota_exhausted"
				errClass = "quota"
			} else if de.Code == model.ErrorCodeDesktopAuthRequired {
				outcome = "auth_required"
				errClass = "auth"
			}
		}
		failTurn(err, outcome, errClass)
		return
	}
	if k.lockForSettlement(actor, dr.OwnerSourceID, req.NativeID) != nil {
		return
	}
	actor.state.importLiveTurns(rt, k.clk.NowMs())
	var pending []nativeEvent
	var echoes []model.FactItemUpsert
	if matches(actor) {
		// matches verified the underlying token. Cancellation wrappers
		// share its turn ID but do not carry the token themselves.
		// CLI acceptance alone is not evidence that the turn started.
		for slot := &actor.state.Foreground; slot != nil; slot = slot.Saved {
			if slot.TurnID != req.TurnID {
				continue
			}
			if nativeTurnID != "" {
				slot.NativeTurnID = nativeTurnID
			}
			slot.Dispatched = true
		}
		actor.bindAcceptedUserLocked(nativeTurnID, k.clk.NowMs())
		echoes = actor.state.Foreground.takeEchoes()
		pending = actor.state.Foreground.takeNative()
	}
	k.replayNativeAndUnlock(actor, pending, echoes, nativeTurnID)
}

func (k *Kernel) tryDequeue(sessionID string) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return
	}
	now := k.clk.NowMs()
	actor.mu.Lock()
	if !DequeuePredicate(actor.state, now) {
		actor.mu.Unlock()
		return
	}
	k.autoDispatchAndUnlock(actor, 0, now)
}

// autoDispatchAndUnlock consumes the actor lock. A failed reservation leaves
// the item queued. Only attachment failures require user confirmation.
func (k *Kernel) autoDispatchAndUnlock(actor *SessionActor, idx int, now int64) {
	if !k.currentActorLocked(actor) {
		actor.mu.Unlock()
		return
	}
	s := actor.state
	item := s.Queue.Items[idx]
	atts, err := k.refreshAttachments(s.Record.SessionID, item.Attachments)
	if err != nil {
		k.requireQueueConfirmationLocked(actor, idx, "附件不可用或不属于当前会话，请重新上传或移除附件后确认重发", now)
		actor.mu.Unlock()
		return
	}
	dr, err := k.beginDispatchLocked(actor, dispatchSpec{QueueItemID: item.ItemID, Attachments: atts}, now)
	if err != nil {
		k.logger.Printf("reserve automatic dispatch: %v", err)
		actor.mu.Unlock()
		return
	}
	k.proj.UpsertSessionRow(dr.Row, dr.CanSend, true)
	actor.mu.Unlock()
	go k.dispatchTurnEffect(actor, dr)
}

func (s *SessionState) markQueueConfirmation(idx int, reason string) {
	it := &s.Queue.Items[idx]
	it.State = model.QueueItemStateNeedsConfirm
	v := queueVersion{it.ItemID, it.EditRev}
	if r := s.receipts[v]; r != nil {
		// Only explicit confirmation may resolve an uncertain delivery.
		r.acknowledge()
		s.releaseReceipt(v)
	}
	if !s.Queue.Paused {
		s.Queue.Paused = true
		s.setQueuePauseSource(true, false)
		s.Queue.PausedReason = reason
	}
	s.AttentionFlags |= model.AttentionError
	s.AttentionSummary = reason
	RefreshDerivedFlags(s)
}

func (k *Kernel) requireQueueConfirmationLocked(actor *SessionActor, idx int, reason string, now int64) {
	s := actor.state
	it := &s.Queue.Items[idx]
	delete(s.cancels, queueVersion{it.ItemID, it.EditRev})
	it.CancelRev = nil
	it.FlushOnIdle = false
	it.UpdatedAtMs = now
	s.Queue.Version++
	s.markQueueConfirmation(idx, reason)
	if err := k.st.SaveQueueState(s.Queue); err != nil {
		k.logger.Printf("persist dispatch confirmation: %v", err)
	}
	actor.appendEventsLocked([]model.SessionEvent{confirmationPatch(s.Queue, now)})
	k.proj.UpsertSessionRow(BuildSessionRow(s), s.Record.Capabilities.SendMessage, true)
}

// releaseUnsentDispatchLocked returns whether child busy propagation is needed.
func (k *Kernel) releaseUnsentDispatchLocked(actor *SessionActor, review bool) bool {
	s := actor.state
	now := k.clk.NowMs()
	wasBusy := s.IsExternallyBusy()
	var res ReduceResult
	if review {
		cleared := clearFlushOnIdle(&s.Queue, now)
		restoreUnsent(s, now, &res)
		// Review itself is a durable change, even if the reservation vanished.
		if !res.QueueDirty {
			if !cleared {
				s.Queue.Version++
			}
			res.QueueDirty = true
			res.Events = append(res.Events, confirmationPatch(s.Queue, now))
		}
	} else if preserveDispatchForConfirmation(s, now) {
		res.QueueDirty = true
		res.Events = append(res.Events, confirmationPatch(s.Queue, now))
	}
	if res.QueueDirty {
		if saveErr := k.st.SaveQueueState(s.Queue); saveErr != nil {
			k.logger.Printf("save interrupted dispatch: %v", saveErr)
		}
	}
	s.Foreground = ForegroundSlot{Kind: FGNone}
	if review {
		actor.ensureDequeueScheduledLocked(now)
	}
	updatePhase(s, now, &res)
	actor.appendEventsLocked(res.Events)
	k.proj.UpsertSessionRow(BuildSessionRow(s), s.Record.Capabilities.SendMessage, true)
	return wasBusy != s.IsExternallyBusy()
}
