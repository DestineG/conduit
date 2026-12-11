package api

import (
	"context"
	"runtime"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	"github.com/conduit-dev/conduit/gateway/internal/account"
	conduitv3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	conduitwirev1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	"github.com/conduit-dev/conduit/gateway/internal/kernel"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"google.golang.org/protobuf/proto"
)

type connSubscriptions struct {
	mu       sync.Mutex
	sessions map[string]bool
	hostSub  bool
}

// Bridge is the ONLY package in Conduit Gateway importing gen/proto/conduit/v3.
// It implements access.AppHandler and routes all 41 v3 Commands + HostDelta/SessionEvent streams.
type Bridge struct {
	kernel    *kernel.Kernel
	hostID    *store.HostIdentity
	endpoints []*conduitwirev1.HostEndpoint
	version   string

	mu    sync.Mutex
	conns map[string]*connSubscriptions

	widgetPollMu    sync.Mutex
	widgetWaiters   map[string]widgetWaiterEntry
	widgetWaiterSeq uint64
	nowFn           func() time.Time
}

func NewBridge(k *kernel.Kernel, hostID *store.HostIdentity, endpoints []*conduitwirev1.HostEndpoint, version string) *Bridge {
	if version == "" {
		version = "3.0.0"
	}
	return &Bridge{
		kernel:        k,
		hostID:        hostID,
		endpoints:     endpoints,
		version:       version,
		conns:         make(map[string]*connSubscriptions),
		widgetWaiters: make(map[string]widgetWaiterEntry),
	}
}

func (b *Bridge) SetEndpoints(eps []*conduitwirev1.HostEndpoint) {
	b.mu.Lock()
	b.endpoints = eps
	b.mu.Unlock()
}

func (b *Bridge) HostInfo() *conduitwirev1.HostInfo {
	b.mu.Lock()
	eps := b.endpoints
	b.mu.Unlock()
	return &conduitwirev1.HostInfo{
		HostId:          b.hostID.HostID,
		DisplayName:     b.hostID.DisplayName,
		Os:              runtime.GOOS,
		Arch:            runtime.GOARCH,
		GatewayVersion:  b.version,
		ProtocolVersion: access.ProtocolVersion,
		Endpoints:       eps,
		HostEpoch:       b.kernel.Projection().HostEpoch(),
	}
}

func (b *Bridge) HostEpoch() string      { return b.kernel.Projection().HostEpoch() }
func (b *Bridge) CurrentHostRev() uint64 { return b.kernel.Projection().CurrentRev() }

func (b *Bridge) sendApp(conn *access.Conn, env *conduitv3.AppEnvelope) error {
	raw, err := proto.Marshal(env)
	if err != nil {
		return err
	}
	return conn.SendAppPayload(raw)
}

func (b *Bridge) OnAuthenticated(conn *access.Conn, clientEpoch string, afterHostRev uint64) {
	b.mu.Lock()
	b.conns[conn.ID()] = &connSubscriptions{sessions: make(map[string]bool)}
	b.mu.Unlock()
}

func (b *Bridge) OnDisconnect(conn *access.Conn) {
	b.mu.Lock()
	cs := b.conns[conn.ID()]
	delete(b.conns, conn.ID())
	b.mu.Unlock()
	if cs == nil {
		return
	}
	cs.mu.Lock()
	sids := make([]string, 0, len(cs.sessions))
	for sid := range cs.sessions {
		sids = append(sids, sid)
	}
	hasHost := cs.hostSub
	cs.mu.Unlock()

	if hasHost {
		b.kernel.Projection().Unsubscribe(conn.ID())
	}
	for _, sid := range sids {
		b.kernel.DetachSession(conn.ID(), sid)
	}
}

