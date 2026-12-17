// This is a generated file - do not edit.
//
// Generated from conduit/v3/session.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// SessionPhase is a pure kernel-derived lifecycle state:
///   f(foreground_slot, children_busy, pending_approvals, pending_input_count, account_block).
/// Priority: BLOCKED > WAITING_APPROVAL > WAITING_INPUT > UNKNOWN > CANCELLING > STARTING > RUNNING > IDLE.
/// Drivers MUST NEVER write SessionPhase directly. ERROR is an orthogonal AttentionFlag, not a phase.
class SessionPhase extends $pb.ProtobufEnum {
  static const SessionPhase SESSION_PHASE_UNSPECIFIED =
      SessionPhase._(0, _omitEnumNames ? '' : 'SESSION_PHASE_UNSPECIFIED');
  static const SessionPhase SESSION_PHASE_IDLE =
      SessionPhase._(1, _omitEnumNames ? '' : 'SESSION_PHASE_IDLE');
  static const SessionPhase SESSION_PHASE_STARTING =
      SessionPhase._(2, _omitEnumNames ? '' : 'SESSION_PHASE_STARTING');
  static const SessionPhase SESSION_PHASE_RUNNING =
      SessionPhase._(3, _omitEnumNames ? '' : 'SESSION_PHASE_RUNNING');

  /// Deprecated in v3.1 (retained for wire compatibility; gateway emits RUNNING + active_children).
  static const SessionPhase SESSION_PHASE_RUNNING_BACKGROUND = SessionPhase._(
      4, _omitEnumNames ? '' : 'SESSION_PHASE_RUNNING_BACKGROUND');
  static const SessionPhase SESSION_PHASE_WAITING_APPROVAL =
      SessionPhase._(5, _omitEnumNames ? '' : 'SESSION_PHASE_WAITING_APPROVAL');
  static const SessionPhase SESSION_PHASE_WAITING_INPUT =
      SessionPhase._(6, _omitEnumNames ? '' : 'SESSION_PHASE_WAITING_INPUT');
  static const SessionPhase SESSION_PHASE_BLOCKED =
      SessionPhase._(7, _omitEnumNames ? '' : 'SESSION_PHASE_BLOCKED');
  static const SessionPhase SESSION_PHASE_CANCELLING =
      SessionPhase._(8, _omitEnumNames ? '' : 'SESSION_PHASE_CANCELLING');
  static const SessionPhase SESSION_PHASE_UNKNOWN =
      SessionPhase._(9, _omitEnumNames ? '' : 'SESSION_PHASE_UNKNOWN');

  static const $core.List<SessionPhase> values = <SessionPhase>[
    SESSION_PHASE_UNSPECIFIED,
    SESSION_PHASE_IDLE,
    SESSION_PHASE_STARTING,
    SESSION_PHASE_RUNNING,
    SESSION_PHASE_RUNNING_BACKGROUND,
    SESSION_PHASE_WAITING_APPROVAL,
    SESSION_PHASE_WAITING_INPUT,
    SESSION_PHASE_BLOCKED,
    SESSION_PHASE_CANCELLING,
    SESSION_PHASE_UNKNOWN,
  ];

  static final $core.List<SessionPhase?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 9);
  static SessionPhase? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SessionPhase._(super.value, super.name);
}

/// SessionActionFlag defines bitmask values carried in SessionRow.action_mask,
/// computed authoritatively by the gateway so clients never derive button actions from SessionPhase.
class SessionActionFlag extends $pb.ProtobufEnum {
  static const SessionActionFlag SESSION_ACTION_FLAG_UNSPECIFIED =
      SessionActionFlag._(
          0, _omitEnumNames ? '' : 'SESSION_ACTION_FLAG_UNSPECIFIED');
  static const SessionActionFlag SESSION_ACTION_FLAG_INTERRUPT =
      SessionActionFlag._(
          1, _omitEnumNames ? '' : 'SESSION_ACTION_FLAG_INTERRUPT');
  static const SessionActionFlag SESSION_ACTION_FLAG_STEER =
      SessionActionFlag._(2, _omitEnumNames ? '' : 'SESSION_ACTION_FLAG_STEER');

