package kernel

import "github.com/conduit-dev/conduit/gateway/internal/model"

// Resume can report unrelated activity before SendTurn identifies its
// owner. Bound the window even for an unresponsive provider.
const maxDeferredNative = 256

type nativeEvent struct {
	id   string
	fact model.Fact
}

type pendingNativeTurns struct {
	events []nativeEvent
	echoes []model.FactItemUpsert
}

func (fg *ForegroundSlot) deferNative(turnID, native string, fact model.Fact) bool {
	p := fg.pendingNative
	if p == nil || native == "" || turnID == fg.TurnID || fg.NativeTurnID != "" {
		return false
	}
	if ts := fact.TimestampMs(); ts > 0 && ts < max(fg.StartedAtMs, fg.SendStartedAtMs) {
		return true
	}
	if len(p.events) == maxDeferredNative {
		// Keep the most recent window. Without a matching completion we
		// leave the reservation live for normal evidence or timeout.
		copy(p.events, p.events[1:])
		p.events = p.events[:maxDeferredNative-1]
	}
	p.events = append(p.events, nativeEvent{native, fact})
	return true
}

// Cancellation snapshots can outlive the foreground. Drain the shared
// object as well as detaching it from the current slot.
func (fg *ForegroundSlot) takeNative() []nativeEvent {
	turn := fg.underlyingTurn()
	p := turn.pendingNative
	if p == nil {
		return nil
	}
	turn.pendingNative = nil
	events := p.events
	p.echoes = nil
	p.events = nil
	return events
}

func (k *Kernel) replayNativeAndUnlock(actor *SessionActor, events []nativeEvent, echoes []model.FactItemUpsert, accepted string) {
	var effects []func()
	// A genuine early echo is delivery evidence. Replay it through the
	// regular reducer so the queue and its durable patch advance together.
	for _, echo := range echoes {
		effects = append(effects, k.applyFactLocked(actor, echo, k.clk.NowMs()))
	}
	finished := false
	for _, ev := range events {
		// Before completion only the accepted turn can act on the send.
		// Afterwards ignore duplicates for that retired turn.
		if (!finished && ev.id != accepted) || (finished && ev.id == accepted) {
			continue
		}
		if !matchesOwner(actor.state.Record, ev.fact) {
			continue
		}
		effects = append(effects, k.applyFactLocked(actor, ev.fact, k.clk.NowMs()))
		// Only an applied end opens the boundary for subsequent turns.
		if ev.id == accepted && actor.state.Foreground.Kind == FGNone {
			finished = true
		}
	}
	actor.mu.Unlock()
	for _, run := range effects {
		run()
	}
}

// Keep potential echoes out of the event stream until the reply gives
// them a stable display identity. A rejected send never owns a keyed echo.
func deferUserEcho(s *SessionState, f model.FactItemUpsert) bool {
	item := f.Item
	fg := s.Foreground.underlyingTurn()
	p := fg.pendingNative
	if p == nil || fg.UserItemID == "" || fg.NativeTurnID != "" || item.Kind != model.ItemKindUserMessage || item.TurnID == "" || item.TurnID == fg.TurnID {
		return false
	}
	if _, ok := s.ItemIndex[item.ItemID]; ok {
		return false
	}
	// The initial upsert can be blank. Match text only after coalescing
	// updates for the same provider identity and learning the turn ID.
	f.Item = item.Clone()
	for i, old := range p.echoes {
		if old.Item.ItemID == item.ItemID {
			p.echoes[i] = f
			return true
		}
	}
	if len(p.echoes) >= maxDeferredNative {
		return false
	}
	p.echoes = append(p.echoes, f)
	return true
}

func (fg *ForegroundSlot) takeEchoes() []model.FactItemUpsert {
	p := fg.underlyingTurn().pendingNative
	if p == nil {
		return nil
	}
	echoes := p.echoes
	p.echoes = nil
	return echoes
}

func drainEchoes(s *SessionState, now int64, res *ReduceResult) {
	for _, f := range s.Foreground.takeEchoes() {
		reduceItems(s, f, now, res)
	}
}

// Only unmatched starts can occupy the foreground after a rejection.
// Replaying retired completions would settle a second time.
func liveNativeStarts(events []nativeEvent) []model.FactTurnStarted {
	var live []model.FactTurnStarted
	for _, ev := range events {
		for i, start := range live {
			if start.NativeTurnID == ev.id {
				live = append(live[:i], live[i+1:]...)
				break
			}
		}
		if start, ok := ev.fact.(model.FactTurnStarted); ok {
			live = append(live, start)
		}
	}
	return live
}

func (a *SessionActor) drainEchoesLocked(now int64) {
	var res ReduceResult
	drainEchoes(a.state, now, &res)
	a.appendEventsLocked(res.Events)
}

func applyTurnStart(s *SessionState, f model.FactTurnStarted, nowMs int64, res *ReduceResult) {
	s.DriverUnhealthy = false
	if preemptUnsent(s, nowMs, res) {
		s.Foreground.TurnID = f.TurnID
		s.Foreground.NativeTurnID = f.NativeTurnID
	} else if s.Foreground.Kind == FGNone {
		s.ForegroundGen++
		s.Foreground = ForegroundSlot{
			Kind:                     FGActive,
			Provenance:               ProvenanceOurs,
			TurnID:                   f.TurnID,
			NativeTurnID:             f.NativeTurnID,
			ClientTurnToken:          f.ClientTurnToken,
			SourceID:                 f.SourceID,
			Dispatched:               true,
			HasEvidenceAfterDispatch: true,
			StartedAtMs:              nowMs,
			LastEvidenceMs:           nowMs,
			Reason:                   "正在回复",
		}
	} else {
		turn := s.Foreground.evidenceTurn()
		turn.Kind = FGActive
		turn.Provenance = ProvenanceOurs
		if f.NativeTurnID != "" {
			turn.NativeTurnID = f.NativeTurnID
		}
		turn.Dispatched = true
		turn.HasEvidenceAfterDispatch = true
		turn.IdleConfirmCount = 0
		turn.LastEvidenceMs = nowMs
		turn.Reason = "正在回复"
	}
	s.AttentionFlags &^= (model.AttentionError | model.AttentionQuota | model.AttentionAuthRequired)
	s.AttentionSummary = ""
	s.Record.UpdatedAtMs = nowMs
	res.Events = append(res.Events, model.SessionEvent{
		SchemaVersion: 3,
		SessionID:     s.Record.SessionID,
		TsMs:          nowMs,
		TurnID:        s.Foreground.TurnID,
		Kind:          model.EventTurnStarted,
		TurnStarted: &model.TurnStartedPayload{
			TurnID: s.Foreground.TurnID,

			PromptPreview: f.PromptPreview,
		},
	})
	res.DirectoryDirty = true
	res.DirectoryImmediate = true
}
