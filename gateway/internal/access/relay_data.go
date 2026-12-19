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

func (s *controlSession) open(parent context.Context, m p.Frame) {
	i := s.index(m.DeviceID)
	if i < 0 || s.devices[i].RouteID != m.RouteID || m.Exp-m.TS > 10000 {
		return
	}
	deadline := minTime(time.UnixMilli(m.Exp), time.Now().Add(10*time.Second))
	if !time.Now().Before(deadline) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, seen := s.streams[m.ConnID]; seen || len(s.streams) >= 12 {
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

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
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
	if p.Write(ws, auth) != nil {
		return
	}
	ready, err := p.Read(ws)
	if err != nil || ready.Type != "ready" || ready.ConnID != m.ConnID || !stop() || dial.Err() != nil {
		return
	}
	end()

	// SessionEngine sets a deadline on every read. Track pong age separately
	// so application traffic cannot keep an unresponsive peer alive.
	var last atomic.Int64
	start := time.Now()
	ws.SetPongHandler(func(string) error { last.Store(int64(time.Since(start))); return nil })
	live, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-live.Done():
				return
			case <-ticker.C:
				if time.Since(start)-time.Duration(last.Load()) >= 45*time.Second || p.Ping(ws) != nil {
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
