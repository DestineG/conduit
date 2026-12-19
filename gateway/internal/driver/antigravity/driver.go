package antigravity

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
)

const (
	AgentID                 = "antigravity"
	DefaultApprovalTimeout  = 5 * time.Minute
	PollInterval            = 2 * time.Second
	FullListInterval        = 60 * time.Second
	HotMtimeWindow          = 15 * time.Minute
	SwarmHotMtimeWindow     = 2 * time.Hour
	ModelHydrateMtimeWindow = 7 * 24 * time.Hour
)

type Config struct {
	DataDir         string
	ConfigDir       string
	LSAddress       string
	CSRFToken       string
	AgentAPIBinary  string
	AgyBinary       string
	ApprovalTimeout time.Duration
	HookToken       string
}

type Driver struct {
	cfg      Config
	projects *projectCache

	hookMu           sync.Mutex
	pendingHookWaits map[string]hookWaiter
	activeRuntime    *Runtime
}

func New(cfg Config) *Driver {
	if cfg.ApprovalTimeout <= 0 {
		cfg.ApprovalTimeout = DefaultApprovalTimeout
	}
	client := NewSidecarClientWithConfig(cfg)
	return &Driver{
		cfg:              cfg,
		projects:         newProjectCache(filepath.Join(client.ConfigDir(), "projects")),
		pendingHookWaits: make(map[string]hookWaiter),
	}
}

func (d *Driver) ID() string { return AgentID }

// DefaultAuthorizedRoots returns the per-conversation Antigravity brain directory
// (containing .user_uploaded/ media and artifacts) so VFS thumbnail/preview access
// always works even on migrated or cold-attached sessions (#415).
func (d *Driver) DefaultAuthorizedRoots(nativeID string) []string {
	nativeID = strings.TrimSpace(nativeID)
	if nativeID == "" {
		return nil
	}
	brainDir := NewSidecarClientWithConfig(d.cfg).BrainDir()
	if brainDir == "" {
		return nil
	}
	return []string{filepath.Join(brainDir, nativeID)}
}

func (d *Driver) Probe() EnvProbe {
	return NewSidecarClientWithConfig(d.cfg).Probe()
}

func (d *Driver) Capabilities() model.Capabilities {
	client := NewSidecarClientWithConfig(d.cfg)
	modelScope := model.ControlScopeReadOnly
	if client.agentAPIBin != "" {
		modelScope = model.ControlScopeNextTurn
	}
	return model.Capabilities{
		InteractiveInput:      model.InputCapabilityObserveOnly,
		InteractiveApproval:   model.ApprovalCapabilityHook,
		StreamingGranularity:  model.StreamingGranularityStep,
		StructuredDiff:        true,
		SubagentGraph:         true,
		Artifacts:             true,
		Interrupt:             model.InterruptCapabilityNone,
		Steer:                 client.CanSend(),
		SendMessage:           client.CanSend(),
		CreateSession:         client.HasLS() && client.HasAgentAPI(),
		AttachExistingDesktop: true,
		HistoryPagination:     true,
		MessageQueue:          true,
		FileAccess:            true,
		Automations:           true,
		CanRenameSession:      true,
		CanPinSession:         true,
		CanArchiveSession:     true,
		CanDeleteSession:      true,
		ModelScope:            modelScope,
		SlashCommandScope:     model.ControlScopeNextTurn,
		PermissionScope:       model.ControlScopeReadOnly,
		SupportedAttachments:  []string{"image/png", "image/jpeg", "image/webp", "*/*"},
		AccountSwitchMode:     model.AccountSwitchModeHostManaged,
		TurnLifecycleEvents:   false,
	}
}

func (d *Driver) Info() model.AgentInfo {
	client := NewSidecarClientWithConfig(d.cfg)
	avail := client.CanSend() || client.BrainDirExists()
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
	rt := &Runtime{
		driver:            d,
		env:               env,
		client:            NewSidecarClientWithConfig(d.cfg),
		stopCh:            make(chan struct{}),
		transcriptOffsets: make(map[string]int64),
		seenArtifacts:     make(map[string]bool),
		hotSessions:       make(map[string]bool),
		taskCache:         make(map[string]taskCacheEntry),
		activeTaskConvs:   make(map[string]bool),
		lsStartTimeFn:     QueryLSProcessStartTimeMsForAddr,
	}
	d.hookMu.Lock()
	d.activeRuntime = rt
	d.hookMu.Unlock()
	return rt, nil
}

