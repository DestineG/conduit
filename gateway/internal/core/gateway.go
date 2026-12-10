package core

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/adapter"
	conduitv1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v1"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/conduit-dev/conduit/gateway/internal/transport"
	"google.golang.org/protobuf/proto"
)

const GatewayVersion = "0.1.0-phase0"

type Gateway struct {
	store     *store.Store
	hostID    *store.HostIdentity
	hub       *EventHub
	endpoints []*conduitv1.HostEndpoint

	adaptersMu sync.RWMutex
	adapters   map[string]adapter.AgentAdapter

	inboxRoot        string
	uploadMu         sync.Mutex
	uploads          map[string]*activeUpload
	queueMu          sync.Mutex
	queueTimers      map[string]*time.Timer
	queueDispatching map[string]bool
	queueVersions    map[string]uint64
	queueDebounceDur time.Duration

	fileBlobMu        sync.Mutex
	fileBlobs         map[string]*fileBlobEntry
	brainRootOverride string
}

func NewGateway(st *store.Store, hostIdentity *store.HostIdentity, batchWindow time.Duration) *Gateway {
	gw := &Gateway{
		store:            st,
		hostID:           hostIdentity,
		hub:              NewEventHub(st, batchWindow),
		adapters:         make(map[string]adapter.AgentAdapter),
		uploads:          make(map[string]*activeUpload),
		queueTimers:      make(map[string]*time.Timer),
		queueDispatching: make(map[string]bool),
		queueVersions:    make(map[string]uint64),
		fileBlobs:        make(map[string]*fileBlobEntry),
	}
	go func() {
		skip := gw.store.ListAllQueuedAttachmentPaths()
		CleanupOldInboxFilesWithSkip(gw.inboxDir(), InboxRetentionDuration, skip)
		if sessions, err := gw.store.ListSessions(true, "", 0, 0); err == nil {
			seen := make(map[string]bool)
			for _, s := range sessions {
				if s == nil || strings.TrimSpace(s.WorkspaceRoot) == "" {
					continue
				}
				dir := filepath.Join(s.WorkspaceRoot, ".conduit", "inbox")
				if !seen[dir] {
					seen[dir] = true
					CleanupOldInboxFilesWithSkip(dir, InboxRetentionDuration, skip)
				}
			}
		}
	}()
	return gw
}

func (g *Gateway) SetEndpoints(eps []*conduitv1.HostEndpoint) {
	g.endpoints = eps
}

func (g *Gateway) Store() *store.Store          { return g.store }
func (g *Gateway) HostIdentity() *store.HostIdentity { return g.hostID }
func (g *Gateway) Hub() *EventHub               { return g.hub }

func (g *Gateway) RegisterAdapter(ctx context.Context, a adapter.AgentAdapter) error {
	info := a.Info()
	if info == nil || info.AgentId == "" {
		return errors.New("adapter missing agent_id")
	}
	if err := a.Init(ctx, g); err != nil {
		return fmt.Errorf("init adapter %s: %w", info.AgentId, err)
	}
	g.adaptersMu.Lock()
	g.adapters[info.AgentId] = a
	g.adaptersMu.Unlock()

	// Seed initial sessions reported by adapter.
	sessions, err := a.ListSessions(ctx)
	if err == nil {
		for _, s := range sessions {
			_ = g.store.UpsertSession(s)
		}
	}
	return nil
}

func (g *Gateway) getAdapter(agentID string) (adapter.AgentAdapter, bool) {
	g.adaptersMu.RLock()
	defer g.adaptersMu.RUnlock()
	a, ok := g.adapters[agentID]
	return a, ok
}

// AdapterDiagnostics returns generic per-adapter status and diagnostics keyed by agent_id.
func (g *Gateway) AdapterDiagnostics() map[string]any {
	g.adaptersMu.RLock()
	defer g.adaptersMu.RUnlock()

	out := make(map[string]any, len(g.adapters))
	for id, a := range g.adapters {
		info := a.Info()
		entry := map[string]any{
			"available": info.GetAvailable(),
			"version":   info.GetVersion(),
		}
		if dp, ok := a.(adapter.DiagnosticsProvider); ok {
			mode, details := dp.Diagnostics()
			entry["mode"] = mode
			entry["diagnostics"] = details
		} else {
			entry["mode"] = "active"
		}
		out[id] = entry
	}
	return out
}

// RegisteredAdapters returns all registered adapters keyed by agent_id.
func (g *Gateway) RegisteredAdapters() map[string]adapter.AgentAdapter {
	g.adaptersMu.RLock()
	defer g.adaptersMu.RUnlock()
	cp := make(map[string]adapter.AgentAdapter, len(g.adapters))
	for k, v := range g.adapters {
		cp[k] = v
	}
	return cp
}

// CreatePairingTicket generates a single-use pairing secret, persists it in SQLite,
// and returns the conduit://pair?v=1&data=... URI and ticket proto.
func (g *Gateway) CreatePairingTicket(ttl time.Duration) (string, *conduitv1.PairingTicket, error) {
	if ttl <= 0 {
		ttl = 120 * time.Second
	}
	secret, err := transport.RandomBytes(32)
	if err != nil {
		return "", nil, err
	}
	expiresAt := time.Now().Add(ttl).UnixMilli()
	if _, err := g.store.CreatePairingTicket(secret, expiresAt); err != nil {
		return "", nil, err
	}
	ticket := &conduitv1.PairingTicket{
		Version:         transport.ProtocolVersion,
		HostId:          g.hostID.HostID,
		HostDisplayName: g.hostID.DisplayName,
		HostEd25519Pub:  g.hostID.Ed25519Pub,
		PairingSecret:   secret,
		ExpiresAtMs:     expiresAt,
		Endpoints:       g.endpoints,
	}
	uri, err := transport.EncodePairingURI(ticket)
	if err != nil {
		return "", nil, err
	}
	return uri, ticket, nil
}

