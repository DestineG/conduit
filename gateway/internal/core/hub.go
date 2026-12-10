package core

import (
	"sync"
	"sync/atomic"
	"time"

	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/conduit-dev/conduit/gateway/internal/transport"
)

const (
	defaultCoalesceWindow = 40 * time.Millisecond
	subscriberQueueSize   = 512
)

type subscriber struct {
	conn        *transport.Conn
	sessionID   string
	sendCh      chan *conduitv2.WireEnvelope
	done        chan struct{}
	needsResync atomic.Bool
	closeOnce   sync.Once
	startOnce   sync.Once
}

func newSubscriber(conn *transport.Conn, sessionID string, paused bool) *subscriber {
	s := &subscriber{
		conn:      conn,
		sessionID: sessionID,
		sendCh:    make(chan *conduitv2.WireEnvelope, subscriberQueueSize),
		done:      make(chan struct{}),
	}
	if !paused {
		s.Release(0)
	}
	return s
}

// Release starts the subscriber's ordered writer goroutine, skipping any buffered
// SessionEvents whose seq <= skipUpToSeq (already covered by Snapshot/Replay).
func (s *subscriber) Release(skipUpToSeq uint64) {
	s.startOnce.Do(func() {
		go s.writeLoop(skipUpToSeq)
	})
}

func (s *subscriber) writeLoop(skipUpToSeq uint64) {
	for {
		select {
		case <-s.done:
			return
		case env := <-s.sendCh:
			if env == nil {
				continue
			}
			if skipUpToSeq > 0 {
				if se := env.GetSessionEvent(); se != nil && se.Seq <= skipUpToSeq {
					continue
				}
			}
			select {
			case <-s.done:
				return
			default:
			}
			if err := s.conn.Send(env); err != nil {
				s.Close()
				return
			}
		}
	}
}

// Enqueue safely queues an envelope without ever panicking on concurrent Close.
func (s *subscriber) Enqueue(env *conduitv2.WireEnvelope) bool {
	if s.needsResync.Load() {
		return false
	}
	select {
	case <-s.done:
		return false
	default:
	}
	select {
	case <-s.done:
		return false
	case s.sendCh <- env:
		return true
	default:
		// Slow subscriber: mark resync instead of closing the whole WebSocket connection.
		if s.needsResync.CompareAndSwap(false, true) {
			go func() {
				select {
				case <-s.done:
					return
				default:
				}
				_ = s.conn.Send(&conduitv2.WireEnvelope{
					V: transport.ProtocolVersion,
					Message: &conduitv2.WireEnvelope_ProtocolError{
						ProtocolError: &conduitv2.ProtocolError{
							Code:      conduitv2.ErrorCode_ERROR_CODE_RATE_LIMITED,
							Message:   "slow consumer on session " + s.sessionID + "; re-attach to resync",
							Retryable: true,
						},
					},
				})
			}()
		}
		return false
	}
}

// Close signals the subscriber goroutine to exit without closing sendCh,
// eliminating send-on-closed-channel races under concurrent BroadcastEvent.
func (s *subscriber) Close() {
	s.closeOnce.Do(func() {
		close(s.done)
	})
}

type pendingDelta struct {
	sessionID     string
	turnID        string
	itemID        string
	kind          conduitv2.ItemKind
	text          string
	terminalChunk string
	count         uint32
	timer         *time.Timer
}

// EventHub fans out SessionEvents to attached subscribers and coalesces
// high-frequency item.delta chunks over a 40ms window.
type EventHub struct {
	mu   sync.RWMutex
	subs map[string]map[string]*subscriber // sessionID -> connID -> subscriber

	// Serializes persistFn + non-blocking BroadcastEvent enqueue so DB seq order
	// and wire broadcast order for a session are strictly identical.
	publishMu sync.Mutex

	deltaMu        sync.Mutex
	pendingDeltas  map[string]*pendingDelta
	coalesceWindow time.Duration
	closed         atomic.Bool

	persistFn func(ev *conduitv2.SessionEvent) (uint64, error)
}

func NewEventHub(coalesceWindow time.Duration, persistFn func(ev *conduitv2.SessionEvent) (uint64, error)) *EventHub {
	if coalesceWindow <= 0 {
		coalesceWindow = defaultCoalesceWindow
	}
	return &EventHub{
		subs:           make(map[string]map[string]*subscriber),
		pendingDeltas:  make(map[string]*pendingDelta),
		coalesceWindow: coalesceWindow,
		persistFn:      persistFn,
	}
}

// Close stops all pending delta timers and signals all subscriber goroutines to stop.
func (h *EventHub) Close() {
	if h.closed.Swap(true) {
		return
	}
	h.deltaMu.Lock()
	for k, p := range h.pendingDeltas {
		if p.timer != nil {
			p.timer.Stop()
		}
		delete(h.pendingDeltas, k)
	}
	h.deltaMu.Unlock()

	h.mu.Lock()
	for sid, m := range h.subs {
		for cid, s := range m {
			s.Close()
			delete(m, cid)
		}
		delete(h.subs, sid)
	}
	h.mu.Unlock()
}

func (h *EventHub) Subscribe(sessionID string, conn *transport.Conn) *subscriber {
	return h.subscribe(sessionID, conn, false)
}

// SubscribePaused registers a subscriber that buffers live events without starting
// its writer goroutine until Release(replayToSeq) is called, guaranteeing strict
// CommandResult -> SessionSnapshot/Replay -> ReplayComplete -> live event ordering.
func (h *EventHub) SubscribePaused(sessionID string, conn *transport.Conn) *subscriber {
	return h.subscribe(sessionID, conn, true)
}

