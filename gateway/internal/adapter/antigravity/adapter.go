package antigravity

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/adapter"
	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/google/uuid"
)

const (
	AgentID                = "antigravity"
	HookEndpointPath       = "/internal/hooks/antigravity"
	HookTokenHeader        = adapter.HookTokenHeader
	DefaultApprovalTimeout = 75 * time.Second
	ReadOnlyHintText       = "只读观察模式：请在 Antigravity 面板启用 Conduit Sidecar 或安装 agy CLI 以开启双向发送"
	maxParentCacheSize     = 2000
	hookParentLookupLimit  = 400 * time.Millisecond
)

// Title & status merge priority constants (higher wins).
const (
	titlePrioFallback   = 10 // first USER_INPUT or UUID
	titlePrioHook       = 20
	titlePrioAnnotation = 30 // annotations/*.pbtxt
	titlePrioSidecar    = 40 // ConversationService annotations.title / state.summary

	statusPrioDefault  = 10 // IDLE
	statusPrioSidecar  = 20 // ConversationService.runState & normal Hook RUNNING/IDLE
	statusPrioApproval = 30 // Hook WAITING_APPROVAL (only locked while approval pending)
)

type Config struct {
	HookToken       string
	ApprovalTimeout time.Duration
	AgyBinary       string
	AgentAPIBinary  string
	LSAddress       string
	CSRFToken       string
	DataDir         string
	ConfigDir       string
	EnableGitDiff   bool
}

type managedRun struct {
	turnID string
	cancel func()
}

type sessionMeta struct {
	titlePriority  int
	statusPriority int
	hydrated       bool
	lastSendTurnAt time.Time
}

type sessionMergeOpts struct {
	ConvID          string
	Title           string
	TitlePrio       int
	WorkspaceRoot   string
	Status          conduitv2.SessionStatus
	StatusPrio      int
	Origin          conduitv2.SessionOrigin
	Caps            *conduitv2.Capabilities
	CreatedAtMs     int64
	UpdatedAtMs     int64
	TranscriptPath  string
	HasPinned       bool
	Pinned          bool
	HasArchived     bool
	Archived        bool
	Tags            []string
	ParentSessionID string
	RootSessionID   string
	MetadataPatch   map[string]any
}

type Adapter struct {
	cfg           Config
	sidecar       *SidecarClient
	projects      *projectCache
	sideQuestions *SideQuestionIndex
	usageCache    *UsageCache
	sink          adapter.EventSink

	mu               sync.Mutex
	sessions         map[string]*conduitv2.Session
	metas            map[string]*sessionMeta
	sessionLocks     map[string]*sync.Mutex
	transcriptPaths  map[string]string // session_id -> transcript.jsonl path
	oldestOffsets    map[string]int64  // session_id -> oldest hydrated byte offset
	tailers          map[string]*TranscriptTailer
	watches          map[string]*activeWatch
	artifactMtimes   map[string]int64
	pendingApprovals map[string]chan *conduitv2.Approval
	activeRuns       map[string]*managedRun
	parentCache      map[string]string // convID -> parentConvID ("" = confirmed top-level)
	lastRefresh      time.Time
}

// CanonicalSessionID builds the single deduplicated primary key "agy:<conversation_id>".
func CanonicalSessionID(conversationID string) string {
	conversationID = strings.TrimPrefix(strings.TrimSpace(conversationID), "agy:")
	if conversationID == "" {
		conversationID = "default"
	}
	return "agy:" + conversationID
}

func New(cfg Config) *Adapter {
	if cfg.ApprovalTimeout <= 0 {
		cfg.ApprovalTimeout = DefaultApprovalTimeout
	}
	if cfg.HookToken == "" {
		b := make([]byte, 32)
		_, _ = rand.Read(b)
		cfg.HookToken = hex.EncodeToString(b)
	}
	sc := NewSidecarClient(cfg)
	if cfg.AgyBinary == "" {
		cfg.AgyBinary = sc.agyBin
	}
	return &Adapter{
		cfg:              cfg,
		sidecar:          sc,
		projects:         newProjectCache(sc.ProjectsDir()),
		sideQuestions:    NewSideQuestionIndex(sc.AnnotationsDir()),
		usageCache:       NewUsageCache(),
		sessions:         make(map[string]*conduitv2.Session),
		metas:            make(map[string]*sessionMeta),
		sessionLocks:     make(map[string]*sync.Mutex),
		transcriptPaths:  make(map[string]string),
		oldestOffsets:    make(map[string]int64),
		tailers:          make(map[string]*TranscriptTailer),
		watches:          make(map[string]*activeWatch),
		artifactMtimes:   make(map[string]int64),
		pendingApprovals: make(map[string]chan *conduitv2.Approval),
		activeRuns:       make(map[string]*managedRun),
		parentCache:      make(map[string]string),
	}
}

func (a *Adapter) cacheParent(convID, parentConvID string) {
	if convID == "" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.parentCache) >= maxParentCacheSize {
		// Simple bounded reset to keep memory strictly capped at maxParentCacheSize.
		a.parentCache = make(map[string]string, maxParentCacheSize/2)
	}
	a.parentCache[convID] = parentConvID
}

func (a *Adapter) lookupCachedParent(convID string) (parentConvID string, ok bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	p, exists := a.parentCache[convID]
	return p, exists
}

func (a *Adapter) sessionLock(sessionID string) *sync.Mutex {
	a.mu.Lock()
	defer a.mu.Unlock()
	m, ok := a.sessionLocks[sessionID]
	if !ok {
		m = &sync.Mutex{}
		a.sessionLocks[sessionID] = m
	}
	return m
}

func (a *Adapter) HookToken() string {
	return a.cfg.HookToken
}

func (a *Adapter) Probe() EnvProbe {
	return a.sidecar.Probe()
}

// Diagnostics implements adapter.DiagnosticsProvider without exposing secrets.
func (a *Adapter) Diagnostics() (string, map[string]any) {
	p := a.sidecar.Probe()
	return p.Mode, map[string]any{
		"has_ls_addr":      p.HasLSAddr,
		"has_csrf":         p.HasCSRF,
		"has_agentapi":     p.HasAgentAPI,
		"has_agy":          p.HasAgy,
		"data_dir":         p.DataDir,
		"brain_dir":        p.BrainDir,
		"brain_dir_exists": p.BrainDirExists,
	}
}

// HookSpec implements adapter.HTTPHookProvider.
func (a *Adapter) HookSpec() (string, string, http.Handler) {
	return HookEndpointPath, a.cfg.HookToken, a.HookHandler()
}

// OfflineHookFallback returns the safe Antigravity protojson decision when the gateway is unreachable.
func OfflineHookFallback(reason string) []byte {
	out, _ := json.Marshal(HookDecisionResponse{
		Decision: "ask",
		Reason:   reason,
	})
	return out
}

// AttachedCapabilities declares honest capabilities for desktop sessions observed via
// official Antigravity Hooks + transcript.jsonl + artifactDirectoryPath.
func AttachedCapabilities() *conduitv2.Capabilities {
	return &conduitv2.Capabilities{
		InteractiveApproval:          conduitv2.ApprovalCapability_APPROVAL_CAPABILITY_HOOK,
		ApprovalArgOverwrite:         true,
		StreamingGranularity:         conduitv2.StreamingGranularity_STREAMING_GRANULARITY_STEP,
		StructuredDiff:               true,
		SubagentGraph:                true,
		Artifacts:                    true,
		Interrupt:                    conduitv2.InterruptCapability_INTERRUPT_CAPABILITY_NONE,
		SendMessage:                  false,
		CreateSession:                false,
		AttachExistingDesktopSession: true,
		RawTerminal:                  false,
		HistoryPagination:            true,
		FileAccess:                   true,
		Automations:                  true,
		CanDeleteSession:             true,
		ModelScope:                   conduitv2.ControlScope_CONTROL_SCOPE_READ_ONLY,
		SlashCommandScope:            conduitv2.ControlScope_CONTROL_SCOPE_UNSUPPORTED,
		PermissionScope:              conduitv2.ControlScope_CONTROL_SCOPE_READ_ONLY,
		VendorExtensions:             []string{"ext.antigravity.transcript"},
	}
}

