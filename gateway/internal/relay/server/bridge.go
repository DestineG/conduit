package server

import (
	"context"
	"io"
	"math"
	"sync"
	"time"

	p "github.com/conduit-dev/conduit/gateway/internal/relay/protocol"
	"github.com/gorilla/websocket"
)

type link struct {
	host         *host
	open         p.Frame
	expires      time.Time
	client, data *websocket.Conn
	result       chan string // exactly one pending -> claimed or rejected transition
	ready        chan struct{}
	ctx          context.Context
	cancel       context.CancelFunc
}

func (s *Server) full(h *host, id string, active bool) bool {
	var total, hostCount, deviceCount int
	for _, l := range s.links {
		if (l.data != nil) != active {
			continue
		}
		total++
		if l.host == h {
			hostCount++
		}
		if l.open.DeviceID == id {
			deviceCount++
		}
	}
	if active {
		return total >= s.cfg.MaxActive || hostCount >= s.cfg.MaxHostActive || deviceCount >= s.cfg.MaxDeviceActive
	}
	return total >= s.cfg.MaxPending || hostCount >= s.cfg.MaxHostPending || deviceCount >= s.cfg.MaxDevicePending
}

// remove is idempotent under mu. Pending clients own their error write,
// while claimed links are interrupted immediately in both directions.
func (s *Server) remove(l *link, code string) {
	if s.links[l.open.ConnID] != l {
		return
	}
	delete(s.links, l.open.ConnID)
	l.cancel()
	if l.data == nil {
		l.result <- code
		return
	}
	l.client.Close()
	l.data.Close()
}

func (s *Server) finish(l *link) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.remove(l, "denied")
}

func (s *Server) pending(c *peer, m, ch p.Frame) (*link, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h := s.routes[m.RouteID]
	if s.stopped || h == nil {
		return nil, "denied"
	}
	d := h.devices[m.DeviceID]
	if d.RouteID != m.RouteID || !m.Verify(p.Decode(d.Pub, 32), s.domain, h.id, ch) || time.Now().After(c.deadline) {
		return nil, "denied"
	}
	if s.full(h, d.DeviceID, false) || s.full(h, d.DeviceID, true) {
		return nil, "busy"
	}
	now := time.Now()
	exp := now.Add(s.cfg.OpenTimeout)
	open := p.Frame{
		V: 1, Type: "open_data", Generation: h.generation, Rev: h.rev,
		ConnID: p.Random(16), RouteID: d.RouteID, DeviceID: d.DeviceID,
		Nonce: p.Random(32), TS: now.UnixMilli(), Exp: exp.UnixMilli(),
	}
	ctx, cancel := context.WithCancel(context.Background())
	l := &link{
		host: h, open: open, expires: exp, client: c.Conn,
		result: make(chan string, 1), ready: make(chan struct{}), ctx: ctx, cancel: cancel,
	}
	s.release(c)
	s.links[open.ConnID] = l
	s.enqueue(h, open)
	return l, ""
}

func (s *Server) client(c *peer, m, ch p.Frame) {
	l, code := s.pending(c, m, ch)
	if l == nil {
		s.reject(c.Conn, code)
		return
	}
	c.SetReadLimit(p.MaxFrameBytes)
	s.liveness(c.Conn)
	// Keep reading during reverse dial so a disconnected client cannot leave
	// a claimable pending entry. Do not forward anything before both readys.
	var wg sync.WaitGroup
	wg.Go(func() {
		defer s.finish(l)
		kind, r, err := c.NextReader()
		if err != nil || kind != websocket.BinaryMessage {
			return
		}
		s.mu.Lock()
		claimed := l.data != nil
		s.mu.Unlock()
		if !claimed {
			return
		}
		select {
		case <-l.ctx.Done():
			return
		case <-l.ready:
			s.pump(l.ctx, c.Conn, l.data, r)
		}
	})
	defer func() { c.Close(); wg.Wait() }()
	timer := time.NewTimer(time.Until(l.expires))
	defer timer.Stop()
	select {
	case code = <-l.result:
	case <-timer.C:
		s.mu.Lock()
		if l.data == nil {
			s.remove(l, "timeout")
		}
		s.mu.Unlock()
		code = <-l.result
	}
	if code != "" {
		s.reject(c.Conn, code)
		return
	}
	<-l.ctx.Done()
}

