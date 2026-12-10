package core

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/google/uuid"
)

const DefaultQueueDebounce = 1 * time.Second

func (g *Gateway) queueDebounce() time.Duration {
	g.queueMu.Lock()
	d := g.queueDebounceDur
	g.queueMu.Unlock()
	if d > 0 {
		return d
	}
	return DefaultQueueDebounce
}

// SetQueueDebounce overrides the IDLE auto-dequeue debounce (used in tests).
func (g *Gateway) SetQueueDebounce(d time.Duration) {
	g.queueMu.Lock()
	g.queueDebounceDur = d
	g.queueMu.Unlock()
}

func (g *Gateway) stopAllQueueTimers() {
	g.queueMu.Lock()
	for sid, t := range g.queueTimers {
		t.Stop()
		delete(g.queueTimers, sid)
	}
	g.queueMu.Unlock()
}

func queuedRecordToProto(rec *store.QueuedTurnRecord) *conduitv2.QueuedTurn {
	state := conduitv2.QueuedTurnState_QUEUED_TURN_STATE_QUEUED
	switch rec.State {
	case "dispatching":
		state = conduitv2.QueuedTurnState_QUEUED_TURN_STATE_DISPATCHING
	case "paused":
		state = conduitv2.QueuedTurnState_QUEUED_TURN_STATE_PAUSED
	case "failed":
		state = conduitv2.QueuedTurnState_QUEUED_TURN_STATE_FAILED
	}
	return &conduitv2.QueuedTurn{
		QueueId:          rec.QueueID,
		SessionId:        rec.SessionID,
		Prompt:           rec.Prompt,
		Attachments:      rec.Attachments,
		ModelOverride:    rec.ModelOverride,
		SettingOverrides: rec.SettingOverrides,
		Position:         rec.Position,
		CreatedAtMs:      rec.CreatedAtMs,
		State:            state,
	}
}

func queuedRecordToSendTurnReq(rec *store.QueuedTurnRecord) *conduitv2.SendTurnRequest {
	blobIDs := make([]string, 0, len(rec.Attachments))
	for _, a := range rec.Attachments {
		if a != nil && a.BlobId != "" {
			blobIDs = append(blobIDs, a.BlobId)
		}
	}
	return &conduitv2.SendTurnRequest{
		SessionId:         rec.SessionID,
		Prompt:            rec.Prompt,
		AttachmentBlobIds: blobIDs,
		ModelOverride:     rec.ModelOverride,
		SettingOverrides:  rec.SettingOverrides,
	}
}

func (g *Gateway) buildQueueState(sessionID string) *conduitv2.QueueState {
	recs, _ := g.store.ListQueuedTurns(sessionID)
	items := make([]*conduitv2.QueuedTurn, 0, len(recs))
	for _, r := range recs {
		items = append(items, queuedRecordToProto(r))
	}
	meta := g.store.GetQueueMeta(sessionID)
	return &conduitv2.QueueState{
		SessionId:    sessionID,
		Items:        items,
		Paused:       meta.Paused,
		PausedReason: meta.PausedReason,
		QueueVersion: meta.QueueVersion,
	}
}

func (g *Gateway) syncQueueStateAndBroadcast(sessionID string) *conduitv2.QueueState {
	qs := g.buildQueueState(sessionID)
	summary := &conduitv2.QueueSummary{
		Count:        int32(len(qs.Items)),
		Paused:       qs.Paused,
		PausedReason: qs.PausedReason,
		QueueVersion: qs.QueueVersion,
	}
	if act, err := g.getOrLoadActor(sessionID); err == nil {
		updated := act.SetQueueSummary(summary)
		_ = g.store.UpsertSession(updated)
		g.hostHub.PublishSessionUpserted(updated)
	}
	g.hostHub.PublishQueueUpdated(qs)
	return qs
}

func (g *Gateway) handleListQueuedTurns(cmdID string, req *conduitv2.ListQueuedTurnsRequest) *conduitv2.CommandResult {
	if req == nil || strings.TrimSpace(req.SessionId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id")
	}
	if _, err := g.store.GetSession(req.SessionId); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
		}
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	qs := g.buildQueueState(req.SessionId)
	return &conduitv2.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv2.CommandResult_ListQueuedTurns{
			ListQueuedTurns: &conduitv2.ListQueuedTurnsResponse{Queue: qs},
		},
	}
}