func (d *Driver) PortHistory(ctx context.Context, req driver.PortHistoryReq) (driver.PortHistoryResult, error) {
	return driver.PortHistoryResult{Attempted: false, Result: "host_managed_unsupported"}, nil
}

func (*Driver) NormalizeSessionID(id string) string { return CanonicalSessionID(id) }

// CanonicalSessionID returns the canonical v2/v4 Antigravity session ID ("agy:<uuid>"),
// stripping any legacy "agy:" or "antigravity:" prefix first (#419 Root Cause A).
func CanonicalSessionID(convID string) string {
	clean := strings.TrimSpace(convID)
	clean = strings.TrimPrefix(clean, "antigravity:")
	clean = strings.TrimPrefix(clean, "agy:")
	return "agy:" + clean
}

type Runtime struct {
	catalog agyCatalog
	driver  *Driver
	env     driver.AccountEnv
	client  *SidecarClient

	listMu            sync.Mutex // serializes background discovery only
	hotMu             sync.Mutex
	observations      sync.Map // canonical SID -> *activityOrder
	tailMu            sync.Mutex
	scan              conversationScan // protected by listMu
	mu                sync.Mutex
	rtCtx             context.Context
	sink              driver.FactSink
	stopCh            chan struct{}
	stopped           bool
	transcriptOffsets map[string]int64
	seenArtifacts     map[string]bool
	hotSessions       map[string]bool
	lastFullList      time.Time
	emptyFullStreak   int
	lastOfflineScan   time.Time // protected by listMu
	lsFailStreak      int       // #459: consecutive LS failure counter (>=2 -> ActivityUnknown)
	taskCache         map[string]taskCacheEntry
	activeTaskConvs   map[string]bool
	activeQuestions   map[string]bool
	questionObserved  map[string]bool
	lsStartTimeMs     int64
	lsStartQueried    bool
	lsStartAddr       string
	lsStartTimeFn     func(lsAddr string) int64
}

// SetHotSessions accepts kernel hot-session hints (attached or open-run native IDs)
// so pollOnce scans them even if transcript mtime > 15m (#404 P0-1).
func (r *Runtime) SetHotSessions(nativeIDs []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	next := make(map[string]bool, len(nativeIDs))
	for _, id := range nativeIDs {
		if id != "" {
			next[id] = true
		}
	}
	r.hotSessions = next
}

func (r *Runtime) AccountID() string { return r.env.AccountID }

func (r *Runtime) Start(ctx context.Context, sink driver.FactSink) error {
	r.mu.Lock()
	if r.rtCtx != nil || r.stopped {
		r.mu.Unlock()
		return nil
	}
	r.rtCtx = ctx
	r.sink = sink
	r.mu.Unlock()
	// #400 #4: Execute initial pollOnce immediately on Start() and poll every 2s (online OR offline).
	go r.pollLoop(ctx)
	return nil
}

func (r *Runtime) Stop() error {
	r.catalog.stop()
	r.mu.Lock()
	if !r.stopped {
		r.stopped = true
		close(r.stopCh)
	}
	r.mu.Unlock()
	return nil
}

