package kernel

import (
	"context"
	"fmt"
	"log"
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
	st         *store.Store
	clk        clock.Clock
	resolver   *workspace.Resolver
	accounts   *account.Service
	proj       *projection.Engine
	vfsSvc     *vfs.Service
	logger     *log.Logger

	mu     sync.RWMutex
	actors map[string]*SessionActor
	stopCh chan struct{}
	closed bool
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

func (k *Kernel) Store() *store.Store          { return k.st }
func (k *Kernel) Accounts() *account.Service   { return k.accounts }
func (k *Kernel) Projection() *projection.Engine { return k.proj }
func (k *Kernel) VFS() *vfs.Service            { return k.vfsSvc }

// Bootstrap loads persisted workspaces, accounts, sessions, queues, drafts, and annotations
// into memory, marks crashed DISPATCHING queue items NEEDS_CONFIRM, and starts background lease reaping.
func (k *Kernel) Bootstrap(ctx context.Context) error {
	// 1. Load workspaces (filtering out any newly denied workspaces such as Documents/Codex/**; #419)
	if wsList, err := k.st.ListWorkspaces(true); err == nil {
		for _, w := range wsList {
			if w.Kind != model.WorkspaceKindVirtual && !strings.HasPrefix(w.CanonicalPath, "agy-project:") && k.resolver.IsDenied(w.CanonicalPath) {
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
	for _, rec := range sessions {
		// #388 1(b): Re-clean persisted workspace_root on boot to fold or eliminate denied worktrees
		// (e.g. ~/.codex/worktrees/*/new-chat -> real repo or Unscoped).
		if rec.WorkspaceRoot != "" && !strings.HasPrefix(rec.WorkspaceRoot, "agy-project:") {
			if ws := k.resolver.Resolve(rec.WorkspaceRoot); ws != nil {
				if rec.WorkspaceID != ws.WorkspaceID || rec.WorkspaceRoot != ws.CanonicalPath {
					rec.WorkspaceID = ws.WorkspaceID
					rec.WorkspaceRoot = ws.CanonicalPath
					_ = k.st.UpsertWorkspace(ws)
					k.proj.SetWorkspace(*ws)
					_ = k.st.UpsertSession(&rec)
				}
			} else if rec.WorkspaceID != "" || rec.WorkspaceRoot != "" {
				rec.WorkspaceID = ""
				rec.WorkspaceRoot = ""
				_ = k.st.UpsertSession(&rec)
			}
		}
		actor := k.hydrateSession(rec, annotations)
		actor.mu.Lock()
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
		actor.mu.Unlock()
		k.proj.UpsertSessionRow(row, canSend, false)
	}

	// 4. Cold-discover sessions from all drivers asynchronously, pre-warm default runtimes,
	// and run idempotent 30-day historical token usage backfill (#388 #3).
	go k.coldDiscoverAll(ctx)
	go k.backfillUsageAll(ctx)
	go func() {
		for _, drv := range k.accounts.Pool().ListDrivers() {
			defAcc := k.accounts.DefaultAccountID(drv.ID())
			if defAcc != "" {
				_, _ = k.accounts.AcquireRuntime(context.Background(), defAcc)
			}
		}
		k.syncHotSessions()
	}()
	// 5. Lease reaper ticker.
	go k.leaseReaperLoop()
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
	actors := make([]*SessionActor, 0, len(k.actors))
	for _, a := range k.actors {
		actors = append(actors, a)
	}
	k.mu.Unlock()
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
			now := k.clk.NowMs()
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
				a.mu.Unlock()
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
			}
			for _, sid := range changedBusy {
				k.propagateChildBusy(sid)
			}
			for _, sid := range changedTasks {
				k.propagateChildTasks(sid)
			}
			k.syncHotSessions()
		}
	}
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
		isHot := a.state.Foreground.Kind != FGNone ||
			len(a.state.ChildrenBusy) > 0 ||
			len(a.state.LiveTasks) > 0 ||
			len(a.state.ChildrenTasks) > 0 ||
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
	// #383 P0-3: Migrated v2 sessions have empty Capabilities ({}) in SQLite;
	// hydrate from the registered driver so SendMessage/ModelScope/Steer are accurate
	// and sessions are NOT misclassified into READONLY/Background!
	if !rec.Capabilities.SendMessage && rec.Capabilities.ModelScope == 0 && rec.AgentID != "" {
		if drv, ok := k.accounts.Pool().Driver(rec.AgentID); ok {
			rec.Capabilities = drv.Capabilities()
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
	st := NewSessionState(rec)
	if ann, ok := annotations[rec.SessionID]; ok {
		a := ann
		st.Annotation = &a
	}
	if qs, err := k.st.LoadQueueState(rec.SessionID); err == nil {
		st.Queue = qs
	}
	if dr, err := k.st.GetDraft(rec.SessionID); err == nil && dr != nil {
		st.Draft = *dr
	}
	if lin, err := k.st.GetSessionLineage(rec.SessionID); err == nil && lin != nil {
		st.Lineage = *lin
	}
	if acc, err := k.accounts.GetAccount(rec.AccountID); err == nil {
		st.AccountLabel = acc.Label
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

// IngestFact is the single entry point for all driver facts.
func (k *Kernel) IngestFact(fact model.Fact) {
	if fact == nil {
		return
	}
	now := k.clk.NowMs()

	// Host-level facts
	switch f := fact.(type) {
	case model.FactUsageObserved:
		_ = k.accounts.Ledger().Record(f)
		return
	case model.FactQuotaUpdated:
		if acc, err := k.st.GetAccount(f.AccountID); err == nil {
			acc.QuotaWindows = f.Windows
			acc.AsOfMs = f.AsOfMs
			acc.Stale = f.Stale
			acc.UpdatedAtMs = now
			_ = k.st.UpsertAccount(acc)
			k.proj.SetAccounts([]model.Account{*acc}, nil)
		}
		return
	case model.FactAccountStatusChanged:
		if acc, err := k.st.GetAccount(f.AccountID); err == nil {
			acc.State = f.State
			acc.StateReason = f.Reason
			if f.Plan != "" {
				acc.Plan = f.Plan
			}
			if f.IdentityHint != "" {
				acc.IdentityHint = f.IdentityHint
			}
			acc.UpdatedAtMs = now
			_ = k.st.UpsertAccount(acc)
			k.proj.SetAccounts([]model.Account{*acc}, nil)
		}
		// #373 P2: Propagate account health to bound sessions' AccountBlocked state + level-triggered dequeue check.
		blocked := f.State == model.AccountStateQuotaExhausted ||
			f.State == model.AccountStateLoggedOut ||
			f.State == model.AccountStateExpired ||
			f.State == model.AccountStateDisabled
		k.mu.RLock()
		actors := make([]*SessionActor, 0, len(k.actors))
		for _, a := range k.actors {
			actors = append(actors, a)
		}
		k.mu.RUnlock()
		for _, a := range actors {
			a.mu.Lock()
			if a.state.Record.AccountID != f.AccountID {
				a.mu.Unlock()
				continue
			}
			prevBlocked := a.state.AccountBlocked
			a.state.AccountBlocked = blocked
			if blocked {
				a.state.AccountBlockReason = f.Reason
			} else {
				a.state.AccountBlockReason = ""
			}
			var r ReduceResult
			updatePhase(a.state, now, &r)
			a.ensureDequeueScheduledLocked(now)
			row := BuildSessionRow(a.state)
			canSend := a.state.Record.Capabilities.SendMessage
			a.mu.Unlock()
			if prevBlocked != blocked || r.DirectoryDirty {
				k.proj.UpsertSessionRow(row, canSend, true)
			}
		}
		return
	case model.FactSessionDiscovered:
		k.handleSessionDiscovered(f, now)
		return
	case model.FactSessionDeleted:
		k.handleSessionDeleted(f.SID, now)
		return
	case model.FactTopLevelSnapshot:
		go k.reconcileTopLevelSnapshot(f)
		return
	case model.FactRuntimeLost:
		k.handleAccountScopedFact(f.AccountID, f.AgentID, f, now)
		return
	case model.FactActivityObserved:
		if f.SID == "" && (f.AccountID != "" || f.AgentID != "") {
			k.handleAccountScopedFact(f.AccountID, f.AgentID, f, now)
			return
		}
	}

	// Session-scoped facts
	sid := fact.SessionID()
	if sid == "" {
		return
	}
	actor, ok := k.getActor(sid)
	if !ok {
		return
	}

	// If TurnCompleted with quota_exhausted, precompute fallback suggestion before Reduce.
	if tc, isTC := fact.(model.FactTurnCompleted); isTC && tc.Outcome == "quota_exhausted" {
		actor.mu.Lock()
		agID := actor.state.Record.AgentID
		accID := actor.state.Record.AccountID
		actor.mu.Unlock()
		sugg := k.accounts.FindFallbackAccount(agID, accID)
		actor.mu.Lock()
		actor.state.AccountSwitchSugg = sugg
		actor.mu.Unlock()
	}

	// Auto-downgrade PORT -> REBIND once if first turn after PORT fails with scope/4xx error (#360).
	if tc, isTC := fact.(model.FactTurnCompleted); isTC && tc.Outcome == "failed" && tc.ErrorClass == "scope" {
		actor.mu.Lock()
		shouldDowngrade := actor.state.PortPendingCheck
		actor.state.PortPendingCheck = false
		actor.mu.Unlock()
		if shouldDowngrade {
			go k.downgradePortToRebind(actor)
		}
	}

	actor.mu.Lock()
	wasExtBusy := actor.state.IsExternallyBusy()
	wasTasks := collectDisplayTasks(actor.state)
	res := Reduce(actor.state, fact, now)
	if len(res.Events) > 0 {
		actor.appendEventsLocked(res.Events)
	}
	if res.QueueDirty {
		_ = k.st.SaveQueueState(actor.state.Queue)
	}
	actor.ensureDequeueScheduledLocked(now)
	if apReq, ok := fact.(model.FactApprovalRequested); ok {
		_ = k.st.UpsertApproval(&apReq.Approval)
	}
	if apRes, ok := fact.(model.FactApprovalResolved); ok {
		_ = k.st.UpsertApproval(&apRes.Approval)
	}
	nowExtBusy := actor.state.IsExternallyBusy()
	nowTasks := collectDisplayTasks(actor.state)
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	actor.mu.Unlock()

	if wasExtBusy != nowExtBusy {
		k.propagateChildBusy(sid)
	}
	if !liveTaskSliceEqual(wasTasks, nowTasks) {
		k.propagateChildTasks(sid)
	}
	if res.DirectoryDirty {
		k.proj.UpsertSessionRow(row, canSend, res.DirectoryImmediate)
	}
	if res.Notification != nil {
		res.Notification.NotifID = ids.NewPrefixed("ntf")
		k.proj.PublishNotification(*res.Notification)
	}
	if res.TriggerSwitchCheck {
		go k.executePendingAccountSwitch(actor)
	}
}

func (k *Kernel) handleSessionDiscovered(f model.FactSessionDiscovered, now int64) {
	if deleted, _ := k.st.IsSessionDeleted(f.SID); deleted {
		return
	}
	var wsID, wsRoot, wsName string
	if ws := k.resolver.Resolve(f.WorkspaceRoot); ws != nil {
		wsID = ws.WorkspaceID
		wsRoot = ws.CanonicalPath
		wsName = ws.DisplayName
		_ = k.st.UpsertWorkspace(ws)
		k.proj.SetWorkspace(*ws)
	} else if f.VirtualWorkspaceID != "" && f.VirtualWorkspaceName != "" {
		if ws := k.resolver.ResolveVirtual(f.VirtualWorkspaceID, f.VirtualWorkspaceName); ws != nil {
			wsID = ws.WorkspaceID
			wsRoot = ws.CanonicalPath
			wsName = ws.DisplayName
			_ = k.st.UpsertWorkspace(ws)
			k.proj.SetWorkspace(*ws)
		}
	}

	actor, exists := k.getActor(f.SID)
	if !exists && f.AgentID != "" && f.NativeID != "" {
		// #419 Root Cause A: Deduplicate in-memory by (agent_id, native_id) so one native
		// conversation can NEVER split into two live actors even across prefix transitions.
		actor, exists = k.findActorByNative(f.AgentID, f.NativeID)
	}
	if !exists {
		caps := model.Capabilities{SendMessage: true}
		if f.Capabilities != nil {
			caps = *f.Capabilities
		}
		accID := f.AccountID
		if accID == "" {
			accID = k.accounts.DefaultAccountID(f.AgentID)
		}
		rec := model.SessionRecord{
			SessionID:       f.SID,
			AgentID:         f.AgentID,
			AccountID:       accID,
			NativeID:        f.NativeID,
			WorkspaceID:     wsID,
			WorkspaceRoot:   wsRoot,
			AuthorizedRoots: f.AuthorizedRoots,
			Title:           f.Title,
			Origin:          f.Origin,
			Kind:            f.Kind,
			Capabilities:    caps,
			ReadonlyHint:    f.ReadonlyHint,
			CreatedAtMs:     f.CreatedAtMs,
			UpdatedAtMs:     f.UpdatedAtMs,
		}
		if f.Model != nil {
			rec.ActiveConfig.Model = f.Model
		}
		_ = k.st.UpsertSession(&rec)
		_ = k.st.AddSessionBinding(&model.SessionBinding{
			SessionID:   rec.SessionID,
			Ordinal:     0,
			AccountID:   rec.AccountID,
			NativeID:    rec.NativeID,
			Active:      true,
			CreatedAtMs: now,
		})
		lin := model.SessionLineage{
			SessionID:       rec.SessionID,
			ParentSessionID: f.ParentNativeID,
			ForkedFromID:    f.ForkedFromID,
			Kind:            rec.Kind,
			ParentTitle:     f.ParentTitle,
		}
		_ = k.st.UpsertSessionLineage(&lin)

		anns, _ := k.st.ListAnnotations()
		actor = k.hydrateSession(rec, anns)
		actor.mu.Lock()
		actor.state.WorkspaceName = wsName
		actor.state.History = model.HistoryWindow{HasOlder: f.HasOlderHistory, OldestCursor: f.OldestCursor}
		actor.state.RemotePinned = f.Pinned
		actor.state.RemoteStarred = f.Starred
		actor.state.RemoteArchived = f.Archived
		row := BuildSessionRow(actor.state)
		canSend := actor.state.Record.Capabilities.SendMessage
		actor.mu.Unlock()
		k.proj.UpsertSessionRow(row, canSend, false)
		return
	}

	actor.mu.Lock()
	recordChanged := false
	if wsID != "" && (actor.state.Record.WorkspaceID == "" || (f.TitleAuthoritative && actor.state.Record.WorkspaceID != wsID)) {
		actor.state.Record.WorkspaceID = wsID
		actor.state.Record.WorkspaceRoot = wsRoot
		actor.state.WorkspaceName = wsName
		recordChanged = true
	}
	if len(f.AuthorizedRoots) > 0 {
		merged := mergeUniqueRoots(actor.state.Record.AuthorizedRoots, f.AuthorizedRoots)
		if len(merged) != len(actor.state.Record.AuthorizedRoots) {
			actor.state.Record.AuthorizedRoots = merged
			recordChanged = true
		}
	}
	// #405 P0-3: Always refresh Capabilities from driver discovery so upgraded sessions
	// immediately pick up new capability scopes (e.g. ModelScope READ_ONLY -> NEXT_TURN).
	if f.Capabilities != nil {
		if !capabilitiesEqual(actor.state.Record.Capabilities, *f.Capabilities) {
			actor.state.Record.Capabilities = *f.Capabilities
			recordChanged = true
		}
	}
	// #419 Root Cause C: Authoritative LS/Codex titles ALWAYS refresh Record.Title
	// (user mobile overrides live separately in Annotation.Title and still win in BuildSessionRow).
	if f.Title != "" && (actor.state.Record.Title == "" || actor.state.Record.Title == actor.state.Record.NativeID ||
		(f.TitleAuthoritative && f.Title != actor.state.Record.NativeID && f.Title != actor.state.Record.Title)) {
		actor.state.Record.Title = f.Title
		recordChanged = true
	}
	if f.Kind != model.SessionKindUnspecified && f.Kind != model.SessionKindUser && actor.state.Record.Kind == model.SessionKindUser {
		actor.state.Record.Kind = f.Kind
		recordChanged = true
	}
	var linToSave *model.SessionLineage
	if f.ParentNativeID != "" && f.ParentNativeID != "swarm" && actor.state.Lineage.ParentSessionID != f.ParentNativeID {
		actor.state.Lineage.SessionID = actor.state.Record.SessionID
		actor.state.Lineage.ParentSessionID = f.ParentNativeID
		if f.ParentTitle != "" {
			actor.state.Lineage.ParentTitle = f.ParentTitle
		}
		actor.state.Lineage.Kind = actor.state.Record.Kind
		linCopy := actor.state.Lineage
		linToSave = &linCopy
	}
	if f.Model != nil && actor.state.Record.ActiveConfig.Model == nil {
		actor.state.Record.ActiveConfig.Model = f.Model
		recordChanged = true
	}
	if f.UpdatedAtMs > actor.state.Record.UpdatedAtMs {
		actor.state.Record.UpdatedAtMs = f.UpdatedAtMs
	}
	// #405 P0-3: Sync remote Pinned/Starred/Archived as baseline (user session_annotations override wins).
	actor.state.RemotePinned = f.Pinned
	actor.state.RemoteStarred = f.Starred
	actor.state.RemoteArchived = f.Archived
	var recToSave model.SessionRecord
	if recordChanged {
		recToSave = actor.state.Record
	}
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	actor.mu.Unlock()
	if recordChanged {
		_ = k.st.UpsertSession(&recToSave)
	}
	if linToSave != nil {
		_ = k.st.UpsertSessionLineage(linToSave)
	}
	k.proj.UpsertSessionRow(row, canSend, false)
}

// handleAccountScopedFact fans out an account-level fact (FactRuntimeLost or account-level
// FactActivityObserved with SID=="") to every actor bound to that account/agent (#459).
func (k *Kernel) handleAccountScopedFact(accountID, agentID string, fact model.Fact, now int64) {
	k.mu.RLock()
	list := make([]*SessionActor, 0, len(k.actors))
	for _, a := range k.actors {
		list = append(list, a)
	}
	k.mu.RUnlock()

	var changedBusy []string
	for _, a := range list {
		a.mu.Lock()
		match := (accountID != "" && a.state.Record.AccountID == accountID) ||
			(accountID == "" && agentID != "" && a.state.Record.AgentID == agentID)
		if !match {
			a.mu.Unlock()
			continue
		}
		wasExtBusy := a.state.IsExternallyBusy()
		res := Reduce(a.state, fact, now)
		if len(res.Events) > 0 {
			a.appendEventsLocked(res.Events)
		}
		if res.QueueDirty {
			_ = k.st.SaveQueueState(a.state.Queue)
		}
		a.ensureDequeueScheduledLocked(now)
		nowExtBusy := a.state.IsExternallyBusy()
		sid := a.state.Record.SessionID
		row := BuildSessionRow(a.state)
		canSend := a.state.Record.Capabilities.SendMessage
		a.mu.Unlock()
		if wasExtBusy != nowExtBusy {
			changedBusy = append(changedBusy, sid)
		}
		if res.DirectoryDirty {
			k.proj.UpsertSessionRow(row, canSend, res.DirectoryImmediate)
		}
		if res.Notification != nil {
			res.Notification.NotifID = ids.NewPrefixed("ntf")
			k.proj.PublishNotification(*res.Notification)
		}
	}
	for _, sid := range changedBusy {
		k.propagateChildBusy(sid)
	}
}

// propagateChildBusy recursively updates parent.ChildrenBusy along ParentSessionID up to 5 hops
// with cycle protection so subagents and grandchildren roll up cleanly to their root session (#459).
func (k *Kernel) propagateChildBusy(childSID string) {
	now := k.clk.NowMs()
	visited := map[string]bool{childSID: true}
	curSID := childSID

	for hop := 0; hop < 5; hop++ {
		curActor, ok := k.getActor(curSID)
		if !ok {
			return
		}
		curActor.mu.Lock()
		curBusy := curActor.state.IsExternallyBusy()
		curTitle := effectiveTitle(curActor.state)
		agentID := curActor.state.Record.AgentID
		parentRef := strings.TrimSpace(curActor.state.Lineage.ParentSessionID)
		curActor.mu.Unlock()

		if parentRef == "" || parentRef == "swarm" {
			return
		}
		parentActor, ok := k.getActor(parentRef)
		if !ok {
			parentActor, ok = k.findActorByNative(agentID, parentRef)
		}
		if !ok {
			return
		}
		parentActor.mu.Lock()
		parentSID := parentActor.state.Record.SessionID
		if visited[parentSID] {
			parentActor.mu.Unlock()
			return
		}
		visited[parentSID] = true

		wasParentBusy := parentActor.state.IsExternallyBusy()
		if parentActor.state.ChildrenBusy == nil {
			parentActor.state.ChildrenBusy = make(map[string]string)
		}
		changed := false
		if curBusy {
			if prev, exists := parentActor.state.ChildrenBusy[curSID]; !exists || prev != curTitle {
				parentActor.state.ChildrenBusy[curSID] = curTitle
				changed = true
			}
		} else {
			if _, exists := parentActor.state.ChildrenBusy[curSID]; exists {
				delete(parentActor.state.ChildrenBusy, curSID)
				changed = true
			}
		}
		var res ReduceResult
		if changed {
			res.DirectoryDirty = true
			res.DirectoryImmediate = true
			if !curBusy && len(parentActor.state.ChildrenBusy) == 0 && parentActor.state.Foreground.Kind == FGNone {
				parentActor.state.SettleUntilMs = now + SettleWindowFor(parentActor.state.Record.Capabilities)
			}
			updatePhase(parentActor.state, now, &res)
			parentActor.ensureDequeueScheduledLocked(now)
		}
		nowParentBusy := parentActor.state.IsExternallyBusy()
		row := BuildSessionRow(parentActor.state)
		canSend := parentActor.state.Record.Capabilities.SendMessage
		parentActor.mu.Unlock()

		if changed {
			k.proj.UpsertSessionRow(row, canSend, true)
		}
		if wasParentBusy == nowParentBusy {
			return
		}
		curSID = parentSID
	}
}

// propagateChildTasks recursively aggregates display-only LiveTasks + ChildrenTasks along ParentSessionID
// up to 5 hops with cycle protection (#476/#478). Display-only: NEVER touches control-plane or dequeue!
func (k *Kernel) propagateChildTasks(childSID string) {
	now := k.clk.NowMs()
	visited := map[string]bool{childSID: true}
	curSID := childSID

	for hop := 0; hop < 5; hop++ {
		curActor, ok := k.getActor(curSID)
		if !ok {
			return
		}
		curActor.mu.Lock()
		curTasks := collectDisplayTasks(curActor.state)
		curTitle := effectiveTitle(curActor.state)
		for i := range curTasks {
			if curTasks[i].OwnerTitle == "" {
				curTasks[i].OwnerTitle = curTitle
			}
		}
		agentID := curActor.state.Record.AgentID
		parentRef := strings.TrimSpace(curActor.state.Lineage.ParentSessionID)
		curActor.mu.Unlock()

		if parentRef == "" || parentRef == "swarm" {
			return
		}
		parentActor, ok := k.getActor(parentRef)
		if !ok {
			parentActor, ok = k.findActorByNative(agentID, parentRef)
		}
		if !ok {
			return
		}
		parentActor.mu.Lock()
		parentSID := parentActor.state.Record.SessionID
		if visited[parentSID] {
			parentActor.mu.Unlock()
			return
		}
		visited[parentSID] = true

		wasParentTasks := collectDisplayTasks(parentActor.state)
		if parentActor.state.ChildrenTasks == nil {
			parentActor.state.ChildrenTasks = make(map[string][]model.LiveTask)
		}
		changed := false
		if len(curTasks) > 0 {
			if prev, exists := parentActor.state.ChildrenTasks[curSID]; !exists || !liveTaskSliceEqual(prev, curTasks) {
				cp := make([]model.LiveTask, len(curTasks))
				copy(cp, curTasks)
				parentActor.state.ChildrenTasks[curSID] = cp
				changed = true
			}
		} else {
			if _, exists := parentActor.state.ChildrenTasks[curSID]; exists {
				delete(parentActor.state.ChildrenTasks, curSID)
				changed = true
			}
		}
		var res ReduceResult
		if changed {
			res.DirectoryDirty = true
			res.DirectoryImmediate = true
			updatePhase(parentActor.state, now, &res)
		}
		nowParentTasks := collectDisplayTasks(parentActor.state)
		row := BuildSessionRow(parentActor.state)
		canSend := parentActor.state.Record.Capabilities.SendMessage
		parentActor.mu.Unlock()

		if changed {
			k.proj.UpsertSessionRow(row, canSend, true)
		}
		if liveTaskSliceEqual(wasParentTasks, nowParentTasks) {
			return
		}
		curSID = parentSID
	}
}

func (k *Kernel) findActorByNative(agentID, nativeID string) (*SessionActor, bool) {
	k.mu.RLock()
	defer k.mu.RUnlock()
	for _, a := range k.actors {
		a.mu.Lock()
		match := a.state.Record.AgentID == agentID && a.state.Record.NativeID == nativeID
		a.mu.Unlock()
		if match {
			return a, true
		}
	}
	return nil, false
}

func (k *Kernel) handleSessionDeleted(sessionID string, now int64) {
	if sessionID == "" {
		return
	}
	_ = k.st.MarkSessionDeleted(sessionID, now)
	// #484 P1-GW-2: Clear busy/task state and propagate up to parent BEFORE removing actor
	// so deleted child sessions never leave orphaned ChildrenBusy or ChildrenTasks on parents.
	if actor, ok := k.getActor(sessionID); ok && actor != nil {
		actor.mu.Lock()
		hadBusy := actor.state.IsExternallyBusy()
		hadTasks := hasDisplayTasks(actor.state)
		actor.state.Foreground = ForegroundSlot{Kind: FGNone}
		actor.state.ChildrenBusy = nil
		actor.state.LiveTasks = nil
		actor.state.ChildrenTasks = nil
		actor.mu.Unlock()
		if hadBusy {
			k.propagateChildBusy(sessionID)
		}
		if hadTasks {
			k.propagateChildTasks(sessionID)
		}
	}
	k.mu.Lock()
	actor, ok := k.actors[sessionID]
	if ok {
		delete(k.actors, sessionID)
	}
	k.mu.Unlock()
	if ok && actor != nil {
		actor.Close()
	}
	k.proj.RemoveSessionRow(sessionID)
}

// reconcileTopLevelSnapshot checks local USER sessions missing from a complete online LS
// top-level list (capped at 50 per cycle) and reclassifies side-questions/subagents or
// tombstones 404 ghost conversations (#419 Root Cause B).
func (k *Kernel) reconcileTopLevelSnapshot(f model.FactTopLevelSnapshot) {
	activeRTs := k.accounts.Pool().ListActiveRuntimes()
	rt, ok := activeRTs[f.AccountID]
	if !ok || rt == nil {
		return
	}
	reconciler, ok := rt.(driver.TopLevelReconciler)
	if !ok {
		return
	}

	topSet := make(map[string]bool, len(f.TopLevelNativeIDs))
	for _, id := range f.TopLevelNativeIDs {
		if id != "" {
			topSet[id] = true
		}
	}

	type candidate struct {
		sid      string
		nativeID string
		actor    *SessionActor
	}
	k.mu.RLock()
	var cands []candidate
	for sid, a := range k.actors {
		a.mu.Lock()
		isMatch := a.state.Record.AgentID == f.AgentID &&
			a.state.Record.Kind == model.SessionKindUser &&
			a.state.Record.NativeID != "" &&
			!topSet[a.state.Record.NativeID]
		nat := a.state.Record.NativeID
		a.mu.Unlock()
		if isMatch {
			cands = append(cands, candidate{sid: sid, nativeID: nat, actor: a})
			if len(cands) >= 50 {
				break
			}
		}
	}
	k.mu.RUnlock()

	if len(cands) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	now := k.clk.NowMs()

	for _, c := range cands {
		if ctx.Err() != nil {
			break
		}
		newKind, deleted, verified := reconciler.ReconcileMissingSession(ctx, c.nativeID)
		if !verified {
			continue
		}
		if deleted {
			k.handleSessionDeleted(c.sid, now)
			continue
		}
		if newKind != model.SessionKindUnspecified && newKind != model.SessionKindUser {
			c.actor.mu.Lock()
			c.actor.state.Record.Kind = newKind
			recCopy := c.actor.state.Record
			row := BuildSessionRow(c.actor.state)
			canSend := c.actor.state.Record.Capabilities.SendMessage
			c.actor.mu.Unlock()
			_ = k.st.UpsertSession(&recCopy)
			k.proj.UpsertSessionRow(row, canSend, false)
		}
	}
}

func capabilitiesEqual(a, b model.Capabilities) bool {
	if a.InteractiveApproval != b.InteractiveApproval ||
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
		a.AccountSwitchMode != b.AccountSwitchMode ||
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

// --- Command 1: SubmitInput (AUTO | ENQUEUE | STEER | INTERRUPT_AND_SEND) ---

type SubmitInputParams struct {
	SessionID    string
	NewSession   *NewSessionParams
	Text         string
	BlobIDs      []string
	Mode         model.SubmitInputMode
	BaseDraftRev uint64
	ClearDraft   bool
	DeviceID     string
	SkipUserItem bool
}

type NewSessionParams struct {
	AgentID       string
	WorkspaceID   string
	WorkspaceRoot string
	AccountID     string
	Title         string
	InitialConfig model.SessionConfig
}

type SubmitInputResult struct {
	Disposition   model.SubmitDisposition
	SessionID     string
	TurnID        string
	QueueItemID   string
	QueuePosition int32
	AppliedRev    uint64
	Queue         model.QueueState
	Draft         model.SessionDraft
}

func (k *Kernel) SubmitInput(ctx context.Context, p SubmitInputParams) (*SubmitInputResult, error) {
	now := k.clk.NowMs()
	var actor *SessionActor
	var err error

	if p.NewSession != nil {
		actor, err = k.createManagedSession(ctx, *p.NewSession, p.Text)
		if err != nil {
			return nil, err
		}
	} else {
		var ok bool
		actor, ok = k.getActor(p.SessionID)
		if !ok {
			return nil, model.NewError(model.ErrorCodeNotFound, "session not found: "+p.SessionID)
		}
	}

	atts := k.resolveAttachmentRefs(p.BlobIDs)
	mode := p.Mode
	if mode == model.SubmitInputModeUnspecified {
		mode = model.SubmitInputModeAuto
	}

	actor.mu.Lock()
	// #363 #5: Clear draft atomically iff clear_draft && (base_draft_rev == 0 || rev matches).
	if nextDraft, cleared := ClearDraftOnSubmit(actor.state.Draft, p.ClearDraft, p.BaseDraftRev, p.DeviceID, now); cleared {
		actor.state.Draft = nextDraft
		_ = k.st.SaveDraft(&nextDraft)
	}
	draftCopy := actor.state.Draft
	caps := actor.state.Record.Capabilities

	// Clear dismissible error attention when user actively submits.
	actor.state.AttentionFlags &^= model.AttentionError
	if actor.state.AttentionFlags&model.AttentionError == 0 {
		actor.state.AttentionSummary = ""
	}
	// #373 P1-8: If queue was auto-paused by a system error (not manually by user) and account is not blocked,
	// submitting a new AUTO message resumes the queue so FIFO draining proceeds instead of silently stalling.
	if mode == model.SubmitInputModeAuto && actor.state.Queue.Paused && actor.state.QueuePausedBySystem && !actor.state.AccountBlocked {
		actor.state.Queue.Paused = false
		actor.state.QueuePausedBySystem = false
		actor.state.Queue.PausedReason = ""
		actor.state.Queue.Version++
		_ = k.st.SaveQueueState(actor.state.Queue)
	}

	// Handle STEER (#373 P1-6: persist user item first; on steer failure fall back to AUTO path).
	if mode == model.SubmitInputModeSteer {
		if !caps.Steer {
			actor.mu.Unlock()
			return nil, model.NewError(model.ErrorCodeUnsupported, "this agent does not support mid-turn steer")
		}
		if actor.state.Foreground.Kind != FGActive || actor.state.Foreground.Provenance != ProvenanceOurs {
			mode = model.SubmitInputModeAuto
		} else {
			nativeTurnID := actor.state.Foreground.NativeTurnID
			turnID := actor.state.Foreground.TurnID
			nativeID := actor.state.Record.NativeID
			accID := actor.state.Record.AccountID
			sid := actor.state.Record.SessionID
			if !p.SkipUserItem {
				userItem := model.Item{
					ItemID:      ids.NewPrefixed("usr"),
					TurnID:      turnID,
					Kind:        model.ItemKindUserMessage,
					Status:      model.ItemStatusCompleted,
					Text:        p.Text,
					Attachments: atts,
					StartedAtMs: now,
					UpdatedAtMs: now,
				}
				actor.state.ItemIndex[userItem.ItemID] = len(actor.state.Items)
				actor.state.Items = append(actor.state.Items, userItem)
				actor.appendEventsLocked([]model.SessionEvent{{
					TsMs:       now,
					TurnID:     turnID,
					ItemID:     userItem.ItemID,
					Kind:       model.EventItemUpsert,
					ItemUpsert: &userItem,
				}})
			}
			qCopy := actor.state.Queue
			actor.mu.Unlock()

			// Async effect runner dispatch (<20ms RPC return) with AUTO fallback on steer failure.
			go func() {
				rt, err := k.accounts.AcquireRuntime(context.Background(), accID)
				if err == nil {
					err = rt.SteerTurn(context.Background(), driver.SteerTurnReq{
						SessionID:            sid,
						NativeID:             nativeID,
						ExpectedNativeTurnID: nativeTurnID,
						Text:                 p.Text,
						Attachments:          atts,
					})
				}
				if err != nil {
					k.logger.Printf("steer failed (%v), falling back to AUTO submit for %s", err, sid)
					_, _ = k.SubmitInput(context.Background(), SubmitInputParams{
						SessionID:    sid,
						Text:         p.Text,
						BlobIDs:      p.BlobIDs,
						Mode:         model.SubmitInputModeAuto,
						DeviceID:     p.DeviceID,
						SkipUserItem: true,
					})
				}
			}()
			return &SubmitInputResult{
				Disposition: model.SubmitDispositionSteered,
				SessionID:   sid,
				TurnID:      firstNonEmpty(nativeTurnID, turnID),
				AppliedRev:  k.proj.CurrentRev(),
				Queue:       qCopy,
				Draft:       draftCopy,
			}, nil
		}
	}

	// Decide whether to enqueue or dispatch immediately (#484 P1-GW-1: strictly use control-plane CanDispatchNow,
	// NEVER display phase != Idle, so timer-only sessions dispatch directly and DriverUnhealthy sessions queue safely).
	shouldEnqueue := mode == model.SubmitInputModeEnqueue ||
		(mode == model.SubmitInputModeAuto && (!CanDispatchNow(actor.state) || actor.state.Queue.Paused || len(actor.state.Queue.Items) > 0))

	if shouldEnqueue {
		item := model.QueueItem{
			ItemID:          ids.NewPrefixed("qi"),
			SessionID:       actor.state.Record.SessionID,
			Position:        int64(len(actor.state.Queue.Items)),
			Text:            p.Text,
			Attachments:     atts,
			ConfigMode:      model.QueueConfigModeInherit,
			State:           model.QueueItemStateQueued,
			CreatedByDevice: p.DeviceID,
			CreatedAtMs:     now,
			UpdatedAtMs:     now,
		}
		actor.state.Queue.Items = append(actor.state.Queue.Items, item)
		actor.state.Queue.Version++
		_ = k.st.SaveQueueState(actor.state.Queue)
		qCopy := actor.state.Queue
		actor.appendEventsLocked([]model.SessionEvent{{
			TsMs:        now,
			Kind:        model.EventDetailPatch,
			DetailPatch: &model.SessionDetailPatch{Queue: &qCopy, Draft: &draftCopy},
		}})
		RefreshDerivedFlags(actor.state)
		actor.ensureDequeueScheduledLocked(now)
		row := BuildSessionRow(actor.state)
		canSend := caps.SendMessage
		actor.mu.Unlock()

		rev := k.proj.UpsertSessionRow(row, canSend, true)
		return &SubmitInputResult{
			Disposition:   model.SubmitDispositionQueued,
			SessionID:     actor.state.Record.SessionID,
			QueueItemID:   item.ItemID,
			QueuePosition: int32(item.Position),
			AppliedRev:    rev,
			Queue:         qCopy,
			Draft:         draftCopy,
		}, nil
	}

	// Immediate dispatch (or INTERRUPT_AND_SEND)
	var cancelNativeID, cancelTurnID, cancelAccID string
	if mode == model.SubmitInputModeInterruptAndSend && actor.state.Foreground.Kind != FGNone {
		cancelNativeID = actor.state.Record.NativeID
		cancelTurnID = actor.state.Foreground.NativeTurnID
		cancelAccID = actor.state.Record.AccountID
	}

	turnID := ids.NewPrefixed("trn")
	clientToken := ids.NewPrefixed("ctt")
	actor.state.Foreground = ForegroundSlot{
		Kind:            FGDispatching,
		Provenance:      ProvenanceOurs,
		TurnID:          turnID,
		ClientTurnToken: clientToken,
		AccountID:       actor.state.Record.AccountID,
		StartedAtMs:     now,
		DeadlineMs:      StartingDeadlineFor(caps, now),
		Reason:          "正在启动",
	}
	if actor.state.AttentionFlags&model.AttentionError != 0 {
		actor.state.AttentionFlags &^= model.AttentionError
		actor.state.AttentionSummary = ""
	}
	var subPhRes ReduceResult
	updatePhase(actor.state, now, &subPhRes)
	actor.state.Record.UpdatedAtMs = now

	if !p.SkipUserItem {
		userItem := model.Item{
			ItemID:      ids.NewPrefixed("usr"),
			TurnID:      turnID,
			Kind:        model.ItemKindUserMessage,
			Status:      model.ItemStatusCompleted,
			Text:        p.Text,
			Attachments: atts,
			StartedAtMs: now,
			UpdatedAtMs: now,
		}
		actor.state.Foreground.UserItemID = userItem.ItemID
		actor.state.ItemIndex[userItem.ItemID] = len(actor.state.Items)
		actor.state.Items = append(actor.state.Items, userItem)
		actor.appendEventsLocked([]model.SessionEvent{{
			TsMs:       now,
			TurnID:     turnID,
			ItemID:     userItem.ItemID,
			Kind:       model.EventItemUpsert,
			ItemUpsert: &userItem,
		}})
	}

	sendReq := driver.SendTurnReq{
		SessionID:       actor.state.Record.SessionID,
		NativeID:        actor.state.Record.NativeID,
		TurnID:          turnID,
		ClientTurnToken: clientToken,
		Text:            p.Text,
		Attachments:     atts,
		Config:          actor.state.Record.ActiveConfig,
		WorkspaceRoot:   actor.state.Record.WorkspaceRoot,
	}
	accID := actor.state.Record.AccountID
	qCopy := actor.state.Queue
	row := BuildSessionRow(actor.state)
	canSend := caps.SendMessage
	actor.mu.Unlock()

	rev := k.proj.UpsertSessionRow(row, canSend, true)

	// Async Effect Runner: interrupt (if needed) then SendTurn!
	go func() {
		if cancelNativeID != "" {
			if rt, err := k.accounts.AcquireRuntime(context.Background(), cancelAccID); err == nil {
				_ = rt.CancelTurn(context.Background(), cancelNativeID, cancelTurnID)
			}
		}
		k.dispatchTurnEffect(actor, accID, sendReq)
	}()

	return &SubmitInputResult{
		Disposition: model.SubmitDispositionDispatching,
		SessionID:   actor.SessionID(),
		TurnID:      turnID,
		AppliedRev:  rev,
		Queue:       qCopy,
		Draft:       draftCopy,
	}, nil
}

func (k *Kernel) dispatchTurnEffect(actor *SessionActor, accID string, req driver.SendTurnReq) {
	k.syncHotSessions()
	failTurn := func(err error, outcome, errClass string) {
		now := k.clk.NowMs()
		// #400 #5: Explicitly mark userItem as FAILED and append a visible SystemNotice error bubble!
		actor.mu.Lock()
		var userItemCopy *model.Item
		if actor.state.Foreground.Kind != FGNone && actor.state.Foreground.UserItemID != "" {
			if idx, ok := actor.state.ItemIndex[actor.state.Foreground.UserItemID]; ok {
				cp := actor.state.Items[idx]
				cp.Status = model.ItemStatusFailed
				cp.UpdatedAtMs = now
				userItemCopy = &cp
			}
		}
		actor.mu.Unlock()

		if userItemCopy != nil {
			k.IngestFact(model.FactItemUpsert{
				FactMeta: model.FactMeta{SID: req.SessionID, TsMs: now},
				Item:     *userItemCopy,
			})
		}
		k.IngestFact(model.FactItemUpsert{
			FactMeta: model.FactMeta{SID: req.SessionID, TsMs: now},
			Item: model.Item{
				ItemID:      ids.NewPrefixed("err"),
				TurnID:      req.TurnID,
				Kind:        model.ItemKindSystemNotice,
				Status:      model.ItemStatusFailed,
				Text:        "发送失败: " + err.Error(),
				StartedAtMs: now,
				UpdatedAtMs: now,
			},
		})
		k.IngestFact(model.FactTurnCompleted{
			FactMeta:     model.FactMeta{SID: req.SessionID, TsMs: now},
			TurnID:       req.TurnID,
			Outcome:      outcome,
			ErrorClass:   errClass,
			ErrorMessage: err.Error(),
		})
	}

	rt, err := k.accounts.AcquireRuntime(context.Background(), accID)
	if err != nil {
		failTurn(err, "failed", "fatal")
		return
	}
	k.accounts.Pool().Pin(accID)
	defer k.accounts.Pool().Unpin(accID)
	nativeTurnID, err := rt.SendTurn(context.Background(), req)
	if err != nil {
		outcome := "failed"
		errClass := "fatal"
		if de, ok := err.(*model.DomainError); ok {
			if de.Code == model.ErrorCodeQuotaExhausted {
				outcome = "quota_exhausted"
				errClass = "quota"
			} else if de.Code == model.ErrorCodeAccountAuthRequired {
				outcome = "auth_required"
				errClass = "auth"
			}
		}
		failTurn(err, outcome, errClass)
		return
	}
	actor.mu.Lock()
	if actor.state.Foreground.Kind != FGNone && actor.state.Foreground.TurnID == req.TurnID {
		actor.state.Foreground.NativeTurnID = nativeTurnID
		actor.state.Foreground.Dispatched = true
		if actor.state.Foreground.QueueItemID != "" {
			if removeQueueItemByID(&actor.state.Queue, actor.state.Foreground.QueueItemID) {
				actor.state.Foreground.QueueItemID = ""
				_ = k.st.SaveQueueState(actor.state.Queue)
				qCopy := actor.state.Queue
				actor.appendEventsLocked([]model.SessionEvent{{
					TsMs:        k.clk.NowMs(),
					Kind:        model.EventDetailPatch,
					DetailPatch: &model.SessionDetailPatch{Queue: &qCopy},
				}})
			}
		}
	}
	actor.mu.Unlock()
}

func (k *Kernel) tryDequeue(sessionID string) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return
	}
	now := k.clk.NowMs()
	actor.mu.Lock()
	if !DequeuePredicate(actor.state, now) {
		actor.mu.Unlock()
		return
	}
	item := &actor.state.Queue.Items[0]
	turnID := ids.NewPrefixed("trn")
	clientToken := ids.NewPrefixed("ctt")
	item.State = model.QueueItemStateDispatching
	item.TurnID = turnID
	item.ClientTurnToken = clientToken
	item.UpdatedAtMs = now
	actor.state.Queue.Version++
	_ = k.st.SaveQueueState(actor.state.Queue)

	cfg := actor.state.Record.ActiveConfig
	if item.ConfigMode == model.QueueConfigModePinned && item.ConfigSnapshot != nil {
		cfg = *item.ConfigSnapshot
	}
	accID := actor.state.Record.AccountID
	if item.PinnedAccountID != "" {
		accID = item.PinnedAccountID
	}

	actor.state.Foreground = ForegroundSlot{
		Kind:            FGDispatching,
		Provenance:      ProvenanceOurs,
		TurnID:          turnID,
		ClientTurnToken: clientToken,
		AccountID:       accID,
		QueueItemID:     item.ItemID,
		StartedAtMs:     now,
		DeadlineMs:      StartingDeadlineFor(actor.state.Record.Capabilities, now),
		Reason:          "正在启动",
	}
	var deqPhRes ReduceResult
	updatePhase(actor.state, now, &deqPhRes)

	sendReq := driver.SendTurnReq{
		SessionID:       actor.state.Record.SessionID,
		NativeID:        actor.state.Record.NativeID,
		TurnID:          turnID,
		ClientTurnToken: clientToken,
		Text:            item.Text,
		Attachments:     append([]model.AttachmentRef(nil), item.Attachments...),
		Config:          cfg,
		WorkspaceRoot:   actor.state.Record.WorkspaceRoot,
	}
	qCopy := actor.state.Queue
	actor.appendEventsLocked([]model.SessionEvent{{
		TsMs:        now,
		Kind:        model.EventDetailPatch,
		DetailPatch: &model.SessionDetailPatch{Queue: &qCopy},
	}})
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	actor.mu.Unlock()

	k.proj.UpsertSessionRow(row, canSend, true)
	go k.dispatchTurnEffect(actor, accID, sendReq)
}

func (k *Kernel) createManagedSession(ctx context.Context, p NewSessionParams, prompt string) (*SessionActor, error) {
	if p.AgentID == "" {
		return nil, model.NewError(model.ErrorCodeInvalidArgument, "agent_id is required")
	}
	accID := p.AccountID
	if accID == "" {
		accID = k.accounts.DefaultAccountID(p.AgentID)
	}
	rt, err := k.accounts.AcquireRuntime(ctx, accID)
	if err != nil {
		return nil, err
	}
	wsRoot := p.WorkspaceRoot
	var wsID, wsName string
	if ws := k.resolver.Resolve(wsRoot); ws != nil {
		wsID = ws.WorkspaceID
		wsRoot = ws.CanonicalPath
		wsName = ws.DisplayName
		_ = k.st.UpsertWorkspace(ws)
		k.proj.SetWorkspace(*ws)
	}
	title := strings.TrimSpace(p.Title)
	if title == "" {
		title = truncateTitle(prompt, 48)
	}
	created, err := rt.CreateSession(ctx, driver.CreateSessionReq{
		Title:         title,
		WorkspaceRoot: wsRoot,
		InitialConfig: p.InitialConfig,
	})
	if err != nil {
		return nil, err
	}
	now := k.clk.NowMs()
	sid := firstNonEmpty(created.SessionID, p.AgentID+":"+created.NativeID)
	cfg := p.InitialConfig
	if cfg.Model == nil && created.Model != nil {
		cfg.Model = created.Model
	}
	rec := model.SessionRecord{
		SessionID:     sid,
		AgentID:       p.AgentID,
		AccountID:     accID,
		NativeID:      created.NativeID,
		WorkspaceID:   wsID,
		WorkspaceRoot: firstNonEmpty(created.WorkspaceRoot, wsRoot),
		Title:         firstNonEmpty(created.Title, title),
		Origin:        model.SessionOriginManaged,
		Kind:          model.SessionKindUser,
		ActiveConfig:  cfg,
		Capabilities:  created.Capabilities,
		CreatedAtMs:   now,
		UpdatedAtMs:   now,
	}
	if err := k.st.UpsertSession(&rec); err != nil {
		return nil, err
	}
	_ = k.st.AddSessionBinding(&model.SessionBinding{
		SessionID:   sid,
		Ordinal:     0,
		AccountID:   accID,
		NativeID:    created.NativeID,
		Active:      true,
		CreatedAtMs: now,
	})
	actor := k.hydrateSession(rec, nil)
	actor.mu.Lock()
	actor.state.WorkspaceName = wsName
	// #388 #4: Brand-new managed sessions have zero older history!
	actor.state.Hydrated = true
	actor.state.History = model.HistoryWindow{HasOlder: false}
	row := BuildSessionRow(actor.state)
	actor.mu.Unlock()
	k.proj.UpsertSessionRow(row, rec.Capabilities.SendMessage, true)
	return actor, nil
}

// --- Draft & Queue Commands ---

func (k *Kernel) PutDraft(sessionID, deviceID, text string, blobIDs []string, baseRev uint64) (model.SessionDraft, bool, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.SessionDraft{}, false, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	atts := k.resolveAttachmentRefs(blobIDs)
	now := k.clk.NowMs()

	actor.mu.Lock()
	next, merged := MergeDraftCAS(actor.state.Draft, text, atts, baseRev, deviceID, now)
	actor.state.Draft = next
	_ = k.st.SaveDraft(&next)
	actor.appendEventsLocked([]model.SessionEvent{{
		TsMs:        now,
		Kind:        model.EventDetailPatch,
		DetailPatch: &model.SessionDetailPatch{Draft: &next},
	}})
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	actor.mu.Unlock()

	k.proj.UpsertSessionRow(row, canSend, false)
	return next, merged, nil
}

func (k *Kernel) EditQueueItem(sessionID, itemID string, expectedVer uint64, text string, blobIDs []string, cfgMode model.QueueConfigMode, cfgSnap *model.SessionConfig, pinnedAcc string) (model.QueueState, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	atts := k.resolveAttachmentRefs(blobIDs)
	now := k.clk.NowMs()
	actor.mu.Lock()
	if expectedVer > 0 && actor.state.Queue.Version != expectedVer {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "queue version mismatch")
	}
	found := false
	for i := range actor.state.Queue.Items {
		if actor.state.Queue.Items[i].ItemID == itemID {
			actor.state.Queue.Items[i].Text = text
			actor.state.Queue.Items[i].Attachments = atts
			if cfgMode != model.QueueConfigModeUnspecified {
				actor.state.Queue.Items[i].ConfigMode = cfgMode
			}
			actor.state.Queue.Items[i].ConfigSnapshot = cfgSnap
			actor.state.Queue.Items[i].PinnedAccountID = pinnedAcc
			actor.state.Queue.Items[i].UpdatedAtMs = now
			found = true
			break
		}
	}
	if !found {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "queue item not found")
	}
	actor.state.Queue.Version++
	_ = k.st.SaveQueueState(actor.state.Queue)
	qCopy := actor.state.Queue
	actor.appendEventsLocked([]model.SessionEvent{{
		TsMs:        now,
		Kind:        model.EventDetailPatch,
		DetailPatch: &model.SessionDetailPatch{Queue: &qCopy},
	}})
	actor.mu.Unlock()
	return qCopy, k.proj.CurrentRev(), nil
}

func (k *Kernel) MoveQueueItem(sessionID, itemID string, targetIdx int32, expectedVer uint64) (model.QueueState, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	actor.mu.Lock()
	if expectedVer > 0 && actor.state.Queue.Version != expectedVer {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "queue version mismatch")
	}
	items := actor.state.Queue.Items
	src := -1
	for i := range items {
		if items[i].ItemID == itemID {
			src = i
			break
		}
	}
	if src < 0 {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "queue item not found")
	}
	dst := int(targetIdx)
	if dst < 0 {
		dst = 0
	}
	if dst >= len(items) {
		dst = len(items) - 1
	}
	item := items[src]
	items = append(items[:src], items[src+1:]...)
	items = append(items[:dst], append([]model.QueueItem{item}, items[dst:]...)...)
	for i := range items {
		items[i].Position = int64(i)
	}
	actor.state.Queue.Items = items
	actor.state.Queue.Version++
	_ = k.st.SaveQueueState(actor.state.Queue)
	qCopy := actor.state.Queue
	actor.appendEventsLocked([]model.SessionEvent{{
		TsMs:        now,
		Kind:        model.EventDetailPatch,
		DetailPatch: &model.SessionDetailPatch{Queue: &qCopy},
	}})
	actor.mu.Unlock()
	return qCopy, k.proj.CurrentRev(), nil
}

