package core

import (
	"sync"
	"time"

	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"google.golang.org/protobuf/proto"
)

const (
	defaultStartingTTL     = 12 * time.Second
	snapshotEventInterval  = 200
)

// SessionActor is the per-session Single Source of Truth (SSOT) in the gateway.
// All session metadata mutations, explicit STARTING -> RUNNING -> IDLE transitions,
// pending approval counts, queue summaries, and materialized snapshot triggers flow
// through SessionActor so adapters can never overwrite gateway-owned state.
type SessionActor struct {
	mu        sync.Mutex
	sessionID string
	session   *conduitv2.Session

	// Explicit turn-starting guard replacing ad-hoc 4s suppression band-aids.
	startingTurnID     string
	startingDeadlineMs int64
	activeTurnID       string

	eventsSinceSnapshot int
}

func newSessionActor(sess *conduitv2.Session) *SessionActor {
	return &SessionActor{
		sessionID: sess.SessionId,
		session:   cloneSession(sess),
	}
}

func cloneSession(s *conduitv2.Session) *conduitv2.Session {
	if s == nil {
		return nil
	}
	c := proto.Clone(s).(*conduitv2.Session)
	if c.Activity == nil {
		c.Activity = &conduitv2.ActivityState{Status: conduitv2.SessionStatus_SESSION_STATUS_IDLE}
	}
	return c
}

func (a *SessionActor) Snapshot() *conduitv2.Session {
	a.mu.Lock()
	defer a.mu.Unlock()
	return cloneSession(a.session)
}

func (a *SessionActor) isStartingActiveLocked(nowMs int64) bool {
	if a.startingTurnID == "" {
		return false
	}
	if nowMs > a.startingDeadlineMs {
		a.startingTurnID = ""
		a.startingDeadlineMs = 0
		return false
	}
	return true
}

// MarkStarting records an explicit STARTING(turn_id, deadline) state immediately when
// SendTurn is accepted, preventing stale adapter polling snapshots from reverting the
// session back to IDLE before the first TurnStarted event arrives.
func (a *SessionActor) MarkStarting(turnID string, nowMs int64, ttl time.Duration) *conduitv2.Session {
	if ttl <= 0 {
		ttl = defaultStartingTTL
	}
	a.mu.Lock()
	defer a.mu.Unlock()

	a.startingTurnID = turnID
	a.startingDeadlineMs = nowMs + ttl.Milliseconds()
	a.activeTurnID = turnID
	if a.session.Activity == nil {
		a.session.Activity = &conduitv2.ActivityState{}
	}
	a.session.Activity.Status = conduitv2.SessionStatus_SESSION_STATUS_RUNNING
	if a.session.Activity.StartedAtMs == 0 {
		a.session.Activity.StartedAtMs = nowMs
	}
	if a.session.Activity.Label == "" {
		a.session.Activity.Label = "Starting turn"
	}
	if nowMs > a.session.UpdatedAtMs {
		a.session.UpdatedAtMs = nowMs
	}
	return cloneSession(a.session)
}

// AbortStarting clears an active STARTING guard (e.g. when adapter.SendTurn fails)
// and restores prevStatus immediately without waiting for the STARTING deadline.
func (a *SessionActor) AbortStarting(prevStatus conduitv2.SessionStatus, nowMs int64) *conduitv2.Session {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.startingTurnID = ""
	a.startingDeadlineMs = 0
	a.activeTurnID = ""
	if a.session.Activity == nil {
		a.session.Activity = &conduitv2.ActivityState{}
	}
	if prevStatus == conduitv2.SessionStatus_SESSION_STATUS_UNSPECIFIED {
		prevStatus = conduitv2.SessionStatus_SESSION_STATUS_IDLE
	}
	if a.session.PendingApprovalCount > 0 {
		prevStatus = conduitv2.SessionStatus_SESSION_STATUS_WAITING_APPROVAL
	}
	a.session.Activity.Status = prevStatus
	if prevStatus != conduitv2.SessionStatus_SESSION_STATUS_RUNNING {
		a.session.Activity.StartedAtMs = 0
		a.session.Activity.Label = ""
	}
	if nowMs > a.session.UpdatedAtMs {
		a.session.UpdatedAtMs = nowMs
	}
	return cloneSession(a.session)
}