func (r *Runtime) pollLoop(ctx context.Context) {
	go r.pollOnce(ctx)
	ticker := time.NewTicker(PollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.stopCh:
			return
		case <-ticker.C:
			go r.pollOnce(ctx)
		}
	}
}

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
		body, err := io.ReadAll(io.LimitReader(r.Body, driver.MaxHookPayloadBytes+1))
		if len(body) > driver.MaxHookPayloadBytes {
			http.Error(w, "hook too large", http.StatusRequestEntityTooLarge)
			return
		}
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
		evName := strings.ToLower(firstNonEmptyStr(payload.EventName, payload.HookEventName, payload.Event, r.Header.Get(driver.HookEventHeader)))
		sid := CanonicalSessionID(convID)
		now := time.Now().UnixMilli()

		// #400 #4: Trigger immediate async pollOnce on lifecycle hook events.
		if strings.Contains(evName, "preinvocation") || strings.Contains(evName, "posttool") ||
			strings.Contains(evName, "sessionstart") || evName == "stop" {
			d.hookMu.Lock()
			rt := d.activeRuntime
			d.hookMu.Unlock()
			if rt != nil {
				go rt.pollOnce(context.Background())
			}
		}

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

		if sink != nil && (strings.Contains(evName, "pretool") || strings.Contains(evName, "before_tool") || strings.Contains(evName, "approval")) {
			apID := ids.NewPrefixed("ap")
			ch := make(chan model.ApprovalDecision, 1)

			budget := d.cfg.ApprovalTimeout
			if ms, err := strconv.ParseInt(r.Header.Get(driver.HookDeadlineHeader), 10, 64); err == nil {
				budget = min(budget, time.Until(time.UnixMilli(ms).Add(-time.Second)))
			}
			if deadline, ok := r.Context().Deadline(); ok {
				budget = min(budget, time.Until(deadline))
			}
			budget = max(budget, 100*time.Millisecond)
			d.hookMu.Lock()
			d.pendingHookWaits[apID] = hookWaiter{ch: ch, ctx: r.Context(), expires: time.Now().Add(budget)}
			d.hookMu.Unlock()
			timer := time.NewTimer(budget)
			defer timer.Stop()
			kind := model.ApprovalKindGenericTool
			if cmdLine != "" {
				kind = model.ApprovalKindShellExec
			} else if filePath != "" {
				kind = model.ApprovalKindFileWrite
			}
			requested := model.FactApprovalRequested{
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
					ExpiresAtMs: now + budget.Milliseconds(),
					AllowedActions: []model.ApprovalAction{
						model.ApprovalActionApproveOnce,
						model.ApprovalActionApproveSession,
						model.ApprovalActionReject,
						model.ApprovalActionDeferToDesktop,
					},
				},
			}
			sink(requested)
			w.Header().Set("Content-Type", "application/json")
			if dec, ok := d.waitDecision(r.Context(), timer, apID, ch); ok {
				decisionStr := "deny"
				if dec.Action == model.ApprovalActionApproveOnce || dec.Action == model.ApprovalActionApproveSession || dec.Action == model.ApprovalActionEditAndApprove {
					decisionStr = "allow"
				} else if dec.Action == model.ApprovalActionDeferToDesktop {
					decisionStr = "ask"
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "decision": decisionStr, "reason": dec.Reason})
				return
			}
			ap := requested.Approval
			ap.State = model.ApprovalStateExpired
			ap.Version++
			sink(model.FactApprovalResolved{FactMeta: model.FactMeta{SID: sid, TsMs: time.Now().UnixMilli()}, Approval: ap})
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "decision": "ask", "reason": "approval expired; deferred to desktop"})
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
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
}

func (r *Runtime) Health(ctx context.Context) (model.AccountState, string, string, string) {
	return model.AccountStateReady, "", "", "桌面端全局账号"
}

func (r *Runtime) CreateSession(ctx context.Context, req driver.CreateSessionReq) (driver.CreateSessionResult, error) {
	if !r.client.HasLS() {
		return driver.CreateSessionResult{}, model.NewError(model.ErrorCodeUnsupported, "未连接 Antigravity 桌面端 LS，暂不支持新建会话")
	}
	if !r.client.HasAgentAPI() {
		return driver.CreateSessionResult{}, model.NewError(model.ErrorCodeUnsupported, "未检测到 Antigravity agentapi，暂不支持新建并发送会话")
	}
	foldedModel := FoldModelSelection(req.InitialConfig.Model)
	if err := r.validateSelection(ctx, req.InitialConfig.Model); err != nil {
		return driver.CreateSessionResult{}, err
	}
	var projectID string
	if strings.HasPrefix(req.WorkspaceID, "agy-project:") {
		projectID = strings.TrimSpace(strings.TrimPrefix(req.WorkspaceID, "agy-project:"))
		if projectID == "" {
			return driver.CreateSessionResult{}, model.NewError(model.ErrorCodeInvalidArgument, "所选项目目录已失效，请重新选择")
		}
	} else if req.WorkspaceRoot != "" {
		var ok bool
		projectID, ok = r.driver.projects.FindByWorkspacePath(req.WorkspaceRoot)
		if !ok {
			return driver.CreateSessionResult{}, model.NewError(model.ErrorCodeInvalidArgument, "无法唯一匹配 Antigravity 项目，请重新选择")
		}
	}
	id, err := r.client.CreateConversation(ctx, req.Title, foldedModel, projectID)
	if err != nil {
		return driver.CreateSessionResult{}, err
	}
	return driver.CreateSessionResult{
		SessionID:     CanonicalSessionID(id),
		NativeID:      id,
		Title:         req.Title,
		WorkspaceRoot: req.WorkspaceRoot,
		Capabilities:  r.driver.Capabilities(),
		Model:         req.InitialConfig.Model,
	}, nil
}

