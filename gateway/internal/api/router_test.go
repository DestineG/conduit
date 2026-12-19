package api

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"os"
	"path/filepath"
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

func TestUploadBlobChunkRejectsChildBeforeWriting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	proj, err := projection.NewEngine(st, time.Millisecond, nil)
	if err != nil {
		t.Fatal(err)
	}
	pool := account.NewRuntimePool(1, time.Minute, nil)
	box, _ := secrets.NewEphemeralBox()
	acc := account.NewService(st, pool, account.NewQuotaLedger(st), box, dir)
	k := kernel.New(st, nil, nil, acc, proj, vfs.NewService(st, dir), nil)
	defer k.Close()
	bridge := NewBridge(k, nil, nil, "")
	upload := func(sid string) *conduitv3.CommandResult {
		return (&commandAttempt{Bridge: bridge}).serviceCommand(context.Background(), nil, &conduitv3.Command{
			Body: &conduitv3.Command_UploadBlobChunk{UploadBlobChunk: &conduitv3.UploadBlobChunkRequest{
				SessionId: sid, Filename: "note.txt", TotalSizeBytes: 2, Data: []byte("ok"), IsLast: true,
			}},
		})
	}
	k.IngestFact(model.FactSessionDiscovered{
		FactMeta: model.FactMeta{SID: "inv:child"}, AgentID: "inv", AccountID: "inv/acc1",
		NativeID: "child", Kind: model.SessionKindSubagent,
	})
	for sid, want := range map[string]model.ErrorCode{"inv:child": model.ErrorCodeForbidden, "inv:missing": model.ErrorCodeNotFound} {
		if res := upload(sid); res.Ok || model.ErrorCode(res.Error.GetCode()) != want {
			t.Fatalf("upload to %s: got %v, want %v", sid, res, want)
		}
	}
	if files, err := os.ReadDir(k.VFS().InboxDir()); (err != nil && !os.IsNotExist(err)) || len(files) != 0 {
		t.Fatalf("unexpected inbox contents: %v, %v", files, err)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM blob_files").Scan(&count); err != nil || count != 0 {
		t.Fatalf("unexpected blob bindings: %d, %v", count, err)
	}
	k.IngestFact(model.FactSessionDiscovered{
		FactMeta: model.FactMeta{SID: "inv:user"}, AgentID: "inv", AccountID: "inv/acc1",
		NativeID: "user", Kind: model.SessionKindUser,
	})
	if res := upload("inv:user"); !res.Ok || !res.GetUploadBlobChunk().GetCompleted() {
		t.Fatalf("writable session upload failed: %v", res)
	}
}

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
