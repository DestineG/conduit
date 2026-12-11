package access

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"strings"
	"testing"
	"time"

	conduitwirev1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/proto"
)

type testAppHandler struct {
	hostID     *store.HostIdentity
	receivedCh chan []byte
}

func (h *testAppHandler) HostInfo() *conduitwirev1.HostInfo {
	return &conduitwirev1.HostInfo{
		HostId:          h.hostID.HostID,
		DisplayName:     h.hostID.DisplayName,
		ProtocolVersion: ProtocolVersion,
		HostEpoch:       "ep_test",
	}
}
func (h *testAppHandler) HostEpoch() string                                            { return "ep_test" }
func (h *testAppHandler) CurrentHostRev() uint64                                       { return 7 }
func (h *testAppHandler) OnAuthenticated(conn *Conn, clientEpoch string, rev uint64)   {}
func (h *testAppHandler) OnDisconnect(conn *Conn)                                      {}
func (h *testAppHandler) HandleAppPayload(ctx context.Context, conn *Conn, p []byte) {
	h.receivedCh <- p
	_ = conn.SendAppPayload([]byte("pong:" + string(p)))
}

func TestPairingURIRoundTrip(t *testing.T) {
	ticket := &conduitwirev1.PairingTicket{
		Version:         2,
		HostId:          "host123",
		HostDisplayName: "MyPC",
		HostEd25519Pub:  make([]byte, 32),
		PairingSecret:   make([]byte, 32),
		ExpiresAtMs:     9999999,
	}
	uri, err := EncodePairingURI(ticket)
	if err != nil {
		t.Fatalf("EncodePairingURI: %v", err)
	}
	if !strings.HasPrefix(uri, "conduit://pair?v=1&data=") {
		t.Fatalf("expected v=1 URI prefix (#363 #3), got %q", uri)
	}
	decoded, err := DecodePairingURI(uri)
	if err != nil || decoded.HostId != "host123" || decoded.HostDisplayName != "MyPC" {
		t.Fatalf("DecodePairingURI: %+v, %v", decoded, err)
	}
}

func TestV2ClientHelloRejectedBeforeKeyDerivation(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()
	hid, _ := st.GetOrCreateHostIdentity("TestHost")
	h := &testAppHandler{hostID: hid, receivedCh: make(chan []byte, 4)}
	srv := NewServer(ServerConfig{Addr: "127.0.0.1:0"}, st, hid, h)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	addr, err := srv.Start(ctx)
	if err != nil {
		t.Fatalf("srv.Start: %v", err)
	}

	ws, _, err := websocket.DefaultDialer.Dial("ws://"+addr+"/ws", nil)
	if err != nil {
		t.Fatalf("ws dial: %v", err)
	}
	defer ws.Close()

	// Send a v2 ClientHello (no valid keys needed since rejection happens BEFORE key derivation!).
	hello := &conduitwirev1.WireEnvelope{
		V: 2,
		Message: &conduitwirev1.WireEnvelope_ClientHello{
			ClientHello: &conduitwirev1.ClientHello{
				ProtocolVersion: 2,
				DeviceId:        "unknown-dev",
				TsMs:            time.Now().UnixMilli(),
			},
		},
	}
	raw, _ := proto.Marshal(hello)
	if err := ws.WriteMessage(websocket.BinaryMessage, raw); err != nil {
		t.Fatalf("write v2 hello: %v", err)
	}

	_, respBytes, err := ws.ReadMessage()
	if err != nil {
		t.Fatalf("read server hello: %v", err)
	}
	var respEnv conduitwirev1.WireEnvelope
	if err := proto.Unmarshal(respBytes, &respEnv); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	sh := respEnv.GetServerHello()
	if sh == nil || sh.Accepted {
		t.Fatalf("expected rejected ServerHello, got %+v", sh)
	}
	if sh.Error == nil || sh.Error.Code != conduitwirev1.ErrorCode_ERROR_CODE_UPGRADE_REQUIRED {
		t.Fatalf("expected ERROR_CODE_UPGRADE_REQUIRED, got %+v", sh.Error)
	}
	if !strings.Contains(sh.Error.Message, "网关已升级 v3") {
		t.Fatalf("expected readable Chinese upgrade message, got %q", sh.Error.Message)
	}
}

