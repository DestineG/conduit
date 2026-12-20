package kernel

import (
	"context"
	"slices"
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
	if baseRev < cur.LastPullRev && (cur.Text != "" || len(cur.Attachments) != 0) {
		cur.UpdatedByDevice = ""
	}
	next, merged := MergeDraftCAS(cur, text, atts, baseRev, deviceID, now)
	if next.Rev == actor.state.Draft.Rev {
		actor.mu.Unlock()
		return next, merged, nil
	}
	if err := k.st.SaveDraft(&next); err != nil {
		actor.mu.Unlock()
		return model.SessionDraft{}, false, model.NewError(model.ErrorCodeInternal, "failed to persist draft")
	}
	actor.state.Draft = next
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

// Queue mutations replace nested values without modifying them in place.
// Copy the items so edits, moves and removals cannot touch the live slice.
func cloneQueue(q model.QueueState) model.QueueState {
	q.Items = slices.Clone(q.Items)
	return q
}

// The caller holds actor.mu. Publish a requested mutation only after SQLite
// commits, before emitting any events or scheduling work.
func (k *Kernel) saveQueueLocked(actor *SessionActor, q model.QueueState) error {
	return k.saveQueueWithDraftLocked(actor, q, nil)
}

func (k *Kernel) saveQueueWithDraftLocked(actor *SessionActor, q model.QueueState, draft *model.SessionDraft) error {
	var err error
	if draft != nil {
		err = k.st.SaveQueueAndDraft(q, draft)
	} else {
		err = k.st.SaveQueueState(q)
	}
	if err != nil {
		k.logger.Printf("persist queue: %v", err)
		return model.NewError(model.ErrorCodeInternal, "failed to persist queue")
	}
	if draft != nil {
		actor.state.Draft = *draft
	}
	// Edits, removals and dispatch retire only the committed revision.
	for v := range actor.state.cancels {
		if !slices.ContainsFunc(q.Items, func(it model.QueueItem) bool {
			return it.CancelRev != nil && it.ItemID == v.itemID && it.EditRev == v.editRev
		}) {
			delete(actor.state.cancels, v)
		}
	}
	actor.state.Queue = q
	actor.state.QueuePausedBySystem = q.PausedBySystem
	return nil
}

func (k *Kernel) EditQueueItem(sessionID, itemID string, expectedVer uint64, text string, blobIDs []string, cfgMode model.QueueConfigMode, cfgSnap *model.SessionConfig) (model.QueueState, uint64, error) {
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
	q := cloneQueue(actor.state.Queue)
	found := false
	for i := range q.Items {
		if q.Items[i].ItemID == itemID {
			if q.Items[i].State == model.QueueItemStateDispatching {
				actor.mu.Unlock()
				return model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "该排队消息正在发送中，无法编辑")
			}

			q.Items[i].EditRev++
			q.Items[i].CancelRev = nil
			q.Items[i].Text = text
			q.Items[i].Attachments = atts
			if cfgMode != model.QueueConfigModeUnspecified {
				q.Items[i].ConfigMode = cfgMode
			}
			q.Items[i].ConfigSnapshot = cfgSnap

			q.Items[i].FlushOnIdle = false // #526 P1-GW-4 boundary rule 2
			q.Items[i].UpdatedAtMs = now
			found = true
			break
		}
	}
	if !found {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "queue item not found")
	}
	q.Version++
	if err := k.saveQueueLocked(actor, q); err != nil {
		actor.mu.Unlock()
		return model.QueueState{}, 0, err
	}
	qCopy := cloneQueue(actor.state.Queue)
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
	q := cloneQueue(actor.state.Queue)
	items := q.Items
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
	q.Items = items
	clearFlushOnIdle(&q, now) // #526 P1-GW-4 boundary rule 2
	q.Version++
	if err := k.saveQueueLocked(actor, q); err != nil {
		actor.mu.Unlock()
		return model.QueueState{}, 0, err
	}
	qCopy := cloneQueue(actor.state.Queue)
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
	q := cloneQueue(actor.state.Queue)
	if !removeQueueItemByID(&q, itemID) {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "queue item not found")
	}

	if err := k.saveQueueLocked(actor, q); err != nil {
		actor.mu.Unlock()
		return model.QueueState{}, 0, err
	}
	qCopy := cloneQueue(actor.state.Queue)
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

	q := cloneQueue(actor.state.Queue)
	removeQueueItemByID(&q, itemID)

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
	nextDraft.LastPullRev = nextDraft.Rev
	if err := k.saveQueueWithDraftLocked(actor, q, &nextDraft); err != nil {
		actor.mu.Unlock()
		return model.QueueState{}, model.SessionDraft{}, 0, err
	}
	qCopy := cloneQueue(actor.state.Queue)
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
	if actor.state.Queue.NeedsReview {
		actor.mu.Unlock()
		return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "请先确认并恢复队列")
	}
	// #520 N4: Strictly require State == QUEUED to prevent double-dispatch of DISPATCHING/NEEDS_CONFIRM items!
	if !actor.state.canDispatchItem(actor.state.Queue.Items[idx]) {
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
		return k.steerQueueItemLocked(ctx, actor, idx, it, now)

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
			_, attempt, sourceID, nativeID, nativeTurnID, saveErr := k.enqueueCancelThenDispatchLocked(actor, it.ItemID, "", nil, "", nil, now)
			if saveErr != nil {
				actor.mu.Unlock()
				return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, saveErr
			}
			qCopy := cloneQueue(actor.state.Queue)
			row := BuildSessionRow(actor.state)
			canSend := actor.state.Record.Capabilities.SendMessage
			cancelSaved := actor.state.Foreground.Saved
			agentID := actor.state.Record.AgentID
			rev := k.proj.UpsertSessionRow(row, canSend, true)
			actor.mu.Unlock()
			if attempt != nil {
				// #534/#535: Synchronous cancelTurnSync — never return fake OK on cancel failure!
				if cErr := k.cancelTurnSync(ctx, actor, cancelSaved, agentID, sourceID, nativeID, nativeTurnID, attempt); cErr != nil {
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
			return k.steerQueueItemLocked(ctx, actor, idx, it, now)
		}
		reason := firstNonEmpty(ComputeActionBlockReason(actor.state), "主对话正在回复中，请确认中断当前回复并立即发送")
		actor.mu.Unlock()
		return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, reason)
	}
}

