package codex

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/adapter"
	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
)

const (
	AgentID                = "codex"
	DefaultApprovalTimeout = 5 * time.Minute
)

type Config struct {
	BinaryPath      string
	CodexHome       string
	ApprovalTimeout time.Duration
	// Optional pre-built RPCClient for deterministic unit testing.
	RPCClient *RPCClient
	// Optional custom RPCClient factory for supervisor crash-recovery testing.
	StartRPCFn func(onNotif NotificationHandler, onReq ServerRequestHandler) (*RPCClient, error)
	// Optional base backoff for supervisor restarts (defaults to 1s).
	SupervisorBackoffMin time.Duration
}

type pendingApprovalReq struct {
	rpcID json.RawMessage
	ch    chan *conduitv2.Approval
}

type Adapter struct {
	cfg        Config
	codexHome  string
	binaryPath string
	tomlCfg    CodexConfigInfo
	usageCache *RolloutUsageCache
	sink       adapter.EventSink

	ctx    context.Context
	cancel context.CancelFunc

	mu               sync.Mutex
	rpc              *RPCClient
	sessions         map[string]*conduitv2.Session
	hydrated         map[string]bool
	rolloutPaths     map[string]string
	activeTurns      map[string]string // session_id -> active turn_id
	contextUsage     map[string]*conduitv2.ContextUsageSnapshot
	pendingApprovals map[string]*pendingApprovalReq
	lastRefresh      time.Time
}

func CanonicalSessionID(threadID string) string {
	threadID = strings.TrimPrefix(strings.TrimSpace(threadID), "codex:")
	return "codex:" + threadID
}

func New(cfg Config) *Adapter {
	if cfg.ApprovalTimeout <= 0 {
		cfg.ApprovalTimeout = DefaultApprovalTimeout
	}
	home := ResolveCodexHome(cfg.CodexHome)
	bin := DiscoverCodexBinary(cfg.BinaryPath, home)
	tomlCfg := ParseCodexConfigToml(home)
	return &Adapter{
		cfg:              cfg,
		codexHome:        home,
		binaryPath:       bin,
		tomlCfg:          tomlCfg,
		usageCache:       NewRolloutUsageCache(),
		rpc:              cfg.RPCClient,
		sessions:         make(map[string]*conduitv2.Session),
		hydrated:         make(map[string]bool),
		rolloutPaths:     make(map[string]string),
		activeTurns:      make(map[string]string),
		contextUsage:     make(map[string]*conduitv2.ContextUsageSnapshot),
		pendingApprovals: make(map[string]*pendingApprovalReq),
	}
}

func onlineCapabilities() *conduitv2.Capabilities {
	return &conduitv2.Capabilities{
		InteractiveApproval:          conduitv2.ApprovalCapability_APPROVAL_CAPABILITY_NATIVE_RPC,
		ApprovalArgOverwrite:         false,
		StreamingGranularity:         conduitv2.StreamingGranularity_STREAMING_GRANULARITY_TOKEN,
		StructuredDiff:               true,
		SubagentGraph:                false,
		Artifacts:                    false,
		Interrupt:                    conduitv2.InterruptCapability_INTERRUPT_CAPABILITY_GRACEFUL_RPC,
		SendMessage:                  true,
		CreateSession:                true,
		AttachExistingDesktopSession: true,
		RawTerminal:                  false,
		HistoryPagination:            true,
		MessageQueue:                 true,
		FileAccess:                   true,
		CanRenameSession:             true,
		CanPinSession:                true,
		CanArchiveSession:            true,
		CanDeleteSession:             true,
		ModelScope:                   conduitv2.ControlScope_CONTROL_SCOPE_SESSION_LIVE,
		SlashCommandScope:            conduitv2.ControlScope_CONTROL_SCOPE_SESSION_LIVE,
		PermissionScope:              conduitv2.ControlScope_CONTROL_SCOPE_SESSION_LIVE,
		SupportedAttachments:         []string{"image/*", "*/*"},
	}
}

func offlineReadOnlyCapabilities() *conduitv2.Capabilities {
	return &conduitv2.Capabilities{
		InteractiveApproval:          conduitv2.ApprovalCapability_APPROVAL_CAPABILITY_NONE,
		StreamingGranularity:         conduitv2.StreamingGranularity_STREAMING_GRANULARITY_TURN,
		Interrupt:                    conduitv2.InterruptCapability_INTERRUPT_CAPABILITY_NONE,
		SendMessage:                  false,
		CreateSession:                false,
		AttachExistingDesktopSession: true,
		CanDeleteSession:             true,
		ModelScope:                   conduitv2.ControlScope_CONTROL_SCOPE_READ_ONLY,
		SlashCommandScope:            conduitv2.ControlScope_CONTROL_SCOPE_UNSUPPORTED,
		PermissionScope:              conduitv2.ControlScope_CONTROL_SCOPE_READ_ONLY,
	}
}

func (a *Adapter) isOnline() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.rpc == nil {
		return false
	}
	select {
	case <-a.rpc.Done():
		return false
	default:
		return true
	}
}

func (a *Adapter) Info() *conduitv2.AgentInfo {
	avail := a.binaryPath != "" || a.isOnline()
	reason := ""
	caps := onlineCapabilities()
	if !avail {
		reason = "未检测到 codex.exe（可通过 CONDUIT_CODEX_BIN 或安装 Codex Desktop 启用）"
		caps = offlineReadOnlyCapabilities()
	}
	return &conduitv2.AgentInfo{
		AgentId:             AgentID,
		DisplayName:         "OpenAI Codex",
		Version:             "1.0.0-appserver",
		Available:           avail,
		UnavailableReason:   reason,
		DefaultCapabilities: caps,
	}
}

func (a *Adapter) Diagnostics() (string, map[string]any) {
	mode := "offline_readonly"
	if a.isOnline() {
		mode = "app_server_stdio"
	} else if a.binaryPath != "" {
		mode = "binary_ready"
	}
	return mode, map[string]any{
		"codex_home":  a.codexHome,
		"has_binary":  a.binaryPath != "",
		"binary_path": a.binaryPath,
		"rpc_online":  a.isOnline(),
	}
}

func (a *Adapter) Close() error {
	if a.cancel != nil {
		a.cancel()
	}
	a.mu.Lock()
	c := a.rpc
	a.rpc = nil
	a.mu.Unlock()
	if c != nil {
		return c.Close()
	}
	return nil
}

func (a *Adapter) startAndInitRPC(ctx context.Context) (*RPCClient, error) {
	var cli *RPCClient
	var err error
	if a.cfg.StartRPCFn != nil {
		cli, err = a.cfg.StartRPCFn(a.handleNotification, a.handleServerRequest)
	} else {
		cli, err = StartStdioAppServer(a.binaryPath, a.codexHome, a.handleNotification, a.handleServerRequest)
	}
	if err != nil {
		return nil, err
	}
	initCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if err := cli.Call(initCtx, "initialize", map[string]any{
		"clientInfo": map[string]string{
			"name":    "conduit-gateway",
			"version": "2.0.0",
		},
	}, nil); err != nil {
		_ = cli.Close()
		return nil, err
	}
	_ = cli.Notify("initialized", map[string]any{})
	return cli, nil
}

// superviseAppServer monitors the Codex app-server child process and restarts it
// with exponential backoff on unexpected crashes, broadcasting AgentRuntimeUpdated.
func (a *Adapter) superviseAppServer(ctx context.Context, initial *RPCClient) {
	baseBackoff := a.cfg.SupervisorBackoffMin
	if baseBackoff <= 0 {
		baseBackoff = 1 * time.Second
	}
	maxBackoff := 30 * time.Second
	if baseBackoff > maxBackoff {
		maxBackoff = baseBackoff
	}
	backoff := baseBackoff
	cur := initial

	for {
		if cur != nil {
			startedAt := time.Now()
			select {
			case <-ctx.Done():
				_ = cur.Close()
				return
			case <-cur.Done():
				// Unexpected exit: mark offline and broadcast runtime update.
				a.mu.Lock()
				if a.rpc == cur {
					a.rpc = nil
				}
				a.mu.Unlock()
				if a.sink != nil {
					a.sink.PublishAgentRuntime(a.Info())
				}
				if time.Since(startedAt) > 30*time.Second {
					backoff = baseBackoff
				}
				cur = nil
			}
		}

		// Wait with exponential backoff before restarting.
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}

		next, err := a.startAndInitRPC(ctx)
		if err != nil {
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
			continue
		}

		a.mu.Lock()
		a.rpc = next
		a.mu.Unlock()
		backoff = baseBackoff
		if a.sink != nil {
			a.sink.PublishAgentRuntime(a.Info())
		}
		_ = a.discoverSessions(ctx, false)
		cur = next
	}
}

