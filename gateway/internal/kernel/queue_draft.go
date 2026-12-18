package kernel

import (
	"context"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (k *Kernel) PutDraft(sessionID, deviceID, text string, blobIDs []string, baseRev uint64) (model.SessionDraft, bool, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.SessionDraft{}, false, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	if err := k.lockForSubmit(actor); err != nil {
		return model.SessionDraft{}, false, err
	}
	atts, err := k.resolveAttachmentRefs(sessionID, blobIDs)
	if err != nil {
		actor.mu.Unlock()
		return model.SessionDraft{}, false, err
	}
	now := k.clk.NowMs()

	cur := actor.state.Draft
	// A delayed autosave cannot claim ownership of unseen pulled content,
	// even if this device wrote the original draft.
	if baseRev < actor.state.LastPullRev && (cur.Text != "" || len(cur.Attachments) != 0) {
		cur.UpdatedByDevice = ""
	}
	next, merged := MergeDraftCAS(cur, text, atts, baseRev, deviceID, now)
	if next.Rev == actor.state.Draft.Rev {
		actor.mu.Unlock()
		return next, merged, nil
	}
	actor.state.Draft = next
	_ = k.st.SaveDraft(&next)
	actor.appendEventsLocked([]model.SessionEvent{{
		TsMs:        now,
		Kind:        model.EventDetailPatch,
		DetailPatch: &model.SessionDetailPatch{Draft: &next},
	}})
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	k.proj.UpsertSessionRow(row, canSend, false)
	actor.mu.Unlock()
	return next, merged, nil
}

func (k *Kernel) EditQueueItem(sessionID, itemID string, expectedVer uint64, text string, blobIDs []string, cfgMode model.QueueConfigMode, cfgSnap *model.SessionConfig, pinnedAcc string) (model.QueueState, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	if err := k.lockForSubmit(actor); err != nil {
		return model.QueueState{}, 0, err
	}
	atts, err := k.resolveAttachmentRefs(sessionID, blobIDs)
	if err != nil {
		actor.mu.Unlock()
		return model.QueueState{}, 0, err
	}
	now := k.clk.NowMs()

	if expectedVer > 0 && actor.state.Queue.Version != expectedVer {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "queue version mismatch")
	}
	found := false
	for i := range actor.state.Queue.Items {
		if actor.state.Queue.Items[i].ItemID == itemID {
			if actor.state.Queue.Items[i].State == model.QueueItemStateDispatching {
				actor.mu.Unlock()
				return model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "该排队消息正在发送中，无法编辑")
			}
			delete(actor.switchDeferred, itemID)
			actor.state.Queue.Items[i].Text = text
			actor.state.Queue.Items[i].Attachments = atts
			if cfgMode != model.QueueConfigModeUnspecified {
				actor.state.Queue.Items[i].ConfigMode = cfgMode
			}
			actor.state.Queue.Items[i].ConfigSnapshot = cfgSnap
			actor.state.Queue.Items[i].PinnedAccountID = pinnedAcc
			actor.state.Queue.Items[i].FlushOnIdle = false // #526 P1-GW-4 boundary rule 2
			actor.state.Queue.Items[i].UpdatedAtMs = now
			found = true
			break
		}
	}
	if !found {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "queue item not found")
	}
	actor.state.Queue.Version++
	_ = k.st.SaveQueueState(actor.state.Queue)
	qCopy := actor.state.Queue
	qCopy.Items = append([]model.QueueItem(nil), actor.state.Queue.Items...)
	actor.appendEventsLocked([]model.SessionEvent{{
		TsMs:        now,
		Kind:        model.EventDetailPatch,
		DetailPatch: &model.SessionDetailPatch{Queue: &qCopy},
	}})
	actor.mu.Unlock()
	return qCopy, k.proj.CurrentRev(), nil
}

