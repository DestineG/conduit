package kernel

import (
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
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
		k.collector.Wake()
		if f.SourceID == k.agents.Standard(f.AgentID) {
			k.collector.RPC(f)
			if f.Observation.EventID != "" {
				k.quotas.Activity(f.AgentID, now, false)
			}
		}
		return
	case model.FactQuotaUpdated:
		if f.SourceID == k.agents.Standard(f.AgentID) && !f.Stale {
			k.quotas.PushDesktop(f)
		}
		return
	case model.FactAgentHealthChanged:
		if f.SourceID == k.agents.Standard(f.AgentID) {
			k.reviewDesktopQueues(f.AgentID, now)
			k.quotas.Activity(f.AgentID, now, true)
			k.scheduleQuota(f.AgentID, false)
		}
		return
	case model.FactTurnStarted, model.FactTurnCompleted:
		k.collector.Wake()
		id, src, _, _ := factOwner(fact)
		if src != "" && src == k.agents.Standard(id) {
			k.quotas.Activity(id, now, false)
		}

	case model.FactSessionDiscovered:
		k.handleSessionDiscovered(f, now)
		return
	case model.FactSessionDeleted:
		k.bindingMu.Lock()
		defer k.bindingMu.Unlock()
		a, ok := k.resolveOwnedActor(f)
		if !ok {
			if _, _, _, bound := factOwner(f); !bound {
				k.handleSessionDeleted(f.SID, now)
			}
			return
		}
		a.mu.Lock()
		if !k.currentActorLocked(a) || a.state.Record.SourceReadOnly || !matchesOwner(a.state.Record, f) {
			a.mu.Unlock()
			return
		}
		k.deleteSessionAndUnlock(a.state.Record.SessionID, now, a)
		return
	case model.FactTopLevelSnapshot:
		k.enqueueSnapshot(f)
		return
	case model.FactRuntimeLost:
		k.handleRuntimeFact(f.SourceID, f.AgentID, f, now)
		return
	case model.FactActivityObserved:
		if f.SID == "" && (f.SourceID != "" || f.AgentID != "") {
			k.handleRuntimeFact(f.SourceID, f.AgentID, f, now)
			return
		}
	}

	k.ingestSessionFact(fact, now, nil)
}

func (k *Kernel) ingestSessionFact(fact model.Fact, now int64, guard func(*SessionActor) bool) {
	actor, ok := k.lockOwnedActor(fact)
	if !ok {
		return
	}
	// The connection can retire while a callback waits for this actor.
	if start, ok := fact.(model.FactTurnStarted); ok && start.Connection.Retired() {
		actor.mu.Unlock()
		return
	}
	if guard != nil && !guard(actor) {
		actor.mu.Unlock()
		return
	}
	sid := actor.state.Record.SessionID
	// Approvals also carry a session key in their persisted payload.
	switch f := fact.(type) {
	case model.FactApprovalRequested:
		f.Approval.SessionID = sid
		fact = f
	case model.FactApprovalResolved:
		pending, ok := actor.state.PendingApprovals[f.Approval.ApprovalID]
		if !ok || pending.Version+1 != f.Approval.Version {
			actor.mu.Unlock()
			return
		}
		f.Approval.SessionID = sid
		fact = f
	}

	after := k.applyFactLocked(actor, fact, now)
	actor.mu.Unlock()
	after()
}

