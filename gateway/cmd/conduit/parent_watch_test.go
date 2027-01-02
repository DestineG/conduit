package main

import (
	"context"
	"io"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"
)

func TestShouldWatchSidecarParent(t *testing.T) {
	for _, tc := range []struct {
		address, addr string
		want          bool
	}{
		{"", "", false},
		{" ", "\t", false},
		{"localhost:1234", "", true},
		{"", " localhost:1234 ", true},
	} {
		t.Setenv("ANTIGRAVITY_LS_ADDRESS", tc.address)
		t.Setenv("ANTIGRAVITY_LS_ADDR", tc.addr)
		if got := shouldWatchSidecarParent(); got != tc.want {
			t.Errorf("address=%q addr=%q: got %t, want %t", tc.address, tc.addr, got, tc.want)
		}
	}
}

func TestParentWatchExit(t *testing.T) {
	if os.Getenv("CONDUIT_PARENT_WATCH_HELPER") == "1" {
		_, _ = io.Copy(io.Discard, os.Stdin)
		return
	}
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestParentWatchExit$")
	cmd.Env = append(os.Environ(), "CONDUIT_PARENT_WATCH_HELPER=1")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := watchSidecarParent(ctx, cancel, func() int { return cmd.Process.Pid })
	select {
	case <-ctx.Done():
		t.Error("canceled while helper was alive")
	case <-done:
		t.Error("watcher stopped while helper was alive")
	case <-time.After(550 * time.Millisecond):
	}
	stdin.Close()
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
		if ctx.Err() == nil {
			t.Fatal("watcher returned without canceling")
		}
	case <-time.After(time.Second):
		t.Fatal("watcher did not stop within one second of helper exit")
	}
}

func TestParentWatchCancelFirst(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	done := watchSidecarParent(ctx, cancel, os.Getpid)
	select {
	case <-done:
		cancel()
		t.Fatal("watcher stopped before cancellation")
	default:
	}
	cancel()
	select {
	case <-done: // Closed only after the watcher and its resources have been released.
	case <-time.After(time.Second):
		t.Fatal("watcher did not stop on context cancellation")
	}
}

func TestParentWatchAlreadyOrphaned(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("PID 1 is only a reparenting signal on Unix")
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := watchSidecarParent(ctx, cancel, func() int { return 1 })
	if ctx.Err() == nil {
		t.Fatal("already orphaned sidecar was not canceled immediately")
	}
	<-done
}