func (k *Kernel) MoveQueueItem(sessionID, itemID string, targetIdx int32, expectedVer uint64) (model.QueueState, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	if err := k.lockForSubmit(actor); err != nil {
		return model.QueueState{}, 0, err
	}
	if expectedVer > 0 && actor.state.Queue.Version != expectedVer {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "queue version mismatch")
	}
	items := actor.state.Queue.Items
	src := -1
	for i := range items {
		if items[i].ItemID == itemID {
			src = i
			break
		}
	}
	if src < 0 {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "queue item not found")
	}
	if items[src].State == model.QueueItemStateDispatching {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "该排队消息正在发送中，无法移动")
	}
	dst := int(targetIdx)
	if dst < 0 {
		dst = 0
	}
	if dst >= len(items) {
		dst = len(items) - 1
	}
	item := items[src]
	items = append(items[:src], items[src+1:]...)
	items = append(items[:dst], append([]model.QueueItem{item}, items[dst:]...)...)
	for i := range items {
		items[i].Position = int64(i)
	}
	actor.state.Queue.Items = items
	clearFlushOnIdle(&actor.state.Queue, now) // #526 P1-GW-4 boundary rule 2
	actor.state.Queue.Version++
	_ = k.st.SaveQueueState(actor.state.Queue)
	qCopy := actor.state.Queue
	qCopy.Items = append([]model.QueueItem(nil), actor.state.Queue.Items...)
	actor.appendEventsLocked([]model.SessionEvent{{
		TsMs:        now,
		Kind:        model.EventDetailPatch,
		DetailPatch: &model.SessionDetailPatch{Queue: &qCopy},
	}})
	actor.mu.Unlock()
	return qCopy, k.proj.CurrentRev(), nil
}

func (k *Kernel) RemoveQueueItem(sessionID, itemID string, expectedVer uint64) (model.QueueState, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	if err := k.lockForSubmit(actor); err != nil {
		return model.QueueState{}, 0, err
	}
	if expectedVer > 0 && actor.state.Queue.Version != expectedVer {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "queue version mismatch")
	}
	for i := range actor.state.Queue.Items {
		if actor.state.Queue.Items[i].ItemID == itemID && actor.state.Queue.Items[i].State == model.QueueItemStateDispatching {
			actor.mu.Unlock()
			return model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "该排队消息正在发送中，无法删除")
		}
	}
	if !removeQueueItemByID(&actor.state.Queue, itemID) {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "queue item not found")
	}
	delete(actor.switchDeferred, itemID)
	_ = k.st.SaveQueueState(actor.state.Queue)
	qCopy := actor.state.Queue
	qCopy.Items = append([]model.QueueItem(nil), actor.state.Queue.Items...)
	RefreshDerivedFlags(actor.state)
	actor.appendEventsLocked([]model.SessionEvent{{
		TsMs:        now,
		Kind:        model.EventDetailPatch,
		DetailPatch: &model.SessionDetailPatch{Queue: &qCopy},
	}})
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	rev := k.proj.UpsertSessionRow(row, canSend, true)
	actor.mu.Unlock()
	return qCopy, rev, nil
}