// --- adapter.EventSink implementation ---

func isActivityActiveStatus(st conduitv1.SessionStatus) bool {
	return st == conduitv1.SessionStatus_SESSION_STATUS_RUNNING ||
		st == conduitv1.SessionStatus_SESSION_STATUS_WAITING_APPROVAL
}

func metaInt64(m map[string]any, key string) int64 {
	if m == nil {
		return 0
	}
	switch v := m[key].(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	case json.Number:
		n, _ := v.Int64()
		return n
	}
	return 0
}

func (g *Gateway) UpsertSession(sess *conduitv1.Session) error {
	if sess == nil {
		return nil
	}
	var oldMeta map[string]any
	if existing, err := g.store.GetSession(sess.SessionId); err == nil && existing != nil && strings.TrimSpace(existing.MetadataJson) != "" {
		_ = json.Unmarshal([]byte(existing.MetadataJson), &oldMeta)
	}

	newMeta := make(map[string]any)
	if strings.TrimSpace(sess.MetadataJson) != "" {
		_ = json.Unmarshal([]byte(sess.MetadataJson), &newMeta)
	}
	changed := false

	// 1. Preserve gateway-owned queue metadata keys so adapter status updates never wipe them.
	if oldMeta != nil {
		for _, k := range []string{"queue_count", "queue_paused", "queue_paused_reason"} {
			if v, ok := oldMeta[k]; ok {
				if _, exists := newMeta[k]; !exists {
					newMeta[k] = v
					changed = true
				}
			}
		}
	}

	// 2. Maintain authoritative activity_started_at_ms across RUNNING/WAITING_APPROVAL and clear on IDLE/terminal.
	if isActivityActiveStatus(sess.Status) {
		newStart := metaInt64(newMeta, "activity_started_at_ms")
		if newStart <= 0 {
			if oldStart := metaInt64(oldMeta, "activity_started_at_ms"); oldStart > 0 {
				newMeta["activity_started_at_ms"] = oldStart
				changed = true
			} else if sess.Status == conduitv1.SessionStatus_SESSION_STATUS_RUNNING {
				newMeta["activity_started_at_ms"] = time.Now().UnixMilli()
				changed = true
			}
		}
	} else {
		if _, exists := newMeta["activity_started_at_ms"]; exists {
			delete(newMeta, "activity_started_at_ms")
			changed = true
		}
	}

	if changed {
		if raw, err := json.Marshal(newMeta); err == nil {
			cloned := proto.Clone(sess).(*conduitv1.Session)
			cloned.MetadataJson = string(raw)
			return g.store.UpsertSession(cloned)
		}
	}
	return g.store.UpsertSession(sess)
}

func (g *Gateway) UpdateSessionStatus(sessionID string, status conduitv1.SessionStatus, reason string) error {
	sess, err := g.store.GetSession(sessionID)
	if err != nil {
		return err
	}
	prev := sess.Status
	nowMs := time.Now().UnixMilli()
	sess.Status = status
	sess.UpdatedAtMs = nowMs

	meta := make(map[string]any)
	if strings.TrimSpace(sess.MetadataJson) != "" {
		_ = json.Unmarshal([]byte(sess.MetadataJson), &meta)
	}
	metaChanged := false
	if status == conduitv1.SessionStatus_SESSION_STATUS_RUNNING {
		if metaInt64(meta, "activity_started_at_ms") <= 0 {
			meta["activity_started_at_ms"] = nowMs
			metaChanged = true
		}
	} else if !isActivityActiveStatus(status) {
		if _, exists := meta["activity_started_at_ms"]; exists {
			delete(meta, "activity_started_at_ms")
			metaChanged = true
		}
	}

	if metaChanged {
		if raw, mErr := json.Marshal(meta); mErr == nil {
			sess.MetadataJson = string(raw)
		}
		if err := g.store.UpsertSession(sess); err != nil {
			return err
		}
	} else {
		if err := g.store.UpdateSessionStatus(sessionID, status, nowMs); err != nil {
			return err
		}
	}

	_, err = g.hub.Publish(&conduitv1.SessionEvent{
		SchemaVersion: 1,
		SessionId:     sessionID,
		TsMs:          nowMs,
		Payload: &conduitv1.SessionEvent_SessionStateChanged{
			SessionStateChanged: &conduitv1.SessionStateChangedEvent{
				PreviousStatus: prev,
				CurrentStatus:  status,
				Reason:         reason,
				Session:        sess,
			},
		},
	})
	g.onSessionStatusChanged(sessionID, status, reason)
	return err
}

func (g *Gateway) PublishEvent(ev *conduitv1.SessionEvent) (uint64, error) {
	return g.hub.Publish(ev)
}

func (g *Gateway) RequestApproval(approval *conduitv1.Approval) (uint64, error) {
	if err := g.store.CreateApproval(approval); err != nil {
		return 0, err
	}
	return g.hub.Publish(&conduitv1.SessionEvent{
		SchemaVersion: 1,
		SessionId:     approval.SessionId,
		TsMs:          time.Now().UnixMilli(),
		TurnId:        approval.TurnId,
		Payload: &conduitv1.SessionEvent_ApprovalRequested{
			ApprovalRequested: &conduitv1.ApprovalRequestedEvent{
				Approval: approval,
			},
		},
	})
}

