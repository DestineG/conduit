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
	VendorExtensions        []string
	SupportsClientTurnToken bool
	TurnLifecycleEvents     bool
	InteractiveInput        InputCapability
}

type AgentInfo struct {
	AgentID                              string
	DisplayName                          string
	Version                              string
	Available                            bool
	UnavailableReason                    string
	DefaultCapabilities                  Capabilities
	Quota                                *AgentQuota
	SourcesRev, UsageRev, CatalogRev     uint64
	Indexing, CanCreate                  bool
	SessionSourceCount, UsageSourceCount uint32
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
	SourceID    string
	SessionID   string
	AgentID     string
	Title       string
	ModelLabel  string
	TotalTokens int64
	Calls       int64
	UpdatedAtMs int64
}

type SourceUsageSummary struct {
	SourceID        string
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
	Range                string
	AgentIDFilter        string
	SourceIDFilter       string
	TotalTokens          int64
	InputTokens          int64
	CacheReadTokens      int64
	OutputTokens         int64
	Calls                int64
	CacheHitRate         float64
	AvailableAgents      []string
	BySource             []SourceUsageSummary
	Revision             uint64
	Indexing, Incomplete bool
	Buckets              []UsageBucket
	ByModel              []ModelUsageBreakdown
	TopSessions          []SessionUsageSummary
	GeneratedAtMs        int64
}

type ControlCatalog struct {
	AgentID             string
	SessionID           string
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

// AcceptedSend ties late native evidence to the original queue revision.
// It is private to queue persistence, never exposed in a client snapshot.
type AcceptedSend struct {
	NativeID, TurnID, DisplayID string
	EditRev, PauseVersion       uint64
	StartedAtMs                 int64
}

type QueueItem struct {
	Accepted *AcceptedSend `json:"-"`
	// SteerRev holds the submitted EditRev until delivery resolves. Zero is
	// a valid first revision, and editing must not erase the reservation.
	EditRev        uint64  `json:"-"`
	SteerRev       *uint64 `json:"-"`
	CancelRev      *uint64 `json:"-"` // Interrupt reservation survives changes to FlushOnIdle.
	ItemID         string
	SessionID      string
	Position       int64
	Text           string
	Attachments    []AttachmentRef
	ConfigMode     QueueConfigMode
	ConfigSnapshot *SessionConfig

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
	QuotaBlocked   bool  // Independent of pause ownership and model availability.
	BlockedAtMs    int64 // Recovery evidence must postdate this block.
	NeedsReview    bool
	BlockedModel   string
	Version        uint64
}

type SessionDraft struct {
	LastPullRev     uint64 `json:"-"` // Protect pulled content against delayed same-device saves.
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
