package core

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/adapter"
	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/conduit-dev/conduit/gateway/internal/transport"
)

const (
	GatewayVersion          = "0.2.0"
	DefaultDeltaBatchWindow = defaultCoalesceWindow
	retentionGCInterval     = 30 * time.Minute
	idempotencyKeyTTL       = 24 * time.Hour
	keepRecentEventsPerSes  = 500
)

// Gateway is the central local coordinator bridging transport, SQLite store,
// per-session SessionActors, EventHub, HostHub, and backend AgentAdapters.
type Gateway struct {
	ctx    context.Context
	cancel context.CancelFunc
	log    *slog.Logger

	store  *store.Store
	hostID *store.HostIdentity

	endpointsMu sync.RWMutex
	endpoints   []*conduitv2.HostEndpoint

	hub     *EventHub
	hostHub *HostHub

	adaptersMu sync.RWMutex
	adapters   map[string]adapter.AgentAdapter

	actorsMu sync.RWMutex
	actors   map[string]*SessionActor

	uploadMu  sync.Mutex
	uploads   map[string]*activeUpload
	inboxRoot string

	fileBlobMu sync.Mutex
	fileBlobs  map[string]*fileBlobEntry

	queueMu          sync.Mutex
	queueTimers      map[string]*time.Timer
	queueDispatching map[string]bool
	queueDebounceDur time.Duration

	closeOnce sync.Once
}

func NewGateway(st *store.Store, hostID *store.HostIdentity, coalesceWindow time.Duration) *Gateway {
	if coalesceWindow <= 0 {
		coalesceWindow = DefaultDeltaBatchWindow
	}
	ctx, cancel := context.WithCancel(context.Background())
	g := &Gateway{
		ctx:              ctx,
		cancel:           cancel,
		log:              slog.Default().With("component", "gateway"),
		store:            st,
		hostID:           hostID,
		hostHub:          NewHostHub(),
		adapters:         make(map[string]adapter.AgentAdapter),
		actors:           make(map[string]*SessionActor),
		uploads:          make(map[string]*activeUpload),
		fileBlobs:        make(map[string]*fileBlobEntry),
		queueTimers:      make(map[string]*time.Timer),
		queueDispatching: make(map[string]bool),
	}

	g.hub = NewEventHub(coalesceWindow, func(ev *conduitv2.SessionEvent) (uint64, error) {
		seq, err := g.store.AppendEvent(ev)
		if err != nil {
			return 0, err
		}
		if act, aErr := g.getOrLoadActor(ev.SessionId); aErr == nil {
			updatedSess, statusChanged, shouldSnap := act.OnEventAppended(ev)
			if statusChanged {
				_ = g.store.UpsertSession(updatedSess)
				g.hostHub.PublishSessionUpserted(updatedSess)
				g.onSessionStatusChanged(ev.SessionId, updatedSess.GetActivity().GetStatus(), "")
			}
			if shouldSnap {
				go g.persistMaterializedSnapshot(ev.SessionId)
			}
		}
		return seq, nil
	})

	go g.backgroundMaintenanceLoop()
	return g
}

// Close gracefully shuts down all timers, hubs, active uploads, and registered adapters.
func (g *Gateway) Close() error {
	g.closeOnce.Do(func() {
		g.cancel()
		g.stopAllQueueTimers()
		g.hub.Close()
		g.hostHub.Close()
		g.closeActiveUploads()

		g.adaptersMu.RLock()
		adps := make([]adapter.AgentAdapter, 0, len(g.adapters))
		for _, a := range g.adapters {
			adps = append(adps, a)
		}
		g.adaptersMu.RUnlock()

		for _, a := range adps {
			if c, ok := a.(adapter.Closer); ok {
				if err := c.Close(); err != nil {
					g.log.Warn("adapter close error", "agent_id", a.Info().GetAgentId(), "err", err)
				}
			}
		}
	})
	return nil
}

func (g *Gateway) backgroundMaintenanceLoop() {
	ticker := time.NewTicker(retentionGCInterval)
	defer ticker.Stop()
	for {
		select {
		case <-g.ctx.Done():
			return
		case <-ticker.C:
			skip := g.store.ListAllQueuedAttachmentPaths()
			CleanupOldInboxFilesWithSkip(g.inboxDir(), InboxRetentionDuration, skip)
			// Also clean workspace-local .conduit/inbox directories across known sessions.
			if sessions, err := g.store.ListSessions(true, "", 0, 0); err == nil {
				seen := make(map[string]bool)
				for _, s := range sessions {
					if s != nil && s.Project != nil && s.Project.WorkspaceRoot != "" {
						inb := filepath.Join(s.Project.WorkspaceRoot, ".conduit", "inbox")
						if !seen[inb] {
							seen[inb] = true
							CleanupOldInboxFilesWithSkip(inb, InboxRetentionDuration, skip)
						}
					}
				}
			}
			_, _ = g.store.RunRetentionGC(time.Now().UnixMilli(), idempotencyKeyTTL.Milliseconds(), keepRecentEventsPerSes)
		}
	}
}

