package model

type SourceKind string

const (
	SourceKindUnspecified SourceKind = ""
	SourceKindStandard    SourceKind = "standard"
	SourceKindDiscovered  SourceKind = "discovered"
	SourceKindCustom      SourceKind = "custom"
	SourceKindHistory     SourceKind = "history"
)

type ScanState string

const (
	ScanStateUnspecified ScanState = ""
	ScanStateIdle        ScanState = "idle"
	ScanStatePending     ScanState = "pending"
	ScanStateScanning    ScanState = "scanning"
	ScanStateReady       ScanState = "ready"
	ScanStateUnavailable ScanState = "unavailable"
	ScanStateError       ScanState = "error"
)

type QuotaSignal int32

const (
	QuotaSignalUnspecified QuotaSignal = iota
	QuotaSignalDesktopRPC
	QuotaSignalDesktopCLI
	QuotaSignalRollout
	QuotaSignalLocal
)

type AgentDataState struct {
	AgentID                         string
	ConfigRev, UsageRev, CatalogRev uint64
}

// DataSource contains local metadata. Only PathHint may be sent to a client.
type DataSource struct {
	SourceID, AgentID                  string
	Kind                               SourceKind
	RootPath, PathKey                  string `json:"-"`
	Label, PathHint                    string
	SessionsEnabled, UsageEnabled      bool
	ReadOnly, Available                bool
	SessionGen, UsageGen               uint64
	ScanState                          ScanState
	LastScanMs, UpdatedAtMs            int64
	ErrorCode                          string
	SupportsUsage, SupportsSessions    bool
	RecentSessionCount, LastActivityMs int64
}

type AgentSources struct {
	AgentID             string
	ConfigRev, UsageRev uint64
	Sources             []DataSource
}

type SourceSelection struct {
	SourceID                      string
	SessionsEnabled, UsageEnabled bool
}

type CustomSource struct {
	Root                          string `json:"-"`
	Label                         string
	SessionsEnabled, UsageEnabled bool
}

type AgentQuota struct {
	Transport              Retirement `json:"-"`
	Desktop                Retirement `json:"-"`
	SelectionRev           uint64     // Standard selection at desktop push capture.
	EvidenceRev            uint64     // Process-local revision of standard desktop evidence.
	StartedAtMs            int64      // Refresh start. Zero for unsolicited pushes.
	Windows                []QuotaWindow
	Signal                 QuotaSignal
	SourceID, SourceLabel  string
	ObservedMs             int64
	Stale                  bool
	StatusCode, SourceNote string
}

// Persisted counter_flags bits distinguish an explicit zero in a compact
// transcript from a field that may be supplied by the full sibling.
const (
	MissingInput = 1 << iota
	MissingCache
	MissingOutput
	MissingReasoning
	NestedPrompt    // The provider's original input total included cache hits.
	CumulativeUsage // The row was derived from cumulative counters, never a delta alias.
)

type UsageObservation struct {
	RecoveredTotalKeys                          []string // Verified cumulative copies from legacy indexes.
	DeltaGroup                                  string   // Header, turn, time and exact counters without an occurrence number.
	DeltaAliases                                []string // Verified retained copies of this delta.
	RecoveredStepKeys                           []string // Reconstructed aliases of retained pre-release siblings.
	CounterFlags                                uint8
	EventID, CopyKey                            string
	LegacyCopyKey                               string // Equivalent v2 transcript or v1 rollout key for reconciliation.
	TsMs                                        int64
	AgentID, SourceID, NativeID, ParentNativeID string
	SessionID, TurnID                           string
	ModelID, ModelLabel, ModelGroup             string
	// InputTokens excludes cache hits. ReasoningTokens is a subset of output.
	InputTokens, CacheReadTokens, OutputTokens, ReasoningTokens, Calls int64
}

type UsageScanCursor struct {
	SourceID, FileKey, Purpose                  string
	RelPath, FileIdentity                       string
	SizeBytes, MtimeNs                          int64
	PrefixHash, BoundaryHash                    string
	CommittedOffset, LineNo                     int64
	NativeID                                    string
	ParserVersion                               int
	ParserStateJSON                             string
	ActiveGeneration, ScanGeneration, SourceGen uint64
	LastScanMs                                  int64
}

type QuotaSample struct {
	SourceID, Origin, FileKey string
	ObservedMs, ActivityMs    int64
	Windows                   []QuotaWindow
}

type HistoryLocator struct {
	SessionID, HomeLeaf, NativeID, RootIdentity string
}
