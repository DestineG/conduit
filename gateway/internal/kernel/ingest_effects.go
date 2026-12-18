package kernel

import (
	"context"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
)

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
		_ = k.accounts.UpdateAccountQuota(f)
		return
	case model.FactAccountStatusChanged:
		if acc, err := k.accounts.UpdateHealth(f, now); err == nil {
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
			prevFlags := a.state.AttentionFlags
			if f.State == model.AccountStateReady {
				a.state.AttentionFlags &^= model.AttentionAuthRequired
				if a.state.AccountBlockKind == "auth" && a.state.AttentionSummary == a.state.AccountBlockReason {
					a.state.AttentionSummary = ""
				}
			}
			if f.State != model.AccountStateReady || a.state.AccountBlockKind != "quota" {
				a.state.AccountBlocked = blocked
				a.state.AccountBlockKind = ""
				if blocked {
					a.state.AccountBlockKind = "auth"
					if f.State == model.AccountStateQuotaExhausted {
						a.state.AccountBlockKind = "quota"
					}
					a.state.AccountBlockReason = f.Reason
				} else {
					a.state.AccountBlockReason = ""
				}
			}
			changed := prevBlocked != a.state.AccountBlocked || prevFlags != a.state.AttentionFlags
			var r ReduceResult
			updatePhase(a.state, now, &r)
			a.ensureDequeueScheduledLocked(now)
			row := BuildSessionRow(a.state)
			canSend := a.state.Record.Capabilities.SendMessage
			a.mu.Unlock()
			if changed || r.DirectoryDirty {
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
	obs, observed := fact.(model.FactInputsObserved)
	if observed {
		k.reconcileInputNotificationsLocked(actor, res.PreviousInputs)
		if actor.deferredIdleFlush && SlotFree(actor.state) && len(actor.state.PendingInputs) == 0 {
			res.TriggerFlushOnIdle = true
		}
		actor.deferredIdleFlush = false
	}
	k.syncInputNotifications(actor.state, res.PreviousInputs, obs.Replay, now)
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
	shouldSwitch := res.TriggerSwitchCheck || (actor.state.PendingAccountSwitch != nil && CanSwitchAccountNow(actor.state))
	shouldFlushOnIdle := res.TriggerFlushOnIdle
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	actor.mu.Unlock()

	for _, ev := range res.Events {
		if ev.Kind == model.EventTurnCompleted {
			k.scheduleQuota(row.AccountID, true)
			break
		}
	}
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
	if shouldSwitch {
		go k.executePendingAccountSwitch(actor)
	}
	if shouldFlushOnIdle {
		go k.tryFlushPendingOnIdle(actor)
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
		createdAt := f.CreatedAtMs
		if createdAt == 0 {
			createdAt = now
		}
		updatedAt := f.UpdatedAtMs
		if updatedAt == 0 {
			updatedAt = createdAt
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
			Capabilities:    caps.ForSessionKind(f.Kind),
			ReadonlyHint:    f.ReadonlyHint,
			CreatedAtMs:     createdAt,
			UpdatedAtMs:     updatedAt,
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
		// Managed sessions need their original working directory for account rebinds.
		if actor.state.Record.Origin != model.SessionOriginManaged || actor.state.Record.WorkspaceRoot == "" {
			actor.state.Record.WorkspaceRoot = wsRoot
		}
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
	if f.Kind == model.SessionKindSubagent && actor.state.Record.Kind != f.Kind {
		actor.state.Record.Kind = f.Kind
		recordChanged = true
	}
	caps := actor.state.Record.Capabilities
	if f.Capabilities != nil {
		caps = *f.Capabilities
	}
	caps = caps.ForSessionKind(actor.state.Record.Kind)
	if !capabilitiesEqual(actor.state.Record.Capabilities, caps) {
		actor.state.Record.Capabilities = caps
		recordChanged = true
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
	updatedChanged := false
	if f.UpdatedAtMs > actor.state.Record.UpdatedAtMs {
		actor.state.Record.UpdatedAtMs = f.UpdatedAtMs
		updatedChanged = true
	}
	// #405 P0-3: Sync remote Pinned/Starred/Archived as baseline (user session_annotations override wins).
	remoteAnnChanged := actor.state.RemotePinned != f.Pinned ||
		actor.state.RemoteStarred != f.Starred ||
		actor.state.RemoteArchived != f.Archived
	actor.state.RemotePinned = f.Pinned
	actor.state.RemoteStarred = f.Starred
	actor.state.RemoteArchived = f.Archived
	var recToSave model.SessionRecord
	if recordChanged {
		recToSave = actor.state.Record
	}
	projDirty := recordChanged || linToSave != nil || updatedChanged || remoteAnnChanged
	var row model.SessionRow
	var canSend bool
	if projDirty {
		row = BuildSessionRow(actor.state)
		canSend = actor.state.Record.Capabilities.SendMessage
	}
	actor.mu.Unlock()
	if recordChanged {
		_ = k.st.UpsertSession(&recToSave)
	}
	if linToSave != nil {
		_ = k.st.UpsertSessionLineage(linToSave)
	}
	if projDirty {
		k.proj.UpsertSessionRow(row, canSend, false)
	}
}

func (k *Kernel) handleSessionDeleted(sessionID string, now int64) {
	if sessionID == "" {
		return
	}
	actor, _ := k.getActor(sessionID)
	if actor != nil {
		actor.mu.Lock()
	}
	k.deleteSessionAndUnlock(sessionID, now, actor)
}

// deleteSessionAndUnlock consumes the lock held by the caller when a session
// is loaded. Driver tombstones may also target an unloaded session.
func (k *Kernel) deleteSessionAndUnlock(sessionID string, now int64, loaded *SessionActor) {
	_ = k.st.MarkSessionDeleted(sessionID, now)
	// #484 P1-GW-2: Clear busy/task state and propagate up to parent BEFORE removing actor
	// so deleted child sessions never leave orphaned ChildrenBusy or ChildrenTasks on parents.
	if actor := loaded; actor != nil {
		prev := actor.state.PendingInputs
		actor.state.PendingInputs = make(map[string]model.PendingInput)
		if len(prev) > 0 {
			var res ReduceResult
			updatePhase(actor.state, now, &res)
			detail := actor.DetailLocked()
			detail.HeadSeq++
			actor.appendEventsLocked([]model.SessionEvent{{TsMs: now, Kind: model.EventDetailPatch, DetailPatch: &model.SessionDetailPatch{Detail: &detail}}})
		}
		k.reconcileInputNotificationsLocked(actor, prev)
		k.syncInputNotifications(actor.state, prev, false, now)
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
			c.actor.state.Record.Capabilities = c.actor.state.Record.Capabilities.ForSessionKind(newKind)
			recCopy := c.actor.state.Record
			row := BuildSessionRow(c.actor.state)
			canSend := c.actor.state.Record.Capabilities.SendMessage
			c.actor.mu.Unlock()
			_ = k.st.UpsertSession(&recCopy)
			k.proj.UpsertSessionRow(row, canSend, false)
		}
	}
}
