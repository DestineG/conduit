package kernel

import (
	"context"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/agent"
	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/clock"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/projection"
	"github.com/conduit-dev/conduit/gateway/internal/quota"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/conduit-dev/conduit/gateway/internal/usage"
	"github.com/conduit-dev/conduit/gateway/internal/vfs"
	"github.com/conduit-dev/conduit/gateway/internal/workspace"
)

// Kernel is the central Conduit v3 orchestrator owning SessionActors, Fact ingestion,
// asynchronous Effect Runner, source policy, and all business commands.
type Kernel struct {
	baseCtx        context.Context
	bindingMu      sync.Mutex // Serializes discovery, ownership changes and reconcile application.
	reconcileMu    sync.Mutex
	reconcileSlots map[[2]string]*reconcileSlot
	st             *store.Store
	clk            clock.Clock
	resolver       *workspace.Resolver
	agents         *agent.Registry
	collector      *usage.Collector
	quotas         *quota.Service
	history        *sources.History
	policyMu       sync.RWMutex
	policies       map[string]model.DataSource
	applying       sync.Mutex
	writes         map[string]int
	publishing     sync.Mutex
	proj           *projection.Engine
	vfsSvc         *vfs.Service
	logger         *log.Logger

	creates sync.Map // device/command digest -> *createCall
	mu      sync.RWMutex
	actors  map[string]*SessionActor
	quota   quotaRefresh
	stopCh  chan struct{}
	closed  bool
}

func New(
	st *store.Store,
	clk clock.Clock,
	res *workspace.Resolver,
	reg *agent.Registry,
	proj *projection.Engine,
	vfsSvc *vfs.Service,
	logger *log.Logger,
) *Kernel {
	if clk == nil {
		clk = clock.Real()
	}
	if res == nil {
		res = workspace.NewResolver()
	}
	if logger == nil {
		logger = log.Default()
	}
	k := &Kernel{
		st:       st,
		clk:      clk,
		resolver: res,
		agents:   reg, policies: map[string]model.DataSource{}, writes: map[string]int{},
		proj:   proj,
		vfsSvc: vfsSvc,
		logger: logger,
		actors: make(map[string]*SessionActor),
		stopCh: make(chan struct{}),
	}
	k.quota.ctx, k.quota.cancel = context.WithCancel(context.Background())
	k.baseCtx = k.quota.ctx
	k.history = sources.NewHistory(st, reg)
	k.collector = usage.New(st, reg, k.publishAgent)
	k.quotas = quota.New(st, reg, k.publishAgent, k.recoverQuota)
	reg.SetBusyChecker(func(sourceID string) bool {
		k.mu.RLock()
		actors := make([]*SessionActor, 0, len(k.actors))
		for _, a := range k.actors {
			actors = append(actors, a)
		}
		k.mu.RUnlock()
		for _, a := range actors {
			a.mu.Lock()
			if !k.currentActorLocked(a) {
				a.mu.Unlock()
				continue
			}
			match := a.state.Record.SourceID == sourceID
			busy := false
			if match {
				if a.state.Foreground.Kind != FGNone || len(a.state.ChildrenBusy) > 0 || len(a.state.PendingApprovals) > 0 || len(a.state.PendingInputs) > 0 {
					busy = true
				}
			}
			a.mu.Unlock()
			if busy {
				return true
			}
		}
		return false
	})
	return k
}

func (k *Kernel) Store() *store.Store            { return k.st }
func (k *Kernel) Agents() *agent.Registry        { return k.agents }
func (k *Kernel) Projection() *projection.Engine { return k.proj }
func (k *Kernel) VFS() *vfs.Service              { return k.vfsSvc }

