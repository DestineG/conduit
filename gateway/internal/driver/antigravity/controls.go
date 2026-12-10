package antigravity

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

const (
	antigravityPermissionReadOnlyReason = "桌面端权限策略由全局设置管控，手机端当前只读展示"
	antigravityReadOnlyHint             = "未检测到 agentapi / Sidecar 通道，当前仅只读"
)

var effortSuffixes = []struct {
	id    string
	label string
}{
	{"xhigh", "XHigh"},
	{"high", "High"},
	{"medium", "Medium"},
	{"low", "Low"},
}

func standardEfforts(includeXHigh bool) []model.ReasoningEffortOption {
	opts := []model.ReasoningEffortOption{
		{ID: "low", Label: "Low", Description: "快速响应，适合简单查询"},
		{ID: "medium", Label: "Medium", Description: "均衡推理速度与质量"},
		{ID: "high", Label: "High", Description: "深度思考，适合复杂代码改动"},
	}
	if includeXHigh {
		opts = append(opts, model.ReasoningEffortOption{
			ID: "xhigh", Label: "XHigh", Description: "最高推理预算，适合架构与难题攻关",
		})
	}
	return opts
}

func antigravityModelDescriptors() []model.ModelDescriptor {
	return []model.ModelDescriptor{
		{
			ModelID:                "gemini-4-neon",
			DisplayName:            "Gemini 4 Neon",
			Description:            "主力全能模型，均衡速度与深度推理",
			ReasoningEfforts:       standardEfforts(true),
			IsDefault:              true,
			Available:              true,
			DefaultReasoningEffort: "medium",
		},
		{
			ModelID:                "gemini-4-carbon",
			DisplayName:            "Gemini 4 Carbon",
			Description:            "旗舰级深度推理模型",
			ReasoningEfforts:       standardEfforts(true),
			Available:              true,
			DefaultReasoningEffort: "high",
		},
		{
			ModelID:                "gemini-4-hydrogen",
			DisplayName:            "Gemini 4 Hydrogen",
			Description:            "轻量极速模型，低延迟响应",
			ReasoningEfforts:       standardEfforts(false),
			Available:              true,
			DefaultReasoningEffort: "low",
		},
		{
			ModelID:                "claude-opus-5-5",
			DisplayName:            "Claude Opus 5.5",
			Description:            "复杂重构与架构审阅",
			ReasoningEfforts:       standardEfforts(true),
			Available:              true,
			DefaultReasoningEffort: "high",
		},
		{
			ModelID:                "claude-sonnet-5-5",
			DisplayName:            "Claude Sonnet 5.5",
			Description:            "高效日常编码模型",
			ReasoningEfforts:       standardEfforts(false),
			Available:              true,
			DefaultReasoningEffort: "medium",
		},
	}
}

// FoldModelSelection converts a structured (model_id, reasoning_effort) pair into the flat
// model string accepted by `agentapi --model=<folded>` (e.g. "gemini-4-neon-xhigh").
func FoldModelSelection(sel *model.ModelSelection) string {
	if sel == nil {
		return ""
	}
	id := strings.TrimSpace(sel.ModelID)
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

// UnfoldModelName parses a flat model string (e.g. "gemini-4-carbon-high") into a structured ModelSelection.
func UnfoldModelName(raw string) *model.ModelSelection {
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
		if strings.EqualFold(m.ModelID, baseID) {
			baseID = m.ModelID
			displayName = m.DisplayName
			break
		}
	}
	displayLabel := displayName
	if effortLabel != "" {
		displayLabel = fmt.Sprintf("%s · %s", displayName, effortLabel)
	}
	return &model.ModelSelection{
		ModelID:         baseID,
		ReasoningEffort: effortID,
		DisplayLabel:    displayLabel,
	}
}

