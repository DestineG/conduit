package core

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/adapter"
	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/conduit-dev/conduit/gateway/internal/transport"
	"github.com/google/uuid"
)

// HandleCommand dispatches all 27 strongly-typed conduit.v2 RPCs.
func (g *Gateway) HandleCommand(ctx context.Context, conn *transport.Conn, cmd *conduitv2.Command) *conduitv2.CommandResult {
	if cmd == nil {
		return errResult("", conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "nil command")
	}
	cmdID := cmd.CmdId

	switch body := cmd.Body.(type) {
	case *conduitv2.Command_ListSessions:
		return g.handleListSessions(ctx, cmdID, body.ListSessions)
	case *conduitv2.Command_CreateSession:
		return g.handleCreateSession(ctx, cmd, body.CreateSession)
	case *conduitv2.Command_UpdateSession:
		return g.handleUpdateSession(ctx, cmd, body.UpdateSession)
	case *conduitv2.Command_DeleteSession:
		return g.handleDeleteSession(ctx, cmd, body.DeleteSession)
	case *conduitv2.Command_AttachSession:
		return g.handleAttachSession(ctx, conn, cmdID, body.AttachSession)
	case *conduitv2.Command_DetachSession:
		return g.handleDetachSession(conn, cmdID, body.DetachSession)
	case *conduitv2.Command_FetchHistoryPage:
		return g.handleFetchHistoryPage(ctx, cmdID, body.FetchHistoryPage)
	case *conduitv2.Command_SendTurn:
		return g.handleSendTurn(ctx, cmd, body.SendTurn)
	case *conduitv2.Command_CancelTurn:
		return g.handleCancelTurn(ctx, cmdID, body.CancelTurn)
	case *conduitv2.Command_ListQueuedTurns:
		return g.handleListQueuedTurns(cmdID, body.ListQueuedTurns)
	case *conduitv2.Command_EnqueueTurn:
		return g.handleEnqueueTurn(cmd, body.EnqueueTurn)
	case *conduitv2.Command_RemoveQueuedTurn:
		return g.handleRemoveQueuedTurn(cmd, body.RemoveQueuedTurn)
	case *conduitv2.Command_FlushQueueNow:
		return g.handleFlushQueueNow(ctx, cmd, body.FlushQueueNow)
	case *conduitv2.Command_ResumeQueue:
		return g.handleResumeQueue(cmd, body.ResumeQueue)
	case *conduitv2.Command_DecideApproval:
		return g.handleDecideApproval(ctx, conn, cmdID, body.DecideApproval)
	case *conduitv2.Command_PrepareFileAccess:
		return g.handlePrepareFileAccess(cmdID, body.PrepareFileAccess)
	case *conduitv2.Command_GetImageThumbnail:
		return g.handleGetImageThumbnail(cmdID, body.GetImageThumbnail)
	case *conduitv2.Command_FetchBlob:
		return g.handleFetchBlob(cmdID, body.FetchBlob)
	case *conduitv2.Command_UploadBlobChunk:
		return g.handleUploadBlobChunk(cmdID, body.UploadBlobChunk)
	case *conduitv2.Command_GetControlCatalog:
		return g.handleGetControlCatalog(ctx, cmdID, body.GetControlCatalog)
	case *conduitv2.Command_UpdateSessionConfig:
		return g.handleUpdateSessionConfig(ctx, cmd, body.UpdateSessionConfig)
	case *conduitv2.Command_ExecuteSlashCommand:
		return g.handleExecuteSlashCommand(ctx, cmd, body.ExecuteSlashCommand)
	case *conduitv2.Command_GetSubagentGraph:
		return g.handleGetSubagentGraph(ctx, cmdID, body.GetSubagentGraph)
	case *conduitv2.Command_ListAutomations:
		return g.handleListAutomations(ctx, cmdID, body.ListAutomations)
	case *conduitv2.Command_TriggerAutomation:
		return g.handleTriggerAutomation(ctx, cmd, body.TriggerAutomation)
	case *conduitv2.Command_GetUsageStats:
		return g.handleGetUsageStats(ctx, cmdID, body.GetUsageStats)
	case *conduitv2.Command_InvokeExtension:
		return g.handleInvokeExtension(ctx, cmdID, body.InvokeExtension)
	default:
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "empty or unsupported command body")
	}
}

