package projection

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

const (
	DefaultCoalesceWindow = 1 * time.Second
	DefaultLogRetention   = 2000
)

type HostSubscriber struct {
	ID   string
	Ch   chan model.HostDelta
	done chan struct{}
	once sync.Once
}

func (s *HostSubscriber) Close() {
	s.once.Do(func() { close(s.done) })
}

func (s *HostSubscriber) Done() <-chan struct{} { return s.done }

func (s *HostSubscriber) TrySend(d model.HostDelta) {
	select {
	case <-s.done:
		return
	default:
	}
	select {
	case s.Ch <- d:
	case <-s.done:
	default:
		// Slow subscriber: drop oldest or let client resync on reconnect.
	}
}

// Engine owns the durable (host_epoch, rev) projection_log, 6-section directory computation,
// 1s SessionRow coalescing (D10: ItemDelta never writes projection_log), and HostSummary.
type Engine struct {
	st        *store.Store
	hostEpoch string
	coalesce  time.Duration

	mu              sync.Mutex
	rev             uint64
	sessions        map[string]model.SessionRow
	workspaces      map[string]model.Workspace
	accounts        map[string]model.Account
	agents          map[string]model.AgentInfo
	automations     []model.AutomationJob
	accountBriefsFn func([]model.Account) []model.AccountBrief

	// Coalesced pending directory changes flushed at most once per coalesce window (1s)
	// unless an urgent transition (phase/attention/delete) flushes immediately.
	pendingUpserts map[string]model.SessionRow
	pendingRemoves map[string]bool
	flushTimer     *time.Timer

	subs      map[string]*HostSubscriber
	summaryCh chan struct{}
	stopCh    chan struct{}
}

func NewEngine(st *store.Store, coalesce time.Duration, briefsFn func([]model.Account) []model.AccountBrief) (*Engine, error) {
	ep, err := st.HostEpoch()
	if err != nil {
		return nil, err
	}
	rev, err := st.LatestProjectionRev(ep)
	if err != nil {
		return nil, err
	}
	if coalesce <= 0 {
		coalesce = DefaultCoalesceWindow
	}
	e := &Engine{
		st:              st,
		hostEpoch:       ep,
		coalesce:        coalesce,
		rev:             rev,
		sessions:        make(map[string]model.SessionRow),
		workspaces:      make(map[string]model.Workspace),
		accounts:        make(map[string]model.Account),
		agents:          make(map[string]model.AgentInfo),
		accountBriefsFn: briefsFn,
		pendingUpserts:  make(map[string]model.SessionRow),
		pendingRemoves:  make(map[string]bool),
		subs:            make(map[string]*HostSubscriber),
		summaryCh:       make(chan struct{}),
		stopCh:          make(chan struct{}),
	}
	return e, nil
}

func (e *Engine) Close() {
	e.mu.Lock()
	if e.flushTimer != nil {
		e.flushTimer.Stop()
	}
	for id, sub := range e.subs {
		sub.Close()
		delete(e.subs, id)
	}
	select {
	case <-e.stopCh:
	default:
		close(e.stopCh)
	}
	e.notifySummaryWaitersLocked()
	e.mu.Unlock()
}

func (e *Engine) notifySummaryWaitersLocked() {
	if e.summaryCh != nil {
		close(e.summaryCh)
		e.summaryCh = make(chan struct{})
	}
}

// CurrentSummary returns a fresh point-in-time HostSummary snapshot (#498).
func (e *Engine) CurrentSummary() model.HostSummary {
	e.mu.Lock()
	defer e.mu.Unlock()
	return *e.buildSummaryLocked()
}

// WaitSummaryChange blocks until checkFn() returns true, ctx is cancelled, or Engine closes.
// Awakened immediately whenever directory, accounts, or notifications change (#498).
func (e *Engine) WaitSummaryChange(ctx context.Context, checkFn func() bool) bool {
	for {
		e.mu.Lock()
		ch := e.summaryCh
		e.mu.Unlock()
		if checkFn != nil && checkFn() {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-e.stopCh:
			return false
		case <-ch:
		}
	}
}

func (e *Engine) HostEpoch() string { return e.hostEpoch }

func (e *Engine) CurrentRev() uint64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.rev
}

func (e *Engine) Subscribe(id string) *HostSubscriber {
	sub := &HostSubscriber{
		ID:   id,
		Ch:   make(chan model.HostDelta, 128),
		done: make(chan struct{}),
	}
	e.mu.Lock()
	e.subs[id] = sub
	e.mu.Unlock()
	return sub
}

