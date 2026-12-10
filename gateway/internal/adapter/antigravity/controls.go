package antigravity

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"google.golang.org/protobuf/proto"
)

const antigravityPermissionReadOnlyReason = "桌面端权限策略由全局设置管控，手机端当前只读展示"

var effortSuffixes = []struct {
	id    string
	label string
}{
	{"xhigh", "XHigh"},
	{"high", "High"},
	{"medium", "Medium"},
	{"low", "Low"},
}

func standardEfforts(includeXHigh bool) []*conduitv2.ReasoningEffortOption {
	opts := []*conduitv2.ReasoningEffortOption{
		{Id: "low", Label: "Low", Description: "快速响应，适合简单查询"},
		{Id: "medium", Label: "Medium", Description: "均衡推理速度与质量"},
		{Id: "high", Label: "High", Description: "深度思考，适合复杂代码改动"},
	}
	if includeXHigh {
		opts = append(opts, &conduitv2.ReasoningEffortOption{
			Id: "xhigh", Label: "XHigh", Description: "最高推理预算，适合架构与难题攻关",
		})
	}
	return opts
}

func antigravityModelDescriptors() []*conduitv2.ModelDescriptor {
	return []*conduitv2.ModelDescriptor{
		{
			ModelId:                "gemini-4-neon",
			DisplayName:            "Gemini 4 Neon",
			Description:            "主力全能模型，均衡速度与深度推理",
			ReasoningEfforts:       standardEfforts(true),
			IsDefault:              true,
			Available:              true,
			DefaultReasoningEffort: "medium",
		},
		{
			ModelId:                "gemini-4-carbon",
			DisplayName:            "Gemini 4 Carbon",
			Description:            "旗舰级深度推理模型",
			ReasoningEfforts:       standardEfforts(true),
			Available:              true,
			DefaultReasoningEffort: "high",
		},
		{
			ModelId:                "gemini-4-hydrogen",
			DisplayName:            "Gemini 4 Hydrogen",
			Description:            "轻量极速模型，低延迟响应",
			ReasoningEfforts:       standardEfforts(false),
			Available:              true,
			DefaultReasoningEffort: "low",
		},
		{
			ModelId:                "claude-opus-5-5",
			DisplayName:            "Claude Opus 5.5",
			Description:            "复杂重构与架构审阅",
			ReasoningEfforts:       standardEfforts(true),
			Available:              true,
			DefaultReasoningEffort: "high",
		},
		{
			ModelId:                "claude-sonnet-5-5",
			DisplayName:            "Claude Sonnet 5.5",
			Description:            "高效日常编码模型",
			ReasoningEfforts:       standardEfforts(false),
			Available:              true,
			DefaultReasoningEffort: "medium",
		},
	}
}

// FoldModelSelection converts a structured (model_id, reasoning_effort) pair into the flat
// model string accepted by Antigravity `agentapi --model=<folded>` (e.g. "gemini-4-neon-xhigh").
func FoldModelSelection(sel *conduitv2.ModelSelection) string {
	if sel == nil {
		return ""
	}
	id := strings.TrimSpace(sel.ModelId)
	if id == "" {
		return ""
	}
	eff := strings.ToLower(strings.TrimSpace(sel.ReasoningEffort))
	if eff == "" {
		return id
	}
	suffix := "-" + eff
	if strings.HasSuffix(strings.ToLower(id), suffix) {
		return id
	}
	return id + suffix
}

// UnfoldModelName parses a flat model string (e.g. "gemini-4-neon-medium") into a structured ModelSelection.
func UnfoldModelName(raw string) *conduitv2.ModelSelection {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	lower := strings.ToLower(s)
	baseID := s
	effortID := ""
	effortLabel := ""
	for _, e := range effortSuffixes {
		suffix := "-" + e.id
		if strings.HasSuffix(lower, suffix) {
			baseID = s[:len(s)-len(suffix)]
			effortID = e.id
			effortLabel = e.label
			break
		}
	}

	displayName := baseID
	for _, m := range antigravityModelDescriptors() {
		if strings.EqualFold(m.ModelId, baseID) {
			baseID = m.ModelId
			displayName = m.DisplayName
			break
		}
	}
	displayLabel := displayName
	if effortLabel != "" {
		displayLabel = fmt.Sprintf("%s · %s", displayName, effortLabel)
	}
	return &conduitv2.ModelSelection{
		ModelId:         baseID,
		ReasoningEffort: effortID,
		DisplayLabel:    displayLabel,
	}
}

