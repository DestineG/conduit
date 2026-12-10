package core

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/adapter"
	conduitv1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v1"
)

func (g *Gateway) handleGetUsageStats(ctx context.Context, cmdID string, req *conduitv1.GetUsageStatsRequest) *conduitv1.CommandResult {
	rng := "7d"
	agentFilter := ""
	if req != nil {
		if r := strings.ToLower(strings.TrimSpace(req.Range)); r == "today" || r == "7d" || r == "30d" || r == "all" {
			rng = r
		}
		agentFilter = strings.ToLower(strings.TrimSpace(req.AgentIdFilter))
		if agentFilter == "all" {
			agentFilter = ""
		}
	}

	now := time.Now()
	var sinceMs int64
	switch rng {
	case "today":
		y, m, d := now.Date()
		sinceMs = time.Date(y, m, d, 0, 0, 0, 0, now.Location()).UnixMilli()
	case "7d":
		sinceMs = now.Add(-7 * 24 * time.Hour).UnixMilli()
	case "30d":
		sinceMs = now.Add(-30 * 24 * time.Hour).UnixMilli()
	case "all":
		sinceMs = 0
	}

	g.adaptersMu.RLock()
	adps := make(map[string]adapter.AgentAdapter, len(g.adapters))
	for k, v := range g.adapters {
		adps[k] = v
	}
	g.adaptersMu.RUnlock()

	var availableAgents []string
	var allRecords []adapter.UsageRecord
	for id, a := range adps {
		prov, ok := a.(adapter.UsageStatsProvider)
		if !ok {
			continue
		}
		availableAgents = append(availableAgents, id)
		if agentFilter != "" && strings.ToLower(id) != agentFilter {
			continue
		}
		recs, err := prov.CollectUsageRecords(ctx, sinceMs)
		if err != nil {
			continue
		}
		allRecords = append(allRecords, recs...)
	}
	sort.Strings(availableAgents)

	report := aggregateUsageReport(rng, agentFilter, availableAgents, allRecords, now)
	return &conduitv1.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv1.CommandResult_GetUsageStats{
			GetUsageStats: &conduitv1.GetUsageStatsResponse{
				Report: report,
			},
		},
	}
}

func aggregateUsageReport(rng, agentFilter string, availableAgents []string, recs []adapter.UsageRecord, now time.Time) *conduitv1.UsageStatsReport {
	report := &conduitv1.UsageStatsReport{
		Range:           rng,
		AgentIdFilter:   agentFilter,
		AvailableAgents: availableAgents,
		GeneratedAtMs:   now.UnixMilli(),
	}

	// Build time buckets:
	// - "today": 12 x 2h buckets (00:00..22:00)
	// - "7d"/"30d"/"all": last 14 daily buckets ending today
	var buckets []*conduitv1.UsageBucket
	var bucketStartMs []int64
	var bucketStepMs int64
	y, m, d := now.Date()
	todayStart := time.Date(y, m, d, 0, 0, 0, 0, now.Location())

	if rng == "today" {
		bucketStepMs = int64(2 * time.Hour / time.Millisecond)
		for i := 0; i < 12; i++ {
			t := todayStart.Add(time.Duration(i*2) * time.Hour)
			ms := t.UnixMilli()
			bucketStartMs = append(bucketStartMs, ms)
			buckets = append(buckets, &conduitv1.UsageBucket{
				Label:         fmt.Sprintf("%02d:00", i*2),
				BucketStartMs: ms,
			})
		}
	} else {
		bucketStepMs = int64(24 * time.Hour / time.Millisecond)
		days := 14
		if rng == "7d" {
			days = 7
		}
		startDay := todayStart.AddDate(0, 0, -(days - 1))
		for i := 0; i < days; i++ {
			t := startDay.AddDate(0, 0, i)
			ms := t.UnixMilli()
			bucketStartMs = append(bucketStartMs, ms)
			buckets = append(buckets, &conduitv1.UsageBucket{
				Label:         t.Format("01/02"),
				BucketStartMs: ms,
			})
		}
	}

	byModel := make(map[string]*conduitv1.ModelUsageBreakdown)
	bySession := make(map[string]*conduitv1.SessionUsageSummary)

	for _, r := range recs {
		tot := r.InputTokens + r.CacheReadTokens + r.OutputTokens
		report.Calls++
		report.InputTokens += r.InputTokens
		report.CacheReadTokens += r.CacheReadTokens
		report.OutputTokens += r.OutputTokens
		report.TotalTokens += tot

		// Bucket assignment
		if len(bucketStartMs) > 0 && r.TimestampMs >= bucketStartMs[0] {
			idx := int((r.TimestampMs - bucketStartMs[0]) / bucketStepMs)
			if idx >= 0 && idx < len(buckets) {
				b := buckets[idx]
				b.Calls++
				b.InputTokens += r.InputTokens
				b.CacheReadTokens += r.CacheReadTokens
				b.OutputTokens += r.OutputTokens
				b.TotalTokens += tot
			}
		}

		// Per-model breakdown (keyed by agent_id + model_id)
		mKey := r.AgentID + ":" + r.ModelID
		mb, ok := byModel[mKey]
		if !ok {
			lbl := r.ModelLabel
			if lbl == "" {
				lbl = r.ModelID
			}
			mb = &conduitv1.ModelUsageBreakdown{
				ModelId:      r.ModelID,
				DisplayLabel: lbl,
				Group:        r.ModelGroup,
				AgentId:      r.AgentID,
			}
			byModel[mKey] = mb
		}
		mb.Calls++
		mb.InputTokens += r.InputTokens
		mb.CacheReadTokens += r.CacheReadTokens
		mb.OutputTokens += r.OutputTokens

		// Per-session top breakdown
		if r.SessionID != "" {
			ss, ok := bySession[r.SessionID]
			if !ok {
				title := r.SessionTitle
				if title == "" {
					title = r.SessionID
				}
				ss = &conduitv1.SessionUsageSummary{
					SessionId:  r.SessionID,
					AgentId:    r.AgentID,
					Title:      title,
					ModelLabel: r.ModelLabel,
				}
				bySession[r.SessionID] = ss
			}
			ss.Calls++
			ss.TotalTokens += tot
			if r.TimestampMs > ss.UpdatedAtMs {
				ss.UpdatedAtMs = r.TimestampMs
				if r.ModelLabel != "" {
					ss.ModelLabel = r.ModelLabel
				}
			}
		}
	}

	if tp := report.InputTokens + report.CacheReadTokens; tp > 0 {
		report.CacheHitRate = float64(report.CacheReadTokens) / float64(tp)
	}
	report.Buckets = buckets

	for _, mb := range byModel {
		if tp := mb.InputTokens + mb.CacheReadTokens; tp > 0 {
			mb.CacheHitRate = float64(mb.CacheReadTokens) / float64(tp)
		}
		report.ByModel = append(report.ByModel, mb)
	}
	sort.Slice(report.ByModel, func(i, j int) bool {
		ti := report.ByModel[i].InputTokens + report.ByModel[i].CacheReadTokens + report.ByModel[i].OutputTokens
		tj := report.ByModel[j].InputTokens + report.ByModel[j].CacheReadTokens + report.ByModel[j].OutputTokens
		return ti > tj
	})

	for _, ss := range bySession {
		report.TopSessions = append(report.TopSessions, ss)
	}
	sort.Slice(report.TopSessions, func(i, j int) bool {
		return report.TopSessions[i].TotalTokens > report.TopSessions[j].TotalTokens
	})
	if len(report.TopSessions) > 5 {
		report.TopSessions = report.TopSessions[:5]
	}

	return report
}
