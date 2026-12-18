package kernel

import (
	"context"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (k *Kernel) setRemoteArchivedLocked(s *SessionState, archived bool, now int64) bool {
	if s.RemoteArchived == archived {
		return false
	}
	s.RemoteArchived = archived
	s.Record.RemoteArchived = archived
	if ann := s.Annotation; ann != nil && ann.Archived != nil && *ann.Archived != archived && now-ann.UpdatedAtMs > 5000 {
		if err := k.st.ClearAnnotationArchived(s.Record.SessionID); err == nil {
			ann.Archived = nil
		}
	}
	return true
}

func missingCandidate(s *SessionState, f model.FactTopLevelSnapshot, top map[string]bool, now int64) bool {
	r := s.Record
	return r.AgentID == f.AgentID && r.AccountID == f.AccountID && r.Kind == model.SessionKindUser &&
		r.NativeID != "" && !top[r.NativeID] && (!s.RemoteArchived || f.IncludeArchived) &&
		s.Foreground.Kind == FGNone && len(s.ChildrenBusy) == 0 && len(s.PendingApprovals) == 0 && len(s.PendingInputs) == 0 &&
		len(s.Queue.Items) == 0 && strings.TrimSpace(s.Draft.Text) == "" && len(s.Draft.Attachments) == 0 && now-r.CreatedAtMs >= 30000
}

func (k *Kernel) reconcileTopLevelSnapshot(f model.FactTopLevelSnapshot) {
	rt, ok := k.accounts.Pool().ListActiveRuntimes()[f.AccountID].(driver.TopLevelReconciler)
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
	var ids []string
	candidates := make(map[string]string)
	for sid, a := range actors {
		a.mu.Lock()
		if missingCandidate(a.state, f, top, now) {
			id := a.state.Record.NativeID
			ids = append(ids, id)
			candidates[id] = sid
		}
		a.mu.Unlock()
	}
	if len(ids) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	results, err := rt.ReconcileMissingSessions(ctx, ids)
	if err != nil {
		return
	}
	now = k.clk.NowMs()
	for id, sid := range candidates {
		res := results[id]
		a, ok := k.getActor(sid)
		if !ok || a != actors[sid] || res.Action == driver.ReconcileKeep {
			continue
		}
		a.mu.Lock()
		s := a.state
		// Recheck after the RPC while holding the actor lock through each mutation.
		if s.Record.NativeID != id || !missingCandidate(s, f, top, now) {
			a.mu.Unlock()
			continue
		}
		switch res.Action {
		case driver.ReconcileDelete:
			k.deleteSessionAndUnlock(sid, now, a)
			continue
		case driver.ReconcileDetach:
			k.detachSessionAndUnlock(sid, now, a)
			continue
		case driver.ReconcileArchive:
			k.setRemoteArchivedLocked(s, true, now)
		case driver.ReconcileReclassify:
			s.Record.Kind = res.NewKind
			s.Record.Capabilities = s.Record.Capabilities.ForSessionKind(res.NewKind)
		default:
			a.mu.Unlock()
			continue
		}
		if err := k.st.UpsertSession(&s.Record); err != nil {
			k.logger.Printf("persist reconciled session: %v", err)
		}
		row, send := BuildSessionRow(s), s.Record.Capabilities.SendMessage
		a.mu.Unlock()
		k.proj.UpsertSessionRow(row, send, true)
	}
}
