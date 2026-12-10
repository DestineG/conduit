package mock

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/adapter"
	conduitv1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v1"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
)

type Adapter struct {
	sink adapter.EventSink

	mu               sync.Mutex
	sessions         map[string]*conduitv1.Session
	activeCancels    map[string]context.CancelFunc // session_id -> cancel
	pendingApprovals map[string]chan *conduitv1.Approval
	StepDelay        time.Duration // configurable for fast tests
}

func New() *Adapter {
	return &Adapter{
		sessions:         make(map[string]*conduitv1.Session),
		activeCancels:    make(map[string]context.CancelFunc),
		pendingApprovals: make(map[string]chan *conduitv1.Approval),
		StepDelay:        25 * time.Millisecond,
	}
}

func defaultCapabilities() *conduitv1.Capabilities {
	return &conduitv1.Capabilities{
		InteractiveApproval:          conduitv1.ApprovalCapability_APPROVAL_CAPABILITY_NATIVE_RPC,
		ApprovalArgOverwrite:         true,
		StreamingGranularity:         conduitv1.StreamingGranularity_STREAMING_GRANULARITY_TOKEN,
		StructuredDiff:               true,
		SubagentGraph:                true,
		Artifacts:                    true,
		Interrupt:                    conduitv1.InterruptCapability_INTERRUPT_CAPABILITY_GRACEFUL_RPC,
		SendMessage:                  true,
		CreateSession:                true,
		AttachExistingDesktopSession: true,
		ModelSwitchMidSession:        true,
		RawTerminal:                  false,
		ModelScope:                   conduitv1.ControlScope_CONTROL_SCOPE_SESSION_LIVE,
		SlashCommandScope:            conduitv1.ControlScope_CONTROL_SCOPE_SESSION_LIVE,
		PermissionScope:              conduitv1.ControlScope_CONTROL_SCOPE_SESSION_LIVE,
		SupportedAttachments:         []string{"image/*", "*/*"},
		Extensions: []string{
			"ext.mock.echo",
			adapter.SessionExtRename,
			adapter.SessionExtPin,
			adapter.SessionExtArchive,
			adapter.SessionExtDelete,
			adapter.QueueExtensionNamespace,
		},
	}
}

func (a *Adapter) Info() *conduitv1.AgentInfo {
	return &conduitv1.AgentInfo{
		AgentId:             "mock",
		DisplayName:         "Conduit Mock Agent",
		Version:             "0.1.0",
		Available:           true,
		DefaultCapabilities: defaultCapabilities(),
	}
}

func (a *Adapter) Init(ctx context.Context, sink adapter.EventSink) error {
	a.sink = sink
	now := time.Now().UnixMilli()
	demo := &conduitv1.Session{
		SessionId:     "mock-demo-session",
		AgentId:       "mock",
		NativeId:      "mock-native-1",
		Origin:        conduitv1.SessionOrigin_SESSION_ORIGIN_MANAGED,
		Title:         "Mock Demo Session (Phase 0)",
		WorkspaceRoot: `D:\Projects\tools\conduit`,
		Status:        conduitv1.SessionStatus_SESSION_STATUS_IDLE,
		ModelName:     "mock-pro-medium",
		ActiveModel:   &conduitv1.ModelSelection{ModelId: "mock-pro", ReasoningEffort: "medium", DisplayLabel: "Mock Pro · Medium"},
		ActiveSettings: []*conduitv1.SettingValue{
			{Key: "approval_mode", Value: "ask", DisplayLabel: "逐次审批", RiskLevel: conduitv1.RiskLevel_RISK_LEVEL_LOW},
			{Key: "sandbox_mode", Value: "workspace_write", DisplayLabel: "工作区写入", RiskLevel: conduitv1.RiskLevel_RISK_LEVEL_LOW},
		},
		ControlRevision: "mock-rev-1",
		GitBranch:       "main",
		Capabilities:  defaultCapabilities(),
		CreatedAtMs:   now,
		UpdatedAtMs:   now,
		Tags:          []string{"mock", "phase0"},
		MetadataJson:  `{"has_subagent_graph":true}`,
	}
	a.mu.Lock()
	a.sessions[demo.SessionId] = demo
	a.mu.Unlock()
	return nil
}

func (a *Adapter) ListSessions(ctx context.Context) ([]*conduitv1.Session, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]*conduitv1.Session, 0, len(a.sessions))
	for _, s := range a.sessions {
		out = append(out, s)
	}
	return out, nil
}