// Bootstrap loads persisted workspaces, sources, sessions, queues, drafts, and annotations
// into memory, marks crashed DISPATCHING queue items NEEDS_CONFIRM, and starts background lease reaping.
func (k *Kernel) Bootstrap(ctx context.Context) error {
	// A persisted interrupt cannot prove that the cancellation succeeded.
	// Resolve it before loading any actors, including currently hidden sources.
	if err := k.st.RecoverPendingFlushes("中断结果未知，请确认消息是否已送达后再重试"); err != nil {
		return err
	}
	// Approval replies belong to the issuing RPC connection. No request
	// handle survives a restart, even if its lease has time remaining.
	pending, err := k.st.ListPendingApprovals("")
	if err != nil {
		return err
	}
	for _, ap := range pending {
		if a, ok := k.getActor(ap.SessionID); ok {
			a.mu.Lock()
			_, live := a.state.PendingApprovals[ap.ApprovalID]
			a.mu.Unlock()
			if live {
				continue
			}
		}
		ap.State = model.ApprovalStateExpired
		ap.Version++
		ap.ResolvedAtMs = k.clk.NowMs()
		if err := k.st.UpsertApproval(&ap); err != nil {
			return err
		}
	}
	// 1. Load workspaces (filtering out any newly denied workspaces such as Documents/Codex/**; #419)
	if wsList, err := k.st.ListWorkspaces(true); err == nil {
		for _, w := range wsList {
			if w.Kind != model.WorkspaceKindVirtual && k.resolver.IsDenied(w.CanonicalPath) {
				continue
			}
			k.proj.SetWorkspace(w)
		}
	}
	if err := k.LoadSources(ctx); err != nil {
		return err
	}
	// 3. Load persisted sessions
	annotations, _ := k.st.ListAnnotations()
	sessions, err := k.st.ListSessions(false)
	if err != nil {
		return err
	}
	var restored []*SessionActor
	used := make(map[string]bool)
	for _, rec := range sessions {
		if _, ok := k.agents.Driver(rec.AgentID); !ok {
			continue
		}
		if rec.SourceReadOnly {
			rec.WorkspaceID = ""
			rec.WorkspaceRoot = ""
		}
		if rec.WorkspaceRoot != "" && !k.virtualWorkspace(rec.WorkspaceID) {
			var id, root string
			if ws := k.resolver.Resolve(rec.WorkspaceRoot); ws != nil {
				id, root = ws.WorkspaceID, ws.CanonicalPath
				if rec.Origin == model.SessionOriginManaged || rec.WorkspaceID != id || rec.WorkspaceRoot != root {
					_ = k.st.UpsertWorkspace(ws)
					k.proj.SetWorkspace(*ws)
				}
			}
			// Execution needs the managed execution directory even when grouping fails.
			if rec.Origin == model.SessionOriginManaged {
				root = rec.WorkspaceRoot
			}
			if rec.WorkspaceID != id || rec.WorkspaceRoot != root {
				rec.WorkspaceID, rec.WorkspaceRoot = id, root
				_ = k.st.UpsertSession(&rec)
			}
		}
		used[rec.WorkspaceID] = true
		actor := k.hydrateSession(rec, annotations)
		restored = append(restored, actor)
	}
	if list, err := k.st.ListWorkspaces(true); err == nil {
		for _, w := range list {
			if used[w.WorkspaceID] || w.Kind == model.WorkspaceKindVirtual {
				continue
			}
			ws := k.resolver.Resolve(w.CanonicalPath)
			_, statErr := os.Stat(w.CanonicalPath)
			if k.resolver.IsDenied(w.CanonicalPath) || os.IsNotExist(statErr) || (ws != nil && ws.WorkspaceID != w.WorkspaceID) {
				if err := k.st.DeleteWorkspace(w.WorkspaceID); err != nil {
					return err
				}
				k.proj.RemoveWorkspace(w.WorkspaceID)
			}
		}
	}
	// Restore the dispatch gate before publishing action masks.
	if err := k.restoreInputNotifications(); err != nil {
		return err
	}
	for _, actor := range restored {
		actor.mu.Lock()
		if !k.currentActorLocked(actor) {
			actor.mu.Unlock()
			continue
		}
		// Crash recovery: any DISPATCHING queue item without client_turn_token -> NEEDS_CONFIRM.
		changed := false
		for i := range actor.state.Queue.Items {
			if actor.state.Queue.Items[i].State == model.QueueItemStateDispatching {
				actor.state.Queue.Items[i].State = model.QueueItemStateNeedsConfirm
				changed = true
			}
		}
		if changed {
			actor.state.Queue.Version++
			_ = k.st.SaveQueueState(actor.state.Queue)
		}
		RefreshDerivedFlags(actor.state)
		var initPhRes ReduceResult
		updatePhase(actor.state, k.clk.NowMs(), &initPhRes)
		row := BuildSessionRow(actor.state)
		canSend := actor.state.Record.Capabilities.SendMessage
		k.proj.UpsertSessionRow(row, canSend, false)
		actor.mu.Unlock()
	}

	k.mu.Lock()
	if k.closed {
		k.mu.Unlock()
		return context.Canceled
	}
	// Admit background loops together, after hydration and before Close can wait.
	k.quota.wg.Go(func() { k.collector.Run(k.baseCtx) })
	k.quota.wg.Go(k.discoverLoop)
	k.quota.wg.Go(k.quotaLoop)
	k.quota.wg.Go(k.leaseReaperLoop)
	k.quota.wg.Go(func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			_ = k.st.PruneIdempotency(time.Now().Add(-24 * time.Hour).UnixMilli())
			if k.vfsSvc != nil {
				k.vfsSvc.CleanupUploads(time.Now())
			}
			select {
			case <-ticker.C:
			case <-k.stopCh:
				return
			}
		}
	})
	k.mu.Unlock()
	return nil
}

