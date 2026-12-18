package kernel

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// propagateChildBusy recursively updates parent.ChildrenBusy along ParentSessionID up to 5 hops
// with cycle protection so subagents and grandchildren roll up cleanly to their root session (#459).
func (k *Kernel) propagateChildBusy(childSID string) {
	k.propagateChildBusyWithLookup(childSID, k.findParentActor)
}
func (k *Kernel) propagateChildBusyWithLookup(childSID string, lookup func(string, string, string) (*SessionActor, bool)) {
	k.propagateBusyFrom(childSID, nil, lookup)
}
func (k *Kernel) propagateBusyFrom(childSID string, first *SessionActor, lookup func(string, string, string) (*SessionActor, bool)) {
	now := k.clk.NowMs()
	visited := map[string]bool{childSID: true}
	curSID := childSID

	for hop := 0; hop < 5; hop++ {
		curActor := first
		if hop != 0 || curActor == nil {
			curActor, _ = k.getActor(curSID)
		}
		if curActor == nil {
			return
		}
		curActor.mu.Lock()
		curBusy := curActor.state.IsExternallyBusy()
		curTitle := effectiveTitle(curActor.state)
		agentID := curActor.state.Record.AgentID
		accountID := curActor.state.Record.AccountID
		parentRef := strings.TrimSpace(curActor.state.Lineage.ParentSessionID)
		curActor.mu.Unlock()

		if parentRef == "" || parentRef == "swarm" {
			return
		}
		parentActor, ok := lookup(agentID, accountID, parentRef)
		if !ok {
			return
		}
		parentActor.mu.Lock()
		if !k.currentActorLocked(parentActor) || !ownsParent(parentActor.state.Record, agentID, accountID, parentRef) {
			parentActor.mu.Unlock()
			return
		}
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
		if changed {
			k.proj.UpsertSessionRow(row, canSend, true)
		}
		parentActor.mu.Unlock()
		if wasParentBusy == nowParentBusy {
			return
		}
		curSID = parentSID
	}
}

