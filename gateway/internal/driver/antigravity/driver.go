package antigravity

import (
	"context"
	"encoding/json"
	"errors"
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
	pendingHookWaits map[string]chan model.ApprovalDecision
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
		pendingHookWaits: make(map[string]chan model.ApprovalDecision),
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
		InteractiveApproval:   model.ApprovalCapabilityHook,
		StreamingGranularity:  model.StreamingGranularityStep,
		StructuredDiff:        true,
		SubagentGraph:         true,
		Artifacts:             true,
		Interrupt:             model.InterruptCapabilityNone,
		Steer:                 client.CanSend(),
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

func (d *Driver) ColdDiscover(ctx context.Context, env driver.AccountEnv) ([]model.FactSessionDiscovered, error) {
	client := NewSidecarClientWithConfig(d.cfg)
	convs, _, fromLS, err := client.ListConversationsWithStatus(ctx)
	if err != nil && len(convs) == 0 {
		convs = client.scanBrainDirFallback()
		fromLS = false
	}
	return d.convsToFacts(env.AccountID, convs, fromLS), nil
}

func (d *Driver) PortHistory(ctx context.Context, req driver.PortHistoryReq) (driver.PortHistoryResult, error) {
	return driver.PortHistoryResult{Attempted: false, Result: "host_managed_unsupported"}, nil
}

func (d *Driver) BackfillUsage(ctx context.Context, env driver.AccountEnv, sinceMs int64) []model.UsageLedgerEntry {
	brainDir := NewSidecarClientWithConfig(d.cfg).BrainDir()
	entries, err := os.ReadDir(brainDir)
	if err != nil {
		return nil
	}
	var out []model.UsageLedgerEntry
	// #432 P1-5: Build worker -> parent map from Swarm members.json so worker usage rolls up to root session.
	workerToParent := make(map[string]string)
	for _, e := range entries {
		if !e.IsDir() || !isUUIDLike(e.Name()) || !HasSwarmDir(brainDir, e.Name()) {
			continue
		}
		if g, err := ParseSwarmFromDir(CanonicalSessionID(e.Name()), swarmDirForConv(brainDir, e.Name()), 0); err == nil {
			for _, node := range g.Nodes {
				wID := strings.TrimPrefix(strings.TrimPrefix(node.SessionID, "agy:"), AgentID+":")
				if wID != "" && wID != e.Name() {
					workerToParent[wID] = e.Name()
				}
			}
		}
	}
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
		targetConvID := e.Name()
		if pID, ok := workerToParent[e.Name()]; ok {
			targetConvID = pID
		}
		sid := CanonicalSessionID(targetConvID)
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
				ModelGroup:      u.ModelGroup,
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
				_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "decision": decisionStr, "reason": dec.Reason})
			case <-time.After(d.cfg.ApprovalTimeout):
				_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "decision": "ask", "reason": "approval timed out; deferred to desktop"})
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

func (d *Driver) convsToFacts(accountID string, convs []Conversation, fromLS bool) []model.FactSessionDiscovered {
	now := time.Now().UnixMilli()
	caps := d.Capabilities()
	brainDir := NewSidecarClientWithConfig(d.cfg).BrainDir()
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
		parentNat := strings.TrimSpace(c.Metadata.ParentConversationID)
		if strings.EqualFold(parentNat, "swarm") {
			// #459: Treat LS parent="swarm" as parentless; real parent is bound via members.json T3 topology.
			parentNat = ""
		}
		kind := model.SessionKindUser
		if c.FallbackKind != model.SessionKindUnspecified {
			kind = c.FallbackKind
		} else if parentNat != "" {
			kind = model.SessionKindSubagent
		} else if strings.HasPrefix(title, "@[Quote]") {
			kind = model.SessionKindBranch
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
		tPath := TranscriptPath(brainDir, c.ID)
		hasOlder := false
		var activeModel *model.ModelSelection
		if tInfo, err := os.Stat(tPath); err == nil {
			hasOlder = true
			// #400 #2, #405 P0-5: Hydrate initial ActiveConfig.Model only for recent non-archived sessions
			// to avoid synchronously reading 512 KiB across 1,000 cold/archived transcripts!
			if !c.Annotations.Archived && time.Since(tInfo.ModTime()) <= ModelHydrateMtimeWindow {
				_, activeModel = ComputeSessionContextUsage(tPath)
			}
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
			ParentNativeID:       parentNat,
			Model:                activeModel,
			Capabilities:         &caps,
			CreatedAtMs:          createdMs,
			UpdatedAtMs:          updatedMs,
			HasOlderHistory:      hasOlder,
			Pinned:               c.Annotations.Pinned,
			Starred:              c.Annotations.Starred,
			Archived:             c.Annotations.Archived,
			TitleAuthoritative:   fromLS,
		})
	}
	return out
}