func (g *Gateway) handleListSessions(ctx context.Context, cmdID string, req *conduitv2.ListSessionsRequest) *conduitv2.CommandResult {
	includeArchived := false
	agentFilter := ""
	pageSize := 0
	if req != nil {
		includeArchived = req.IncludeArchived
		agentFilter = req.AgentIdFilter
		pageSize = int(req.PageSize)
	}

	g.adaptersMu.RLock()
	adps := make(map[string]adapter.AgentAdapter, len(g.adapters))
	for k, v := range g.adapters {
		adps[k] = v
	}
	g.adaptersMu.RUnlock()

	for id, a := range adps {
		if agentFilter != "" && id != agentFilter {
			continue
		}
		if refresher, ok := a.(adapter.SessionRefresher); ok {
			rCtx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
			_ = refresher.RefreshSessions(rCtx, includeArchived)
			cancel()
		}
	}

	sessions, err := g.store.ListSessions(includeArchived, agentFilter, pageSize, 0)
	if err != nil {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}

	// Overlay live SessionActor state so in-flight STARTING/queue/approval fields are authoritative.
	out := make([]*conduitv2.Session, 0, len(sessions))
	for _, s := range sessions {
		if act, err := g.getOrLoadActor(s.SessionId); err == nil {
			out = append(out, act.Snapshot())
		} else {
			out = append(out, s)
		}
	}

	return &conduitv2.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv2.CommandResult_ListSessions{
			ListSessions: &conduitv2.ListSessionsResponse{
				Sessions: out,
				HostSeq:  g.hostHub.CurrentSeq(),
			},
		},
	}
}

func (g *Gateway) handleCreateSession(ctx context.Context, cmd *conduitv2.Command, req *conduitv2.CreateSessionRequest) *conduitv2.CommandResult {
	cmdID := cmd.CmdId
	if req == nil || strings.TrimSpace(req.AgentId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing agent_id")
	}
	return g.withIdempotency(cmd, "", "create_session", func() *conduitv2.CommandResult {
		adp, ok := g.getAdapter(req.AgentId)
		if !ok {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE, fmt.Sprintf("agent %q not registered", req.AgentId))
		}
		sess, err := adp.CreateSession(ctx, req)
		if err != nil {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}
		if sess == nil {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, "adapter returned nil session")
		}
		_ = g.UpsertSession(sess)
		canonical, _ := g.store.GetSession(sess.SessionId)
		if canonical == nil {
			canonical = sess
		}
		return &conduitv2.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body: &conduitv2.CommandResult_CreateSession{
				CreateSession: &conduitv2.CreateSessionResponse{Session: canonical},
			},
		}
	})
}

func (g *Gateway) handleUpdateSession(ctx context.Context, cmd *conduitv2.Command, req *conduitv2.UpdateSessionRequest) *conduitv2.CommandResult {
	cmdID := cmd.CmdId
	if req == nil || strings.TrimSpace(req.SessionId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id")
	}
	sessionID := strings.TrimSpace(req.SessionId)
	return g.withIdempotency(cmd, sessionID, "update_session", func() *conduitv2.CommandResult {
		sess, err := g.store.GetSession(sessionID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
			}
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}

		patch := adapter.SessionUpdatePatch{
			Title:    req.Title,
			Pinned:   req.Pinned,
			Archived: req.Archived,
		}

		var updated *conduitv2.Session
		if adp, ok := g.getAdapter(sess.AgentId); ok {
			if mgr, ok := adp.(adapter.SessionManager); ok {
				u, err := mgr.UpdateSession(ctx, sessionID, patch)
				if err != nil {
					return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
				}
				updated = u
			}
		}

		if updated == nil {
			updated = cloneSession(sess)
		}
		if req.Title != nil {
			updated.Title = strings.TrimSpace(*req.Title)
		}
		if req.Pinned != nil {
			updated.Pinned = *req.Pinned
		}
		if req.Starred != nil {
			updated.Starred = *req.Starred
		}
		if req.Archived != nil {
			updated.Archived = *req.Archived
		}
		updated.UpdatedAtMs = time.Now().UnixMilli()

		if err := g.UpsertSession(updated); err != nil {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}
		canonical, _ := g.store.GetSession(sessionID)
		if canonical == nil {
			canonical = updated
		}
		return &conduitv2.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body: &conduitv2.CommandResult_UpdateSession{
				UpdateSession: &conduitv2.UpdateSessionResponse{Session: canonical},
			},
		}
	})
}

