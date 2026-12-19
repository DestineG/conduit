package projection

import (
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

const (
	DefaultCoalesceWindow = 1 * time.Second
	DefaultLogRetention   = 2000
)

type HostSubscriber struct {
	Rev    uint64
	resync atomic.Bool
	ID     string
	Ch     chan model.HostDelta
	done   chan struct{}
	once   sync.Once
}

func (s *HostSubscriber) NeedsResync() bool { return s.resync.Load() }
func (s *HostSubscriber) fail()             { s.resync.Store(true); s.Close() }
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
		s.fail()
	}
}

// Engine owns the durable (host_epoch, rev) projection_log, 6-section directory computation,
// 1s SessionRow coalescing (D10: ItemDelta never writes projection_log), and HostSummary.
type Engine struct {
	st        *store.Store
	hostEpoch string
	coalesce  time.Duration

	mu                sync.Mutex
	rev               uint64
	persistFailed     bool
	sessions          map[string]model.SessionRow
	emittedWorkspaces map[string]bool
	workspaces        map[string]model.Workspace
	accounts          map[string]model.Account
	agents            map[string]model.AgentInfo
	automations       []model.AutomationJob
	accountBriefsFn   func([]model.Account) []model.AccountBrief

	// Coalesced pending directory changes flushed at most once per coalesce window (1s)
	// unless an urgent transition (phase/attention/delete) flushes immediately.
	pendingUpserts map[string]model.SessionRow
	pendingRemoves map[string]bool
	flushTimer     *time.Timer

	subs map[string]*HostSubscriber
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
		st:                st,
		hostEpoch:         ep,
		coalesce:          coalesce,
		rev:               rev,
		sessions:          make(map[string]model.SessionRow),
		emittedWorkspaces: make(map[string]bool),
		workspaces:        make(map[string]model.Workspace),
		accounts:          make(map[string]model.Account),
		agents:            make(map[string]model.AgentInfo),
		accountBriefsFn:   briefsFn,
		pendingUpserts:    make(map[string]model.SessionRow),
		pendingRemoves:    make(map[string]bool),
		subs:              make(map[string]*HostSubscriber),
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
	e.mu.Unlock()
}

func (e *Engine) HostEpoch() string { return e.hostEpoch }

func (e *Engine) CurrentRev() uint64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.rev
}

func (e *Engine) Subscribe(id string) *HostSubscriber {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.subscribeLocked(id)
}

// SubscribeResume installs the live tail and captures catchup at the same revision.
func (e *Engine) SubscribeResume(id, epoch string, after uint64, archived bool) (*HostSubscriber, []model.HostDelta) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.subscribeLocked(id), e.resumeLocked(epoch, after, archived)
}

// SubscribeSnapshot replaces an oversized incremental catchup and its tail atomically.
func (e *Engine) SubscribeSnapshot(id string, archived bool) (*HostSubscriber, []model.HostDelta) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.subscribeLocked(id), e.resyncLocked(archived)
}

// ReplaceSnapshot avoids resurrecting a closed or superseded stream during resync.
func (e *Engine) ReplaceSnapshot(old *HostSubscriber, archived bool) (*HostSubscriber, []model.HostDelta) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.subs[old.ID] != old {
		return nil, nil
	}
	return e.subscribeLocked(old.ID), e.resyncLocked(archived)
}