func (k *Kernel) RemoveQueueItem(sessionID, itemID string, expectedVer uint64) (model.QueueState, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	actor.mu.Lock()
	if expectedVer > 0 && actor.state.Queue.Version != expectedVer {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "queue version mismatch")
	}
	if !removeQueueItemByID(&actor.state.Queue, itemID) {
		actor.mu.Unlock()
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "queue item not found")
	}
	_ = k.st.SaveQueueState(actor.state.Queue)
	qCopy := actor.state.Queue
	RefreshDerivedFlags(actor.state)
	actor.appendEventsLocked([]model.SessionEvent{{
		TsMs:        now,
		Kind:        model.EventDetailPatch,
		DetailPatch: &model.SessionDetailPatch{Queue: &qCopy},
	}})
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	actor.mu.Unlock()
	rev := k.proj.UpsertSessionRow(row, canSend, true)
	return qCopy, rev, nil
}

func (k *Kernel) PullQueueItemToDraft(sessionID, itemID, deviceID string, baseDraftRev uint64) (model.QueueState, model.SessionDraft, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.QueueState{}, model.SessionDraft{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	actor.mu.Lock()
	var pulled *model.QueueItem
	for i := range actor.state.Queue.Items {
		if actor.state.Queue.Items[i].ItemID == itemID {
			cp := actor.state.Queue.Items[i]
			pulled = &cp
			break
		}
	}
	if pulled == nil {
		actor.mu.Unlock()
		return model.QueueState{}, model.SessionDraft{}, 0, model.NewError(model.ErrorCodeNotFound, "queue item not found")
	}
	removeQueueItemByID(&actor.state.Queue, itemID)
	_ = k.st.SaveQueueState(actor.state.Queue)

	// Merge into draft non-destructively (append if draft non-empty).
	mergedText := pulled.Text
	if strings.TrimSpace(actor.state.Draft.Text) != "" && strings.TrimSpace(pulled.Text) != "" {
		mergedText = actor.state.Draft.Text + "\n" + pulled.Text
	} else if strings.TrimSpace(actor.state.Draft.Text) != "" {
		mergedText = actor.state.Draft.Text
	}
	atts := append([]model.AttachmentRef(nil), actor.state.Draft.Attachments...)
	seen := make(map[string]bool)
	for _, a := range atts {
		seen[a.BlobID] = true
	}
	for _, a := range pulled.Attachments {
		if !seen[a.BlobID] {
			seen[a.BlobID] = true
			atts = append(atts, a)
		}
	}
	nextDraft := model.SessionDraft{
		SessionID:       sessionID,
		Text:            mergedText,
		Attachments:     atts,
		Rev:             actor.state.Draft.Rev + 1,
		UpdatedByDevice: deviceID,
		UpdatedAtMs:     now,
	}
	actor.state.Draft = nextDraft
	_ = k.st.SaveDraft(&nextDraft)
	qCopy := actor.state.Queue
	RefreshDerivedFlags(actor.state)
	actor.appendEventsLocked([]model.SessionEvent{{
		TsMs:        now,
		Kind:        model.EventDetailPatch,
		DetailPatch: &model.SessionDetailPatch{Queue: &qCopy, Draft: &nextDraft},
	}})
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	actor.mu.Unlock()

	rev := k.proj.UpsertSessionRow(row, canSend, true)
	return qCopy, nextDraft, rev, nil
}

// FlushQueueItem dispatches a queued item ONLY when session phase is IDLE; returns CONFLICT when busy.
func (k *Kernel) FlushQueueItem(sessionID, itemID string) (string, model.QueueState, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return "", model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	actor.mu.Lock()
	if !CanDispatchNow(actor.state) {
		actor.mu.Unlock()
		return "", model.QueueState{}, 0, model.NewError(model.ErrorCodeConflict, "session is busy; flush is only allowed when IDLE")
	}
	idx := -1
	for i := range actor.state.Queue.Items {
		if actor.state.Queue.Items[i].ItemID == itemID {
			idx = i
			break
		}
	}
	if idx < 0 {
		actor.mu.Unlock()
		return "", model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "queue item not found")
	}
	// Move item to head and dispatch immediately
	it := actor.state.Queue.Items[idx]
	turnID := ids.NewPrefixed("trn")
	it.State = model.QueueItemStateDispatching
	it.TurnID = turnID
	it.UpdatedAtMs = now
	actor.state.Queue.Items[idx] = it
	actor.state.Queue.Version++
	_ = k.st.SaveQueueState(actor.state.Queue)

	actor.state.Foreground = ForegroundSlot{
		Kind:        FGDispatching,
		Provenance:  ProvenanceOurs,
		TurnID:      turnID,
		AccountID:   actor.state.Record.AccountID,
		QueueItemID: it.ItemID,
		StartedAtMs: now,
		DeadlineMs:  StartingDeadlineFor(actor.state.Record.Capabilities, now),
		Reason:      "正在启动",
	}
	var flushPhRes ReduceResult
	updatePhase(actor.state, now, &flushPhRes)
	sendReq := driver.SendTurnReq{
		SessionID:     sessionID,
		NativeID:      actor.state.Record.NativeID,
		TurnID:        turnID,
		Text:          it.Text,
		Attachments:   it.Attachments,
		Config:        actor.state.Record.ActiveConfig,
		WorkspaceRoot: actor.state.Record.WorkspaceRoot,
	}
	accID := actor.state.Record.AccountID
	qCopy := actor.state.Queue
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	actor.mu.Unlock()

	rev := k.proj.UpsertSessionRow(row, canSend, true)
	go k.dispatchTurnEffect(actor, accID, sendReq)
	return turnID, qCopy, rev, nil
}