func (g *Gateway) handleDeleteSession(ctx context.Context, cmd *conduitv2.Command, req *conduitv2.DeleteSessionRequest) *conduitv2.CommandResult {
	cmdID := cmd.CmdId
	if req == nil || strings.TrimSpace(req.SessionId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id")
	}
	sessionID := strings.TrimSpace(req.SessionId)
	return g.withIdempotency(cmd, sessionID, "delete_session", func() *conduitv2.CommandResult {
		sess, err := g.store.GetSession(sessionID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
			}
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}

		remoteDeleted := false
		if adp, ok := g.getAdapter(sess.AgentId); ok {
			if mgr, ok := adp.(adapter.SessionManager); ok {
				rd, err := mgr.DeleteSession(ctx, sessionID, req.LocalOnly)
				if err != nil && !req.LocalOnly {
					return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
				}
				remoteDeleted = rd
			}
		}

		_ = g.store.MarkSessionDismissed(sessionID, time.Now().UnixMilli())
		g.cancelQueueTimer(sessionID)
		g.deleteActor(sessionID)
		_ = g.store.DeleteSessionCascade(sessionID)
		g.hostHub.PublishSessionDeleted(sessionID, remoteDeleted)

		return &conduitv2.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body: &conduitv2.CommandResult_DeleteSession{
				DeleteSession: &conduitv2.DeleteSessionResponse{
					SessionId:     sessionID,
					Deleted:       true,
					RemoteDeleted: remoteDeleted,
				},
			},
		}
	})
}

func (g *Gateway) handleAttachSession(ctx context.Context, conn *transport.Conn, cmdID string, req *conduitv2.AttachSessionRequest) *conduitv2.CommandResult {
	if req == nil || strings.TrimSpace(req.SessionId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id")
	}
	sessionID := strings.TrimSpace(req.SessionId)
	sess, err := g.store.GetSession(sessionID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
		}
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}

	// Lazily hydrate historical transcript events if supported by the adapter.
	if adp, ok := g.getAdapter(sess.AgentId); ok {
		if hydrator, ok := adp.(adapter.SessionHydrator); ok {
			if err := hydrator.HydrateSession(ctx, sessionID); err != nil {
				g.log.Warn("hydrate session failed", "session_id", sessionID, "err", err)
			}
			if refreshed, err := g.store.GetSession(sessionID); err == nil {
				sess = refreshed
			}
		}
	}

	g.hub.FlushSessionDeltas(sessionID)
	if act, err := g.getOrLoadActor(sessionID); err == nil {
		sess = act.Snapshot()
	}

	maxReplay := req.MaxReplayEvents
	if maxReplay == 0 {
		maxReplay = 200
	}

	headSeq := sess.HeadSeq
	gap := uint64(0)
	if headSeq > req.AfterSeq {
		gap = headSeq - req.AfterSeq
	}
	willSnapshot := req.PreferSnapshot || (req.AfterSeq == 0 && headSeq > 0) || gap > uint64(maxReplay)

	var replayFrom, replayTo uint64
	if !willSnapshot && headSeq > req.AfterSeq {
		replayFrom = req.AfterSeq + 1
		replayTo = headSeq
	}

	// Register a paused subscription BEFORE building snapshot/replay so no live events are
	// missed AND no live events can overtake CommandResult -> Snapshot/Replay -> ReplayComplete.
	var sub *subscriber
	if conn != nil {
		sub = g.hub.SubscribePaused(sessionID, conn)
	}
	if adp, ok := g.getAdapter(sess.AgentId); ok {
		if watcher, ok := adp.(adapter.SessionWatcher); ok {
			watcher.OnSessionAttached(sessionID)
		}
	}

	var snap *conduitv2.SessionSnapshot
	var replayEvents []*conduitv2.SessionEvent
	replayToSeq := headSeq

	if willSnapshot {
		if built, sErr := g.loadOrBuildSnapshot(sess); sErr == nil && built != nil {
			snap = built
			replayToSeq = built.SnapshotSeq
		}
	} else if replayFrom > 0 && replayTo >= replayFrom {
		if evs, eErr := g.store.ListEventsRange(sessionID, replayFrom, replayTo); eErr == nil {
			replayEvents = evs
			if len(evs) > 0 {
				replayToSeq = evs[len(evs)-1].Seq
			}
		}
	}

	res := &conduitv2.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv2.CommandResult_AttachSession{
			AttachSession: &conduitv2.AttachSessionResponse{
				Session:          sess,
				HeadSeq:          replayToSeq,
				WillSendSnapshot: snap != nil,
				ReplayFromSeq:    replayFrom,
				ReplayToSeq:      replayTo,
			},
		},
	}

	if conn == nil {
		return res
	}

	// Strict synchronous wire order:
	// 1) CommandResult(AttachSession)
	// 2) SessionSnapshot (or replayed SessionEvents)
	// 3) ReplayComplete(replayToSeq)
	// 4) Release paused live subscriber (skipping any buffered events <= replayToSeq)
	sendFailed := false
	if err := conn.Send(&conduitv2.WireEnvelope{
		V: transport.ProtocolVersion,
		Message: &conduitv2.WireEnvelope_CommandResult{
			CommandResult: res,
		},
	}); err != nil {
		sendFailed = true
	}

	if !sendFailed {
		if snap != nil {
			if err := conn.Send(&conduitv2.WireEnvelope{
				V: transport.ProtocolVersion,
				Message: &conduitv2.WireEnvelope_SessionSnapshot{
					SessionSnapshot: snap,
				},
			}); err != nil {
				sendFailed = true
			}
		} else if len(replayEvents) > 0 {
			for _, ev := range replayEvents {
				if err := conn.Send(&conduitv2.WireEnvelope{
					V: transport.ProtocolVersion,
					Message: &conduitv2.WireEnvelope_SessionEvent{
						SessionEvent: ev,
					},
				}); err != nil {
					sendFailed = true
					break
				}
			}
		}
	}

	if !sendFailed {
		if err := conn.Send(&conduitv2.WireEnvelope{
			V: transport.ProtocolVersion,
			Message: &conduitv2.WireEnvelope_ReplayComplete{
				ReplayComplete: &conduitv2.ReplayComplete{
					SessionId:   sessionID,
					ReplayToSeq: replayToSeq,
				},
			},
		}); err != nil {
			sendFailed = true
		}
	}

	if sendFailed {
		g.hub.Unsubscribe(sessionID, conn.ID())
		return nil
	}
	if sub != nil {
		sub.Release(replayToSeq)
	}
	// CommandResult was already transmitted synchronously before Snapshot/ReplayComplete.
	return nil
}

