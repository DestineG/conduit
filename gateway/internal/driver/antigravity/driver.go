package antigravity

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
)

const (
	AgentID                = "antigravity"
	DefaultApprovalTimeout = 5 * time.Minute
	ExternalTurnLeaseMs    = 25_000
	BackgroundRunLeaseMs   = 10 * 60 * 1000
)

type Config struct {
	DataDir         string
	ApprovalTimeout time.Duration
	HookToken       string
}

type Driver struct {
	cfg      Config
	projects *projectCache

	hookMu           sync.Mutex
	pendingHookWaits map[string]chan model.ApprovalDecision
}

func New(cfg Config) *Driver {
	if cfg.ApprovalTimeout <= 0 {
		cfg.ApprovalTimeout = DefaultApprovalTimeout
	}
	dd := ResolveDataDir(cfg.DataDir)
	return &Driver{
		cfg:              cfg,
		projects:         newProjectCache(resolveProjectsDir(dd)),
		pendingHookWaits: make(map[string]chan model.ApprovalDecision),
	}
}

func (d *Driver) ID() string { return AgentID }

func (d *Driver) Capabilities() model.Capabilities {
	client := NewSidecarClient(d.cfg.DataDir)
	return model.Capabilities{
		InteractiveApproval:   model.ApprovalCapabilityHook,
		StreamingGranularity:  model.StreamingGranularityStep,
		StructuredDiff:        true,
		SubagentGraph:         true,
		Artifacts:             true,
		Interrupt:             model.InterruptCapabilityGracefulRPC,
		Steer:                 false,
		SendMessage:           client.CanSend(),
		CreateSession:         client.CanSend(),
		AttachExistingDesktop: true,
		HistoryPagination:     true,
		MessageQueue:          true,
		FileAccess:            true,
		Automations:           true,
		CanRenameSession:      true,
		CanPinSession:         true,
		CanArchiveSession:     true,
		CanDeleteSession:      true,
		ModelScope:            model.ControlScopeReadOnly,
		SlashCommandScope:     model.ControlScopeSessionLive,
		PermissionScope:       model.ControlScopeReadOnly,
		SupportedAttachments:  []string{"image/png", "image/jpeg", "image/webp", "*/*"},
		AccountSwitchMode:     model.AccountSwitchModeHostManaged,
		TurnLifecycleEvents:   false,
	}
}

func (d *Driver) Info() model.AgentInfo {
	client := NewSidecarClient(d.cfg.DataDir)
	_, err := os.Stat(client.BrainDir())
	avail := client.CanSend() || err == nil
	reason := ""
	if !avail {
		reason = "未检测到 Antigravity 数据目录或桌面端 Sidecar"
	}
	return model.AgentInfo{
		AgentID:             AgentID,
		DisplayName:         "Antigravity",
		Version:             "v3",
		Available:           avail,
		UnavailableReason:   reason,
		DefaultAccountID:    "antigravity/default",
		DefaultCapabilities: d.Capabilities(),
	}
}

func (d *Driver) OpenRuntime(ctx context.Context, env driver.AccountEnv) (driver.Runtime, error) {
	return &Runtime{
		driver:            d,
		env:               env,
		client:            NewSidecarClient(d.cfg.DataDir),
		stopCh:            make(chan struct{}),
		transcriptOffsets: make(map[string]int64),
		seenArtifacts:     make(map[string]bool),
	}, nil
}

func (d *Driver) ColdDiscover(ctx context.Context, env driver.AccountEnv) ([]model.FactSessionDiscovered, error) {
	client := NewSidecarClient(d.cfg.DataDir)
	// #383 P0-1: Prefer live ConversationService when LS is online; only fall back to strict UUID brain scan when offline.
	convs, err := client.ListConversations(ctx)
	if err != nil {
		convs = client.scanBrainDirFallback()
	}
	return d.convsToFacts(env.AccountID, convs), nil
}

func (d *Driver) PortHistory(ctx context.Context, req driver.PortHistoryReq) (driver.PortHistoryResult, error) {
	return driver.PortHistoryResult{Attempted: false, Result: "host_managed_unsupported"}, nil
}

