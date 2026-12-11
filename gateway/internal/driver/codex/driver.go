package codex

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/fsx"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
)

const AgentID = "codex"

// VerifiedRPCMethods is the static allowlist of verified codex app-server JSON-RPC methods (#534/#535).
var VerifiedRPCMethods = map[string]bool{
	"initialize":              true,
	"account/read":            true,
	"account/rateLimits/read": true,
	"account/login/start":     true,
	"account/login/cancel":    true,
	"model/list":              true,
	"thread/list":             true,
	"thread/start":            true,
	"thread/resume":           true,
	"thread/read":             true,
	"thread/fork":             true,
	"thread/archive":          true,
	"thread/compact/start":    true,
	"turn/start":              true,
	"turn/steer":              true,
	"turn/interrupt":          true,
	"review/start":            true,
}

type Config struct {
	BinaryPath      string
	ApprovalTimeout time.Duration
}

type Driver struct {
	cfg Config
}

func New(cfg Config) *Driver {
	if cfg.ApprovalTimeout <= 0 {
		cfg.ApprovalTimeout = 5 * time.Minute
	}
	return &Driver{cfg: cfg}
}

func (d *Driver) ID() string { return AgentID }

func (d *Driver) Capabilities() model.Capabilities {
	return model.Capabilities{
		InteractiveApproval:   model.ApprovalCapabilityNativeRPC,
		StreamingGranularity:  model.StreamingGranularityToken,
		StructuredDiff:        true,
		Artifacts:             true,
		Interrupt:             model.InterruptCapabilityGracefulRPC,
		Steer:                 true,
		SendMessage:           true,
		CreateSession:         true,
		AttachExistingDesktop: true,
		HistoryPagination:     true,
		MessageQueue:          true,
		FileAccess:            true,
		CanRenameSession:      true,
		CanPinSession:         true,
		CanArchiveSession:     true,
		CanDeleteSession:      true,
		ModelScope:            model.ControlScopeNextTurn,
		SlashCommandScope:     model.ControlScopeSessionLive,
		PermissionScope:       model.ControlScopeNextTurn,
		SupportedAttachments:  []string{"image/png", "image/jpeg", "image/webp", "image/gif", "*/*"},
		AccountSwitchMode:     model.AccountSwitchModePort,
		DeviceCodeLogin:       true,
		APIKeyProfile:         true,
		OAuthHomeProfile:      true,
		TurnLifecycleEvents:   true,
	}
}

func (d *Driver) Info() model.AgentInfo {
	bin := DiscoverCodexBinary(d.cfg.BinaryPath, ResolveCodexHome(""))
	avail := bin != ""
	reason := ""
	if !avail {
		reason = "未检测到 codex CLI，请安装 Codex CLI 或设置 CONDUIT_CODEX_BIN"
	}
	return model.AgentInfo{
		AgentID:             AgentID,
		DisplayName:         "Codex",
		Version:             "v3",
		Available:           avail,
		UnavailableReason:   reason,
		DefaultAccountID:    "codex/default",
		DefaultCapabilities: d.Capabilities(),
	}
}

func (d *Driver) OpenRuntime(ctx context.Context, env driver.AccountEnv) (driver.Runtime, error) {
	home := env.HomeDir
	if home == "" {
		home = ResolveCodexHome("")
	}
	if env.Kind == model.AccountKindAPIKey {
		if err := EnsureAPIKeyHome(home, env.BaseURL); err != nil {
			return nil, err
		}
	}
	bin := DiscoverCodexBinary(d.cfg.BinaryPath, home)
	if bin == "" {
		return nil, model.NewError(model.ErrorCodeAgentUnavailable, "codex CLI binary not found")
	}
	return &Runtime{
		driver:  d,
		env:     env,
		homeDir: home,
		binary:  bin,
		pendingApprovals: make(map[string]json.RawMessage),
		pendingInputs:    make(map[string]json.RawMessage),
		loginSessions:    make(map[string]*codexLoginSession),
		threadToSession:  make(map[string]string),
		threadModels:     make(map[string]string),
		activeRPCTurns:   make(map[string]bool),
		hotSessions:      make(map[string]bool),
		rolloutOffsets:   make(map[string]int64),
		stopCh:           make(chan struct{}),
	}, nil
}

// ColdDiscover scans rollout files on disk without launching a codex app-server process.
func (d *Driver) ColdDiscover(ctx context.Context, env driver.AccountEnv) ([]model.FactSessionDiscovered, error) {
	home := env.HomeDir
	if home == "" {
		home = ResolveCodexHome("")
	}
	metas := ScanRolloutFiles(home, 80)
	now := time.Now().UnixMilli()
	caps := d.Capabilities()
	out := make([]model.FactSessionDiscovered, 0, len(metas))
	for _, m := range metas {
		title := m.Title
		if title == "" {
			title = m.ThreadID
		}
		kind := model.SessionKindUser
		if m.ForkedFromID != "" {
			kind = model.SessionKindBranch
		}
		out = append(out, model.FactSessionDiscovered{
			FactMeta:      model.FactMeta{SID: CanonicalSessionID(m.ThreadID), TsMs: now},
			AgentID:       AgentID,
			AccountID:     env.AccountID,
			NativeID:      m.ThreadID,
			Title:         title,
			WorkspaceRoot: m.Cwd,
			Origin:        model.SessionOriginAttached,
			Kind:          kind,
			ForkedFromID:  m.ForkedFromID,
			Capabilities:    &caps,
			CreatedAtMs:     m.CreatedAtMs,
			UpdatedAtMs:     m.UpdatedAtMs,
			HasOlderHistory: true,
			AccountScoped:   m.AccountScoped,
		})
	}
	return out, nil
}