// steerQueueItemLocked consumes the actor lock. Capture the stored item
// before unlocking, separately from the refreshed attachments sent to the driver.
func (k *Kernel) steerQueueItemLocked(ctx context.Context, actor *SessionActor, idx int, it model.QueueItem, now int64) (string, model.SubmitDisposition, model.QueueState, uint64, error) {
	sourceID := actor.state.Record.SourceID
	nativeID := actor.state.Record.NativeID
	nativeTurnID := actor.state.Foreground.NativeTurnID
	turnID := actor.state.Foreground.TurnID
	foregroundGen := actor.state.ForegroundGen
	cfg := actor.state.Record.ActiveConfig
	if it.ConfigMode == model.QueueConfigModePinned && it.ConfigSnapshot != nil {
		cfg = *it.ConfigSnapshot
	}
	isLifecycle := actor.state.Record.Capabilities.TurnLifecycleEvents
	target := &queuedSteer{generation: actor.desktopGeneration, item: actor.state.Queue.Items[idx]}
	version := queueVersion{it.ItemID, it.EditRev}
	actor.state.steering[version] = true
	actor.mu.Unlock()
	qCopy, _, rev, shouldDowngrade, sErr := k.steerSync(ctx, actor, foregroundGen, sourceID, nativeID, nativeTurnID, turnID, it.Text, it.Attachments, cfg, isLifecycle, target, model.SubmitInputModeSteer, false, 0, "", false, now)
	actor.mu.Lock()
	delete(actor.state.steering, version)
	if k.currentActorLocked(actor) {
		// The turn may have ended with this revision blocking the head.
		actor.ensureDequeueScheduledLocked(k.clk.NowMs())
	}
	actor.mu.Unlock()
	if sErr != nil {
		return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, sErr
	}
	if !shouldDowngrade {
		return firstNonEmpty(nativeTurnID, turnID), model.SubmitDispositionSteered, qCopy, rev, nil
	}
	return "", model.SubmitDispositionUnspecified, model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "当前轮次已结束，请重试")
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
	q := cloneQueue(actor.state.Queue)
	q.Paused = paused
	q.PausedBySystem, q.PausedForQuota = false, false
	q.PausedReason = reason
	q.Version++
	if !paused {
		q.NeedsReview = false
	}
	if err := k.saveQueueLocked(actor, q); err != nil {
		actor.mu.Unlock()
		return model.QueueState{}, 0, err
	}
	if !paused {
		actor.state.AttentionFlags &^= (model.AttentionError | model.AttentionQueuePaused)
	}
	qCopy := cloneQueue(actor.state.Queue)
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

