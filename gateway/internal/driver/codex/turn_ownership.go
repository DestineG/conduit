package codex

// Resume can publish lifecycle events before start returns an identity.
// Each send retains its own exclusion and observes early completions.
type sendToken struct {
	completed map[string]bool
}

type turnOwnership struct {
	sends  map[*sendToken]bool
	native map[string]bool
	epoch  uint64
}

func (r *Runtime) ownersLocked(id string) *turnOwnership {
	if r.turnOwners == nil {
		r.turnOwners = make(map[string]*turnOwnership)
	}
	o := r.turnOwners[id]
	if o == nil {
		o = &turnOwnership{sends: make(map[*sendToken]bool), native: make(map[string]bool)}
		r.turnOwners[id] = o
	}
	return o
}

func (r *Runtime) updateExclusionLocked(id string, o *turnOwnership) {
	o.epoch++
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
	if accepted != "" && !token.completed[accepted] {
		o.native[accepted] = true
	}
	r.updateExclusionLocked(id, o)
}

func (r *Runtime) nativeTurnLocked(id, turn string, started bool) {
	o := r.ownersLocked(id)
	if started {
		o.native[turn] = true
	} else {
		delete(o.native, turn)
		for token := range o.sends {
			token.completed[turn] = true
		}
	}
	r.updateExclusionLocked(id, o)
}
