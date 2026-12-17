package driver

import (
	"context"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// Unsupported provides explicit defaults for optional Runtime operations.
// Embed by value and override the operations advertised by Capabilities.
type Unsupported struct{}

func unsupported() error {
	return model.NewError(model.ErrorCodeUnsupported, "operation unsupported by this driver")
}

func (Unsupported) SteerTurn(ctx context.Context, req SteerTurnReq) error { return unsupported() }
func (Unsupported) CancelTurn(ctx context.Context, nativeID, nativeTurnID string) error {
	return unsupported()
}

func (Unsupported) DecideApproval(ctx context.Context, approvalID string, decision model.ApprovalDecision) error {
	return unsupported()
}

func (Unsupported) FetchHistoryPage(ctx context.Context, req HistoryPageReq) (HistoryPageResult, error) {
	return HistoryPageResult{}, unsupported()
}

func (Unsupported) GetControlCatalog(ctx context.Context, nativeID, workspaceRoot string) (*model.ControlCatalog, error) {
	return nil, unsupported()
}

func (Unsupported) SetSessionConfig(ctx context.Context, nativeID string, cfg model.SessionConfig) error {
	return unsupported()
}

func (Unsupported) ExecuteSlashCommand(ctx context.Context, nativeID, cmdName, args string) (string, error) {
	return "", unsupported()
}

func (Unsupported) GetSubagentGraph(ctx context.Context, nativeID string, boardLimit int) (*model.SubagentGraph, error) {
	return nil, unsupported()
}

func (Unsupported) RefreshQuota(ctx context.Context) ([]model.QuotaWindow, error) {
	return nil, unsupported()
}

func (Unsupported) DeleteSession(ctx context.Context, nativeID string) error { return unsupported() }
func (Unsupported) ListAutomations(ctx context.Context) ([]model.AutomationJob, error) {
	return nil, unsupported()
}

func (Unsupported) TriggerAutomation(ctx context.Context, automationID string) (string, error) {
	return "", unsupported()
}

func (Unsupported) StartLogin(ctx context.Context, req LoginStartReq) (LoginSession, error) {
	return nil, unsupported()
}
