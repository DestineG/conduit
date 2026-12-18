package model

type Capabilities struct {
	InteractiveApproval     ApprovalCapability
	ApprovalArgOverwrite    bool
	StreamingGranularity    StreamingGranularity
	StructuredDiff          bool
	SubagentGraph           bool
	Artifacts               bool
	Interrupt               InterruptCapability
	Steer                   bool
	SendMessage             bool
	CreateSession           bool
	AttachExistingDesktop   bool
	RawTerminal             bool
	HistoryPagination       bool
	MessageQueue            bool
	FileAccess              bool
	Automations             bool
	CanRenameSession        bool
	CanPinSession           bool
	CanArchiveSession       bool
	CanDeleteSession        bool
	ModelScope              ControlScope
	SlashCommandScope       ControlScope
	PermissionScope         ControlScope
	SupportedAttachments    []string
	AccountSwitchMode       AccountSwitchMode
	DeviceCodeLogin         bool
	APIKeyProfile           bool
	OAuthHomeProfile        bool
	VendorExtensions        []string
	SupportsClientTurnToken bool
	TurnLifecycleEvents     bool
	InteractiveInput        InputCapability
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
	WorkspaceID    string
	CanonicalPath  string
	DisplayName    string
	RootDisplay    string
	Kind           WorkspaceKind
	GitBranch      string
	SortKey        string
	RunningCount   int32
	AttentionCount int32
	SessionCount   int32
	Hidden         bool
	CreatedAtMs    int64
	UpdatedAtMs    int64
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
	IsDefault                        bool
	OfficialGroups, RestrictedGroups int
	HasOfficial                      bool
	LowestRemaining                  float64
	AccountID                        string
	AgentID                          string
	Label                            string
	State                            AccountState
	HasH5Official                    bool
	H5RemainingPercent               float64
	H5ResetAtMs                      int64
	H5LocalTokens                    int64
	HasD7Official                    bool
	D7RemainingPercent               float64
	D7ResetAtMs                      int64
	D7LocalTokens                    int64
	AsOfMs                           int64
	Stale                            bool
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
	ContextWindowTokens         int64
	UsedTokens                  int64
	RemainingTokens             int64
	UsedPercent                 float64
	RemainingPercent            float64
	InputTokens                 int64
	CacheReadTokens             int64
	CacheWriteTokens            int64
	OutputTokens                int64
	ReasoningTokens             int64
	ReasoningTokensAvailable    bool
	SessionTotalInputTokens     int64
	SessionTotalCacheReadTokens int64
	SessionTotalOutputTokens    int64
	IsWindowEstimated           bool
	ModelID                     string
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
	GroupLabel       string `json:"group_label,omitempty"`
	Disabled         bool   `json:"disabled,omitempty"`
	Blocked          bool   `json:"blocked,omitempty"`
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
	SessionID      string
	Items          []QueueItem
	Paused         bool
	PausedReason   string
	PausedBySystem bool
	PausedForQuota bool
	Version        uint64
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
	ArtifactID        string
	Title             string
	MimeType          string
	RelativePath      string
	PreviewText       string
	BlobID            string
	SizeBytes         uint64
	RenderedSVGBlobID string
}

type SubagentSpawnData struct {
	ChildSessionID string
	ChildAgentID   string
	RoleName       string
	TaskSummary    string
	ChildPhase     SessionPhase
}

// ForSessionKind restricts driver-wide capabilities at every discovery and
// refresh boundary. Child agents are observable even when their parent writes.
func (c Capabilities) ForSessionKind(kind SessionKind) Capabilities {
	if kind == SessionKindSubagent {
		c.SendMessage = false
		c.Steer = false
		c.Interrupt = InterruptCapabilityNone
		c.InteractiveInput = InputCapabilityObserveOnly
	}
	return c
}
