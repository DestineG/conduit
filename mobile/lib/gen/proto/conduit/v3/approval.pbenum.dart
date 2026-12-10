// This is a generated file - do not edit.
//
// Generated from conduit/v3/approval.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// ApprovalKind categorizes the side effect requiring human confirmation.
class ApprovalKind extends $pb.ProtobufEnum {
  static const ApprovalKind APPROVAL_KIND_UNSPECIFIED =
      ApprovalKind._(0, _omitEnumNames ? '' : 'APPROVAL_KIND_UNSPECIFIED');
  static const ApprovalKind APPROVAL_KIND_SHELL_EXEC =
      ApprovalKind._(1, _omitEnumNames ? '' : 'APPROVAL_KIND_SHELL_EXEC');
  static const ApprovalKind APPROVAL_KIND_FILE_WRITE =
      ApprovalKind._(2, _omitEnumNames ? '' : 'APPROVAL_KIND_FILE_WRITE');
  static const ApprovalKind APPROVAL_KIND_NETWORK =
      ApprovalKind._(3, _omitEnumNames ? '' : 'APPROVAL_KIND_NETWORK');
  static const ApprovalKind APPROVAL_KIND_MCP_TOOL =
      ApprovalKind._(4, _omitEnumNames ? '' : 'APPROVAL_KIND_MCP_TOOL');
  static const ApprovalKind APPROVAL_KIND_PLAN_REVIEW =
      ApprovalKind._(5, _omitEnumNames ? '' : 'APPROVAL_KIND_PLAN_REVIEW');
  static const ApprovalKind APPROVAL_KIND_USER_QUESTION =
      ApprovalKind._(6, _omitEnumNames ? '' : 'APPROVAL_KIND_USER_QUESTION');
  static const ApprovalKind APPROVAL_KIND_GENERIC_TOOL =
      ApprovalKind._(7, _omitEnumNames ? '' : 'APPROVAL_KIND_GENERIC_TOOL');

  static const $core.List<ApprovalKind> values = <ApprovalKind>[
    APPROVAL_KIND_UNSPECIFIED,
    APPROVAL_KIND_SHELL_EXEC,
    APPROVAL_KIND_FILE_WRITE,
    APPROVAL_KIND_NETWORK,
    APPROVAL_KIND_MCP_TOOL,
    APPROVAL_KIND_PLAN_REVIEW,
    APPROVAL_KIND_USER_QUESTION,
    APPROVAL_KIND_GENERIC_TOOL,
  ];

  static final $core.List<ApprovalKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 7);
  static ApprovalKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ApprovalKind._(super.value, super.name);
}

/// RiskLevel communicates the gateway's assessed blast radius for quick client triage.
class RiskLevel extends $pb.ProtobufEnum {
  static const RiskLevel RISK_LEVEL_UNSPECIFIED =
      RiskLevel._(0, _omitEnumNames ? '' : 'RISK_LEVEL_UNSPECIFIED');
  static const RiskLevel RISK_LEVEL_LOW =
      RiskLevel._(1, _omitEnumNames ? '' : 'RISK_LEVEL_LOW');
  static const RiskLevel RISK_LEVEL_MEDIUM =
      RiskLevel._(2, _omitEnumNames ? '' : 'RISK_LEVEL_MEDIUM');
  static const RiskLevel RISK_LEVEL_HIGH =
      RiskLevel._(3, _omitEnumNames ? '' : 'RISK_LEVEL_HIGH');
  static const RiskLevel RISK_LEVEL_CRITICAL =
      RiskLevel._(4, _omitEnumNames ? '' : 'RISK_LEVEL_CRITICAL');

  static const $core.List<RiskLevel> values = <RiskLevel>[
    RISK_LEVEL_UNSPECIFIED,
    RISK_LEVEL_LOW,
    RISK_LEVEL_MEDIUM,
    RISK_LEVEL_HIGH,
    RISK_LEVEL_CRITICAL,
  ];

  static final $core.List<RiskLevel?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static RiskLevel? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const RiskLevel._(super.value, super.name);
}

