package model

type Capabilities struct {
	InteractiveApproval        ApprovalCapability
	ApprovalArgOverwrite       bool
	StreamingGranularity       StreamingGranularity
	StructuredDiff             bool
	SubagentGraph              bool
	Artifacts                  bool
	Interrupt                  InterruptCapability
	Steer                      bool
	SendMessage                bool
	CreateSession              bool
	AttachExistingDesktop      bool
	RawTerminal                bool
	HistoryPagination          bool
	MessageQueue               bool
	FileAccess                 bool
	Automations                bool
	CanRenameSession           bool
	CanPinSession              bool
	CanArchiveSession          bool
	CanDeleteSession           bool
	ModelScope                 ControlScope
	SlashCommandScope          ControlScope
	PermissionScope            ControlScope
	SupportedAttachments       []string
	AccountSwitchMode          AccountSwitchMode
	DeviceCodeLogin            bool
	APIKeyProfile              bool
	OAuthHomeProfile           bool
	VendorExtensions           []string
	SupportsClientTurnToken    bool
	TurnLifecycleEvents        bool
	InteractiveInput           InputCapability
}

type AgentInfo struct {
	AgentID             string
	DisplayName         string
	Version             string
	Available           bool
	UnavailableReason   string
	DefaultAccountID    string
	AutoFailover        bool
	DefaultCapabilities Capabilities
}

type Workspace struct {
	WorkspaceID   string
	CanonicalPath string
	DisplayName   string
	RootDisplay   string
	Kind          WorkspaceKind
	GitBranch     string
	SortKey       string
	RunningCount  int32
	AttentionCount int32
	SessionCount  int32
	Hidden        bool
	CreatedAtMs   int64
	UpdatedAtMs   int64
}

type Account struct {
	AccountID     string
	AgentID       string
	Label         string
	Kind          AccountKind
	State         AccountState
	StateReason   string
	HomeDir       string // isolated CODEX_HOME / OAUTH_HOME dir (never exposed directly on wire)
	SecretRef     string // encrypted API key reference (never plaintext!)
	BaseURL       string
	Plan          string
	IdentityHint  string
	IsDefault     bool
	SwitchMode    AccountSwitchMode
	BadgeColor    string
	QuotaWindows  []QuotaWindow
	AsOfMs        int64
	Stale         bool
	RuntimeActive bool
	Disabled      bool
	CreatedAtMs   int64
	UpdatedAtMs   int64
}

type AccountLoginChallenge struct {
	LoginID         string
	AccountID       string
	Method          AccountLoginMethod
	Status          AccountLoginStatus
	UserCode        string
	VerificationURL string
	ExpiresAtMs     int64
	Message         string
}

type AccountSwitchSuggestion struct {
	TargetAccountID    string
	TargetAccountLabel string
	Summary            string
	RemainingPercent   float64
	AutoResumeQueue    bool
}

type AccountBrief struct {
	AccountID          string
	AgentID            string
	Label              string
	State              AccountState
	HasH5Official      bool
	H5RemainingPercent float64
	H5ResetAtMs        int64
	H5LocalTokens      int64
	HasD7Official      bool
	D7RemainingPercent float64
	D7ResetAtMs        int64
	D7LocalTokens      int64
	AsOfMs             int64
	Stale              bool
}

type ModelSelection struct {
	ModelID         string
	ReasoningEffort string
	DisplayLabel    string
}

type ReasoningEffortOption struct {
	ID          string
	Label       string
	Description string
}

type ModelDescriptor struct {
	ModelID                string
	DisplayName            string
	Description            string
	ReasoningEfforts       []ReasoningEffortOption
	IsDefault              bool
	Available              bool
	DefaultReasoningEffort string
}

type SlashCommand struct {
	Name                 string
	Description          string
	UsageHint            string
	ExecutionMode        SlashCommandExecutionMode
	Behavior             SlashCommandBehavior
	Source               SlashCommandSource
	RequiresConfirmation bool
	Available            bool
}

type SettingOption struct {
	Value                string
	Label                string
	Description          string
	RiskLevel            RiskLevel
	RequiresConfirmation bool
	Icon                 SettingIcon
}

type SettingDescriptor struct {
	Key            string
	Label          string
	Description    string
	Category       SettingCategory
	Scope          ControlScope
	ReadOnlyReason string
	Options        []SettingOption
	DefaultValue   string
	Icon           SettingIcon
}

type SettingValue struct {
	Key          string
	Value        string
	DisplayLabel string
	RiskLevel    RiskLevel
}

type SessionConfig struct {
	Model     *ModelSelection
	Settings  []SettingValue
	ConfigRev uint64
}

type ContextUsage struct {
	ContextWindowTokens        int64
	UsedTokens                 int64
	RemainingTokens            int64
	UsedPercent                float64
	RemainingPercent           float64
	InputTokens                int64
	CacheReadTokens            int64
	CacheWriteTokens           int64
	OutputTokens               int64
	ReasoningTokens            int64
	ReasoningTokensAvailable   bool
	SessionTotalInputTokens    int64
	SessionTotalCacheReadTokens int64
	SessionTotalOutputTokens   int64
	IsWindowEstimated          bool
	ModelID                    string
}

type ModelUsageBreakdown struct {
	ModelID         string
	DisplayLabel    string
	Group           string
	Calls           int64
	InputTokens     int64
	CacheReadTokens int64
	OutputTokens    int64
	CacheHitRate    float64
	AgentID         string
	AccountID       string
}

