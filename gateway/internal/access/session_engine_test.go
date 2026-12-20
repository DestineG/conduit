package access

import (
	"context"
	"crypto/ed25519"
	"errors"
	"net"
	"regexp"
	"strings"
	"testing"
	"time"

	w "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	p "github.com/conduit-dev/conduit/gateway/internal/relay/protocol"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"google.golang.org/protobuf/proto"
)

type testFrame struct {
	source        ConnSource
	protocol      string
	incoming, out chan []byte
	closed        chan int
	limit         int64
}

func makeFrame(source ConnSource, proto string) *testFrame {
	return &testFrame{source: source, protocol: proto, incoming: make(chan []byte, 2), out: make(chan []byte, 20), closed: make(chan int, 1)}
}

func (f *testFrame) ReadFrame(ctx context.Context) ([]byte, error) {
	select {
	case p := <-f.incoming:
		return p, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (f *testFrame) WriteFrame(ctx context.Context, p []byte) error {
	select {
	case f.out <- p:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (f *testFrame) SetReadLimit(n int64)                { f.limit = n }
func (f *testFrame) Close(code int, reason string) error { f.closed <- code; return nil }
func (f *testFrame) PeerAddr() string                    { return "127.0.0.1:5555" }
func (f *testFrame) Source() ConnSource                  { return f.source }
func (f *testFrame) Subprotocol() string                 { return f.protocol }
func (f *testFrame) receive(t *testing.T) *w.WireEnvelope {
	t.Helper()
	select {
	case raw := <-f.out:
		var env w.WireEnvelope
		if err := proto.Unmarshal(raw, &env); err != nil {
			t.Fatal(err)
		}
		return &env
	case <-time.After(3 * time.Second):
		t.Fatal("no frame")
	}
	return nil
}

func (f *testFrame) send(t *testing.T, env *w.WireEnvelope) {
	t.Helper()
	raw, err := proto.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	f.incoming <- raw
}

func testEngine(t *testing.T) *SessionEngine {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	h, err := st.GetOrCreateHostIdentity("host")
	if err != nil {
		t.Fatal(err)
	}
	e := NewSessionEngine(ServerConfig{AllowInsecureLoopback: true}, st, h, &testAppHandler{hostID: h, receivedCh: make(chan []byte, 4)})
	t.Cleanup(func() {
		if err := e.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
		st.Close()
	})
	return e
}

func checkConfirmation(t *testing.T, f *testFrame, c *CipherSession) {
	t.Helper()
	ef := f.receive(t).GetEncryptedFrame()
	if ef.GetKeyEpoch() != 1 || ef.GetCounter() != 1 {
		t.Fatal(ef)
	}
	pt, err := c.Open(ef)
	if err != nil {
		t.Fatal(err)
	}
	var env w.WireEnvelope
	if err := proto.Unmarshal(pt, &env); err != nil {
		t.Fatal(err)
	}
	sh := env.GetServerHello()
	if !regexp.MustCompile("^boot[.][a-f0-9]{32}$").MatchString(env.TraceId) || env.TraceId != "boot."+engineBootIDHex || env.V != 3 || !sh.GetAccepted() || sh.MinClientVersion != MinClientVersion || sh.GetHostInfo().GetDisplayName() != "host" || sh.HostEpoch != "ep_test" || sh.CurrentHostRev != 7 || sh.ServerNowMs == 0 || sh.SelectedCipherSuite != 1 || sh.SelectedEncoding != 1 || sh.HeartbeatIntervalMs == 0 || len(sh.ServerSignature) != 0 {
		t.Fatal(&env)
	}
}

func TestSourceHandshake(t *testing.T) {
	for _, tc := range []struct {
		name             string
		source           ConnSource
		protocol         string
		suite            w.CipherSuite
		allowed, confirm bool
	}{
		{"legacy LAN", SourceLAN, "", 1, true, false},
		{"confirmed LAN", SourceLAN, SubprotocolConfirmV1, 1, true, true},
		{"relay", SourceRelay, "", 1, true, true},
		{"LAN plaintext", SourceLAN, "", 2, false, false},
		{"relay plaintext", SourceRelay, "", 2, false, false},
		{"loopback dev", SourceLoopback, SubprotocolConfirmV1, 2, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := testEngine(t)
			pub, priv, _ := ed25519.GenerateKey(nil)
			id := store.DeriveID(pub)
			if err := e.store.UpsertDevice(&store.Device{DeviceID: id, Ed25519Pub: pub}); err != nil {
				t.Fatal(err)
			}
			f := makeFrame(tc.source, tc.protocol)
			x, _ := GenerateX25519Key()
			h := &w.ClientHello{ClientVersion: "conduit-mobile/3.7.0", ProtocolVersion: 3, DeviceId: id, TsMs: time.Now().UnixMilli(), ClientNonce: make([]byte, 24), CipherSuite: tc.suite, ClientX25519EphemeralPub: x.PublicKey().Bytes()}
			ct := BuildHelloClientTranscript(e.hostID.HostID, id, 3, tc.suite, h.ClientX25519EphemeralPub, h.ClientNonce, h.TsMs)
			h.ClientSignature = ed25519.Sign(priv, ct)
			f.send(t, &w.WireEnvelope{V: 3, Message: &w.WireEnvelope_ClientHello{ClientHello: h}})
			go e.Serve(t.Context(), f)
			sh := f.receive(t).GetServerHello()
			if sh == nil || sh.Accepted != tc.allowed {
				t.Fatal(sh)
			}
			if !tc.allowed {
				if sh.Error.GetCode() != w.ErrorCode_ERROR_CODE_FORBIDDEN {
					t.Fatal(sh)
				}
				return
			}
			if !tc.confirm {
				if sh.HostInfo == nil || sh.HostEpoch != "ep_test" {
					t.Fatal(sh)
				}
				return
			}
			expected := &w.ServerHello{Accepted: true, ProtocolVersion: 3, SelectedEncoding: 1, SelectedCipherSuite: 1, ServerX25519EphemeralPub: sh.ServerX25519EphemeralPub, ServerNonce: sh.ServerNonce, ServerSignature: sh.ServerSignature, HeartbeatIntervalMs: sh.HeartbeatIntervalMs}
			if !proto.Equal(sh, expected) {
				t.Fatal(sh)
			}
			shared, _ := ComputeX25519Shared(x, sh.ServerX25519EphemeralPub)
			transcript := BuildHelloServerTranscript(ct, sh.ServerX25519EphemeralPub, sh.ServerNonce)
			if !ed25519.Verify(e.hostID.Ed25519Pub, transcript, sh.ServerSignature) {
				t.Fatal("signature")
			}
			c2s, s2c, _ := DeriveSessionKeys(shared, transcript)
			cli, _ := NewCipherSession(e.hostID.HostID, id, c2s, s2c)
			checkConfirmation(t, f, cli)
		})
	}
}

func TestPairAtDeviceLimit(t *testing.T) {
	e := testEngine(t)
	var priv ed25519.PrivateKey
	for range p.MaxDevicesPerHost {
		pub, key, _ := ed25519.GenerateKey(nil)
		priv = key
		if err := e.store.UpsertDevice(&store.Device{DeviceID: store.DeriveID(pub), Ed25519Pub: pub}); err != nil {
			t.Fatal(err)
		}
	}
	pair := func(key ed25519.PrivateKey, ticket *store.PairingTicketRecord) *w.PairResponse {
		t.Helper()
		pub := key.Public().(ed25519.PublicKey)
		id := store.DeriveID(pub)
		x, _ := GenerateX25519Key()
		ep := x.PublicKey().Bytes()
		ct := BuildPairClientTranscript(e.hostID.HostID, id, pub, ep)
		req := &w.PairRequest{DeviceId: id, DeviceEd25519Pub: pub, ClientX25519EphemeralPub: ep, ClientSignature: ed25519.Sign(key, ct), PairingProofHmac: ComputePairingProofHMAC(ticket.PairingSecret, ct)}
		f := makeFrame(SourceLAN, SubprotocolConfirmV1)
		f.send(t, &w.WireEnvelope{V: 3, Message: &w.WireEnvelope_PairRequest{PairRequest: req}})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go e.Serve(ctx, f)
		return f.receive(t).GetPairResponse()
	}
	ticket, err := e.store.CreatePairingTicket(time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if resp := pair(priv, ticket); !resp.GetAccepted() {
		t.Fatal(resp)
	}
	ticket, err = e.store.CreatePairingTicket(time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	_, next, _ := ed25519.GenerateKey(nil)
	if resp := pair(next, ticket); resp.GetError().GetCode() != w.ErrorCode_ERROR_CODE_FORBIDDEN || !strings.Contains(resp.GetError().GetMessage(), "conduit devices -revoke") {
		t.Fatal(resp)
	}
	if ok, err := e.store.RevokeDevice(store.DeriveID(priv.Public().(ed25519.PublicKey)), time.Now().UnixMilli()); err != nil || !ok {
		t.Fatal(err)
	}
	if resp := pair(next, ticket); !resp.GetAccepted() {
		t.Fatal(resp)
	}
}

func TestPairConfirmationAndTicketRetention(t *testing.T) {
	e := testEngine(t)
	ticket, _ := e.store.CreatePairingTicket(time.Minute)
	pub, priv, _ := ed25519.GenerateKey(nil)
	id := store.DeriveID(pub)
	x, _ := GenerateX25519Key()
	for _, tc := range []struct {
		source ConnSource
		key    []byte
		accept bool
	}{
		{SourceRelay, x.PublicKey().Bytes(), false}, {SourceLAN, make([]byte, 32), false}, {SourceLAN, x.PublicKey().Bytes(), true}, {SourceLAN, x.PublicKey().Bytes(), false},
	} {
		f := makeFrame(tc.source, SubprotocolConfirmV1)
		ct := BuildPairClientTranscript(e.hostID.HostID, id, pub, tc.key)
		req := &w.PairRequest{DeviceId: id, DeviceEd25519Pub: pub, ClientX25519EphemeralPub: tc.key, ClientSignature: ed25519.Sign(priv, ct), PairingProofHmac: ComputePairingProofHMAC(ticket.PairingSecret, ct)}
		f.send(t, &w.WireEnvelope{V: 3, Message: &w.WireEnvelope_PairRequest{PairRequest: req}})
		go e.Serve(t.Context(), f)
		resp := f.receive(t).GetPairResponse()
		if resp == nil || resp.Accepted != tc.accept {
			t.Fatal(resp)
		}
		if !tc.accept {
			continue
		}
		if !proto.Equal(resp, &w.PairResponse{Accepted: true, ServerSignature: resp.ServerSignature, ServerX25519EphemeralPub: resp.ServerX25519EphemeralPub}) {
			t.Fatal(resp)
		}
		shared, _ := ComputeX25519Shared(x, resp.ServerX25519EphemeralPub)
		c2s, s2c, _ := DeriveSessionKeys(shared, BuildPairServerTranscript(ct, resp.ServerX25519EphemeralPub))
		cli, _ := NewCipherSession(e.hostID.HostID, id, c2s, s2c)
		checkConfirmation(t, f, cli)
	}
}

func TestWriterPriorityAndCounters(t *testing.T) {
	f := makeFrame(SourceRelay, "")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	key := make([]byte, 32)
	send, _ := NewCipherSession("host", "dev", key, key)
	recv, _ := NewCipherSession("host", "dev", key, key)
	c := &Conn{frame: f, ctx: ctx, cancel: cancel, queue: newPriorityQueue(SourceRelay), cipher: send}
	for i, p := range []Priority{PriorityBulk, PriorityBulk, PriorityNormal, PriorityHigh} {
		raw := []byte{byte(i)}
		if err := c.SendAppPayloadWithPriority(raw, p); err != nil {
			t.Fatal(err)
		}
		raw[0] = 99
	}
	if err := c.SendWire(&w.WireEnvelope{Message: &w.WireEnvelope_Ping{Ping: &w.Ping{Nonce: 7}}}); err != nil {
		t.Fatal(err)
	}
	go c.writer()
	for i, want := range []int{3, -1, 2, 0, 1} {
		ef := f.receive(t).GetEncryptedFrame()
		if ef.Counter != uint64(i+1) {
			t.Fatal(ef)
		}
		if i == 0 {
			skipped := proto.Clone(ef).(*w.EncryptedFrame)
			skipped.Counter++
			if _, err := recv.Open(skipped); !errors.Is(err, ErrInvalidCounter) {
				t.Fatal(err)
			}
		}
		pt, err := recv.Open(ef)
		if err != nil {
			t.Fatal(err)
		}
		var env w.WireEnvelope
		if err := proto.Unmarshal(pt, &env); err != nil {
			t.Fatal(err)
		}
		if want < 0 {
			if env.GetPing().GetNonce() != 7 {
				t.Fatal(&env)
			}
		} else if int(env.GetAppPayload()[0]) != want {
			t.Fatal(&env)
		}
	}
	q := newPriorityQueue(SourceRelay)
	for i := 0; i < 13; i++ {
		for p := PriorityHigh; p <= PriorityBulk; p++ {
			q.push(p, outbound{plain: []byte{byte(p)}})
		}
		m, _ := q.pop()
		want := PriorityHigh
		if i >= 8 {
			want = PriorityNormal
		}
		if i == 12 {
			want = PriorityBulk
		}
		if m.plain[0] != byte(want) {
			t.Fatal(i, m)
		}
	}
	if q.push(PriorityNormal, outbound{plain: make([]byte, 4<<20)}) {
		t.Fatal("relay budget ignored")
	}
	c.Close()
	if err := c.SendAppPayload(nil); !errors.Is(err, net.ErrClosed) {
		t.Fatal(err)
	}
}

func TestShutdownTracksUnauthenticated(t *testing.T) {
	e := testEngine(t)
	bad := makeFrame(0, "")
	e.Serve(t.Context(), bad)
	if code := <-bad.closed; code != 1008 {
		t.Fatal(code)
	}
	f := makeFrame(SourceLAN, "")
	go e.Serve(context.Background(), f)
	deadline := time.Now().Add(time.Second)
	for {
		e.mu.Lock()
		n := len(e.all)
		e.mu.Unlock()
		if n == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("not tracked")
		}
		time.Sleep(time.Millisecond)
	}
	if err := e.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	if code := <-f.closed; code != 1001 {
		t.Fatal(code)
	}
	for _, src := range []ConnSource{0, SourceRelay} {
		f = makeFrame(src, "")
		e.Serve(context.Background(), f)
		if len(f.closed) != 1 {
			t.Fatal("admission still open")
		}
	}
}

type busyHandler struct {
	*testAppHandler
	started  chan byte
	rejected chan byte
}

func (h *busyHandler) ClassifyPayload(p []byte) Priority { return Priority(p[0]) }
func (h *busyHandler) RejectBusy(c *Conn, p []byte)      { h.rejected <- p[0] }
func (h *busyHandler) HandleAppPayload(ctx context.Context, c *Conn, p []byte) {
	h.started <- p[0]
	<-ctx.Done()
}

func TestReservedWorkersAndHeartbeat(t *testing.T) {
	e := testEngine(t)
	h := &busyHandler{e.handler.(*testAppHandler), make(chan byte, 32), make(chan byte, 2)}
	e.handler = h
	pub, priv, _ := ed25519.GenerateKey(nil)
	id := store.DeriveID(pub)
	if err := e.store.UpsertDevice(&store.Device{DeviceID: id, Ed25519Pub: pub}); err != nil {
		t.Fatal(err)
	}
	f := makeFrame(SourceLoopback, "")
	now := time.Now().UnixMilli()
	sig := ed25519.Sign(priv, BuildHelloClientTranscript(e.hostID.HostID, id, 3, 2, nil, nil, now))
	f.send(t, &w.WireEnvelope{V: 3, Message: &w.WireEnvelope_ClientHello{ClientHello: &w.ClientHello{ClientVersion: "conduit-mobile/3.7.0", ProtocolVersion: 3, DeviceId: id, CipherSuite: 2, TsMs: now, ClientSignature: sig}}})
	go e.Serve(t.Context(), f)
	if !f.receive(t).GetServerHello().GetAccepted() {
		t.Fatal("handshake")
	}
	check := func(p Priority, start bool) {
		t.Helper()
		f.send(t, appFrame([]byte{byte(p)}))
		select {
		case got := <-h.started:
			if !start || got != byte(p) {
				t.Fatal("unexpected execution", got)
			}
		case got := <-h.rejected:
			if start || got != byte(p) {
				t.Fatal("unexpected rejection", got)
			}
		case <-time.After(time.Second):
			t.Fatal("reader blocked")
		}
	}
	for i := range 3 {
		check(PriorityBulk, i < 2)
	}
	for i := range 27 {
		check(PriorityNormal, i < 26)
	}
	for range 4 {
		check(PriorityHigh, true)
	}
	f.send(t, &w.WireEnvelope{V: 3, Message: &w.WireEnvelope_Ping{Ping: &w.Ping{Nonce: 7}}})
	if f.receive(t).GetPong().GetNonce() != 7 {
		t.Fatal("heartbeat blocked")
	}
}

func TestQueueOverflowDisconnects(t *testing.T) {
	for p, limit := range []int{32, 64, 16} {
		f := makeFrame(SourceLAN, "")
		ctx, cancel := context.WithCancel(t.Context())
		c := &Conn{ctx: ctx, cancel: cancel, frame: f, queue: newPriorityQueue(SourceLAN)}
		for range limit {
			if err := c.SendAppPayloadWithPriority([]byte("x"), Priority(p)); err != nil {
				t.Fatal(err)
			}
		}
		if err := c.SendAppPayloadWithPriority([]byte("x"), Priority(p)); err == nil || !c.closed.Load() {
			t.Fatal("queue did not fail closed", p)
		}
		cancel()
	}
}

// Pause at the plaintext response, before the encrypted confirmation.
type gatedHelloFrame struct {
	*testFrame
	resume chan struct{}
}

func (f *gatedHelloFrame) WriteFrame(ctx context.Context, p []byte) error {
	if err := f.testFrame.WriteFrame(ctx, p); err != nil {
		return err
	}
	select {
	case <-f.resume:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestRevocationDuringHello(t *testing.T) {
	for _, disconnect := range []bool{false, true} {
		e := testEngine(t)
		pub, priv, _ := ed25519.GenerateKey(nil)
		id := store.DeriveID(pub)
		if err := e.store.UpsertDevice(&store.Device{DeviceID: id, Ed25519Pub: pub}); err != nil {
			t.Fatal(err)
		}
		f := &gatedHelloFrame{makeFrame(SourceRelay, ""), make(chan struct{})}
		x, _ := GenerateX25519Key()
		h := &w.ClientHello{ClientVersion: "conduit-mobile/3.7.0", ProtocolVersion: 3, DeviceId: id, TsMs: time.Now().UnixMilli(), ClientNonce: make([]byte, 24), CipherSuite: 1, ClientX25519EphemeralPub: x.PublicKey().Bytes()}
		h.ClientSignature = ed25519.Sign(priv, BuildHelloClientTranscript(e.hostID.HostID, id, 3, 1, h.ClientX25519EphemeralPub, h.ClientNonce, h.TsMs))
		f.send(t, &w.WireEnvelope{V: 3, Message: &w.WireEnvelope_ClientHello{ClientHello: h}})
		go e.Serve(t.Context(), f)
		if sh := f.receive(t).GetServerHello(); !sh.GetAccepted() || sh.HostInfo != nil || f.limit != 4<<20 {
			t.Fatal(sh)
		}
		if _, err := e.store.RevokeDevice(id, time.Now().UnixMilli()); err != nil {
			t.Fatal(err)
		}
		if disconnect {
			e.DisconnectDevice(id)
		} else {
			close(f.resume)
		}
		select {
		case code := <-f.closed:
			if disconnect && code != 1008 {
				t.Fatal(code)
			}
		case <-time.After(time.Second):
			t.Fatal("handshake stayed open")
		}
		if len(f.out) != 0 {
			t.Fatal("confirmation leaked")
		}
	}
}

func TestUpgradePreservesPairing(t *testing.T) {
	e := testEngine(t)
	pub, _, _ := ed25519.GenerateKey(nil)
	id := store.DeriveID(pub)
	if err := e.store.UpsertDevice(&store.Device{DeviceID: id, Ed25519Pub: pub}); err != nil {
		t.Fatal(err)
	}
	f := makeFrame(SourceLAN, "")
	f.send(t, &w.WireEnvelope{V: 3, Message: &w.WireEnvelope_ClientHello{ClientHello: &w.ClientHello{ProtocolVersion: 3, DeviceId: id, ClientVersion: "conduit-mobile/3.6.1"}}})
	go e.Serve(t.Context(), f)
	hello := f.receive(t).GetServerHello()
	if hello.GetAccepted() || hello.GetError().GetCode() != w.ErrorCode_ERROR_CODE_UPGRADE_REQUIRED || hello.GetMinClientVersion() != MinClientVersion {
		t.Fatal(hello)
	}
	if dev, e := e.store.GetDevice(id); e != nil || dev == nil {
		t.Fatal(dev, e)
	}
}
