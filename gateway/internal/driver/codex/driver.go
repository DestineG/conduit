package codex

import (
	"context"
	"encoding/json"
	"fmt"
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

	"model/list":           true,
	"thread/list":          true,
	"thread/start":         true,
	"thread/resume":        true,
	"thread/read":          true,
	"thread/fork":          true,
	"thread/unarchive":     true,
	"thread/name/set":      true,
	"thread/archive":       true,
	"thread/compact/start": true,
	"turn/start":           true,
	"turn/steer":           true,
	"turn/interrupt":       true,
	"review/start":         true,
}

type Config struct {
	SessionsEnabled func() bool
	BinaryPath      string
	ApprovalTimeout time.Duration
}

type Driver struct {
	cfg  Config
	home string
}

func New(cfg Config) *Driver {
	if cfg.ApprovalTimeout <= 0 {
		cfg.ApprovalTimeout = 5 * time.Minute
	}
	return &Driver{cfg: cfg, home: ResolveCodexHome("")}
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

		TurnLifecycleEvents: true,
	}
}

func (d *Driver) Info() model.AgentInfo {
	bin := DiscoverCodexBinary(d.cfg.BinaryPath, d.home)
	avail := bin != ""
	reason := ""
	if !avail {
		reason = "未检测到 codex CLI，请安装 Codex CLI 或设置 CONDUIT_CODEX_BIN"
	}
	return model.AgentInfo{
		AgentID:           AgentID,
		DisplayName:       "Codex",
		Version:           "v3",
		Available:         avail,
		UnavailableReason: reason,

		DefaultCapabilities: d.Capabilities(),
	}
}

func (d *Driver) OpenRuntime(ctx context.Context, env driver.RuntimeEnv) (driver.Runtime, error) {
	home := d.home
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

		threadToSession: make(map[string]string),
		threadModels:    make(map[string]string),
		activeRPCTurns:  make(map[string]bool),
		hotSessions:     make(map[string]bool),
		rolloutOffsets:  make(map[string]int64),
		syncTriggerCh:   make(chan struct{}, 1),
		notFoundStreaks: make(map[string]int),
		stopCh:          make(chan struct{}),
	}, nil
}

// ColdDiscover scans rollout files on disk without launching a codex app-server process.
func (d *Driver) ColdDiscover(ctx context.Context, env driver.RuntimeEnv) ([]model.FactSessionDiscovered, error) {
	home := d.home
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
			FactMeta: model.FactMeta{SID: CanonicalSessionID(m.ThreadID), AgentID: AgentID, SourceID: env.StandardSourceID, NativeID: m.ThreadID, TsMs: now},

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
		})
	}
	return out, nil
}

func (d *Driver) RegisterHooks(mux driver.HTTPRegistrar, sink driver.FactSink) {}

func CanonicalSessionID(threadID string) string {
	return AgentID + ":" + threadID
}

