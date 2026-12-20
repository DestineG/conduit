package codex

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (r *Runtime) GetControlCatalog(ctx context.Context, nativeID, workspaceRoot string) (*model.ControlCatalog, error) {
	cat := &model.ControlCatalog{
		AgentID:   AgentID,
		SessionID: nativeID,

		Revision:          fmt.Sprintf("%d", time.Now().Unix()),
		ModelScope:        model.ControlScopeNextTurn,
		SlashCommandScope: model.ControlScopeSessionLive,
		Settings: []model.SettingDescriptor{
			{
				Key:          "approval_policy",
				Label:        "审批策略",
				Category:     model.SettingCategoryPermission,
				Scope:        model.ControlScopeNextTurn,
				DefaultValue: "",
				Icon:         model.SettingIconShield,
				Options: []model.SettingOption{
					{Value: "on-request", Label: "按需审批", RiskLevel: model.RiskLevelLow},
					{Value: "untrusted", Label: "仅非受信命令审批", RiskLevel: model.RiskLevelMedium},
					{Value: "never", Label: "自动放行", RiskLevel: model.RiskLevelHigh, RequiresConfirmation: true},
				},
			},
			{
				Key:          "sandbox_mode",
				Label:        "沙箱边界",
				Category:     model.SettingCategorySandbox,
				Scope:        model.ControlScopeNextTurn,
				DefaultValue: "",
				Icon:         model.SettingIconLock,
				Options: []model.SettingOption{
					{Value: "read-only", Label: "只读", RiskLevel: model.RiskLevelLow},
					{Value: "workspace-write", Label: "工作区可写", RiskLevel: model.RiskLevelMedium},
					{Value: "danger-full-access", Label: "完全访问", RiskLevel: model.RiskLevelCritical, RequiresConfirmation: true},
				},
			},
		},
		SlashCommands: []model.SlashCommand{
			{Name: "compact", Description: "压缩当前会话上下文", ExecutionMode: model.SlashExecControlAction, Behavior: model.SlashBehaviorImmediateSend, Source: model.SlashSourceAgentBuiltin, Available: true},
			{Name: "diff", Description: "查看当前工作区变更", ExecutionMode: model.SlashExecPromptPrefix, Behavior: model.SlashBehaviorFillComposer, Source: model.SlashSourceAgentBuiltin, Available: true},
			{Name: "review", Description: "评审当前改动", ExecutionMode: model.SlashExecPromptPrefix, Behavior: model.SlashBehaviorFillComposer, Source: model.SlashSourceAgentBuiltin, Available: true},
		},
	}

	rpc, err := r.acquireRPC(ctx)
	generation := r.currentAuthGen()
	if err == nil {
		var mResp struct {
			Data []struct {
				ID                       string `json:"id"`
				Model                    string `json:"model"`
				DisplayName              string `json:"displayName"`
				Description              string `json:"description"`
				IsDefault                bool   `json:"isDefault"`
				DefaultReasoningEffort   string `json:"defaultReasoningEffort"`
				SupportedReasoningEffort []struct {
					ReasoningEffort string `json:"reasoningEffort"`
					Description     string `json:"description"`
				} `json:"supportedReasoningEfforts"`
			} `json:"data"`
		}
		callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		if rpc.Call(callCtx, "model/list", map[string]any{}, &mResp) == nil {
			for _, m := range mResp.Data {
				id := firstNonEmpty(m.Model, m.ID)
				if id == "" {
					continue
				}
				md := model.ModelDescriptor{
					ModelID:                id,
					DisplayName:            firstNonEmpty(m.DisplayName, id),
					Description:            m.Description,
					IsDefault:              m.IsDefault,
					Available:              true,
					DefaultReasoningEffort: m.DefaultReasoningEffort,
				}
				for _, re := range m.SupportedReasoningEffort {
					md.ReasoningEfforts = append(md.ReasoningEfforts, model.ReasoningEffortOption{
						ID:          re.ReasoningEffort,
						Label:       re.ReasoningEffort,
						Description: re.Description,
					})
				}
				cat.Models = append(cat.Models, md)
			}
		}
		cancel()
	}
	r.mu.Lock()
	if r.authGen != generation || err == nil && (rpc.gen != r.rpcGen || r.rpc != rpc.RPCClient) {
		cat.Models = nil
	}
	r.mu.Unlock()
	if len(cat.Models) == 0 {
		// A cache hit is useful for display, but cannot validate new model IDs.
		cat.ModelReadOnlyReason = unavailableModels
	}
	cat.Models = r.cachedModels(cat.Models)
	if len(cat.Models) == 0 {
		cat.ModelScope = model.ControlScopeReadOnly
	}

	cfg := ParseCodexConfigToml(r.homeDir)
	r.mu.Lock()
	var actual [2]string
	if err == nil && rpc.gen == r.rpcGen && r.rpc == rpc.RPCClient {
		actual = r.policies[nativeID]
	}
	r.mu.Unlock()
	for i, val := range []string{cfg.ApprovalPolicy, cfg.SandboxMode} {
		desc := "不覆盖桌面策略"
		if val != "" {
			desc += " (config.toml: " + val + ")"
		}
		if actual[i] != "" {
			desc += "，当前会话 " + actual[i]
		}
		setting := &cat.Settings[i]
		setting.Options = append([]model.SettingOption{{Label: "继承桌面默认", Description: desc}}, setting.Options...)
	}
	return cat, nil
}

