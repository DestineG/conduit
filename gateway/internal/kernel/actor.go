package kernel

import (
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

const (
	GroupCommitMaxEvents = 64
	GroupCommitWindow    = 40 * time.Millisecond
)

type SessionSubscriber struct {
	ID   string
	Ch   chan model.SessionEvent
	done chan struct{}
	once sync.Once
}

func (s *SessionSubscriber) Close() {
	s.once.Do(func() { close(s.done) })
}

func (s *SessionSubscriber) Done() <-chan struct{} { return s.done }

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
	}
}

// SessionActor is the single-writer owner of one SessionState, its monotonic seq allocator,
// 64-event / 40ms SQLite group-commit buffer, and live subscriber fan-out.
type SessionActor struct {
	mu    sync.Mutex
	state *SessionState
	st    *store.Store

	subs map[string]*SessionSubscriber

	// Group commit buffer (flushed at 64 events or 40ms)
	commitMu    sync.Mutex
	commitBuf   []model.SessionEvent
	commitTimer *time.Timer

	settleTimer *time.Timer
	onSettle    func(sessionID string)
}

func NewSessionActor(st *store.Store, state *SessionState, onSettle func(sessionID string)) *SessionActor {
	return &SessionActor{
		state:    state,
		st:       st,
		subs:     make(map[string]*SessionSubscriber),
		onSettle: onSettle,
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
		a.state.Record.HeadSeq++
		ev.Seq = a.state.Record.HeadSeq
		ev.SessionID = a.state.Record.SessionID
		ev.SchemaVersion = 3
		if ev.ItemUpsert != nil {
			ev.ItemUpsert.LastSeq = ev.Seq
			if idx, ok := a.state.ItemIndex[ev.ItemUpsert.ItemID]; ok {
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
			sub.TrySend(ev)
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
	copy(items, a.state.Items)
	approvals := make([]model.Approval, 0, len(a.state.PendingApprovals))
	for _, ap := range a.state.PendingApprovals {
		approvals = append(approvals, ap)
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

func (a *SessionActor) DetailLocked() model.SessionDetail {
	row := BuildSessionRow(a.state)
	runs := make([]model.RunInfo, 0, len(a.state.Runs))
	for _, r := range a.state.Runs {
		runs = append(runs, *r)
	}
	return model.SessionDetail{
		Row:                     row,
		NativeID:                a.state.Record.NativeID,
		Capabilities:            a.state.Record.Capabilities,
		ReadonlyHint:            a.state.Record.ReadonlyHint,
		Config:                  a.state.Record.ActiveConfig,
		PendingAccountSwitch:    a.state.PendingAccountSwitch,
		Runs:                    runs,
		History:                 a.state.History,
		Collaboration: model.CollaborationSummary{
			HasSubagentGraph: a.state.SubagentGraph != nil,
			BranchCount:      a.state.BranchCount,
			ParentSessionID:  a.state.Lineage.ParentSessionID,
			RootSessionID:    a.state.Lineage.RootSessionID,
			ParentTitle:      a.state.Lineage.ParentTitle,
		},
		Usage:                   a.state.Usage,
		ContextUsage:            a.state.ContextUsage,
		Tags:                    append([]string(nil), a.state.Record.Tags...),
		AccountSwitchSuggestion: a.state.AccountSwitchSugg,
		HeadSeq:                 a.state.Record.HeadSeq,
	}
}
