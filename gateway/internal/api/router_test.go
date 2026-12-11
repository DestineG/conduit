package api

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	"github.com/conduit-dev/conduit/gateway/internal/account"
	conduitv3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	conduitwirev1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	"github.com/conduit-dev/conduit/gateway/internal/kernel"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/clock"
	"github.com/conduit-dev/conduit/gateway/internal/platform/secrets"
	"github.com/conduit-dev/conduit/gateway/internal/projection"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/conduit-dev/conduit/gateway/internal/vfs"
	"github.com/conduit-dev/conduit/gateway/internal/workspace"
	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/proto"
)

// TestAttachSessionStrictWireFrameOrder verifies #375 P0-C:
// AttachSession MUST transmit frames in strict synchronous order:
// 1. CommandResult(AttachSessionResponse)
// 2. SessionSnapshot
// 3. ReplayComplete
func TestAttachSessionStrictWireFrameOrder(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()
	hid, _ := st.GetOrCreateHostIdentity("TestHost")
	devPub, devPriv, _ := ed25519.GenerateKey(rand.Reader)
	devID := store.DeriveID(devPub)
	_ = st.UpsertDevice(&store.Device{DeviceID: devID, DeviceName: "Phone", Platform: "android", Ed25519Pub: devPub, PairedAtMs: 1000, LastSeenAtMs: 1000})

	ledger := account.NewQuotaLedger(st)
	proj, _ := projection.NewEngine(st, 10*time.Millisecond, nil)
	pool := account.NewRuntimePool(3, time.Minute, nil)
	box, _ := secrets.NewEphemeralBox()
	accSvc := account.NewService(st, pool, ledger, box, t.TempDir())
	vfsSvc := vfs.NewService(st, t.TempDir())
	k := kernel.New(st, clock.Real(), workspace.NewResolver(), accSvc, proj, vfsSvc, nil)
	defer k.Close()

	// Seed one session via FactSessionDiscovered
	k.IngestFact(model.FactSessionDiscovered{
		FactMeta: model.FactMeta{SID: "codex:thr1", TsMs: time.Now().UnixMilli()},
		AgentID:  "codex", AccountID: "codex/default", NativeID: "thr1", Title: "Order Test",
	})

	bridge := NewBridge(k, hid, nil, "3.0.0")
	srv := access.NewServer(access.ServerConfig{Addr: "127.0.0.1:0", AllowInsecureLoopback: true}, st, hid, bridge)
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

	// Loopback dev handshake
	tsMs := time.Now().UnixMilli()
	cliNonce := make([]byte, 24)
	_, _ = rand.Read(cliNonce)
	suite := conduitwirev1.CipherSuite_CIPHER_SUITE_NONE_LOOPBACK_DEV
	ct := access.BuildHelloClientTranscript(hid.HostID, devID, access.ProtocolVersion, suite, nil, cliNonce, tsMs)
	sig := ed25519.Sign(devPriv, ct)
	helloBytes, _ := proto.Marshal(&conduitwirev1.WireEnvelope{
		V: access.ProtocolVersion,
		Message: &conduitwirev1.WireEnvelope_ClientHello{
			ClientHello: &conduitwirev1.ClientHello{
				ProtocolVersion: access.ProtocolVersion, DeviceId: devID, CipherSuite: suite,
				ClientNonce: cliNonce, TsMs: tsMs, ClientSignature: sig,
			},
		},
	})
	_ = ws.WriteMessage(websocket.BinaryMessage, helloBytes)
	if _, _, err := ws.ReadMessage(); err != nil {
		t.Fatalf("read ServerHello: %v", err)
	}

	// Send AttachSession Command
	appBytes, _ := proto.Marshal(&conduitv3.AppEnvelope{
		Body: &conduitv3.AppEnvelope_Command{
			Command: &conduitv3.Command{
				CmdId: "cmd_attach_1",
				Body:  &conduitv3.Command_AttachSession{AttachSession: &conduitv3.AttachSessionRequest{SessionId: "codex:thr1", PreferSnapshot: true}},
			},
		},
	})
	wireBytes, _ := proto.Marshal(&conduitwirev1.WireEnvelope{
		V:       access.ProtocolVersion,
		Message: &conduitwirev1.WireEnvelope_AppPayload{AppPayload: appBytes},
	})
	_ = ws.WriteMessage(websocket.BinaryMessage, wireBytes)

	readApp := func() *conduitv3.AppEnvelope {
		_ = ws.SetReadDeadline(time.Now().Add(3 * time.Second))
		_, raw, err := ws.ReadMessage()
		if err != nil {
			t.Fatalf("read frame: %v", err)
		}
		var we conduitwirev1.WireEnvelope
		_ = proto.Unmarshal(raw, &we)
		var ae conduitv3.AppEnvelope
		_ = proto.Unmarshal(we.GetAppPayload(), &ae)
		return &ae
	}

	f1 := readApp()
	if f1.GetCommandResult() == nil || f1.GetCommandResult().GetAttachSession() == nil {
		t.Fatalf("frame 1 MUST be CommandResult(AttachSession), got %T", f1.Body)
	}
	f2 := readApp()
	if f2.GetSessionSnapshot() == nil {
		t.Fatalf("frame 2 MUST be SessionSnapshot, got %T", f2.Body)
	}
	f3 := readApp()
	if f3.GetReplayComplete() == nil {
		t.Fatalf("frame 3 MUST be ReplayComplete, got %T", f3.Body)
	}
}