  /// Normal AUTO tap will dispatch immediately (false => AUTO will enqueue; show queue badge on ↑).
  static const SessionActionFlag SESSION_ACTION_FLAG_SEND_NOW =
      SessionActionFlag._(
          4, _omitEnumNames ? '' : 'SESSION_ACTION_FLAG_SEND_NOW');

  /// Foreground slot is physically free & unblocked: explicit user override (Queue ➤ / long-press "立即发送") can dispatch immediately.
  static const SessionActionFlag SESSION_ACTION_FLAG_DISPATCH_NOW =
      SessionActionFlag._(
          8, _omitEnumNames ? '' : 'SESSION_ACTION_FLAG_DISPATCH_NOW');

  /// Active foreground turn is interruptible & unblocked: allows atomic Cancel-Then-Dispatch.
  static const SessionActionFlag SESSION_ACTION_FLAG_INTERRUPT_AND_SEND =
      SessionActionFlag._(
          16, _omitEnumNames ? '' : 'SESSION_ACTION_FLAG_INTERRUPT_AND_SEND');

  /// Session accepts user input / queueing (0 on read-only sessions).
  static const SessionActionFlag SESSION_ACTION_FLAG_ENQUEUE =
      SessionActionFlag._(
          32, _omitEnumNames ? '' : 'SESSION_ACTION_FLAG_ENQUEUE');

  static const $core.List<SessionActionFlag> values = <SessionActionFlag>[
    SESSION_ACTION_FLAG_UNSPECIFIED,
    SESSION_ACTION_FLAG_INTERRUPT,
    SESSION_ACTION_FLAG_STEER,
    SESSION_ACTION_FLAG_SEND_NOW,
    SESSION_ACTION_FLAG_DISPATCH_NOW,
    SESSION_ACTION_FLAG_INTERRUPT_AND_SEND,
    SESSION_ACTION_FLAG_ENQUEUE,
  ];

  static final $core.Map<$core.int, SessionActionFlag> _byValue =
      $pb.ProtobufEnum.initByValue(values);
  static SessionActionFlag? valueOf($core.int value) => _byValue[value];

  const SessionActionFlag._(super.value, super.name);
}

/// AttentionFlag defines bitmask values carried in SessionRow.attention_flags,
/// orthogonal to SessionPhase so error/paused states never deadlock queue dispatch.
class AttentionFlag extends $pb.ProtobufEnum {
  static const AttentionFlag ATTENTION_FLAG_UNSPECIFIED =
      AttentionFlag._(0, _omitEnumNames ? '' : 'ATTENTION_FLAG_UNSPECIFIED');
  static const AttentionFlag ATTENTION_FLAG_APPROVAL =
      AttentionFlag._(1, _omitEnumNames ? '' : 'ATTENTION_FLAG_APPROVAL');
  static const AttentionFlag ATTENTION_FLAG_ERROR =
      AttentionFlag._(2, _omitEnumNames ? '' : 'ATTENTION_FLAG_ERROR');
  static const AttentionFlag ATTENTION_FLAG_QUOTA =
      AttentionFlag._(4, _omitEnumNames ? '' : 'ATTENTION_FLAG_QUOTA');
  static const AttentionFlag ATTENTION_FLAG_QUEUE_PAUSED =
      AttentionFlag._(8, _omitEnumNames ? '' : 'ATTENTION_FLAG_QUEUE_PAUSED');
  static const AttentionFlag ATTENTION_FLAG_NEEDS_CONFIRM =
      AttentionFlag._(16, _omitEnumNames ? '' : 'ATTENTION_FLAG_NEEDS_CONFIRM');
  static const AttentionFlag ATTENTION_FLAG_AUTH_REQUIRED =
      AttentionFlag._(32, _omitEnumNames ? '' : 'ATTENTION_FLAG_AUTH_REQUIRED');
  static const AttentionFlag ATTENTION_FLAG_INPUT =
      AttentionFlag._(64, _omitEnumNames ? '' : 'ATTENTION_FLAG_INPUT');

