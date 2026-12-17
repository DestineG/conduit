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

type effortSuffix struct{ id, label string }

var effortSuffixes = []effortSuffix{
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
			ReasoningEfforts:       standardEfforts(false),
			Available:              true,
			DefaultReasoningEffort: "medium",
		},
		{
			ModelID:                "gemini-4-hydrogen",
			DisplayName:            "Gemini 4 Hydrogen",
			Description:            "轻量极速模型，低延迟响应",
			ReasoningEfforts:       standardEfforts(true),
			Available:              true,
			DefaultReasoningEffort: "medium",
		},
		{
			ModelID:                "claude-opus-5-5",
			DisplayName:            "Claude Opus 5.5",
			Description:            "复杂重构与架构审阅",
			ReasoningEfforts:       standardEfforts(false),
			Available:              true,
			DefaultReasoningEffort: "medium",
		},
		{
			ModelID:                "claude-sonnet-5-5",
			DisplayName:            "Claude Sonnet 5.5",
			Description:            "高效日常编码模型",
			ReasoningEfforts:       standardEfforts(false),
			Available:              true,
			DefaultReasoningEffort: "medium",
		},
		{ModelID: "gemini-pro-orchestrator-neon", DisplayName: "Orchestrator (Neon)", Available: true},
		{ModelID: "gemini-pro-orchestrator", DisplayName: "Orchestrator (Carbon)", Available: true},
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
	base, _, _ := splitEffort(id)
	return base + "-" + eff
}

// UnfoldModelName parses a flat model string (e.g. "gemini-4-carbon-high") into a structured ModelSelection.
func UnfoldModelName(raw string) *model.ModelSelection {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	if exact, ok := (*flatModels.Load())[strings.ToLower(s)]; ok {
		return &exact
	}
	baseID, effortID, effortLabel := splitEffort(s)
	return describeSelection(baseID, effortID, effortLabel)
}

func splitEffort(s string) (string, string, string) {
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
	return baseID, effortID, effortLabel
}