/// ApprovalAction enumerates decisions a user may take on a pending approval.
class ApprovalAction extends $pb.ProtobufEnum {
  static const ApprovalAction APPROVAL_ACTION_UNSPECIFIED =
      ApprovalAction._(0, _omitEnumNames ? '' : 'APPROVAL_ACTION_UNSPECIFIED');
  static const ApprovalAction APPROVAL_ACTION_APPROVE_ONCE =
      ApprovalAction._(1, _omitEnumNames ? '' : 'APPROVAL_ACTION_APPROVE_ONCE');
  static const ApprovalAction APPROVAL_ACTION_APPROVE_SESSION =
      ApprovalAction._(
          2, _omitEnumNames ? '' : 'APPROVAL_ACTION_APPROVE_SESSION');
  static const ApprovalAction APPROVAL_ACTION_REJECT =
      ApprovalAction._(3, _omitEnumNames ? '' : 'APPROVAL_ACTION_REJECT');
  static const ApprovalAction APPROVAL_ACTION_EDIT_AND_APPROVE =
      ApprovalAction._(
          4, _omitEnumNames ? '' : 'APPROVAL_ACTION_EDIT_AND_APPROVE');
  static const ApprovalAction APPROVAL_ACTION_DEFER_TO_DESKTOP =
      ApprovalAction._(
          5, _omitEnumNames ? '' : 'APPROVAL_ACTION_DEFER_TO_DESKTOP');

  static const $core.List<ApprovalAction> values = <ApprovalAction>[
    APPROVAL_ACTION_UNSPECIFIED,
    APPROVAL_ACTION_APPROVE_ONCE,
    APPROVAL_ACTION_APPROVE_SESSION,
    APPROVAL_ACTION_REJECT,
    APPROVAL_ACTION_EDIT_AND_APPROVE,
    APPROVAL_ACTION_DEFER_TO_DESKTOP,
  ];

  static final $core.List<ApprovalAction?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static ApprovalAction? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ApprovalAction._(super.value, super.name);
}

/// ApprovalState models the strict finite-state machine for an approval entity.
/// Transitions are valid ONLY from APPROVAL_STATE_PENDING to a terminal state.
class ApprovalState extends $pb.ProtobufEnum {
  static const ApprovalState APPROVAL_STATE_UNSPECIFIED =
      ApprovalState._(0, _omitEnumNames ? '' : 'APPROVAL_STATE_UNSPECIFIED');
  static const ApprovalState APPROVAL_STATE_PENDING =
      ApprovalState._(1, _omitEnumNames ? '' : 'APPROVAL_STATE_PENDING');
  static const ApprovalState APPROVAL_STATE_APPROVED =
      ApprovalState._(2, _omitEnumNames ? '' : 'APPROVAL_STATE_APPROVED');
  static const ApprovalState APPROVAL_STATE_REJECTED =
      ApprovalState._(3, _omitEnumNames ? '' : 'APPROVAL_STATE_REJECTED');
  static const ApprovalState APPROVAL_STATE_MODIFIED =
      ApprovalState._(4, _omitEnumNames ? '' : 'APPROVAL_STATE_MODIFIED');
  static const ApprovalState APPROVAL_STATE_TIMED_OUT =
      ApprovalState._(5, _omitEnumNames ? '' : 'APPROVAL_STATE_TIMED_OUT');
  static const ApprovalState APPROVAL_STATE_CANCELLED =
      ApprovalState._(6, _omitEnumNames ? '' : 'APPROVAL_STATE_CANCELLED');
  static const ApprovalState APPROVAL_STATE_DEFERRED_TO_DESKTOP =
      ApprovalState._(
          7, _omitEnumNames ? '' : 'APPROVAL_STATE_DEFERRED_TO_DESKTOP');
  static const ApprovalState APPROVAL_STATE_EXPIRED =
      ApprovalState._(8, _omitEnumNames ? '' : 'APPROVAL_STATE_EXPIRED');

  static const $core.List<ApprovalState> values = <ApprovalState>[
    APPROVAL_STATE_UNSPECIFIED,
    APPROVAL_STATE_PENDING,
    APPROVAL_STATE_APPROVED,
    APPROVAL_STATE_REJECTED,
    APPROVAL_STATE_MODIFIED,
    APPROVAL_STATE_TIMED_OUT,
    APPROVAL_STATE_CANCELLED,
    APPROVAL_STATE_DEFERRED_TO_DESKTOP,
    APPROVAL_STATE_EXPIRED,
  ];

  static final $core.List<ApprovalState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 8);
  static ApprovalState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ApprovalState._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