func (a *Adapter) Init(ctx context.Context, sink adapter.EventSink) error {
	a.sink = sink
	a.ctx, a.cancel = context.WithCancel(ctx)

	if a.rpc == nil && (a.binaryPath != "" || a.cfg.StartRPCFn != nil) {
		cli, err := a.startAndInitRPC(a.ctx)
		if err == nil {
			a.mu.Lock()
			a.rpc = cli
			a.mu.Unlock()
			if a.sink != nil {
				a.sink.PublishAgentRuntime(a.Info())
			}
		}
		go a.superviseAppServer(a.ctx, cli)
	} else if a.rpc != nil {
		// Injected test RPCClient: wire callbacks and send initialize + initialized.
		a.rpc.onNotification = a.handleNotification
		a.rpc.onServerRequest = a.handleServerRequest
		initCtx, cancel := context.WithTimeout(a.ctx, 5*time.Second)
		defer cancel()
		if err := a.rpc.Call(initCtx, "initialize", map[string]any{
			"clientInfo": map[string]string{
				"name":    "conduit-gateway",
				"version": "2.0.0",
			},
		}, nil); err == nil {
			_ = a.rpc.Notify("initialized", map[string]any{})
		}
	}

	_ = a.discoverSessions(a.ctx, false)
	return nil
}

func (a *Adapter) RefreshSessions(ctx context.Context, includeArchived bool) error {
	a.mu.Lock()
	if !includeArchived && time.Since(a.lastRefresh) < 2*time.Second {
		a.mu.Unlock()
		return nil
	}
	a.lastRefresh = time.Now()
	a.mu.Unlock()
	return a.discoverSessions(ctx, includeArchived)
}

func (a *Adapter) defaultActiveSettings() []*conduitv2.SettingValue {
	approval := a.tomlCfg.ApprovalPolicy
	if approval == "" {
		approval = "on-request"
	}
	sandbox := a.tomlCfg.SandboxMode
	if sandbox == "" {
		sandbox = "workspace-write"
	}
	return []*conduitv2.SettingValue{
		hydrateCodexSettingValue("permission.approval", approval),
		hydrateCodexSettingValue("permission.sandbox", sandbox),
	}
}

func (a *Adapter) discoverSessions(ctx context.Context, includeArchived bool) error {
	if a.isOnline() {
		var out struct {
			Data []struct {
				ID            string `json:"id"`
				ThreadID      string `json:"threadId"`
				Title         string `json:"title"`
				Name          string `json:"name"`
				Preview       string `json:"preview"`
				Cwd           string `json:"cwd"`
				Model         string `json:"model"`
				Archived      bool   `json:"archived"`
				CreatedAt     int64  `json:"createdAt"`
				UpdatedAt     int64  `json:"updatedAt"`
				Path          string `json:"path"`
				ParentID      string `json:"parentThreadId"`
				ForkedFromID  string `json:"forkedFromId"`
			} `json:"data"`
		}
		callCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
		defer cancel()
		if err := a.rpc.Call(callCtx, "thread/list", map[string]any{
			"limit":           100,
			"includeArchived": includeArchived,
		}, &out); err == nil {
			for _, th := range out.Data {
				tid := th.ID
				if tid == "" {
					tid = th.ThreadID
				}
				if tid == "" {
					continue
				}
				sid := CanonicalSessionID(tid)
				if a.sink != nil && a.sink.IsSessionDismissed(sid) {
					continue
				}
				title := firstNonEmpty(th.Title, th.Name, th.Preview, "Codex "+tid[:min(8, len(tid))])
				createdMs := normalizeEpochMs(th.CreatedAt)
				updatedMs := normalizeEpochMs(th.UpdatedAt)
				if updatedMs == 0 {
					updatedMs = time.Now().UnixMilli()
				}
				if createdMs == 0 {
					createdMs = updatedMs
				}
				model := firstNonEmpty(th.Model, a.tomlCfg.Model, "gpt-5.3-codex")
				parentSID := ""
				sessKind := conduitv2.SessionKind_SESSION_KIND_USER
				if parent := firstNonEmpty(th.ForkedFromID, th.ParentID); parent != "" {
					parentSID = CanonicalSessionID(parent)
					sessKind = conduitv2.SessionKind_SESSION_KIND_BRANCH
				}
				projRef := buildCodexProjectRef(th.Cwd)
				var collab *conduitv2.CollaborationSummary
				if parentSID != "" {
					collab = &conduitv2.CollaborationSummary{
						ParentSessionId: parentSID,
						RootSessionId:   parentSID,
					}
				}
				sess := &conduitv2.Session{
					SessionId:      sid,
					AgentId:        AgentID,
					NativeId:       tid,
					Origin:         conduitv2.SessionOrigin_SESSION_ORIGIN_ATTACHED,
					Kind:           sessKind,
					Title:          title,
					Project:        projRef,
					Activity:       &conduitv2.ActivityState{Status: conduitv2.SessionStatus_SESSION_STATUS_IDLE},
					ActiveModel:    &conduitv2.ModelSelection{ModelId: model, ReasoningEffort: a.tomlCfg.Effort, DisplayLabel: formatModelLabel(model, a.tomlCfg.Effort)},
					ActiveSettings: a.defaultActiveSettings(),
					Capabilities:   onlineCapabilities(),
					Collaboration:  collab,
					CreatedAtMs:    createdMs,
					UpdatedAtMs:    updatedMs,
					Archived:       th.Archived,
					Tags:           []string{"codex"},
				}
				a.mu.Lock()
				if prev, ok := a.sessions[sid]; ok {
					if prev.Activity != nil {
						sess.Activity = proto.Clone(prev.Activity).(*conduitv2.ActivityState)
					}
					sess.Pinned = prev.Pinned
					if prev.ActiveModel != nil {
						sess.ActiveModel = prev.ActiveModel
					}
					if len(prev.ActiveSettings) > 0 {
						sess.ActiveSettings = prev.ActiveSettings
					}
				}
				a.sessions[sid] = sess
				if th.Path != "" {
					a.rolloutPaths[sid] = th.Path
				}
				a.mu.Unlock()
				if a.sink != nil {
					_ = a.sink.UpsertSession(sess)
				}
			}
			return nil
		}
	}

	// Offline fallback: lightweight scan of ~/.codex/session_index.jsonl
	if a.codexHome != "" {
		a.scanOfflineSessionIndex()
	}
	return nil
}

func (a *Adapter) scanOfflineSessionIndex() {
	f, err := os.Open(filepath.Join(a.codexHome, "session_index.jsonl"))
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	count := 0
	for scanner.Scan() && count < 50 {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var rec struct {
			ID         string `json:"id"`
			ThreadName string `json:"thread_name"`
			UpdatedAt  string `json:"updated_at"`
		}
		if json.Unmarshal([]byte(line), &rec) != nil || rec.ID == "" {
			continue
		}
		sid := CanonicalSessionID(rec.ID)
		if a.sink != nil && a.sink.IsSessionDismissed(sid) {
			continue
		}
		ts := parseTimeMs(rec.UpdatedAt, time.Now().UnixMilli())
		sess := &conduitv2.Session{
			SessionId:    sid,
			AgentId:      AgentID,
			NativeId:     rec.ID,
			Origin:       conduitv2.SessionOrigin_SESSION_ORIGIN_ATTACHED,
			Kind:         conduitv2.SessionKind_SESSION_KIND_USER,
			Title:        firstNonEmpty(rec.ThreadName, "Codex "+rec.ID[:min(8, len(rec.ID))]),
			Activity:     &conduitv2.ActivityState{Status: conduitv2.SessionStatus_SESSION_STATUS_IDLE},
			Capabilities: offlineReadOnlyCapabilities(),
			ReadonlyHint: "未连接到 codex.exe app-server，当前处于离线只读模式",
			CreatedAtMs:  ts,
			UpdatedAtMs:  ts,
			Tags:         []string{"codex"},
		}
		a.mu.Lock()
		a.sessions[sid] = sess
		a.mu.Unlock()
		if a.sink != nil {
			_ = a.sink.UpsertSession(sess)
		}
		count++
	}
}