func (a *Adapter) CreateSession(ctx context.Context, req *conduitv1.CreateSessionRequest) (*conduitv1.Session, error) {
	now := time.Now().UnixMilli()
	title := req.Title
	if title == "" {
		title = "Mock Session " + time.Now().Format("15:04:05")
	}
	wsRoot := req.WorkspaceRoot
	if wsRoot == "" {
		wsRoot = `D:\Projects\tools\conduit`
	}
	model := req.ModelName
	activeModel := &conduitv1.ModelSelection{ModelId: "mock-pro", ReasoningEffort: "medium", DisplayLabel: "Mock Pro · Medium"}
	if req.ModelOverride != nil && req.ModelOverride.ModelId != "" {
		activeModel = mockNormalizeModel(req.ModelOverride)
		model = activeModel.ModelId
		if activeModel.ReasoningEffort != "" {
			model += "-" + activeModel.ReasoningEffort
		}
	} else if model == "" {
		model = "mock-pro-medium"
	}
	activeSettings := []*conduitv1.SettingValue{
		{Key: "approval_mode", Value: "ask", DisplayLabel: "逐次审批", RiskLevel: conduitv1.RiskLevel_RISK_LEVEL_LOW},
		{Key: "sandbox_mode", Value: "workspace_write", DisplayLabel: "工作区写入", RiskLevel: conduitv1.RiskLevel_RISK_LEVEL_LOW},
	}
	for _, sv := range req.SettingOverrides {
		activeSettings = upsertSettingValue(activeSettings, sv)
	}
	sess := &conduitv1.Session{
		SessionId:       "mock-" + uuid.NewString()[:8],
		AgentId:         "mock",
		NativeId:        uuid.NewString(),
		Origin:          conduitv1.SessionOrigin_SESSION_ORIGIN_MANAGED,
		Title:           title,
		WorkspaceRoot:   wsRoot,
		Status:          conduitv1.SessionStatus_SESSION_STATUS_IDLE,
		ModelName:       model,
		ActiveModel:     activeModel,
		ActiveSettings:  activeSettings,
		ControlRevision: "mock-rev-1",
		GitBranch:       "main",
		Capabilities:    defaultCapabilities(),
		CreatedAtMs:     now,
		UpdatedAtMs:     now,
	}
	a.mu.Lock()
	a.sessions[sess.SessionId] = sess
	a.mu.Unlock()

	if err := a.sink.UpsertSession(sess); err != nil {
		return nil, err
	}
	if req.InitialPrompt != "" {
		_, _ = a.SendTurn(ctx, sess.SessionId, &conduitv1.SendTurnRequest{
			SessionId: sess.SessionId,
			Prompt:    req.InitialPrompt,
		})
	}
	return sess, nil
}

func (a *Adapter) SendTurn(ctx context.Context, sessionID string, req *conduitv1.SendTurnRequest) (string, error) {
	turnID := "turn-" + uuid.NewString()[:8]
	turnCtx, cancel := context.WithCancel(context.Background())

	a.mu.Lock()
	if prev, ok := a.activeCancels[sessionID]; ok {
		prev()
	}
	a.activeCancels[sessionID] = cancel
	if sess, ok := a.sessions[sessionID]; ok {
		if req.ModelOverride != nil && req.ModelOverride.ModelId != "" {
			sess.ActiveModel = mockNormalizeModel(req.ModelOverride)
			sess.ModelName = sess.ActiveModel.ModelId
			if sess.ActiveModel.ReasoningEffort != "" {
				sess.ModelName += "-" + sess.ActiveModel.ReasoningEffort
			}
		}
		if len(req.SettingOverrides) > 0 {
			cat, _ := a.GetControlCatalog(ctx, &conduitv1.GetControlCatalogRequest{AgentId: "mock", SessionId: sessionID})
			for _, sv := range req.SettingOverrides {
				sess.ActiveSettings = upsertSettingValue(sess.ActiveSettings, hydrateMockSettingValue(cat, sv))
			}
		}
		_ = a.sink.UpsertSession(sess)
	}
	a.mu.Unlock()

	effectivePrompt := strings.TrimSpace(req.Prompt)
	if effectivePrompt == "" && len(req.AttachmentBlobIds) > 0 {
		effectivePrompt = "请查看我上传的附件"
	}
	if a.sink != nil && len(req.AttachmentBlobIds) > 0 {
		var refs []string
		for _, blobID := range req.AttachmentBlobIds {
			fp, fname, mime, err := a.sink.ResolveBlobFile(blobID)
			if err != nil || fp == "" {
				continue
			}
			refs = append(refs, fmt.Sprintf("- %s (%s): %s", fname, mime, fp))
		}
		if len(refs) > 0 {
			effectivePrompt = effectivePrompt + "\n\n[用户上传的本地附件]\n" + strings.Join(refs, "\n")
		}
	}

	// Persist user message item & TurnStarted synchronously so accepted_seq reflects them.
	now := time.Now().UnixMilli()
	userItemID := "item-user-" + uuid.NewString()[:8]
	_, _ = a.sink.PublishEvent(&conduitv1.SessionEvent{
		SessionId: sessionID,
		TsMs:      now,
		TurnId:    turnID,
		ItemId:    userItemID,
		Payload: &conduitv1.SessionEvent_TurnStarted{
			TurnStarted: &conduitv1.TurnStartedEvent{
				TurnId:        turnID,
				PromptPreview: effectivePrompt,
			},
		},
	})
	_, _ = a.sink.PublishEvent(&conduitv1.SessionEvent{
		SessionId: sessionID,
		TsMs:      now,
		TurnId:    turnID,
		ItemId:    userItemID,
		Payload: &conduitv1.SessionEvent_ItemCompleted{
			ItemCompleted: &conduitv1.ItemCompletedEvent{
				Item: &conduitv1.Item{
					ItemId:      userItemID,
					TurnId:      turnID,
					Kind:        conduitv1.ItemKind_ITEM_KIND_USER_MESSAGE,
					Status:      conduitv1.ItemStatus_ITEM_STATUS_COMPLETED,
					Text:        effectivePrompt,
					StartedAtMs: now,
					UpdatedAtMs: now,
				},
			},
		},
	})
	_ = a.sink.UpdateSessionStatus(sessionID, conduitv1.SessionStatus_SESSION_STATUS_RUNNING, "turn started")

	go a.runTurn(turnCtx, sessionID, turnID, effectivePrompt)
	return turnID, nil
}

func (a *Adapter) CancelTurn(ctx context.Context, sessionID, turnID, reason string) (bool, string, error) {
	a.mu.Lock()
	cancel, ok := a.activeCancels[sessionID]
	delete(a.activeCancels, sessionID)
	a.mu.Unlock()
	if !ok {
		return false, "no active turn", nil
	}
	cancel()
	return true, "turn cancellation requested", nil
}

