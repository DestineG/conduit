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
		InteractiveApproval:        conduitv3.ApprovalCapability(c.InteractiveApproval),
		ApprovalArgOverwrite:       c.ApprovalArgOverwrite,
		StreamingGranularity:       conduitv3.StreamingGranularity(c.StreamingGranularity),
		StructuredDiff:             c.StructuredDiff,
		SubagentGraph:              c.SubagentGraph,
		Artifacts:                  c.Artifacts,
		Interrupt:                  conduitv3.InterruptCapability(c.Interrupt),
		Steer:                      c.Steer,
		SendMessage:                c.SendMessage,
		CreateSession:              c.CreateSession,
		AttachExistingDesktopSession: c.AttachExistingDesktop,
		RawTerminal:                c.RawTerminal,
		HistoryPagination:          c.HistoryPagination,
		MessageQueue:               c.MessageQueue,
		FileAccess:                 c.FileAccess,
		Automations:                c.Automations,
		CanRenameSession:           c.CanRenameSession,
		CanPinSession:              c.CanPinSession,
		CanArchiveSession:          c.CanArchiveSession,
		CanDeleteSession:           c.CanDeleteSession,
		ModelScope:                 conduitv3.ControlScope(c.ModelScope),
		SlashCommandScope:          conduitv3.ControlScope(c.SlashCommandScope),
		PermissionScope:            conduitv3.ControlScope(c.PermissionScope),
		SupportedAttachments:       c.SupportedAttachments,
		AccountSwitchMode:          conduitv3.AccountSwitchMode(c.AccountSwitchMode),
		DeviceCodeLogin:            c.DeviceCodeLogin,
		ApiKeyProfile:              c.APIKeyProfile,
		OauthHomeProfile:           c.OAuthHomeProfile,
		VendorExtensions:           c.VendorExtensions,
		InteractiveInput:           conduitv3.InputCapability(c.InteractiveInput),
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
		Tags:                    d.Tags,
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