// CanonicalSessionID returns the canonical v2/v4 Antigravity session ID ("agy:<uuid>"),
// stripping any legacy "agy:" or "antigravity:" prefix first (#419 Root Cause A).
func CanonicalSessionID(convID string) string {
	clean := strings.TrimSpace(convID)
	clean = strings.TrimPrefix(clean, "antigravity:")
	clean = strings.TrimPrefix(clean, "agy:")
	return "agy:" + clean
}

type Runtime struct {
	driver *Driver
	env    driver.AccountEnv
	client *SidecarClient

	pollMu            sync.Mutex // #405 P0-5: non-reentrant pollOnce guard
	mu                sync.Mutex
	rtCtx             context.Context
	sink              driver.FactSink
	stopCh            chan struct{}
	stopped           bool
	transcriptOffsets map[string]int64
	seenArtifacts     map[string]bool
	hotSessions       map[string]bool
	lastFullList      time.Time
	lsFailStreak      int // #459: consecutive LS failure counter (>=2 -> ActivityUnknown)
	taskCache         map[string]taskCacheEntry
	activeTaskConvs   map[string]bool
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
	r.rtCtx = ctx
	r.sink = sink
	r.mu.Unlock()
	// #400 #4: Execute initial pollOnce immediately on Start() and poll every 2s (online OR offline).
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
	r.pollOnce(ctx)
	ticker := time.NewTicker(PollInterval)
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

// pollOnce implements stateless T1 LS RunState polling + T3 Swarm topology discovery (#459):
// 1. Sole T1 running truth: Language Server Conversation.State.RunState (main + children + swarm workers).
// 2. members.json is T3 topology ONLY (skipping coordinator & killed); never used as running truth.
// 3. GENERIC(RUNNING) transcript scraping is completely removed.
// 4. Consecutive LS failures >= 2 emit account-level ActivityUnknown (freezes dequeue, no false completed).
func (r *Runtime) pollOnce(ctx context.Context) {
	if !r.pollMu.TryLock() {
		return
	}
	defer r.pollMu.Unlock()

	r.mu.Lock()
	sink := r.sink
	needFull := r.lastFullList.IsZero() || time.Since(r.lastFullList) >= FullListInterval
	r.mu.Unlock()
	if sink == nil {
		return
	}

	nowTime := time.Now()
	now := nowTime.UnixMilli()
	brainDir := r.client.BrainDir()

	if !r.client.HasLS() {
		// Offline fallback: ONLY cold-discover sessions on initial/full poll; NEVER emit Busy/Idle!
		if needFull {
			convs := r.client.scanBrainDirFallback()
			for _, f := range r.driver.convsToFacts(r.env.AccountID, convs, false) {
				sink(f)
			}
			r.mu.Lock()
			r.lastFullList = nowTime
			r.mu.Unlock()
		}
		return
	}

	listCtx, listCancel := context.WithTimeout(ctx, 4*time.Second)
	var convs []Conversation
	var complete, fromLS bool
	var err error
	if needFull {
		convs, complete, fromLS, err = r.client.ListConversationsWithStatus(listCtx)
	} else {
		convs, _, err = r.client.ListConversationsPage(listCtx, 100, "", false)
		fromLS = err == nil
	}
	listCancel()

	if err != nil || !fromLS {
		r.mu.Lock()
		r.lsFailStreak++
		streak := r.lsFailStreak
		r.mu.Unlock()
		if streak >= 2 {
			sink(model.FactActivityObserved{
				FactMeta:      model.FactMeta{TsMs: now},
				AgentID:       AgentID,
				AccountID:     r.env.AccountID,
				SourceQuality: model.ActivityQualitySnapshot,
				State:         model.ActivityUnknown,
				Reason:        "桌面端未连接",
			})
		}
		return
	}

	r.mu.Lock()
	prevFailStreak := r.lsFailStreak
	wasDown := prevFailStreak >= 2
	r.lsFailStreak = 0
	if needFull {
		r.lastFullList = nowTime
	}
	hotHintCopy := make([]string, 0, len(r.hotSessions))
	for id := range r.hotSessions {
		hotHintCopy = append(hotHintCopy, id)
	}
	activeTaskCopy := make([]string, 0, len(r.activeTaskConvs))
	for id := range r.activeTaskConvs {
		activeTaskCopy = append(activeTaskCopy, id)
	}
	r.mu.Unlock()

	lsStartMs := r.getLSStartTimeMs(wasDown || prevFailStreak > 0 || needFull)

	// #466 P0(c): On first successful poll after LS outage, emit account-level ActivityHealthy
	// to clear DriverUnhealthy for idle off-page sessions without touching FGUnknown slots.
	if wasDown {
		sink(model.FactActivityObserved{
			FactMeta:      model.FactMeta{TsMs: now},
			AgentID:       AgentID,
			AccountID:     r.env.AccountID,
			SourceQuality: model.ActivityQualitySnapshot,
			State:         model.ActivityHealthy,
		})
	}

	// Emit FactSessionDiscovered + FactTopLevelSnapshot on full poll (initial + 60s).
	if needFull && len(convs) > 0 {
		for _, f := range r.driver.convsToFacts(r.env.AccountID, convs, true) {
			sink(f)
		}
		if complete {
			topIDs := make([]string, 0, len(convs))
			for _, c := range convs {
				pNat := strings.TrimSpace(c.Metadata.ParentConversationID)
				if c.ID != "" && (pNat == "" || strings.EqualFold(pNat, "swarm")) {
					topIDs = append(topIDs, c.ID)
				}
			}
			sink(model.FactTopLevelSnapshot{
				FactMeta:          model.FactMeta{TsMs: now},
				AgentID:           AgentID,
				AccountID:         r.env.AccountID,
				TopLevelNativeIDs: topIDs,
			})
		}
	}

	// Build convID -> RunState map from LS response so workers already in page 1 need ZERO extra RPCs!
	convStateMap := make(map[string]string, len(convs))
	for _, c := range convs {
		if c.ID != "" {
			convStateMap[c.ID] = strings.ToUpper(strings.TrimSpace(c.State.RunState))
		}
	}

	var observedMu sync.Mutex
	observedIDs := make(map[string]bool, len(convs))
	emitLSActivity := func(convID, rs string) {
		observedMu.Lock()
		observedIDs[convID] = true
		observedMu.Unlock()
		st := model.ActivityIdle
		reason := ""
		if rs == "RUNNING" || rs == "RUN_STATE_RUNNING" {
			st = model.ActivityBusy
			reason = "桌面端运行中"
		}
		sink(model.FactActivityObserved{
			FactMeta:      model.FactMeta{SID: CanonicalSessionID(convID), TsMs: now},
			AgentID:       AgentID,
			AccountID:     r.env.AccountID,
			SourceQuality: model.ActivityQualitySnapshot,
			State:         st,
			Reason:        reason,
		})
	}

	hotChildQuerySet := make(map[string]bool)
	var hotChildQueryIDs []string
	coldFullChildCount := 0
	missingWorkerIDs := make(map[string]bool)
	var taskScanMu sync.Mutex
	taskScanTargets := make(map[string]string, len(hotHintCopy)+len(activeTaskCopy)+16)
	killedWorkerIDs := make(map[string]bool)
	addTaskTarget := func(convID, ownerTitle string) {
		if convID == "" {
			return
		}
		taskScanMu.Lock()
		if prev, ok := taskScanTargets[convID]; !ok || (prev == "" && ownerTitle != "") {
			taskScanTargets[convID] = ownerTitle
		}
		taskScanMu.Unlock()
	}
	for _, id := range hotHintCopy {
		addTaskTarget(id, "")
	}
	for _, id := range activeTaskCopy {
		addTaskTarget(id, "")
	}

	for _, c := range convs {
		if c.ID == "" {
			continue
		}
		sid := CanonicalSessionID(c.ID)
		rs := convStateMap[c.ID]
		isRunning := rs == "RUNNING" || rs == "RUN_STATE_RUNNING"

		// Pure stateless T1 level-triggered activity observation for every conversation in list!
		emitLSActivity(c.ID, rs)

		pNat := strings.TrimSpace(c.Metadata.ParentConversationID)
		isTopLevel := pNat == "" || strings.EqualFold(pNat, "swarm")
		cTitle := firstNonEmptyStr(c.Annotations.Title, c.State.Summary, c.ID)

		if !r.isHotConv(brainDir, c.ID, isRunning, nowTime) {
			// #466 P1-4 + #476 (c) + #563: On initial/60s full poll, cover non-archived sessions
			// updated within 72h (aligned with hardCap) plus their non-killed swarm workers & children
			// for deterministic task scanning so silent 12h+ commands survive gateway restarts!
			if needFull && !c.Annotations.Archived && isConvWithinWindow(c, brainDir, nowTime, 72*time.Hour) {
				addTaskTarget(c.ID, cTitle)
				if isTopLevel {
					if HasSwarmDir(brainDir, c.ID) {
						if g, err := ParseSwarmFromDir(sid, swarmDirForConv(brainDir, c.ID), 0); err == nil {
							for _, node := range g.Nodes {
								if node.IsCoordinator {
									continue
								}
								workerConvID := strings.TrimPrefix(strings.TrimPrefix(node.SessionID, "agy:"), AgentID+":")
								if workerConvID == "" || workerConvID == c.ID {
									continue
								}
								if node.Status == model.SubagentStatusKilled {
									killedWorkerIDs[workerConvID] = true
									continue
								}
								wTitle := firstNonEmptyStr(node.Name, workerConvID)
								sink(model.FactSessionDiscovered{
									FactMeta:       model.FactMeta{SID: CanonicalSessionID(workerConvID), TsMs: now},
									AgentID:        AgentID,
									AccountID:      r.env.AccountID,
									NativeID:       workerConvID,
									Title:          wTitle,
									Origin:         model.SessionOriginAttached,
									Kind:           model.SessionKindSubagent,
									ParentNativeID: c.ID,
									ParentTitle:    c.Annotations.Title,
									CreatedAtMs:    0,
									UpdatedAtMs:    0,
								})
								addTaskTarget(workerConvID, wTitle)
							}
						}
					}
					if coldFullChildCount < 20 && !hotChildQuerySet[c.ID] {
						hotChildQuerySet[c.ID] = true
						hotChildQueryIDs = append(hotChildQueryIDs, c.ID)
						coldFullChildCount++
					}
				}
			}
			continue
		}

		addTaskTarget(c.ID, cTitle)
		if isTopLevel && !c.Annotations.Archived && !hotChildQuerySet[c.ID] {
			hotChildQuerySet[c.ID] = true
			hotChildQueryIDs = append(hotChildQueryIDs, c.ID)
		}

		// T3 topology ONLY from members.json: skip coordinator & killed; bind worker -> parent idempotently;
		// query LS GetConversation ONLY for workers missing from page 1 convStateMap!
		if HasSwarmDir(brainDir, c.ID) {
			if g, err := ParseSwarmFromDir(sid, swarmDirForConv(brainDir, c.ID), 0); err == nil {
				for _, node := range g.Nodes {
					if node.IsCoordinator {
						continue
					}
					workerConvID := strings.TrimPrefix(strings.TrimPrefix(node.SessionID, "agy:"), AgentID+":")
					if workerConvID == "" || workerConvID == c.ID {
						continue
					}
					if node.Status == model.SubagentStatusKilled {
						killedWorkerIDs[workerConvID] = true
						continue
					}
					wTitle := firstNonEmptyStr(node.Name, workerConvID)
					sink(model.FactSessionDiscovered{
						FactMeta:       model.FactMeta{SID: CanonicalSessionID(workerConvID), TsMs: now},
						AgentID:        AgentID,
						AccountID:      r.env.AccountID,
						NativeID:       workerConvID,
						Title:          wTitle,
						Origin:         model.SessionOriginAttached,
						Kind:           model.SessionKindSubagent,
						ParentNativeID: c.ID,
						ParentTitle:    c.Annotations.Title,
						CreatedAtMs:    0,
						UpdatedAtMs:    0,
					})
					addTaskTarget(workerConvID, wTitle)
					if wRS, inMap := convStateMap[workerConvID]; inMap {
						emitLSActivity(workerConvID, wRS)
					} else {
						missingWorkerIDs[workerConvID] = true
					}
				}
			}
		}

		r.tailConvTranscriptAndArtifacts(sink, c.ID, sid, now)
	}

	// Bounded concurrent LS queries (cap 4, 1500ms timeout) for hot top-level children + missing swarm workers.
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for _, parentID := range hotChildQueryIDs {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(pid string) {
			defer wg.Done()
			defer func() { <-sem }()
			cCtx, cCancel := context.WithTimeout(ctx, 1500*time.Millisecond)
			children, cErr := r.client.ListChildConversations(cCtx, pid)
			cCancel()
			if cErr != nil {
				return
			}
			for _, child := range children {
				if child.ID == "" || child.ID == pid {
					continue
				}
				childTitle := firstNonEmptyStr(child.Annotations.Title, child.State.Summary, child.ID)
				childCreated := parseRFC3339Ms(child.Metadata.CreateTime)
				childUpdated := parseRFC3339Ms(child.State.UpdateTime)
				sink(model.FactSessionDiscovered{
					FactMeta:       model.FactMeta{SID: CanonicalSessionID(child.ID), TsMs: now},
					AgentID:        AgentID,
					AccountID:      r.env.AccountID,
					NativeID:       child.ID,
					Title:          childTitle,
					Origin:         model.SessionOriginAttached,
					Kind:           model.SessionKindSubagent,
					ParentNativeID: pid,
					Pinned:         child.Annotations.Pinned,
					Starred:        child.Annotations.Starred,
					Archived:       child.Annotations.Archived,
					CreatedAtMs:    childCreated,
					UpdatedAtMs:    childUpdated,
				})
				addTaskTarget(child.ID, childTitle)
				emitLSActivity(child.ID, strings.ToUpper(strings.TrimSpace(child.State.RunState)))
			}
		}(parentID)
	}
	for wID := range missingWorkerIDs {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(wid string) {
			defer wg.Done()
			defer func() { <-sem }()
			wCtx, wCancel := context.WithTimeout(ctx, 1500*time.Millisecond)
			conv, wErr := r.client.GetConversation(wCtx, wid)
			wCancel()
			if wErr != nil || conv == nil {
				if errors.Is(wErr, ErrConversationNotFound) {
					emitLSActivity(wid, "RUN_STATE_IDLE")
				}
				return
			}
			emitLSActivity(wid, strings.ToUpper(strings.TrimSpace(conv.State.RunState)))
		}(wID)
	}
	wg.Wait()

	// #466 P0(b) Coverage Invariant: Every nativeID in kernel's hotSessions that did NOT receive
	// an observation via list/children/workers in this poll MUST be queried directly via GetConversation
	// (cap 4, 1.5s timeout) so no subagent or off-page session can ever stall in FGUnknown or Busy!
	var uncovered []string
	observedMu.Lock()
	for _, id := range hotHintCopy {
		if !observedIDs[id] {
			uncovered = append(uncovered, id)
		}
	}
	observedMu.Unlock()
	if len(uncovered) > 0 {
		var wg2 sync.WaitGroup
		for _, uid := range uncovered {
			if ctx.Err() != nil {
				break
			}
			wg2.Add(1)
			sem <- struct{}{}
			go func(id string) {
				defer wg2.Done()
				defer func() { <-sem }()
				qCtx, qCancel := context.WithTimeout(ctx, 1500*time.Millisecond)
				conv, qErr := r.client.GetConversation(qCtx, id)
				qCancel()
				if qErr != nil || conv == nil {
					if errors.Is(qErr, ErrConversationNotFound) {
						emitLSActivity(id, "RUN_STATE_IDLE")
						sink(model.FactSessionDeleted{
							FactMeta: model.FactMeta{SID: CanonicalSessionID(id), TsMs: now},
						})
					}
					return
				}
				emitLSActivity(id, strings.ToUpper(strings.TrimSpace(conv.State.RunState)))
			}(uid)
		}
		wg2.Wait()
	}

	// #476/#478: Deterministic non-daemon background task scan (stat-cached, 0 disk IO when unchanged).
	// Rule 5: Killed workers immediately clear any previously reported tasks.
	for kwID := range killedWorkerIDs {
		r.clearActiveTasksIfPresent(sink, kwID, now)
	}
	taskScanMu.Lock()
	scanSnapshot := make(map[string]string, len(taskScanTargets))
	for cid, title := range taskScanTargets {
		if !killedWorkerIDs[cid] {
			scanSnapshot[cid] = title
		}
	}
	taskScanMu.Unlock()
	for cid, ownerTitle := range scanSnapshot {
		r.scanAndEmitTasks(sink, brainDir, cid, ownerTitle, lsStartMs, now)
	}
}

func (r *Runtime) getLSStartTimeMs(forceRefresh bool) int64 {
	addr := r.client.lsAddr
	r.mu.Lock()
	if !forceRefresh && r.lsStartQueried && r.lsStartAddr == addr {
		val := r.lsStartTimeMs
		r.mu.Unlock()
		return val
	}
	fn := r.lsStartTimeFn
	r.mu.Unlock()

	var ts int64
	if fn != nil {
		ts = fn(addr)
	}
	r.mu.Lock()
	// #563: If LS HTTP RPC succeeded and addr is unchanged, preserve existing valid lsStartTimeMs
	// on transient Win32 0 return so silent long commands are never downgraded to 2h TTL.
	if ts == 0 && r.lsStartQueried && r.lsStartAddr == addr && r.lsStartTimeMs > 0 {
		ts = r.lsStartTimeMs
	} else {
		r.lsStartTimeMs = ts
	}
	r.lsStartQueried = true
	r.lsStartAddr = addr
	r.mu.Unlock()
	return ts
}

func (r *Runtime) clearActiveTasksIfPresent(sink driver.FactSink, convID string, nowMs int64) {
	r.mu.Lock()
	wasActive := r.activeTaskConvs[convID]
	if wasActive {
		delete(r.activeTaskConvs, convID)
	}
	r.mu.Unlock()
	if wasActive {
		sink(model.FactTasksObserved{
			FactMeta:  model.FactMeta{SID: CanonicalSessionID(convID), TsMs: nowMs},
			AgentID:   AgentID,
			AccountID: r.env.AccountID,
			Tasks:     nil,
		})
	}
}

func (r *Runtime) scanAndEmitTasks(sink driver.FactSink, brainDir, convID, ownerTitle string, lsStartMs, nowMs int64) {
	tPath := TranscriptPath(brainDir, convID)
	tasks := r.scanLiveTasksCached(tPath, ownerTitle, lsStartMs, nowMs)
	if len(tasks) > 0 {
		r.mu.Lock()
		r.activeTaskConvs[convID] = true
		r.mu.Unlock()
		sink(model.FactTasksObserved{
			FactMeta:  model.FactMeta{SID: CanonicalSessionID(convID), TsMs: nowMs},
			AgentID:   AgentID,
			AccountID: r.env.AccountID,
			Tasks:     tasks,
		})
		return
	}
	r.clearActiveTasksIfPresent(sink, convID, nowMs)
}

func (r *Runtime) scanLiveTasksCached(tPath, ownerTitle string, lsStartMs, nowMs int64) []model.LiveTask {
	info, err := os.Stat(tPath)
	if err != nil || info.IsDir() || info.Size() == 0 {
		return nil
	}
	size := info.Size()
	mtimeNs := info.ModTime().UnixNano()

	r.mu.Lock()
	cached, ok := r.taskCache[tPath]
	r.mu.Unlock()

	var entries []cachedLiveTask
	cacheMiss := !(ok && cached.fileSize == size && cached.mtimeNs == mtimeNs && cached.lsStartMs == lsStartMs)
	if cacheMiss {
		// Parse without nowMs deadline pruning so the cache stays pure until file or LS epoch changes.
		entries = scanLiveBackgroundTasksDetailed(tPath, ownerTitle, lsStartMs)
	} else {
		entries = append([]cachedLiveTask(nil), cached.tasks...)
	}

	cacheDirty := cacheMiss
	var out []model.LiveTask
	if len(entries) > 0 {
		out = make([]model.LiveTask, 0, len(entries))
		for i := range entries {
			e := &entries[i]
			t := e.task
			if t.Kind == model.TaskKindCommand {
				lastAct := t.CreatedAtMs
				if e.lastHeartbeatMs > lastAct {
					lastAct = e.lastHeartbeatMs
				}
				if e.lastLogMtimeMs > lastAct {
					lastAct = e.lastLogMtimeMs
				}
				curDeadline := computeCommandDeadlineMs(t.CreatedAtMs, lastAct, lsStartMs, nowMs)

				// Zero stat IO for non-command tasks; for active commands, throttle stat to 60s
				// EXCEPT when crossing curDeadline without having checked at/after curDeadline yet.
				needStat := e.lastLogStatMs == 0 ||
					(nowMs > 0 && nowMs-e.lastLogStatMs >= taskCommandLogStatThrottle) ||
					(nowMs > 0 && curDeadline > 0 && nowMs >= curDeadline && e.lastLogStatMs < curDeadline)
				if needStat {
					logMtime := statTaskLogMtimeMs(tPath, t.TaskID)
					if logMtime > e.lastLogMtimeMs {
						e.lastLogMtimeMs = logMtime
					}
					if nowMs > 0 {
						e.lastLogStatMs = nowMs
					} else {
						e.lastLogStatMs = 1
					}
					cacheDirty = true
					if e.lastLogMtimeMs > lastAct {
						lastAct = e.lastLogMtimeMs
					}
					curDeadline = computeCommandDeadlineMs(t.CreatedAtMs, lastAct, lsStartMs, nowMs)
				}
				t.DeadlineAtMs = curDeadline
				e.task.DeadlineAtMs = curDeadline
			}
			if nowMs > 0 && t.DeadlineAtMs > 0 && nowMs >= t.DeadlineAtMs {
				continue
			}
			if t.OwnerTitle == "" && ownerTitle != "" {
				t.OwnerTitle = ownerTitle
			}
			out = append(out, t)
		}
	}

	if cacheDirty {
		r.mu.Lock()
		r.taskCache[tPath] = taskCacheEntry{
			fileSize:  size,
			mtimeNs:   mtimeNs,
			lsStartMs: lsStartMs,
			tasks:     entries,
		}
		r.mu.Unlock()
	}
	return out
}

func isConvWithinWindow(c Conversation, brainDir string, now time.Time, window time.Duration) bool {
	if t, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(c.State.UpdateTime)); err == nil {
		if now.Sub(t) <= window {
			return true
		}
	}
	if tInfo, err := os.Stat(TranscriptPath(brainDir, c.ID)); err == nil && now.Sub(tInfo.ModTime()) <= window {
		return true
	}
	swarmDir := swarmDirForConv(brainDir, c.ID)
	if sInfo, err := os.Stat(filepath.Join(swarmDir, "members.json")); err == nil && now.Sub(sInfo.ModTime()) <= window {
		return true
	}
	if bInfo, err := os.Stat(filepath.Join(swarmDir, "board.jsonl")); err == nil && now.Sub(bInfo.ModTime()) <= window {
		return true
	}
	return false
}

