package kernel

import (
	"context"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

const MaxReferencedFilesPerSession = 512

const (
	SettleWindowLifecycleMs         int64 = 800
	SettleWindowSnapshotMs          int64 = 2_000
	ExternalTurnNoEvidenceTimeoutMs int64 = 10 * 60 * 1000
	SnapshotCloseConfirm            int   = 2
	StartingTimeoutLifecycle        int64 = 15_000
	StartingTimeoutExternal         int64 = 30_000
	CancellingTimeoutMs             int64 = 10_000
)

// StartingDeadlineFor computes the DISPATCHING timeout deadline based on driver capability (#459).
func StartingDeadlineFor(caps model.Capabilities, nowMs int64) int64 {
	if caps.TurnLifecycleEvents {
		return nowMs + StartingTimeoutLifecycle
	}
	return nowMs + StartingTimeoutExternal
}

// SettleWindowFor returns max(800ms, poll) for snapshot drivers and 800ms for lifecycle drivers (#459).
func SettleWindowFor(caps model.Capabilities) int64 {
	if caps.TurnLifecycleEvents {
		return SettleWindowLifecycleMs
	}
	return SettleWindowSnapshotMs
}

// ForegroundKind represents the single authoritative foreground execution slot of a session (#459).
type ForegroundKind int

const (
	FGNone ForegroundKind = iota
	FGDispatching
	FGActive
	FGCancelling
	FGUnknown
)

// TurnProvenance distinguishes gateway-dispatched turns from externally observed desktop turns.
type TurnProvenance int

const (
	ProvenanceNone TurnProvenance = iota
	ProvenanceOurs
	ProvenanceObserved
)

// ForegroundSlot is the single unified foreground state machine replacing ActiveTurn + Runs[ExternalTurn].
type ForegroundSlot struct {
	Connection               model.Retirement
	Kind                     ForegroundKind
	Provenance               TurnProvenance
	TurnID                   string
	NativeTurnID             string
	ClientTurnToken          string
	SourceID                 string
	ModelID                  string
	DispatchedModelKnown     bool
	QueueItemID              string
	UserItemID               string
	pendingNative            *pendingNativeTurns
	queueRev                 uint64
	tentativeEcho            string
	SendStartedAtMs          int64
	SendStarted              bool             // Runtime acquired and SendTurn committed under the actor lock.
	Unsent                   *model.QueueItem // Direct input retained until send confirmation or preemption.
	Dispatched               bool
	HasEvidenceAfterDispatch bool
	IdleConfirmCount         int
	StartedAtMs              int64
	DeadlineMs               int64 // Dispatching deadline (15s/30s) or Cancelling deadline (10s)
	LastEvidenceMs           int64
	Reason                   string
	Saved                    *ForegroundSlot // Saved prior state while in FGCancelling or FGUnknown
}

func (f ForegroundSlot) clone() *ForegroundSlot {
	cp := f
	cp.Saved = nil
	return &cp
}

type queueVersion struct {
	itemID  string
	editRev uint64
}

type cancelAttempt struct {
	version       queueVersion
	rollbackEpoch uint64 // receipt epoch when this stop started
	inserted      bool
	shared        bool
	saved         *ForegroundSlot // Identifies the stop RPC shared by priority flushes.
}

// The reservation in cancels belongs to one stop. Insertion ownership and
// draft settlement belong to the revision, even after a new stop replaces it.
type deliveryReceipt struct {
	waiters         int  // synchronous stops still awaiting a reply
	inserted        bool // no caller has acknowledged the insertion yet
	rollbackPending bool
	rollbackEpoch   uint64 // earlier epochs retain a committed queue result
	disposition     model.SubmitDisposition
	turnID          string
	draftSubmission
}

type draftSubmission struct {
	clearDraft       bool
	expectedDraftRev uint64
	baseRev          uint64
	deviceID         string
}

func (p SubmitInputParams) captureDraft(cur model.SessionDraft) draftSubmission {
	return draftSubmission{
		clearDraft: p.ClearDraft, expectedDraftRev: cur.Rev,
		baseRev: p.BaseDraftRev, deviceID: p.DeviceID,
	}
}

// Same-device autosave matching is valid at submission, never across an
// intervening edit, pull or clear while the stop or delivery is in flight.
func (d draftSubmission) ownsDraft(cur model.SessionDraft) bool {
	return d.clearDraft && cur.Rev == d.expectedDraftRev && d.baseRev >= cur.LastPullRev
}

func (d draftSubmission) clear(cur model.SessionDraft, text string, now int64) (model.SessionDraft, bool) {
	if !d.ownsDraft(cur) {
		return cur, false
	}
	return ClearDraftOnSubmit(cur, true, d.baseRev, d.deviceID, text, now)
}

func (r *deliveryReceipt) draftClear(cur model.SessionDraft, text string, now int64) *model.SessionDraft {
	if r != nil && r.disposition == model.SubmitDispositionUnspecified {
		if d, ok := r.clear(cur, text, now); ok {
			return &d
		}
	}
	return nil
}

// After a committed reservation is retried, older stops still own the
// queue write. Only stops in the new epoch depend on the next delivery.
func (r *deliveryReceipt) resetDelivery() {
	if r != nil && r.disposition != model.SubmitDispositionUnspecified {
		r.rollbackEpoch++
		r.disposition, r.turnID = model.SubmitDispositionUnspecified, ""
	}
}

func (r *deliveryReceipt) record(disposition model.SubmitDisposition, turnID string) {
	if r != nil && r.disposition == model.SubmitDispositionUnspecified {
		r.disposition, r.turnID = disposition, turnID
		// Reservation commits the draft and transfers recovery to the
		// dispatch path. A later send failure leaves a retryable item.
		r.inserted, r.rollbackPending, r.clearDraft = false, false, false
	}
}

// SessionState is the single-writer authoritative in-memory state of one SessionActor.
type SessionState struct {
	LastAuthoritativeSeenMs int64
	Record                  model.SessionRecord
	Annotation              *model.SessionAnnotation
	Lineage                 model.SessionLineage
	Foreground              ForegroundSlot
	liveNative              []model.FactTurnStarted
	observed                *model.FactActivityObserved
	provisional             map[string]model.Item
	fileEndModels           map[string]string
	streamFloor             uint64                      // Last sequence before this runtime could mutate items.
	ForegroundGen           uint64                      // Distinguishes successive turns even without driver IDs.
	ChildrenBusy            map[string]string           // childSessionID -> childDisplayName (recursively aggregated; #459)
	LiveTasks               map[string]model.LiveTask   // taskID -> non-daemon background task (display-only; #476/#478)
	ChildrenTasks           map[string][]model.LiveTask // childSessionID -> aggregated display-only tasks (5-hop; #476/#478)
	DriverUnhealthy         bool                        // true while backing driver/LS is unreachable (freezes dequeue)
	PendingApprovals        map[string]model.Approval
	PendingInputs           map[string]model.PendingInput
	AwaitingInputScan       bool // Unread transcript notifications recovered before first authoritative scan.
	Queue                   model.QueueState
	steering                map[queueVersion]bool           // In-flight queued steers, guarded by actor.mu.
	cancels                 map[queueVersion]*cancelAttempt // Live interrupt reservations, guarded by actor.mu.
	receipts                map[queueVersion]*deliveryReceipt
	QueuePausedBySystem     bool
	Draft                   model.SessionDraft

	Items                 []model.Item
	ItemIndex             map[string]int
	pagedMessages         map[messageIdentity]string
	pagedNext             map[string]string
	pageFront             string
	AbsorbedUserItems     map[string]bool     // #432 P0-3: tracks usr_* items already 1:1 matched to transcript USER_INPUT
	ReferencedFiles       map[string]struct{} // #557: exact normalized file paths explicitly linked in this session
	ReferencedScanMtimeNs int64               // #557: mtime cache for lazy transcript referenced-file scan
	Usage                 model.UsageMetrics
	ContextUsage          *model.ContextUsage
	SubagentGraph         *model.SubagentGraph
	History               model.HistoryWindow
	Hydrated              bool
	reservedHead          uint64 // Unpublished withdrawal gap, until the first attach.
	RuntimeBlocked        bool
	RuntimeBlockKind      string
	RuntimeBlockReason    string
	BlockedModel          string
	BlockedAtEvidenceRev  uint64 // Process-local, like the quota service revision.

	Phase            model.SessionPhase
	PhaseSinceMs     int64
	AttentionFlags   model.AttentionFlag
	AttentionSummary string
	SettleUntilMs    int64

	WorkspaceName string
	BranchCount   int32

	RemotePinned   bool
	RemoteStarred  bool
	RemoteArchived bool
}

func NewSessionState(rec model.SessionRecord) *SessionState {
	rec.Capabilities = rec.Capabilities.ForSessionKind(rec.Kind)
	return &SessionState{
		Record:            rec,
		ChildrenBusy:      make(map[string]string),
		LiveTasks:         make(map[string]model.LiveTask),
		ChildrenTasks:     make(map[string][]model.LiveTask),
		PendingApprovals:  make(map[string]model.Approval),
		PendingInputs:     make(map[string]model.PendingInput),
		Queue:             model.QueueState{SessionID: rec.SessionID},
		steering:          make(map[queueVersion]bool),
		cancels:           make(map[queueVersion]*cancelAttempt),
		receipts:          make(map[queueVersion]*deliveryReceipt),
		Draft:             model.SessionDraft{SessionID: rec.SessionID},
		ItemIndex:         make(map[string]int),
		AbsorbedUserItems: make(map[string]bool),
		ReferencedFiles:   make(map[string]struct{}),
		Phase:             model.SessionPhaseIdle,
		PhaseSinceMs:      rec.UpdatedAtMs,
	}
}

// IsExternallyBusy reports whether this session should count as busy in its parent's ChildrenBusy map (#459, #466 P0a).
// Conservatively keeps FGUnknown busy when its Saved state was busy (or had ChildrenBusy) so LS flickers
// never drop a child from its parent's ChildrenBusy or trigger premature parent dequeue!
func (s *SessionState) IsExternallyBusy() bool {
	if len(s.liveNative) > 0 {
		return true
	}
	if s.Foreground.Kind == FGUnknown {
		return (s.Foreground.Saved != nil && s.Foreground.Saved.Kind != FGNone) || len(s.ChildrenBusy) > 0
	}
	if s.Foreground.Kind != FGNone {
		return true
	}
	return len(s.ChildrenBusy) > 0
}

// ReduceResult describes pure side-effect outputs produced by Reduce.
type ReduceResult struct {
	PreviousInputs     map[string]model.PendingInput
	PhaseChanged       bool
	OldPhase           model.SessionPhase
	NewPhase           model.SessionPhase
	DirectoryDirty     bool
	DirectoryImmediate bool
	QueueDirty         bool
	QuotaExhausted     bool
	Events             []model.SessionEvent
	Notification       *model.HostNotification

	TriggerFlushOnIdle bool
}

type AttachResult struct {
	Detail           model.SessionDetail
	HeadSeq          uint64
	WillSendSnapshot bool
	ReplayFromSeq    uint64
	ReplayToSeq      uint64
	Snapshot         *model.SessionSnapshot
	ReplayEvents     []model.SessionEvent
	Sub              *SessionSubscriber
}

func (k *Kernel) AttachSession(subID, sessionID string, afterSeq uint64, preferSnapshot bool, maxReplay uint32) (*AttachResult, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return nil, model.NewError(model.ErrorCodeNotFound, "session not found: "+sessionID)
	}
	actor.FlushEvents()
	now := k.clk.NowMs()

	// A saved window may predate provider activity during withdrawal.
	actor.mu.Lock()
	rec := actor.state.Record
	readHead := rec.HeadSeq
	needHydrate := !actor.state.Hydrated && rec.NativeID != ""
	actor.mu.Unlock()
	if needHydrate {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		page, err := k.page(ctx, rec, driver.HistoryPageReq{SessionID: sessionID, NativeID: rec.NativeID, Limit: 40})
		cancel()
		if err == nil {
			actor.mu.Lock()
			if k.currentActorLocked(actor) && !actor.state.Hydrated && actor.state.Record.NativeID == rec.NativeID {
				if err := actor.hydrateLocked(page, readHead, now); err != nil {
					actor.mu.Unlock()
					return nil, err
				}
				k.settleHistoryLocked(actor, page, now)
			}
			actor.mu.Unlock()
		}
	}

	actor.mu.Lock()
	if !k.currentActorLocked(actor) {
		actor.mu.Unlock()
		return nil, model.NewError(model.ErrorCodeNotFound, "session hidden")
	}
	// Even a failed read can expose the withdrawal gap to clients.
	// Persist that boundary so a later recovery (including after restart)
	// cannot reuse a sequence already acknowledged by a phone.
	if s := actor.state; s.hasReservedHead() && !s.Record.SourceReadOnly {
		snap := actor.SnapshotLocked(now)
		if err := actor.st.SaveSessionSnapshot(&snap); err != nil {
			actor.mu.Unlock()
			return nil, err
		}
		s.reservedHead = 0
	}
	if rec.SourceReadOnly {
		preferSnapshot = true
	}
	sub := &SessionSubscriber{
		ID:   subID,
		Ch:   make(chan model.SessionEvent, 256),
		done: make(chan struct{}),
	}
	if old := actor.subs[subID]; old != nil {
		old.Close()
	}
	actor.subs[subID] = sub
	headSeq := actor.state.Record.HeadSeq
	detail := actor.DetailLocked()

	needSnap := preferSnapshot || afterSeq > headSeq || afterSeq == 0 || (maxReplay > 0 && headSeq > afterSeq && headSeq-afterSeq > uint64(maxReplay))
	var snap *model.SessionSnapshot
	var replay []model.SessionEvent
	replayFrom, replayTo := headSeq+1, headSeq

	if needSnap {
		s := actor.SnapshotLocked(now)
		snap = &s
		replayFrom = headSeq
		replayTo = headSeq
	} else if afterSeq < headSeq {
		actor.mu.Unlock()
		k.syncHotSessions()
		evs, readErr := k.st.ListEventsAfter(sessionID, afterSeq, int(maxReplay))
		// A group commit may still be pending. Never advertise a replay range
		// that is not backed by the exact sequence captured under the actor lock.
		complete := readErr == nil && uint64(len(evs)) == headSeq-afterSeq
		for i, ev := range evs {
			if ev.Seq != afterSeq+uint64(i)+1 || ev.SessionID != sessionID {
				complete = false
				break
			}
		}
		if !complete {
			actor.mu.Lock()
			current := actor.SnapshotLocked(k.clk.NowMs())
			actor.mu.Unlock()
			return &AttachResult{Detail: current.Detail, HeadSeq: current.SnapshotSeq, WillSendSnapshot: true, ReplayFromSeq: current.SnapshotSeq, ReplayToSeq: current.SnapshotSeq, Snapshot: &current, Sub: sub}, nil
		}
		// Replay historical patches intact. AttachResult.Detail is the
		// authoritative state at the ReplayComplete boundary.
		return &AttachResult{
			Detail:           detail,
			HeadSeq:          headSeq,
			WillSendSnapshot: false,
			ReplayFromSeq:    afterSeq + 1,
			ReplayToSeq:      headSeq,
			ReplayEvents:     evs,
			Sub:              sub,
		}, nil
	}
	actor.mu.Unlock()
	k.syncHotSessions()

	return &AttachResult{
		Detail:           detail,
		HeadSeq:          headSeq,
		WillSendSnapshot: needSnap,
		ReplayFromSeq:    replayFrom,
		ReplayToSeq:      replayTo,
		Snapshot:         snap,
		ReplayEvents:     replay,
		Sub:              sub,
	}, nil
}

