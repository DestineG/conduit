package codex

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/buildinfo"
	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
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
	"thread/unarchive":        true,
	"thread/name/set":         true,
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
		InteractiveInput:      model.InputCapabilityNativeRPC,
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
		driver:           d,
		env:              env,
		homeDir:          home,
		binary:           bin,
		pendingApprovals: make(map[string]*pendingApproval),
		pendingInputs:    make(map[inputKey]*pendingInput),
		loginSessions:    make(map[string]*codexLoginSession),
		threadToSession:  make(map[string]string),
		threadModels:     make(map[string]string),
		activeRPCTurns:   make(map[string]bool),
		hotSessions:      make(map[string]bool),
		rolloutOffsets:   make(map[string]int64),
		syncTriggerCh:    make(chan struct{}, 1),
		notFoundStreaks:  make(map[string]int),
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
		out = append(out, model.FactSessionDiscovered{
			FactMeta:        model.FactMeta{SID: CanonicalSessionIDForAccount(env.AccountID, m.ThreadID), OwnerAgentID: AgentID, OwnerAccountID: env.AccountID, OwnerNativeID: m.ThreadID, TsMs: now},
			AgentID:         AgentID,
			AccountID:       env.AccountID,
			NativeID:        m.ThreadID,
			Title:           title,
			WorkspaceRoot:   m.Cwd,
			Origin:          model.SessionOriginAttached,
			Kind:            m.Kind,
			ParentNativeID:  m.ParentThreadID,
			ForkedFromID:    m.ForkedFromID,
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
	if fromHome == "" && req.FromAccount.AccountID != "" {
		return driver.PortHistoryResult{Result: "missing_source_home"}, nil
	}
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
	if _, err := FindRolloutByThreadID(toHome, req.NativeID); err == nil {
		return driver.PortHistoryResult{Result: "target_rollout_exists"}, nil
	}
	if err := publishRollout(meta.Path, dstPath); err != nil {
		if os.IsExist(err) {
			return driver.PortHistoryResult{Result: "target_rollout_exists"}, nil
		}
		return driver.PortHistoryResult{Attempted: true, Result: "copy_failed:" + err.Error()}, err
	}
	return driver.PortHistoryResult{
		PortedNativeID: req.NativeID,
		Attempted:      true,
		Result:         "copied",
		PortedPath:     dstPath,
	}, nil
}

// Publish a complete file without replacing a rollout created during the copy.
func publishRollout(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".port-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = io.Copy(tmp, in)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Link(tmp.Name(), dst)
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

func CanonicalSessionIDForAccount(accountID, threadID string) string {
	if accountID == "" || accountID == "codex/default" {
		return CanonicalSessionID(threadID)
	}
	return CanonicalSessionID(accountID + ":" + threadID)
}

func (*Driver) DefaultHomeDir() (string, error) { return ResolveCodexHome(""), nil }

// Runtime manages one live app-server instance per account.
type Runtime struct {
	policies map[string][2]string
	driver   *Driver
	env      driver.AccountEnv
	homeDir  string
	binary   string

	mu                  sync.Mutex
	rtCtx               context.Context
	rpc                 *RPCClient
	sink                driver.FactSink
	pendingApprovals    map[string]*pendingApproval
	pendingInputs       map[inputKey]*pendingInput
	rpcGen              uint64
	connectMu           sync.Mutex
	inputMu             sync.Mutex
	loginSessions       map[string]*codexLoginSession
	threadToSession     map[string]string
	threadModels        map[string]string
	activeRPCTurns      map[string]bool
	hotSessions         map[string]bool
	rolloutOffsets      map[string]int64
	stopCh              chan struct{}
	stopped             bool
	authGen             uint64
	reconciledAuthGen   uint64
	evidenceEpoch       uint64
	hasReconciled       bool
	reconcileMu         sync.Mutex
	syncMu              sync.Mutex
	activeScan          activeScan // protected by syncMu
	syncTriggerCh       chan struct{}
	syncIncludeArchived bool
	notFoundStreaks     map[string]int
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
	if r.rtCtx != nil {
		r.mu.Unlock()
		return r.ensureRPC(ctx)
	}
	if r.syncTriggerCh == nil {
		r.syncTriggerCh = make(chan struct{}, 1)
	}
	r.rtCtx = ctx
	r.sink = sink
	if r.stopped {
		r.mu.Unlock()
		return model.NewError(model.ErrorCodeAgentUnavailable, "codex runtime stopped")
	}
	r.mu.Unlock()
	// #459 M5: Start lightweight 2s rollout tailer to observe desktop-initiated Codex turns.
	go r.rolloutPollLoop(ctx)
	// Queue startup and connection triggers before the loop consumes either.
	err := r.ensureRPC(ctx)
	if err == nil {
		r.triggerSync(true)
	}
	go r.syncLoop(ctx)
	return err
}

func (r *Runtime) ensureRPC(callerCtx context.Context) error {
	r.connectMu.Lock()
	defer r.connectMu.Unlock()
	r.mu.Lock()
	if r.rpc != nil {
		select {
		case <-r.rpc.Done():
			old := r.rpc
			r.mu.Unlock()
			r.disconnect(old, true)
			r.mu.Lock()
		default:
			r.mu.Unlock()
			return nil
		}
	}
	if r.stopped {
		r.mu.Unlock()
		return model.NewError(model.ErrorCodeAgentUnavailable, "codex runtime stopped")
	}
	r.rpcGen++
	gen := r.rpcGen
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
	rpc, err := StartStdioAppServer(procCtx, r.binary, r.homeDir, extraEnv, func(method string, params json.RawMessage) {
		r.mu.Lock()
		active := r.rpcGen == gen && !r.stopped
		r.mu.Unlock()
		if active {
			r.handleNotification(method, params)
		}
	}, func(id json.RawMessage, method string, params json.RawMessage) {
		r.handleServerRequest(gen, id, method, params)
	})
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
			"version": buildinfo.DisplayVersion(),
		},
	}, &initRes); err != nil {
		_ = rpc.Close()
		return fmt.Errorf("codex initialize: %w", err)
	}

	r.mu.Lock()
	if r.stopped {
		r.mu.Unlock()
		_ = rpc.Close()
		return model.NewError(model.ErrorCodeAgentUnavailable, "codex runtime stopped")
	}
	r.rpc = rpc
	r.authGen++
	r.evidenceEpoch++
	clear(r.notFoundStreaks)
	r.mu.Unlock()
	rpc.SetOnUnexpectedExit(func(error) { r.disconnect(rpc, true) })
	if err := rpc.Notify("initialized", map[string]any{}); err != nil {
		r.disconnect(rpc, true)
		_ = rpc.Close()
		return err
	}
	select {
	case <-rpc.Done():
		r.disconnect(rpc, true)
		return model.NewError(model.ErrorCodeAgentUnavailable, "codex disconnected")
	default:
		r.triggerSync(true)
		return nil
	}
}

