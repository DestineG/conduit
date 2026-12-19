package codex

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
)

func (r *Runtime) GetControlCatalog(ctx context.Context, nativeID, workspaceRoot string) (*model.ControlCatalog, error) {
	cat := &model.ControlCatalog{
		AgentID:           AgentID,
		SessionID:         nativeID,
		AccountID:         r.env.AccountID,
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
	if len(cat.Models) == 0 {
		// A cache hit is useful for display, but cannot validate new model IDs.
		cat.ModelReadOnlyReason = unavailableModels
	}
	cat.Models = r.cachedModels(cat.Models)
	if len(cat.Models) == 0 {
		cat.ModelScope = model.ControlScopeReadOnly
	}
	if err == nil {
		cat.QuotaWindows, _ = r.quotaWithRPC(ctx, rpc)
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
	rpc, err := r.acquireRPC(ctx)
	if err != nil {
		return ReadLatestRolloutQuota(r.homeDir), nil
	}
	return r.quotaWithRPC(ctx, rpc)
}

func (r *Runtime) quotaWithRPC(ctx context.Context, rpc rpcSnapshot) ([]model.QuotaWindow, error) {
	now := time.Now().UnixMilli()
	{
		var resp struct {
			RateLimits          *rateLimitPayload            `json:"rateLimits"`
			RateLimitsSnake     *rateLimitPayload            `json:"rate_limits"`
			RateLimitsByLimitID map[string]*rateLimitPayload `json:"rateLimitsByLimitId"`
		}
		callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		err := rpc.Call(callCtx, "account/rateLimits/read", map[string]any{}, &resp)
		cancel()
		if err == nil {
			rl := resp.RateLimits
			if rl == nil {
				rl = resp.RateLimitsSnake
			}
			var all []model.QuotaWindow
			for _, key := range slices.Sorted(maps.Keys(resp.RateLimitsByLimitID)) {
				wins := convertRateLimitPayload(resp.RateLimitsByLimitID[key], now)
				for i := range wins {
					wins[i].GroupLabel = key
				}
				all = append(all, wins...)
			}
			if len(all) > 0 {
				return all, nil
			}
			if wins := convertRateLimitPayload(rl, now); len(wins) > 0 {
				return wins, nil
			}
		}
	}
	select {
	case <-rpc.Done():
		return nil, model.NewError(model.ErrorCodeAgentUnavailable, "Codex 已断开")
	default:
	}
	return ReadLatestRolloutQuota(r.homeDir), nil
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

// StartLogin initiates interactive chatgptDeviceCode, apiKey, or browser OAuth login via codex app-server.
func (r *Runtime) StartLogin(ctx context.Context, req driver.LoginStartReq) (driver.LoginSession, error) {
	rpc, err := r.acquireRPC(ctx)
	if err != nil {
		return nil, err
	}
	params := map[string]any{}
	switch req.Method {
	case model.AccountLoginMethodChatGPTDeviceCode, model.AccountLoginMethodUnspecified:
		params["type"] = "chatgptDeviceCode"
	case model.AccountLoginMethodAPIKey:
		params["type"] = "apiKey"
		params["apiKey"] = req.APIKey
	case model.AccountLoginMethodBrowserOAuth:
		params["type"] = "chatgpt"
	default:
		return nil, model.NewError(model.ErrorCodeInvalidArgument, "unsupported login method")
	}

	var resp struct {
		Type            string `json:"type"`
		LoginID         string `json:"loginId"`
		UserCode        string `json:"userCode"`
		VerificationURL string `json:"verificationUrl"`
		AuthURL         string `json:"authUrl"`
	}
	if err := rpc.Call(ctx, "account/login/start", params, &resp); err != nil {
		return nil, err
	}
	loginID := firstNonEmpty(resp.LoginID, ids.NewPrefixed("login"))
	verURL := firstNonEmpty(resp.VerificationURL, resp.AuthURL)
	status := model.AccountLoginStatusPending
	if req.Method == model.AccountLoginMethodAPIKey {
		status = model.AccountLoginStatusCompleted
	}
	ch := model.AccountLoginChallenge{
		LoginID:         loginID,
		AccountID:       r.env.AccountID,
		Method:          req.Method,
		Status:          status,
		UserCode:        resp.UserCode,
		VerificationURL: verURL,
		ExpiresAtMs:     time.Now().Add(15 * time.Minute).UnixMilli(),
	}
	sess := &codexLoginSession{
		rpc:       rpc,
		challenge: ch,
		updates:   make(chan model.AccountLoginChallenge, 4),
	}
	r.mu.Lock()
	r.loginSessions[loginID] = sess
	r.mu.Unlock()
	if status == model.AccountLoginStatusCompleted {
		sess.emit(ch)
	}
	return sess, nil
}

type codexLoginSession struct {
	rpc       rpcSnapshot
	mu        sync.Mutex
	challenge model.AccountLoginChallenge
	updates   chan model.AccountLoginChallenge
	closed    bool
}

func (s *codexLoginSession) Challenge() model.AccountLoginChallenge {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.challenge
}

func (s *codexLoginSession) Updates() <-chan model.AccountLoginChallenge { return s.updates }

func (s *codexLoginSession) emit(ch model.AccountLoginChallenge) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.challenge = ch
	select {
	case s.updates <- ch:
	default:
	}
	if ch.Status != model.AccountLoginStatusPending {
		s.closed = true
		close(s.updates)
	}
	s.mu.Unlock()
}

func (s *codexLoginSession) Cancel(ctx context.Context) error {
	ch := s.Challenge()
	if s.rpc.RPCClient != nil && ch.LoginID != "" {
		_ = s.rpc.Call(ctx, "account/login/cancel", map[string]any{"loginId": ch.LoginID}, nil)
	}
	ch.Status = model.AccountLoginStatusCancelled
	s.emit(ch)
	return nil
}