// propagateChildTasks recursively aggregates display-only LiveTasks + ChildrenTasks along ParentSessionID
// up to 5 hops with cycle protection (#476/#478). Display-only: NEVER touches control-plane or dequeue!
func (k *Kernel) propagateChildTasks(childSID string) {
	k.propagateChildTasksWithLookup(childSID, k.findParentActor)
}
func (k *Kernel) propagateChildTasksWithLookup(childSID string, lookup func(string, string, string) (*SessionActor, bool)) {
	k.propagateTasksFrom(childSID, nil, lookup)
}
func (k *Kernel) propagateTasksFrom(childSID string, first *SessionActor, lookup func(string, string, string) (*SessionActor, bool)) {
	now := k.clk.NowMs()
	visited := map[string]bool{childSID: true}
	curSID := childSID

	for hop := 0; hop < 5; hop++ {
		curActor := first
		if hop != 0 || curActor == nil {
			curActor, _ = k.getActor(curSID)
		}
		if curActor == nil {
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
		accountID := curActor.state.Record.AccountID
		parentRef := strings.TrimSpace(curActor.state.Lineage.ParentSessionID)
		curActor.mu.Unlock()

		if parentRef == "" || parentRef == "swarm" {
			return
		}
		parentActor, ok := lookup(agentID, accountID, parentRef)
		if !ok {
			return
		}
		parentActor.mu.Lock()
		if !k.currentActorLocked(parentActor) || !ownsParent(parentActor.state.Record, agentID, accountID, parentRef) {
			parentActor.mu.Unlock()
			return
		}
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
		if changed {
			k.proj.UpsertSessionRow(row, canSend, true)
		}
		parentActor.mu.Unlock()
		if liveTaskSliceEqual(wasParentTasks, nowParentTasks) {
			return
		}
		curSID = parentSID
	}
}

func ownsParent(r model.SessionRecord, agentID, accountID, ref string) bool {
	return r.AgentID == agentID && r.AccountID == accountID && (r.SessionID == ref || r.NativeID == ref)
}

func (k *Kernel) findParentActor(agentID, accountID, ref string) (*SessionActor, bool) {
	if a, ok := k.getActor(ref); ok {
		a.mu.Lock()
		match := a.state.Record.AgentID == agentID && a.state.Record.AccountID == accountID
		a.mu.Unlock()
		if match {
			return a, true
		}
	}
	return k.findActorByNativeAccount(agentID, accountID, ref)
}

func (k *Kernel) findActorByNativeAccount(agentID, accountID, nativeID string) (*SessionActor, bool) {
	k.mu.RLock()
	actors := make([]*SessionActor, 0, len(k.actors))
	for _, a := range k.actors {
		actors = append(actors, a)
	}
	k.mu.RUnlock()
	for _, a := range actors {
		a.mu.Lock()
		match := a.state.Record.AgentID == agentID && a.state.Record.NativeID == nativeID && a.state.Record.AccountID == accountID
		a.mu.Unlock()
		if match {
			return a, true
		}
	}
	return nil, false
}

func hasDisplayTasks(s *SessionState) bool {
	if len(s.LiveTasks) > 0 {
		return true
	}
	for _, list := range s.ChildrenTasks {
		if len(list) > 0 {
			return true
		}
	}
	return false
}

func collectDisplayTasks(s *SessionState) []model.LiveTask {
	total := len(s.LiveTasks)
	for _, list := range s.ChildrenTasks {
		total += len(list)
	}
	if total == 0 {
		return nil
	}
	out := make([]model.LiveTask, 0, total)
	seen := make(map[string]bool, total)
	for _, t := range s.LiveTasks {
		if t.TaskID != "" && !seen[t.TaskID] {
			seen[t.TaskID] = true
			out = append(out, t)
		}
	}
	for _, list := range s.ChildrenTasks {
		for _, t := range list {
			if t.TaskID != "" && !seen[t.TaskID] {
				seen[t.TaskID] = true
				out = append(out, t)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAtMs != out[j].CreatedAtMs {
			return out[i].CreatedAtMs < out[j].CreatedAtMs
		}
		return out[i].TaskID < out[j].TaskID
	})
	return out
}

func earliestDisplayTaskCreatedAt(s *SessionState) int64 {
	var minTs int64
	for _, t := range s.LiveTasks {
		if t.CreatedAtMs > 0 && (minTs == 0 || t.CreatedAtMs < minTs) {
			minTs = t.CreatedAtMs
		}
	}
	for _, list := range s.ChildrenTasks {
		for _, t := range list {
			if t.CreatedAtMs > 0 && (minTs == 0 || t.CreatedAtMs < minTs) {
				minTs = t.CreatedAtMs
			}
		}
	}
	return minTs
}

func liveTaskMapEqual(a, b map[string]model.LiveTask) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if bv, ok := b[k]; !ok || bv != v {
			return false
		}
	}
	return true
}

func liveTaskSliceEqual(a, b []model.LiveTask) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func pruneExpiredTasks(s *SessionState, nowMs int64) bool {
	changed := false
	for id, t := range s.LiveTasks {
		if t.DeadlineAtMs > 0 && nowMs >= t.DeadlineAtMs {
			delete(s.LiveTasks, id)
			changed = true
		}
	}
	for cid, list := range s.ChildrenTasks {
		kept := list[:0]
		for _, t := range list {
			if t.DeadlineAtMs > 0 && nowMs >= t.DeadlineAtMs {
				changed = true
				continue
			}
			kept = append(kept, t)
		}
		if len(kept) == 0 {
			delete(s.ChildrenTasks, cid)
		} else if len(kept) != len(list) {
			s.ChildrenTasks[cid] = kept
		}
	}
	return changed
}

// applyTasksObserved replaces s.LiveTasks with the full level-triggered task table (#476/#478).
// Display-only: NEVER emits TurnCompleted or HostNotification, NEVER touches control-plane!
func applyTasksObserved(s *SessionState, f model.FactTasksObserved, nowMs int64, res *ReduceResult) {
	pruned := pruneExpiredTasks(s, nowMs)
	next := make(map[string]model.LiveTask, len(f.Tasks))
	ownTitle := effectiveTitle(s)
	for _, t := range f.Tasks {
		if t.TaskID == "" {
			continue
		}
		if t.DeadlineAtMs > 0 && nowMs >= t.DeadlineAtMs {
			continue
		}
		if t.OwnerTitle == "" {
			t.OwnerTitle = ownTitle
		}
		next[t.TaskID] = t
	}
	if !liveTaskMapEqual(s.LiveTasks, next) || pruned {
		s.LiveTasks = next
		res.DirectoryDirty = true
		res.DirectoryImmediate = true
	}
}