func (e *Engine) Unsubscribe(id string) {
	e.mu.Lock()
	sub, ok := e.subs[id]
	if ok {
		delete(e.subs, id)
	}
	e.mu.Unlock()
	if ok {
		sub.Close()
	}
}

// ComputeSection deterministically assigns the authoritative DirectorySection, VisibleInMain,
// and SortKey for a SessionRow (zero client-side heuristics).
func ComputeSection(row *model.SessionRow, canSend bool) {
	isBgOrChild := row.Kind == model.SessionKindBackground ||
		row.Kind == model.SessionKindSubagent ||
		row.Kind == model.SessionKindBranch
	needsDirectHuman := row.PendingApprovalCount > 0 || row.PendingInputCount > 0
	// #459: SESSION_PHASE_UNKNOWN is NEVER promoted to DIRECTORY_SECTION_ATTENTION
	// so LS disconnect does not flood the top ⚡ Running section!
	isAttention := (row.Phase != model.SessionPhaseUnknown &&
		(row.Phase.IsBusy() ||
			row.Phase == model.SessionPhaseRunningBackground ||
			row.AttentionFlags != model.AttentionNone)) ||
		needsDirectHuman

	switch {
	case isBgOrChild && !needsDirectHuman:
		// #432 P1-4: Subagents/background/branches stay hidden from main top bar unless they
		// directly need human approval/input (parents already surface RUNNING_BACKGROUND).
		row.Section = model.DirectorySectionBackground
		row.VisibleInMain = false
	case isAttention:
		row.Section = model.DirectorySectionAttention
		row.VisibleInMain = !row.Archived
	case row.Pinned && !row.Archived:
		row.Section = model.DirectorySectionPinned
		row.VisibleInMain = true
	case !canSend:
		row.Section = model.DirectorySectionReadonly
		row.VisibleInMain = !row.Archived
	case row.WorkspaceID != "":
		row.Section = model.DirectorySectionWorkspace
		row.VisibleInMain = !row.Archived
	default:
		row.Section = model.DirectorySectionUnscoped
		row.VisibleInMain = !row.Archived
	}

	// SortKey: descending updated_at_ms within section (lexicographically sortable).
	// #476 #3 + #478: Within DirectorySectionAttention, sub-rank by attTier so
	// 等你处理 (0) > 前台/子代理活跃推理 (1, ActionSendNow==0) > 定时/后台任务待触发 (2, ActionSendNow!=0).
	invTs := int64(9999999999999) - row.UpdatedAtMs
	if invTs < 0 {
		invTs = 0
	}
	if row.Section == model.DirectorySectionAttention {
		attTier := 2
		if row.PendingApprovalCount > 0 ||
			row.PendingInputCount > 0 ||
			row.Phase == model.SessionPhaseWaitingApproval ||
			row.Phase == model.SessionPhaseWaitingInput ||
			row.Phase == model.SessionPhaseBlocked ||
			row.AttentionFlags != model.AttentionNone {
			attTier = 0
		} else if row.Phase == model.SessionPhaseStarting ||
			row.Phase == model.SessionPhaseCancelling ||
			row.ActiveRuns > 0 {
			attTier = 1
		}
		row.SortKey = fmt.Sprintf("%d:%d:%013d:%s", int32(row.Section), attTier, invTs, row.SessionID)
	} else {
		row.SortKey = fmt.Sprintf("%d:%013d:%s", int32(row.Section), invTs, row.SessionID)
	}
}

func (e *Engine) SetWorkspace(w model.Workspace) {
	e.mu.Lock()
	e.workspaces[w.WorkspaceID] = w
	e.mu.Unlock()
}

func (e *Engine) SetAgent(a model.AgentInfo) uint64 {
	e.mu.Lock()
	e.agents[a.AgentID] = a
	delta := e.appendLocked(model.HostDelta{
		Kind:   model.HostDeltaAgents,
		Agents: &model.AgentsPatch{UpsertedAgents: []model.AgentInfo{a}},
	})
	e.mu.Unlock()
	e.broadcast(delta)
	return delta.Rev
}

func (e *Engine) SetAccounts(upserted []model.Account, removed []string) uint64 {
	e.mu.Lock()
	for _, a := range upserted {
		e.accounts[a.AccountID] = a
	}
	for _, id := range removed {
		delete(e.accounts, id)
	}
	delta := e.appendLocked(model.HostDelta{
		Kind: model.HostDeltaAccounts,
		Accounts: &model.AccountsPatch{
			UpsertedAccounts:  upserted,
			RemovedAccountIDs: removed,
		},
	})
	sumDelta := e.appendLocked(model.HostDelta{
		Kind:    model.HostDeltaSummary,
		Summary: e.buildSummaryLocked(),
	})
	e.notifySummaryWaitersLocked()
	e.mu.Unlock()
	e.broadcast(delta)
	e.broadcast(sumDelta)
	return sumDelta.Rev
}