func describeSelection(baseID, effortID, effortLabel string) *model.ModelSelection {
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
		{Name: "schedule", Description: "设置定时或周期执行任务", UsageHint: "/schedule", ExecutionMode: model.SlashExecPromptPrefix, Behavior: model.SlashBehaviorFillComposer, Source: model.SlashSourceAgentBuiltin, Available: true},
		{Name: "automation", Description: "创建或排查后台定时自动化任务", UsageHint: "/automation", ExecutionMode: model.SlashExecPromptPrefix, Behavior: model.SlashBehaviorFillComposer, Source: model.SlashSourceAgentBuiltin, Available: true},
		{Name: "plugin", Description: "管理或创建扩展插件", UsageHint: "/plugin", ExecutionMode: model.SlashExecPromptPrefix, Behavior: model.SlashBehaviorFillComposer, Source: model.SlashSourceAgentBuiltin, Available: true},
	}
	for _, b := range builtins {
		add(b)
	}

	matchesFilter := func(dirName, skillName string, includeOnly, exclude map[string]bool) bool {
		dLow := strings.ToLower(strings.TrimSpace(dirName))
		sLow := strings.ToLower(strings.TrimSpace(skillName))
		if len(includeOnly) > 0 && !includeOnly[dLow] && (sLow == "" || !includeOnly[sLow]) {
			return false
		}
		if exclude[dLow] || (sLow != "" && exclude[sLow]) {
			return false
		}
		return true
	}

	scanDir := func(dir string, src model.SlashCommandSource, includeOnly, exclude map[string]bool) {
		if dir == "" {
			return
		}
		// If dir itself is a single skill folder containing SKILL.md, parse it directly.
		if st, err := os.Stat(filepath.Join(dir, "SKILL.md")); err == nil && !st.IsDir() {
			base := filepath.Base(dir)
			name, desc, ok := parseSkillFrontmatter(filepath.Join(dir, "SKILL.md"))
			if ok {
				if name == "" {
					name = base
				}
				if matchesFilter(base, name, includeOnly, exclude) {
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
			return
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
			subPath := filepath.Join(dir, e.Name())
			// Use os.Stat (not e.IsDir) so Windows Directory Junctions & Symlinks are followed (#570).
			info, statErr := os.Stat(subPath)
			if statErr != nil || !info.IsDir() {
				continue
			}
			name, desc, ok := parseSkillFrontmatter(filepath.Join(subPath, "SKILL.md"))
			if !ok {
				continue
			}
			if name == "" {
				name = e.Name()
			}
			if !matchesFilter(e.Name(), name, includeOnly, exclude) {
				continue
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

	toSet := func(list []string) map[string]bool {
		if len(list) == 0 {
			return nil
		}
		m := make(map[string]bool, len(list))
		for _, s := range list {
			if k := strings.ToLower(strings.TrimSpace(s)); k != "" {
				m[k] = true
			}
		}
		return m
	}

	mergeFilters := func(parentInc, parentExc, childInc, childExc map[string]bool) (effInc, effExc map[string]bool, emptyIntersection bool) {
		switch {
		case len(parentInc) > 0 && len(childInc) > 0:
			effInc = make(map[string]bool)
			for k := range childInc {
				if parentInc[k] {
					effInc[k] = true
				}
			}
			if len(effInc) == 0 {
				return nil, nil, true
			}
		case len(parentInc) > 0:
			effInc = parentInc
		case len(childInc) > 0:
			effInc = childInc
		}
		if len(parentExc) > 0 || len(childExc) > 0 {
			effExc = make(map[string]bool, len(parentExc)+len(childExc))
			for k := range parentExc {
				effExc[k] = true
			}
			for k := range childExc {
				effExc[k] = true
			}
		}
		return effInc, effExc, false
	}

	type skillConfigEntry struct {
		Path        string   `json:"path"`
		IncludeOnly []string `json:"include_only"`
		Exclude     []string `json:"exclude"`
	}

	visitedConfigs := make(map[string]bool)
	var scanSkillsConfig func(configFile, baseDir string, src model.SlashCommandSource, depth int, parentInc, parentExc map[string]bool)
	scanSkillsConfig = func(configFile, baseDir string, src model.SlashCommandSource, depth int, parentInc, parentExc map[string]bool) {
		if depth > 4 || configFile == "" {
			return
		}
		cleanCfg := filepath.Clean(configFile)
		key := strings.ToLower(cleanCfg)
		if visitedConfigs[key] {
			return
		}
		visitedConfigs[key] = true

		raw, err := os.ReadFile(cleanCfg)
		if err != nil {
			return
		}
		var cfg struct {
			Inherits json.RawMessage    `json:"inherits"`
			Entries  []skillConfigEntry `json:"entries"`
		}
		if json.Unmarshal(raw, &cfg) != nil {
			return
		}
		cfgDir := filepath.Dir(cleanCfg)
		if baseDir == "" {
			baseDir = cfgDir
		}
		for _, entry := range cfg.Entries {
			resolved := resolveSkillConfigPathWithFallback(entry.Path, baseDir, cfgDir)
			if resolved == "" {
				continue
			}
			effInc, effExc, empty := mergeFilters(parentInc, parentExc, toSet(entry.IncludeOnly), toSet(entry.Exclude))
			if empty {
				continue
			}
			scanDir(resolved, src, effInc, effExc)
		}

		// Parse inherits: official object array [{"path", "include_only", "exclude"}] first,
		// with fallback support for []string or string (#573 P1-1).
		var inheritEntries []skillConfigEntry
		if len(cfg.Inherits) > 0 {
			var objArr []skillConfigEntry
			if json.Unmarshal(cfg.Inherits, &objArr) == nil && len(objArr) > 0 {
				inheritEntries = objArr
			} else {
				var strArr []string
				if json.Unmarshal(cfg.Inherits, &strArr) == nil {
					for _, s := range strArr {
						if strings.TrimSpace(s) != "" {
							inheritEntries = append(inheritEntries, skillConfigEntry{Path: s})
						}
					}
				} else {
					var single string
					if json.Unmarshal(cfg.Inherits, &single) == nil && strings.TrimSpace(single) != "" {
						inheritEntries = []skillConfigEntry{{Path: single}}
					}
				}
			}
		}
		for _, inh := range inheritEntries {
			inhPath := resolveSkillConfigPathWithFallback(inh.Path, baseDir, cfgDir)
			if inhPath == "" {
				continue
			}
			effInc, effExc, empty := mergeFilters(parentInc, parentExc, toSet(inh.IncludeOnly), toSet(inh.Exclude))
			if empty {
				continue
			}
			if st, err := os.Stat(inhPath); err == nil && st.IsDir() {
				inhPath = filepath.Join(inhPath, "skills.json")
			}
			scanSkillsConfig(inhPath, filepath.Dir(inhPath), src, depth+1, effInc, effExc)
		}
	}

	if workspaceRoot != "" {
		wsAgentsDir := filepath.Join(workspaceRoot, ".agents")
		// Per agy-customizations/docs/json_configs.md, relative paths in .agents/skills.json
		// resolve against workspaceRoot first (falling back to .agents/ if needed; #573 P1-2).
		scanSkillsConfig(filepath.Join(wsAgentsDir, "skills.json"), workspaceRoot, model.SlashSourceWorkspaceSkill, 0, nil, nil)
		scanDir(filepath.Join(wsAgentsDir, "skills"), model.SlashSourceWorkspaceSkill, nil, nil)
		scanDir(filepath.Join(workspaceRoot, ".agent", "skills"), model.SlashSourceWorkspaceSkill, nil, nil)
	}
	if configDir != "" {
		scanSkillsConfig(filepath.Join(configDir, "skills.json"), configDir, model.SlashSourceUserSkill, 0, nil, nil)
		scanDir(filepath.Join(configDir, "skills"), model.SlashSourceUserSkill, nil, nil)
	}
	if dataDir != "" {
		scanDir(filepath.Join(dataDir, "skills"), model.SlashSourceUserSkill, nil, nil)
		scanDir(filepath.Join(dataDir, "builtin", "skills"), model.SlashSourceUserSkill, nil, nil)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Source != out[j].Source {
			return out[i].Source > out[j].Source
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func resolveSkillConfigPathWithFallback(raw, baseDir, cfgDir string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if s == "~" || strings.HasPrefix(s, "~/") || strings.HasPrefix(s, `~\`) {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			if s == "~" {
				s = home
			} else {
				s = filepath.Join(home, filepath.FromSlash(s[2:]))
			}
		}
	}
	p := filepath.FromSlash(s)
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	if baseDir != "" {
		cand := filepath.Clean(filepath.Join(baseDir, p))
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
		if cfgDir != "" && !strings.EqualFold(filepath.Clean(cfgDir), filepath.Clean(baseDir)) {
			fb := filepath.Clean(filepath.Join(cfgDir, p))
			if _, err := os.Stat(fb); err == nil {
				return fb
			}
		}
		return cand
	}
	if cfgDir != "" {
		return filepath.Clean(filepath.Join(cfgDir, p))
	}
	return filepath.Clean(p)
}

func isYAMLBlockScalarIndicator(val string) bool {
	switch val {
	case ">", ">-", ">+", "|", "|-", "|+":
		return true
	default:
		return false
	}
}

func parseSkillFrontmatter(skillFile string) (name, desc string, ok bool) {
	f, err := os.Open(skillFile)
	if err != nil {
		return "", "", false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	inFM := false
	inDescBlock := false
	var descParts []string
	for i := 0; i < 80 && sc.Scan(); i++ {
		raw := sc.Text()
		line := strings.TrimSpace(raw)
		if i == 0 && line == "---" {
			inFM = true
			continue
		}
		if inFM && line == "---" {
			break
		}
		if !inFM {
			continue
		}
		if inDescBlock {
			if line == "" {
				continue
			}
			if strings.HasPrefix(raw, " ") || strings.HasPrefix(raw, "\t") {
				descParts = append(descParts, line)
				continue
			}
			inDescBlock = false
		}
		if strings.HasPrefix(line, "name:") {
			name = strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "name:")), `"'`)
		} else if strings.HasPrefix(line, "description:") {
			val := strings.TrimSpace(strings.TrimPrefix(line, "description:"))
			if isYAMLBlockScalarIndicator(val) {
				inDescBlock = true
				descParts = nil
				desc = ""
			} else {
				desc = strings.Trim(val, `"'`)
			}
		}
	}
	if len(descParts) > 0 {
		desc = strings.Join(descParts, " ")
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
