package server

import (
	"io"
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
	done         chan struct{}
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
	close(l.done)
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
	l := &link{
		host: h, open: open, expires: exp, client: c.Conn,
		result: make(chan string, 1), ready: make(chan struct{}), done: make(chan struct{}),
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
		case <-l.done:
			return
		case <-l.ready:
			s.pump(c.Conn, l.data, r)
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
	<-l.done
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
			case <-l.done:
				return
			case <-ticker.C:
				if s.ping(l.client) != nil || s.ping(c.Conn) != nil {
					s.finish(l)
					return
				}
			}
		}
	})
	s.pump(c.Conn, l.client, nil)
	s.finish(l)
	wg.Wait()
}

// Each direction has one reader and one writer. Only a single chunk is
// staged, so slow downstream writes apply backpressure to the source.
func (s *Server) pump(src, dst *websocket.Conn, r io.Reader) {
	var messages, bytes bucket
	buf := make([]byte, 32<<10)
	for {
		if r == nil {
			kind, next, err := src.NextReader()
			if err != nil || kind != websocket.BinaryMessage {
				return
			}
			r = next
		}
		if !messages.take(time.Now(), 1, s.cfg.PumpMsgRate, float64(s.cfg.PumpMsgBurst)) {
			return
		}
		dst.SetWriteDeadline(time.Now().Add(s.cfg.WriteTimeout))
		w, err := dst.NextWriter(websocket.BinaryMessage)
		if err != nil {
			return
		}
		for {
			n, err := r.Read(buf)
			if n > 0 {
				if !bytes.take(time.Now(), float64(n), s.cfg.PumpByteRate, float64(s.cfg.PumpByteBurst)) {
					return
				}
				if _, writeErr := w.Write(buf[:n]); writeErr != nil {
					return
				}
			}
			if err == io.EOF {
				break
			}
			if err != nil {
				return
			}
		}
		if w.Close() != nil {
			return
		}
		r = nil
	}
}