type QuotaWindow struct {
	WindowID         string
	Label            string
	Source           QuotaSource
	HasOfficialQuota bool
	UsedPercent      float64
	RemainingPercent float64
	ResetAtMs        int64
	Calls            int64
	InputTokens      int64
	CacheReadTokens  int64
	OutputTokens     int64
	CacheHitRate     float64
	ByModel          []ModelUsageBreakdown
	Note             string
	AsOfMs           int64
	Stale            bool
}

type UsageBucket struct {
	Label           string
	BucketStartMs   int64
	TotalTokens     int64
	InputTokens     int64
	CacheReadTokens int64
	OutputTokens    int64
	Calls           int64
}

type SessionUsageSummary struct {
	SessionID   string
	AgentID     string
	AccountID   string
	Title       string
	ModelLabel  string
	TotalTokens int64
	Calls       int64
	UpdatedAtMs int64
}

type AccountUsageSummary struct {
	AccountID       string
	AgentID         string
	Label           string
	TotalTokens     int64
	InputTokens     int64
	CacheReadTokens int64
	OutputTokens    int64
	Calls           int64
	CacheHitRate    float64
}

type UsageStatsReport struct {
	Range             string
	AgentIDFilter     string
	AccountIDFilter   string
	TotalTokens       int64
	InputTokens       int64
	CacheReadTokens   int64
	OutputTokens      int64
	Calls             int64
	CacheHitRate      float64
	AvailableAgents   []string
	AvailableAccounts []AccountUsageSummary
	Buckets           []UsageBucket
	ByModel           []ModelUsageBreakdown
	TopSessions       []SessionUsageSummary
	GeneratedAtMs     int64
}

type ControlCatalog struct {
	AgentID             string
	SessionID           string
	AccountID           string
	Revision            string
	NotModified         bool
	ModelScope          ControlScope
	ModelReadOnlyReason string
	Models              []ModelDescriptor
	SlashCommandScope   ControlScope
	SlashCommands       []SlashCommand
	Settings            []SettingDescriptor
	ContextUsage        *ContextUsage
	QuotaWindows        []QuotaWindow
}

type AttachmentRef struct {
	BlobID    string
	Filename  string
	MimeType  string
	SizeBytes int64
	SHA256Hex string
	FilePath  string
	IsImage   bool
}

type QueueItem struct {
	ItemID          string
	SessionID       string
	Position        int64
	Text            string
	Attachments     []AttachmentRef
	ConfigMode      QueueConfigMode
	ConfigSnapshot  *SessionConfig
	PinnedAccountID string
	State           QueueItemState
	TurnID          string
	ClientTurnToken string
	CreatedByDevice string
	CreatedAtMs     int64
	UpdatedAtMs     int64
	FlushOnIdle     bool
}

type QueueState struct {
	SessionID    string
	Items        []QueueItem
	Paused       bool
	PausedReason string
	Version      uint64
}

type SessionDraft struct {
	SessionID       string
	Text            string
	Attachments     []AttachmentRef
	Rev             uint64
	UpdatedByDevice string
	UpdatedAtMs     int64
}

type StepRetryInfo struct {
	RetryingAttempt   int32
	MaxAttempts       int32
	RecoveredAttempts int32
	LastError         string
	IsRetrying        bool
}

type AccountSwitchedInfo struct {
	FromAccountID  string
	FromLabel      string
	ToAccountID    string
	ToLabel        string
	Mode           AccountSwitchMode
	PortAttempted  bool
	PortResult     string
	HandoffSummary string
}

type ToolCallData struct {
	ToolCallID    string
	ToolName      string
	ArgsJSON      string
	ResultPreview string
	ResultBlobID  string
	Truncated     bool
	ErrorMessage  string
	DurationMs    int64
}

type FileDiffData struct {
	FilePath    string
	ChangeType  FileChangeType
	OldPath     string
	UnifiedDiff string
	Additions   int32
	Deletions   int32
	Truncated   bool
	FullBlobID  string
}

type TerminalOutputData struct {
	CommandLine string
	Cwd         string
	ExitCode    *int32
	ChunkText   string
	IsANSI      bool
	Truncated   bool
	FullBlobID  string
}

type ArtifactData struct {
	ArtifactID         string
	Title              string
	MimeType           string
	RelativePath       string
	PreviewText        string
	BlobID             string
	SizeBytes          uint64
	RenderedSVGBlobID  string
}

type SubagentSpawnData struct {
	ChildSessionID string
	ChildAgentID   string
	RoleName       string
	TaskSummary    string
	ChildPhase     SessionPhase
}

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
	SessionID        string
	AgentID          string
	AccountID        string
	NativeID         string
	WorkspaceID      string
	WorkspaceRoot    string
	AuthorizedRoots  []string
	Title            string
	Origin           SessionOrigin
	Kind             SessionKind
	HeadSeq          uint64
	ActiveConfig     SessionConfig
	Capabilities     Capabilities
	ReadonlyHint     string
	CreatedAtMs      int64
	UpdatedAtMs      int64
	DeletedAtMs      int64
	Tags             []string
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
	PendingInputs           []PendingInput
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
	NotifID             string
	SessionID           string
	AckedAllForSession  bool
	AckedByDeviceID     string
	AckedAtMs           int64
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
	UpsertedSessions   []SessionRow
	RemovedSessionIDs  []string
	UpsertedWorkspaces []Workspace
	RemovedWorkspaceIDs []string
}

type AccountsPatch struct {
	UpsertedAccounts []Account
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
