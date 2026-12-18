package projection

import (
	"fmt"
	"sort"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (e *Engine) ListWorkspaces(includeHidden bool) []model.Workspace {
	e.mu.Lock()
	defer e.mu.Unlock()
	all := e.recomputeWorkspacesLocked()
	if includeHidden {
		return all
	}
	out := make([]model.Workspace, 0, len(all))
	for _, w := range all {
		if !w.Hidden {
			out = append(out, w)
		}
	}
	return out
}

func (e *Engine) recomputeWorkspacesLocked() []model.Workspace {
	runCnt := make(map[string]int32)
	attCnt := make(map[string]int32)
	sessCnt := make(map[string]int32)
	latestMs := make(map[string]int64)
	for _, r := range e.sessions {
		if (r.Kind != model.SessionKindUser && r.Kind != model.SessionKindUnspecified) || r.Archived || r.WorkspaceID == "" {
			continue
		}
		sessCnt[r.WorkspaceID]++
		if r.UpdatedAtMs > latestMs[r.WorkspaceID] {
			latestMs[r.WorkspaceID] = r.UpdatedAtMs
		}
		if r.Phase.IsBusy() || r.Phase == model.SessionPhaseRunningBackground {
			runCnt[r.WorkspaceID]++
		}
		if r.AttentionFlags != model.AttentionNone || r.PendingApprovalCount > 0 || r.PendingInputCount > 0 {
			attCnt[r.WorkspaceID]++
		}
	}
	out := make([]model.Workspace, 0, len(e.workspaces))
	for id, w := range e.workspaces {
		w.SessionCount = sessCnt[id]
		w.RunningCount = runCnt[id]
		w.AttentionCount = attCnt[id]
		// #388 1(a): Sort workspaces by (running/attention first) -> latest session updated_at_ms DESC -> name.
		tier := 1
		if w.RunningCount > 0 || w.AttentionCount > 0 {
			tier = 0
		}
		invTs := int64(9999999999999) - latestMs[id]
		if invTs < 0 {
			invTs = 0
		}
		w.SortKey = fmt.Sprintf("%d:%013d:%s", tier, invTs, w.WorkspaceID)
		e.workspaces[id] = w
		if w.SessionCount > 0 {
			out = append(out, w)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SortKey < out[j].SortKey })
	return out
}

func (e *Engine) RemoveWorkspace(id string) {
	e.mu.Lock()
	delete(e.workspaces, id)
	var deltas []model.HostDelta
	if e.emittedWorkspaces[id] {
		deltas = e.flushDirectoryLocked()
	}
	e.mu.Unlock()
	for _, d := range deltas {
		e.broadcast(d)
	}
}

func (e *Engine) trackWorkspacesLocked(list []model.Workspace) []string {
	next := make(map[string]bool, len(list))
	for _, w := range list {
		next[w.WorkspaceID] = true
	}
	var removed []string
	for id := range e.emittedWorkspaces {
		if !next[id] {
			removed = append(removed, id)
		}
	}
	sort.Strings(removed)
	e.emittedWorkspaces = next
	return removed
}
