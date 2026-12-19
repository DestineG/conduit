package kernel

import (
	"context"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/account"
	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/clock"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/projection"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/conduit-dev/conduit/gateway/internal/vfs"
	"github.com/conduit-dev/conduit/gateway/internal/workspace"
)

// Kernel is the central Conduit v3 orchestrator owning SessionActors, Fact ingestion,
// asynchronous Effect Runner, cross-account switching, and all business commands.
type Kernel struct {
	baseCtx        context.Context
	bindingMu      sync.Mutex // Serializes discovery, ownership changes and reconcile application.
	reconcileMu    sync.Mutex
	reconcileSlots map[[2]string]*reconcileSlot
	st             *store.Store
	clk            clock.Clock
	resolver       *workspace.Resolver
	accounts       *account.Service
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
	accSvc *account.Service,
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
		accounts: accSvc,
		proj:     proj,
		vfsSvc:   vfsSvc,
		logger:   logger,
		actors:   make(map[string]*SessionActor),
		stopCh:   make(chan struct{}),
	}
	k.quota.ctx, k.quota.cancel = context.WithCancel(context.Background())
	k.baseCtx = k.quota.ctx
	k.quota.last = make(map[string]time.Time)
	accSvc.SetQuotaRecoveryHook(k.OnAccountQuotaRecovered)
	accSvc.SetCallbacks(
		func(ch model.AccountLoginChallenge) {
			proj.PublishAccountLogin(ch)
		},
		func(upserted []model.Account, removed []string) {
			proj.SetAccounts(upserted, removed)
		},
	)
	// #378 P1-B: Protect runtime slots with live turns, open runs, pending approvals, or active logins.
	accSvc.Pool().SetBusyChecker(func(accountID string) bool {
		if accSvc.HasActiveLogin(accountID) {
			return true
		}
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
			match := a.state.Record.AccountID == accountID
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
func (k *Kernel) Accounts() *account.Service     { return k.accounts }
func (k *Kernel) Projection() *projection.Engine { return k.proj }
func (k *Kernel) VFS() *vfs.Service              { return k.vfsSvc }

// Bootstrap loads persisted workspaces, accounts, sessions, queues, drafts, and annotations
// into memory, marks crashed DISPATCHING queue items NEEDS_CONFIRM, and starts background lease reaping.
func (k *Kernel) Bootstrap(ctx context.Context) error {
	// 1. Load workspaces (filtering out any newly denied workspaces such as Documents/Codex/**; #419)
	if wsList, err := k.st.ListWorkspaces(true); err == nil {
		for _, w := range wsList {
			if w.Kind != model.WorkspaceKindVirtual && k.resolver.IsDenied(w.CanonicalPath) {
				continue
			}
			k.proj.SetWorkspace(w)
		}
	}
	// 2. Seed default accounts for registered drivers (#375 P1-3) & load accounts/agents into projection
	_ = k.accounts.EnsureDefaultAccountsForDrivers()
	if accs, err := k.accounts.ListAccounts(""); err == nil {
		k.proj.SetAccounts(accs, nil)
	}
	for _, drv := range k.accounts.Pool().ListDrivers() {
		info := drv.Info()
		info.DefaultAccountID = k.accounts.DefaultAccountID(drv.ID())
		k.proj.SetAgent(info)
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
		// #388 1(b): Re-clean persisted workspace_root on boot to fold or eliminate denied worktrees
		// (e.g. ~/.codex/worktrees/*/new-chat -> real repo or Unscoped).
		if rec.WorkspaceRoot != "" && !k.virtualWorkspace(rec.WorkspaceID) {
			var id, root string
			if ws := k.resolver.Resolve(rec.WorkspaceRoot); ws != nil {
				id, root = ws.WorkspaceID, ws.CanonicalPath
				if rec.Origin == model.SessionOriginManaged || rec.WorkspaceID != id || rec.WorkspaceRoot != root {
					_ = k.st.UpsertWorkspace(ws)
					k.proj.SetWorkspace(*ws)
				}
			}
			// Rebind needs the managed execution directory even when grouping fails.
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
	// Restore the dispatch gate before publishing action masks or launching a flush.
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
		_, hasPendingFlush := FindPendingFlushItem(actor.state)
		isLifecycle := actor.state.Record.Capabilities.TurnLifecycleEvents
		row := BuildSessionRow(actor.state)
		canSend := actor.state.Record.Capabilities.SendMessage
		k.proj.UpsertSessionRow(row, canSend, false)
		actor.mu.Unlock()
		// #526 P1-GW-6: Only auto-flush immediately on Bootstrap for TurnLifecycleEvents drivers;
		// snapshot drivers (Antigravity) wait for LS ActivityIdle observation via syncHotSessions!
		if hasPendingFlush && isLifecycle {
			go k.tryFlushPendingOnIdle(actor)
		}
	}

	// 4. Cold-discover sessions from all drivers asynchronously, pre-warm default runtimes,
	// and run idempotent 30-day historical token usage backfill (#388 #3).
	go k.coldDiscoverAll(ctx)
	go k.backfillUsageAll(ctx)
	k.mu.Lock()
	if k.closed {
		k.mu.Unlock()
		return context.Canceled
	}
	k.quota.wg.Add(2)
	k.mu.Unlock()
	go func() {
		defer k.quota.wg.Done()
		for _, drv := range k.accounts.Pool().ListDrivers() {
			defAcc := k.accounts.DefaultAccountID(drv.ID())
			if defAcc != "" {
				_, _ = k.accounts.AcquireRuntime(k.quota.ctx, defAcc)
			}
		}
		k.syncHotSessions()
		k.quotaLoop()
	}()
	// 5. Lease reaper ticker.
	go k.leaseReaperLoop()
	go func() {
		defer k.quota.wg.Done()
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
	}()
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
	actors := make([]*SessionActor, 0, len(k.actors))
	for _, a := range k.actors {
		actors = append(actors, a)
	}
	k.mu.Unlock()
	k.quota.wg.Wait()
	for _, a := range actors {
		a.Close()
	}
	k.accounts.Pool().Close()
	k.proj.Close()
}

func (k *Kernel) backfillUsageAll(ctx context.Context) {
	sinceMs := k.clk.Now().Add(-30 * 24 * time.Hour).UnixMilli()
	accs, err := k.accounts.ListAccounts("")
	if err != nil {
		return
	}
	insertedAny := false
	for _, acc := range accs {
		drv, ok := k.accounts.Pool().Driver(acc.AgentID)
		if !ok {
			continue
		}
		bf, ok := drv.(driver.UsageBackfiller)
		if !ok {
			continue
		}
		env, err := k.accounts.ResolveAccountEnv(acc.AccountID)
		if err != nil {
			continue
		}
		entries := bf.BackfillUsage(ctx, env, sinceMs)
		for _, e := range entries {
			if err := k.st.RecordUsage(e); err == nil {
				insertedAny = true
			}
		}
	}
	if insertedAny {
		if refreshed, err := k.accounts.ListAccounts(""); err == nil {
			k.proj.SetAccounts(refreshed, nil)
		}
	}
}

func (k *Kernel) coldDiscoverAll(ctx context.Context) {
	accs, err := k.accounts.ListAccounts("")
	if err != nil {
		return
	}
	for _, acc := range accs {
		drv, ok := k.accounts.Pool().Driver(acc.AgentID)
		if !ok {
			continue
		}
		env, err := k.accounts.ResolveAccountEnv(acc.AccountID)
		if err != nil {
			continue
		}
		facts, err := drv.ColdDiscover(ctx, env)
		if err != nil {
			continue
		}
		for _, f := range facts {
			k.IngestFact(f)
		}
	}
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
	var toSwitch []*SessionActor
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
		if a.state.PendingAccountSwitch != nil && CanSwitchAccountNow(a.state) {
			toSwitch = append(toSwitch, a)
		}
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
	for _, a := range toSwitch {
		go k.executePendingAccountSwitch(a)
	}
	k.syncHotSessions()
}

// syncHotSessions pushes currently hot native session IDs (attached, non-None Foreground, or ChildrenBusy)
// to every active driver Runtime implementing driver.HotSessionHintSetter (#408, #409, #459).
func (k *Kernel) syncHotSessions() {
	activeRTs := k.accounts.Pool().ListActiveRuntimes()
	if len(activeRTs) == 0 {
		return
	}
	k.mu.RLock()
	list := make([]*SessionActor, 0, len(k.actors))
	for _, a := range k.actors {
		list = append(list, a)
	}
	k.mu.RUnlock()

	byAccount := make(map[string][]string, len(activeRTs))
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
		accID := a.state.Record.AccountID
		nativeID := a.state.Record.NativeID
		a.mu.Unlock()
		if isHot && accID != "" && nativeID != "" {
			byAccount[accID] = append(byAccount[accID], nativeID)
		}
	}
	for accID, rt := range activeRTs {
		if setter, ok := rt.(driver.HotSessionHintSetter); ok {
			setter.SetHotSessions(byAccount[accID])
		}
	}
}

func (k *Kernel) hydrateSession(rec model.SessionRecord, annotations map[string]model.SessionAnnotation) *SessionActor {
	// #383 P0-3 + #534/#535: Always refresh capabilities from the registered driver for non-readonly
	// sessions on startup and persist back to SQLite so upgraded gateways never retain stale
	// capabilities (e.g. old Antigravity rows with Interrupt=GracefulRPC, Steer=false).
	if rec.ReadonlyHint == "" && rec.AgentID != "" {
		if drv, ok := k.accounts.Pool().Driver(rec.AgentID); ok {
			freshCaps := drv.Capabilities().ForSessionKind(rec.Kind)
			if !capabilitiesEqual(rec.Capabilities, freshCaps) {
				rec.Capabilities = freshCaps
				_ = k.st.UpsertSession(&rec)
			}
		}
	}
	// #415: Always ensure driver default authorized roots (e.g. Antigravity brain/<NativeID>)
	// are merged for migrated or cold-hydrated sessions so desktop media thumbnails resolve immediately.
	if rec.AgentID != "" && rec.NativeID != "" {
		if drv, ok := k.accounts.Pool().Driver(rec.AgentID); ok {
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
	if qs, err := k.st.LoadQueueState(rec.SessionID); err == nil {
		st.Queue = qs
		st.QueuePausedBySystem = qs.PausedBySystem
		if qs.Paused && qs.PausedBySystem && qs.PausedForQuota {
			st.AccountBlocked = true
			st.AccountBlockKind = "quota"
			st.AccountBlockReason = qs.PausedReason
			st.Phase = model.SessionPhaseBlocked
		}
	}
	if dr, err := k.st.GetDraft(rec.SessionID); err == nil && dr != nil {
		st.Draft = *dr
	}
	if lin, err := k.st.GetSessionLineage(rec.SessionID); err == nil && lin != nil {
		st.Lineage = *lin
	}
	if acc, err := k.accounts.GetAccount(rec.AccountID); err == nil {
		st.AccountLabel = account.EffectiveSwitchLabel(*acc, 1)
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
	if snap, err := k.st.GetSessionSnapshot(rec.SessionID); err == nil && snap != nil {
		st.Items = snap.Items
		if d, ok := k.accounts.Pool().Driver(rec.AgentID); ok {
			if cleaner, ok := d.(driver.SnapshotCleaner); ok {
				st.Items = cleaner.CleanSnapshotItems(st.Items)
			}
		}
		if len(st.Items) != len(snap.Items) {
			st.Record.HeadSeq++
			snap.Items = st.Items
			snap.SnapshotSeq = st.Record.HeadSeq
			snap.Detail.HeadSeq = st.Record.HeadSeq
			snap.GeneratedAtMs = k.clk.NowMs()
			if err := k.st.UpsertSession(&st.Record); err != nil {
				k.logger.Printf("persist scrubbed session head: %v", err)
			} else if err := k.st.SaveSessionSnapshot(snap); err != nil {
				k.logger.Printf("persist scrubbed snapshot: %v", err)
			}
		}
		for i, it := range st.Items {
			st.ItemIndex[it.ItemID] = i
		}
	}
	// #383 P0-2: Cold migrated sessions with empty Items MUST mark HasOlder=true so first AttachSession hydrates history!
	if len(st.Items) == 0 && rec.NativeID != "" {
		st.History.HasOlder = true
	}
	actor := NewSessionActor(k.st, st, k.tryDequeue)
	k.mu.Lock()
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
