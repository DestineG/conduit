package server

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	p "github.com/conduit-dev/conduit/gateway/internal/relay/protocol"
	"github.com/gorilla/websocket"
)

const domain = "relay.example"

type fixture struct {
	t            *testing.T
	srv          *Server
	base, id     string
	ip           string
	host, device ed25519.PrivateKey
	d            p.Device
	ctrl         *websocket.Conn
	generation   string
}

func setup(t *testing.T) *fixture {
	f := newDesktop(t)
	f.start(Config{Domain: domain, Hosts: f.entry(), TrustProxy: "loopback"})
	return f
}

func newDesktop(t *testing.T) *fixture {
	hp, h, _ := ed25519.GenerateKey(nil)
	dp, d, _ := ed25519.GenerateKey(nil)
	id := p.ID(hp)
	return &fixture{t: t, id: id, host: h, device: d, d: p.NewDevice(domain, id, dp)}
}

func (f *fixture) entry() string {
	return f.id + ":" + p.Encode(f.host.Public().(ed25519.PublicKey))
}

func (f *fixture) start(cfg Config) {
	t := f.t
	s, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(s)
	t.Cleanup(func() {
		ts.Close()
		if err := s.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	})
	f.srv, f.base = s, "ws"+strings.TrimPrefix(ts.URL, "http")
}

func (f *fixture) dial(path string) *websocket.Conn {
	f.t.Helper()
	headers := http.Header{}
	if f.ip != "" {
		headers.Set("X-Forwarded-For", f.ip)
	}
	c, _, err := websocket.DefaultDialer.Dial(f.base+path, headers)
	if err != nil {
		f.t.Fatal(err)
	}
	f.t.Cleanup(func() { c.Close() })
	return c
}

func (f *fixture) read(c *websocket.Conn, typ string) p.Frame {
	f.t.Helper()
	c.SetReadDeadline(time.Now().Add(7 * time.Second))
	m, err := p.Read(c)
	if err != nil || m.Type != typ {
		f.t.Fatalf("expected %s got %s %s %v", typ, m.Type, m.Code, err)
	}
	return m
}

func (f *fixture) fail(c *websocket.Conn, code string) {
	f.t.Helper()
	if got := f.read(c, "error").Code; got != code {
		f.t.Fatalf("want %s got %s", code, got)
	}
}

func (f *fixture) closed(c *websocket.Conn) {
	f.t.Helper()
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, _, err := c.ReadMessage()
	if err == nil {
		f.t.Fatal("socket still open")
	}
	if ne, ok := err.(net.Error); ok && ne.Timeout() {
		f.t.Fatal("read timed out waiting for closure")
	}
}

func (f *fixture) hostAuth() (*websocket.Conn, p.Frame) {
	c := f.dial(p.PathHost)
	ch := f.read(c, "challenge")
	a := p.Frame{V: 1, Type: "host_auth", HostID: f.id, Rev: 1, Devices: []p.Device{f.d}}
	a.Sign(f.host, domain, f.id, ch)
	return c, a
}

func (f *fixture) register() {
	c, a := f.hostAuth()
	if err := p.Write(c, a); err != nil {
		f.t.Fatal(err)
	}
	f.ctrl = c
	f.generation = f.read(c, "host_auth_ok").Generation
}

func (f *fixture) clientAuth() (*websocket.Conn, p.Frame) {
	c := f.dial(p.PathClient)
	ch := f.read(c, "challenge")
	a := p.Frame{V: 1, Type: "client_auth", DeviceID: f.d.DeviceID, RouteID: f.d.RouteID}
	a.Sign(f.device, domain, f.id, ch)
	return c, a
}

func (f *fixture) client() *websocket.Conn {
	c, a := f.clientAuth()
	if err := p.Write(c, a); err != nil {
		f.t.Fatal(err)
	}
	return c
}

func (f *fixture) data(open p.Frame) *websocket.Conn {
	c := f.dial(p.PathData)
	a := p.Frame{V: 1, Type: "data_auth", HostID: f.id, ConnID: open.ConnID, Generation: open.Generation}
	a.Sign(f.host, domain, f.id, open)
	if err := p.Write(c, a); err != nil {
		f.t.Fatal(err)
	}
	return c
}

func (f *fixture) bridge() (*websocket.Conn, *websocket.Conn, p.Frame) {
	c := f.client()
	open := f.read(f.ctrl, "open_data")
	d := f.data(open)
	if open.Generation != f.generation || f.read(d, "ready").ConnID != open.ConnID || f.read(c, "ready").ConnID != open.ConnID {
		f.t.Fatal("wrong stream")
	}
	return c, d, open
}

