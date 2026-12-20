package store

import (
	"database/sql"
	"sort"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// Filter by source only after ranking so drilling down agrees with BySource.
// Follow only live, same-source ancestors and bound malformed lineage cycles.
const selectedUsage = `WITH RECURSIVE streams AS (
 SELECT l.agent_id,l.source_id,l.native_id,l.ts_ms,l.model_id,l.model_label,l.model_group,
 CASE WHEN l.counter_flags & 1 THEN lead(l.input_tokens,1,0) OVER step ELSE l.input_tokens END AS base_input,
 -- For nested prompt totals, undo the input provider's cache deduction
 -- and apply the reconciled cache count once. Flat input is already net.
 CASE WHEN l.counter_flags & 1 THEN lead(CASE WHEN l.counter_flags & 16 THEN l.cache_read_tokens END) OVER step
      WHEN l.counter_flags & 16 THEN l.cache_read_tokens END AS deducted_cache,
 CASE WHEN l.counter_flags & 2 THEN lead(l.cache_read_tokens,1,0) OVER step ELSE l.cache_read_tokens END AS cache_read_tokens,
 CASE WHEN l.counter_flags & 4 THEN lead(l.output_tokens,1,0) OVER step ELSE l.output_tokens END AS output_tokens,
 CASE WHEN l.counter_flags & 8 THEN lead(l.reasoning_tokens,1,0) OVER step ELSE l.reasoning_tokens END AS reasoning_tokens,
 l.calls,l.file_key,d.label,d.sessions_enabled,coalesce(k.equiv_key,l.copy_key) AS base_key,d.kind,l.event_id,
 ROW_NUMBER() OVER step AS stream_rank
 FROM usage_ledger l ` + activeFile + `
 LEFT JOIN usage_delta_groups k ON (k.source_id,k.file_key,k.generation,k.event_id)=(l.source_id,l.file_key,l.generation,l.event_id)
 JOIN data_sources d ON d.source_id=l.source_id AND d.usage_enabled=1
 WHERE (?3='' OR l.agent_id=?3) AND (l.ts_ms BETWEEN ?1 AND ?2 OR l.copy_key GLOB 'step/*')
 -- Compact sorts first and owns the step timestamp. Include its full
 -- sibling even across a day boundary, then filter the elected copy.
 WINDOW step AS (PARTITION BY l.source_id,l.native_id,l.event_id,
 CASE WHEN k.equiv_key IS NOT NULL THEN l.file_key END ORDER BY
 CASE WHEN l.copy_key GLOB 'total/*' THEN l.input_tokens+l.cache_read_tokens+l.output_tokens END,c.rel_path,l.file_key)
), merged AS (
 SELECT *,CASE WHEN deducted_cache IS NULL THEN base_input
    ELSE max(0,base_input+deducted_cache-cache_read_tokens) END AS input_tokens
 FROM streams WHERE stream_rank=1
), reconciled AS (
 SELECT *,CASE WHEN base_key GLOB 'step/*'
    THEN printf('%s/%d/%d/%d/%d',base_key,input_tokens,cache_read_tokens,output_tokens,reasoning_tokens)
    ELSE base_key END AS copy_key
 FROM merged WHERE base_key NOT GLOB 'step/*' OR input_tokens+cache_read_tokens+output_tokens>0
), occurrences AS (
 -- Match each occurrence once per file. A retained repeat cannot be
 -- consumed twice by successive generations of a different source.
 SELECT *,CASE WHEN copy_key NOT GLOB 'step/*' THEN
 ROW_NUMBER() OVER (PARTITION BY source_id,file_key,copy_key ORDER BY event_id) END AS occurrence
 FROM reconciled
), ranked AS (
 -- Attribute the observation to the preferred source independently of
 -- which copy has the most complete prefix for computing its contribution.
 SELECT *,ROW_NUMBER() OVER preference AS n,
 first_value(input_tokens) OVER contribution AS elected_input,
 first_value(cache_read_tokens) OVER contribution AS elected_cache,
 first_value(output_tokens) OVER contribution AS elected_output
 FROM occurrences
 WINDOW preference AS (PARTITION BY copy_key,occurrence ORDER BY
 CASE WHEN kind='standard' THEN 0 ELSE 1 END,source_id,file_key,event_id),
 contribution AS (PARTITION BY copy_key,occurrence ORDER BY
 CASE WHEN copy_key GLOB 'total/*' THEN input_tokens+cache_read_tokens+output_tokens END,
 CASE WHEN kind='standard' THEN 0 ELSE 1 END,source_id,file_key,event_id)
), chosen AS (
 SELECT * FROM ranked WHERE n=1 AND ts_ms BETWEEN ?1 AND ?2 AND (?4='' OR source_id=?4)
), owners AS (
 SELECT DISTINCT source_id,native_id FROM chosen WHERE sessions_enabled=1
), ancestry(source_id,native_id,sid,depth,seen) AS (
 SELECT s.source_id,s.native_id,s.session_id,0,json_array(s.session_id)
 FROM owners JOIN sessions s USING(source_id,native_id)
 WHERE s.deleted_at_ms=0 AND s.detached_at_ms=0
 UNION ALL
 SELECT a.source_id,a.native_id,p.session_id,a.depth+1,json_insert(a.seen,'$[#]',p.session_id)
 FROM ancestry a JOIN session_lineage h ON a.sid=h.session_id
 JOIN sessions p ON p.session_id=coalesce(nullif(h.root_session_id,''),h.parent_session_id)
 AND p.source_id=a.source_id AND p.deleted_at_ms=0 AND p.detached_at_ms=0
 WHERE a.depth<8 AND p.session_id NOT IN (SELECT value FROM json_each(a.seen))
), roots AS (
 SELECT source_id,native_id,sid,row_number() OVER(PARTITION BY source_id,native_id ORDER BY depth DESC) AS rank
 FROM ancestry
)
SELECT u.agent_id,u.source_id,u.label,u.ts_ms,u.model_id,u.model_label,u.model_group,
u.elected_input,u.elected_cache,u.elected_output,u.calls,u.file_key GLOB '@rpc/*',
coalesce(s.session_id,''),coalesce(nullif(trim(a.title),''),nullif(s.title,s.native_id),'')
FROM chosen u LEFT JOIN roots r ON r.source_id=u.source_id AND r.native_id=u.native_id AND r.rank=1
LEFT JOIN sessions s ON s.session_id=r.sid LEFT JOIN session_annotations a ON a.session_id=s.session_id
ORDER BY u.ts_ms,u.source_id,u.file_key`

func hitRate(input, cached int64) float64 {
	if input+cached == 0 {
		return 0
	}
	return float64(cached) / float64(input+cached)
}

func (s *Store) QueryUsageStats(period, agent, source string, now time.Time) (*model.UsageStatsReport, error) {
	tx, err := s.readDB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	return queryUsageStats(tx, period, agent, source, now)
}

func queryUsageStats(tx *sql.Tx, period, agent, source string, now time.Time) (*model.UsageStatsReport, error) {
	first, last := civil(now), civil(now)
	var since int64
	period = strings.ToLower(strings.TrimSpace(period))
	switch period {
	case "today", "24h", "1d":
		period = "today"
	case "30d":
		first = first.AddDate(0, 0, -29)
	case "all":
		first = time.Time{}
		since = 1
	case "rolling-5h":
		since = now.Add(-5 * time.Hour).UnixMilli()
	case "rolling-7d":
		since = now.Add(-7 * 24 * time.Hour).UnixMilli()
	default:
		period = "7d"
		first = first.AddDate(0, 0, -6)
	}
	if since == 0 {
		since = dayStart(first, now.Location()).UnixMilli()
	}
	rep := &model.UsageStatsReport{Range: period, AgentIDFilter: agent, SourceIDFilter: source, GeneratedAtMs: now.UnixMilli()}
	if err := reportState(tx, rep); err != nil {
		return nil, err
	}
	rows, err := tx.Query(selectedUsage, since, now.UnixMilli(), agent, source)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	bySource := map[string]*model.SourceUsageSummary{}
	byModel := map[[3]string]*model.ModelUsageBreakdown{}
	bySession := map[string]*model.SessionUsageSummary{}
	buckets := map[string]*model.UsageBucket{}
	for rows.Next() {
		var e model.UsageObservation
		var label, title string
		var provisional bool
		if err := rows.Scan(&e.AgentID, &e.SourceID, &label, &e.TsMs, &e.ModelID, &e.ModelLabel, &e.ModelGroup,
			&e.InputTokens, &e.CacheReadTokens, &e.OutputTokens, &e.Calls, &provisional, &e.SessionID, &title); err != nil {
			return nil, err
		}
		rep.Incomplete = rep.Incomplete || provisional
		total := e.InputTokens + e.CacheReadTokens + e.OutputTokens
		rep.TotalTokens += total
		rep.InputTokens += e.InputTokens
		rep.CacheReadTokens += e.CacheReadTokens
		rep.OutputTokens += e.OutputTokens
		rep.Calls += e.Calls
		src := bySource[e.SourceID]
		if src == nil {
			src = &model.SourceUsageSummary{SourceID: e.SourceID, AgentID: e.AgentID, Label: label}
			bySource[e.SourceID] = src
		}
		src.TotalTokens += total
		src.InputTokens += e.InputTokens
		src.CacheReadTokens += e.CacheReadTokens
		src.OutputTokens += e.OutputTokens
		src.Calls += e.Calls
		key := [3]string{e.AgentID, e.ModelID, e.ModelGroup}
		mb := byModel[key]
		if mb == nil {
			mb = &model.ModelUsageBreakdown{ModelID: e.ModelID, DisplayLabel: e.ModelLabel, Group: e.ModelGroup, AgentID: e.AgentID}
			byModel[key] = mb
		}
		mb.InputTokens += e.InputTokens
		mb.CacheReadTokens += e.CacheReadTokens
		mb.OutputTokens += e.OutputTokens
		mb.Calls += e.Calls
		if e.SessionID != "" {
			ss := bySession[e.SessionID]
			if ss == nil {
				ss = &model.SessionUsageSummary{SessionID: e.SessionID, SourceID: e.SourceID, AgentID: e.AgentID, Title: title}
				bySession[e.SessionID] = ss
			}
			ss.ModelLabel = e.ModelLabel
			ss.UpdatedAtMs = e.TsMs
			ss.TotalTokens += total
			ss.Calls += e.Calls
		}
		t := time.UnixMilli(e.TsMs).In(now.Location())
		if period == "all" {
			if first.IsZero() {
				first = civil(t)
			}
			last = civil(t)
		}
		k := usageKey(t, period)
		b := buckets[k]
		if b == nil {
			b = &model.UsageBucket{Label: t.Format("06-01-02"), BucketStartMs: dayStart(civil(t), now.Location()).UnixMilli()}
			if period == "today" {
				b = hourlyBucket(t, t.Hour()/2*2)
			}
			buckets[k] = b
		}
		b.TotalTokens += total
		b.InputTokens += e.InputTokens
		b.CacheReadTokens += e.CacheReadTokens
		b.OutputTokens += e.OutputTokens
		b.Calls += e.Calls
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rep.CacheHitRate = hitRate(rep.InputTokens, rep.CacheReadTokens)
	fillBuckets(period, now, first, last, buckets)
	for _, v := range buckets {
		rep.Buckets = append(rep.Buckets, *v)
	}
	for _, v := range byModel {
		v.CacheHitRate = hitRate(v.InputTokens, v.CacheReadTokens)
		rep.ByModel = append(rep.ByModel, *v)
	}
	for _, v := range bySource {
		v.CacheHitRate = hitRate(v.InputTokens, v.CacheReadTokens)
		rep.BySource = append(rep.BySource, *v)
	}
	for _, v := range bySession {
		rep.TopSessions = append(rep.TopSessions, *v)
	}
	sortReport(rep)
	return rep, nil
}

func reportState(tx *sql.Tx, r *model.UsageStatsReport) error {
	if err := tx.QueryRow("SELECT value FROM meta WHERE key='usage_revision'").Scan(&r.Revision); err != nil {
		return err
	}
	rows, err := tx.Query(`SELECT agent_id,source_id,scan_status,availability,error_code FROM data_sources WHERE usage_enabled ORDER BY agent_id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var agent, source, status, avail, code string
		if err := rows.Scan(&agent, &source, &status, &avail, &code); err != nil {
			return err
		}
		if n := len(r.AvailableAgents); n == 0 || r.AvailableAgents[n-1] != agent {
			r.AvailableAgents = append(r.AvailableAgents, agent)
		}
		if r.AgentIDFilter != "" && r.AgentIDFilter != agent || r.SourceIDFilter != "" && r.SourceIDFilter != source {
			continue
		}
		r.Indexing = r.Indexing || status == "pending" || status == "scanning"
		r.Incomplete = r.Incomplete || status == "error" || status == "unavailable" || avail != "available" || code != ""
	}
	return rows.Err()
}

func sortReport(r *model.UsageStatsReport) {
	sort.Slice(r.Buckets, func(i, j int) bool { return r.Buckets[i].BucketStartMs < r.Buckets[j].BucketStartMs })
	sort.Slice(r.BySource, func(i, j int) bool {
		a, b := r.BySource[i], r.BySource[j]
		if a.TotalTokens != b.TotalTokens {
			return a.TotalTokens > b.TotalTokens
		}
		return a.SourceID < b.SourceID
	})
	sort.Slice(r.ByModel, func(i, j int) bool {
		a, b := r.ByModel[i], r.ByModel[j]
		x, y := a.InputTokens+a.CacheReadTokens+a.OutputTokens, b.InputTokens+b.CacheReadTokens+b.OutputTokens
		if x != y {
			return x > y
		}
		if a.AgentID != b.AgentID {
			return a.AgentID < b.AgentID
		}
		if a.ModelID != b.ModelID {
			return a.ModelID < b.ModelID
		}
		return a.Group < b.Group
	})
	sort.Slice(r.TopSessions, func(i, j int) bool {
		a, b := r.TopSessions[i], r.TopSessions[j]
		if a.TotalTokens != b.TotalTokens {
			return a.TotalTokens > b.TotalTokens
		}
		return a.SessionID < b.SessionID
	})
	if len(r.TopSessions) > 20 {
		r.TopSessions = r.TopSessions[:20]
	}
}

func (s *Store) LocalUsageWindows(agent string, now time.Time) ([]model.QuotaWindow, error) {
	tx, err := s.readDB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var out []model.QuotaWindow
	for _, id := range []string{"5h", "7d"} {
		r, err := queryUsageStats(tx, "rolling-"+id, agent, "", now)
		if err != nil {
			return nil, err
		}
		out = append(out, model.QuotaWindow{WindowID: id, Label: id, Source: model.QuotaSourceLocalTelemetry, Calls: r.Calls,
			InputTokens: r.InputTokens, CacheReadTokens: r.CacheReadTokens, OutputTokens: r.OutputTokens, CacheHitRate: r.CacheHitRate, ByModel: r.ByModel, AsOfMs: r.GeneratedAtMs, Stale: r.Incomplete || r.Indexing})
	}
	return out, nil
}