// SidecarCapabilities declares capabilities when running inside Antigravity Sidecar.
// Remote rename/pin/archive are advertised only when ConversationService (hasLS) is available.
func SidecarCapabilities(canSend, hasLS bool) *conduitv2.Capabilities {
	caps := AttachedCapabilities()
	caps.SendMessage = canSend
	caps.CreateSession = canSend
	caps.MessageQueue = canSend
	if canSend {
		caps.ModelScope = conduitv2.ControlScope_CONTROL_SCOPE_NEXT_TURN
		caps.SlashCommandScope = conduitv2.ControlScope_CONTROL_SCOPE_NEXT_TURN
		caps.SupportedAttachments = []string{"image/*", "*/*"}
	}
	caps.PermissionScope = conduitv2.ControlScope_CONTROL_SCOPE_READ_ONLY
	if hasLS {
		caps.CanRenameSession = true
		caps.CanPinSession = true
		caps.CanArchiveSession = true
		caps.CanDeleteSession = true
	}
	return caps
}

// BranchCapabilities declares honest capabilities for a branch (/btw side question) conversation:
// supports upward history and send_message (when agentapi available), without remote rename/pin/archive/delete.
func BranchCapabilities(canSend bool) *conduitv2.Capabilities {
	caps := AttachedCapabilities()
	caps.SendMessage = canSend
	caps.CreateSession = false
	caps.MessageQueue = canSend
	caps.CanDeleteSession = false
	if canSend {
		caps.ModelScope = conduitv2.ControlScope_CONTROL_SCOPE_NEXT_TURN
		caps.SlashCommandScope = conduitv2.ControlScope_CONTROL_SCOPE_NEXT_TURN
		caps.SupportedAttachments = []string{"image/*", "*/*"}
	}
	caps.PermissionScope = conduitv2.ControlScope_CONTROL_SCOPE_READ_ONLY
	return caps
}

// ManagedCapabilities declares honest capabilities for gateway-managed headless sessions
// spawned via official `agy -p "<prompt>" --output-format stream-json`.
func ManagedCapabilities() *conduitv2.Capabilities {
	return &conduitv2.Capabilities{
		InteractiveApproval:          conduitv2.ApprovalCapability_APPROVAL_CAPABILITY_HOOK,
		ApprovalArgOverwrite:         true,
		StreamingGranularity:         conduitv2.StreamingGranularity_STREAMING_GRANULARITY_TOKEN,
		StructuredDiff:               true,
		SubagentGraph:                true,
		Artifacts:                    true,
		Interrupt:                    conduitv2.InterruptCapability_INTERRUPT_CAPABILITY_SIGINT,
		SendMessage:                  true,
		CreateSession:                true,
		AttachExistingDesktopSession: true,
		RawTerminal:                  false,
		HistoryPagination:            true,
		MessageQueue:                 true,
		FileAccess:                   true,
		Automations:                  true,
		CanRenameSession:             true,
		CanPinSession:                true,
		CanArchiveSession:            true,
		CanDeleteSession:             true,
		ModelScope:                   conduitv2.ControlScope_CONTROL_SCOPE_CREATE_ONLY,
		SlashCommandScope:            conduitv2.ControlScope_CONTROL_SCOPE_NEXT_TURN,
		PermissionScope:              conduitv2.ControlScope_CONTROL_SCOPE_READ_ONLY,
		SupportedAttachments:         []string{"image/*", "*/*"},
		VendorExtensions:             []string{"ext.antigravity.stream_json"},
	}
}

// AuthorizedRoots implements adapter.AuthorizedRootsProvider so FileGuard allows
// read-only access to this session's Antigravity brain/<convID> artifacts without
// hardcoding vendor directories inside internal/core.
func (a *Adapter) AuthorizedRoots(sessionID string) []string {
	if a.sidecar == nil || a.sidecar.BrainDir() == "" {
		return nil
	}
	convID := strings.TrimPrefix(strings.TrimSpace(sessionID), "agy:")
	if convID == "" {
		return nil
	}
	return []string{filepath.Join(a.sidecar.BrainDir(), convID)}
}

func (a *Adapter) effectiveAttachedCapabilities() *conduitv2.Capabilities {
	mode := a.sidecar.Mode()
	if mode == ModeSidecarFull || mode == ModeSidecarAgentAPI {
		return SidecarCapabilities(a.sidecar.agentAPIBin != "", a.sidecar.HasLS())
	}
	return AttachedCapabilities()
}

func (a *Adapter) defaultAgentCapabilities() *conduitv2.Capabilities {
	switch a.sidecar.Mode() {
	case ModeSidecarFull, ModeSidecarAgentAPI:
		return SidecarCapabilities(true, a.sidecar.HasLS())
	case ModeStandaloneAgy:
		return ManagedCapabilities()
	default:
		return AttachedCapabilities()
	}
}

func (a *Adapter) Info() *conduitv2.AgentInfo {
	probe := a.sidecar.Probe()
	reason := ""
	if probe.Mode == ModeStandaloneReadOnly {
		reason = ReadOnlyHintText
	}
	return &conduitv2.AgentInfo{
		AgentId:             AgentID,
		DisplayName:         "Google Antigravity",
		Version:             "1.2.0-sidecar",
		Available:           true,
		UnavailableReason:   reason,
		DefaultCapabilities: a.defaultAgentCapabilities(),
	}
}

func (a *Adapter) Init(ctx context.Context, sink adapter.EventSink) error {
	a.sink = sink
	_ = a.discoverSessions(ctx, false)
	if a.sidecar.HasLS() {
		a.pruneStaleSessions(ctx)
	}
	return nil
}

