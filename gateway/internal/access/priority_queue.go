package access

import (
	"context"
	"net"
	"sync"

	conduitwirev1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	"google.golang.org/protobuf/proto"
)

type Priority uint8

const (
	PriorityHigh Priority = iota
	PriorityNormal
	PriorityBulk
)

type outbound struct {
	plain   []byte
	written chan error
}

type priorityQueue struct {
	mu           sync.Mutex
	tiers        [3][]outbound
	remaining    [3]int
	bytes, limit int
	ready        chan struct{}
}

func newPriorityQueue(src ConnSource) *priorityQueue {
	return &priorityQueue{limit: frameLimit(src), ready: make(chan struct{}, 1)}
}
func frameLimit(src ConnSource) int {
	if src == SourceRelay {
		return RelayFrameLimit
	}
	return LANFrameLimit
}

func (q *priorityQueue) push(p Priority, m outbound) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if p > PriorityBulk || len(q.tiers[p]) >= PriorityQueueSlots[p] || len(m.plain) > q.limit-q.bytes {
		return false
	}
	q.bytes += len(m.plain)
	q.tiers[p] = append(q.tiers[p], m)
	select {
	case q.ready <- struct{}{}:
	default:
	}
	return true
}

func (q *priorityQueue) pop() (outbound, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.bytes == 0 {
		q.remaining = [3]int{}
		return outbound{}, false
	}
	// Always take the most urgent eligible tier. Reset credits as soon
	// as every nonempty tier has exhausted its share of the round.
	for {
		for p, t := range q.tiers {
			if len(t) == 0 || q.remaining[p] == 0 {
				continue
			}
			q.remaining[p]--
			m := t[0]
			t[0] = outbound{}
			q.tiers[p] = t[1:]
			q.bytes -= len(m.plain)
			return m, true
		}
		q.remaining = PriorityQueueWeights
	}
}

func (c *Conn) sendPlain(env *conduitwirev1.WireEnvelope) error {
	raw, err := proto.Marshal(env)
	if err != nil {
		return err
	}
	return c.write(raw, false)
}

// write is owned by Serve during handshake, then exclusively by writer.
// No ciphertext or counter is allocated until the final ordering is known.
func (c *Conn) write(raw []byte, encrypt bool) error {
	ctx, cancel := context.WithTimeout(c.ctx, DefaultSessionWriteTimeout)
	defer cancel()
	if encrypt && c.cipher != nil {
		ef, err := c.cipher.Seal(raw)
		if err != nil {
			return err
		}
		raw, err = proto.Marshal(&conduitwirev1.WireEnvelope{V: ProtocolVersion, Message: &conduitwirev1.WireEnvelope_EncryptedFrame{EncryptedFrame: ef}})
		if err != nil {
			return err
		}
	}
	return c.frame.WriteFrame(ctx, raw)
}

func (c *Conn) writer() {
	defer c.Close()
	for c.ctx.Err() == nil {
		m, ok := c.queue.pop()
		if !ok {
			select {
			case <-c.queue.ready:
				continue
			case <-c.ctx.Done():
				return
			}
		}
		err := c.write(m.plain, true)
		if m.written != nil {
			m.written <- err
		}
		if err != nil {
			return
		}
	}
}

func (c *Conn) enqueue(env *conduitwirev1.WireEnvelope, p Priority, wait bool) error {
	if c.closed.Load() {
		return net.ErrClosed
	}
	if env.V == 0 {
		env = proto.Clone(env).(*conduitwirev1.WireEnvelope)
		env.V = ProtocolVersion
	}
	raw, err := proto.Marshal(env)
	if err != nil {
		return err
	}
	m := outbound{plain: raw}
	if wait {
		m.written = make(chan error, 1)
	}
	if !c.queue.push(p, m) {
		_ = c.close(1013, "outbound backlog")
		return net.ErrClosed
	}
	if wait {
		select {
		case err := <-m.written:
			return err
		case <-c.ctx.Done():
			return net.ErrClosed
		}
	}
	return nil
}

func (c *Conn) SendWire(env *conduitwirev1.WireEnvelope) error {
	return c.enqueue(env, PriorityHigh, false)
}

// AppPayloadLimit reserves space for both wire envelopes and AEAD.
func (c *Conn) AppPayloadLimit() int     { return AppPayloadLimit(c.Source()) }
func AppPayloadLimit(src ConnSource) int { return frameLimit(src) - WireOverheadReserve }

func (c *Conn) SendAppPayload(payload []byte) error {
	return c.SendAppPayloadWithPriority(payload, PriorityNormal)
}

func appFrame(p []byte) *conduitwirev1.WireEnvelope {
	return &conduitwirev1.WireEnvelope{V: ProtocolVersion, Message: &conduitwirev1.WireEnvelope_AppPayload{AppPayload: p}}
}

func (c *Conn) SendAppPayloadWithPriority(payload []byte, p Priority) error {
	return c.enqueue(appFrame(payload), p, false)
}

// SendOrdered waits for the frame to reach the transport. Replay producers
// can cross tiers without overtaking their own earlier writes or flooding P2.
func (c *Conn) SendOrdered(payload []byte, p Priority) error {
	return c.enqueue(appFrame(payload), p, true)
}
