package kernel

import "github.com/conduit-dev/conduit/gateway/internal/model"

// The switch detail patch includes this queue. Publish the promoted copy only
// after persistence succeeds so a failed write leaves confirmation required.
func (k *Kernel) promoteDeferredLocked(a *SessionActor, target string, now int64) {
	if len(a.switchDeferred) == 0 {
		return
	}
	q := a.state.Queue
	q.Items = append([]model.QueueItem(nil), q.Items...)
	changed := false
	for i := range q.Items {
		it := &q.Items[i]
		if target != "" && a.switchDeferred[it.ItemID] == target && it.State == model.QueueItemStateNeedsConfirm {
			it.State = model.QueueItemStateQueued
			it.UpdatedAtMs = now
			changed = true
		}
	}
	if !changed {
		return
	}
	q.Version++
	if err := k.st.SaveQueueState(q); err != nil {
		k.logger.Printf("persist switch promotion: %v", err)
		return
	}
	a.state.Queue = q
}