// CommitAttach replaces the live subscription only after the caller has
// validated the staged replay. Events arriving during validation stay queued.
func (k *Kernel) CommitAttach(sessionID, subID string, staged *SessionSubscriber) error {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	actor.mu.Lock()
	defer actor.mu.Unlock()
	if actor.subs[staged.ID] != staged || staged.NeedsResync() {
		return model.NewError(model.ErrorCodeConflict, "session changed during attach")
	}
	delete(actor.subs, staged.ID)
	if old := actor.subs[subID]; old != nil {
		old.Close()
	}
	staged.ID = subID
	actor.subs[subID] = staged
	return nil
}

func (k *Kernel) DetachSession(subID, sessionID string) {
	if actor, ok := k.getActor(sessionID); ok {
		actor.Unsubscribe(subID)
		k.syncHotSessions()
	}
}

func (k *Kernel) FetchHistoryPage(ctx context.Context, sessionID, beforeCursor string, limit int) (driver.HistoryPageResult, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return driver.HistoryPageResult{}, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	actor.mu.Lock()
	rec := actor.state.Record
	nativeID := actor.state.Record.NativeID
	actor.mu.Unlock()
	page, err := k.page(ctx, rec, driver.HistoryPageReq{
		SessionID:    sessionID,
		NativeID:     nativeID,
		BeforeCursor: beforeCursor,
		Limit:        limit,
	})
	if active, ok := k.getActor(sessionID); !ok || active != actor {
		return driver.HistoryPageResult{}, model.NewError(model.ErrorCodeNotFound, "session hidden")
	}
	if rec.SourceReadOnly {
		return page, err
	}
	if err == nil && len(page.Items) > 0 {
		actor.mu.Lock()
		if !k.currentActorLocked(actor) {
			actor.mu.Unlock()
			return driver.HistoryPageResult{}, model.NewError(model.ErrorCodeNotFound, "session hidden")
		}
		actor.state.indexPage(page.Items)
		// Cursors describe the provider page. Only remap the display ID.
		page.Items = append([]model.Item(nil), page.Items...)
		for i, it := range page.Items {
			if _, ok := actor.state.ItemIndex[it.ItemID]; !ok {
				if bindPageAlias(actor.state, it, rec.HeadSeq) < 0 && it.MessageOccurrence > 0 && it.TurnID != "" && !it.FallbackID {
					if actor.state.pagedMessages == nil {
						actor.state.pagedMessages = make(map[messageIdentity]string)
					}
					actor.state.pagedMessages[identityOf(it)] = it.ItemID
				}
			}
			if idx, ok := actor.state.ItemIndex[it.ItemID]; ok {
				row := actor.state.Items[idx]
				if row.ProviderItemID != "" && row.ProviderItemID == it.ItemID {
					page.Items[i].ProviderItemID = it.ItemID
					page.Items[i].ItemID = row.ItemID
				}
			}
			if !actor.state.Record.SourceReadOnly {
				recordReferencedFilesFromItem(actor.state, it)
			}
		}
		k.settleHistoryLocked(actor, page, k.clk.NowMs())
		actor.mu.Unlock()
	}
	return page, err
}