// PortHistory implements the #360 P0 rule:
// - If rollout payload.account_scoped == true -> skip PORT, return Result="account_scoped_rebind" so kernel goes straight to REBIND.
// - Otherwise atomically copy rollout JSONL into target CODEX_HOME/sessions/YYYY/MM/DD/ so target runtime can thread/resume{threadId}.
func (d *Driver) PortHistory(ctx context.Context, req driver.PortHistoryReq) (driver.PortHistoryResult, error) {
	fromHome := req.FromAccount.HomeDir
	if fromHome == "" {
		fromHome = ResolveCodexHome("")
	}
	toHome := req.ToAccount.HomeDir
	if toHome == "" {
		return driver.PortHistoryResult{Attempted: false, Result: "missing_target_home"}, nil
	}
	meta, err := FindRolloutByThreadID(fromHome, req.NativeID)
	if err != nil {
		return driver.PortHistoryResult{Attempted: false, Result: "rollout_not_found"}, nil
	}
	if meta.AccountScoped != nil && *meta.AccountScoped {
		return driver.PortHistoryResult{Attempted: false, Result: "account_scoped_rebind"}, nil
	}
	t := time.Now()
	if meta.CreatedAtMs > 0 {
		t = time.UnixMilli(meta.CreatedAtMs)
	}
	dstDir := filepath.Join(toHome, "sessions", t.Format("2006"), t.Format("01"), t.Format("02"))
	dstPath := filepath.Join(dstDir, filepath.Base(meta.Path))
	if err := fsx.CopyFileAtomic(meta.Path, dstPath, 0o600); err != nil {
		return driver.PortHistoryResult{Attempted: true, Result: "copy_failed:" + err.Error()}, err
	}
	return driver.PortHistoryResult{
		PortedNativeID: req.NativeID,
		Attempted:      true,
		Result:         "copied",
	}, nil
}

func (d *Driver) RegisterHooks(mux driver.HTTPRegistrar, sink driver.FactSink) {}

// BackfillUsage scans Codex rollout JSONLs modified within sinceMs (e.g. 30d) for token_count
// events and returns idempotent UsageLedgerEntry rows (#388 #3).
func (d *Driver) BackfillUsage(ctx context.Context, env driver.AccountEnv, sinceMs int64) []model.UsageLedgerEntry {
	home := env.HomeDir
	if home == "" {
		home = ResolveCodexHome("")
	}
	return ScanRolloutUsage(home, env.AccountID, sinceMs)
}

func CanonicalSessionID(threadID string) string {
	return AgentID + ":" + threadID
}

// Runtime manages one live `codex app-server` instance bound to a single AccountEnv (CODEX_HOME).
type Runtime struct {
	driver  *Driver
	env     driver.AccountEnv
	homeDir string
	binary  string

	mu               sync.Mutex
	rtCtx            context.Context
	rpc              *RPCClient
	sink             driver.FactSink
	pendingApprovals map[string]json.RawMessage
	pendingInputs    map[string]json.RawMessage
	loginSessions    map[string]*codexLoginSession
	threadToSession  map[string]string
	threadModels     map[string]string
	activeRPCTurns   map[string]bool
	hotSessions      map[string]bool
	rolloutOffsets   map[string]int64
	stopCh           chan struct{}
	stopped          bool
}

// SetHotSessions accepts kernel hot-session native thread IDs for desktop rollout tailing (#459 M5).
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
	r.stopped = false
	r.mu.Unlock()
	// #459 M5: Start lightweight 2s rollout tailer to observe desktop-initiated Codex turns.
	go r.rolloutPollLoop(ctx)
	return r.ensureRPC(ctx)
}

func (r *Runtime) rolloutPollLoop(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.stopCh:
			return
		case <-ticker.C:
			r.rolloutPollOnce()
		}
	}
}

func (r *Runtime) rolloutPollOnce() {
	r.mu.Lock()
	sink := r.sink
	hot := make(map[string]bool, len(r.hotSessions))
	for id := range r.hotSessions {
		hot[id] = true
	}
	r.mu.Unlock()
	if sink == nil || r.homeDir == "" {
		return
	}
	cutoffMs := time.Now().Add(-15 * time.Minute).UnixMilli()
	metas := ScanRolloutFiles(r.homeDir, 30)
	for _, m := range metas {
		if m.ThreadID == "" || m.Path == "" {
			continue
		}
		if !hot[m.ThreadID] && m.UpdatedAtMs < cutoffMs {
			continue
		}
		info, err := os.Stat(m.Path)
		if err != nil || info.IsDir() {
			continue
		}
		r.mu.Lock()
		inRPC := r.activeRPCTurns[m.ThreadID]
		off, init := r.rolloutOffsets[m.ThreadID]
		if !init {
			r.rolloutOffsets[m.ThreadID] = info.Size()
			r.mu.Unlock()
			// #466 P1-2: On first encounter of a rollout file (e.g. gateway started mid-desktop-turn),
			// scan the last 256 KiB to derive current level state (Busy if task_started && mtime <= 10m).
			if !inRPC && ScanRolloutTailActivity(m.Path, time.Now()) == model.ActivityBusy {
				sink(model.FactActivityObserved{
					FactMeta:      model.FactMeta{SID: r.resolveSessionID(m.ThreadID), TsMs: time.Now().UnixMilli()},
					AgentID:       AgentID,
					AccountID:     r.env.AccountID,
					SourceQuality: model.ActivityQualityLifecycle,
					State:         model.ActivityBusy,
					Reason:        "桌面端运行中",
				})
			}
			continue
		}
		if inRPC {
			// #459 M5: Ignore rollout task events & items while our own RPC turn is active on this thread!
			r.rolloutOffsets[m.ThreadID] = info.Size()
			r.mu.Unlock()
			continue
		}
		r.mu.Unlock()

		if info.Size() <= off {
			// #466 P1-2: If hot thread has not written to rollout for >10m, emit Idle so crashed desktop turns clear!
			if hot[m.ThreadID] && time.Since(info.ModTime()) > 10*time.Minute {
				sink(model.FactActivityObserved{
					FactMeta:      model.FactMeta{SID: r.resolveSessionID(m.ThreadID), TsMs: time.Now().UnixMilli()},
					AgentID:       AgentID,
					AccountID:     r.env.AccountID,
					SourceQuality: model.ActivityQualityLifecycle,
					State:         model.ActivityIdle,
				})
			}
			continue
		}
		sid := r.resolveSessionID(m.ThreadID)
		act, items, newOff := TailRolloutFromOffset(m.Path, sid, m.ThreadID, off)
		if newOff != off {
			r.mu.Lock()
			r.rolloutOffsets[m.ThreadID] = newOff
			r.mu.Unlock()
		}
		now := time.Now().UnixMilli()
		for _, it := range items {
			sink(model.FactItemUpsert{FactMeta: model.FactMeta{SID: sid, TsMs: now}, Item: it})
		}
		if act != nil {
			act.AccountID = r.env.AccountID
			sink(*act)
		}
	}
}

