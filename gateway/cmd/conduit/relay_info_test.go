package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestRelayInfoReadOnlyAndInit(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(t.TempDir(), "host.db")
	args := []string{"-data-dir", dir, "-db", db}
	if err := runRelayInfo(args); err == nil || !strings.Contains(err.Error(), "-init") {
		t.Fatal(err)
	}
	for _, path := range []string{db, db + ".serve.lock", filepath.Join(dir, "gateway.db")} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal(path, err)
		}
	}
	if err := runRelayInfo(append(args, "-init")); err != nil {
		t.Fatal(err)
	}
	id, err := store.ReadHostIdentity(db)
	if err != nil || id.HostID == "" || len(id.Ed25519Pub) == 0 || len(id.Ed25519Priv) != 0 {
		t.Fatal("expected public identity", err)
	}
	_, unlock, err := lockDB(db)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	if err := runRelayInfo(args); err != nil {
		t.Fatal(err)
	}
	if err := runRelayInfo(append(args, "-init")); err == nil {
		t.Fatal("init ignored lock")
	}
	if _, err := store.ReadHostIdentity(db + "?mode=rwc"); err == nil {
		t.Fatal("accepted DSN")
	}
}