// MergeDraftCAS implements lockless non-destructive CAS draft merging.
func MergeDraftCAS(cur model.SessionDraft, reqText string, reqAtts []model.AttachmentRef, baseRev uint64, deviceID string, nowMs int64) (model.SessionDraft, bool) {
	sameDevice := deviceID != "" && cur.UpdatedByDevice == deviceID
	empty := cur.Text == "" && len(cur.Attachments) == 0
	if cur.Rev > 0 && baseRev > 0 && baseRev < cur.Rev && empty && sameDevice {
		return cur, true
	}
	next := cur
	next.Rev = cur.Rev + 1
	next.UpdatedByDevice = deviceID
	next.UpdatedAtMs = nowMs

	if empty || baseRev == cur.Rev || sameDevice {
		next.Text = reqText
		next.Attachments = append([]model.AttachmentRef(nil), reqAtts...)
		return next, false
	}

	// A merge belongs to both writers. A delayed save from the submitting
	// device must not treat unseen peer attachments as its own.
	next.UpdatedByDevice = ""
	curT := strings.TrimSpace(cur.Text)
	reqT := strings.TrimSpace(reqText)
	switch {
	case curT == "":
		next.Text = reqText
	case reqT == "" || curT == reqT:
		next.Text = cur.Text
	default:
		next.Text = cur.Text + "\n---\n" + reqText
	}

	seen := make(map[string]bool, len(cur.Attachments)+len(reqAtts))
	union := make([]model.AttachmentRef, 0, len(cur.Attachments)+len(reqAtts))
	for _, a := range cur.Attachments {
		if !seen[a.BlobID] {
			seen[a.BlobID] = true
			union = append(union, a)
		}
	}
	for _, a := range reqAtts {
		if !seen[a.BlobID] {
			seen[a.BlobID] = true
			union = append(union, a)
		}
	}
	next.Attachments = union
	return next, true
}

