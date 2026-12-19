package api

import (
	"context"
	"crypto/rand"
	"sort"
	"strconv"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	conduitv3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	"github.com/conduit-dev/conduit/gateway/internal/kernel"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"google.golang.org/protobuf/proto"
)

func (b *commandAttempt) sessionCommand(ctx context.Context, conn *access.Conn, cmd *conduitv3.Command) *conduitv3.CommandResult {
	switch req := cmd.Body.(type) {
	// --- 10..23 Directory, Session, Run & Control Intents ---
	case *conduitv3.Command_GetDirectorySnapshot:
		snap := b.kernel.Projection().Snapshot(req.GetDirectorySnapshot.IncludeArchived)
		ps := toProtoDirectorySnapshot(snap)
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: snap.Rev,
			Body:       &conduitv3.CommandResult_GetDirectorySnapshot{GetDirectorySnapshot: &conduitv3.GetDirectorySnapshotResponse{Snapshot: ps}},
		}

	case *conduitv3.Command_ListWorkspaces:
		ws := b.kernel.Projection().ListWorkspaces(req.ListWorkspaces.IncludeHidden)
		out := make([]*conduitv3.WorkspaceRow, 0, len(ws))
		for _, w := range ws {
			out = append(out, toProtoWorkspaceRow(w))
		}
		return &conduitv3.CommandResult{
			Ok:   true,
			Body: &conduitv3.CommandResult_ListWorkspaces{ListWorkspaces: &conduitv3.ListWorkspacesResponse{Workspaces: out}},
		}

	case *conduitv3.Command_AttachSession:
		r := req.AttachSession
		ar, response, snapshot, err := b.prepareAttach(conn.ID(), cmd, conn.AppPayloadLimit())
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		b.mu.Lock()
		if cs := b.conns[conn.ID()]; cs != nil {
			cs.mu.Lock()
			cs.sessions[r.SessionId] = true
			cs.mu.Unlock()
		}
		b.mu.Unlock()

		// #375 P0-C: Strictly send CommandResult -> SessionSnapshot/Replay -> ReplayComplete
		// synchronously on wire BEFORE launching the live event forwarder goroutine!
		detachOnErr := func() *conduitv3.CommandResult {
			b.kernel.DetachSession(conn.ID(), r.SessionId)
			b.mu.Lock()
			if cs := b.conns[conn.ID()]; cs != nil {
				cs.mu.Lock()
				delete(cs.sessions, r.SessionId)
				cs.mu.Unlock()
			}
			b.mu.Unlock()
			return nil
		}
		if err := sendOrdered(conn, access.PriorityHigh, response); err != nil {
			return detachOnErr()
		}
		maxSent := r.AfterSeq
		if ar.Snapshot != nil {
			maxSent = ar.Snapshot.SnapshotSeq
			if err := conn.SendOrdered(snapshot, access.PriorityBulk); err != nil {
				return detachOnErr()
			}
		} else {
			for _, ev := range ar.ReplayEvents {
				if ev.Seq > maxSent {
					maxSent = ev.Seq
				}
				if err := sendOrdered(conn, access.PriorityBulk, replayEnvelope(ev)); err != nil {
					return detachOnErr()
				}
			}
		}
		if err := sendOrdered(conn, access.PriorityHigh, &conduitv3.AppEnvelope{
			Body: &conduitv3.AppEnvelope_ReplayComplete{ReplayComplete: &conduitv3.ReplayComplete{SessionId: r.SessionId, ReplayToSeq: maxSent}},
		}); err != nil {
			return detachOnErr()
		}

		go func() {
			for {
				select {
				case <-ar.Sub.Done():
					if ar.Sub.NeedsResync() {
						_ = conn.Close()
					}
					return
				case ev := <-ar.Sub.Ch:
					if ar.Sub.NeedsResync() {
						_ = conn.Close()
						return
					}
					if ev.Seq <= maxSent {
						continue
					}
					if err := b.sendApp(conn, &conduitv3.AppEnvelope{
						Body: &conduitv3.AppEnvelope_SessionEvent{SessionEvent: toProtoSessionEvent(ev)},
					}); err != nil {
						b.kernel.DetachSession(conn.ID(), r.SessionId)
						return
					}
				}
			}
		}()
		return nil

	case *conduitv3.Command_DetachSession:
		sid := req.DetachSession.SessionId
		b.kernel.DetachSession(conn.ID(), sid)
		b.mu.Lock()
		if cs := b.conns[conn.ID()]; cs != nil {
			cs.mu.Lock()
			delete(cs.sessions, sid)
			cs.mu.Unlock()
		}
		b.mu.Unlock()
		return &conduitv3.CommandResult{
			Ok:   true,
			Body: &conduitv3.CommandResult_DetachSession{DetachSession: &conduitv3.DetachSessionResponse{SessionId: sid}},
		}

	case *conduitv3.Command_FetchHistoryPage:
		r := req.FetchHistoryPage
		res, err := b.kernel.FetchHistoryPage(ctx, r.SessionId, r.BeforeCursor, int(r.Limit))
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		items := make([]*conduitv3.Item, 0, len(res.Items))
		for _, it := range res.Items {
			items = append(items, toProtoItem(it))
		}
		return fitHistory(cmd.CmdId, r.BeforeCursor, &conduitv3.FetchHistoryPageResponse{Items: items, HasMore: res.HasMore, NextCursor: res.NextCursor}, conn.AppPayloadLimit())

	case *conduitv3.Command_CancelTurn:
		r := req.CancelTurn
		acc, msg, err := b.kernel.CancelTurn(ctx, r.SessionId, r.TurnId)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:   true,
			Body: &conduitv3.CommandResult_CancelTurn{CancelTurn: &conduitv3.CancelTurnResponse{Accepted: acc, Message: msg}},
		}

	case *conduitv3.Command_DecideApproval:
		d := req.DecideApproval.Decision
		if d == nil {
			return errResult(cmd.CmdId, model.NewError(model.ErrorCodeInvalidArgument, "missing decision"))
		}
		ap, conflict, rev, err := b.kernel.DecideApproval(ctx, model.ApprovalDecision{
			ApprovalID:          d.ApprovalId,
			SessionID:           d.SessionId,
			Action:              model.ApprovalAction(d.Action),
			ExpectedVersion:     d.ExpectedVersion,
			Reason:              d.Reason,
			OverwriteArgsJSON:   d.OverwriteArgsJson,
			PermissionOverrides: d.PermissionOverrides,
		}, conn.DeviceID())
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body: &conduitv3.CommandResult_DecideApproval{
				DecideApproval: &conduitv3.DecideApprovalResponse{Approval: toProtoApproval(ap), Conflict: conflict, AppliedRev: rev},
			},
		}

	case *conduitv3.Command_AckAttention:
		r := req.AckAttention
		rem, rev, err := b.kernel.AckAttention(r.SessionId, r.FlagsMask)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body:       &conduitv3.CommandResult_AckAttention{AckAttention: &conduitv3.AckAttentionResponse{SessionId: r.SessionId, RemainingFlags: rem, AppliedRev: rev}},
		}

	case *conduitv3.Command_AckNotification:
		r := req.AckNotification
		rev, err := b.kernel.AckNotification(r.NotifId, r.SessionId, conn.DeviceID(), r.AckAllForSession)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body:       &conduitv3.CommandResult_AckNotification{AckNotification: &conduitv3.AckNotificationResponse{AppliedRev: rev}},
		}

	case *conduitv3.Command_SetSessionConfig:
		r := req.SetSessionConfig
		var mdl *model.ModelSelection
		if r.Model != nil {
			mdl = &model.ModelSelection{ModelID: r.Model.ModelId, ReasoningEffort: r.Model.ReasoningEffort, DisplayLabel: r.Model.DisplayLabel}
		}
		var settings []model.SettingValue
		if len(r.Settings) > 0 {
			for _, sv := range r.Settings {
				settings = append(settings, model.SettingValue{Key: sv.Key, Value: sv.Value, DisplayLabel: sv.DisplayLabel, RiskLevel: model.RiskLevel(sv.RiskLevel)})
			}
		}
		cfg, rev, err := b.kernel.SetSessionConfig(ctx, r.SessionId, mdl, settings, r.ExpectedConfigRev)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body:       &conduitv3.CommandResult_SetSessionConfig{SetSessionConfig: &conduitv3.SetSessionConfigResponse{Config: toProtoSessionConfig(cfg), EffectiveNextTurn: true, AppliedRev: rev}},
		}

	case *conduitv3.Command_GetControlCatalog:
		r := req.GetControlCatalog
		cat, err := b.kernel.GetControlCatalog(ctx, r.AgentId, r.SessionId, r.AccountId, r.WorkspaceId, r.WorkspaceRoot)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:   true,
			Body: &conduitv3.CommandResult_GetControlCatalog{GetControlCatalog: &conduitv3.GetControlCatalogResponse{Catalog: toProtoControlCatalog(cat)}},
		}

	case *conduitv3.Command_ExecuteSlashCommand:
		r := req.ExecuteSlashCommand
		msg, err := b.kernel.ExecuteSlashCommand(ctx, r.SessionId, r.CommandName, r.Arguments)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:   true,
			Body: &conduitv3.CommandResult_ExecuteSlashCommand{ExecuteSlashCommand: &conduitv3.ExecuteSlashCommandResponse{Accepted: true, Message: msg, AppliedRev: b.CurrentHostRev()}},
		}

	case *conduitv3.Command_AnnotateSession:
		r := req.AnnotateSession
		row, rev, err := b.kernel.AnnotateSession(r.SessionId, r.Title, r.Pinned, r.Starred, r.Archived)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body:       &conduitv3.CommandResult_AnnotateSession{AnnotateSession: &conduitv3.AnnotateSessionResponse{Session: toProtoSessionRow(row), AppliedRev: rev}},
		}

	case *conduitv3.Command_DeleteSession:
		r := req.DeleteSession
		remDel, rev, err := b.kernel.DeleteSession(ctx, r.SessionId, r.LocalOnly)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body:       &conduitv3.CommandResult_DeleteSession{DeleteSession: &conduitv3.DeleteSessionResponse{SessionId: r.SessionId, Deleted: true, RemoteDeleted: remDel, AppliedRev: rev}},
		}

	default:
		return b.serviceCommand(ctx, conn, cmd)
	}
}

