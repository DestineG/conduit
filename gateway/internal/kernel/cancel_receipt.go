package kernel

import (
	"slices"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (r *deliveryReceipt) acknowledge() {
	r.inserted, r.rollbackPending = false, false
}

// Called under actor.mu after a queue commit or a stop reply. A late waiter
// still needs the outcome even if delivery already consumed the revision.
func (s *SessionState) releaseReceipt(v queueVersion) {
	r := s.receipts[v]
	if r == nil || r.waiters != 0 {
		return
	}
	if (r.ownsDraft(s.Draft) || r.rollbackPending) && slices.ContainsFunc(s.Queue.Items, func(it model.QueueItem) bool {
		return it.ItemID == v.itemID && it.EditRev == v.editRev && it.State != model.QueueItemStateDispatching
	}) {
		return
	}
	delete(s.receipts, v)
}

// Commit release and rollback together. Until then the durable reservation
// protects against a crash, and the in-memory steer blocks idle dispatch.
func (k *Kernel) finishSteerRollbackLocked(actor *SessionActor, v queueVersion) bool {
	s := actor.state
	r := s.receipts[v]
	if r == nil || !r.rollbackPending || r.waiters != 0 {
		return false
	}
	idx := slices.IndexFunc(s.Queue.Items, func(it model.QueueItem) bool {
		return it.ItemID == v.itemID && it.EditRev == v.editRev && it.State == model.QueueItemStateQueued
	})
	if idx < 0 {
		return false
	}
	q := cloneQueue(s.Queue)
	removeQueueItemByID(&q, v.itemID)
	now := k.clk.NowMs()
	if err := k.saveQueueLocked(actor, q); err != nil {
		k.requireQueueConfirmationLocked(actor, idx, steerConfirmationReason, now)
	} else {
		RefreshDerivedFlags(s)
		actor.appendEventsLocked([]model.SessionEvent{confirmationPatch(q, now)})
		k.proj.UpsertSessionRow(BuildSessionRow(s), s.Record.Capabilities.SendMessage, true)
	}
	return true
}