func (r *Runtime) ensureRPC(callerCtx context.Context) error {
	r.mu.Lock()
	if r.rpc != nil {
		select {
		case <-r.rpc.Done():
			r.rpc = nil
		default:
			r.mu.Unlock()
			return nil
		}
	}
	procCtx := r.rtCtx
	r.mu.Unlock()
	if procCtx == nil {
		procCtx = context.Background()
	}

	var extraEnv []string
	if r.env.Kind == model.AccountKindAPIKey && r.env.APIKey != "" {
		extraEnv = append(extraEnv, "OPENAI_API_KEY="+r.env.APIKey)
		if r.env.BaseURL != "" {
			extraEnv = append(extraEnv, "OPENAI_BASE_URL="+r.env.BaseURL)
		}
	}

	// #432 P0-1: Bind codex app-server subprocess to long-lived rtCtx (poolCtx), NEVER short-lived callerCtx!
	rpc, err := StartStdioAppServer(procCtx, r.binary, r.homeDir, extraEnv, r.handleNotification, r.handleServerRequest)
	if err != nil {
		return err
	}

	initBase := callerCtx
	if initBase == nil {
		initBase = procCtx
	}
	initCtx, cancel := context.WithTimeout(initBase, 15*time.Second)
	defer cancel()
	var initRes map[string]any
	if err := rpc.Call(initCtx, "initialize", map[string]any{
		"clientInfo": map[string]any{
			"name":    "conduit-gateway",
			"version": "3.0.0",
		},
	}, &initRes); err != nil {
		_ = rpc.Close()
		return fmt.Errorf("codex initialize: %w", err)
	}
	_ = rpc.Notify("initialized", map[string]any{})

	// #459 M4: Register unexpected process exit callback to emit FactRuntimeLost!
	rpc.SetOnUnexpectedExit(func(exitErr error) {
		r.mu.Lock()
		if r.rpc == rpc {
			r.rpc = nil
		}
		for k := range r.activeRPCTurns {
			delete(r.activeRPCTurns, k)
		}
		for k := range r.pendingInputs {
			delete(r.pendingInputs, k)
		}
		stopped := r.stopped
		r.mu.Unlock()
		if !stopped {
			r.emitFact(model.FactRuntimeLost{
				FactMeta:  model.FactMeta{TsMs: time.Now().UnixMilli()},
				AgentID:   AgentID,
				AccountID: r.env.AccountID,
				Reason:    "Codex 进程意外退出",
			})
		}
	})

	r.mu.Lock()
	if r.stopped {
		r.mu.Unlock()
		_ = rpc.Close()
		return model.NewError(model.ErrorCodeAgentUnavailable, "codex runtime stopped")
	}
	if r.rpc != nil {
		select {
		case <-r.rpc.Done():
			r.rpc = rpc
			r.mu.Unlock()
			return nil
		default:
			r.mu.Unlock()
			_ = rpc.Close()
			return nil
		}
	}
	r.rpc = rpc
	r.mu.Unlock()
	return nil
}

// ReleaseIdle closes only the codex app-server subprocess on pool idle reap while keeping
// the Runtime and its lightweight rollout poller alive (#466 P1-3).
func (r *Runtime) ReleaseIdle() error {
	r.mu.Lock()
	rpc := r.rpc
	r.rpc = nil
	r.mu.Unlock()
	if rpc != nil {
		return rpc.Close()
	}
	return nil
}

func (r *Runtime) Stop() error {
	r.mu.Lock()
	if !r.stopped {
		r.stopped = true
		if r.stopCh != nil {
			close(r.stopCh)
		}
	}
	rpc := r.rpc
	r.rpc = nil
	r.mu.Unlock()
	if rpc != nil {
		return rpc.Close()
	}
	return nil
}

func (r *Runtime) Health(ctx context.Context) (model.AccountState, string, string, string) {
	if err := r.ensureRPC(ctx); err != nil {
		return model.AccountStateError, err.Error(), "", ""
	}
	var resp struct {
		Account *struct {
			Type          string `json:"type"`
			Email         string `json:"email"`
			PlanType      string `json:"planType"`
			WorkspaceName string `json:"workspaceName"`
		} `json:"account"`
		RequiresOpenaiAuth bool `json:"requiresOpenaiAuth"`
	}
	callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if err := r.rpc.Call(callCtx, "account/read", map[string]any{}, &resp); err != nil {
		if r.env.Kind == model.AccountKindAPIKey && r.env.APIKey != "" {
			return model.AccountStateReady, "", "api_key", r.env.BaseURL
		}
		return model.AccountStateError, err.Error(), "", ""
	}
	if resp.Account == nil {
		if r.env.Kind == model.AccountKindAPIKey && r.env.APIKey != "" {
			return model.AccountStateReady, "", "api_key", r.env.BaseURL
		}
		if resp.RequiresOpenaiAuth {
			return model.AccountStateLoggedOut, "需要登录 Codex 账号", "", ""
		}
		return model.AccountStateReady, "", "", ""
	}
	hint := resp.Account.Email
	if hint == "" {
		hint = resp.Account.WorkspaceName
	}
	return model.AccountStateReady, "", resp.Account.PlanType, hint
}

func (r *Runtime) Discover(ctx context.Context) ([]model.FactSessionDiscovered, error) {
	if err := r.ensureRPC(ctx); err != nil {
		return r.driver.ColdDiscover(ctx, r.env)
	}
	var resp struct {
		Data []struct {
			ID             string `json:"id"`
			Title          string `json:"title"`
			Cwd            string `json:"cwd"`
			ForkedFromID   string `json:"forkedFromId"`
			ParentThreadID string `json:"parentThreadId"`
			CreatedAt      int64  `json:"createdAt"`
			UpdatedAt      int64  `json:"updatedAt"`
		} `json:"data"`
	}
	callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := r.rpc.Call(callCtx, "thread/list", map[string]any{"limit": 80}, &resp); err != nil {
		return r.driver.ColdDiscover(ctx, r.env)
	}

	now := time.Now().UnixMilli()
	caps := r.driver.Capabilities()
	out := make([]model.FactSessionDiscovered, 0, len(resp.Data))
	for _, th := range resp.Data {
		if th.ID == "" {
			continue
		}
		sid := CanonicalSessionID(th.ID)
		r.mu.Lock()
		r.threadToSession[th.ID] = sid
		r.mu.Unlock()

		cwd := th.Cwd
		forked := th.ForkedFromID
		var accountScoped *bool
		if cwd == "" || forked == "" {
			if rm, err := FindRolloutByThreadID(r.homeDir, th.ID); err == nil {
				if cwd == "" {
					cwd = rm.Cwd
				}
				if forked == "" {
					forked = rm.ForkedFromID
				}
				accountScoped = rm.AccountScoped
			}
		}
		kind := model.SessionKindUser
		if forked != "" || th.ParentThreadID != "" {
			kind = model.SessionKindBranch
		}
		createdMs := normalizeEpochMs(th.CreatedAt, now)
		updatedMs := normalizeEpochMs(th.UpdatedAt, createdMs)
		title := th.Title
		if title == "" {
			title = th.ID
		}
		out = append(out, model.FactSessionDiscovered{
			FactMeta:       model.FactMeta{SID: sid, TsMs: now},
			AgentID:        AgentID,
			AccountID:      r.env.AccountID,
			NativeID:       th.ID,
			Title:          title,
			WorkspaceRoot:  cwd,
			Origin:         model.SessionOriginAttached,
			Kind:           kind,
			ParentNativeID: th.ParentThreadID,
			ForkedFromID:   forked,
			Capabilities:    &caps,
			CreatedAtMs:        createdMs,
			UpdatedAtMs:        updatedMs,
			HasOlderHistory:    true,
			AccountScoped:      accountScoped,
			TitleAuthoritative: true,
		})
	}
	return out, nil
}

