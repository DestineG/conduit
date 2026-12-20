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
	now := k.clk.NowMs()
	if err := k.lockForSubmit(actor); err != nil {
		return "", 0, err
	}
	in, exists := actor.state.PendingInputs[requestID]
	if !exists {
		actor.mu.Unlock()
		return "", 0, model.NewError(model.ErrorCodeConflict, "待回答请求已失效或不存在")
	}
	if in.ReplyMode != model.InputReplyModeText || in.Source != model.InputSourceLiveRPC || actor.state.Record.Capabilities.InteractiveInput != model.InputCapabilityNativeRPC {
		actor.mu.Unlock()
		return "", 0, model.NewError(model.ErrorCodeUnsupported, "请在电脑端完成选择")
	}
	accID := actor.state.Record.AccountID
	nativeID := actor.state.Record.NativeID
	turnID := actor.state.Foreground.TurnID
	actor.mu.Unlock()

	rt, err := k.accounts.AcquireRuntime(ctx, accID)
	if err != nil {
		return "", 0, err
	}
	ir, ok := rt.(driver.InputResponder)
	if !ok {
		return "", 0, errNoResponder
	}
	actor.mu.Lock()
	current, ok := actor.state.PendingInputs[requestID]
	valid := k.currentActorLocked(actor) && ok && current.Generation == in.Generation && current.ReplyMode == model.InputReplyModeText &&
		actor.state.Record.AccountID == accID && actor.state.Record.NativeID == nativeID &&
		actor.state.Record.Capabilities.InteractiveInput == model.InputCapabilityNativeRPC
	actor.mu.Unlock()
	if !valid {
		return "", 0, model.NewError(model.ErrorCodeConflict, "提问已变更")
	}
	if err := ir.RespondInput(ctx, nativeID, requestID, text); err != nil {
		return "", 0, err
	}

	// Only append user bubble and resolve PendingInputs AFTER RPC succeeds!
	if err := k.lockForSubmit(actor); err != nil {
		return "", 0, err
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
	}, now, func(a *SessionActor) bool { return a == actor && k.currentActorLocked(a) })
	return requestID, k.proj.CurrentRev(), nil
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
	accID := actor.state.Record.AccountID
	nativeID := actor.state.Record.NativeID
	if turnID == "" {
		turnID = actor.state.Foreground.NativeTurnID
	}
	res := BeginCancel(actor.state, now)
	cancelSaved := actor.state.Foreground.Saved
	agentID := actor.state.Record.AgentID
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	if res.DirectoryDirty {
		k.proj.UpsertSessionRow(row, canSend, true)
	}
	actor.mu.Unlock()
	if err := k.cancelTurnSync(ctx, actor, cancelSaved, agentID, accID, nativeID, turnID, true, ""); err != nil {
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
		if stored, err := k.st.GetApproval(dec.ApprovalID); err == nil {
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
	accID := actor.state.Record.AccountID
	actor.mu.Unlock()

	rt, err := k.accounts.AcquireRuntime(ctx, accID)
	if err != nil {
		return model.Approval{}, false, 0, err
	}
	current := func(a *SessionActor) bool {
		pending, ok := a.state.PendingApprovals[ap.ApprovalID]
		return a == actor && k.currentActorLocked(a) && a.state.Record.AccountID == accID && ok && pending.Version == ap.Version-1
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
	if valid && actor.state.SwitchInFlight {
		actor.mu.Unlock()
		return model.Approval{}, false, 0, model.NewError(model.ErrorCodeConflict, "account switch in progress")
	}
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
	defer a.mu.Unlock()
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

// enqueueCancelThenDispatchLocked persists the message at queue head with FlushOnIdle=true and begins
// FGCancelling (or places it at position 1 without overwriting if a pending FlushOnIdle item already exists).
// Caller MUST hold actor.mu. (#515, #526 P1-GW-2)
func (k *Kernel) enqueueCancelThenDispatchLocked(actor *SessionActor, existingItemID, text string, atts []model.AttachmentRef, deviceID string, draftCopy *model.SessionDraft, now int64) (model.QueueItem, bool, string, string, string) {
	pendingIdx, alreadyPending := FindPendingFlushItem(actor.state)
	alreadyCancelling := actor.state.Foreground.Kind == FGCancelling

	var item model.QueueItem
	if alreadyPending {
		// P1-GW-2(b): Idempotently preserve #1 FlushOnIdle if caller re-triggers the SAME pending item!
		if existingItemID != "" && actor.state.Queue.Items[pendingIdx].ItemID == existingItemID {
			return actor.state.Queue.Items[pendingIdx], false, "", "", ""
		}
		// Boundary rule 3 (#515): second interrupt-and-send does NOT overwrite the #1 pending item; place at pos 1.
		insertPos := 1
		if len(actor.state.Queue.Items) == 0 {
			insertPos = 0
		}
		if existingItemID != "" {
			idx := -1
			for i := range actor.state.Queue.Items {
				if actor.state.Queue.Items[i].ItemID == existingItemID {
					idx = i
					break
				}
			}
			if idx >= 0 {
				item = actor.state.Queue.Items[idx]
				item.FlushOnIdle = false
				item.UpdatedAtMs = now
				actor.state.Queue.Items = append(actor.state.Queue.Items[:idx], actor.state.Queue.Items[idx+1:]...)
				if insertPos > len(actor.state.Queue.Items) {
					insertPos = len(actor.state.Queue.Items)
				}
				actor.state.Queue.Items = append(actor.state.Queue.Items[:insertPos], append([]model.QueueItem{item}, actor.state.Queue.Items[insertPos:]...)...)
			}
		} else {
			item = model.QueueItem{
				ItemID:          ids.NewPrefixed("qi"),
				SessionID:       actor.state.Record.SessionID,
				Position:        int64(insertPos),
				Text:            text,
				Attachments:     atts,
				ConfigMode:      model.QueueConfigModeInherit,
				State:           model.QueueItemStateQueued,
				CreatedByDevice: deviceID,
				CreatedAtMs:     now,
				UpdatedAtMs:     now,
				FlushOnIdle:     false,
			}
			actor.state.Queue.Items = append(actor.state.Queue.Items[:insertPos], append([]model.QueueItem{item}, actor.state.Queue.Items[insertPos:]...)...)
		}
		for i := range actor.state.Queue.Items {
			actor.state.Queue.Items[i].Position = int64(i)
			if actor.state.Queue.Items[i].ItemID == item.ItemID {
				item.Position = int64(i)
			}
		}
		actor.state.Queue.Version++
		_ = k.st.SaveQueueState(actor.state.Queue)
		qCopy := actor.state.Queue
		qCopy.Items = append([]model.QueueItem(nil), actor.state.Queue.Items...)
		actor.appendEventsLocked([]model.SessionEvent{{
			TsMs:        now,
			Kind:        model.EventDetailPatch,
			DetailPatch: &model.SessionDetailPatch{Queue: &qCopy, Draft: draftCopy},
		}})
		RefreshDerivedFlags(actor.state)
		return item, false, "", "", ""
	}

	// !alreadyPending: Place at head (position 0) with FlushOnIdle = true and persist to SQLite.
	if existingItemID != "" {
		idx := -1
		for i := range actor.state.Queue.Items {
			if actor.state.Queue.Items[i].ItemID == existingItemID {
				idx = i
				break
			}
		}
		if idx >= 0 {
			item = actor.state.Queue.Items[idx]
			item.FlushOnIdle = true
			item.UpdatedAtMs = now
			if idx > 0 {
				actor.state.Queue.Items = append(actor.state.Queue.Items[:idx], actor.state.Queue.Items[idx+1:]...)
				actor.state.Queue.Items = append([]model.QueueItem{item}, actor.state.Queue.Items...)
			} else {
				actor.state.Queue.Items[0] = item
			}
		}
	} else {
		item = model.QueueItem{
			ItemID:          ids.NewPrefixed("qi"),
			SessionID:       actor.state.Record.SessionID,
			Position:        0,
			Text:            text,
			Attachments:     atts,
			ConfigMode:      model.QueueConfigModeInherit,
			State:           model.QueueItemStateQueued,
			CreatedByDevice: deviceID,
			CreatedAtMs:     now,
			UpdatedAtMs:     now,
			FlushOnIdle:     true,
		}
		actor.state.Queue.Items = append([]model.QueueItem{item}, actor.state.Queue.Items...)
	}
	for i := range actor.state.Queue.Items {
		actor.state.Queue.Items[i].Position = int64(i)
	}
	item.Position = 0
	actor.state.Queue.Version++
	_ = k.st.SaveQueueState(actor.state.Queue)

	var needCancel bool
	var accID, nativeID, nativeTurnID string
	if !alreadyCancelling {
		accID = actor.state.Record.AccountID
		nativeID = actor.state.Record.NativeID
		nativeTurnID = actor.state.Foreground.NativeTurnID
		BeginCancel(actor.state, now)
		needCancel = true
	}

	qCopy := actor.state.Queue
	qCopy.Items = append([]model.QueueItem(nil), actor.state.Queue.Items...)
	actor.appendEventsLocked([]model.SessionEvent{{
		TsMs:        now,
		Kind:        model.EventDetailPatch,
		DetailPatch: &model.SessionDetailPatch{Queue: &qCopy, Draft: draftCopy},
	}})
	return item, needCancel, accID, nativeID, nativeTurnID
}

// cancelTurnSync is the single bounded synchronous cancel primitive reused by all 4 cancel entry points
// (CancelTurn, FlushQueueItem, SubmitInput, SwitchSessionAccount; #534/#535).
// Never fire-and-forget: on RPC failure, rolls back FGCancelling -> Saved (ONLY if still FGCancelling),
// clears FlushOnIdle or removes newly inserted item, logs, and returns the real error!
func (k *Kernel) cancelTurnSync(ctx context.Context, actor *SessionActor, cancelSaved *ForegroundSlot, agentID, accID, nativeID, turnID string, clearFlushOnRollback bool, removeItemIDOnRollback string) error {
	cancelCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rt, err := k.accounts.AcquireRuntime(cancelCtx, accID)
	if err == nil {
		err = rt.CancelTurn(cancelCtx, nativeID, turnID)
	}
	if err == nil {
		return nil
	}

	k.logger.Printf("cancelTurnSync failed for %s: %v", actor.SessionID(), err)
	now := k.clk.NowMs()
	actor.mu.Lock()
	if !k.currentActorLocked(actor) {
		actor.mu.Unlock()
		return err
	}
	// #539 P1-GW4-2: ONLY roll back Foreground and Queue if STILL in FGCancelling!
	// If the old turn already finished naturally while CancelTurn was in flight, never delete
	// a newly-dispatched item or return an error when the cancel goal is already achieved.
	fg := actor.state.Foreground.unwrapUnknown()
	if fg.Kind != FGCancelling {
		alreadySatisfied := fg.Kind == FGNone ||
			(removeItemIDOnRollback != "" && fg.QueueItemID == removeItemIDOnRollback)
		actor.mu.Unlock()
		if alreadySatisfied {
			return nil
		}
		return err
	}
	// BeginCancel clones the slot once per reservation, even for a retry.
	rec := actor.state.Record
	if cancelSaved == nil || fg.Saved != cancelSaved || fg.TurnID != cancelSaved.TurnID ||
		rec.AgentID != agentID || rec.AccountID != accID || rec.NativeID != nativeID {
		actor.mu.Unlock()
		return err
	}
	// Roll back only the cancellation, preserving any disconnect during the RPC.
	*fg = *cancelSaved
	queueChanged := false
	if removeItemIDOnRollback != "" {
		if removeQueueItemByID(&actor.state.Queue, removeItemIDOnRollback) {
			queueChanged = true
		}
	} else if clearFlushOnRollback && clearFlushOnIdle(&actor.state.Queue, now) {
		queueChanged = true
	}
	if queueChanged {
		_ = k.st.SaveQueueState(actor.state.Queue)
		qCopy := actor.state.Queue
		qCopy.Items = append([]model.QueueItem(nil), actor.state.Queue.Items...)
		actor.appendEventsLocked([]model.SessionEvent{{
			TsMs:        now,
			Kind:        model.EventDetailPatch,
			DetailPatch: &model.SessionDetailPatch{Queue: &qCopy},
		}})
	}
	var r ReduceResult
	updatePhase(actor.state, now, &r)
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	k.proj.UpsertSessionRow(row, canSend, true)
	actor.mu.Unlock()
	return err
}