func (a *Adapter) ListSessions(ctx context.Context) ([]*conduitv2.Session, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]*conduitv2.Session, 0, len(a.sessions))
	for _, s := range a.sessions {
		out = append(out, s)
	}
	return out, nil
}

func (a *Adapter) HydrateSession(ctx context.Context, sessionID string) error {
	if a.sink == nil || !a.isOnline() {
		return nil
	}
	a.mu.Lock()
	if a.hydrated[sessionID] {
		a.mu.Unlock()
		return nil
	}
	sess := a.sessions[sessionID]
	a.mu.Unlock()
	if sess == nil {
		return nil
	}

	var out struct {
		Thread struct {
			Turns []struct {
				ID    string `json:"id"`
				Items []struct {
					ID      string `json:"id"`
					Type    string `json:"type"`
					Text    string `json:"text"`
					Command string `json:"command"`
					Output  string `json:"output"`
					Diff    string `json:"diff"`
					Path    string `json:"path"`
				} `json:"items"`
			} `json:"turns"`
		} `json:"thread"`
	}
	callCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	if err := a.rpc.Call(callCtx, "thread/read", map[string]any{
		"threadId":     sess.NativeId,
		"includeTurns": true,
	}, &out); err != nil {
		return nil
	}

	now := time.Now().UnixMilli()
	for _, turn := range out.Thread.Turns {
		for _, it := range turn.Items {
			item := mapCodexItemToL1(it.ID, turn.ID, it.Type, it.Text, it.Command, it.Output, it.Diff, it.Path, now)
			if item == nil {
				continue
			}
			_, _ = a.sink.PublishEvent(&conduitv2.SessionEvent{
				SchemaVersion: 1,
				SessionId:     sessionID,
				TsMs:          now,
				TurnId:        turn.ID,
				ItemId:        item.ItemId,
				Payload: &conduitv2.SessionEvent_ItemCompleted{
					ItemCompleted: &conduitv2.ItemCompletedEvent{Item: item},
				},
			})
		}
	}

	a.mu.Lock()
	a.hydrated[sessionID] = true
	a.mu.Unlock()
	return nil
}

func (a *Adapter) FetchOlderHistory(ctx context.Context, sessionID, beforeCursor string, limit int) (*adapter.HistoryPage, error) {
	// Codex thread/read returns full turns on HydrateSession; no additional cold byte pages.
	return &adapter.HistoryPage{HasMore: false, NextCursor: "off:0"}, nil
}

func (a *Adapter) CreateSession(ctx context.Context, req *conduitv2.CreateSessionRequest) (*conduitv2.Session, error) {
	if !a.isOnline() {
		return nil, errors.New("codex app-server 未运行，无法新建会话")
	}
	model := ""
	effort := a.tomlCfg.Effort
	if req.ModelOverride != nil && req.ModelOverride.ModelId != "" {
		model = req.ModelOverride.ModelId
		if req.ModelOverride.ReasoningEffort != "" {
			effort = req.ModelOverride.ReasoningEffort
		}
	}
	if model == "" {
		model = firstNonEmpty(a.tomlCfg.Model, "gpt-5.3-codex")
	}

	params := map[string]any{"model": model}
	if req.WorkspaceRoot != "" {
		params["cwd"] = req.WorkspaceRoot
	}
	var out struct {
		Thread struct {
			ID string `json:"id"`
		} `json:"thread"`
		ThreadID string `json:"threadId"`
	}
	if err := a.rpc.Call(ctx, "thread/start", params, &out); err != nil {
		return nil, fmt.Errorf("codex thread/start: %w", err)
	}
	tid := firstNonEmpty(out.Thread.ID, out.ThreadID, uuid.NewString())
	if req.Title != "" {
		_ = a.rpc.Call(ctx, "thread/name/set", map[string]any{"threadId": tid, "name": req.Title}, nil)
	}

	now := time.Now().UnixMilli()
	sid := CanonicalSessionID(tid)
	activeSettings := a.defaultActiveSettings()
	for _, sv := range req.SettingOverrides {
		activeSettings = upsertSetting(activeSettings, hydrateCodexSettingValue(sv.Key, sv.Value))
	}
	sess := &conduitv2.Session{
		SessionId:      sid,
		AgentId:        AgentID,
		NativeId:       tid,
		Origin:         conduitv2.SessionOrigin_SESSION_ORIGIN_MANAGED,
		Kind:           conduitv2.SessionKind_SESSION_KIND_USER,
		Title:          firstNonEmpty(req.Title, "Codex "+time.Now().Format("15:04:05")),
		Project:        buildCodexProjectRef(req.WorkspaceRoot),
		Activity:       &conduitv2.ActivityState{Status: conduitv2.SessionStatus_SESSION_STATUS_IDLE},
		ActiveModel:    &conduitv2.ModelSelection{ModelId: model, ReasoningEffort: effort, DisplayLabel: formatModelLabel(model, effort)},
		ActiveSettings: activeSettings,
		Capabilities:   onlineCapabilities(),
		CreatedAtMs:    now,
		UpdatedAtMs:    now,
		Tags:           []string{"codex"},
	}
	a.mu.Lock()
	a.sessions[sid] = sess
	a.hydrated[sid] = true
	a.mu.Unlock()
	if a.sink != nil {
		_ = a.sink.UpsertSession(sess)
	}
	if req.InitialPrompt != "" {
		_, _ = a.SendTurn(ctx, sid, &conduitv2.SendTurnRequest{
			SessionId:        sid,
			Prompt:           req.InitialPrompt,
			ModelOverride:    req.ModelOverride,
			SettingOverrides: req.SettingOverrides,
		})
	}
	return sess, nil
}