func (b *Bridge) HandleAppPayload(ctx context.Context, conn *access.Conn, payload []byte) {
	var env conduitv3.AppEnvelope
	if err := proto.Unmarshal(payload, &env); err != nil {
		return
	}
	switch body := env.Body.(type) {
	case *conduitv3.AppEnvelope_HostResume:
		b.handleHostResume(conn, body.HostResume)
	case *conduitv3.AppEnvelope_Command:
		res := b.handleCommand(ctx, conn, body.Command)
		if res != nil {
			_ = b.sendApp(conn, &conduitv3.AppEnvelope{
				Body: &conduitv3.AppEnvelope_CommandResult{CommandResult: res},
			})
		}
	case *conduitv3.AppEnvelope_EventAck:
		// Recorded for diagnostics / future retention pruning.
	}
}

func (b *Bridge) handleHostResume(conn *access.Conn, req *conduitv3.HostResume) {
	if req == nil {
		return
	}
	sub := b.kernel.Projection().Subscribe(conn.ID())
	b.mu.Lock()
	if cs := b.conns[conn.ID()]; cs != nil {
		cs.mu.Lock()
		cs.hostSub = true
		cs.mu.Unlock()
	}
	b.mu.Unlock()

	catchup := b.kernel.Projection().Resume(req.HostEpoch, req.AfterRev, req.IncludeArchived)
	var maxSent uint64
	for _, d := range catchup {
		if d.Rev > maxSent {
			maxSent = d.Rev
		}
		pd := toProtoHostDelta(d)
		if snap := pd.GetDirectorySnapshot(); snap != nil {
			if sec, err := b.deriveWidgetSecretForDevice(conn.DeviceID()); err == nil {
				snap.WidgetSecret = sec
			}
		}
		_ = b.sendApp(conn, &conduitv3.AppEnvelope{
			Body: &conduitv3.AppEnvelope_HostDelta{HostDelta: pd},
		})
	}

	go func() {
		for {
			select {
			case <-sub.Done():
				return
			case d := <-sub.Ch:
				if d.Rev <= maxSent {
					continue
				}
				if err := b.sendApp(conn, &conduitv3.AppEnvelope{
					Body: &conduitv3.AppEnvelope_HostDelta{HostDelta: toProtoHostDelta(d)},
				}); err != nil {
					return
				}
			}
		}
	}()
}

func (b *Bridge) handleCommand(ctx context.Context, conn *access.Conn, cmd *conduitv3.Command) *conduitv3.CommandResult {
	if cmd == nil {
		return &conduitv3.CommandResult{Ok: false, Error: toProtoError(model.NewError(model.ErrorCodeInvalidArgument, "empty command"))}
	}
	// Check idempotency cache for commands carrying cmd_id (excluding read-only / attach).
	if cmd.CmdId != "" && isIdempotentWrite(cmd) {
		if cached, found, err := b.kernel.Store().GetIdempotency(cmd.CmdId); err == nil && found {
			var res conduitv3.CommandResult
			if proto.Unmarshal(cached, &res) == nil {
				return &res
			}
		}
	}

	res := b.dispatchCommand(ctx, conn, cmd)
	if res == nil {
		return nil
	}
	res.CmdId = cmd.CmdId

	if cmd.CmdId != "" && res.Ok && isIdempotentWrite(cmd) {
		if raw, err := proto.Marshal(res); err == nil {
			_ = b.kernel.Store().SaveIdempotency(cmd.CmdId, "", "cmd", raw, time.Now().UnixMilli())
		}
	}
	return res
}

func isIdempotentWrite(cmd *conduitv3.Command) bool {
	switch cmd.Body.(type) {
	case *conduitv3.Command_SubmitInput,
		*conduitv3.Command_FlushQueueItem,
		*conduitv3.Command_ResolveDispatchConfirmation,
		*conduitv3.Command_RespondInput,
		*conduitv3.Command_DecideApproval,
		*conduitv3.Command_AddAccount,
		*conduitv3.Command_SwitchSessionAccount,
		*conduitv3.Command_DeleteSession,
		*conduitv3.Command_TriggerAutomation:
		return true
	default:
		return false
	}
}

