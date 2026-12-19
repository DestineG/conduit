package account

import (
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

// QuotaLedger records token usage into SQLite usage_ledger/usage_daily and computes
// honest 5h/7d local-telemetry windows, AccountBriefs, and cross-account UsageStatsReports.
type QuotaLedger struct {
	pool *RuntimePool
	st   *store.Store
}

func NewQuotaLedger(st *store.Store) *QuotaLedger {
	return &QuotaLedger{st: st}
}

func (q *QuotaLedger) Record(f model.FactUsageObserved) error {
	id := ids.NewPrefixed("usg")
	ts := f.TsMs
	if ts == 0 {
		ts = time.Now().UnixMilli()
	}
	return q.st.RecordUsage(model.UsageLedgerEntry{
		ID:              id,
		TsMs:            ts,
		AgentID:         f.AgentID,
		AccountID:       f.AccountID,
		SessionID:       f.SID,
		TurnID:          f.TurnID,
		ModelID:         f.ModelID,
		ModelLabel:      f.ModelLabel,
		ModelGroup:      f.ModelGroup,
		InputTokens:     f.InputTokens,
		CacheReadTokens: f.CacheReadTokens,
		OutputTokens:    f.OutputTokens,
		ReasoningTokens: f.ReasoningTokens,
		Calls:           f.Calls,
	})
}

// LocalWindows returns honest 5h and 7d LOCAL_TELEMETRY quota windows for an account.
func (q *QuotaLedger) LocalWindows(agentID, accountID string) []model.QuotaWindow {
	now := time.Now()
	nowMs := now.UnixMilli()
	h5Since := now.Add(-5 * time.Hour).UnixMilli()
	d7Since := now.Add(-7 * 24 * time.Hour).UnixMilli()

	entries, err := q.st.QueryUsageLedger(d7Since, agentID, accountID)
	if err != nil {
		return nil
	}

	build := func(id, label string, sinceMs int64) model.QuotaWindow {
		w := model.QuotaWindow{
			WindowID:         id,
			Label:            label,
			Source:           model.QuotaSourceLocalTelemetry,
			HasOfficialQuota: false,
			Note:             "本地用量统计（未公开官方配额接口）",
			AsOfMs:           nowMs,
		}
		for _, e := range entries {
			if e.TsMs < sinceMs {
				continue
			}
			w.Calls += e.Calls
			w.InputTokens += e.InputTokens
			w.CacheReadTokens += e.CacheReadTokens
			w.OutputTokens += e.OutputTokens
		}
		if totalIn := w.InputTokens + w.CacheReadTokens; totalIn > 0 {
			w.CacheHitRate = float64(w.CacheReadTokens) / float64(totalIn)
		}
		return w
	}

	return []model.QuotaWindow{
		build("5h", "近 5 小时用量", h5Since),
		build("7d", "近 7 天用量", d7Since),
	}
}

// Each group is limited by its tightest active window. Any usable group
// keeps the account available.
func availableQuota(windows []model.QuotaWindow) (float64, bool) {
	groups := quotaByGroup(windows)
	best := 0.0
	for _, rem := range groups {
		best = max(best, rem)
	}
	return best, len(groups) > 0
}

func quotaByGroup(windows []model.QuotaWindow) map[string]float64 {
	groups := map[string]float64{}
	for _, w := range windows {
		if w.Disabled || w.Stale || !w.HasOfficialQuota {
			continue
		}
		if w.Blocked {
			w.RemainingPercent = 0
		}
		if old, ok := groups[w.GroupLabel]; !ok || w.RemainingPercent < old {
			groups[w.GroupLabel] = w.RemainingPercent
		}
	}
	return groups
}

func quotaFamily(label string) string {
	label = strings.ToLower(label)
	switch {
	case strings.Contains(label, "gemini"):
		return "gemini"
	case strings.Contains(label, "claude"), strings.Contains(label, "3p"), strings.Contains(label, "第三方"), strings.Contains(label, "gpt"):
		return "3p"
	}
	return ""
}

func quotaForModel(windows []model.QuotaWindow, agentID, modelID string) (float64, bool) {
	if modelID == "" {
		// Without a model we cannot assume the turn uses the healthiest group.
		groups := quotaByGroup(windows)
		lowest := 100.0
		for _, rem := range groups {
			lowest = min(lowest, rem)
		}
		return lowest, len(groups) > 0
	}
	var group string
	multiple := false
	var matched []model.QuotaWindow
	family := quotaFamily(modelID)
	for _, w := range windows {
		if w.GroupLabel == "" {
			continue
		}
		if group != "" && group != w.GroupLabel {
			multiple = true
		}
		group = w.GroupLabel
		if family != "" && quotaFamily(w.GroupLabel) == family {
			matched = append(matched, w)
		}
	}
	if group == "" {
		return availableQuota(windows)
	}
	if !multiple && quotaFamily(group) == "" {
		for _, w := range windows {
			if w.GroupLabel == group {
				matched = append(matched, w)
			}
		}
	}
	return availableQuota(matched)
}

func quotaState(a model.Account) model.AccountState {
	if a.Stale || (a.State != model.AccountStateReady && a.State != model.AccountStateQuotaExhausted) {
		return a.State
	}
	rem, ok := availableQuota(a.QuotaWindows)
	if !ok {
		return a.State
	}
	if rem <= 0 {
		return model.AccountStateQuotaExhausted
	}
	return model.AccountStateReady
}

func (q *QuotaLedger) BuildAccountBriefs(accounts []model.Account) []model.AccountBrief {
	counts := agentCounts(accounts)
	out := make([]model.AccountBrief, 0, len(accounts))
	for _, a := range accounts {
		b := q.BuildAccountBrief(a)
		b.Label = ScopedName(a, counts[a.AgentID])
		out = append(out, b)
	}
	return out
}

// BuildAccountBrief creates a compact AccountBrief for HostSummary.
func (q *QuotaLedger) BuildAccountBrief(acc model.Account) model.AccountBrief {
	b := model.AccountBrief{
		AccountID: acc.AccountID,
		AgentID:   acc.AgentID,
		Label:     ScopedName(acc, 1),
		IsDefault: acc.IsDefault,
		State:     quotaState(acc),
		AsOfMs:    acc.AsOfMs,
		Stale:     acc.Stale,
	}
	windows := acc.QuotaWindows
	if len(windows) == 0 {
		windows = q.LocalWindows(acc.AgentID, acc.AccountID)
	}
	hasFresh := slices.ContainsFunc(windows, func(w model.QuotaWindow) bool { return w.HasOfficialQuota && !w.Stale && !w.Disabled })
	groups := map[string]bool{}
	for _, w := range windows {
		if w.Disabled || (w.Stale && hasFresh) {
			continue
		}
		if w.HasOfficialQuota {
			if w.Blocked {
				w.RemainingPercent = 0
			}
			b.Stale = b.Stale || w.Stale
			if !b.HasOfficial || w.RemainingPercent < b.LowestRemaining {
				b.LowestRemaining = w.RemainingPercent
			}
			b.HasOfficial = true
			groups[w.GroupLabel] = groups[w.GroupLabel] || w.RemainingPercent <= 0
		}
		lowID := strings.ToLower(w.WindowID)
		if lowID == "5h" || lowID == "300m" || strings.HasSuffix(lowID, "-5h") {
			if w.HasOfficialQuota {
				if b.HasH5Official && w.RemainingPercent >= b.H5RemainingPercent {
					continue
				}
				b.HasH5Official = true
				b.H5RemainingPercent = w.RemainingPercent
				b.H5ResetAtMs = w.ResetAtMs
			} else {
				b.H5LocalTokens = w.InputTokens + w.CacheReadTokens + w.OutputTokens
			}
		} else if lowID == "7d" || lowID == "10080m" || lowID == "168h" || strings.HasSuffix(lowID, "-7d") {
			if w.HasOfficialQuota {
				if b.HasD7Official && w.RemainingPercent >= b.D7RemainingPercent {
					continue
				}
				b.HasD7Official = true
				b.D7RemainingPercent = w.RemainingPercent
				b.D7ResetAtMs = w.ResetAtMs
			} else {
				b.D7LocalTokens = w.InputTokens + w.CacheReadTokens + w.OutputTokens
			}
		}
	}
	b.OfficialGroups = len(groups)
	for _, restricted := range groups {
		if restricted {
			b.RestrictedGroups++
		}
	}
	return b
}

// BuildReport generates a multi-agent, multi-account UsageStatsReport for range ("today", "7d", "30d", "all").
func (q *QuotaLedger) BuildReport(rangeStr, agentFilter, accountFilter string) (*model.UsageStatsReport, error) {
	return q.buildReportAt(rangeStr, agentFilter, accountFilter, time.Now())
}
func (q *QuotaLedger) buildReportAt(rangeStr, agentFilter, accountFilter string, now time.Time) (*model.UsageStatsReport, error) {
	nowMs := now.UnixMilli()
	first := civil(now)
	var sinceMs int64
	switch strings.ToLower(strings.TrimSpace(rangeStr)) {
	case "today", "1d", "24h":
		rangeStr = "today"
	case "30d":
		rangeStr = "30d"
		first = first.AddDate(0, 0, -29)
	case "all":
		rangeStr = "all"
		sinceMs = 0
	default:
		rangeStr = "7d"
		first = first.AddDate(0, 0, -6)
	}

	if rangeStr != "all" {
		sinceMs = dayStart(first, now.Location()).UnixMilli()
	}
	entries, err := q.st.QueryUsageLedger(sinceMs, agentFilter, accountFilter)
	if err != nil {
		return nil, err
	}
	accounts, err := q.st.ListAccounts("")
	if err != nil {
		return nil, err
	}
	counts := agentCounts(accounts)
	accByID := map[string]model.Account{}
	for _, a := range accounts {
		accByID[a.AccountID] = a
	}

	rep := &model.UsageStatsReport{
		Range:           rangeStr,
		AgentIDFilter:   agentFilter,
		AccountIDFilter: accountFilter,
		GeneratedAtMs:   nowMs,
	}

	agentSet := make(map[string]bool)
	byAcc := make(map[string]*model.AccountUsageSummary)
	byModel := make(map[string]*model.ModelUsageBreakdown)
	buckets := usageBuckets(rangeStr, now, first, entries)
	modelTotals := map[string]map[string]int64{}
	leaders := map[string]string{}
	bySession := make(map[string]*model.SessionUsageSummary)

	// #432 P1-5: Batch-load sessions (including deleted), annotations, and lineage for root-session
	// roll-up and 4-level human-readable title resolution (never expose raw agy:<uuid>).
	sessByID := make(map[string]model.SessionRecord)
	if allSess, sErr := q.st.ListSessions(true); sErr == nil {
		for _, rec := range allSess {
			sessByID[rec.SessionID] = rec
		}
	}
	annByID, _ := q.st.ListAnnotations()
	lineageByID, _ := q.st.ListAllLineage()

	normalizeUsageSID := func(rawSID, agentID string) string {
		s := strings.TrimSpace(rawSID)
		if s == "" {
			return ""
		}
		if q.pool != nil {
			d, _ := q.pool.Driver(agentID)
			if n, ok := d.(driver.SessionIDNormalizer); ok {
				return n.NormalizeSessionID(s)
			}
		}
		if !strings.Contains(s, ":") && agentID != "" {

			return agentID + ":" + s
		}
		return s
	}

	resolveRootSID := func(rawSID, agentID string) string {
		cur := normalizeUsageSID(rawSID, agentID)
		if cur == "" {
			return ""
		}
		visited := map[string]bool{cur: true}
		for hop := 0; hop < 5; hop++ {
			lin, ok := lineageByID[cur]
			if !ok {
				// Also try bare UUID key if lineage was stored without prefix.
				if idx := strings.IndexByte(cur, ':'); idx >= 0 {
					lin, ok = lineageByID[cur[idx+1:]]
				}
			}
			if !ok {
				break
			}
			nextRaw := strings.TrimSpace(lin.RootSessionID)
			if nextRaw == "" {
				nextRaw = strings.TrimSpace(lin.ParentSessionID)
			}
			if nextRaw == "" || nextRaw == "swarm" {
				break
			}
			nextSID := normalizeUsageSID(nextRaw, agentID)
			if nextSID == "" || visited[nextSID] {
				break
			}
			visited[nextSID] = true
			cur = nextSID
		}
		return cur
	}

	resolveSessionTitle := func(sid string) string {
		// 1. User mobile annotation override
		if ann, ok := annByID[sid]; ok && ann.Title != nil && strings.TrimSpace(*ann.Title) != "" {
			return strings.TrimSpace(*ann.Title)
		}
		// 2. Persisted session title (filtering empty & raw UUID)
		if rec, ok := sessByID[sid]; ok {
			t := strings.TrimSpace(rec.Title)
			if t != "" && t != rec.NativeID && !isUUIDLikeQuota(t) {
				return t
			}
		}
		// 3. Lineage parent title if any
		if lin, ok := lineageByID[sid]; ok && strings.TrimSpace(lin.ParentTitle) != "" {
			return strings.TrimSpace(lin.ParentTitle)
		}
		// 4. Clean fallback for deleted/archived sessions without DB record
		bare := sid
		if idx := strings.IndexByte(bare, ':'); idx >= 0 {
			bare = bare[idx+1:]
		}
		if len(bare) > 8 {
			bare = bare[:8]
		}
		if bare == "" {
			return "已清理对话"
		}
		return "已清理对话 (" + bare + ")"
	}

	for _, e := range entries {
		if e.TsMs <= 0 {
			continue
		}
		if rangeStr != "all" && e.TsMs > nowMs {
			break
		}
		tot := e.InputTokens + e.CacheReadTokens + e.OutputTokens
		rep.TotalTokens += tot
		rep.InputTokens += e.InputTokens
		rep.CacheReadTokens += e.CacheReadTokens
		rep.OutputTokens += e.OutputTokens
		rep.Calls += e.Calls
		if e.AgentID != "" {
			agentSet[e.AgentID] = true
		}

		// Account summary
		as := byAcc[e.AccountID]
		if as == nil {
			label := AgentDisplayName(e.AgentID) + " · 历史配置"
			if a, ok := accByID[e.AccountID]; ok {
				label = ScopedName(a, counts[a.AgentID])
			}
			as = &model.AccountUsageSummary{
				AccountID: e.AccountID,
				AgentID:   e.AgentID,
				Label:     label,
			}
			byAcc[e.AccountID] = as
		}
		as.TotalTokens += tot
		as.InputTokens += e.InputTokens
		as.CacheReadTokens += e.CacheReadTokens
		as.OutputTokens += e.OutputTokens
		as.Calls += e.Calls

		// Model breakdown
		mk := e.AgentID + "|" + e.ModelID
		mb := byModel[mk]
		if mb == nil {
			lbl := strings.TrimSpace(e.ModelLabel)
			if lbl == "" {
				lbl = strings.TrimSpace(e.ModelID)
			}
			if lbl == "" {
				lbl = "默认模型"
			}
			mb = &model.ModelUsageBreakdown{
				ModelID:      e.ModelID,
				DisplayLabel: lbl,
				Group:        e.ModelGroup,
				AgentID:      e.AgentID,
				AccountID:    e.AccountID,
			}
			byModel[mk] = mb
		} else if mb.AccountID != e.AccountID {
			mb.AccountID = ""
		}
		mb.Calls += e.Calls
		mb.InputTokens += e.InputTokens
		mb.CacheReadTokens += e.CacheReadTokens
		mb.OutputTokens += e.OutputTokens

		// Time bucket
		local := time.UnixMilli(e.TsMs).In(now.Location())
		key := usageKey(local, rangeStr)
		bk := buckets[key]
		if bk == nil {
			if rangeStr == "today" {
				bk = hourlyBucket(local, local.Hour()/2*2)
			} else {
				bk = &model.UsageBucket{Label: local.Format("06-01-02"), BucketStartMs: dayStart(civil(local), now.Location()).UnixMilli()}
			}
			buckets[key] = bk
		}
		bk.TotalTokens += tot
		bk.InputTokens += e.InputTokens
		bk.CacheReadTokens += e.CacheReadTokens
		bk.OutputTokens += e.OutputTokens
		bk.Calls += e.Calls

		// Session summary (rolled up to root session via session_lineage with 4-level title fallback; #432 P1-5)
		if e.SessionID != "" {
			rootSID := resolveRootSID(e.SessionID, e.AgentID)
			ss := bySession[rootSID]
			if ss == nil {
				modelTotals[rootSID] = map[string]int64{}
				ss = &model.SessionUsageSummary{
					SessionID:  rootSID,
					Title:      resolveSessionTitle(rootSID),
					AgentID:    e.AgentID,
					AccountID:  e.AccountID,
					ModelLabel: mb.DisplayLabel,
				}
				bySession[rootSID] = ss
			} else if ss.AccountID != e.AccountID {
				ss.AccountID = ""
			}
			totals := modelTotals[rootSID]
			totals[mk] += tot
			if totals[mk] > totals[leaders[rootSID]] {
				leaders[rootSID] = mk
				ss.ModelLabel = mb.DisplayLabel
			}
			ss.TotalTokens += tot
			ss.Calls += e.Calls
			if e.TsMs > ss.UpdatedAtMs {
				ss.UpdatedAtMs = e.TsMs
			}
		}
	}

	if totalIn := rep.InputTokens + rep.CacheReadTokens; totalIn > 0 {
		rep.CacheHitRate = float64(rep.CacheReadTokens) / float64(totalIn)
	}
	for ag := range agentSet {
		rep.AvailableAgents = append(rep.AvailableAgents, ag)
	}
	sort.Strings(rep.AvailableAgents)

	for _, as := range byAcc {
		if totalIn := as.InputTokens + as.CacheReadTokens; totalIn > 0 {
			as.CacheHitRate = float64(as.CacheReadTokens) / float64(totalIn)
		}
		rep.AvailableAccounts = append(rep.AvailableAccounts, *as)
	}
	sort.Slice(rep.AvailableAccounts, func(i, j int) bool {
		return rep.AvailableAccounts[i].TotalTokens > rep.AvailableAccounts[j].TotalTokens
	})

	for _, bk := range buckets {
		rep.Buckets = append(rep.Buckets, *bk)
	}
	sort.Slice(rep.Buckets, func(i, j int) bool { return rep.Buckets[i].BucketStartMs < rep.Buckets[j].BucketStartMs })

	for _, mb := range byModel {
		if totalIn := mb.InputTokens + mb.CacheReadTokens; totalIn > 0 {
			mb.CacheHitRate = float64(mb.CacheReadTokens) / float64(totalIn)
		}
		rep.ByModel = append(rep.ByModel, *mb)
	}
	sort.Slice(rep.ByModel, func(i, j int) bool {
		ti := rep.ByModel[i].InputTokens + rep.ByModel[i].CacheReadTokens + rep.ByModel[i].OutputTokens
		tj := rep.ByModel[j].InputTokens + rep.ByModel[j].CacheReadTokens + rep.ByModel[j].OutputTokens
		return ti > tj
	})

	for _, ss := range bySession {
		rep.TopSessions = append(rep.TopSessions, *ss)
	}
	sort.Slice(rep.TopSessions, func(i, j int) bool { return rep.TopSessions[i].TotalTokens > rep.TopSessions[j].TotalTokens })
	if len(rep.TopSessions) > 20 {
		rep.TopSessions = rep.TopSessions[:20]
	}

	return rep, nil
}

func isUUIDLikeQuota(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if r != '-' {
				return false
			}
			continue
		}
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}