func (a *Adapter) OnApprovalResolved(ctx context.Context, approval *conduitv1.Approval) error {
	a.mu.Lock()
	ch, ok := a.pendingApprovals[approval.ApprovalId]
	delete(a.pendingApprovals, approval.ApprovalId)
	a.mu.Unlock()
	if ok {
		select {
		case ch <- approval:
		default:
		}
	}
	return nil
}

func (a *Adapter) InvokeExtension(ctx context.Context, sessionID, namespace, method, payloadJSON string) (string, error) {
	out, err := json.Marshal(map[string]any{
		"session_id": sessionID,
		"namespace":  namespace,
		"method":     method,
		"echo":       payloadJSON,
	})
	return string(out), err
}

// UpdateSession implements adapter.SessionManager for Mock sessions.
func (a *Adapter) UpdateSession(ctx context.Context, sessionID string, patch adapter.SessionUpdatePatch) (*conduitv1.Session, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	sess, ok := a.sessions[sessionID]
	if !ok {
		return nil, fmt.Errorf("mock session %q not found", sessionID)
	}
	if patch.Title != nil {
		sess.Title = strings.TrimSpace(*patch.Title)
	}
	if patch.Pinned != nil {
		sess.Pinned = *patch.Pinned
	}
	if patch.Archived != nil {
		sess.Archived = *patch.Archived
	}
	sess.UpdatedAtMs = time.Now().UnixMilli()
	return sess, nil
}

// DeleteSession implements adapter.SessionManager for Mock sessions.
func (a *Adapter) DeleteSession(ctx context.Context, sessionID string, localOnly bool) (bool, error) {
	a.mu.Lock()
	if cancel, ok := a.activeCancels[sessionID]; ok {
		cancel()
		delete(a.activeCancels, sessionID)
	}
	delete(a.sessions, sessionID)
	a.mu.Unlock()
	return true, nil
}

func mockNormalizeModel(sel *conduitv1.ModelSelection) *conduitv1.ModelSelection {
	id := sel.ModelId
	eff := sel.ReasoningEffort
	display := id
	switch id {
	case "mock-pro":
		display = "Mock Pro"
	case "mock-flash":
		display = "Mock Flash"
	}
	if eff != "" {
		display = fmt.Sprintf("%s · %s", display, strings.ToUpper(eff[:1])+eff[1:])
	}
	return &conduitv1.ModelSelection{
		ModelId:         id,
		ReasoningEffort: eff,
		DisplayLabel:    display,
	}
}

func upsertSettingValue(list []*conduitv1.SettingValue, sv *conduitv1.SettingValue) []*conduitv1.SettingValue {
	if sv == nil || sv.Key == "" {
		return list
	}
	cp := proto.Clone(sv).(*conduitv1.SettingValue)
	for i, existing := range list {
		if existing.Key == cp.Key {
			list[i] = cp
			return list
		}
	}
	return append(list, cp)
}