func (s *SessionState) setQueuePauseSource(system, quota bool) {
	s.QueuePausedBySystem = system
	s.Queue.PausedBySystem = system
	s.Queue.PausedForQuota = quota
}

// ClearDraftOnSubmit also accepts a racing save of the submitted text by this device.
func ClearDraftOnSubmit(cur model.SessionDraft, clearDraft bool, baseDraftRev uint64, deviceID, submittedText string, nowMs int64) (model.SessionDraft, bool) {
	if !clearDraft || baseDraftRev < cur.LastPullRev {
		return cur, false
	}
	empty := baseDraftRev == 0 && cur.Text == "" && len(cur.Attachments) == 0
	sameSave := len(cur.Attachments) == 0 && deviceID != "" && cur.UpdatedByDevice == deviceID && strings.TrimSpace(cur.Text) == strings.TrimSpace(submittedText)
	if baseDraftRev != cur.Rev && !empty && !sameSave {
		return cur, false
	}
	return model.SessionDraft{
		SessionID:       cur.SessionID,
		Text:            "",
		Attachments:     []model.AttachmentRef{},
		Rev:             cur.Rev + 1,
		UpdatedByDevice: deviceID,
		UpdatedAtMs:     nowMs,
	}, true
}

func removeQueueItemByID(q *model.QueueState, itemID string) bool {
	for i, it := range q.Items {
		if it.ItemID == itemID {
			q.Items = append(q.Items[:i], q.Items[i+1:]...)
			for j := range q.Items {
				q.Items[j].Position = int64(j)
			}
			q.Version++
			return true
		}
	}
	return false
}