func errResult(cmdID string, err error) *conduitv3.CommandResult {
	return &conduitv3.CommandResult{
		CmdId: cmdID,
		Ok:    false,
		Error: toProtoError(err),
	}
}

func (b *Bridge) dispatchCommand(ctx context.Context, conn *access.Conn, cmd *conduitv3.Command) *conduitv3.CommandResult {
	switch req := cmd.Body.(type) {
	// --- 1..9 Input & Queue Intents ---
	case *conduitv3.Command_SubmitInput:
		r := req.SubmitInput
		p := kernel.SubmitInputParams{
			Text:         r.Text,
			BlobIDs:      r.BlobIds,
			Mode:         model.SubmitInputMode(r.Mode),
			BaseDraftRev: r.BaseDraftRev,
			ClearDraft:   r.ClearDraft,
			DeviceID:     conn.DeviceID(),
		}
		if ns := r.GetNewSession(); ns != nil {
			p.NewSession = &kernel.NewSessionParams{
				AgentID:       ns.AgentId,
				WorkspaceID:   ns.WorkspaceId,
				WorkspaceRoot: ns.WorkspaceRoot,
				AccountID:     ns.AccountId,
				Title:         ns.Title,
				InitialConfig: fromProtoSessionConfig(ns.InitialConfig),
			}
		} else {
			p.SessionID = r.GetSessionId()
		}
		out, err := b.kernel.SubmitInput(ctx, p)
		if err != nil {
			return errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: out.AppliedRev,
			Body: &conduitv3.CommandResult_SubmitInput{
				SubmitInput: &conduitv3.SubmitInputResponse{
					Disposition:   conduitv3.SubmitDisposition(out.Disposition),
					SessionId:     out.SessionID,
					TurnId:        out.TurnID,
					QueueItemId:   out.QueueItemID,
					QueuePosition: out.QueuePosition,
					AppliedRev:    out.AppliedRev,
					Queue:         toProtoQueueState(out.Queue),
					Draft:         toProtoDraft(out.Draft),
					Downgraded:    out.Downgraded,
				},
			},
		}

	case *conduitv3.Command_PutDraft:
		r := req.PutDraft
		dr, merged, err := b.kernel.PutDraft(r.SessionId, conn.DeviceID(), r.Text, r.AttachmentBlobIds, r.BaseRev)
		if err != nil {
			return errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok: true,
			Body: &conduitv3.CommandResult_PutDraft{
				PutDraft: &conduitv3.PutDraftResponse{Draft: toProtoDraft(dr), Merged: merged},
			},
		}

	case *conduitv3.Command_EditQueueItem:
		r := req.EditQueueItem
		var snap *model.SessionConfig
		if r.ConfigSnapshot != nil {
			c := fromProtoSessionConfig(r.ConfigSnapshot)
			snap = &c
		}
		qs, rev, err := b.kernel.EditQueueItem(r.SessionId, r.ItemId, r.ExpectedQueueVersion, r.Text, r.AttachmentBlobIds, model.QueueConfigMode(r.ConfigMode), snap, r.PinnedAccountId)
		if err != nil {
			return errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body:       &conduitv3.CommandResult_EditQueueItem{EditQueueItem: &conduitv3.EditQueueItemResponse{Queue: toProtoQueueState(qs), AppliedRev: rev}},
		}

	case *conduitv3.Command_MoveQueueItem:
		r := req.MoveQueueItem
		qs, rev, err := b.kernel.MoveQueueItem(r.SessionId, r.ItemId, r.TargetIndex, r.ExpectedQueueVersion)
		if err != nil {
			return errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body:       &conduitv3.CommandResult_MoveQueueItem{MoveQueueItem: &conduitv3.MoveQueueItemResponse{Queue: toProtoQueueState(qs), AppliedRev: rev}},
		}

	case *conduitv3.Command_RemoveQueueItem:
		r := req.RemoveQueueItem
		qs, rev, err := b.kernel.RemoveQueueItem(r.SessionId, r.ItemId, r.ExpectedQueueVersion)
		if err != nil {
			return errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body:       &conduitv3.CommandResult_RemoveQueueItem{RemoveQueueItem: &conduitv3.RemoveQueueItemResponse{Queue: toProtoQueueState(qs), AppliedRev: rev}},
		}

	case *conduitv3.Command_PullQueueItemToDraft:
		r := req.PullQueueItemToDraft
		qs, dr, rev, err := b.kernel.PullQueueItemToDraft(r.SessionId, r.ItemId, conn.DeviceID(), r.BaseDraftRev)
		if err != nil {
			return errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body: &conduitv3.CommandResult_PullQueueItemToDraft{
				PullQueueItemToDraft: &conduitv3.PullQueueItemToDraftResponse{
					Queue: toProtoQueueState(qs), Draft: toProtoDraft(dr), AppliedRev: rev,
				},
			},
		}

	case *conduitv3.Command_FlushQueueItem:
		r := req.FlushQueueItem
		tid, disp, qs, rev, err := b.kernel.FlushQueueItem(ctx, r.SessionId, r.ItemId, model.SubmitInputMode(r.Mode))
		if err != nil {
			return errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body: &conduitv3.CommandResult_FlushQueueItem{
				FlushQueueItem: &conduitv3.FlushQueueItemResponse{
					TurnId:      tid,
					Queue:       toProtoQueueState(qs),
					AppliedRev:  rev,
					Disposition: conduitv3.SubmitDisposition(disp),
				},
			},
		}

	case *conduitv3.Command_RespondInput:
		r := req.RespondInput
		resolvedReqID, rev, err := b.kernel.RespondInput(ctx, r.SessionId, r.RequestId, r.Text)
		if err != nil {
			return errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body: &conduitv3.CommandResult_RespondInput{
				RespondInput: &conduitv3.RespondInputResponse{
					SessionId:  r.SessionId,
					RequestId:  resolvedReqID,
					Resolved:   true,
					AppliedRev: rev,
				},
			},
		}

	case *conduitv3.Command_SetQueuePaused:
		r := req.SetQueuePaused
		qs, rev, err := b.kernel.SetQueuePaused(r.SessionId, r.Paused, r.Reason)
		if err != nil {
			return errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body:       &conduitv3.CommandResult_SetQueuePaused{SetQueuePaused: &conduitv3.SetQueuePausedResponse{Queue: toProtoQueueState(qs), AppliedRev: rev}},
		}

	case *conduitv3.Command_ResolveDispatchConfirmation:
		r := req.ResolveDispatchConfirmation
		qs, rev, err := b.kernel.ResolveDispatchConfirmation(r.SessionId, r.ItemId, model.DispatchConfirmAction(r.Action))
		if err != nil {
			return errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body:       &conduitv3.CommandResult_ResolveDispatchConfirmation{ResolveDispatchConfirmation: &conduitv3.ResolveDispatchConfirmationResponse{Queue: toProtoQueueState(qs), AppliedRev: rev}},
		}

	// --- 10..23 Directory, Session, Run & Control Intents ---
	case *conduitv3.Command_GetDirectorySnapshot:
		snap := b.kernel.Projection().Snapshot(req.GetDirectorySnapshot.IncludeArchived)
		ps := toProtoDirectorySnapshot(snap)
		if sec, err := b.deriveWidgetSecretForDevice(conn.DeviceID()); err == nil {
			ps.WidgetSecret = sec
		}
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
		ar, err := b.kernel.AttachSession(conn.ID(), r.SessionId, r.AfterSeq, r.PreferSnapshot, r.MaxReplayEvents)
		if err != nil {
			return errResult(cmd.CmdId, err)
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
		attachRes := &conduitv3.CommandResult{
			CmdId: cmd.CmdId,
			Ok:    true,
			Body: &conduitv3.CommandResult_AttachSession{
				AttachSession: &conduitv3.AttachSessionResponse{
					Detail:           toProtoSessionDetail(ar.Detail),
					HeadSeq:          ar.HeadSeq,
					WillSendSnapshot: ar.WillSendSnapshot,
					ReplayFromSeq:    ar.ReplayFromSeq,
					ReplayToSeq:      ar.ReplayToSeq,
				},
			},
		}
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
		if err := b.sendApp(conn, &conduitv3.AppEnvelope{
			Body: &conduitv3.AppEnvelope_CommandResult{CommandResult: attachRes},
		}); err != nil {
			return detachOnErr()
		}
		var maxSent uint64
		if ar.Snapshot != nil {
			maxSent = ar.Snapshot.SnapshotSeq
			if err := b.sendApp(conn, &conduitv3.AppEnvelope{
				Body: &conduitv3.AppEnvelope_SessionSnapshot{SessionSnapshot: toProtoSessionSnapshot(*ar.Snapshot)},
			}); err != nil {
				return detachOnErr()
			}
		} else {
			for _, ev := range ar.ReplayEvents {
				if ev.Seq > maxSent {
					maxSent = ev.Seq
				}
				if err := b.sendApp(conn, &conduitv3.AppEnvelope{
					Body: &conduitv3.AppEnvelope_SessionEvent{SessionEvent: toProtoSessionEvent(ev)},
				}); err != nil {
					return detachOnErr()
				}
			}
		}
		if err := b.sendApp(conn, &conduitv3.AppEnvelope{
			Body: &conduitv3.AppEnvelope_ReplayComplete{ReplayComplete: &conduitv3.ReplayComplete{SessionId: r.SessionId, ReplayToSeq: maxSent}},
		}); err != nil {
			return detachOnErr()
		}

		go func() {
			for {
				select {
				case <-ar.Sub.Done():
					return
				case ev := <-ar.Sub.Ch:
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
			return errResult(cmd.CmdId, err)
		}
		items := make([]*conduitv3.Item, 0, len(res.Items))
		for _, it := range res.Items {
			items = append(items, toProtoItem(it))
		}
		return &conduitv3.CommandResult{
			Ok: true,
			Body: &conduitv3.CommandResult_FetchHistoryPage{
				FetchHistoryPage: &conduitv3.FetchHistoryPageResponse{Items: items, HasMore: res.HasMore, NextCursor: res.NextCursor},
			},
		}

	case *conduitv3.Command_CancelTurn:
		r := req.CancelTurn
		acc, msg, err := b.kernel.CancelTurn(ctx, r.SessionId, r.TurnId)
		if err != nil {
			return errResult(cmd.CmdId, err)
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
			return errResult(cmd.CmdId, err)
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
			return errResult(cmd.CmdId, err)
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
			return errResult(cmd.CmdId, err)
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
			return errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body:       &conduitv3.CommandResult_SetSessionConfig{SetSessionConfig: &conduitv3.SetSessionConfigResponse{Config: toProtoSessionConfig(cfg), EffectiveNextTurn: true, AppliedRev: rev}},
		}

	case *conduitv3.Command_GetControlCatalog:
		r := req.GetControlCatalog
		cat, err := b.kernel.GetControlCatalog(ctx, r.AgentId, r.SessionId, r.AccountId, r.WorkspaceRoot)
		if err != nil {
			return errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:   true,
			Body: &conduitv3.CommandResult_GetControlCatalog{GetControlCatalog: &conduitv3.GetControlCatalogResponse{Catalog: toProtoControlCatalog(cat)}},
		}

	case *conduitv3.Command_ExecuteSlashCommand:
		r := req.ExecuteSlashCommand
		msg, err := b.kernel.ExecuteSlashCommand(ctx, r.SessionId, r.CommandName, r.Arguments)
		if err != nil {
			return errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:   true,
			Body: &conduitv3.CommandResult_ExecuteSlashCommand{ExecuteSlashCommand: &conduitv3.ExecuteSlashCommandResponse{Accepted: true, Message: msg, AppliedRev: b.CurrentHostRev()}},
		}

	case *conduitv3.Command_AnnotateSession:
		r := req.AnnotateSession
		row, rev, err := b.kernel.AnnotateSession(r.SessionId, r.Title, r.Pinned, r.Starred, r.Archived)
		if err != nil {
			return errResult(cmd.CmdId, err)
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
			return errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body:       &conduitv3.CommandResult_DeleteSession{DeleteSession: &conduitv3.DeleteSessionResponse{SessionId: r.SessionId, Deleted: true, RemoteDeleted: remDel, AppliedRev: rev}},
		}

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
			return errResult(cmd.CmdId, err)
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
			return errResult(cmd.CmdId, err)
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
			return errResult(cmd.CmdId, err)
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
			return errResult(cmd.CmdId, err)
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
			return errResult(cmd.CmdId, err)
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
			return errResult(cmd.CmdId, err)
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
			return errResult(cmd.CmdId, err)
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
			return errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:   true,
			Body: &conduitv3.CommandResult_GetUsageStats{GetUsageStats: &conduitv3.GetUsageStatsResponse{Report: toProtoUsageReport(rep)}},
		}

	case *conduitv3.Command_ListAutomations:
		jobs, err := b.kernel.ListAutomations(ctx, req.ListAutomations.AgentIdFilter)
		if err != nil {
			return errResult(cmd.CmdId, err)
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
			return errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:   true,
			Body: &conduitv3.CommandResult_TriggerAutomation{TriggerAutomation: &conduitv3.TriggerAutomationResponse{AutomationId: r.AutomationId, SessionId: sid}},
		}

	case *conduitv3.Command_GetSubagentGraph:
		r := req.GetSubagentGraph
		g, err := b.kernel.GetSubagentGraph(ctx, r.SessionId, int(r.BoardLimit))
		if err != nil {
			return errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:   true,
			Body: &conduitv3.CommandResult_GetSubagentGraph{GetSubagentGraph: &conduitv3.GetSubagentGraphResponse{Graph: toProtoSubagentGraph(g)}},
		}

	case *conduitv3.Command_PrepareFileAccess:
		r := req.PrepareFileAccess
		wsRoot, authRoots := b.kernel.SessionRoots(r.SessionId)
		pf, err := b.kernel.VFS().PrepareFileAccess(r.SessionId, r.Path, wsRoot, authRoots)
		if err != nil {
			return errResult(cmd.CmdId, err)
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
		wsRoot, authRoots := b.kernel.SessionRoots(r.SessionId)
		ch, err := b.kernel.VFS().ReadFileChunk(r.SessionId, r.Path, wsRoot, authRoots, r.Offset, r.MaxBytes)
		if err != nil {
			return errResult(cmd.CmdId, err)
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
		wsRoot, authRoots := b.kernel.SessionRoots(r.SessionId)
		mt, data, w, h, fb, err := b.kernel.VFS().GetImageThumbnail(r.SessionId, r.Path, wsRoot, authRoots, int(r.MaxDim))
		if err != nil {
			return errResult(cmd.CmdId, err)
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
		mt, data, tot, next, eof, err := b.kernel.VFS().FetchBlob(r.SessionId, r.BlobId, r.Offset, r.MaxBytes)
		if err != nil {
			return errResult(cmd.CmdId, err)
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
		res, err := b.kernel.VFS().UploadBlobChunk(r.UploadId, r.SessionId, r.Filename, r.MimeType, r.TotalSizeBytes, r.Offset, r.Data, r.IsLast)
		if err != nil {
			return errResult(cmd.CmdId, err)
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
