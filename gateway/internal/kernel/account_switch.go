package kernel

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/account"
	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

type SwitchAccountResult struct {
	ResolvedMode      model.AccountSwitchMode
	EffectiveNextTurn bool
	Detail            model.SessionDetail
	Notice            string
	AppliedRev        uint64
}

func (k *Kernel) SwitchSessionAccount(ctx context.Context, sessionID, targetAccountID string, mode model.SwitchAccountMode, autoResumeQueue, autoContinue bool) (*SwitchAccountResult, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return nil, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	if err := k.lockForSubmit(actor); err != nil {
		return nil, err
	}
	if actor.state.SwitchInFlight {
		actor.mu.Unlock()
		return nil, &model.DomainError{Code: model.ErrorCodeConflict, Message: "account switch in progress", PreEffect: true}
	}
	// Pool eviction locks actors under the pool lock. Read only the store here.
	targetAcc, err := k.st.GetAccount(targetAccountID)
	if err != nil {
		actor.mu.Unlock()
		return nil, model.NewError(model.ErrorCodeNotFound, "target account not found")
	}
	if err := validateSwitchTarget(targetAcc); err != nil {
		actor.mu.Unlock()
		return nil, err
	}
	toLabel := account.EffectiveSwitchLabel(*targetAcc, 1)
	now := k.clk.NowMs()

	if actor.state.Record.AgentID != targetAcc.AgentID {
		actor.mu.Unlock()
		return nil, model.NewError(model.ErrorCodeInvalidArgument, "cannot switch across different agents")
	}
	if actor.state.Record.Capabilities.AccountSwitchMode == model.AccountSwitchModeHostManaged {
		actor.mu.Unlock()
		return nil, model.NewError(model.ErrorCodeUnsupported, "this agent is host-managed and does not support in-session account switching")
	}
	// #516/#520: CanSwitchAccountNow ONLY requires SlotFree(s) — allows switching away from
	// AccountBlocked or DriverUnhealthy accounts immediately!
	for id, target := range actor.switchDeferred {
		if target != targetAccountID {
			delete(actor.switchDeferred, id)
		}
	}
	if fg := actor.state.Foreground; fg.Kind == FGDispatching && !fg.SendStarted {
		if k.releaseUnsentDispatchLocked(actor) {
			defer k.propagateChildBusy(sessionID)
		}
	}
	if !CanSwitchAccountNow(actor.state) {
		pas := &model.PendingAccountSwitch{
			TargetAccountID:            targetAcc.AccountID,
			TargetAccountLabel:         toLabel,
			Mode:                       mode,
			AutoResumeQueue:            autoResumeQueue,
			AutoContinueAfterInterrupt: autoContinue,
			RequestedAtMs:              now,
		}
		if pas.Mode == model.SwitchAccountModeUnspecified {
			pas.Mode = model.SwitchAccountModeAfterCurrent
		}
		actor.state.PendingAccountSwitch = pas

		var needCancel bool
		var cancelAccID, cancelNativeID, cancelTurnID string
		if mode == model.SwitchAccountModeInterrupt && CanInterruptForeground(actor.state) {
			cancelAccID = actor.state.Record.AccountID
			cancelNativeID = actor.state.Record.NativeID
			cancelTurnID = actor.state.Foreground.NativeTurnID
			BeginCancel(actor.state, now)
			needCancel = true
		}

		detail := actor.DetailLocked()
		row := BuildSessionRow(actor.state)
		canSend := actor.state.Record.Capabilities.SendMessage
		actor.appendEventsLocked([]model.SessionEvent{{
			TsMs:        now,
			Kind:        model.EventDetailPatch,
			DetailPatch: &model.SessionDetailPatch{PendingAccountSwitch: pas},
		}})
		cancelSaved := actor.state.Foreground.Saved
		agentID := actor.state.Record.AgentID
		rev := k.proj.UpsertSessionRow(row, canSend, true)
		actor.mu.Unlock()
		notice := fmt.Sprintf("已预约在本轮结束后切换至「%s」", toLabel)
		if needCancel {
			if cErr := k.cancelTurnSync(ctx, actor, cancelSaved, agentID, cancelAccID, cancelNativeID, cancelTurnID, false, ""); cErr != nil {
				notice = "停止失败，已改为本轮结束后自动切换"
			} else {
				notice = fmt.Sprintf("正在停止当前轮次，随后切换至「%s」", toLabel)
			}
		}
		return &SwitchAccountResult{
			ResolvedMode:      targetAcc.SwitchMode,
			EffectiveNextTurn: true,
			Detail:            detail,
			Notice:            notice,
			AppliedRev:        rev,
		}, nil
	}
	if actor.state.PendingAccountSwitch != nil {
		actor.state.PendingAccountSwitch = nil
		actor.appendEventsLocked([]model.SessionEvent{{TsMs: now, Kind: model.EventDetailPatch, DetailPatch: &model.SessionDetailPatch{PendingAccountSwitchCleared: true}}})
	}
	actor.inFlightSwitchTarget = targetAccountID
	actor.state.SwitchInFlight = true
	actor.mu.Unlock()
	result, err := k.performAccountSwitchNow(ctx, actor, targetAcc, autoResumeQueue, true)
	if err != nil {
		k.releaseFailedSwitch(actor)
	}
	return result, err
}