// Runtime manages one live app-server instance for the desktop.
type Runtime struct {
	policies map[string][2]string
	driver   *Driver
	env      driver.RuntimeEnv
	homeDir  string
	binary   string

	mu               sync.Mutex
	rtCtx            context.Context
	rpc              *RPCClient
	sink             driver.FactSink
	pendingApprovals map[string]*pendingApproval
	terminalReplies  map[*pendingApproval]context.CancelFunc
	pendingInputs    map[inputKey]*pendingInput
	rpcGen           uint64
	connectMu        sync.Mutex
	inputMu          sync.Mutex

	threadToSession     map[string]string
	threadModels        map[string]string
	activeRPCTurns      map[string]bool
	turnOwners          map[string]*turnOwnership
	hotSessions         map[string]bool
	rolloutOffsets      map[string]int64
	wg                  sync.WaitGroup
	approvalWG          sync.WaitGroup
	stopCh              chan struct{}
	stopped             bool
	callbacksClosed     bool
	authGen             uint64
	connectionDone      chan struct{}
	desktopDone         chan struct{}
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
	if r.stopped {
		r.mu.Unlock()
		return model.NewError(model.ErrorCodeAgentUnavailable, "codex runtime stopped")
	}
	// Account for both loops before Stop can begin waiting. RPC callbacks
	// run on the transport reader independently of those loops.
	r.wg.Add(2)
	if sink != nil {
		r.sink = func(f model.Fact) {
			r.mu.Lock()
			// Disconnect retires approvals synchronously, after lifetime
			// cancellation but before Stop closes callback admission.
			_, terminal := f.(model.FactApprovalResolved)
			if r.callbacksClosed || !terminal && (r.stopped || ctx.Err() != nil) {
				r.mu.Unlock()
				return
			}
			r.wg.Add(1)
			r.mu.Unlock()
			defer r.wg.Done()
			sink(f)
		}
	}
	r.mu.Unlock()
	// #459 M5: Start lightweight 2s rollout tailer to observe desktop-initiated Codex turns.
	go func() { defer r.wg.Done(); r.rolloutPollLoop(ctx) }()
	// Queue startup and connection triggers before the loop consumes either.
	err := r.ensureRPC(ctx)
	if err == nil {
		r.triggerSync(true)
	}
	go func() { defer r.wg.Done(); r.syncLoop(ctx) }()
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
	// The pointer is cleared before loss delivery. Cross the publication
	// barrier before starting a replacement, in connectMu -> inputMu -> mu order.
	r.mu.Unlock()
	r.inputMu.Lock()
	r.mu.Lock()
	r.inputMu.Unlock()
	if r.stopped {
		r.mu.Unlock()
		return model.NewError(model.ErrorCodeAgentUnavailable, "codex runtime stopped")
	}
	retireGeneration(&r.connectionDone)
	retireGeneration(&r.desktopDone)
	r.rpcGen++
	gen := r.rpcGen
	procCtx := r.rtCtx
	r.mu.Unlock()
	if procCtx == nil {
		procCtx = context.Background()
	}

	// #432 P0-1: Bind codex app-server subprocess to long-lived rtCtx (poolCtx), NEVER short-lived callerCtx!
	rpc, err := StartStdioAppServer(procCtx, r.binary, r.homeDir, func(method string, params json.RawMessage) {
		r.notification(gen, method, params)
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
	// Even a connection with no start notification yet needs an
	// identity when its loss races a replacement start.
	if r.connectionDone == nil {
		r.connectionDone = make(chan struct{})
	}
	generation := r.rpcGen
	connection := r.connectionDone
	retireGeneration(&r.connectionDone)
	retireGeneration(&r.desktopDone)
	r.authGen++
	r.evidenceEpoch++
	clear(r.notFoundStreaks)
	r.rpcGen++
	pending := len(r.pendingInputs) > 0
	clear(r.policies)
	approvals, _ := r.retireRequestsLocked("", "")
	clear(r.activeRPCTurns)
	// The file cursor and represented messages outlive the RPC connection.
	for id, o := range r.turnOwners {
		o.advance()
		clear(o.sends)
		// Lost RPC ownership is a replay boundary, not a represented end.
		if _, seeded := r.rolloutOffsets[id]; !seeded {
			o.replay = append(o.replay, o.order...)
		}
		clear(o.confirmed)
		clear(o.native)
		o.order = nil
		o.latest = ""
	}
	r.mu.Unlock()
	if unexpected || pending || len(approvals) > 0 {
		r.emitFact(model.FactRuntimeLost{Generation: generation, Connection: connection, FactMeta: model.FactMeta{TsMs: time.Now().UnixMilli(), AgentID: AgentID, SourceID: r.env.StandardSourceID}, Reason: "Codex 进程已断开"})
	}
	for _, p := range approvals {
		r.emitExpiredApproval(p)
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
	defer r.wg.Wait()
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
	var err error
	if rpc != nil {
		err = rpc.Close()
	}
	// All pending approvals have been retired. Timers, turn completion
	// and writes that already took ownership may still be publishing.
	r.approvalWG.Wait()
	r.mu.Lock()
	r.callbacksClosed = true // No further wg.Add can race the final Wait.
	r.mu.Unlock()
	return err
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
