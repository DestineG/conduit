package adapter

import (
	"context"
	"net/http"

	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
)

const (
	HookTokenHeader = "X-Conduit-Hook-Token"
)

// UsageRecord is a normalized token usage record returned by UsageStatsProvider.
type UsageRecord struct {
	TimestampMs     int64
	AgentID         string
	SessionID       string
	SessionTitle    string
	ModelID         string
	ModelLabel      string
	ModelGroup      string
	InputTokens     int64 // uncached input tokens
	CacheReadTokens int64
	OutputTokens    int64
}

// SessionUpdatePatch carries partial metadata updates for UpdateSession.
type SessionUpdatePatch struct {
	Title    *string
	Pinned   *bool
	Archived *bool
}

// HistoryPage holds one page of cold historical items returned by HistoryPaginator.
// Items MUST be ordered chronologically (oldest first, closest to hot window last).
type HistoryPage struct {
	Items      []*conduitv2.Item
	HasMore    bool
	NextCursor string
}

// EventSink is implemented by core.Gateway and passed to adapters to publish normalized events.
type EventSink interface {
	UpsertSession(sess *conduitv2.Session) error
	UpdateSessionStatus(sessionID string, status conduitv2.SessionStatus, reason string) error
	PublishEvent(ev *conduitv2.SessionEvent) (uint64, error)
	RequestApproval(approval *conduitv2.Approval) (uint64, error)
	ExpireApproval(approvalID string, targetState conduitv2.ApprovalState, reason string) (*conduitv2.Approval, error)
	PutBlob(sessionID, mimeType string, data []byte) (string, error)
	GetTranscriptCursor(sessionID string) (path string, forwardOffset, oldestOffset int64, ok bool)
	SaveTranscriptCursor(sessionID, path string, forwardOffset, oldestOffset int64) error
	CountSessionItemEvents(sessionID string) (int, error)
	HasPendingApprovals(sessionID string) (bool, error)
	ResetSessionEvents(sessionID string) error
	IsSessionDismissed(sessionID string) bool
	ListAgentSessions(agentID string) ([]*conduitv2.Session, error)
	PruneSessionCascade(sessionID string) error
	ResolveAttachmentRef(blobID string) (*conduitv2.AttachmentRef, error)
	PublishAgentRuntime(info *conduitv2.AgentInfo)
	PublishSubagentGraph(graph *conduitv2.SubagentGraph)
}

// AgentAdapter is the backend-agnostic interface implemented by mock, Antigravity, Codex, etc.
type AgentAdapter interface {
	Info() *conduitv2.AgentInfo
	Init(ctx context.Context, sink EventSink) error
	ListSessions(ctx context.Context) ([]*conduitv2.Session, error)
	CreateSession(ctx context.Context, req *conduitv2.CreateSessionRequest) (*conduitv2.Session, error)
	SendTurn(ctx context.Context, sessionID string, req *conduitv2.SendTurnRequest) (turnID string, err error)
	CancelTurn(ctx context.Context, sessionID, turnID, reason string) (accepted bool, message string, err error)
	OnApprovalResolved(ctx context.Context, approval *conduitv2.Approval) error
	InvokeExtension(ctx context.Context, sessionID, namespace, method, payloadJSON string) (string, error)
}

// Closer is an optional interface adapters may implement for graceful shutdown.
type Closer interface {
	Close() error
}

// SessionHydrator is an optional interface adapters may implement to lazily hydrate
// historical transcript events on first AttachSession instead of parsing at startup.
type SessionHydrator interface {
	HydrateSession(ctx context.Context, sessionID string) error
}

// SessionWatcher is an optional interface adapters may implement to start/stop
// active file watching when mobile clients attach or detach from a session.
type SessionWatcher interface {
	OnSessionAttached(sessionID string)
	OnSessionDetached(sessionID string)
}

// SessionRefresher is an optional interface adapters may implement to refresh
// lightweight session metadata when clients call ListSessions.
type SessionRefresher interface {
	RefreshSessions(ctx context.Context, includeArchived bool) error
}

// SessionManager is an optional interface adapters may implement to support
// cross-platform rename/pin/archive/delete via first-class UpdateSession/DeleteSession RPCs.
type SessionManager interface {
	UpdateSession(ctx context.Context, sessionID string, patch SessionUpdatePatch) (*conduitv2.Session, error)
	DeleteSession(ctx context.Context, sessionID string, localOnly bool) (remoteDeleted bool, err error)
}

// ControlCatalogProvider is an optional interface adapters may implement to advertise
// models/reasoning efforts, slash commands, and schema-driven permission/sandbox settings.
type ControlCatalogProvider interface {
	GetControlCatalog(ctx context.Context, req *conduitv2.GetControlCatalogRequest) (*conduitv2.ControlCatalog, error)
}

// SessionConfigUpdater is an optional interface adapters may implement to apply
// model/reasoning and setting changes to a session.
type SessionConfigUpdater interface {
	UpdateSessionConfig(ctx context.Context, req *conduitv2.UpdateSessionConfigRequest) (*conduitv2.UpdateSessionConfigResponse, error)
}

// SlashCommandExecutor is an optional interface adapters may implement to execute
// structured CONTROL_ACTION slash commands.
type SlashCommandExecutor interface {
	ExecuteSlashCommand(ctx context.Context, req *conduitv2.ExecuteSlashCommandRequest) (*conduitv2.ExecuteSlashCommandResponse, error)
}

// SubagentGraphProvider is an optional interface adapters may implement to return
// multi-agent collaboration topology (Swarm roster, threads, and message board).
type SubagentGraphProvider interface {
	GetSubagentGraph(ctx context.Context, sessionID string, boardLimit int32) (*conduitv2.SubagentGraph, error)
}

// DiagnosticsProvider is an optional interface adapters may implement to report
// vendor-specific runtime mode and boolean/non-secret diagnostics to `conduit status`.
type DiagnosticsProvider interface {
	Diagnostics() (mode string, details map[string]any)
}

// HTTPHookProvider is an optional interface adapters may implement to expose a
// loopback-only authenticated HTTP hook callback endpoint on the gateway.
type HTTPHookProvider interface {
	HookSpec() (path string, token string, handler http.Handler)
}

// HistoryPaginator is an optional interface adapters may implement to serve
// upward pagination of cold historical items via FetchHistoryPage.
type HistoryPaginator interface {
	FetchOlderHistory(ctx context.Context, sessionID, beforeCursor string, limit int) (*HistoryPage, error)
}

// UsageStatsProvider is an optional interface adapters may implement to contribute
// cached local token telemetry to the cross-platform GetUsageStats report.
type UsageStatsProvider interface {
	CollectUsageRecords(ctx context.Context, sinceMs int64) ([]UsageRecord, error)
}

// AutomationsProvider is an optional interface adapters may implement to expose
// host-level automation/sidecar jobs and manual one-shot triggers.
type AutomationsProvider interface {
	ListAutomations(ctx context.Context) ([]*conduitv2.AutomationJob, error)
	RunAutomationNow(ctx context.Context, automationID string) (sessionID string, err error)
}

// WorkspaceRootsProvider is an optional interface adapters may implement to expose
// all registered local project/workspace roots for safe read-only file preview/download.
type WorkspaceRootsProvider interface {
	ListWorkspaceRoots() []string
}

// AuthorizedRootsProvider is an optional interface adapters may implement to declare
// additional read-only artifact/brain directories authorized for a given session
// (e.g., Antigravity's brain/<convID>), replacing any hardcoded vendor paths in FileGuard.
type AuthorizedRootsProvider interface {
	AuthorizedRoots(sessionID string) []string
}