func (k *Kernel) finishFailedSwitchLocked(a *SessionActor) bool {
	a.inFlightSwitchTarget = ""
	a.state.SwitchInFlight = false
	a.portReservation = nil
	if !k.currentActorLocked(a) {
		return false
	}
	a.switchDeferred = nil
	return true
}

func (k *Kernel) releaseFailedSwitch(actor *SessionActor) {
	actor.mu.Lock()
	k.releaseFailedSwitchLocked(actor)
	actor.mu.Unlock()
}

func (k *Kernel) releaseFailedSwitchLocked(actor *SessionActor) {
	if !k.finishFailedSwitchLocked(actor) {
		return
	}
	actor.ensureDequeueScheduledLocked(k.clk.NowMs())
	k.proj.UpsertSessionRow(BuildSessionRow(actor.state), actor.state.Record.Capabilities.SendMessage, true)
	if actor.state.PendingAccountSwitch != nil {
		go k.executePendingAccountSwitch(actor)
	}
}

func (k *Kernel) executePendingAccountSwitch(actor *SessionActor) {
	actor.mu.Lock()
	pas := actor.state.PendingAccountSwitch
	if !k.currentActorLocked(actor) || pas == nil || actor.state.SwitchInFlight || !CanSwitchAccountNow(actor.state) {
		actor.mu.Unlock()
		return
	}
	actor.state.SwitchInFlight = true
	actor.inFlightSwitchTarget = pas.TargetAccountID
	actor.mu.Unlock()
	target, err := k.accounts.GetAccount(pas.TargetAccountID)
	if err == nil {
		_, err = k.performAccountSwitchNow(context.Background(), actor, target, pas.AutoResumeQueue, true)
	}
	if err == nil {
		return
	}

	actor.mu.Lock()
	now := k.clk.NowMs()
	s := actor.state
	if !k.finishFailedSwitchLocked(actor) {
		actor.mu.Unlock()
		return
	}
	s.PendingAccountSwitch = nil
	notice := model.Item{ItemID: ids.NewPrefixed("sw"), Kind: model.ItemKindSystemNotice, Status: model.ItemStatusFailed, Text: "账号切换失败，请检查目标账号后重试", StartedAtMs: now, UpdatedAtMs: now}
	s.ItemIndex[notice.ItemID] = len(s.Items)
	s.Items = append(s.Items, notice)
	actor.appendEventsLocked([]model.SessionEvent{
		{TsMs: now, Kind: model.EventDetailPatch, DetailPatch: &model.SessionDetailPatch{PendingAccountSwitchCleared: true}},
		{TsMs: now, Kind: model.EventItemUpsert, ItemID: notice.ItemID, ItemUpsert: &notice},
	})
	actor.ensureDequeueScheduledLocked(now)
	k.proj.UpsertSessionRow(BuildSessionRow(s), s.Record.Capabilities.SendMessage, true)
	actor.mu.Unlock()
}

