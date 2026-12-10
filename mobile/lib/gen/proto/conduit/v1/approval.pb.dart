// This is a generated file - do not edit.
//
// Generated from conduit/v1/approval.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;

import 'approval.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'approval.pbenum.dart';

/// Approval is an authoritative, CAS-versioned entity guarded by the gateway state machine.
class Approval extends $pb.GeneratedMessage {
  factory Approval({
    $core.String? approvalId,
    $core.String? sessionId,
    $fixnum.Int64? requestSeq,
    $core.String? turnId,
    $core.String? toolCallId,
    $core.String? toolName,
    ApprovalKind? kind,
    RiskLevel? riskLevel,
    $core.String? title,
    $core.String? summary,
    $core.String? commandLine,
    $core.String? filePath,
    $core.String? detailJson,
    $core.Iterable<ApprovalAction>? allowedActions,
    ApprovalState? state,
    $fixnum.Int64? version,
    $fixnum.Int64? createdAtMs,
    $fixnum.Int64? expiresAtMs,
    $fixnum.Int64? resolvedAtMs,
    $core.String? resolvedBy,
    $core.String? resolutionReason,
    $core.String? overwriteArgsJson,
    $core.String? pushCipherBlobB64,
  }) {
    final result = Approval._();
    if (approvalId != null) result.approvalId = approvalId;
    if (sessionId != null) result.sessionId = sessionId;
    if (requestSeq != null) result.requestSeq = requestSeq;
    if (turnId != null) result.turnId = turnId;
    if (toolCallId != null) result.toolCallId = toolCallId;
    if (toolName != null) result.toolName = toolName;
    if (kind != null) result.kind = kind;
    if (riskLevel != null) result.riskLevel = riskLevel;
    if (title != null) result.title = title;
    if (summary != null) result.summary = summary;
    if (commandLine != null) result.commandLine = commandLine;
    if (filePath != null) result.filePath = filePath;
    if (detailJson != null) result.detailJson = detailJson;
    if (allowedActions != null) result.allowedActions.addAll(allowedActions);
    if (state != null) result.state = state;
    if (version != null) result.version = version;
    if (createdAtMs != null) result.createdAtMs = createdAtMs;
    if (expiresAtMs != null) result.expiresAtMs = expiresAtMs;
    if (resolvedAtMs != null) result.resolvedAtMs = resolvedAtMs;
    if (resolvedBy != null) result.resolvedBy = resolvedBy;
    if (resolutionReason != null) result.resolutionReason = resolutionReason;
    if (overwriteArgsJson != null) result.overwriteArgsJson = overwriteArgsJson;
    if (pushCipherBlobB64 != null) result.pushCipherBlobB64 = pushCipherBlobB64;
    return result;
  }

  Approval._();