// pruneStaleSessions reconciles SQLite antigravity sessions against ConversationService.
// Even when pagination hits the 10-page (1,000 ID) cap (complete == false), the fetched IDs
// serve as a known whitelist and up to maxPruneVerifyPerPass (50) remaining local rows are
// individually verified via GetConversation: only confirmed subagents or 404s are pruned,
// while valid top-level conversations beyond 1,000 and transient errors are always preserved.
func (a *Adapter) pruneStaleSessions(ctx context.Context) {
	if a.sink == nil || !a.sidecar.HasLS() {
		return
	}
	const maxPruneVerifyPerPass = 50

	pruneCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	topLevelIDs, _, err := a.sidecar.ListAllTopLevelConversationIDs(pruneCtx, 10)
	if err != nil {
		return
	}

	// Seed parentCache for all confirmed top-level conversations, and whitelist all known branch IDs.
	for id := range topLevelIDs {
		a.cacheParent(id, "")
	}
	knownBranches := a.sideQuestions.AllBranchIDs()
	for bid := range knownBranches {
		topLevelIDs[bid] = struct{}{}
	}

	stored, err := a.sink.ListAgentSessions(AgentID)
	if err != nil {
		return
	}

	verified := 0
	for _, s := range stored {
		if verified >= maxPruneVerifyPerPass || pruneCtx.Err() != nil {
			break
		}
		if !strings.HasPrefix(s.SessionId, "agy:") || strings.HasPrefix(s.SessionId, "agy-managed-") {
			continue
		}
		convID := s.NativeId
		if convID == "" {
			convID = strings.TrimPrefix(s.SessionId, "agy:")
		}
		if _, ok := topLevelIDs[convID]; ok {
			continue
		}

		// Verify each non-whitelisted local row individually via GetConversation.
		verified++
		conv, err := a.sidecar.GetConversation(pruneCtx, convID)
		if err != nil {
			if errors.Is(err, ErrIsSideQuestion) {
				// Valid branch conversation: NEVER delete!
				continue
			}
			if errors.Is(err, ErrConversationNotFound) {
				a.dropLocalSession(s.SessionId)
				_ = a.sink.PruneSessionCascade(s.SessionId)
			}
			// Network errors / 5xx: ALWAYS preserve!
			continue
		}
		if conv == nil {
			continue
		}
		if conv.Metadata.ParentConversationID != "" {
			a.cacheParent(convID, conv.Metadata.ParentConversationID)
			if s.Kind == conduitv2.SessionKind_SESSION_KIND_SUBAGENT {
				// Lazily registered Swarm worker session: keep intact so mobile drill-down works.
				continue
			}
			if s.HeadSeq == 0 && s.PendingApprovalCount == 0 {
				// Empty subagent placeholder: delete cleanly without tombstone.
				a.dropLocalSession(s.SessionId)
				_ = a.sink.PruneSessionCascade(s.SessionId)
			} else {
				// Has history or pending approval: backfill parent_session_id so mobile hides it from top-level list.
				parentSID := CanonicalSessionID(conv.Metadata.ParentConversationID)
				rootSID := parentSID
				if conv.Metadata.RootConversationID != "" {
					rootSID = CanonicalSessionID(conv.Metadata.RootConversationID)
				}
				if s.Collaboration == nil {
					s.Collaboration = &conduitv2.CollaborationSummary{}
				}
				s.Collaboration.ParentSessionId = parentSID
				s.Collaboration.RootSessionId = rootSID
				s.Kind = conduitv2.SessionKind_SESSION_KIND_SUBAGENT
				a.mu.Lock()
				if mem, ok := a.sessions[s.SessionId]; ok {
					if mem.Collaboration == nil {
						mem.Collaboration = &conduitv2.CollaborationSummary{}
					}
					mem.Collaboration.ParentSessionId = parentSID
					mem.Collaboration.RootSessionId = rootSID
					mem.Kind = conduitv2.SessionKind_SESSION_KIND_SUBAGENT
				}
				a.mu.Unlock()
				_ = a.sink.UpsertSession(s)
			}
		} else {
			a.cacheParent(convID, "")
		}
	}
}

func isSubagentMetadata(metaJSON string) bool {
	if strings.TrimSpace(metaJSON) == "" {
		return false
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(metaJSON), &m); err != nil {
		return false
	}
	ck, _ := m["child_kind"].(string)
	return ck == "subagent"
}

func (a *Adapter) dropLocalSession(sessionID string) {
	a.mu.Lock()
	if w, ok := a.watches[sessionID]; ok {
		w.stop()
		delete(a.watches, sessionID)
	}
	delete(a.sessions, sessionID)
	delete(a.metas, sessionID)
	delete(a.tailers, sessionID)
	delete(a.transcriptPaths, sessionID)
	delete(a.oldestOffsets, sessionID)
	a.mu.Unlock()
}

// RefreshSessions refreshes lightweight session metadata (throttled for normal refreshes,
// immediate when includeArchived is requested).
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

func (a *Adapter) discoverSessions(ctx context.Context, includeArchived bool) error {
	brainDir := a.sidecar.BrainDir()
	annotationsDir := a.sidecar.AnnotationsDir()

	// Level 1: Authoritative ConversationService list when running inside Sidecar.
	if a.sidecar.HasLS() {
		convs, err := a.sidecar.ListConversations(ctx, maxDiscoverySessions, includeArchived)
		if err == nil && len(convs) > 0 {
			// Bounded subagent check: up to 5 top-level IDLE sessions updated within 30m, 2s total budget.
			subBudgetCtx, cancelSub := context.WithTimeout(ctx, 2*time.Second)
			defer cancelSub()
			nowMs := time.Now().UnixMilli()
			const recentWindowMs = int64(30 * 60 * 1000)
			subChecksDone := 0

			for _, conv := range convs {
				if a.sink != nil && a.sink.IsSessionDismissed(CanonicalSessionID(conv.ID)) {
					continue
				}
				title := strings.TrimSpace(conv.Annotations.Title)
				if title == "" {
					title = strings.TrimSpace(conv.State.Summary)
				}
				if title == "" {
					title = ReadAnnotationTitle(annotationsDir, conv.ID)
				}
				tp := ""
				if brainDir != "" {
					tp = PreferFullTranscriptPath(filepath.Join(brainDir, conv.ID, ".system_generated", "logs", "transcript.jsonl"))
				}
				createdMs := parseRFC3339Ms(conv.Metadata.CreateTime)
				updatedMs := parseRFC3339Ms(conv.State.UpdateTime)
				if updatedMs == 0 {
					updatedMs = createdMs
				}

				status := mapRunState(conv.State.RunState)
				metaPatch := map[string]any{
					"session_category": "user",
				}
				if HasSwarmDir(brainDir, conv.ID) {
					metaPatch["has_subagent_graph"] = true
				}
				if status == conduitv2.SessionStatus_SESSION_STATUS_IDLE &&
					conv.Metadata.ParentConversationID == "" &&
					subChecksDone < 5 &&
					updatedMs > 0 && (nowMs-updatedMs) <= recentWindowMs &&
					subBudgetCtx.Err() == nil {
					subChecksDone++
					if children, err := a.sidecar.ListChildConversations(subBudgetCtx, conv.ID); err == nil {
						if len(children) > 0 {
							metaPatch["has_subagent_graph"] = true
						}
						runningChildren := 0
						for _, ch := range children {
							if mapRunState(ch.State.RunState) == conduitv2.SessionStatus_SESSION_STATUS_RUNNING {
								runningChildren++
							}
						}
						if runningChildren > 0 {
							status = conduitv2.SessionStatus_SESSION_STATUS_RUNNING
							metaPatch["activity_label"] = fmt.Sprintf("等待子代理执行 (%d)", runningChildren)
							metaPatch["active_subagents"] = runningChildren
						} else {
							metaPatch["activity_label"] = nil
							metaPatch["active_subagents"] = nil
						}
					}
				} else if status == conduitv2.SessionStatus_SESSION_STATUS_IDLE {
					metaPatch["activity_label"] = nil
					metaPatch["active_subagents"] = nil
				}

				wsRoot := ""
				projID := strings.TrimSpace(conv.Metadata.ProjectID)
				if projID != "" && !strings.EqualFold(projID, "outside-of-project") {
					metaPatch["project_id"] = projID
					if proj, ok := a.projects.Get(projID); ok {
						metaPatch["project_name"] = proj.Name
						wsRoot = proj.WorkspacePath
						if proj.IsBackground {
							metaPatch["session_category"] = "background"
						}
					} else {
						metaPatch["project_name"] = projID
					}
				} else {
					metaPatch["project_id"] = nil
					metaPatch["project_name"] = nil
				}
				if conv.Annotations.Starred {
					metaPatch["starred"] = true
				} else {
					metaPatch["starred"] = nil
				}
				if conv.Annotations.ConversationGroupID != "" {
					metaPatch["conversation_group_id"] = conv.Annotations.ConversationGroupID
				}

				tags := mergeStringSlice(conv.Metadata.Tags, conv.Annotations.Tags)
				parentSID := ""
				if conv.Metadata.ParentConversationID != "" {
					parentSID = CanonicalSessionID(conv.Metadata.ParentConversationID)
				}
				rootSID := ""
				if conv.Metadata.RootConversationID != "" {
					rootSID = CanonicalSessionID(conv.Metadata.RootConversationID)
				}

				parentSess := a.upsertMergedSession(sessionMergeOpts{
					ConvID:          conv.ID,
					Title:           title,
					TitlePrio:       titlePrioSidecar,
					WorkspaceRoot:   wsRoot,
					Status:          status,
					StatusPrio:      statusPrioSidecar,
					Origin:          conduitv2.SessionOrigin_SESSION_ORIGIN_ATTACHED,
					Caps:            a.effectiveAttachedCapabilities(),
					CreatedAtMs:     createdMs,
					UpdatedAtMs:     updatedMs,
					TranscriptPath:  tp,
					HasPinned:       true,
					Pinned:          conv.Annotations.Pinned,
					HasArchived:     true,
					Archived:        conv.Annotations.Archived,
					Tags:            tags,
					ParentSessionID: parentSID,
					RootSessionID:   rootSID,
					MetadataPatch:   metaPatch,
				})
				a.attachBranchesForParent(subBudgetCtx, conv.ID, parentSess.Title, wsRoot, brainDir, updatedMs, nowMs, recentWindowMs)
			}
			return nil
		}
	}

	// Level 2 & Level 3 fallback: lightweight local brain/<uuid> metadata scan.
	discovered := ScanLocalBrainSessions(brainDir, annotationsDir, maxDiscoverySessions)
	nowMs := time.Now().UnixMilli()
	const recentWindowMs = int64(30 * 60 * 1000)
	for _, d := range discovered {
		if a.sink != nil && a.sink.IsSessionDismissed(CanonicalSessionID(d.ConvID)) {
			continue
		}
		// Skip known branch IDs in top-level scan; they are attached under their parent below.
		if _, isBranch := a.sideQuestions.LookupBranch(d.ConvID); isBranch {
			continue
		}
		prio := titlePrioFallback
		if ReadAnnotationTitle(annotationsDir, d.ConvID) != "" {
			prio = titlePrioAnnotation
		}
		metaPatch := map[string]any{"session_category": "user"}
		if HasSwarmDir(brainDir, d.ConvID) {
			metaPatch["has_subagent_graph"] = true
		}
		parentSess := a.upsertMergedSession(sessionMergeOpts{
			ConvID:         d.ConvID,
			Title:          d.Title,
			TitlePrio:      prio,
			Status:         conduitv2.SessionStatus_SESSION_STATUS_IDLE,
			StatusPrio:     statusPrioDefault,
			Origin:         conduitv2.SessionOrigin_SESSION_ORIGIN_ATTACHED,
			Caps:           a.effectiveAttachedCapabilities(),
			CreatedAtMs:    d.UpdatedAtMs,
			UpdatedAtMs:    d.UpdatedAtMs,
			TranscriptPath: d.TranscriptPath,
			MetadataPatch:  metaPatch,
		})
		a.attachBranchesForParent(ctx, d.ConvID, parentSess.Title, "", brainDir, d.UpdatedAtMs, nowMs, recentWindowMs)
	}
	return nil
}