func (k *Kernel) performAccountSwitchNow(ctx context.Context, actor *SessionActor, targetAcc *model.Account, autoResumeQueue, clearPending bool) (result *SwitchAccountResult, retErr error) {
	return k.performReservedSwitch(ctx, actor, targetAcc, autoResumeQueue, clearPending, nil)
}

func (k *Kernel) performReservedSwitch(ctx context.Context, actor *SessionActor, targetAcc *model.Account, autoResumeQueue, clearPending bool, reservation *portReservation) (result *SwitchAccountResult, retErr error) {
	actor.mu.Lock()
	// SwitchInFlight closes admission. Let decisions already on the wire
	// commit before collecting pending approvals for expiry.
	if done := actor.approvalsDone; done != nil {
		actor.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-done:
		}
		actor.mu.Lock()
	}
	now := k.clk.NowMs()
	if !k.currentActorLocked(actor) || (reservation != nil && !reservation.validLocked(actor)) {
		actor.mu.Unlock()
		return nil, store.ErrNotFound
	}
	fromAccID := actor.state.Record.AccountID
	oldNativeID := actor.state.Record.NativeID
	wsRoot := actor.state.Record.WorkspaceRoot
	title := effectiveTitle(actor.state)
	handoff := buildHandoffSummary(actor.state)
	agentID := actor.state.Record.AgentID
	actor.mu.Unlock()

	fresh, err := k.st.GetAccount(targetAcc.AccountID)
	if err != nil {
		return nil, err
	}
	if err := validateSwitchTarget(fresh); err != nil {
		return nil, err
	}
	from, err := k.st.GetAccount(fromAccID)
	if err != nil {
		return nil, err
	}
	fromLabel := account.EffectiveSwitchLabel(*from, 1)
	toLabel := account.EffectiveSwitchLabel(*fresh, 1)
	drv, ok := k.accounts.Pool().Driver(agentID)
	if !ok {
		return nil, model.NewError(model.ErrorCodeAgentUnavailable, "driver unavailable")
	}

	resolvedMode := model.AccountSwitchModeRebind
	newNativeID := oldNativeID
	portAttempted := false
	portResult := ""

	fromEnv, err := k.accounts.ResolveAccountEnv(fromAccID)
	if err != nil {
		return nil, err
	}
	toEnv, err := k.accounts.ResolveAccountEnv(targetAcc.AccountID)
	if err != nil {
		return nil, err
	}

	sid := actor.SessionID()
	var copied string
	cleanup := func() error {
		if copied == "" {
			return nil
		}
		path := copied
		copied = ""
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			err = fmt.Errorf("remove ported rollout %q: %w", path, err)
			k.logger.Printf("%v", err)
			return err
		}
		return nil
	}
	defer func() {
		if err := cleanup(); err != nil {
			retErr = errors.Join(retErr, err)
		}
	}()
	if targetAcc.SwitchMode == model.AccountSwitchModeHot {
		resolvedMode = model.AccountSwitchModeHot
	} else if targetAcc.SwitchMode == model.AccountSwitchModePort {
		existing, err := k.st.FindSessionByNative(agentID, targetAcc.AccountID, oldNativeID)
		if err != nil && err != store.ErrNotFound {
			return nil, err
		}
		if existing != nil && existing.SessionID != sid {
			portResult = "target_binding_exists"
		} else {
			portRes, _ := drv.PortHistory(ctx, driver.PortHistoryReq{
				FromAccount: fromEnv,
				ToAccount:   toEnv,
				NativeID:    oldNativeID,
			})
			if portRes.Result == "copied" {
				copied = portRes.PortedPath
			}
			portAttempted = portRes.Attempted
			portResult = portRes.Result
			if portRes.PortedNativeID != "" {
				resolvedMode = model.AccountSwitchModePort
				newNativeID = portRes.PortedNativeID
			} else {
				resolvedMode = model.AccountSwitchModeRebind
			}
		}
	}
	var switchStartMs int64
	var conflictSID string
	var stub *SessionActor
	for {
		if resolvedMode == model.AccountSwitchModeRebind {
			if err := cleanup(); err != nil {
				return nil, err
			}
			rt, err := k.accounts.AcquireRuntime(ctx, targetAcc.AccountID)
			if err != nil {
				return nil, err
			}
			switchStartMs = k.clk.NowMs()
			created, err := rt.CreateSession(ctx, driver.CreateSessionReq{
				Title:         title,
				WorkspaceRoot: wsRoot,
			})
			if err != nil {
				return nil, err
			}
			newNativeID = created.NativeID
		}

		k.bindingMu.Lock()

		conflict, err := k.st.FindSessionByNative(agentID, targetAcc.AccountID, newNativeID)
		if err != nil && err != store.ErrNotFound {
			k.bindingMu.Unlock()
			return nil, err
		}
		if conflict == nil || conflict.SessionID == sid {
			break
		}
		if resolvedMode == model.AccountSwitchModePort {
			k.bindingMu.Unlock()
			resolvedMode = model.AccountSwitchModeRebind
			continue
		}
		conflictSID = conflict.SessionID
		stub, _ = k.getActor(conflictSID)
		if stub != nil {
			stub.mu.Lock()
		}
		if !isRetirableSwitchStub(conflict, resolvedMode, switchStartMs, k, stub) {
			if stub != nil {
				stub.mu.Unlock()
			}
			k.bindingMu.Unlock()
			return nil, model.NewError(model.ErrorCodeConflict, "target session binding already owned by another live session")
		}
		break
	}
	defer k.bindingMu.Unlock()
	defer func() {
		if stub != nil {
			stub.mu.Unlock()
		}
	}()
	bindings, err := k.st.ListSessionBindings(sid)
	if err != nil {
		return nil, err
	}

	var nextOrd int32
	if len(bindings) > 0 {
		nextOrd = bindings[len(bindings)-1].Ordinal + 1
	}
	binding := &model.SessionBinding{
		SessionID:   sid,
		Ordinal:     nextOrd,
		AccountID:   targetAcc.AccountID,
		NativeID:    newNativeID,
		SwitchMode:  resolvedMode,
		PortAttempt: portAttempted,
		PortResult:  portResult,
		Active:      true,
		CreatedAtMs: now,
	}

	swInfo := &model.AccountSwitchedInfo{
		FromAccountID:  fromAccID,
		FromLabel:      firstNonEmpty(fromLabel, fromAccID),
		ToAccountID:    targetAcc.AccountID,
		ToLabel:        toLabel,
		Mode:           resolvedMode,
		PortAttempted:  portAttempted,
		PortResult:     portResult,
		HandoffSummary: handoff,
	}

	actor.mu.Lock()
	rec := actor.state.Record
	if !k.currentActorLocked(actor) || (reservation != nil && !reservation.validLocked(actor)) || rec.AccountID != fromAccID || rec.NativeID != oldNativeID || !CanSwitchAccountNow(actor.state) {
		actor.mu.Unlock()
		return nil, model.NewError(model.ErrorCodeConflict, "session owner or activity changed during switch")
	}
	rec.AccountID, rec.NativeID, rec.UpdatedAtMs = targetAcc.AccountID, newNativeID, now
	// Old owner callbacks cannot resolve approvals after rebinding. Persist
	// expiry atomically and publish it only once the switch succeeds.
	var expired []model.Approval
	for _, ap := range actor.state.PendingApprovals {
		ap.Version++
		ap.State = model.ApprovalStateExpired
		ap.ResolvedAtMs = k.clk.NowMs()
		expired = append(expired, ap)
	}
	if err := k.st.CommitSessionAccountSwitch(&rec, binding, conflictSID, expired...); err != nil {
		actor.mu.Unlock()
		return nil, fmt.Errorf("commit account switch: %w", err)
	}

	for _, ap := range expired {
		res := Reduce(actor.state, model.FactApprovalResolved{FactMeta: model.FactMeta{SID: sid, TsMs: ap.ResolvedAtMs}, Approval: ap}, ap.ResolvedAtMs)
		actor.appendEventsLocked(res.Events)
		k.proj.PublishApproval(model.ApprovalUpdated{Approval: ap})
	}
	actor.state.Record.AccountID, actor.state.Record.NativeID, actor.state.Record.UpdatedAtMs = rec.AccountID, rec.NativeID, rec.UpdatedAtMs

	copied = "" // PORT now owns the published file.
	actor.state.ChildrenBusy = nil
	actor.state.ChildrenTasks = nil
	actor.state.AccountLabel = toLabel
	if clearPending {
		actor.state.PendingAccountSwitch = nil
	}
	k.promoteDeferredLocked(actor, targetAcc.AccountID, k.clk.NowMs())
	actor.switchDeferred = nil
	actor.portReservation = nil
	actor.inFlightSwitchTarget = ""
	actor.state.SwitchInFlight = false
	actor.state.AccountSwitchSugg = nil
	actor.state.AccountBlocked = false
	actor.state.AccountBlockKind = ""
	actor.state.AccountBlockReason = ""
	actor.state.PortPendingCheck = (resolvedMode == model.AccountSwitchModePort)
	actor.state.AttentionFlags &^= (model.AttentionQuota | model.AttentionAuthRequired | model.AttentionError)
	actor.state.AttentionSummary = ""
	if autoResumeQueue && actor.state.Queue.Paused && actor.state.Queue.PausedBySystem && actor.state.Queue.PausedForQuota {
		actor.state.Queue.Paused = false
		actor.state.setQueuePauseSource(false, false)
		actor.state.Queue.PausedReason = ""
		actor.state.Queue.Version++
		_ = k.st.SaveQueueState(actor.state.Queue)
	}
	var swPhRes ReduceResult
	updatePhase(actor.state, now, &swPhRes)
	actor.ensureDequeueScheduledLocked(now)

	divider := model.Item{
		ItemID:          ids.NewPrefixed("sw"),
		Kind:            model.ItemKindAccountSwitched,
		Status:          model.ItemStatusCompleted,
		Text:            switchNotice(resolvedMode, toLabel),
		AccountSwitched: swInfo,
		StartedAtMs:     now,
		UpdatedAtMs:     now,
	}
	actor.state.ItemIndex[divider.ItemID] = len(actor.state.Items)
	actor.state.Items = append(actor.state.Items, divider)
	qCopy := actor.state.Queue
	qCopy.Items = append([]model.QueueItem(nil), qCopy.Items...)
	actor.appendEventsLocked([]model.SessionEvent{
		{TsMs: now, ItemID: divider.ItemID, Kind: model.EventItemUpsert, ItemUpsert: &divider},
		{TsMs: now, Kind: model.EventDetailPatch, DetailPatch: &model.SessionDetailPatch{
			ActiveAccountID:             targetAcc.AccountID,
			PendingAccountSwitchCleared: clearPending,
			Queue:                       &qCopy,
		}},
	})
	RefreshDerivedFlags(actor.state)
	detail := actor.DetailLocked()
	row := detail.Row
	canSend := actor.state.Record.Capabilities.SendMessage
	rev := k.proj.UpsertSessionRow(row, canSend, true)
	actor.mu.Unlock()

	if conflictSID != "" {
		if stub != nil {
			k.retireStubAndUnlock(conflictSID, stub)
			stub = nil
		}
		k.proj.RemoveSessionRow(conflictSID)
	}
	if autoResumeQueue {
		go k.tryDequeue(actor.SessionID())
	}
	return &SwitchAccountResult{
		ResolvedMode:      resolvedMode,
		EffectiveNextTurn: false,
		Detail:            detail,
		Notice:            switchNotice(resolvedMode, toLabel),
		AppliedRev:        rev,
	}, nil
}