// fitSnapshot keeps the largest suffix that fits, including the AppEnvelope.
// The frozen schema carries the older-history flag on the session detail.
func fitSnapshot(s *conduitv3.SessionSnapshot, limit int) *conduitv3.AppEnvelope {
	env := &conduitv3.AppEnvelope{Body: &conduitv3.AppEnvelope_SessionSnapshot{SessionSnapshot: s}}
	if proto.Size(env) <= limit {
		return env
	}
	items := s.Items
	s.Detail.History.HasOlder = true
	s.Detail.History.OldestCursor = ""
	drop := sort.Search(len(items), func(i int) bool {
		s.Items = items[i:]
		return proto.Size(env) <= limit
	})
	if drop == len(items) {
		return nil
	}
	s.Items = items[drop:]
	return env
}

func replayEnvelope(ev model.SessionEvent) *conduitv3.AppEnvelope {
	return &conduitv3.AppEnvelope{Body: &conduitv3.AppEnvelope_SessionEvent{SessionEvent: toProtoSessionEvent(ev)}}
}

func (b *Bridge) prepareAttach(id string, cmd *conduitv3.Command, limit int) (*kernel.AttachResult, *conduitv3.AppEnvelope, []byte, error) {
	r := cmd.GetAttachSession()
	stage := "attach:" + rand.Text()
	ar, err := b.kernel.AttachSession(stage, r.SessionId, r.AfterSeq, r.PreferSnapshot, r.MaxReplayEvents)
	if err != nil {
		return nil, nil, nil, err
	}
	// On success CommitAttach moves the subscription away from the staging ID.
	defer b.kernel.DetachSession(stage, r.SessionId)
	for _, ev := range ar.ReplayEvents {
		if proto.Size(replayEnvelope(ev)) > limit {
			ar, err = b.kernel.AttachSession(stage, r.SessionId, 0, true, 0)
			if err != nil {
				return nil, nil, nil, err
			}
			break
		}
	}
	detail := toProtoSessionDetail(ar.Detail)
	var snapshot []byte
	if ar.Snapshot != nil {
		snap := toProtoSessionSnapshot(*ar.Snapshot)
		env := fitSnapshot(snap, limit)
		if env != nil {
			snapshot, err = proto.Marshal(env)
		}
		if env == nil || err != nil || len(snapshot) > limit {
			return nil, nil, nil, model.NewError(model.ErrorCodeInvalidArgument, "session snapshot exceeds connection frame limit")
		}
		detail = snap.Detail
	}
	res := &conduitv3.CommandResult{CmdId: cmd.CmdId, Ok: true, Body: &conduitv3.CommandResult_AttachSession{
		AttachSession: &conduitv3.AttachSessionResponse{
			Detail:           detail,
			HeadSeq:          ar.HeadSeq,
			WillSendSnapshot: ar.WillSendSnapshot,
			ReplayFromSeq:    ar.ReplayFromSeq,
			ReplayToSeq:      ar.ReplayToSeq,
		},
	}}
	response := &conduitv3.AppEnvelope{Body: &conduitv3.AppEnvelope_CommandResult{CommandResult: res}}
	if proto.Size(response) > limit {
		return nil, nil, nil, model.NewError(model.ErrorCodeInvalidArgument, "session detail exceeds connection frame limit")
	}
	if err := b.kernel.CommitAttach(r.SessionId, id, ar.Sub); err != nil {
		return nil, nil, nil, err
	}
	return ar, response, snapshot, nil
}

