package kernel

import (
	"errors"
	"slices"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func isSteerDowngradeable(err error) bool {
	if de, ok := err.(*model.DomainError); ok {
		return !de.AmbiguousDelivery && (de.Code == model.ErrorCodeConflict || de.Code == model.ErrorCodeUnsupported)
	}
	return false
}

type queuedSteer struct {
	generation uint64
	item       model.QueueItem
}

// Edits replace the attachment list and pinned config. Moving the item or
// appending unrelated work does not change its identity or payload.
func (t *queuedSteer) matchIndex(q model.QueueState) int {
	want := t.item
	return slices.IndexFunc(q.Items, func(it model.QueueItem) bool {
		return it.ItemID == want.ItemID && it.State == model.QueueItemStateQueued &&
			it.EditRev == want.EditRev && it.Text == want.Text && slices.Equal(it.Attachments, want.Attachments) &&
			it.ConfigMode == want.ConfigMode && it.ConfigSnapshot == want.ConfigSnapshot
	})
}

// Release only this delivery, even if an edit or move raced with the RPC.
// The caller saves the result together with any removal or confirmation.
func (t *queuedSteer) release(q model.QueueState) (idx int, released bool) {
	for i := range q.Items {
		it := &q.Items[i]
		if it.ItemID == t.item.ItemID && it.SteerRev != nil && *it.SteerRev == t.item.EditRev {
			it.SteerRev = nil
			if it.EditRev == t.item.EditRev {
				return i, true
			}
			// A later edit survives settlement of the submitted revision.
			return -1, true
		}
	}
	return -1, false
}

func (k *Kernel) resolveSteerFailure(actor *SessionActor, target *queuedSteer, rpcErr error) {
	actor.mu.Lock()
	defer actor.mu.Unlock()
	q := &actor.state.Queue
	if !k.currentActorLocked(actor) {
		return
	}
	idx, released := target.release(*q)
	if !released {
		return
	}
	var de *model.DomainError
	rejected := isSteerDowngradeable(rpcErr) || errors.As(rpcErr, &de) && de.PreEffect && !de.AmbiguousDelivery
	if !rejected && idx >= 0 {
		k.requireQueueConfirmationLocked(actor, idx, steerConfirmationReason, k.clk.NowMs())
		return
	}
	if idx >= 0 {
		v := queueVersion{target.item.ItemID, target.item.EditRev}
		if k.finishSteerRollbackLocked(actor, v) {
			return
		}
		// Release the steer and preserve any outstanding insertion in
		// the same write. Recovery must never see a gap between fences.
		if r := actor.state.receipts[v]; r != nil && r.inserted && r.waiters > 0 {
			q.Items[idx].CancelRev = new(v.editRev)
		}
	}
	if err := k.st.SaveQueueState(*q); err != nil {
		k.logger.Printf("persist queued steer release: %v", err)
	}
}
