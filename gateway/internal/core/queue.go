package core

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	conduitv1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v1"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
)

const DefaultQueueDebounce = 1 * time.Second

type queueAttachmentDTO struct {
	BlobID    string `json:"blob_id"`
	Filename  string `json:"filename"`
	MimeType  string `json:"mime_type"`
	SizeBytes int64  `json:"size_bytes"`
	FilePath  string `json:"file_path,omitempty"`
}

type queueItemDTO struct {
	QueueID               string               `json:"queue_id"`
	SessionID             string               `json:"session_id"`
	Prompt                string               `json:"prompt"`
	AttachmentBlobIDs     []string             `json:"attachment_blob_ids,omitempty"`
	Attachments           []queueAttachmentDTO `json:"attachments,omitempty"`
	ModelOverridePbB64    string               `json:"model_override_pb_b64,omitempty"`
	SettingOverridesPbB64 []string             `json:"setting_overrides_pb_b64,omitempty"`
	Position              int64                `json:"position"`
	CreatedAtMs           int64                `json:"created_at_ms"`
}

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

func (g *Gateway) queuedMessageToDTO(m *store.QueuedMessage) queueItemDTO {
	var blobs []string
	if m.AttachmentBlobIDsJSON != "" {
		_ = json.Unmarshal([]byte(m.AttachmentBlobIDsJSON), &blobs)
	}
	var atts []queueAttachmentDTO
	for _, bid := range blobs {
		if rec, err := g.store.GetBlobFile(bid); err == nil && rec != nil {
			atts = append(atts, queueAttachmentDTO{
				BlobID:    rec.BlobID,
				Filename:  rec.Filename,
				MimeType:  rec.MimeType,
				SizeBytes: rec.SizeBytes,
				FilePath:  rec.FilePath,
			})
		} else {
			atts = append(atts, queueAttachmentDTO{
				BlobID:   bid,
				Filename: bid,
				MimeType: "application/octet-stream",
			})
		}
	}
	dto := queueItemDTO{
		QueueID:           m.QueueID,
		SessionID:         m.SessionID,
		Prompt:            m.Prompt,
		AttachmentBlobIDs: blobs,
		Attachments:       atts,
		Position:          m.Position,
		CreatedAtMs:       m.CreatedAtMs,
	}
	if len(m.ModelOverrideBytes) > 0 {
		dto.ModelOverridePbB64 = base64.StdEncoding.EncodeToString(m.ModelOverrideBytes)
	}
	if len(m.SettingOverridesBytes) > 0 {
		var wrapper conduitv1.SendTurnRequest
		if proto.Unmarshal(m.SettingOverridesBytes, &wrapper) == nil && len(wrapper.SettingOverrides) > 0 {
			for _, sv := range wrapper.SettingOverrides {
				if raw, err := proto.Marshal(sv); err == nil {
					dto.SettingOverridesPbB64 = append(dto.SettingOverridesPbB64, base64.StdEncoding.EncodeToString(raw))
				}
			}
		}
	}
	return dto
}

func queuedMessageToSendTurnReq(m *store.QueuedMessage) *conduitv1.SendTurnRequest {
	req := &conduitv1.SendTurnRequest{
		SessionId: m.SessionID,
		Prompt:    m.Prompt,
	}
	if m.AttachmentBlobIDsJSON != "" {
		var blobs []string
		if json.Unmarshal([]byte(m.AttachmentBlobIDsJSON), &blobs) == nil {
			req.AttachmentBlobIds = blobs
		}
	}
	if len(m.ModelOverrideBytes) > 0 {
		var ms conduitv1.ModelSelection
		if proto.Unmarshal(m.ModelOverrideBytes, &ms) == nil {
			req.ModelOverride = &ms
		}
	}
	if len(m.SettingOverridesBytes) > 0 {
		var wrapper conduitv1.SendTurnRequest
		if proto.Unmarshal(m.SettingOverridesBytes, &wrapper) == nil {
			req.SettingOverrides = wrapper.SettingOverrides
		}
	}
	return req
}

