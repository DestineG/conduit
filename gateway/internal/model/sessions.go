package model

type Item struct {
	ItemID          string
	TurnID          string
	StepID          string
	Kind            ItemKind
	Status          ItemStatus
	Text            string
	ToolCall        *ToolCallData
	FileDiff        *FileDiffData
	Terminal        *TerminalOutputData
	Artifact        *ArtifactData
	Subagent        *SubagentSpawnData
	StartedAtMs     int64
	UpdatedAtMs     int64
	LastSeq         uint64
	Attachments     []AttachmentRef
	RetryInfo       *StepRetryInfo
	AccountSwitched *AccountSwitchedInfo
}

type Approval struct {
	ApprovalID        string
	SessionID         string
	RequestSeq        uint64
	TurnID            string
	ToolCallID        string
	ToolName          string
	Kind              ApprovalKind
	RiskLevel         RiskLevel
	Title             string
	Summary           string
	CommandLine       string
	FilePath          string
	DetailJSON        string
	AllowedActions    []ApprovalAction
	State             ApprovalState
	Version           uint64
	CreatedAtMs       int64
	ExpiresAtMs       int64
	ResolvedAtMs      int64
	ResolvedBy        string
	ResolutionReason  string
	OverwriteArgsJSON string
}

type ApprovalDecision struct {
	ApprovalID          string
	SessionID           string
	Action              ApprovalAction
	ExpectedVersion     uint64
	Reason              string
	OverwriteArgsJSON   string
	PermissionOverrides []string
}

type RunInfo struct {
	RunID             string
	SessionID         string
	Kind              RunKind
	State             RunState
	Source            RunSource
	Label             string
	ChildSessionID    string
	OpenedAtMs        int64
	LastSeenAtMs      int64
	LeaseExpiresAtMs  int64
	ClosedAtMs        int64
	PendingCloseCount int
}

type PendingAccountSwitch struct {
	TargetAccountID            string
	TargetAccountLabel         string
	Mode                       SwitchAccountMode
	AutoResumeQueue            bool
	AutoContinueAfterInterrupt bool
	RequestedAtMs              int64
}

type HistoryWindow struct {
	HasOlder     bool
	OldestCursor string
}

type CollaborationSummary struct {
	HasSubagentGraph bool
	BranchCount      int32
	ParentSessionID  string
	RootSessionID    string
	ParentTitle      string
}

type UsageMetrics struct {
	InputTokens       int64
	OutputTokens      int64
	CachedInputTokens int64
	ReasoningTokens   int64
	EstimatedCostUSD  float64
}

type SessionAnnotation struct {
	SessionID   string
	Title       *string
	Pinned      *bool
	Starred     *bool
	Archived    *bool
	UpdatedAtMs int64
}

type SessionBinding struct {
	SessionID   string
	Ordinal     int32
	AccountID   string
	NativeID    string
	SwitchMode  AccountSwitchMode
	PortAttempt bool
	PortResult  string
	Active      bool
	CreatedAtMs int64
}

type SessionLineage struct {
	SessionID       string
	ParentSessionID string
	RootSessionID   string
	ForkedFromID    string
	Kind            SessionKind
	ParentTitle     string
}

type SessionRecord struct {
	RemoteArchived  bool
	DetachedAtMs    int64
	SessionID       string
	AgentID         string
	AccountID       string
	NativeID        string
	WorkspaceID     string
	WorkspaceRoot   string
	AuthorizedRoots []string
	Title           string
	Origin          SessionOrigin
	Kind            SessionKind
	HeadSeq         uint64
	ActiveConfig    SessionConfig
	Capabilities    Capabilities
	ReadonlyHint    string
	CreatedAtMs     int64
	UpdatedAtMs     int64
	DeletedAtMs     int64
	Tags            []string
}