// SendTurn sends a follow-up user message via verified `agentapi send-message --as-user [--model=<folded>]` (#400 #1).
func (r *Runtime) SendTurn(ctx context.Context, req driver.SendTurnReq) (string, error) {
	r.markDispatch(req.NativeID)
	effectivePrompt := FormatPromptWithAttachments(req.Text, req.Attachments)
	foldedModel := FoldModelSelection(req.Config.Model)
	if err := r.validateSelection(ctx, req.Config.Model); err != nil {
		return "", err
	}
	if err := r.client.SendMessageAsUser(ctx, req.NativeID, effectivePrompt, foldedModel); err != nil {
		return "", err
	}
	// #432 P0-2: Immediately trigger async pollOnce after successful send instead of waiting 2s.
	r.mu.Lock()
	pollCtx := r.rtCtx
	r.mu.Unlock()
	if pollCtx == nil {
		pollCtx = context.Background()
	}
	go r.pollOnce(pollCtx)
	return req.TurnID, nil
}

// SteerTurn injects a follow-up user message while a conversation is running via Antigravity's
// native user-queued message path (`agentapi send-message --as-user`; #534/#535).
func (r *Runtime) SteerTurn(ctx context.Context, req driver.SteerTurnReq) error {
	if !r.client.CanSend() {
		return model.NewError(model.ErrorCodeUnsupported, "Antigravity 当前为只读模式，无法发送消息")
	}
	effectivePrompt := FormatPromptWithAttachments(req.Text, req.Attachments)
	foldedModel := FoldModelSelection(req.Config.Model)
	if err := r.validateSelection(ctx, req.Config.Model); err != nil {
		return err
	}
	if err := r.client.SendMessageAsUser(ctx, req.NativeID, effectivePrompt, foldedModel); err != nil {
		return err
	}
	r.mu.Lock()
	pollCtx := r.rtCtx
	r.mu.Unlock()
	if pollCtx == nil {
		pollCtx = context.Background()
	}
	go r.pollOnce(pollCtx)
	return nil
}

func (r *Runtime) CancelTurn(ctx context.Context, nativeID, nativeTurnID string) error {
	return model.NewError(model.ErrorCodeUnsupported, "Antigravity 暂不支持远程停止运行中的对话")
}

func (r *Runtime) DecideApproval(ctx context.Context, approvalID string, decision model.ApprovalDecision) error {
	d := r.driver
	d.hookMu.Lock()
	defer d.hookMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	waiter, ok := d.pendingHookWaits[approvalID]
	if !ok || waiter.ctx.Err() != nil || !time.Now().Before(waiter.expires) {
		return model.NewError(model.ErrorCodeConflict, "approval expired or already resolved")
	}
	delete(d.pendingHookWaits, approvalID)
	waiter.ch <- decision
	return nil
}

// UpdateSessionAnnotations implements driver.SessionAnnotator to sync pin/star/archive/title back to desktop LS (#400 #1).
func (r *Runtime) UpdateSessionAnnotations(ctx context.Context, nativeID string, title *string, pinned, starred, archived *bool) error {
	if !r.client.HasLS() || nativeID == "" {
		return nil
	}
	ann := map[string]any{}
	if title != nil {
		ann["title"] = *title
	}
	if pinned != nil {
		ann["pinned"] = *pinned
	}
	if starred != nil {
		ann["starred"] = *starred
	}
	if archived != nil {
		ann["archived"] = *archived
	}
	if len(ann) == 0 {
		return nil
	}
	_, err := r.client.UpdateConversation(ctx, nativeID, ann)
	return err
}

func (r *Runtime) FetchHistoryPage(ctx context.Context, req driver.HistoryPageReq) (driver.HistoryPageResult, error) {
	items, hasMore, next := ReadTranscriptPage(r.client.BrainDir(), req.NativeID, req.BeforeCursor, req.Limit)
	return driver.HistoryPageResult{
		Items:      items,
		HasMore:    hasMore,
		NextCursor: next,
	}, nil
}

// ScanReferencedFiles implements driver.ReferencedFileScanner for lazy cross-root single-file VFS authorization (#557).
func (r *Runtime) ScanReferencedFiles(ctx context.Context, nativeID string, lastMtimeNs int64) ([]string, int64, bool) {
	if ctx.Err() != nil {
		return nil, lastMtimeNs, false
	}
	return ScanTranscriptReferencedFiles(r.client.BrainDir(), nativeID, lastMtimeNs)
}

