package access

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	w "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	p "github.com/conduit-dev/conduit/gateway/internal/relay/protocol"
	"github.com/conduit-dev/conduit/gateway/internal/relay/server"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

const testDomain = "relay.example"
const secretPayload = "private-session-237419"

// Observe what the relay forwards to the host (unmasked server messages).
// The gate can pause the first bulk write to test scheduling deterministically.
type observedConn struct {
	net.Conn
	seen             bytes.Buffer
	mu               sync.Mutex
	gate             atomic.Bool
	blocked, release chan struct{}
}

func (c *observedConn) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	c.mu.Lock()
	c.seen.Write(b[:n])
	c.mu.Unlock()
	return n, err
}

func (c *observedConn) Write(b []byte) (int, error) {
	if c.gate.Swap(false) {
		close(c.blocked)
		select {
		case <-c.release:
		case <-time.After(3 * time.Second):
		}
	}
	return c.Conn.Write(b)
}

func (c *observedConn) contains(s string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return bytes.Contains(c.seen.Bytes(), []byte(s))
}

type e2e struct {
	t         *testing.T
	e         *SessionEngine
	r         *RelayClient
	dev       p.Device
	priv      ed25519.PrivateKey
	connected chan *observedConn
	ctrl      *observedConn
}

func (f *e2e) device() (p.Device, ed25519.PrivateKey) {
	pub, key, _ := ed25519.GenerateKey(nil)
	d := p.NewDevice(testDomain, f.e.hostID.HostID, pub)
	if err := f.e.store.UpsertDevice(&store.Device{DeviceID: d.DeviceID, Ed25519Pub: pub}); err != nil {
		f.t.Fatal(err)
	}
	return d, key
}

func await[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(4 * time.Second):
		t.Fatal("timeout")
	}
	var zero T
	return zero
}