// MergeAdapterUpsert merges adapter-reported session metadata into the canonical
// gateway Session while strictly preserving gateway-owned fields (HeadSeq,
// PendingApprovalCount, Queue, active STARTING state).
func (a *SessionActor) MergeAdapterUpsert(incoming *conduitv2.Session, nowMs int64) *conduitv2.Session {
	a.mu.Lock()
	defer a.mu.Unlock()

	cur := a.session
	merged := cloneSession(incoming)

	// Always preserve gateway-owned monotonic fields.
	if cur != nil {
		if cur.HeadSeq > merged.HeadSeq {
			merged.HeadSeq = cur.HeadSeq
		}
		merged.PendingApprovalCount = cur.PendingApprovalCount
		if cur.Queue != nil {
			merged.Queue = proto.Clone(cur.Queue).(*conduitv2.QueueSummary)
		}
		if merged.CreatedAtMs == 0 {
			merged.CreatedAtMs = cur.CreatedAtMs
		}
		if cur.UpdatedAtMs > merged.UpdatedAtMs {
			merged.UpdatedAtMs = cur.UpdatedAtMs
		}
		// Preserve user-toggled pin/star/archive unless explicitly set by adapter.
		if merged.Title == "" && cur.Title != "" {
			merged.Title = cur.Title
		}
		// Preserve hydrated / configured fields when periodic adapter listings omit them.
		if merged.History == nil && cur.History != nil {
			merged.History = proto.Clone(cur.History).(*conduitv2.HistoryWindow)
		}
		if merged.ActiveModel == nil && cur.ActiveModel != nil {
			merged.ActiveModel = proto.Clone(cur.ActiveModel).(*conduitv2.ModelSelection)
		}
		if len(merged.ActiveSettings) == 0 && len(cur.ActiveSettings) > 0 {
			merged.ActiveSettings = make([]*conduitv2.SettingValue, len(cur.ActiveSettings))
			for i, sv := range cur.ActiveSettings {
				merged.ActiveSettings[i] = proto.Clone(sv).(*conduitv2.SettingValue)
			}
		}
		if merged.ControlRevision == "" && cur.ControlRevision != "" {
			merged.ControlRevision = cur.ControlRevision
		}
		if merged.Usage == nil && cur.Usage != nil {
			merged.Usage = proto.Clone(cur.Usage).(*conduitv2.UsageMetrics)
		}
	}

	// Enforce explicit STARTING state guard and pending approval precedence.
	if merged.Activity == nil {
		merged.Activity = &conduitv2.ActivityState{Status: conduitv2.SessionStatus_SESSION_STATUS_IDLE}
	}
	if merged.PendingApprovalCount > 0 {
		merged.Activity.Status = conduitv2.SessionStatus_SESSION_STATUS_WAITING_APPROVAL
	} else if a.isStartingActiveLocked(nowMs) && merged.Activity.Status == conduitv2.SessionStatus_SESSION_STATUS_IDLE {
		merged.Activity.Status = conduitv2.SessionStatus_SESSION_STATUS_RUNNING
		if merged.Activity.StartedAtMs == 0 && cur != nil && cur.Activity != nil {
			merged.Activity.StartedAtMs = cur.Activity.StartedAtMs
		}
		if merged.Activity.Label == "" {
			merged.Activity.Label = "Starting turn"
		}
	}
	if cur != nil && cur.Activity != nil && cur.Activity.StartedAtMs > 0 &&
		(merged.Activity.Status == conduitv2.SessionStatus_SESSION_STATUS_RUNNING ||
			merged.Activity.Status == conduitv2.SessionStatus_SESSION_STATUS_WAITING_APPROVAL) &&
		merged.Activity.StartedAtMs == 0 {
		merged.Activity.StartedAtMs = cur.Activity.StartedAtMs
	}
	if merged.Activity.Status == conduitv2.SessionStatus_SESSION_STATUS_RUNNING && merged.Activity.StartedAtMs == 0 {
		merged.Activity.StartedAtMs = nowMs
	}

	a.session = merged
	return cloneSession(merged)
}

// ApplyStatus transitions ActivityState.Status while respecting STARTING guard and pending approvals.
func (a *SessionActor) ApplyStatus(status conduitv2.SessionStatus, label string, nowMs int64) (*conduitv2.Session, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.session.Activity == nil {
		a.session.Activity = &conduitv2.ActivityState{}
	}
	// If we are explicitly STARTING and a stale IDLE arrives before deadline, suppress it.
	if status == conduitv2.SessionStatus_SESSION_STATUS_IDLE && a.isStartingActiveLocked(nowMs) {
		return cloneSession(a.session), false
	}
	// If pending approvals exist, keep WAITING_APPROVAL.
	if a.session.PendingApprovalCount > 0 && status != conduitv2.SessionStatus_SESSION_STATUS_WAITING_APPROVAL {
		status = conduitv2.SessionStatus_SESSION_STATUS_WAITING_APPROVAL
	}

	changed := a.session.Activity.Status != status || (label != "" && a.session.Activity.Label != label)
	a.session.Activity.Status = status
	if status == conduitv2.SessionStatus_SESSION_STATUS_RUNNING {
		a.startingTurnID = ""
		a.startingDeadlineMs = 0
		if a.session.Activity.StartedAtMs == 0 {
			a.session.Activity.StartedAtMs = nowMs
		}
	} else if status == conduitv2.SessionStatus_SESSION_STATUS_IDLE ||
		status == conduitv2.SessionStatus_SESSION_STATUS_COMPLETED ||
		status == conduitv2.SessionStatus_SESSION_STATUS_ERROR ||
		status == conduitv2.SessionStatus_SESSION_STATUS_CANCELLED {
		a.startingTurnID = ""
		a.startingDeadlineMs = 0
		a.activeTurnID = ""
		a.session.Activity.StartedAtMs = 0
	}
	if label != "" {
		a.session.Activity.Label = label
	} else if status == conduitv2.SessionStatus_SESSION_STATUS_IDLE {
		a.session.Activity.Label = ""
	}
	if nowMs > a.session.UpdatedAtMs {
		a.session.UpdatedAtMs = nowMs
	}
	return cloneSession(a.session), changed
}