func toProtoItem(it model.Item) *conduitv3.Item {
	out := &conduitv3.Item{
		ItemId:      it.ItemID,
		TurnId:      it.TurnID,
		StepId:      it.StepID,
		Kind:        conduitv3.ItemKind(it.Kind),
		Status:      conduitv3.ItemStatus(it.Status),
		Text:        it.Text,
		StartedAtMs: it.StartedAtMs,
		UpdatedAtMs: it.UpdatedAtMs,
		LastSeq:     it.LastSeq,
		Attachments: toProtoAttachments(it.Attachments),
	}
	if it.ToolCall != nil {
		out.ToolCall = &conduitv3.ToolCallData{
			ToolCallId:    it.ToolCall.ToolCallID,
			ToolName:      it.ToolCall.ToolName,
			ArgsJson:      it.ToolCall.ArgsJSON,
			ResultPreview: it.ToolCall.ResultPreview,
			ResultBlobId:  it.ToolCall.ResultBlobID,
			Truncated:     it.ToolCall.Truncated,
			ErrorMessage:  it.ToolCall.ErrorMessage,
			DurationMs:    it.ToolCall.DurationMs,
		}
	}
	if it.FileDiff != nil {
		out.FileDiff = &conduitv3.FileDiffData{
			FilePath:    it.FileDiff.FilePath,
			ChangeType:  conduitv3.FileChangeType(it.FileDiff.ChangeType),
			OldPath:     it.FileDiff.OldPath,
			UnifiedDiff: it.FileDiff.UnifiedDiff,
			Additions:   it.FileDiff.Additions,
			Deletions:   it.FileDiff.Deletions,
			Truncated:   it.FileDiff.Truncated,
			FullBlobId:  it.FileDiff.FullBlobID,
		}
	}
	if it.Terminal != nil {
		out.Terminal = &conduitv3.TerminalOutputData{
			CommandLine: it.Terminal.CommandLine,
			Cwd:         it.Terminal.Cwd,
			ExitCode:    it.Terminal.ExitCode,
			ChunkText:   it.Terminal.ChunkText,
			IsAnsi:      it.Terminal.IsANSI,
			Truncated:   it.Terminal.Truncated,
			FullBlobId:  it.Terminal.FullBlobID,
		}
	}
	if it.Artifact != nil {
		out.Artifact = &conduitv3.ArtifactData{
			ArtifactId:        it.Artifact.ArtifactID,
			Title:             it.Artifact.Title,
			MimeType:          it.Artifact.MimeType,
			RelativePath:      it.Artifact.RelativePath,
			PreviewText:       it.Artifact.PreviewText,
			BlobId:            it.Artifact.BlobID,
			SizeBytes:         it.Artifact.SizeBytes,
			RenderedSvgBlobId: it.Artifact.RenderedSVGBlobID,
		}
	}
	if it.Subagent != nil {
		out.Subagent = &conduitv3.SubagentSpawnData{
			ChildSessionId: it.Subagent.ChildSessionID,
			ChildAgentId:   it.Subagent.ChildAgentID,
			RoleName:       it.Subagent.RoleName,
			TaskSummary:    it.Subagent.TaskSummary,
			ChildPhase:     conduitv3.SessionPhase(it.Subagent.ChildPhase),
		}
	}
	if it.RetryInfo != nil {
		out.RetryInfo = &conduitv3.StepRetryInfo{
			RetryingAttempt:   it.RetryInfo.RetryingAttempt,
			MaxAttempts:       it.RetryInfo.MaxAttempts,
			RecoveredAttempts: it.RetryInfo.RecoveredAttempts,
			LastError:         it.RetryInfo.LastError,
			IsRetrying:        it.RetryInfo.IsRetrying,
		}
	}
	if it.AccountSwitched != nil {
		out.AccountSwitched = &conduitv3.AccountSwitchedInfo{
			FromAccountId:  it.AccountSwitched.FromAccountID,
			FromLabel:      it.AccountSwitched.FromLabel,
			ToAccountId:    it.AccountSwitched.ToAccountID,
			ToLabel:        it.AccountSwitched.ToLabel,
			Mode:           conduitv3.AccountSwitchMode(it.AccountSwitched.Mode),
			PortAttempted:  it.AccountSwitched.PortAttempted,
			PortResult:     it.AccountSwitched.PortResult,
			HandoffSummary: it.AccountSwitched.HandoffSummary,
		}
	}
	return out
}

func toProtoApproval(a model.Approval) *conduitv3.Approval {
	acts := make([]conduitv3.ApprovalAction, 0, len(a.AllowedActions))
	for _, act := range a.AllowedActions {
		acts = append(acts, conduitv3.ApprovalAction(act))
	}
	return &conduitv3.Approval{
		ApprovalId:        a.ApprovalID,
		SessionId:         a.SessionID,
		RequestSeq:        a.RequestSeq,
		TurnId:            a.TurnID,
		ToolCallId:        a.ToolCallID,
		ToolName:          a.ToolName,
		Kind:              conduitv3.ApprovalKind(a.Kind),
		RiskLevel:         conduitv3.RiskLevel(a.RiskLevel),
		Title:             a.Title,
		Summary:           a.Summary,
		CommandLine:       a.CommandLine,
		FilePath:          a.FilePath,
		DetailJson:        a.DetailJSON,
		AllowedActions:    acts,
		State:             conduitv3.ApprovalState(a.State),
		Version:           a.Version,
		CreatedAtMs:       a.CreatedAtMs,
		ExpiresAtMs:       a.ExpiresAtMs,
		ResolvedAtMs:      a.ResolvedAtMs,
		ResolvedBy:        a.ResolvedBy,
		ResolutionReason:  a.ResolutionReason,
		OverwriteArgsJson: a.OverwriteArgsJSON,
	}
}