// Pointer identity distinguishes successive reservations even if a binding tuple is reused.
type portReservation struct{ accountID, nativeID string }

func (r *portReservation) validLocked(a *SessionActor) bool {
	s := a.state
	return a.portReservation == r && s.SwitchInFlight && !a.retired && s.Record.AccountID == r.accountID && s.Record.NativeID == r.nativeID && s.PendingAccountSwitch == nil && CanSwitchAccountNow(s)
}

func (k *Kernel) downgradePortToRebind(actor *SessionActor, r *portReservation) {
	actor.mu.Lock()
	valid := k.currentActorLocked(actor) && r.validLocked(actor)
	actor.mu.Unlock()
	if valid {
		acc, err := k.accounts.GetAccount(r.accountID)
		if err == nil {
			cp := *acc
			cp.SwitchMode = model.AccountSwitchModeRebind
			if _, err = k.performReservedSwitch(context.Background(), actor, &cp, true, false, r); err == nil {
				return
			}
		}
	}
	actor.mu.Lock()
	defer actor.mu.Unlock()
	if actor.portReservation == r {
		actor.portReservation = nil
		if actor.state.SwitchInFlight {
			k.releaseFailedSwitchLocked(actor)
		}
	}
}

func buildHandoffSummary(s *SessionState) string {
	var sb strings.Builder
	sb.WriteString("会话主题: ")
	sb.WriteString(effectiveTitle(s))
	if s.Record.WorkspaceRoot != "" {
		sb.WriteString(" | 工作区: ")
		sb.WriteString(s.Record.WorkspaceRoot)
	}
	if n := len(s.Items); n > 0 {
		last := s.Items[n-1]
		sb.WriteString(" | 最近进展: ")
		sb.WriteString(truncateTitle(last.Text, 120))
	}
	return sb.String()
}