func (k *Kernel) PullQueueItemToDraft(sessionID, itemID, deviceID string, baseDraftRev uint64) (model.QueueState, model.SessionDraft, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.QueueState{}, model.SessionDraft{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	if err := k.lockForSubmit(actor); err != nil {
		return model.QueueState{}, model.SessionDraft{}, 0, err
	}
	draft := actor.state.Draft
	hasDraft := draft.Text != "" || len(draft.Attachments) != 0
	if hasDraft && baseDraftRev != 0 && draft.Rev != 0 && baseDraftRev != draft.Rev {
		actor.mu.Unlock()
		return model.QueueState{}, model.SessionDraft{}, 0, model.NewError(model.ErrorCodeConflict, "草稿已更新，请先同步后再拉回编辑")
	}
	var pulled *model.QueueItem
	for i := range actor.state.Queue.Items {
		if actor.state.Queue.Items[i].ItemID == itemID {
			if actor.state.Queue.Items[i].State == model.QueueItemStateDispatching {
				actor.mu.Unlock()
				return model.QueueState{}, model.SessionDraft{}, 0, model.NewError(model.ErrorCodeConflict, "该排队消息正在发送中，无法撤回草稿")
			}
			cp := actor.state.Queue.Items[i]
			pulled = &cp
			break
		}
	}
	if pulled == nil {
		actor.mu.Unlock()
		return model.QueueState{}, model.SessionDraft{}, 0, model.NewError(model.ErrorCodeNotFound, "queue item not found")
	}
	delete(actor.switchDeferred, itemID)
	removeQueueItemByID(&actor.state.Queue, itemID)
	_ = k.st.SaveQueueState(actor.state.Queue)

	// Merge into draft non-destructively (append if draft non-empty).
	mergedText := pulled.Text
	if strings.TrimSpace(actor.state.Draft.Text) != "" && strings.TrimSpace(pulled.Text) != "" {
		mergedText = actor.state.Draft.Text + "\n" + pulled.Text
	} else if strings.TrimSpace(actor.state.Draft.Text) != "" {
		mergedText = actor.state.Draft.Text
	}
	atts := append([]model.AttachmentRef(nil), actor.state.Draft.Attachments...)
	seen := make(map[string]bool)
	for _, a := range atts {
		seen[a.BlobID] = true
	}
	for _, a := range pulled.Attachments {
		if !seen[a.BlobID] {
			seen[a.BlobID] = true
			atts = append(atts, a)
		}
	}
	nextDraft := model.SessionDraft{
		SessionID:       sessionID,
		Text:            mergedText,
		Attachments:     atts,
		Rev:             actor.state.Draft.Rev + 1,
		UpdatedByDevice: deviceID,
		UpdatedAtMs:     now,
	}
	if hasDraft && draft.UpdatedByDevice != deviceID {
		nextDraft.UpdatedByDevice = ""
	}
	actor.state.Draft = nextDraft
	actor.state.LastPullRev = nextDraft.Rev
	_ = k.st.SaveDraft(&nextDraft)
	qCopy := actor.state.Queue
	qCopy.Items = append([]model.QueueItem(nil), actor.state.Queue.Items...)
	RefreshDerivedFlags(actor.state)
	actor.appendEventsLocked([]model.SessionEvent{{
		TsMs:        now,
		Kind:        model.EventDetailPatch,
		DetailPatch: &model.SessionDetailPatch{Queue: &qCopy, Draft: &nextDraft},
	}})
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	rev := k.proj.UpsertSessionRow(row, canSend, true)
	actor.mu.Unlock()
	return qCopy, nextDraft, rev, nil
}

// FlushQueueItem explicitly dispatches, steers, or atomically interrupt-and-dispatches a queued item (#520).
func (k *Kernel) FlushQueueItem(ctx context.Context, sessionID, itemID string, mode model.SubmitInputMode) (string, model.SubmitDisposition, model.QueueState, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	if err := k.lockForSubmit(actor); err != nil {
		return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, err
	}
	if actor.state.SwitchInFlight || actor.state.PendingAccountSwitch != nil {
		actor.mu.Unlock()
		return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "正在切换账号，切换完成后将自动处理队列")
	}
	idx := -1
	for i := range actor.state.Queue.Items {
		if actor.state.Queue.Items[i].ItemID == itemID {
			idx = i
			break
		}
	}
	if idx < 0 {
		actor.mu.Unlock()
		return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "queue item not found")
	}
	// #520 N4: Strictly require State == QUEUED to prevent double-dispatch of DISPATCHING/NEEDS_CONFIRM items!
	if actor.state.Queue.Items[idx].State != model.QueueItemStateQueued {
		actor.mu.Unlock()
		return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "该排队消息已在发送或等待确认中")
	}
	it := actor.state.Queue.Items[idx]
	var err error
	it.Attachments, err = k.refreshAttachments(sessionID, it.Attachments)
	if err != nil {
		actor.mu.Unlock()
		return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, err
	}
	switch mode {
	case model.SubmitInputModeSteer:
		if !CanSteer(actor.state) {
			reason := firstNonEmpty(ComputeActionBlockReason(actor.state), "当前状态无法插话")
			actor.mu.Unlock()
			return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, reason)
		}
		accID := actor.state.Record.AccountID
		nativeID := actor.state.Record.NativeID
		nativeTurnID := actor.state.Foreground.NativeTurnID
		turnID := actor.state.Foreground.TurnID
		cfg := actor.state.Record.ActiveConfig
		if it.ConfigMode == model.QueueConfigModePinned && it.ConfigSnapshot != nil {
			cfg = *it.ConfigSnapshot
		}
		isLifecycle := actor.state.Record.Capabilities.TurnLifecycleEvents
		actor.mu.Unlock()
		qCopy, _, rev, shouldDowngrade, sErr := k.steerSync(ctx, actor, accID, nativeID, nativeTurnID, turnID, it.Text, it.Attachments, cfg, isLifecycle, it.ItemID, false, 0, "", false, now)
		if sErr != nil {
			return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, sErr
		}
		if !shouldDowngrade {
			return firstNonEmpty(nativeTurnID, turnID), model.SubmitDispositionSteered, qCopy, rev, nil
		}
		return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "当前轮次已结束，请重试")

	case model.SubmitInputModeInterruptAndSend:
		// #526 P1-GW-2(a): Strictly guard HardGate & PendingApprovals/PendingInputs BEFORE FGCancelling!
		if !HardGate(actor.state) || len(actor.state.PendingApprovals) > 0 || len(actor.state.PendingInputs) > 0 {
			reason := firstNonEmpty(ComputeActionBlockReason(actor.state), "当前状态无法中断并立即发送")
			actor.mu.Unlock()
			return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, reason)
		}
		if CanAcceptForegroundTurn(actor.state) {
			dr, err := k.beginDispatchLocked(actor, dispatchSpec{QueueItemID: it.ItemID, Attachments: it.Attachments}, now)
			if err != nil {
				actor.mu.Unlock()
				return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, err
			}
			rev := k.publishQueueDispatchLocked(actor, dr)
			actor.mu.Unlock()
			go k.dispatchTurnEffect(actor, dr)
			return dr.TurnID, model.SubmitDispositionDispatching, dr.Queue, rev, nil
		}
		if CanInterruptAndSend(actor.state) || actor.state.Foreground.Kind == FGCancelling {
			_, needCancel, accID, nativeID, nativeTurnID := k.enqueueCancelThenDispatchLocked(actor, it.ItemID, "", nil, "", nil, now)
			qCopy := actor.state.Queue
			qCopy.Items = append([]model.QueueItem(nil), actor.state.Queue.Items...)
			row := BuildSessionRow(actor.state)
			canSend := actor.state.Record.Capabilities.SendMessage
			cancelSaved := actor.state.Foreground.Saved
			agentID := actor.state.Record.AgentID
			rev := k.proj.UpsertSessionRow(row, canSend, true)
			actor.mu.Unlock()
			if needCancel {
				// #534/#535: Synchronous cancelTurnSync — never return fake OK on cancel failure!
				if cErr := k.cancelTurnSync(ctx, actor, cancelSaved, agentID, accID, nativeID, nativeTurnID, true, ""); cErr != nil {
					return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, cErr
				}
			}
			return "", model.SubmitDispositionQueued, qCopy, rev, nil
		}
		reason := firstNonEmpty(ComputeActionBlockReason(actor.state), "当前状态无法中断并立即发送")
		actor.mu.Unlock()
		return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, reason)

	default: // Unspecified / Auto / DispatchNow
		if CanAcceptForegroundTurn(actor.state) {
			dr, err := k.beginDispatchLocked(actor, dispatchSpec{QueueItemID: it.ItemID, Attachments: it.Attachments}, now)
			if err != nil {
				actor.mu.Unlock()
				return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, err
			}
			rev := k.publishQueueDispatchLocked(actor, dr)
			actor.mu.Unlock()
			go k.dispatchTurnEffect(actor, dr)
			return dr.TurnID, model.SubmitDispositionDispatching, dr.Queue, rev, nil
		}
		if mode != model.SubmitInputModeDispatchNow && CanSteer(actor.state) {
			accID := actor.state.Record.AccountID
			nativeID := actor.state.Record.NativeID
			nativeTurnID := actor.state.Foreground.NativeTurnID
			turnID := actor.state.Foreground.TurnID
			cfg := actor.state.Record.ActiveConfig
			if it.ConfigMode == model.QueueConfigModePinned && it.ConfigSnapshot != nil {
				cfg = *it.ConfigSnapshot
			}
			isLifecycle := actor.state.Record.Capabilities.TurnLifecycleEvents
			actor.mu.Unlock()
			qCopy, _, rev, shouldDowngrade, sErr := k.steerSync(ctx, actor, accID, nativeID, nativeTurnID, turnID, it.Text, it.Attachments, cfg, isLifecycle, it.ItemID, false, 0, "", false, now)
			if sErr != nil {
				return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, sErr
			}
			if !shouldDowngrade {
				return firstNonEmpty(nativeTurnID, turnID), model.SubmitDispositionSteered, qCopy, rev, nil
			}
			return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "当前轮次已结束，请重试")
		}
		reason := firstNonEmpty(ComputeActionBlockReason(actor.state), "主对话正在回复中，请确认中断当前回复并立即发送")
		actor.mu.Unlock()
		return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, reason)
	}
}