func antigravityReadOnlySettings() []model.SettingDescriptor {
	return []model.SettingDescriptor{
		{
			Key:            "permission_policy",
			Label:          "权限策略",
			Description:    antigravityPermissionReadOnlyReason,
			Category:       model.SettingCategoryPermission,
			Scope:          model.ControlScopeReadOnly,
			ReadOnlyReason: antigravityPermissionReadOnlyReason,
			DefaultValue:   "desktop_managed",
			Icon:           model.SettingIconShield,
			Options: []model.SettingOption{
				{
					Value:       "desktop_managed",
					Label:       "桌面端全局管控",
					Description: antigravityPermissionReadOnlyReason,
					RiskLevel:   model.RiskLevelLow,
					Icon:        model.SettingIconLock,
				},
			},
		},
	}
}

// estimateContextWindow returns the verified desktop context window size (#400 #2):
// 500,000 (500K) for gemini-4-* and claude-*-5-5, 200,000 for older Claude.
func estimateContextWindow(modelID string) int64 {
	lower := strings.ToLower(strings.TrimSpace(modelID))
	switch {
	case strings.Contains(lower, "gemini-4"):
		return 500_000
	case strings.Contains(lower, "claude") && (strings.Contains(lower, "5-5") || strings.Contains(lower, "5.5")):
		return 500_000
	case strings.Contains(lower, "claude"):
		return 200_000
	default:
		return 500_000
	}
}

func classifyModelGroup(modelID string) string {
	lower := strings.ToLower(strings.TrimSpace(modelID))
	switch {
	case strings.Contains(lower, "gemini"):
		return "official"
	case strings.Contains(lower, "claude"):
		return "third_party"
	default:
		return "other"
	}
}

func DiscoverSlashCommands(workspaceRoot, configDir, dataDir string) []model.SlashCommand {
	seen := make(map[string]bool)
	var out []model.SlashCommand
	add := func(sc model.SlashCommand) {
		k := strings.ToLower(strings.TrimSpace(sc.Name))
		if k == "" || seen[k] {
			return
		}
		seen[k] = true
		out = append(out, sc)
	}

	builtins := []model.SlashCommand{
		{Name: "plan", Description: "制定分步执行计划", UsageHint: "/plan", ExecutionMode: model.SlashExecPromptPrefix, Behavior: model.SlashBehaviorFillComposer, Source: model.SlashSourceAgentBuiltin, Available: true},
		{Name: "goal", Description: "长时目标模式（持续推进直至达成）", UsageHint: "/goal", ExecutionMode: model.SlashExecPromptPrefix, Behavior: model.SlashBehaviorFillComposer, Source: model.SlashSourceAgentBuiltin, Available: true},
		{Name: "swarm", Description: "启动多代理协作 Swarm", UsageHint: "/swarm", ExecutionMode: model.SlashExecPromptPrefix, Behavior: model.SlashBehaviorFillComposer, Source: model.SlashSourceAgentBuiltin, Available: true},
		{Name: "compact", Description: "压缩上下文摘要释放窗口", UsageHint: "/compact", ExecutionMode: model.SlashExecPromptPrefix, Behavior: model.SlashBehaviorImmediateSend, Source: model.SlashSourceAgentBuiltin, Available: true},
		{Name: "grill-me", Description: "交互式追问对齐设计方案", UsageHint: "/grill-me", ExecutionMode: model.SlashExecPromptPrefix, Behavior: model.SlashBehaviorFillComposer, Source: model.SlashSourceAgentBuiltin, Available: true},
		{Name: "learn", Description: "沉淀本次经验到持久化记忆", UsageHint: "/learn", ExecutionMode: model.SlashExecPromptPrefix, Behavior: model.SlashBehaviorImmediateSend, Source: model.SlashSourceAgentBuiltin, Available: true},
		{Name: "boost", Description: "切换高算力深度推理模式", UsageHint: "/boost", ExecutionMode: model.SlashExecPromptPrefix, Behavior: model.SlashBehaviorFillComposer, Source: model.SlashSourceAgentBuiltin, Available: true},
	}
	for _, b := range builtins {
		add(b)
	}

	scanDir := func(dir string, src model.SlashCommandSource) {
		if dir == "" {
			return
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			name, desc, ok := parseSkillFrontmatter(filepath.Join(dir, e.Name(), "SKILL.md"))
			if !ok {
				continue
			}
			if name == "" {
				name = e.Name()
			}
			add(model.SlashCommand{
				Name:          name,
				Description:   desc,
				UsageHint:     "/" + name,
				ExecutionMode: model.SlashExecPromptPrefix,
				Behavior:      model.SlashBehaviorFillComposer,
				Source:        src,
				Available:     true,
			})
		}
	}

	if workspaceRoot != "" {
		scanDir(filepath.Join(workspaceRoot, ".agents", "skills"), model.SlashSourceWorkspaceSkill)
	}
	if configDir != "" {
		scanDir(filepath.Join(configDir, "skills"), model.SlashSourceUserSkill)
	}
	if dataDir != "" {
		scanDir(filepath.Join(dataDir, "builtin", "skills"), model.SlashSourceUserSkill)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Source != out[j].Source {
			return out[i].Source > out[j].Source
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func parseSkillFrontmatter(skillFile string) (name, desc string, ok bool) {
	f, err := os.Open(skillFile)
	if err != nil {
		return "", "", false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	inFM := false
	for i := 0; i < 40 && sc.Scan(); i++ {
		line := strings.TrimSpace(sc.Text())
		if i == 0 && line == "---" {
			inFM = true
			continue
		}
		if inFM && line == "---" {
			break
		}
		if inFM {
			if strings.HasPrefix(line, "name:") {
				name = strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "name:")), `"'`)
			} else if strings.HasPrefix(line, "description:") {
				desc = strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "description:")), `"'`)
			}
		}
	}
	return name, desc, true
}