func (g *Gateway) bumpQueueVersion(sessionID string) uint64 {
	g.queueMu.Lock()
	defer g.queueMu.Unlock()
	if g.queueVersions == nil {
		g.queueVersions = make(map[string]uint64)
	}
	g.queueVersions[sessionID]++
	return g.queueVersions[sessionID]
}

func (g *Gateway) currentQueueVersion(sessionID string) uint64 {
	g.queueMu.Lock()
	defer g.queueMu.Unlock()
	if g.queueVersions == nil {
		return 0
	}
	return g.queueVersions[sessionID]
}

func (g *Gateway) buildQueueStatePayload(sessionID string) (string, error) {
	items, err := g.store.ListQueuedMessages(sessionID)
	if err != nil {
		return "", err
	}
	dtos := make([]queueItemDTO, 0, len(items))
	for _, it := range items {
		dtos = append(dtos, g.queuedMessageToDTO(it))
	}
	paused, reason := g.store.GetQueuePaused(sessionID)
	raw, err := json.Marshal(map[string]any{
		"session_id":    sessionID,
		"queue_version": g.currentQueueVersion(sessionID),
		"queue_count":   len(dtos),
		"paused":        paused,
		"paused_reason": reason,
		"items":         dtos,
	})
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func (g *Gateway) syncSessionQueueMetadata(sessionID string) {
	sess, err := g.store.GetSession(sessionID)
	if err != nil || sess == nil {
		return
	}
	cnt, _ := g.store.CountQueuedMessages(sessionID)
	paused, reason := g.store.GetQueuePaused(sessionID)

	meta := make(map[string]any)
	if strings.TrimSpace(sess.MetadataJson) != "" {
		_ = json.Unmarshal([]byte(sess.MetadataJson), &meta)
	}
	meta["queue_count"] = cnt
	meta["queue_paused"] = paused
	if paused && reason != "" {
		meta["queue_paused_reason"] = reason
	} else {
		delete(meta, "queue_paused_reason")
	}
	raw, _ := json.Marshal(meta)
	sess.MetadataJson = string(raw)
	_ = g.store.UpsertSession(sess)

	_, _ = g.hub.Publish(&conduitv1.SessionEvent{
		SchemaVersion: 1,
		SessionId:     sessionID,
		TsMs:          time.Now().UnixMilli(),
		Payload: &conduitv1.SessionEvent_SessionStateChanged{
			SessionStateChanged: &conduitv1.SessionStateChangedEvent{
				PreviousStatus: sess.Status,
				CurrentStatus:  sess.Status,
				Reason:         fmt.Sprintf("queue_updated:%d", cnt),
				Session:        sess,
			},
		},
	})
}

func (g *Gateway) handleQueueExtension(ctx context.Context, cmdID string, req *conduitv1.InvokeExtensionRequest) *conduitv1.CommandResult {
	sessionID := strings.TrimSpace(req.SessionId)
	if sessionID == "" {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id")
	}
	if _, err := g.store.GetSession(sessionID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
		}
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}

	switch strings.ToLower(strings.TrimSpace(req.Method)) {
	case "list":
		payload, err := g.buildQueueStatePayload(sessionID)
		if err != nil {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}
		return &conduitv1.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body:  &conduitv1.CommandResult_InvokeExtension{InvokeExtension: &conduitv1.InvokeExtensionResponse{PayloadJson: payload}},
		}

	case "enqueue":
		var body struct {
			Prompt                string          `json:"prompt"`
			AttachmentBlobIDs     []string        `json:"attachment_blob_ids"`
			ModelID               string          `json:"model_id"`
			ReasoningEffort       string          `json:"reasoning_effort"`
			ModelOverridePbB64    string          `json:"model_override_pb_b64"`
			SettingOverridesPbB64 json.RawMessage `json:"setting_overrides_pb_b64"`
		}
		if err := json.Unmarshal([]byte(req.PayloadJson), &body); err != nil {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "invalid enqueue payload_json")
		}
		if strings.TrimSpace(body.Prompt) == "" && len(body.AttachmentBlobIDs) == 0 {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "prompt or attachment_blob_ids required")
		}
		if len(body.AttachmentBlobIDs) > MaxAttachmentsPerTurn {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("too many attachments (max %d)", MaxAttachmentsPerTurn))
		}
		blobsJSON, _ := json.Marshal(body.AttachmentBlobIDs)
		var modelBytes []byte
		if body.ModelOverridePbB64 != "" {
			if raw, err := base64.StdEncoding.DecodeString(body.ModelOverridePbB64); err == nil {
				modelBytes = raw
			}
		} else if body.ModelID != "" {
			modelBytes, _ = proto.Marshal(&conduitv1.ModelSelection{
				ModelId:         body.ModelID,
				ReasoningEffort: body.ReasoningEffort,
			})
		}
		var settingBytes []byte
		if len(body.SettingOverridesPbB64) > 0 && string(body.SettingOverridesPbB64) != "null" {
			var listB64 []string
			if json.Unmarshal(body.SettingOverridesPbB64, &listB64) == nil && len(listB64) > 0 {
				var vals []*conduitv1.SettingValue
				for _, item := range listB64 {
					raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(item))
					if err != nil {
						continue
					}
					var sv conduitv1.SettingValue
					if proto.Unmarshal(raw, &sv) == nil && sv.Key != "" {
						vals = append(vals, &sv)
					}
				}
				if len(vals) > 0 {
					settingBytes, _ = proto.Marshal(&conduitv1.SendTurnRequest{SettingOverrides: vals})
				}
			} else {
				var singleB64 string
				if json.Unmarshal(body.SettingOverridesPbB64, &singleB64) == nil && singleB64 != "" {
					if raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(singleB64)); err == nil {
						settingBytes = raw
					}
				}
			}
		}
		msg := &store.QueuedMessage{
			QueueID:               "q_" + uuid.NewString()[:8],
			SessionID:             sessionID,
			Prompt:                body.Prompt,
			AttachmentBlobIDsJSON: string(blobsJSON),
			ModelOverrideBytes:    modelBytes,
			SettingOverridesBytes: settingBytes,
			CreatedAtMs:           time.Now().UnixMilli(),
			State:                 "queued",
		}
		if err := g.store.EnqueueMessage(msg); err != nil {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}
		g.bumpQueueVersion(sessionID)
		g.syncSessionQueueMetadata(sessionID)
		// If session is already IDLE & ready, schedule debounced auto-dequeue.
		g.maybeScheduleDequeue(sessionID)

		payload, _ := g.buildQueueStatePayload(sessionID)
		return &conduitv1.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body:  &conduitv1.CommandResult_InvokeExtension{InvokeExtension: &conduitv1.InvokeExtensionResponse{PayloadJson: payload}},
		}

	case "remove":
		var body struct {
			QueueID string `json:"queue_id"`
		}
		if err := json.Unmarshal([]byte(req.PayloadJson), &body); err != nil || body.QueueID == "" {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing queue_id")
		}
		if _, err := g.store.DeleteQueuedMessage(sessionID, body.QueueID); err != nil {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}
		g.bumpQueueVersion(sessionID)
		g.syncSessionQueueMetadata(sessionID)
		payload, _ := g.buildQueueStatePayload(sessionID)
		return &conduitv1.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body:  &conduitv1.CommandResult_InvokeExtension{InvokeExtension: &conduitv1.InvokeExtensionResponse{PayloadJson: payload}},
		}

	case "flush_now":
		var body struct {
			QueueID string `json:"queue_id"`
		}
		_ = json.Unmarshal([]byte(req.PayloadJson), &body)

		if !g.acquireQueueDispatch(sessionID) {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_CONFLICT, "queue dispatch already in progress")
		}
		defer g.releaseQueueDispatch(sessionID)

		var target *store.QueuedMessage
		var err error
		if body.QueueID != "" {
			target, err = g.store.GetQueuedMessage(sessionID, body.QueueID)
		} else {
			target, err = g.store.PeekNextQueuedMessage(sessionID)
		}
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_NOT_FOUND, "queue is empty")
			}
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}
		_ = g.store.SetQueuePaused(sessionID, false, "")
		sendRes := g.handleSendTurn(ctx, "flush-"+target.QueueID, queuedMessageToSendTurnReq(target))
		if !sendRes.Ok {
			// Preserve queued message in SQLite on failure and pause queue.
			_ = g.store.SetQueuePaused(sessionID, true, sendRes.GetError().GetMessage())
			g.bumpQueueVersion(sessionID)
			g.syncSessionQueueMetadata(sessionID)
			return sendRes
		}
		_, _ = g.store.DeleteQueuedMessage(sessionID, target.QueueID)
		g.bumpQueueVersion(sessionID)
		g.syncSessionQueueMetadata(sessionID)
		payload, _ := g.buildQueueStatePayload(sessionID)
		return &conduitv1.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body:  &conduitv1.CommandResult_InvokeExtension{InvokeExtension: &conduitv1.InvokeExtensionResponse{PayloadJson: payload}},
		}

	case "resume":
		_ = g.store.SetQueuePaused(sessionID, false, "")
		g.bumpQueueVersion(sessionID)
		g.syncSessionQueueMetadata(sessionID)
		g.maybeScheduleDequeue(sessionID)
		payload, _ := g.buildQueueStatePayload(sessionID)
		return &conduitv1.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body:  &conduitv1.CommandResult_InvokeExtension{InvokeExtension: &conduitv1.InvokeExtensionResponse{PayloadJson: payload}},
		}

	default:
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("unknown conduit.queue.v1 method %q", req.Method))
	}
}