func (g *Gateway) handleEnqueueTurn(cmd *conduitv2.Command, req *conduitv2.EnqueueTurnRequest) *conduitv2.CommandResult {
	cmdID := cmd.CmdId
	if req == nil || strings.TrimSpace(req.SessionId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id")
	}
	sessionID := strings.TrimSpace(req.SessionId)
	if strings.TrimSpace(req.Prompt) == "" && len(req.AttachmentBlobIds) == 0 {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "prompt or attachment_blob_ids required")
	}
	if len(req.AttachmentBlobIds) > MaxAttachmentsPerTurn {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("too many attachments (max %d)", MaxAttachmentsPerTurn))
	}

	return g.withIdempotency(cmd, sessionID, "enqueue_turn", func() *conduitv2.CommandResult {
		if _, err := g.store.GetSession(sessionID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
			}
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}

		atts := make([]*conduitv2.AttachmentRef, 0, len(req.AttachmentBlobIds))
		for _, bid := range req.AttachmentBlobIds {
			if ref, err := g.ResolveAttachmentRef(bid); err == nil && ref != nil {
				atts = append(atts, ref)
			} else {
				atts = append(atts, &conduitv2.AttachmentRef{
					BlobId:   bid,
					Filename: bid,
					MimeType: "application/octet-stream",
				})
			}
		}

		rec := &store.QueuedTurnRecord{
			QueueID:          "q_" + uuid.NewString()[:8],
			SessionID:        sessionID,
			Prompt:           req.Prompt,
			Attachments:      atts,
			ModelOverride:    req.ModelOverride,
			SettingOverrides: req.SettingOverrides,
			CreatedAtMs:      time.Now().UnixMilli(),
			State:            "queued",
		}
		if _, err := g.store.EnqueueTurn(rec); err != nil {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}

		qs := g.syncQueueStateAndBroadcast(sessionID)
		g.maybeScheduleDequeue(sessionID)

		return &conduitv2.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body: &conduitv2.CommandResult_EnqueueTurn{
				EnqueueTurn: &conduitv2.EnqueueTurnResponse{
					QueuedTurn: queuedRecordToProto(rec),
					Queue:      qs,
				},
			},
		}
	})
}

func (g *Gateway) handleRemoveQueuedTurn(cmd *conduitv2.Command, req *conduitv2.RemoveQueuedTurnRequest) *conduitv2.CommandResult {
	cmdID := cmd.CmdId
	if req == nil || strings.TrimSpace(req.SessionId) == "" || strings.TrimSpace(req.QueueId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id or queue_id")
	}
	sessionID := strings.TrimSpace(req.SessionId)
	return g.withIdempotency(cmd, sessionID, "remove_queued_turn", func() *conduitv2.CommandResult {
		if _, _, err := g.store.DeleteQueuedTurn(sessionID, req.QueueId); err != nil {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}
		qs := g.syncQueueStateAndBroadcast(sessionID)
		return &conduitv2.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body: &conduitv2.CommandResult_RemoveQueuedTurn{
				RemoveQueuedTurn: &conduitv2.RemoveQueuedTurnResponse{Queue: qs},
			},
		}
	})
}

func (g *Gateway) handleFlushQueueNow(ctx context.Context, cmd *conduitv2.Command, req *conduitv2.FlushQueueNowRequest) *conduitv2.CommandResult {
	cmdID := cmd.CmdId
	if req == nil || strings.TrimSpace(req.SessionId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id")
	}
	sessionID := strings.TrimSpace(req.SessionId)

	return g.withIdempotency(cmd, sessionID, "flush_queue_now", func() *conduitv2.CommandResult {
		if !g.acquireQueueDispatch(sessionID) {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_CONFLICT, "queue dispatch already in progress")
		}
		defer g.releaseQueueDispatch(sessionID)

		var target *store.QueuedTurnRecord
		var err error
		if strings.TrimSpace(req.QueueId) != "" {
			target, err = g.store.GetQueuedTurn(sessionID, req.QueueId)
		} else {
			target, err = g.store.PeekNextQueuedTurn(sessionID)
		}
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, "queue is empty")
			}
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}

		_, _ = g.store.SetQueuePaused(sessionID, false, "")
		sendRes := g.dispatchSendTurn(ctx, "flush-"+target.QueueID, queuedRecordToSendTurnReq(target))
		if !sendRes.Ok {
			_, _ = g.store.SetQueuePaused(sessionID, true, sendRes.GetError().GetMessage())
			g.syncQueueStateAndBroadcast(sessionID)
			return sendRes
		}

		_, _, _ = g.store.DeleteQueuedTurn(sessionID, target.QueueID)
		qs := g.syncQueueStateAndBroadcast(sessionID)
		return &conduitv2.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body: &conduitv2.CommandResult_FlushQueueNow{
				FlushQueueNow: &conduitv2.FlushQueueNowResponse{
					TurnId: sendRes.GetSendTurn().GetTurnId(),
					Queue:  qs,
				},
			},
		}
	})
}

func (g *Gateway) handleResumeQueue(cmd *conduitv2.Command, req *conduitv2.ResumeQueueRequest) *conduitv2.CommandResult {
	cmdID := cmd.CmdId
	if req == nil || strings.TrimSpace(req.SessionId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id")
	}
	sessionID := strings.TrimSpace(req.SessionId)
	return g.withIdempotency(cmd, sessionID, "resume_queue", func() *conduitv2.CommandResult {
		_, _ = g.store.SetQueuePaused(sessionID, false, "")
		qs := g.syncQueueStateAndBroadcast(sessionID)
		g.maybeScheduleDequeue(sessionID)
		return &conduitv2.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body: &conduitv2.CommandResult_ResumeQueue{
				ResumeQueue: &conduitv2.ResumeQueueResponse{Queue: qs},
			},
		}
	})
}