func (g *Gateway) handleDetachSession(conn *transport.Conn, cmdID string, req *conduitv2.DetachSessionRequest) *conduitv2.CommandResult {
	if req == nil || strings.TrimSpace(req.SessionId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id")
	}
	stillHasSubs := g.hub.Unsubscribe(req.SessionId, conn.ID())
	if !stillHasSubs {
		if sess, err := g.store.GetSession(req.SessionId); err == nil {
			if adp, ok := g.getAdapter(sess.AgentId); ok {
				if watcher, ok := adp.(adapter.SessionWatcher); ok {
					watcher.OnSessionDetached(req.SessionId)
				}
			}
		}
	}
	return &conduitv2.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv2.CommandResult_DetachSession{
			DetachSession: &conduitv2.DetachSessionResponse{SessionId: req.SessionId},
		},
	}
}

func (g *Gateway) handleFetchHistoryPage(ctx context.Context, cmdID string, req *conduitv2.FetchHistoryPageRequest) *conduitv2.CommandResult {
	if req == nil || strings.TrimSpace(req.SessionId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id")
	}
	sess, err := g.store.GetSession(req.SessionId)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
		}
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	adp, ok := g.getAdapter(sess.AgentId)
	if !ok {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE, "agent not available")
	}
	paginator, ok := adp.(adapter.HistoryPaginator)
	if !ok {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_UNSUPPORTED_CAPABILITY, "agent does not support history pagination")
	}
	limit := int(req.Limit)
	if limit <= 0 {
		limit = 30
	}
	page, err := paginator.FetchOlderHistory(ctx, req.SessionId, req.BeforeCursor, limit)
	if err != nil {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	return &conduitv2.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv2.CommandResult_FetchHistoryPage{
			FetchHistoryPage: &conduitv2.FetchHistoryPageResponse{
				Items:      page.Items,
				HasMore:    page.HasMore,
				NextCursor: page.NextCursor,
			},
		},
	}
}

