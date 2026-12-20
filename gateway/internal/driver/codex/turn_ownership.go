package codex

import (
	"slices"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// Resume can publish lifecycle events before start returns an identity.
// Each send retains its own exclusion and observes early completions.
type sendToken struct {
	completed map[string]bool
	active    bool
}

type turnOwnership struct {
	pendingItems      []model.Item
	pendingBoundaries []model.FactActivityObserved
	superseded        chan struct{}
	busyTurn          string
	rpcEnds           []string
	pendingSession    string
	sends             map[*sendToken]bool
	native            map[string]bool
	confirmed         map[string]bool
	replay            []string
	epoch             uint64
	latest            string
	order             []string
	messages          []rpcMessage
	recent            []string
	rolloutTurn       string
	occurrences       messageOccurrences
}

func (r *Runtime) ownersLocked(id string) *turnOwnership {
	if r.turnOwners == nil {
		r.turnOwners = make(map[string]*turnOwnership)
	}
	o := r.turnOwners[id]
	if o == nil {
		o = &turnOwnership{sends: make(map[*sendToken]bool), native: make(map[string]bool), confirmed: make(map[string]bool)}
		r.turnOwners[id] = o
	}
	return o
}

func (r *Runtime) updateExclusionLocked(id string, o *turnOwnership) {
	o.advance()
	if len(o.sends)+len(o.native) == 0 {
		delete(r.activeRPCTurns, id)
		return
	}
	if r.activeRPCTurns == nil {
		r.activeRPCTurns = make(map[string]bool)
	}
	r.activeRPCTurns[id] = true
}

func (r *Runtime) beginSendLocked(id string) *sendToken {
	o := r.ownersLocked(id)
	token := &sendToken{completed: make(map[string]bool)}
	o.sends[token] = true
	r.updateExclusionLocked(id, o)
	return token
}

func (r *Runtime) finishSend(id string, token *sendToken, accepted string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	o := r.turnOwners[id]
	// A disconnected generation no longer owns this token.
	if o == nil || !o.sends[token] {
		return
	}
	delete(o.sends, token)
	if accepted != "" {
		if token.completed[accepted] {
			o.remember(accepted)
		} else {
			if !o.native[accepted] {
				o.start(accepted)
			}
			if token.active {
				o.confirmed[accepted] = true
			}
		}
	}
	r.updateExclusionLocked(id, o)
}

func (r *Runtime) nativeTurnLocked(id, turn string, started bool) {
	o := r.ownersLocked(id)
	if started {
		o.start(turn)
		o.confirmed[turn] = true
		// A question may arrive just before its owner is announced.
		for key, in := range r.pendingInputs {
			if key.thread == id && in.input.TurnID == "" {
				in.input.TurnID = turn
			}
		}
	} else {
		delete(o.confirmed, turn)
		if turn == o.busyTurn {
			retireGeneration(&o.superseded)
			o.busyTurn = ""
		}
		o.rpcEnds = append(o.rpcEnds, turn)
		if len(o.rpcEnds) > 256 {
			o.rpcEnds = o.rpcEnds[1:]
		}
		if turn != "" {
			// The rollout can lag behind both RPC lifecycle notifications.
			o.remember(turn)
		}
		delete(o.native, turn)
		o.order = slices.DeleteFunc(o.order, func(id string) bool { return id == turn })
		o.latest = ""
		if n := len(o.order); n > 0 {
			o.latest = o.order[n-1]
		}
		for token := range o.sends {
			token.completed[turn] = true
		}
	}
	r.updateExclusionLocked(id, o)
}

func (r *Runtime) LiveTurnIDs(id string) []string {
	ids, _ := r.LiveTurnSnapshot(id)
	return ids
}

func (r *Runtime) LiveTurnSnapshot(id string) ([]string, model.Retirement) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var live []string
	if o := r.turnOwners[id]; o != nil {
		for _, turn := range o.order {
			if turn != "" && o.confirmed[turn] {
				live = append(live, turn)
			}
		}
	}
	if len(live) > 0 && r.connectionDone == nil {
		r.connectionDone = make(chan struct{})
	}
	return live, r.connectionDone
}

