package driver

import (
	"context"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

type RuntimeLifecycle interface {
	Start(ctx context.Context, sink FactSink) error
	Stop() error

	Discover(ctx context.Context) ([]model.FactSessionDiscovered, error)
	CreateSession(ctx context.Context, req CreateSessionReq) (CreateSessionResult, error)
	DeleteSession(ctx context.Context, nativeID string) error
}

type TurnWriter interface {
	SendTurn(ctx context.Context, req SendTurnReq) (nativeTurnID string, err error)
	SteerTurn(ctx context.Context, req SteerTurnReq) error
	CancelTurn(ctx context.Context, nativeID, nativeTurnID string) error
}

type HistoryReader interface {
	FetchHistoryPage(ctx context.Context, req HistoryPageReq) (HistoryPageResult, error)
}

type CatalogProvider interface {
	GetControlCatalog(ctx context.Context, nativeID, workspaceRoot string) (*model.ControlCatalog, error)
	SetSessionConfig(ctx context.Context, nativeID string, cfg model.SessionConfig) error
	ExecuteSlashCommand(ctx context.Context, nativeID, cmdName, args string) (string, error)
}

type ApprovalHandler interface {
	DecideApproval(ctx context.Context, approvalID string, decision model.ApprovalDecision) error
}

type GraphReader interface {
	GetSubagentGraph(ctx context.Context, nativeID string, boardLimit int) (*model.SubagentGraph, error)
}

type QuotaReader interface {
	RefreshQuota(ctx context.Context) ([]model.QuotaWindow, error)
}

type AutomationProvider interface {
	ListAutomations(ctx context.Context) ([]model.AutomationJob, error)
	TriggerAutomation(ctx context.Context, automationID string) (string, error)
}

type LiveApprovalReporter interface {
	LiveApprovals(nativeID string) []model.Approval
}

// LiveInputReporter returns only requests still owned by the current connection.
type LiveInputReporter interface {
	LiveInputs(nativeID string) []model.PendingInput
}

// ConnectedTurns snapshots the keys and their retirement signal atomically.
type ConnectedTurns interface {
	LiveTurnSnapshot(nativeID string) ([]string, model.Retirement)
}

// LiveTurnReporter snapshots confirmed, keyed work without starting a runtime.
type LiveTurnReporter interface {
	LiveTurnIDs(nativeID string) []string
}

// Runtime is the standard desktop process contract. InputResponder remains opt-in.
type Runtime interface {
	RuntimeLifecycle
	TurnWriter
	HistoryReader
	CatalogProvider
	ApprovalHandler
	GraphReader
	QuotaReader
	AutomationProvider
}

type quotaReadKey struct{}

// QuotaRead binds the provider login and the transport independently.
// The pipe can close while its disconnect callback is still waiting.
type QuotaRead struct{ Desktop, Transport model.Retirement }

func CaptureQuotaRead(ctx context.Context, read *QuotaRead) context.Context {
	return context.WithValue(ctx, quotaReadKey{}, read)
}

func BindQuotaRead(ctx context.Context, desktop, transport model.Retirement) {
	if read, ok := ctx.Value(quotaReadKey{}).(*QuotaRead); ok {
		*read = QuotaRead{Desktop: desktop, Transport: transport}
	}
}
