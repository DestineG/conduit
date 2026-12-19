package main

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	w "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/proto"
)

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
	registerAdminHTTP(s, st, h, nil, nil, "admin", nil, time.Minute)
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
	raw, _ := proto.Marshal(&w.WireEnvelope{V: 3, Message: &w.WireEnvelope_ClientHello{ClientHello: &w.ClientHello{ProtocolVersion: 3, CipherSuite: 2, TsMs: ts, DeviceId: id, ClientSignature: sig}}})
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
	for _, token := range []string{"bad", "admin"} {
		raw, _ = json.Marshal(runtimeConfig{DBPath: canonical, HostID: h.HostID, Addr: addr, AdminToken: token})
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
		if token == "admin" {
			if err := runDevices([]string{"-data-dir", dir, "-db", filepath.Join(dir, "other.db"), "-revoke", id}); err == nil {
				t.Fatal("accepted wrong database")
			}
			if s.ActiveConnections() != 1 {
				t.Fatal("wrong daemon received revoke")
			}
		}
		ok, offline, err := revokeLive(path, db, id)
		if offline || ok != (token == "admin") || (err == nil) != ok {
			t.Fatal(ok, offline, err)
		}
	}
	if _, _, err = ws.ReadMessage(); !websocket.IsCloseError(err, 1008) {
		t.Fatal(err)
	}
	if devs, err := st.ListActiveDevices(t.Context()); err != nil || len(devs) != 0 || s.ActiveConnections() != 0 {
		t.Fatal(devs, err)
	}

	if err := s.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, offline, err := revokeLive(path, db, id); err != nil || !offline {
		t.Fatal(offline, err)
	}
}
