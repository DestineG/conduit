package server

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	p "github.com/conduit-dev/conduit/gateway/internal/relay/protocol"
	"github.com/gorilla/websocket"
)

func transfer(t *testing.T, src, dst *websocket.Conn, seq byte) {
	t.Helper()
	frame := []byte{0, 255, seq}
	src.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if err := src.WriteMessage(websocket.BinaryMessage, frame); err != nil {
		t.Fatal(err)
	}
	dst.SetReadDeadline(time.Now().Add(2 * time.Second))
	typ, got, err := dst.ReadMessage()
	if err != nil || typ != websocket.BinaryMessage || !bytes.Equal(got, frame) {
		t.Fatalf("frame %d: type %d payload %x error %v", seq, typ, got, err)
	}
}

func TestReloadHostsLive(t *testing.T) {
	a := setup(t)
	b := newDesktop(t)
	// Model a separate desktop behind the trusted proxy with its own admission budget.
	b.srv, b.base, b.ip = a.srv, a.base, "192.0.2.2"
	a.register()
	ac, ad, _ := a.bridge()
	transfer(t, ac, ad, 1)
	if err := a.srv.ReloadHosts(a.entry() + "," + b.entry()); err != nil {
		t.Fatal(err)
	}
	transfer(t, ad, ac, 2)
	b.register()
	bc, bd, _ := b.bridge()
	transfer(t, bc, bd, 3)
	transfer(t, ac, ad, 4)
	pending := a.client()
	open := a.read(a.ctrl, "open_data")

	if err := a.srv.ReloadHosts(b.entry()); err != nil {
		t.Fatal(err)
	}
	a.closed(a.ctrl)
	a.closed(ac)
	a.closed(ad)
	a.fail(pending, "denied")
	a.fail(a.data(open), "denied")
	c, auth := a.hostAuth()
	if err := p.Write(c, auth); err != nil {
		t.Fatal(err)
	}
	a.fail(c, "denied")
	a.srv.mu.Lock()
	_, routed := a.srv.routes[a.d.RouteID]
	a.srv.mu.Unlock()
	if routed {
		t.Fatal("revoked route still registered")
	}
	transfer(t, bd, bc, 5)
	b.bridge() // Original control and route still serve new clients.
	transfer(t, bc, bd, 6)
}

func writeHosts(t *testing.T, path, raw string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestReloadHostsFilePreservesLastGood(t *testing.T) {
	a, b := newDesktop(t), newDesktop(t)
	path := filepath.Join(t.TempDir(), "hosts.txt")
	writeHosts(t, path, a.entry())
	a.start(Config{Domain: domain, HostsFile: path})
	a.register()
	c, d, _ := a.bridge()
	for i, bad := range []string{"syntax", a.id + ":bad", a.entry() + "," + a.entry()} {
		writeHosts(t, path, b.entry()+"\n"+bad)
		err := a.srv.ReloadHostsFile()
		if err == nil || strings.Contains(err.Error(), b.entry()) || strings.Contains(err.Error(), a.id) {
			t.Fatalf("expected redacted error, got %v", err)
		}
		if a.srv.HostCount() != 1 || a.srv.keys[a.id] == nil {
			t.Fatal("partial list applied")
		}
		transfer(t, c, d, byte(i))
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := a.srv.ReloadHostsFile(); err == nil {
		t.Fatal("missing file accepted")
	}
	transfer(t, d, c, 4)
	a.bridge()
	writeHosts(t, path, "")
	if err := a.srv.ReloadHostsFile(); err != nil {
		t.Fatal(err)
	}
	a.closed(a.ctrl)
	a.closed(c)
	a.closed(d)
}

func TestHostsSources(t *testing.T) {
	a, b, c := newDesktop(t), newDesktop(t), newDesktop(t)
	path := filepath.Join(t.TempDir(), "hosts.txt")
	for _, cfg := range []Config{{Domain: domain}, {Domain: domain, Hosts: " # empty "}, {Domain: domain, Hosts: a.entry(), HostsFile: path}} {
		if _, err := New(cfg); err == nil {
			t.Fatal("accepted missing source")
		}
	}
	cfg := Config{Domain: domain, HostsFile: path}
	writeHosts(t, path, "")
	s, err := New(cfg)
	if err != nil || s.HostCount() != 0 {
		t.Fatalf("empty file: %v", err)
	}
	cfg.Hosts = a.entry()
	for _, raw := range []string{a.entry(), b.entry() + "\n" + b.entry(), b.entry() + ",", "bad", b.id + a.entry()[len(a.id):]} {
		writeHosts(t, path, raw)
		if _, err := New(cfg); err == nil {
			t.Fatal("accepted invalid or duplicate host at startup")
		}
	}
	writeHosts(t, path, "  # friends\r\n\n  "+b.entry()+" , "+c.entry()+"  \r\n")
	s, err = New(cfg)
	if err != nil || s.HostCount() != 3 {
		t.Fatalf("combined allowlist: %v", err)
	}
	if changed, err := s.PollHostsFile(); err != nil || changed {
		t.Fatal("unchanged file", err)
	}
	writeHosts(t, path, a.entry())
	if _, err := s.PollHostsFile(); err == nil || s.HostCount() != 3 {
		t.Fatal("duplicate static host")
	}
	writeHosts(t, path, b.entry())
	if changed, err := s.PollHostsFile(); err != nil || !changed || s.HostCount() != 2 || s.keys[a.id] == nil {
		t.Fatal("static host lost", err)
	}
	// An atomic replacement of equal length must be detected on the next poll.
	writeHosts(t, path+".new", c.entry())
	if err := os.Rename(path+".new", path); err != nil {
		t.Fatal(err)
	}
	if changed, err := s.PollHostsFile(); err != nil || !changed || s.keys[c.id] == nil || s.keys[b.id] != nil {
		t.Fatal("missed replacement", err)
	}
}
