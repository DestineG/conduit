package kernel

import (
	"context"
	"fmt"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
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
	if err := actor.lockForWrite(); err != nil {
		return nil, err
	}
	targetAcc, err := k.accounts.GetAccount(targetAccountID)
	if err != nil {
		actor.mu.Unlock()
		return nil, model.NewError(model.ErrorCodeNotFound, "target account not found")
	}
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
	if !CanSwitchAccountNow(actor.state) {
		pas := &model.PendingAccountSwitch{
			TargetAccountID:            targetAcc.AccountID,
			TargetAccountLabel:         targetAcc.Label,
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
		actor.mu.Unlock()

		rev := k.proj.UpsertSessionRow(row, canSend, true)
		notice := fmt.Sprintf("已预约在本轮结束后切换至「%s」", targetAcc.Label)
		if needCancel {
			if cErr := k.cancelTurnSync(ctx, actor, cancelAccID, cancelNativeID, cancelTurnID, false, ""); cErr != nil {
				notice = "停止失败，已改为本轮结束后自动切换"
			} else {
				notice = fmt.Sprintf("正在停止当前轮次，随后切换至「%s」", targetAcc.Label)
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
	actor.mu.Unlock()
	return k.performAccountSwitchNow(ctx, actor, targetAcc, autoResumeQueue)
}

func (k *Kernel) executePendingAccountSwitch(actor *SessionActor) {
	actor.mu.Lock()
	pas := actor.state.PendingAccountSwitch
	actor.state.PendingAccountSwitch = nil
	actor.mu.Unlock()
	if pas == nil {
		return
	}
	targetAcc, err := k.accounts.GetAccount(pas.TargetAccountID)
	if err != nil {
		return
	}
	_, _ = k.performAccountSwitchNow(context.Background(), actor, targetAcc, pas.AutoResumeQueue)
}

func (k *Kernel) performAccountSwitchNow(ctx context.Context, actor *SessionActor, targetAcc *model.Account, autoResumeQueue bool) (*SwitchAccountResult, error) {
	now := k.clk.NowMs()
	actor.mu.Lock()
	fromAccID := actor.state.Record.AccountID
	fromLabel := actor.state.AccountLabel
	oldNativeID := actor.state.Record.NativeID
	wsRoot := actor.state.Record.WorkspaceRoot
	title := effectiveTitle(actor.state)
	handoff := buildHandoffSummary(actor.state)
	agentID := actor.state.Record.AgentID
	actor.mu.Unlock()

	drv, ok := k.accounts.Pool().Driver(agentID)
	if !ok {
		return nil, model.NewError(model.ErrorCodeAgentUnavailable, "driver unavailable")
	}

	resolvedMode := model.AccountSwitchModeRebind
	newNativeID := oldNativeID
	portAttempted := false
	portResult := ""

	fromEnv, _ := k.accounts.ResolveAccountEnv(fromAccID)
	toEnv, err := k.accounts.ResolveAccountEnv(targetAcc.AccountID)
	if err != nil {
		return nil, err
	}

	if targetAcc.SwitchMode == model.AccountSwitchModeHot {
		resolvedMode = model.AccountSwitchModeHot
	} else if targetAcc.SwitchMode == model.AccountSwitchModePort {
		portRes, _ := drv.PortHistory(ctx, driver.PortHistoryReq{
			FromAccount: fromEnv,
			ToAccount:   toEnv,
			NativeID:    oldNativeID,
		})
		portAttempted = portRes.Attempted
		portResult = portRes.Result
		if portRes.PortedNativeID != "" {
			resolvedMode = model.AccountSwitchModePort
			newNativeID = portRes.PortedNativeID
		} else {
			resolvedMode = model.AccountSwitchModeRebind
		}
	}

	if resolvedMode == model.AccountSwitchModeRebind {
		rt, err := k.accounts.AcquireRuntime(ctx, targetAcc.AccountID)
		if err != nil {
			return nil, err
		}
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
	defer k.bindingMu.Unlock()
	sid := actor.SessionID()
	current, loaded := k.getActor(sid)
	if !loaded || current != actor {
		return nil, store.ErrNotFound
	}
	conflictSID := ""
	if conflict, err := k.st.FindSessionByNative(agentID, targetAcc.AccountID, newNativeID); err == nil {
		if conflict.SessionID != sid {
			conflictSID = conflict.SessionID
		}
	} else if err != store.ErrNotFound {
		return nil, err
	}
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
		ToLabel:        targetAcc.Label,
		Mode:           resolvedMode,
		PortAttempted:  portAttempted,
		PortResult:     portResult,
		HandoffSummary: handoff,
	}

	actor.mu.Lock()
	rec := actor.state.Record
	if rec.AccountID != fromAccID || rec.NativeID != oldNativeID {
		actor.mu.Unlock()
		return nil, fmt.Errorf("session owner changed during switch")
	}
	rec.AccountID, rec.NativeID, rec.UpdatedAtMs = targetAcc.AccountID, newNativeID, now
	if err := k.st.CommitSessionAccountSwitch(&rec, binding, conflictSID); err != nil {
		actor.mu.Unlock()
		return nil, fmt.Errorf("commit account switch: %w", err)
	}
	if conflictSID != "" {
		actor.mu.Unlock()
		k.mu.Lock()
		stub := k.actors[conflictSID]
		delete(k.actors, conflictSID)
		k.mu.Unlock()
		if stub != nil {
			stub.Close()
		}
		k.proj.RemoveSessionRow(conflictSID)
		actor.mu.Lock()
	}
	actor.state.Record.AccountID, actor.state.Record.NativeID, actor.state.Record.UpdatedAtMs = rec.AccountID, rec.NativeID, rec.UpdatedAtMs

	actor.state.AccountLabel = targetAcc.Label
	actor.state.PendingAccountSwitch = nil
	actor.state.AccountSwitchSugg = nil
	actor.state.AccountBlocked = false
	actor.state.AccountBlockKind = ""
	actor.state.AccountBlockReason = ""
	actor.state.PortPendingCheck = (resolvedMode == model.AccountSwitchModePort)
	actor.state.AttentionFlags &^= (model.AttentionQuota | model.AttentionAuthRequired | model.AttentionError)
	actor.state.AttentionSummary = ""
	if autoResumeQueue && actor.state.Queue.Paused {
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
		Text:            fmt.Sprintf("已切换算力账号：%s → %s", swInfo.FromLabel, swInfo.ToLabel),
		AccountSwitched: swInfo,
		StartedAtMs:     now,
		UpdatedAtMs:     now,
	}
	actor.state.ItemIndex[divider.ItemID] = len(actor.state.Items)
	actor.state.Items = append(actor.state.Items, divider)
	qCopy := actor.state.Queue
	actor.appendEventsLocked([]model.SessionEvent{
		{TsMs: now, ItemID: divider.ItemID, Kind: model.EventItemUpsert, ItemUpsert: &divider},
		{TsMs: now, Kind: model.EventDetailPatch, DetailPatch: &model.SessionDetailPatch{
			ActiveAccountID:             targetAcc.AccountID,
			PendingAccountSwitchCleared: true,
			Queue:                       &qCopy,
		}},
	})
	RefreshDerivedFlags(actor.state)
	detail := actor.DetailLocked()
	row := detail.Row
	canSend := actor.state.Record.Capabilities.SendMessage
	actor.mu.Unlock()

	rev := k.proj.UpsertSessionRow(row, canSend, true)
	if autoResumeQueue {
		go k.tryDequeue(actor.SessionID())
	}
	return &SwitchAccountResult{
		ResolvedMode:      resolvedMode,
		EffectiveNextTurn: false,
		Detail:            detail,
		Notice:            fmt.Sprintf("已切换至「%s」并承接上下文", targetAcc.Label),
		AppliedRev:        rev,
	}, nil
}

func (k *Kernel) downgradePortToRebind(actor *SessionActor) {
	actor.mu.Lock()
	accID := actor.state.Record.AccountID
	actor.mu.Unlock()
	if acc, err := k.accounts.GetAccount(accID); err == nil {
		cp := *acc
		cp.SwitchMode = model.AccountSwitchModeRebind
		_, _ = k.performAccountSwitchNow(context.Background(), actor, &cp, true)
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
		if !match {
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
		a.mu.Unlock()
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