func (g *Gateway) ExpireApproval(approvalID string, targetState conduitv1.ApprovalState, reason string) (*conduitv1.Approval, error) {
	nowMs := time.Now().UnixMilli()
	appr, transitioned, err := g.store.ExpireApproval(approvalID, targetState, reason, nowMs)
	if err != nil {
		return nil, err
	}
	if transitioned && appr != nil {
		_, _ = g.hub.Publish(&conduitv1.SessionEvent{
			SchemaVersion: 1,
			SessionId:     appr.SessionId,
			TsMs:          nowMs,
			TurnId:        appr.TurnId,
			Payload: &conduitv1.SessionEvent_ApprovalResolved{
				ApprovalResolved: &conduitv1.ApprovalResolvedEvent{
					Approval: appr,
				},
			},
		})
	}
	return appr, nil
}

func (g *Gateway) PutBlob(sessionID, mimeType string, data []byte) (string, error) {
	return g.store.PutBlob(sessionID, mimeType, data)
}

func (g *Gateway) GetTranscriptCursor(sessionID string) (string, int64, int64, bool) {
	c, err := g.store.GetTranscriptCursor(sessionID)
	if err != nil || c == nil {
		return "", 0, 0, false
	}
	return c.Path, c.ForwardOffset, c.OldestOffset, true
}

func (g *Gateway) SaveTranscriptCursor(sessionID, path string, forwardOffset, oldestOffset int64) error {
	return g.store.UpsertTranscriptCursor(&store.TranscriptCursor{
		SessionID:     sessionID,
		Path:          path,
		ForwardOffset: forwardOffset,
		OldestOffset:  oldestOffset,
		UpdatedAtMs:   time.Now().UnixMilli(),
	})
}

func (g *Gateway) CountSessionItemEvents(sessionID string) (int, error) {
	return g.store.CountSessionItemEvents(sessionID)
}

func (g *Gateway) HasPendingApprovals(sessionID string) (bool, error) {
	pending, err := g.store.ListPendingApprovals(sessionID)
	if err != nil {
		return false, err
	}
	return len(pending) > 0, nil
}

func (g *Gateway) ResetSessionEvents(sessionID string) error {
	g.hub.FlushSession(sessionID)
	return g.store.ResetSessionEvents(sessionID)
}

func (g *Gateway) IsSessionDismissed(sessionID string) bool {
	return g.store.IsSessionDismissed(sessionID)
}

func (g *Gateway) ListAgentSessions(agentID string) ([]*conduitv1.Session, error) {
	return g.store.ListSessions(true, agentID, 0, 0)
}

func (g *Gateway) PruneSessionCascade(sessionID string) error {
	g.hub.DetachSession(sessionID)
	return g.store.DeleteSessionCascade(sessionID)
}

// --- transport.Handler implementation ---

func (g *Gateway) HostInfo() *conduitv1.HostInfo {
	g.adaptersMu.RLock()
	agents := make([]*conduitv1.AgentInfo, 0, len(g.adapters))
	for _, a := range g.adapters {
		agents = append(agents, a.Info())
	}
	g.adaptersMu.RUnlock()

	return &conduitv1.HostInfo{
		HostId:          g.hostID.HostID,
		DisplayName:     g.hostID.DisplayName,
		Os:              runtime.GOOS,
		Arch:            runtime.GOARCH,
		GatewayVersion:  GatewayVersion,
		ProtocolVersion: transport.ProtocolVersion,
		Endpoints:       g.endpoints,
		Agents:          agents,
	}
}

func (g *Gateway) HandleEventAck(conn *transport.Conn, ack *conduitv1.EventAck) {
	// Recorded for observability; could be persisted per device in future phases.
	_ = conn
	_ = ack
}

func (g *Gateway) OnDisconnect(conn *transport.Conn) {
	emptied := g.hub.DetachConn(conn.ID())
	for _, sid := range emptied {
		if sess, err := g.store.GetSession(sid); err == nil {
			if a, ok := g.getAdapter(sess.AgentId); ok {
				if w, ok := a.(adapter.SessionWatcher); ok {
					w.OnSessionDetached(sid)
				}
			}
		}
	}
}

func errResult(cmdID string, code conduitv1.ErrorCode, msg string) *conduitv1.CommandResult {
	return &conduitv1.CommandResult{
		CmdId: cmdID,
		Ok:    false,
		Error: &conduitv1.ProtocolError{
			Code:    code,
			Message: msg,
		},
	}
}

