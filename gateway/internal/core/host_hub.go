package core

import (
	"sync"
	"sync/atomic"
	"time"

	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/conduit-dev/conduit/gateway/internal/transport"
)

const (
	hostEventRingCapacity = 512
	hostSubQueueSize      = 256
)

type hostSubscriber struct {
	conn      *transport.Conn
	sendCh    chan *conduitv2.HostEvent
	done      chan struct{}
	closeOnce sync.Once
}

func newHostSubscriber(conn *transport.Conn, replay []*conduitv2.HostEvent) *hostSubscriber {
	hs := &hostSubscriber{
		conn:   conn,
		sendCh: make(chan *conduitv2.HostEvent, hostSubQueueSize),
		done:   make(chan struct{}),
	}
	go hs.writeLoop(replay)
	return hs
}

func (hs *hostSubscriber) writeLoop(replay []*conduitv2.HostEvent) {
	var lastSent uint64
	sendOne := func(ev *conduitv2.HostEvent) bool {
		if ev == nil || ev.HostSeq <= lastSent {
			return true
		}
		select {
		case <-hs.done:
			return false
		default:
		}
		if err := hs.conn.Send(&conduitv2.WireEnvelope{
			V: transport.ProtocolVersion,
			Message: &conduitv2.WireEnvelope_HostEvent{
				HostEvent: ev,
			},
		}); err != nil {
			hs.Close()
			return false
		}
		lastSent = ev.HostSeq
		return true
	}

	// Strictly drain replay before consuming live events so wire order is monotonic.
	for _, ev := range replay {
		if !sendOne(ev) {
			return
		}
	}
	for {
		select {
		case <-hs.done:
			return
		case ev := <-hs.sendCh:
			if !sendOne(ev) {
				return
			}
		}
	}
}

func (hs *hostSubscriber) Enqueue(ev *conduitv2.HostEvent) {
	select {
	case <-hs.done:
		return
	default:
	}
	select {
	case <-hs.done:
	case hs.sendCh <- ev:
	default:
		// Drop if client is severely backed up; client will catch up on reconnect.
	}
}

func (hs *hostSubscriber) Close() {
	hs.closeOnce.Do(func() {
		close(hs.done)
	})
}

// HostHub maintains a monotonically ordered host-wide event stream (HostEvent)
// with an in-memory ring buffer so reconnecting clients can replay missed events
// via ClientHello.after_host_seq without blind polling.
type HostHub struct {
	seq atomic.Uint64

	mu   sync.RWMutex
	subs map[string]*hostSubscriber
	ring []*conduitv2.HostEvent
}

func NewHostHub() *HostHub {
	return &HostHub{
		subs: make(map[string]*hostSubscriber),
		ring: make([]*conduitv2.HostEvent, 0, hostEventRingCapacity),
	}
}

func (h *HostHub) CurrentSeq() uint64 {
	return h.seq.Load()
}

// Register adds an authenticated connection with a single ordered writer goroutine
// that replays any buffered HostEvents strictly newer than afterHostSeq before
// delivering live events.
func (h *HostHub) Register(conn *transport.Conn, afterHostSeq uint64) {
	if conn == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()

	if old, ok := h.subs[conn.ID()]; ok {
		old.Close()
	}
	var replay []*conduitv2.HostEvent
	if afterHostSeq > 0 && len(h.ring) > 0 {
		for _, ev := range h.ring {
			if ev.HostSeq > afterHostSeq {
				replay = append(replay, ev)
			}
		}
	}
	h.subs[conn.ID()] = newHostSubscriber(conn, replay)
}

func (h *HostHub) Unregister(connID string) {
	h.mu.Lock()
	if hs, ok := h.subs[connID]; ok {
		hs.Close()
		delete(h.subs, connID)
	}
	h.mu.Unlock()
}

func (h *HostHub) Close() {
	h.mu.Lock()
	for id, hs := range h.subs {
		hs.Close()
		delete(h.subs, id)
	}
	h.mu.Unlock()
}