// OnEventAppended updates head_seq, ActivityState on turn boundaries, and returns
// whether a materialized snapshot should be persisted now.
func (a *SessionActor) OnEventAppended(ev *conduitv2.SessionEvent) (sess *conduitv2.Session, statusChanged bool, shouldSnapshot bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if ev.Seq > a.session.HeadSeq {
		a.session.HeadSeq = ev.Seq
	}
	if ev.TsMs > a.session.UpdatedAtMs {
		a.session.UpdatedAtMs = ev.TsMs
	}
	if a.session.Activity == nil {
		a.session.Activity = &conduitv2.ActivityState{}
	}

	switch p := ev.Payload.(type) {
	case *conduitv2.SessionEvent_TurnStarted:
		a.startingTurnID = ""
		a.startingDeadlineMs = 0
		if ev.TurnId != "" {
			a.activeTurnID = ev.TurnId
		}
		if a.session.Activity.Status != conduitv2.SessionStatus_SESSION_STATUS_RUNNING {
			statusChanged = true
		}
		a.session.Activity.Status = conduitv2.SessionStatus_SESSION_STATUS_RUNNING
		if a.session.Activity.StartedAtMs == 0 {
			a.session.Activity.StartedAtMs = ev.TsMs
		}
		a.session.Activity.Label = ""
	case *conduitv2.SessionEvent_TurnCompleted:
		a.startingTurnID = ""
		a.startingDeadlineMs = 0
		a.activeTurnID = ""
		nextStatus := conduitv2.SessionStatus_SESSION_STATUS_IDLE
		if a.session.PendingApprovalCount > 0 {
			nextStatus = conduitv2.SessionStatus_SESSION_STATUS_WAITING_APPROVAL
		} else if p.TurnCompleted != nil {
			switch p.TurnCompleted.TerminationReason {
			case "error", "failed":
				nextStatus = conduitv2.SessionStatus_SESSION_STATUS_ERROR
			case "cancelled", "canceled":
				nextStatus = conduitv2.SessionStatus_SESSION_STATUS_CANCELLED
			}
		}
		if a.session.Activity.Status != nextStatus {
			statusChanged = true
		}
		a.session.Activity.Status = nextStatus
		a.session.Activity.StartedAtMs = 0
		a.session.Activity.Label = ""
		shouldSnapshot = true
	case *conduitv2.SessionEvent_SessionStateChanged:
		if p.SessionStateChanged != nil && p.SessionStateChanged.CurrentStatus != conduitv2.SessionStatus_SESSION_STATUS_UNSPECIFIED {
			if a.session.Activity.Status != p.SessionStateChanged.CurrentStatus {
				statusChanged = true
			}
			a.session.Activity.Status = p.SessionStateChanged.CurrentStatus
			if p.SessionStateChanged.CurrentStatus == conduitv2.SessionStatus_SESSION_STATUS_IDLE {
				a.session.Activity.StartedAtMs = 0
			}
		}
	case *conduitv2.SessionEvent_SessionControlsChanged:
		if p.SessionControlsChanged != nil {
			if p.SessionControlsChanged.ActiveModel != nil {
				a.session.ActiveModel = proto.Clone(p.SessionControlsChanged.ActiveModel).(*conduitv2.ModelSelection)
			}
			if len(p.SessionControlsChanged.ActiveSettings) > 0 {
				a.session.ActiveSettings = p.SessionControlsChanged.ActiveSettings
			}
			if p.SessionControlsChanged.ControlRevision != "" {
				a.session.ControlRevision = p.SessionControlsChanged.ControlRevision
			}
			statusChanged = true
		}
	}

	a.eventsSinceSnapshot++
	if a.eventsSinceSnapshot >= snapshotEventInterval {
		shouldSnapshot = true
	}
	if shouldSnapshot {
		a.eventsSinceSnapshot = 0
	}
	return cloneSession(a.session), statusChanged, shouldSnapshot
}