func scanSkillDir(dir string, source conduitv2.SlashCommandSource) []*conduitv2.SlashCommand {
	if dir == "" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []*conduitv2.SlashCommand
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		skillFile := filepath.Join(dir, e.Name(), "SKILL.md")
		name, desc, ok := parseSkillFrontmatter(skillFile)
		if !ok {
			continue
		}
		if name == "" {
			name = e.Name()
		}
		out = append(out, &conduitv2.SlashCommand{
			Name:          name,
			Description:   desc,
			UsageHint:     "/" + name,
			ExecutionMode: conduitv2.SlashCommandExecutionMode_SLASH_COMMAND_EXECUTION_MODE_PROMPT_PREFIX,
			Behavior:      conduitv2.SlashCommandBehavior_SLASH_COMMAND_BEHAVIOR_FILL_COMPOSER,
			Source:        source,
			Available:     true,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func parseSkillFrontmatter(path string) (name, desc string, ok bool) {
	f, err := os.Open(path)
	if err != nil {
		return "", "", false
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	inFM := false
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if lineNum == 1 && line == "---" {
			inFM = true
			continue
		}
		if inFM {
			if line == "---" {
				break
			}
			if strings.HasPrefix(line, "name:") {
				name = strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "name:")), `"'`)
			} else if strings.HasPrefix(line, "description:") {
				desc = strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "description:")), `"'`)
			}
		} else if lineNum > 5 {
			break
		}
	}
	return name, desc, true
}

func antigravityBuiltinSlashCommands() []*conduitv2.SlashCommand {
	builtins := []struct {
		name, desc, hint string
		behavior         conduitv2.SlashCommandBehavior
	}{
		{"plan", "先制定分步实现计划再动手执行", "/plan <任务>", conduitv2.SlashCommandBehavior_SLASH_COMMAND_BEHAVIOR_FILL_COMPOSER},
		{"goal", "开启长程目标模式直到全部验收通过", "/goal <目标>", conduitv2.SlashCommandBehavior_SLASH_COMMAND_BEHAVIOR_FILL_COMPOSER},
		{"swarm", "拉起多 Agent 协作 Swarm 并行推进", "/swarm <任务>", conduitv2.SlashCommandBehavior_SLASH_COMMAND_BEHAVIOR_FILL_COMPOSER},
		{"compact", "压缩当前对话上下文以释放窗口", "/compact", conduitv2.SlashCommandBehavior_SLASH_COMMAND_BEHAVIOR_IMMEDIATE_SEND},
		{"grill-me", "通过交互问答对齐方案与关键设计决策", "/grill-me", conduitv2.SlashCommandBehavior_SLASH_COMMAND_BEHAVIOR_FILL_COMPOSER},
		{"learn", "总结本次经验并持久化为技能或规则", "/learn", conduitv2.SlashCommandBehavior_SLASH_COMMAND_BEHAVIOR_FILL_COMPOSER},
		{"boost", "提升当前轮次思考深度与执行力度", "/boost", conduitv2.SlashCommandBehavior_SLASH_COMMAND_BEHAVIOR_FILL_COMPOSER},
	}
	out := make([]*conduitv2.SlashCommand, 0, len(builtins))
	for _, b := range builtins {
		out = append(out, &conduitv2.SlashCommand{
			Name:          b.name,
			Description:   b.desc,
			UsageHint:     b.hint,
			ExecutionMode: conduitv2.SlashCommandExecutionMode_SLASH_COMMAND_EXECUTION_MODE_PROMPT_PREFIX,
			Behavior:      b.behavior,
			Source:        conduitv2.SlashCommandSource_SLASH_COMMAND_SOURCE_AGENT_BUILTIN,
			Available:     true,
		})
	}
	return out
}