  static const $core.List<AttentionFlag> values = <AttentionFlag>[
    ATTENTION_FLAG_UNSPECIFIED,
    ATTENTION_FLAG_APPROVAL,
    ATTENTION_FLAG_ERROR,
    ATTENTION_FLAG_QUOTA,
    ATTENTION_FLAG_QUEUE_PAUSED,
    ATTENTION_FLAG_NEEDS_CONFIRM,
    ATTENTION_FLAG_AUTH_REQUIRED,
    ATTENTION_FLAG_INPUT,
  ];

  static final $core.Map<$core.int, AttentionFlag> _byValue =
      $pb.ProtobufEnum.initByValue(values);
  static AttentionFlag? valueOf($core.int value) => _byValue[value];

  const AttentionFlag._(super.value, super.name);
}

/// DirectorySection is the authoritative server-computed section bucket for SessionRow.
/// Clients render sections declaratively with zero client-side grouping heuristics.
class DirectorySection extends $pb.ProtobufEnum {
  static const DirectorySection DIRECTORY_SECTION_UNSPECIFIED =
      DirectorySection._(
          0, _omitEnumNames ? '' : 'DIRECTORY_SECTION_UNSPECIFIED');
  static const DirectorySection DIRECTORY_SECTION_ATTENTION =
      DirectorySection._(
          1, _omitEnumNames ? '' : 'DIRECTORY_SECTION_ATTENTION');
  static const DirectorySection DIRECTORY_SECTION_PINNED =
      DirectorySection._(2, _omitEnumNames ? '' : 'DIRECTORY_SECTION_PINNED');
  static const DirectorySection DIRECTORY_SECTION_WORKSPACE =
      DirectorySection._(
          3, _omitEnumNames ? '' : 'DIRECTORY_SECTION_WORKSPACE');
  static const DirectorySection DIRECTORY_SECTION_UNSCOPED =
      DirectorySection._(4, _omitEnumNames ? '' : 'DIRECTORY_SECTION_UNSCOPED');
  static const DirectorySection DIRECTORY_SECTION_BACKGROUND =
      DirectorySection._(
          5, _omitEnumNames ? '' : 'DIRECTORY_SECTION_BACKGROUND');
  static const DirectorySection DIRECTORY_SECTION_READONLY =
      DirectorySection._(6, _omitEnumNames ? '' : 'DIRECTORY_SECTION_READONLY');

  static const $core.List<DirectorySection> values = <DirectorySection>[
    DIRECTORY_SECTION_UNSPECIFIED,
    DIRECTORY_SECTION_ATTENTION,
    DIRECTORY_SECTION_PINNED,
    DIRECTORY_SECTION_WORKSPACE,
    DIRECTORY_SECTION_UNSCOPED,
    DIRECTORY_SECTION_BACKGROUND,
    DIRECTORY_SECTION_READONLY,
  ];

  static final $core.List<DirectorySection?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 6);
  static DirectorySection? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const DirectorySection._(super.value, super.name);
}

/// SessionOrigin distinguishes gateway-managed sessions from attached desktop/IDE sessions.
class SessionOrigin extends $pb.ProtobufEnum {
  static const SessionOrigin SESSION_ORIGIN_UNSPECIFIED =
      SessionOrigin._(0, _omitEnumNames ? '' : 'SESSION_ORIGIN_UNSPECIFIED');
  static const SessionOrigin SESSION_ORIGIN_MANAGED =
      SessionOrigin._(1, _omitEnumNames ? '' : 'SESSION_ORIGIN_MANAGED');
  static const SessionOrigin SESSION_ORIGIN_ATTACHED =
      SessionOrigin._(2, _omitEnumNames ? '' : 'SESSION_ORIGIN_ATTACHED');