  factory Approval.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Approval()..mergeFromBuffer(data, registry);
  factory Approval.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Approval()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Approval',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: Approval.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'approvalId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..a<$fixnum.Int64>(
        3, _omitFieldNames ? '' : 'requestSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOS(4, _omitFieldNames ? '' : 'turnId')
    ..aOS(5, _omitFieldNames ? '' : 'toolCallId')
    ..aOS(6, _omitFieldNames ? '' : 'toolName')
    ..aE<ApprovalKind>(7, _omitFieldNames ? '' : 'kind',
        enumValues: ApprovalKind.values)
    ..aE<RiskLevel>(8, _omitFieldNames ? '' : 'riskLevel',
        enumValues: RiskLevel.values)
    ..aOS(9, _omitFieldNames ? '' : 'title')
    ..aOS(10, _omitFieldNames ? '' : 'summary')
    ..aOS(11, _omitFieldNames ? '' : 'commandLine')
    ..aOS(12, _omitFieldNames ? '' : 'filePath')
    ..aOS(13, _omitFieldNames ? '' : 'detailJson')
    ..pc<ApprovalAction>(
        14, _omitFieldNames ? '' : 'allowedActions', $pb.PbFieldType.KE,
        valueOf: ApprovalAction.valueOf,
        enumValues: ApprovalAction.values,
        defaultEnumValue: ApprovalAction.APPROVAL_ACTION_UNSPECIFIED)
    ..aE<ApprovalState>(15, _omitFieldNames ? '' : 'state',
        enumValues: ApprovalState.values)
    ..a<$fixnum.Int64>(
        16, _omitFieldNames ? '' : 'version', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aInt64(17, _omitFieldNames ? '' : 'createdAtMs')
    ..aInt64(18, _omitFieldNames ? '' : 'expiresAtMs')
    ..aInt64(19, _omitFieldNames ? '' : 'resolvedAtMs')
    ..aOS(20, _omitFieldNames ? '' : 'resolvedBy')
    ..aOS(21, _omitFieldNames ? '' : 'resolutionReason')
    ..aOS(22, _omitFieldNames ? '' : 'overwriteArgsJson')
    ..aOS(23, _omitFieldNames ? '' : 'pushCipherBlobB64')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Approval clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Approval copyWith(void Function(Approval) updates) =>
      super.copyWith((message) => updates(message as Approval)) as Approval;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Approval() / Approval.new instead')
  static Approval create() => Approval._();
  static $pb.GeneratedMessage $_createMessage() => Approval._();
  @$core.override
  Approval createEmptyInstance() => Approval._();
  @$core.pragma('dart2js:noInline')
  static Approval getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Approval>(Approval.$_createMessage);
  static Approval? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get approvalId => $_getSZ(0);
  @$pb.TagNumber(1)
  set approvalId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasApprovalId() => $_has(0);
  @$pb.TagNumber(1)
  void clearApprovalId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionId() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get requestSeq => $_getI64(2);
  @$pb.TagNumber(3)
  set requestSeq($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRequestSeq() => $_has(2);
  @$pb.TagNumber(3)
  void clearRequestSeq() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get turnId => $_getSZ(3);
  @$pb.TagNumber(4)
  set turnId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTurnId() => $_has(3);
  @$pb.TagNumber(4)
  void clearTurnId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get toolCallId => $_getSZ(4);
  @$pb.TagNumber(5)
  set toolCallId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasToolCallId() => $_has(4);
  @$pb.TagNumber(5)
  void clearToolCallId() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get toolName => $_getSZ(5);
  @$pb.TagNumber(6)
  set toolName($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasToolName() => $_has(5);
  @$pb.TagNumber(6)
  void clearToolName() => $_clearField(6);

  @$pb.TagNumber(7)
  ApprovalKind get kind => $_getN(6);
  @$pb.TagNumber(7)
  set kind(ApprovalKind value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasKind() => $_has(6);
  @$pb.TagNumber(7)
  void clearKind() => $_clearField(7);

  @$pb.TagNumber(8)
  RiskLevel get riskLevel => $_getN(7);
  @$pb.TagNumber(8)
  set riskLevel(RiskLevel value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasRiskLevel() => $_has(7);
  @$pb.TagNumber(8)
  void clearRiskLevel() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get title => $_getSZ(8);
  @$pb.TagNumber(9)
  set title($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasTitle() => $_has(8);
  @$pb.TagNumber(9)
  void clearTitle() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get summary => $_getSZ(9);
  @$pb.TagNumber(10)
  set summary($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasSummary() => $_has(9);
  @$pb.TagNumber(10)
  void clearSummary() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.String get commandLine => $_getSZ(10);
  @$pb.TagNumber(11)
  set commandLine($core.String value) => $_setString(10, value);
  @$pb.TagNumber(11)
  $core.bool hasCommandLine() => $_has(10);
  @$pb.TagNumber(11)
  void clearCommandLine() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.String get filePath => $_getSZ(11);
  @$pb.TagNumber(12)
  set filePath($core.String value) => $_setString(11, value);
  @$pb.TagNumber(12)
  $core.bool hasFilePath() => $_has(11);
  @$pb.TagNumber(12)
  void clearFilePath() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.String get detailJson => $_getSZ(12);
  @$pb.TagNumber(13)
  set detailJson($core.String value) => $_setString(12, value);
  @$pb.TagNumber(13)
  $core.bool hasDetailJson() => $_has(12);
  @$pb.TagNumber(13)
  void clearDetailJson() => $_clearField(13);

  @$pb.TagNumber(14)
  $pb.PbList<ApprovalAction> get allowedActions => $_getList(13);

  @$pb.TagNumber(15)
  ApprovalState get state => $_getN(14);
  @$pb.TagNumber(15)
  set state(ApprovalState value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasState() => $_has(14);
  @$pb.TagNumber(15)
  void clearState() => $_clearField(15);

  @$pb.TagNumber(16)
  $fixnum.Int64 get version => $_getI64(15);
  @$pb.TagNumber(16)
  set version($fixnum.Int64 value) => $_setInt64(15, value);
  @$pb.TagNumber(16)
  $core.bool hasVersion() => $_has(15);
  @$pb.TagNumber(16)
  void clearVersion() => $_clearField(16);

  @$pb.TagNumber(17)
  $fixnum.Int64 get createdAtMs => $_getI64(16);
  @$pb.TagNumber(17)
  set createdAtMs($fixnum.Int64 value) => $_setInt64(16, value);
  @$pb.TagNumber(17)
  $core.bool hasCreatedAtMs() => $_has(16);
  @$pb.TagNumber(17)
  void clearCreatedAtMs() => $_clearField(17);

  @$pb.TagNumber(18)
  $fixnum.Int64 get expiresAtMs => $_getI64(17);
  @$pb.TagNumber(18)
  set expiresAtMs($fixnum.Int64 value) => $_setInt64(17, value);
  @$pb.TagNumber(18)
  $core.bool hasExpiresAtMs() => $_has(17);
  @$pb.TagNumber(18)
  void clearExpiresAtMs() => $_clearField(18);

  @$pb.TagNumber(19)
  $fixnum.Int64 get resolvedAtMs => $_getI64(18);
  @$pb.TagNumber(19)
  set resolvedAtMs($fixnum.Int64 value) => $_setInt64(18, value);
  @$pb.TagNumber(19)
  $core.bool hasResolvedAtMs() => $_has(18);
  @$pb.TagNumber(19)
  void clearResolvedAtMs() => $_clearField(19);

  @$pb.TagNumber(20)
  $core.String get resolvedBy => $_getSZ(19);
  @$pb.TagNumber(20)
  set resolvedBy($core.String value) => $_setString(19, value);
  @$pb.TagNumber(20)
  $core.bool hasResolvedBy() => $_has(19);
  @$pb.TagNumber(20)
  void clearResolvedBy() => $_clearField(20);

  @$pb.TagNumber(21)
  $core.String get resolutionReason => $_getSZ(20);
  @$pb.TagNumber(21)
  set resolutionReason($core.String value) => $_setString(20, value);
  @$pb.TagNumber(21)
  $core.bool hasResolutionReason() => $_has(20);
  @$pb.TagNumber(21)
  void clearResolutionReason() => $_clearField(21);

  @$pb.TagNumber(22)
  $core.String get overwriteArgsJson => $_getSZ(21);
  @$pb.TagNumber(22)
  set overwriteArgsJson($core.String value) => $_setString(21, value);
  @$pb.TagNumber(22)
  $core.bool hasOverwriteArgsJson() => $_has(21);
  @$pb.TagNumber(22)
  void clearOverwriteArgsJson() => $_clearField(22);

  @$pb.TagNumber(23)
  $core.String get pushCipherBlobB64 => $_getSZ(22);
  @$pb.TagNumber(23)
  set pushCipherBlobB64($core.String value) => $_setString(22, value);
  @$pb.TagNumber(23)
  $core.bool hasPushCipherBlobB64() => $_has(22);
  @$pb.TagNumber(23)
  void clearPushCipherBlobB64() => $_clearField(23);
}

/// ApprovalDecision carries a client's idempotent decision attempt for a pending Approval.
class ApprovalDecision extends $pb.GeneratedMessage {
  factory ApprovalDecision({
    $core.String? approvalId,
    $core.String? sessionId,
    ApprovalAction? action,
    $fixnum.Int64? expectedVersion,
    $core.String? reason,
    $core.String? overwriteArgsJson,
    $core.Iterable<$core.String>? permissionOverrides,
  }) {
    final result = ApprovalDecision._();
    if (approvalId != null) result.approvalId = approvalId;
    if (sessionId != null) result.sessionId = sessionId;
    if (action != null) result.action = action;
    if (expectedVersion != null) result.expectedVersion = expectedVersion;
    if (reason != null) result.reason = reason;
    if (overwriteArgsJson != null) result.overwriteArgsJson = overwriteArgsJson;
    if (permissionOverrides != null)
      result.permissionOverrides.addAll(permissionOverrides);
    return result;
  }

  ApprovalDecision._();

  factory ApprovalDecision.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApprovalDecision()..mergeFromBuffer(data, registry);
  factory ApprovalDecision.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApprovalDecision()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ApprovalDecision',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: ApprovalDecision.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'approvalId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aE<ApprovalAction>(3, _omitFieldNames ? '' : 'action',
        enumValues: ApprovalAction.values)
    ..a<$fixnum.Int64>(
        4, _omitFieldNames ? '' : 'expectedVersion', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOS(5, _omitFieldNames ? '' : 'reason')
    ..aOS(6, _omitFieldNames ? '' : 'overwriteArgsJson')
    ..pPS(7, _omitFieldNames ? '' : 'permissionOverrides')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApprovalDecision clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApprovalDecision copyWith(void Function(ApprovalDecision) updates) =>
      super.copyWith((message) => updates(message as ApprovalDecision))
          as ApprovalDecision;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ApprovalDecision() / ApprovalDecision.new instead')
  static ApprovalDecision create() => ApprovalDecision._();
  static $pb.GeneratedMessage $_createMessage() => ApprovalDecision._();
  @$core.override
  ApprovalDecision createEmptyInstance() => ApprovalDecision._();
  @$core.pragma('dart2js:noInline')
  static ApprovalDecision getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ApprovalDecision>(
          ApprovalDecision.$_createMessage);
  static ApprovalDecision? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get approvalId => $_getSZ(0);
  @$pb.TagNumber(1)
  set approvalId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasApprovalId() => $_has(0);
  @$pb.TagNumber(1)
  void clearApprovalId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionId() => $_clearField(2);

  @$pb.TagNumber(3)
  ApprovalAction get action => $_getN(2);
  @$pb.TagNumber(3)
  set action(ApprovalAction value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasAction() => $_has(2);
  @$pb.TagNumber(3)
  void clearAction() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get expectedVersion => $_getI64(3);
  @$pb.TagNumber(4)
  set expectedVersion($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasExpectedVersion() => $_has(3);
  @$pb.TagNumber(4)
  void clearExpectedVersion() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get reason => $_getSZ(4);
  @$pb.TagNumber(5)
  set reason($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasReason() => $_has(4);
  @$pb.TagNumber(5)
  void clearReason() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get overwriteArgsJson => $_getSZ(5);
  @$pb.TagNumber(6)
  set overwriteArgsJson($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasOverwriteArgsJson() => $_has(5);
  @$pb.TagNumber(6)
  void clearOverwriteArgsJson() => $_clearField(6);

  @$pb.TagNumber(7)
  $pb.PbList<$core.String> get permissionOverrides => $_getList(6);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