func toProtoSubagentGraph(g *model.SubagentGraph) *conduitv3.SubagentGraph {
	if g == nil {
		return nil
	}
	out := &conduitv3.SubagentGraph{
		ParentSessionId: g.ParentSessionID,
		Title:           g.Title,
		GoalTitle:       g.GoalTitle,
		GoalLine:        g.GoalLine,
		UpdatedAtMs:     g.UpdatedAtMs,
	}
	for _, n := range g.Nodes {
		out.Nodes = append(out.Nodes, &conduitv3.SubagentNode{
			SessionId:     n.SessionID,
			Name:          n.Name,
			Role:          n.Role,
			Model:         n.Model,
			Status:        conduitv3.SubagentStatus(n.Status),
			TaskSummary:   n.TaskSummary,
			UpdatedAtMs:   n.UpdatedAtMs,
			IsCoordinator: n.IsCoordinator,
		})
	}
	for _, t := range g.Threads {
		out.Threads = append(out.Threads, &conduitv3.SubagentThread{
			Id:          t.ID,
			Title:       t.Title,
			Goal:        t.Goal,
			MemberNames: t.MemberNames,
		})
	}
	for _, m := range g.BoardMessages {
		out.BoardMessages = append(out.BoardMessages, &conduitv3.SwarmBoardMessage{
			Seq:         m.Seq,
			Sender:      m.Sender,
			Text:        m.Text,
			TimestampMs: m.TimestampMs,
			Kind:        m.Kind,
		})
	}
	return out
}

