package api

import (
	conduitv3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	conduitwirev1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func toProtoError(err error) *conduitwirev1.ProtocolError {
	if err == nil {
		return nil
	}
	if de, ok := err.(*model.DomainError); ok {
		return &conduitwirev1.ProtocolError{
			Code:       conduitwirev1.ErrorCode(de.Code),
			Message:    de.Message,
			Retryable:  de.Retryable,
			DetailJson: de.DetailJSON,
		}
	}
	return &conduitwirev1.ProtocolError{
		Code:    conduitwirev1.ErrorCode_ERROR_CODE_INTERNAL,
		Message: err.Error(),
	}
}

func toProtoCaps(c model.Capabilities) *conduitv3.Capabilities {
	return &conduitv3.Capabilities{
		InteractiveApproval:          conduitv3.ApprovalCapability(c.InteractiveApproval),
		ApprovalArgOverwrite:         c.ApprovalArgOverwrite,
		StreamingGranularity:         conduitv3.StreamingGranularity(c.StreamingGranularity),
		StructuredDiff:               c.StructuredDiff,
		SubagentGraph:                c.SubagentGraph,
		Artifacts:                    c.Artifacts,
		Interrupt:                    conduitv3.InterruptCapability(c.Interrupt),
		Steer:                        c.Steer,
		SendMessage:                  c.SendMessage,
		CreateSession:                c.CreateSession,
		AttachExistingDesktopSession: c.AttachExistingDesktop,
		RawTerminal:                  c.RawTerminal,
		HistoryPagination:            c.HistoryPagination,
		MessageQueue:                 c.MessageQueue,
		FileAccess:                   c.FileAccess,
		Automations:                  c.Automations,
		CanRenameSession:             c.CanRenameSession,
		CanPinSession:                c.CanPinSession,
		CanArchiveSession:            c.CanArchiveSession,
		CanDeleteSession:             c.CanDeleteSession,
		ModelScope:                   conduitv3.ControlScope(c.ModelScope),
		SlashCommandScope:            conduitv3.ControlScope(c.SlashCommandScope),
		PermissionScope:              conduitv3.ControlScope(c.PermissionScope),
		SupportedAttachments:         append([]string(nil), c.SupportedAttachments...),
		AccountSwitchMode:            conduitv3.AccountSwitchMode(c.AccountSwitchMode),
		DeviceCodeLogin:              c.DeviceCodeLogin,
		ApiKeyProfile:                c.APIKeyProfile,
		OauthHomeProfile:             c.OAuthHomeProfile,
		VendorExtensions:             append([]string(nil), c.VendorExtensions...),
		InteractiveInput:             conduitv3.InputCapability(c.InteractiveInput),
	}
}

func toProtoAgentRow(a model.AgentInfo) *conduitv3.AgentRow {
	return &conduitv3.AgentRow{
		AgentId:             a.AgentID,
		DisplayName:         a.DisplayName,
		Version:             a.Version,
		Available:           a.Available,
		UnavailableReason:   a.UnavailableReason,
		DefaultAccountId:    a.DefaultAccountID,
		AutoFailover:        a.AutoFailover,
		DefaultCapabilities: toProtoCaps(a.DefaultCapabilities),
	}
}

func toProtoWorkspaceRow(w model.Workspace) *conduitv3.WorkspaceRow {
	return &conduitv3.WorkspaceRow{
		WorkspaceId:    w.WorkspaceID,
		DisplayName:    w.DisplayName,
		RootDisplay:    w.RootDisplay,
		Kind:           conduitv3.WorkspaceKind(w.Kind),
		GitBranch:      w.GitBranch,
		SortKey:        w.SortKey,
		RunningCount:   w.RunningCount,
		AttentionCount: w.AttentionCount,
		SessionCount:   w.SessionCount,
		Hidden:         w.Hidden,
	}
}

func toProtoQuotaWindows(ws []model.QuotaWindow) []*conduitv3.QuotaWindow {
	out := make([]*conduitv3.QuotaWindow, 0, len(ws))
	for _, w := range ws {
		byM := make([]*conduitv3.ModelUsageBreakdown, 0, len(w.ByModel))
		for _, m := range w.ByModel {
			byM = append(byM, &conduitv3.ModelUsageBreakdown{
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
		out = append(out, &conduitv3.QuotaWindow{
			WindowId:         w.WindowID,
			Label:            w.Label,
			Source:           conduitv3.QuotaSource(w.Source),
			HasOfficialQuota: w.HasOfficialQuota,
			UsedPercent:      w.UsedPercent,
			RemainingPercent: w.RemainingPercent,
			ResetAtMs:        w.ResetAtMs,
			Calls:            w.Calls,
			InputTokens:      w.InputTokens,
			CacheReadTokens:  w.CacheReadTokens,
			OutputTokens:     w.OutputTokens,
			CacheHitRate:     w.CacheHitRate,
			ByModel:          byM,
			Note:             w.Note,
			AsOfMs:           w.AsOfMs,
			Stale:            w.Stale,
			GroupLabel:       w.GroupLabel,
			Disabled:         w.Disabled,
		})
	}
	return out
}

func fromProtoQuotaWindows(ws []*conduitv3.QuotaWindow) []model.QuotaWindow {
	out := make([]model.QuotaWindow, 0, len(ws))
	for _, w := range ws {
		var byModel []model.ModelUsageBreakdown
		for _, m := range w.GetByModel() {
			byModel = append(byModel, model.ModelUsageBreakdown{
				ModelID:         m.GetModelId(),
				DisplayLabel:    m.GetDisplayLabel(),
				Group:           m.GetGroup(),
				Calls:           m.GetCalls(),
				InputTokens:     m.GetInputTokens(),
				CacheReadTokens: m.GetCacheReadTokens(),
				OutputTokens:    m.GetOutputTokens(),
				CacheHitRate:    m.GetCacheHitRate(),
				AgentID:         m.GetAgentId(),
				AccountID:       m.GetAccountId(),
			})
		}
		out = append(out, model.QuotaWindow{
			WindowID:         w.GetWindowId(),
			Label:            w.GetLabel(),
			Source:           model.QuotaSource(w.GetSource()),
			HasOfficialQuota: w.GetHasOfficialQuota(),
			UsedPercent:      w.GetUsedPercent(),
			RemainingPercent: w.GetRemainingPercent(),
			ResetAtMs:        w.GetResetAtMs(),
			Calls:            w.GetCalls(),
			InputTokens:      w.GetInputTokens(),
			CacheReadTokens:  w.GetCacheReadTokens(),
			OutputTokens:     w.GetOutputTokens(),
			CacheHitRate:     w.GetCacheHitRate(),
			ByModel:          byModel,
			Note:             w.GetNote(),
			AsOfMs:           w.GetAsOfMs(),
			Stale:            w.GetStale(),
			GroupLabel:       w.GetGroupLabel(),
			Disabled:         w.GetDisabled(),
		})
	}
	return out
}

func toProtoAccountRow(a model.Account) *conduitv3.AccountRow {
	return &conduitv3.AccountRow{
		AccountId:     a.AccountID,
		AgentId:       a.AgentID,
		Label:         a.Label,
		Kind:          conduitv3.AccountKind(a.Kind),
		State:         conduitv3.AccountState(a.State),
		StateReason:   a.StateReason,
		Plan:          a.Plan,
		IdentityHint:  a.IdentityHint,
		IsDefault:     a.IsDefault,
		SwitchMode:    conduitv3.AccountSwitchMode(a.SwitchMode),
		BaseUrl:       a.BaseURL,
		BadgeColor:    a.BadgeColor,
		QuotaWindows:  toProtoQuotaWindows(a.QuotaWindows),
		AsOfMs:        a.AsOfMs,
		Stale:         a.Stale,
		RuntimeActive: a.RuntimeActive,
		CreatedAtMs:   a.CreatedAtMs,
		UpdatedAtMs:   a.UpdatedAtMs,
	}
}

func toProtoLoginChallenge(c model.AccountLoginChallenge) *conduitv3.AccountLoginChallenge {
	return &conduitv3.AccountLoginChallenge{
		LoginId:         c.LoginID,
		AccountId:       c.AccountID,
		Method:          conduitv3.AccountLoginMethod(c.Method),
		Status:          conduitv3.AccountLoginStatus(c.Status),
		UserCode:        c.UserCode,
		VerificationUrl: c.VerificationURL,
		ExpiresAtMs:     c.ExpiresAtMs,
		Message:         c.Message,
	}
}

func toProtoSwitchSuggestion(s *model.AccountSwitchSuggestion) *conduitv3.AccountSwitchSuggestion {
	if s == nil {
		return nil
	}
	return &conduitv3.AccountSwitchSuggestion{
		TargetAccountId:    s.TargetAccountID,
		TargetAccountLabel: s.TargetAccountLabel,
		Summary:            s.Summary,
		RemainingPercent:   s.RemainingPercent,
		AutoResumeQueue:    s.AutoResumeQueue,
	}
}

func toProtoSessionRow(r model.SessionRow) *conduitv3.SessionRow {
	return &conduitv3.SessionRow{
		SessionId:            r.SessionID,
		WorkspaceId:          r.WorkspaceID,
		WorkspaceName:        r.WorkspaceName,
		AgentId:              r.AgentID,
		AccountId:            r.AccountID,
		AccountLabel:         r.AccountLabel,
		Title:                r.Title,
		Phase:                conduitv3.SessionPhase(r.Phase),
		PhaseLabel:           r.PhaseLabel,
		PhaseSinceMs:         r.PhaseSinceMs,
		AttentionFlags:       uint32(r.AttentionFlags),
		AttentionSummary:     r.AttentionSummary,
		PendingApprovalCount: r.PendingApprovalCount,
		PendingInputCount:    r.PendingInputCount,
		QueueCount:           r.QueueCount,
		QueuePaused:          r.QueuePaused,
		ActiveChildren:       r.ActiveChildren,
		ActiveRuns:           r.ActiveRuns,
		ActiveModelLabel:     r.ActiveModelLabel,
		HasDraft:             r.HasDraft,
		Pinned:               r.Pinned,
		Starred:              r.Starred,
		Archived:             r.Archived,
		Kind:                 conduitv3.SessionKind(r.Kind),
		Origin:               conduitv3.SessionOrigin(r.Origin),
		ParentSessionId:      r.ParentSessionID,
		BranchCount:          r.BranchCount,
		Section:              conduitv3.DirectorySection(r.Section),
		VisibleInMain:        r.VisibleInMain,
		SortKey:              r.SortKey,
		CreatedAtMs:          r.CreatedAtMs,
		UpdatedAtMs:          r.UpdatedAtMs,
		PhaseReason:          r.PhaseReason,
		ActionMask:           r.ActionMask,
		ActionBlockReason:    r.ActionBlockReason,
	}
}

func toProtoSessionConfig(c model.SessionConfig) *conduitv3.SessionConfig {
	out := &conduitv3.SessionConfig{ConfigRev: c.ConfigRev}
	if c.Model != nil {
		out.Model = &conduitv3.ModelSelection{
			ModelId:         c.Model.ModelID,
			ReasoningEffort: c.Model.ReasoningEffort,
			DisplayLabel:    c.Model.DisplayLabel,
		}
	}
	for _, sv := range c.Settings {
		out.Settings = append(out.Settings, &conduitv3.SettingValue{
			Key:          sv.Key,
			Value:        sv.Value,
			DisplayLabel: sv.DisplayLabel,
			RiskLevel:    conduitv3.RiskLevel(sv.RiskLevel),
		})
	}
	return out
}

func fromProtoSessionConfig(c *conduitv3.SessionConfig) model.SessionConfig {
	if c == nil {
		return model.SessionConfig{}
	}
	out := model.SessionConfig{ConfigRev: c.ConfigRev}
	if c.Model != nil {
		out.Model = &model.ModelSelection{
			ModelID:         c.Model.ModelId,
			ReasoningEffort: c.Model.ReasoningEffort,
			DisplayLabel:    c.Model.DisplayLabel,
		}
	}
	for _, sv := range c.Settings {
		out.Settings = append(out.Settings, model.SettingValue{
			Key:          sv.Key,
			Value:        sv.Value,
			DisplayLabel: sv.DisplayLabel,
			RiskLevel:    model.RiskLevel(sv.RiskLevel),
		})
	}
	return out
}

func toProtoRuns(runs []model.RunInfo) []*conduitv3.RunInfo {
	out := make([]*conduitv3.RunInfo, 0, len(runs))
	for _, r := range runs {
		out = append(out, &conduitv3.RunInfo{
			RunId:          r.RunID,
			SessionId:      r.SessionID,
			Kind:           conduitv3.RunKind(r.Kind),
			State:          conduitv3.RunState(r.State),
			Label:          r.Label,
			ChildSessionId: r.ChildSessionID,
			OpenedAtMs:     r.OpenedAtMs,
			LastSeenAtMs:   r.LastSeenAtMs,
			ClosedAtMs:     r.ClosedAtMs,
		})
	}
	return out
}

func toProtoContextUsage(u *model.ContextUsage) *conduitv3.ContextUsageSnapshot {
	if u == nil {
		return nil
	}
	return &conduitv3.ContextUsageSnapshot{
		ContextWindowTokens:         u.ContextWindowTokens,
		UsedTokens:                  u.UsedTokens,
		RemainingTokens:             u.RemainingTokens,
		UsedPercent:                 u.UsedPercent,
		RemainingPercent:            u.RemainingPercent,
		InputTokens:                 u.InputTokens,
		CacheReadTokens:             u.CacheReadTokens,
		CacheWriteTokens:            u.CacheWriteTokens,
		OutputTokens:                u.OutputTokens,
		ReasoningTokens:             u.ReasoningTokens,
		ReasoningTokensAvailable:    u.ReasoningTokensAvailable,
		SessionTotalInputTokens:     u.SessionTotalInputTokens,
		SessionTotalCacheReadTokens: u.SessionTotalCacheReadTokens,
		SessionTotalOutputTokens:    u.SessionTotalOutputTokens,
		IsWindowEstimated:           u.IsWindowEstimated,
		ModelId:                     u.ModelID,
	}
}

func toProtoPendingInput(input model.PendingInput) *conduitv3.PendingInput {
	out := &conduitv3.PendingInput{
		RequestId:   input.RequestID,
		TurnId:      input.TurnID,
		Title:       input.Title,
		Summary:     input.Summary,
		ReplyMode:   conduitv3.InputReplyMode(input.ReplyMode),
		DesktopHint: input.DesktopHint,
		CreatedAtMs: input.CreatedAtMs,
		Incomplete:  input.Incomplete,
	}
	for _, q := range input.Questions {
		question := &conduitv3.InputQuestion{Id: q.ID, Prompt: q.Prompt, MultiSelect: q.MultiSelect}
		for _, o := range q.Options {
			question.Options = append(question.Options, &conduitv3.InputOption{Id: o.ID, Label: o.Label, Description: o.Description})
		}
		out.Questions = append(out.Questions, question)
	}
	return out
}

func toProtoSessionDetail(d model.SessionDetail) *conduitv3.SessionDetail {
	out := &conduitv3.SessionDetail{
		Row:          toProtoSessionRow(d.Row),
		NativeId:     d.NativeID,
		Capabilities: toProtoCaps(d.Capabilities),
		ReadonlyHint: d.ReadonlyHint,
		Config:       toProtoSessionConfig(d.Config),
		Runs:         toProtoRuns(d.Runs),
		History: &conduitv3.HistoryWindow{
			HasOlder:     d.History.HasOlder,
			OldestCursor: d.History.OldestCursor,
		},
		Collaboration: &conduitv3.CollaborationSummary{
			HasSubagentGraph: d.Collaboration.HasSubagentGraph,
			BranchCount:      d.Collaboration.BranchCount,
			ParentSessionId:  d.Collaboration.ParentSessionID,
			RootSessionId:    d.Collaboration.RootSessionID,
			ParentTitle:      d.Collaboration.ParentTitle,
		},
		Usage: &conduitv3.UsageMetrics{
			InputTokens:       d.Usage.InputTokens,
			OutputTokens:      d.Usage.OutputTokens,
			CachedInputTokens: d.Usage.CachedInputTokens,
			ReasoningTokens:   d.Usage.ReasoningTokens,
			EstimatedCostUsd:  d.Usage.EstimatedCostUSD,
		},
		ContextUsage:            toProtoContextUsage(d.ContextUsage),
		Tags:                    append([]string(nil), d.Tags...),
		AccountSwitchSuggestion: toProtoSwitchSuggestion(d.AccountSwitchSuggestion),
		HeadSeq:                 d.HeadSeq,
	}
	for _, input := range d.PendingInputs {
		out.PendingInputs = append(out.PendingInputs, toProtoPendingInput(input))
	}
	if d.PendingAccountSwitch != nil {
		out.PendingAccountSwitch = &conduitv3.PendingAccountSwitch{
			TargetAccountId:    d.PendingAccountSwitch.TargetAccountID,
			TargetAccountLabel: d.PendingAccountSwitch.TargetAccountLabel,
			Mode:               conduitv3.SwitchAccountMode(d.PendingAccountSwitch.Mode),
			RequestedAtMs:      d.PendingAccountSwitch.RequestedAtMs,
		}
	}
	return out
}

func toProtoAttachments(atts []model.AttachmentRef) []*conduitv3.AttachmentRef {
	out := make([]*conduitv3.AttachmentRef, 0, len(atts))
	for _, a := range atts {
		out = append(out, &conduitv3.AttachmentRef{
			BlobId:    a.BlobID,
			Filename:  a.Filename,
			MimeType:  a.MimeType,
			SizeBytes: a.SizeBytes,
			Sha256Hex: a.SHA256Hex,
			FilePath:  a.FilePath,
			IsImage:   a.IsImage,
		})
	}
	return out
}

func toProtoQueueState(q model.QueueState) *conduitv3.QueueState {
	items := make([]*conduitv3.QueueItem, 0, len(q.Items))
	for _, it := range q.Items {
		qi := &conduitv3.QueueItem{
			ItemId:          it.ItemID,
			SessionId:       it.SessionID,
			Position:        it.Position,
			Text:            it.Text,
			Attachments:     toProtoAttachments(it.Attachments),
			ConfigMode:      conduitv3.QueueConfigMode(it.ConfigMode),
			PinnedAccountId: it.PinnedAccountID,
			State:           conduitv3.QueueItemState(it.State),
			TurnId:          it.TurnID,
			CreatedByDevice: it.CreatedByDevice,
			CreatedAtMs:     it.CreatedAtMs,
			UpdatedAtMs:     it.UpdatedAtMs,
			FlushOnIdle:     it.FlushOnIdle,
		}
		if it.ConfigSnapshot != nil {
			qi.ConfigSnapshot = toProtoSessionConfig(*it.ConfigSnapshot)
		}
		items = append(items, qi)
	}
	return &conduitv3.QueueState{
		SessionId:    q.SessionID,
		Items:        items,
		Paused:       q.Paused,
		PausedReason: q.PausedReason,
		Version:      q.Version,
	}
}

func toProtoDraft(d model.SessionDraft) *conduitv3.SessionDraft {
	return &conduitv3.SessionDraft{
		SessionId:       d.SessionID,
		Text:            d.Text,
		Attachments:     toProtoAttachments(d.Attachments),
		Rev:             d.Rev,
		UpdatedByDevice: d.UpdatedByDevice,
		UpdatedAtMs:     d.UpdatedAtMs,
	}
}