// DiscoverSlashCommands discovers and merges slash commands in strict priority order:
// WORKSPACE_SKILL > USER_SKILL > AGENT_BUILTIN.
func DiscoverSlashCommands(workspaceRoot, configDir string) []*conduitv2.SlashCommand {
	seen := make(map[string]bool)
	var out []*conduitv2.SlashCommand
	addUnique := func(list []*conduitv2.SlashCommand) {
		for _, c := range list {
			key := strings.ToLower(strings.TrimPrefix(c.Name, "/"))
			if key == "" || seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, c)
		}
	}
	if workspaceRoot != "" {
		addUnique(scanSkillDir(filepath.Join(workspaceRoot, ".agents", "skills"), conduitv2.SlashCommandSource_SLASH_COMMAND_SOURCE_WORKSPACE_SKILL))
	}
	if configDir != "" {
		addUnique(scanSkillDir(filepath.Join(configDir, "skills"), conduitv2.SlashCommandSource_SLASH_COMMAND_SOURCE_USER_SKILL))
	}
	addUnique(antigravityBuiltinSlashCommands())
	return out
}

func antigravityReadOnlySettings() []*conduitv2.SettingDescriptor {
	return []*conduitv2.SettingDescriptor{
		{
			Key:            "permission_policy",
			Label:          "权限与执行策略",
			Description:    "桌面端工具调用与命令执行权限策略",
			Category:       conduitv2.SettingCategory_SETTING_CATEGORY_PERMISSION,
			Scope:          conduitv2.ControlScope_CONTROL_SCOPE_READ_ONLY,
			ReadOnlyReason: antigravityPermissionReadOnlyReason,
			DefaultValue:   "desktop_managed",
			Icon:           conduitv2.SettingIcon_SETTING_ICON_SHIELD,
			Options: []*conduitv2.SettingOption{
				{
					Value:       "desktop_managed",
					Label:       "桌面端全局管控",
					Description: antigravityPermissionReadOnlyReason,
					RiskLevel:   conduitv2.RiskLevel_RISK_LEVEL_LOW,
					Icon:        conduitv2.SettingIcon_SETTING_ICON_LOCK,
				},
			},
		},
	}
}

func (a *Adapter) modelScopeForCurrentMode() (conduitv2.ControlScope, string) {
	switch a.sidecar.Mode() {
	case ModeSidecarFull, ModeSidecarAgentAPI:
		if a.sidecar.agentAPIBin != "" {
			return conduitv2.ControlScope_CONTROL_SCOPE_NEXT_TURN, ""
		}
		return conduitv2.ControlScope_CONTROL_SCOPE_READ_ONLY, ReadOnlyHintText
	case ModeStandaloneAgy:
		return conduitv2.ControlScope_CONTROL_SCOPE_CREATE_ONLY, "仅新建 CLI 会话时可指定模型"
	default:
		return conduitv2.ControlScope_CONTROL_SCOPE_READ_ONLY, ReadOnlyHintText
	}
}

