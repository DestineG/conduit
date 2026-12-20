package api

import (
	"context"
	"strings"

	conduitv3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

func hasTag(msg proto.Message, lo, hi protowire.Number) bool {
	raw := msg.ProtoReflect().GetUnknown()
	for len(raw) > 0 {
		tag, _, n := protowire.ConsumeField(raw)
		if n <= 0 || tag >= lo && tag <= hi {
			return true
		}
		raw = raw[n:]
	}
	return false
}

func retired(c *conduitv3.Command) bool {
	return hasTag(c, 33, 40) || hasTag(c.GetSubmitInput().GetNewSession(), 4, 4) || hasTag(c.GetEditQueueItem(), 8, 8) || hasTag(c.GetGetControlCatalog(), 3, 3) || hasTag(c.GetGetUsageStats(), 3, 3)
}

func toQuota(q *model.AgentQuota) *conduitv3.AgentQuota {
	if q == nil {
		return nil
	}
	return &conduitv3.AgentQuota{Windows: toProtoQuotaWindows(q.Windows), Signal: conduitv3.QuotaSignal(q.Signal), SourceId: q.SourceID, SourceLabel: q.SourceLabel, SourceNote: q.SourceNote, ObservedMs: q.ObservedMs, Stale: q.Stale, StatusCode: q.StatusCode}
}

func toState(s model.AgentSources) *conduitv3.AgentSources {
	out := &conduitv3.AgentSources{AgentId: s.AgentID, ConfigRev: s.ConfigRev, UsageRev: s.UsageRev}
	for _, d := range s.Sources {
		out.Sources = append(out.Sources, &conduitv3.DataSource{SourceId: d.SourceID, Kind: conduitv3.SourceKind(conduitv3.SourceKind_value["SOURCE_KIND_"+strings.ToUpper(string(d.Kind))]), Label: d.Label, PathHint: d.PathHint, SessionsEnabled: d.SessionsEnabled, UsageEnabled: d.UsageEnabled, ReadOnly: d.ReadOnly, Available: d.Available, ScanState: conduitv3.ScanState(conduitv3.ScanState_value["SCAN_STATE_"+strings.ToUpper(string(d.ScanState))]), LastScanMs: d.LastScanMs, ErrorCode: d.ErrorCode, SupportsUsage: d.SupportsUsage, SupportsSessions: d.SupportsSessions, RecentSessionCount: d.RecentSessionCount, LastActivityMs: d.LastActivityMs})
	}
	return out
}

func (b *commandAttempt) sourceCommand(ctx context.Context, c *conduitv3.Command) *conduitv3.CommandResult {
	res := &conduitv3.CommandResult{Ok: true}
	switch v := c.Body.(type) {
	case *conduitv3.Command_ListDataSources:
		r := v.ListDataSources
		s, e := b.kernel.ListDataSources(ctx, r.AgentId, r.Rediscover)
		if e != nil {
			return b.errResult(c.CmdId, e)
		}
		res.Body = &conduitv3.CommandResult_ListDataSources{ListDataSources: &conduitv3.ListDataSourcesResponse{State: toState(s)}}
	case *conduitv3.Command_SetDataSources:
		r := v.SetDataSources
		var sel []model.SourceSelection
		var add []model.CustomSource
		for _, d := range r.Selections {
			sel = append(sel, model.SourceSelection{SourceID: d.SourceId, SessionsEnabled: d.SessionsEnabled, UsageEnabled: d.UsageEnabled})
		}
		for _, d := range r.Add {
			add = append(add, model.CustomSource{Root: d.Root, Label: d.Label, SessionsEnabled: d.SessionsEnabled, UsageEnabled: d.UsageEnabled})
		}
		result, e := b.kernel.SetDataSources(ctx, r.AgentId, r.ExpectedConfigRev, sel, add, r.ForgetCustomIds)
		if e != nil {
			return b.errResult(c.CmdId, e)
		}
		res.AppliedRev = result.AppliedRev
		res.Body = &conduitv3.CommandResult_SetDataSources{SetDataSources: &conduitv3.SetDataSourcesResponse{State: toState(result.State), AppliedRev: result.AppliedRev, RetractedUsageRows: result.RetractedUsageRows, ScannedUsageRows: result.ScannedUsageRows}}
	case *conduitv3.Command_RefreshAgentQuota:
		info, rev, e := b.kernel.RefreshAgentQuota(ctx, v.RefreshAgentQuota.AgentId)
		if e != nil {
			return b.errResult(c.CmdId, e)
		}
		res.AppliedRev = rev
		res.Body = &conduitv3.CommandResult_RefreshAgentQuota{RefreshAgentQuota: &conduitv3.RefreshAgentQuotaResponse{Agent: toProtoAgentRow(info), AppliedRev: rev}}
	}
	return res
}