// Publish reductions in receive order under one actor lock. Effects that
// can acquire other actor locks must wait until the batch has finished.
func (k *Kernel) applyFactLocked(actor *SessionActor, fact model.Fact, now int64) func() {
	sid := actor.state.Record.SessionID
	wasExtBusy := actor.state.IsExternallyBusy()
	wasTasks := collectDisplayTasks(actor.state)
	if f, ok := fact.(model.FactTurnCompleted); ok && f.Outcome == "quota_exhausted" {
		// Record the block under the actor lock, after any wait to enter it.
		now = k.clk.NowMs()
	}
	res := Reduce(actor.state, fact, now)
	if res.QuotaExhausted {
		// Sample acceptance can precede publication. Fence each exhaustion,
		// including a second one while an earlier block is still active.
		actor.state.BlockedAtEvidenceRev = actor.currentEvidence()
	}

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
		if apRes.Approval.State == model.ApprovalStateExpired {
			k.proj.PublishApproval(model.ApprovalUpdated{Approval: apRes.Approval})
		}
	}
	nowExtBusy := actor.state.IsExternallyBusy()
	nowTasks := collectDisplayTasks(actor.state)

	shouldFlushOnIdle := res.TriggerFlushOnIdle
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	if res.DirectoryDirty {
		k.proj.UpsertSessionRow(row, canSend, res.DirectoryImmediate)
	}
	if res.Notification != nil {
		res.Notification.NotifID = ids.NewPrefixed("ntf")
		k.proj.PublishNotification(*res.Notification)
	}
	return func() {
		for _, ev := range res.Events {
			if ev.Kind == model.EventTurnCompleted {
				k.scheduleQuota(row.AgentID, true)
				break
			}
		}
		if wasExtBusy != nowExtBusy {
			k.propagateChildBusy(sid)
		}
		if !liveTaskSliceEqual(wasTasks, nowTasks) {
			k.propagateChildTasks(sid)
		}
		if shouldFlushOnIdle {
			go k.tryFlushPendingOnIdle(actor)
		}
	}
}