func (g *Gateway) HandleCommand(ctx context.Context, conn *transport.Conn, cmd *conduitv1.Command) *conduitv1.CommandResult {
	if cmd == nil {
		return errResult("", conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "empty command")
	}

	switch b := cmd.Body.(type) {
	case *conduitv1.Command_ListSessions:
		return g.handleListSessions(ctx, cmd.CmdId, b.ListSessions)
	case *conduitv1.Command_CreateSession:
		return g.handleCreateSession(ctx, cmd.CmdId, b.CreateSession)
	case *conduitv1.Command_AttachSession:
		if sess, err := g.store.GetSession(b.AttachSession.SessionId); err == nil {
			if a, ok := g.getAdapter(sess.AgentId); ok {
				if hyd, ok := a.(adapter.SessionHydrator); ok {
					_ = hyd.HydrateSession(ctx, sess.SessionId)
				}
			}
		}
		if err := g.hub.Attach(conn, cmd.CmdId, "", b.AttachSession); err != nil {
			code := conduitv1.ErrorCode_ERROR_CODE_INTERNAL
			if errors.Is(err, store.ErrNotFound) {
				code = conduitv1.ErrorCode_ERROR_CODE_NOT_FOUND
			}
			return errResult(cmd.CmdId, code, err.Error())
		}
		if sess, err := g.store.GetSession(b.AttachSession.SessionId); err == nil {
			if a, ok := g.getAdapter(sess.AgentId); ok {
				if w, ok := a.(adapter.SessionWatcher); ok {
					w.OnSessionAttached(sess.SessionId)
				}
			}
		}
		// Attach already sent CommandResult before Snapshot/Replay/ReplayComplete.
		return nil
	case *conduitv1.Command_DetachSession:
		remaining := g.hub.Detach(conn.ID(), b.DetachSession.SessionId)
		if remaining == 0 {
			if sess, err := g.store.GetSession(b.DetachSession.SessionId); err == nil {
				if a, ok := g.getAdapter(sess.AgentId); ok {
					if w, ok := a.(adapter.SessionWatcher); ok {
						w.OnSessionDetached(sess.SessionId)
					}
				}
			}
		}
		return &conduitv1.CommandResult{
			CmdId: cmd.CmdId,
			Ok:    true,
			Body: &conduitv1.CommandResult_DetachSession{
				DetachSession: &conduitv1.DetachSessionResponse{
					SessionId: b.DetachSession.SessionId,
				},
			},
		}
	case *conduitv1.Command_SendTurn:
		return g.handleSendTurn(ctx, cmd.CmdId, b.SendTurn)
	case *conduitv1.Command_CancelTurn:
		return g.handleCancelTurn(ctx, cmd.CmdId, b.CancelTurn)
	case *conduitv1.Command_DecideApproval:
		return g.handleDecideApproval(ctx, conn, cmd.CmdId, b.DecideApproval)
	case *conduitv1.Command_FetchBlob:
		return g.handleFetchBlob(cmd.CmdId, b.FetchBlob)
	case *conduitv1.Command_InvokeExtension:
		return g.handleInvokeExtension(ctx, cmd.CmdId, b.InvokeExtension)
	case *conduitv1.Command_GetControlCatalog:
		return g.handleGetControlCatalog(ctx, cmd.CmdId, b.GetControlCatalog)
	case *conduitv1.Command_UpdateSessionConfig:
		return g.handleUpdateSessionConfig(ctx, cmd.CmdId, b.UpdateSessionConfig)
	case *conduitv1.Command_ExecuteSlashCommand:
		return g.handleExecuteSlashCommand(ctx, cmd.CmdId, b.ExecuteSlashCommand)
	case *conduitv1.Command_GetSubagentGraph:
		return g.handleGetSubagentGraph(ctx, cmd.CmdId, b.GetSubagentGraph)
	case *conduitv1.Command_UploadBlobChunk:
		return g.handleUploadBlobChunk(cmd.CmdId, b.UploadBlobChunk)
	case *conduitv1.Command_GetUsageStats:
		return g.handleGetUsageStats(ctx, cmd.CmdId, b.GetUsageStats)
	default:
		return errResult(cmd.CmdId, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "unknown command body")
	}
}

func (g *Gateway) handleListSessions(ctx context.Context, cmdID string, req *conduitv1.ListSessionsRequest) *conduitv1.CommandResult {
	g.adaptersMu.RLock()
	adaptersCopy := make([]adapter.AgentAdapter, 0, len(g.adapters))
	for _, a := range g.adapters {
		adaptersCopy = append(adaptersCopy, a)
	}
	g.adaptersMu.RUnlock()
	for _, a := range adaptersCopy {
		if r, ok := a.(adapter.SessionRefresher); ok {
			_ = r.RefreshSessions(ctx, req.IncludeArchived)
		}
	}

	offset := 0
	if req.PageToken != "" {
		if parsed, err := strconv.Atoi(req.PageToken); err == nil && parsed >= 0 {
			offset = parsed
		}
	}
	pageSize := int(req.PageSize)
	sessions, err := g.store.ListSessions(req.IncludeArchived, req.AgentIdFilter, pageSize, offset)
	if err != nil {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	nextToken := ""
	if pageSize > 0 && len(sessions) == pageSize {
		nextToken = strconv.Itoa(offset + len(sessions))
	}
	return &conduitv1.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv1.CommandResult_ListSessions{
			ListSessions: &conduitv1.ListSessionsResponse{
				Sessions:      sessions,
				NextPageToken: nextToken,
			},
		},
	}
}

func (g *Gateway) handleCreateSession(ctx context.Context, cmdID string, req *conduitv1.CreateSessionRequest) *conduitv1.CommandResult {
	agentID := req.AgentId
	var a adapter.AgentAdapter
	var ok bool
	if agentID != "" {
		a, ok = g.getAdapter(agentID)
	} else {
		// Pick the first registered adapter that supports create_session (deterministic order).
		g.adaptersMu.RLock()
		ids := make([]string, 0, len(g.adapters))
		for id := range g.adapters {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			cand := g.adapters[id]
			if cand.Info().GetDefaultCapabilities().GetCreateSession() {
				agentID = id
				a = cand
				ok = true
				break
			}
		}
		g.adaptersMu.RUnlock()
		if !ok {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "no registered adapter supports create_session")
		}
	}
	if !ok {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE, fmt.Sprintf("agent %q not registered", agentID))
	}
	if !a.Info().GetDefaultCapabilities().GetCreateSession() {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_UNSUPPORTED_CAPABILITY, "agent does not support create_session")
	}
	sess, err := a.CreateSession(ctx, req)
	if err != nil {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	if err := g.store.UpsertSession(sess); err != nil {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	return &conduitv1.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv1.CommandResult_CreateSession{
			CreateSession: &conduitv1.CreateSessionResponse{
				Session: sess,
			},
		},
	}
}

