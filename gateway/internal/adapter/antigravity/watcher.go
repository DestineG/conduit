package antigravity

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/fsnotify/fsnotify"
)

const (
	watchPollInterval    = 500 * time.Millisecond
	watchKeepAliveWindow = 60 * time.Second
	reconcileInterval    = 2 * time.Second
)

type activeWatch struct {
	sessionID      string
	transcriptPath string
	attached       bool
	keepAliveUntil time.Time
	stopCh         chan struct{}
	stopOnce       sync.Once
}

func (w *activeWatch) stop() {
	w.stopOnce.Do(func() {
		close(w.stopCh)
	})
}

func (a *Adapter) ensureActiveWatch(sessionID, transcriptPath string, attached bool, keepAlive time.Duration) {
	if transcriptPath == "" {
		return
	}
	now := time.Now()

	a.mu.Lock()
	w, exists := a.watches[sessionID]
	if exists {
		if attached {
			w.attached = true
		}
		if keepAlive > 0 {
			until := now.Add(keepAlive)
			if until.After(w.keepAliveUntil) {
				w.keepAliveUntil = until
			}
		}
		a.mu.Unlock()
		return
	}

	w = &activeWatch{
		sessionID:      sessionID,
		transcriptPath: transcriptPath,
		attached:       attached,
		stopCh:         make(chan struct{}),
	}
	if keepAlive > 0 {
		w.keepAliveUntil = now.Add(keepAlive)
	}
	a.watches[sessionID] = w
	a.mu.Unlock()

	go a.runActiveWatch(w)
}

func (a *Adapter) runActiveWatch(w *activeWatch) {
	defer func() {
		a.mu.Lock()
		if cur, ok := a.watches[w.sessionID]; ok && cur == w {
			delete(a.watches, w.sessionID)
		}
		a.mu.Unlock()
	}()

	var fsw *fsnotify.Watcher
	if watcher, err := fsnotify.NewWatcher(); err == nil {
		dir := filepath.Dir(w.transcriptPath)
		if err := watcher.Add(dir); err == nil {
			fsw = watcher
			defer fsw.Close()
		} else {
			_ = watcher.Close()
		}
	}

	ticker := time.NewTicker(watchPollInterval)
	defer ticker.Stop()

	lastReconcile := time.Time{}

	reconcileRunState := func(forceIdleIfNoChildren bool) {
		a.reconcileSessionNow(w.sessionID, w.transcriptPath, forceIdleIfNoChildren)
	}

	checkAndSync := func() {
		a.mu.Lock()
		tailer := a.tailers[w.sessionID]
		meta := a.metas[w.sessionID]
		hydrated := meta != nil && meta.hydrated
		a.mu.Unlock()

		info, err := os.Stat(w.transcriptPath)
		if err != nil || info.IsDir() {
			return
		}
		if !hydrated {
			_ = a.HydrateSession(context.Background(), w.sessionID)
			return
		}
		var lastOffset int64
		if tailer != nil {
			lastOffset = tailer.CurrentOffset()
		}
		if info.Size() != lastOffset {
			sawDoneFinal := a.syncTranscript(w.sessionID, w.transcriptPath)
			if sawDoneFinal {
				lastReconcile = time.Now()
				reconcileRunState(true)
			}
		}
	}

	var fsEvents <-chan fsnotify.Event
	var fsErrors <-chan error
	if fsw != nil {
		fsEvents = fsw.Events
		fsErrors = fsw.Errors
	}

	// Immediately catch up before entering the select loop to eliminate any 500ms initial blind spot.
	checkAndSync()

	for {
		select {
		case <-w.stopCh:
			return
		case ev, ok := <-fsEvents:
			if !ok {
				fsEvents = nil
				continue
			}
			// Windows-safe case-insensitive path comparison.
			if strings.EqualFold(filepath.Clean(ev.Name), filepath.Clean(w.transcriptPath)) {
				checkAndSync()
			}
		case _, ok := <-fsErrors:
			// Drain fsnotify error channel so the watcher never blocks.
			if !ok {
				fsErrors = nil
			}
		case <-ticker.C:
			checkAndSync()

			a.mu.Lock()
			stillAttached := w.attached
			keepAlive := time.Now().Before(w.keepAliveUntil)
			sess := a.sessions[w.sessionID]
			running := sess != nil && sess.GetActivity().GetStatus() == conduitv2.SessionStatus_SESSION_STATUS_RUNNING
			a.mu.Unlock()

			if running && time.Since(lastReconcile) >= reconcileInterval {
				lastReconcile = time.Now()
				reconcileRunState(false)
			}

			if !stillAttached && !keepAlive && !running {
				return
			}
		}
	}
}