func (g *Gateway) Store() *store.Store            { return g.store }
func (g *Gateway) HostIdentity() *store.HostIdentity { return g.hostID }
func (g *Gateway) Hub() *EventHub                 { return g.hub }
func (g *Gateway) HostHub() *HostHub              { return g.hostHub }

func (g *Gateway) SetEndpoints(eps []*conduitv2.HostEndpoint) {
	g.endpointsMu.Lock()
	g.endpoints = append([]*conduitv2.HostEndpoint(nil), eps...)
	g.endpointsMu.Unlock()
}

func (g *Gateway) Endpoints() []*conduitv2.HostEndpoint {
	g.endpointsMu.RLock()
	defer g.endpointsMu.RUnlock()
	if len(g.endpoints) == 0 {
		return []*conduitv2.HostEndpoint{makeHostEndpoint("ws://127.0.0.1:18420/ws")}
	}
	return append([]*conduitv2.HostEndpoint(nil), g.endpoints...)
}

func (g *Gateway) RegisteredAdapters() map[string]adapter.AgentAdapter {
	g.adaptersMu.RLock()
	defer g.adaptersMu.RUnlock()
	out := make(map[string]adapter.AgentAdapter, len(g.adapters))
	for k, v := range g.adapters {
		out[k] = v
	}
	return out
}

func (g *Gateway) AdapterDiagnostics() map[string]any {
	adps := g.Adapters()
	out := make(map[string]any, len(adps))
	for _, a := range adps {
		info := a.Info()
		entry := map[string]any{
			"display_name": info.DisplayName,
			"version":      info.Version,
			"available":    info.Available,
		}
		if info.UnavailableReason != "" {
			entry["unavailable_reason"] = info.UnavailableReason
		}
		if dp, ok := a.(adapter.DiagnosticsProvider); ok {
			mode, details := dp.Diagnostics()
			entry["mode"] = mode
			if len(details) > 0 {
				entry["details"] = details
			}
		}
		out[info.AgentId] = entry
	}
	return out
}

func (g *Gateway) RegisterAdapter(ctx context.Context, a adapter.AgentAdapter) error {
	info := a.Info()
	if info == nil || info.AgentId == "" {
		return fmt.Errorf("adapter missing agent_id")
	}
	g.adaptersMu.Lock()
	g.adapters[info.AgentId] = a
	g.adaptersMu.Unlock()

	if err := a.Init(ctx, g); err != nil {
		return fmt.Errorf("init adapter %s: %w", info.AgentId, err)
	}
	sessions, err := a.ListSessions(ctx)
	if err == nil {
		for _, s := range sessions {
			if s != nil && !g.store.IsSessionDismissed(s.SessionId) {
				_ = g.UpsertSession(s)
			}
		}
	}
	g.hostHub.PublishAgentRuntimeUpdated(info)
	return nil
}

func (g *Gateway) getAdapter(agentID string) (adapter.AgentAdapter, bool) {
	g.adaptersMu.RLock()
	defer g.adaptersMu.RUnlock()
	a, ok := g.adapters[agentID]
	return a, ok
}

func (g *Gateway) Adapters() []adapter.AgentAdapter {
	g.adaptersMu.RLock()
	defer g.adaptersMu.RUnlock()
	out := make([]adapter.AgentAdapter, 0, len(g.adapters))
	for _, a := range g.adapters {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Info().GetAgentId() < out[j].Info().GetAgentId()
	})
	return out
}

// --- transport.Handler implementation ---

func (g *Gateway) HostInfo() *conduitv2.HostInfo {
	agents := g.Adapters()
	infos := make([]*conduitv2.AgentInfo, 0, len(agents))
	for _, a := range agents {
		infos = append(infos, a.Info())
	}
	return &conduitv2.HostInfo{
		HostId:          g.hostID.HostID,
		DisplayName:     g.hostID.DisplayName,
		Os:              runtime.GOOS,
		Arch:            runtime.GOARCH,
		GatewayVersion:  GatewayVersion,
		ProtocolVersion: transport.ProtocolVersion,
		Agents:          infos,
		Endpoints:       g.Endpoints(),
	}
}

func (g *Gateway) CurrentHostSeq() uint64 {
	return g.hostHub.CurrentSeq()
}

func (g *Gateway) OnAuthenticated(conn *transport.Conn, afterHostSeq uint64) {
	g.hostHub.Register(conn, afterHostSeq)
}