// CheckExpiredTasks deterministically prunes tasks whose DeadlineAtMs has passed (#476/#478).
// Display-only: NEVER emits TurnCompleted or HostNotification!
func CheckExpiredTasks(s *SessionState, nowMs int64) ReduceResult {
	var res ReduceResult
	if !pruneExpiredTasks(s, nowMs) {
		return res
	}
	res.DirectoryDirty = true
	res.DirectoryImmediate = true
	updatePhase(s, nowMs, &res)
	return res
}

func formatDisplayTasksPhase(tasks []model.LiveTask, sessionTitle string) (string, string) {
	if len(tasks) == 0 {
		return model.SessionPhaseRunning.Label(), ""
	}
	var firstCmd *model.LiveTask
	for i := range tasks {
		if tasks[i].Kind == model.TaskKindCommand {
			if firstCmd == nil {
				firstCmd = &tasks[i]
			}
		}
	}
	if firstCmd != nil {
		label := "后台任务运行中"
		if len(tasks) > 1 {
			label = fmt.Sprintf("后台任务运行中 (%d)", len(tasks))
		}
		prefix := ""
		if firstCmd.OwnerTitle != "" && firstCmd.OwnerTitle != sessionTitle {
			prefix = firstCmd.OwnerTitle + " · "
		}
		return label, prefix + "后台命令执行中"
	}
	// All tasks are Timer / Cron: pick earliest TriggerAtMs > 0 (or first task).
	chosen := tasks[0]
	for _, t := range tasks {
		if t.TriggerAtMs > 0 && (chosen.TriggerAtMs == 0 || t.TriggerAtMs < chosen.TriggerAtMs) {
			chosen = t
		}
	}
	prefix := ""
	if chosen.OwnerTitle != "" && chosen.OwnerTitle != sessionTitle {
		prefix = chosen.OwnerTitle + " · "
	}
	if chosen.TriggerAtMs > 0 {
		return "定时任务待触发", fmt.Sprintf("%s%s 触发", prefix, time.UnixMilli(chosen.TriggerAtMs).Local().Format("15:04"))
	}
	return "定时任务待触发", prefix + "周期任务"
}

// DeriveRunsFromChildrenBusy synthesizes display-only RunInfo entries from ChildrenBusy and display tasks (#459, #478).
func DeriveRunsFromChildrenBusy(s *SessionState) []model.RunInfo {
	tasks := collectDisplayTasks(s)
	if len(s.ChildrenBusy) == 0 && len(tasks) == 0 {
		return nil
	}
	ids := make([]string, 0, len(s.ChildrenBusy))
	for cid := range s.ChildrenBusy {
		ids = append(ids, cid)
	}
	sort.Strings(ids)
	out := make([]model.RunInfo, 0, len(ids)+len(tasks))
	for _, cid := range ids {
		out = append(out, model.RunInfo{
			RunID:          cid,
			SessionID:      s.Record.SessionID,
			Kind:           model.RunKindSubagent,
			State:          model.RunStateOpen,
			Source:         model.RunSourceSnapshot,
			Label:          s.ChildrenBusy[cid],
			ChildSessionID: cid,
		})
	}
	for _, t := range tasks {
		lbl := t.Label
		if lbl == "" {
			lbl = string(t.Kind)
		}
		if t.OwnerTitle != "" && t.OwnerTitle != effectiveTitle(s) {
			lbl = t.OwnerTitle + " · " + lbl
		}
		out = append(out, model.RunInfo{
			RunID:      t.TaskID,
			SessionID:  s.Record.SessionID,
			Kind:       model.RunKindBackgroundTask,
			State:      model.RunStateOpen,
			Source:     model.RunSourceSnapshot,
			Label:      lbl,
			OpenedAtMs: t.CreatedAtMs,
		})
	}
	return out
}

func formatChildrenReason(children map[string]string) string {
	if len(children) == 0 {
		return ""
	}
	names := make([]string, 0, len(children))
	for _, n := range children {
		n = strings.TrimSpace(n)
		if n != "" {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		return fmt.Sprintf("%d 个子代理工作中", len(children))
	}
	if len(names) <= 2 {
		return "子代理 " + strings.Join(names, ", ") + " 工作中"
	}
	return fmt.Sprintf("子代理 %s 等 %d 个工作中", strings.Join(names[:2], ", "), len(names))
}
