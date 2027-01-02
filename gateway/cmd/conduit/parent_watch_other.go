//go:build !windows

package main

import (
	"context"
	"log"
	"syscall"
	"time"
)

func watchSidecarParent(ctx context.Context, cancel context.CancelFunc, getppid func() int) <-chan struct{} {
	done := make(chan struct{})
	pid := getppid()
	if pid <= 1 {
		log.Printf("sidecar already orphaned (parent PID %d); shutting down gracefully", pid)
		cancel()
		close(done)
		return done
	}
	go func() {
		defer close(done)
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if getppid() != pid || syscall.Kill(pid, 0) == syscall.ESRCH {
					log.Printf("sidecar parent PID %d exited; shutting down gracefully", pid)
					cancel()
					return
				}
			}
		}
	}()
	return done
}