func (g *Gateway) HandleEventAck(conn *transport.Conn, ack *conduitv2.EventAck) {
	if conn == nil || ack == nil {
		return
	}
	if ack.SessionId != "" && ack.AckedSeq > 0 {
		_ = g.store.UpsertDeviceAck(conn.DeviceID(), ack.SessionId, ack.AckedSeq, time.Now().UnixMilli())
	}
}

func (g *Gateway) OnDisconnect(conn *transport.Conn) {
	if conn == nil {
		return
	}
	g.hostHub.Unregister(conn.ID())
	emptied := g.hub.UnsubscribeConn(conn.ID())
	for _, sid := range emptied {
		if sess, err := g.store.GetSession(sid); err == nil {
			if adp, ok := g.getAdapter(sess.AgentId); ok {
				if watcher, ok := adp.(adapter.SessionWatcher); ok {
					watcher.OnSessionDetached(sid)
				}
			}
		}
	}
}

// --- adapter.EventSink implementation ---

func (g *Gateway) UpsertSession(sess *conduitv2.Session) error {
	if sess == nil || sess.SessionId == "" {
		return fmt.Errorf("invalid session")
	}
	if g.store.IsSessionDismissed(sess.SessionId) {
		return nil
	}
	nowMs := time.Now().UnixMilli()
	if sess.CreatedAtMs == 0 {
		sess.CreatedAtMs = nowMs
	}
	if sess.UpdatedAtMs == 0 {
		sess.UpdatedAtMs = nowMs
	}

	g.actorsMu.Lock()
	act, exists := g.actors[sess.SessionId]
	if !exists {
		if existingDB, err := g.store.GetSession(sess.SessionId); err == nil {
			act = newSessionActor(existingDB)
		} else {
			act = newSessionActor(sess)
		}
		g.actors[sess.SessionId] = act
	}
	g.actorsMu.Unlock()

	canonical := act.MergeAdapterUpsert(sess, nowMs)
	if err := g.store.UpsertSession(canonical); err != nil {
		return err
	}
	g.hostHub.PublishSessionUpserted(canonical)
	return nil
}

func (g *Gateway) UpdateSessionStatus(sessionID string, status conduitv2.SessionStatus, reason string) error {
	act, err := g.getOrLoadActor(sessionID)
	if err != nil {
		return err
	}
	nowMs := time.Now().UnixMilli()
	prev := act.Snapshot().GetActivity().GetStatus()
	updated, changed := act.ApplyStatus(status, reason, nowMs)
	if !changed {
		return nil
	}
	if err := g.store.UpsertSession(updated); err != nil {
		return err
	}
	_, _ = g.PublishEvent(&conduitv2.SessionEvent{
		SchemaVersion: 2,
		SessionId:     sessionID,
		TsMs:          nowMs,
		Payload: &conduitv2.SessionEvent_SessionStateChanged{
			SessionStateChanged: &conduitv2.SessionStateChangedEvent{
				PreviousStatus: prev,
				CurrentStatus:  updated.GetActivity().GetStatus(),
				Reason:         reason,
				Session:        updated,
			},
		},
	})
	g.hostHub.PublishSessionUpserted(updated)
	g.onSessionStatusChanged(sessionID, updated.GetActivity().GetStatus(), reason)
	return nil
}

func (g *Gateway) PublishEvent(ev *conduitv2.SessionEvent) (uint64, error) {
	return g.hub.PublishEvent(ev)
}

func (g *Gateway) RequestApproval(approval *conduitv2.Approval) (uint64, error) {
	if approval == nil || approval.SessionId == "" {
		return 0, fmt.Errorf("invalid approval")
	}
	if err := g.store.CreateApproval(approval); err != nil {
		return 0, err
	}
	nowMs := time.Now().UnixMilli()
	pending, _ := g.store.ListPendingApprovals(approval.SessionId)
	if act, err := g.getOrLoadActor(approval.SessionId); err == nil {
		updated := act.SetPendingApprovalCount(int32(len(pending)), nowMs)
		_ = g.store.UpsertSession(updated)
		g.hostHub.PublishSessionUpserted(updated)
	}
	seq, err := g.PublishEvent(&conduitv2.SessionEvent{
		SchemaVersion: 2,
		SessionId:     approval.SessionId,
		TsMs:          nowMs,
		TurnId:        approval.TurnId,
		Payload: &conduitv2.SessionEvent_ApprovalRequested{
			ApprovalRequested: &conduitv2.ApprovalRequestedEvent{Approval: approval},
		},
	})
	if err != nil {
		return 0, err
	}
	g.hostHub.PublishApprovalUpdated(approval, int32(len(pending)), g.countTotalPendingApprovals())
	return seq, nil
}

func (g *Gateway) ExpireApproval(approvalID string, targetState conduitv2.ApprovalState, reason string) (*conduitv2.Approval, error) {
	nowMs := time.Now().UnixMilli()
	a, transitioned, err := g.store.ExpireApproval(approvalID, targetState, reason, nowMs)
	if err != nil {
		return nil, err
	}
	if transitioned && a != nil {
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
	}
	return a, nil
}