// ComputeSessionContextUsage reads the latest PLANNER_RESPONSE token usage and model from transcript.jsonl
// using the verified 500K context window (#400 #2).
func ComputeSessionContextUsage(transcriptPath string) (*model.ContextUsage, *model.ModelSelection) {
	lines, err := readTranscriptTailLines(transcriptPath, 512*1024)
	if err != nil || len(lines) == 0 {
		return nil, nil
	}
	var lastModel string
	var lastIn, lastCache, lastOut, lastThink int64
	var totIn, totCache, totOut int64
	for _, raw := range lines {
		var r struct {
			Type            string `json:"type"`
			Model           string `json:"model"`
			InputTokens     int64  `json:"input_tokens"`
			CacheReadTokens int64  `json:"cache_read_tokens"`
			OutputTokens    int64  `json:"output_tokens"`
			ReasoningTokens int64  `json:"reasoning_tokens"`
		}
		if json.Unmarshal(raw, &r) != nil {
			continue
		}
		if !strings.EqualFold(r.Type, "PLANNER_RESPONSE") {
			continue
		}
		if r.Model != "" {
			lastModel = r.Model
		}
		if r.InputTokens > 0 || r.CacheReadTokens > 0 || r.OutputTokens > 0 {
			lastIn = r.InputTokens
			lastCache = r.CacheReadTokens
			lastOut = r.OutputTokens
			lastThink = r.ReasoningTokens
			totIn += r.InputTokens
			totCache += r.CacheReadTokens
			totOut += r.OutputTokens
		}
	}
	sel := UnfoldModelName(lastModel)
	if lastIn == 0 && lastCache == 0 && lastOut == 0 {
		return nil, sel
	}
	win := estimateContextWindow(lastModel)
	used := lastIn + lastCache + lastOut
	pct := float64(used) * 100 / float64(win)
	if pct > 100 {
		pct = 100
	}
	return &model.ContextUsage{
		ContextWindowTokens:         win,
		UsedTokens:                  used,
		RemainingTokens:             max(int64(0), win-used),
		UsedPercent:                 pct,
		RemainingPercent:            100 - pct,
		InputTokens:                 lastIn,
		CacheReadTokens:             lastCache,
		OutputTokens:                lastOut,
		ReasoningTokens:             lastThink,
		ReasoningTokensAvailable:    lastThink > 0,
		SessionTotalInputTokens:     totIn,
		SessionTotalCacheReadTokens: totCache,
		SessionTotalOutputTokens:    totOut,
		IsWindowEstimated:           true,
		ModelID:                     lastModel,
	}, sel
}