func (r *Runtime) CreateSession(ctx context.Context, req driver.CreateSessionReq) (driver.CreateSessionResult, error) {
	if err := r.ensureRPC(ctx); err != nil {
		return driver.CreateSessionResult{}, err
	}
	params := map[string]any{}
	if req.WorkspaceRoot != "" {
		params["cwd"] = req.WorkspaceRoot
	}
	if req.InitialConfig.Model != nil && req.InitialConfig.Model.ModelID != "" {
		params["model"] = req.InitialConfig.Model.ModelID
	}
	var resp struct {
		Thread struct {
			ID    string `json:"id"`
			Cwd   string `json:"cwd"`
			Model string `json:"model"`
		} `json:"thread"`
		ThreadID string `json:"threadId"`
	}
	if err := r.rpc.Call(ctx, "thread/start", params, &resp); err != nil {
		return driver.CreateSessionResult{}, err
	}
	tid := resp.Thread.ID
	if tid == "" {
		tid = resp.ThreadID
	}
	if tid == "" {
		return driver.CreateSessionResult{}, model.NewError(model.ErrorCodeInternal, "codex thread/start returned empty threadId")
	}
	title := req.Title
	if title == "" {
		title = "Codex 会话"
	}
	var ms *model.ModelSelection
	if resp.Thread.Model != "" {
		ms = &model.ModelSelection{ModelID: resp.Thread.Model, DisplayLabel: resp.Thread.Model}
		r.mu.Lock()
		r.threadModels[tid] = resp.Thread.Model
		r.mu.Unlock()
	}
	return driver.CreateSessionResult{
		SessionID:     CanonicalSessionID(tid),
		NativeID:      tid,
		Title:         title,
		WorkspaceRoot: firstNonEmpty(resp.Thread.Cwd, req.WorkspaceRoot),
		Capabilities:  r.driver.Capabilities(),
		Model:         ms,
	}, nil
}

func (r *Runtime) SendTurn(ctx context.Context, req driver.SendTurnReq) (string, error) {
	if err := r.ensureRPC(ctx); err != nil {
		return "", err
	}
	r.mu.Lock()
	r.threadToSession[req.NativeID] = req.SessionID
	// #466 P2: Mark activeRPCTurns BEFORE turn/start to prevent rollout tail from duplicating items
	// between SendTurn and turn/started!
	r.activeRPCTurns[req.NativeID] = true
	if req.Config.Model != nil && req.Config.Model.ModelID != "" {
		r.threadModels[req.NativeID] = req.Config.Model.ModelID
	}
	r.mu.Unlock()

	// Ensure thread is loaded in this app-server instance (e.g. after restart or PORT).
	_ = r.rpc.Call(ctx, "thread/resume", map[string]any{"threadId": req.NativeID}, nil)

	input := buildCodexInput(req.Text, req.Attachments)
	params := map[string]any{
		"threadId": req.NativeID,
		"input":    input,
	}
	if req.Config.Model != nil {
		if req.Config.Model.ModelID != "" {
			params["model"] = req.Config.Model.ModelID
		}
		if req.Config.Model.ReasoningEffort != "" {
			params["effort"] = req.Config.Model.ReasoningEffort
		}
	}
	for _, sv := range req.Config.Settings {
		switch sv.Key {
		case "approval_policy":
			params["approvalPolicy"] = sv.Value
		case "sandbox_mode":
			params["sandboxPolicy"] = map[string]any{"type": sv.Value}
		}
	}

	var resp struct {
		Turn struct {
			ID string `json:"id"`
		} `json:"turn"`
		TurnID string `json:"turnId"`
	}
	if err := r.rpc.Call(ctx, "turn/start", params, &resp); err != nil {
		r.mu.Lock()
		delete(r.activeRPCTurns, req.NativeID)
		r.mu.Unlock()
		return "", classifyCodexError(err)
	}
	nativeTurnID := firstNonEmpty(resp.Turn.ID, resp.TurnID)
	if nativeTurnID == "" {
		nativeTurnID = req.TurnID
	}
	return nativeTurnID, nil
}

func (r *Runtime) SteerTurn(ctx context.Context, req driver.SteerTurnReq) error {
	if err := r.ensureRPC(ctx); err != nil {
		return err
	}
	params := map[string]any{
		"threadId":       req.NativeID,
		"expectedTurnId": req.ExpectedNativeTurnID,
		"input":          buildCodexInput(req.Text, req.Attachments),
	}
	if err := r.rpc.Call(ctx, "turn/steer", params, nil); err != nil {
		classified := classifyCodexError(err)
		// #539 P1-GW4-1(b): If app-server explicitly rejected steer with *RPCError (e.g. turn just ended)
		// and classifyCodexError didn't already map it to Quota/Auth, wrap as ErrorCodeConflict so
		// kernel steerSync can safely downgrade to AUTO!
		var rpcErr *RPCError
		if errors.As(classified, &rpcErr) {
			return model.NewError(model.ErrorCodeConflict, rpcErr.Error())
		}
		return classified
	}
	return nil
}

func (r *Runtime) CancelTurn(ctx context.Context, nativeID, nativeTurnID string) error {
	if err := r.ensureRPC(ctx); err != nil {
		return err
	}
	params := map[string]any{"threadId": nativeID}
	if nativeTurnID != "" {
		params["turnId"] = nativeTurnID
	}
	return r.rpc.Call(ctx, "turn/interrupt", params, nil)
}