// Serialize request publication and generation retirement without holding
// the runtime mutex across kernel callbacks or transport writes.
func (r *Runtime) disconnect(rpc *RPCClient, unexpected bool) {
	r.inputMu.Lock()
	defer r.inputMu.Unlock()
	r.mu.Lock()
	if rpc == nil || r.rpc != rpc {
		r.mu.Unlock()
		return
	}
	r.rpc = nil
	r.authGen++
	r.evidenceEpoch++
	clear(r.notFoundStreaks)
	r.rpcGen++
	pending := len(r.pendingInputs) > 0
	clear(r.policies)
	approvals := r.pendingApprovals
	r.pendingApprovals = make(map[string]*pendingApproval)
	clear(r.pendingInputs)
	clear(r.activeRPCTurns)
	r.mu.Unlock()
	if unexpected || pending || len(approvals) > 0 {
		r.emitFact(model.FactRuntimeLost{FactMeta: model.FactMeta{TsMs: time.Now().UnixMilli()}, AgentID: AgentID, AccountID: r.env.AccountID, Reason: "Codex 进程已断开"})
	}
	for _, p := range approvals {
		ap := p.fact.Approval
		ap.Version++
		ap.State = model.ApprovalStateExpired
		ap.ResolvedAtMs = time.Now().UnixMilli()
		meta := p.fact.FactMeta
		meta.TsMs = ap.ResolvedAtMs
		r.emitFact(model.FactApprovalResolved{FactMeta: meta, Approval: ap})
	}
}

// ReleaseIdle closes only the codex app-server subprocess on pool idle reap while keeping
// the Runtime and its lightweight rollout poller alive (#466 P1-3).
func (r *Runtime) ReleaseIdle() error {
	r.mu.Lock()
	rpc := r.rpc
	r.mu.Unlock()
	r.disconnect(rpc, false)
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
	r.mu.Unlock()
	r.disconnect(rpc, false)
	if rpc != nil {
		return rpc.Close()
	}
	return nil
}

// rpcSnapshot pins one generation across all calls in a logical operation.
// The transport may close at any time, but can never turn into a new client.
type rpcSnapshot struct {
	*RPCClient
	gen uint64
}

func (r *Runtime) snapshotRPC() (rpcSnapshot, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.stopped && r.rpc != nil {
		select {
		case <-r.rpc.Done():
		default:
			return rpcSnapshot{r.rpc, r.rpcGen}, nil
		}
	}
	return rpcSnapshot{}, model.NewError(model.ErrorCodeAgentUnavailable, "Codex 已断开")
}
func (r *Runtime) acquireRPC(ctx context.Context) (rpcSnapshot, error) {
	if err := r.ensureRPC(ctx); err != nil {
		return rpcSnapshot{}, model.NewError(model.ErrorCodeAgentUnavailable, err.Error())
	}
	return r.snapshotRPC()
}
