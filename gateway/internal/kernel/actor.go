package kernel

import (
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

const (
	GroupCommitMaxEvents = 64
	GroupCommitWindow    = 40 * time.Millisecond
)

type SessionSubscriber struct {
	ID       string
	Ch       chan model.SessionEvent
	done     chan struct{}
	once     sync.Once
	overflow atomic.Bool
}

func (s *SessionSubscriber) Close() {
	s.once.Do(func() { close(s.done) })
}

func (s *SessionSubscriber) Done() <-chan struct{} { return s.done }

func (s *SessionSubscriber) NeedsResync() bool { return s.overflow.Load() }

func (s *SessionSubscriber) TrySend(ev model.SessionEvent) {
	select {
	case <-s.done:
		return
	default:
	}
	select {
	case s.Ch <- ev:
	case <-s.done:
	default:
		s.overflow.Store(true)
		s.Close()
	}
}

var nextActorGeneration atomic.Uint64

// SessionActor is the single-writer owner of one SessionState, its monotonic seq allocator,
// 64-event / 40ms SQLite group-commit buffer, and live subscriber fan-out.
type SessionActor struct {
	generation        uint64
	desktopGeneration uint64        // Guarded by mu. Invalidates pre-review reservations.
	currentEvidence   func() uint64 // Bound before publication. Safe under mu.
	mu                sync.Mutex
	retired           bool
	superseded        atomic.Bool // Set under the registry lock when hydration replaces this actor.

	inFlightWrites       int // Guarded by mu through settlement, even after turn completion.
	inFlightApprovals    int
	approvalsDone        chan struct{}
	releaseRetiredSource func()

	state             *SessionState
	deferredIdleFlush bool     // Idle observed while awaiting the startup input scan.
	staleInputs       []string // Pre-restart notification IDs awaiting first authoritative scan.
	st                *store.Store

	subs map[string]*SessionSubscriber

	// Group commit buffer (flushed at 64 events or 40ms)
	commitMu    sync.Mutex
	commitBuf   []model.SessionEvent
	commitTimer *time.Timer

	settleTimer        *time.Timer
	onSettle           func(sessionID string)
	beforeQueuePublish func() // test barrier at manual dispatch publication
}

func (a *SessionActor) unavailableLocked() bool {
	return a.retired || a.state.Record.DeletedAtMs > 0 || a.state.Record.DetachedAtMs > 0
}

func (k *Kernel) currentActorLocked(a *SessionActor) bool {
	return !a.superseded.Load() && !a.unavailableLocked()
}

func (a *SessionActor) hasPendingWritesLocked() bool {
	return a.inFlightWrites > 0 || a.inFlightApprovals > 0
}

// With bindingMu then actor.mu held, transfer any outstanding work to a
// source reservation before an authoritative deletion removes the actor.
func (k *Kernel) retireLocked(a *SessionActor) {
	a.retired = true
	if a.hasPendingWritesLocked() && a.releaseRetiredSource == nil {
		a.releaseRetiredSource = k.reserveLocked(a.state.Record.SourceID)
	}
}

func (a *SessionActor) unlockAfterWrite() {
	if a.releaseRetiredSource == nil || a.hasPendingWritesLocked() {
		a.mu.Unlock()
		return
	}
	release := a.releaseRetiredSource
	a.releaseRetiredSource = nil
	a.mu.Unlock()
	release()
}

// Begin under mu before releasing the admission lock for driver I/O.
// The deferred release runs after the caller has unlocked the actor.
func (a *SessionActor) beginWriteLocked() func() {
	a.inFlightWrites++
	return func() {
		a.mu.Lock()
		a.inFlightWrites--
		a.unlockAfterWrite()
	}
}

// Rediscovery may block future writes without revoking an accepted one.
func (k *Kernel) lockForSettlement(a *SessionActor, sourceID, nativeID string) error {
	a.mu.Lock()
	if !k.currentActorLocked(a) || a.state.Record.SourceID != sourceID || a.state.Record.NativeID != nativeID {
		a.mu.Unlock()
		return model.NewError(model.ErrorCodeNotFound, "session unavailable")
	}
	return nil
}

func (k *Kernel) lockForSubmit(a *SessionActor) error {
	if err := a.lockForWrite(); err != nil {
		return err
	}
	if !k.currentActorLocked(a) {
		a.mu.Unlock()
		return model.NewError(model.ErrorCodeNotFound, "session unavailable")
	}
	return nil
}

// lockForWrite leaves the actor locked on success only. Check the current
// kind under the same lock as the mutation, including after rediscovery.
func (a *SessionActor) lockForWrite() error {
	a.mu.Lock()
	if a.unavailableLocked() {
		a.mu.Unlock()
		return model.NewError(model.ErrorCodeNotFound, "session unavailable")
	}
	if a.state.Record.SourceReadOnly || a.state.Record.Kind == model.SessionKindSubagent {
		a.mu.Unlock()
		return model.NewError(model.ErrorCodeForbidden, "子代理会话只读，无法执行写操作")
	}
	return nil
}

func NewSessionActor(st *store.Store, state *SessionState, onSettle func(sessionID string)) *SessionActor {
	return &SessionActor{
		generation: nextActorGeneration.Add(1),
		state:      state,
		st:         st,
		subs:       make(map[string]*SessionSubscriber),
		onSettle:   onSettle,
	}
}

func (a *SessionActor) SessionID() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.state.Record.SessionID
}