func (a *Adapter) attachBranchesForParent(
	ctx context.Context,
	parentConvID, parentTitle, workspaceRoot, brainDir string,
	parentUpdatedMs, nowMs, recentWindowMs int64,
) {
	branches := a.sideQuestions.BranchesForParent(parentConvID)
	parentSID := CanonicalSessionID(parentConvID)
	if len(branches) == 0 {
		return
	}

	activeCount := 0
	canSendBranch := (a.sidecar.Mode() == ModeSidecarFull || a.sidecar.Mode() == ModeSidecarAgentAPI) && a.sidecar.agentAPIBin != ""

	for _, b := range branches {
		tp := ""
		bUpdated := parentUpdatedMs
		if brainDir != "" {
			tp = PreferFullTranscriptPath(filepath.Join(brainDir, b.BranchID, ".system_generated", "logs", "transcript.jsonl"))
			if info, err := os.Stat(tp); err == nil && !info.IsDir() {
				bUpdated = info.ModTime().UnixMilli()
			}
		}

		bStatus := conduitv2.SessionStatus_SESSION_STATUS_IDLE
		bMeta := map[string]any{
			"child_kind":       "branch",
			"parent_title":     parentTitle,
			"session_category": "user",
		}

		// Preserve existing hook-driven RUNNING state unless it was driven by active_subagents that are now finished.
		branchSID := CanonicalSessionID(b.BranchID)
		var hadActiveSubagents bool
		a.mu.Lock()
		if existing, ok := a.sessions[branchSID]; ok && existing.GetActivity().GetStatus() == conduitv2.SessionStatus_SESSION_STATUS_RUNNING {
			bStatus = conduitv2.SessionStatus_SESSION_STATUS_RUNNING
			if existing.GetActivity().GetActiveSubagents() > 0 {
				hadActiveSubagents = true
			}
		}
		a.mu.Unlock()

		if a.sidecar.HasLS() && ctx.Err() == nil && bUpdated > 0 && (nowMs-bUpdated) <= recentWindowMs {
			if grandchildren, err := a.sidecar.ListChildConversations(ctx, b.BranchID); err == nil {
				runningGrand := 0
				for _, gc := range grandchildren {
					if mapRunState(gc.State.RunState) == conduitv2.SessionStatus_SESSION_STATUS_RUNNING {
						runningGrand++
					}
				}
				if runningGrand > 0 {
					bStatus = conduitv2.SessionStatus_SESSION_STATUS_RUNNING
					bMeta["activity_label"] = fmt.Sprintf("等待子代理执行 (%d)", runningGrand)
					bMeta["active_subagents"] = runningGrand
				} else {
					if hadActiveSubagents || (tp != "" && (nowMs-bUpdated) >= 15*1000) {
						bStatus = conduitv2.SessionStatus_SESSION_STATUS_IDLE
					}
					if bStatus == conduitv2.SessionStatus_SESSION_STATUS_IDLE {
						bMeta["activity_label"] = nil
						bMeta["active_subagents"] = nil
					}
				}
			}
		}

		if bStatus == conduitv2.SessionStatus_SESSION_STATUS_RUNNING {
			activeCount++
		}

		a.upsertMergedSession(sessionMergeOpts{
			ConvID:          b.BranchID,
			Title:           b.Title,
			TitlePrio:       titlePrioAnnotation,
			WorkspaceRoot:   workspaceRoot,
			Status:          bStatus,
			StatusPrio:      statusPrioSidecar,
			Origin:          conduitv2.SessionOrigin_SESSION_ORIGIN_ATTACHED,
			Caps:            BranchCapabilities(canSendBranch),
			CreatedAtMs:     bUpdated,
			UpdatedAtMs:     bUpdated,
			TranscriptPath:  tp,
			ParentSessionID: parentSID,
			RootSessionID:   parentSID,
			MetadataPatch:   bMeta,
		})
	}

	parentPatch := map[string]any{
		"branch_count": len(branches),
	}
	if activeCount > 0 {
		parentPatch["active_branch_count"] = activeCount
	} else {
		parentPatch["active_branch_count"] = nil
	}
	a.patchSessionMetadata(parentSID, parentPatch)
}

func (a *Adapter) refreshParentActiveBranchCount(parentConvID string) {
	parentSID := CanonicalSessionID(parentConvID)
	branches := a.sideQuestions.BranchesForParent(parentConvID)
	if len(branches) == 0 {
		return
	}
	activeCount := 0
	a.mu.Lock()
	for _, b := range branches {
		if s, ok := a.sessions[CanonicalSessionID(b.BranchID)]; ok {
			st := s.GetActivity().GetStatus()
			if st == conduitv2.SessionStatus_SESSION_STATUS_RUNNING || st == conduitv2.SessionStatus_SESSION_STATUS_WAITING_APPROVAL {
				activeCount++
			}
		}
	}
	a.mu.Unlock()
	patch := map[string]any{"branch_count": len(branches)}
	if activeCount > 0 {
		patch["active_branch_count"] = activeCount
	} else {
		patch["active_branch_count"] = nil
	}
	a.patchSessionMetadata(parentSID, patch)
}

