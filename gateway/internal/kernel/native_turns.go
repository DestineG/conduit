package kernel

import (
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// Resume can report unrelated activity before SendTurn identifies its
// owner. Bound the window even for an unresponsive provider.
const maxDeferredNative = 256

type nativeEvent struct {
	id      string
	fact    model.Fact
	covered map[string]uint64
}

type pendingNativeTurns struct {
	events []nativeEvent
	echoes []model.FactItemUpsert
}

func (fg *ForegroundSlot) deferNative(turnID, native string, fact model.Fact) bool {
	return fg.deferEvent(turnID, native, fact, nil)
}

func (fg *ForegroundSlot) deferEvent(turnID, native string, fact model.Fact, inputs map[string]model.PendingInput) bool {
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
	ev := nativeEvent{id: native, fact: fact}
	if _, end := fact.(model.FactTurnCompleted); end {
		ev.covered = make(map[string]uint64)
		for id, in := range inputs {
			if in.Source == model.InputSourceLiveRPC && !in.ExactResolution {
				ev.covered[id] = in.Generation
			}
		}
	}
	p.events = append(p.events, ev)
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
	// Other IDs have already updated liveNative at receipt. They must
	// never supply delivery evidence for this reservation.
	for _, ev := range events {
		_, activity := ev.fact.(model.FactActivityObserved)
		if (!activity && ev.id != accepted) || !matchesOwner(actor.state.Record, ev.fact) {
			continue
		}
		effects = append(effects, k.applyFactLocked(actor, replayedNative{ev.fact, ev.covered}, k.clk.NowMs()))
		if _, end := ev.fact.(model.FactTurnCompleted); end {
			break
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
			if !f.Historical {
				p.echoes[i] = f
			}
			return true
		}
	}
	// Leave unrelated history in page order. Only a possible echo
	// needs to wait for the native identity.
	if f.Historical {
		idx, ok := s.ItemIndex[fg.UserItemID]
		if !ok || item.Text != "" && !strings.HasPrefix(strings.TrimSpace(item.Text), strings.TrimSpace(s.Items[idx].Text)) {
			return false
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

// A local failure has no authority over provider requests. Deferred
// completion can only cover requests present at its original receipt.
type localRejection struct{ model.FactTurnCompleted }
type replayedNative struct {
	model.Fact
	covered map[string]uint64
}

// Reconcile only confirmed work. A queued response or an end that
// beat the response must not extend the local starting lease.
func (s *SessionState) importLiveTurns(rt driver.Runtime, now int64) {
	reporter, ok := rt.(driver.LiveTurnReporter)
	if !ok || s.Record.SourceReadOnly {
		return
	}
	var ids []string
	var connection model.Retirement
	if connected, ok := rt.(driver.ConnectedTurns); ok {
		ids, connection = connected.LiveTurnSnapshot(s.Record.NativeID)
	} else {
		ids = reporter.LiveTurnIDs(s.Record.NativeID)
	}
	for _, id := range ids {
		s.retireNative(id)
		s.liveNative = append(s.liveNative, model.FactTurnStarted{
			FactMeta:   model.FactMeta{SID: s.Record.SessionID, AgentID: s.Record.AgentID, SourceID: s.Record.SourceID, NativeID: s.Record.NativeID, TsMs: now},
			Connection: connection, NativeTurnID: id, TurnID: id, KeyedCompletion: true,
		})
	}
	if len(s.liveNative) > 0 && s.Foreground.Kind == FGNone {
		var res ReduceResult
		s.restoreNative(now, &res)
		updatePhase(s, now, &res)
	}
}

func (s *SessionState) retireNative(id string) {
	for i, start := range s.liveNative {
		if start.NativeTurnID == id {
			s.liveNative = append(s.liveNative[:i], s.liveNative[i+1:]...)
			return
		}
	}
}

func (s *SessionState) restoreNative(now int64, res *ReduceResult) {
	if n := len(s.liveNative); n > 0 && s.Foreground.Kind == FGNone {
		// Projecting an existing turn must not clear a new rejection.
		flags, summary := s.AttentionFlags, s.AttentionSummary
		applyTurnStart(s, s.liveNative[n-1], now, res)
		s.AttentionFlags, s.AttentionSummary = flags, summary
		res.TriggerFlushOnIdle = false
	}
}

func (s *SessionState) retireCoveredInputs(f model.FactTurnCompleted, covered map[string]uint64) {
	fg := s.Foreground.underlyingTurn()
	for id, in := range s.PendingInputs {
		if in.Source != model.InputSourceLiveRPC || in.ExactResolution {
			continue
		}
		if gen, ok := covered[id]; covered != nil && (!ok || gen != in.Generation) {
			continue
		}
		if in.TurnID == "" || in.TurnID == f.TurnID || in.TurnID == fg.TurnID || in.TurnID == fg.NativeTurnID {
			delete(s.PendingInputs, id)
		}
	}
}

func (a *SessionActor) drainEchoesLocked(now int64) {
	var res ReduceResult
	drainEchoes(a.state, now, &res)
	a.appendEventsLocked(res.Events)
}

func applyTurnStart(s *SessionState, f model.FactTurnStarted, nowMs int64, res *ReduceResult) {
	s.DriverUnhealthy = false
	if preemptUnsent(s, nowMs, res) {
		if f.KeyedCompletion {
			s.Foreground.Provenance = ProvenanceOurs
		}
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
	if f.Connection != nil {
		s.Foreground.evidenceTurn().Connection = f.Connection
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