func eventuallyRelay(t *testing.T, check func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !check() {
		if time.Now().After(deadline) {
			t.Fatal("condition not reached")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func newE2E(t *testing.T) *e2e {
	e := testEngine(t)
	h := e.hostID
	srv, err := server.New(server.Config{Domain: testDomain, Hosts: h.HostID + ":" + p.Encode(h.Ed25519Pub)})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	t.Cleanup(func() { ts.Close(); srv.Shutdown(context.Background()) })
	f := &e2e{t: t, e: e, connected: make(chan *observedConn, 16)}
	f.dev, f.priv = f.device()
	dialer := &websocket.Dialer{NetDialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		c, err := new(net.Dialer).DialContext(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		wrapped := &observedConn{Conn: c, blocked: make(chan struct{}), release: make(chan struct{})}
		f.connected <- wrapped
		return wrapped, nil
	}}
	cfg := RelayConfig{URL: "ws" + strings.TrimPrefix(ts.URL, "http"), Domain: testDomain, Dialer: dialer}
	f.r, err = NewRelayClient(cfg, e)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { defer close(done); f.r.Run(ctx) }()
	t.Cleanup(func() { cancel(); await(t, done) })
	ctrl := await(t, f.connected)
	f.ctrl = ctrl
	eventuallyRelay(t, func() bool { return ctrl.contains("host_auth_ok") })
	return f
}

func (f *e2e) admit() (*websocket.Conn, *observedConn) {
	t := f.t
	c, _, err := websocket.DefaultDialer.Dial(f.r.Endpoint(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	c.SetReadDeadline(time.Now().Add(7 * time.Second))
	ch, err := p.Read(c)
	if err != nil || ch.Type != "challenge" {
		t.Fatal(err)
	}
	auth := p.Frame{V: 1, Type: "client_auth", RouteID: f.dev.RouteID, DeviceID: f.dev.DeviceID}
	auth.Sign(f.priv, testDomain, f.e.hostID.HostID, ch)
	if err := p.Write(c, auth); err != nil {
		t.Fatal(err)
	}
	ready, err := p.Read(c)
	if err != nil || ready.Type != "ready" {
		t.Fatal("admission", err, ready.Code)
	}
	return c, await(t, f.connected)
}

func sendEnvelope(t *testing.T, c *websocket.Conn, env *w.WireEnvelope) {
	raw, err := proto.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.WriteMessage(websocket.BinaryMessage, raw); err != nil {
		t.Fatal(err)
	}
}

func receiveEnvelope(t *testing.T, c *websocket.Conn, cs *CipherSession) *w.WireEnvelope {
	t.Helper()
	kind, raw, err := c.ReadMessage()
	if err != nil || kind != websocket.BinaryMessage || bytes.Contains(raw, []byte(secretPayload)) {
		t.Fatal("invalid or plaintext relay frame", err)
	}
	var env w.WireEnvelope
	if err := proto.Unmarshal(raw, &env); err != nil {
		t.Fatal(err)
	}
	if cs != nil {
		ef := env.GetEncryptedFrame()
		if ef == nil {
			t.Fatal("unencrypted frame")
		}
		pt, err := cs.Open(ef)
		if err != nil {
			t.Fatal(err)
		}
		if err := proto.Unmarshal(pt, &env); err != nil {
			t.Fatal(err)
		}
		if env.GetServerHello() != nil && ef.Counter != 1 {
			t.Fatal("confirmation counter")
		}
	}
	return &env
}

func (f *e2e) hello(c *websocket.Conn, d p.Device, priv ed25519.PrivateKey) *CipherSession {
	t := f.t
	host := f.e.hostID
	x, _ := GenerateX25519Key()
	h := &w.ClientHello{ClientVersion: "conduit-mobile/3.7.0", DeviceId: d.DeviceID, ProtocolVersion: 3, CipherSuite: 1, TsMs: time.Now().UnixMilli(), ClientNonce: make([]byte, 24), ClientX25519EphemeralPub: x.PublicKey().Bytes()}
	ct := BuildHelloClientTranscript(host.HostID, d.DeviceID, 3, 1, h.ClientX25519EphemeralPub, h.ClientNonce, h.TsMs)
	h.ClientSignature = ed25519.Sign(priv, ct)
	sendEnvelope(t, c, &w.WireEnvelope{V: 3, Message: &w.WireEnvelope_ClientHello{ClientHello: h}})
	sh := receiveEnvelope(t, c, nil).GetServerHello()
	if d.DeviceID != f.dev.DeviceID {
		if sh.GetAccepted() || sh.GetError().GetCode() != w.ErrorCode_ERROR_CODE_UNAUTHORIZED {
			t.Fatal("device mismatch accepted")
		}
		return nil
	}
	if !sh.GetAccepted() || sh.HostInfo != nil {
		t.Fatal("hello")
	}
	st := BuildHelloServerTranscript(ct, sh.ServerX25519EphemeralPub, sh.ServerNonce)
	if !ed25519.Verify(host.Ed25519Pub, st, sh.ServerSignature) {
		t.Fatal("signature")
	}
	shared, _ := ComputeX25519Shared(x, sh.ServerX25519EphemeralPub)
	c2s, s2c, _ := DeriveSessionKeys(shared, st)
	cs, err := NewCipherSession(host.HostID, d.DeviceID, c2s, s2c)
	if err != nil {
		t.Fatal(err)
	}
	confirm := receiveEnvelope(t, c, cs)
	if !confirm.GetServerHello().GetAccepted() || confirm.GetServerHello().HostInfo == nil || !strings.HasPrefix(confirm.TraceId, "boot.") {
		t.Fatal("confirmation")
	}
	return cs
}

func TestRelayE2E(t *testing.T) {
	f := newE2E(t)
	c, data := f.admit()
	cs := f.hello(c, f.dev, f.priv)
	// Encode AppEnvelope.event_ack.session_id without importing business types.
	ack := protowire.AppendString(protowire.AppendTag(nil, 1, protowire.BytesType), secretPayload)
	payload := protowire.AppendBytes(protowire.AppendTag(nil, 17, protowire.BytesType), ack)
	raw, _ := proto.Marshal(appFrame(payload))
	ef, err := cs.Seal(raw)
	if err != nil {
		t.Fatal(err)
	}
	sendEnvelope(t, c, &w.WireEnvelope{V: 3, Message: &w.WireEnvelope_EncryptedFrame{EncryptedFrame: ef}})
	got := await(t, f.e.handler.(*testAppHandler).receivedCh)
	if !bytes.Equal(got, payload) || !bytes.Equal(receiveEnvelope(t, c, cs).GetAppPayload(), append([]byte("pong:"), payload...)) || data.contains(secretPayload) {
		t.Fatal("encrypted payload exchange")
	}
	var conn *Conn
	f.e.mu.Lock()
	for candidate, active := range f.e.all {
		if active {
			conn = candidate
		}
	}
	f.e.mu.Unlock()
	if conn == nil || conn.Source() != SourceRelay {
		t.Fatal("relay source")
	}
	data.gate.Store(true)
	if err := conn.SendAppPayloadWithPriority([]byte("first"), PriorityBulk); err != nil {
		t.Fatal(err)
	}
	await(t, data.blocked)
	if err := conn.SendAppPayloadWithPriority([]byte("last"), PriorityBulk); err != nil {
		t.Fatal(err)
	}
	if err := conn.SendWire(&w.WireEnvelope{Message: &w.WireEnvelope_Ping{Ping: &w.Ping{Nonce: 42}}}); err != nil {
		t.Fatal(err)
	}
	close(data.release)
	if string(receiveEnvelope(t, c, cs).GetAppPayload()) != "first" || receiveEnvelope(t, c, cs).GetPing().GetNonce() != 42 || string(receiveEnvelope(t, c, cs).GetAppPayload()) != "last" {
		t.Fatal("P0 did not preempt queued bulk")
	}
	f.r.KickDevice(f.dev.DeviceID)
	eventuallyRelay(t, func() bool { return f.e.ActiveConnections() == 0 })
	if _, _, err := c.ReadMessage(); err == nil {
		t.Fatal("kick left stream alive")
	}
}

func TestRelayRejectsPairAndOtherDevice(t *testing.T) {
	f := newE2E(t)
	c, _ := f.admit()
	sendEnvelope(t, c, &w.WireEnvelope{V: 3, Message: &w.WireEnvelope_PairRequest{PairRequest: &w.PairRequest{}}})
	if receiveEnvelope(t, c, nil).GetPairResponse().GetError().GetCode() != w.ErrorCode_ERROR_CODE_FORBIDDEN {
		t.Fatal("pair accepted")
	}
	other, key := f.device()
	c, _ = f.admit()
	f.hello(c, other, key)
}

func TestRelayReconciliation(t *testing.T) {
	f := newE2E(t)
	c, _ := f.admit()
	f.hello(c, f.dev, f.priv)
	eventuallyRelay(t, func() bool { return f.e.ActiveConnections() == 1 })
	if ok, err := f.e.store.RevokeDevice(f.dev.DeviceID, time.Now().UnixMilli()); !ok || err != nil {
		t.Fatal(err)
	}
	eventuallyRelay(t, func() bool { return f.e.ActiveConnections() == 0 })
}

func TestRelayNotifyAndReconnect(t *testing.T) {
	f := newE2E(t)
	f.dev, f.priv = f.device()
	f.r.NotifyDevicesChanged()
	eventuallyRelay(t, func() bool { return f.ctrl.contains("devices_ack") })
	c, _ := f.admit()
	f.hello(c, f.dev, f.priv)
	f.ctrl.Close()
	replacement := await(t, f.connected)
	eventuallyRelay(t, func() bool { return replacement.contains("host_auth_ok") })
	c, _ = f.admit()
	f.hello(c, f.dev, f.priv)
}

func TestRelayClockSkew(t *testing.T) {
	for _, offset := range []time.Duration{-10 * time.Minute, 10 * time.Minute} {
		t.Run(offset.String(), func(t *testing.T) {
			f := &e2e{t: t, e: testEngine(t)}
			f.dev, f.priv = f.device()
			h := f.e.hostID
			ts := time.Now().Add(offset).UnixMilli()
			ch := p.Frame{V: 1, Type: "challenge", Nonce: p.Random(32), Domain: testDomain, Path: p.PathHost, TS: ts, Exp: ts + 12000}
			open := p.Frame{V: 1, Type: "open_data", Nonce: p.Random(32), Generation: ch.Nonce, Rev: 1, DeviceID: f.dev.DeviceID, RouteID: f.dev.RouteID, ConnID: p.Random(16), TS: ts, Exp: ts + 14000}
			ctx, cancel := context.WithCancel(t.Context())
			data := make(chan *websocket.Conn, 1)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				up := websocket.Upgrader{}
				ws, err := up.Upgrade(w, req, nil)
				if err != nil {
					t.Error(err)
					return
				}
				defer ws.Close()
				expected := open
				if req.URL.Path == p.PathHost {
					expected = ch
					if err := p.Write(ws, ch); err != nil {
						t.Error(err)
						return
					}
				}
				auth, err := p.Read(ws)
				if err != nil || !auth.Verify(h.Ed25519Pub, testDomain, h.HostID, expected) {
					t.Error("signature did not bind raw timestamps", err)
					return
				}
				if expected.Type == "challenge" {
					if p.Write(ws, p.Frame{V: 1, Type: "host_auth_ok", Generation: ch.Nonce, Rev: 1}) != nil || p.Write(ws, open) != nil {
						t.Error("registration failed")
						return
					}
				} else {
					if err := p.Write(ws, p.Frame{V: 1, Type: "ready", ConnID: open.ConnID}); err != nil {
						t.Error(err)
						return
					}
					data <- ws
				}
				<-ctx.Done()
			}))
			defer srv.Close()
			defer cancel()
			r, err := NewRelayClient(RelayConfig{URL: "ws" + strings.TrimPrefix(srv.URL, "http"), Domain: testDomain, AllowInsecure: true}, f.e)
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan struct{})
			go func() { defer close(done); r.connect(ctx) }()
			defer func() { cancel(); await(t, done) }()
			ws := await(t, data)
			ws.SetReadDeadline(time.Now().Add(4 * time.Second))
			f.hello(ws, f.dev, f.priv)
		})
	}
}

func TestRelayWindowValidation(t *testing.T) {
	for _, limit := range []int64{p.MaxChallengeWindowMs, p.MaxOpenDataWindowMs} {
		for _, m := range []p.Frame{{TS: 0, Exp: 1}, {TS: 2, Exp: 1}, {TS: 1, Exp: 1}, {TS: 1, Exp: 60002}, {TS: 1<<53 - 1, Exp: 1 << 53}} {
			if validRelayWindow(m, limit) {
				t.Fatal(m)
			}
		}
		if !validRelayWindow(p.Frame{TS: 1, Exp: 60001}, limit) {
			t.Fatal("maximum window rejected")
		}
	}
}

func TestRelayDomainAndStreams(t *testing.T) {
	cfg := RelayConfig{URL: "wss://Relay.Example.Com:8443", Domain: "other.example.com", AllowInsecure: true}
	if _, err := NewRelayClient(cfg, &SessionEngine{}); err == nil {
		t.Fatal("mismatched domain")
	}
	for _, domain := range []string{"", " Relay.EXAMPLE.com "} {
		cfg.Domain = domain
		r, err := NewRelayClient(cfg, &SessionEngine{})
		if err != nil || r.domain != "relay.example.com" || r.maxStreams != 12 {
			t.Fatal(domain, err)
		}
	}
	cfg.MaxStreams = 1
	r, err := NewRelayClient(cfg, &SessionEngine{})
	if err != nil {
		t.Fatal(err)
	}
	s := controlSession{RelayClient: r, devices: []p.Device{{DeviceID: "dev", RouteID: "route"}}, streams: map[string]stream{"first": {}}}
	s.open(t.Context(), p.Frame{ConnID: "second", DeviceID: "dev", RouteID: "route", TS: 1, Exp: 1001}, time.Now())
	if len(s.streams) != 1 {
		t.Fatal("stream cap ignored")
	}
}

func TestRelayURL(t *testing.T) {
	for _, raw := range []string{"ws://127.0.0.1", "ws://example.org", "wss://name@host", "wss://host/path", "wss://host?token=x"} {
		if _, err := NewRelayClient(RelayConfig{URL: raw}, &SessionEngine{}); err == nil {
			t.Fatal(raw)
		}
	}
	r, err := NewRelayClient(RelayConfig{URL: "wss://relay.example/"}, &SessionEngine{})
	if err != nil || r.Endpoint() != "wss://relay.example/relay/client" {
		t.Fatal(err)
	}
}
