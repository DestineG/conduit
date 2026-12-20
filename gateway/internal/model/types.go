package model

import "fmt"

// ErrorCode classifies domain, transport, and RPC errors without proto dependencies.
type ErrorCode int32

const (
	ErrorCodeUnspecified         ErrorCode = 0
	ErrorCodeInvalidArgument     ErrorCode = 1
	ErrorCodeUnauthorized        ErrorCode = 2
	ErrorCodeForbidden           ErrorCode = 3
	ErrorCodeNotFound            ErrorCode = 4
	ErrorCodeConflict            ErrorCode = 5
	ErrorCodeUnsupported         ErrorCode = 6
	ErrorCodeRateLimited         ErrorCode = 7
	ErrorCodeInternal            ErrorCode = 8
	ErrorCodeAgentUnavailable    ErrorCode = 9
	ErrorCodeTimeout             ErrorCode = 10
	ErrorCodeUpgradeRequired     ErrorCode = 11
	ErrorCodeQuotaExhausted      ErrorCode = 12
	ErrorCodeAccountAuthRequired ErrorCode = 13
)

// DomainError is a structured error returned across gateway packages and mapped to ProtocolError in api.
type DomainError struct {
	// PreEffect certifies that the command was rejected before any mutation.
	PreEffect bool `json:"-"`
	// AmbiguousDelivery means a dispatch may have reached the peer.
	AmbiguousDelivery bool  `json:"-"`
	Cause             error `json:"-"`
	Code              ErrorCode
	Message           string
	Retryable         bool
	DetailJSON        string
}

func (e *DomainError) Unwrap() error { return e.Cause }

func (e *DomainError) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("error(%d): %s", e.Code, e.Message)
}

func NewError(code ErrorCode, msg string) *DomainError {
	return &DomainError{Code: code, Message: msg}
}

func NewRetryableError(code ErrorCode, msg string) *DomainError {
	return &DomainError{Code: code, Message: msg, Retryable: true}
}

// SessionPhase is purely kernel-derived (#459 v3.1.0):
// BLOCKED > WAITING_APPROVAL > WAITING_INPUT > UNKNOWN > CANCELLING > STARTING > RUNNING > IDLE.
type SessionPhase int32

const (
	SessionPhaseUnspecified       SessionPhase = 0
	SessionPhaseIdle              SessionPhase = 1
	SessionPhaseStarting          SessionPhase = 2
	SessionPhaseRunning           SessionPhase = 3
	SessionPhaseRunningBackground SessionPhase = 4 // deprecated in v3.1.0; retained for proto compatibility only
	SessionPhaseWaitingApproval   SessionPhase = 5
	SessionPhaseWaitingInput      SessionPhase = 6
	SessionPhaseBlocked           SessionPhase = 7
	SessionPhaseCancelling        SessionPhase = 8
	SessionPhaseUnknown           SessionPhase = 9
)

func (p SessionPhase) Label() string {
	switch p {
	case SessionPhaseIdle:
		return "空闲"
	case SessionPhaseStarting:
		return "启动中"
	case SessionPhaseRunning:
		return "运行中"
	case SessionPhaseRunningBackground:
		return "运行中"
	case SessionPhaseWaitingApproval:
		return "待审批"
	case SessionPhaseWaitingInput:
		return "待输入"
	case SessionPhaseBlocked:
		return "受阻"
	case SessionPhaseCancelling:
		return "正在停止…"
	case SessionPhaseUnknown:
		return "未同步"
	default:
		return ""
	}
}

func (p SessionPhase) IsBusy() bool {
	return p == SessionPhaseStarting ||
		p == SessionPhaseRunning ||
		p == SessionPhaseCancelling ||
		p == SessionPhaseWaitingApproval ||
		p == SessionPhaseWaitingInput
}

// SessionActionFlag is the server-computed bitmask telling clients which primary actions
// are currently valid (replaces client-side phase == heuristics; #459).
type SessionActionFlag uint32

const (
	ActionNone             SessionActionFlag = 0
	ActionInterrupt        SessionActionFlag = 1
	ActionSteer            SessionActionFlag = 2
	ActionSendNow          SessionActionFlag = 4
	ActionDispatchNow      SessionActionFlag = 8
	ActionInterruptAndSend SessionActionFlag = 16
	ActionEnqueue          SessionActionFlag = 32
)

// AttentionFlag is an orthogonal bitmask on SessionRow.
type AttentionFlag uint32

const (
	AttentionNone         AttentionFlag = 0
	AttentionApproval     AttentionFlag = 1
	AttentionError        AttentionFlag = 2
	AttentionQuota        AttentionFlag = 4
	AttentionQueuePaused  AttentionFlag = 8
	AttentionNeedsConfirm AttentionFlag = 16
	AttentionAuthRequired AttentionFlag = 32
)

