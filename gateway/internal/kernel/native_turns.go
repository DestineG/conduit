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
	p.events = nil
	return events
}

func (k *Kernel) replayNativeAndUnlock(actor *SessionActor, events []nativeEvent, accepted string) {
	var effects []func()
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
