package driver

import (
	"context"
	"net/http"
	"sync/atomic"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// FactSink receives immutable observations emitted by a driver runtime.
// Drivers NEVER mutate SessionPhase or store state directly.
type FactSink func(model.Fact)

const (
	MaxHookPayloadBytes = 2 << 20
	HookDeadlineHeader  = "X-Conduit-Hook-Deadline-Ms"
	HookEventHeader     = "X-Conduit-Hook-Event"
)

// HTTPRegistrar allows a driver to register loopback-only HTTP hook endpoints
// (e.g. /internal/hooks/antigravity) without importing transport/access.
type HTTPRegistrar interface {
	HandleHTTP(pattern string, h http.Handler)
}

// SnapshotCleaner removes driver-specific artifacts from persisted session snapshots.
type SnapshotCleaner interface {
	CleanSnapshotItems([]model.Item) []model.Item
}

// SessionIDNormalizer converts a driver-specific session ID to its canonical form.
type SessionIDNormalizer interface {
	NormalizeSessionID(rawID string) string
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

type ReconcileAction uint8

const (
	ReconcileKeep ReconcileAction = iota
	ReconcileArchive
	ReconcileReclassify
	ReconcileDetach
	ReconcileDelete
)

type ReconcileResult struct {
	ParentNativeID string
	Action         ReconcileAction
	NewKind        model.SessionKind
	Archived       bool
}

// ReconcileRequest binds a lookup to the snapshot that identified missing sessions.
type ReconcileRequest struct {
	NativeIDs                           []string
	ExpectedAuthGen, ExpectedRuntimeGen uint64
}

type ReconcileResponse struct {
	Results map[string]ReconcileResult
	Token   uint64
	// OnApplied acknowledges a complete round after all kernel writes succeed.
	OnApplied func()
}

// TopLevelReconciler verifies missing sessions for the standard desktop. Missing results mean Keep.
type TopLevelReconciler interface {
	ReconcileMissingSessions(ctx context.Context, req ReconcileRequest) (ReconcileResponse, error)
	IsReconcileFresh(req ReconcileRequest, token uint64) bool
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

type RuntimeEnv struct {
	AgentID, StandardSourceID, CacheDir string
	// Shared with the source coordinator. Zero disables desktop sampling.
	QuotaSelection *atomic.Uint64
}
type SourceLayout struct {
	Root, Tree, ExtraEnv string
	Shapes               []string
	Transcript           bool
	Limits               func([]byte, int64) []model.QuotaWindow
	Header               func([]byte) (string, bool)
	HydrationStep        func([]byte) (int64, bool)
	Decode               func(string, string, int, []byte) []model.Item
}

type LayoutProvider interface{ SourceLayout() SourceLayout }
type ExternalHistory interface {
	Page(context.Context, model.SessionRecord, HistoryPageReq) (HistoryPageResult, error)
}

type CreateSessionReq struct {
	WorkspaceKind model.WorkspaceKind
	WorkspaceID   string
	InitialPrompt string
	Title         string
	WorkspaceRoot string
	InitialConfig model.SessionConfig
}

type CreateSessionResult struct {
	InitialPromptDispatched bool // Creation already sent the first user turn.
	SessionID               string
	NativeID                string
	Title                   string
	WorkspaceRoot           string
	Capabilities            model.Capabilities
	Model                   *model.ModelSelection
}

type SendTurnReq struct {
	// BindConnection validates the dispatch on the selected transport before writing.
	BindConnection  func(model.Retirement) bool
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
	// Non-nil when the provider distinguishes terminal turns from inferred statuses.
	TerminalTurns map[string]bool
	Items         []model.Item
	HasMore       bool
	NextCursor    string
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
// Implementations MUST NOT import store, kernel, agent, or gen/proto.
type Driver interface {
	ID() string
	Info() model.AgentInfo
	Capabilities() model.Capabilities
	OpenRuntime(ctx context.Context, env RuntimeEnv) (Runtime, error)
	ColdDiscover(ctx context.Context, env RuntimeEnv) ([]model.FactSessionDiscovered, error)

	RegisterHooks(mux HTTPRegistrar, sink FactSink)
}