func (g *Gateway) handleSendTurn(ctx context.Context, cmdID string, req *conduitv1.SendTurnRequest) *conduitv1.CommandResult {
	sess, err := g.store.GetSession(req.SessionId)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
		}
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	if sess.Capabilities != nil && !sess.Capabilities.SendMessage {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_UNSUPPORTED_CAPABILITY, "session does not support send_message")
	}
	if len(req.AttachmentBlobIds) > MaxAttachmentsPerTurn {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("too many attachments (max %d)", MaxAttachmentsPerTurn))
	}
	if strings.TrimSpace(req.Prompt) == "" && len(req.AttachmentBlobIds) == 0 {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "prompt or attachment_blob_ids required")
	}
	a, ok := g.getAdapter(sess.AgentId)
	if !ok {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE, "adapter unavailable")
	}
	turnID, err := a.SendTurn(ctx, sess.SessionId, req)
	if err != nil {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	updated, _ := g.store.GetSession(sess.SessionId)
	var headSeq uint64
	if updated != nil {
		headSeq = updated.HeadSeq
	}
	return &conduitv1.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv1.CommandResult_SendTurn{
			SendTurn: &conduitv1.SendTurnResponse{
				TurnId:      turnID,
				AcceptedSeq: headSeq,
			},
		},
	}
}

func (g *Gateway) handleCancelTurn(ctx context.Context, cmdID string, req *conduitv1.CancelTurnRequest) *conduitv1.CommandResult {
	sess, err := g.store.GetSession(req.SessionId)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
		}
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	if sess.Capabilities != nil && sess.Capabilities.Interrupt == conduitv1.InterruptCapability_INTERRUPT_CAPABILITY_NONE {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_UNSUPPORTED_CAPABILITY, "session does not support interrupt")
	}
	a, ok := g.getAdapter(sess.AgentId)
	if !ok {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE, "adapter unavailable")
	}
	accepted, msg, err := a.CancelTurn(ctx, sess.SessionId, req.TurnId, req.Reason)
	if err != nil {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	return &conduitv1.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv1.CommandResult_CancelTurn{
			CancelTurn: &conduitv1.CancelTurnResponse{
				Accepted: accepted,
				Message:  msg,
			},
		},
	}
}

func (g *Gateway) handleDecideApproval(ctx context.Context, conn *transport.Conn, cmdID string, req *conduitv1.DecideApprovalRequest) *conduitv1.CommandResult {
	if req == nil || req.Decision == nil {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing approval decision")
	}
	resolvedBy := conn.DeviceID()
	if conn.DeviceName() != "" {
		resolvedBy = fmt.Sprintf("%s (%s)", conn.DeviceName(), conn.DeviceID())
	}
	nowMs := time.Now().UnixMilli()
	resp, transitioned, err := g.store.ResolveApprovalCAS(cmdID, req.Decision, resolvedBy, nowMs)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_NOT_FOUND, "approval not found")
		}
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, err.Error())
	}

	if resp.Conflict {
		return &conduitv1.CommandResult{
			CmdId: cmdID,
			Ok:    false,
			Error: &conduitv1.ProtocolError{
				Code:    conduitv1.ErrorCode_ERROR_CODE_CONFLICT,
				Message: fmt.Sprintf("409 Conflict: approval already resolved by %s", resp.Approval.GetResolvedBy()),
			},
			Body: &conduitv1.CommandResult_DecideApproval{
				DecideApproval: resp,
			},
		}
	}

	if transitioned {
		_, _ = g.hub.Publish(&conduitv1.SessionEvent{
			SchemaVersion: 1,
			SessionId:     resp.Approval.SessionId,
			TsMs:          nowMs,
			TurnId:        resp.Approval.TurnId,
			Payload: &conduitv1.SessionEvent_ApprovalResolved{
				ApprovalResolved: &conduitv1.ApprovalResolvedEvent{
					Approval: resp.Approval,
				},
			},
		})
		if sess, err := g.store.GetSession(resp.Approval.SessionId); err == nil {
			if a, ok := g.getAdapter(sess.AgentId); ok {
				go func() {
					_ = a.OnApprovalResolved(context.Background(), resp.Approval)
				}()
			}
		}
	}

	return &conduitv1.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv1.CommandResult_DecideApproval{
			DecideApproval: resp,
		},
	}
}

func (g *Gateway) handleFetchBlob(cmdID string, req *conduitv1.FetchBlobRequest) *conduitv1.CommandResult {
	if diskPath, mimeType, ok := g.lookupDiskBlob(req.BlobId); ok {
		return g.handleFetchDiskBlob(cmdID, req, diskPath, mimeType)
	}
	blob, err := g.store.GetBlob(req.BlobId)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_NOT_FOUND, "blob not found")
		}
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}

	total := uint64(len(blob.Data))
	offset := req.Offset
	if offset > total {
		offset = total
	}
	maxBytes := uint64(req.MaxBytes)
	if maxBytes == 0 {
		maxBytes = 64 * 1024
	}
	end := offset + maxBytes
	if end > total {
		end = total
	}
	chunk := blob.Data[offset:end]
	return &conduitv1.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv1.CommandResult_FetchBlob{
			FetchBlob: &conduitv1.FetchBlobResponse{
				BlobId:     blob.BlobID,
				MimeType:   blob.MimeType,
				Data:       chunk,
				TotalSize:  total,
				NextOffset: end,
				Eof:        end >= total,
			},
		},
	}
}