func mergeStringSlice(a, b []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, s := range append(append([]string(nil), a...), b...) {
		s = strings.TrimSpace(s)
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func applyMetadataPatchToSession(sess *conduitv2.Session, patch map[string]any) {
	if sess == nil || len(patch) == 0 {
		return
	}
	for k, v := range patch {
		switch k {
		case "session_category":
			if s, ok := v.(string); ok {
				if s == "background" {
					sess.Kind = conduitv2.SessionKind_SESSION_KIND_BACKGROUND
				} else if sess.Kind == conduitv2.SessionKind_SESSION_KIND_UNSPECIFIED {
					sess.Kind = conduitv2.SessionKind_SESSION_KIND_USER
				}
			}
		case "child_kind":
			if s, ok := v.(string); ok {
				switch s {
				case "branch":
					sess.Kind = conduitv2.SessionKind_SESSION_KIND_BRANCH
				case "subagent":
					sess.Kind = conduitv2.SessionKind_SESSION_KIND_SUBAGENT
				}
			}
		case "project_id":
			if v == nil {
				if sess.Project != nil {
					sess.Project.ProjectId = ""
				}
			} else if s, ok := v.(string); ok {
				if sess.Project == nil {
					sess.Project = &conduitv2.ProjectRef{}
				}
				sess.Project.ProjectId = s
			}
		case "project_name":
			if v == nil {
				if sess.Project != nil {
					sess.Project.ProjectName = ""
				}
			} else if s, ok := v.(string); ok {
				if sess.Project == nil {
					sess.Project = &conduitv2.ProjectRef{}
				}
				sess.Project.ProjectName = s
			}
		case "activity_label":
			if sess.Activity == nil {
				sess.Activity = &conduitv2.ActivityState{}
			}
			if v == nil {
				sess.Activity.Label = ""
			} else if s, ok := v.(string); ok {
				sess.Activity.Label = s
			}
		case "activity_started_at_ms":
			if sess.Activity == nil {
				sess.Activity = &conduitv2.ActivityState{}
			}
			if v == nil {
				sess.Activity.StartedAtMs = 0
			} else if n, ok := toInt64(v); ok {
				sess.Activity.StartedAtMs = n
			}
		case "active_subagents":
			if sess.Activity == nil {
				sess.Activity = &conduitv2.ActivityState{}
			}
			if v == nil {
				sess.Activity.ActiveSubagents = 0
			} else if n, ok := toInt64(v); ok {
				sess.Activity.ActiveSubagents = int32(n)
			}
		case "active_branch_count":
			if sess.Activity == nil {
				sess.Activity = &conduitv2.ActivityState{}
			}
			if v == nil {
				sess.Activity.ActiveBranches = 0
			} else if n, ok := toInt64(v); ok {
				sess.Activity.ActiveBranches = int32(n)
			}
		case "has_subagent_graph":
			if b, ok := v.(bool); ok {
				if sess.Collaboration == nil {
					sess.Collaboration = &conduitv2.CollaborationSummary{}
				}
				sess.Collaboration.HasSubagentGraph = b
			}
		case "branch_count":
			if n, ok := toInt64(v); ok {
				if sess.Collaboration == nil {
					sess.Collaboration = &conduitv2.CollaborationSummary{}
				}
				sess.Collaboration.BranchCount = int32(n)
			}
		case "parent_title":
			if s, ok := v.(string); ok {
				if sess.Collaboration == nil {
					sess.Collaboration = &conduitv2.CollaborationSummary{}
				}
				sess.Collaboration.ParentTitle = s
			}
		case "has_older_history":
			if b, ok := v.(bool); ok {
				if sess.History == nil {
					sess.History = &conduitv2.HistoryWindow{}
				}
				sess.History.HasOlder = b
			}
		case "oldest_cursor", "oldest_history_cursor":
			if s, ok := v.(string); ok {
				if sess.History == nil {
					sess.History = &conduitv2.HistoryWindow{}
				}
				sess.History.OldestCursor = s
			}
		case "readonly_hint":
			if v == nil {
				sess.ReadonlyHint = ""
			} else if s, ok := v.(string); ok {
				sess.ReadonlyHint = s
			}
		case "starred":
			if v == nil {
				sess.Starred = false
			} else if b, ok := v.(bool); ok {
				sess.Starred = b
			}
		case "conversation_group_id":
			if s, ok := v.(string); ok {
				sess.ConversationGroupId = s
			}
		}
	}
}

func toInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), true
	case int32:
		return int64(n), true
	case int64:
		return n, true
	case float64:
		return int64(n), true
	default:
		return 0, false
	}
}

func (a *Adapter) patchSessionMetadata(sessionID string, patch map[string]any) {
	a.mu.Lock()
	sess, ok := a.sessions[sessionID]
	if ok {
		applyMetadataPatchToSession(sess, patch)
	}
	a.mu.Unlock()
	if ok && a.sink != nil {
		_ = a.sink.UpsertSession(sess)
	}
}

func (a *Adapter) publishActivityState(sessionID string, status conduitv2.SessionStatus, activityLabel string, activeSubagents int) {
	if a.sink == nil {
		return
	}
	patch := map[string]any{}
	if status == conduitv2.SessionStatus_SESSION_STATUS_IDLE {
		patch["activity_label"] = nil
		patch["active_subagents"] = nil
		patch["activity_started_at_ms"] = nil
	} else {
		if strings.TrimSpace(activityLabel) != "" {
			patch["activity_label"] = strings.TrimSpace(activityLabel)
		} else {
			patch["activity_label"] = nil
		}
		if activeSubagents > 0 {
			patch["active_subagents"] = activeSubagents
		} else if activeSubagents == 0 {
			patch["active_subagents"] = nil
		}
	}

	a.mu.Lock()
	sess, ok := a.sessions[sessionID]
	if !ok {
		a.mu.Unlock()
		return
	}
	tp := a.transcriptPaths[sessionID]
	if sess.Activity == nil {
		sess.Activity = &conduitv2.ActivityState{}
	}
	prevStatus := sess.Activity.Status
	prevLabel := sess.Activity.Label
	prevSubs := sess.Activity.ActiveSubagents
	isChild := sess.Kind == conduitv2.SessionKind_SESSION_KIND_SUBAGENT
	if status == conduitv2.SessionStatus_SESSION_STATUS_RUNNING && sess.Activity.StartedAtMs <= 0 {
		startedAt := InferActiveRunStartedAtMs(tp, isChild)
		if startedAt <= 0 {
			startedAt = time.Now().UnixMilli()
		}
		patch["activity_started_at_ms"] = startedAt
	}
	applyMetadataPatchToSession(sess, patch)
	sess.Activity.Status = status
	changed := sess.Activity.Status != prevStatus || sess.Activity.Label != prevLabel || sess.Activity.ActiveSubagents != prevSubs
	a.mu.Unlock()

	if !changed {
		return
	}
	_ = a.sink.UpsertSession(sess)
	_ = a.sink.UpdateSessionStatus(sessionID, status, activityLabel)
}

