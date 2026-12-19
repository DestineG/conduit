package api

import (
	"context"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	"github.com/conduit-dev/conduit/gateway/internal/account"
	conduitv3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (b *commandAttempt) serviceCommand(ctx context.Context, conn *access.Conn, cmd *conduitv3.Command) *conduitv3.CommandResult {
	switch req := cmd.Body.(type) {
	// --- 24..31 Account Pool & Switching Intents ---
	case *conduitv3.Command_AddAccount:
		r := req.AddAccount
		acc, err := b.kernel.Accounts().AddAccount(ctx, account.AddAccountParams{
			AgentID:      r.AgentId,
			Label:        r.Label,
			Kind:         model.AccountKind(r.Kind),
			APIKey:       r.ApiKey,
			BaseURL:      r.BaseUrl,
			SetAsDefault: r.SetAsDefault,
			BadgeColor:   r.BadgeColor,
		})
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		rev := b.CurrentHostRev()
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body:       &conduitv3.CommandResult_AddAccount{AddAccount: &conduitv3.AddAccountResponse{Account: toProtoAccountRow(*acc), AppliedRev: rev}},
		}

	case *conduitv3.Command_UpdateAccount:
		r := req.UpdateAccount
		acc, err := b.kernel.Accounts().UpdateAccount(ctx, account.UpdateAccountParams{
			AccountID:  r.AccountId,
			Label:      r.Label,
			APIKey:     r.ApiKey,
			BaseURL:    r.BaseUrl,
			Disabled:   r.Disabled,
			BadgeColor: r.BadgeColor,
		})
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		rev := b.CurrentHostRev()
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body:       &conduitv3.CommandResult_UpdateAccount{UpdateAccount: &conduitv3.UpdateAccountResponse{Account: toProtoAccountRow(*acc), AppliedRev: rev}},
		}

	case *conduitv3.Command_RemoveAccount:
		r := req.RemoveAccount
		if err := b.kernel.Accounts().RemoveAccount(ctx, r.AccountId, r.PurgeHomeDir); err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		rev := b.CurrentHostRev()
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body:       &conduitv3.CommandResult_RemoveAccount{RemoveAccount: &conduitv3.RemoveAccountResponse{AccountId: r.AccountId, Removed: true, AppliedRev: rev}},
		}

	case *conduitv3.Command_StartAccountLogin:
		r := req.StartAccountLogin
		ch, err := b.kernel.Accounts().StartLogin(ctx, r.AccountId, model.AccountLoginMethod(r.Method), r.ApiKey)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:   true,
			Body: &conduitv3.CommandResult_StartAccountLogin{StartAccountLogin: &conduitv3.StartAccountLoginResponse{Challenge: toProtoLoginChallenge(ch)}},
		}

	case *conduitv3.Command_CancelAccountLogin:
		r := req.CancelAccountLogin
		ok := b.kernel.Accounts().CancelLogin(ctx, r.AccountId, r.LoginId)
		return &conduitv3.CommandResult{
			Ok:   true,
			Body: &conduitv3.CommandResult_CancelAccountLogin{CancelAccountLogin: &conduitv3.CancelAccountLoginResponse{Cancelled: ok}},
		}

	case *conduitv3.Command_SetAgentDefaultAccount:
		r := req.SetAgentDefaultAccount
		ag, err := b.kernel.Accounts().SetDefaultAccount(r.AgentId, r.AccountId, r.AutoFailover)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		rev := b.kernel.Projection().SetAgent(*ag)
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body:       &conduitv3.CommandResult_SetAgentDefaultAccount{SetAgentDefaultAccount: &conduitv3.SetAgentDefaultAccountResponse{Agent: toProtoAgentRow(*ag), AppliedRev: rev}},
		}

	case *conduitv3.Command_SwitchSessionAccount:
		r := req.SwitchSessionAccount
		sw, err := b.kernel.SwitchSessionAccount(ctx, r.SessionId, r.TargetAccountId, model.SwitchAccountMode(r.Mode), r.AutoResumeQueue, r.AutoContinueAfterInterrupt)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: sw.AppliedRev,
			Body: &conduitv3.CommandResult_SwitchSessionAccount{
				SwitchSessionAccount: &conduitv3.SwitchSessionAccountResponse{
					ResolvedMode:      conduitv3.AccountSwitchMode(sw.ResolvedMode),
					EffectiveNextTurn: sw.EffectiveNextTurn,
					Detail:            toProtoSessionDetail(sw.Detail),
					Notice:            sw.Notice,
					AppliedRev:        sw.AppliedRev,
				},
			},
		}

	case *conduitv3.Command_RefreshAccountQuota:
		acc, err := b.kernel.Accounts().RefreshQuota(ctx, req.RefreshAccountQuota.AccountId)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		rev := b.CurrentHostRev()
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body:       &conduitv3.CommandResult_RefreshAccountQuota{RefreshAccountQuota: &conduitv3.RefreshAccountQuotaResponse{Account: toProtoAccountRow(*acc), AppliedRev: rev}},
		}

	// --- 32..41 Analytics, Automations, Collaboration & VFS Intents ---
	case *conduitv3.Command_GetUsageStats:
		r := req.GetUsageStats
		rep, err := b.kernel.Accounts().Ledger().BuildReport(r.Range, r.AgentIdFilter, r.AccountIdFilter)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:   true,
			Body: &conduitv3.CommandResult_GetUsageStats{GetUsageStats: &conduitv3.GetUsageStatsResponse{Report: toProtoUsageReport(rep)}},
		}

	case *conduitv3.Command_ListAutomations:
		jobs, err := b.kernel.ListAutomations(ctx, req.ListAutomations.AgentIdFilter)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		out := make([]*conduitv3.AutomationJob, 0, len(jobs))
		for _, j := range jobs {
			out = append(out, toProtoAutomation(j))
		}
		return &conduitv3.CommandResult{
			Ok:   true,
			Body: &conduitv3.CommandResult_ListAutomations{ListAutomations: &conduitv3.ListAutomationsResponse{Jobs: out}},
		}

	case *conduitv3.Command_TriggerAutomation:
		r := req.TriggerAutomation
		sid, err := b.kernel.TriggerAutomation(ctx, r.AgentId, r.AutomationId)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:   true,
			Body: &conduitv3.CommandResult_TriggerAutomation{TriggerAutomation: &conduitv3.TriggerAutomationResponse{AutomationId: r.AutomationId, SessionId: sid}},
		}

	case *conduitv3.Command_GetSubagentGraph:
		r := req.GetSubagentGraph
		g, err := b.kernel.GetSubagentGraph(ctx, r.SessionId, int(r.BoardLimit))
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:   true,
			Body: &conduitv3.CommandResult_GetSubagentGraph{GetSubagentGraph: &conduitv3.GetSubagentGraphResponse{Graph: toProtoSubagentGraph(g)}},
		}

	case *conduitv3.Command_PrepareFileAccess:
		r := req.PrepareFileAccess
		pf, err := b.kernel.PrepareFileAccess(ctx, r.SessionId, r.Path)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok: true,
			Body: &conduitv3.CommandResult_PrepareFileAccess{
				PrepareFileAccess: &conduitv3.PrepareFileAccessResponse{
					Name: pf.Name, ResolvedPath: pf.ResolvedPath, SizeBytes: pf.SizeBytes,
					MimeType: pf.MimeType, IsText: pf.IsText, IsImage: pf.IsImage,
					CanPreview: pf.CanPreview, BlobId: pf.BlobID, PreviewText: pf.PreviewText,
				},
			},
		}

	case *conduitv3.Command_ReadFileChunk:
		r := req.ReadFileChunk
		ch, err := b.kernel.ReadFileChunk(ctx, r.SessionId, r.Path, r.Offset, readLimit(conn, r.MaxBytes))
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok: true,
			Body: &conduitv3.CommandResult_ReadFileChunk{
				ReadFileChunk: &conduitv3.ReadFileChunkResponse{
					ResolvedPath: ch.ResolvedPath, MimeType: ch.MimeType, Data: ch.Data,
					TotalSize: ch.TotalSize, NextOffset: ch.NextOffset, Eof: ch.EOF,
				},
			},
		}

	case *conduitv3.Command_GetImageThumbnail:
		r := req.GetImageThumbnail
		mt, data, w, h, fb, err := b.kernel.GetImageThumbnail(ctx, r.SessionId, r.Path, int(r.MaxDim))
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok: true,
			Body: &conduitv3.CommandResult_GetImageThumbnail{
				GetImageThumbnail: &conduitv3.GetImageThumbnailResponse{
					MimeType: mt, ThumbnailData: data, Width: int32(w), Height: int32(h), FallbackBlobId: fb,
				},
			},
		}

	case *conduitv3.Command_FetchBlob:
		r := req.FetchBlob
		mt, data, tot, next, eof, err := b.kernel.VFS().FetchBlob(r.SessionId, r.BlobId, r.Offset, readLimit(conn, r.MaxBytes))
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok: true,
			Body: &conduitv3.CommandResult_FetchBlob{
				FetchBlob: &conduitv3.FetchBlobResponse{
					BlobId: r.BlobId, MimeType: mt, Data: data, TotalSize: tot, NextOffset: next, Eof: eof,
				},
			},
		}

	case *conduitv3.Command_UploadBlobChunk:
		r := req.UploadBlobChunk
		var device string
		if conn != nil {
			device = conn.DeviceID()
		}
		res, err := b.kernel.UploadForDevice(device, r.UploadId, r.SessionId, r.Filename, r.MimeType, r.TotalSizeBytes, r.Offset, r.Data, r.IsLast)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		var att *conduitv3.AttachmentRef
		if res.Attachment != nil {
			att = &conduitv3.AttachmentRef{
				BlobId: res.Attachment.BlobID, Filename: res.Attachment.Filename, MimeType: res.Attachment.MimeType,
				SizeBytes: res.Attachment.SizeBytes, Sha256Hex: res.Attachment.SHA256Hex,
				FilePath: res.Attachment.FilePath, IsImage: res.Attachment.IsImage,
			}
		}
		return &conduitv3.CommandResult{
			Ok: true,
			Body: &conduitv3.CommandResult_UploadBlobChunk{
				UploadBlobChunk: &conduitv3.UploadBlobChunkResponse{
					UploadId: res.UploadID, ReceivedBytes: res.ReceivedBytes, Completed: res.Completed,
					BlobId: res.BlobID, Sha256Hex: res.SHA256Hex, MimeType: res.MimeType,
					SizeBytes: res.SizeBytes, Attachment: att,
				},
			},
		}

	case *conduitv3.Command_InvokeExtension:
		return errResult(cmd.CmdId, model.NewError(model.ErrorCodeUnsupported, "extension not supported"))

	default:
		return errResult(cmd.CmdId, model.NewError(model.ErrorCodeInvalidArgument, "unknown command body"))
	}
}

func readLimit(conn *access.Conn, requested uint32) uint32 {
	source := access.SourceLAN
	if conn != nil {
		source = conn.Source()
	}
	return chunkLimit(source, requested)
}

func chunkLimit(source access.ConnSource, requested uint32) uint32 {
	var limit uint32 = access.LANChunkLimit
	if source == access.SourceRelay {
		limit = access.RelayChunkLimit
	}
	if requested == 0 || requested > limit {
		return limit
	}
	return requested
}