func (e *Engine) SetAutomations(jobs []model.AutomationJob) {
	e.mu.Lock()
	e.automations = append([]model.AutomationJob(nil), jobs...)
	e.mu.Unlock()
}

// UpsertSessionRow updates a SessionRow in the projection. If immediate is true
// (e.g. phase transition, approval, annotation, user submit), it flushes immediately;
// otherwise it coalesces within the 1s window to prevent write amplification.
func (e *Engine) UpsertSessionRow(row model.SessionRow, canSend bool, immediate bool) uint64 {
	ComputeSection(&row, canSend)
	e.mu.Lock()
	if prev, ok := e.sessions[row.SessionID]; ok && prev == row && !e.pendingRemoves[row.SessionID] {
		rev := e.rev
		e.mu.Unlock()
		return rev
	}
	e.sessions[row.SessionID] = row
	delete(e.pendingRemoves, row.SessionID)
	e.pendingUpserts[row.SessionID] = row
	if immediate {
		deltas := e.flushDirectoryLocked()
		rev := e.rev
		e.mu.Unlock()
		for _, d := range deltas {
			e.broadcast(d)
		}
		return rev
	}
	if e.flushTimer == nil {
		e.flushTimer = time.AfterFunc(e.coalesce, e.flushCoalesced)
	}
	rev := e.rev
	e.mu.Unlock()
	return rev
}

func (e *Engine) RemoveSessionRow(sessionID string) uint64 {
	e.mu.Lock()
	delete(e.sessions, sessionID)
	delete(e.pendingUpserts, sessionID)
	e.pendingRemoves[sessionID] = true
	deltas := e.flushDirectoryLocked()
	rev := e.rev
	e.mu.Unlock()
	for _, d := range deltas {
		e.broadcast(d)
	}
	return rev
}

func (e *Engine) flushCoalesced() {
	e.mu.Lock()
	e.flushTimer = nil
	deltas := e.flushDirectoryLocked()
	e.mu.Unlock()
	for _, d := range deltas {
		e.broadcast(d)
	}
}

func (e *Engine) flushDirectoryLocked() []model.HostDelta {
	if len(e.pendingUpserts) == 0 && len(e.pendingRemoves) == 0 {
		return nil
	}
	upserts := make([]model.SessionRow, 0, len(e.pendingUpserts))
	for _, r := range e.pendingUpserts {
		upserts = append(upserts, r)
	}
	removes := make([]string, 0, len(e.pendingRemoves))
	for id := range e.pendingRemoves {
		removes = append(removes, id)
	}
	e.pendingUpserts = make(map[string]model.SessionRow)
	e.pendingRemoves = make(map[string]bool)

	wsList := e.recomputeWorkspacesLocked()
	dirDelta := e.appendLocked(model.HostDelta{
		Kind: model.HostDeltaDirectory,
		Directory: &model.DirectoryPatch{
			UpsertedSessions:   upserts,
			RemovedSessionIDs:  removes,
			UpsertedWorkspaces: wsList,
		},
	})
	sumDelta := e.appendLocked(model.HostDelta{
		Kind:    model.HostDeltaSummary,
		Summary: e.buildSummaryLocked(),
	})
	e.notifySummaryWaitersLocked()
	return []model.HostDelta{dirDelta, sumDelta}
}

func (e *Engine) PublishNotification(n model.HostNotification) uint64 {
	_ = e.st.SaveNotification(&n)
	e.mu.Lock()
	delta := e.appendLocked(model.HostDelta{
		Kind:         model.HostDeltaNotification,
		Notification: &n,
	})
	e.notifySummaryWaitersLocked()
	e.mu.Unlock()
	e.broadcast(delta)
	return delta.Rev
}

func (e *Engine) PublishNotificationAcked(ack model.NotificationAcked) uint64 {
	e.mu.Lock()
	delta := e.appendLocked(model.HostDelta{
		Kind:              model.HostDeltaNotificationAcked,
		NotificationAcked: &ack,
	})
	e.notifySummaryWaitersLocked()
	e.mu.Unlock()
	e.broadcast(delta)
	return delta.Rev
}

func (e *Engine) PublishAccountLogin(ch model.AccountLoginChallenge) uint64 {
	e.mu.Lock()
	delta := e.appendLocked(model.HostDelta{
		Kind:         model.HostDeltaAccountLogin,
		AccountLogin: &ch,
	})
	e.mu.Unlock()
	e.broadcast(delta)
	return delta.Rev
}