// GetControlCatalog implements adapter.ControlCatalogProvider for Mock sessions.
func (a *Adapter) GetControlCatalog(ctx context.Context, req *conduitv1.GetControlCatalogRequest) (*conduitv1.ControlCatalog, error) {
	return &conduitv1.ControlCatalog{
		AgentId:           "mock",
		SessionId:         req.GetSessionId(),
		Revision:          "mock-catalog-v1",
		ModelScope:        conduitv1.ControlScope_CONTROL_SCOPE_SESSION_LIVE,
		SlashCommandScope: conduitv1.ControlScope_CONTROL_SCOPE_SESSION_LIVE,
		Models: []*conduitv1.ModelDescriptor{
			{
				ModelId:                "mock-pro",
				DisplayName:            "Mock Pro",
				Description:            "Full reasoning mock model",
				IsDefault:              true,
				Available:              true,
				DefaultReasoningEffort: "medium",
				ReasoningEfforts: []*conduitv1.ReasoningEffortOption{
					{Id: "low", Label: "Low", Description: "Fast"},
					{Id: "medium", Label: "Medium", Description: "Balanced"},
					{Id: "high", Label: "High", Description: "Deep"},
					{Id: "xhigh", Label: "XHigh", Description: "Maximum"},
				},
			},
			{
				ModelId:                "mock-flash",
				DisplayName:            "Mock Flash",
				Description:            "Ultra-fast mock model",
				Available:              true,
				DefaultReasoningEffort: "low",
				ReasoningEfforts: []*conduitv1.ReasoningEffortOption{
					{Id: "low", Label: "Low", Description: "Fast"},
					{Id: "medium", Label: "Medium", Description: "Balanced"},
				},
			},
		},
		SlashCommands: []*conduitv1.SlashCommand{
			{
				Name:          "demo",
				Description:   "触发完整演示流与交互审批",
				UsageHint:     "/demo approve",
				ExecutionMode: conduitv1.SlashCommandExecutionMode_SLASH_COMMAND_EXECUTION_MODE_PROMPT_PREFIX,
				Behavior:      conduitv1.SlashCommandBehavior_SLASH_COMMAND_BEHAVIOR_FILL_COMPOSER,
				Source:        conduitv1.SlashCommandSource_SLASH_COMMAND_SOURCE_AGENT_BUILTIN,
				Available:     true,
			},
			{
				Name:          "burst",
				Description:   "触发 500 条事件压测流",
				UsageHint:     "/burst 500",
				ExecutionMode: conduitv1.SlashCommandExecutionMode_SLASH_COMMAND_EXECUTION_MODE_PROMPT_PREFIX,
				Behavior:      conduitv1.SlashCommandBehavior_SLASH_COMMAND_BEHAVIOR_IMMEDIATE_SEND,
				Source:        conduitv1.SlashCommandSource_SLASH_COMMAND_SOURCE_AGENT_BUILTIN,
				Available:     true,
			},
			{
				Name:          "status",
				Description:   "查看当前 Mock 会话配置状态",
				UsageHint:     "/status",
				ExecutionMode: conduitv1.SlashCommandExecutionMode_SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION,
				Behavior:      conduitv1.SlashCommandBehavior_SLASH_COMMAND_BEHAVIOR_IMMEDIATE_SEND,
				Source:        conduitv1.SlashCommandSource_SLASH_COMMAND_SOURCE_AGENT_BUILTIN,
				Available:     true,
			},
			{
				Name:                 "reset",
				Description:          "重置会话控制配置为默认值",
				UsageHint:            "/reset",
				ExecutionMode:        conduitv1.SlashCommandExecutionMode_SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION,
				Behavior:             conduitv1.SlashCommandBehavior_SLASH_COMMAND_BEHAVIOR_IMMEDIATE_SEND,
				Source:               conduitv1.SlashCommandSource_SLASH_COMMAND_SOURCE_AGENT_BUILTIN,
				RequiresConfirmation: true,
				Available:            true,
			},
		},
		Settings: []*conduitv1.SettingDescriptor{
			{
				Key:          "approval_mode",
				Label:        "审批策略",
				Description:  "控制工具调用是否需要手机确认",
				Category:     conduitv1.SettingCategory_SETTING_CATEGORY_PERMISSION,
				Scope:        conduitv1.ControlScope_CONTROL_SCOPE_SESSION_LIVE,
				DefaultValue: "ask",
				Icon:         conduitv1.SettingIcon_SETTING_ICON_SHIELD,
				Options: []*conduitv1.SettingOption{
					{Value: "ask", Label: "逐次审批", Description: "每次高危工具调用询问确认", RiskLevel: conduitv1.RiskLevel_RISK_LEVEL_LOW, Icon: conduitv1.SettingIcon_SETTING_ICON_SHIELD},
					{Value: "auto_safe", Label: "低危自动放行", Description: "只读工具自动允许", RiskLevel: conduitv1.RiskLevel_RISK_LEVEL_MEDIUM, Icon: conduitv1.SettingIcon_SETTING_ICON_BOLT},
					{Value: "full_auto", Label: "完全自动放行", Description: "跳过全部审批（高危）", RiskLevel: conduitv1.RiskLevel_RISK_LEVEL_CRITICAL, RequiresConfirmation: true, Icon: conduitv1.SettingIcon_SETTING_ICON_WARNING},
				},
			},
			{
				Key:          "sandbox_mode",
				Label:        "沙箱边界",
				Description:  "限制命令和文件写入范围",
				Category:     conduitv1.SettingCategory_SETTING_CATEGORY_SANDBOX,
				Scope:        conduitv1.ControlScope_CONTROL_SCOPE_SESSION_LIVE,
				DefaultValue: "workspace_write",
				Icon:         conduitv1.SettingIcon_SETTING_ICON_LOCK,
				Options: []*conduitv1.SettingOption{
					{Value: "workspace_write", Label: "工作区写入", Description: "仅允许修改当前工作区", RiskLevel: conduitv1.RiskLevel_RISK_LEVEL_LOW, Icon: conduitv1.SettingIcon_SETTING_ICON_LOCK},
					{Value: "danger_full_access", Label: "完全访问权限", Description: "无沙箱限制（高危）", RiskLevel: conduitv1.RiskLevel_RISK_LEVEL_HIGH, RequiresConfirmation: true, Icon: conduitv1.SettingIcon_SETTING_ICON_WARNING},
				},
			},
		},
		ContextUsage: &conduitv1.ContextUsageSnapshot{
			ContextWindowTokens:         200000,
			UsedTokens:                  64000,
			RemainingTokens:             136000,
			UsedPercent:                 32.0,
			RemainingPercent:            68.0,
			InputTokens:                 18000,
			CacheReadTokens:             46000,
			OutputTokens:                4200,
			ReasoningTokens:             1200,
			HasReasoningTokens:          true,
			SessionTotalInputTokens:     52000,
			SessionTotalCacheReadTokens: 120000,
			SessionTotalOutputTokens:    12400,
			IsWindowEstimated:           false,
			ModelId:                     "mock-pro-medium",
		},
		QuotaWindows: []*conduitv1.QuotaWindow{
			{
				WindowId:         "5h",
				Label:            "5 小时窗口",
				Source:           conduitv1.QuotaSource_QUOTA_SOURCE_OFFICIAL_QUOTA,
				HasOfficialQuota: true,
				UsedPercent:      24.5,
				RemainingPercent: 75.5,
				ResetAtMs:        time.Now().Add(3 * time.Hour).UnixMilli(),
				Calls:            18,
				InputTokens:      84000,
				CacheReadTokens:  210000,
				OutputTokens:     26000,
				CacheHitRate:     0.714,
				ByModel: []*conduitv1.ModelUsageBreakdown{
					{ModelId: "mock-pro", DisplayLabel: "Mock Pro", Group: "official", Calls: 12, InputTokens: 60000, CacheReadTokens: 170000, OutputTokens: 20000, CacheHitRate: 0.739},
					{ModelId: "mock-flash", DisplayLabel: "Mock Flash", Group: "official", Calls: 6, InputTokens: 24000, CacheReadTokens: 40000, OutputTokens: 6000, CacheHitRate: 0.625},
				},
			},
			{
				WindowId:         "7d",
				Label:            "7 天统计",
				Source:           conduitv1.QuotaSource_QUOTA_SOURCE_LOCAL_TELEMETRY,
				HasOfficialQuota: false,
				Calls:            142,
				InputTokens:      620000,
				CacheReadTokens:  1850000,
				OutputTokens:     195000,
				CacheHitRate:     0.749,
				Note:             "Mock 本地统计样例",
			},
		},
	}, nil
}