// BackfillUsage scans Antigravity transcript.jsonl files modified within sinceMs (e.g. 30d)
// and returns idempotent UsageLedgerEntry rows (#388 #3).
func (d *Driver) BackfillUsage(ctx context.Context, env driver.AccountEnv, sinceMs int64) []model.UsageLedgerEntry {
	brainDir := NewSidecarClient(d.cfg.DataDir).BrainDir()
	entries, err := os.ReadDir(brainDir)
	if err != nil {
		return nil
	}
	var out []model.UsageLedgerEntry
	for _, e := range entries {
		if ctx.Err() != nil {
			break
		}
		if !e.IsDir() || !isUUIDLike(e.Name()) {
			continue
		}
		tPath := TranscriptPath(brainDir, e.Name())
		info, err := os.Stat(tPath)
		if err != nil || info.ModTime().UnixMilli() < sinceMs {
			continue
		}
		sid := CanonicalSessionID(e.Name())
		parsed, _ := TailTranscriptFromOffset(tPath, sid, env.AccountID, e.Name(), 0)
		for idx, p := range parsed {
			if p.UsageFact == nil || p.UsageFact.TsMs < sinceMs {
				continue
			}
			u := p.UsageFact
			dedupeID := "bf_agy_" + ids.HashString(fmt.Sprintf("%s|%d|%d|%d|%d", e.Name(), idx, u.TsMs, u.InputTokens, u.OutputTokens))
			out = append(out, model.UsageLedgerEntry{
				ID:              dedupeID,
				TsMs:            u.TsMs,
				AgentID:         AgentID,
				AccountID:       env.AccountID,
				SessionID:       sid,
				ModelID:         u.ModelID,
				ModelLabel:      u.ModelLabel,
				InputTokens:     u.InputTokens,
				CacheReadTokens: u.CacheReadTokens,
				OutputTokens:    u.OutputTokens,
				ReasoningTokens: u.ReasoningTokens,
				Calls:           1,
			})
		}
	}
	return out
}