func (r *Runtime) GetControlCatalog(ctx context.Context, nativeID, workspaceRoot string) (*model.ControlCatalog, error) {
	modelScope := model.ControlScopeReadOnly
	readOnlyReason := antigravityReadOnlyHint
	if r.client.agentAPIBin != "" {
		modelScope = model.ControlScopeNextTurn
		readOnlyReason = ""
	}
	var ctxUsage *model.ContextUsage
	if nativeID != "" {
		ctxUsage, _ = ComputeSessionContextUsage(TranscriptPath(r.client.BrainDir(), nativeID))
	}
	models, verified := r.catalogSnapshot(ctx, "")
	if !verified || len(models) == 0 {
		modelScope = model.ControlScopeReadOnly
		readOnlyReason = unavailableModels
	}
	return &model.ControlCatalog{
		AgentID:             AgentID,
		SessionID:           nativeID,
		AccountID:           r.env.AccountID,
		Revision:            fmt.Sprintf("%d", time.Now().Unix()),
		ModelScope:          modelScope,
		ModelReadOnlyReason: readOnlyReason,
		Models:              models,
		SlashCommandScope:   model.ControlScopeNextTurn,
		SlashCommands:       DiscoverSlashCommands(workspaceRoot, r.client.ConfigDir(), r.client.DataDir()),
		Settings:            antigravityReadOnlySettings(),
		ContextUsage:        ctxUsage,
	}, nil
}

func (r *Runtime) SetSessionConfig(ctx context.Context, nativeID string, cfg model.SessionConfig) error {
	if r.client.agentAPIBin == "" {
		return model.NewError(model.ErrorCodeUnsupported, antigravityReadOnlyHint)
	}
	return r.validateSelection(ctx, cfg.Model)
}

func (r *Runtime) ExecuteSlashCommand(ctx context.Context, nativeID, cmdName, args string) (string, error) {
	cmd := strings.TrimPrefix(strings.TrimSpace(cmdName), "/")
	prompt := "/" + cmd
	if strings.TrimSpace(args) != "" {
		prompt += " " + strings.TrimSpace(args)
	}
	if err := r.client.SendMessageAsUser(ctx, nativeID, prompt, ""); err != nil {
		return "", err
	}
	return fmt.Sprintf("已发送 /%s", cmd), nil
}

func (r *Runtime) GetSubagentGraph(ctx context.Context, nativeID string, boardLimit int) (*model.SubagentGraph, error) {
	if !HasSwarmDir(r.client.BrainDir(), nativeID) {
		return nil, nil
	}
	return ParseSwarmFromDir(CanonicalSessionID(nativeID), swarmDirForConv(r.client.BrainDir(), nativeID), boardLimit)
}

func (r *Runtime) DeleteSession(ctx context.Context, nativeID string) error {
	if !r.client.HasLS() || nativeID == "" {
		return nil
	}
	return r.client.DeleteConversation(ctx, nativeID)
}

// ListAutomations scans filepath.Join(configDir, "sidecars") (#400 #2).
func (r *Runtime) ListAutomations(ctx context.Context) ([]model.AutomationJob, error) {
	sidecarsDir := filepath.Join(r.client.ConfigDir(), "sidecars")
	entries, err := os.ReadDir(sidecarsDir)
	if err != nil {
		return nil, nil
	}
	var out []model.AutomationJob
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		desc := "Antigravity Sidecar"
		restartPolicy := ""
		if raw, err := os.ReadFile(filepath.Join(sidecarsDir, name, "sidecar.json")); err == nil {
			var doc struct {
				Name          string `json:"name"`
				Description   string `json:"description"`
				RestartPolicy string `json:"restartPolicy"`
			}
			if json.Unmarshal(raw, &doc) == nil {
				if doc.Name != "" {
					name = doc.Name
				}
				if doc.Description != "" {
					desc = doc.Description
				}
				restartPolicy = doc.RestartPolicy
			}
		}
		out = append(out, model.AutomationJob{
			ID:            "sidecar:" + e.Name(),
			AgentID:       AgentID,
			Name:          name,
			Description:   desc,
			Kind:          model.AutomationKindDaemon,
			RestartPolicy: restartPolicy,
			Protected:     strings.EqualFold(e.Name(), "conduit"),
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