func (r *Runtime) SetSessionConfig(ctx context.Context, nativeID string, cfg model.SessionConfig) error {
	// Codex applies model/effort/policy at turn/start boundary.
	return nil
}

func (r *Runtime) ExecuteSlashCommand(ctx context.Context, nativeID, cmdName, args string) (string, error) {
	rpc, err := r.acquireRPC(ctx)
	if err != nil {
		return "", err
	}
	switch strings.ToLower(strings.TrimSpace(cmdName)) {
	case "compact":
		if err := rpc.Call(ctx, "thread/compact/start", map[string]any{"threadId": nativeID}, nil); err != nil {
			return "", err
		}
		return "已触发上下文压缩", nil
	case "fork":
		var resp struct {
			Thread struct {
				ID string `json:"id"`
			} `json:"thread"`
		}
		if err := rpc.Call(ctx, "thread/fork", map[string]any{"threadId": nativeID}, &resp); err != nil {
			return "", err
		}
		return fmt.Sprintf("已创建分支会话 %s", resp.Thread.ID), nil
	case "review":
		params := map[string]any{"threadId": nativeID}
		if strings.TrimSpace(args) != "" {
			params["instructions"] = strings.TrimSpace(args)
		}
		if err := rpc.Call(ctx, "review/start", params, nil); err != nil {
			return "", err
		}
		return "已启动代码评审", nil
	default:
		return "", model.NewError(model.ErrorCodeUnsupported, "unsupported codex slash command: "+cmdName)
	}
}

func (r *Runtime) GetSubagentGraph(ctx context.Context, nativeID string, boardLimit int) (*model.SubagentGraph, error) {
	return nil, nil
}

func (r *Runtime) RefreshQuota(ctx context.Context) ([]model.QuotaWindow, error) {
	if gate := r.env.QuotaSelection; gate != nil && gate.Load() == 0 {
		return nil, nil
	}
	rpc, err := r.acquireRPC(ctx)
	if err != nil {
		return nil, classifyCodexError(err)
	}
	r.mu.Lock()
	if r.rpcGen != rpc.gen || r.rpc != rpc.RPCClient {
		r.mu.Unlock()
		return nil, model.NewError(model.ErrorCodeAgentUnavailable, "Codex 已断开")
	}
	// Both a login change and a disconnect retire this signal.
	if r.desktopDone == nil {
		r.desktopDone = make(chan struct{})
	}
	driver.BindQuotaRead(ctx, r.desktopDone, rpc.Done())
	r.mu.Unlock()
	return r.quotaWithRPC(ctx, rpc)
}

func (r *Runtime) quotaWithRPC(ctx context.Context, rpc rpcSnapshot) ([]model.QuotaWindow, error) {
	now := time.Now().UnixMilli()
	var resp json.RawMessage
	callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if err := rpc.Call(callCtx, "account/rateLimits/read", map[string]any{}, &resp); err == nil {
		if wins := limits(resp, now); len(wins) > 0 {
			return wins, nil
		}
	} else if classifyErrorMessage(err.Error()) == "auth" {
		return nil, classifyCodexError(err)
	}
	select {
	case <-rpc.Done():
		return nil, model.NewError(model.ErrorCodeAgentUnavailable, "Codex 已断开")
	default:
	}
	return nil, errors.New("quota unavailable")
}

func (r *Runtime) DeleteSession(ctx context.Context, nativeID string) error {
	rpc, err := r.acquireRPC(ctx)
	if err != nil {
		return err
	}
	return rpc.Call(ctx, "thread/archive", map[string]any{"threadId": nativeID}, nil)
}

func (r *Runtime) ListAutomations(ctx context.Context) ([]model.AutomationJob, error) {
	return nil, nil
}

func (r *Runtime) TriggerAutomation(ctx context.Context, automationID string) (string, error) {
	return "", model.NewError(model.ErrorCodeUnsupported, "codex automations unsupported")
}
