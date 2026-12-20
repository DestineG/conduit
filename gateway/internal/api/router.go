package api

import (
	"context"
	"runtime"
	"sync"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	"github.com/conduit-dev/conduit/gateway/internal/buildinfo"
	conduitv3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	conduitwirev1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	"github.com/conduit-dev/conduit/gateway/internal/kernel"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/secrets"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"google.golang.org/protobuf/proto"
)

var GatewayVersion = buildinfo.DisplayVersion()

type connSubscriptions struct {
	mu       sync.Mutex
	sessions map[string]bool
	hostSub  bool
}

// Bridge is the ONLY package in Conduit Gateway importing gen/proto/conduit/v3.
// It implements access.AppHandler and routes all 41 v3 Commands + HostDelta/SessionEvent streams.
type Bridge struct {
	receipts  receipts
	kernel    *kernel.Kernel
	hostID    *store.HostIdentity
	endpoints []*conduitwirev1.HostEndpoint
	version   string

	mu      sync.Mutex
	conns   map[string]*connSubscriptions
	flights sync.Map
}

func NewBridge(k *kernel.Kernel, hostID *store.HostIdentity, endpoints []*conduitwirev1.HostEndpoint, version string, box *secrets.Box) *Bridge {
	if version == "" {
		version = GatewayVersion
	}
	return &Bridge{
		kernel: k, receipts: receipts{box},
		hostID:    hostID,
		endpoints: endpoints,
		version:   version,
		conns:     make(map[string]*connSubscriptions),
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
	p := access.PriorityHigh
	if env.GetSessionEvent() != nil {
		p = access.PriorityNormal
	}
	switch env.GetCommandResult().GetBody().(type) {
	case *conduitv3.CommandResult_FetchHistoryPage, *conduitv3.CommandResult_ReadFileChunk, *conduitv3.CommandResult_FetchBlob, *conduitv3.CommandResult_GetImageThumbnail, *conduitv3.CommandResult_GetDirectorySnapshot, *conduitv3.CommandResult_PrepareFileAccess:
		p = access.PriorityBulk
	}
	return conn.SendAppPayloadWithPriority(raw, p)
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
	sub, catchup := b.kernel.Projection().SubscribeResume(conn.ID(), req.HostEpoch, req.AfterRev, req.IncludeArchived)
	b.mu.Lock()
	if cs := b.conns[conn.ID()]; cs != nil {
		cs.mu.Lock()
		cs.hostSub = true
		cs.mu.Unlock()
	}
	b.mu.Unlock()

	limit := conn.AppPayloadLimit()
	frames, ok := catchupFrames(catchup, limit)
	if !ok {
		// Capture a new live tail at the replacement snapshot revision.
		sub, catchup = b.kernel.Projection().SubscribeSnapshot(conn.ID(), req.IncludeArchived)
		frames, ok = catchupFrames(catchup, limit)
	}
	sendCatchup := func(frames []*conduitv3.AppEnvelope) bool {
		if len(frames) == 0 {
			sendDirectoryFailure(conn)
			return false
		}
		for _, env := range frames {
			select {
			case <-sub.Done():
				if sub.NeedsResync() {
					_ = conn.Close()
				}
				return false
			default:
			}
			p := access.PriorityHigh
			if d := env.GetHostDelta(); d.GetDirectorySnapshot() != nil || d.Rev == 0 && d.GetDirectory() != nil {
				p = access.PriorityBulk
			}
			if err := sendOrdered(conn, p, env); err != nil {
				_ = conn.Close()
				return false
			}
		}

		return true
	}
	if (!ok || len(catchup) > 0) && !sendCatchup(frames) {
		return
	}
	go func() {
		for {
			select {
			case <-sub.Done():
				if sub.NeedsResync() {
					_ = conn.Close()
				}
				return
			case d := <-sub.Ch:
				select {
				case <-sub.Done():
					if sub.NeedsResync() {
						_ = conn.Close()
					}
					return
				default:
				}
				if d.Rev <= sub.Rev {
					continue
				}
				next, live := b.liveFrames(sub, d, req.IncludeArchived, limit)
				if next == nil {
					return
				}
				if next != sub {
					sub = next
					if !sendCatchup(live) {
						return
					}
					continue
				}
				if err := b.sendApp(conn, live[0]); err != nil {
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
	if retired(cmd) {
		return errResult(cmd.CmdId, model.NewError(model.ErrorCodeInvalidArgument, "retired command field"))
	}
	// must not exempt an oversized relay request.
	if upload := cmd.GetUploadBlobChunk(); upload != nil && len(upload.Data) > int(readLimit(conn, 0)) {
		return errResult(cmd.CmdId, model.NewError(model.ErrorCodeInvalidArgument, "chunk exceeds source limit"))
	}
	if !isIdempotentWrite(cmd) {
		return (&commandAttempt{Bridge: b}).execute(ctx, conn, cmd)
	}
	return b.once(ctx, conn.DeviceID(), cmd, func(a *commandAttempt) *conduitv3.CommandResult { return a.execute(ctx, conn, cmd) })
}

func (b *commandAttempt) execute(ctx context.Context, conn *access.Conn, cmd *conduitv3.Command) *conduitv3.CommandResult {
	res := b.dispatchCommand(ctx, conn, cmd)
	if res != nil {
		res.CmdId = cmd.CmdId
	}
	return res
}

func errResult(cmdID string, err error) *conduitv3.CommandResult {
	return &conduitv3.CommandResult{
		CmdId: cmdID,
		Ok:    false,
		Error: toProtoError(err),
	}
}

func (b *commandAttempt) dispatchCommand(ctx context.Context, conn *access.Conn, cmd *conduitv3.Command) *conduitv3.CommandResult {
	switch req := cmd.Body.(type) {
	// --- 1..9 Input & Queue Intents ---
	case *conduitv3.Command_SubmitInput:
		return b.submitCommand(ctx, conn.DeviceID(), cmd, false)

	case *conduitv3.Command_PutDraft:
		r := req.PutDraft
		dr, merged, err := b.kernel.PutDraft(r.SessionId, conn.DeviceID(), r.Text, r.AttachmentBlobIds, r.BaseRev)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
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
		qs, rev, err := b.kernel.EditQueueItem(r.SessionId, r.ItemId, r.ExpectedQueueVersion, r.Text, r.AttachmentBlobIds, model.QueueConfigMode(r.ConfigMode), snap)
		if err != nil {
			return b.errResult(cmd.CmdId, err)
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
			return b.errResult(cmd.CmdId, err)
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
			return b.errResult(cmd.CmdId, err)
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
			return b.errResult(cmd.CmdId, err)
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
			return b.errResult(cmd.CmdId, err)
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
			return b.errResult(cmd.CmdId, err)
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
			return b.errResult(cmd.CmdId, err)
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
			return b.errResult(cmd.CmdId, err)
		}
		return &conduitv3.CommandResult{
			Ok:         true,
			AppliedRev: rev,
			Body:       &conduitv3.CommandResult_ResolveDispatchConfirmation{ResolveDispatchConfirmation: &conduitv3.ResolveDispatchConfirmationResponse{Queue: toProtoQueueState(qs), AppliedRev: rev}},
		}

	default:
		return b.sessionCommand(ctx, conn, cmd)
	}
}

func (b *commandAttempt) submitCommand(ctx context.Context, device string, cmd *conduitv3.Command, recoveryOnly bool) *conduitv3.CommandResult {
	r := cmd.GetSubmitInput()
	p := kernel.SubmitInputParams{
		CmdID:        cmd.CmdId,
		Text:         r.Text,
		BlobIDs:      r.BlobIds,
		Mode:         model.SubmitInputMode(r.Mode),
		BaseDraftRev: r.BaseDraftRev,
		ClearDraft:   r.ClearDraft,
		DeviceID:     device,
	}
	if ns := r.GetNewSession(); ns != nil {
		p.NewSession = &kernel.NewSessionParams{
			AgentID:       ns.AgentId,
			WorkspaceID:   ns.WorkspaceId,
			WorkspaceRoot: ns.WorkspaceRoot,

			Title:         ns.Title,
			InitialConfig: fromProtoSessionConfig(ns.InitialConfig),
		}
	} else {
		p.SessionID = r.GetSessionId()
	}
	submit := b.kernel.SubmitInput
	if recoveryOnly {
		submit = b.kernel.RecoverCreate
	}
	out, err := submit(ctx, p)
	if err != nil {
		return b.errResult(cmd.CmdId, err)
	}
	return &conduitv3.CommandResult{
		CmdId:      cmd.CmdId,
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
}
