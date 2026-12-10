//go:build devfake

package fake

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
)

// Driver is a deterministic in-memory fake driver compiled ONLY under -tags devfake.
type Driver struct{}

func New() *Driver { return &Driver{} }

func (d *Driver) ID() string { return "fake" }

func (d *Driver) Capabilities() model.Capabilities {
	return model.Capabilities{
		InteractiveApproval:   model.ApprovalCapabilityNativeRPC,
		StreamingGranularity:  model.StreamingGranularityToken,
		StructuredDiff:        true,
		Artifacts:             true,
		Interrupt:             model.InterruptCapabilityGracefulRPC,
		Steer:                 true,
		SendMessage:           true,
		CreateSession:         true,
		HistoryPagination:     true,
		MessageQueue:          true,
		FileAccess:            true,
		CanRenameSession:      true,
		CanPinSession:         true,
		CanArchiveSession:     true,
		CanDeleteSession:      true,
		ModelScope:            model.ControlScopeNextTurn,
		SlashCommandScope:     model.ControlScopeSessionLive,
		PermissionScope:       model.ControlScopeNextTurn,
		SupportedAttachments:  []string{"image/*", "*/*"},
		AccountSwitchMode:     model.AccountSwitchModeHot,
		APIKeyProfile:           true,
		SupportsClientTurnToken: true,
		TurnLifecycleEvents:     true,
	}
}

func (d *Driver) Info() model.AgentInfo {
	return model.AgentInfo{
		AgentID:             "fake",
		DisplayName:         "Dev Fake Agent",
		Version:             "3.0.0-devfake",
		Available:           true,
		DefaultAccountID:    "fake/default",
		DefaultCapabilities: d.Capabilities(),
	}
}

func (d *Driver) OpenRuntime(ctx context.Context, env driver.AccountEnv) (driver.Runtime, error) {
	return &Runtime{env: env, caps: d.Capabilities()}, nil
}

func (d *Driver) ColdDiscover(ctx context.Context, env driver.AccountEnv) ([]model.FactSessionDiscovered, error) {
	return nil, nil
}

func (d *Driver) PortHistory(ctx context.Context, req driver.PortHistoryReq) (driver.PortHistoryResult, error) {
	return driver.PortHistoryResult{PortedNativeID: req.NativeID, Attempted: true, Result: "ok"}, nil
}

func (d *Driver) RegisterHooks(mux driver.HTTPRegistrar, sink driver.FactSink) {}

type Runtime struct {
	env  driver.AccountEnv
	caps model.Capabilities
	mu   sync.Mutex
	sink driver.FactSink
}

func (r *Runtime) AccountID() string { return r.env.AccountID }

func (r *Runtime) Start(ctx context.Context, sink driver.FactSink) error {
	r.mu.Lock()
	r.sink = sink
	r.mu.Unlock()
	return nil
}

func (r *Runtime) Stop() error { return nil }

func (r *Runtime) Health(ctx context.Context) (model.AccountState, string, string, string) {
	return model.AccountStateReady, "", "devfake", r.env.Label
}

func (r *Runtime) Discover(ctx context.Context) ([]model.FactSessionDiscovered, error) {
	return nil, nil
}

func (r *Runtime) CreateSession(ctx context.Context, req driver.CreateSessionReq) (driver.CreateSessionResult, error) {
	nid := ids.NewPrefixed("fake")
	title := req.Title
	if title == "" {
		title = "Fake Session"
	}
	return driver.CreateSessionResult{
		NativeID:      nid,
		Title:         title,
		WorkspaceRoot: req.WorkspaceRoot,
		Capabilities:  r.caps,
		Model:         &model.ModelSelection{ModelID: "fake-v1", DisplayLabel: "Fake v1"},
	}, nil
}