// handleAccountScopedFact fans out an account-level fact (FactRuntimeLost or account-level
// FactActivityObserved with SID=="") to every actor bound to that account/agent (#459).
func (k *Kernel) handleAccountScopedFact(accountID, agentID string, fact model.Fact, now int64) {
	k.mu.RLock()
	list := make([]*SessionActor, 0, len(k.actors))
	for _, a := range k.actors {
		list = append(list, a)
	}
	k.mu.RUnlock()

	var changedBusy []string
	var toSwitch []*SessionActor
	var toFlush []*SessionActor
	for _, a := range list {
		a.mu.Lock()
		match := (accountID != "" && a.state.Record.AccountID == accountID) ||
			(accountID == "" && agentID != "" && a.state.Record.AgentID == agentID)
		if !k.currentActorLocked(a) || !match {
			a.mu.Unlock()
			continue
		}
		wasExtBusy := a.state.IsExternallyBusy()
		res := Reduce(a.state, fact, now)
		k.syncInputNotifications(a.state, res.PreviousInputs, false, now)
		if len(res.Events) > 0 {
			a.appendEventsLocked(res.Events)
		}
		if res.QueueDirty {
			_ = k.st.SaveQueueState(a.state.Queue)
		}
		a.ensureDequeueScheduledLocked(now)
		nowExtBusy := a.state.IsExternallyBusy()
		if res.TriggerSwitchCheck || (a.state.PendingAccountSwitch != nil && CanSwitchAccountNow(a.state)) {
			toSwitch = append(toSwitch, a)
		}
		if res.TriggerFlushOnIdle {
			toFlush = append(toFlush, a)
		}
		sid := a.state.Record.SessionID
		row := BuildSessionRow(a.state)
		canSend := a.state.Record.Capabilities.SendMessage
		if wasExtBusy != nowExtBusy {
			changedBusy = append(changedBusy, sid)
		}
		if res.DirectoryDirty {
			k.proj.UpsertSessionRow(row, canSend, res.DirectoryImmediate)
		}
		if res.Notification != nil {
			res.Notification.NotifID = ids.NewPrefixed("ntf")
			k.proj.PublishNotification(*res.Notification)
		}
		a.mu.Unlock()
	}
	for _, sid := range changedBusy {
		k.propagateChildBusy(sid)
	}
	for _, a := range toSwitch {
		go k.executePendingAccountSwitch(a)
	}
	for _, a := range toFlush {
		go k.tryFlushPendingOnIdle(a)
	}
}