func (e *Engine) PublishApproval(ap model.ApprovalUpdated) uint64 {
	e.mu.Lock()
	delta := e.appendLocked(model.HostDelta{
		Kind:     model.HostDeltaApproval,
		Approval: &ap,
	})
	e.mu.Unlock()
	e.broadcast(delta)
	return delta.Rev
}

func (e *Engine) PublishSubagentGraph(g model.SubagentGraph) uint64 {
	e.mu.Lock()
	delta := e.appendLocked(model.HostDelta{
		Kind:          model.HostDeltaSubagentGraph,
		SubagentGraph: &g,
	})
	e.mu.Unlock()
	e.broadcast(delta)
	return delta.Rev
}

func (e *Engine) Snapshot(includeArchived bool) model.DirectorySnapshot {
	e.mu.Lock()
	defer e.mu.Unlock()
	wsList := e.recomputeWorkspacesLocked()

	sessions := make([]model.SessionRow, 0, len(e.sessions))
	for _, r := range e.sessions {
		if !includeArchived && r.Archived {
			continue
		}
		sessions = append(sessions, r)
	}
	sort.Slice(sessions, func(i, j int) bool { return sessions[i].SortKey < sessions[j].SortKey })

	accounts := make([]model.Account, 0, len(e.accounts))
	for _, a := range e.accounts {
		accounts = append(accounts, a)
	}
	sort.Slice(accounts, func(i, j int) bool { return accounts[i].AccountID < accounts[j].AccountID })

	agents := make([]model.AgentInfo, 0, len(e.agents))
	for _, ag := range e.agents {
		agents = append(agents, ag)
	}
	sort.Slice(agents, func(i, j int) bool { return agents[i].AgentID < agents[j].AgentID })

	unread, _ := e.st.ListUnreadNotifications(50)
	return model.DirectorySnapshot{
		HostEpoch:           e.hostEpoch,
		Rev:                 e.rev,
		Sessions:            sessions,
		Workspaces:          wsList,
		Accounts:            accounts,
		Agents:              agents,
		Summary:             *e.buildSummaryLocked(),
		UnreadNotifications: unread,
		Automations:         append([]model.AutomationJob(nil), e.automations...),
		GeneratedAtMs:       time.Now().UnixMilli(),
	}
}