func (a *Adapter) SendTurn(ctx context.Context, sessionID string, req *conduitv2.SendTurnRequest) (string, error) {
	if !a.isOnline() {
		return "", errors.New("codex app-server 未运行")
	}
	a.mu.Lock()
	sess, ok := a.sessions[sessionID]
	a.mu.Unlock()
	if !ok {
		return "", fmt.Errorf("codex session %q not found", sessionID)
	}

	// Ensure thread is resumed before starting a turn.
	_ = a.rpc.Call(ctx, "thread/resume", map[string]any{"threadId": sess.NativeId}, nil)

	model := ""
	effort := ""
	if sess.ActiveModel != nil {
		model = sess.ActiveModel.ModelId
		effort = sess.ActiveModel.ReasoningEffort
	}
	if req.ModelOverride != nil && req.ModelOverride.ModelId != "" {
		model = req.ModelOverride.ModelId
		effort = req.ModelOverride.ReasoningEffort
	}
	settings := sess.ActiveSettings
	for _, sv := range req.SettingOverrides {
		settings = upsertSetting(settings, hydrateCodexSettingValue(sv.Key, sv.Value))
	}
	approvalPolicy := getSettingValue(settings, "permission.approval", "on-request")
	sandbox := getSettingValue(settings, "permission.sandbox", "workspace-write")

	prompt := strings.TrimSpace(req.Prompt)
	var inputs []map[string]any
	var attachments []*conduitv2.AttachmentRef
	var fileRefs []string
	if a.sink != nil && len(req.AttachmentBlobIds) > 0 {
		for _, blobID := range req.AttachmentBlobIds {
			ref, err := a.sink.ResolveAttachmentRef(blobID)
			if err != nil || ref == nil || ref.FilePath == "" {
				continue
			}
			attachments = append(attachments, ref)
			if ref.IsImage {
				inputs = append(inputs, map[string]any{
					"type": "localImage",
					"path": ref.FilePath,
				})
			} else {
				fileRefs = append(fileRefs, fmt.Sprintf("- %s (%s): %s", ref.Filename, ref.MimeType, ref.FilePath))
			}
		}
	}
	rpcPrompt := prompt
	if rpcPrompt == "" && len(attachments) > 0 {
		rpcPrompt = "Please inspect the attached files."
	}
	if len(fileRefs) > 0 {
		rpcPrompt = strings.TrimSpace(rpcPrompt) + "\n\nAttached local files:\n" + strings.Join(fileRefs, "\n")
	}
	inputs = append([]map[string]any{{"type": "text", "text": rpcPrompt}}, inputs...)

	params := map[string]any{
		"threadId":       sess.NativeId,
		"input":          inputs,
		"approvalPolicy": approvalPolicy,
		"sandbox":        sandbox,
	}
	if model != "" {
		params["model"] = model
	}
	if effort != "" {
		params["effort"] = effort
	}

	var out struct {
		Turn struct {
			ID string `json:"id"`
		} `json:"turn"`
		TurnID string `json:"turnId"`
	}
	if err := a.rpc.Call(ctx, "turn/start", params, &out); err != nil {
		return "", fmt.Errorf("codex turn/start: %w", err)
	}
	turnID := firstNonEmpty(out.Turn.ID, out.TurnID, "codex-turn-"+uuid.NewString()[:8])

	now := time.Now().UnixMilli()
	a.mu.Lock()
	a.activeTurns[sessionID] = turnID
	if sess.Activity == nil {
		sess.Activity = &conduitv2.ActivityState{}
	}
	sess.Activity.Status = conduitv2.SessionStatus_SESSION_STATUS_RUNNING
	sess.Activity.StartedAtMs = now
	sess.ActiveSettings = settings
	if model != "" {
		sess.ActiveModel = &conduitv2.ModelSelection{ModelId: model, ReasoningEffort: effort, DisplayLabel: formatModelLabel(model, effort)}
	}
	a.mu.Unlock()

	if a.sink != nil {
		userItemID := "codex-user-" + uuid.NewString()[:8]
		_, _ = a.sink.PublishEvent(&conduitv2.SessionEvent{
			SchemaVersion: 2,
			SessionId:     sessionID,
			TsMs:          now,
			TurnId:        turnID,
			ItemId:        userItemID,
			Payload: &conduitv2.SessionEvent_ItemCompleted{
				ItemCompleted: &conduitv2.ItemCompletedEvent{
					Item: &conduitv2.Item{
						ItemId:      userItemID,
						TurnId:      turnID,
						Kind:        conduitv2.ItemKind_ITEM_KIND_USER_MESSAGE,
						Status:      conduitv2.ItemStatus_ITEM_STATUS_COMPLETED,
						Text:        prompt,
						Attachments: attachments,
						StartedAtMs: now,
						UpdatedAtMs: now,
					},
				},
			},
		})
		_ = a.sink.UpdateSessionStatus(sessionID, conduitv2.SessionStatus_SESSION_STATUS_RUNNING, "codex turn started")
	}
	return turnID, nil
}

// CancelTurn sends the official JSON-RPC `turn/interrupt` to Codex app-server (true stop!).
func (a *Adapter) CancelTurn(ctx context.Context, sessionID, turnID, reason string) (bool, string, error) {
	if !a.isOnline() {
		return false, "codex app-server 未运行", nil
	}
	a.mu.Lock()
	sess := a.sessions[sessionID]
	if turnID == "" {
		turnID = a.activeTurns[sessionID]
	}
	a.mu.Unlock()
	if sess == nil {
		return false, "session not found", nil
	}
	params := map[string]any{"threadId": sess.NativeId}
	if turnID != "" {
		params["turnId"] = turnID
	}
	if err := a.rpc.Call(ctx, "turn/interrupt", params, nil); err != nil {
		return false, err.Error(), nil
	}
	a.mu.Lock()
	delete(a.activeTurns, sessionID)
	if sess.Activity == nil {
		sess.Activity = &conduitv2.ActivityState{}
	}
	sess.Activity.Status = conduitv2.SessionStatus_SESSION_STATUS_CANCELLED
	a.mu.Unlock()
	if a.sink != nil {
		_ = a.sink.UpdateSessionStatus(sessionID, conduitv2.SessionStatus_SESSION_STATUS_CANCELLED, "interrupted via turn/interrupt")
	}
	return true, "已发送 turn/interrupt 中断执行", nil
}

func (a *Adapter) OnApprovalResolved(ctx context.Context, approval *conduitv2.Approval) error {
	a.mu.Lock()
	req, ok := a.pendingApprovals[approval.ApprovalId]
	delete(a.pendingApprovals, approval.ApprovalId)
	a.mu.Unlock()
	if ok {
		select {
		case req.ch <- approval:
		default:
		}
	}
	return nil
}

func (a *Adapter) InvokeExtension(ctx context.Context, sessionID, namespace, method, payloadJSON string) (string, error) {
	return "", fmt.Errorf("codex extension %s.%s not implemented", namespace, method)
}

// --- SessionManager ---

func (a *Adapter) UpdateSession(ctx context.Context, sessionID string, patch adapter.SessionUpdatePatch) (*conduitv2.Session, error) {
	a.mu.Lock()
	sess, ok := a.sessions[sessionID]
	a.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("codex session %q not found", sessionID)
	}
	if a.isOnline() {
		if patch.Title != nil {
			if err := a.rpc.Call(ctx, "thread/name/set", map[string]any{
				"threadId": sess.NativeId,
				"name":     strings.TrimSpace(*patch.Title),
			}, nil); err != nil {
				return nil, err
			}
		}
		if patch.Archived != nil {
			method := "thread/archive"
			if !*patch.Archived {
				method = "thread/unarchive"
			}
			_ = a.rpc.Call(ctx, method, map[string]any{"threadId": sess.NativeId}, nil)
		}
	}
	a.mu.Lock()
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
	cloned := proto.Clone(sess).(*conduitv2.Session)
	a.mu.Unlock()
	return cloned, nil
}

func (a *Adapter) DeleteSession(ctx context.Context, sessionID string, localOnly bool) (bool, error) {
	a.mu.Lock()
	sess, ok := a.sessions[sessionID]
	a.mu.Unlock()
	if !ok || sess == nil {
		return false, nil
	}
	remoteDeleted := false
	if !localOnly && a.isOnline() {
		if err := a.rpc.Call(ctx, "thread/delete", map[string]any{"threadId": sess.NativeId}, nil); err != nil {
			return false, err
		}
		remoteDeleted = true
	}
	a.mu.Lock()
	delete(a.sessions, sessionID)
	delete(a.hydrated, sessionID)
	delete(a.activeTurns, sessionID)
	delete(a.rolloutPaths, sessionID)
	delete(a.contextUsage, sessionID)
	a.mu.Unlock()
	return remoteDeleted, nil
}

// --- ControlCatalogProvider, SessionConfigUpdater, SlashCommandExecutor ---

func codexSettingsDescriptors(scope conduitv2.ControlScope) []*conduitv2.SettingDescriptor {
	return []*conduitv2.SettingDescriptor{
		{
			Key:          "permission.approval",
			Label:        "审批策略",
			Description:  "控制 Codex 执行命令与写文件时是否询问确认",
			Category:     conduitv2.SettingCategory_SETTING_CATEGORY_PERMISSION,
			Scope:        scope,
			DefaultValue: "on-request",
			Icon:         conduitv2.SettingIcon_SETTING_ICON_SHIELD,
			Options: []*conduitv2.SettingOption{
				{Value: "on-request", Label: "按需审批", Description: "敏感操作请求确认", RiskLevel: conduitv2.RiskLevel_RISK_LEVEL_LOW, Icon: conduitv2.SettingIcon_SETTING_ICON_SHIELD},
				{Value: "never", Label: "永不询问", Description: "自动放行全部操作（高危）", RiskLevel: conduitv2.RiskLevel_RISK_LEVEL_HIGH, RequiresConfirmation: true, Icon: conduitv2.SettingIcon_SETTING_ICON_WARNING},
			},
		},
		{
			Key:          "permission.sandbox",
			Label:        "沙箱隔离",
			Description:  "限制 Codex 文件写入与系统访问范围",
			Category:     conduitv2.SettingCategory_SETTING_CATEGORY_SANDBOX,
			Scope:        scope,
			DefaultValue: "workspace-write",
			Icon:         conduitv2.SettingIcon_SETTING_ICON_LOCK,
			Options: []*conduitv2.SettingOption{
				{Value: "read-only", Label: "只读沙箱", Description: "禁止修改工作区文件", RiskLevel: conduitv2.RiskLevel_RISK_LEVEL_LOW, Icon: conduitv2.SettingIcon_SETTING_ICON_LOCK},
				{Value: "workspace-write", Label: "工作区写入", Description: "仅允许写入当前工作区", RiskLevel: conduitv2.RiskLevel_RISK_LEVEL_LOW, Icon: conduitv2.SettingIcon_SETTING_ICON_LOCK},
				{Value: "danger-full-access", Label: "完全系统访问", Description: "解除全部沙箱限制（极高危）", RiskLevel: conduitv2.RiskLevel_RISK_LEVEL_CRITICAL, RequiresConfirmation: true, Icon: conduitv2.SettingIcon_SETTING_ICON_WARNING},
			},
		},
	}
}