// Caller holds bindingMu and, if loaded, the conflicting actor lock through commit.
func isRetirableSwitchStub(conflict *model.SessionRecord, mode model.AccountSwitchMode, switchStartMs int64, k *Kernel, stub *SessionActor) bool {
	// Codex discovery timestamps can have whole-second precision.
	switchStartFloorMs := switchStartMs / 1000 * 1000
	return mode == model.AccountSwitchModeRebind && conflict.CreatedAtMs >= switchStartFloorMs && k.isEmptyDiscoveryStub(conflict, stub)
}

func (k *Kernel) isEmptyDiscoveryStub(conflict *model.SessionRecord, a *SessionActor) bool {
	if conflict.Origin == model.SessionOriginManaged || conflict.HeadSeq != 0 || conflict.DetachedAtMs != 0 {
		return false
	}
	qs, err := k.st.LoadQueueState(conflict.SessionID)
	if err != nil || len(qs.Items) != 0 {
		return false
	}
	draft, err := k.st.GetDraft(conflict.SessionID)
	if err != nil || draft.Text != "" || len(draft.Attachments) != 0 {
		return false
	}
	if _, err := k.st.GetAnnotation(conflict.SessionID); err != store.ErrNotFound {
		return false
	}
	if a != nil {
		s := a.state
		return s.Record.Origin != model.SessionOriginManaged &&
			s.Record.HeadSeq == 0 &&
			s.Annotation == nil &&
			len(s.Items) == 0 &&
			len(s.Queue.Items) == 0 &&
			s.Draft.Text == "" &&
			len(s.Draft.Attachments) == 0 &&
			len(s.PendingApprovals) == 0 &&
			len(s.PendingInputs) == 0 &&
			len(s.ChildrenBusy) == 0 &&
			CanSwitchAccountNow(s) &&
			len(s.LiveTasks) == 0 &&
			len(s.ChildrenTasks) == 0
	}
	_, err = k.st.GetSessionSnapshot(conflict.SessionID)
	return err == store.ErrNotFound
}

// bindingMu excludes discovery. Mark the stub unavailable before releasing
// its lock so there is no writable gap before registry removal.
func (k *Kernel) retireStubAndUnlock(id string, stub *SessionActor) {
	stub.retired = true
	stub.mu.Unlock()
	k.unregisterRetired(id, stub)
	stub.Close()
}

func validateSwitchTarget(a *model.Account) error {
	if a == nil || !a.EligibleSwitchTarget() {
		return model.NewError(model.ErrorCodeAccountAuthRequired, "账号已停用或需要重新登录")
	}
	return nil
}

func switchNotice(mode model.AccountSwitchMode, label string) string {
	text := "已切换至 " + label
	switch mode {
	case model.AccountSwitchModePort:
		return text + "（已迁移记录，下一轮验证）"
	case model.AccountSwitchModeRebind:
		return text + "（已在新线程继续，可能需要补充背景）"
	}
	return text
}