func (s *SessionState) restoreQueueItemQueued(fg ForegroundSlot, nowMs int64) bool {
	q := &s.Queue
	for i := range q.Items {
		it := q.Items[i]
		if it.ItemID == fg.QueueItemID && it.TurnID == fg.TurnID {
			r := s.receipts[queueVersion{it.ItemID, it.EditRev}]
			if r != nil && r.disposition == model.SubmitDispositionDispatching && r.turnID == fg.TurnID {
				r.resetDelivery()
			}
			q.Items[i].State = model.QueueItemStateQueued
			q.Items[i].TurnID = ""
			q.Items[i].ClientTurnToken = ""
			q.Items[i].UpdatedAtMs = nowMs
			q.Version++
			return true
		}
	}
	return false
}

func clearFlushOnIdle(q *model.QueueState, nowMs int64) bool {
	changed := false
	for i := range q.Items {
		if q.Items[i].FlushOnIdle {
			q.Items[i].FlushOnIdle = false
			q.Items[i].UpdatedAtMs = nowMs
			changed = true
		}
	}
	if changed {
		q.Version++
	}
	return changed
}

// FindPendingFlushItem returns the index of the first QUEUED item marked FlushOnIdle (#520).
func FindPendingFlushItem(s *SessionState) (int, bool) {
	for i, it := range s.Queue.Items {
		if it.FlushOnIdle && s.canDispatchItem(it) {
			return i, true
		}
	}
	return -1, false
}