type DirectorySection int32

const (
	DirectorySectionUnspecified DirectorySection = 0
	DirectorySectionAttention   DirectorySection = 1
	DirectorySectionPinned      DirectorySection = 2
	DirectorySectionWorkspace   DirectorySection = 3
	DirectorySectionUnscoped    DirectorySection = 4
	DirectorySectionBackground  DirectorySection = 5
	DirectorySectionReadonly    DirectorySection = 6
)

type SessionOrigin int32

const (
	SessionOriginUnspecified SessionOrigin = 0
	SessionOriginManaged     SessionOrigin = 1
	SessionOriginAttached    SessionOrigin = 2
)

type SessionKind int32

const (
	SessionKindUnspecified SessionKind = 0
	SessionKindUser        SessionKind = 1
	SessionKindBackground  SessionKind = 2
	SessionKindBranch      SessionKind = 3
	SessionKindSubagent    SessionKind = 4
)

type WorkspaceKind int32

const (
	WorkspaceKindUnspecified WorkspaceKind = 0
	WorkspaceKindGit         WorkspaceKind = 1
	WorkspaceKindDir         WorkspaceKind = 2
	WorkspaceKindVirtual     WorkspaceKind = 3
)

type RunKind int32

const (
	RunKindUnspecified    RunKind = 0
	RunKindExternalTurn   RunKind = 1
	RunKindSubagent       RunKind = 2
	RunKindSwarmMember    RunKind = 3
	RunKindBackgroundTask RunKind = 4
	RunKindBranch         RunKind = 5
)

type RunState int32

const (
	RunStateUnspecified RunState = 0
	RunStateOpen        RunState = 1
	RunStateClosed      RunState = 2
	RunStateFailed      RunState = 3
	RunStateStale       RunState = 4
)

type RunSource string

const (
	RunSourcePush     RunSource = "PUSH"
	RunSourceSnapshot RunSource = "SNAPSHOT"
)

type AccountKind int32

const (
	AccountKindUnspecified AccountKind = 0
	AccountKindOAuthHome   AccountKind = 1
	AccountKindAPIKey      AccountKind = 2
	AccountKindHostManaged AccountKind = 3
)

type AccountState int32

const (
	AccountStateUnspecified    AccountState = 0
	AccountStateReady          AccountState = 1
	AccountStateLoggingIn      AccountState = 2
	AccountStateLoggedOut      AccountState = 3
	AccountStateExpired        AccountState = 4
	AccountStateQuotaExhausted AccountState = 5
	AccountStateError          AccountState = 6
	AccountStateDisabled       AccountState = 7
)

func (a Account) EligibleSwitchTarget() bool {
	if a.Disabled || a.Kind == AccountKindHostManaged {
		return false
	}
	switch a.State {
	case AccountStateDisabled, AccountStateLoggedOut, AccountStateExpired, AccountStateError, AccountStateLoggingIn, AccountStateQuotaExhausted:
		return false
	}
	return true
}

type AccountSwitchMode int32

const (
	AccountSwitchModeUnspecified AccountSwitchMode = 0
	AccountSwitchModeHot         AccountSwitchMode = 1
	AccountSwitchModePort        AccountSwitchMode = 2
	AccountSwitchModeRebind      AccountSwitchMode = 3
	AccountSwitchModeHostManaged AccountSwitchMode = 4
)

type SwitchAccountMode int32

const (
	SwitchAccountModeUnspecified  SwitchAccountMode = 0
	SwitchAccountModeAfterCurrent SwitchAccountMode = 1
	SwitchAccountModeInterrupt    SwitchAccountMode = 2
)

type AccountLoginMethod int32

const (
	AccountLoginMethodUnspecified       AccountLoginMethod = 0
	AccountLoginMethodChatGPTDeviceCode AccountLoginMethod = 1
	AccountLoginMethodAPIKey            AccountLoginMethod = 2
	AccountLoginMethodBrowserOAuth      AccountLoginMethod = 3
)

type AccountLoginStatus int32

const (
	AccountLoginStatusUnspecified AccountLoginStatus = 0
	AccountLoginStatusPending     AccountLoginStatus = 1
	AccountLoginStatusCompleted   AccountLoginStatus = 2
	AccountLoginStatusFailed      AccountLoginStatus = 3
	AccountLoginStatusCancelled   AccountLoginStatus = 4
	AccountLoginStatusExpired     AccountLoginStatus = 5
)

type SubmitInputMode int32