func (a *SessionActor) Subscribe(subID string) *SessionSubscriber {
	sub := &SessionSubscriber{
		ID:   subID,
		Ch:   make(chan model.SessionEvent, 256),
		done: make(chan struct{}),
	}
	a.mu.Lock()
	if old := a.subs[subID]; old != nil {
		old.Close()
	}
	a.subs[subID] = sub
	a.mu.Unlock()
	return sub
}

func (a *SessionActor) Unsubscribe(subID string) {
	a.mu.Lock()
	sub, ok := a.subs[subID]
	if ok {
		delete(a.subs, subID)
	}
	a.mu.Unlock()
	if ok {
		sub.Close()
	}
}

func (a *SessionActor) Close() {
	a.FlushEvents()
	a.mu.Lock()
	if a.settleTimer != nil {
		a.settleTimer.Stop()
	}
	for id, sub := range a.subs {
		sub.Close()
		delete(a.subs, id)
	}
	a.mu.Unlock()
}

// appendEventsLocked assigns monotonic seq numbers, queues them for group-commit, and fans out.
// Caller MUST hold a.mu.
func (a *SessionActor) appendEventsLocked(events []model.SessionEvent) []model.SessionEvent {
	if len(events) == 0 {
		return nil
	}
	assigned := make([]model.SessionEvent, 0, len(events))
	for _, ev := range events {
		ev = ev.CloneItemPayload()
		a.state.Record.HeadSeq++
		ev.Seq = a.state.Record.HeadSeq
		ev.SessionID = a.state.Record.SessionID
		ev.SchemaVersion = 3
		if ev.ItemUpsert != nil {
			ev.ItemUpsert.LastSeq = ev.Seq
			ev.ItemID = ev.ItemUpsert.ItemID
		} else if ev.ItemDelta != nil {
			ev.ItemID = ev.ItemDelta.ItemID
		}
		if ev.ItemDelta != nil || ev.ItemUpsert != nil {
			if idx, ok := a.state.ItemIndex[ev.ItemID]; ok {
				a.state.Items[idx].LastSeq = ev.Seq
			}
		}
		assigned = append(assigned, ev)
	}

	// Enqueue for group commit
	a.commitMu.Lock()
	a.commitBuf = append(a.commitBuf, assigned...)
	flushNow := len(a.commitBuf) >= GroupCommitMaxEvents
	var toFlush []model.SessionEvent
	if flushNow {
		toFlush = a.commitBuf
		a.commitBuf = nil
		if a.commitTimer != nil {
			a.commitTimer.Stop()
			a.commitTimer = nil
		}
	} else if a.commitTimer == nil {
		a.commitTimer = time.AfterFunc(GroupCommitWindow, a.FlushEvents)
	}
	a.commitMu.Unlock()

	if flushNow && len(toFlush) > 0 {
		_ = a.st.AppendEvents(toFlush)
	}

	// Fan out to live subscribers
	for _, ev := range assigned {
		for _, sub := range a.subs {
			sub.TrySend(ev.CloneItemPayload())
		}
	}
	return assigned
}