func (e *Engine) subscribeLocked(id string) *HostSubscriber {
	if old := e.subs[id]; old != nil {
		old.Close()
	}
	sub := &HostSubscriber{Rev: e.rev,
		ID:   id,
		Ch:   make(chan model.HostDelta, 128),
		done: make(chan struct{}),
	}
	e.subs[id] = sub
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
	e.appendLocked(model.HostDelta{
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
	e.mu.Unlock()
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
		e.flushDirectoryLocked()
		rev := e.rev
		e.mu.Unlock()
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
	e.flushDirectoryLocked()
	rev := e.rev
	e.mu.Unlock()
	return rev
}

func (e *Engine) flushCoalesced() {
	e.mu.Lock()
	e.flushTimer = nil
	e.flushDirectoryLocked()
	e.mu.Unlock()
}

func (e *Engine) flushDirectoryLocked() {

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
	removedWS := e.trackWorkspacesLocked(wsList)
	if len(upserts)+len(removes)+len(removedWS) == 0 {
		return
	}
	e.appendLocked(model.HostDelta{
		Kind: model.HostDeltaDirectory,
		Directory: &model.DirectoryPatch{
			UpsertedSessions:    upserts,
			RemovedSessionIDs:   removes,
			UpsertedWorkspaces:  wsList,
			RemovedWorkspaceIDs: removedWS,
		},
	})
	e.appendLocked(model.HostDelta{Kind: model.HostDeltaSummary, Summary: e.buildSummaryLocked()})
}

func (e *Engine) PublishNotification(n model.HostNotification) uint64 {
	if inserted, err := e.st.TryInsertNotification(&n); err != nil || !inserted {
		return e.CurrentRev()
	}
	e.mu.Lock()
	delta := e.appendLocked(model.HostDelta{
		Kind:         model.HostDeltaNotification,
		Notification: &n,
	})
	e.mu.Unlock()
	return delta.Rev
}

func (e *Engine) PublishNotificationAcked(ack model.NotificationAcked) uint64 {
	e.mu.Lock()
	delta := e.appendLocked(model.HostDelta{
		Kind:              model.HostDeltaNotificationAcked,
		NotificationAcked: &ack,
	})
	e.mu.Unlock()
	return delta.Rev
}

func (e *Engine) PublishAccountLogin(ch model.AccountLoginChallenge) uint64 {
	e.mu.Lock()
	delta := e.appendLocked(model.HostDelta{
		Kind:         model.HostDeltaAccountLogin,
		AccountLogin: &ch,
	})
	e.mu.Unlock()
	return delta.Rev
}

func (e *Engine) PublishApproval(ap model.ApprovalUpdated) uint64 {
	e.mu.Lock()
	delta := e.appendLocked(model.HostDelta{
		Kind:     model.HostDeltaApproval,
		Approval: &ap,
	})
	e.mu.Unlock()
	return delta.Rev
}

func (e *Engine) PublishSubagentGraph(g model.SubagentGraph) uint64 {
	e.mu.Lock()
	delta := e.appendLocked(model.HostDelta{
		Kind:          model.HostDeltaSubagentGraph,
		SubagentGraph: &g,
	})
	e.mu.Unlock()
	return delta.Rev
}

func (e *Engine) Snapshot(includeArchived bool) model.DirectorySnapshot {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.snapshotLocked(includeArchived)
}

func (e *Engine) snapshotLocked(includeArchived bool) model.DirectorySnapshot {
	wsList := e.recomputeWorkspacesLocked()
	// Retain removals until the next flush for existing subscribers.
	for _, w := range wsList {
		e.emittedWorkspaces[w.WorkspaceID] = true
	}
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

	unread, _ := e.st.ListUnreadNotifications(0)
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
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.resumeLocked(clientEpoch, afterRev, includeArchived)
}

func (e *Engine) resumeLocked(epoch string, after uint64, archived bool) []model.HostDelta {
	if !e.persistFailed && epoch == e.hostEpoch && after <= e.rev {
		ds, err := e.st.ListProjectionDeltasAfter(epoch, after, 501)
		valid := err == nil && len(ds) <= 500 && uint64(len(ds)) == e.rev-after
		for i, d := range ds {
			if d.HostEpoch != epoch || d.Rev != after+uint64(i)+1 {
				valid = false
				break
			}
		}
		if valid {
			return ds
		}
	}
	return e.resyncLocked(archived)
}

func (e *Engine) resyncLocked(archived bool) []model.HostDelta {
	snap := e.snapshotLocked(archived)
	now := time.Now().UnixMilli()
	snapshot := model.HostDelta{HostEpoch: e.hostEpoch, Rev: e.rev, TsMs: now, Kind: model.HostDeltaDirectorySnapshot, DirectorySnapshot: &snap}
	return []model.HostDelta{{HostEpoch: e.hostEpoch, Rev: e.rev, TsMs: now, Kind: model.HostDeltaResync, Resync: &model.ResyncRequired{HostEpoch: e.hostEpoch, CurrentRev: e.rev, Reason: "projection cursor unavailable"}}, snapshot}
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
	sum.QuotaSummaryLine = quotaSummaryLine(sum.Accounts)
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
	d.HostEpoch = e.hostEpoch
	d.Rev = e.rev + 1
	d.TsMs = time.Now().UnixMilli()
	if err := e.st.AppendProjectionDelta(&d); err != nil {
		// Memory has changed without a durable revision. Force future resumes
		// through a full snapshot for the rest of this engine's lifetime.
		e.persistFailed = true
		for _, sub := range e.subs {
			sub.fail()
		}
		return model.HostDelta{Rev: e.rev}
	}
	e.rev = d.Rev
	for _, sub := range e.subs {
		sub.TrySend(d)
	}
	if e.rev%500 == 0 {
		_ = e.st.PruneProjectionLog(e.hostEpoch, DefaultLogRetention)
	}
	return d
}

func quotaSummaryLine(accounts []model.AccountBrief) string {
	var best model.AccountBrief
	rank := 0
	for _, b := range accounts {
		r := 0
		switch {
		case b.State == model.AccountStateQuotaExhausted || b.RestrictedGroups > 0 || b.HasH5Official && b.H5RemainingPercent <= 0 || b.HasD7Official && b.D7RemainingPercent <= 0:
			r = 4
		case b.HasOfficial || b.HasH5Official || b.HasD7Official:
			r = 2
			if b.IsDefault {
				r = 3
			}
		case b.H5LocalTokens > 0 || b.D7LocalTokens > 0:
			r = 1
		}
		if r > rank || r == 1 && rank == 1 && b.H5LocalTokens > best.H5LocalTokens {
			best, rank = b, r
		}
	}
	if rank == 0 {
		return ""
	}
	suffix := ""
	if best.Stale {
		suffix = " (已过期)"
	}
	label := best.Label
	if rank == 4 {
		if best.OfficialGroups > 1 && best.RestrictedGroups > 0 {
			return fmt.Sprintf("%s · %d 组受限", label, best.RestrictedGroups) + suffix
		}
		if best.HasH5Official && best.H5RemainingPercent <= 0 {
			label += " 5h"
		} else if best.HasD7Official && best.D7RemainingPercent <= 0 {
			label += " 7d"
		}
		return label + " 额度已用尽" + suffix
	}
	if rank == 1 {
		if best.H5LocalTokens == 0 {
			return label + " 7d 本地消耗 " + formatCompactTokens(best.D7LocalTokens) + suffix
		}
		return label + " 5h 本地消耗 " + formatCompactTokens(best.H5LocalTokens) + suffix
	}
	rem := best.LowestRemaining
	if best.HasH5Official && (!best.HasD7Official || best.H5RemainingPercent <= best.D7RemainingPercent) {
		label += " 5h"
		rem = best.H5RemainingPercent
	} else if best.HasD7Official {
		label += " 7d"
		rem = best.D7RemainingPercent
	}
	return fmt.Sprintf("%s 剩余 %.0f%%", label, rem) + suffix
}