func (r *Runtime) isHotConv(brainDir, convID string, isRunning bool, now time.Time) bool {
	if isRunning {
		return true
	}
	r.mu.Lock()
	hot := r.hotSessions[convID]
	r.mu.Unlock()
	if hot {
		return true
	}
	if sInfo, err := os.Stat(filepath.Join(swarmDirForConv(brainDir, convID), "members.json")); err == nil && !sInfo.IsDir() {
		if now.Sub(sInfo.ModTime()) <= SwarmHotMtimeWindow {
			return true
		}
	}
	info, err := os.Stat(TranscriptPath(brainDir, convID))
	if err != nil {
		return false
	}
	return now.Sub(info.ModTime()) <= HotMtimeWindow
}

func (r *Runtime) tailConvTranscriptAndArtifacts(sink driver.FactSink, convID, sid string, now int64) {
	tPath := TranscriptPath(r.client.BrainDir(), convID)
	r.mu.Lock()
	off, initialized := r.transcriptOffsets[convID]
	r.mu.Unlock()
	if !initialized {
		var initOff int64
		if info, err := os.Stat(tPath); err == nil {
			initOff = info.Size()
		}
		r.mu.Lock()
		r.transcriptOffsets[convID] = initOff
		r.mu.Unlock()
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
			// #476 #4 + #477 #3: On initial tail seed (!initialized), only record existing disk artifacts
			// in seenArtifacts without emitting synthetic FactItemUpsert (prevents old artifacts from
			// clobbering session UpdatedAtMs on gateway restart). For newly created artifacts after init,
			// preserve the artifact's real file mtime (art.CreatedAtMs).
			if !initialized {
				continue
			}
			var artTs int64
			if art.RelativePath != "" {
				statPath := art.RelativePath
				if !filepath.IsAbs(statPath) {
					statPath = filepath.Join(r.client.BrainDir(), convID, filepath.FromSlash(statPath))
				}
				if info, err := os.Stat(statPath); err == nil {
					artTs = info.ModTime().UnixMilli()
				}
			}
			if artTs <= 0 {
				artTs = now
			}
			artCopy := art
			sink(model.FactItemUpsert{
				FactMeta: model.FactMeta{SID: sid, TsMs: artTs},
				Item: model.Item{
					ItemID:      "art:" + art.ArtifactID,
					Kind:        model.ItemKindArtifact,
					Status:      model.ItemStatusCompleted,
					Text:        art.Title,
					Artifact:    &artCopy,
					StartedAtMs: artTs,
					UpdatedAtMs: artTs,
				},
			})
		}
	}
}