func (g *Gateway) handleSendTurn(ctx context.Context, cmd *conduitv2.Command, req *conduitv2.SendTurnRequest) *conduitv2.CommandResult {
	if req == nil || strings.TrimSpace(req.SessionId) == "" {
		return errResult(cmd.CmdId, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id")
	}
	return g.withIdempotency(cmd, req.SessionId, "send_turn", func() *conduitv2.CommandResult {
		return g.dispatchSendTurn(ctx, cmd.CmdId, req)
	})
}

func (g *Gateway) dispatchSendTurn(ctx context.Context, cmdID string, req *conduitv2.SendTurnRequest) *conduitv2.CommandResult {
	sess, err := g.store.GetSession(req.SessionId)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
		}
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	adp, ok := g.getAdapter(sess.AgentId)
	if !ok {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE, "agent not available")
	}

	// Mark explicit STARTING state before calling adapter so concurrent refreshes never flicker back to IDLE.
	nowMs := time.Now().UnixMilli()
	provisionalTurnID := "turn_" + uuid.NewString()[:8]
	prevStatus := sess.GetActivity().GetStatus()
	if act, err := g.getOrLoadActor(req.SessionId); err == nil {
		prevStatus = act.Snapshot().GetActivity().GetStatus()
		startingSess := act.MarkStarting(provisionalTurnID, nowMs, defaultStartingTTL)
		_ = g.store.UpsertSession(startingSess)
		g.hostHub.PublishSessionUpserted(startingSess)
	}

	turnID, err := adp.SendTurn(ctx, req.SessionId, req)
	if err != nil {
		// Explicitly abort STARTING on immediate adapter rejection so session doesn't get stuck RUNNING.
		if act, aErr := g.getOrLoadActor(req.SessionId); aErr == nil {
			reverted := act.AbortStarting(prevStatus, time.Now().UnixMilli())
			_ = g.store.UpsertSession(reverted)
			g.hostHub.PublishSessionUpserted(reverted)
		}
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}

	if turnID == "" {
		turnID = provisionalTurnID
	}
	fresh, _ := g.store.GetSession(req.SessionId)
	var acceptedSeq uint64
	if fresh != nil {
		acceptedSeq = fresh.HeadSeq
	}
	return &conduitv2.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv2.CommandResult_SendTurn{
			SendTurn: &conduitv2.SendTurnResponse{
				TurnId:      turnID,
				AcceptedSeq: acceptedSeq,
			},
		},
	}
}

func (g *Gateway) handleCancelTurn(ctx context.Context, cmdID string, req *conduitv2.CancelTurnRequest) *conduitv2.CommandResult {
	if req == nil || strings.TrimSpace(req.SessionId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id")
	}
	sess, err := g.store.GetSession(req.SessionId)
	if err != nil {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
	}
	adp, ok := g.getAdapter(sess.AgentId)
	if !ok {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE, "agent not available")
	}
	accepted, msg, err := adp.CancelTurn(ctx, req.SessionId, req.TurnId, req.Reason)
	if err != nil {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	return &conduitv2.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv2.CommandResult_CancelTurn{
			CancelTurn: &conduitv2.CancelTurnResponse{
				Accepted: accepted,
				Message:  msg,
			},
		},
	}
}

func (g *Gateway) handleDecideApproval(ctx context.Context, conn *transport.Conn, cmdID string, req *conduitv2.DecideApprovalRequest) *conduitv2.CommandResult {
	if req == nil || req.Decision == nil || strings.TrimSpace(req.Decision.ApprovalId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing approval decision")
	}
	resolvedBy := "mobile"
	if conn != nil && conn.DeviceID() != "" {
		resolvedBy = fmt.Sprintf("mobile:%s(%s)", conn.DeviceName(), conn.DeviceID()[:min(8, len(conn.DeviceID()))])
	}
	nowMs := time.Now().UnixMilli()
	resp, transitioned, err := g.store.ResolveApprovalCAS(cmdID, req.Decision, resolvedBy, nowMs)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, "approval not found")
		}
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, err.Error())
	}

	if transitioned && resp.Approval != nil {
		a := resp.Approval
		pending, _ := g.store.ListPendingApprovals(a.SessionId)
		if act, err := g.getOrLoadActor(a.SessionId); err == nil {
			updated := act.SetPendingApprovalCount(int32(len(pending)), nowMs)
			_ = g.store.UpsertSession(updated)
			g.hostHub.PublishSessionUpserted(updated)
		}
		_, _ = g.PublishEvent(&conduitv2.SessionEvent{
			SchemaVersion: 2,
			SessionId:     a.SessionId,
			TsMs:          nowMs,
			TurnId:        a.TurnId,
			Payload: &conduitv2.SessionEvent_ApprovalResolved{
				ApprovalResolved: &conduitv2.ApprovalResolvedEvent{Approval: a},
			},
		})
		g.hostHub.PublishApprovalUpdated(a, int32(len(pending)), g.countTotalPendingApprovals())

		if sess, err := g.store.GetSession(a.SessionId); err == nil {
			if adp, ok := g.getAdapter(sess.AgentId); ok {
				if err := adp.OnApprovalResolved(ctx, a); err != nil {
					g.log.Warn("adapter OnApprovalResolved error", "approval_id", a.ApprovalId, "err", err)
				}
			}
		}
	}

	if resp.Conflict {
		return &conduitv2.CommandResult{
			CmdId: cmdID,
			Ok:    false,
			Error: &conduitv2.ProtocolError{
				Code:    conduitv2.ErrorCode_ERROR_CODE_CONFLICT,
				Message: "approval already resolved or version mismatch",
			},
			Body: &conduitv2.CommandResult_DecideApproval{DecideApproval: resp},
		}
	}

	return &conduitv2.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body:  &conduitv2.CommandResult_DecideApproval{DecideApproval: resp},
	}
}