func (k *Kernel) Close() {
	k.mu.Lock()
	if k.closed {
		k.mu.Unlock()
		return
	}
	k.closed = true
	close(k.stopCh)
	k.quota.cancel()
	k.mu.Unlock()
	k.quota.wg.Wait()
	k.agents.Close()
	k.mu.RLock()
	actors := make([]*SessionActor, 0, len(k.actors))
	for _, a := range k.actors {
		actors = append(actors, a)
	}
	k.mu.RUnlock()
	for _, a := range actors {
		a.Close()
	}
	k.proj.Close()
}

func (k *Kernel) leaseReaperLoop() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-k.stopCh:
			return
		case <-ticker.C:
			k.reapLeases(k.clk.NowMs())
		}
	}
}

func (k *Kernel) reapLeases(now int64) {
	k.mu.RLock()
	list := make([]*SessionActor, 0, len(k.actors))
	for _, a := range k.actors {
		list = append(list, a)
	}
	k.mu.RUnlock()
	var changedBusy []string
	var changedTasks []string

	for _, a := range list {
		a.mu.Lock()
		if !k.currentActorLocked(a) {
			a.mu.Unlock()
			continue
		}
		wasExtBusy := a.state.IsExternallyBusy()
		res1 := CheckStartingTimeout(a.state, now)
		res2 := CheckCancellingTimeout(a.state, now)
		res3 := CheckExternalTurnNoEvidenceTimeout(a.state, now)
		res4 := CheckExpiredTasks(a.state, now)
		for _, r := range []ReduceResult{res1, res2, res3} {
			if len(r.Events) > 0 {
				a.appendEventsLocked(r.Events)
			}
		}
		if res1.QueueDirty || res2.QueueDirty || res3.QueueDirty {
			_ = k.st.SaveQueueState(a.state.Queue)
		}
		a.ensureDequeueScheduledLocked(now)
		nowExtBusy := a.state.IsExternallyBusy()

		sid := a.state.Record.SessionID
		row := BuildSessionRow(a.state)
		canSend := a.state.Record.Capabilities.SendMessage
		if wasExtBusy != nowExtBusy {
			changedBusy = append(changedBusy, sid)
		}
		if res4.DirectoryDirty {
			changedTasks = append(changedTasks, sid)
		}
		if res1.DirectoryDirty || res2.DirectoryDirty || res3.DirectoryDirty || res4.DirectoryDirty {
			k.proj.UpsertSessionRow(row, canSend, res1.DirectoryImmediate || res2.DirectoryImmediate || res3.DirectoryImmediate || res4.DirectoryImmediate)
		}
		for _, r := range []ReduceResult{res1, res2, res3} {
			if r.Notification != nil {
				r.Notification.NotifID = ids.NewPrefixed("ntf")
				k.proj.PublishNotification(*r.Notification)
			}
		}
		a.mu.Unlock()
	}
	for _, sid := range changedBusy {
		k.propagateChildBusy(sid)
	}
	for _, sid := range changedTasks {
		k.propagateChildTasks(sid)
	}

	k.syncHotSessions()
}

