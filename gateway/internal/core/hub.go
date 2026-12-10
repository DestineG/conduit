package core

import (
	"sync"
	"time"

	conduitv1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v1"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/conduit-dev/conduit/gateway/internal/transport"
	"google.golang.org/protobuf/proto"
)

const (
	DefaultDeltaBatchWindow = 40 * time.Millisecond
	MaxBatchedDeltaBytes    = 32 * 1024
	DefaultMaxReplayEvents  = 500
)

type deltaKey struct {
	sessionID string
	itemID    string
}

type pendingDelta struct {
	ev    *conduitv1.SessionEvent
	timer *time.Timer
	count int
}

type subscriber struct {
	connID    string
	sessionID string
	conn      *transport.Conn
	liveCh    chan *conduitv1.SessionEvent
	done      chan struct{}
	closeOnce sync.Once
}

func (s *subscriber) close() {
	s.closeOnce.Do(func() {
		close(s.done)
	})
}

// EventHub handles monotonic event persistence, 30-50ms item.delta micro-batching,
// and lossless replay-to-live subscription fanout.
type EventHub struct {
	store       *store.Store
	batchWindow time.Duration

	mu     sync.Mutex
	subs   map[string]map[string]*subscriber // session_id -> conn_id -> sub
	deltas map[deltaKey]*pendingDelta
}

func NewEventHub(st *store.Store, batchWindow time.Duration) *EventHub {
	if batchWindow <= 0 {
		batchWindow = DefaultDeltaBatchWindow
	}
	return &EventHub{
		store:       st,
		batchWindow: batchWindow,
		subs:        make(map[string]map[string]*subscriber),
		deltas:      make(map[deltaKey]*pendingDelta),
	}
}

// Publish persists and fans out a SessionEvent.
// ItemDeltaEvents are micro-batched over batchWindow (default 40ms) per (session_id, item_id).
// All non-delta events flush any pending deltas for that session first to preserve strict order.
func (h *EventHub) Publish(ev *conduitv1.SessionEvent) (uint64, error) {
	if delta := ev.GetItemDelta(); delta != nil && h.batchWindow > 0 {
		return h.enqueueDelta(ev, delta)
	}
	h.FlushSession(ev.SessionId)
	return h.persistAndBroadcast(ev)
}

func (h *EventHub) enqueueDelta(ev *conduitv1.SessionEvent, delta *conduitv1.ItemDeltaEvent) (uint64, error) {
	key := deltaKey{sessionID: ev.SessionId, itemID: delta.ItemId}
	var toFlush *conduitv1.SessionEvent

	h.mu.Lock()
	if existing, ok := h.deltas[key]; ok {
		ed := existing.ev.GetItemDelta()
		ed.TextDelta += delta.TextDelta
		ed.TerminalChunk += delta.TerminalChunk
		ed.IsBatched = true
		existing.count++
		if ev.TsMs > 0 {
			existing.ev.TsMs = ev.TsMs
		}
		if len(ed.TextDelta)+len(ed.TerminalChunk) >= MaxBatchedDeltaBytes {
			if existing.timer != nil {
				existing.timer.Stop()
			}
			toFlush = existing.ev
			delete(h.deltas, key)
		}
	} else {
		cloned := proto.Clone(ev).(*conduitv1.SessionEvent)
		if cloned.TsMs == 0 {
			cloned.TsMs = time.Now().UnixMilli()
		}
		pd := &pendingDelta{
			ev:    cloned,
			count: 1,
		}
		pd.timer = time.AfterFunc(h.batchWindow, func() {
			h.flushDeltaKey(key, pd)
		})
		h.deltas[key] = pd
	}
	h.mu.Unlock()

	if toFlush != nil {
		return h.persistAndBroadcast(toFlush)
	}
	return 0, nil
}

func (h *EventHub) flushDeltaKey(key deltaKey, expected *pendingDelta) {
	h.mu.Lock()
	cur, ok := h.deltas[key]
	if !ok || cur != expected {
		h.mu.Unlock()
		return
	}
	delete(h.deltas, key)
	ev := cur.ev
	h.mu.Unlock()

	_, _ = h.persistAndBroadcast(ev)
}