const (
	SubmitInputModeUnspecified      SubmitInputMode = 0
	SubmitInputModeAuto             SubmitInputMode = 1
	SubmitInputModeEnqueue          SubmitInputMode = 2
	SubmitInputModeSteer            SubmitInputMode = 3
	SubmitInputModeInterruptAndSend SubmitInputMode = 4
	SubmitInputModeDispatchNow      SubmitInputMode = 5
)

type SubmitDisposition int32

const (
	SubmitDispositionUnspecified   SubmitDisposition = 0
	SubmitDispositionDispatching   SubmitDisposition = 1
	SubmitDispositionQueued        SubmitDisposition = 2
	SubmitDispositionSteered       SubmitDisposition = 3
	SubmitDispositionRejected      SubmitDisposition = 4
	SubmitDispositionInputAnswered SubmitDisposition = 5
)

type QueueConfigMode int32

const (
	QueueConfigModeUnspecified QueueConfigMode = 0
	QueueConfigModeInherit     QueueConfigMode = 1
	QueueConfigModePinned      QueueConfigMode = 2
)

type QueueItemState int32

const (
	QueueItemStateUnspecified  QueueItemState = 0
	QueueItemStateQueued       QueueItemState = 1
	QueueItemStateDispatching  QueueItemState = 2
	QueueItemStateNeedsConfirm QueueItemState = 3
)

type DispatchConfirmAction int32

const (
	DispatchConfirmActionUnspecified DispatchConfirmAction = 0
	DispatchConfirmActionResend      DispatchConfirmAction = 1
	DispatchConfirmActionDiscard     DispatchConfirmAction = 2
)

type ApprovalKind int32

const (
	ApprovalKindUnspecified  ApprovalKind = 0
	ApprovalKindShellExec    ApprovalKind = 1
	ApprovalKindFileWrite    ApprovalKind = 2
	ApprovalKindNetwork      ApprovalKind = 3
	ApprovalKindMCPTool      ApprovalKind = 4
	ApprovalKindPlanReview   ApprovalKind = 5
	ApprovalKindUserQuestion ApprovalKind = 6
	ApprovalKindGenericTool  ApprovalKind = 7
)

type RiskLevel int32

const (
	RiskLevelUnspecified RiskLevel = 0
	RiskLevelLow         RiskLevel = 1
	RiskLevelMedium      RiskLevel = 2
	RiskLevelHigh        RiskLevel = 3
	RiskLevelCritical    RiskLevel = 4
)

type ApprovalAction int32

const (
	ApprovalActionUnspecified    ApprovalAction = 0
	ApprovalActionApproveOnce    ApprovalAction = 1
	ApprovalActionApproveSession ApprovalAction = 2
	ApprovalActionReject         ApprovalAction = 3
	ApprovalActionEditAndApprove ApprovalAction = 4
	ApprovalActionDeferToDesktop ApprovalAction = 5
)

type ApprovalState int32

const (
	ApprovalStateUnspecified      ApprovalState = 0
	ApprovalStatePending          ApprovalState = 1
	ApprovalStateApproved         ApprovalState = 2
	ApprovalStateRejected         ApprovalState = 3
	ApprovalStateModified         ApprovalState = 4
	ApprovalStateTimedOut         ApprovalState = 5
	ApprovalStateCancelled        ApprovalState = 6
	ApprovalStateDeferredToDesktop ApprovalState = 7
	ApprovalStateExpired          ApprovalState = 8
)

type ItemKind int32

const (
	ItemKindUnspecified     ItemKind = 0
	ItemKindUserMessage     ItemKind = 1
	ItemKindMarkdown        ItemKind = 2
	ItemKindThinking        ItemKind = 3
	ItemKindToolCall        ItemKind = 4
	ItemKindFileDiff        ItemKind = 5
	ItemKindTerminalOutput  ItemKind = 6
	ItemKindArtifact        ItemKind = 7
	ItemKindSubagentSpawn   ItemKind = 8
	ItemKindSystemNotice    ItemKind = 9
	ItemKindAccountSwitched ItemKind = 10
	ItemKindRetryNotice     ItemKind = 11
)

type ItemStatus int32

const (
	ItemStatusUnspecified ItemStatus = 0
	ItemStatusInProgress  ItemStatus = 1
	ItemStatusCompleted   ItemStatus = 2
	ItemStatusFailed      ItemStatus = 3
	ItemStatusCancelled   ItemStatus = 4
)

type FileChangeType int32

const (
	FileChangeTypeUnspecified FileChangeType = 0
	FileChangeTypeCreate      FileChangeType = 1
	FileChangeTypeModify      FileChangeType = 2
	FileChangeTypeDelete      FileChangeType = 3
	FileChangeTypeRename      FileChangeType = 4
)