func (a *SessionActor) SetPendingApprovalCount(count int32, nowMs int64) *conduitv2.Session {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.session.PendingApprovalCount = count
	if a.session.Activity == nil {
		a.session.Activity = &conduitv2.ActivityState{}
	}
	if count > 0 {
		a.session.Activity.Status = conduitv2.SessionStatus_SESSION_STATUS_WAITING_APPROVAL
	} else if a.session.Activity.Status == conduitv2.SessionStatus_SESSION_STATUS_WAITING_APPROVAL {
		if a.activeTurnID != "" {
			a.session.Activity.Status = conduitv2.SessionStatus_SESSION_STATUS_RUNNING
		} else {
			a.session.Activity.Status = conduitv2.SessionStatus_SESSION_STATUS_IDLE
		}
	}
	if nowMs > a.session.UpdatedAtMs {
		a.session.UpdatedAtMs = nowMs
	}
	return cloneSession(a.session)
}

func (a *SessionActor) SetQueueSummary(summary *conduitv2.QueueSummary) *conduitv2.Session {
	a.mu.Lock()
	defer a.mu.Unlock()
	if summary != nil {
		a.session.Queue = proto.Clone(summary).(*conduitv2.QueueSummary)
	}
	return cloneSession(a.session)
}

func (a *SessionActor) ResetHeadSeq() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.session.HeadSeq = 0
	a.eventsSinceSnapshot = 0
}

// getOrLoadActor returns the per-session SessionActor, loading it from SQLite if needed.
func (g *Gateway) getOrLoadActor(sessionID string) (*SessionActor, error) {
	g.actorsMu.RLock()
	act, ok := g.actors[sessionID]
	g.actorsMu.RUnlock()
	if ok {
		return act, nil
	}

	sess, err := g.store.GetSession(sessionID)
	if err != nil {
		return nil, err
	}

	g.actorsMu.Lock()
	defer g.actorsMu.Unlock()
	if existing, ok := g.actors[sessionID]; ok {
		return existing, nil
	}
	act = newSessionActor(sess)
	g.actors[sessionID] = act
	return act, nil
}

func (g *Gateway) deleteActor(sessionID string) {
	g.actorsMu.Lock()
	delete(g.actors, sessionID)
	g.actorsMu.Unlock()
}

// persistMaterializedSnapshot builds and saves an incremental SessionSnapshot to SQLite.
func (g *Gateway) persistMaterializedSnapshot(sessionID string) {
	act, err := g.getOrLoadActor(sessionID)
	if err != nil {
		return
	}
	sess := act.Snapshot()
	var base *conduitv2.SessionSnapshot
	var afterSeq uint64
	if existing, err := g.store.GetSessionSnapshot(sessionID); err == nil && existing != nil {
		base = existing
		afterSeq = existing.SnapshotSeq
	}
	events, err := g.store.ListEventsAfter(sessionID, afterSeq, 0)
	if err != nil {
		return
	}
	pending, _ := g.store.ListPendingApprovals(sessionID)
	qState := g.buildQueueState(sessionID)
	snap := FoldEventsToSnapshot(base, sess, events, pending, qState)
	if snap != nil {
		_ = g.store.SaveSessionSnapshot(snap)
	}
}

// loadOrBuildSnapshot provides O(1) snapshot construction by starting from the
// latest materialized snapshot in session_snapshots_v2 and folding only the tail.
func (g *Gateway) loadOrBuildSnapshot(sess *conduitv2.Session) (*conduitv2.SessionSnapshot, error) {
	if sess == nil {
		return nil, store.ErrNotFound
	}
	var base *conduitv2.SessionSnapshot
	var afterSeq uint64
	if existing, err := g.store.GetSessionSnapshot(sess.SessionId); err == nil && existing != nil && existing.SnapshotSeq <= sess.HeadSeq {
		base = existing
		afterSeq = existing.SnapshotSeq
	}
	tail, err := g.store.ListEventsAfter(sess.SessionId, afterSeq, 0)
	if err != nil {
		return nil, err
	}
	pending, _ := g.store.ListPendingApprovals(sess.SessionId)
	qState := g.buildQueueState(sess.SessionId)
	snap := FoldEventsToSnapshot(base, sess, tail, pending, qState)
	if len(tail) >= 32 {
		// Cache refreshed snapshot so future attaches are instant.
		_ = g.store.SaveSessionSnapshot(snap)
	}
	return snap, nil
}
