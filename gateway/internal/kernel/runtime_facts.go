package kernel

import (
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
)

func (k *Kernel) handleRuntimeFact(sourceID, agentID string, fact model.Fact, now int64) {
	k.mu.RLock()
	list := make([]*SessionActor, 0, len(k.actors))
	for _, a := range k.actors {
		list = append(list, a)
	}
	k.mu.RUnlock()

	var changedBusy []string

	var toFlush []*SessionActor
	for _, a := range list {
		a.mu.Lock()
		match := !a.state.Record.SourceReadOnly && a.state.Record.AgentID == agentID && a.state.Record.SourceID == k.agents.Standard(agentID) && (sourceID == "" || sourceID == a.state.Record.SourceID)
		if !k.currentActorLocked(a) || !match {
			a.mu.Unlock()
			continue
		}
		wasExtBusy := a.state.IsExternallyBusy()
		res := Reduce(a.state, fact, now)
		k.syncInputNotifications(a.state, res.PreviousInputs, false, now)
		if len(res.Events) > 0 {
			a.appendEventsLocked(res.Events)
		}
		if res.QueueDirty {
			_ = k.st.SaveQueueState(a.state.Queue)
		}
		a.ensureDequeueScheduledLocked(now)
		nowExtBusy := a.state.IsExternallyBusy()

		if res.TriggerFlushOnIdle {
			toFlush = append(toFlush, a)
		}
		sid := a.state.Record.SessionID
		row := BuildSessionRow(a.state)
		canSend := a.state.Record.Capabilities.SendMessage
		if wasExtBusy != nowExtBusy {
			changedBusy = append(changedBusy, sid)
		}
		if res.DirectoryDirty {
			k.proj.UpsertSessionRow(row, canSend, res.DirectoryImmediate)
		}
		if res.Notification != nil {
			res.Notification.NotifID = ids.NewPrefixed("ntf")
			k.proj.PublishNotification(*res.Notification)
		}
		a.mu.Unlock()
	}
	for _, sid := range changedBusy {
		k.propagateChildBusy(sid)
	}

	for _, a := range toFlush {
		go k.tryFlushPendingOnIdle(a)
	}
}
