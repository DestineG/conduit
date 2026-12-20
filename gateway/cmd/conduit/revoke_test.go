package main

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	w "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/proto"
)

func TestRejectAmbiguousDBLock(t *testing.T) {
	t.Chdir(t.TempDir())
	_, release, err := lockDB("foo.db")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	for _, path := range []string{"foo.db?mode=ro", "foo.db#alias", "file:foo.db"} {
		if _, err := canonicalDBPath(path); err == nil {
			t.Fatalf("accepted %q", path)
		}
		if _, unlock, err := lockDB(path); err == nil {
			unlock()
			t.Fatalf("acquired second lock via %q", path)
		}
	}
}

func TestRejectAmbiguousResolvedDBPath(t *testing.T) {
	dir := t.TempDir()
	target, link := filepath.Join(dir, "db#alias"), filepath.Join(dir, "db")
	if err := os.WriteFile(target, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skip(err)
	}
	if _, err := canonicalDBPath(link); err == nil {
		t.Fatal("accepted ambiguous symlink target")
	}
}

func TestLiveRevoke(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "gateway.db")
	st, err := store.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	h, _ := st.GetOrCreateHostIdentity("test")
	pub, priv, _ := ed25519.GenerateKey(nil)
	id := store.DeriveID(pub)
	if err := st.UpsertDevice(&store.Device{DeviceID: id, Ed25519Pub: pub}); err != nil {
		t.Fatal(err)
	}
	s := access.NewServer(access.ServerConfig{Addr: "127.0.0.1:0", AllowInsecureLoopback: true}, st, h, nil)
	mux := http.NewServeMux()
	registerAdminHTTP(mux, s, "", st, h, nil, nil, "admin", nil, time.Minute)
	addr, err := s.Start(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Shutdown(context.Background())
	ws, _, err := websocket.DefaultDialer.Dial("ws://"+addr+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	ts := time.Now().UnixMilli()
	sig := ed25519.Sign(priv, access.BuildHelloClientTranscript(h.HostID, id, 3, 2, nil, nil, ts))
	raw, _ := proto.Marshal(&w.WireEnvelope{V: 3, Message: &w.WireEnvelope_ClientHello{ClientHello: &w.ClientHello{ClientVersion: "conduit-mobile/3.7.0", ProtocolVersion: 3, CipherSuite: 2, TsMs: ts, DeviceId: id, ClientSignature: sig}}})
	if err := ws.WriteMessage(websocket.BinaryMessage, raw); err != nil {
		t.Fatal(err)
	}
	ws.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, _, err = ws.ReadMessage(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for s.ActiveConnections() != 1 {
		if time.Now().After(deadline) {
			t.Fatal("not registered")
		}
		time.Sleep(time.Millisecond)
	}
	admin := httptest.NewServer(mux)
	defer admin.Close()
	addr = admin.Listener.Addr().String()
	path := filepath.Join(dir, "runtime.json")
	canonical, err := canonicalDBPath(db)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ = json.Marshal(runtimeConfig{DBPath: canonical, HostID: "wrong", Addr: addr, AdminToken: "admin"})
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"-data-dir", dir, "-db", db}
	if runStatus(args) == nil || runPair(args) == nil || runDevices(append(args, "-revoke", id)) == nil {
		t.Fatal("accepted wrong host identity")
	}
	// Serve with a separate data directory. The devices command only knows -db.
	dataDir := t.TempDir()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	_, release, err := lockDB(db)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if release != nil {
			release()
		}
	}()
	for _, token := range []string{"bad", "admin"} {
		cfg := runtimeConfig{DBPath: canonical, HostID: h.HostID, Addr: addr, AdminToken: token, PID: os.Getpid()}
		cleanup, err := publishRuntime(dataDir, cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer cleanup()
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("unexpected legacy runtime beside database")
		}
		if token == "admin" {
			if err := runStatus([]string{"-db", db}); err != nil {
				t.Fatal(err)
			}
			if err := runDevices([]string{"-data-dir", dataDir, "-db", filepath.Join(dir, "other.db"), "-revoke", id}); err == nil {
				t.Fatal("accepted wrong database")
			}
			if s.ActiveConnections() != 1 {
				t.Fatal("wrong daemon received revoke")
			}
		}
		err = runDevices([]string{"-db", db, "-revoke", id})
		if token == "bad" {
			if err == nil {
				t.Fatal("bypassed live daemon")
			}
			if devices, e := st.ListActiveDevices(t.Context()); e != nil || len(devices) != 1 || s.ActiveConnections() != 1 {
				t.Fatal("failed revoke mutated device", e)
			}
		} else if err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err = ws.ReadMessage(); !websocket.IsCloseError(err, 1008) {
		t.Fatal(err)
	}
	if devs, err := st.ListActiveDevices(t.Context()); err != nil || len(devs) != 0 || s.ActiveConnections() != 0 {
		t.Fatal(devs, err)
	}

	admin.Close()
	if err := s.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, offline, err := revokeLive(path, db, id); err == nil || offline {
		t.Fatal("refused connection with live PID allowed offline revoke")
	}
	release()
	release = nil
	cleanup, err := publishRuntime(dataDir, runtimeConfig{DBPath: canonical, HostID: h.HostID, Addr: addr, AdminToken: "stale"})
	if err != nil {
		t.Fatal(err)
	}
	if _, offline, err := revokeLive(path, db, id); err != nil || !offline {
		t.Fatal(offline, err)
	}
	if _, err := os.Stat(canonical + ".runtime.json"); !os.IsNotExist(err) {
		t.Fatal("stale locator remains")
	}
	cleanup()
	if _, err := os.Stat(filepath.Join(dataDir, "runtime.json")); !os.IsNotExist(err) {
		t.Fatal("legacy locator remains")
	}
}

func TestRuntimeCleanup(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(t.TempDir(), "gateway.db")
	paths := []string{db + ".runtime.json", filepath.Join(dir, "runtime.json")}
	publish := func(token string) func() {
		cleanup, err := publishRuntime(dir, runtimeConfig{DBPath: db, PID: os.Getpid(), AdminToken: token})
		if err != nil {
			t.Fatal(err)
		}
		return cleanup
	}
	first := publish("first")
	second := publish("second")
	first()
	for _, path := range paths {
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
	second()
	for _, path := range paths {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("locator remains", path)
		}
	}
}

func TestDatabaseOwnershipDuringStartup(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "profile", "gateway.db")
	id := "test-device"
	args := []string{"-data-dir", dir, "-db", db, "-revoke", id}
	t.Run("before publication", func(t *testing.T) {
		canonical, release, err := lockDB(db)
		if err != nil {
			t.Fatal(err)
		}
		defer release()
		if _, err := os.Stat(canonical + ".serve.lock"); err != nil {
			t.Fatal(err)
		}
		if err := runServe([]string{"-db", canonical, "-data-dir", t.TempDir(), "-addr", "invalid"}); err == nil || !strings.Contains(err.Error(), "cannot lock database") {
			t.Fatalf("second serve: %v", err)
		}
		if _, err := os.Stat(db); !os.IsNotExist(err) {
			t.Fatal("second serve opened database", err)
		}
		st, err := store.Open(db)
		if err != nil {
			t.Fatal(err)
		}
		defer st.Close()
		if err := st.UpsertDevice(&store.Device{DeviceID: id, Ed25519Pub: make([]byte, ed25519.PublicKeySize)}); err != nil {
			t.Fatal(err)
		}
		if err := runDevices(args); err == nil || !strings.Contains(err.Error(), "cannot lock database") {
			t.Fatalf("revoke while starting: %v", err)
		}
		if devices, err := store.ReadDevices(canonical); err != nil || len(devices) != 1 || devices[0].RevokedAtMs != 0 {
			t.Fatal(devices, err)
		}
	})
	canonical, err := canonicalDBPath(db)
	if err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(dir, "runtime.json")
	for _, locator := range runtimePaths(legacy, canonical) {
		if err := os.WriteFile(locator, []byte("{}"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := revokeOffline(legacy, db, id); err == nil {
			t.Fatalf("ignored new locator %s", locator)
		}
		if err := os.Remove(locator); err != nil {
			t.Fatal(err)
		}
	}
	if devices, err := store.ReadDevices(canonical); err != nil || len(devices) != 1 || devices[0].RevokedAtMs != 0 {
		t.Fatal(devices, err)
	}
	if err := runDevices(args); err != nil {
		t.Fatal(err)
	}
	if devices, err := store.ReadDevices(canonical); err != nil || len(devices) != 1 || devices[0].RevokedAtMs == 0 {
		t.Fatal(devices, err)
	}
	_, release, err := lockDB(db)
	if err != nil {
		t.Fatal("offline revoke retained ownership", err)
	}
	release()
}