func (g *Gateway) PutBlob(sessionID, mimeType string, data []byte) (string, error) {
	return g.store.PutBlob(sessionID, mimeType, data)
}

func (g *Gateway) GetTranscriptCursor(sessionID string) (string, int64, int64, bool) {
	c, err := g.store.GetTranscriptCursor(sessionID)
	if err != nil {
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
	list, err := g.store.ListPendingApprovals(sessionID)
	if err != nil {
		return false, err
	}
	return len(list) > 0, nil
}

func (g *Gateway) ResetSessionEvents(sessionID string) error {
	if act, err := g.getOrLoadActor(sessionID); err == nil {
		act.ResetHeadSeq()
	}
	return g.store.ResetSessionEvents(sessionID)
}

func (g *Gateway) IsSessionDismissed(sessionID string) bool {
	return g.store.IsSessionDismissed(sessionID)
}

func (g *Gateway) ListAgentSessions(agentID string) ([]*conduitv2.Session, error) {
	return g.store.ListSessions(true, agentID, 0, 0)
}

func (g *Gateway) PruneSessionCascade(sessionID string) error {
	g.cancelQueueTimer(sessionID)
	g.deleteActor(sessionID)
	err := g.store.DeleteSessionCascade(sessionID)
	if err == nil {
		g.hostHub.PublishSessionDeleted(sessionID, false)
	}
	return err
}

func (g *Gateway) PublishAgentRuntime(info *conduitv2.AgentInfo) {
	g.hostHub.PublishAgentRuntimeUpdated(info)
}

func (g *Gateway) PublishSubagentGraph(graph *conduitv2.SubagentGraph) {
	g.hostHub.PublishSubagentGraphUpdated(graph)
}

func (g *Gateway) countTotalPendingApprovals() int32 {
	sessions, err := g.store.ListSessions(false, "", 0, 0)
	if err != nil {
		return 0
	}
	var total int32
	for _, s := range sessions {
		total += s.PendingApprovalCount
	}
	return total
}

func makeHostEndpoint(ep string) *conduitv2.HostEndpoint {
	epKind := conduitv2.EndpointKind_ENDPOINT_KIND_LAN
	if strings.Contains(ep, "127.0.0.1") || strings.Contains(ep, "localhost") {
		epKind = conduitv2.EndpointKind_ENDPOINT_KIND_LOOPBACK
	}
	return &conduitv2.HostEndpoint{Kind: epKind, Url: ep}
}

// CreatePairingTicket generates a fresh single-use pairing ticket and URI.
func (g *Gateway) CreatePairingTicket(ttl time.Duration) (string, *conduitv2.PairingTicket, error) {
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	secret, err := transport.RandomBytes(32)
	if err != nil {
		return "", nil, err
	}
	expMs := time.Now().Add(ttl).UnixMilli()
	if _, err := g.store.CreatePairingTicket(secret, expMs); err != nil {
		return "", nil, err
	}
	ticket := &conduitv2.PairingTicket{
		Version:         transport.ProtocolVersion,
		HostId:          g.hostID.HostID,
		HostDisplayName: g.hostID.DisplayName,
		HostEd25519Pub:  g.hostID.Ed25519Pub,
		PairingSecret:   secret,
		Endpoints:       g.Endpoints(),
		ExpiresAtMs:     expMs,
	}
	uri, err := transport.EncodePairingURI(ticket)
	if err != nil {
		return "", nil, err
	}
	return uri, ticket, nil
}

// IssuePairingURI generates a fresh 10-minute single-use pairing ticket and returns
// both the URI and the expiration timestamp.
func (g *Gateway) IssuePairingURI(endpoint string, ttl time.Duration) (string, int64, error) {
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	secret, err := transport.RandomBytes(32)
	if err != nil {
		return "", 0, err
	}
	expMs := time.Now().Add(ttl).UnixMilli()
	if _, err := g.store.CreatePairingTicket(secret, expMs); err != nil {
		return "", 0, err
	}
	eps := g.Endpoints()
	if endpoint != "" {
		eps = []*conduitv2.HostEndpoint{makeHostEndpoint(endpoint)}
	}
	uri, err := transport.EncodePairingURI(&conduitv2.PairingTicket{
		Version:         transport.ProtocolVersion,
		HostId:          g.hostID.HostID,
		HostDisplayName: g.hostID.DisplayName,
		HostEd25519Pub:  g.hostID.Ed25519Pub,
		PairingSecret:   secret,
		Endpoints:       eps,
		ExpiresAtMs:     expMs,
	})
	if err != nil {
		return "", 0, err
	}
	return uri, expMs, nil
}