func (s *Server) claim(c *peer, m p.Frame) (*link, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := s.links[m.ConnID]
	h := s.hosts[m.HostID]
	if s.stopped || h == nil || l == nil || l.data != nil || l.host != h ||
		m.Generation != h.generation || h.rev != l.open.Rev ||
		h.devices[l.open.DeviceID].RouteID != l.open.RouteID ||
		!m.Verify(s.keys[h.id], s.domain, h.id, l.open) {
		return nil, "denied"
	}
	now := time.Now()
	if !now.Before(c.deadline) || !now.Before(l.expires) {
		return nil, "timeout"
	}
	if s.full(h, l.open.DeviceID, true) {
		s.remove(l, "busy")
		return nil, "busy"
	}
	s.release(c)
	l.data = c.Conn
	l.result <- ""
	return l, ""
}

func (s *Server) data(c *peer, m p.Frame) {
	l, code := s.claim(c, m)
	if l == nil {
		s.reject(c.Conn, code)
		return
	}
	defer s.finish(l)
	ready := p.Frame{V: 1, Type: "ready", ConnID: m.ConnID}
	if s.write(c.Conn, ready) != nil || s.write(l.client, ready) != nil {
		return
	}
	c.SetReadLimit(p.MaxFrameBytes)
	s.liveness(c.Conn)
	close(l.ready)
	var wg sync.WaitGroup
	wg.Go(func() {
		ticker := time.NewTicker(s.cfg.PingInterval)
		defer ticker.Stop()
		for {
			select {
			case <-l.ctx.Done():
				return
			case <-ticker.C:
				if s.ping(l.client) != nil || s.ping(c.Conn) != nil {
					s.finish(l)
					return
				}
			}
		}
	})
	s.pump(l.ctx, c.Conn, l.client, nil)
	s.finish(l)
	wg.Wait()
}

// Each direction has one reader and one writer. Only a single chunk is
// staged, so slow downstream writes apply backpressure to the source.
func (s *Server) pump(ctx context.Context, src, dst *websocket.Conn, r io.Reader) {
	var messages, bytes bucket
	buf := make([]byte, min(32<<10, s.cfg.PumpByteBurst))
	for {
		if r == nil {
			kind, next, err := src.NextReader()
			if err != nil || kind != websocket.BinaryMessage {
				return
			}
			r = next
		}
		frame, cancel := context.WithTimeout(ctx, s.cfg.WriteTimeout)
		ok := s.forwardFrame(frame, dst, r, buf, &messages, &bytes)
		cancel()
		if !ok {
			return
		}
		r = nil
	}
}

// Share one deadline across message pacing, all chunks and the socket write.
func (s *Server) forwardFrame(ctx context.Context, dst *websocket.Conn, r io.Reader, buf []byte, messages, bytes *bucket) bool {
	if !messages.waitN(ctx, 1, s.cfg.PumpMsgRate, s.cfg.PumpMsgBurst) {
		return false
	}
	deadline, _ := ctx.Deadline()
	dst.SetWriteDeadline(deadline)
	w, err := dst.NextWriter(websocket.BinaryMessage)
	if err != nil {
		return false
	}
	for {
		n, err := r.Read(buf)
		if n > 0 {
			if !bytes.waitN(ctx, n, s.cfg.PumpByteRate, s.cfg.PumpByteBurst) {
				return false
			}
			if _, writeErr := w.Write(buf[:n]); writeErr != nil {
				return false
			}
		}
		if err == io.EOF {
			return w.Close() == nil
		}
		if err != nil {
			return false
		}
	}
}

// Each pump owns its buckets, so no other waiter can spend the refill.
func (b *bucket) waitN(ctx context.Context, n int, rate float64, burst int) bool {
	deadline, _ := ctx.Deadline()
	for ctx.Err() == nil {
		now := time.Now()
		if b.take(now, float64(n), rate, float64(burst)) {
			return true
		}
		seconds := (float64(n) - b.tokens) / rate
		if seconds > deadline.Sub(now).Seconds() {
			return false
		}
		timer := time.NewTimer(time.Duration(math.Ceil(seconds * float64(time.Second))))
		select {
		case <-ctx.Done():
			timer.Stop()
			return false
		case <-timer.C:
		}
	}
	return false
}