func (k *Kernel) ResolveDispatchConfirmation(sessionID, itemID string, action model.DispatchConfirmAction) (model.QueueState, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	if err := k.lockForSubmit(actor); err != nil {
		return model.QueueState{}, 0, err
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

	it := actor.state.Queue.Items[idx]
	if it.State != model.QueueItemStateNeedsConfirm || (action != model.DispatchConfirmActionResend && action != model.DispatchConfirmActionDiscard) {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "该消息无需确认重发")
	}
	if action == model.DispatchConfirmActionDiscard {
		q := cloneQueue(actor.state.Queue)
		removeQueueItemByID(&q, itemID)
		if err := k.saveQueueLocked(actor, q); err != nil {
			actor.mu.Unlock()
			return model.QueueState{}, 0, err
		}
		qCopy := cloneQueue(actor.state.Queue)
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

	atts, err := k.refreshAttachments(sessionID, it.Attachments)
	if err != nil {
		actor.mu.Unlock()
		return model.QueueState{}, 0, err
	}

	it.Attachments = atts

	// #520 N5 (RESEND): Lift system pause, clear AttentionError, move item to head, and dispatch immediately
	// if CanAcceptForegroundTurn is true (otherwise leave QUEUED at head and schedule dequeue).
	q := cloneQueue(actor.state.Queue)
	if actor.state.QueuePausedBySystem && !q.NeedsReview {
		q.Paused, q.PausedBySystem, q.PausedForQuota = false, false, false
		q.PausedReason = ""
	}
	it.State = model.QueueItemStateQueued
	it.UpdatedAtMs = now
	copy(q.Items[1:idx+1], q.Items[:idx])
	q.Items[0] = it
	for i := range q.Items {
		q.Items[i].Position = int64(i)
	}
	q.Version++

	if CanAcceptForegroundTurn(actor.state) {
		dr, err := k.beginDispatchLocked(actor, dispatchSpec{QueueItemID: itemID, Attachments: atts, Resend: &q}, now)
		if err != nil {
			actor.mu.Unlock()
			return model.QueueState{}, 0, err
		}
		rev := k.publishQueueDispatchLocked(actor, dr)
		actor.mu.Unlock()
		go k.dispatchTurnEffect(actor, dr)
		return dr.Queue, rev, nil
	}

	if err := k.saveQueueLocked(actor, q); err != nil {
		actor.mu.Unlock()
		return model.QueueState{}, 0, err
	}
	actor.state.AttentionFlags &^= model.AttentionError
	actor.state.AttentionSummary = ""
	qCopy := cloneQueue(actor.state.Queue)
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
