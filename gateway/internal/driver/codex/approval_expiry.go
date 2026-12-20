package codex

import (
	"context"
	"time"
)

func (r *Runtime) removeApprovalLocked(p *pendingApproval) {
	delete(r.pendingApprovals, p.fact.Approval.ApprovalID)
	if p.timer != nil {
		p.timer.Stop()
	}
	if p.cancel != nil {
		p.cancel()
	}
}

// An empty thread retires the entire connection. A write already admitted
// to stdin owns its resolution, even if completion races its return.
func (r *Runtime) retireRequestsLocked(thread, turn string) ([]*pendingApproval, []*pendingInput) {
	return r.retireTurnRequestsLocked(thread, turn, false)
}

// After a file boundary an unkeyed request may already belong to the next turn.
func (r *Runtime) retireTurnRequestsLocked(thread, turn string, exact bool) ([]*pendingApproval, []*pendingInput) {
	matches := func(t, id string) bool { return thread == "" || thread == t && (id == turn || !exact && id == "") }
	var expired []*pendingApproval
	var inputs []*pendingInput
	for _, p := range r.pendingApprovals {
		if matches(p.fact.NativeID, p.fact.Approval.TurnID) {
			r.removeApprovalLocked(p)
			if !p.writing {
				expired = append(expired, p)
			}
		}
	}
	for p, cancel := range r.terminalReplies {
		if matches(p.fact.NativeID, p.fact.Approval.TurnID) {
			delete(r.terminalReplies, p)
			cancel()
		}
	}
	for key, in := range r.pendingInputs {
		if matches(key.thread, in.input.TurnID) {
			delete(r.pendingInputs, key)
			inputs = append(inputs, in)
			if in.cancel != nil {
				in.cancel()
			}
		}
	}
	return expired, inputs
}

func (r *Runtime) expireApproval(p *pendingApproval) {
	r.mu.Lock()
	if r.pendingApprovals[p.fact.Approval.ApprovalID] != p || p.gen != r.rpcGen || p.writing {
		r.mu.Unlock()
		return
	}
	r.approvalWG.Add(1)
	defer r.approvalWG.Done()
	r.startExpiryLocked(p)
	r.mu.Unlock()
	r.emitExpiredApproval(p)
}

// Transfer ownership from the user decision to one bounded terminal reply.
// The read loop remains free to retire that reply on turn completion.
func (r *Runtime) startExpiryLocked(p *pendingApproval) {
	r.removeApprovalLocked(p)
	rpc := r.rpc
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	if r.terminalReplies == nil {
		r.terminalReplies = make(map[*pendingApproval]context.CancelFunc)
	}
	r.terminalReplies[p] = cancel
	go func() {
		defer cancel()
		started := false
		err := rpc.Respond(ctx, p.id, nil, &RPCError{Code: -32000, Message: "Approval expired"}, func() error {
			r.mu.Lock()
			defer r.mu.Unlock()
			if r.terminalReplies[p] == nil || r.rpc != rpc || r.rpcGen != p.gen || r.stopped {
				return context.Canceled
			}
			started = true
			delete(r.terminalReplies, p)
			return nil
		})
		r.mu.Lock()
		owned := started || r.terminalReplies[p] != nil
		delete(r.terminalReplies, p)
		r.mu.Unlock()
		if err != nil && owned {
			_ = rpc.Close()
			r.disconnect(rpc, true)
		}
	}()
}