// RegisterHooks registers the loopback-only /internal/hooks/antigravity endpoint
// supporting real Antigravity hook payloads (eventName/hook_event_name, conversationId,
// toolCall, workspacePaths, transcriptPath) and synchronous blocking approval (#375 P0-D).
func (d *Driver) RegisterHooks(mux driver.HTTPRegistrar, sink driver.FactSink) {
	if mux == nil {
		return
	}
	mux.HandleHTTP("/internal/hooks/antigravity", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if d.cfg.HookToken != "" && r.Header.Get("X-Conduit-Hook-Token") != d.cfg.HookToken {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 1024*1024))
		if err != nil {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		var payload struct {
			Event          string   `json:"event"`
			EventName      string   `json:"eventName"`
			HookEventName  string   `json:"hook_event_name"`
			ConversationID string   `json:"conversation_id"`
			ConvIDCamel    string   `json:"conversationId"`
			TurnID         string   `json:"turn_id"`
			ToolName       string   `json:"tool_name"`
			CommandLine    string   `json:"command_line"`
			FilePath       string   `json:"file_path"`
			Message        string   `json:"message"`
			WorkspacePaths []string `json:"workspacePaths"`
			ToolCall       *struct {
				ID          string `json:"id"`
				Name        string `json:"name"`
				CommandLine string `json:"commandLine"`
				FilePath    string `json:"filePath"`
				ArgsJSON    string `json:"argumentsJson"`
			} `json:"toolCall"`
		}
		if json.Unmarshal(body, &payload) != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		convID := firstNonEmptyStr(payload.ConvIDCamel, payload.ConversationID)
		if convID == "" {
			http.Error(w, "missing conversationId", http.StatusBadRequest)
			return
		}
		evName := strings.ToLower(firstNonEmptyStr(payload.EventName, payload.HookEventName, payload.Event))
		sid := CanonicalSessionID(convID)
		now := time.Now().UnixMilli()

		toolName := payload.ToolName
		cmdLine := payload.CommandLine
		filePath := payload.FilePath
		toolCallID := ""
		if payload.ToolCall != nil {
			toolName = firstNonEmptyStr(payload.ToolCall.Name, toolName)
			cmdLine = firstNonEmptyStr(payload.ToolCall.CommandLine, cmdLine)
			filePath = firstNonEmptyStr(payload.ToolCall.FilePath, filePath)
			toolCallID = payload.ToolCall.ID
		}

		// Synchronous blocking approval for PreToolUse / approval_required hooks
		if sink != nil && (strings.Contains(evName, "pretool") || strings.Contains(evName, "before_tool") || strings.Contains(evName, "approval")) {
			apID := ids.NewPrefixed("ap")
			ch := make(chan model.ApprovalDecision, 1)
			d.hookMu.Lock()
			d.pendingHookWaits[apID] = ch
			d.hookMu.Unlock()
			defer func() {
				d.hookMu.Lock()
				delete(d.pendingHookWaits, apID)
				d.hookMu.Unlock()
			}()

			kind := model.ApprovalKindGenericTool
			if cmdLine != "" {
				kind = model.ApprovalKindShellExec
			} else if filePath != "" {
				kind = model.ApprovalKindFileWrite
			}
			sink(model.FactApprovalRequested{
				FactMeta: model.FactMeta{SID: sid, TsMs: now},
				Approval: model.Approval{
					ApprovalID:  apID,
					SessionID:   sid,
					TurnID:      payload.TurnID,
					ToolCallID:  toolCallID,
					ToolName:    toolName,
					Kind:        kind,
					RiskLevel:   model.RiskLevelMedium,
					Title:       firstNonEmptyStr(toolName, "工具执行审批"),
					Summary:     firstNonEmptyStr(cmdLine, filePath, payload.Message),
					CommandLine: cmdLine,
					FilePath:    filePath,
					State:       model.ApprovalStatePending,
					Version:     1,
					CreatedAtMs: now,
					ExpiresAtMs: now + d.cfg.ApprovalTimeout.Milliseconds(),
					AllowedActions: []model.ApprovalAction{
						model.ApprovalActionApproveOnce,
						model.ApprovalActionApproveSession,
						model.ApprovalActionReject,
						model.ApprovalActionDeferToDesktop,
					},
				},
			})

			w.Header().Set("Content-Type", "application/json")
			select {
			case dec := <-ch:
				decisionStr := "deny"
				if dec.Action == model.ApprovalActionApproveOnce || dec.Action == model.ApprovalActionApproveSession || dec.Action == model.ApprovalActionEditAndApprove {
					decisionStr = "allow"
				} else if dec.Action == model.ApprovalActionDeferToDesktop {
					decisionStr = "ask"
				}
				_ = json.NewEncoder(w).Encode(map[string]any{
					"ok":       true,
					"decision": decisionStr,
					"reason":   dec.Reason,
				})
			case <-time.After(d.cfg.ApprovalTimeout):
				_ = json.NewEncoder(w).Encode(map[string]any{
					"ok":       true,
					"decision": "ask",
					"reason":   "approval timed out; deferred to desktop",
				})
			case <-r.Context().Done():
			}
			return
		}

		if sink != nil {
			if attempt, maxAtt, ok := ParseRetryAttempt(payload.Message); ok {
				sink(model.FactAttemptFailed{
					FactMeta:     model.FactMeta{SID: sid, TsMs: now},
					TurnID:       payload.TurnID,
					Attempt:      attempt,
					MaxAttempts:  maxAtt,
					ErrorMessage: payload.Message,
				})
			} else if strings.Contains(evName, "question") || strings.Contains(evName, "user_input") {
				sink(model.FactInputRequested{
					FactMeta:  model.FactMeta{SID: sid, TsMs: now},
					RequestID: ids.NewPrefixed("inp"),
					TurnID:    payload.TurnID,
					Prompt:    payload.Message,
				})
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
}

func firstNonEmptyStr(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func (d *Driver) convsToFacts(accountID string, convs []Conversation) []model.FactSessionDiscovered {
	now := time.Now().UnixMilli()
	caps := d.Capabilities()
	brainDir := NewSidecarClient(d.cfg.DataDir).BrainDir()
	out := make([]model.FactSessionDiscovered, 0, len(convs))
	for _, c := range convs {
		if c.ID == "" {
			continue
		}
		title := strings.TrimSpace(c.Annotations.Title)
		if title == "" {
			title = strings.TrimSpace(c.State.Summary)
		}
		if title == "" {
			title = c.ID
		}
		kind := model.SessionKindUser
		if c.Metadata.ParentConversationID != "" {
			kind = model.SessionKindSubagent
		}
		createdMs := parseRFC3339Ms(c.Metadata.CreateTime)
		updatedMs := parseRFC3339Ms(c.State.UpdateTime)
		if createdMs == 0 {
			createdMs = now
		}
		if updatedMs == 0 {
			updatedMs = createdMs
		}
		var authRoots []string
		if brainDir != "" {
			authRoots = append(authRoots, filepath.Join(brainDir, c.ID))
		}
		hasOlder := false
		if _, err := os.Stat(TranscriptPath(brainDir, c.ID)); err == nil {
			hasOlder = true
		}
		wsRoot := strings.TrimSpace(c.Metadata.ProjectID)
		if wsRoot != "" && !filepath.IsAbs(wsRoot) {
			wsRoot = ""
		}
		var virtWsID, virtWsName string
		groupID := firstNonEmptyStr(c.Annotations.ConversationGroupID, c.Metadata.ProjectID)
		if groupID != "" && !strings.EqualFold(groupID, "outside-of-project") {
			if p, ok := d.projects.Get(groupID); ok {
				if p.IsBackground {
					kind = model.SessionKindBackground
				} else if p.WorkspacePath != "" {
					wsRoot = p.WorkspacePath
				} else {
					virtWsID = "agy-project:" + p.ID
					virtWsName = p.Name
				}
			}
		}
		out = append(out, model.FactSessionDiscovered{
			FactMeta:             model.FactMeta{SID: CanonicalSessionID(c.ID), TsMs: now},
			AgentID:              AgentID,
			AccountID:            accountID,
			NativeID:             c.ID,
			Title:                title,
			WorkspaceRoot:        wsRoot,
			VirtualWorkspaceID:   virtWsID,
			VirtualWorkspaceName: virtWsName,
			AuthorizedRoots:      authRoots,
			Origin:               model.SessionOriginAttached,
			Kind:                 kind,
			ParentNativeID:       c.Metadata.ParentConversationID,
			Capabilities:         &caps,
			CreatedAtMs:          createdMs,
			UpdatedAtMs:          updatedMs,
			HasOlderHistory:      hasOlder,
		})
	}
	return out
}

func CanonicalSessionID(convID string) string {
	return AgentID + ":" + convID
}

type Runtime struct {
	driver *Driver
	env    driver.AccountEnv
	client *SidecarClient

	mu                sync.Mutex
	sink              driver.FactSink
	stopCh            chan struct{}
	stopped           bool
	transcriptOffsets map[string]int64
	seenArtifacts     map[string]bool
}

func (r *Runtime) AccountID() string { return r.env.AccountID }

func (r *Runtime) Start(ctx context.Context, sink driver.FactSink) error {
	r.mu.Lock()
	r.sink = sink
	r.mu.Unlock()
	go r.pollLoop(ctx)
	return nil
}

func (r *Runtime) Stop() error {
	r.mu.Lock()
	if !r.stopped {
		r.stopped = true
		close(r.stopCh)
	}
	r.mu.Unlock()
	return nil
}

func (r *Runtime) pollLoop(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.stopCh:
			return
		case <-ticker.C:
			r.pollOnce(ctx)
		}
	}
}

func (r *Runtime) pollOnce(ctx context.Context) {
	if !r.client.HasLS() {
		return
	}
	pollCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	convs, err := r.client.ListConversations(pollCtx)
	if err != nil {
		return
	}
	r.mu.Lock()
	sink := r.sink
	r.mu.Unlock()
	if sink == nil {
		return
	}
	now := time.Now().UnixMilli()
	for _, c := range convs {
		sid := CanonicalSessionID(c.ID)
		rs := strings.ToUpper(strings.TrimSpace(c.State.RunState))
		if rs == "RUNNING" || rs == "RUN_STATE_RUNNING" {
			sink(model.FactRunHeartbeat{
				FactMeta: model.FactMeta{SID: sid, TsMs: now},
				RunID:    sid + ":ext-turn",
				Kind:     model.RunKindExternalTurn,
				Source:   model.RunSourceSnapshot,
				Label:    "桌面端运行中",
				LeaseMs:  ExternalTurnLeaseMs,
			})
		} else if rs == "IDLE" || rs == "RUN_STATE_IDLE" {
			sink(model.FactRunClosed{
				FactMeta: model.FactMeta{SID: sid, TsMs: now},
				RunID:    sid + ":ext-turn",
				Source:   model.RunSourceSnapshot,
			})
		}

		if HasSwarmDir(r.client.BrainDir(), c.ID) {
			if g, err := ParseSwarmFromDir(sid, swarmDirForConv(r.client.BrainDir(), c.ID), 20); err == nil {
				for _, node := range g.Nodes {
					runID := sid + ":swarm:" + node.Name
					if node.Status == model.SubagentStatusWorking {
						sink(model.FactRunHeartbeat{
							FactMeta:       model.FactMeta{SID: sid, TsMs: now},
							RunID:          runID,
							Kind:           model.RunKindSwarmMember,
							Source:         model.RunSourceSnapshot,
							Label:          node.Name,
							ChildSessionID: node.SessionID,
							LeaseMs:        BackgroundRunLeaseMs,
						})
					} else {
						sink(model.FactRunClosed{
							FactMeta: model.FactMeta{SID: sid, TsMs: now},
							RunID:    runID,
							Source:   model.RunSourceSnapshot,
						})
					}
				}
			}
		}

		r.tailConvTranscriptAndArtifacts(sink, c.ID, sid, now)
	}
}

func (r *Runtime) tailConvTranscriptAndArtifacts(sink driver.FactSink, convID, sid string, now int64) {
	tPath := TranscriptPath(r.client.BrainDir(), convID)
	r.mu.Lock()
	off, initialized := r.transcriptOffsets[convID]
	r.mu.Unlock()
	if !initialized {
		if info, err := os.Stat(tPath); err == nil {
			r.mu.Lock()
			r.transcriptOffsets[convID] = info.Size()
			r.mu.Unlock()
		}
	} else {
		parsed, newOff := TailTranscriptFromOffset(tPath, sid, r.env.AccountID, convID, off)
		if newOff != off {
			r.mu.Lock()
			r.transcriptOffsets[convID] = newOff
			r.mu.Unlock()
			for _, p := range parsed {
				for _, it := range p.Items {
					sink(model.FactItemUpsert{FactMeta: model.FactMeta{SID: sid, TsMs: now}, Item: it})
				}
				if p.RetryFact != nil {
					sink(*p.RetryFact)
				}
				if p.UsageFact != nil {
					sink(*p.UsageFact)
				}
				if p.ContextFact != nil {
					sink(*p.ContextFact)
				}
				if p.GenericRunHB != nil {
					sink(*p.GenericRunHB)
				}
			}
		}
	}

	for _, art := range DiscoverUserArtifacts(r.client.BrainDir(), convID) {
		r.mu.Lock()
		seen := r.seenArtifacts[art.ArtifactID]
		if !seen {
			r.seenArtifacts[art.ArtifactID] = true
		}
		r.mu.Unlock()
		if !seen {
			artCopy := art
			sink(model.FactItemUpsert{
				FactMeta: model.FactMeta{SID: sid, TsMs: now},
				Item: model.Item{
					ItemID:      "art:" + art.ArtifactID,
					Kind:        model.ItemKindArtifact,
					Status:      model.ItemStatusCompleted,
					Text:        art.Title,
					Artifact:    &artCopy,
					StartedAtMs: now,
					UpdatedAtMs: now,
				},
			})
		}
	}
}

func (r *Runtime) Health(ctx context.Context) (model.AccountState, string, string, string) {
	return model.AccountStateReady, "", "host_managed", "桌面端全局账号"
}

func (r *Runtime) Discover(ctx context.Context) ([]model.FactSessionDiscovered, error) {
	convs, err := r.client.ListConversations(ctx)
	if err != nil {
		return nil, err
	}
	return r.driver.convsToFacts(r.env.AccountID, convs), nil
}

func (r *Runtime) CreateSession(ctx context.Context, req driver.CreateSessionReq) (driver.CreateSessionResult, error) {
	id, err := r.client.CreateConversation(ctx, req.Title, "", req.WorkspaceRoot)
	if err != nil {
		return driver.CreateSessionResult{}, err
	}
	return driver.CreateSessionResult{
		NativeID:      id,
		Title:         req.Title,
		WorkspaceRoot: req.WorkspaceRoot,
		Capabilities:  r.driver.Capabilities(),
	}, nil
}

func (r *Runtime) SendTurn(ctx context.Context, req driver.SendTurnReq) (string, error) {
	if err := r.client.SendMessage(ctx, req.NativeID, req.Text, req.WorkspaceRoot); err != nil {
		return "", err
	}
	return req.TurnID, nil
}

func (r *Runtime) SteerTurn(ctx context.Context, req driver.SteerTurnReq) error {
	return model.NewError(model.ErrorCodeUnsupported, "antigravity does not support mid-turn steer")
}

func (r *Runtime) CancelTurn(ctx context.Context, nativeID, nativeTurnID string) error {
	return r.client.CancelConversation(ctx, nativeID)
}

func (r *Runtime) DecideApproval(ctx context.Context, approvalID string, decision model.ApprovalDecision) error {
	r.driver.hookMu.Lock()
	ch, ok := r.driver.pendingHookWaits[approvalID]
	r.driver.hookMu.Unlock()
	if ok {
		select {
		case ch <- decision:
		default:
		}
	}
	return nil
}

func (r *Runtime) FetchHistoryPage(ctx context.Context, req driver.HistoryPageReq) (driver.HistoryPageResult, error) {
	items, hasMore, next := ReadTranscriptPage(r.client.BrainDir(), req.NativeID, req.BeforeCursor, req.Limit)
	return driver.HistoryPageResult{
		Items:      items,
		HasMore:    hasMore,
		NextCursor: next,
	}, nil
}

func (r *Runtime) GetControlCatalog(ctx context.Context, nativeID, workspaceRoot string) (*model.ControlCatalog, error) {
	cmds := []model.SlashCommand{
		{Name: "plan", Description: "制定分步执行计划", ExecutionMode: model.SlashExecPromptPrefix, Behavior: model.SlashBehaviorFillComposer, Source: model.SlashSourceAgentBuiltin, Available: true},
		{Name: "compact", Description: "压缩上下文摘要", ExecutionMode: model.SlashExecPromptPrefix, Behavior: model.SlashBehaviorImmediateSend, Source: model.SlashSourceAgentBuiltin, Available: true},
		{Name: "goal", Description: "长时目标模式", ExecutionMode: model.SlashExecPromptPrefix, Behavior: model.SlashBehaviorFillComposer, Source: model.SlashSourceAgentBuiltin, Available: true},
	}
	skillsDir := filepath.Join(r.client.DataDir(), "builtin", "skills")
	if entries, err := os.ReadDir(skillsDir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				cmds = append(cmds, model.SlashCommand{
					Name:          e.Name(),
					Description:   "Skill: " + e.Name(),
					ExecutionMode: model.SlashExecPromptPrefix,
					Behavior:      model.SlashBehaviorFillComposer,
					Source:        model.SlashSourceUserSkill,
					Available:     true,
				})
			}
		}
	}
	return &model.ControlCatalog{
		AgentID:             AgentID,
		SessionID:           nativeID,
		AccountID:           r.env.AccountID,
		Revision:            fmt.Sprintf("%d", time.Now().Unix()),
		ModelScope:          model.ControlScopeReadOnly,
		ModelReadOnlyReason: "由 Antigravity 桌面端统一管理模型与账号",
		SlashCommandScope:   model.ControlScopeSessionLive,
		SlashCommands:       cmds,
	}, nil
}