func (a *Adapter) upsertMergedSession(opts sessionMergeOpts) *conduitv2.Session {
	sessionID := CanonicalSessionID(opts.ConvID)
	now := time.Now().UnixMilli()
	createdAtMs := opts.CreatedAtMs
	if createdAtMs == 0 {
		createdAtMs = now
	}
	updatedAtMs := opts.UpdatedAtMs
	if updatedAtMs == 0 {
		updatedAtMs = now
	}

	patch := make(map[string]any, len(opts.MetadataPatch)+1)
	for k, v := range opts.MetadataPatch {
		patch[k] = v
	}
	if opts.Caps != nil {
		if !opts.Caps.SendMessage {
			patch["readonly_hint"] = ReadOnlyHintText
		} else {
			patch["readonly_hint"] = nil
		}
	}
	if opts.Status == conduitv2.SessionStatus_SESSION_STATUS_IDLE {
		patch["activity_started_at_ms"] = nil
	} else if opts.Status == conduitv2.SessionStatus_SESSION_STATUS_RUNNING {
		if _, explicit := patch["activity_started_at_ms"]; !explicit {
			a.mu.Lock()
			existingStart := int64(0)
			if cur, ok := a.sessions[sessionID]; ok && cur.Activity != nil {
				existingStart = cur.Activity.StartedAtMs
			}
			tp := opts.TranscriptPath
			if tp == "" {
				tp = a.transcriptPaths[sessionID]
			}
			a.mu.Unlock()
			if existingStart <= 0 {
				isChild := opts.ParentSessionID != "" && opts.MetadataPatch["child_kind"] == "subagent"
				startedAt := InferActiveRunStartedAtMs(tp, isChild)
				if startedAt <= 0 {
					startedAt = now
				}
				patch["activity_started_at_ms"] = startedAt
			}
		}
	}

	a.mu.Lock()
	sess, exists := a.sessions[sessionID]
	meta := a.metas[sessionID]
	if !exists {
		title := opts.Title
		if title == "" {
			title = "Antigravity " + truncateRunes(opts.ConvID, 8)
		}
		tags := mergeStringSlice([]string{"antigravity"}, opts.Tags)
		var proj *conduitv2.ProjectRef
		if opts.WorkspaceRoot != "" {
			proj = &conduitv2.ProjectRef{WorkspaceRoot: opts.WorkspaceRoot}
		}
		var collab *conduitv2.CollaborationSummary
		if opts.ParentSessionID != "" || opts.RootSessionID != "" {
			collab = &conduitv2.CollaborationSummary{
				ParentSessionId: opts.ParentSessionID,
				RootSessionId:   opts.RootSessionID,
			}
		}
		sess = &conduitv2.Session{
			SessionId:     sessionID,
			AgentId:       AgentID,
			NativeId:      opts.ConvID,
			Origin:        opts.Origin,
			Kind:          conduitv2.SessionKind_SESSION_KIND_USER,
			Title:         title,
			Project:       proj,
			Activity:      &conduitv2.ActivityState{Status: opts.Status},
			Collaboration: collab,
			Capabilities:  opts.Caps,
			CreatedAtMs:   createdAtMs,
			UpdatedAtMs:   updatedAtMs,
			Pinned:        opts.Pinned,
			Archived:      opts.Archived,
			Tags:          tags,
		}
		applyMetadataPatchToSession(sess, patch)
		meta = &sessionMeta{
			titlePriority:  opts.TitlePrio,
			statusPriority: opts.StatusPrio,
		}
		a.sessions[sessionID] = sess
		a.metas[sessionID] = meta
	} else {
		if opts.Title != "" && opts.TitlePrio >= meta.titlePriority {
			sess.Title = opts.Title
			meta.titlePriority = opts.TitlePrio
		}
		if opts.WorkspaceRoot != "" {
			if sess.Project == nil {
				sess.Project = &conduitv2.ProjectRef{}
			}
			sess.Project.WorkspaceRoot = opts.WorkspaceRoot
		}
		if opts.ParentSessionID != "" {
			if sess.Collaboration == nil {
				sess.Collaboration = &conduitv2.CollaborationSummary{}
			}
			sess.Collaboration.ParentSessionId = opts.ParentSessionID
		}
		if opts.RootSessionID != "" {
			if sess.Collaboration == nil {
				sess.Collaboration = &conduitv2.CollaborationSummary{}
			}
			sess.Collaboration.RootSessionId = opts.RootSessionID
		}
		if opts.Status != conduitv2.SessionStatus_SESSION_STATUS_UNSPECIFIED && opts.StatusPrio >= meta.statusPriority {
			if sess.Activity == nil {
				sess.Activity = &conduitv2.ActivityState{}
			}
			sess.Activity.Status = opts.Status
			if opts.Status == conduitv2.SessionStatus_SESSION_STATUS_WAITING_APPROVAL {
				meta.statusPriority = statusPrioApproval
			} else {
				meta.statusPriority = opts.StatusPrio
			}
		}
		if opts.Caps != nil {
			sess.Capabilities = opts.Caps
		}
		if opts.HasPinned {
			sess.Pinned = opts.Pinned
		}
		if opts.HasArchived {
			sess.Archived = opts.Archived
		}
		if len(opts.Tags) > 0 {
			sess.Tags = mergeStringSlice(sess.Tags, opts.Tags)
		}
		if updatedAtMs > sess.UpdatedAtMs {
			sess.UpdatedAtMs = updatedAtMs
		}
		applyMetadataPatchToSession(sess, patch)
	}
	if opts.TranscriptPath != "" {
		a.transcriptPaths[sessionID] = PreferFullTranscriptPath(opts.TranscriptPath)
	}
	a.mu.Unlock()

	if a.sink != nil {
		_ = a.sink.UpsertSession(sess)
	}
	return sess
}

// HydrateSession lazily loads the trailing hot window (~40 items / 256 KiB) of transcript.jsonl
// on the first AttachSession call, serialized per session and backed by SQLite transcript_cursors.
func (a *Adapter) HydrateSession(ctx context.Context, sessionID string) error {
	if a.sink == nil {
		return nil
	}

	sessMu := a.sessionLock(sessionID)
	sessMu.Lock()
	defer sessMu.Unlock()

	a.mu.Lock()
	meta := a.metas[sessionID]
	tp := a.transcriptPaths[sessionID]
	if tp == "" {
		if sess, ok := a.sessions[sessionID]; ok && sess.NativeId != "" && a.sidecar.BrainDir() != "" {
			tp = filepath.Join(a.sidecar.BrainDir(), sess.NativeId, ".system_generated", "logs", "transcript.jsonl")
		}
	}
	if tp != "" {
		tp = PreferFullTranscriptPath(tp)
		a.transcriptPaths[sessionID] = tp
	}
	if meta != nil && meta.hydrated {
		// If transcript_full.jsonl appeared after initial hydration on compact transcript.jsonl,
		// fall through to path-change migration instead of skipping.
		curTailer := a.tailers[sessionID]
		if curTailer != nil && strings.EqualFold(filepath.Clean(curTailer.Path()), filepath.Clean(tp)) {
			a.mu.Unlock()
			if tp != "" {
				a.syncTranscriptLocked(sessionID, tp)
			}
			return nil
		}
	}
	if meta == nil {
		meta = &sessionMeta{}
		a.metas[sessionID] = meta
	}
	a.mu.Unlock()

	if tp == "" {
		return nil
	}

	info, err := os.Stat(tp)
	if err != nil || info.IsDir() {
		return nil
	}

	tailer := NewTranscriptTailer(tp)
	a.mu.Lock()
	if existing, ok := a.tailers[sessionID]; ok && strings.EqualFold(filepath.Clean(existing.Path()), filepath.Clean(tp)) {
		tailer = existing
	} else {
		a.tailers[sessionID] = tailer
	}
	a.mu.Unlock()

	// 1. Check persisted transcript_cursors to avoid duplicate hydration across gateway restarts.
	if savedPath, fwdOff, oldOff, ok := a.sink.GetTranscriptCursor(sessionID); ok &&
		strings.EqualFold(filepath.Clean(savedPath), filepath.Clean(tp)) &&
		info.Size() >= fwdOff {
		tailer.SetOffset(fwdOff)
		a.mu.Lock()
		a.oldestOffsets[sessionID] = oldOff
		meta.hydrated = true
		a.mu.Unlock()

		a.patchSessionMetadata(sessionID, map[string]any{
			"has_older_history": oldOff > 0,
			"oldest_cursor":     fmt.Sprintf("off:%d", oldOff),
		})

		// Catch up any lines appended while gateway was stopped.
		if lines, err := tailer.ReadNewLines(); err == nil && len(lines) > 0 {
			a.publishTranscriptLines(sessionID, tailer, lines)
			_ = a.sink.SaveTranscriptCursor(sessionID, tp, tailer.CurrentOffset(), oldOff)
		}
		return nil
	}

	// 2. No valid cursor: handle legacy DB sessions cleanly.
	itemCount, _ := a.sink.CountSessionItemEvents(sessionID)
	if itemCount > 0 {
		hasPending, _ := a.sink.HasPendingApprovals(sessionID)
		if !hasPending {
			_ = a.sink.ResetSessionEvents(sessionID)
		}
	}

	res, err := tailer.ReadTailWindow(hydrateTailWindowBytes, hydrateTargetRecords)
	if err != nil {
		return nil
	}

	if len(res.Lines) > 0 {
		a.publishTranscriptLines(sessionID, tailer, res.Lines)
	}
	_ = a.sink.SaveTranscriptCursor(sessionID, tp, res.ForwardOffset, res.OldestOffset)

	a.mu.Lock()
	a.oldestOffsets[sessionID] = res.OldestOffset
	meta.hydrated = true
	a.mu.Unlock()

	a.patchSessionMetadata(sessionID, map[string]any{
		"has_older_history": res.HasMore,
		"oldest_cursor":     fmt.Sprintf("off:%d", res.OldestOffset),
	})
	return nil
}

