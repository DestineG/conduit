package driver

import (
	"context"
	"net/http"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// FactSink receives immutable observations emitted by a driver runtime.
// Drivers NEVER mutate SessionPhase or store state directly.
type FactSink func(model.Fact)

// HTTPRegistrar allows a driver to register loopback-only HTTP hook endpoints
// (e.g. /internal/hooks/antigravity) without importing transport/access.
type HTTPRegistrar interface {
	HandleHTTP(pattern string, h http.Handler)
}

// HotSessionHintSetter is optionally implemented by driver runtimes (e.g. Antigravity)
// so the kernel can inform polling loops which native session IDs are currently hot
// (attached, have an ActiveTurn, or have open runs) (#408, #409).
type HotSessionHintSetter interface {
	SetHotSessions(nativeIDs []string)
}

// AuthorizedRootsProvider is optionally implemented by drivers (e.g. Antigravity)
// to supply default per-session authorized roots (such as brain/<nativeID>) even for
// migrated or cold-attached sessions before discovery completes (#415).
type AuthorizedRootsProvider interface {
	DefaultAuthorizedRoots(nativeID string) []string
}

// TopLevelReconciler is optionally implemented by driver runtimes (e.g. Antigravity)
// to verify local USER sessions missing from a complete online top-level list (#419).
type TopLevelReconciler interface {
	ReconcileMissingSession(ctx context.Context, nativeID string) (reconcileKind model.SessionKind, deleted bool, ok bool)
}

// IdleReleaser is optionally implemented by driver runtimes (e.g. Codex) so RuntimePool
// idle reaping releases heavy subprocesses (app-server) without stopping lightweight rollout pollers (#466 P1-3).
type IdleReleaser interface {
	ReleaseIdle() error
}

// ReferencedFileScanner is optionally implemented by driver runtimes (e.g. Antigravity)
// to lazily scan a session's local transcript for explicitly referenced file:// links
// on VFS cache miss (e.g. after gateway restart or deep history pagination; #557).
type ReferencedFileScanner interface {
	ScanReferencedFiles(ctx context.Context, nativeID string, lastMtimeNs int64) (paths []string, newMtimeNs int64, scanned bool)
}

// AccountEnv provides isolated runtime credentials/directories for one account profile.
type AccountEnv struct {
	AccountID string
	AgentID   string
	Label     string
	Kind      model.AccountKind
	HomeDir   string
	APIKey    string // decrypted in-memory only; never persisted by driver
	BaseURL   string
	Resident  bool // #432 P0-1: non-evictable host-managed or default account runtime
}

type CreateSessionReq struct {
	Title         string
	WorkspaceRoot string
	InitialConfig model.SessionConfig
}

type CreateSessionResult struct {
	SessionID     string
	NativeID      string
	Title         string
	WorkspaceRoot string
	Capabilities  model.Capabilities
	Model         *model.ModelSelection
}

type SendTurnReq struct {
	SessionID       string
	NativeID        string
	TurnID          string
	ClientTurnToken string
	Text            string
	Attachments     []model.AttachmentRef
	Config          model.SessionConfig
	WorkspaceRoot   string
}

type SteerTurnReq struct {
	SessionID            string
	NativeID             string
	ExpectedNativeTurnID string
	Text                 string
	Attachments          []model.AttachmentRef
	Config               model.SessionConfig
}

type HistoryPageReq struct {
	SessionID    string
	NativeID     string
	BeforeCursor string
	Limit        int
}

type HistoryPageResult struct {
	Items      []model.Item
	HasMore    bool
	NextCursor string
}

type PortHistoryReq struct {
	FromAccount AccountEnv
	ToAccount   AccountEnv
	NativeID    string
}

type PortHistoryResult struct {
	PortedNativeID string
	Attempted      bool
	Result         string
}

type LoginStartReq struct {
	Account AccountEnv
	Method  model.AccountLoginMethod
	APIKey  string
}

// LoginSession represents an in-flight interactive login flow (e.g. chatgptDeviceCode).
type LoginSession interface {
	Challenge() model.AccountLoginChallenge
	Updates() <-chan model.AccountLoginChallenge
	Cancel(ctx context.Context) error
}

// Runtime represents one live account-bound driver instance managed by account.RuntimePool.
type Runtime interface {
	AccountID() string
	Start(ctx context.Context, sink FactSink) error
	Stop() error
	Health(ctx context.Context) (state model.AccountState, reason, plan, identityHint string)
	Discover(ctx context.Context) ([]model.FactSessionDiscovered, error)
	CreateSession(ctx context.Context, req CreateSessionReq) (CreateSessionResult, error)
	SendTurn(ctx context.Context, req SendTurnReq) (nativeTurnID string, err error)
	SteerTurn(ctx context.Context, req SteerTurnReq) error
	CancelTurn(ctx context.Context, nativeID, nativeTurnID string) error
	DecideApproval(ctx context.Context, approvalID string, decision model.ApprovalDecision) error
	FetchHistoryPage(ctx context.Context, req HistoryPageReq) (HistoryPageResult, error)
	GetControlCatalog(ctx context.Context, nativeID, workspaceRoot string) (*model.ControlCatalog, error)
	SetSessionConfig(ctx context.Context, nativeID string, cfg model.SessionConfig) error
	ExecuteSlashCommand(ctx context.Context, nativeID, cmdName, args string) (string, error)
	GetSubagentGraph(ctx context.Context, nativeID string, boardLimit int) (*model.SubagentGraph, error)
	RefreshQuota(ctx context.Context) ([]model.QuotaWindow, error)
	DeleteSession(ctx context.Context, nativeID string) error
	ListAutomations(ctx context.Context) ([]model.AutomationJob, error)
	TriggerAutomation(ctx context.Context, automationID string) (string, error)
	StartLogin(ctx context.Context, req LoginStartReq) (LoginSession, error)
}

// UsageBackfiller is an optional interface implemented by drivers that can scan recent
// local history logs (e.g. last 30 days) into idempotent UsageLedgerEntry rows on startup (#388 #3).
type UsageBackfiller interface {
	BackfillUsage(ctx context.Context, env AccountEnv, sinceMs int64) []model.UsageLedgerEntry
}

// InputResponder is an optional interface implemented by runtimes that support answering
// pending interactive user input requests (SESSION_PHASE_WAITING_INPUT; #520 N1).
type InputResponder interface {
	RespondInput(ctx context.Context, nativeID, requestID, answer string) error
}

// SessionAnnotator is an optional interface implemented by runtimes that support syncing
// user annotations (title/pinned/starred/archived) back to the desktop host (#400 #1).
type SessionAnnotator interface {
	UpdateSessionAnnotations(ctx context.Context, nativeID string, title *string, pinned, starred, archived *bool) error
}

// Driver is the stateless factory contract implemented by each agent backend.
// Implementations MUST NOT import store, kernel, account, or gen/proto.
type Driver interface {
	ID() string
	Info() model.AgentInfo
	Capabilities() model.Capabilities
	OpenRuntime(ctx context.Context, env AccountEnv) (Runtime, error)
	ColdDiscover(ctx context.Context, env AccountEnv) ([]model.FactSessionDiscovered, error)
	PortHistory(ctx context.Context, req PortHistoryReq) (PortHistoryResult, error)
	RegisterHooks(mux HTTPRegistrar, sink FactSink)
}
