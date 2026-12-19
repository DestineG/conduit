package access

import (
	"context"
	"sync/atomic"
	"time"

	p "github.com/conduit-dev/conduit/gateway/internal/relay/protocol"
)

// relayFrame binds the authenticated route to the inner wire handshake.
type relayFrame struct {
	*wsFrameConn
	ExpectedDeviceID string
}

func (s *controlSession) open(parent context.Context, m p.Frame, received time.Time) {
	i := s.index(m.DeviceID)
	if i < 0 || s.devices[i].RouteID != m.RouteID || !validRelayWindow(m, p.MaxOpenDataWindowMs) {
		return
	}
	budget := min(time.Duration(m.Exp-m.TS)*time.Millisecond, s.openDataTimeout)
	deadline := received.Add(budget)
	if d, ok := parent.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	if !time.Now().Before(deadline) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, seen := s.streams[m.ConnID]; seen || len(s.streams) >= s.maxStreams {
		return
	}
	ctx, cancel := context.WithCancel(parent)
	s.streams[m.ConnID] = stream{m.DeviceID, cancel}
	s.wg.Go(func() {
		defer func() {
			cancel()
			s.mu.Lock()
			delete(s.streams, m.ConnID)
			s.mu.Unlock()
		}()
		s.serveData(ctx, m, deadline)
	})
}

func (r *RelayClient) serveData(ctx context.Context, m p.Frame, deadline time.Time) {
	dial, end := context.WithDeadline(ctx, deadline)
	defer end()
	dev, err := r.engine.store.GetDevice(m.DeviceID)
	if err != nil || dev.RevokedAtMs != 0 || p.NewDevice(r.domain, r.engine.hostID.HostID, dev.Ed25519Pub).RouteID != m.RouteID {
		return
	}
	ws, err := r.dial(dial, p.PathData)
	if err != nil {
		return
	}
	defer ws.Close()
	stop := context.AfterFunc(dial, func() { ws.Close() })
	defer stop()
	ws.SetReadLimit(4096)
	ws.SetReadDeadline(deadline)
	auth := p.Frame{V: 1, Type: "data_auth", HostID: r.engine.hostID.HostID, Generation: m.Generation, ConnID: m.ConnID}
	r.sign(&auth, m)
	ws.SetWriteDeadline(deadline)
	if ws.WriteJSON(auth) != nil {
		return
	}
	ready, err := p.Read(ws)
	if err != nil || ready.Type != "ready" || ready.ConnID != m.ConnID || !stop() || dial.Err() != nil {
		return
	}
	end()
	ws.SetReadDeadline(time.Time{})
	ws.SetWriteDeadline(time.Time{})

	// SessionEngine sets a deadline on every read. Track pong age separately
	// so application traffic cannot keep an unresponsive peer alive.
	var last atomic.Int64
	start := time.Now()
	ws.SetPongHandler(func(string) error { last.Store(int64(time.Since(start))); return nil })
	live, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(p.DefaultPingInterval)
		defer ticker.Stop()
		for {
			select {
			case <-live.Done():
				return
			case <-ticker.C:
				if time.Since(start)-time.Duration(last.Load()) >= p.DefaultPongTimeout || p.Ping(ws) != nil {
					ws.Close()
					return
				}
			}
		}
	}()
	r.engine.Serve(live, &relayFrame{&wsFrameConn{ws, SourceRelay}, m.DeviceID})
	cancel()
	<-done
}