func (r *Runtime) Health(ctx context.Context) (model.AccountState, string, string, string) {
	return model.AccountStateReady, "", "host_managed", "桌面端全局账号"
}

func (r *Runtime) Discover(ctx context.Context) ([]model.FactSessionDiscovered, error) {
	convs, _, fromLS, err := r.client.ListConversationsWithStatus(ctx)
	if err != nil && len(convs) == 0 {
		return nil, err
	}
	return r.driver.convsToFacts(r.env.AccountID, convs, fromLS), nil
}

// ReconcileMissingSession queries LS GetConversation for a local USER session missing from
// the complete top-level list (#419 Root Cause B).
func (r *Runtime) ReconcileMissingSession(ctx context.Context, nativeID string) (model.SessionKind, bool, bool) {
	if !r.client.HasLS() || strings.TrimSpace(nativeID) == "" {
		return 0, false, false
	}
	conv, err := r.client.GetConversation(ctx, nativeID)
	if err != nil {
		if errors.Is(err, ErrIsSideQuestion) {
			return model.SessionKindBranch, false, true
		}
		if errors.Is(err, ErrConversationNotFound) {
			return 0, true, true
		}
		return 0, false, false
	}
	if conv != nil && conv.Metadata.ParentConversationID != "" {
		return model.SessionKindSubagent, false, true
	}
	return 0, false, false
}