func (a *Adapter) reconcileSessionNow(sessionID, transcriptPath string, forceIdleIfNoChildren bool) {
	if !a.sidecar.HasLS() || a.sink == nil {
		return
	}
	a.mu.Lock()
	sess := a.sessions[sessionID]
	meta := a.metas[sessionID]
	if transcriptPath == "" {
		transcriptPath = a.transcriptPaths[sessionID]
	}
	if sess == nil || sess.NativeId == "" {
		a.mu.Unlock()
		return
	}
	if meta != nil && meta.statusPriority >= statusPrioApproval {
		a.mu.Unlock()
		return
	}
	nativeID := sess.NativeId
	curStatus := sess.GetActivity().GetStatus()
	recentSend := meta != nil && !meta.lastSendTurnAt.IsZero() && time.Since(meta.lastSendTurnAt) < 4*time.Second
	a.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	conv, err := a.sidecar.GetConversation(ctx, nativeID)
	if err != nil {
		if errors.Is(err, ErrIsSideQuestion) {
			// Branch conversations cannot be queried via GetConversation; reconcile via grandchild subagents + transcript staleness.
			runningChildren := 0
			if children, cErr := a.sidecar.ListChildConversations(ctx, nativeID); cErr == nil {
				for _, ch := range children {
					if mapRunState(ch.State.RunState) == conduitv2.SessionStatus_SESSION_STATUS_RUNNING {
						runningChildren++
					}
				}
			}
			if runningChildren > 0 {
				a.publishActivityState(
					sessionID,
					conduitv2.SessionStatus_SESSION_STATUS_RUNNING,
					fmt.Sprintf("等待子代理执行 (%d)", runningChildren),
					runningChildren,
				)
			} else if curStatus == conduitv2.SessionStatus_SESSION_STATUS_RUNNING {
				stale := forceIdleIfNoChildren
				if !stale && transcriptPath != "" {
					if info, sErr := os.Stat(transcriptPath); sErr == nil && time.Since(info.ModTime()) >= 15*time.Second {
						stale = true
					}
				}
				if stale {
					if transcriptPath != "" {
						a.syncTranscript(sessionID, transcriptPath)
					}
					a.publishActivityState(sessionID, conduitv2.SessionStatus_SESSION_STATUS_IDLE, "", 0)
				}
			}
			if bInfo, isBranch := a.sideQuestions.LookupBranch(nativeID); isBranch {
				a.refreshParentActiveBranchCount(bInfo.ParentID)
			}
			return
		}
		return
	}
	if conv == nil {
		return
	}
	nextStatus := mapRunState(conv.State.RunState)
	if nextStatus == conduitv2.SessionStatus_SESSION_STATUS_IDLE {
		runningChildren := 0
		if children, err := a.sidecar.ListChildConversations(ctx, nativeID); err == nil {
			for _, ch := range children {
				if mapRunState(ch.State.RunState) == conduitv2.SessionStatus_SESSION_STATUS_RUNNING {
					runningChildren++
				}
			}
		}
		if runningChildren > 0 {
			a.publishActivityState(
				sessionID,
				conduitv2.SessionStatus_SESSION_STATUS_RUNNING,
				fmt.Sprintf("等待子代理执行 (%d)", runningChildren),
				runningChildren,
			)
			return
		}
		if nextStatus == curStatus {
			return
		}
		// 4-second grace window after SendTurn: avoid flipping back to IDLE before LS registers RUNNING.
		if recentSend && curStatus == conduitv2.SessionStatus_SESSION_STATUS_RUNNING {
			return
		}
		if transcriptPath != "" {
			a.syncTranscript(sessionID, transcriptPath)
		}
		a.publishActivityState(sessionID, conduitv2.SessionStatus_SESSION_STATUS_IDLE, "", 0)
		return
	}
	if nextStatus == curStatus {
		return
	}
	a.publishActivityState(sessionID, nextStatus, "正在思考...", 0)
}

func (a *Adapter) OnSessionAttached(sessionID string) {
	a.mu.Lock()
	tp := a.transcriptPaths[sessionID]
	a.mu.Unlock()
	if tp != "" {
		a.ensureActiveWatch(sessionID, tp, true, 0)
	}
}

func (a *Adapter) OnSessionDetached(sessionID string) {
	a.mu.Lock()
	w, ok := a.watches[sessionID]
	if ok {
		w.attached = false
		sess := a.sessions[sessionID]
		running := sess != nil && sess.GetActivity().GetStatus() == conduitv2.SessionStatus_SESSION_STATUS_RUNNING
		if !running && time.Now().After(w.keepAliveUntil) {
			w.stop()
			delete(a.watches, sessionID)
		}
	}
	a.mu.Unlock()
}
