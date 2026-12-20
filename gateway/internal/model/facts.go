package model

// Fact is an immutable observation emitted by a driver or internal timer and fed
// into the kernel's pure Reduce function. Drivers NEVER mutate SessionPhase directly.
type Fact interface {
	factMarker()
	SessionID() string
	TimestampMs() int64
}

type FactMeta struct {
	AgentID, SourceID, NativeID string
	SID                         string
	TsMs                        int64
}

// OwnerTuple identifies the native session independently of SID.
func (m FactMeta) OwnerTuple() (agentID, sourceID, nativeID string) {
	return m.AgentID, m.SourceID, m.NativeID
}
func (m FactMeta) SessionID() string  { return m.SID }
func (m FactMeta) TimestampMs() int64 { return m.TsMs }

type FactSessionDiscovered struct {
	PartialUpdate        bool  // Sparse push: never create or reload an actor.
	HasRemoteAnnotations bool  // Full authoritative pin, star and archive baseline.
	AllowRevive          bool  // Confirmed online discovery in this source.
	ArchivedOverride     *bool // Archive-only push, taking precedence over Archived.

	FactMeta
	Title                string
	WorkspaceRoot        string
	VirtualWorkspaceID   string
	VirtualWorkspaceName string
	AuthorizedRoots      []string
	Origin               SessionOrigin
	Kind                 SessionKind
	ParentNativeID       string
	ForkedFromID         string
	ParentTitle          string
	Model                *ModelSelection
	Capabilities         *Capabilities
	ReadonlyHint         string
	CreatedAtMs          int64
	UpdatedAtMs          int64
	HasOlderHistory      bool
	OldestCursor         string
	DesktopScoped        *bool
	Pinned               bool
	Starred              bool
	Archived             bool
	TitleAuthoritative   bool
}

func (FactSessionDiscovered) factMarker() {}

// FactSessionDeleted notifies the kernel that a remote session no longer exists (e.g. 404 on LS reconciliation).
type FactSessionDeleted struct {
	FactMeta
}

func (FactSessionDeleted) factMarker() {}

// FactTopLevelSnapshot delivers a complete authoritative list of top-level native IDs from a driver
// so the kernel can reconcile stale/side-question/deleted local USER sessions (#419).
type FactTopLevelSnapshot struct {
	AuthGen, RuntimeGen uint64
	IncludeArchived     bool
	FactMeta
	TopLevelNativeIDs []string
}

func (FactTopLevelSnapshot) factMarker() {}

// ActivityQuality distinguishes push lifecycle events (1-check immediate) from snapshot polls (2-check hysteresis).
type ActivityQuality int32

const (
	ActivityQualitySnapshot  ActivityQuality = 1
	ActivityQualityLifecycle ActivityQuality = 2
)

// ActivityState is a pure level-triggered activity observation emitted by stateless drivers (#459).
type ActivityState int32

const (
	ActivityIdle    ActivityState = 1
	ActivityBusy    ActivityState = 2
	ActivityUnknown ActivityState = 3
	ActivityHealthy ActivityState = 4 // #466 P0(c): agent-level recovery signal clearing DriverUnhealthy only
)

// FactActivityObserved is the single level-triggered activity fact emitted by drivers (#459).
type FactActivityObserved struct {
	Superseded Retirement `json:"-"`
	FactMeta
	NativeTurnID  string
	SourceQuality ActivityQuality
	State         ActivityState
	Reason        string
}

func (FactActivityObserved) factMarker() {}

// FactRuntimeLost notifies the kernel that a stateful driver runtime (e.g. Codex app-server)
// exited unexpectedly so Dispatching/Active(Ours) turns fail cleanly instead of hanging (#459 M4).
type FactRuntimeLost struct {
	Generation uint64
	Connection Retirement `json:"-"`
	FactMeta
	Reason string
}

func (FactRuntimeLost) factMarker() {}

// Retirement is closed by a runtime when its generation ends. A nil
// signal is valid for providers without asynchronous generation changes.
type Retirement <-chan struct{}

func (r Retirement) Retired() bool {
	select {
	case <-r:
		return true
	default:
		return false
	}
}

type FactTurnStarted struct {
	Connection      Retirement `json:"-"`
	KeyedCompletion bool       // Only a matching end can retire this runtime turn.
	FactMeta
	TurnID          string
	NativeTurnID    string
	ClientTurnToken string

	PromptPreview string
}

func (FactTurnStarted) factMarker() {}