func (h *EventHub) subscribe(sessionID string, conn *transport.Conn, paused bool) *subscriber {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subs[sessionID] == nil {
		h.subs[sessionID] = make(map[string]*subscriber)
	}
	if old, ok := h.subs[sessionID][conn.ID()]; ok {
		old.Close()
	}
	sub := newSubscriber(conn, sessionID, paused)
	h.subs[sessionID][conn.ID()] = sub
	return sub
}

func (h *EventHub) Unsubscribe(sessionID, connID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if m, ok := h.subs[sessionID]; ok {
		if sub, exists := m[connID]; exists {
			sub.Close()
			delete(m, connID)
		}
		if len(m) == 0 {
			delete(h.subs, sessionID)
			return false
		}
		return true
	}
	return false
}

func (h *EventHub) UnsubscribeConn(connID string) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var emptied []string
	for sid, m := range h.subs {
		if sub, ok := m[connID]; ok {
			sub.Close()
			delete(m, connID)
			if len(m) == 0 {
				delete(h.subs, sid)
				emptied = append(emptied, sid)
			}
		}
	}
	return emptied
}

func (h *EventHub) SubscriberCount(sessionID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.subs[sessionID])
}

func (h *EventHub) BroadcastEvent(ev *conduitv2.SessionEvent) {
	if h.closed.Load() {
		return
	}
	h.mu.RLock()
	m := h.subs[ev.SessionId]
	if len(m) == 0 {
		h.mu.RUnlock()
		return
	}
	targets := make([]*subscriber, 0, len(m))
	for _, s := range m {
		targets = append(targets, s)
	}
	h.mu.RUnlock()

	env := &conduitv2.WireEnvelope{
		V: transport.ProtocolVersion,
		Message: &conduitv2.WireEnvelope_SessionEvent{
			SessionEvent: ev,
		},
	}
	for _, s := range targets {
		s.Enqueue(env)
	}
}

func (h *EventHub) persistAndBroadcast(ev *conduitv2.SessionEvent) (uint64, error) {
	h.publishMu.Lock()
	defer h.publishMu.Unlock()
	seq, err := h.persistFn(ev)
	if err != nil {
		return 0, err
	}
	h.BroadcastEvent(ev)
	return seq, nil
}

// PublishEvent handles delta micro-batching (for ItemDelta events) or immediate
// flush + serialized persist + broadcast for all other events to guarantee strict ordering.
func (h *EventHub) PublishEvent(ev *conduitv2.SessionEvent) (uint64, error) {
	if ev == nil {
		return 0, nil
	}
	if delta := ev.GetItemDelta(); delta != nil && (delta.TextDelta != "" || delta.TerminalChunk != "") {
		h.bufferDelta(ev.SessionId, ev.TurnId, ev.ItemId, delta.Kind, delta.TextDelta, delta.TerminalChunk)
		return 0, nil
	}
	h.FlushSessionDeltas(ev.SessionId)
	return h.persistAndBroadcast(ev)
}

func deltaKey(sessionID, itemID string, kind conduitv2.ItemKind) string {
	return sessionID + "\x00" + itemID + "\x00" + kind.String()
}

func (h *EventHub) bufferDelta(sessionID, turnID, itemID string, kind conduitv2.ItemKind, textChunk, termChunk string) {
	if h.closed.Load() {
		return
	}
	key := deltaKey(sessionID, itemID, kind)
	h.deltaMu.Lock()
	defer h.deltaMu.Unlock()

	if p, ok := h.pendingDeltas[key]; ok {
		p.text += textChunk
		p.terminalChunk += termChunk
		p.count++
		return
	}

	p := &pendingDelta{
		sessionID:     sessionID,
		turnID:        turnID,
		itemID:        itemID,
		kind:          kind,
		text:          textChunk,
		terminalChunk: termChunk,
		count:         1,
	}
	p.timer = time.AfterFunc(h.coalesceWindow, func() {
		h.flushDeltaKey(key)
	})
	h.pendingDeltas[key] = p
}

func (h *EventHub) flushDeltaKey(key string) {
	if h.closed.Load() {
		return
	}
	h.deltaMu.Lock()
	p, ok := h.pendingDeltas[key]
	if !ok {
		h.deltaMu.Unlock()
		return
	}
	delete(h.pendingDeltas, key)
	if p.timer != nil {
		p.timer.Stop()
	}
	h.deltaMu.Unlock()

	if p.text == "" && p.terminalChunk == "" {
		return
	}
	ev := &conduitv2.SessionEvent{
		SchemaVersion: 2,
		SessionId:     p.sessionID,
		TsMs:          time.Now().UnixMilli(),
		TurnId:        p.turnID,
		ItemId:        p.itemID,
		Payload: &conduitv2.SessionEvent_ItemDelta{
			ItemDelta: &conduitv2.ItemDeltaEvent{
				ItemId:        p.itemID,
				Kind:          p.kind,
				TextDelta:     p.text,
				TerminalChunk: p.terminalChunk,
				IsBatched:     p.count > 1,
			},
		},
	}
	_, _ = h.persistAndBroadcast(ev)
}

func (h *EventHub) FlushSessionDeltas(sessionID string) {
	h.deltaMu.Lock()
	var keys []string
	for k, p := range h.pendingDeltas {
		if p.sessionID == sessionID {
			keys = append(keys, k)
		}
	}
	h.deltaMu.Unlock()

	for _, k := range keys {
		h.flushDeltaKey(k)
	}
}