// syncHotSessions pushes currently hot native session IDs (attached, non-None Foreground, or ChildrenBusy)
// to every active driver Runtime implementing driver.HotSessionHintSetter (#408, #409, #459).
func (k *Kernel) syncHotSessions() {
	activeRTs := k.agents.ListActiveRuntimes()
	if len(activeRTs) == 0 {
		return
	}
	k.mu.RLock()
	list := make([]*SessionActor, 0, len(k.actors))
	for _, a := range k.actors {
		list = append(list, a)
	}
	k.mu.RUnlock()

	bySource := make(map[string][]string, len(activeRTs))
	for _, a := range list {
		a.mu.Lock()
		if !k.currentActorLocked(a) {
			a.mu.Unlock()
			continue
		}
		_, hasPendingFlush := FindPendingFlushItem(a.state)
		needsConfirmation := false
		for _, item := range a.state.Queue.Items {
			if item.State == model.QueueItemStateNeedsConfirm {
				needsConfirmation = true
				break
			}
		}
		isHot := needsConfirmation || a.state.Foreground.Kind != FGNone ||
			len(a.state.ChildrenBusy) > 0 ||
			len(a.staleInputs) > 0 || len(a.state.PendingInputs) > 0 ||
			len(a.state.LiveTasks) > 0 ||
			len(a.state.ChildrenTasks) > 0 ||
			hasPendingFlush ||
			len(a.subs) > 0
		sourceID := a.state.Record.SourceID
		nativeID := a.state.Record.NativeID
		a.mu.Unlock()
		if isHot && sourceID != "" && nativeID != "" {
			bySource[sourceID] = append(bySource[sourceID], nativeID)
		}
	}
	for sourceID, rt := range activeRTs {
		if setter, ok := rt.(driver.HotSessionHintSetter); ok {
			setter.SetHotSessions(bySource[sourceID])
		}
	}
}

const steerConfirmationReason = "插话结果未知，请确认消息是否已送达后再重试"

// A lost reply cannot distinguish acceptance from rejection. Keep the latest
// payload, including any edit made after the submitted revision, for review.
func (k *Kernel) recoverQueuedSteers(q *model.QueueState) {
	changed := false
	for i := range q.Items {
		it := &q.Items[i]
		if it.SteerRev != nil {
			it.SteerRev = nil
			it.State = model.QueueItemStateNeedsConfirm
			it.FlushOnIdle = false
			changed = true
		}
	}
	if !changed {
		return
	}
	if !q.Paused {
		q.Paused = true
		q.PausedBySystem = true
		q.PausedForQuota = false
		q.PausedReason = steerConfirmationReason
	}
	q.Version++
	if err := k.st.SaveQueueState(*q); err != nil {
		k.logger.Printf("persist queued steer recovery: %v", err)
	}
}