func TestBridge(t *testing.T) {
	f := setup(t)
	f.register()
	c, d, open := f.bridge()
	f.fail(f.data(open), "denied")
	for _, pair := range [][2]*websocket.Conn{{c, d}, {d, c}} {
		raw := bytes.Repeat([]byte{0, 1, 2, 255}, 768<<10)
		written := make(chan error, 1)
		go func() { written <- pair[0].WriteMessage(websocket.BinaryMessage, raw) }()
		kind, got, err := pair[1].ReadMessage()
		if err := <-written; err != nil {
			t.Fatal(err)
		}
		if err != nil || kind != websocket.BinaryMessage || !bytes.Equal(raw, got) {
			t.Fatal("forward", err)
		}
	}
	done := make(chan struct{})
	go func() { defer close(done); _ = c.WriteMessage(websocket.BinaryMessage, make([]byte, 4<<20+1)) }()
	f.closed(d)
	<-done
	f.closed(c)
}

func TestPreemptionAndStaleHandshake(t *testing.T) {
	f := setup(t)
	f.register()
	old := f.ctrl
	stale, a := f.hostAuth()
	f.register()
	f.closed(old)
	p.Write(stale, a)
	f.fail(stale, "denied")
	f.bridge()
}

func TestRevocation(t *testing.T) {
	for _, typ := range []string{"kick_device", "sync_devices"} {
		t.Run(typ, func(t *testing.T) {
			f := setup(t)
			f.register()
			c, d, _ := f.bridge()
			pending := f.client()
			open := f.read(f.ctrl, "open_data")
			update := p.Frame{V: 1, Type: typ, Generation: f.generation, Rev: 2}
			if typ == "kick_device" {
				update.DeviceID = f.d.DeviceID
			} else {
				update.Devices = []p.Device{}
			}
			update.Sign(f.host, domain, f.id, p.Frame{})
			p.Write(f.ctrl, update)
			if f.read(f.ctrl, "devices_ack").Rev != 2 {
				t.Fatal("ack")
			}
			f.closed(c)
			f.closed(d)
			f.fail(pending, "denied")
			f.fail(f.data(open), "denied")
			f.fail(f.client(), "denied")
		})
	}
}

func TestAuthentication(t *testing.T) {
	f := setup(t)
	f.fail(f.client(), "denied")
	f.register()
	c, a := f.clientAuth()
	bad := a
	bad.Signature = p.Random(64)
	p.Write(c, bad)
	f.fail(c, "denied")
	replay, _ := f.clientAuth()
	p.Write(replay, a)
	f.fail(replay, "denied")
	stale, _ := f.clientAuth()
	f.fail(stale, "timeout")
}

func TestRevisionAndPendingClaim(t *testing.T) {
	f := setup(t)
	f.register()
	client := f.client()
	open := f.read(f.ctrl, "open_data")
	update := p.Frame{V: 1, Type: "sync_devices", Generation: f.generation, Rev: 2, Devices: []p.Device{f.d}}
	update.Sign(f.host, domain, f.id, p.Frame{})
	p.Write(f.ctrl, update)
	f.read(f.ctrl, "devices_ack")
	f.fail(client, "denied")
	f.fail(f.data(open), "denied")
	p.Write(f.ctrl, update)
	f.closed(f.ctrl)
	f.fail(f.client(), "denied")
}

func TestDisconnectedClientCannotBeClaimed(t *testing.T) {
	f := setup(t)
	f.register()
	c := f.client()
	open := f.read(f.ctrl, "open_data")
	c.Close()
	deadline := time.Now().Add(time.Second)
	for {
		f.srv.mu.Lock()
		pending := f.srv.links[open.ConnID] != nil
		f.srv.mu.Unlock()
		if !pending {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("pending dial survived client disconnect")
		}
		time.Sleep(time.Millisecond)
	}
	f.fail(f.data(open), "denied")
}

func TestUpgradeAndConfig(t *testing.T) {
	if _, err := New(Config{Domain: domain, Hosts: strings.Repeat("0", 32) + ":" + p.Random(32)}); err == nil {
		t.Fatal("mismatched key")
	}
	f := setup(t)
	for _, tc := range []struct {
		method, path, key string
		status            int
	}{
		{"GET", "/relay/other", "", 404}, {"GET", "/relay/%68ost", "", 404}, {"POST", p.PathHost, "", 400}, {"GET", p.PathHost + "?foo", "", 400}, {"GET", p.PathHost + "?", "", 400}, {"GET", p.PathClient, "Origin", 400}, {"GET", p.PathClient, "Sec-WebSocket-Extensions", 400},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.Header.Set("Connection", "upgrade")
		r.Header.Set("Upgrade", "websocket")
		if tc.key != "" {
			r.Header.Set(tc.key, "test")
		}
		w := httptest.NewRecorder()
		f.srv.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatalf("%v got %d", tc, w.Code)
		}
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("X-Forwarded-For", "10.0.0.1, 192.0.2.4")
	r.RemoteAddr = "127.0.0.1:1234"
	if f.srv.clientIP(r) != "192.0.2.4" {
		t.Fatal("proxy")
	}
	r.RemoteAddr = "192.0.2.5:42"
	if f.srv.clientIP(r) != "192.0.2.5" {
		t.Fatal("spoofed proxy")
	}
}