func (r *Runtime) SendTurn(ctx context.Context, req driver.SendTurnReq) (string, error) {
	nativeTurnID := ids.NewPrefixed("fturn")
	r.mu.Lock()
	sink := r.sink
	r.mu.Unlock()
	if sink == nil {
		return nativeTurnID, nil
	}
	go func() {
		now := time.Now().UnixMilli()
		sink(model.FactTurnStarted{
			FactMeta:        model.FactMeta{SID: req.SessionID, TsMs: now},
			TurnID:          req.TurnID,
			NativeTurnID:    nativeTurnID,
			ClientTurnToken: req.ClientTurnToken,
			AccountID:       r.env.AccountID,
			PromptPreview:   req.Text,
		})
		itemID := ids.NewPrefixed("item")
		reply := fmt.Sprintf("Echo(%s): %s", r.env.AccountID, strings.TrimSpace(req.Text))
		sink(model.FactItemUpsert{
			FactMeta: model.FactMeta{SID: req.SessionID, TsMs: time.Now().UnixMilli()},
			Item: model.Item{
				ItemID:      itemID,
				TurnID:      req.TurnID,
				Kind:        model.ItemKindMarkdown,
				Status:      model.ItemStatusCompleted,
				Text:        reply,
				StartedAtMs: now,
				UpdatedAtMs: time.Now().UnixMilli(),
			},
		})
		sink(model.FactTurnCompleted{
			FactMeta:     model.FactMeta{SID: req.SessionID, TsMs: time.Now().UnixMilli()},
			TurnID:       req.TurnID,
			NativeTurnID: nativeTurnID,
			Outcome:      "completed",
			Usage:        &model.UsageMetrics{InputTokens: 10, OutputTokens: 20},
		})
	}()
	return nativeTurnID, nil
}

func (r *Runtime) SteerTurn(ctx context.Context, req driver.SteerTurnReq) error { return nil }
func (r *Runtime) CancelTurn(ctx context.Context, nativeID, nativeTurnID string) error {
	return nil
}
func (r *Runtime) DecideApproval(ctx context.Context, approvalID string, decision model.ApprovalDecision) error {
	return nil
}
func (r *Runtime) FetchHistoryPage(ctx context.Context, req driver.HistoryPageReq) (driver.HistoryPageResult, error) {
	return driver.HistoryPageResult{}, nil
}
func (r *Runtime) GetControlCatalog(ctx context.Context, nativeID, workspaceRoot string) (*model.ControlCatalog, error) {
	return &model.ControlCatalog{
		AgentID:    "fake",
		AccountID:  r.env.AccountID,
		Revision:   "1",
		ModelScope: model.ControlScopeNextTurn,
		Models: []model.ModelDescriptor{
			{ModelID: "fake-v1", DisplayName: "Fake v1", IsDefault: true, Available: true},
		},
	}, nil
}
func (r *Runtime) SetSessionConfig(ctx context.Context, nativeID string, cfg model.SessionConfig) error {
	return nil
}
func (r *Runtime) ExecuteSlashCommand(ctx context.Context, nativeID, cmdName, args string) (string, error) {
	return "Executed /" + cmdName, nil
}
func (r *Runtime) GetSubagentGraph(ctx context.Context, nativeID string, boardLimit int) (*model.SubagentGraph, error) {
	return nil, nil
}
func (r *Runtime) RefreshQuota(ctx context.Context) ([]model.QuotaWindow, error) { return nil, nil }
func (r *Runtime) DeleteSession(ctx context.Context, nativeID string) error      { return nil }
func (r *Runtime) ListAutomations(ctx context.Context) ([]model.AutomationJob, error) {
	return nil, nil
}
func (r *Runtime) TriggerAutomation(ctx context.Context, automationID string) (string, error) {
	return "", model.NewError(model.ErrorCodeUnsupported, "fake automations unsupported")
}
func (r *Runtime) StartLogin(ctx context.Context, req driver.LoginStartReq) (driver.LoginSession, error) {
	return nil, model.NewError(model.ErrorCodeUnsupported, "fake login unsupported")
}