func (k *Kernel) hydrateSession(rec model.SessionRecord, annotations map[string]model.SessionAnnotation) *SessionActor {
	// #383 P0-3 + #534/#535: Always refresh capabilities from the registered driver for non-readonly
	// sessions on startup and persist back to SQLite so upgraded gateways never retain stale
	// capabilities (e.g. old Antigravity rows with Interrupt=GracefulRPC, Steer=false).
	if rec.SourceReadOnly {
		restrict(&rec)
	}
	if rec.ReadonlyHint == "" && rec.AgentID != "" {
		if drv, ok := k.agents.Driver(rec.AgentID); ok {
			freshCaps := drv.Capabilities().ForSessionKind(rec.Kind)
			if !capabilitiesEqual(rec.Capabilities, freshCaps) {
				rec.Capabilities = freshCaps
				_ = k.st.UpsertSession(&rec)
			}
		}
	}
	// #415: Always ensure driver default authorized roots (e.g. Antigravity brain/<NativeID>)
	// are merged for migrated or cold-hydrated sessions so desktop media thumbnails resolve immediately.
	if !rec.SourceReadOnly && rec.AgentID != "" && rec.NativeID != "" {
		if drv, ok := k.agents.Driver(rec.AgentID); ok {
			if prov, ok := drv.(driver.AuthorizedRootsProvider); ok {
				rec.AuthorizedRoots = mergeUniqueRoots(rec.AuthorizedRoots, prov.DefaultAuthorizedRoots(rec.NativeID))
			}
		}
	}
	rec.Capabilities = rec.Capabilities.ForSessionKind(rec.Kind)
	st := NewSessionState(rec)
	st.RemoteArchived = rec.RemoteArchived
	if ann, ok := annotations[rec.SessionID]; ok {
		a := ann
		st.Annotation = &a
	}
	if qs, err := k.st.LoadQueueState(rec.SessionID); !rec.SourceReadOnly && err == nil {
		k.recoverQueuedSteers(&qs)
		st.Queue = qs
		st.QueuePausedBySystem = qs.PausedBySystem
		if qs.QuotaBlocked {
			st.AttentionFlags |= model.AttentionQuota
			st.BlockedModel = qs.BlockedModel
			st.RuntimeBlocked = true
			st.RuntimeBlockKind = "quota"
			st.RuntimeBlockReason = "桌面额度已耗尽"
			st.Phase = model.SessionPhaseBlocked
		}
	}
	if dr, err := k.st.GetDraft(rec.SessionID); !rec.SourceReadOnly && err == nil && dr != nil {
		st.Draft = *dr
	}
	if lin, err := k.st.GetSessionLineage(rec.SessionID); err == nil && lin != nil {
		st.Lineage = *lin
	}

	if rec.WorkspaceID != "" {
		if wsList, err := k.st.ListWorkspaces(true); err == nil {
			for _, w := range wsList {
				if w.WorkspaceID == rec.WorkspaceID {
					st.WorkspaceName = w.DisplayName
					break
				}
			}
		}
	}
	if !rec.SourceReadOnly {
		k.restoreWindow(st)
	}
	// #383 P0-2: Cold migrated sessions with empty Items MUST mark HasOlder=true so first AttachSession hydrates history!
	if len(st.Items) == 0 && rec.NativeID != "" {
		st.History.HasOlder = true
	}
	RefreshDerivedFlags(st)
	actor := NewSessionActor(k.st, st, k.tryDequeue)
	actor.currentEvidence = k.quotas.EvidenceReader(rec.AgentID)
	if st.Queue.QuotaBlocked {
		st.BlockedAtEvidenceRev = actor.currentEvidence()
	}
	k.mu.Lock()
	rt := k.agents.ObserveStartup(rec.SourceID, func(rt driver.Runtime) { k.reconcileStartup(rec.SessionID, actor, rt) })
	// Publish with ownership already installed. Runtime loss takes
	// the same registry lock when snapshotting its target actors.
	st.importLiveTurns(rt, k.clk.NowMs())
	if reporter, ok := rt.(driver.LiveApprovalReporter); ok && !rec.SourceReadOnly {
		for _, ap := range reporter.LiveApprovals(rec.NativeID) {
			ap.SessionID = rec.SessionID
			st.PendingApprovals[ap.ApprovalID] = ap
			_ = k.st.UpsertApproval(&ap)
		}
		updatePhase(st, k.clk.NowMs(), &ReduceResult{})
	}
	if reporter, ok := rt.(driver.LiveInputReporter); ok && !rec.SourceReadOnly {
		for _, in := range reporter.LiveInputs(rec.NativeID) {
			st.PendingInputs[in.RequestID] = cloneInput(in)
		}
		updatePhase(st, k.clk.NowMs(), &ReduceResult{})
	}
	if old := k.actors[rec.SessionID]; old != nil {
		old.superseded.Store(true)
	}
	k.actors[rec.SessionID] = actor
	k.mu.Unlock()
	return actor
}