func (r *Runtime) CreateSession(ctx context.Context, req driver.CreateSessionReq) (driver.CreateSessionResult, error) {
	foldedModel := FoldModelSelection(req.InitialConfig.Model)
	id, err := r.client.CreateConversation(ctx, req.Title, foldedModel, "")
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
	effectivePrompt := FormatPromptWithAttachments(req.Text, req.Attachments)
	foldedModel := FoldModelSelection(req.Config.Model)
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

// RespondInput sends the user's answer to the conversation and emits FactInputResolved (#520 N1).
func (r *Runtime) RespondInput(ctx context.Context, nativeID, requestID, answer string) error {
	if err := r.client.SendMessageAsUser(ctx, nativeID, answer, ""); err != nil {
		return err
	}
	r.mu.Lock()
	sink := r.sink
	r.mu.Unlock()
	if sink != nil {
		sink(model.FactInputResolved{
			FactMeta:  model.FactMeta{SID: CanonicalSessionID(nativeID), TsMs: time.Now().UnixMilli()},
			RequestID: requestID,
		})
	}
	return nil
}

func (r *Runtime) CancelTurn(ctx context.Context, nativeID, nativeTurnID string) error {
	return model.NewError(model.ErrorCodeUnsupported, "Antigravity 暂不支持远程停止运行中的对话")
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
	return &model.ControlCatalog{
		AgentID:             AgentID,
		SessionID:           nativeID,
		AccountID:           r.env.AccountID,
		Revision:            fmt.Sprintf("%d", time.Now().Unix()),
		ModelScope:          modelScope,
		ModelReadOnlyReason: readOnlyReason,
		Models:              antigravityModelDescriptors(),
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
	return nil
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

func (r *Runtime) RefreshQuota(ctx context.Context) ([]model.QuotaWindow, error) { return nil, nil }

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