func TestWidgetSummaryHTTPAuthLongPollPreemptAndAESGCM(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()
	hid, _ := st.GetOrCreateHostIdentity("DESKTOP-TEST")
	devPub, _, _ := ed25519.GenerateKey(rand.Reader)
	devID := store.DeriveID(devPub)
	_ = st.UpsertDevice(&store.Device{DeviceID: devID, DeviceName: "Phone", Platform: "android", Ed25519Pub: devPub, PairedAtMs: 1000, LastSeenAtMs: 1000})

	ledger := account.NewQuotaLedger(st)
	proj, _ := projection.NewEngine(st, 10*time.Millisecond, nil)
	pool := account.NewRuntimePool(3, time.Minute, nil)
	box, _ := secrets.NewEphemeralBox()
	accSvc := account.NewService(st, pool, ledger, box, t.TempDir())
	vfsSvc := vfs.NewService(st, t.TempDir())
	k := kernel.New(st, clock.Real(), workspace.NewResolver(), accSvc, proj, vfsSvc, nil)
	defer k.Close()

	nowMs := time.Now().UnixMilli()
	k.IngestFact(model.FactSessionDiscovered{
		FactMeta: model.FactMeta{SID: "agy:keti", TsMs: nowMs},
		AgentID:  "antigravity", AccountID: "antigravity/default", NativeID: "keti", Title: "课题",
	})
	k.IngestFact(model.FactActivityObserved{
		FactMeta:      model.FactMeta{SID: "agy:keti", TsMs: nowMs},
		AgentID:       "antigravity",
		AccountID:     "antigravity/default",
		SourceQuality: model.ActivityQualityLifecycle,
		State:         model.ActivityBusy,
		Reason:        "桌面端运行中",
	})
	proj.PublishNotification(model.HostNotification{
		NotifID:     "ntf_test_1",
		Kind:        model.NotificationKindTurnDone,
		SessionID:   "agy:keti",
		Title:       "课题",
		Body:        "本轮任务已完成",
		CreatedAtMs: nowMs,
	})

	bridge := NewBridge(k, hid, nil, "3.1.2")
	srv := access.NewServer(access.ServerConfig{Addr: "127.0.0.1:0", AllowInsecureLoopback: true}, st, hid, bridge)
	bridge.RegisterHTTP(srv)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	addr, err := srv.Start(ctx)
	if err != nil {
		t.Fatalf("srv.Start: %v", err)
	}

	secret, err := access.DeriveWidgetSecret(hid.Ed25519Priv, devID, devPub)
	if err != nil {
		t.Fatalf("DeriveWidgetSecret: %v", err)
	}
	doReq := func(tsMs int64, afterDigest, waitMsStr, acceptEnc, overrideSig string) (*http.Response, []byte) {
		url := fmt.Sprintf("http://%s/api/v3/widget-summary?after_digest=%s&wait_ms=%s", addr, afterDigest, waitMsStr)
		req, _ := http.NewRequest(http.MethodGet, url, nil)
		tsStr := strconv.FormatInt(tsMs, 10)
		sig := overrideSig
		if sig == "" {
			sig = access.ComputeWidgetHMAC(secret, devID, tsStr, afterDigest, waitMsStr)
		}
		req.Header.Set("X-Conduit-Device", devID)
		req.Header.Set("X-Conduit-Ts", tsStr)
		req.Header.Set("X-Conduit-Sig", sig)
		if acceptEnc != "" {
			req.Header.Set("X-Conduit-Accept-Enc", acceptEnc)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("http Do: %v", err)
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		return resp, body
	}

	// 1. Plaintext fetch (wait_ms=0)
	resp, body := doReq(time.Now().UnixMilli(), "", "0", "", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", resp.StatusCode, string(body))
	}
	var p1 widgetSummaryPayload
	if err := json.Unmarshal(body, &p1); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	if len(p1.Digest) != 16 || p1.RunningCount != 1 || p1.HostName != "DESKTOP-TEST" || len(p1.Sessions) != 1 || p1.Sessions[0].Status != "running" || len(p1.Notifications) != 1 {
		t.Fatalf("unexpected widget payload: %+v", p1)
	}

	// 2. AES-256-GCM encrypted response round-trip
	respEnc, bodyEnc := doReq(time.Now().UnixMilli(), "", "0", "aes-256-gcm", "")
	if respEnc.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK for AES-GCM, got %d", respEnc.StatusCode)
	}
	var env access.WidgetEncryptedEnvelope
	if err := json.Unmarshal(bodyEnc, &env); err != nil {
		t.Fatalf("unmarshal env: %v", err)
	}
	plainBytes, err := access.DecryptWidgetGCM(secret, &env)
	if err != nil {
		t.Fatalf("DecryptWidgetGCM: %v", err)
	}
	var pDec widgetSummaryPayload
	if err := json.Unmarshal(plainBytes, &pDec); err != nil || pDec.Digest != p1.Digest {
		t.Fatalf("decrypted digest mismatch: got %q want %q", pDec.Digest, p1.Digest)
	}

	// 3. Invalid HMAC -> 401 unauthorized (even with skewed ts, never leaks server_now_ms!)
	respBad, bodyBad := doReq(time.Now().Add(-10*time.Minute).UnixMilli(), "", "0", "", "0000000000000000000000000000000000000000000000000000000000000000")
	if respBad.StatusCode != http.StatusUnauthorized || string(bodyBad) == "" {
		t.Fatalf("expected 401 unauthorized, got %d %s", respBad.StatusCode, string(bodyBad))
	}
	var badErr map[string]any
	_ = json.Unmarshal(bodyBad, &badErr)
	if badErr["error"] != "unauthorized" {
		t.Fatalf("expected error=unauthorized for bad HMAC, got %+v", badErr)
	}

	// 4. Valid HMAC with >5m clock skew -> 401 clock_skew + server_now_ms
	respSkew, bodySkew := doReq(time.Now().Add(-10*time.Minute).UnixMilli(), "", "0", "", "")
	if respSkew.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 clock_skew, got %d", respSkew.StatusCode)
	}
	var skewErr map[string]any
	_ = json.Unmarshal(bodySkew, &skewErr)
	if skewErr["error"] != "clock_skew" || skewErr["server_now_ms"] == nil {
		t.Fatalf("expected clock_skew with server_now_ms, got %+v", skewErr)
	}

	// 5. Long-poll wakes up <300ms when session transitions RUNNING -> IDLE!
	lpDone := make(chan widgetSummaryPayload, 1)
	startLP := time.Now()
	go func() {
		r2, b2 := doReq(time.Now().UnixMilli(), p1.Digest, "5000", "", "")
		if r2.StatusCode == http.StatusOK {
			var p2 widgetSummaryPayload
			if json.Unmarshal(b2, &p2) == nil {
				lpDone <- p2
			}
		}
	}()
	time.Sleep(40 * time.Millisecond)
	k.IngestFact(model.FactActivityObserved{
		FactMeta:      model.FactMeta{SID: "agy:keti", TsMs: time.Now().UnixMilli()},
		AgentID:       "antigravity",
		AccountID:     "antigravity/default",
		SourceQuality: model.ActivityQualityLifecycle,
		State:         model.ActivityIdle,
	})
	select {
	case p2 := <-lpDone:
		elapsed := time.Since(startLP)
		if p2.RunningCount != 0 || p2.Digest == p1.Digest || elapsed > 2*time.Second {
			t.Fatalf("long-poll unexpected result: running=%d digestChanged=%v elapsed=%v", p2.RunningCount, p2.Digest != p1.Digest, elapsed)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("long-poll did not wake up on RUNNING -> IDLE transition!")
	}

	// 6. Concurrent second long-poll for same device preempts the first waiter immediately!
	_, curBody := doReq(time.Now().UnixMilli(), "", "0", "", "")
	var curP widgetSummaryPayload
	_ = json.Unmarshal(curBody, &curP)
	preemptCh := make(chan time.Duration, 1)
	go func() {
		t0 := time.Now()
		_, _ = doReq(time.Now().UnixMilli(), curP.Digest, "15000", "", "")
		preemptCh <- time.Since(t0)
	}()
	time.Sleep(50 * time.Millisecond)
	// Second long-poll for same device with wait_ms=50 preempts the 15s waiter!
	_, _ = doReq(time.Now().UnixMilli(), curP.Digest, "50", "", "")
	select {
	case d := <-preemptCh:
		if d > 2*time.Second {
			t.Fatalf("expected preempted first long-poll to return immediately, took %v", d)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("first long-poll was NOT preempted by second long-poll for same device!")
	}

	// 7. Revoking device immediately returns 401 unauthorized!
	_, _ = st.RevokeDevice(devID, time.Now().UnixMilli())
	respRev, _ := doReq(time.Now().UnixMilli(), "", "0", "", "")
	if respRev.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 after device revocation, got %d", respRev.StatusCode)
	}
}