// FetchOlderHistory implements adapter.HistoryPaginator for conduit.history.v1 / fetch_older.
func (a *Adapter) FetchOlderHistory(ctx context.Context, sessionID, beforeCursor string, limit int) (*adapter.HistoryPage, error) {
	a.mu.Lock()
	tp := a.transcriptPaths[sessionID]
	defaultOldest := a.oldestOffsets[sessionID]
	if tp == "" {
		if sess, ok := a.sessions[sessionID]; ok && sess.NativeId != "" && a.sidecar.BrainDir() != "" {
			tp = PreferFullTranscriptPath(filepath.Join(a.sidecar.BrainDir(), sess.NativeId, ".system_generated", "logs", "transcript.jsonl"))
		}
	} else {
		tp = PreferFullTranscriptPath(tp)
	}
	a.mu.Unlock()

	if tp == "" {
		return &adapter.HistoryPage{HasMore: false, NextCursor: "off:0"}, nil
	}

	beforeOff := defaultOldest
	if strings.HasPrefix(beforeCursor, "off:") {
		if parsed, err := strconv.ParseInt(strings.TrimPrefix(beforeCursor, "off:"), 10, 64); err == nil {
			beforeOff = parsed
		}
	}
	if beforeOff <= 0 {
		return &adapter.HistoryPage{HasMore: false, NextCursor: "off:0"}, nil
	}

	var putBlob blobPutFunc
	if a.sink != nil {
		putBlob = a.sink.PutBlob
	}
	page, err := ReadOlderPage(tp, sessionID, beforeOff, limit, putBlob)
	if err != nil {
		return nil, err
	}
	return &adapter.HistoryPage{
		Items:      page.Items,
		HasMore:    page.HasMore,
		NextCursor: fmt.Sprintf("off:%d", page.NextOffset),
	}, nil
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

func (a *Adapter) CreateSession(ctx context.Context, req *conduitv2.CreateSessionRequest) (*conduitv2.Session, error) {
	mode := a.sidecar.Mode()
	modelArg := ""
	if req.ModelOverride != nil {
		if folded := FoldModelSelection(req.ModelOverride); folded != "" {
			modelArg = folded
		}
	}

	switch mode {
	case ModeSidecarFull:
		conv, err := a.sidecar.CreateConversation(ctx, req.Title, modelArg, req.InitialPrompt)
		if err != nil {
			return nil, fmt.Errorf("create Antigravity conversation failed: %w", err)
		}
		tp := ""
		if a.sidecar.BrainDir() != "" {
			tp = filepath.Join(a.sidecar.BrainDir(), conv.ID, ".system_generated", "logs", "transcript.jsonl")
		}
		title := req.Title
		if title == "" {
			title = conv.Annotations.Title
		}
		sess := a.upsertMergedSession(sessionMergeOpts{
			ConvID:         conv.ID,
			Title:          title,
			TitlePrio:      titlePrioSidecar,
			WorkspaceRoot:  req.WorkspaceRoot,
			Status:         mapRunState(conv.State.RunState),
			StatusPrio:     statusPrioSidecar,
			Origin:         conduitv2.SessionOrigin_SESSION_ORIGIN_ATTACHED,
			Caps:           a.effectiveAttachedCapabilities(),
			CreatedAtMs:    parseRFC3339Ms(conv.Metadata.CreateTime),
			UpdatedAtMs:    time.Now().UnixMilli(),
			TranscriptPath: tp,
			MetadataPatch:  map[string]any{"session_category": "user"},
		})
		if tp != "" {
			a.ensureActiveWatch(sess.SessionId, tp, false, watchKeepAliveWindow)
		}
		if modelArg != "" {
			a.mu.Lock()
			sess.ActiveModel = UnfoldModelName(modelArg)
			a.mu.Unlock()
			if a.sink != nil {
				_ = a.sink.UpsertSession(sess)
			}
		}
		return sess, nil

	case ModeSidecarAgentAPI:
		convID, err := a.sidecar.NewConversationViaAgentAPI(ctx, req.Title, modelArg, req.InitialPrompt)
		if err != nil {
			return nil, err
		}
		if convID == "" {
			convID = uuid.NewString()
		}
		tp := ""
		if a.sidecar.BrainDir() != "" {
			tp = filepath.Join(a.sidecar.BrainDir(), convID, ".system_generated", "logs", "transcript.jsonl")
		}
		sess := a.upsertMergedSession(sessionMergeOpts{
			ConvID:         convID,
			Title:          req.Title,
			TitlePrio:      titlePrioSidecar,
			WorkspaceRoot:  req.WorkspaceRoot,
			Status:         conduitv2.SessionStatus_SESSION_STATUS_RUNNING,
			StatusPrio:     statusPrioSidecar,
			Origin:         conduitv2.SessionOrigin_SESSION_ORIGIN_ATTACHED,
			Caps:           a.effectiveAttachedCapabilities(),
			CreatedAtMs:    time.Now().UnixMilli(),
			UpdatedAtMs:    time.Now().UnixMilli(),
			TranscriptPath: tp,
			MetadataPatch:  map[string]any{"session_category": "user"},
		})
		if tp != "" {
			a.ensureActiveWatch(sess.SessionId, tp, false, watchKeepAliveWindow)
		}
		if modelArg != "" {
			a.mu.Lock()
			sess.ActiveModel = UnfoldModelName(modelArg)
			a.mu.Unlock()
			if a.sink != nil {
				_ = a.sink.UpsertSession(sess)
			}
		}
		return sess, nil

	case ModeStandaloneAgy:
		now := time.Now().UnixMilli()
		title := req.Title
		if title == "" {
			title = "Antigravity CLI " + time.Now().Format("15:04:05")
		}
		convID := uuid.NewString()
		sess := a.upsertMergedSession(sessionMergeOpts{
			ConvID:        convID,
			Title:         title,
			TitlePrio:     titlePrioSidecar,
			WorkspaceRoot: req.WorkspaceRoot,
			Status:        conduitv2.SessionStatus_SESSION_STATUS_IDLE,
			StatusPrio:    statusPrioDefault,
			Origin:        conduitv2.SessionOrigin_SESSION_ORIGIN_MANAGED,
			Caps:          ManagedCapabilities(),
			CreatedAtMs:   now,
			UpdatedAtMs:   now,
			MetadataPatch: map[string]any{"session_category": "user"},
		})
		if modelArg != "" {
			a.mu.Lock()
			sess.ActiveModel = UnfoldModelName(modelArg)
			a.mu.Unlock()
			if a.sink != nil {
				_ = a.sink.UpsertSession(sess)
			}
		}
		if req.InitialPrompt != "" {
			if _, err := a.SendTurn(ctx, sess.SessionId, &conduitv2.SendTurnRequest{
				SessionId: sess.SessionId,
				Prompt:    req.InitialPrompt,
			}); err != nil {
				return nil, err
			}
		}
		return sess, nil

	default:
		return nil, errors.New("当前为只读观察模式（未检测到 Sidecar 或 agy CLI）：请在 Antigravity 面板启用 Conduit Sidecar 后再新建会话")
	}
}

func (a *Adapter) SendTurn(ctx context.Context, sessionID string, req *conduitv2.SendTurnRequest) (string, error) {
	a.mu.Lock()
	sess, ok := a.sessions[sessionID]
	tp := a.transcriptPaths[sessionID]
	a.mu.Unlock()
	if !ok {
		return "", fmt.Errorf("antigravity session %q not found", sessionID)
	}

	effectivePrompt := strings.TrimSpace(req.Prompt)
	if effectivePrompt == "" && len(req.AttachmentBlobIds) > 0 {
		effectivePrompt = "Please inspect the attached files."
	}
	if a.sink != nil && len(req.AttachmentBlobIds) > 0 {
		var refs []string
		for _, blobID := range req.AttachmentBlobIds {
			ref, err := a.sink.ResolveAttachmentRef(blobID)
			if err != nil || ref == nil || ref.FilePath == "" {
				continue
			}
			refs = append(refs, fmt.Sprintf("- %s (%s): %s", ref.Filename, ref.MimeType, ref.FilePath))
		}
		if len(refs) > 0 {
			effectivePrompt = effectivePrompt + "\n\nAttached local files:\n" + strings.Join(refs, "\n")
		}
	}

	mode := a.sidecar.Mode()
	if sess.Origin == conduitv2.SessionOrigin_SESSION_ORIGIN_MANAGED && a.sidecar.HasAgy() {
		return a.startAgyTurn(sess, effectivePrompt)
	}

	if (mode == ModeSidecarFull || mode == ModeSidecarAgentAPI) && a.sidecar.agentAPIBin != "" {
		turnID := "agy-turn-" + uuid.NewString()[:8]
		modelArg := ""
		if req.ModelOverride != nil {
			if folded := FoldModelSelection(req.ModelOverride); folded != "" {
				modelArg = folded
				a.mu.Lock()
				sess.ActiveModel = UnfoldModelName(folded)
				a.mu.Unlock()
			}
		} else if sess.ActiveModel != nil {
			if folded := FoldModelSelection(sess.ActiveModel); folded != "" {
				modelArg = folded
			}
		}
		if err := a.sidecar.SendMessageAsUser(ctx, sess.NativeId, effectivePrompt, modelArg); err != nil {
			return "", err
		}
		nowMs := time.Now().UnixMilli()
		a.mu.Lock()
		if sess.Activity == nil {
			sess.Activity = &conduitv2.ActivityState{}
		}
		sess.Activity.Status = conduitv2.SessionStatus_SESSION_STATUS_RUNNING
		sess.Activity.StartedAtMs = nowMs
		if m := a.metas[sessionID]; m != nil {
			if m.statusPriority < statusPrioApproval {
				m.statusPriority = statusPrioSidecar
			}
			m.lastSendTurnAt = time.Now()
		}
		a.mu.Unlock()

		if a.sink != nil {
			_ = a.sink.UpsertSession(sess)
			_ = a.sink.UpdateSessionStatus(sess.SessionId, conduitv2.SessionStatus_SESSION_STATUS_RUNNING, "sent message via agentapi")
		}
		if tp != "" {
			a.ensureActiveWatch(sess.SessionId, tp, false, watchKeepAliveWindow)
		}
		return turnID, nil
	}

	return "", errors.New("当前会话为只读观察模式：请在 Antigravity 面板启用 Conduit Sidecar 或安装 agy CLI 以开启双向发送")
}

func (a *Adapter) CancelTurn(ctx context.Context, sessionID, turnID, reason string) (bool, string, error) {
	a.mu.Lock()
	sess := a.sessions[sessionID]
	run, ok := a.activeRuns[sessionID]
	delete(a.activeRuns, sessionID)
	a.mu.Unlock()

	if sess != nil && sess.Origin == conduitv2.SessionOrigin_SESSION_ORIGIN_ATTACHED {
		return false, "attached desktop session does not expose a public cancel API", nil
	}
	if !ok || run == nil {
		return false, "no active managed agy turn", nil
	}
	run.cancel()
	return true, "terminated agy process tree", nil
}

func (a *Adapter) OnApprovalResolved(ctx context.Context, approval *conduitv2.Approval) error {
	a.mu.Lock()
	ch, ok := a.pendingApprovals[approval.ApprovalId]
	delete(a.pendingApprovals, approval.ApprovalId)
	if m := a.metas[approval.SessionId]; m != nil {
		m.statusPriority = statusPrioSidecar
	}
	a.mu.Unlock()
	if ok {
		select {
		case ch <- approval:
		default:
		}
	}
	return nil
}

func (a *Adapter) InvokeExtension(ctx context.Context, sessionID, namespace, method, payloadJSON string) (string, error) {
	return "", fmt.Errorf("antigravity extension %s.%s not implemented", namespace, method)
}

// UpdateSession implements adapter.SessionManager for conduit.session.v1 / update.
func (a *Adapter) UpdateSession(ctx context.Context, sessionID string, patch adapter.SessionUpdatePatch) (*conduitv2.Session, error) {
	a.mu.Lock()
	sess, ok := a.sessions[sessionID]
	meta := a.metas[sessionID]
	a.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("antigravity session %q not found", sessionID)
	}

	isRemote := a.sidecar.HasLS() && sess.Origin == conduitv2.SessionOrigin_SESSION_ORIGIN_ATTACHED && !strings.HasPrefix(sessionID, "agy-managed-")
	if isRemote {
		annotations := map[string]any{}
		if patch.Title != nil {
			annotations["title"] = *patch.Title
		}
		if patch.Pinned != nil {
			annotations["pinned"] = *patch.Pinned
		}
		if patch.Archived != nil {
			annotations["archived"] = *patch.Archived
		}
		if len(annotations) > 0 {
			if _, err := a.sidecar.UpdateConversation(ctx, sess.NativeId, annotations); err != nil {
				return nil, fmt.Errorf("update Antigravity conversation: %w", err)
			}
		}
	}

	a.mu.Lock()
	if patch.Title != nil {
		sess.Title = strings.TrimSpace(*patch.Title)
		if meta != nil {
			meta.titlePriority = titlePrioSidecar
		}
	}
	if patch.Pinned != nil {
		sess.Pinned = *patch.Pinned
	}
	if patch.Archived != nil {
		sess.Archived = *patch.Archived
	}
	sess.UpdatedAtMs = time.Now().UnixMilli()
	a.mu.Unlock()
	return sess, nil
}

