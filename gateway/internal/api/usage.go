package api

import (
	"time"

	conduitv3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (b *commandAttempt) usageCommand(cmd *conduitv3.Command) *conduitv3.CommandResult {
	r := cmd.GetGetUsageStats()
	rep, e := b.kernel.Store().QueryUsageStats(r.Range, r.AgentIdFilter, r.SourceIdFilter, time.Now())
	if e != nil {
		return b.errResult(cmd.CmdId, e)
	}
	return &conduitv3.CommandResult{Ok: true, Body: &conduitv3.CommandResult_GetUsageStats{GetUsageStats: &conduitv3.GetUsageStatsResponse{Report: toProtoUsageReport(rep)}}}
}

func toProtoUsageReport(r *model.UsageStatsReport) *conduitv3.UsageStatsReport {
	if r == nil {
		return nil
	}
	out := &conduitv3.UsageStatsReport{
		Range:         r.Range,
		AgentIdFilter: r.AgentIDFilter,
		Revision:      r.Revision, Indexing: r.Indexing, Incomplete: r.Incomplete, SourceIdFilter: r.SourceIDFilter,
		TotalTokens:     r.TotalTokens,
		InputTokens:     r.InputTokens,
		CacheReadTokens: r.CacheReadTokens,
		OutputTokens:    r.OutputTokens,
		Calls:           r.Calls,
		CacheHitRate:    r.CacheHitRate,
		AvailableAgents: r.AvailableAgents,
		GeneratedAtMs:   r.GeneratedAtMs,
	}
	for _, a := range r.BySource {
		out.BySource = append(out.BySource, &conduitv3.SourceUsageSummary{
			SourceId:        a.SourceID,
			AgentId:         a.AgentID,
			Label:           a.Label,
			TotalTokens:     a.TotalTokens,
			InputTokens:     a.InputTokens,
			CacheReadTokens: a.CacheReadTokens,
			OutputTokens:    a.OutputTokens,
			Calls:           a.Calls,
		})
	}
	for _, b := range r.Buckets {
		out.Buckets = append(out.Buckets, &conduitv3.UsageBucket{
			Label:           b.Label,
			BucketStartMs:   b.BucketStartMs,
			TotalTokens:     b.TotalTokens,
			InputTokens:     b.InputTokens,
			CacheReadTokens: b.CacheReadTokens,
			OutputTokens:    b.OutputTokens,
			Calls:           b.Calls,
		})
	}
	for _, m := range r.ByModel {
		out.ByModel = append(out.ByModel, &conduitv3.ModelUsageBreakdown{
			ModelId:         m.ModelID,
			DisplayLabel:    m.DisplayLabel,
			Group:           m.Group,
			Calls:           m.Calls,
			InputTokens:     m.InputTokens,
			CacheReadTokens: m.CacheReadTokens,
			OutputTokens:    m.OutputTokens,
			CacheHitRate:    m.CacheHitRate,
			AgentId:         m.AgentID,
		})
	}
	for _, s := range r.TopSessions {
		out.TopSessions = append(out.TopSessions, &conduitv3.SessionUsageSummary{
			SessionId:   s.SessionID,
			AgentId:     s.AgentID,
			SourceId:    s.SourceID,
			Title:       s.Title,
			ModelLabel:  s.ModelLabel,
			TotalTokens: s.TotalTokens,
			Calls:       s.Calls,
			UpdatedAtMs: s.UpdatedAtMs,
		})
	}
	return out
}