// onSessionStatusChanged hooks into SessionActor status transitions to pause on ERROR/CANCELLED
// and trigger 1s debounced auto-dequeue on IDLE.
func (g *Gateway) onSessionStatusChanged(sessionID string, status conduitv2.SessionStatus, reason string) {
	cnt, err := g.store.CountQueuedTurns(sessionID)
	if err != nil || cnt == 0 {
		return
	}
	switch status {
	case conduitv2.SessionStatus_SESSION_STATUS_ERROR, conduitv2.SessionStatus_SESSION_STATUS_CANCELLED:
		g.cancelQueueTimer(sessionID)
		pauseReason := reason
		if pauseReason == "" {
			pauseReason = "Previous turn ended abnormally; queue paused"
		}
		_, _ = g.store.SetQueuePaused(sessionID, true, pauseReason)
		g.syncQueueStateAndBroadcast(sessionID)
	case conduitv2.SessionStatus_SESSION_STATUS_IDLE:
		g.maybeScheduleDequeue(sessionID)
	default:
		g.cancelQueueTimer(sessionID)
	}
}

func (g *Gateway) cancelQueueTimer(sessionID string) {
	g.queueMu.Lock()
	if t, ok := g.queueTimers[sessionID]; ok {
		t.Stop()
		delete(g.queueTimers, sessionID)
	}
	g.queueMu.Unlock()
}

func (g *Gateway) maybeScheduleDequeue(sessionID string) {
	if g.store.GetQueueMeta(sessionID).Paused {
		return
	}
	cnt, err := g.store.CountQueuedTurns(sessionID)
	if err != nil || cnt == 0 {
		return
	}
	if !g.isSessionIdleAndClear(sessionID) {
		return
	}

	delay := g.queueDebounce()
	g.queueMu.Lock()
	if g.queueTimers == nil {
		g.queueTimers = make(map[string]*time.Timer)
	}
	if old, ok := g.queueTimers[sessionID]; ok {
		old.Stop()
	}
	g.queueTimers[sessionID] = time.AfterFunc(delay, func() {
		g.queueMu.Lock()
		delete(g.queueTimers, sessionID)
		g.queueMu.Unlock()
		g.tryDequeueNext(sessionID)
	})
	g.queueMu.Unlock()
}

func (g *Gateway) isSessionIdleAndClear(sessionID string) bool {
	act, err := g.getOrLoadActor(sessionID)
	if err != nil {
		return false
	}
	sess := act.Snapshot()
	if sess == nil || sess.Activity == nil {
		return false
	}
	if sess.Activity.Status != conduitv2.SessionStatus_SESSION_STATUS_IDLE {
		return false
	}
	if sess.PendingApprovalCount > 0 || sess.Activity.ActiveSubagents > 0 {
		return false
	}
	if hasPending, _ := g.HasPendingApprovals(sessionID); hasPending {
		return false
	}
	return true
}

func (g *Gateway) acquireQueueDispatch(sessionID string) bool {
	g.queueMu.Lock()
	defer g.queueMu.Unlock()
	if g.queueDispatching == nil {
		g.queueDispatching = make(map[string]bool)
	}
	if g.queueDispatching[sessionID] {
		return false
	}
	g.queueDispatching[sessionID] = true
	return true
}

func (g *Gateway) releaseQueueDispatch(sessionID string) {
	g.queueMu.Lock()
	delete(g.queueDispatching, sessionID)
	g.queueMu.Unlock()
}

func (g *Gateway) tryDequeueNext(sessionID string) {
	if g.ctx.Err() != nil {
		return
	}
	if g.store.GetQueueMeta(sessionID).Paused {
		return
	}
	if !g.isSessionIdleAndClear(sessionID) {
		return
	}
	if !g.acquireQueueDispatch(sessionID) {
		return
	}
	defer g.releaseQueueDispatch(sessionID)

	if !g.isSessionIdleAndClear(sessionID) {
		return
	}
	next, err := g.store.PeekNextQueuedTurn(sessionID)
	if err != nil {
		return
	}
	sendRes := g.dispatchSendTurn(g.ctx, "autoq-"+next.QueueID, queuedRecordToSendTurnReq(next))
	if !sendRes.Ok {
		_, _ = g.store.SetQueuePaused(sessionID, true, sendRes.GetError().GetMessage())
		g.syncQueueStateAndBroadcast(sessionID)
		return
	}
	_, _, _ = g.store.DeleteQueuedTurn(sessionID, next.QueueID)
	g.syncQueueStateAndBroadcast(sessionID)
}