// DeleteSession implements adapter.SessionManager for conduit.session.v1 / delete.
func (a *Adapter) DeleteSession(ctx context.Context, sessionID string, localOnly bool) (bool, error) {
	a.mu.Lock()
	sess, exists := a.sessions[sessionID]
	a.mu.Unlock()

	if !exists || sess == nil {
		// Orphan session not tracked in adapter memory: allow local cascade delete.
		return false, nil
	}

	isRemote := !localOnly && a.sidecar.HasLS() && sess.Origin == conduitv2.SessionOrigin_SESSION_ORIGIN_ATTACHED && !strings.HasPrefix(sessionID, "agy-managed-")
	if isRemote {
		// Perform remote delete BEFORE mutating in-memory state so a transient failure
		// leaves the session intact for retry or continued use.
		if err := a.sidecar.DeleteConversation(ctx, sess.NativeId); err != nil {
			return false, fmt.Errorf("delete Antigravity conversation: %w", err)
		}
	}

	a.mu.Lock()
	if w, ok := a.watches[sessionID]; ok {
		w.stop()
		delete(a.watches, sessionID)
	}
	if run, ok := a.activeRuns[sessionID]; ok && run != nil {
		run.cancel()
		delete(a.activeRuns, sessionID)
	}
	delete(a.sessions, sessionID)
	delete(a.metas, sessionID)
	delete(a.tailers, sessionID)
	delete(a.transcriptPaths, sessionID)
	delete(a.oldestOffsets, sessionID)
	a.mu.Unlock()

	return isRemote, nil
}