// onSessionStatusChanged hooks into Gateway.UpdateSessionStatus to pause on ERROR/CANCELLED
// and trigger 1s debounced auto-dequeue on IDLE.
func (g *Gateway) onSessionStatusChanged(sessionID string, status conduitv1.SessionStatus, reason string) {
	cnt, err := g.store.CountQueuedMessages(sessionID)
	if err != nil || cnt == 0 {
		return
	}
	switch status {
	case conduitv1.SessionStatus_SESSION_STATUS_ERROR, conduitv1.SessionStatus_SESSION_STATUS_CANCELLED:
		g.cancelQueueTimer(sessionID)
		pauseReason := reason
		if pauseReason == "" {
			pauseReason = "上一轮异常结束，已暂停自动出列"
		}
		_ = g.store.SetQueuePaused(sessionID, true, pauseReason)
		g.bumpQueueVersion(sessionID)
		g.syncSessionQueueMetadata(sessionID)
	case conduitv1.SessionStatus_SESSION_STATUS_IDLE:
		g.maybeScheduleDequeue(sessionID)
	default:
		// RUNNING / WAITING_APPROVAL: cancel any pending debounce timer.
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
	if paused, _ := g.store.GetQueuePaused(sessionID); paused {
		return
	}
	cnt, err := g.store.CountQueuedMessages(sessionID)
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
	sess, err := g.store.GetSession(sessionID)
	if err != nil || sess == nil {
		return false
	}
	if sess.Status != conduitv1.SessionStatus_SESSION_STATUS_IDLE {
		return false
	}
	if sess.PendingApprovalCount > 0 {
		return false
	}
	if hasPending, _ := g.HasPendingApprovals(sessionID); hasPending {
		return false
	}
	if strings.TrimSpace(sess.MetadataJson) != "" {
		var meta map[string]any
		if json.Unmarshal([]byte(sess.MetadataJson), &meta) == nil {
			if v, ok := meta["active_subagents"].(float64); ok && v > 0 {
				return false
			}
		}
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
	if !g.acquireQueueDispatch(sessionID) {
		return
	}
	defer g.releaseQueueDispatch(sessionID)

	if paused, _ := g.store.GetQueuePaused(sessionID); paused {
		return
	}
	if !g.isSessionIdleAndClear(sessionID) {
		return
	}
	msg, err := g.store.PeekNextQueuedMessage(sessionID)
	if err != nil {
		return
	}
	res := g.handleSendTurn(context.Background(), "queue-"+msg.QueueID, queuedMessageToSendTurnReq(msg))
	if res.Ok {
		_, _ = g.store.DeleteQueuedMessage(sessionID, msg.QueueID)
	} else {
		// Preserve queued message in SQLite on SendTurn failure and pause queue.
		_ = g.store.SetQueuePaused(sessionID, true, res.GetError().GetMessage())
	}
	g.bumpQueueVersion(sessionID)
	g.syncSessionQueueMetadata(sessionID)
}