func capabilitiesEqual(a, b model.Capabilities) bool {
	if a.InteractiveInput != b.InteractiveInput || a.InteractiveApproval != b.InteractiveApproval ||
		a.StreamingGranularity != b.StreamingGranularity ||
		a.StructuredDiff != b.StructuredDiff ||
		a.SubagentGraph != b.SubagentGraph ||
		a.Artifacts != b.Artifacts ||
		a.Interrupt != b.Interrupt ||
		a.Steer != b.Steer ||
		a.SendMessage != b.SendMessage ||
		a.CreateSession != b.CreateSession ||
		a.AttachExistingDesktop != b.AttachExistingDesktop ||
		a.HistoryPagination != b.HistoryPagination ||
		a.MessageQueue != b.MessageQueue ||
		a.FileAccess != b.FileAccess ||
		a.Automations != b.Automations ||
		a.CanRenameSession != b.CanRenameSession ||
		a.CanPinSession != b.CanPinSession ||
		a.CanArchiveSession != b.CanArchiveSession ||
		a.CanDeleteSession != b.CanDeleteSession ||
		a.ModelScope != b.ModelScope ||
		a.SlashCommandScope != b.SlashCommandScope ||
		a.PermissionScope != b.PermissionScope ||

		a.TurnLifecycleEvents != b.TurnLifecycleEvents ||
		len(a.SupportedAttachments) != len(b.SupportedAttachments) {
		return false
	}
	for i := range a.SupportedAttachments {
		if a.SupportedAttachments[i] != b.SupportedAttachments[i] {
			return false
		}
	}
	return true
}
