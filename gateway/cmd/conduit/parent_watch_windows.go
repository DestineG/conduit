//go:build windows

package main

import (
	"context"
	"log"

	"golang.org/x/sys/windows"
)

func watchSidecarParent(ctx context.Context, cancel context.CancelFunc, getppid func() int) <-chan struct{} {
	done := make(chan struct{})
	pid := getppid()
	parent, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		switch err {
		case windows.ERROR_INVALID_PARAMETER:
			log.Printf("sidecar parent PID %d already exited before watch started; shutting down gracefully", pid)
			cancel()
		case windows.ERROR_ACCESS_DENIED:
			log.Printf("warning: access denied watching sidecar parent PID %d; continuing without watchdog", pid)
		default:
			log.Printf("warning: cannot watch sidecar parent PID %d: %v", pid, err)
		}
		close(done)
		return done
	}
	stopEvent, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		windows.CloseHandle(parent)
		log.Printf("warning: cannot create sidecar parent watch event: %v", err)
		close(done)
		return done
	}
	go func() {
		defer close(done)
		defer windows.CloseHandle(parent)
		defer windows.CloseHandle(stopEvent)
		signaled := make(chan struct{})
		stop := context.AfterFunc(ctx, func() {
			defer close(signaled)
			if err := windows.SetEvent(stopEvent); err != nil {
				log.Printf("warning: cannot signal sidecar parent watch event: %v", err)
			}
		})
		event, err := windows.WaitForMultipleObjects([]windows.Handle{parent, stopEvent}, false, windows.INFINITE)
		// If both handles signaled, join SetEvent before closing its handle.
		if !stop() {
			<-signaled
		}
		if err != nil {
			log.Printf("warning: waiting for sidecar parent PID %d: %v", pid, err)
		} else if event == windows.WAIT_OBJECT_0 && ctx.Err() == nil {
			log.Printf("sidecar parent PID %d exited; shutting down gracefully", pid)
			cancel()
		}
	}()
	return done
}