type SessionRow struct {
	SessionID            string
	WorkspaceID          string
	WorkspaceName        string
	AgentID              string
	AccountID            string
	AccountLabel         string
	Title                string
	Phase                SessionPhase
	PhaseLabel           string
	PhaseSinceMs         int64
	AttentionFlags       AttentionFlag
	AttentionSummary     string
	PendingApprovalCount int32
	PendingInputCount    int32
	QueueCount           int32
	QueuePaused          bool
	ActiveChildren       int32
	ActiveRuns           int32
	ActiveModelLabel     string
	HasDraft             bool
	Pinned               bool
	Starred              bool
	Archived             bool
	Kind                 SessionKind
	Origin               SessionOrigin
	ParentSessionID      string
	BranchCount          int32
	Section              DirectorySection
	VisibleInMain        bool
	SortKey              string
	CreatedAtMs          int64
	UpdatedAtMs          int64
	PhaseReason          string
	ActionMask           uint32
	ActionBlockReason    string
}

type SessionDetail struct {
	Row                     SessionRow
	NativeID                string
	Capabilities            Capabilities
	ReadonlyHint            string
	Config                  SessionConfig
	PendingAccountSwitch    *PendingAccountSwitch
	Runs                    []RunInfo
	History                 HistoryWindow
	Collaboration           CollaborationSummary
	Usage                   UsageMetrics
	ContextUsage            *ContextUsage
	Tags                    []string
	AccountSwitchSuggestion *AccountSwitchSuggestion
	HeadSeq                 uint64
	PendingInputs           []PendingInput `json:"-"` // Rebuilt from runtime facts, never replay stale questions.
}

type SubagentNode struct {
	SessionID     string
	Name          string
	Role          string
	Model         string
	Status        SubagentStatus
	TaskSummary   string
	UpdatedAtMs   int64
	IsCoordinator bool
}

type SubagentThread struct {
	ID          string
	Title       string
	Goal        string
	MemberNames []string
}

type SwarmBoardMessage struct {
	Seq         uint64
	Sender      string
	Text        string
	TimestampMs int64
	Kind        string
}

type SubagentGraph struct {
	ParentSessionID string
	Title           string
	GoalTitle       string
	GoalLine        string
	Nodes           []SubagentNode
	Threads         []SubagentThread
	BoardMessages   []SwarmBoardMessage
	UpdatedAtMs     int64
}

type AutomationJob struct {
	ID               string
	AgentID          string
	Name             string
	Description      string
	Kind             AutomationKind
	ScheduleText     string
	Prompt           string
	Model            string
	RestartPolicy    string
	CanRunNow        bool
	CanToggle        bool
	Protected        bool
	LastRunSessionID string
	LastRunPhase     SessionPhase
	LastRunAtMs      int64
}

type HostNotification struct {
	NotifID                 string
	Kind                    NotificationKind
	SessionID               string
	Title                   string
	Body                    string
	CollapseKey             string
	HighPriority            bool
	SwitchAccountSuggestion *AccountSwitchSuggestion
	CreatedAtMs             int64
	Acked                   bool
}

type NotificationAcked struct {
	NotifID            string
	SessionID          string
	AckedAllForSession bool
	AckedByDeviceID    string
	AckedAtMs          int64
}

type HostSummary struct {
	RunningCount         int32
	WaitingApprovalCount int32
	ErrorCount           int32
	QueueTotal           int32
	TopRows              []SessionRow
	QuotaSummaryLine     string
	Accounts             []AccountBrief
	UpdatedAtMs          int64
}

// SessionEventPayloadKind identifies which payload a SessionEvent carries.
type SessionEventPayloadKind string

const (
	EventTurnStarted       SessionEventPayloadKind = "turn_started"
	EventTurnCompleted     SessionEventPayloadKind = "turn_completed"
	EventItemUpsert        SessionEventPayloadKind = "item_upsert"
	EventItemDelta         SessionEventPayloadKind = "item_delta"
	EventApprovalRequested SessionEventPayloadKind = "approval_requested"
	EventApprovalResolved  SessionEventPayloadKind = "approval_resolved"
	EventDetailPatch       SessionEventPayloadKind = "detail_patch"
	EventExtension         SessionEventPayloadKind = "extension"
)

type TurnStartedPayload struct {
	TurnID        string
	AccountID     string
	PromptPreview string
}

type TurnCompletedPayload struct {
	TurnID       string
	Outcome      string
	ErrorClass   string
	ErrorMessage string
	Usage        *UsageMetrics
}

type ItemDeltaPayload struct {
	ItemID        string
	Kind          ItemKind
	TextDelta     string
	TerminalChunk string
	ChunkIndex    uint32
	IsBatched     bool
}

