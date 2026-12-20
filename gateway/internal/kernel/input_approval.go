package kernel

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
)

var errNoResponder = model.NewError(model.ErrorCodeUnsupported, "当前驱动不支持交互式提问回答")

// RespondInput commits the answer only after the owning runtime accepts it.
func (k *Kernel) RespondInput(ctx context.Context, sessionID, requestID, text string) (string, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return "", 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	if err := k.lockForSubmit(actor); err != nil {
		return "", 0, err
	}
	defer actor.beginWriteLocked()()
	if err := k.respondInputLocked(ctx, actor, requestID, text); err != nil {
		return "", 0, err
	}
	return requestID, k.proj.CurrentRev(), nil
}

// Consumes the admission lock. AUTO and explicit replies capture the same
// request generation before unlocking for runtime acquisition.
func (k *Kernel) respondInputLocked(ctx context.Context, actor *SessionActor, requestID, text string) error {
	now := k.clk.NowMs()
	sessionID := actor.state.Record.SessionID
	in, exists := actor.state.PendingInputs[requestID]
	if !exists {
		actor.mu.Unlock()
		return model.NewError(model.ErrorCodeConflict, "待回答请求已失效或不存在")
	}
	if in.ReplyMode != model.InputReplyModeText || in.Source != model.InputSourceLiveRPC || actor.state.Record.Capabilities.InteractiveInput != model.InputCapabilityNativeRPC {
		actor.mu.Unlock()
		return model.NewError(model.ErrorCodeUnsupported, "请在电脑端完成选择")
	}
	sourceID := actor.state.Record.SourceID
	nativeID := actor.state.Record.NativeID
	turnID := actor.state.Foreground.TurnID
	actor.mu.Unlock()

	rt, err := k.agents.AcquireRuntime(ctx, sourceID)
	if err != nil {
		return err
	}
	ir, ok := rt.(driver.InputResponder)
	if !ok {
		return errNoResponder
	}
	if err := k.lockForSubmit(actor); err != nil {
		return err
	}
	current, ok := actor.state.PendingInputs[requestID]
	valid := ok && current.Source == in.Source && current.Generation == in.Generation && current.ReplyMode == model.InputReplyModeText &&
		actor.state.Record.SourceID == sourceID && actor.state.Record.NativeID == nativeID &&
		actor.state.Record.Capabilities.InteractiveInput == model.InputCapabilityNativeRPC
	actor.mu.Unlock()
	if !valid {
		return model.NewError(model.ErrorCodeConflict, "提问已变更")
	}
	if err := ir.RespondInput(ctx, nativeID, requestID, text); err != nil {
		return err
	}

	if err := k.lockForSettlement(actor, sourceID, nativeID); err != nil {
		return err
	}
	userItem := model.Item{
		ItemID:      ids.NewPrefixed("usr"),
		TurnID:      turnID,
		Kind:        model.ItemKindUserMessage,
		Status:      model.ItemStatusCompleted,
		Text:        text,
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
	actor.mu.Unlock()

	k.ingestSessionFact(model.FactInputResolved{
		FactMeta:   model.FactMeta{SID: sessionID, TsMs: now},
		RequestID:  requestID,
		Generation: in.Generation,
	}, now, func(a *SessionActor) bool {
		return a == actor && a.state.Record.SourceID == sourceID && a.state.Record.NativeID == nativeID
	})
	return nil
}

func (k *Kernel) CancelTurn(ctx context.Context, sessionID, turnID string) (bool, string, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return false, "", model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	if err := k.lockForSubmit(actor); err != nil {
		return false, "", err
	}
	// #520: Idempotent no-op when already idle or already cancelling (prevents double-click rollback bug!).
	if actor.state.Foreground.Kind == FGNone {
		actor.mu.Unlock()
		return true, "会话当前空闲", nil
	}
	if actor.state.Foreground.Kind == FGCancelling {
		actor.mu.Unlock()
		return true, "正在停止当前轮次", nil
	}
	if !CanInterruptForeground(actor.state) {
		reason := firstNonEmpty(ComputeActionBlockReason(actor.state), "当前状态无法停止")
		actor.mu.Unlock()
		return false, reason, model.NewError(model.ErrorCodeConflict, reason)
	}
	if turnID == "" {
		turnID = actor.state.Foreground.NativeTurnID
	}
	res := BeginCancel(actor.state, now)
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	if res.DirectoryDirty {
		k.proj.UpsertSessionRow(row, canSend, true)
	}
	defer actor.beginWriteLocked()()
	defer actor.mu.Unlock()
	if err := k.cancelTurnSync(ctx, actor, turnID, nil); err != nil {
		return false, err.Error(), err
	}
	return true, "已发送停止信号", nil
}

func (k *Kernel) DecideApproval(ctx context.Context, dec model.ApprovalDecision, deviceID string) (model.Approval, bool, uint64, error) {
	actor, ok := k.getActor(dec.SessionID)
	if !ok {
		return model.Approval{}, false, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	if err := k.lockForSubmit(actor); err != nil {
		return model.Approval{}, false, 0, err
	}
	ap, exists := actor.state.PendingApprovals[dec.ApprovalID]
	if !exists {
		actor.mu.Unlock()
		if stored, err := k.st.GetApproval(dec.ApprovalID); err == nil && stored.SessionID == dec.SessionID {
			return *stored, true, k.proj.CurrentRev(), nil
		}
		return model.Approval{}, false, 0, model.NewError(model.ErrorCodeNotFound, "approval not found")
	}
	if dec.ExpectedVersion > 0 && ap.Version != dec.ExpectedVersion {
		actor.mu.Unlock()
		return ap, true, k.proj.CurrentRev(), nil
	}
	switch dec.Action {
	case model.ApprovalActionApproveOnce, model.ApprovalActionApproveSession:
		ap.State = model.ApprovalStateApproved
	case model.ApprovalActionEditAndApprove:
		ap.State = model.ApprovalStateModified
		ap.OverwriteArgsJSON = dec.OverwriteArgsJSON
	case model.ApprovalActionDeferToDesktop:
		ap.State = model.ApprovalStateDeferredToDesktop
	default:
		ap.State = model.ApprovalStateRejected
	}
	ap.Version++
	ap.ResolvedAtMs = now
	ap.ResolvedBy = deviceID
	ap.ResolutionReason = dec.Reason
	sourceID := actor.state.Record.SourceID
	actor.mu.Unlock()

	rt, err := k.agents.AcquireRuntime(ctx, sourceID)
	if err != nil {
		return model.Approval{}, false, 0, err
	}
	current := func(a *SessionActor) bool {
		pending, ok := a.state.PendingApprovals[ap.ApprovalID]
		return a == actor && k.currentActorLocked(a) && a.state.Record.SourceID == sourceID && ok && pending.Version == ap.Version-1
	}
	conflict := func() (model.Approval, bool, uint64, error) {
		actor.mu.Lock()
		latest, ok := actor.state.PendingApprovals[ap.ApprovalID]
		actor.mu.Unlock()
		if !ok {
			stored, err := k.st.GetApproval(ap.ApprovalID)
			if err != nil {
				return model.Approval{}, true, 0, model.NewError(model.ErrorCodeConflict, "approval no longer pending")
			}
			latest = *stored
		}
		return latest, true, k.proj.CurrentRev(), nil
	}
	actor.mu.Lock()
	valid := current(actor)

	if valid {
		if actor.inFlightApprovals == 0 {
			actor.approvalsDone = make(chan struct{})
		}
		actor.inFlightApprovals++
		defer actor.finishApproval()
	}
	actor.mu.Unlock()
	if !valid {
		return conflict()
	}
	if err := rt.DecideApproval(ctx, ap.ApprovalID, dec); err != nil {
		return model.Approval{}, false, 0, err
	}
	committed := false
	k.ingestSessionFact(model.FactApprovalResolved{
		FactMeta: model.FactMeta{SID: dec.SessionID, TsMs: now},
		Approval: ap,
	}, now, func(a *SessionActor) bool { committed = current(a); return committed })
	if !committed {
		return conflict()
	}
	actor.mu.Lock()
	defer actor.mu.Unlock()
	if !k.currentActorLocked(actor) {
		return ap, false, k.proj.CurrentRev(), nil
	}
	rev := k.proj.PublishApproval(model.ApprovalUpdated{Approval: ap})
	return ap, false, rev, nil
}

func (a *SessionActor) finishApproval() {
	a.mu.Lock()
	defer a.unlockAfterWrite()
	a.inFlightApprovals--
	if a.inFlightApprovals == 0 {
		close(a.approvalsDone)
		a.approvalsDone = nil
	}
}

func (k *Kernel) AckAttention(sessionID string, flagsMask uint32) (uint32, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return 0, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	if err := k.lockForSubmit(actor); err != nil {
		return 0, 0, err
	}
	clearMask := model.AttentionFlag(flagsMask)
	if clearMask == 0 {
		clearMask = model.AttentionError | model.AttentionQuota | model.AttentionAuthRequired
	}
	actor.state.AttentionFlags &^= clearMask
	RefreshDerivedFlags(actor.state)
	if actor.state.AttentionFlags == model.AttentionNone {
		actor.state.AttentionSummary = ""
	}
	rem := uint32(actor.state.AttentionFlags)
	actor.ensureDequeueScheduledLocked(k.clk.NowMs())
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	rev := k.proj.UpsertSessionRow(row, canSend, true)
	actor.mu.Unlock()
	return rem, rev, nil
}

func (k *Kernel) AckNotification(notifID, sessionID, deviceID string, allForSession bool) (uint64, error) {
	if err := k.st.AckNotification(notifID, sessionID, allForSession); err != nil {
		return 0, err
	}
	rev := k.proj.PublishNotificationAcked(model.NotificationAcked{
		NotifID:            notifID,
		SessionID:          sessionID,
		AckedAllForSession: allForSession,
		AckedByDeviceID:    deviceID,
		AckedAtMs:          k.clk.NowMs(),
	})
	return rev, nil
}

func clearInputs(s *SessionState, source model.InputSource) {
	for id, in := range s.PendingInputs {
		if in.Source == source {
			delete(s.PendingInputs, id)
		}
	}
}

func cloneInput(in model.PendingInput) model.PendingInput {
	in.Questions = slices.Clone(in.Questions)
	for i := range in.Questions {
		in.Questions[i].Options = slices.Clone(in.Questions[i].Options)
	}
	return in
}

func sortedInputs(s *SessionState) []model.PendingInput {
	var out []model.PendingInput
	for _, in := range s.PendingInputs {
		out = append(out, cloneInput(in))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAtMs != out[j].CreatedAtMs {
			return out[i].CreatedAtMs < out[j].CreatedAtMs
		}
		return out[i].RequestID < out[j].RequestID
	})
	return out
}

// Summarize the first prompt using a fixed vocabulary. Never copy paths,
// credentials, option text or other untrusted content to the lock screen.
func inputSummary(in model.PendingInput) string {
	if len(in.Questions) == 0 {
		return "请在电脑端查看待回答的问题"
	}
	q := in.Questions[0]
	prompt := strings.ToLower(q.Prompt)
	for _, topic := range []struct{ word, summary string }{
		{"方案", "请确认方案"}, {"主题", "请选择主题"}, {"格式", "请选择格式"}, {"继续", "请确认是否继续"}, {"命名", "请确认名称"}, {"continue", "请确认是否继续"}, {"format", "请选择格式"}, {"name", "请确认名称"},
	} {
		if strings.Contains(prompt, topic.word) {
			return topic.summary
		}
	}
	if len(q.Options) == 0 {
		return "有一道问题等待回答"
	}
	kind := "单选"
	if q.MultiSelect {
		kind = "多选"
	}
	return fmt.Sprintf("请回答%s题（%d 个选项）", kind, len(q.Options))
}

// Called under the actor lock so resolution cannot overtake publication.
func (k *Kernel) syncInputNotifications(s *SessionState, prev map[string]model.PendingInput, replay bool, now int64) {
	if prev == nil {
		return
	}
	sid := s.Record.SessionID
	prefix := "input:" + sid + ":"
	for id := range prev {
		if _, ok := s.PendingInputs[id]; !ok {
			_, _ = k.AckNotification(prefix+id, sid, "", false)
		}
	}
	if replay {
		return
	}
	for id, in := range s.PendingInputs {
		if _, ok := prev[id]; ok {
			continue
		}
		k.proj.PublishNotification(model.HostNotification{NotifID: prefix + id, SessionID: sid, Kind: model.NotificationKindNeedsInput, HighPriority: true, CollapseKey: "input:" + id, Title: effectiveTitle(s), Body: inputSummary(in), CreatedAtMs: now})
	}
}

// interruptAndSendLocked consumes the lock. Only the caller starting the
// stop waits for the RPC. Joiners acknowledge their queue write immediately.
func (k *Kernel) interruptAndSendLocked(ctx context.Context, actor *SessionActor, existingItemID string, p SubmitInputParams, atts []model.AttachmentRef, now int64) (*SubmitInputResult, error) {
	defer actor.beginWriteLocked()()
	defer actor.mu.Unlock()
	s := actor.state
	joining := s.Foreground.Kind == FGCancelling
	submitted := p.captureDraft(s.Draft)
	item, attempt, err := k.enqueueCancelThenDispatchLocked(actor, existingItemID, p, atts, now)
	if err != nil {
		return nil, err
	}
	k.proj.UpsertSessionRow(BuildSessionRow(s), s.Record.Capabilities.SendMessage, true)
	var receipt *deliveryReceipt
	if attempt != nil && !joining {
		v := attempt.version
		receipt = s.receipts[v]
		if receipt == nil {
			receipt = &deliveryReceipt{inserted: existingItemID == "", draftSubmission: submitted}
			s.receipts[v] = receipt
		}
		// Only a queued revision can start a new stop. Any earlier
		// reservation (including a confirmed retry) no longer applies.
		receipt.resetDelivery()
		attempt.rollbackEpoch = receipt.rollbackEpoch
		receipt.waiters++
		err := k.cancelTurnSync(ctx, actor, s.Foreground.NativeTurnID, attempt)
		receipt.waiters--
		defer s.releaseReceipt(v)
		if err != nil {
			return nil, err
		}
		receipt.acknowledge()
		submitted.clearDraft = submitted.clearDraft && receipt.ownsDraft(s.Draft)
		now = k.clk.NowMs()
	} else if existingItemID != "" {
		// Acknowledging an existing revision gives it an independent
		// owner, even if a reorder already cleared its priority.
		v := queueVersion{item.ItemID, item.EditRev}
		if r := s.receipts[v]; r != nil {
			r.acknowledge()
		}
		if a := s.cancels[v]; a != nil {
			a.shared = true
		}
	}

	// Delivery already settled the draft. Do not clear a fresh identical
	// draft saved while the original stop was still returning.
	out := &SubmitInputResult{SessionID: s.Record.SessionID, Queue: cloneQueue(s.Queue),
		Draft: s.Draft, AppliedRev: k.proj.CurrentRev()}
	if receipt != nil && receipt.rollbackEpoch == attempt.rollbackEpoch && receipt.disposition != model.SubmitDispositionUnspecified {
		out.Disposition, out.TurnID = receipt.disposition, receipt.turnID
		return out, nil
	}
	out.Disposition, out.QueueItemID = model.SubmitDispositionQueued, item.ItemID
	unchanged := false
	for _, queued := range s.Queue.Items {
		if queued.ItemID == item.ItemID {
			unchanged = queued.EditRev == item.EditRev
			out.QueuePosition = int32(queued.Position)
			break
		}
	}
	// Successful settlement may retire the reservation without changing the item.
	if !submitted.clearDraft || !CanEnqueue(s) || !unchanged {
		return out, nil
	}
	if draft, ok := submitted.clear(s.Draft, p.Text, now); ok {
		if err := k.st.SaveDraft(&draft); err != nil {
			// The interrupt was accepted. A retry could duplicate the send.
			k.logger.Printf("persist interrupt draft clear: %v", err)
		} else {
			if receipt != nil {
				receipt.clearDraft = false
			}
			s.Draft, out.Draft = draft, draft
			actor.appendEventsLocked([]model.SessionEvent{{
				TsMs: now, Kind: model.EventDetailPatch, DetailPatch: &model.SessionDetailPatch{Draft: &draft},
			}})
		}
	}
	return out, nil
}

func (k *Kernel) enqueueCancelThenDispatchLocked(actor *SessionActor, existingItemID string, p SubmitInputParams, atts []model.AttachmentRef, now int64) (model.QueueItem, *cancelAttempt, error) {
	pendingIdx, alreadyPending := FindPendingFlushItem(actor.state)
	q := cloneQueue(actor.state.Queue)

	var item model.QueueItem
	if existingItemID != "" {
		// Preserve the pending flush if the same request is repeated.
		if alreadyPending && q.Items[pendingIdx].ItemID == existingItemID {
			return q.Items[pendingIdx], nil, nil
		}
		idx := slices.IndexFunc(q.Items, func(it model.QueueItem) bool { return it.ItemID == existingItemID })
		if idx < 0 {
			return item, nil, model.NewError(model.ErrorCodeNotFound, "queue item not found")
		}
		item = q.Items[idx]
		q.Items = slices.Delete(q.Items, idx, idx+1)
	} else {
		item = model.QueueItem{
			ItemID: ids.NewPrefixed("qi"), SessionID: actor.state.Record.SessionID,
			Text: p.Text, Attachments: atts, ConfigMode: model.QueueConfigModeInherit,
			State: model.QueueItemStateQueued, CreatedByDevice: p.DeviceID, CreatedAtMs: now,
		}
	}
	// A second interrupt queues behind the original pending flush.
	if alreadyPending {
		item.Position = 1
	} else {
		item.Position = 0
	}
	item.UpdatedAtMs = now
	item.FlushOnIdle = !alreadyPending
	if !alreadyPending {
		item.CancelRev = new(item.EditRev)
	}
	q.Items = slices.Insert(q.Items, int(item.Position), item)
	for i := range q.Items {
		q.Items[i].Position = int64(i)
	}
	q.Version++
	if err := k.saveQueueLocked(actor, q); err != nil {
		return model.QueueItem{}, nil, err
	}

	var attempt *cancelAttempt
	if !alreadyPending {
		s := actor.state
		if s.Foreground.Kind != FGCancelling {
			BeginCancel(s, now)
		}
		// A reorder clears priority but does not retire a reservation.
		// Re-promoting that revision must preserve the original owner.
		v := queueVersion{item.ItemID, item.EditRev}
		attempt = s.cancels[v]
		if attempt == nil || attempt.saved != s.Foreground.Saved {
			attempt = &cancelAttempt{version: v, inserted: existingItemID == "", saved: s.Foreground.Saved}
			s.cancels[v] = attempt
		}
	}
	actor.appendEventsLocked([]model.SessionEvent{confirmationPatch(q, now)})
	RefreshDerivedFlags(actor.state)
	return item, attempt, nil
}

// The caller holds actor.mu on entry and return. Release it only for I/O
// with the driver so the result and receipt share a single snapshot.
func (k *Kernel) cancelTurnSync(ctx context.Context, actor *SessionActor, turnID string, owner *cancelAttempt) error {
	s := actor.state
	saved := s.Foreground.Saved
	rec := s.Record
	err := func() error {
		actor.mu.Unlock()
		defer actor.mu.Lock()
		cancelCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		rt, err := k.agents.AcquireRuntime(cancelCtx, rec.SourceID)
		if err != nil {
			return err
		}
		return rt.CancelTurn(cancelCtx, rec.NativeID, turnID)
	}()
	if !k.currentActorLocked(actor) {
		return model.NewError(model.ErrorCodeNotFound, "session unavailable")
	}
	fg := s.Foreground.unwrapUnknown()
	// Natural completion or a committed send already satisfied the stop.
	if owner != nil {
		r := s.receipts[owner.version]
		if r.rollbackEpoch != owner.rollbackEpoch || r.disposition != model.SubmitDispositionUnspecified {
			return nil
		}
	}
	if fg.Kind == FGNone && (owner == nil || !s.receipts[owner.version].rollbackPending) {
		return nil
	}
	same := fg.Kind == FGCancelling && saved != nil && fg.Saved == saved && fg.TurnID == saved.TurnID &&
		s.Record.AgentID == rec.AgentID && s.Record.SourceID == rec.SourceID && s.Record.NativeID == rec.NativeID
	if err == nil && same {
		return nil
	}
	now := k.clk.NowMs()
	if err != nil {
		k.logger.Printf("cancelTurnSync failed for %s: %v", rec.SessionID, err)
		if same {
			*fg = *saved
		}
	}
	// Foreground rollback is conditional on the original turn. The queue
	// reservations belong to this RPC even after a different turn starts.
	changed := k.settleCancelLocked(actor, saved, owner, err != nil, same, now)
	if same || changed {
		var r ReduceResult
		updatePhase(s, now, &r)
		k.proj.UpsertSessionRow(BuildSessionRow(s), s.Record.Capabilities.SendMessage, true)
	}
	return err
}

func (k *Kernel) settleCancelLocked(actor *SessionActor, saved *ForegroundSlot, owner *cancelAttempt, rejected, same bool, now int64) bool {
	s := actor.state
	q := cloneQueue(s.Queue)
	if rejected && owner != nil {
		r := s.receipts[owner.version]
		r.rollbackPending = r.inserted
	}
	var affected []int
	joined := false
	for i := len(q.Items) - 1; i >= 0; i-- {
		it := &q.Items[i]
		v := queueVersion{it.ItemID, it.EditRev}
		a := s.cancels[v]
		r := s.receipts[v]
		// A newer stop may have rejected and left only a durable fence.
		// The first acknowledgement retires it, even with older waiters.
		// Otherwise the last rejection completes the deferred rollback.
		if a == nil && owner != nil && v == owner.version && it.State == model.QueueItemStateQueued &&
			it.CancelRev != nil && (!rejected || r.waiters == 1) {
			a = owner
		}
		if a == nil || a.saved != saved {
			continue
		}
		// Revoke permission before attempting a write. The durable marker
		// still fences restart if SQLite rejects the entire transaction.
		delete(s.cancels, v)
		joined = joined || a != owner || a.shared
		affected = append(affected, i)
		it.FlushOnIdle, it.CancelRev, it.UpdatedAtMs = false, nil, now
		if rejected && r != nil && r.rollbackPending {
			if r.waiters == 1 && !s.steering[v] {
				removeQueueItemByID(&q, it.ItemID)
				continue
			}
			// A steer can outlive the last stop, but cannot replace the
			// independent crash fence of another outstanding waiter.
			if r.waiters > 1 || it.SteerRev == nil {
				it.CancelRev = new(it.EditRev)
			}
			q.Version++
			continue
		}
		if it.SteerRev != nil {
			q.Version++
			continue
		}
		if rejected && a.inserted && (a != owner || a.shared) {
			// A joiner already got an acknowledgement and may have cleared
			// its draft. Keep its text available for explicit confirmation.
			it.State = model.QueueItemStateNeedsConfirm
			if !q.Paused {
				q.Paused, q.PausedBySystem, q.PausedReason = true, true, "停止失败，请确认是否重发"
			}
		}
		q.Version++
	}
	if len(affected) == 0 {
		return false
	}
	if k.saveQueueLocked(actor, q) == nil {
		actor.appendEventsLocked([]model.SessionEvent{confirmationPatch(q, now)})
		// The turn may have ended while a rejected peer fenced the head.
		actor.ensureDequeueScheduledLocked(now)
	} else {
		const reason = "停止状态未知，请确认是否重发"
		for _, i := range affected {
			it := &s.Queue.Items[i]
			switch {
			case it.SteerRev != nil && rejected:
				it.FlushOnIdle = false
				if r := s.receipts[queueVersion{it.ItemID, it.EditRev}]; r == nil || !r.rollbackPending || r.waiters == 1 {
					it.CancelRev = nil
				}
			case same && !joined:
				// Mirror the committed version and markers until the active
				// turn ends or the user resolves the confirmation. Neither
				// marker grants dispatch permission in NEEDS_CONFIRM.
				s.markQueueConfirmation(i, reason)
				actor.appendEventsLocked([]model.SessionEvent{confirmationPatch(s.Queue, now)})
			default:
				k.requireQueueConfirmationLocked(actor, i, reason, now)
			}
		}
	}
	return true
}
