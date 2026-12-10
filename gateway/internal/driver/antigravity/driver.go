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
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
)

const (
	AgentID                = "antigravity"
	DefaultApprovalTimeout  = 5 * time.Minute
	ExternalTurnLeaseMs     = 25_000
	SubagentLeaseMs         = 35_000
	BackgroundRunLeaseMs    = 10 * 60 * 1000
	PollInterval           = 2 * time.Second
	FullListInterval        = 60 * time.Second
	HotMtimeWindow          = 15 * time.Minute
	SwarmHotMtimeWindow     = 2 * time.Hour
	GenericMaxStaleAge      = 30 * time.Minute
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
		activeGenericRuns: make(map[string]bool),
		extTurnActive:     make(map[string]bool),
		hotSessions:       make(map[string]bool),
		genericCache:      make(map[string]genericCacheEntry),
		seenSwarmLineage:  make(map[string]bool),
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
		kind := model.SessionKindUser
		if c.FallbackKind != model.SessionKindUnspecified {
			kind = c.FallbackKind
		} else if c.Metadata.ParentConversationID != "" {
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
			ParentNativeID:       c.Metadata.ParentConversationID,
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

type genericCacheEntry struct {
	size    int64
	mtimeNs int64
	running []int
	closed  []int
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
	activeGenericRuns map[string]bool
	extTurnActive     map[string]bool
	hotSessions       map[string]bool
	genericCache      map[string]genericCacheEntry
	seenSwarmLineage  map[string]bool
	lastFullList      time.Time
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

// pollOnce implements the 3-source background Run unification (#400 #4):
// 1. Child conversations (ParentConversationID / RootConversationID) with RunState == RUNNING
// 2. Swarm members.json working members
// 3. Tail GENERIC(status="RUNNING") step_index scan across root AND child/Swarm transcripts!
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

	listCtx, listCancel := context.WithTimeout(ctx, 4*time.Second)
	var convs []Conversation
	var complete, fromLS bool
	var err error
	if r.client.HasLS() {
		if needFull {
			convs, complete, fromLS, err = r.client.ListConversationsWithStatus(listCtx)
			if err == nil && fromLS {
				r.mu.Lock()
				r.lastFullList = time.Now()
				r.mu.Unlock()
			}
		} else {
			// #404 P0-1: Fast 2s poll only fetches page 1 (recent 100 conversations).
			convs, _, err = r.client.ListConversationsPage(listCtx, 100, "", false)
			fromLS = err == nil
		}
	}
	listCancel()
	if err != nil && len(convs) == 0 {
		convs = r.client.scanBrainDirFallback()
		fromLS = false
		complete = false
	}

	nowTime := time.Now()
	now := nowTime.UnixMilli()
	brainDir := r.client.BrainDir()

	// #419 Root Cause B & C: On every full poll (initial + 60s), emit FactSessionDiscovered
	// so desktop renames/project/archive changes sync live, and emit FactTopLevelSnapshot
	// when the LS top-level list is complete for stale/side-question/404 reconciliation.
	if needFull && len(convs) > 0 {
		for _, f := range r.driver.convsToFacts(r.env.AccountID, convs, fromLS) {
			sink(f)
		}
		if fromLS && complete {
			topIDs := make([]string, 0, len(convs))
			for _, c := range convs {
				if c.ID != "" && c.Metadata.ParentConversationID == "" {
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

	var hotChildQueryIDs []string
	for _, c := range convs {
		sid := CanonicalSessionID(c.ID)
		rs := strings.ToUpper(strings.TrimSpace(c.State.RunState))
		isRunning := rs == "RUNNING" || rs == "RUN_STATE_RUNNING"

		if isRunning {
			r.mu.Lock()
			r.extTurnActive[sid] = true
			r.mu.Unlock()
			sink(model.FactRunHeartbeat{
				FactMeta: model.FactMeta{SID: sid, TsMs: now},
				RunID:    sid + ":ext-turn",
				Kind:     model.RunKindExternalTurn,
				Source:   model.RunSourceSnapshot,
				Label:    "桌面端运行中",
				LeaseMs:  ExternalTurnLeaseMs,
			})
		} else if rs == "IDLE" || rs == "RUN_STATE_IDLE" {
			// #404 P0-1, #408 P0: Emit ext-turn RunClosed when previously active OR when kernel marks
			// this session hot (covers fast replies between polls and post-restart recovery!).
			r.mu.Lock()
			wasActive := r.extTurnActive[sid]
			isHotHint := r.hotSessions[c.ID]
			r.mu.Unlock()
			if wasActive || isHotHint {
				sink(model.FactRunClosed{
					FactMeta: model.FactMeta{SID: sid, TsMs: now},
					RunID:    sid + ":ext-turn",
					Source:   model.RunSourceSnapshot,
				})
			}
		}

		// Source 1: Child conversation RunState -> report as RunKindSubagent on root/parent session!
		rootID := firstNonEmptyStr(c.Metadata.RootConversationID, c.Metadata.ParentConversationID)
		if rootID != "" && rootID != c.ID && rootID != "swarm" {
			r.processChildConv(sink, brainDir, c, rootID, nowTime)
		}

		// #404 P0-1: Only scan Swarm / transcript / GENERIC / children for hot conversations!
		if !r.isHotConv(brainDir, c.ID, isRunning, nowTime) {
			continue
		}

		// #405 P0-4, #432 P0-2: Collect hot non-archived top-level IDs for bounded concurrent child queries (1.5s each).
		if (rootID == "" || rootID == c.ID) && !c.Annotations.Archived && r.client.HasLS() {
			hotChildQueryIDs = append(hotChildQueryIDs, c.ID)
		}

		if HasSwarmDir(brainDir, c.ID) {
			if g, err := ParseSwarmFromDir(sid, swarmDirForConv(brainDir, c.ID), 20); err == nil {
				for _, node := range g.Nodes {
					runID := sid + ":swarm:" + node.Name
					if node.Status == model.SubagentStatusWorking {
						r.mu.Lock()
						r.extTurnActive[runID] = true
						r.mu.Unlock()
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
						r.mu.Lock()
						wasWorking := r.extTurnActive[runID]
						r.mu.Unlock()
						if wasWorking {
							sink(model.FactRunClosed{
								FactMeta: model.FactMeta{SID: sid, TsMs: now},
								RunID:    runID,
								Source:   model.RunSourceSnapshot,
							})
						}
					}
					workerConvID := strings.TrimPrefix(strings.TrimPrefix(node.SessionID, "agy:"), AgentID+":")
					if workerConvID != "" && workerConvID != c.ID {
						// #432 P1-5: Ensure Swarm worker -> parent lineage is recorded so usage rolls up to root session.
						r.mu.Lock()
						lineageSeen := r.seenSwarmLineage[workerConvID]
						if !lineageSeen {
							r.seenSwarmLineage[workerConvID] = true
						}
						r.mu.Unlock()
						if !lineageSeen {
							sink(model.FactSessionDiscovered{
								FactMeta:       model.FactMeta{SID: CanonicalSessionID(workerConvID), TsMs: now},
								AgentID:        AgentID,
								AccountID:      r.env.AccountID,
								NativeID:       workerConvID,
								Title:          firstNonEmptyStr(node.Name, workerConvID),
								Origin:         model.SessionOriginAttached,
								Kind:           model.SessionKindSubagent,
								ParentNativeID: c.ID,
								ParentTitle:    c.Annotations.Title,
								CreatedAtMs:    now,
								UpdatedAtMs:    now,
							})
						}
						if r.isHotConv(brainDir, workerConvID, node.Status == model.SubagentStatusWorking, nowTime) {
							r.scanGenericRunsForTarget(sink, brainDir, workerConvID, sid, nowTime)
						}
					}
				}
			}
		}

		r.scanGenericRunsForTarget(sink, brainDir, c.ID, sid, nowTime)
		r.tailConvTranscriptAndArtifacts(sink, c.ID, sid, now)
	}

	// #432 P0-2: Run hot top-level ListChildConversations queries with independent 1500ms timeout
	// and concurrency cap of 4 so slow child queries never starve top-level heartbeats.
	if len(hotChildQueryIDs) > 0 {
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
					r.processChildConv(sink, brainDir, child, pid, nowTime)
				}
			}(parentID)
		}
		wg.Wait()
	}
}

func (r *Runtime) processChildConv(sink driver.FactSink, brainDir string, c Conversation, rootID string, nowTime time.Time) {
	now := nowTime.UnixMilli()
	sid := CanonicalSessionID(c.ID)
	rootSID := CanonicalSessionID(rootID)
	childRunID := rootSID + ":child:" + c.ID
	rs := strings.ToUpper(strings.TrimSpace(c.State.RunState))
	isRunning := rs == "RUNNING" || rs == "RUN_STATE_RUNNING"

	if isRunning {
		r.mu.Lock()
		r.extTurnActive[childRunID] = true
		r.mu.Unlock()
		sink(model.FactRunHeartbeat{
			FactMeta:       model.FactMeta{SID: rootSID, TsMs: now},
			RunID:          childRunID,
			Kind:           model.RunKindSubagent,
			Source:         model.RunSourceSnapshot,
			Label:          firstNonEmptyStr(c.Annotations.Title, "子代理运行中"),
			ChildSessionID: sid,
			LeaseMs:        SubagentLeaseMs,
		})
	} else if rs == "IDLE" || rs == "RUN_STATE_IDLE" {
		r.mu.Lock()
		wasChildActive := r.extTurnActive[childRunID]
		r.mu.Unlock()
		if wasChildActive {
			sink(model.FactRunClosed{
				FactMeta: model.FactMeta{SID: rootSID, TsMs: now},
				RunID:    childRunID,
				Source:   model.RunSourceSnapshot,
			})
		}
	}
	if r.isHotConv(brainDir, c.ID, isRunning, nowTime) {
		r.scanGenericRunsForTarget(sink, brainDir, c.ID, rootSID, nowTime)
	}
}

func (r *Runtime) isHotConv(brainDir, convID string, isRunning bool, now time.Time) bool {
	if isRunning {
		return true
	}
	sidPrefix := CanonicalSessionID(convID) + ":"
	r.mu.Lock()
	hot := r.hotSessions[convID]
	if !hot {
		for runID := range r.activeGenericRuns {
			if strings.HasPrefix(runID, sidPrefix) {
				hot = true
				break
			}
		}
	}
	if !hot {
		for k := range r.extTurnActive {
			if k == CanonicalSessionID(convID) || strings.HasPrefix(k, sidPrefix) {
				hot = true
				break
			}
		}
	}
	r.mu.Unlock()
	if hot {
		return true
	}
	// #409 P1: Long-running Swarm sessions whose parent transcript is >15m old still have
	// active swarm/members.json — check with a single os.Stat (2h window).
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

func (r *Runtime) scanGenericRunsForTarget(sink driver.FactSink, brainDir, convID, targetSID string, nowTime time.Time) {
	tPath := TranscriptPath(brainDir, convID)
	info, err := os.Stat(tPath)
	if err != nil || info.IsDir() {
		return
	}
	size := info.Size()
	mtimeNs := info.ModTime().UnixNano()
	now := nowTime.UnixMilli()

	// #404 P0-1: (size, mtime) cache — skip reading/parsing when file is unchanged!
	r.mu.Lock()
	cached, hit := r.genericCache[tPath]
	r.mu.Unlock()

	var running, closed []int
	if hit && cached.size == size && cached.mtimeNs == mtimeNs {
		// Still enforce 30-minute staleness cutoff on cached entries (#404 P0-2)!
		if nowTime.Sub(info.ModTime()) <= GenericMaxStaleAge {
			running = cached.running
		}
		closed = cached.closed
	} else {
		running, closed = ScanRunningGenericStepsAt(tPath, nowTime, GenericMaxStaleAge)
		r.mu.Lock()
		r.genericCache[tPath] = genericCacheEntry{size: size, mtimeNs: mtimeNs, running: running, closed: closed}
		r.mu.Unlock()
	}

	for _, stepIdx := range running {
		runID := targetSID + ":gen:" + convID + ":" + strconv.Itoa(stepIdx)
		r.mu.Lock()
		r.activeGenericRuns[runID] = true
		r.mu.Unlock()
		sink(model.FactRunHeartbeat{
			FactMeta: model.FactMeta{SID: targetSID, TsMs: now},
			RunID:    runID,
			Kind:     model.RunKindBackgroundTask,
			Source:   model.RunSourceSnapshot,
			Label:    "后台命令执行中",
			LeaseMs:  BackgroundRunLeaseMs,
		})
	}
	for _, stepIdx := range closed {
		runID := targetSID + ":gen:" + convID + ":" + strconv.Itoa(stepIdx)
		r.mu.Lock()
		wasActive := r.activeGenericRuns[runID]
		if wasActive {
			delete(r.activeGenericRuns, runID)
		}
		r.mu.Unlock()
		if wasActive {
			sink(model.FactRunClosed{
				FactMeta: model.FactMeta{SID: targetSID, TsMs: now},
				RunID:    runID,
				Source:   model.RunSourcePush,
			})
		}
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