type SessionDetailPatch struct {
	Detail                      *SessionDetail
	Queue                       *QueueState
	Draft                       *SessionDraft
	Config                      *SessionConfig
	PendingAccountSwitch        *PendingAccountSwitch
	PendingAccountSwitchCleared bool
	Runs                        []RunInfo
	ReplaceRuns                 bool
	Capabilities                *Capabilities
	ActiveAccountID             string
	ContextUsage                *ContextUsage
	SubagentGraph               *SubagentGraph
}

type ExtensionPayload struct {
	Namespace        string
	EventName        string
	PayloadJSON      string
	FallbackMarkdown string
}

type SessionEvent struct {
	SchemaVersion     uint32
	SessionID         string
	Seq               uint64
	TsMs              int64
	TurnID            string
	StepID            string
	ItemID            string
	Kind              SessionEventPayloadKind
	TurnStarted       *TurnStartedPayload
	TurnCompleted     *TurnCompletedPayload
	ItemUpsert        *Item
	ItemDelta         *ItemDeltaPayload
	ApprovalRequested *Approval
	ApprovalResolved  *Approval
	DetailPatch       *SessionDetailPatch
	Extension         *ExtensionPayload
}

type SessionSnapshot struct {
	Detail           SessionDetail
	SnapshotSeq      uint64
	Items            []Item
	PendingApprovals []Approval
	Queue            QueueState
	Draft            SessionDraft
	SubagentGraph    *SubagentGraph
	GeneratedAtMs    int64
}

type DirectorySnapshot struct {
	HostEpoch           string
	Rev                 uint64
	Sessions            []SessionRow
	Workspaces          []Workspace
	Accounts            []Account
	Agents              []AgentInfo
	Summary             HostSummary
	UnreadNotifications []HostNotification
	Automations         []AutomationJob
	GeneratedAtMs       int64
}

type DirectoryPatch struct {
	UpsertedSessions    []SessionRow
	RemovedSessionIDs   []string
	UpsertedWorkspaces  []Workspace
	RemovedWorkspaceIDs []string
}

type AccountsPatch struct {
	UpsertedAccounts  []Account
	RemovedAccountIDs []string
}

type AgentsPatch struct {
	UpsertedAgents []AgentInfo
}

type ApprovalUpdated struct {
	Approval            Approval
	SessionPendingCount int32
	HostPendingCount    int32
}

type ResyncRequired struct {
	HostEpoch  string
	CurrentRev uint64
	Reason     string
}

type HostDeltaKind string

const (
	HostDeltaDirectorySnapshot HostDeltaKind = "directory_snapshot"
	HostDeltaDirectory         HostDeltaKind = "directory"
	HostDeltaAccounts          HostDeltaKind = "accounts"
	HostDeltaAgents            HostDeltaKind = "agents"
	HostDeltaSummary           HostDeltaKind = "summary"
	HostDeltaNotification      HostDeltaKind = "notification"
	HostDeltaNotificationAcked HostDeltaKind = "notification_acked"
	HostDeltaAccountLogin      HostDeltaKind = "account_login"
	HostDeltaSubagentGraph     HostDeltaKind = "subagent_graph"
	HostDeltaAutomation        HostDeltaKind = "automation"
	HostDeltaApproval          HostDeltaKind = "approval"
	HostDeltaResync            HostDeltaKind = "resync"
)

type HostDelta struct {
	HostEpoch         string
	Rev               uint64
	TsMs              int64
	Kind              HostDeltaKind
	DirectorySnapshot *DirectorySnapshot
	Directory         *DirectoryPatch
	Accounts          *AccountsPatch
	Agents            *AgentsPatch
	Summary           *HostSummary
	Notification      *HostNotification
	NotificationAcked *NotificationAcked
	AccountLogin      *AccountLoginChallenge
	SubagentGraph     *SubagentGraph
	Automation        *AutomationJob
	Approval          *ApprovalUpdated
	Resync            *ResyncRequired
}

type UsageLedgerEntry struct {
	ID              string
	TsMs            int64
	AgentID         string
	AccountID       string
	SessionID       string
	TurnID          string
	ModelID         string
	ModelLabel      string
	ModelGroup      string
	InputTokens     int64
	CacheReadTokens int64
	OutputTokens    int64
	ReasoningTokens int64
	Calls           int64
}
