// This is a generated file - do not edit.
//
// Generated from conduit/v2/session.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// SessionStatus represents the normalized execution lifecycle state of an agent session.
class SessionStatus extends $pb.ProtobufEnum {
  static const SessionStatus SESSION_STATUS_UNSPECIFIED =
      SessionStatus._(0, _omitEnumNames ? '' : 'SESSION_STATUS_UNSPECIFIED');
  static const SessionStatus SESSION_STATUS_IDLE =
      SessionStatus._(1, _omitEnumNames ? '' : 'SESSION_STATUS_IDLE');
  static const SessionStatus SESSION_STATUS_RUNNING =
      SessionStatus._(2, _omitEnumNames ? '' : 'SESSION_STATUS_RUNNING');
  static const SessionStatus SESSION_STATUS_WAITING_APPROVAL = SessionStatus._(
      3, _omitEnumNames ? '' : 'SESSION_STATUS_WAITING_APPROVAL');
  static const SessionStatus SESSION_STATUS_WAITING_INPUT =
      SessionStatus._(4, _omitEnumNames ? '' : 'SESSION_STATUS_WAITING_INPUT');
  static const SessionStatus SESSION_STATUS_PAUSED =
      SessionStatus._(5, _omitEnumNames ? '' : 'SESSION_STATUS_PAUSED');
  static const SessionStatus SESSION_STATUS_COMPLETED =
      SessionStatus._(6, _omitEnumNames ? '' : 'SESSION_STATUS_COMPLETED');
  static const SessionStatus SESSION_STATUS_ERROR =
      SessionStatus._(7, _omitEnumNames ? '' : 'SESSION_STATUS_ERROR');
  static const SessionStatus SESSION_STATUS_CANCELLED =
      SessionStatus._(8, _omitEnumNames ? '' : 'SESSION_STATUS_CANCELLED');

  static const $core.List<SessionStatus> values = <SessionStatus>[
    SESSION_STATUS_UNSPECIFIED,
    SESSION_STATUS_IDLE,
    SESSION_STATUS_RUNNING,
    SESSION_STATUS_WAITING_APPROVAL,
    SESSION_STATUS_WAITING_INPUT,
    SESSION_STATUS_PAUSED,
    SESSION_STATUS_COMPLETED,
    SESSION_STATUS_ERROR,
    SESSION_STATUS_CANCELLED,
  ];

  static final $core.List<SessionStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 8);
  static SessionStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SessionStatus._(super.value, super.name);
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

/// SessionKind classifies the structural role of a session for grouping and navigation.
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

/// ApprovalCapability describes how interactive approvals are bridged for an agent or session.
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

/// StreamingGranularity advertises the finest real-time event cadence an adapter emits.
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

/// EndpointKind identifies the network transport class for reaching a paired gateway host.
class EndpointKind extends $pb.ProtobufEnum {
  static const EndpointKind ENDPOINT_KIND_UNSPECIFIED =
      EndpointKind._(0, _omitEnumNames ? '' : 'ENDPOINT_KIND_UNSPECIFIED');
  static const EndpointKind ENDPOINT_KIND_LOOPBACK =
      EndpointKind._(1, _omitEnumNames ? '' : 'ENDPOINT_KIND_LOOPBACK');
  static const EndpointKind ENDPOINT_KIND_LAN =
      EndpointKind._(2, _omitEnumNames ? '' : 'ENDPOINT_KIND_LAN');
  static const EndpointKind ENDPOINT_KIND_TAILSCALE =
      EndpointKind._(3, _omitEnumNames ? '' : 'ENDPOINT_KIND_TAILSCALE');
  static const EndpointKind ENDPOINT_KIND_RELAY =
      EndpointKind._(4, _omitEnumNames ? '' : 'ENDPOINT_KIND_RELAY');

  static const $core.List<EndpointKind> values = <EndpointKind>[
    ENDPOINT_KIND_UNSPECIFIED,
    ENDPOINT_KIND_LOOPBACK,
    ENDPOINT_KIND_LAN,
    ENDPOINT_KIND_TAILSCALE,
    ENDPOINT_KIND_RELAY,
  ];

  static final $core.List<EndpointKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static EndpointKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const EndpointKind._(super.value, super.name);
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