  static const $core.List<SessionOrigin> values = <SessionOrigin>[
    SESSION_ORIGIN_UNSPECIFIED,
    SESSION_ORIGIN_MANAGED,
    SESSION_ORIGIN_ATTACHED,
  ];

  static final $core.List<SessionOrigin?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static SessionOrigin? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SessionOrigin._(super.value, super.name);
}

/// SessionKind classifies the structural role of a session for lineage and navigation.
class SessionKind extends $pb.ProtobufEnum {
  static const SessionKind SESSION_KIND_UNSPECIFIED =
      SessionKind._(0, _omitEnumNames ? '' : 'SESSION_KIND_UNSPECIFIED');
  static const SessionKind SESSION_KIND_USER =
      SessionKind._(1, _omitEnumNames ? '' : 'SESSION_KIND_USER');
  static const SessionKind SESSION_KIND_BACKGROUND =
      SessionKind._(2, _omitEnumNames ? '' : 'SESSION_KIND_BACKGROUND');
  static const SessionKind SESSION_KIND_BRANCH =
      SessionKind._(3, _omitEnumNames ? '' : 'SESSION_KIND_BRANCH');
  static const SessionKind SESSION_KIND_SUBAGENT =
      SessionKind._(4, _omitEnumNames ? '' : 'SESSION_KIND_SUBAGENT');

  static const $core.List<SessionKind> values = <SessionKind>[
    SESSION_KIND_UNSPECIFIED,
    SESSION_KIND_USER,
    SESSION_KIND_BACKGROUND,
    SESSION_KIND_BRANCH,
    SESSION_KIND_SUBAGENT,
  ];

  static final $core.List<SessionKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static SessionKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SessionKind._(super.value, super.name);
}

/// WorkspaceKind classifies a normalized gateway workspace anchor.
class WorkspaceKind extends $pb.ProtobufEnum {
  static const WorkspaceKind WORKSPACE_KIND_UNSPECIFIED =
      WorkspaceKind._(0, _omitEnumNames ? '' : 'WORKSPACE_KIND_UNSPECIFIED');
  static const WorkspaceKind WORKSPACE_KIND_GIT =
      WorkspaceKind._(1, _omitEnumNames ? '' : 'WORKSPACE_KIND_GIT');
  static const WorkspaceKind WORKSPACE_KIND_DIR =
      WorkspaceKind._(2, _omitEnumNames ? '' : 'WORKSPACE_KIND_DIR');
  static const WorkspaceKind WORKSPACE_KIND_VIRTUAL =
      WorkspaceKind._(3, _omitEnumNames ? '' : 'WORKSPACE_KIND_VIRTUAL');

  static const $core.List<WorkspaceKind> values = <WorkspaceKind>[
    WORKSPACE_KIND_UNSPECIFIED,
    WORKSPACE_KIND_GIT,
    WORKSPACE_KIND_DIR,
    WORKSPACE_KIND_VIRTUAL,
  ];

  static final $core.List<WorkspaceKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static WorkspaceKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const WorkspaceKind._(super.value, super.name);
}

/// ApprovalCapability describes how interactive approvals are bridged for a driver or session.
class ApprovalCapability extends $pb.ProtobufEnum {
  static const ApprovalCapability APPROVAL_CAPABILITY_UNSPECIFIED =
      ApprovalCapability._(
          0, _omitEnumNames ? '' : 'APPROVAL_CAPABILITY_UNSPECIFIED');
  static const ApprovalCapability APPROVAL_CAPABILITY_NONE =
      ApprovalCapability._(1, _omitEnumNames ? '' : 'APPROVAL_CAPABILITY_NONE');
  static const ApprovalCapability APPROVAL_CAPABILITY_NATIVE_RPC =
      ApprovalCapability._(
          2, _omitEnumNames ? '' : 'APPROVAL_CAPABILITY_NATIVE_RPC');
  static const ApprovalCapability APPROVAL_CAPABILITY_HOOK =
      ApprovalCapability._(3, _omitEnumNames ? '' : 'APPROVAL_CAPABILITY_HOOK');
  static const ApprovalCapability APPROVAL_CAPABILITY_PTY_HEURISTIC =
      ApprovalCapability._(
          4, _omitEnumNames ? '' : 'APPROVAL_CAPABILITY_PTY_HEURISTIC');