func (r *Runtime) DecideApproval(ctx context.Context, approvalID string, decision model.ApprovalDecision) error {
	r.mu.Lock()
	reqID, ok := r.pendingApprovals[approvalID]
	delete(r.pendingApprovals, approvalID)
	rpc := r.rpc
	r.mu.Unlock()
	if !ok || rpc == nil {
		return nil
	}
	decStr := "decline"
	switch decision.Action {
	case model.ApprovalActionApproveOnce:
		decStr = "accept"
	case model.ApprovalActionApproveSession:
		decStr = "acceptForSession"
	case model.ApprovalActionReject:
		decStr = "decline"
	}
	return rpc.Respond(reqID, map[string]any{"decision": decStr}, nil)
}

// RespondInput answers a pending item/tool/requestUserInput JSON-RPC server request (#520 N1, #526 P1-GW-3).
func (r *Runtime) RespondInput(ctx context.Context, nativeID, requestID, answer string) error {
	r.mu.Lock()
	rpcID, ok := r.pendingInputs[requestID]
	rpc := r.rpc
	if ok && rpc != nil {
		delete(r.pendingInputs, requestID)
	}
	r.mu.Unlock()
	if !ok {
		return model.NewError(model.ErrorCodeNotFound, "待回答请求已失效或不存在")
	}
	if rpc == nil {
		return model.NewError(model.ErrorCodeAgentUnavailable, "Codex 进程未连接，无法提交回答")
	}
	if err := rpc.Respond(rpcID, map[string]any{
		"answers": map[string]any{"answer": answer},
		"text":    answer,
	}, nil); err != nil {
		r.mu.Lock()
		if r.pendingInputs != nil {
			r.pendingInputs[requestID] = rpcID
		}
		r.mu.Unlock()
		return err
	}
	r.emitFact(model.FactInputResolved{
		FactMeta:  model.FactMeta{SID: r.resolveSessionID(nativeID), TsMs: time.Now().UnixMilli()},
		RequestID: requestID,
	})
	return nil
}

func (r *Runtime) FetchHistoryPage(ctx context.Context, req driver.HistoryPageReq) (driver.HistoryPageResult, error) {
	if err := r.ensureRPC(ctx); err != nil {
		return driver.HistoryPageResult{}, err
	}
	var resp struct {
		Thread struct {
			Turns []struct {
				ID    string          `json:"id"`
				Items []codexWireItem `json:"items"`
			} `json:"turns"`
		} `json:"thread"`
	}
	if err := r.rpc.Call(ctx, "thread/read", map[string]any{
		"threadId":     req.NativeID,
		"includeTurns": true,
	}, &resp); err != nil {
		return driver.HistoryPageResult{}, err
	}
	now := time.Now().UnixMilli()
	var all []model.Item
	for _, turn := range resp.Thread.Turns {
		for _, wi := range turn.Items {
			all = append(all, convertCodexWireItem(turn.ID, wi, model.ItemStatusCompleted, now)...)
		}
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 60
	}
	end := len(all)
	if req.BeforeCursor != "" {
		var c int
		if _, err := fmt.Sscanf(req.BeforeCursor, "%d", &c); err == nil && c >= 0 && c < end {
			end = c
		}
	}
	start := end - limit
	if start < 0 {
		start = 0
	}
	out := driver.HistoryPageResult{Items: append([]model.Item(nil), all[start:end]...)}
	if start > 0 {
		out.HasMore = true
		out.NextCursor = fmt.Sprintf("%d", start)
	}
	return out, nil
}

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
				DefaultValue: "on-request",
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
				DefaultValue: "workspace-write",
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

	if err := r.ensureRPC(ctx); err == nil {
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
		if r.rpc.Call(callCtx, "model/list", map[string]any{}, &mResp) == nil {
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
		cat.Models = []model.ModelDescriptor{
			{
				ModelID:                "gpt-5.4",
				DisplayName:            "GPT-5.4",
				IsDefault:              true,
				Available:              true,
				DefaultReasoningEffort: "medium",
				ReasoningEfforts: []model.ReasoningEffortOption{
					{ID: "low", Label: "Low"},
					{ID: "medium", Label: "Medium"},
					{ID: "high", Label: "High"},
					{ID: "xhigh", Label: "Extra High"},
				},
			},
		}
	}
	if wins, err := r.RefreshQuota(ctx); err == nil {
		cat.QuotaWindows = wins
	}
	return cat, nil
}

func (r *Runtime) SetSessionConfig(ctx context.Context, nativeID string, cfg model.SessionConfig) error {
	// Codex applies model/effort/policy at turn/start boundary.
	return nil
}