func (g *Gateway) handleInvokeExtension(ctx context.Context, cmdID string, req *conduitv1.InvokeExtensionRequest) *conduitv1.CommandResult {
	// Host-level cross-platform automations (does not require a session_id).
	if req.Namespace == adapter.AutomationsExtensionNamespace {
		return g.handleAutomationsExtension(ctx, cmdID, req)
	}

	sess, err := g.store.GetSession(req.SessionId)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
		}
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	a, ok := g.getAdapter(sess.AgentId)

	// Generic cross-platform message queue (conduit.queue.v1).
	if req.Namespace == adapter.QueueExtensionNamespace {
		return g.handleQueueExtension(ctx, cmdID, req)
	}

	// Generic cross-platform secure file access (conduit.file / conduit.file.v1).
	if req.Namespace == FileExtensionNamespace || req.Namespace == FileExtensionNamespaceV1 {
		return g.handleFileExtension(cmdID, sess, req)
	}

	// Generic cross-platform session management (conduit.session.v1 / update | delete).
	if req.Namespace == adapter.SessionExtensionNamespace {
		switch req.Method {
		case adapter.SessionUpdateMethod:
			if !ok {
				return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE, "adapter unavailable")
			}
			sm, hasSM := a.(adapter.SessionManager)
			if !hasSM {
				return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_UNSUPPORTED_CAPABILITY, "adapter does not support conduit.session.v1")
			}
			var patch adapter.SessionUpdatePatch
			if req.PayloadJson != "" {
				if err := json.Unmarshal([]byte(req.PayloadJson), &patch); err != nil {
					return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("invalid update payload: %v", err))
				}
			}
			updated, err := sm.UpdateSession(ctx, sess.SessionId, patch)
			if err != nil {
				return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
			}
			if err := g.store.UpsertSession(updated); err != nil {
				return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
			}
			// Reload to return authoritative head_seq & pending_approval_count.
			if fresh, err := g.store.GetSession(updated.SessionId); err == nil {
				updated = fresh
			}
			raw, err := proto.Marshal(updated)
			if err != nil {
				return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
			}
			respBytes, _ := json.Marshal(map[string]any{
				"session_pb_b64": base64.StdEncoding.EncodeToString(raw),
			})
			return &conduitv1.CommandResult{
				CmdId: cmdID,
				Ok:    true,
				Body: &conduitv1.CommandResult_InvokeExtension{
					InvokeExtension: &conduitv1.InvokeExtensionResponse{
						PayloadJson: string(respBytes),
					},
				},
			}

		case adapter.SessionDeleteMethod:
			var dReq struct {
				LocalOnly bool `json:"local_only"`
			}
			if req.PayloadJson != "" {
				if err := json.Unmarshal([]byte(req.PayloadJson), &dReq); err != nil {
					return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("invalid delete payload: %v", err))
				}
			}
			remoteDeleted := false
			if ok {
				if sm, hasSM := a.(adapter.SessionManager); hasSM {
					rd, err := sm.DeleteSession(ctx, sess.SessionId, dReq.LocalOnly)
					if err != nil {
						// Only fail if a real remote delete failed on a non-orphan session.
						return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
					}
					remoteDeleted = rd
				}
			}
			// Orphan fallback + full local cascade delete.
			g.hub.DetachSession(sess.SessionId)
			if err := g.store.DeleteSessionCascade(sess.SessionId); err != nil {
				return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
			}
			if !remoteDeleted {
				_ = g.store.MarkSessionDismissed(sess.SessionId, time.Now().UnixMilli())
			}
			respBytes, _ := json.Marshal(map[string]any{
				"deleted":        true,
				"session_id":     sess.SessionId,
				"remote_deleted": remoteDeleted,
			})
			return &conduitv1.CommandResult{
				CmdId: cmdID,
				Ok:    true,
				Body: &conduitv1.CommandResult_InvokeExtension{
					InvokeExtension: &conduitv1.InvokeExtensionResponse{
						PayloadJson: string(respBytes),
					},
				},
			}

		default:
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("unknown conduit.session.v1 method %q", req.Method))
		}
	}

	if !ok {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE, "adapter unavailable")
	}

	// Generic upward history pagination extension (conduit.history.v1 / fetch_older).
	if req.Namespace == adapter.HistoryExtensionNamespace && req.Method == adapter.HistoryFetchOlderMethod {
		paginator, ok := a.(adapter.HistoryPaginator)
		if !ok {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_UNSUPPORTED_CAPABILITY, "adapter does not support conduit.history.v1")
		}
		var hReq struct {
			BeforeCursor string `json:"before_cursor"`
			Limit        int    `json:"limit"`
		}
		if req.PayloadJson != "" {
			if err := json.Unmarshal([]byte(req.PayloadJson), &hReq); err != nil {
				return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("invalid fetch_older payload: %v", err))
			}
		}
		limit := hReq.Limit
		if limit <= 0 {
			limit = 40
		}
		if limit > 100 {
			limit = 100
		}
		page, err := paginator.FetchOlderHistory(ctx, sess.SessionId, hReq.BeforeCursor, limit)
		if err != nil {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}
		encodedItems := make([]string, 0, len(page.Items))
		for _, item := range page.Items {
			raw, err := proto.Marshal(item)
			if err != nil {
				return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
			}
			encodedItems = append(encodedItems, base64.StdEncoding.EncodeToString(raw))
		}
		respBytes, err := json.Marshal(map[string]any{
			"items_pb_b64": encodedItems,
			"has_more":     page.HasMore,
			"next_cursor":  page.NextCursor,
		})
		if err != nil {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}
		return &conduitv1.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body: &conduitv1.CommandResult_InvokeExtension{
				InvokeExtension: &conduitv1.InvokeExtensionResponse{
					PayloadJson: string(respBytes),
				},
			},
		}
	}

	out, err := a.InvokeExtension(ctx, req.SessionId, req.Namespace, req.Method, req.PayloadJson)
	if err != nil {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	return &conduitv1.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv1.CommandResult_InvokeExtension{
			InvokeExtension: &conduitv1.InvokeExtensionResponse{
				PayloadJson: out,
			},
		},
	}
}