func hydrateCodexSettingValue(key, val string) *conduitv2.SettingValue {
	sv := &conduitv2.SettingValue{Key: key, Value: val, DisplayLabel: val}
	for _, desc := range codexSettingsDescriptors(conduitv2.ControlScope_CONTROL_SCOPE_SESSION_LIVE) {
		if desc.Key == key {
			for _, opt := range desc.Options {
				if opt.Value == val {
					sv.DisplayLabel = opt.Label
					sv.RiskLevel = opt.RiskLevel
					return sv
				}
			}
		}
	}
	return sv
}

func (a *Adapter) GetControlCatalog(ctx context.Context, req *conduitv2.GetControlCatalogRequest) (*conduitv2.ControlCatalog, error) {
	online := a.isOnline()
	scope := conduitv2.ControlScope_CONTROL_SCOPE_READ_ONLY
	slashScope := conduitv2.ControlScope_CONTROL_SCOPE_UNSUPPORTED
	if online {
		scope = conduitv2.ControlScope_CONTROL_SCOPE_SESSION_LIVE
		slashScope = conduitv2.ControlScope_CONTROL_SCOPE_SESSION_LIVE
	}

	// 1. Models (model/list -> models_cache.json -> config.toml custom model)
	var models []*conduitv2.ModelDescriptor
	if online {
		var mOut struct {
			Data []struct {
				ID                    string `json:"id"`
				Model                 string `json:"model"`
				DisplayName           string `json:"displayName"`
				Description           string `json:"description"`
				IsDefault             bool   `json:"isDefault"`
				DefaultReasoningEffort string `json:"defaultReasoningEffort"`
				SupportedEfforts      []struct {
					ReasoningEffort string `json:"reasoningEffort"`
					Description     string `json:"description"`
				} `json:"supportedReasoningEfforts"`
			} `json:"data"`
		}
		callCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		if err := a.rpc.Call(callCtx, "model/list", map[string]any{}, &mOut); err == nil {
			for _, m := range mOut.Data {
				mid := firstNonEmpty(m.Model, m.ID)
				if mid == "" {
					continue
				}
				var effs []*conduitv2.ReasoningEffortOption
				for _, e := range m.SupportedEfforts {
					if e.ReasoningEffort != "" {
						effs = append(effs, &conduitv2.ReasoningEffortOption{
							Id:          e.ReasoningEffort,
							Label:       strings.ToUpper(e.ReasoningEffort[:1]) + e.ReasoningEffort[1:],
							Description: e.Description,
						})
					}
				}
				models = append(models, &conduitv2.ModelDescriptor{
					ModelId:                mid,
					DisplayName:            firstNonEmpty(m.DisplayName, mid),
					Description:            m.Description,
					ReasoningEfforts:       effs,
					IsDefault:              m.IsDefault,
					Available:              true,
					DefaultReasoningEffort: m.DefaultReasoningEffort,
				})
			}
		}
		cancel()
	}
	if len(models) == 0 {
		models = LoadModelsCache(a.codexHome)
	}
	if a.tomlCfg.Model != "" {
		found := false
		for _, m := range models {
			if m.ModelId == a.tomlCfg.Model {
				found = true
				break
			}
		}
		if !found {
			models = append([]*conduitv2.ModelDescriptor{{
				ModelId:                a.tomlCfg.Model,
				DisplayName:            a.tomlCfg.Model,
				Description:            "config.toml custom model",
				IsDefault:              true,
				Available:              true,
				DefaultReasoningEffort: a.tomlCfg.Effort,
				ReasoningEfforts: []*conduitv2.ReasoningEffortOption{
					{Id: "low", Label: "Low"},
					{Id: "medium", Label: "Medium"},
					{Id: "high", Label: "High"},
				},
			}}, models...)
		}
	}

	// 2. Slash commands (skills/list + native Codex CONTROL_ACTION commands)
	var slashCmds []*conduitv2.SlashCommand
	if online {
		var sOut struct {
			Data []struct {
				Skills []struct {
					Name        string `json:"name"`
					Description string `json:"description"`
					Enabled     bool   `json:"enabled"`
				} `json:"skills"`
			} `json:"data"`
		}
		callCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		if err := a.rpc.Call(callCtx, "skills/list", map[string]any{}, &sOut); err == nil {
			for _, bucket := range sOut.Data {
				for _, sk := range bucket.Skills {
					if sk.Name == "" {
						continue
					}
					slashCmds = append(slashCmds, &conduitv2.SlashCommand{
						Name:          sk.Name,
						Description:   sk.Description,
						UsageHint:     "/" + sk.Name,
						ExecutionMode: conduitv2.SlashCommandExecutionMode_SLASH_COMMAND_EXECUTION_MODE_PROMPT_PREFIX,
						Behavior:      conduitv2.SlashCommandBehavior_SLASH_COMMAND_BEHAVIOR_FILL_COMPOSER,
						Source:        conduitv2.SlashCommandSource_SLASH_COMMAND_SOURCE_USER_SKILL,
						Available:     sk.Enabled,
					})
				}
			}
		}
		cancel()
	}
	slashCmds = append(slashCmds,
		&conduitv2.SlashCommand{
			Name: "compact", Description: "压缩当前 Codex 上下文", UsageHint: "/compact",
			ExecutionMode: conduitv2.SlashCommandExecutionMode_SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION,
			Behavior:      conduitv2.SlashCommandBehavior_SLASH_COMMAND_BEHAVIOR_IMMEDIATE_SEND,
			Source:        conduitv2.SlashCommandSource_SLASH_COMMAND_SOURCE_AGENT_BUILTIN, Available: online,
		},
		&conduitv2.SlashCommand{
			Name: "fork", Description: "从当前位置分叉出新的分支对话", UsageHint: "/fork",
			ExecutionMode: conduitv2.SlashCommandExecutionMode_SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION,
			Behavior:      conduitv2.SlashCommandBehavior_SLASH_COMMAND_BEHAVIOR_IMMEDIATE_SEND,
			Source:        conduitv2.SlashCommandSource_SLASH_COMMAND_SOURCE_AGENT_BUILTIN, Available: online,
		},
		&conduitv2.SlashCommand{
			Name: "review", Description: "启动 Codex 代码审阅模式", UsageHint: "/review [范围]",
			ExecutionMode: conduitv2.SlashCommandExecutionMode_SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION,
			Behavior:      conduitv2.SlashCommandBehavior_SLASH_COMMAND_BEHAVIOR_FILL_COMPOSER,
			Source:        conduitv2.SlashCommandSource_SLASH_COMMAND_SOURCE_AGENT_BUILTIN, Available: online,
		},
	)

	// 3. Context usage & 5h/7d rate limits (official -> local telemetry fallback)
	var ctxUsage *conduitv2.ContextUsageSnapshot
	if req.GetSessionId() != "" {
		a.mu.Lock()
		ctxUsage = a.contextUsage[req.GetSessionId()]
		rp := a.rolloutPaths[req.GetSessionId()]
		a.mu.Unlock()
		if ctxUsage == nil && rp != "" {
			ctxUsage = a.usageCache.ComputeContextUsage(rp)
		}
	}

	var officialRL *OfficialRateLimits
	if online {
		var rlOut struct {
			RateLimits          *OfficialRateLimits            `json:"rateLimits"`
			RateLimitsByLimitID map[string]*OfficialRateLimits `json:"rateLimitsByLimitId"`
			Primary             *OfficialRateWindow            `json:"primary"`
			Secondary           *OfficialRateWindow            `json:"secondary"`
		}
		callCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		if err := a.rpc.Call(callCtx, "account/rateLimits/read", map[string]any{}, &rlOut); err == nil {
			if rlOut.RateLimits != nil && (rlOut.RateLimits.Primary != nil || rlOut.RateLimits.Secondary != nil) {
				officialRL = rlOut.RateLimits
			} else if rlOut.Primary != nil || rlOut.Secondary != nil {
				officialRL = &OfficialRateLimits{Primary: rlOut.Primary, Secondary: rlOut.Secondary}
			} else if len(rlOut.RateLimitsByLimitID) > 0 {
				if preferred, ok := rlOut.RateLimitsByLimitID["codex"]; ok && preferred != nil && (preferred.Primary != nil || preferred.Secondary != nil) {
					officialRL = preferred
				} else {
					for _, bucket := range rlOut.RateLimitsByLimitID {
						if bucket != nil && (bucket.Primary != nil || bucket.Secondary != nil) {
							officialRL = bucket
							break
						}
					}
				}
			}
		}
		cancel()
	}
	if officialRL == nil && a.usageCache != nil {
		officialRL = a.usageCache.LatestRateLimitsFromRollouts(a.codexHome)
	}
	quotaWindows := a.usageCache.ComputeQuotaWindows(a.codexHome, officialRL, time.Now())

	cat := &conduitv2.ControlCatalog{
		AgentId:           AgentID,
		SessionId:         req.GetSessionId(),
		ModelScope:        scope,
		Models:            models,
		SlashCommandScope: slashScope,
		SlashCommands:     slashCmds,
		Settings:          codexSettingsDescriptors(scope),
		ContextUsage:      ctxUsage,
		QuotaWindows:      quotaWindows,
	}
	raw, _ := proto.Marshal(cat)
	sum := sha256.Sum256(raw)
	cat.Revision = hex.EncodeToString(sum[:8])
	return cat, nil
}