  static const $core.List<ApprovalCapability> values = <ApprovalCapability>[
    APPROVAL_CAPABILITY_UNSPECIFIED,
    APPROVAL_CAPABILITY_NONE,
    APPROVAL_CAPABILITY_NATIVE_RPC,
    APPROVAL_CAPABILITY_HOOK,
    APPROVAL_CAPABILITY_PTY_HEURISTIC,
  ];

  static final $core.List<ApprovalCapability?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static ApprovalCapability? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ApprovalCapability._(super.value, super.name);
}

/// StreamingGranularity advertises the finest real-time event cadence a driver emits.
class StreamingGranularity extends $pb.ProtobufEnum {
  static const StreamingGranularity STREAMING_GRANULARITY_UNSPECIFIED =
      StreamingGranularity._(
          0, _omitEnumNames ? '' : 'STREAMING_GRANULARITY_UNSPECIFIED');
  static const StreamingGranularity STREAMING_GRANULARITY_TURN =
      StreamingGranularity._(
          1, _omitEnumNames ? '' : 'STREAMING_GRANULARITY_TURN');
  static const StreamingGranularity STREAMING_GRANULARITY_STEP =
      StreamingGranularity._(
          2, _omitEnumNames ? '' : 'STREAMING_GRANULARITY_STEP');
  static const StreamingGranularity STREAMING_GRANULARITY_BLOCK =
      StreamingGranularity._(
          3, _omitEnumNames ? '' : 'STREAMING_GRANULARITY_BLOCK');
  static const StreamingGranularity STREAMING_GRANULARITY_TOKEN =
      StreamingGranularity._(
          4, _omitEnumNames ? '' : 'STREAMING_GRANULARITY_TOKEN');

  static const $core.List<StreamingGranularity> values = <StreamingGranularity>[
    STREAMING_GRANULARITY_UNSPECIFIED,
    STREAMING_GRANULARITY_TURN,
    STREAMING_GRANULARITY_STEP,
    STREAMING_GRANULARITY_BLOCK,
    STREAMING_GRANULARITY_TOKEN,
  ];

  static final $core.List<StreamingGranularity?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static StreamingGranularity? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const StreamingGranularity._(super.value, super.name);
}

/// InterruptCapability describes how mid-turn cancellation is supported.
class InterruptCapability extends $pb.ProtobufEnum {
  static const InterruptCapability INTERRUPT_CAPABILITY_UNSPECIFIED =
      InterruptCapability._(
          0, _omitEnumNames ? '' : 'INTERRUPT_CAPABILITY_UNSPECIFIED');
  static const InterruptCapability INTERRUPT_CAPABILITY_NONE =
      InterruptCapability._(
          1, _omitEnumNames ? '' : 'INTERRUPT_CAPABILITY_NONE');
  static const InterruptCapability INTERRUPT_CAPABILITY_GRACEFUL_RPC =
      InterruptCapability._(
          2, _omitEnumNames ? '' : 'INTERRUPT_CAPABILITY_GRACEFUL_RPC');
  static const InterruptCapability INTERRUPT_CAPABILITY_SIGINT =
      InterruptCapability._(
          3, _omitEnumNames ? '' : 'INTERRUPT_CAPABILITY_SIGINT');

  static const $core.List<InterruptCapability> values = <InterruptCapability>[
    INTERRUPT_CAPABILITY_UNSPECIFIED,
    INTERRUPT_CAPABILITY_NONE,
    INTERRUPT_CAPABILITY_GRACEFUL_RPC,
    INTERRUPT_CAPABILITY_SIGINT,
  ];