func (k *Kernel) SetQueuePaused(sessionID string, paused bool, reason string) (model.QueueState, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	if err := k.lockForSubmit(actor); err != nil {
		return model.QueueState{}, 0, err
	}
	actor.state.Queue.Paused = paused
	actor.state.setQueuePauseSource(false, false)
	actor.state.Queue.PausedReason = reason
	actor.state.Queue.Version++
	if !paused {
		actor.state.AttentionFlags &^= (model.AttentionError | model.AttentionQueuePaused)
	}
	_ = k.st.SaveQueueState(actor.state.Queue)
	qCopy := actor.state.Queue
	qCopy.Items = append([]model.QueueItem(nil), actor.state.Queue.Items...)
	RefreshDerivedFlags(actor.state)
	actor.ensureDequeueScheduledLocked(now)
	actor.appendEventsLocked([]model.SessionEvent{{
		TsMs:        now,
		Kind:        model.EventDetailPatch,
		DetailPatch: &model.SessionDetailPatch{Queue: &qCopy},
	}})
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	shouldSwitch := actor.state.PendingAccountSwitch != nil && CanSwitchAccountNow(actor.state)
	rev := k.proj.UpsertSessionRow(row, canSend, true)
	actor.mu.Unlock()
	if shouldSwitch {
		go k.executePendingAccountSwitch(actor)
	}
	return qCopy, rev, nil
}