func (g *Gateway) handleFetchBlob(cmdID string, req *conduitv2.FetchBlobRequest) *conduitv2.CommandResult {
	if req == nil || strings.TrimSpace(req.BlobId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing blob_id")
	}
	if diskPath, mimeType, ok := g.lookupDiskBlob(req.BlobId); ok {
		return g.handleFetchDiskBlob(cmdID, req, diskPath, mimeType)
	}
	b, err := g.store.GetBlob(req.BlobId)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, "blob not found")
		}
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	total := uint64(len(b.Data))
	offset := req.Offset
	if offset > total {
		offset = total
	}
	maxBytes := uint64(req.MaxBytes)
	if maxBytes == 0 || maxBytes > MaxStreamingBlobChunk {
		maxBytes = DefaultStreamingBlobChunk
	}
	end := offset + maxBytes
	if end > total {
		end = total
	}
	return &conduitv2.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv2.CommandResult_FetchBlob{
			FetchBlob: &conduitv2.FetchBlobResponse{
				BlobId:     b.BlobID,
				MimeType:   b.MimeType,
				Data:       b.Data[offset:end],
				TotalSize:  total,
				NextOffset: end,
				Eof:        end >= total,
			},
		},
	}
}

func (g *Gateway) handleGetControlCatalog(ctx context.Context, cmdID string, req *conduitv2.GetControlCatalogRequest) *conduitv2.CommandResult {
	if req == nil {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing request")
	}
	agentID := strings.TrimSpace(req.AgentId)
	if agentID == "" && strings.TrimSpace(req.SessionId) != "" {
		if sess, err := g.store.GetSession(req.SessionId); err == nil {
			agentID = sess.AgentId
		}
	}
	adp, ok := g.getAdapter(agentID)
	if !ok {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE, fmt.Sprintf("agent %q not found", agentID))
	}
	prov, ok := adp.(adapter.ControlCatalogProvider)
	if !ok {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_UNSUPPORTED_CAPABILITY, "agent does not expose control catalog")
	}
	cat, err := prov.GetControlCatalog(ctx, req)
	if err != nil {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	// Synthesize gateway-builtin /cancel slash command whenever the session/agent supports Interrupt.
	if cat != nil {
		canInterrupt := adp.Info().GetDefaultCapabilities().GetInterrupt() != conduitv2.InterruptCapability_INTERRUPT_CAPABILITY_NONE
		if req.SessionId != "" {
			if sess, sErr := g.store.GetSession(req.SessionId); sErr == nil && sess.GetCapabilities() != nil {
				canInterrupt = sess.GetCapabilities().GetInterrupt() != conduitv2.InterruptCapability_INTERRUPT_CAPABILITY_NONE
			}
		}
		if canInterrupt {
			hasCancel := false
			for _, sc := range cat.SlashCommands {
				if strings.EqualFold(sc.Name, "cancel") {
					hasCancel = true
					break
				}
			}
			if !hasCancel {
				cat.SlashCommands = append(cat.SlashCommands, &conduitv2.SlashCommand{
					Name:          "cancel",
					Description:   "中断当前正在运行的执行轮次",
					UsageHint:     "/cancel",
					ExecutionMode: conduitv2.SlashCommandExecutionMode_SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION,
					Behavior:      conduitv2.SlashCommandBehavior_SLASH_COMMAND_BEHAVIOR_IMMEDIATE_SEND,
					Source:        conduitv2.SlashCommandSource_SLASH_COMMAND_SOURCE_GATEWAY_BUILTIN,
					Available:     true,
				})
			}
		}
	}
	if cat != nil && !req.ForceRefresh && req.KnownRevision != "" && req.KnownRevision == cat.Revision {
		return &conduitv2.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body: &conduitv2.CommandResult_GetControlCatalog{
				GetControlCatalog: &conduitv2.GetControlCatalogResponse{
					Catalog: &conduitv2.ControlCatalog{
						AgentId:     cat.AgentId,
						SessionId:   cat.SessionId,
						Revision:    cat.Revision,
						NotModified: true,
					},
				},
			},
		}
	}
	return &conduitv2.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv2.CommandResult_GetControlCatalog{
			GetControlCatalog: &conduitv2.GetControlCatalogResponse{Catalog: cat},
		},
	}
}