type ControlScope int32

const (
	ControlScopeUnspecified ControlScope = 0
	ControlScopeUnsupported ControlScope = 1
	ControlScopeReadOnly    ControlScope = 2
	ControlScopeCreateOnly  ControlScope = 3
	ControlScopeNextTurn    ControlScope = 4
	ControlScopeSessionLive ControlScope = 5
)

type ApprovalCapability int32

const (
	ApprovalCapabilityUnspecified  ApprovalCapability = 0
	ApprovalCapabilityNone         ApprovalCapability = 1
	ApprovalCapabilityNativeRPC    ApprovalCapability = 2
	ApprovalCapabilityHook         ApprovalCapability = 3
	ApprovalCapabilityPTYHeuristic ApprovalCapability = 4
)

type StreamingGranularity int32

const (
	StreamingGranularityUnspecified StreamingGranularity = 0
	StreamingGranularityTurn        StreamingGranularity = 1
	StreamingGranularityStep        StreamingGranularity = 2
	StreamingGranularityBlock       StreamingGranularity = 3
	StreamingGranularityToken       StreamingGranularity = 4
)

type InterruptCapability int32

const (
	InterruptCapabilityUnspecified InterruptCapability = 0
	InterruptCapabilityNone        InterruptCapability = 1
	InterruptCapabilityGracefulRPC InterruptCapability = 2
	InterruptCapabilitySIGINT      InterruptCapability = 3
)

type QuotaSource int32

const (
	QuotaSourceUnspecified    QuotaSource = 0
	QuotaSourceOfficialQuota  QuotaSource = 1
	QuotaSourceLocalTelemetry QuotaSource = 2
)

type NotificationKind int32

const (
	NotificationKindUnspecified         NotificationKind = 0
	NotificationKindTurnDone            NotificationKind = 1
	NotificationKindNeedsApproval       NotificationKind = 2
	NotificationKindTurnError           NotificationKind = 3
	NotificationKindQuotaExhausted      NotificationKind = 4
	NotificationKindQueuePaused         NotificationKind = 5
	NotificationKindNeedsConfirm        NotificationKind = 6
	NotificationKindAccountAuthRequired NotificationKind = 7
)

type AutomationKind int32

const (
	AutomationKindUnspecified AutomationKind = 0
	AutomationKindSchedule    AutomationKind = 1
	AutomationKindDaemon      AutomationKind = 2
)

type SubagentStatus int32

const (
	SubagentStatusUnspecified     SubagentStatus = 0
	SubagentStatusWorking         SubagentStatus = 1
	SubagentStatusWaiting         SubagentStatus = 2
	SubagentStatusWaitingApproval SubagentStatus = 3
	SubagentStatusIdle            SubagentStatus = 4
	SubagentStatusCompleted       SubagentStatus = 5
	SubagentStatusStopped         SubagentStatus = 6
	SubagentStatusError           SubagentStatus = 7
	SubagentStatusKilled          SubagentStatus = 8
)

type SlashCommandExecutionMode int32

const (
	SlashExecUnspecified   SlashCommandExecutionMode = 0
	SlashExecPromptPrefix  SlashCommandExecutionMode = 1
	SlashExecControlAction SlashCommandExecutionMode = 2
)

type SlashCommandBehavior int32

const (
	SlashBehaviorUnspecified   SlashCommandBehavior = 0
	SlashBehaviorFillComposer  SlashCommandBehavior = 1
	SlashBehaviorImmediateSend SlashCommandBehavior = 2
)

type SlashCommandSource int32

const (
	SlashSourceUnspecified    SlashCommandSource = 0
	SlashSourceWorkspaceSkill SlashCommandSource = 1
	SlashSourceUserSkill      SlashCommandSource = 2
	SlashSourcePlugin         SlashCommandSource = 3
	SlashSourceAgentBuiltin   SlashCommandSource = 4
	SlashSourceGatewayBuiltin SlashCommandSource = 5
)

type SettingCategory int32

const (
	SettingCategoryUnspecified SettingCategory = 0
	SettingCategoryGeneral     SettingCategory = 1
	SettingCategoryPermission  SettingCategory = 2
	SettingCategorySandbox     SettingCategory = 3
	SettingCategoryExecution   SettingCategory = 4
)

type SettingIcon int32

const (
	SettingIconUnspecified SettingIcon = 0
	SettingIconDefault     SettingIcon = 1
	SettingIconShield      SettingIcon = 2
	SettingIconLock        SettingIcon = 3
	SettingIconTerminal    SettingIcon = 4
	SettingIconWarning     SettingIcon = 5
	SettingIconBolt        SettingIcon = 6
)