func (a *Adapter) UpdateSessionConfig(ctx context.Context, req *conduitv2.UpdateSessionConfigRequest) (*conduitv2.UpdateSessionConfigResponse, error) {
	a.mu.Lock()
	sess, ok := a.sessions[req.SessionId]
	if !ok {
		a.mu.Unlock()
		return nil, fmt.Errorf("codex session %q not found", req.SessionId)
	}
	if req.Model != nil && req.Model.ModelId != "" {
		sess.ActiveModel = &conduitv2.ModelSelection{
			ModelId:         req.Model.ModelId,
			ReasoningEffort: req.Model.ReasoningEffort,
			DisplayLabel:    formatModelLabel(req.Model.ModelId, req.Model.ReasoningEffort),
		}
	}
	for _, sv := range req.Settings {
		sess.ActiveSettings = upsertSetting(sess.ActiveSettings, hydrateCodexSettingValue(sv.Key, sv.Value))
	}
	rev := fmt.Sprintf("codex-rev-%d", time.Now().UnixNano())
	sess.ControlRevision = rev
	cloned := proto.Clone(sess).(*conduitv2.Session)
	a.mu.Unlock()

	return &conduitv2.UpdateSessionConfigResponse{
		Session:         cloned,
		ActiveModel:     cloned.ActiveModel,
		ActiveSettings:  cloned.ActiveSettings,
		ControlRevision: rev,
		Notice:          "Codex 会话配置已更新",
	}, nil
}

func (a *Adapter) ExecuteSlashCommand(ctx context.Context, req *conduitv2.ExecuteSlashCommandRequest) (*conduitv2.ExecuteSlashCommandResponse, error) {
	if !a.isOnline() {
		return nil, errors.New("codex app-server 未运行")
	}
	a.mu.Lock()
	sess, ok := a.sessions[req.SessionId]
	a.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("codex session %q not found", req.SessionId)
	}

	cmdName := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(req.CommandName), "/"))
	switch cmdName {
	case "compact":
		if err := a.rpc.Call(ctx, "thread/compact/start", map[string]any{"threadId": sess.NativeId}, nil); err != nil {
			return nil, err
		}
		return &conduitv2.ExecuteSlashCommandResponse{Accepted: true, Message: "已启动上下文压缩"}, nil

	case "fork":
		var out struct {
			Thread struct {
				ID    string `json:"id"`
				Title string `json:"title"`
			} `json:"thread"`
			ThreadID string `json:"threadId"`
		}
		if err := a.rpc.Call(ctx, "thread/fork", map[string]any{"threadId": sess.NativeId}, &out); err != nil {
			return nil, err
		}
		newTID := firstNonEmpty(out.Thread.ID, out.ThreadID, uuid.NewString())
		now := time.Now().UnixMilli()
		newSID := CanonicalSessionID(newTID)
		branch := &conduitv2.Session{
			SessionId:      newSID,
			AgentId:        AgentID,
			NativeId:       newTID,
			Origin:         conduitv2.SessionOrigin_SESSION_ORIGIN_MANAGED,
			Kind:           conduitv2.SessionKind_SESSION_KIND_BRANCH,
			Title:          firstNonEmpty(out.Thread.Title, "Fork of "+sess.Title),
			Project:        sess.Project,
			Activity:       &conduitv2.ActivityState{Status: conduitv2.SessionStatus_SESSION_STATUS_IDLE},
			ActiveModel:    sess.ActiveModel,
			ActiveSettings: sess.ActiveSettings,
			Capabilities:   onlineCapabilities(),
			Collaboration: &conduitv2.CollaborationSummary{
				ParentSessionId: sess.SessionId,
				RootSessionId:   sess.SessionId,
				ParentTitle:     sess.Title,
			},
			CreatedAtMs: now,
			UpdatedAtMs: now,
			Tags:        []string{"codex"},
		}
		a.mu.Lock()
		a.sessions[newSID] = branch
		a.hydrated[newSID] = true
		a.mu.Unlock()
		return &conduitv2.ExecuteSlashCommandResponse{
			Accepted:       true,
			Message:        "已创建分支对话",
			CreatedSession: branch,
		}, nil

	case "review":
		params := map[string]any{"threadId": sess.NativeId}
		if strings.TrimSpace(req.Arguments) != "" {
			params["target"] = strings.TrimSpace(req.Arguments)
		}
		if err := a.rpc.Call(ctx, "review/start", params, nil); err != nil {
			return nil, err
		}
		return &conduitv2.ExecuteSlashCommandResponse{Accepted: true, Message: "已启动代码审阅"}, nil

	default:
		prompt := "/" + cmdName
		if strings.TrimSpace(req.Arguments) != "" {
			prompt += " " + strings.TrimSpace(req.Arguments)
		}
		tid, err := a.SendTurn(ctx, req.SessionId, &conduitv2.SendTurnRequest{SessionId: req.SessionId, Prompt: prompt})
		if err != nil {
			return nil, err
		}
		return &conduitv2.ExecuteSlashCommandResponse{Accepted: true, Message: "已发送 /" + cmdName, TurnId: tid}, nil
	}
}

// --- JSON-RPC Notification & Approval Request Handlers ---

