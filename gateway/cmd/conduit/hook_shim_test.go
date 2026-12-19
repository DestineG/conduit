package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestHookShimProfileAndHeaders(t *testing.T) {
	dir := t.TempDir()
	db, err := canonicalDBPath(filepath.Join(t.TempDir(), "custom.db"))
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"-data-dir", dir, "-db", db}
	if err := forwardHook(args, strings.NewReader("{}"), io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := runRelayInfo(append(args, "-init")); err != nil {
		t.Fatal(err)
	}
	id, err := store.ReadHostID(db)
	if err != nil {
		t.Fatal(err)
	}
	type capture struct {
		header http.Header
		size   int
	}
	received := make(chan capture, 5)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if status, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/")); err == nil {
			http.Error(w, "plain-text error", status)
			return
		}
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "/", 307)
			return
		}
		b, _ := io.ReadAll(r.Body)
		received <- capture{r.Header, len(b)}
		io.WriteString(w, "decision")
	}))
	defer server.Close()
	cfg := runtimeConfig{PID: os.Getpid(), DBPath: db, HostID: id, Addr: server.Listener.Addr().String(), AdminToken: "admin", HookURL: server.URL, HookToken: "legacy", Hooks: map[string]hookEndpointConfig{"other": {URL: server.URL, Token: "other"}}}
	publish := func() {
		cleanup, err := publishRuntime(dir, cfg)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(cleanup)
	}
	publish()
	for _, tc := range []struct {
		opt          []string
		event, token string
		ms           int64
	}{
		{nil, "Stop", "legacy", 1500},
		{nil, "PreToolUse", "legacy", 85000},
		{[]string{"--adapter", "other", "--timeout", "2s"}, "PreToolUse", "other", 2000},
		{[]string{"--timeout", "1h"}, "Stop", "legacy", 600000},
	} {
		flags := append(args, "--event", tc.event)
		var out bytes.Buffer
		start := time.Now().UnixMilli()
		if err := forwardHook(append(flags, tc.opt...), bytes.NewReader(make([]byte, access.MaxHookPayloadBytes)), &out); err != nil || out.String() != "decision" {
			t.Fatal(err, out.String())
		}
		got := <-received
		deadline, _ := strconv.ParseInt(got.header.Get(driver.HookDeadlineHeader), 10, 64)
		if got.size != access.MaxHookPayloadBytes || got.header.Get(driver.HookEventHeader) != tc.event || got.header.Get("X-Conduit-Hook-Token") != tc.token || deadline < start+tc.ms || deadline > time.Now().UnixMilli()+tc.ms {
			t.Fatal(got)
		}
	}
	if err := forwardHook(args, bytes.NewReader(make([]byte, access.MaxHookPayloadBytes+1)), io.Discard); err == nil {
		t.Fatal("oversize accepted")
	}
	for _, status := range []string{"413", "500"} {
		cfg.HookURL = server.URL + "/" + status
		publish()
		var out bytes.Buffer
		if err := forwardHook(args, strings.NewReader("{}"), &out); err == nil || !strings.Contains(err.Error(), status) || out.Len() != 0 {
			t.Fatalf("HTTP %s: err=%v stdout=%q", status, err, out.String())
		}
	}
	for _, target := range []string{"http://192.0.2.10/hook", "https://127.0.0.1/hook", server.URL + "/redirect"} {
		cfg.HookURL = target
		publish()
		if err := forwardHook(args, strings.NewReader("{}"), io.Discard); err == nil {
			t.Fatal("accepted", target)
		}
	}
	if len(received) != 0 {
		t.Fatal("unexpected request")
	}
}

func TestIsConnRefused(t *testing.T) {
	for code, want := range map[syscall.Errno]bool{syscall.ECONNREFUSED: true, 10061: runtime.GOOS == "windows", syscall.EACCES: false} {
		if isConnRefused(fmt.Errorf("dial: %w", code)) != want {
			t.Error(code)
		}
	}
}