func (g *Gateway) handleGetControlCatalog(ctx context.Context, cmdID string, req *conduitv1.GetControlCatalogRequest) *conduitv1.CommandResult {
	if req == nil {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing GetControlCatalogRequest")
	}
	agentID := req.AgentId
	var sess *conduitv1.Session
	if req.SessionId != "" {
		s, err := g.store.GetSession(req.SessionId)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
			}
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}
		sess = s
		if agentID == "" {
			agentID = s.AgentId
		}
	}
	if agentID == "" {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing agent_id or session_id")
	}
	a, ok := g.getAdapter(agentID)
	if !ok {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE, fmt.Sprintf("agent %q not registered", agentID))
	}

	var catalog *conduitv1.ControlCatalog
	if cp, ok := a.(adapter.ControlCatalogProvider); ok {
		c, err := cp.GetControlCatalog(ctx, req)
		if err != nil {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}
		catalog = c
	} else {
		catalog = &conduitv1.ControlCatalog{
			AgentId:           agentID,
			SessionId:         req.SessionId,
			Revision:          "static-v1",
			ModelScope:        conduitv1.ControlScope_CONTROL_SCOPE_UNSUPPORTED,
			SlashCommandScope: conduitv1.ControlScope_CONTROL_SCOPE_UNSUPPORTED,
		}
	}

	// Automatically synthesize GATEWAY_BUILTIN /cancel for sessions supporting mid-turn interrupt.
	if sess != nil && sess.GetCapabilities().GetInterrupt() != conduitv1.InterruptCapability_INTERRUPT_CAPABILITY_NONE &&
		sess.GetCapabilities().GetInterrupt() != conduitv1.InterruptCapability_INTERRUPT_CAPABILITY_UNSPECIFIED {
		hasCancel := false
		for _, sc := range catalog.SlashCommands {
			if strings.EqualFold(strings.TrimPrefix(sc.Name, "/"), "cancel") {
				hasCancel = true
				break
			}
		}
		if !hasCancel {
			catalog.SlashCommands = append(catalog.SlashCommands, &conduitv1.SlashCommand{
				Name:          "cancel",
				Description:   "中断当前正在执行的轮次",
				UsageHint:     "/cancel",
				ExecutionMode: conduitv1.SlashCommandExecutionMode_SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION,
				Behavior:      conduitv1.SlashCommandBehavior_SLASH_COMMAND_BEHAVIOR_IMMEDIATE_SEND,
				Source:        conduitv1.SlashCommandSource_SLASH_COMMAND_SOURCE_GATEWAY_BUILTIN,
				Available:     true,
			})
			if catalog.SlashCommandScope == conduitv1.ControlScope_CONTROL_SCOPE_UNSPECIFIED ||
				catalog.SlashCommandScope == conduitv1.ControlScope_CONTROL_SCOPE_UNSUPPORTED {
				catalog.SlashCommandScope = conduitv1.ControlScope_CONTROL_SCOPE_SESSION_LIVE
			}
		}
	}

	if !req.ForceRefresh && req.KnownRevision != "" && catalog.Revision != "" && catalog.Revision == req.KnownRevision {
		catalog = &conduitv1.ControlCatalog{
			AgentId:     catalog.AgentId,
			SessionId:   catalog.SessionId,
			Revision:    catalog.Revision,
			NotModified: true,
		}
	}

	return &conduitv1.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv1.CommandResult_GetControlCatalog{
			GetControlCatalog: &conduitv1.GetControlCatalogResponse{
				Catalog: catalog,
			},
		},
	}
}

func (g *Gateway) handleUpdateSessionConfig(ctx context.Context, cmdID string, req *conduitv1.UpdateSessionConfigRequest) *conduitv1.CommandResult {
	if req == nil || req.SessionId == "" {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id")
	}
	sess, err := g.store.GetSession(req.SessionId)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
		}
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	a, ok := g.getAdapter(sess.AgentId)
	if !ok {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE, "adapter unavailable")
	}
	updater, ok := a.(adapter.SessionConfigUpdater)
	if !ok {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_UNSUPPORTED_CAPABILITY, "adapter does not support UpdateSessionConfig")
	}

	// Whitelist & confirmation validation against ControlCatalog when provider is implemented.
	if cp, hasCP := a.(adapter.ControlCatalogProvider); hasCP {
		cat, err := cp.GetControlCatalog(ctx, &conduitv1.GetControlCatalogRequest{
			AgentId:       sess.AgentId,
			SessionId:     sess.SessionId,
			WorkspaceRoot: sess.WorkspaceRoot,
		})
		if err == nil && cat != nil {
			if req.Model != nil {
				if cat.ModelScope != conduitv1.ControlScope_CONTROL_SCOPE_NEXT_TURN &&
					cat.ModelScope != conduitv1.ControlScope_CONTROL_SCOPE_SESSION_LIVE {
					return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_UNSUPPORTED_CAPABILITY, "model selection cannot be updated mid-session")
				}
				if len(cat.Models) > 0 {
					var matched *conduitv1.ModelDescriptor
					for _, m := range cat.Models {
						if m.ModelId == req.Model.ModelId && m.Available {
							matched = m
							break
						}
					}
					if matched == nil {
						return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("model %q not in allowed catalog", req.Model.ModelId))
					}
					if req.Model.ReasoningEffort != "" && len(matched.ReasoningEfforts) > 0 {
						effortOK := false
						for _, eff := range matched.ReasoningEfforts {
							if eff.Id == req.Model.ReasoningEffort {
								effortOK = true
								break
							}
						}
						if !effortOK {
							return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("reasoning effort %q not allowed for model %q", req.Model.ReasoningEffort, req.Model.ModelId))
						}
					}
				}
			}

			for _, sv := range req.Settings {
				var desc *conduitv1.SettingDescriptor
				for _, d := range cat.Settings {
					if d.Key == sv.Key {
						desc = d
						break
					}
				}
				if desc == nil {
					return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("unknown setting key %q", sv.Key))
				}
				if desc.Scope != conduitv1.ControlScope_CONTROL_SCOPE_NEXT_TURN &&
					desc.Scope != conduitv1.ControlScope_CONTROL_SCOPE_SESSION_LIVE {
					return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_UNSUPPORTED_CAPABILITY, fmt.Sprintf("setting %q cannot be updated mid-session", sv.Key))
				}
				var matchedOpt *conduitv1.SettingOption
				for _, opt := range desc.Options {
					if opt.Value == sv.Value {
						matchedOpt = opt
						break
					}
				}
				if matchedOpt == nil {
					return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("invalid value %q for setting %q", sv.Value, sv.Key))
				}
				if matchedOpt.RequiresConfirmation && !req.Confirmed {
					return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_FORBIDDEN, fmt.Sprintf("explicit confirmation required to set %s=%s", sv.Key, sv.Value))
				}
			}
		}
	}

	resp, err := updater.UpdateSessionConfig(ctx, req)
	if err != nil {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	if resp.Session != nil {
		_ = g.store.UpsertSession(resp.Session)
		if fresh, err := g.store.GetSession(resp.Session.SessionId); err == nil {
			resp.Session = fresh
		}
		_, _ = g.hub.Publish(&conduitv1.SessionEvent{
			SchemaVersion: 1,
			SessionId:     resp.Session.SessionId,
			TsMs:          time.Now().UnixMilli(),
			Payload: &conduitv1.SessionEvent_SessionControlsChanged{
				SessionControlsChanged: &conduitv1.SessionControlsChangedEvent{
					Session:         resp.Session,
					ActiveModel:     resp.ActiveModel,
					ActiveSettings:  resp.ActiveSettings,
					ControlRevision: resp.ControlRevision,
				},
			},
		})
	}
	return &conduitv1.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv1.CommandResult_UpdateSessionConfig{
			UpdateSessionConfig: resp,
		},
	}
}