func (r *Runtime) ExecuteSlashCommand(ctx context.Context, nativeID, cmdName, args string) (string, error) {
	if err := r.ensureRPC(ctx); err != nil {
		return "", err
	}
	switch strings.ToLower(strings.TrimSpace(cmdName)) {
	case "compact":
		if err := r.rpc.Call(ctx, "thread/compact/start", map[string]any{"threadId": nativeID}, nil); err != nil {
			return "", err
		}
		return "已触发上下文压缩", nil
	case "fork":
		var resp struct {
			Thread struct {
				ID string `json:"id"`
			} `json:"thread"`
		}
		if err := r.rpc.Call(ctx, "thread/fork", map[string]any{"threadId": nativeID}, &resp); err != nil {
			return "", err
		}
		return fmt.Sprintf("已创建分支会话 %s", resp.Thread.ID), nil
	case "review":
		params := map[string]any{"threadId": nativeID}
		if strings.TrimSpace(args) != "" {
			params["instructions"] = strings.TrimSpace(args)
		}
		if err := r.rpc.Call(ctx, "review/start", params, nil); err != nil {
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
	now := time.Now().UnixMilli()
	if err := r.ensureRPC(ctx); err == nil {
		var resp struct {
			RateLimits          *rateLimitPayload            `json:"rateLimits"`
			RateLimitsSnake     *rateLimitPayload            `json:"rate_limits"`
			RateLimitsByLimitID map[string]*rateLimitPayload `json:"rateLimitsByLimitId"`
		}
		callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		err := r.rpc.Call(callCtx, "account/rateLimits/read", map[string]any{}, &resp)
		cancel()
		if err == nil {
			rl := resp.RateLimits
			if rl == nil {
				rl = resp.RateLimitsSnake
			}
			if rl == nil {
				for _, v := range resp.RateLimitsByLimitID {
					if v != nil {
						rl = v
						break
					}
				}
			}
			if wins := convertRateLimitPayload(rl, now); len(wins) > 0 {
				return wins, nil
			}
		}
	}
	return ReadLatestRolloutQuota(r.homeDir), nil
}

func (r *Runtime) DeleteSession(ctx context.Context, nativeID string) error {
	if err := r.ensureRPC(ctx); err != nil {
		return nil
	}
	_ = r.rpc.Call(ctx, "thread/archive", map[string]any{"threadId": nativeID}, nil)
	return nil
}

func (r *Runtime) ListAutomations(ctx context.Context) ([]model.AutomationJob, error) { return nil, nil }
func (r *Runtime) TriggerAutomation(ctx context.Context, automationID string) (string, error) {
	return "", model.NewError(model.ErrorCodeUnsupported, "codex automations unsupported")
}

// StartLogin initiates interactive chatgptDeviceCode, apiKey, or browser OAuth login via codex app-server.
func (r *Runtime) StartLogin(ctx context.Context, req driver.LoginStartReq) (driver.LoginSession, error) {
	if err := r.ensureRPC(ctx); err != nil {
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
	if err := r.rpc.Call(ctx, "account/login/start", params, &resp); err != nil {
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
		runtime:   r,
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
	runtime   *Runtime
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
	if s.runtime.rpc != nil && ch.LoginID != "" {
		_ = s.runtime.rpc.Call(ctx, "account/login/cancel", map[string]any{"loginId": ch.LoginID}, nil)
	}
	ch.Status = model.AccountLoginStatusCancelled
	s.emit(ch)
	return nil
}

func (r *Runtime) emitFact(f model.Fact) {
	r.mu.Lock()
	sink := r.sink
	r.mu.Unlock()
	if sink != nil {
		sink(f)
	}
}

func (r *Runtime) resolveSessionID(threadID string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if sid, ok := r.threadToSession[threadID]; ok && sid != "" {
		return sid
	}
	return CanonicalSessionID(threadID)
}

func (r *Runtime) handleNotification(method string, params json.RawMessage) {
	now := time.Now().UnixMilli()
	switch method {
	case "turn/started":
		var p struct {
			ThreadID string `json:"threadId"`
			Turn     struct {
				ID string `json:"id"`
			} `json:"turn"`
		}
		if json.Unmarshal(params, &p) == nil && p.ThreadID != "" {
			r.mu.Lock()
			r.activeRPCTurns[p.ThreadID] = true
			r.mu.Unlock()
			r.emitFact(model.FactTurnStarted{
				FactMeta:     model.FactMeta{SID: r.resolveSessionID(p.ThreadID), TsMs: now},
				TurnID:       p.Turn.ID,
				NativeTurnID: p.Turn.ID,
				AccountID:    r.env.AccountID,
			})
		}
	case "turn/completed":
		var p struct {
			ThreadID string `json:"threadId"`
			Turn     struct {
				ID     string `json:"id"`
				Status string `json:"status"`
				Error  *struct {
					Message string `json:"message"`
				} `json:"error"`
			} `json:"turn"`
		}
		if json.Unmarshal(params, &p) == nil && p.ThreadID != "" {
			r.mu.Lock()
			delete(r.activeRPCTurns, p.ThreadID)
			r.mu.Unlock()
			outcome := "completed"
			errMsg := ""
			errClass := ""
			if strings.EqualFold(p.Turn.Status, "interrupted") || strings.EqualFold(p.Turn.Status, "cancelled") {
				outcome = "cancelled"
			} else if strings.EqualFold(p.Turn.Status, "failed") || p.Turn.Error != nil {
				outcome = "failed"
				if p.Turn.Error != nil {
					errMsg = p.Turn.Error.Message
				}
				errClass = classifyErrorMessage(errMsg)
				if errClass == "quota" {
					outcome = "quota_exhausted"
				} else if errClass == "auth" {
					outcome = "auth_required"
				}
			}
			r.emitFact(model.FactTurnCompleted{
				FactMeta:     model.FactMeta{SID: r.resolveSessionID(p.ThreadID), TsMs: now},
				TurnID:       p.Turn.ID,
				NativeTurnID: p.Turn.ID,
				Outcome:      outcome,
				ErrorClass:   errClass,
				ErrorMessage: errMsg,
			})
		}
	case "item/agentMessage/delta":
		var p struct {
			ThreadID string `json:"threadId"`
			TurnID   string `json:"turnId"`
			ItemID   string `json:"itemId"`
			Delta    string `json:"delta"`
		}
		if json.Unmarshal(params, &p) == nil && p.ThreadID != "" {
			r.emitFact(model.FactItemDelta{
				FactMeta:  model.FactMeta{SID: r.resolveSessionID(p.ThreadID), TsMs: now},
				TurnID:    p.TurnID,
				ItemID:    p.ItemID,
				Kind:      model.ItemKindMarkdown,
				TextDelta: p.Delta,
			})
		}
	case "item/reasoning/summaryTextDelta":
		var p struct {
			ThreadID string `json:"threadId"`
			TurnID   string `json:"turnId"`
			ItemID   string `json:"itemId"`
			Delta    string `json:"delta"`
		}
		if json.Unmarshal(params, &p) == nil && p.ThreadID != "" {
			r.emitFact(model.FactItemDelta{
				FactMeta:  model.FactMeta{SID: r.resolveSessionID(p.ThreadID), TsMs: now},
				TurnID:    p.TurnID,
				ItemID:    p.ItemID,
				Kind:      model.ItemKindThinking,
				TextDelta: p.Delta,
			})
		}
	case "item/commandExecution/outputDelta":
		var p struct {
			ThreadID string `json:"threadId"`
			TurnID   string `json:"turnId"`
			ItemID   string `json:"itemId"`
			Delta    string `json:"delta"`
		}
		if json.Unmarshal(params, &p) == nil && p.ThreadID != "" {
			r.emitFact(model.FactItemDelta{
				FactMeta:      model.FactMeta{SID: r.resolveSessionID(p.ThreadID), TsMs: now},
				TurnID:        p.TurnID,
				ItemID:        p.ItemID,
				Kind:          model.ItemKindTerminalOutput,
				TerminalChunk: p.Delta,
			})
		}
	case "item/started":
		var p struct {
			ThreadID string        `json:"threadId"`
			TurnID   string        `json:"turnId"`
			Item     codexWireItem `json:"item"`
		}
		if json.Unmarshal(params, &p) == nil && p.ThreadID != "" && p.Item.ID != "" {
			sid := r.resolveSessionID(p.ThreadID)
			for _, it := range convertCodexWireItem(p.TurnID, p.Item, model.ItemStatusInProgress, now) {
				r.emitFact(model.FactItemUpsert{FactMeta: model.FactMeta{SID: sid, TsMs: now}, Item: it})
			}
		}
	case "item/completed":
		var p struct {
			ThreadID string        `json:"threadId"`
			TurnID   string        `json:"turnId"`
			Item     codexWireItem `json:"item"`
		}
		if json.Unmarshal(params, &p) == nil && p.ThreadID != "" && p.Item.ID != "" {
			sid := r.resolveSessionID(p.ThreadID)
			for _, it := range convertCodexWireItem(p.TurnID, p.Item, model.ItemStatusCompleted, now) {
				r.emitFact(model.FactItemUpsert{FactMeta: model.FactMeta{SID: sid, TsMs: now}, Item: it})
			}
		}
	case "thread/tokenUsage/updated":
		var p struct {
			ThreadID   string `json:"threadId"`
			TurnID     string `json:"turnId"`
			TokenUsage struct {
				ModelContextWindow int64 `json:"modelContextWindow"`
				Total              struct {
					TotalTokens           int64 `json:"totalTokens"`
					InputTokens           int64 `json:"inputTokens"`
					CachedInputTokens     int64 `json:"cachedInputTokens"`
					OutputTokens          int64 `json:"outputTokens"`
					ReasoningOutputTokens int64 `json:"reasoningOutputTokens"`
				} `json:"total"`
				Last struct {
					TotalTokens           int64 `json:"totalTokens"`
					InputTokens           int64 `json:"inputTokens"`
					CachedInputTokens     int64 `json:"cachedInputTokens"`
					OutputTokens          int64 `json:"outputTokens"`
					ReasoningOutputTokens int64 `json:"reasoningOutputTokens"`
				} `json:"last"`
			} `json:"tokenUsage"`
		}
		if json.Unmarshal(params, &p) == nil && p.ThreadID != "" {
			sid := r.resolveSessionID(p.ThreadID)
			win := p.TokenUsage.ModelContextWindow
			if win <= 0 {
				win = 200_000
			}
			last := p.TokenUsage.Last
			used := last.TotalTokens
			if used <= 0 {
				used = last.InputTokens + last.CachedInputTokens + last.OutputTokens
			}
			pct := float64(used) * 100 / float64(win)
			if pct > 100 {
				pct = 100
			}
			r.emitFact(model.FactContextUsageUpdated{
				FactMeta: model.FactMeta{SID: sid, TsMs: now},
				Usage: model.ContextUsage{
					ContextWindowTokens:         win,
					UsedTokens:                  used,
					RemainingTokens:             max(int64(0), win-used),
					UsedPercent:                 pct,
					RemainingPercent:            100 - pct,
					InputTokens:                 last.InputTokens,
					CacheReadTokens:             last.CachedInputTokens,
					OutputTokens:                last.OutputTokens,
					ReasoningTokens:             last.ReasoningOutputTokens,
					ReasoningTokensAvailable:    last.ReasoningOutputTokens > 0,
					SessionTotalInputTokens:     p.TokenUsage.Total.InputTokens,
					SessionTotalCacheReadTokens: p.TokenUsage.Total.CachedInputTokens,
					SessionTotalOutputTokens:    p.TokenUsage.Total.OutputTokens,
				},
			})
			if last.InputTokens > 0 || last.OutputTokens > 0 || last.CachedInputTokens > 0 {
				r.mu.Lock()
				mdl := r.threadModels[p.ThreadID]
				r.mu.Unlock()
				if mdl == "" {
					mdl = readDefaultModelFromConfigTOML(r.homeDir)
				}
				r.emitFact(model.FactUsageObserved{
					FactMeta:        model.FactMeta{SID: sid, TsMs: now},
					AgentID:         AgentID,
					AccountID:       r.env.AccountID,
					TurnID:          p.TurnID,
					ModelID:         mdl,
					ModelLabel:      mdl,
					ModelGroup:      "codex",
					InputTokens:     last.InputTokens,
					CacheReadTokens: last.CachedInputTokens,
					OutputTokens:    last.OutputTokens,
					ReasoningTokens: last.ReasoningOutputTokens,
					Calls:           1,
				})
			}
		}
	case "account/login/completed":
		var p struct {
			LoginID string `json:"loginId"`
			Success bool   `json:"success"`
			Error   string `json:"error"`
		}
		if json.Unmarshal(params, &p) == nil {
			r.mu.Lock()
			sess := r.loginSessions[p.LoginID]
			delete(r.loginSessions, p.LoginID)
			r.mu.Unlock()
			if sess != nil {
				ch := sess.Challenge()
				if p.Success {
					ch.Status = model.AccountLoginStatusCompleted
					ch.Message = "登录成功"
				} else {
					ch.Status = model.AccountLoginStatusFailed
					ch.Message = p.Error
				}
				sess.emit(ch)
			}
			if p.Success {
				r.emitFact(model.FactAccountStatusChanged{
					FactMeta:  model.FactMeta{TsMs: now},
					AgentID:   AgentID,
					AccountID: r.env.AccountID,
					State:     model.AccountStateReady,
				})
			}
		}
	case "account/rateLimits/updated":
		var p struct {
			RateLimits *rateLimitPayload `json:"rateLimits"`
		}
		if json.Unmarshal(params, &p) == nil && p.RateLimits != nil {
			wins := convertRateLimitPayload(p.RateLimits, now)
			if len(wins) > 0 {
				r.emitFact(model.FactQuotaUpdated{
					FactMeta:  model.FactMeta{TsMs: now},
					AgentID:   AgentID,
					AccountID: r.env.AccountID,
					Windows:   wins,
					AsOfMs:    now,
				})
			}
		}
	}
}

func (r *Runtime) handleServerRequest(id json.RawMessage, method string, params json.RawMessage) {
	now := time.Now().UnixMilli()
	switch method {
	case "item/commandExecution/requestApproval", "item/fileChange/requestApproval", "item/permissions/requestApproval":
		var p struct {
			ThreadID string `json:"threadId"`
			TurnID   string `json:"turnId"`
			ItemID   string `json:"itemId"`
			Command  string `json:"command"`
			Reason   string `json:"reason"`
		}
		_ = json.Unmarshal(params, &p)
		apID := ids.NewPrefixed("ap")
		r.mu.Lock()
		r.pendingApprovals[apID] = id
		r.mu.Unlock()
		kind := model.ApprovalKindShellExec
		title := "命令执行审批"
		if method == "item/fileChange/requestApproval" {
			kind = model.ApprovalKindFileWrite
			title = "文件修改审批"
		} else if method == "item/permissions/requestApproval" {
			kind = model.ApprovalKindGenericTool
			title = "权限申请审批"
		}
		r.emitFact(model.FactApprovalRequested{
			FactMeta: model.FactMeta{SID: r.resolveSessionID(p.ThreadID), TsMs: now},
			Approval: model.Approval{
				ApprovalID:  apID,
				SessionID:   r.resolveSessionID(p.ThreadID),
				TurnID:      p.TurnID,
				ToolCallID:  p.ItemID,
				Kind:        kind,
				RiskLevel:   model.RiskLevelMedium,
				Title:       title,
				Summary:     firstNonEmpty(p.Reason, p.Command),
				CommandLine: p.Command,
				State:       model.ApprovalStatePending,
				Version:     1,
				CreatedAtMs: now,
				ExpiresAtMs: now + r.driver.cfg.ApprovalTimeout.Milliseconds(),
				AllowedActions: []model.ApprovalAction{
					model.ApprovalActionApproveOnce,
					model.ApprovalActionApproveSession,
					model.ApprovalActionReject,
				},
			},
		})
	case "item/tool/requestUserInput":
		var p struct {
			ThreadID string `json:"threadId"`
			TurnID   string `json:"turnId"`
			ItemID   string `json:"itemId"`
		}
		_ = json.Unmarshal(params, &p)
		reqID := firstNonEmpty(p.ItemID, ids.NewPrefixed("inp"))
		r.mu.Lock()
		if r.pendingInputs == nil {
			r.pendingInputs = make(map[string]json.RawMessage)
		}
		r.pendingInputs[reqID] = id
		r.mu.Unlock()
		r.emitFact(model.FactInputRequested{
			FactMeta:  model.FactMeta{SID: r.resolveSessionID(p.ThreadID), TsMs: now},
			RequestID: reqID,
			TurnID:    p.TurnID,
		})
	}
}

type codexWireItem struct {
	ID               string `json:"id"`
	Type             string `json:"type"`
	Text             string `json:"text"`
	Command          string `json:"command"`
	Cwd              string `json:"cwd"`
	ExitCode         *int32 `json:"exitCode"`
	AggregatedOutput string `json:"aggregatedOutput"`
	Summary          []string `json:"summary"`
	Content          []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Changes []struct {
		Path string `json:"path"`
		Kind string `json:"kind"`
		Diff string `json:"diff"`
	} `json:"changes"`
}

func convertCodexWireItem(turnID string, wi codexWireItem, status model.ItemStatus, now int64) []model.Item {
	switch wi.Type {
	case "userMessage":
		text := wi.Text
		if text == "" {
			var parts []string
			for _, c := range wi.Content {
				if c.Text != "" {
					parts = append(parts, c.Text)
				}
			}
			text = strings.Join(parts, "\n")
		}
		return []model.Item{{
			ItemID: wi.ID, TurnID: turnID, Kind: model.ItemKindUserMessage, Status: status,
			Text: text, StartedAtMs: now, UpdatedAtMs: now,
		}}
	case "reasoning":
		text := wi.Text
		if text == "" && len(wi.Summary) > 0 {
			text = strings.Join(wi.Summary, "\n")
		}
		return []model.Item{{
			ItemID: wi.ID, TurnID: turnID, Kind: model.ItemKindThinking, Status: status,
			Text: text, StartedAtMs: now, UpdatedAtMs: now,
		}}
	case "commandExecution":
		return []model.Item{{
			ItemID: wi.ID, TurnID: turnID, Kind: model.ItemKindTerminalOutput, Status: status,
			Text: wi.Command,
			Terminal: &model.TerminalOutputData{
				CommandLine: wi.Command,
				Cwd:         wi.Cwd,
				ExitCode:    wi.ExitCode,
				ChunkText:   wi.AggregatedOutput,
			},
			StartedAtMs: now, UpdatedAtMs: now,
		}}
	case "fileChange":
		if len(wi.Changes) == 0 {
			return nil
		}
		out := make([]model.Item, 0, len(wi.Changes))
		for idx, ch := range wi.Changes {
			ct := model.FileChangeTypeModify
			switch strings.ToLower(ch.Kind) {
			case "add", "create":
				ct = model.FileChangeTypeCreate
			case "delete", "remove":
				ct = model.FileChangeTypeDelete
			case "rename":
				ct = model.FileChangeTypeRename
			}
			out = append(out, model.Item{
				ItemID: fmt.Sprintf("%s-fc%d", wi.ID, idx), TurnID: turnID,
				Kind: model.ItemKindFileDiff, Status: status, Text: ch.Path,
				FileDiff: &model.FileDiffData{
					FilePath:    ch.Path,
					ChangeType:  ct,
					UnifiedDiff: ch.Diff,
				},
				StartedAtMs: now, UpdatedAtMs: now,
			})
		}
		return out
	default:
		return []model.Item{{
			ItemID: wi.ID, TurnID: turnID, Kind: model.ItemKindMarkdown, Status: status,
			Text: wi.Text, StartedAtMs: now, UpdatedAtMs: now,
		}}
	}
}

func buildCodexInput(text string, atts []model.AttachmentRef) []map[string]any {
	var items []map[string]any
	if strings.TrimSpace(text) != "" {
		items = append(items, map[string]any{"type": "text", "text": text})
	}
	for _, a := range atts {
		if a.IsImage && a.FilePath != "" {
			items = append(items, map[string]any{"type": "localImage", "path": a.FilePath})
		}
	}
	if len(items) == 0 {
		items = append(items, map[string]any{"type": "text", "text": text})
	}
	return items
}

func classifyErrorMessage(msg string) string {
	low := strings.ToLower(msg)
	switch {
	case strings.Contains(low, "usage limit") || strings.Contains(low, "rate limit") || strings.Contains(low, "429") || strings.Contains(low, "quota"):
		return "quota"
	case strings.Contains(low, "401") || strings.Contains(low, "unauthorized") || strings.Contains(low, "login") || strings.Contains(low, "auth"):
		return "auth"
	case strings.Contains(low, "encrypted") || strings.Contains(low, "account_scoped") || strings.Contains(low, "403") || strings.Contains(low, "400"):
		return "scope"
	case strings.Contains(low, "timeout") || strings.Contains(low, "temporarily") || strings.Contains(low, "502") || strings.Contains(low, "503"):
		return "transient"
	default:
		return "fatal"
	}
}

func classifyCodexError(err error) error {
	if err == nil {
		return nil
	}
	cls := classifyErrorMessage(err.Error())
	switch cls {
	case "quota":
		return model.NewError(model.ErrorCodeQuotaExhausted, err.Error())
	case "auth":
		return model.NewError(model.ErrorCodeAccountAuthRequired, err.Error())
	default:
		return err
	}
}

func normalizeEpochMs(v, fallback int64) int64 {
	if v <= 0 {
		return fallback
	}
	if v < 1e12 {
		return v * 1000
	}
	return v
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