// GetSubagentGraph implements adapter.SubagentGraphProvider for Mock sessions.
func (a *Adapter) GetSubagentGraph(ctx context.Context, sessionID string, boardLimit int32) (*conduitv1.SubagentGraph, error) {
	now := time.Now().UnixMilli()
	return &conduitv1.SubagentGraph{
		ParentSessionId: sessionID,
		Title:           "Mock Collaboration Swarm",
		GoalTitle:       "Conduit Wave 3 Demo",
		GoalLine:        "Verify multi-agent topology, context telemetry, and live board streaming",
		UpdatedAtMs:     now,
		Nodes: []*conduitv1.SubagentNode{
			{SessionId: sessionID, Name: "coordinator", Role: "coordinator", Model: "mock-pro-high", Status: "working", TaskSummary: "Orchestrate workers and verify E2E", UpdatedAtMs: now, IsCoordinator: true},
			{SessionId: "mock-worker-gw", Name: "gateway-dev", Role: "worker", Model: "mock-pro-medium", Status: "working", TaskSummary: "Implement Wave 2/3 Go gateway APIs", UpdatedAtMs: now - 15000},
			{SessionId: "mock-worker-mob", Name: "mobile-dev", Role: "worker", Model: "mock-flash-low", Status: "waiting", TaskSummary: "Render usage telemetry and Swarm drawer", UpdatedAtMs: now - 45000},
		},
		Threads: []*conduitv1.SubagentThread{
			{Id: "t1", Title: "Core Delivery", Goal: "Ship Wave 2 + Wave 3", MemberNames: []string{"gateway-dev", "mobile-dev"}},
		},
		BoardMessages: []*conduitv1.SwarmBoardMessage{
			{Seq: 1, Sender: "coordinator", Text: "@gateway-dev start Wave 3 telemetry & swarm graph", TimestampMs: now - 120000, Kind: "brief"},
			{Seq: 2, Sender: "gateway-dev", Text: "@mobile-dev proto generated for ContextUsageSnapshot & SubagentGraph", TimestampMs: now - 60000},
			{Seq: 3, Sender: "mobile-dev", Text: "@coordinator [done] UI drawer and telemetry sheet ready", TimestampMs: now - 10000},
		},
	}, nil
}

func hydrateMockSettingValue(cat *conduitv1.ControlCatalog, sv *conduitv1.SettingValue) *conduitv1.SettingValue {
	if sv == nil {
		return nil
	}
	cp := proto.Clone(sv).(*conduitv1.SettingValue)
	if cat != nil {
		for _, desc := range cat.Settings {
			if desc.Key == cp.Key {
				for _, opt := range desc.Options {
					if opt.Value == cp.Value {
						cp.DisplayLabel = opt.Label
						cp.RiskLevel = opt.RiskLevel
						return cp
					}
				}
			}
		}
	}
	return cp
}

// UpdateSessionConfig implements adapter.SessionConfigUpdater for Mock sessions.
func (a *Adapter) UpdateSessionConfig(ctx context.Context, req *conduitv1.UpdateSessionConfigRequest) (*conduitv1.UpdateSessionConfigResponse, error) {
	cat, _ := a.GetControlCatalog(ctx, &conduitv1.GetControlCatalogRequest{AgentId: "mock", SessionId: req.SessionId})
	a.mu.Lock()
	sess, ok := a.sessions[req.SessionId]
	if !ok {
		a.mu.Unlock()
		return nil, fmt.Errorf("mock session %q not found", req.SessionId)
	}
	if req.Model != nil && req.Model.ModelId != "" {
		sess.ActiveModel = mockNormalizeModel(req.Model)
		sess.ModelName = sess.ActiveModel.ModelId
		if sess.ActiveModel.ReasoningEffort != "" {
			sess.ModelName += "-" + sess.ActiveModel.ReasoningEffort
		}
	}
	for _, sv := range req.Settings {
		sess.ActiveSettings = upsertSettingValue(sess.ActiveSettings, hydrateMockSettingValue(cat, sv))
	}
	rev := fmt.Sprintf("mock-rev-%d", time.Now().UnixNano())
	sess.ControlRevision = rev
	sess.UpdatedAtMs = time.Now().UnixMilli()
	cloned := proto.Clone(sess).(*conduitv1.Session)
	a.mu.Unlock()

	return &conduitv1.UpdateSessionConfigResponse{
		Session:         cloned,
		ActiveModel:     cloned.ActiveModel,
		ActiveSettings:  cloned.ActiveSettings,
		ControlRevision: rev,
		Notice:          "Mock 会话配置已实时生效",
	}, nil
}