func (a *SessionActor) FlushEvents() {
	a.commitMu.Lock()
	if len(a.commitBuf) == 0 {
		a.commitTimer = nil
		a.commitMu.Unlock()
		return
	}
	batch := a.commitBuf
	a.commitBuf = nil
	if a.commitTimer != nil {
		a.commitTimer.Stop()
		a.commitTimer = nil
	}
	a.commitMu.Unlock()
	_ = a.st.AppendEvents(batch)
}

// ensureDequeueScheduledLocked implements level-triggered dequeue scheduling (#373 P0-3):
// whenever Phase == IDLE && head is QUEUED && !Paused, schedules the settle timer.
func (a *SessionActor) ensureDequeueScheduledLocked(nowMs int64) {
	if a.onSettle == nil || !ShouldScheduleDequeue(a.state) {
		return
	}
	delay := time.Duration(a.state.SettleUntilMs-nowMs) * time.Millisecond
	if delay < 10*time.Millisecond {
		delay = 10 * time.Millisecond
	}
	if a.settleTimer != nil {
		a.settleTimer.Stop()
	}
	sid := a.state.Record.SessionID
	a.settleTimer = time.AfterFunc(delay, func() {
		a.onSettle(sid)
	})
}

func (a *SessionActor) SnapshotLocked(nowMs int64) model.SessionSnapshot {
	detail := a.DetailLocked()
	items := make([]model.Item, len(a.state.Items))
	for i, it := range a.state.Items {
		items[i] = it.Clone()
	}
	approvals := make([]model.Approval, 0, len(a.state.PendingApprovals))
	for _, ap := range a.state.PendingApprovals {
		approvals = append(approvals, ap.Clone())
	}
	qCopy := a.state.Queue
	qCopy.Items = append([]model.QueueItem(nil), a.state.Queue.Items...)
	dCopy := a.state.Draft
	dCopy.Attachments = append([]model.AttachmentRef(nil), a.state.Draft.Attachments...)
	return model.SessionSnapshot{
		Detail:           detail,
		SnapshotSeq:      a.state.Record.HeadSeq,
		Items:            items,
		PendingApprovals: approvals,
		Queue:            qCopy,
		Draft:            dCopy,
		SubagentGraph:    a.state.SubagentGraph,
		GeneratedAtMs:    nowMs,
	}
}

func (a *SessionActor) DetailLocked() model.SessionDetail { return sessionDetail(a.state) }

func sessionDetail(s *SessionState) model.SessionDetail {
	row := BuildSessionRow(s)
	runs := DeriveRunsFromChildrenBusy(s)
	return model.SessionDetail{
		PendingInputs: sortedInputs(s),
		Row:           row,
		NativeID:      s.Record.NativeID,
		Capabilities:  s.Record.Capabilities,
		ReadonlyHint:  s.Record.ReadonlyHint,
		Config:        s.Record.ActiveConfig,

		Runs:    runs,
		History: s.History,
		Collaboration: model.CollaborationSummary{
			HasSubagentGraph: s.SubagentGraph != nil,
			BranchCount:      s.BranchCount,
			ParentSessionID:  s.Lineage.ParentSessionID,
			RootSessionID:    s.Lineage.RootSessionID,
			ParentTitle:      s.Lineage.ParentTitle,
		},
		Usage:        s.Usage,
		ContextUsage: s.ContextUsage,
		Tags:         append([]string(nil), s.Record.Tags...),

		HeadSeq: s.Record.HeadSeq,
	}
}

func (k *Kernel) reconcileInputNotificationsLocked(a *SessionActor, previous map[string]model.PendingInput) {
	sid := a.state.Record.SessionID
	prefix := "input:" + sid + ":"
	var retry []string
	for _, id := range a.staleInputs {
		reqID := strings.TrimPrefix(id, prefix)
		if _, live := a.state.PendingInputs[reqID]; live {
			continue
		}
		// Recovery owns this ACK and its retries. Skip it in the normal input diff.
		delete(previous, reqID)
		if _, err := k.AckNotification(id, sid, "", false); err != nil {
			retry = append(retry, id)
		}
	}
	a.staleInputs = retry
}