func (g *Gateway) handleExecuteSlashCommand(ctx context.Context, cmdID string, req *conduitv1.ExecuteSlashCommandRequest) *conduitv1.CommandResult {
	if req == nil || req.SessionId == "" || strings.TrimSpace(req.CommandName) == "" {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id or command_name")
	}
	sess, err := g.store.GetSession(req.SessionId)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
		}
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	a, ok := g.getAdapter(sess.AgentId)
	if !ok {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE, "adapter unavailable")
	}

	cmdName := strings.TrimPrefix(strings.TrimSpace(req.CommandName), "/")
	if strings.EqualFold(cmdName, "cancel") {
		ic := sess.GetCapabilities().GetInterrupt()
		if ic == conduitv1.InterruptCapability_INTERRUPT_CAPABILITY_NONE ||
			ic == conduitv1.InterruptCapability_INTERRUPT_CAPABILITY_UNSPECIFIED {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_UNSUPPORTED_CAPABILITY, "session does not support interrupt")
		}
		accepted, msg, err := a.CancelTurn(ctx, sess.SessionId, "", req.Arguments)
		if err != nil {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}
		return &conduitv1.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body: &conduitv1.CommandResult_ExecuteSlashCommand{
				ExecuteSlashCommand: &conduitv1.ExecuteSlashCommandResponse{
					Accepted: accepted,
					Message:  msg,
				},
			},
		}
	}

	// Enforce available & requires_confirmation from catalog if advertised.
	if cp, hasCP := a.(adapter.ControlCatalogProvider); hasCP {
		if cat, err := cp.GetControlCatalog(ctx, &conduitv1.GetControlCatalogRequest{
			AgentId:       sess.AgentId,
			SessionId:     sess.SessionId,
			WorkspaceRoot: sess.WorkspaceRoot,
		}); err == nil && cat != nil {
			for _, sc := range cat.SlashCommands {
				if strings.EqualFold(strings.TrimPrefix(sc.Name, "/"), cmdName) {
					if !sc.Available {
						return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_UNSUPPORTED_CAPABILITY, fmt.Sprintf("slash command /%s is currently unavailable", cmdName))
					}
					if sc.RequiresConfirmation && !req.Confirmed {
						return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_FORBIDDEN, fmt.Sprintf("confirmation required to execute /%s", cmdName))
					}
					break
				}
			}
		}
	}

	execer, ok := a.(adapter.SlashCommandExecutor)
	if !ok {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_UNSUPPORTED_CAPABILITY, "adapter does not support ExecuteSlashCommand")
	}
	resp, err := execer.ExecuteSlashCommand(ctx, req)
	if err != nil {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	if resp.UpdatedSession != nil {
		_ = g.store.UpsertSession(resp.UpdatedSession)
	}
	if resp.CreatedSession != nil {
		_ = g.store.UpsertSession(resp.CreatedSession)
	}
	return &conduitv1.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv1.CommandResult_ExecuteSlashCommand{
			ExecuteSlashCommand: resp,
		},
	}
}

func (g *Gateway) handleGetSubagentGraph(ctx context.Context, cmdID string, req *conduitv1.GetSubagentGraphRequest) *conduitv1.CommandResult {
	if req == nil || req.SessionId == "" {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing session_id")
	}
	sess, err := g.store.GetSession(req.SessionId)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_NOT_FOUND, "session not found")
		}
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	a, ok := g.getAdapter(sess.AgentId)
	if !ok {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE, "adapter unavailable")
	}
	provider, ok := a.(adapter.SubagentGraphProvider)
	if !ok {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_UNSUPPORTED_CAPABILITY, "adapter does not support GetSubagentGraph")
	}
	limit := req.BoardLimit
	if limit <= 0 {
		limit = 30
	}
	if limit > 200 {
		limit = 200
	}
	graph, err := provider.GetSubagentGraph(ctx, sess.SessionId, limit)
	if err != nil {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	return &conduitv1.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv1.CommandResult_GetSubagentGraph{
			GetSubagentGraph: &conduitv1.GetSubagentGraphResponse{
				Graph: graph,
			},
		},
	}
}