// ExecuteSlashCommand implements adapter.SlashCommandExecutor for Mock sessions.
func (a *Adapter) ExecuteSlashCommand(ctx context.Context, req *conduitv1.ExecuteSlashCommandRequest) (*conduitv1.ExecuteSlashCommandResponse, error) {
	cmdName := strings.TrimPrefix(strings.TrimSpace(req.CommandName), "/")
	a.mu.Lock()
	sess, ok := a.sessions[req.SessionId]
	a.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("mock session %q not found", req.SessionId)
	}

	switch strings.ToLower(cmdName) {
	case "status":
		label := sess.ModelName
		if sess.ActiveModel != nil && sess.ActiveModel.DisplayLabel != "" {
			label = sess.ActiveModel.DisplayLabel
		}
		return &conduitv1.ExecuteSlashCommandResponse{
			Accepted:       true,
			Message:        "OK",
			OutputMarkdown: fmt.Sprintf("**Mock Status**: model=`%s`, settings=%d", label, len(sess.ActiveSettings)),
		}, nil

	case "reset":
		a.mu.Lock()
		sess.ActiveModel = &conduitv1.ModelSelection{ModelId: "mock-pro", ReasoningEffort: "medium", DisplayLabel: "Mock Pro · Medium"}
		sess.ModelName = "mock-pro-medium"
		sess.ActiveSettings = []*conduitv1.SettingValue{
			{Key: "approval_mode", Value: "ask", DisplayLabel: "逐次审批", RiskLevel: conduitv1.RiskLevel_RISK_LEVEL_LOW},
			{Key: "sandbox_mode", Value: "workspace_write", DisplayLabel: "工作区写入", RiskLevel: conduitv1.RiskLevel_RISK_LEVEL_LOW},
		}
		cloned := proto.Clone(sess).(*conduitv1.Session)
		a.mu.Unlock()
		return &conduitv1.ExecuteSlashCommandResponse{
			Accepted:       true,
			Message:        "已重置为默认配置",
			UpdatedSession: cloned,
		}, nil

	default:
		prompt := "/" + cmdName
		if strings.TrimSpace(req.Arguments) != "" {
			prompt += " " + strings.TrimSpace(req.Arguments)
		}
		turnID, err := a.SendTurn(ctx, req.SessionId, &conduitv1.SendTurnRequest{
			SessionId: req.SessionId,
			Prompt:    prompt,
		})
		if err != nil {
			return nil, err
		}
		return &conduitv1.ExecuteSlashCommandResponse{
			Accepted: true,
			Message:  fmt.Sprintf("已执行 /%s", cmdName),
			TurnId:   turnID,
		}, nil
	}
}