// Resume returns incremental HostDeltas after (clientEpoch, afterRev), or [ResyncRequired, DirectorySnapshot]
// when the epoch changed or afterRev fell out of retention.
func (e *Engine) Resume(clientEpoch string, afterRev uint64, includeArchived bool) []model.HostDelta {
	now := time.Now().UnixMilli()
	curRev := e.CurrentRev()

	needSnapshot := clientEpoch == "" || clientEpoch != e.hostEpoch || afterRev == 0 || afterRev > curRev
	if !needSnapshot && afterRev < curRev {
		minRev, err := e.st.MinProjectionRev(e.hostEpoch)
		if err != nil || (minRev > 0 && afterRev+1 < minRev) {
			needSnapshot = true
		}
	}

	if needSnapshot {
		snap := e.Snapshot(includeArchived)
		out := make([]model.HostDelta, 0, 2)
		if clientEpoch != "" && clientEpoch != e.hostEpoch {
			out = append(out, model.HostDelta{
				HostEpoch: e.hostEpoch,
				Rev:       snap.Rev,
				TsMs:      now,
				Kind:      model.HostDeltaResync,
				Resync: &model.ResyncRequired{
					HostEpoch:  e.hostEpoch,
					CurrentRev: snap.Rev,
					Reason:     "host_epoch changed",
				},
			})
		}
		out = append(out, model.HostDelta{
			HostEpoch:         e.hostEpoch,
			Rev:               snap.Rev,
			TsMs:              now,
			Kind:              model.HostDeltaDirectorySnapshot,
			DirectorySnapshot: &snap,
		})
		return out
	}

	if afterRev == curRev {
		return nil
	}
	deltas, err := e.st.ListProjectionDeltasAfter(e.hostEpoch, afterRev, 500)
	if err != nil {
		snap := e.Snapshot(includeArchived)
		return []model.HostDelta{{
			HostEpoch:         e.hostEpoch,
			Rev:               snap.Rev,
			TsMs:              now,
			Kind:              model.HostDeltaDirectorySnapshot,
			DirectorySnapshot: &snap,
		}}
	}
	return deltas
}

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
		if r.Archived || r.WorkspaceID == "" {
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

func (e *Engine) buildSummaryLocked() *model.HostSummary {
	sum := &model.HostSummary{
		UpdatedAtMs: time.Now().UnixMilli(),
	}
	var tier1Attention, tier2Pinned, tier3Recent []model.SessionRow
	for _, r := range e.sessions {
		if r.Archived {
			continue
		}
		isTopLevel := r.Kind == model.SessionKindUser || r.Kind == model.SessionKindUnspecified
		if isTopLevel && (r.Phase.IsBusy() || r.Phase == model.SessionPhaseRunningBackground) {
			sum.RunningCount++
		}
		if r.PendingApprovalCount > 0 {
			sum.WaitingApprovalCount += r.PendingApprovalCount
		}
		if r.AttentionFlags&model.AttentionError != 0 {
			sum.ErrorCount++
		}
		sum.QueueTotal += r.QueueCount
		if !isTopLevel {
			continue
		}
		switch {
		case r.Section == model.DirectorySectionAttention:
			tier1Attention = append(tier1Attention, r)
		case r.Pinned:
			tier2Pinned = append(tier2Pinned, r)
		default:
			tier3Recent = append(tier3Recent, r)
		}
	}
	sort.Slice(tier1Attention, func(i, j int) bool { return tier1Attention[i].SortKey < tier1Attention[j].SortKey })
	sort.Slice(tier2Pinned, func(i, j int) bool {
		if tier2Pinned[i].UpdatedAtMs != tier2Pinned[j].UpdatedAtMs {
			return tier2Pinned[i].UpdatedAtMs > tier2Pinned[j].UpdatedAtMs
		}
		return tier2Pinned[i].SessionID < tier2Pinned[j].SessionID
	})
	sort.Slice(tier3Recent, func(i, j int) bool {
		if tier3Recent[i].UpdatedAtMs != tier3Recent[j].UpdatedAtMs {
			return tier3Recent[i].UpdatedAtMs > tier3Recent[j].UpdatedAtMs
		}
		return tier3Recent[i].SessionID < tier3Recent[j].SessionID
	})
	top := make([]model.SessionRow, 0, 5)
	for _, list := range [][]model.SessionRow{tier1Attention, tier2Pinned, tier3Recent} {
		for _, r := range list {
			if len(top) >= 5 {
				break
			}
			top = append(top, r)
		}
		if len(top) >= 5 {
			break
		}
	}
	sum.TopRows = top

	accs := make([]model.Account, 0, len(e.accounts))
	for _, a := range e.accounts {
		accs = append(accs, a)
	}
	sort.Slice(accs, func(i, j int) bool { return accs[i].AccountID < accs[j].AccountID })
	if e.accountBriefsFn != nil {
		sum.Accounts = e.accountBriefsFn(accs)
	}
	if len(sum.Accounts) > 0 {
		for _, ab := range sum.Accounts {
			if ab.HasH5Official {
				sum.QuotaSummaryLine = fmt.Sprintf("%s 5h 剩余 %.0f%%", ab.Label, ab.H5RemainingPercent)
				break
			}
		}
		if sum.QuotaSummaryLine == "" {
			var best model.AccountBrief
			for _, ab := range sum.Accounts {
				if ab.H5LocalTokens > best.H5LocalTokens {
					best = ab
				}
			}
			if best.H5LocalTokens > 0 {
				label := best.Label
				if label == "" {
					label = best.AccountID
				}
				sum.QuotaSummaryLine = fmt.Sprintf("%s 5h 消耗 %s", label, formatCompactTokens(best.H5LocalTokens))
			}
		}
	}
	return sum
}

func formatCompactTokens(n int64) string {
	switch {
	case n >= 1_000_000_000:
		return fmt.Sprintf("%.1fB", float64(n)/1_000_000_000)
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	case n >= 1_000:
		return fmt.Sprintf("%.1fK", float64(n)/1_000)
	default:
		return fmt.Sprintf("%d", n)
	}
}

func (e *Engine) appendLocked(d model.HostDelta) model.HostDelta {
	e.rev++
	d.HostEpoch = e.hostEpoch
	d.Rev = e.rev
	d.TsMs = time.Now().UnixMilli()
	_ = e.st.AppendProjectionDelta(&d)
	if e.rev%500 == 0 {
		_ = e.st.PruneProjectionLog(e.hostEpoch, DefaultLogRetention)
	}
	return d
}

func (e *Engine) broadcast(d model.HostDelta) {
	e.mu.Lock()
	subs := make([]*HostSubscriber, 0, len(e.subs))
	for _, s := range e.subs {
		subs = append(subs, s)
	}
	e.mu.Unlock()
	for _, s := range subs {
		s.TrySend(d)
	}
}