type FactTurnCompleted struct {
	AfterFileEnd bool
	FactMeta
	TurnID       string
	NativeTurnID string
	Outcome      string // "completed", "failed", "cancelled", "quota_exhausted", "auth_required"
	ErrorClass   string // "", "transient", "quota", "auth", "scope", "fatal"
	ErrorMessage string
	Usage        *UsageMetrics
}

func (FactTurnCompleted) factMarker() {}

type FactItemUpsert struct {
	Rollout    bool // An unkeyed file reply has no proven link to a local send.
	Historical bool // Hydration is not dispatch evidence.
	FactMeta
	Item Item
}

func (FactItemUpsert) factMarker() {}

type FactItemDelta struct {
	FactMeta
	TurnID        string
	StepID        string
	ItemID        string
	Kind          ItemKind
	TextDelta     string
	TerminalChunk string
}

func (FactItemDelta) factMarker() {}

type FactAttemptFailed struct {
	FactMeta
	TurnID       string
	StepID       string
	ItemID       string
	Attempt      int32
	MaxAttempts  int32
	ErrorMessage string
}

func (FactAttemptFailed) factMarker() {}

type FactRunHeartbeat struct {
	FactMeta
	RunID          string
	Kind           RunKind
	Source         RunSource
	Label          string
	ChildSessionID string
	LeaseMs        int64
}

func (FactRunHeartbeat) factMarker() {}

type FactRunClosed struct {
	FactMeta
	RunID  string
	Source RunSource
	Failed bool
}

func (FactRunClosed) factMarker() {}

type FactApprovalRequested struct {
	FactMeta
	Approval Approval
}

func (FactApprovalRequested) factMarker() {}

type FactApprovalResolved struct {
	FactMeta
	Approval Approval
}

func (FactApprovalResolved) factMarker() {}

// FactInputRequested / FactInputResolved drive SESSION_PHASE_WAITING_INPUT
// (e.g. Codex requestUserInput or AGY interactive user question).
type FactInputRequested struct {
	Input PendingInput
	FactMeta
	RequestID string
	TurnID    string
	Prompt    string
}

func (FactInputRequested) factMarker() {}

type FactInputResolved struct {
	Generation uint64
	FactMeta
	RequestID string
}

func (FactInputResolved) factMarker() {}

type FactUsageObserved struct {
	FactMeta
	Observation UsageObservation
}

func (FactUsageObserved) factMarker() {}

type FactContextUsageUpdated struct {
	FactMeta
	Usage ContextUsage
}

func (FactContextUsageUpdated) factMarker() {}

type FactQuotaUpdated struct {
	Desktop      Retirement `json:"-"`
	SelectionRev uint64
	FactMeta
	Windows []QuotaWindow
	AsOfMs  int64
	Stale   bool
}

func (FactQuotaUpdated) factMarker() {}

type FactAgentHealthChanged struct {
	FactMeta
	Healthy bool
	Code    ErrorCode
	Reason  string
}

func (FactAgentHealthChanged) factMarker() {}

type FactSubagentGraphUpdated struct {
	FactMeta
	Graph SubagentGraph
}

func (FactSubagentGraphUpdated) factMarker() {}

type FactCapabilitiesUpdated struct {
	FactMeta
	Capabilities Capabilities
	ReadonlyHint string
}

func (FactCapabilitiesUpdated) factMarker() {}

type FactExtensionEvent struct {
	FactMeta
	TurnID    string
	Extension ExtensionPayload
}

func (FactExtensionEvent) factMarker() {}

// TaskKind classifies non-daemon background tasks observed in a session (#476/#478).
// Display-only layer: NEVER enters control-plane (IsExternallyBusy / ShouldScheduleDequeue / ComputeActionMask).
type TaskKind string

const (
	TaskKindTimer   TaskKind = "timer"
	TaskKindCommand TaskKind = "command"
	TaskKindCron    TaskKind = "cron"
)

// LiveTask represents a deterministic non-daemon background task (timer, async shell command, or non-daemon cron).
type LiveTask struct {
	TaskID       string
	Kind         TaskKind
	Label        string
	OwnerTitle   string
	CreatedAtMs  int64
	TriggerAtMs  int64 // For Timer: CreatedAtMs + DurMs (0 if unknown/not applicable)
	DeadlineAtMs int64 // For Timer: TriggerAtMs + 30_000; Command: safety TTL; non-daemon Cron without MaxIterations: 0
}

// FactTasksObserved is a level-triggered full-table replacement of live non-daemon background tasks for SID.
// Emitting an empty Tasks slice clears all tasks for SID.
type FactTasksObserved struct {
	FactMeta
	Tasks []LiveTask
}

func (FactTasksObserved) factMarker() {}