func (a *Adapter) sleep(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func (a *Adapter) runTurn(ctx context.Context, sessionID, turnID, prompt string) {
	defer func() {
		a.mu.Lock()
		delete(a.activeCancels, sessionID)
		a.mu.Unlock()
	}()

	lower := strings.ToLower(strings.TrimSpace(prompt))

	// Stress/benchmark mode: emit N events rapidly (default 500).
	if strings.HasPrefix(lower, "/burst") || strings.Contains(lower, "500") || strings.HasPrefix(lower, "/stress") {
		count := 500
		fields := strings.Fields(lower)
		if len(fields) >= 2 {
			if n, err := strconv.Atoi(fields[1]); err == nil && n > 0 && n <= 5000 {
				count = n
			}
		}
		a.runBurstTurn(ctx, sessionID, turnID, count)
		return
	}

	needApproval := strings.Contains(lower, "approve") ||
		strings.Contains(lower, "approval") ||
		strings.Contains(lower, "/demo") ||
		strings.Contains(lower, "deploy")

	// 1. Thinking block with streaming deltas.
	thinkID := "item-think-" + uuid.NewString()[:8]
	a.streamTextItem(ctx, sessionID, turnID, thinkID, conduitv1.ItemKind_ITEM_KIND_THINKING, []string{
		"Analyzing request: ", fmt.Sprintf("%q. ", prompt),
		"Inspecting repository structure and planning execution steps...",
	})
	if ctx.Err() != nil {
		a.finishCancelled(sessionID, turnID)
		return
	}

	// 2. ToolCall block.
	toolID := "item-tool-" + uuid.NewString()[:8]
	now := time.Now().UnixMilli()
	_, _ = a.sink.PublishEvent(&conduitv1.SessionEvent{
		SessionId: sessionID,
		TsMs:      now,
		TurnId:    turnID,
		ItemId:    toolID,
		Payload: &conduitv1.SessionEvent_ItemStarted{
			ItemStarted: &conduitv1.ItemStartedEvent{
				Item: &conduitv1.Item{
					ItemId:      toolID,
					TurnId:      turnID,
					Kind:        conduitv1.ItemKind_ITEM_KIND_TOOL_CALL,
					Status:      conduitv1.ItemStatus_ITEM_STATUS_IN_PROGRESS,
					StartedAtMs: now,
					ToolCall: &conduitv1.ToolCallData{
						ToolCallId: "tc-" + uuid.NewString()[:8],
						ToolName:   "run_command",
						ArgsJson:   `{"cmd":"go test ./..."}`,
					},
				},
			},
		},
	})
	if !a.sleep(ctx, a.StepDelay) {
		a.finishCancelled(sessionID, turnID)
		return
	}
	_, _ = a.sink.PublishEvent(&conduitv1.SessionEvent{
		SessionId: sessionID,
		TsMs:      time.Now().UnixMilli(),
		TurnId:    turnID,
		ItemId:    toolID,
		Payload: &conduitv1.SessionEvent_ItemCompleted{
			ItemCompleted: &conduitv1.ItemCompletedEvent{
				Item: &conduitv1.Item{
					ItemId:      toolID,
					TurnId:      turnID,
					Kind:        conduitv1.ItemKind_ITEM_KIND_TOOL_CALL,
					Status:      conduitv1.ItemStatus_ITEM_STATUS_COMPLETED,
					StartedAtMs: now,
					UpdatedAtMs: time.Now().UnixMilli(),
					ToolCall: &conduitv1.ToolCallData{
						ToolCallId:    "tc-completed",
						ToolName:      "run_command",
						ArgsJson:      `{"cmd":"go test ./..."}`,
						ResultPreview: "PASS ok github.com/conduit-dev/conduit/gateway/... 0.42s",
						DurationMs:    420,
					},
				},
			},
		},
	})

	// 3. FileDiff block.
	diffID := "item-diff-" + uuid.NewString()[:8]
	now = time.Now().UnixMilli()
	_, _ = a.sink.PublishEvent(&conduitv1.SessionEvent{
		SessionId: sessionID,
		TsMs:      now,
		TurnId:    turnID,
		ItemId:    diffID,
		Payload: &conduitv1.SessionEvent_ItemCompleted{
			ItemCompleted: &conduitv1.ItemCompletedEvent{
				Item: &conduitv1.Item{
					ItemId:      diffID,
					TurnId:      turnID,
					Kind:        conduitv1.ItemKind_ITEM_KIND_FILE_DIFF,
					Status:      conduitv1.ItemStatus_ITEM_STATUS_COMPLETED,
					StartedAtMs: now,
					UpdatedAtMs: now,
					FileDiff: &conduitv1.FileDiffData{
						FilePath:   "gateway/internal/core/hub.go",
						ChangeType: conduitv1.FileChangeType_FILE_CHANGE_TYPE_MODIFY,
						Additions:  3,
						Deletions:  1,
						UnifiedDiff: strings.Join([]string{
							"@@ -12,4 +12,6 @@ const (",
							"- DefaultDeltaBatchWindow = 50 * time.Millisecond",
							"+ DefaultDeltaBatchWindow = 40 * time.Millisecond",
							"+ MaxBatchedDeltaBytes    = 32 * 1024",
							"+ DefaultMaxReplayEvents  = 500",
						}, "\n"),
					},
				},
			},
		},
	})

	// 4. SubagentSpawn block.
	subID := "item-sub-" + uuid.NewString()[:8]
	now = time.Now().UnixMilli()
	_, _ = a.sink.PublishEvent(&conduitv1.SessionEvent{
		SessionId: sessionID,
		TsMs:      now,
		TurnId:    turnID,
		ItemId:    subID,
		Payload: &conduitv1.SessionEvent_ItemCompleted{
			ItemCompleted: &conduitv1.ItemCompletedEvent{
				Item: &conduitv1.Item{
					ItemId:      subID,
					TurnId:      turnID,
					Kind:        conduitv1.ItemKind_ITEM_KIND_SUBAGENT_SPAWN,
					Status:      conduitv1.ItemStatus_ITEM_STATUS_COMPLETED,
					StartedAtMs: now,
					UpdatedAtMs: now,
					Subagent: &conduitv1.SubagentSpawnData{
						ChildSessionId: "mock-sub-" + uuid.NewString()[:6],
						ChildAgentId:   "mock",
						RoleName:       "verifier",
						TaskSummary:    "Verify AEAD test vectors and snapshot folding",
						ChildStatus:    conduitv1.SessionStatus_SESSION_STATUS_COMPLETED,
					},
				},
			},
		},
	})

	// 5. Optional interactive Approval gate.
	var resolvedApproval *conduitv1.Approval
	if needApproval {
		approvalID := "appr-" + uuid.NewString()[:8]
		waitCh := make(chan *conduitv1.Approval, 1)
		a.mu.Lock()
		a.pendingApprovals[approvalID] = waitCh
		a.mu.Unlock()

		now = time.Now().UnixMilli()
		appr := &conduitv1.Approval{
			ApprovalId:  approvalID,
			SessionId:   sessionID,
			TurnId:      turnID,
			ToolCallId:  "tc-approve-" + uuid.NewString()[:6],
			ToolName:    "run_command",
			Kind:        conduitv1.ApprovalKind_APPROVAL_KIND_SHELL_EXEC,
			RiskLevel:   conduitv1.RiskLevel_RISK_LEVEL_HIGH,
			Title:       "Execute deployment verification command",
			Summary:     "Mock agent requests approval to run a high-impact shell command.",
			CommandLine: "go test -race ./... && go build ./cmd/conduit",
			DetailJson:  `{"cwd":"D:\\Projects\\tools\\conduit\\gateway"}`,
			AllowedActions: []conduitv1.ApprovalAction{
				conduitv1.ApprovalAction_APPROVAL_ACTION_APPROVE_ONCE,
				conduitv1.ApprovalAction_APPROVAL_ACTION_APPROVE_SESSION,
				conduitv1.ApprovalAction_APPROVAL_ACTION_REJECT,
				conduitv1.ApprovalAction_APPROVAL_ACTION_EDIT_AND_APPROVE,
				conduitv1.ApprovalAction_APPROVAL_ACTION_DEFER_TO_DESKTOP,
			},
			State:       conduitv1.ApprovalState_APPROVAL_STATE_PENDING,
			Version:     1,
			CreatedAtMs: now,
			ExpiresAtMs: now + 5*60*1000,
		}
		_, _ = a.sink.RequestApproval(appr)
		_ = a.sink.UpdateSessionStatus(sessionID, conduitv1.SessionStatus_SESSION_STATUS_WAITING_APPROVAL, "waiting for user approval")

		select {
		case <-ctx.Done():
			a.mu.Lock()
			delete(a.pendingApprovals, approvalID)
			a.mu.Unlock()
			a.finishCancelled(sessionID, turnID)
			return
		case resolvedApproval = <-waitCh:
			_ = a.sink.UpdateSessionStatus(sessionID, conduitv1.SessionStatus_SESSION_STATUS_RUNNING, "approval resolved")
		}
	}

	// 6. Final streaming Markdown response.
	mdID := "item-md-" + uuid.NewString()[:8]
	chunks := []string{
		"### Mock Agent Result\n\n",
		"Processed prompt: `", prompt, "`.\n\n",
		"- Ran `go test ./...` successfully\n",
		"- Prepared structured diff for `gateway/internal/core/hub.go`\n",
	}
	if resolvedApproval != nil {
		chunks = append(chunks, fmt.Sprintf("- Approval `%s` resolved as **%s** by `%s`\n",
			resolvedApproval.ApprovalId, resolvedApproval.State.String(), resolvedApproval.ResolvedBy))
	}
	a.streamTextItem(ctx, sessionID, turnID, mdID, conduitv1.ItemKind_ITEM_KIND_MARKDOWN, chunks)
	if ctx.Err() != nil {
		a.finishCancelled(sessionID, turnID)
		return
	}

	_, _ = a.sink.PublishEvent(&conduitv1.SessionEvent{
		SessionId: sessionID,
		TsMs:      time.Now().UnixMilli(),
		TurnId:    turnID,
		Payload: &conduitv1.SessionEvent_TurnCompleted{
			TurnCompleted: &conduitv1.TurnCompletedEvent{
				TurnId:            turnID,
				TerminationReason: "completed",
				Usage: &conduitv1.UsageMetrics{
					InputTokens:      128,
					OutputTokens:     256,
					EstimatedCostUsd: 0.0012,
				},
			},
		},
	})
	_ = a.sink.UpdateSessionStatus(sessionID, conduitv1.SessionStatus_SESSION_STATUS_IDLE, "turn completed")
}

func (a *Adapter) streamTextItem(ctx context.Context, sessionID, turnID, itemID string, kind conduitv1.ItemKind, chunks []string) {
	now := time.Now().UnixMilli()
	_, _ = a.sink.PublishEvent(&conduitv1.SessionEvent{
		SessionId: sessionID,
		TsMs:      now,
		TurnId:    turnID,
		ItemId:    itemID,
		Payload: &conduitv1.SessionEvent_ItemStarted{
			ItemStarted: &conduitv1.ItemStartedEvent{
				Item: &conduitv1.Item{
					ItemId:      itemID,
					TurnId:      turnID,
					Kind:        kind,
					Status:      conduitv1.ItemStatus_ITEM_STATUS_IN_PROGRESS,
					StartedAtMs: now,
				},
			},
		},
	})

	var full strings.Builder
	for i, ch := range chunks {
		if !a.sleep(ctx, a.StepDelay/2) {
			return
		}
		full.WriteString(ch)
		_, _ = a.sink.PublishEvent(&conduitv1.SessionEvent{
			SessionId: sessionID,
			TsMs:      time.Now().UnixMilli(),
			TurnId:    turnID,
			ItemId:    itemID,
			Payload: &conduitv1.SessionEvent_ItemDelta{
				ItemDelta: &conduitv1.ItemDeltaEvent{
					ItemId:     itemID,
					Kind:       kind,
					TextDelta:  ch,
					ChunkIndex: uint32(i),
				},
			},
		})
	}

	_, _ = a.sink.PublishEvent(&conduitv1.SessionEvent{
		SessionId: sessionID,
		TsMs:      time.Now().UnixMilli(),
		TurnId:    turnID,
		ItemId:    itemID,
		Payload: &conduitv1.SessionEvent_ItemCompleted{
			ItemCompleted: &conduitv1.ItemCompletedEvent{
				Item: &conduitv1.Item{
					ItemId:      itemID,
					TurnId:      turnID,
					Kind:        kind,
					Status:      conduitv1.ItemStatus_ITEM_STATUS_COMPLETED,
					Text:        full.String(),
					StartedAtMs: now,
					UpdatedAtMs: time.Now().UnixMilli(),
				},
			},
		},
	})
}

func (a *Adapter) runBurstTurn(ctx context.Context, sessionID, turnID string, count int) {
	for i := 1; i <= count; i++ {
		if ctx.Err() != nil {
			a.finishCancelled(sessionID, turnID)
			return
		}
		now := time.Now().UnixMilli()
		itemID := fmt.Sprintf("burst-%s-%04d", turnID, i)
		_, _ = a.sink.PublishEvent(&conduitv1.SessionEvent{
			SessionId: sessionID,
			TsMs:      now,
			TurnId:    turnID,
			ItemId:    itemID,
			Payload: &conduitv1.SessionEvent_ItemCompleted{
				ItemCompleted: &conduitv1.ItemCompletedEvent{
					Item: &conduitv1.Item{
						ItemId:      itemID,
						TurnId:      turnID,
						Kind:        conduitv1.ItemKind_ITEM_KIND_SYSTEM_NOTICE,
						Status:      conduitv1.ItemStatus_ITEM_STATUS_COMPLETED,
						Text:        fmt.Sprintf("Burst event #%d/%d", i, count),
						StartedAtMs: now,
						UpdatedAtMs: now,
					},
				},
			},
		})
	}

	_, _ = a.sink.PublishEvent(&conduitv1.SessionEvent{
		SessionId: sessionID,
		TsMs:      time.Now().UnixMilli(),
		TurnId:    turnID,
		Payload: &conduitv1.SessionEvent_TurnCompleted{
			TurnCompleted: &conduitv1.TurnCompletedEvent{
				TurnId:            turnID,
				TerminationReason: "completed",
			},
		},
	})
	_ = a.sink.UpdateSessionStatus(sessionID, conduitv1.SessionStatus_SESSION_STATUS_IDLE, "burst completed")
}

func (a *Adapter) finishCancelled(sessionID, turnID string) {
	_, _ = a.sink.PublishEvent(&conduitv1.SessionEvent{
		SessionId: sessionID,
		TsMs:      time.Now().UnixMilli(),
		TurnId:    turnID,
		Payload: &conduitv1.SessionEvent_TurnCompleted{
			TurnCompleted: &conduitv1.TurnCompletedEvent{
				TurnId:            turnID,
				TerminationReason: "cancelled",
			},
		},
	})
	_ = a.sink.UpdateSessionStatus(sessionID, conduitv1.SessionStatus_SESSION_STATUS_CANCELLED, "turn cancelled")
}