func (k *Kernel) handleSessionDiscovered(f model.FactSessionDiscovered, now int64) {
	if f.Kind == model.SessionKindBackground {
		return
	}
	k.bindingMu.Lock()
	defer k.bindingMu.Unlock()
	sourceID := f.SourceID
	if sourceID == "" && f.AgentID != "" {
		sourceID = k.agents.Standard(f.AgentID)
	}
	d, ok := k.source(sourceID)
	if !ok || !d.SessionsEnabled || d.AgentID != f.AgentID || d.ReadOnly {
		return
	}
	actor, exists := k.getActor(f.SID)
	collision := false
	if exists {
		actor.mu.Lock()
		collision = (f.NativeID != "" && actor.state.Record.NativeID != f.NativeID) || (sourceID != "" && actor.state.Record.SourceID != sourceID) || (f.AgentID != "" && actor.state.Record.AgentID != f.AgentID)
		actor.mu.Unlock()
		exists = !collision
	}
	if !exists && f.NativeID != "" {
		actor, exists = k.findActorByNativeSource(f.AgentID, sourceID, f.NativeID)
	}
	if !exists && f.PartialUpdate {
		return
	}
	revived := false
	if !exists {
		rec, err := k.st.GetSession(f.SID)
		if err != nil && err != store.ErrNotFound {
			return
		}
		if rec != nil && ((f.NativeID != "" && rec.NativeID != f.NativeID) || (sourceID != "" && rec.SourceID != sourceID) || (f.AgentID != "" && rec.AgentID != f.AgentID)) {
			collision = true
			rec = nil
		}
		// A retired discovery stub can share its canonical SID with the incoming fact.
		// Prefer a surviving (possibly detached) binding over that tombstone.
		tombstone := rec != nil && rec.DeletedAtMs != 0
		if (rec == nil || tombstone) && f.NativeID != "" {
			rec, err = k.st.FindSessionByNative(f.AgentID, sourceID, f.NativeID)
			if err != nil && err != store.ErrNotFound {
				return
			}
		}
		if tombstone && (rec == nil || rec.DeletedAtMs != 0) {
			return
		}
		if rec != nil {
			anns, err := k.st.ListAnnotations()
			if err != nil {
				return
			}
			if rec.DetachedAtMs != 0 {
				if !f.AllowRevive {
					return
				}
				rec.DetachedAtMs = 0
				if err := k.st.ClearSessionDetached(rec.SessionID); err != nil {
					return
				}
			}
			actor = k.hydrateSession(*rec, anns)
			exists, revived = true, true
		} else if deleted, err := k.st.IsNativeSessionDeleted(f.AgentID, sourceID, f.NativeID); err != nil || deleted {
			return
		} else if collision {
			f.SID = sources.SessionID(f.AgentID, sourceID, f.NativeID)
		}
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

	if !exists {
		caps := model.Capabilities{SendMessage: true}
		if f.Capabilities != nil {
			caps = *f.Capabilities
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
			SessionID:      f.SID,
			RemoteArchived: f.HasRemoteAnnotations && f.Archived,
			AgentID:        f.AgentID,
			SourceID:       sourceID, SessionGen: d.SessionGen, SourceLabel: d.Label,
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
		if f.ArchivedOverride != nil {
			rec.RemoteArchived = *f.ArchivedOverride
		}
		if f.Model != nil {
			rec.ActiveConfig.Model = f.Model
		}
		if err := k.st.UpsertSession(&rec); err != nil {
			return
		}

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
		if !k.currentActorLocked(actor) {
			actor.mu.Unlock()
			return
		}
		actor.state.WorkspaceName = wsName
		actor.state.History = model.HistoryWindow{HasOlder: f.HasOlderHistory, OldestCursor: f.OldestCursor}
		if f.AllowRevive {
			actor.state.LastAuthoritativeSeenMs = now
		}
		if f.HasRemoteAnnotations {
			actor.state.RemotePinned = f.Pinned
			actor.state.RemoteStarred = f.Starred
		}
		row := BuildSessionRow(actor.state)
		canSend := actor.state.Record.Capabilities.SendMessage
		k.proj.UpsertSessionRow(row, canSend, false)
		actor.mu.Unlock()
		return
	}

	actor.mu.Lock()
	if !k.currentActorLocked(actor) {
		actor.mu.Unlock()
		return
	}
	if f.AllowRevive {
		actor.state.LastAuthoritativeSeenMs = now
	}
	before := *actor.state
	recordChanged := revived
	if f.TitleAuthoritative && wsID == "" && f.WorkspaceRoot != "" && actor.state.Record.WorkspaceID != "" && actor.state.Record.Origin != model.SessionOriginManaged {
		actor.state.Record.WorkspaceID = ""
		actor.state.Record.WorkspaceRoot = ""
		actor.state.WorkspaceName = ""
		recordChanged = true
	}
	if wsID != "" && (actor.state.Record.WorkspaceID == "" || (f.TitleAuthoritative && actor.state.Record.WorkspaceID != wsID)) {
		actor.state.Record.WorkspaceID = wsID
		// Managed sessions need their original working directory for subsequent turns.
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
	remoteAnnChanged := false
	if f.HasRemoteAnnotations {
		remoteAnnChanged = actor.state.RemotePinned != f.Pinned || actor.state.RemoteStarred != f.Starred
		actor.state.RemotePinned = f.Pinned
		actor.state.RemoteStarred = f.Starred
	}
	archive := f.Archived
	if f.ArchivedOverride != nil {
		archive = *f.ArchivedOverride
	}
	hasArchive := f.ArchivedOverride != nil || f.HasRemoteAnnotations
	if hasArchive && archive != actor.state.RemoteArchived {
		actor.state.Record.RemoteArchived = archive
		recordChanged = true
	}
	if recordChanged || updatedChanged {
		if err := k.st.UpsertSession(&actor.state.Record); err != nil {
			*actor.state = before
			actor.mu.Unlock()
			k.logger.Printf("persist discovered session: %v", err)
			return
		}
	}
	if hasArchive {
		recordChanged = k.setRemoteArchivedLocked(actor.state, archive, now) || recordChanged
	}
	projDirty := recordChanged || linToSave != nil || updatedChanged || remoteAnnChanged
	var row model.SessionRow
	var canSend bool
	if projDirty {
		row = BuildSessionRow(actor.state)
		canSend = actor.state.Record.Capabilities.SendMessage
	}
	if linToSave != nil {
		_ = k.st.UpsertSessionLineage(linToSave)
	}
	if projDirty {
		k.proj.UpsertSessionRow(row, canSend, revived)
	}
	actor.mu.Unlock()
}

func (k *Kernel) handleSessionDeleted(sessionID string, now int64) {
	if sessionID == "" {
		return
	}
	actor, _ := k.getActor(sessionID)
	if actor != nil {
		actor.mu.Lock()
		if actor.state.Record.SourceReadOnly {
			actor.mu.Unlock()
			return
		}
	} else if r, e := k.st.GetSession(sessionID); e == nil && (r.SourceReadOnly || !k.StandardEnabled(r.AgentID)) {
		return
	}
	k.deleteSessionAndUnlock(sessionID, now, actor)
}

// deleteSessionAndUnlock consumes the lock held by the caller when a session
// is loaded. Driver tombstones may also target an unloaded session.
func (k *Kernel) deleteSessionAndUnlock(sessionID string, now int64, loaded *SessionActor) bool {
	return k.unloadSessionAndUnlock(sessionID, now, loaded, true)
}

func (k *Kernel) detachSessionAndUnlock(sessionID string, now int64, loaded *SessionActor) bool {
	return k.unloadSessionAndUnlock(sessionID, now, loaded, false)
}

func (k *Kernel) unloadSessionAndUnlock(sessionID string, now int64, actor *SessionActor, deleting bool) bool {
	persist := k.st.SetSessionDetached
	if deleting {
		persist = k.st.MarkSessionDeleted
	}
	if err := persist(sessionID, now); err != nil {
		if actor != nil {
			actor.mu.Unlock()
		}
		k.logger.Printf("persist session removal %s (delete=%t): %v", sessionID, deleting, err)
		return false
	}
	if actor != nil {
		k.retireLocked(actor)
		if deleting {
			actor.state.Record.DeletedAtMs = now
		} else {
			actor.state.Record.DetachedAtMs = now
		}
		k.proj.RemoveSessionRow(sessionID)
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
		actor.state.Foreground.takeNative()
		actor.state.Foreground = ForegroundSlot{Kind: FGNone}
		actor.state.ChildrenBusy = nil
		actor.state.LiveTasks = nil
		actor.state.ChildrenTasks = nil
		actor.mu.Unlock()
		k.unregisterRetired(sessionID, actor)
		actor.Close()
		if hadBusy {
			k.propagateBusyFrom(sessionID, actor, k.findParentActor)
		}
		if hadTasks {
			k.propagateTasksFrom(sessionID, actor, k.findParentActor)
		}
	} else {
		k.proj.RemoveSessionRow(sessionID)
	}
	return true
}

// bindingMu excludes discovery through removal. Retire under actor.mu first,
// then release it before acquiring the registry lock.
func (k *Kernel) unregisterRetired(id string, actor *SessionActor) {
	k.mu.Lock()
	if k.actors[id] == actor {
		delete(k.actors, id)
	}
	k.mu.Unlock()
}

func factOwner(f model.Fact) (string, string, string, bool) {
	if m, ok := f.(interface {
		OwnerTuple() (string, string, string)
	}); ok {
		a, b, n := m.OwnerTuple()
		return a, b, n, a != "" && b != "" && n != ""
	}
	return "", "", "", false
}

func matchesOwner(r model.SessionRecord, f model.Fact) bool {
	a, b, n, ok := factOwner(f)
	return !ok || r.AgentID == a && r.SourceID == b && r.NativeID == n
}

// lockOwnedActor holds the binding stable until the actor lock protects the record.
func (k *Kernel) lockOwnedActor(f model.Fact) (*SessionActor, bool) {
	k.bindingMu.Lock()
	defer k.bindingMu.Unlock()
	a, ok := k.resolveOwnedActor(f)
	if !ok {
		return nil, false
	}
	a.mu.Lock()
	if !k.currentActorLocked(a) || a.state.Record.SourceReadOnly || !matchesOwner(a.state.Record, f) {
		a.mu.Unlock()
		return nil, false
	}
	return a, true
}

func (k *Kernel) resolveOwnedActor(f model.Fact) (*SessionActor, bool) {
	if a, b, n, ok := factOwner(f); ok {
		return k.findActorByNativeSource(a, b, n)
	}
	return k.getActor(f.SessionID())
}
