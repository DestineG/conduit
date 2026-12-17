package api

import (
	conduitv3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func toProtoNotification(n model.HostNotification) *conduitv3.HostNotification {
	return &conduitv3.HostNotification{
		NotifId:                 n.NotifID,
		Kind:                    conduitv3.NotificationKind(n.Kind),
		SessionId:               n.SessionID,
		Title:                   n.Title,
		Body:                    n.Body,
		CollapseKey:             n.CollapseKey,
		HighPriority:            n.HighPriority,
		SwitchAccountSuggestion: toProtoSwitchSuggestion(n.SwitchAccountSuggestion),
		CreatedAtMs:             n.CreatedAtMs,
		Acked:                   n.Acked,
	}
}

func toProtoAutomation(j model.AutomationJob) *conduitv3.AutomationJob {
	return &conduitv3.AutomationJob{
		Id:               j.ID,
		AgentId:          j.AgentID,
		Name:             j.Name,
		Description:      j.Description,
		Kind:             conduitv3.AutomationKind(j.Kind),
		ScheduleText:     j.ScheduleText,
		Prompt:           j.Prompt,
		Model:            j.Model,
		RestartPolicy:    j.RestartPolicy,
		CanRunNow:        j.CanRunNow,
		CanToggle:        j.CanToggle,
		Protected:        j.Protected,
		LastRunSessionId: j.LastRunSessionID,
		LastRunPhase:     conduitv3.SessionPhase(j.LastRunPhase),
		LastRunAtMs:      j.LastRunAtMs,
	}
}

func toProtoHostSummary(s model.HostSummary) *conduitv3.HostSummary {
	top := make([]*conduitv3.SessionRow, 0, len(s.TopRows))
	for _, r := range s.TopRows {
		top = append(top, toProtoSessionRow(r))
	}
	accs := make([]*conduitv3.AccountBrief, 0, len(s.Accounts))
	for _, a := range s.Accounts {
		accs = append(accs, &conduitv3.AccountBrief{
			AccountId:          a.AccountID,
			AgentId:            a.AgentID,
			Label:              a.Label,
			State:              conduitv3.AccountState(a.State),
			HasH5Official:      a.HasH5Official,
			H5RemainingPercent: a.H5RemainingPercent,
			H5ResetAtMs:        a.H5ResetAtMs,
			H5LocalTokens:      a.H5LocalTokens,
			HasD7Official:      a.HasD7Official,
			D7RemainingPercent: a.D7RemainingPercent,
			D7ResetAtMs:        a.D7ResetAtMs,
			D7LocalTokens:      a.D7LocalTokens,
			AsOfMs:             a.AsOfMs,
			Stale:              a.Stale,
		})
	}
	return &conduitv3.HostSummary{
		RunningCount:         s.RunningCount,
		WaitingApprovalCount: s.WaitingApprovalCount,
		ErrorCount:           s.ErrorCount,
		QueueTotal:           s.QueueTotal,
		TopRows:              top,
		QuotaSummaryLine:     s.QuotaSummaryLine,
		Accounts:             accs,
		UpdatedAtMs:          s.UpdatedAtMs,
	}
}

func toProtoDirectorySnapshot(snap model.DirectorySnapshot) *conduitv3.DirectorySnapshot {
	out := &conduitv3.DirectorySnapshot{
		HostEpoch:     snap.HostEpoch,
		Rev:           snap.Rev,
		Summary:       toProtoHostSummary(snap.Summary),
		GeneratedAtMs: snap.GeneratedAtMs,
	}
	for _, s := range snap.Sessions {
		out.Sessions = append(out.Sessions, toProtoSessionRow(s))
	}
	for _, w := range snap.Workspaces {
		out.Workspaces = append(out.Workspaces, toProtoWorkspaceRow(w))
	}
	for _, a := range snap.Accounts {
		out.Accounts = append(out.Accounts, toProtoAccountRow(a))
	}
	for _, ag := range snap.Agents {
		out.Agents = append(out.Agents, toProtoAgentRow(ag))
	}
	for _, n := range snap.UnreadNotifications {
		out.UnreadNotifications = append(out.UnreadNotifications, toProtoNotification(n))
	}
	for _, j := range snap.Automations {
		out.Automations = append(out.Automations, toProtoAutomation(j))
	}
	return out
}

func toProtoHostDelta(d model.HostDelta) *conduitv3.HostDelta {
	out := &conduitv3.HostDelta{
		HostEpoch: d.HostEpoch,
		Rev:       d.Rev,
		TsMs:      d.TsMs,
	}
	switch d.Kind {
	case model.HostDeltaDirectorySnapshot:
		if d.DirectorySnapshot != nil {
			out.Body = &conduitv3.HostDelta_DirectorySnapshot{DirectorySnapshot: toProtoDirectorySnapshot(*d.DirectorySnapshot)}
		}
	case model.HostDeltaDirectory:
		if d.Directory != nil {
			dp := &conduitv3.DirectoryPatch{
				RemovedSessionIds:   d.Directory.RemovedSessionIDs,
				RemovedWorkspaceIds: d.Directory.RemovedWorkspaceIDs,
			}
			for _, s := range d.Directory.UpsertedSessions {
				dp.UpsertedSessions = append(dp.UpsertedSessions, toProtoSessionRow(s))
			}
			for _, w := range d.Directory.UpsertedWorkspaces {
				dp.UpsertedWorkspaces = append(dp.UpsertedWorkspaces, toProtoWorkspaceRow(w))
			}
			out.Body = &conduitv3.HostDelta_Directory{Directory: dp}
		}
	case model.HostDeltaAccounts:
		if d.Accounts != nil {
			ap := &conduitv3.AccountsPatch{RemovedAccountIds: d.Accounts.RemovedAccountIDs}
			for _, a := range d.Accounts.UpsertedAccounts {
				ap.UpsertedAccounts = append(ap.UpsertedAccounts, toProtoAccountRow(a))
			}
			out.Body = &conduitv3.HostDelta_Accounts{Accounts: ap}
		}
	case model.HostDeltaAgents:
		if d.Agents != nil {
			ap := &conduitv3.AgentsPatch{}
			for _, a := range d.Agents.UpsertedAgents {
				ap.UpsertedAgents = append(ap.UpsertedAgents, toProtoAgentRow(a))
			}
			out.Body = &conduitv3.HostDelta_Agents{Agents: ap}
		}
	case model.HostDeltaSummary:
		if d.Summary != nil {
			out.Body = &conduitv3.HostDelta_Summary{Summary: toProtoHostSummary(*d.Summary)}
		}
	case model.HostDeltaNotification:
		if d.Notification != nil {
			out.Body = &conduitv3.HostDelta_Notification{Notification: toProtoNotification(*d.Notification)}
		}
	case model.HostDeltaNotificationAcked:
		if d.NotificationAcked != nil {
			out.Body = &conduitv3.HostDelta_NotificationAcked{
				NotificationAcked: &conduitv3.NotificationAckedEvent{
					NotifId:            d.NotificationAcked.NotifID,
					SessionId:          d.NotificationAcked.SessionID,
					AckedAllForSession: d.NotificationAcked.AckedAllForSession,
					AckedByDeviceId:    d.NotificationAcked.AckedByDeviceID,
					AckedAtMs:          d.NotificationAcked.AckedAtMs,
				},
			}
		}
	case model.HostDeltaAccountLogin:
		if d.AccountLogin != nil {
			out.Body = &conduitv3.HostDelta_AccountLoginUpdated{
				AccountLoginUpdated: &conduitv3.AccountLoginUpdatedEvent{Challenge: toProtoLoginChallenge(*d.AccountLogin)},
			}
		}
	case model.HostDeltaSubagentGraph:
		if d.SubagentGraph != nil {
			out.Body = &conduitv3.HostDelta_SubagentGraph{
				SubagentGraph: &conduitv3.SubagentGraphUpdatedEvent{Graph: toProtoSubagentGraph(d.SubagentGraph)},
			}
		}
	case model.HostDeltaAutomation:
		if d.Automation != nil {
			out.Body = &conduitv3.HostDelta_Automation{
				Automation: &conduitv3.AutomationUpdatedEvent{Job: toProtoAutomation(*d.Automation)},
			}
		}
	case model.HostDeltaApproval:
		if d.Approval != nil {
			out.Body = &conduitv3.HostDelta_Approval{
				Approval: &conduitv3.ApprovalUpdatedEvent{
					Approval:            toProtoApproval(d.Approval.Approval),
					SessionPendingCount: d.Approval.SessionPendingCount,
					HostPendingCount:    d.Approval.HostPendingCount,
				},
			}
		}
	case model.HostDeltaResync:
		if d.Resync != nil {
			out.Body = &conduitv3.HostDelta_Resync{
				Resync: &conduitv3.ResyncRequired{
					HostEpoch:  d.Resync.HostEpoch,
					CurrentRev: d.Resync.CurrentRev,
					Reason:     d.Resync.Reason,
				},
			}
		}
	}
	return out
}

func toProtoControlCatalog(c *model.ControlCatalog) *conduitv3.ControlCatalog {
	if c == nil {
		return nil
	}
	out := &conduitv3.ControlCatalog{
		AgentId:             c.AgentID,
		SessionId:           c.SessionID,
		AccountId:           c.AccountID,
		Revision:            c.Revision,
		NotModified:         c.NotModified,
		ModelScope:          conduitv3.ControlScope(c.ModelScope),
		ModelReadOnlyReason: c.ModelReadOnlyReason,
		SlashCommandScope:   conduitv3.ControlScope(c.SlashCommandScope),
		ContextUsage:        toProtoContextUsage(c.ContextUsage),
		QuotaWindows:        toProtoQuotaWindows(c.QuotaWindows),
	}
	for _, m := range c.Models {
		md := &conduitv3.ModelDescriptor{
			ModelId:                m.ModelID,
			DisplayName:            m.DisplayName,
			Description:            m.Description,
			IsDefault:              m.IsDefault,
			Available:              m.Available,
			DefaultReasoningEffort: m.DefaultReasoningEffort,
		}
		for _, r := range m.ReasoningEfforts {
			md.ReasoningEfforts = append(md.ReasoningEfforts, &conduitv3.ReasoningEffortOption{
				Id: r.ID, Label: r.Label, Description: r.Description,
			})
		}
		out.Models = append(out.Models, md)
	}
	for _, sc := range c.SlashCommands {
		out.SlashCommands = append(out.SlashCommands, &conduitv3.SlashCommand{
			Name:                 sc.Name,
			Description:          sc.Description,
			UsageHint:            sc.UsageHint,
			ExecutionMode:        conduitv3.SlashCommandExecutionMode(sc.ExecutionMode),
			Behavior:             conduitv3.SlashCommandBehavior(sc.Behavior),
			Source:               conduitv3.SlashCommandSource(sc.Source),
			RequiresConfirmation: sc.RequiresConfirmation,
			Available:            sc.Available,
		})
	}
	for _, sd := range c.Settings {
		psd := &conduitv3.SettingDescriptor{
			Key:            sd.Key,
			Label:          sd.Label,
			Description:    sd.Description,
			Category:       conduitv3.SettingCategory(sd.Category),
			Scope:          conduitv3.ControlScope(sd.Scope),
			ReadOnlyReason: sd.ReadOnlyReason,
			DefaultValue:   sd.DefaultValue,
			Icon:           conduitv3.SettingIcon(sd.Icon),
		}
		for _, opt := range sd.Options {
			psd.Options = append(psd.Options, &conduitv3.SettingOption{
				Value:                opt.Value,
				Label:                opt.Label,
				Description:          opt.Description,
				RiskLevel:            conduitv3.RiskLevel(opt.RiskLevel),
				RequiresConfirmation: opt.RequiresConfirmation,
				Icon:                 conduitv3.SettingIcon(opt.Icon),
			})
		}
		out.Settings = append(out.Settings, psd)
	}
	return out
}

func toProtoUsageReport(r *model.UsageStatsReport) *conduitv3.UsageStatsReport {
	if r == nil {
		return nil
	}
	out := &conduitv3.UsageStatsReport{
		Range:           r.Range,
		AgentIdFilter:   r.AgentIDFilter,
		AccountIdFilter: r.AccountIDFilter,
		TotalTokens:     r.TotalTokens,
		InputTokens:     r.InputTokens,
		CacheReadTokens: r.CacheReadTokens,
		OutputTokens:    r.OutputTokens,
		Calls:           r.Calls,
		CacheHitRate:    r.CacheHitRate,
		AvailableAgents: r.AvailableAgents,
		GeneratedAtMs:   r.GeneratedAtMs,
	}
	for _, a := range r.AvailableAccounts {
		out.AvailableAccounts = append(out.AvailableAccounts, &conduitv3.AccountUsageSummary{
			AccountId:       a.AccountID,
			AgentId:         a.AgentID,
			Label:           a.Label,
			TotalTokens:     a.TotalTokens,
			InputTokens:     a.InputTokens,
			CacheReadTokens: a.CacheReadTokens,
			OutputTokens:    a.OutputTokens,
			Calls:           a.Calls,
			CacheHitRate:    a.CacheHitRate,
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
			AccountId:       m.AccountID,
		})
	}
	for _, s := range r.TopSessions {
		out.TopSessions = append(out.TopSessions, &conduitv3.SessionUsageSummary{
			SessionId:   s.SessionID,
			AgentId:     s.AgentID,
			AccountId:   s.AccountID,
			Title:       s.Title,
			ModelLabel:  s.ModelLabel,
			TotalTokens: s.TotalTokens,
			Calls:       s.Calls,
			UpdatedAtMs: s.UpdatedAtMs,
		})
	}
	return out
}