  static final $core.List<InterruptCapability?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static InterruptCapability? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const InterruptCapability._(super.value, super.name);
}

/// RunKind classifies an independently tracked execution run bound to a session.
class RunKind extends $pb.ProtobufEnum {
  static const RunKind RUN_KIND_UNSPECIFIED =
      RunKind._(0, _omitEnumNames ? '' : 'RUN_KIND_UNSPECIFIED');

  /// External turn initiated directly in an attached desktop GUI.
  static const RunKind RUN_KIND_EXTERNAL_TURN =
      RunKind._(1, _omitEnumNames ? '' : 'RUN_KIND_EXTERNAL_TURN');
  static const RunKind RUN_KIND_SUBAGENT =
      RunKind._(2, _omitEnumNames ? '' : 'RUN_KIND_SUBAGENT');
  static const RunKind RUN_KIND_SWARM_MEMBER =
      RunKind._(3, _omitEnumNames ? '' : 'RUN_KIND_SWARM_MEMBER');
  static const RunKind RUN_KIND_BACKGROUND_TASK =
      RunKind._(4, _omitEnumNames ? '' : 'RUN_KIND_BACKGROUND_TASK');
  static const RunKind RUN_KIND_BRANCH =
      RunKind._(5, _omitEnumNames ? '' : 'RUN_KIND_BRANCH');

  static const $core.List<RunKind> values = <RunKind>[
    RUN_KIND_UNSPECIFIED,
    RUN_KIND_EXTERNAL_TURN,
    RUN_KIND_SUBAGENT,
    RUN_KIND_SWARM_MEMBER,
    RUN_KIND_BACKGROUND_TASK,
    RUN_KIND_BRANCH,
  ];

  static final $core.List<RunKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static RunKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const RunKind._(super.value, super.name);
}

/// RunState tracks the lease-managed lifecycle of one RunInfo record.
class RunState extends $pb.ProtobufEnum {
  static const RunState RUN_STATE_UNSPECIFIED =
      RunState._(0, _omitEnumNames ? '' : 'RUN_STATE_UNSPECIFIED');
  static const RunState RUN_STATE_OPEN =
      RunState._(1, _omitEnumNames ? '' : 'RUN_STATE_OPEN');
  static const RunState RUN_STATE_CLOSED =
      RunState._(2, _omitEnumNames ? '' : 'RUN_STATE_CLOSED');
  static const RunState RUN_STATE_FAILED =
      RunState._(3, _omitEnumNames ? '' : 'RUN_STATE_FAILED');
  static const RunState RUN_STATE_STALE =
      RunState._(4, _omitEnumNames ? '' : 'RUN_STATE_STALE');

  static const $core.List<RunState> values = <RunState>[
    RUN_STATE_UNSPECIFIED,
    RUN_STATE_OPEN,
    RUN_STATE_CLOSED,
    RUN_STATE_FAILED,
    RUN_STATE_STALE,
  ];

  static final $core.List<RunState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static RunState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const RunState._(super.value, super.name);
}

/// SwitchAccountMode controls whether an in-session account switch waits for the
/// current turn boundary or interrupts the active turn immediately.
class SwitchAccountMode extends $pb.ProtobufEnum {
  static const SwitchAccountMode SWITCH_ACCOUNT_MODE_UNSPECIFIED =
      SwitchAccountMode._(
          0, _omitEnumNames ? '' : 'SWITCH_ACCOUNT_MODE_UNSPECIFIED');
  static const SwitchAccountMode SWITCH_ACCOUNT_MODE_AFTER_CURRENT =
      SwitchAccountMode._(
          1, _omitEnumNames ? '' : 'SWITCH_ACCOUNT_MODE_AFTER_CURRENT');
  static const SwitchAccountMode SWITCH_ACCOUNT_MODE_INTERRUPT =
      SwitchAccountMode._(
          2, _omitEnumNames ? '' : 'SWITCH_ACCOUNT_MODE_INTERRUPT');