func TestV3E2EEHandshakeAndAppPayloadRoundTrip(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()
	hid, _ := st.GetOrCreateHostIdentity("TestHost")

	devPub, devPriv, _ := ed25519.GenerateKey(rand.Reader)
	devID := store.DeriveID(devPub)
	_ = st.UpsertDevice(&store.Device{
		DeviceID:     devID,
		DeviceName:   "Pixel",
		Platform:     "android",
		Ed25519Pub:   devPub,
		PairedAtMs:   1000,
		LastSeenAtMs: 1000,
	})

	h := &testAppHandler{hostID: hid, receivedCh: make(chan []byte, 4)}
	srv := NewServer(ServerConfig{Addr: "127.0.0.1:0"}, st, hid, h)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	addr, err := srv.Start(ctx)
	if err != nil {
		t.Fatalf("srv.Start: %v", err)
	}

	ws, _, err := websocket.DefaultDialer.Dial("ws://"+addr+"/ws", nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer ws.Close()

	cliXPriv, _ := GenerateX25519Key()
	cliXPub := cliXPriv.PublicKey().Bytes()
	cliNonce := make([]byte, 24)
	_, _ = rand.Read(cliNonce)
	tsMs := time.Now().UnixMilli()
	suite := conduitwirev1.CipherSuite_CIPHER_SUITE_X25519_CHACHA20_POLY1305

	ct := BuildHelloClientTranscript(hid.HostID, devID, ProtocolVersion, suite, cliXPub, cliNonce, tsMs)
	sig := ed25519.Sign(devPriv, ct)
	hello := &conduitwirev1.WireEnvelope{
		V: ProtocolVersion,
		Message: &conduitwirev1.WireEnvelope_ClientHello{
			ClientHello: &conduitwirev1.ClientHello{
				ProtocolVersion:          ProtocolVersion,
				DeviceId:                 devID,
				ClientVersion:            "3.0.0",
				PreferredEncoding:        conduitwirev1.WireEncoding_WIRE_ENCODING_PROTO_BINARY,
				CipherSuite:              suite,
				ClientX25519EphemeralPub: cliXPub,
				ClientNonce:              cliNonce,
				TsMs:                     tsMs,
				ClientSignature:          sig,
			},
		},
	}
	raw, _ := proto.Marshal(hello)
	_ = ws.WriteMessage(websocket.BinaryMessage, raw)

	_, respRaw, err := ws.ReadMessage()
	if err != nil {
		t.Fatalf("read ServerHello: %v", err)
	}
	var shEnv conduitwirev1.WireEnvelope
	_ = proto.Unmarshal(respRaw, &shEnv)
	sh := shEnv.GetServerHello()
	if sh == nil || !sh.Accepted || sh.HostEpoch != "ep_test" || sh.CurrentHostRev != 7 {
		t.Fatalf("unexpected ServerHello: %+v", sh)
	}

	shared, _ := ComputeX25519Shared(cliXPriv, sh.ServerX25519EphemeralPub)
	stx := BuildHelloServerTranscript(ct, sh.ServerX25519EphemeralPub, sh.ServerNonce)
	c2s, s2c, _ := DeriveSessionKeys(shared, stx)
	cliCipher, _ := NewCipherSession(hid.HostID, devID, c2s, s2c)

	// Send encrypted app_payload (tag 30)
	inner := &conduitwirev1.WireEnvelope{
		V:       ProtocolVersion,
		Message: &conduitwirev1.WireEnvelope_AppPayload{AppPayload: []byte("hello-v3")},
	}
	innerBytes, _ := proto.Marshal(inner)
	ef, _ := cliCipher.Seal(innerBytes)
	outerBytes, _ := proto.Marshal(&conduitwirev1.WireEnvelope{
		V:       ProtocolVersion,
		Message: &conduitwirev1.WireEnvelope_EncryptedFrame{EncryptedFrame: ef},
	})
	_ = ws.WriteMessage(websocket.BinaryMessage, outerBytes)

	_, replyRaw, err := ws.ReadMessage()
	if err != nil {
		t.Fatalf("read encrypted reply: %v", err)
	}
	var replyOuter conduitwirev1.WireEnvelope
	_ = proto.Unmarshal(replyRaw, &replyOuter)
	pt, err := cliCipher.Open(replyOuter.GetEncryptedFrame())
	if err != nil {
		t.Fatalf("decrypt reply: %v", err)
	}
	var replyInner conduitwirev1.WireEnvelope
	_ = proto.Unmarshal(pt, &replyInner)
	if string(replyInner.GetAppPayload()) != "pong:hello-v3" {
		t.Fatalf("expected pong:hello-v3, got %q", string(replyInner.GetAppPayload()))
	}
}

func TestWidgetSecretHMACAndAESGCMRoundTrip(t *testing.T) {
	_, hostPriv, _ := ed25519.GenerateKey(rand.Reader)
	devPub1, _, _ := ed25519.GenerateKey(rand.Reader)
	devPub2, _, _ := ed25519.GenerateKey(rand.Reader)

	s1, err := DeriveWidgetSecret(hostPriv, "dev_1", devPub1)
	if err != nil || len(s1) != 32 {
		t.Fatalf("DeriveWidgetSecret: err=%v len=%d", err, len(s1))
	}
	s1Again, _ := DeriveWidgetSecret(hostPriv, "dev_1", devPub1)
	if string(s1) != string(s1Again) {
		t.Fatalf("DeriveWidgetSecret must be deterministic")
	}
	s2, _ := DeriveWidgetSecret(hostPriv, "dev_2", devPub2)
	if string(s1) == string(s2) {
		t.Fatalf("different devices must derive different widget secrets")
	}

	sig := ComputeWidgetHMAC(s1, "dev_1", "1796950000000", "abcdef0123456789", "25000")
	if len(sig) != 64 || !VerifyWidgetHMAC(s1, "dev_1", "1796950000000", "abcdef0123456789", "25000", sig) {
		t.Fatalf("expected valid HMAC verification")
	}
	if VerifyWidgetHMAC(s1, "dev_1", "1796950000000", "tampered", "25000", sig) {
		t.Fatalf("expected tampered after_digest to fail HMAC")
	}
	if VerifyWidgetHMAC(s2, "dev_1", "1796950000000", "abcdef0123456789", "25000", sig) {
		t.Fatalf("expected wrong secret to fail HMAC")
	}

	plain := []byte(`{"digest":"0123456789abcdef","running_count":1,"sessions":[{"title":"课题"}]}`)
	env, err := EncryptWidgetGCM(s1, plain)
	if err != nil || env.Enc != "aes-256-gcm" || env.Nonce == "" || env.CT == "" {
		t.Fatalf("EncryptWidgetGCM failed: env=%+v err=%v", env, err)
	}
	dec, err := DecryptWidgetGCM(s1, env)
	if err != nil || string(dec) != string(plain) {
		t.Fatalf("DecryptWidgetGCM mismatch: got %q err=%v", string(dec), err)
	}
	if _, err := DecryptWidgetGCM(s2, env); err == nil {
		t.Fatalf("expected DecryptWidgetGCM to fail with wrong secret")
	}
}
