package antigravity

import (
	"context"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

type hookWaiter struct {
	ch      chan model.ApprovalDecision
	ctx     context.Context
	expires time.Time
}

// Expiry and delivery compete for the same map entry. If delivery won,
// drain its buffered result even when select happened to pick the timer.
func (d *Driver) waitDecision(ctx context.Context, timer *time.Timer, id string, ch <-chan model.ApprovalDecision) (model.ApprovalDecision, bool) {
	select {
	case dec := <-ch:
		return dec, true
	case <-timer.C:
	case <-ctx.Done():
	}
	d.hookMu.Lock()
	_, live := d.pendingHookWaits[id]
	delete(d.pendingHookWaits, id)
	d.hookMu.Unlock()
	if live {
		return model.ApprovalDecision{}, false
	}
	return <-ch, true
}