// FlushSession immediately flushes all pending micro-batched deltas for a session.
func (h *EventHub) FlushSession(sessionID string) {
	var toFlush []*conduitv1.SessionEvent

	h.mu.Lock()
	for k, pd := range h.deltas {
		if k.sessionID == sessionID {
			if pd.timer != nil {
				pd.timer.Stop()
			}
			toFlush = append(toFlush, pd.ev)
			delete(h.deltas, k)
		}
	}
	h.mu.Unlock()

	for _, ev := range toFlush {
		_, _ = h.persistAndBroadcast(ev)
	}
}

func (h *EventHub) persistAndBroadcast(ev *conduitv1.SessionEvent) (uint64, error) {
	seq, err := h.store.AppendEvent(ev)
	if err != nil {
		return 0, err
	}

	cloned := proto.Clone(ev).(*conduitv1.SessionEvent)
	h.mu.Lock()
	sessionSubs := h.subs[ev.SessionId]
	targets := make([]*subscriber, 0, len(sessionSubs))
	for _, sub := range sessionSubs {
		targets = append(targets, sub)
	}
	h.mu.Unlock()

	for _, sub := range targets {
		select {
		case <-sub.done:
		case sub.liveCh <- cloned:
		default:
			// Slow consumer: close so it reconnects cleanly via after_seq / snapshot.
			sub.close()
			_ = sub.conn.Close()
		}
	}
	return seq, nil
}

// Attach registers the connection for live updates, computes the replay/snapshot plan,
// sends CommandResult(AttachSessionResponse), streams Snapshot/Replay/ReplayComplete,
// and starts the live forwarding loop with zero gaps and zero duplicates.
func (h *EventHub) Attach(conn *transport.Conn, cmdID, traceID string, req *conduitv1.AttachSessionRequest) error {
	sessionID := req.SessionId
	h.FlushSession(sessionID)

	// 1. Register subscriber BEFORE reading head_seq so no live event is missed.
	sub := &subscriber{
		connID:    conn.ID(),
		sessionID: sessionID,
		conn:      conn,
		liveCh:    make(chan *conduitv1.SessionEvent, 2048),
		done:      make(chan struct{}),
	}

	h.mu.Lock()
	if h.subs[sessionID] == nil {
		h.subs[sessionID] = make(map[string]*subscriber)
	}
	if old, ok := h.subs[sessionID][conn.ID()]; ok {
		old.close()
	}
	h.subs[sessionID][conn.ID()] = sub
	h.mu.Unlock()

	// 2. Load authoritative session state & head_seq from SQLite.
	sess, err := h.store.GetSession(sessionID)
	if err != nil {
		h.Detach(conn.ID(), sessionID)
		return err
	}

	headSeq := sess.HeadSeq
	maxReplay := uint64(req.MaxReplayEvents)
	if maxReplay == 0 {
		maxReplay = DefaultMaxReplayEvents
	}

	useSnapshot := req.PreferSnapshot ||
		(req.AfterSeq == 0 && headSeq > 0) ||
		(headSeq > req.AfterSeq && (headSeq-req.AfterSeq) > maxReplay)

	var snapshot *conduitv1.SessionSnapshot
	var replayEvents []*conduitv1.SessionEvent
	var replayFromSeq uint64

	if useSnapshot {
		allEvents, err := h.store.ListEventsRange(sessionID, 1, headSeq)
		if err != nil {
			h.Detach(conn.ID(), sessionID)
			return err
		}
		pendingApprovals, err := h.store.ListPendingApprovals(sessionID)
		if err != nil {
			h.Detach(conn.ID(), sessionID)
			return err
		}
		snapshot = BuildSessionSnapshot(sess, allEvents, pendingApprovals)
		replayFromSeq = snapshot.SnapshotSeq + 1
	} else {
		replayFromSeq = req.AfterSeq + 1
		if headSeq >= replayFromSeq {
			replayEvents, err = h.store.ListEventsRange(sessionID, replayFromSeq, headSeq)
			if err != nil {
				h.Detach(conn.ID(), sessionID)
				return err
			}
		}
	}

	// 3. Send AttachSessionResponse FIRST.
	attachResp := &conduitv1.AttachSessionResponse{
		Session:          sess,
		HeadSeq:          headSeq,
		WillSendSnapshot: useSnapshot,
		ReplayFromSeq:    replayFromSeq,
		ReplayToSeq:      headSeq,
	}
	if err := conn.Send(&conduitv1.WireEnvelope{
		V:       transport.ProtocolVersion,
		TraceId: traceID,
		Message: &conduitv1.WireEnvelope_CommandResult{
			CommandResult: &conduitv1.CommandResult{
				CmdId: cmdID,
				Ok:    true,
				Body: &conduitv1.CommandResult_AttachSession{
					AttachSession: attachResp,
				},
			},
		},
	}); err != nil {
		h.Detach(conn.ID(), sessionID)
		return err
	}

	// 4. Send SessionSnapshot if selected.
	if useSnapshot && snapshot != nil {
		if err := conn.Send(&conduitv1.WireEnvelope{
			V: transport.ProtocolVersion,
			Message: &conduitv1.WireEnvelope_SessionSnapshot{
				SessionSnapshot: snapshot,
			},
		}); err != nil {
			h.Detach(conn.ID(), sessionID)
			return err
		}
	}

	// 5. Stream historical replay events (replayFromSeq .. headSeq).
	for _, ev := range replayEvents {
		if err := conn.Send(&conduitv1.WireEnvelope{
			V: transport.ProtocolVersion,
			Message: &conduitv1.WireEnvelope_SessionEvent{
				SessionEvent: ev,
			},
		}); err != nil {
			h.Detach(conn.ID(), sessionID)
			return err
		}
	}

	// 6. Send ReplayComplete boundary marker.
	if err := conn.Send(&conduitv1.WireEnvelope{
		V: transport.ProtocolVersion,
		Message: &conduitv1.WireEnvelope_ReplayComplete{
			ReplayComplete: &conduitv1.ReplayComplete{
				SessionId:   sessionID,
				ReplayToSeq: headSeq,
			},
		},
	}); err != nil {
		h.Detach(conn.ID(), sessionID)
		return err
	}

	// 7. Hand off seamlessly to live tail, deduplicating anything <= headSeq.
	go h.pumpLive(sub, headSeq)
	return nil
}