func (g *Gateway) handleUpdateSessionConfig(ctx context.Context, cmd *conduitv2.Command, req *conduitv2.UpdateSessionConfigRequest) *conduitv2.CommandResult {
	cmdID := cmd.CmdId
	if req == nil || strings.TrimSpace(req.SessionId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id")
	}
	return g.withIdempotency(cmd, req.SessionId, "update_session_config", func() *conduitv2.CommandResult {
		sess, err := g.store.GetSession(req.SessionId)
		if err != nil {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
		}
		adp, ok := g.getAdapter(sess.AgentId)
		if !ok {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE, "agent not available")
		}
		updater, ok := adp.(adapter.SessionConfigUpdater)
		if !ok {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_UNSUPPORTED_CAPABILITY, "agent does not support session config updates")
		}
		// Enforce server-side catalog validation (model existence & high-risk confirmation guardrail).
		if prov, ok := adp.(adapter.ControlCatalogProvider); ok {
			if cat, err := prov.GetControlCatalog(ctx, &conduitv2.GetControlCatalogRequest{AgentId: sess.AgentId, SessionId: req.SessionId}); err == nil && cat != nil {
				if req.Model != nil && req.Model.ModelId != "" && len(cat.Models) > 0 {
					found := false
					for _, m := range cat.Models {
						if m.ModelId == req.Model.ModelId {
							found = true
							break
						}
					}
					if !found {
						return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("unknown model %q", req.Model.ModelId))
					}
				}
				if !req.Confirmed && len(req.Settings) > 0 {
					for _, sv := range req.Settings {
						for _, desc := range cat.Settings {
							if desc.Key != sv.Key {
								continue
							}
							for _, opt := range desc.Options {
								if opt.Value == sv.Value && opt.RequiresConfirmation {
									return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_FORBIDDEN, fmt.Sprintf("setting %s=%s requires explicit confirmation (confirmed=true)", sv.Key, sv.Value))
								}
							}
						}
					}
				}
			}
		}
		resp, err := updater.UpdateSessionConfig(ctx, req)
		if err != nil {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}
		if resp != nil && resp.Session != nil {
			_ = g.UpsertSession(resp.Session)
			_, _ = g.PublishEvent(&conduitv2.SessionEvent{
				SchemaVersion: 2,
				SessionId:     req.SessionId,
				TsMs:          time.Now().UnixMilli(),
				Payload: &conduitv2.SessionEvent_SessionControlsChanged{
					SessionControlsChanged: &conduitv2.SessionControlsChangedEvent{
						Session:         resp.Session,
						ActiveModel:     resp.ActiveModel,
						ActiveSettings:  resp.ActiveSettings,
						ControlRevision: resp.ControlRevision,
					},
				},
			})
		}
		return &conduitv2.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body: &conduitv2.CommandResult_UpdateSessionConfig{
				UpdateSessionConfig: resp,
			},
		}
	})
}

