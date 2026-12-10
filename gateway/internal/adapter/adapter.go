package adapter

import (
	"context"
	"net/http"

	conduitv1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v1"
)

const (
	HookTokenHeader           = "X-Conduit-Hook-Token"
	HistoryExtensionNamespace = "conduit.history.v1"
	HistoryFetchOlderMethod   = "fetch_older"

	SessionExtensionNamespace = "conduit.session.v1"
	SessionUpdateMethod       = "update"
	SessionDeleteMethod       = "delete"
	SessionExtRename          = "conduit.session.v1:rename"
	SessionExtPin             = "conduit.session.v1:pin"
	SessionExtArchive         = "conduit.session.v1:archive"
	SessionExtDelete          = "conduit.session.v1:delete"

	QueueExtensionNamespace       = "conduit.queue.v1"
	AutomationsExtensionNamespace = "conduit.automations.v1"
)

// AutomationItem describes a read-only or manually-triggerable automation/sidecar item.
type AutomationItem struct {
	ID               string `json:"id"`
	AgentID          string `json:"agent_id"`
	Name             string `json:"name"`
	Description      string `json:"description"`
	Kind             string `json:"kind"` // "schedule" | "daemon"
	ScheduleText     string `json:"schedule_text,omitempty"`
	Prompt           string `json:"prompt,omitempty"`
	Model            string `json:"model,omitempty"`
	RestartPolicy    string `json:"restart_policy,omitempty"`
	CanRunNow        bool   `json:"can_run_now"`
	CanToggle        bool   `json:"can_toggle"`
	Protected        bool   `json:"protected"`
	LastRunSessionID string `json:"last_run_session_id,omitempty"`
	LastRunStatus    string `json:"last_run_status,omitempty"`
	LastRunAtMs      int64  `json:"last_run_at_ms,omitempty"`
}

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

// SessionUpdatePatch carries partial metadata updates for conduit.session.v1 / update.
type SessionUpdatePatch struct {
	Title    *string `json:"title,omitempty"`
	Pinned   *bool   `json:"pinned,omitempty"`
	Archived *bool   `json:"archived,omitempty"`
}

// HistoryPage holds one page of cold historical items returned by HistoryPaginator.
// Items MUST be ordered chronologically (oldest first, closest to hot window last).
type HistoryPage struct {
	Items      []*conduitv1.Item
	HasMore    bool
	NextCursor string
}

// EventSink is implemented by core.Gateway and passed to adapters to publish normalized events.
type EventSink interface {
	UpsertSession(sess *conduitv1.Session) error
	UpdateSessionStatus(sessionID string, status conduitv1.SessionStatus, reason string) error
	PublishEvent(ev *conduitv1.SessionEvent) (uint64, error)
	RequestApproval(approval *conduitv1.Approval) (uint64, error)
	ExpireApproval(approvalID string, targetState conduitv1.ApprovalState, reason string) (*conduitv1.Approval, error)
	PutBlob(sessionID, mimeType string, data []byte) (string, error)
	GetTranscriptCursor(sessionID string) (path string, forwardOffset, oldestOffset int64, ok bool)
	SaveTranscriptCursor(sessionID, path string, forwardOffset, oldestOffset int64) error
	CountSessionItemEvents(sessionID string) (int, error)
	HasPendingApprovals(sessionID string) (bool, error)
	ResetSessionEvents(sessionID string) error
	IsSessionDismissed(sessionID string) bool
	ListAgentSessions(agentID string) ([]*conduitv1.Session, error)
	PruneSessionCascade(sessionID string) error
	ResolveBlobFile(blobID string) (filePath, filename, mimeType string, err error)
}

// AgentAdapter is the backend-agnostic interface implemented by mock, Antigravity, Claude Code, Codex, etc.
type AgentAdapter interface {
	Info() *conduitv1.AgentInfo
	Init(ctx context.Context, sink EventSink) error
	ListSessions(ctx context.Context) ([]*conduitv1.Session, error)
	CreateSession(ctx context.Context, req *conduitv1.CreateSessionRequest) (*conduitv1.Session, error)
	SendTurn(ctx context.Context, sessionID string, req *conduitv1.SendTurnRequest) (turnID string, err error)
	CancelTurn(ctx context.Context, sessionID, turnID, reason string) (accepted bool, message string, err error)
	OnApprovalResolved(ctx context.Context, approval *conduitv1.Approval) error
	InvokeExtension(ctx context.Context, sessionID, namespace, method, payloadJSON string) (string, error)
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
// cross-platform rename/pin/archive/delete via conduit.session.v1.
type SessionManager interface {
	UpdateSession(ctx context.Context, sessionID string, patch SessionUpdatePatch) (*conduitv1.Session, error)
	DeleteSession(ctx context.Context, sessionID string, localOnly bool) (remoteDeleted bool, err error)
}

// ControlCatalogProvider is an optional interface adapters may implement to advertise
// models/reasoning efforts, slash commands, and schema-driven permission/sandbox settings.
type ControlCatalogProvider interface {
	GetControlCatalog(ctx context.Context, req *conduitv1.GetControlCatalogRequest) (*conduitv1.ControlCatalog, error)
}

// SessionConfigUpdater is an optional interface adapters may implement to apply
// model/reasoning and setting changes to a session.
type SessionConfigUpdater interface {
	UpdateSessionConfig(ctx context.Context, req *conduitv1.UpdateSessionConfigRequest) (*conduitv1.UpdateSessionConfigResponse, error)
}

// SlashCommandExecutor is an optional interface adapters may implement to execute
// structured CONTROL_ACTION slash commands.
type SlashCommandExecutor interface {
	ExecuteSlashCommand(ctx context.Context, req *conduitv1.ExecuteSlashCommandRequest) (*conduitv1.ExecuteSlashCommandResponse, error)
}

// SubagentGraphProvider is an optional interface adapters may implement to return
// multi-agent collaboration topology (Swarm roster, threads, and message board).
type SubagentGraphProvider interface {
	GetSubagentGraph(ctx context.Context, sessionID string, boardLimit int32) (*conduitv1.SubagentGraph, error)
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
// upward pagination of cold historical items via conduit.history.v1 / fetch_older.
type HistoryPaginator interface {
	FetchOlderHistory(ctx context.Context, sessionID, beforeCursor string, limit int) (*HistoryPage, error)
}

// UsageStatsProvider is an optional interface adapters may implement to contribute
// cached local token telemetry to the cross-platform GetUsageStats report.
type UsageStatsProvider interface {
	CollectUsageRecords(ctx context.Context, sinceMs int64) ([]UsageRecord, error)
}

// AutomationsProvider is an optional interface adapters may implement to expose
// read-only automation/sidecar status and safe manual one-shot runs via conduit.automations.v1.
type AutomationsProvider interface {
	ListAutomations(ctx context.Context) ([]AutomationItem, error)
	RunAutomationNow(ctx context.Context, automationID string) (sessionID string, err error)
}

// WorkspaceRootsProvider is an optional interface adapters may implement to expose
// all registered local project/workspace roots for safe read-only file preview/download.
type WorkspaceRootsProvider interface {
	ListWorkspaceRoots() []string
}
