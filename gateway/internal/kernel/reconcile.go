package kernel

import (
	"context"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (k *Kernel) setRemoteArchivedLocked(s *SessionState, archived bool, now int64) bool {
	changed := s.RemoteArchived != archived
	s.RemoteArchived = archived
	s.Record.RemoteArchived = archived
	if ann := s.Annotation; ann != nil && ann.Archived != nil && *ann.Archived != archived && now-ann.UpdatedAtMs > 5000 {
		if err := k.st.ClearAnnotationArchived(s.Record.SessionID); err == nil {
			ann.Archived = nil
			changed = true
		}
	}
	return changed
}

func missingCandidate(s *SessionState, f model.FactTopLevelSnapshot, top map[string]bool, now int64) bool {
	r := s.Record
	ann := s.Annotation
	staleOverride := ann != nil && ann.Archived != nil && !*ann.Archived && now-ann.UpdatedAtMs > 5000
	return !r.SourceReadOnly && r.AgentID == f.AgentID && r.SourceID == f.SourceID && r.Kind == model.SessionKindUser &&
		r.NativeID != "" && !top[r.NativeID] && (!s.RemoteArchived || f.IncludeArchived || staleOverride)
}

func idleForReconcile(s *SessionState, now int64) bool {
	return s.Foreground.Kind == FGNone && len(s.ChildrenBusy) == 0 && len(s.LiveTasks) == 0 && len(s.ChildrenTasks) == 0 && len(s.PendingApprovals) == 0 && len(s.PendingInputs) == 0 &&
		len(s.Queue.Items) == 0 && strings.TrimSpace(s.Draft.Text) == "" && len(s.Draft.Attachments) == 0 && now-s.Record.CreatedAtMs >= 30000
}

type reconcileSlot struct {
	seq    uint64
	latest model.FactTopLevelSnapshot
}

func (k *Kernel) enqueueSnapshot(f model.FactTopLevelSnapshot) {
	if !k.StandardEnabled(f.AgentID) || f.SourceID != k.agents.Standard(f.AgentID) {
		return
	}
	key := [2]string{f.AgentID, f.SourceID}
	k.reconcileMu.Lock()
	defer k.reconcileMu.Unlock()
	if k.reconcileSlots == nil {
		k.reconcileSlots = make(map[[2]string]*reconcileSlot)
	}
	slot := k.reconcileSlots[key]
	if slot == nil {
		slot = &reconcileSlot{}
		k.reconcileSlots[key] = slot
		go k.runSnapshots(key, slot)
	}
	slot.seq++
	slot.latest = f
}

func (k *Kernel) runSnapshots(key [2]string, slot *reconcileSlot) {
	k.reconcileMu.Lock()
	for {
		seq, f := slot.seq, slot.latest
		k.reconcileMu.Unlock()
		k.reconcileTopLevelSnapshot(f, slot, seq)
		k.reconcileMu.Lock()
		if seq == slot.seq {
			delete(k.reconcileSlots, key)
			k.reconcileMu.Unlock()
			return
		}
	}
}

func (k *Kernel) reconcileTopLevelSnapshot(f model.FactTopLevelSnapshot, slot *reconcileSlot, seq uint64) {
	rt, ok := k.agents.ListActiveRuntimes()[f.SourceID].(driver.TopLevelReconciler)
	if !ok {
		return
	}
	top := make(map[string]bool, len(f.TopLevelNativeIDs))
	for _, id := range f.TopLevelNativeIDs {
		top[id] = true
	}
	k.mu.RLock()
	actors := make(map[string]*SessionActor, len(k.actors))
	for sid, a := range k.actors {
		actors[sid] = a
	}
	k.mu.RUnlock()
	now := k.clk.NowMs()
	applied := true
	var ids []string
	candidates := make(map[string]string)
	for sid, a := range actors {
		a.mu.Lock()
		if k.currentActorLocked(a) && missingCandidate(a.state, f, top, now) {
			if a.hasPendingWritesLocked() || !idleForReconcile(a.state, now) {
				// A partial batch must not acknowledge this snapshot.
				applied = false
			} else {
				id := a.state.Record.NativeID
				ids = append(ids, id)
				candidates[id] = sid
			}
		}
		a.mu.Unlock()
	}
	if len(ids) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req := driver.ReconcileRequest{NativeIDs: ids, ExpectedAuthGen: f.AuthGen, ExpectedRuntimeGen: f.RuntimeGen}
	resp, err := rt.ReconcileMissingSessions(ctx, req)
	if err != nil {
		return
	}
	k.bindingMu.Lock()
	defer k.bindingMu.Unlock()
	now = k.clk.NowMs()
	for id, sid := range candidates {
		res := resp.Results[id]
		if res.Action == driver.ReconcileKeep {
			continue
		}
		a, ok := k.getActor(sid)
		if !ok || a != actors[sid] {
			// The lookup covered the previous owner only. Retry with fresh evidence.
			applied = false
			continue
		}
		a.mu.Lock()
		s := a.state
		// Recheck after the RPC while holding the actor lock through each mutation.
		k.reconcileMu.Lock()
		stale := slot.seq != seq
		k.reconcileMu.Unlock()
		if !k.currentActorLocked(a) || a.hasPendingWritesLocked() || stale || !rt.IsReconcileFresh(req, resp.Token) || s.LastAuthoritativeSeenMs >= f.TsMs || s.Record.NativeID != id || !missingCandidate(s, f, top, now) || !idleForReconcile(s, now) {
			applied = false
			a.mu.Unlock()
			continue
		}
		next := s.Record
		nextLin := s.Lineage
		switch res.Action {
		case driver.ReconcileArchive:
			next.RemoteArchived = true
		case driver.ReconcileReclassify:
			if res.ParentNativeID != "" {
				nextLin.SessionID = sid
				nextLin.Kind = res.NewKind
				nextLin.ParentSessionID = res.ParentNativeID
				if err := k.st.UpsertSessionLineage(&nextLin); err != nil {
					applied = false
					a.mu.Unlock()
					k.logger.Printf("save reconciled lineage: %v", err)
					continue
				}
			}
			next.Kind = res.NewKind
			next.Capabilities = next.Capabilities.ForSessionKind(res.NewKind)
		}
		if res.Action == driver.ReconcileArchive || res.Action == driver.ReconcileReclassify {
			if err := k.st.UpsertSession(&next); err != nil {
				applied = false
				a.mu.Unlock()
				k.logger.Printf("persist reconciled session: %v", err)
				continue
			}
			s.Record = next
			s.Lineage = nextLin
		}
		switch res.Action {
		case driver.ReconcileDelete:
			if !k.deleteSessionAndUnlock(sid, now, a) {
				applied = false
			}
			continue
		case driver.ReconcileDetach:
			if !k.detachSessionAndUnlock(sid, now, a) {
				applied = false
			}
			continue
		case driver.ReconcileArchive:
			if !k.setRemoteArchivedLocked(s, true, now) {
				a.mu.Unlock()
				continue
			}
		case driver.ReconcileReclassify:
		default:
			a.mu.Unlock()
			continue
		}

		row, send := BuildSessionRow(s), s.Record.Capabilities.SendMessage
		k.proj.UpsertSessionRow(row, send, true)
		a.mu.Unlock()
	}
	if applied && resp.OnApplied != nil {
		resp.OnApplied()
	}
}