func (k *Kernel) ResolveDispatchConfirmation(sessionID, itemID string, action model.DispatchConfirmAction) (model.QueueState, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	if err := k.lockForSubmit(actor); err != nil {
		return model.QueueState{}, 0, err
	}
	if action == model.DispatchConfirmActionDiscard {
		delete(actor.switchDeferred, itemID)
		removeQueueItemByID(&actor.state.Queue, itemID)
		_ = k.st.SaveQueueState(actor.state.Queue)
		qCopy := actor.state.Queue
		qCopy.Items = append([]model.QueueItem(nil), actor.state.Queue.Items...)
		RefreshDerivedFlags(actor.state)
		actor.appendEventsLocked([]model.SessionEvent{{
			TsMs:        now,
			Kind:        model.EventDetailPatch,
			DetailPatch: &model.SessionDetailPatch{Queue: &qCopy},
		}})
		row := BuildSessionRow(actor.state)
		canSend := actor.state.Record.Capabilities.SendMessage
		rev := k.proj.UpsertSessionRow(row, canSend, true)
		actor.mu.Unlock()
		return qCopy, rev, nil
	}

	idx := -1
	for i := range actor.state.Queue.Items {
		if actor.state.Queue.Items[i].ItemID == itemID {
			idx = i
			break
		}
	}
	if idx < 0 {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "queue item not found")
	}
	if actor.state.SwitchInFlight || actor.state.PendingAccountSwitch != nil {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "account switch in progress")
	}
	it := actor.state.Queue.Items[idx]
	if action != model.DispatchConfirmActionResend || it.State != model.QueueItemStateNeedsConfirm {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "该消息无需确认重发")
	}
	atts, err := k.refreshAttachments(sessionID, it.Attachments)
	if err != nil {
		actor.mu.Unlock()
		return model.QueueState{}, 0, err
	}
	delete(actor.switchDeferred, itemID)
	it.Attachments = atts

	// #520 N5 (RESEND): Lift system pause, clear AttentionError, move item to head, and dispatch immediately
	// if CanAcceptForegroundTurn is true (otherwise leave QUEUED at head and schedule dequeue).
	if actor.state.QueuePausedBySystem {
		actor.state.Queue.Paused = false
		actor.state.setQueuePauseSource(false, false)
		actor.state.Queue.PausedReason = ""
	}
	actor.state.AttentionFlags &^= model.AttentionError
	actor.state.AttentionSummary = ""
	it.State = model.QueueItemStateQueued
	it.UpdatedAtMs = now
	if idx > 0 {
		actor.state.Queue.Items = append(actor.state.Queue.Items[:idx], actor.state.Queue.Items[idx+1:]...)
		actor.state.Queue.Items = append([]model.QueueItem{it}, actor.state.Queue.Items...)
	} else {
		actor.state.Queue.Items[0] = it
	}
	for i := range actor.state.Queue.Items {
		actor.state.Queue.Items[i].Position = int64(i)
	}
	actor.state.Queue.Version++
	_ = k.st.SaveQueueState(actor.state.Queue)

	if CanAcceptForegroundTurn(actor.state) {
		dr, err := k.beginDispatchLocked(actor, dispatchSpec{QueueItemID: itemID, Attachments: atts}, now)
		if err != nil {
			actor.mu.Unlock()
			return model.QueueState{}, 0, err
		}
		rev := k.publishQueueDispatchLocked(actor, dr)
		actor.mu.Unlock()
		go k.dispatchTurnEffect(actor, dr)
		return dr.Queue, rev, nil
	}

	qCopy := actor.state.Queue
	qCopy.Items = append([]model.QueueItem(nil), actor.state.Queue.Items...)
	RefreshDerivedFlags(actor.state)
	actor.ensureDequeueScheduledLocked(now)
	actor.appendEventsLocked([]model.SessionEvent{{
		TsMs:        now,
		Kind:        model.EventDetailPatch,
		DetailPatch: &model.SessionDetailPatch{Queue: &qCopy},
	}})
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	rev := k.proj.UpsertSessionRow(row, canSend, true)
	actor.mu.Unlock()
	return qCopy, rev, nil
}

func (k *Kernel) publishQueueDispatchLocked(actor *SessionActor, dr dispatchResult) uint64 {
	if actor.beforeQueuePublish != nil {
		actor.beforeQueuePublish()
	}
	return k.proj.UpsertSessionRow(dr.Row, dr.CanSend, true)
}
