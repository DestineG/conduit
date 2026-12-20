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
type expiredSend struct {
	version       queueVersion
	turn, display string
	start         int64
	pauseVersion  uint64
}

func (s *SessionState) rememberExpired(fg ForegroundSlot, ownsPause bool) {
	if fg.NativeTurnID == "" || !fg.Dispatched {
		return
	}
	e := expiredSend{version: queueVersion{fg.QueueItemID, fg.queueRev}, turn: fg.TurnID, display: fg.UserItemID, start: fg.SendStartedAtMs}
	if fg.Unsent != nil {
		e.version = queueVersion{fg.Unsent.ItemID, fg.Unsent.EditRev}
		e.turn = fg.Unsent.TurnID
	}
	if e.version.itemID == "" {
		return
	}
	if ownsPause {
		e.pauseVersion = s.Queue.Version
	}
	if s.expired == nil {
		s.expired = make(map[string]expiredSend)
	}
	for id, old := range s.expired {
		if old.version.itemID == e.version.itemID {
			delete(s.expired, id)
		}
	}
	s.expired[fg.NativeTurnID] = e
}

func (s *SessionState) settleExpired(fact model.Fact, res *ReduceResult) {
	if len(s.expired) == 0 {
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
	e, ok := s.expired[native]
	if !ok || fact.TimestampMs() > 0 && fact.TimestampMs() < e.start {
		return
	}
	for _, it := range s.Queue.Items {
		if it.ItemID != e.version.itemID || it.EditRev != e.version.editRev || it.TurnID != e.turn || it.State != model.QueueItemStateNeedsConfirm {
			continue
		}
		if echo != nil {
			idx, linked := s.ItemIndex[echo.ItemID]
			if !linked || s.Items[idx].ItemID != e.display || !exactInput(&it, *echo) || echo.StartedAtMs > 0 && echo.StartedAtMs < e.start {
				return
			}
		}
		if e.pauseVersion == s.Queue.Version && s.QueuePausedBySystem && !s.Queue.NeedsReview && !s.Queue.QuotaBlocked && !s.RuntimeBlocked {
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
	delete(s.expired, native)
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
	if len(s.expired) == 0 {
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