func (k *Kernel) getActor(sessionID string) (*SessionActor, bool) {
	k.mu.RLock()
	a, ok := k.actors[sessionID]
	k.mu.RUnlock()
	return a, ok
}

// A live RPC dies with its process. Transcript questions can survive a
// gateway restart and must wait for an authoritative (possibly empty) scan.
func (k *Kernel) restoreInputNotifications() error {
	unread, err := k.st.UnreadInputNotifications()
	if err != nil {
		return err
	}
	for sid, notifications := range unread {
		if a, ok := k.getActor(sid); ok {
			a.mu.Lock()
			if !k.currentActorLocked(a) {
				a.mu.Unlock()
				continue
			}
			a.staleInputs = make([]string, 0, len(notifications))
			for _, n := range notifications {
				a.staleInputs = append(a.staleInputs, n.NotifID)
			}
			if a.state.Record.Capabilities.InteractiveInput == model.InputCapabilityNativeRPC {
				k.reconcileInputNotificationsLocked(a, nil)
			} else {
				a.state.AwaitingInputScan = len(notifications) > 0
				// A reconnect before the first scan must not look like an empty scan.
				for _, n := range notifications {
					reqID, ok := strings.CutPrefix(n.NotifID, "input:"+sid+":")
					if !ok || reqID == "" {
						continue
					}
					a.state.PendingInputs[reqID] = model.PendingInput{
						RequestID: reqID, Title: n.Title, Summary: "正在核对桌面端选择状态…",
						ReplyMode: model.InputReplyModeDesktopOnly, DesktopHint: "正在同步桌面端最新状态，请稍候",
						Incomplete: true, Source: model.InputSourceTranscript,
					}
				}
			}
			a.mu.Unlock()
		} else {
			for _, n := range notifications {
				_, _ = k.AckNotification(n.NotifID, sid, "", false)
			}
		}
	}
	return nil
}

func (k *Kernel) reconcileStartup(id string, a *SessionActor, rt driver.Runtime) {
	// Wait for publication, then recheck ownership under the actor lock.
	k.mu.RLock()
	current := k.actors[id] == a
	k.mu.RUnlock()
	if !current {
		return
	}
	a.mu.Lock()
	s := a.state
	if !k.currentActorLocked(a) || s.Record.SourceReadOnly {
		a.mu.Unlock()
		return
	}
	now := k.clk.NowMs()
	s.importLiveTurns(rt, now)
	var effects []func()
	if reporter, ok := rt.(driver.LiveApprovalReporter); ok {
		for _, ap := range reporter.LiveApprovals(s.Record.NativeID) {
			if _, exists := s.PendingApprovals[ap.ApprovalID]; !exists {
				ap.SessionID = s.Record.SessionID
				effects = append(effects, k.applyFactLocked(a, model.FactApprovalRequested{Approval: ap}, now))
			}
		}
	}
	if reporter, ok := rt.(driver.LiveInputReporter); ok {
		for _, in := range reporter.LiveInputs(s.Record.NativeID) {
			if prev, exists := s.PendingInputs[in.RequestID]; !exists || prev.Generation != in.Generation {
				effects = append(effects, k.applyFactLocked(a, model.FactInputRequested{Input: in}, now))
			}
		}
	}
	k.proj.UpsertSessionRow(BuildSessionRow(s), s.Record.Capabilities.SendMessage, true)
	a.mu.Unlock()
	for _, effect := range effects {
		effect()
	}
}
