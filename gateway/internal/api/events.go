package api

import (
	conduitv3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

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