func toProtoSessionEvent(ev model.SessionEvent) *conduitv3.SessionEvent {
	out := &conduitv3.SessionEvent{
		SchemaVersion: ev.SchemaVersion,
		SessionId:     ev.SessionID,
		Seq:           ev.Seq,
		TsMs:          ev.TsMs,
		TurnId:        ev.TurnID,
		StepId:        ev.StepID,
		ItemId:        ev.ItemID,
	}
	switch ev.Kind {
	case model.EventTurnStarted:
		if ev.TurnStarted != nil {
			out.Payload = &conduitv3.SessionEvent_TurnStarted{
				TurnStarted: &conduitv3.TurnStartedEvent{
					TurnId:        ev.TurnStarted.TurnID,
					AccountId:     ev.TurnStarted.AccountID,
					PromptPreview: ev.TurnStarted.PromptPreview,
				},
			}
		}
	case model.EventTurnCompleted:
		if ev.TurnCompleted != nil {
			tc := &conduitv3.TurnCompletedEvent{
				TurnId:       ev.TurnCompleted.TurnID,
				Outcome:      ev.TurnCompleted.Outcome,
				ErrorClass:   ev.TurnCompleted.ErrorClass,
				ErrorMessage: ev.TurnCompleted.ErrorMessage,
			}
			if ev.TurnCompleted.Usage != nil {
				tc.Usage = &conduitv3.UsageMetrics{
					InputTokens:       ev.TurnCompleted.Usage.InputTokens,
					OutputTokens:      ev.TurnCompleted.Usage.OutputTokens,
					CachedInputTokens: ev.TurnCompleted.Usage.CachedInputTokens,
					ReasoningTokens:   ev.TurnCompleted.Usage.ReasoningTokens,
				}
			}
			out.Payload = &conduitv3.SessionEvent_TurnCompleted{TurnCompleted: tc}
		}
	case model.EventItemUpsert:
		if ev.ItemUpsert != nil {
			out.Payload = &conduitv3.SessionEvent_ItemUpsert{
				ItemUpsert: &conduitv3.ItemUpsertEvent{Item: toProtoItem(*ev.ItemUpsert)},
			}
		}
	case model.EventItemDelta:
		if ev.ItemDelta != nil {
			out.Payload = &conduitv3.SessionEvent_ItemDelta{
				ItemDelta: &conduitv3.ItemDeltaEvent{
					ItemId:        ev.ItemDelta.ItemID,
					Kind:          conduitv3.ItemKind(ev.ItemDelta.Kind),
					TextDelta:     ev.ItemDelta.TextDelta,
					TerminalChunk: ev.ItemDelta.TerminalChunk,
					ChunkIndex:    ev.ItemDelta.ChunkIndex,
					IsBatched:     ev.ItemDelta.IsBatched,
				},
			}
		}
	case model.EventApprovalRequested:
		if ev.ApprovalRequested != nil {
			out.Payload = &conduitv3.SessionEvent_ApprovalRequested{
				ApprovalRequested: &conduitv3.ApprovalRequestedEvent{Approval: toProtoApproval(*ev.ApprovalRequested)},
			}
		}
	case model.EventApprovalResolved:
		if ev.ApprovalResolved != nil {
			out.Payload = &conduitv3.SessionEvent_ApprovalResolved{
				ApprovalResolved: &conduitv3.ApprovalResolvedEvent{Approval: toProtoApproval(*ev.ApprovalResolved)},
			}
		}
	case model.EventDetailPatch:
		if ev.DetailPatch != nil {
			dp := &conduitv3.SessionDetailPatch{
				PendingAccountSwitchCleared: ev.DetailPatch.PendingAccountSwitchCleared,
				Runs:                        toProtoRuns(ev.DetailPatch.Runs),
				ReplaceRuns:                 ev.DetailPatch.ReplaceRuns,
				ActiveAccountId:             ev.DetailPatch.ActiveAccountID,
				ContextUsage:                toProtoContextUsage(ev.DetailPatch.ContextUsage),
				SubagentGraph:               toProtoSubagentGraph(ev.DetailPatch.SubagentGraph),
			}
			if ev.DetailPatch.Detail != nil {
				dp.Detail = toProtoSessionDetail(*ev.DetailPatch.Detail)
			}
			if ev.DetailPatch.Queue != nil {
				dp.Queue = toProtoQueueState(*ev.DetailPatch.Queue)
			}
			if ev.DetailPatch.Draft != nil {
				dp.Draft = toProtoDraft(*ev.DetailPatch.Draft)
			}
			if ev.DetailPatch.Config != nil {
				dp.Config = toProtoSessionConfig(*ev.DetailPatch.Config)
			}
			if ev.DetailPatch.PendingAccountSwitch != nil {
				dp.PendingAccountSwitch = &conduitv3.PendingAccountSwitch{
					TargetAccountId:    ev.DetailPatch.PendingAccountSwitch.TargetAccountID,
					TargetAccountLabel: ev.DetailPatch.PendingAccountSwitch.TargetAccountLabel,
					Mode:               conduitv3.SwitchAccountMode(ev.DetailPatch.PendingAccountSwitch.Mode),
					RequestedAtMs:      ev.DetailPatch.PendingAccountSwitch.RequestedAtMs,
				}
			}
			if ev.DetailPatch.Capabilities != nil {
				dp.Capabilities = toProtoCaps(*ev.DetailPatch.Capabilities)
			}
			out.Payload = &conduitv3.SessionEvent_DetailPatch{DetailPatch: dp}
		}
	case model.EventExtension:
		if ev.Extension != nil {
			out.Payload = &conduitv3.SessionEvent_VendorExtension{
				VendorExtension: &conduitv3.ExtensionEvent{
					Namespace:        ev.Extension.Namespace,
					EventName:        ev.Extension.EventName,
					PayloadJson:      ev.Extension.PayloadJSON,
					FallbackMarkdown: ev.Extension.FallbackMarkdown,
				},
			}
		}
	}
	return out
}

func toProtoSessionSnapshot(s model.SessionSnapshot) *conduitv3.SessionSnapshot {
	items := make([]*conduitv3.Item, 0, len(s.Items))
	for _, it := range s.Items {
		items = append(items, toProtoItem(it))
	}
	aps := make([]*conduitv3.Approval, 0, len(s.PendingApprovals))
	for _, a := range s.PendingApprovals {
		aps = append(aps, toProtoApproval(a))
	}
	return &conduitv3.SessionSnapshot{
		Detail:           toProtoSessionDetail(s.Detail),
		SnapshotSeq:      s.SnapshotSeq,
		Items:            items,
		PendingApprovals: aps,
		Queue:            toProtoQueueState(s.Queue),
		Draft:            toProtoDraft(s.Draft),
		SubagentGraph:    toProtoSubagentGraph(s.SubagentGraph),
		GeneratedAtMs:    s.GeneratedAtMs,
	}
}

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