func (g *Gateway) handleExecuteSlashCommand(ctx context.Context, cmd *conduitv2.Command, req *conduitv2.ExecuteSlashCommandRequest) *conduitv2.CommandResult {
	cmdID := cmd.CmdId
	if req == nil || strings.TrimSpace(req.SessionId) == "" || strings.TrimSpace(req.CommandName) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id or command_name")
	}
	return g.withIdempotency(cmd, req.SessionId, "execute_slash_command", func() *conduitv2.CommandResult {
		sess, err := g.store.GetSession(req.SessionId)
		if err != nil {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
		}
		adp, ok := g.getAdapter(sess.AgentId)
		if !ok {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE, "agent not available")
		}
		cmdName := strings.TrimPrefix(strings.TrimSpace(req.CommandName), "/")
		if strings.EqualFold(cmdName, "cancel") {
			accepted, msg, err := adp.CancelTurn(ctx, req.SessionId, "", req.Arguments)
			if err != nil {
				return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
			}
			return &conduitv2.CommandResult{
				CmdId: cmdID,
				Ok:    true,
				Body: &conduitv2.CommandResult_ExecuteSlashCommand{
					ExecuteSlashCommand: &conduitv2.ExecuteSlashCommandResponse{
						Accepted: accepted,
						Message:  msg,
					},
				},
			}
		}
		exec, ok := adp.(adapter.SlashCommandExecutor)
		if !ok {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_UNSUPPORTED_CAPABILITY, "agent does not support slash commands")
		}
		if !req.Confirmed {
			if prov, ok := adp.(adapter.ControlCatalogProvider); ok {
				if cat, err := prov.GetControlCatalog(ctx, &conduitv2.GetControlCatalogRequest{AgentId: sess.AgentId, SessionId: req.SessionId}); err == nil && cat != nil {
					cmdName := strings.TrimPrefix(strings.TrimSpace(req.CommandName), "/")
					for _, sc := range cat.SlashCommands {
						if strings.EqualFold(sc.Name, cmdName) && sc.RequiresConfirmation {
							return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_FORBIDDEN, fmt.Sprintf("slash command /%s requires explicit confirmation (confirmed=true)", sc.Name))
						}
					}
				}
			}
		}
		resp, err := exec.ExecuteSlashCommand(ctx, req)
		if err != nil {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}
		if resp != nil {
			if resp.UpdatedSession != nil {
				_ = g.UpsertSession(resp.UpdatedSession)
			}
			if resp.CreatedSession != nil {
				_ = g.UpsertSession(resp.CreatedSession)
			}
		}
		return &conduitv2.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body: &conduitv2.CommandResult_ExecuteSlashCommand{
				ExecuteSlashCommand: resp,
			},
		}
	})
}

func (g *Gateway) handleGetSubagentGraph(ctx context.Context, cmdID string, req *conduitv2.GetSubagentGraphRequest) *conduitv2.CommandResult {
	if req == nil || strings.TrimSpace(req.SessionId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id")
	}
	sess, err := g.store.GetSession(req.SessionId)
	if err != nil {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
	}
	adp, ok := g.getAdapter(sess.AgentId)
	if !ok {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE, "agent not available")
	}
	prov, ok := adp.(adapter.SubagentGraphProvider)
	if !ok {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_UNSUPPORTED_CAPABILITY, "agent does not expose subagent graph")
	}
	graph, err := prov.GetSubagentGraph(ctx, req.SessionId, req.BoardLimit)
	if err != nil {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	return &conduitv2.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv2.CommandResult_GetSubagentGraph{
			GetSubagentGraph: &conduitv2.GetSubagentGraphResponse{Graph: graph},
		},
	}
}

func (g *Gateway) handleInvokeExtension(ctx context.Context, cmdID string, req *conduitv2.InvokeExtensionRequest) *conduitv2.CommandResult {
	if req == nil || strings.TrimSpace(req.Namespace) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing namespace")
	}
	if strings.TrimSpace(req.SessionId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id for vendor extension")
	}
	sess, err := g.store.GetSession(req.SessionId)
	if err != nil {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
	}
	adp, ok := g.getAdapter(sess.AgentId)
	if !ok {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE, "agent not available")
	}
	out, err := adp.InvokeExtension(ctx, req.SessionId, req.Namespace, req.Method, req.PayloadJson)
	if err != nil {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	return &conduitv2.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv2.CommandResult_InvokeExtension{
			InvokeExtension: &conduitv2.InvokeExtensionResponse{PayloadJson: out},
		},
	}
}

func errResult(cmdID string, code conduitv2.ErrorCode, msg string) *conduitv2.CommandResult {
	return &conduitv2.CommandResult{
		CmdId: cmdID,
		Ok:    false,
		Error: &conduitv2.ProtocolError{
			Code:    code,
			Message: msg,
		},
	}
}
