package driver

import (
	"context"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

type RuntimeLifecycle interface {
	AccountID() string
	Start(ctx context.Context, sink FactSink) error
	Stop() error
	Health(ctx context.Context) (state model.AccountState, reason, plan, identityHint string)
	Discover(ctx context.Context) ([]model.FactSessionDiscovered, error)
	CreateSession(ctx context.Context, req CreateSessionReq) (CreateSessionResult, error)
	DeleteSession(ctx context.Context, nativeID string) error
	StartLogin(ctx context.Context, req LoginStartReq) (LoginSession, error)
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

// Runtime preserves the account pool contract. InputResponder remains opt-in.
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