func (h *EventHub) pumpLive(sub *subscriber, lastSentSeq uint64) {
	defer h.Detach(sub.connID, sub.sessionID)
	for {
		select {
		case <-sub.done:
			return
		case ev := <-sub.liveCh:
			if ev.Seq <= lastSentSeq {
				continue
			}
			lastSentSeq = ev.Seq
			if err := sub.conn.Send(&conduitv1.WireEnvelope{
				V: transport.ProtocolVersion,
				Message: &conduitv1.WireEnvelope_SessionEvent{
					SessionEvent: ev,
				},
			}); err != nil {
				return
			}
		}
	}
}

func (h *EventHub) Detach(connID, sessionID string) int {
	h.mu.Lock()
	remaining := 0
	if m, ok := h.subs[sessionID]; ok {
		if sub, exists := m[connID]; exists {
			sub.close()
			delete(m, connID)
		}
		remaining = len(m)
		if remaining == 0 {
			delete(h.subs, sessionID)
		}
	}
	h.mu.Unlock()
	return remaining
}

func (h *EventHub) DetachConn(connID string) []string {
	var emptied []string
	h.mu.Lock()
	for sid, m := range h.subs {
		if sub, exists := m[connID]; exists {
			sub.close()
			delete(m, connID)
		}
		if len(m) == 0 {
			delete(h.subs, sid)
			emptied = append(emptied, sid)
		}
	}
	h.mu.Unlock()
	return emptied
}

// DetachSession closes all active subscriptions and drops pending deltas for a deleted session.
func (h *EventHub) DetachSession(sessionID string) {
	h.mu.Lock()
	if m, ok := h.subs[sessionID]; ok {
		for _, sub := range m {
			sub.close()
		}
		delete(h.subs, sessionID)
	}
	for k, pd := range h.deltas {
		if k.sessionID == sessionID {
			if pd.timer != nil {
				pd.timer.Stop()
			}
			delete(h.deltas, k)
		}
	}
	h.mu.Unlock()
}