// Only identities matter. Equal text in another turn remains visible.
func (o *turnOwnership) remember(turn string) {
	if n := len(o.recent); n > 0 && o.recent[n-1] == turn {
		return
	}
	o.recent = append(o.recent, turn)
	if len(o.recent) > 256 {
		o.recent = o.recent[1:]
	}
}

func (o *turnOwnership) start(id string) {
	o.rpcEnds = slices.DeleteFunc(o.rpcEnds, func(key string) bool { return key == id })
	o.native[id] = true
	o.order = slices.DeleteFunc(o.order, func(old string) bool { return old == id })
	o.order = append(o.order, id)
	o.latest = id
}

// Count before pagination or RPC suppression, including equal messages
// already delivered over the wire. Keys live only for an open rollout turn.
type messageKey struct {
	turn string
	kind model.ItemKind
	text string
}
type messageOccurrences map[messageKey]int

func (m *messageOccurrences) next(turn string, kind model.ItemKind, text string) int {
	if turn == "" || (kind != model.ItemKindMarkdown && kind != model.ItemKindUserMessage) {
		return 0
	}
	if *m == nil {
		*m = make(messageOccurrences)
	}
	key := messageKey{turn, kind, strings.TrimSpace(text)}
	(*m)[key]++
	return (*m)[key]
}

// Track one occurrence per RPC item. Lifecycle coverage alone says
// nothing about whether an answer reached the transcript.
type rpcMessage struct {
	turn, id string
	kind     model.ItemKind
	text     string
}

func (o *turnOwnership) observeMessage(it model.Item, delta bool) {
	if it.TurnID == "" || it.ItemID == "" || (it.Kind != model.ItemKindUserMessage && it.Kind != model.ItemKindMarkdown) {
		return
	}
	o.advance()
	for i, m := range o.messages {
		if m.turn == it.TurnID && m.id == it.ItemID {
			if delta {
				o.messages[i].text += it.Text
			} else {
				o.messages[i].text = it.Text
			}
			return
		}
	}
	if len(o.messages) == 256 {
		o.messages = slices.Delete(o.messages, 0, 1)
	}
	o.messages = append(o.messages, rpcMessage{it.TurnID, it.ItemID, it.Kind, it.Text})
}

func (c *rolloutCursor) consume(turn, id string, kind model.ItemKind, text string) bool {
	for i, m := range c.messages {
		if m.turn == turn && m.kind == kind && (id == "" || id == m.id) && strings.TrimSpace(m.text) == text {
			c.messages = slices.Delete(c.messages, i, i+1)
			return true
		}
	}
	return false
}

func (o *turnOwnership) advance() {
	o.epoch++
	if o.busyTurn == "" {
		retireGeneration(&o.superseded)
	}
}

func (o *turnOwnership) replayTurns() map[string]bool {
	known := make(map[string]bool)
	for _, turn := range o.replay {
		known[turn] = true
	}
	for turn := range o.native {
		known[turn] = true
	}
	for _, turn := range o.recent {
		known[turn] = true
	}
	return known
}

// An unmapped thread is already routed by its native ID. The first
// explicit binding refines that route. Never transfer between two bindings.
func sameRolloutSession(previous, current string) bool {
	return previous == "" || previous == current
}

// The cursor has advanced. Retry exact ends and only the still-open
// keyed owner. Publication checks the end history again after waiting.
func (r *Runtime) deferBoundaries(id, session string, owner *turnOwnership, events []model.FactActivityObserved) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.turnOwners[id] != owner || !sameRolloutSession(session, r.threadToSession[id]) {
		return
	}
	for _, act := range events {
		if act.NativeTurnID != "" && (act.State == model.ActivityIdle || act.State == model.ActivityBusy && owner.rolloutTurn == act.NativeTurnID && !slices.Contains(owner.recent, act.NativeTurnID)) {
			owner.pendingSession = r.threadToSession[id]
			owner.pendingBoundaries = append(owner.pendingBoundaries, act)
		}
	}
}