// Publish atomically assigns the next monotonic host_seq inside the mutex, stores
// the event in the ring buffer in strict sequence order, and enqueues it onto
// each subscriber's ordered writer channel.
func (h *HostHub) Publish(ev *conduitv2.HostEvent) uint64 {
	if ev == nil {
		return h.seq.Load()
	}
	if ev.TsMs == 0 {
		ev.TsMs = time.Now().UnixMilli()
	}

	h.mu.Lock()
	nextSeq := h.seq.Add(1)
	ev.HostSeq = nextSeq
	if len(h.ring) >= hostEventRingCapacity {
		copy(h.ring, h.ring[1:])
		h.ring[len(h.ring)-1] = ev
	} else {
		h.ring = append(h.ring, ev)
	}
	for _, hs := range h.subs {
		hs.Enqueue(ev)
	}
	h.mu.Unlock()
	return nextSeq
}

func (h *HostHub) PublishSessionUpserted(sess *conduitv2.Session) uint64 {
	if sess == nil {
		return h.seq.Load()
	}
	return h.Publish(&conduitv2.HostEvent{
		Payload: &conduitv2.HostEvent_SessionUpserted{
			SessionUpserted: &conduitv2.SessionUpsertedEvent{Session: sess},
		},
	})
}

func (h *HostHub) PublishSessionDeleted(sessionID string, remoteDeleted bool) uint64 {
	return h.Publish(&conduitv2.HostEvent{
		Payload: &conduitv2.HostEvent_SessionDeleted{
			SessionDeleted: &conduitv2.SessionDeletedEvent{
				SessionId:     sessionID,
				RemoteDeleted: remoteDeleted,
			},
		},
	})
}

func (h *HostHub) PublishApprovalUpdated(approval *conduitv2.Approval, sessionPending, hostPending int32) uint64 {
	if approval == nil {
		return h.seq.Load()
	}
	return h.Publish(&conduitv2.HostEvent{
		Payload: &conduitv2.HostEvent_ApprovalUpdated{
			ApprovalUpdated: &conduitv2.ApprovalUpdatedEvent{
				Approval:            approval,
				SessionPendingCount: sessionPending,
				HostPendingCount:    hostPending,
			},
		},
	})
}

func (h *HostHub) PublishQueueUpdated(qs *conduitv2.QueueState) uint64 {
	if qs == nil {
		return h.seq.Load()
	}
	return h.Publish(&conduitv2.HostEvent{
		Payload: &conduitv2.HostEvent_QueueUpdated{
			QueueUpdated: &conduitv2.QueueUpdatedEvent{Queue: qs},
		},
	})
}

func (h *HostHub) PublishSubagentGraphUpdated(graph *conduitv2.SubagentGraph) uint64 {
	if graph == nil {
		return h.seq.Load()
	}
	return h.Publish(&conduitv2.HostEvent{
		Payload: &conduitv2.HostEvent_SubagentGraphUpdated{
			SubagentGraphUpdated: &conduitv2.SubagentGraphUpdatedEvent{Graph: graph},
		},
	})
}

func (h *HostHub) PublishAutomationUpdated(job *conduitv2.AutomationJob) uint64 {
	if job == nil {
		return h.seq.Load()
	}
	return h.Publish(&conduitv2.HostEvent{
		Payload: &conduitv2.HostEvent_AutomationUpdated{
			AutomationUpdated: &conduitv2.AutomationUpdatedEvent{Job: job},
		},
	})
}

func (h *HostHub) PublishAgentRuntimeUpdated(agent *conduitv2.AgentInfo) uint64 {
	if agent == nil {
		return h.seq.Load()
	}
	return h.Publish(&conduitv2.HostEvent{
		Payload: &conduitv2.HostEvent_AgentRuntimeUpdated{
			AgentRuntimeUpdated: &conduitv2.AgentRuntimeUpdatedEvent{Agent: agent},
		},
	})
}