func fitHistory(id, before string, page *conduitv3.FetchHistoryPageResponse, limit int) *conduitv3.CommandResult {
	result := &conduitv3.CommandResult{CmdId: id, Ok: true, Body: &conduitv3.CommandResult_FetchHistoryPage{FetchHistoryPage: page}}
	env := &conduitv3.AppEnvelope{Body: &conduitv3.AppEnvelope_CommandResult{CommandResult: result}}
	if proto.Size(env) <= limit {
		return result
	}
	fail := func() *conduitv3.CommandResult {
		return errResult(id, model.NewError(model.ErrorCodeInvalidArgument, "history page exceeds connection frame limit"))
	}
	// Codex and Antigravity use exclusive decimal item offsets. The first
	// page in chronological order has an implicit starting offset of zero.
	items := page.Items
	start := 0
	if page.HasMore || page.NextCursor != "" {
		var err error
		start, err = strconv.Atoi(page.NextCursor)
		if err != nil || start < 0 || start+len(items) < start {
			return fail()
		}
	}
	page.HasMore = true
	setSuffix := func(drop int) {
		page.Items = items[drop:]
		page.NextCursor = strconv.Itoa(start + drop)
	}
	drop := sort.Search(len(items), func(i int) bool {
		setSuffix(i)
		return proto.Size(env) <= limit
	})
	if drop == len(items) {
		return fail()
	}
	setSuffix(drop)
	if before != "" {
		end, err := strconv.Atoi(before)
		if err != nil || start+drop >= end {
			return fail()
		}
	}
	return result
}
