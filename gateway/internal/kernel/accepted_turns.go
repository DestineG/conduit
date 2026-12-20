package kernel

import (
	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// Persist the provider turn on the exact optimistic row before replaying
// early events. The display ID survives both completion and reconstruction.
func (a *SessionActor) bindAcceptedUserLocked(native string, now int64) {
	s := a.state
	fg := s.Foreground.underlyingTurn()
	// Bootstrap converts an interrupted durable dispatch to NEEDS_CONFIRM.
	// Save its receipt now, even if no loss or timeout callback runs.
	if fg.QueueItemID != "" && s.rememberAccepted(*fg, false) {
		_ = a.st.SaveQueueState(s.Queue)
	}
	a.bindUserLocked(fg, native, now)
}

func (a *SessionActor) bindUserLocked(fg *ForegroundSlot, native string, now int64) {
	s := a.state
	idx, ok := s.ItemIndex[fg.UserItemID]
	if !ok || native == "" || native == fg.TurnID || s.Items[idx].TurnID != fg.TurnID || s.Items[idx].ProviderItemID != "" {
		return
	}
	s.Items[idx].TurnID = native
	row := s.Items[idx]
	a.appendEventsLocked([]model.SessionEvent{{TsMs: now, TurnID: native, Kind: model.EventItemUpsert, ItemUpsert: &row}})
}

// The starting lease owns only this revision and, optionally, the pause
// installed by that timeout. A resend can reuse both the text and item ID.
func (s *SessionState) rememberAccepted(fg ForegroundSlot, ownsPause bool) bool {
	if fg.NativeTurnID == "" || !fg.Dispatched {
		return false
	}
	id, rev, turn := fg.QueueItemID, fg.queueRev, fg.TurnID
	if fg.Unsent != nil {
		id, rev, turn = fg.Unsent.ItemID, fg.Unsent.EditRev, fg.Unsent.TurnID
	}
	for i := range s.Queue.Items {
		it := &s.Queue.Items[i]
		if it.ItemID != id || it.EditRev != rev || it.TurnID != turn || !queueItemReserved(*it) {
			continue
		}
		e := &model.AcceptedSend{NativeID: fg.NativeTurnID, TurnID: turn, EditRev: rev, DisplayID: fg.UserItemID, StartedAtMs: fg.SendStartedAtMs}
		if ownsPause {
			e.PauseVersion = s.Queue.Version
		}
		it.Accepted = e
		return true
	}
	return false
}

func (s *SessionState) settleExpired(fact model.Fact, res *ReduceResult) {
	if len(s.Queue.Items) == 0 {
		return
	}
	var native string
	var echo *model.Item
	switch f := fact.(type) {
	case model.FactTurnStarted:
		native = f.NativeTurnID
	case model.FactTurnCompleted:
		native = f.NativeTurnID
	case model.FactActivityObserved:
		if f.State != model.ActivityBusy {
			return
		}
		native = f.NativeTurnID
	case model.FactItemUpsert:
		if f.Item.Kind != model.ItemKindUserMessage || f.Historical {
			return
		}
		native, echo = f.Item.TurnID, &f.Item
	default:
		return
	}
	for _, it := range s.Queue.Items {
		e := it.Accepted
		if e == nil || native != e.NativeID || it.EditRev != e.EditRev || it.TurnID != e.TurnID || it.State != model.QueueItemStateNeedsConfirm ||
			fact.TimestampMs() > 0 && fact.TimestampMs() < e.StartedAtMs {
			continue
		}
		if echo != nil {
			idx, linked := s.ItemIndex[echo.ItemID]
			if !linked || s.Items[idx].ItemID != e.DisplayID || !exactInput(&it, *echo) || echo.StartedAtMs > 0 && echo.StartedAtMs < e.StartedAtMs {
				return
			}
		}
		if e.PauseVersion != 0 && e.PauseVersion == s.Queue.Version && s.QueuePausedBySystem && !s.Queue.NeedsReview && !s.Queue.QuotaBlocked && !s.RuntimeBlocked {
			if s.AttentionSummary == timeoutAttention {
				s.AttentionSummary = ""
				s.AttentionFlags &^= model.AttentionError
			}
			s.Queue.Paused = false
			s.Queue.PausedReason = ""
			s.setQueuePauseSource(false, false)
		}
		removeQueueItemByID(&s.Queue, it.ItemID)
		res.QueueDirty, res.DirectoryDirty = true, true
		break
	}
}

// Rollout activity alongside a known send remains independent. Project it
// when the foreground clears unless its own end or RPC adoption arrived.
func (s *SessionState) deferOtherActivity(f model.FactActivityObserved) bool {
	fg := s.Foreground.underlyingTurn()
	if fg.NativeTurnID == "" || fg.NativeTurnID == f.NativeTurnID {
		return false
	}
	if f.NativeTurnID == "" {
		return fg.SendStarted && !fg.HasEvidenceAfterDispatch && s.Record.Capabilities.TurnLifecycleEvents
	}
	s.observed = &f
	return true
}

func (s *SessionState) retireObserved(id string) {
	if s.observed != nil && (id == "" || s.observed.NativeTurnID == id) {
		s.observed = nil
	}
}

// A history read cannot acknowledge an in-flight send. After lease
// expiry, a terminal turn plus its exact linked prompt can settle the
// original confirmation without changing any later queue revision.
func (k *Kernel) settleHistoryLocked(a *SessionActor, page driver.HistoryPageResult, now int64) {
	s := a.state
	if len(s.Queue.Items) == 0 {
		return
	}
	var res ReduceResult
	for _, it := range page.Items {
		if page.TerminalTurns[it.TurnID] && it.Status == model.ItemStatusCompleted {
			s.settleExpired(model.FactItemUpsert{Item: it}, &res)
		}
	}
	if res.QueueDirty {
		updatePhase(s, now, &res)
		_ = a.st.SaveQueueState(s.Queue)
		a.appendEventsLocked([]model.SessionEvent{confirmationPatch(s.Queue, now)})
		a.ensureDequeueScheduledLocked(now)
		k.proj.UpsertSessionRow(BuildSessionRow(s), s.Record.Capabilities.SendMessage, true)
	}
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

// Capture identity before entering the driver. Never keep an actor lock
// across transport acquisition, which may itself report an earlier loss.
func (a *SessionActor) bindTransportLocked(req *driver.SendTurnReq, matches func(*SessionActor) bool) ForegroundSlot {
	req.BindConnection = func(conn model.Retirement) bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		if !matches(a) || conn.Retired() {
			return false
		}
		a.state.Foreground.underlyingTurn().Connection = conn
		return true
	}
	return *a.state.Foreground.underlyingTurn()
}

// The driver can return an exact receipt after loss preserved the send.
// A resend or edit invalidates this particular attempt, even for equal text.
func (a *SessionActor) acceptLateLocked(sent ForegroundSlot, native string, now int64) {
	if native == "" || native == sent.TurnID || sent.ClientTurnToken == "" {
		return
	}
	for _, it := range a.state.Queue.Items {
		if it.State != model.QueueItemStateNeedsConfirm || it.ClientTurnToken != sent.ClientTurnToken || it.TurnID != sent.TurnID || it.Accepted != nil {
			continue
		}
		sent.NativeTurnID, sent.Dispatched = native, true
		if a.state.rememberAccepted(sent, false) {
			_ = a.st.SaveQueueState(a.state.Queue)
			a.bindUserLocked(&sent, native, now)
		}
		return
	}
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