func TestCapacity(t *testing.T) {
	t.Run("pending", func(t *testing.T) {
		f := setup(t)
		f.register()
		for range 2 {
			f.client()
			f.read(f.ctrl, "open_data")
		}
		f.fail(f.client(), "busy")
	})
	t.Run("active", func(t *testing.T) {
		f := setup(t)
		f.register()
		f.bridge()
		f.bridge()
		f.fail(f.client(), "busy")
	})
	t.Run("admission", func(t *testing.T) {
		f := setup(t)
		for range 4 {
			f.dial(p.PathClient)
		}
		_, resp, err := websocket.DefaultDialer.Dial(f.base+p.PathClient, nil)
		if err == nil || resp.StatusCode != http.StatusTooManyRequests {
			t.Fatal("unauthenticated cap")
		}
		resp.Body.Close()
	})
	for _, active := range []bool{true, false} {
		s := Server{cfg: DefaultConfig(), links: map[string]*link{}}
		h := &host{}
		hostMax, total := 4, 32
		if active {
			hostMax, total = 8, 64
		}
		for i := range total {
			if s.full(h, "", active) != (i >= hostMax) || s.full(&host{}, "", active) {
				t.Fatal("early limit", i)
			}
			l := &link{host: h, open: p.Frame{DeviceID: fmt.Sprint(i)}}
			if active {
				l.data = &websocket.Conn{}
			}
			s.links[l.open.DeviceID] = l
		}
		if !s.full(&host{}, "", active) {
			t.Fatal("global cap")
		}
	}
}

func TestRates(t *testing.T) {
	for _, limit := range [][2]float64{{0.5, 6}, {10, 32}, {256, 512}, {16 << 20, 4 << 20}} {
		var b bucket
		now := time.Now()
		if !b.take(now, limit[1], limit[0], limit[1]) || b.take(now, 1, limit[0], limit[1]) || !b.take(now.Add(2*time.Second), 1, limit[0], limit[1]) {
			t.Fatal(limit)
		}
	}
	f := setup(t)
	for range 6 {
		f.fail(f.client(), "denied")
	}
	_, resp, err := websocket.DefaultDialer.Dial(f.base+p.PathClient, nil)
	if err == nil || resp.StatusCode != 429 {
		t.Fatal("rate limit")
	}
	resp.Body.Close()
}

func TestShutdown(t *testing.T) {
	f := setup(t)
	f.register()
	c, d, _ := f.bridge()
	unauth := f.dial(p.PathClient)
	f.read(unauth, "challenge")
	done := make(chan error, 1)
	go func() { done <- f.srv.Shutdown(context.Background()) }()
	for _, ws := range []*websocket.Conn{unauth, c, d, f.ctrl} {
		ws.SetReadDeadline(time.Now().Add(4 * time.Second))
		_, _, err := ws.ReadMessage()
		if ws == unauth && !websocket.IsCloseError(err, 1001) {
			t.Error("missing close", err)
		}
		ws.Close()
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if len(f.srv.sockets) != 0 || len(f.srv.links) != 0 || len(f.srv.hosts) != 0 {
		t.Fatal("not drained")
	}
}

func TestBridgeConsecutiveFullFrames(t *testing.T) {
	f := setup(t)
	f.register()
	c, d, _ := f.bridge()
	frames := [][]byte{bytes.Repeat([]byte{1}, p.MaxFrameBytes), bytes.Repeat([]byte{2}, p.MaxFrameBytes), bytes.Repeat([]byte{3}, p.MaxFrameBytes)}
	written := make(chan error, 1)
	start := time.Now()
	go func() {
		for _, frame := range frames {
			if err := d.WriteMessage(websocket.BinaryMessage, frame); err != nil {
				written <- err
				return
			}
		}
		written <- nil
	}()
	for i, want := range frames {
		kind, got, err := c.ReadMessage()
		if err != nil || kind != websocket.BinaryMessage || !bytes.Equal(got, want) {
			t.Fatalf("frame %d: got %d bytes, error %v", i, len(got), err)
		}
	}
	if err := <-written; err != nil {
		t.Fatal(err)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Fatal("burst was not paced")
	}
}

func TestPumpMessagePacingAndCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()
		var messages bucket
		start := time.Now()
		if !messages.waitN(ctx, 1, 2, 1) || !messages.waitN(ctx, 1, 2, 1) || time.Since(start) != 500*time.Millisecond {
			t.Fatal("expected second message after refill")
		}
		result := make(chan bool, 1)
		go func() { result <- messages.waitN(ctx, 1, 2, 1) }()
		synctest.Wait()
		cancel()
		if <-result || time.Since(start) != 500*time.Millisecond {
			t.Fatal("cancellation did not interrupt pacing")
		}
	})
}