func (a *Adapter) handleNotification(method string, params json.RawMessage) {
	if a.sink == nil {
		return
	}
	var p map[string]any
	if json.Unmarshal(params, &p) != nil {
		return
	}
	threadID := strFromMap(p, "threadId", "thread_id")
	if threadID == "" {
		return
	}
	sid := CanonicalSessionID(threadID)
	turnID := strFromMap(p, "turnId", "turn_id")
	itemID := strFromMap(p, "itemId", "item_id")
	now := time.Now().UnixMilli()

	switch method {
	case "item/agentMessage/delta":
		delta := strFromMap(p, "delta", "text")
		if itemID == "" {
			itemID = "codex-md-" + turnID
		}
		_, _ = a.sink.PublishEvent(&conduitv2.SessionEvent{
			SchemaVersion: 1, SessionId: sid, TsMs: now, TurnId: turnID, ItemId: itemID,
			Payload: &conduitv2.SessionEvent_ItemDelta{
				ItemDelta: &conduitv2.ItemDeltaEvent{ItemId: itemID, Kind: conduitv2.ItemKind_ITEM_KIND_MARKDOWN, TextDelta: delta},
			},
		})

	case "item/reasoning/summaryTextDelta":
		delta := strFromMap(p, "delta", "text")
		if itemID == "" {
			itemID = "codex-thk-" + turnID
		}
		_, _ = a.sink.PublishEvent(&conduitv2.SessionEvent{
			SchemaVersion: 1, SessionId: sid, TsMs: now, TurnId: turnID, ItemId: itemID,
			Payload: &conduitv2.SessionEvent_ItemDelta{
				ItemDelta: &conduitv2.ItemDeltaEvent{ItemId: itemID, Kind: conduitv2.ItemKind_ITEM_KIND_THINKING, TextDelta: delta},
			},
		})

	case "item/commandExecution/outputDelta":
		delta := strFromMap(p, "delta", "output")
		if itemID == "" {
			itemID = "codex-term-" + turnID
		}
		_, _ = a.sink.PublishEvent(&conduitv2.SessionEvent{
			SchemaVersion: 1, SessionId: sid, TsMs: now, TurnId: turnID, ItemId: itemID,
			Payload: &conduitv2.SessionEvent_ItemDelta{
				ItemDelta: &conduitv2.ItemDeltaEvent{ItemId: itemID, Kind: conduitv2.ItemKind_ITEM_KIND_TERMINAL_OUTPUT, TerminalChunk: delta},
			},
		})

	case "item/completed":
		if rawItem, ok := p["item"].(map[string]any); ok {
			it := mapCodexItemToL1(
				strFromMap(rawItem, "id"),
				turnID,
				strFromMap(rawItem, "type"),
				strFromMap(rawItem, "text", "content"),
				strFromMap(rawItem, "command"),
				strFromMap(rawItem, "output"),
				strFromMap(rawItem, "diff"),
				strFromMap(rawItem, "path"),
				now,
			)
			if it != nil {
				_, _ = a.sink.PublishEvent(&conduitv2.SessionEvent{
					SchemaVersion: 1, SessionId: sid, TsMs: now, TurnId: turnID, ItemId: it.ItemId,
					Payload: &conduitv2.SessionEvent_ItemCompleted{
						ItemCompleted: &conduitv2.ItemCompletedEvent{Item: it},
					},
				})
			}
		}

	case "turn/completed":
		statusStr := strFromMap(p, "status")
		errMsg := strFromMap(p, "error")
		nextStatus := conduitv2.SessionStatus_SESSION_STATUS_IDLE
		if strings.EqualFold(statusStr, "interrupted") || strings.EqualFold(statusStr, "cancelled") {
			nextStatus = conduitv2.SessionStatus_SESSION_STATUS_CANCELLED
		} else if errMsg != "" {
			nextStatus = conduitv2.SessionStatus_SESSION_STATUS_ERROR
		}
		a.mu.Lock()
		delete(a.activeTurns, sid)
		if s, ok := a.sessions[sid]; ok {
			if s.Activity == nil {
				s.Activity = &conduitv2.ActivityState{}
			}
			s.Activity.Status = nextStatus
			s.Activity.StartedAtMs = 0
		}
		a.mu.Unlock()
		_, _ = a.sink.PublishEvent(&conduitv2.SessionEvent{
			SchemaVersion: 1, SessionId: sid, TsMs: now, TurnId: turnID,
			Payload: &conduitv2.SessionEvent_TurnCompleted{
				TurnCompleted: &conduitv2.TurnCompletedEvent{
					TurnId:            turnID,
					TerminationReason: firstNonEmpty(statusStr, "completed"),
					ErrorMessage:      errMsg,
				},
			},
		})
		_ = a.sink.UpdateSessionStatus(sid, nextStatus, "codex turn completed")

	case "thread/tokenUsage/updated":
		var tu struct {
			ModelContextWindow int64 `json:"modelContextWindow"`
			Last               *struct {
				InputTokens           int64 `json:"inputTokens"`
				CachedInputTokens     int64 `json:"cachedInputTokens"`
				OutputTokens          int64 `json:"outputTokens"`
				ReasoningOutputTokens int64 `json:"reasoningOutputTokens"`
			} `json:"last"`
		}
		if json.Unmarshal(params, &tu) == nil && tu.Last != nil {
			win := tu.ModelContextWindow
			if win <= 0 {
				win = 272000
			}
			used, uncached := splitOpenAIInputTokens(tu.Last.InputTokens, tu.Last.CachedInputTokens)
			rem := max(int64(0), win-used)
			pct := float64(used) * 100.0 / float64(win)
			if pct > 100 {
				pct = 100
			}
			a.mu.Lock()
			a.contextUsage[sid] = &conduitv2.ContextUsageSnapshot{
				ContextWindowTokens: win,
				UsedTokens:          used,
				RemainingTokens:     rem,
				UsedPercent:         pct,
				RemainingPercent:    max(0.0, 100.0-pct),
				InputTokens:         uncached,
				CacheReadTokens:     tu.Last.CachedInputTokens,
				OutputTokens:        tu.Last.OutputTokens,
				ReasoningTokens:     tu.Last.ReasoningOutputTokens,
				HasReasoningTokens:  true,
				IsWindowEstimated:   tu.ModelContextWindow <= 0,
			}
			a.mu.Unlock()
		}
	}
}

func (a *Adapter) handleServerRequest(id json.RawMessage, method string, params json.RawMessage) {
	if a.sink == nil {
		_ = a.rpc.Respond(id, map[string]string{"decision": "decline"}, nil)
		return
	}
	var p map[string]any
	_ = json.Unmarshal(params, &p)
	threadID := strFromMap(p, "threadId", "thread_id")
	sid := CanonicalSessionID(threadID)

	var kind conduitv2.ApprovalKind
	var risk conduitv2.RiskLevel
	title := "Codex Approval"
	cmdLine := strFromMap(p, "command", "commandLine")
	filePath := strFromMap(p, "path", "filePath")

	switch method {
	case "item/commandExecution/requestApproval":
		kind = conduitv2.ApprovalKind_APPROVAL_KIND_SHELL_EXEC
		risk = conduitv2.RiskLevel_RISK_LEVEL_HIGH
		title = "Codex 请求执行命令"
	case "item/fileChange/requestApproval":
		kind = conduitv2.ApprovalKind_APPROVAL_KIND_FILE_WRITE
		risk = conduitv2.RiskLevel_RISK_LEVEL_MEDIUM
		title = "Codex 请求修改文件"
	case "item/permissions/requestApproval":
		kind = conduitv2.ApprovalKind_APPROVAL_KIND_GENERIC_TOOL
		risk = conduitv2.RiskLevel_RISK_LEVEL_HIGH
		title = "Codex 请求额外权限"
	default:
		_ = a.rpc.Respond(id, map[string]string{"decision": "decline"}, nil)
		return
	}

	apprID := "codex-appr-" + uuid.NewString()[:8]
	now := time.Now().UnixMilli()
	ch := make(chan *conduitv2.Approval, 1)
	a.mu.Lock()
	a.pendingApprovals[apprID] = &pendingApprovalReq{rpcID: id, ch: ch}
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		delete(a.pendingApprovals, apprID)
		a.mu.Unlock()
	}()

	appr := &conduitv2.Approval{
		ApprovalId:  apprID,
		SessionId:   sid,
		TurnId:      strFromMap(p, "turnId", "turn_id"),
		ToolCallId:  strFromMap(p, "itemId", "item_id"),
		ToolName:    method,
		Kind:        kind,
		RiskLevel:   risk,
		Title:       title,
		Summary:     firstNonEmpty(strFromMap(p, "reason"), title),
		CommandLine: cmdLine,
		FilePath:    filePath,
		DetailJson:  string(params),
		AllowedActions: []conduitv2.ApprovalAction{
			conduitv2.ApprovalAction_APPROVAL_ACTION_APPROVE_ONCE,
			conduitv2.ApprovalAction_APPROVAL_ACTION_APPROVE_SESSION,
			conduitv2.ApprovalAction_APPROVAL_ACTION_REJECT,
		},
		State:       conduitv2.ApprovalState_APPROVAL_STATE_PENDING,
		Version:     1,
		CreatedAtMs: now,
		ExpiresAtMs: now + a.cfg.ApprovalTimeout.Milliseconds(),
	}
	if _, err := a.sink.RequestApproval(appr); err != nil {
		_ = a.rpc.Respond(id, map[string]string{"decision": "decline"}, nil)
		return
	}
	_ = a.sink.UpdateSessionStatus(sid, conduitv2.SessionStatus_SESSION_STATUS_WAITING_APPROVAL, "waiting for codex approval")

	timer := time.NewTimer(a.cfg.ApprovalTimeout)
	defer timer.Stop()

	rpc := a.rpc
	var rpcDone <-chan struct{}
	if rpc != nil {
		rpcDone = rpc.Done()
	}

	select {
	case resolved := <-ch:
		_ = a.sink.UpdateSessionStatus(sid, conduitv2.SessionStatus_SESSION_STATUS_RUNNING, "codex approval resolved")
		decision := "decline"
		if resolved.State == conduitv2.ApprovalState_APPROVAL_STATE_APPROVED {
			decision = "accept"
		}
		if rpc != nil {
			_ = rpc.Respond(id, map[string]string{"decision": decision}, nil)
		}
	case <-rpcDone:
		_, _ = a.sink.ExpireApproval(apprID, conduitv2.ApprovalState_APPROVAL_STATE_CANCELLED, "Codex app-server disconnected")
	case <-timer.C:
		_, _ = a.sink.ExpireApproval(apprID, conduitv2.ApprovalState_APPROVAL_STATE_TIMED_OUT, "Codex approval timed out")
		if rpc != nil {
			_ = rpc.Respond(id, map[string]string{"decision": "decline"}, nil)
		}
	}
}