func (k *Kernel) SetQueuePaused(sessionID string, paused bool, reason string) (model.QueueState, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	actor.mu.Lock()
	actor.state.Queue.Paused = paused
	actor.state.QueuePausedBySystem = false
	actor.state.Queue.PausedReason = reason
	actor.state.Queue.Version++
	if !paused {
		actor.state.AttentionFlags &^= (model.AttentionError | model.AttentionQueuePaused)
	}
	_ = k.st.SaveQueueState(actor.state.Queue)
	qCopy := actor.state.Queue
	RefreshDerivedFlags(actor.state)
	actor.ensureDequeueScheduledLocked(now)
	actor.appendEventsLocked([]model.SessionEvent{{
		TsMs:        now,
		Kind:        model.EventDetailPatch,
		DetailPatch: &model.SessionDetailPatch{Queue: &qCopy},
	}})
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	actor.mu.Unlock()

	rev := k.proj.UpsertSessionRow(row, canSend, true)
	return qCopy, rev, nil
}

func (k *Kernel) ResolveDispatchConfirmation(sessionID, itemID string, action model.DispatchConfirmAction) (model.QueueState, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.QueueState{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	actor.mu.Lock()
	if action == model.DispatchConfirmActionDiscard {
		removeQueueItemByID(&actor.state.Queue, itemID)
	} else {
		for i := range actor.state.Queue.Items {
			if actor.state.Queue.Items[i].ItemID == itemID {
				actor.state.Queue.Items[i].State = model.QueueItemStateQueued
				actor.state.Queue.Items[i].UpdatedAtMs = now
				actor.state.Queue.Version++
				break
			}
		}
	}
	_ = k.st.SaveQueueState(actor.state.Queue)
	qCopy := actor.state.Queue
	RefreshDerivedFlags(actor.state)
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	actor.mu.Unlock()
	rev := k.proj.UpsertSessionRow(row, canSend, true)
	if action == model.DispatchConfirmActionResend {
		go k.tryDequeue(sessionID)
	}
	return qCopy, rev, nil
}

// --- Cross-Account Switching (SwitchSessionAccount + PORT -> REBIND auto-downgrade) ---

type SwitchAccountResult struct {
	ResolvedMode      model.AccountSwitchMode
	EffectiveNextTurn bool
	Detail            model.SessionDetail
	Notice            string
	AppliedRev        uint64
}

func (k *Kernel) SwitchSessionAccount(ctx context.Context, sessionID, targetAccountID string, mode model.SwitchAccountMode, autoResumeQueue, autoContinue bool) (*SwitchAccountResult, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return nil, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	targetAcc, err := k.accounts.GetAccount(targetAccountID)
	if err != nil {
		return nil, model.NewError(model.ErrorCodeNotFound, "target account not found")
	}
	now := k.clk.NowMs()

	actor.mu.Lock()
	if actor.state.Record.AgentID != targetAcc.AgentID {
		actor.mu.Unlock()
		return nil, model.NewError(model.ErrorCodeInvalidArgument, "cannot switch across different agents")
	}
	if actor.state.Record.Capabilities.AccountSwitchMode == model.AccountSwitchModeHostManaged {
		actor.mu.Unlock()
		return nil, model.NewError(model.ErrorCodeUnsupported, "this agent is host-managed and does not support in-session account switching")
	}
	if !CanDispatchNow(actor.state) && mode != model.SwitchAccountModeInterrupt {
		// Schedule for next turn boundary (AFTER_CURRENT)
		pas := &model.PendingAccountSwitch{
			TargetAccountID:            targetAcc.AccountID,
			TargetAccountLabel:         targetAcc.Label,
			Mode:                       model.SwitchAccountModeAfterCurrent,
			AutoResumeQueue:            autoResumeQueue,
			AutoContinueAfterInterrupt: autoContinue,
			RequestedAtMs:              now,
		}
		actor.state.PendingAccountSwitch = pas
		detail := actor.DetailLocked()
		actor.appendEventsLocked([]model.SessionEvent{{
			TsMs:        now,
			Kind:        model.EventDetailPatch,
			DetailPatch: &model.SessionDetailPatch{PendingAccountSwitch: pas},
		}})
		actor.mu.Unlock()
		return &SwitchAccountResult{
			ResolvedMode:      targetAcc.SwitchMode,
			EffectiveNextTurn: true,
			Detail:            detail,
			Notice:            fmt.Sprintf("已预约在本轮结束后切换至「%s」", targetAcc.Label),
			AppliedRev:        k.proj.CurrentRev(),
		}, nil
	}

	// If INTERRUPT while busy, cancel active turn first.
	var cancelNativeID, cancelTurnID, cancelAccID string
	if actor.state.Foreground.Kind != FGNone {
		cancelNativeID = actor.state.Record.NativeID
		cancelTurnID = actor.state.Foreground.NativeTurnID
		cancelAccID = actor.state.Record.AccountID
	}
	actor.mu.Unlock()

	if cancelNativeID != "" {
		if rt, err := k.accounts.AcquireRuntime(ctx, cancelAccID); err == nil {
			_ = rt.CancelTurn(ctx, cancelNativeID, cancelTurnID)
		}
	}
	return k.performAccountSwitchNow(ctx, actor, targetAcc, autoResumeQueue)
}

func (k *Kernel) executePendingAccountSwitch(actor *SessionActor) {
	actor.mu.Lock()
	pas := actor.state.PendingAccountSwitch
	actor.state.PendingAccountSwitch = nil
	actor.mu.Unlock()
	if pas == nil {
		return
	}
	targetAcc, err := k.accounts.GetAccount(pas.TargetAccountID)
	if err != nil {
		return
	}
	_, _ = k.performAccountSwitchNow(context.Background(), actor, targetAcc, pas.AutoResumeQueue)
}

func (k *Kernel) performAccountSwitchNow(ctx context.Context, actor *SessionActor, targetAcc *model.Account, autoResumeQueue bool) (*SwitchAccountResult, error) {
	now := k.clk.NowMs()
	actor.mu.Lock()
	fromAccID := actor.state.Record.AccountID
	fromLabel := actor.state.AccountLabel
	oldNativeID := actor.state.Record.NativeID
	wsRoot := actor.state.Record.WorkspaceRoot
	title := effectiveTitle(actor.state)
	handoff := buildHandoffSummary(actor.state)
	agentID := actor.state.Record.AgentID
	actor.mu.Unlock()

	drv, ok := k.accounts.Pool().Driver(agentID)
	if !ok {
		return nil, model.NewError(model.ErrorCodeAgentUnavailable, "driver unavailable")
	}

	resolvedMode := model.AccountSwitchModeRebind
	newNativeID := oldNativeID
	portAttempted := false
	portResult := ""

	fromEnv, _ := k.accounts.ResolveAccountEnv(fromAccID)
	toEnv, err := k.accounts.ResolveAccountEnv(targetAcc.AccountID)
	if err != nil {
		return nil, err
	}

	if targetAcc.SwitchMode == model.AccountSwitchModeHot {
		resolvedMode = model.AccountSwitchModeHot
	} else if targetAcc.SwitchMode == model.AccountSwitchModePort {
		portRes, _ := drv.PortHistory(ctx, driver.PortHistoryReq{
			FromAccount: fromEnv,
			ToAccount:   toEnv,
			NativeID:    oldNativeID,
		})
		portAttempted = portRes.Attempted
		portResult = portRes.Result
		if portRes.PortedNativeID != "" {
			resolvedMode = model.AccountSwitchModePort
			newNativeID = portRes.PortedNativeID
		} else {
			resolvedMode = model.AccountSwitchModeRebind
		}
	}

	if resolvedMode == model.AccountSwitchModeRebind {
		rt, err := k.accounts.AcquireRuntime(ctx, targetAcc.AccountID)
		if err != nil {
			return nil, err
		}
		created, err := rt.CreateSession(ctx, driver.CreateSessionReq{
			Title:         title,
			WorkspaceRoot: wsRoot,
		})
		if err != nil {
			return nil, err
		}
		newNativeID = created.NativeID
	}

	bindings, _ := k.st.ListSessionBindings(actor.SessionID())
	nextOrd := int32(len(bindings))
	_ = k.st.AddSessionBinding(&model.SessionBinding{
		SessionID:   actor.SessionID(),
		Ordinal:     nextOrd,
		AccountID:   targetAcc.AccountID,
		NativeID:    newNativeID,
		SwitchMode:  resolvedMode,
		PortAttempt: portAttempted,
		PortResult:  portResult,
		Active:      true,
		CreatedAtMs: now,
	})

	swInfo := &model.AccountSwitchedInfo{
		FromAccountID:  fromAccID,
		FromLabel:      firstNonEmpty(fromLabel, fromAccID),
		ToAccountID:    targetAcc.AccountID,
		ToLabel:        targetAcc.Label,
		Mode:           resolvedMode,
		PortAttempted:  portAttempted,
		PortResult:     portResult,
		HandoffSummary: handoff,
	}

	actor.mu.Lock()
	actor.state.Record.AccountID = targetAcc.AccountID
	actor.state.Record.NativeID = newNativeID
	actor.state.AccountLabel = targetAcc.Label
	actor.state.PendingAccountSwitch = nil
	actor.state.AccountSwitchSugg = nil
	actor.state.AccountBlocked = false
	actor.state.AccountBlockReason = ""
	actor.state.PortPendingCheck = (resolvedMode == model.AccountSwitchModePort)
	actor.state.AttentionFlags &^= (model.AttentionQuota | model.AttentionAuthRequired | model.AttentionError)
	actor.state.AttentionSummary = ""
	if autoResumeQueue && actor.state.Queue.Paused {
		actor.state.Queue.Paused = false
		actor.state.QueuePausedBySystem = false
		actor.state.Queue.PausedReason = ""
		actor.state.Queue.Version++
		_ = k.st.SaveQueueState(actor.state.Queue)
	}
	var swPhRes ReduceResult
	updatePhase(actor.state, now, &swPhRes)
	actor.ensureDequeueScheduledLocked(now)
	_ = k.st.UpsertSession(&actor.state.Record)

	divider := model.Item{
		ItemID:          ids.NewPrefixed("sw"),
		Kind:            model.ItemKindAccountSwitched,
		Status:          model.ItemStatusCompleted,
		Text:            fmt.Sprintf("已切换算力账号：%s → %s", swInfo.FromLabel, swInfo.ToLabel),
		AccountSwitched: swInfo,
		StartedAtMs:     now,
		UpdatedAtMs:     now,
	}
	actor.state.ItemIndex[divider.ItemID] = len(actor.state.Items)
	actor.state.Items = append(actor.state.Items, divider)
	qCopy := actor.state.Queue
	actor.appendEventsLocked([]model.SessionEvent{
		{TsMs: now, ItemID: divider.ItemID, Kind: model.EventItemUpsert, ItemUpsert: &divider},
		{TsMs: now, Kind: model.EventDetailPatch, DetailPatch: &model.SessionDetailPatch{
			ActiveAccountID:             targetAcc.AccountID,
			PendingAccountSwitchCleared: true,
			Queue:                       &qCopy,
		}},
	})
	RefreshDerivedFlags(actor.state)
	detail := actor.DetailLocked()
	row := detail.Row
	canSend := actor.state.Record.Capabilities.SendMessage
	actor.mu.Unlock()

	rev := k.proj.UpsertSessionRow(row, canSend, true)
	if autoResumeQueue {
		go k.tryDequeue(actor.SessionID())
	}
	return &SwitchAccountResult{
		ResolvedMode:      resolvedMode,
		EffectiveNextTurn: false,
		Detail:            detail,
		Notice:            fmt.Sprintf("已切换至「%s」并承接上下文", targetAcc.Label),
		AppliedRev:        rev,
	}, nil
}

func (k *Kernel) downgradePortToRebind(actor *SessionActor) {
	actor.mu.Lock()
	accID := actor.state.Record.AccountID
	actor.mu.Unlock()
	if acc, err := k.accounts.GetAccount(accID); err == nil {
		cp := *acc
		cp.SwitchMode = model.AccountSwitchModeRebind
		_, _ = k.performAccountSwitchNow(context.Background(), actor, &cp, true)
	}
}

// --- Attach / Detach / History / Approvals / Attention / Config / Controls / Annotations ---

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

	// #378 P1-A & #383 P0-2: Always hydrate cold sessions (migrated or discovered) with empty Items
	// on first attach (5s timeout, outside lock) so opening any existing session shows history immediately!
	actor.mu.Lock()
	needHydrate := !actor.state.Hydrated && len(actor.state.Items) == 0 && actor.state.Record.NativeID != ""
	accID := actor.state.Record.AccountID
	nativeID := actor.state.Record.NativeID
	actor.mu.Unlock()

	if needHydrate {
		hCtx, hCancel := context.WithTimeout(context.Background(), 5*time.Second)
		if rt, err := k.accounts.AcquireRuntime(hCtx, accID); err == nil {
			if page, pErr := rt.FetchHistoryPage(hCtx, driver.HistoryPageReq{
				SessionID: sessionID,
				NativeID:  nativeID,
				Limit:     40,
			}); pErr == nil {
				actor.mu.Lock()
				if len(actor.state.Items) == 0 && len(page.Items) > 0 {
					actor.state.Items = append([]model.Item(nil), page.Items...)
					for i, it := range actor.state.Items {
						actor.state.ItemIndex[it.ItemID] = i
					}
				}
				actor.state.History = model.HistoryWindow{
					HasOlder:     page.HasMore,
					OldestCursor: page.NextCursor,
				}
				actor.state.Hydrated = true
				actor.mu.Unlock()
			}
		}
		hCancel()
	}

	actor.mu.Lock()
	sub := &SessionSubscriber{
		ID:   subID,
		Ch:   make(chan model.SessionEvent, 256),
		done: make(chan struct{}),
	}
	actor.subs[subID] = sub
	headSeq := actor.state.Record.HeadSeq
	detail := actor.DetailLocked()

	needSnap := preferSnapshot || afterSeq == 0 || (maxReplay > 0 && headSeq > afterSeq && headSeq-afterSeq > uint64(maxReplay))
	var snap *model.SessionSnapshot
	var replay []model.SessionEvent
	var replayFrom, replayTo uint64

	if needSnap {
		s := actor.SnapshotLocked(now)
		snap = &s
		replayFrom = headSeq
		replayTo = headSeq
	} else if afterSeq < headSeq {
		actor.mu.Unlock()
		k.syncHotSessions()
		evs, _ := k.st.ListEventsAfter(sessionID, afterSeq, int(maxReplay))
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
	accID := actor.state.Record.AccountID
	nativeID := actor.state.Record.NativeID
	actor.mu.Unlock()
	rt, err := k.accounts.AcquireRuntime(ctx, accID)
	if err != nil {
		return driver.HistoryPageResult{}, err
	}
	return rt.FetchHistoryPage(ctx, driver.HistoryPageReq{
		SessionID:    sessionID,
		NativeID:     nativeID,
		BeforeCursor: beforeCursor,
		Limit:        limit,
	})
}

func (k *Kernel) CancelTurn(ctx context.Context, sessionID, turnID string) (bool, string, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return false, "", model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	actor.mu.Lock()
	accID := actor.state.Record.AccountID
	nativeID := actor.state.Record.NativeID
	if turnID == "" && actor.state.Foreground.Kind != FGNone {
		turnID = actor.state.Foreground.NativeTurnID
	}
	res := BeginCancel(actor.state, now)
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	actor.mu.Unlock()
	if res.DirectoryDirty {
		k.proj.UpsertSessionRow(row, canSend, true)
	}
	rollbackCancel := func() {
		actor.mu.Lock()
		if actor.state.Foreground.Kind == FGCancelling {
			if actor.state.Foreground.Saved != nil {
				actor.state.Foreground = *actor.state.Foreground.Saved
			} else {
				actor.state.Foreground = ForegroundSlot{Kind: FGNone}
			}
			var r ReduceResult
			updatePhase(actor.state, k.clk.NowMs(), &r)
			row = BuildSessionRow(actor.state)
			canSend = actor.state.Record.Capabilities.SendMessage
			actor.mu.Unlock()
			k.proj.UpsertSessionRow(row, canSend, true)
			return
		}
		actor.mu.Unlock()
	}
	rt, err := k.accounts.AcquireRuntime(ctx, accID)
	if err != nil {
		rollbackCancel()
		return false, err.Error(), err
	}
	if err := rt.CancelTurn(ctx, nativeID, turnID); err != nil {
		rollbackCancel()
		return false, err.Error(), err
	}
	return true, "已发送停止信号", nil
}

func (k *Kernel) DecideApproval(ctx context.Context, dec model.ApprovalDecision, deviceID string) (model.Approval, bool, uint64, error) {
	actor, ok := k.getActor(dec.SessionID)
	if !ok {
		return model.Approval{}, false, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	actor.mu.Lock()
	ap, exists := actor.state.PendingApprovals[dec.ApprovalID]
	if !exists {
		actor.mu.Unlock()
		if stored, err := k.st.GetApproval(dec.ApprovalID); err == nil {
			return *stored, true, k.proj.CurrentRev(), nil
		}
		return model.Approval{}, false, 0, model.NewError(model.ErrorCodeNotFound, "approval not found")
	}
	if dec.ExpectedVersion > 0 && ap.Version != dec.ExpectedVersion {
		actor.mu.Unlock()
		return ap, true, k.proj.CurrentRev(), nil
	}
	switch dec.Action {
	case model.ApprovalActionApproveOnce, model.ApprovalActionApproveSession:
		ap.State = model.ApprovalStateApproved
	case model.ApprovalActionEditAndApprove:
		ap.State = model.ApprovalStateModified
		ap.OverwriteArgsJSON = dec.OverwriteArgsJSON
	case model.ApprovalActionDeferToDesktop:
		ap.State = model.ApprovalStateDeferredToDesktop
	default:
		ap.State = model.ApprovalStateRejected
	}
	ap.Version++
	ap.ResolvedAtMs = now
	ap.ResolvedBy = deviceID
	ap.ResolutionReason = dec.Reason
	accID := actor.state.Record.AccountID
	actor.mu.Unlock()

	if rt, err := k.accounts.AcquireRuntime(ctx, accID); err == nil {
		_ = rt.DecideApproval(ctx, ap.ApprovalID, dec)
	}
	k.IngestFact(model.FactApprovalResolved{
		FactMeta: model.FactMeta{SID: dec.SessionID, TsMs: now},
		Approval: ap,
	})
	rev := k.proj.PublishApproval(model.ApprovalUpdated{Approval: ap})
	return ap, false, rev, nil
}

func (k *Kernel) AckAttention(sessionID string, flagsMask uint32) (uint32, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return 0, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	actor.mu.Lock()
	clearMask := model.AttentionFlag(flagsMask)
	if clearMask == 0 {
		clearMask = model.AttentionError | model.AttentionQuota | model.AttentionAuthRequired
	}
	actor.state.AttentionFlags &^= clearMask
	if actor.state.AttentionFlags == model.AttentionNone {
		actor.state.AttentionSummary = ""
	}
	rem := uint32(actor.state.AttentionFlags)
	actor.ensureDequeueScheduledLocked(k.clk.NowMs())
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	actor.mu.Unlock()
	rev := k.proj.UpsertSessionRow(row, canSend, true)
	return rem, rev, nil
}

func (k *Kernel) AckNotification(notifID, sessionID, deviceID string, allForSession bool) (uint64, error) {
	if err := k.st.AckNotification(notifID, sessionID, allForSession); err != nil {
		return 0, err
	}
	rev := k.proj.PublishNotificationAcked(model.NotificationAcked{
		NotifID:            notifID,
		SessionID:          sessionID,
		AckedAllForSession: allForSession,
		AckedByDeviceID:    deviceID,
		AckedAtMs:          k.clk.NowMs(),
	})
	return rev, nil
}

func (k *Kernel) SetSessionConfig(ctx context.Context, sessionID string, mdl *model.ModelSelection, settings []model.SettingValue, expectedRev uint64) (model.SessionConfig, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.SessionConfig{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	actor.mu.Lock()
	if expectedRev > 0 && actor.state.Record.ActiveConfig.ConfigRev != expectedRev {
		actor.mu.Unlock()
		return model.SessionConfig{}, 0, model.NewError(model.ErrorCodeConflict, "config_rev mismatch")
	}
	if mdl != nil {
		actor.state.Record.ActiveConfig.Model = mdl
	}
	if settings != nil {
		actor.state.Record.ActiveConfig.Settings = settings
	}
	actor.state.Record.ActiveConfig.ConfigRev++
	cfg := actor.state.Record.ActiveConfig
	_ = k.st.UpsertSession(&actor.state.Record)
	actor.appendEventsLocked([]model.SessionEvent{{
		TsMs:        now,
		Kind:        model.EventDetailPatch,
		DetailPatch: &model.SessionDetailPatch{Config: &cfg},
	}})
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	actor.mu.Unlock()
	rev := k.proj.UpsertSessionRow(row, canSend, true)
	return cfg, rev, nil
}

func (k *Kernel) GetControlCatalog(ctx context.Context, agentID, sessionID, accountID, wsRoot string) (*model.ControlCatalog, error) {
	var nativeID string
	var cu *model.ContextUsage
	if sessionID != "" {
		if actor, ok := k.getActor(sessionID); ok {
			actor.mu.Lock()
			agentID = actor.state.Record.AgentID
			accountID = actor.state.Record.AccountID
			nativeID = actor.state.Record.NativeID
			wsRoot = actor.state.Record.WorkspaceRoot
			cu = actor.state.ContextUsage
			actor.mu.Unlock()
		}
	}
	if accountID == "" && agentID != "" {
		accountID = k.accounts.DefaultAccountID(agentID)
	}
	rt, err := k.accounts.AcquireRuntime(ctx, accountID)
	if err != nil {
		return nil, err
	}
	cat, err := rt.GetControlCatalog(ctx, nativeID, wsRoot)
	if err != nil {
		return nil, err
	}
	cat.SessionID = sessionID
	if cat.ContextUsage == nil {
		cat.ContextUsage = cu
	}
	if len(cat.QuotaWindows) == 0 {
		cat.QuotaWindows = k.accounts.Ledger().LocalWindows(agentID, accountID)
	}
	return cat, nil
}

func (k *Kernel) ExecuteSlashCommand(ctx context.Context, sessionID, cmdName, args string) (string, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return "", model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	actor.mu.Lock()
	accID := actor.state.Record.AccountID
	nativeID := actor.state.Record.NativeID
	actor.mu.Unlock()
	rt, err := k.accounts.AcquireRuntime(ctx, accID)
	if err != nil {
		return "", err
	}
	return rt.ExecuteSlashCommand(ctx, nativeID, cmdName, args)
}

func (k *Kernel) AnnotateSession(sessionID string, title *string, pinned, starred, archived *bool) (model.SessionRow, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.SessionRow{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	ann := &model.SessionAnnotation{
		SessionID:   sessionID,
		Title:       title,
		Pinned:      pinned,
		Starred:     starred,
		Archived:    archived,
		UpdatedAtMs: now,
	}
	if err := k.st.UpsertAnnotation(ann); err != nil {
		return model.SessionRow{}, 0, err
	}
	stored, _ := k.st.GetAnnotation(sessionID)
	actor.mu.Lock()
	actor.state.Annotation = stored
	accID := actor.state.Record.AccountID
	nativeID := actor.state.Record.NativeID
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	actor.mu.Unlock()
	rev := k.proj.UpsertSessionRow(row, canSend, true)
	// #400 #1: Sync user annotations back to desktop host if runtime implements SessionAnnotator.
	go func() {
		if rt, err := k.accounts.AcquireRuntime(context.Background(), accID); err == nil {
			if sa, ok := rt.(driver.SessionAnnotator); ok {
				_ = sa.UpdateSessionAnnotations(context.Background(), nativeID, title, pinned, starred, archived)
			}
		}
	}()
	return row, rev, nil
}

func (k *Kernel) DeleteSession(ctx context.Context, sessionID string, localOnly bool) (bool, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return false, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	_ = k.st.MarkSessionDeleted(sessionID, now)

	remoteDeleted := false
	if !localOnly {
		actor.mu.Lock()
		accID := actor.state.Record.AccountID
		nativeID := actor.state.Record.NativeID
		actor.mu.Unlock()
		if rt, err := k.accounts.AcquireRuntime(ctx, accID); err == nil {
			if rt.DeleteSession(ctx, nativeID) == nil {
				remoteDeleted = true
			}
		}
	}
	// Clear busy/task state and propagate up to parent before removing actor (#478).
	actor.mu.Lock()
	hadBusy := actor.state.IsExternallyBusy()
	hadTasks := hasDisplayTasks(actor.state)
	actor.state.Foreground = ForegroundSlot{Kind: FGNone}
	actor.state.ChildrenBusy = make(map[string]string)
	actor.state.LiveTasks = make(map[string]model.LiveTask)
	actor.state.ChildrenTasks = make(map[string][]model.LiveTask)
	actor.mu.Unlock()
	if hadBusy {
		k.propagateChildBusy(sessionID)
	}
	if hadTasks {
		k.propagateChildTasks(sessionID)
	}

	k.mu.Lock()
	delete(k.actors, sessionID)
	k.mu.Unlock()
	actor.Close()
	rev := k.proj.RemoveSessionRow(sessionID)
	return remoteDeleted, rev, nil
}

func (k *Kernel) GetSubagentGraph(ctx context.Context, sessionID string, boardLimit int) (*model.SubagentGraph, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return nil, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	actor.mu.Lock()
	accID := actor.state.Record.AccountID
	nativeID := actor.state.Record.NativeID
	actor.mu.Unlock()
	rt, err := k.accounts.AcquireRuntime(ctx, accID)
	if err != nil {
		return nil, err
	}
	g, err := rt.GetSubagentGraph(ctx, nativeID, boardLimit)
	if err == nil && g != nil {
		actor.mu.Lock()
		actor.state.SubagentGraph = g
		actor.mu.Unlock()
	}
	return g, err
}

func (k *Kernel) ListAutomations(ctx context.Context, agentFilter string) ([]model.AutomationJob, error) {
	var out []model.AutomationJob
	for _, drv := range k.accounts.Pool().ListDrivers() {
		if agentFilter != "" && drv.ID() != agentFilter {
			continue
		}
		accID := k.accounts.DefaultAccountID(drv.ID())
		if rt, err := k.accounts.AcquireRuntime(ctx, accID); err == nil {
			if jobs, err := rt.ListAutomations(ctx); err == nil {
				out = append(out, jobs...)
			}
		}
	}
	k.proj.SetAutomations(out)
	return out, nil
}

func (k *Kernel) TriggerAutomation(ctx context.Context, agentID, automationID string) (string, error) {
	accID := k.accounts.DefaultAccountID(agentID)
	rt, err := k.accounts.AcquireRuntime(ctx, accID)
	if err != nil {
		return "", err
	}
	return rt.TriggerAutomation(ctx, automationID)
}

func (k *Kernel) SessionRoots(sessionID string) (wsRoot string, authRoots []string) {
	var agentID, nativeID string
	if actor, ok := k.getActor(sessionID); ok {
		actor.mu.Lock()
		wsRoot = actor.state.Record.WorkspaceRoot
		authRoots = append([]string(nil), actor.state.Record.AuthorizedRoots...)
		agentID = actor.state.Record.AgentID
		nativeID = actor.state.Record.NativeID
		actor.mu.Unlock()
	}
	if agentID != "" && nativeID != "" {
		if drv, ok := k.accounts.Pool().Driver(agentID); ok {
			if prov, ok := drv.(driver.AuthorizedRootsProvider); ok {
				authRoots = mergeUniqueRoots(authRoots, prov.DefaultAuthorizedRoots(nativeID))
			}
		}
	}
	return wsRoot, authRoots
}

func mergeUniqueRoots(base, extra []string) []string {
	if len(extra) == 0 {
		return base
	}
	seen := make(map[string]bool, len(base)+len(extra))
	out := make([]string, 0, len(base)+len(extra))
	add := func(r string) {
		r = strings.TrimSpace(r)
		if r == "" {
			return
		}
		key := strings.ToLower(r)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, r)
	}
	for _, r := range base {
		add(r)
	}
	for _, r := range extra {
		add(r)
	}
	return out
}

func (k *Kernel) resolveAttachmentRefs(blobIDs []string) []model.AttachmentRef {
	if len(blobIDs) == 0 {
		return nil
	}
	out := make([]model.AttachmentRef, 0, len(blobIDs))
	for _, id := range blobIDs {
		if bf, err := k.st.GetBlobFile(id); err == nil {
			out = append(out, model.AttachmentRef{
				BlobID:    bf.BlobID,
				Filename:  bf.Filename,
				MimeType:  bf.MimeType,
				SizeBytes: bf.SizeBytes,
				SHA256Hex: bf.SHA256Hex,
				FilePath:  bf.FilePath,
				IsImage:   strings.HasPrefix(bf.MimeType, "image/"),
			})
		}
	}
	return out
}

func buildHandoffSummary(s *SessionState) string {
	var sb strings.Builder
	sb.WriteString("会话主题: ")
	sb.WriteString(effectiveTitle(s))
	if s.Record.WorkspaceRoot != "" {
		sb.WriteString(" | 工作区: ")
		sb.WriteString(s.Record.WorkspaceRoot)
	}
	if n := len(s.Items); n > 0 {
		last := s.Items[n-1]
		sb.WriteString(" | 最近进展: ")
		sb.WriteString(truncateTitle(last.Text, 120))
	}
	return sb.String()
}

func truncateTitle(s string, maxRunes int) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes]) + "…"
}
