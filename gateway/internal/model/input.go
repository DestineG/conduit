package model

const (
	AttentionFlagInput         AttentionFlag    = 64
	NotificationKindNeedsInput NotificationKind = 8
)

type InputCapability int32

const (
	InputCapabilityUnspecified InputCapability = iota
	InputCapabilityNone
	InputCapabilityObserveOnly
	InputCapabilityNativeRPC
)

type InputReplyMode int32

const (
	InputReplyModeUnspecified InputReplyMode = iota
	InputReplyModeDesktopOnly
	InputReplyModeText
)

// InputSource is local provenance, never sent to clients.
type InputSource int

const (
	InputSourceUnspecified InputSource = iota
	InputSourceLiveRPC
	InputSourceTranscript
)

type InputOption struct {
	ID, Label, Description string
}

type InputQuestion struct {
	ID, Prompt  string
	MultiSelect bool
	Options     []InputOption
}

type PendingInput struct {
	RequestID, TurnID string
	Title, Summary    string
	Questions         []InputQuestion
	ReplyMode         InputReplyMode
	DesktopHint       string
	CreatedAtMs       int64
	Incomplete        bool
	Source            InputSource
	StepIndex         int64  // Local transcript position.
	ExactResolution   bool   // Only the driver can retire this RPC request.
	Generation        uint64 // Local live RPC generation.
}

// FactInputsObserved replaces the current input snapshot, including an empty one.
type FactInputsObserved struct {
	FactMeta
	Inputs []PendingInput
	Replay bool // Initial transcript scan, suppress new notifications.
}

func (FactInputsObserved) factMarker() {}