// ClassifyCodexProject maps a Codex thread cwd to a normalized project_id/project_name,
// returning ("", "") for empty paths, drive roots, user home / generic folders, and
// Codex Desktop temporary chat folders (<Home>/Documents/Codex/...).
func ClassifyCodexProject(cwd string) (projectID, projectName string) {
	raw := strings.TrimSpace(cwd)
	if raw == "" {
		return "", ""
	}
	clean := filepath.Clean(raw)
	if clean == "." || clean == "/" || clean == `\` || len(clean) <= 3 && strings.HasSuffix(clean, `\`) {
		return "", ""
	}
	norm := strings.ToLower(filepath.ToSlash(clean))
	norm = strings.TrimRight(norm, "/")
	if norm == "" || (len(norm) == 2 && norm[1] == ':') {
		return "", ""
	}

	if home, err := os.UserHomeDir(); err == nil && home != "" {
		homeNorm := strings.TrimRight(strings.ToLower(filepath.ToSlash(filepath.Clean(home))), "/")
		if norm == homeNorm {
			return "", ""
		}
		for _, generic := range []string{"/desktop", "/downloads", "/documents", "/temp", "/appdata"} {
			if norm == homeNorm+generic {
				return "", ""
			}
		}
		codexDocs := homeNorm + "/documents/codex"
		if norm == codexDocs || strings.HasPrefix(norm, codexDocs+"/") {
			return "", ""
		}
	}
	// Also filter generic Temp/tmp directories or any /documents/codex/ path regardless of home env.
	if strings.Contains(norm, "/documents/codex/") || strings.HasSuffix(norm, "/documents/codex") ||
		strings.HasSuffix(norm, "/temp") || strings.HasSuffix(norm, "/tmp") {
		return "", ""
	}

	name := filepath.Base(clean)
	if name == "" || name == "." || name == "/" || name == `\` {
		return "", ""
	}
	return "cwd:" + norm, name
}

func buildCodexProjectRef(cwd string) *conduitv2.ProjectRef {
	cleanCwd := strings.TrimSpace(cwd)
	pid, pname := ClassifyCodexProject(cleanCwd)
	if cleanCwd == "" && pid == "" {
		return nil
	}
	return &conduitv2.ProjectRef{
		ProjectId:     pid,
		ProjectName:   pname,
		WorkspaceRoot: cleanCwd,
	}
}

// CollectUsageRecords implements adapter.UsageStatsProvider using the cached rollout telemetry scanner.
func (a *Adapter) CollectUsageRecords(ctx context.Context, sinceMs int64) ([]adapter.UsageRecord, error) {
	if a.codexHome == "" || a.usageCache == nil {
		return nil, nil
	}
	a.mu.Lock()
	byRollout := make(map[string]struct{ sid, title string }, len(a.rolloutPaths))
	for sid, rp := range a.rolloutPaths {
		title := sid
		if s, ok := a.sessions[sid]; ok && s.Title != "" {
			title = s.Title
		}
		byRollout[strings.ToLower(filepath.Clean(rp))] = struct{ sid, title string }{sid: sid, title: title}
	}
	a.mu.Unlock()

	return a.usageCache.CollectUsageRecords(a.codexHome, sinceMs, func(rolloutPath string) (string, string) {
		if info, ok := byRollout[strings.ToLower(filepath.Clean(rolloutPath))]; ok {
			return info.sid, info.title
		}
		base := strings.TrimSuffix(filepath.Base(rolloutPath), filepath.Ext(rolloutPath))
		return "", base
	}), nil
}

// --- Helpers ---

func mapCodexItemToL1(id, turnID, typ, text, cmd, output, diff, path string, tsMs int64) *conduitv2.Item {
	if id == "" {
		id = "codex-it-" + uuid.NewString()[:8]
	}
	switch strings.ToLower(typ) {
	case "usermessage", "user_message":
		return &conduitv2.Item{ItemId: id, TurnId: turnID, Kind: conduitv2.ItemKind_ITEM_KIND_USER_MESSAGE, Status: conduitv2.ItemStatus_ITEM_STATUS_COMPLETED, Text: text, StartedAtMs: tsMs, UpdatedAtMs: tsMs}
	case "agentmessage", "agent_message", "assistant":
		return &conduitv2.Item{ItemId: id, TurnId: turnID, Kind: conduitv2.ItemKind_ITEM_KIND_MARKDOWN, Status: conduitv2.ItemStatus_ITEM_STATUS_COMPLETED, Text: text, StartedAtMs: tsMs, UpdatedAtMs: tsMs}
	case "reasoning", "thinking":
		return &conduitv2.Item{ItemId: id, TurnId: turnID, Kind: conduitv2.ItemKind_ITEM_KIND_THINKING, Status: conduitv2.ItemStatus_ITEM_STATUS_COMPLETED, Text: text, StartedAtMs: tsMs, UpdatedAtMs: tsMs}
	case "commandexecution", "command_execution":
		return &conduitv2.Item{
			ItemId: id, TurnId: turnID, Kind: conduitv2.ItemKind_ITEM_KIND_TERMINAL_OUTPUT, Status: conduitv2.ItemStatus_ITEM_STATUS_COMPLETED, StartedAtMs: tsMs, UpdatedAtMs: tsMs,
			Terminal: &conduitv2.TerminalOutputData{CommandLine: cmd, ChunkText: output},
		}
	case "filechange", "file_change":
		return &conduitv2.Item{
			ItemId: id, TurnId: turnID, Kind: conduitv2.ItemKind_ITEM_KIND_FILE_DIFF, Status: conduitv2.ItemStatus_ITEM_STATUS_COMPLETED, StartedAtMs: tsMs, UpdatedAtMs: tsMs,
			FileDiff: &conduitv2.FileDiffData{FilePath: path, UnifiedDiff: diff, ChangeType: conduitv2.FileChangeType_FILE_CHANGE_TYPE_MODIFY},
		}
	default:
		if text == "" {
			return nil
		}
		return &conduitv2.Item{ItemId: id, TurnId: turnID, Kind: conduitv2.ItemKind_ITEM_KIND_MARKDOWN, Status: conduitv2.ItemStatus_ITEM_STATUS_COMPLETED, Text: text, StartedAtMs: tsMs, UpdatedAtMs: tsMs}
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func strFromMap(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

func normalizeEpochMs(v int64) int64 {
	if v > 0 && v < 1e12 {
		return v * 1000
	}
	return v
}

func formatModelLabel(model, effort string) string {
	if effort == "" {
		return model
	}
	return fmt.Sprintf("%s · %s", model, strings.ToUpper(effort[:1])+effort[1:])
}

func upsertSetting(list []*conduitv2.SettingValue, sv *conduitv2.SettingValue) []*conduitv2.SettingValue {
	if sv == nil || sv.Key == "" {
		return list
	}
	cp := proto.Clone(sv).(*conduitv2.SettingValue)
	for i, existing := range list {
		if existing.Key == cp.Key {
			list[i] = cp
			return list
		}
	}
	return append(list, cp)
}

func getSettingValue(list []*conduitv2.SettingValue, key, fallback string) string {
	for _, sv := range list {
		if sv.Key == key && sv.Value != "" {
			return sv.Value
		}
	}
	return fallback
}