// GetControlCatalog implements adapter.ControlCatalogProvider.
func (a *Adapter) GetControlCatalog(ctx context.Context, req *conduitv2.GetControlCatalogRequest) (*conduitv2.ControlCatalog, error) {
	wsRoot := req.GetWorkspaceRoot()
	if wsRoot == "" && req.GetSessionId() != "" {
		a.mu.Lock()
		if sess, ok := a.sessions[req.SessionId]; ok && sess.Project != nil {
			wsRoot = sess.Project.WorkspaceRoot
		}
		a.mu.Unlock()
	}

	modelScope, modelReadOnlyReason := a.modelScopeForCurrentMode()
	slashScope := conduitv2.ControlScope_CONTROL_SCOPE_NEXT_TURN
	if a.sidecar.Mode() == ModeStandaloneReadOnly {
		slashScope = conduitv2.ControlScope_CONTROL_SCOPE_UNSUPPORTED
	}

	var ctxUsage *conduitv2.ContextUsageSnapshot
	if req.GetSessionId() != "" && a.usageCache != nil {
		a.mu.Lock()
		tp := a.transcriptPaths[req.GetSessionId()]
		if tp == "" {
			if sess, ok := a.sessions[req.GetSessionId()]; ok && sess.NativeId != "" && a.sidecar.BrainDir() != "" {
				tp = filepath.Join(a.sidecar.BrainDir(), sess.NativeId, ".system_generated", "logs", "transcript.jsonl")
			}
		}
		a.mu.Unlock()
		ctxUsage = a.usageCache.ComputeSessionContextUsage(tp)
	}
	// Antigravity public APIs do not expose official remaining quota percentages;
	// honestly return 5h/7d QUOTA_SOURCE_LOCAL_TELEMETRY windows (has_official_quota=false).
	var quotaWindows []*conduitv2.QuotaWindow
	if a.usageCache != nil && a.sidecar != nil && a.sidecar.BrainDir() != "" {
		quotaWindows = a.usageCache.ComputeQuotaWindows(a.sidecar.BrainDir(), time.Now())
	}

	cat := &conduitv2.ControlCatalog{
		AgentId:             AgentID,
		SessionId:           req.GetSessionId(),
		ModelScope:          modelScope,
		ModelReadOnlyReason: modelReadOnlyReason,
		Models:              antigravityModelDescriptors(),
		SlashCommandScope:   slashScope,
		SlashCommands:       DiscoverSlashCommands(wsRoot, a.sidecar.ConfigDir()),
		Settings:            antigravityReadOnlySettings(),
		ContextUsage:        ctxUsage,
		QuotaWindows:        quotaWindows,
	}

	raw, _ := proto.Marshal(cat)
	sum := sha256.Sum256(raw)
	cat.Revision = hex.EncodeToString(sum[:8])
	return cat, nil
}

// UpdateSessionConfig implements adapter.SessionConfigUpdater.
func (a *Adapter) UpdateSessionConfig(ctx context.Context, req *conduitv2.UpdateSessionConfigRequest) (*conduitv2.UpdateSessionConfigResponse, error) {
	a.mu.Lock()
	sess, ok := a.sessions[req.SessionId]
	if !ok {
		a.mu.Unlock()
		return nil, fmt.Errorf("antigravity session %q not found", req.SessionId)
	}
	if req.Model != nil {
		folded := FoldModelSelection(req.Model)
		unfolded := UnfoldModelName(folded)
		sess.ActiveModel = unfolded
	}
	rev := fmt.Sprintf("rev-%d", time.Now().UnixNano())
	sess.ControlRevision = rev
	cloned := proto.Clone(sess).(*conduitv2.Session)
	a.mu.Unlock()

	return &conduitv2.UpdateSessionConfigResponse{
		Session:           cloned,
		ActiveModel:       cloned.ActiveModel,
		ActiveSettings:    cloned.ActiveSettings,
		ControlRevision:   rev,
		EffectiveNextTurn: true,
		Notice:            "模型配置将在下一轮发送时生效",
	}, nil
}

// ExecuteSlashCommand implements adapter.SlashCommandExecutor.
func (a *Adapter) ExecuteSlashCommand(ctx context.Context, req *conduitv2.ExecuteSlashCommandRequest) (*conduitv2.ExecuteSlashCommandResponse, error) {
	cmdName := strings.TrimPrefix(strings.TrimSpace(req.CommandName), "/")
	prompt := "/" + cmdName
	if strings.TrimSpace(req.Arguments) != "" {
		prompt += " " + strings.TrimSpace(req.Arguments)
	}
	turnID, err := a.SendTurn(ctx, req.SessionId, &conduitv2.SendTurnRequest{
		SessionId: req.SessionId,
		Prompt:    prompt,
	})
	if err != nil {
		return nil, err
	}
	return &conduitv2.ExecuteSlashCommandResponse{
		Accepted: true,
		Message:  fmt.Sprintf("已发送 /%s", cmdName),
		TurnId:   turnID,
	}, nil
}