  static const $core.List<SwitchAccountMode> values = <SwitchAccountMode>[
    SWITCH_ACCOUNT_MODE_UNSPECIFIED,
    SWITCH_ACCOUNT_MODE_AFTER_CURRENT,
    SWITCH_ACCOUNT_MODE_INTERRUPT,
  ];

  static final $core.List<SwitchAccountMode?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static SwitchAccountMode? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SwitchAccountMode._(super.value, super.name);
}

class InputCapability extends $pb.ProtobufEnum {
  static const InputCapability INPUT_CAPABILITY_UNSPECIFIED = InputCapability._(
      0, _omitEnumNames ? '' : 'INPUT_CAPABILITY_UNSPECIFIED');
  static const InputCapability INPUT_CAPABILITY_NONE =
      InputCapability._(1, _omitEnumNames ? '' : 'INPUT_CAPABILITY_NONE');
  static const InputCapability INPUT_CAPABILITY_OBSERVE_ONLY =
      InputCapability._(
          2, _omitEnumNames ? '' : 'INPUT_CAPABILITY_OBSERVE_ONLY');
  static const InputCapability INPUT_CAPABILITY_NATIVE_RPC =
      InputCapability._(3, _omitEnumNames ? '' : 'INPUT_CAPABILITY_NATIVE_RPC');

  static const $core.List<InputCapability> values = <InputCapability>[
    INPUT_CAPABILITY_UNSPECIFIED,
    INPUT_CAPABILITY_NONE,
    INPUT_CAPABILITY_OBSERVE_ONLY,
    INPUT_CAPABILITY_NATIVE_RPC,
  ];

  static final $core.List<InputCapability?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static InputCapability? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const InputCapability._(super.value, super.name);
}

class InputReplyMode extends $pb.ProtobufEnum {
  static const InputReplyMode INPUT_REPLY_MODE_UNSPECIFIED =
      InputReplyMode._(0, _omitEnumNames ? '' : 'INPUT_REPLY_MODE_UNSPECIFIED');
  static const InputReplyMode INPUT_REPLY_MODE_DESKTOP_ONLY = InputReplyMode._(
      1, _omitEnumNames ? '' : 'INPUT_REPLY_MODE_DESKTOP_ONLY');
  static const InputReplyMode INPUT_REPLY_MODE_TEXT =
      InputReplyMode._(2, _omitEnumNames ? '' : 'INPUT_REPLY_MODE_TEXT');

  static const $core.List<InputReplyMode> values = <InputReplyMode>[
    INPUT_REPLY_MODE_UNSPECIFIED,
    INPUT_REPLY_MODE_DESKTOP_ONLY,
    INPUT_REPLY_MODE_TEXT,
  ];

  static final $core.List<InputReplyMode?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static InputReplyMode? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const InputReplyMode._(super.value, super.name);
}

/// AutomationKind distinguishes scheduled one-shot/recurring automations from long-lived daemons.
class AutomationKind extends $pb.ProtobufEnum {
  static const AutomationKind AUTOMATION_KIND_UNSPECIFIED =
      AutomationKind._(0, _omitEnumNames ? '' : 'AUTOMATION_KIND_UNSPECIFIED');
  static const AutomationKind AUTOMATION_KIND_SCHEDULE =
      AutomationKind._(1, _omitEnumNames ? '' : 'AUTOMATION_KIND_SCHEDULE');
  static const AutomationKind AUTOMATION_KIND_DAEMON =
      AutomationKind._(2, _omitEnumNames ? '' : 'AUTOMATION_KIND_DAEMON');

  static const $core.List<AutomationKind> values = <AutomationKind>[
    AUTOMATION_KIND_UNSPECIFIED,
    AUTOMATION_KIND_SCHEDULE,
    AUTOMATION_KIND_DAEMON,
  ];

  static final $core.List<AutomationKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static AutomationKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const AutomationKind._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