func (r *Runtime) SetSessionConfig(ctx context.Context, nativeID string, cfg model.SessionConfig) error {
	return model.NewError(model.ErrorCodeUnsupported, "antigravity model/settings are read-only")
}

func (r *Runtime) ExecuteSlashCommand(ctx context.Context, nativeID, cmdName, args string) (string, error) {
	return "", model.NewError(model.ErrorCodeUnsupported, "use prompt submission for /"+cmdName)
}

func (r *Runtime) GetSubagentGraph(ctx context.Context, nativeID string, boardLimit int) (*model.SubagentGraph, error) {
	if !HasSwarmDir(r.client.BrainDir(), nativeID) {
		return nil, nil
	}
	return ParseSwarmFromDir(CanonicalSessionID(nativeID), swarmDirForConv(r.client.BrainDir(), nativeID), boardLimit)
}

func (r *Runtime) RefreshQuota(ctx context.Context) ([]model.QuotaWindow, error) { return nil, nil }
func (r *Runtime) DeleteSession(ctx context.Context, nativeID string) error      { return nil }

func (r *Runtime) ListAutomations(ctx context.Context) ([]model.AutomationJob, error) {
	sidecarsDir := filepath.Join(r.client.DataDir(), "sidecars")
	entries, err := os.ReadDir(sidecarsDir)
	if err != nil {
		return nil, nil
	}
	var out []model.AutomationJob
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		out = append(out, model.AutomationJob{
			ID:          "sidecar:" + e.Name(),
			AgentID:     AgentID,
			Name:        e.Name(),
			Description: "Antigravity Sidecar",
			Kind:        model.AutomationKindDaemon,
			Protected:   strings.EqualFold(e.Name(), "conduit"),
		})
	}
	return out, nil
}

func (r *Runtime) TriggerAutomation(ctx context.Context, automationID string) (string, error) {
	return "", model.NewError(model.ErrorCodeForbidden, "protected automation cannot be triggered remotely")
}

func (r *Runtime) StartLogin(ctx context.Context, req driver.LoginStartReq) (driver.LoginSession, error) {
	return nil, model.NewError(model.ErrorCodeUnsupported, "antigravity account is host-managed")
}
