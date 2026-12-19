package server

import (
	"bytes"
	"encoding/json"
	"sync"
	"time"

	p "github.com/conduit-dev/conduit/gateway/internal/relay/protocol"
	"github.com/gorilla/websocket"
)

type host struct {
	*peer
	id, generation string
	rev            int64
	devices        map[string]p.Device
	queue          chan []byte
	queuedBytes    int
}

// All sends (including acknowledgments) are ordered by the routing mutex.
func (s *Server) enqueue(h *host, m p.Frame) bool {
	b, err := json.Marshal(m)
	if err == nil && h.queuedBytes+len(b) <= p.MaxControlBytes {
		select {
		case h.queue <- b:
			h.queuedBytes += len(b)
			return true
		default:
		}
	}
	s.drop(h)
	return false
}

func (s *Server) writer(h *host, done <-chan struct{}) {
	ticker := time.NewTicker(s.cfg.PingInterval)
	defer ticker.Stop()
	defer h.Close()
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			if s.ping(h.Conn) != nil {
				return
			}
		case b := <-h.queue:
			s.mu.Lock()
			h.queuedBytes -= len(b)
			s.mu.Unlock()
			h.SetWriteDeadline(time.Now().Add(s.cfg.WriteTimeout))
			if h.WriteMessage(websocket.TextMessage, b) != nil {
				return
			}
		}
	}
}

func (s *Server) control(c *peer, m, ch p.Frame) {
	s.mu.Lock()
	key := s.keys[m.HostID]
	s.mu.Unlock()
	if !m.Verify(key, s.domain, m.HostID, ch) || !p.ValidDevices(s.domain, m.HostID, m.Devices) {
		s.reject(c.Conn, "denied")
		return
	}
	h := &host{peer: c, id: m.HostID, generation: ch.Nonce, rev: 1, queue: make(chan []byte, 32)}
	s.mu.Lock()
	// The allowlist may have changed while verifying the signature.
	if s.stopped || !bytes.Equal(key, s.keys[h.id]) || time.Now().After(c.deadline) || s.latest[h.id] >= c.seq {
		s.mu.Unlock()
		s.reject(c.Conn, "denied")
		return
	}
	s.release(c)
	s.latest[h.id] = c.seq
	if old := s.hosts[h.id]; old != nil {
		s.drop(old)
	}
	s.hosts[h.id] = h
	s.replace(h, m.Devices)
	s.enqueue(h, p.Frame{V: 1, Type: "host_auth_ok", Generation: h.generation, Rev: 1})
	s.mu.Unlock()

	s.liveness(c.Conn)
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() { s.writer(h, done) })
	defer func() {
		s.mu.Lock()
		s.drop(h)
		s.mu.Unlock()
		close(done)
		wg.Wait()
	}()
	for {
		m, err := p.Read(c.Conn)
		if err != nil || m.Generation != h.generation || (m.Type != "sync_devices" && m.Type != "kick_device") || !m.Verify(key, s.domain, h.id, p.Frame{}) {
			return
		}
		if m.Type == "sync_devices" && !p.ValidDevices(s.domain, h.id, m.Devices) {
			return
		}
		if !s.update(h, m) {
			return
		}
	}
}

func (s *Server) update(h *host, m p.Frame) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped || s.hosts[h.id] != h || m.Rev != h.rev+1 {
		return false
	}
	h.rev = m.Rev
	if m.Type == "sync_devices" {
		s.replace(h, m.Devices)
	} else if d, ok := h.devices[m.DeviceID]; ok {
		delete(s.routes, d.RouteID)
		delete(h.devices, m.DeviceID)
	}
	// Every pending challenge binds the previous revision.
	for _, l := range s.links {
		if l.host != h {
			continue
		}
		if _, ok := h.devices[l.open.DeviceID]; !ok || l.data == nil {
			s.remove(l, "denied")
		}
	}
	return s.enqueue(h, p.Frame{V: 1, Type: "devices_ack", Generation: h.generation, Rev: h.rev})
}

func (s *Server) replace(h *host, list []p.Device) {
	for _, d := range h.devices {
		delete(s.routes, d.RouteID)
	}
	h.devices = map[string]p.Device{}
	for _, d := range list {
		h.devices[d.DeviceID] = d
		s.routes[d.RouteID] = h
	}
}

func (s *Server) drop(h *host) {
	if current := s.hosts[h.id]; current != h || current.generation != h.generation {
		return
	}
	delete(s.hosts, h.id)
	s.replace(h, nil)
	for _, l := range s.links {
		if l.host == h {
			s.remove(l, "denied")
		}
	}
	h.Close()
}
