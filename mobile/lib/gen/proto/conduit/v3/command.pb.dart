// This is a generated file - do not edit.
//
// Generated from conduit/v3/command.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;

import '../wire/v1/wire.pb.dart' as $5;
import 'account.pb.dart' as $4;
import 'approval.pb.dart' as $3;
import 'command.pbenum.dart';
import 'control.pb.dart' as $0;
import 'event.pb.dart' as $1;
import 'session.pb.dart' as $2;

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'command.pbenum.dart';

/// NewSessionTarget creates a new managed session atomically as part of SubmitInput.
class NewSessionTarget extends $pb.GeneratedMessage {
  factory NewSessionTarget({
    $core.String? agentId,
    $core.String? workspaceId,
    $core.String? workspaceRoot,
    $core.String? accountId,
    $core.String? title,
    $0.SessionConfig? initialConfig,
  }) {
    final result = NewSessionTarget._();
    if (agentId != null) result.agentId = agentId;
    if (workspaceId != null) result.workspaceId = workspaceId;
    if (workspaceRoot != null) result.workspaceRoot = workspaceRoot;
    if (accountId != null) result.accountId = accountId;
    if (title != null) result.title = title;
    if (initialConfig != null) result.initialConfig = initialConfig;
    return result;
  }

  NewSessionTarget._();

  factory NewSessionTarget.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      NewSessionTarget()..mergeFromBuffer(data, registry);
  factory NewSessionTarget.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      NewSessionTarget()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'NewSessionTarget',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: NewSessionTarget.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'agentId')
    ..aOS(2, _omitFieldNames ? '' : 'workspaceId')
    ..aOS(3, _omitFieldNames ? '' : 'workspaceRoot')
    ..aOS(4, _omitFieldNames ? '' : 'accountId')
    ..aOS(5, _omitFieldNames ? '' : 'title')
    ..aOM<$0.SessionConfig>(6, _omitFieldNames ? '' : 'initialConfig',
        subBuilder: $0.SessionConfig.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  NewSessionTarget clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  NewSessionTarget copyWith(void Function(NewSessionTarget) updates) =>
      super.copyWith((message) => updates(message as NewSessionTarget))
          as NewSessionTarget;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use NewSessionTarget() / NewSessionTarget.new instead')
  static NewSessionTarget create() => NewSessionTarget._();
  static $pb.GeneratedMessage $_createMessage() => NewSessionTarget._();
  @$core.override
  NewSessionTarget createEmptyInstance() => NewSessionTarget._();
  @$core.pragma('dart2js:noInline')
  static NewSessionTarget getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<NewSessionTarget>(
          NewSessionTarget.$_createMessage);
  static NewSessionTarget? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get agentId => $_getSZ(0);
  @$pb.TagNumber(1)
  set agentId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAgentId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAgentId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get workspaceId => $_getSZ(1);
  @$pb.TagNumber(2)
  set workspaceId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasWorkspaceId() => $_has(1);
  @$pb.TagNumber(2)
  void clearWorkspaceId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get workspaceRoot => $_getSZ(2);
  @$pb.TagNumber(3)
  set workspaceRoot($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasWorkspaceRoot() => $_has(2);
  @$pb.TagNumber(3)
  void clearWorkspaceRoot() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get accountId => $_getSZ(3);
  @$pb.TagNumber(4)
  set accountId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAccountId() => $_has(3);
  @$pb.TagNumber(4)
  void clearAccountId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get title => $_getSZ(4);
  @$pb.TagNumber(5)
  set title($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasTitle() => $_has(4);
  @$pb.TagNumber(5)
  void clearTitle() => $_clearField(5);

  @$pb.TagNumber(6)
  $0.SessionConfig get initialConfig => $_getN(5);
  @$pb.TagNumber(6)
  set initialConfig($0.SessionConfig value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasInitialConfig() => $_has(5);
  @$pb.TagNumber(6)
  void clearInitialConfig() => $_clearField(6);
  @$pb.TagNumber(6)
  $0.SessionConfig ensureInitialConfig() => $_ensure(5);
}

enum SubmitInputRequest_Target { sessionId, newSession, notSet }

/// SubmitInputRequest is the single idempotent write intent for sending, queueing, steering,
/// or creating a new session with an initial prompt.
class SubmitInputRequest extends $pb.GeneratedMessage {
  factory SubmitInputRequest({
    $core.String? sessionId,
    NewSessionTarget? newSession,
    $core.String? text,
    $core.Iterable<$core.String>? blobIds,
    SubmitInputMode? mode,
    $fixnum.Int64? baseDraftRev,
    $core.bool? clearDraft,
  }) {
    final result = SubmitInputRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (newSession != null) result.newSession = newSession;
    if (text != null) result.text = text;
    if (blobIds != null) result.blobIds.addAll(blobIds);
    if (mode != null) result.mode = mode;
    if (baseDraftRev != null) result.baseDraftRev = baseDraftRev;
    if (clearDraft != null) result.clearDraft = clearDraft;
    return result;
  }

  SubmitInputRequest._();

  factory SubmitInputRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubmitInputRequest()..mergeFromBuffer(data, registry);
  factory SubmitInputRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubmitInputRequest()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, SubmitInputRequest_Target>
      _SubmitInputRequest_TargetByTag = {
    1: SubmitInputRequest_Target.sessionId,
    2: SubmitInputRequest_Target.newSession,
    0: SubmitInputRequest_Target.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SubmitInputRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SubmitInputRequest.$_createMessage)
    ..oo(0, [1, 2])
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOM<NewSessionTarget>(2, _omitFieldNames ? '' : 'newSession',
        subBuilder: NewSessionTarget.$_createMessage)
    ..aOS(3, _omitFieldNames ? '' : 'text')
    ..pPS(4, _omitFieldNames ? '' : 'blobIds')
    ..aE<SubmitInputMode>(5, _omitFieldNames ? '' : 'mode',
        enumValues: SubmitInputMode.values)
    ..a<$fixnum.Int64>(
        6, _omitFieldNames ? '' : 'baseDraftRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOB(7, _omitFieldNames ? '' : 'clearDraft')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubmitInputRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubmitInputRequest copyWith(void Function(SubmitInputRequest) updates) =>
      super.copyWith((message) => updates(message as SubmitInputRequest))
          as SubmitInputRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SubmitInputRequest() / SubmitInputRequest.new instead')
  static SubmitInputRequest create() => SubmitInputRequest._();
  static $pb.GeneratedMessage $_createMessage() => SubmitInputRequest._();
  @$core.override
  SubmitInputRequest createEmptyInstance() => SubmitInputRequest._();
  @$core.pragma('dart2js:noInline')
  static SubmitInputRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SubmitInputRequest>(
          SubmitInputRequest.$_createMessage);
  static SubmitInputRequest? _defaultInstance;

  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  SubmitInputRequest_Target whichTarget() =>
      _SubmitInputRequest_TargetByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  void clearTarget() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  NewSessionTarget get newSession => $_getN(1);
  @$pb.TagNumber(2)
  set newSession(NewSessionTarget value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasNewSession() => $_has(1);
  @$pb.TagNumber(2)
  void clearNewSession() => $_clearField(2);
  @$pb.TagNumber(2)
  NewSessionTarget ensureNewSession() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.String get text => $_getSZ(2);
  @$pb.TagNumber(3)
  set text($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasText() => $_has(2);
  @$pb.TagNumber(3)
  void clearText() => $_clearField(3);

  @$pb.TagNumber(4)
  $pb.PbList<$core.String> get blobIds => $_getList(3);

  @$pb.TagNumber(5)
  SubmitInputMode get mode => $_getN(4);
  @$pb.TagNumber(5)
  set mode(SubmitInputMode value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasMode() => $_has(4);
  @$pb.TagNumber(5)
  void clearMode() => $_clearField(5);

  /// Clears the gateway SessionDraft atomically iff clear_draft == true &&
  /// (base_draft_rev == 0 || base_draft_rev == current_draft.rev). On rev mismatch,
  /// preserves the newer draft and returns it in SubmitInputResponse.draft.
  @$pb.TagNumber(6)
  $fixnum.Int64 get baseDraftRev => $_getI64(5);
  @$pb.TagNumber(6)
  set baseDraftRev($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasBaseDraftRev() => $_has(5);
  @$pb.TagNumber(6)
  void clearBaseDraftRev() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.bool get clearDraft => $_getBF(6);
  @$pb.TagNumber(7)
  set clearDraft($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasClearDraft() => $_has(6);
  @$pb.TagNumber(7)
  void clearClearDraft() => $_clearField(7);
}

/// SubmitInputResponse returns immediately after actor persistence (<20ms loopback) while driver
/// execution runs asynchronously via the effect runner.
class SubmitInputResponse extends $pb.GeneratedMessage {
  factory SubmitInputResponse({
    SubmitDisposition? disposition,
    $core.String? sessionId,
    $core.String? turnId,
    $core.String? queueItemId,
    $core.int? queuePosition,
    $fixnum.Int64? appliedRev,
    $1.QueueState? queue,
    $1.SessionDraft? draft,
    $core.bool? downgraded,
  }) {
    final result = SubmitInputResponse._();
    if (disposition != null) result.disposition = disposition;
    if (sessionId != null) result.sessionId = sessionId;
    if (turnId != null) result.turnId = turnId;
    if (queueItemId != null) result.queueItemId = queueItemId;
    if (queuePosition != null) result.queuePosition = queuePosition;
    if (appliedRev != null) result.appliedRev = appliedRev;
    if (queue != null) result.queue = queue;
    if (draft != null) result.draft = draft;
    if (downgraded != null) result.downgraded = downgraded;
    return result;
  }

  SubmitInputResponse._();

  factory SubmitInputResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubmitInputResponse()..mergeFromBuffer(data, registry);
  factory SubmitInputResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubmitInputResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SubmitInputResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SubmitInputResponse.$_createMessage)
    ..aE<SubmitDisposition>(1, _omitFieldNames ? '' : 'disposition',
        enumValues: SubmitDisposition.values)
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aOS(3, _omitFieldNames ? '' : 'turnId')
    ..aOS(4, _omitFieldNames ? '' : 'queueItemId')
    ..aI(5, _omitFieldNames ? '' : 'queuePosition')
    ..a<$fixnum.Int64>(
        6, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOM<$1.QueueState>(7, _omitFieldNames ? '' : 'queue',
        subBuilder: $1.QueueState.$_createMessage)
    ..aOM<$1.SessionDraft>(8, _omitFieldNames ? '' : 'draft',
        subBuilder: $1.SessionDraft.$_createMessage)
    ..aOB(9, _omitFieldNames ? '' : 'downgraded')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubmitInputResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubmitInputResponse copyWith(void Function(SubmitInputResponse) updates) =>
      super.copyWith((message) => updates(message as SubmitInputResponse))
          as SubmitInputResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use SubmitInputResponse() / SubmitInputResponse.new instead')
  static SubmitInputResponse create() => SubmitInputResponse._();
  static $pb.GeneratedMessage $_createMessage() => SubmitInputResponse._();
  @$core.override
  SubmitInputResponse createEmptyInstance() => SubmitInputResponse._();
  @$core.pragma('dart2js:noInline')
  static SubmitInputResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SubmitInputResponse>(
          SubmitInputResponse.$_createMessage);
  static SubmitInputResponse? _defaultInstance;

  @$pb.TagNumber(1)
  SubmitDisposition get disposition => $_getN(0);
  @$pb.TagNumber(1)
  set disposition(SubmitDisposition value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDisposition() => $_has(0);
  @$pb.TagNumber(1)
  void clearDisposition() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get turnId => $_getSZ(2);
  @$pb.TagNumber(3)
  set turnId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTurnId() => $_has(2);
  @$pb.TagNumber(3)
  void clearTurnId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get queueItemId => $_getSZ(3);
  @$pb.TagNumber(4)
  set queueItemId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasQueueItemId() => $_has(3);
  @$pb.TagNumber(4)
  void clearQueueItemId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.int get queuePosition => $_getIZ(4);
  @$pb.TagNumber(5)
  set queuePosition($core.int value) => $_setSignedInt32(4, value);
  @$pb.TagNumber(5)
  $core.bool hasQueuePosition() => $_has(4);
  @$pb.TagNumber(5)
  void clearQueuePosition() => $_clearField(5);

  @$pb.TagNumber(6)
  $fixnum.Int64 get appliedRev => $_getI64(5);
  @$pb.TagNumber(6)
  set appliedRev($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasAppliedRev() => $_has(5);
  @$pb.TagNumber(6)
  void clearAppliedRev() => $_clearField(6);

  @$pb.TagNumber(7)
  $1.QueueState get queue => $_getN(6);
  @$pb.TagNumber(7)
  set queue($1.QueueState value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasQueue() => $_has(6);
  @$pb.TagNumber(7)
  void clearQueue() => $_clearField(7);
  @$pb.TagNumber(7)
  $1.QueueState ensureQueue() => $_ensure(6);

  @$pb.TagNumber(8)
  $1.SessionDraft get draft => $_getN(7);
  @$pb.TagNumber(8)
  set draft($1.SessionDraft value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasDraft() => $_has(7);
  @$pb.TagNumber(8)
  void clearDraft() => $_clearField(8);
  @$pb.TagNumber(8)
  $1.SessionDraft ensureDraft() => $_ensure(7);

  @$pb.TagNumber(9)
  $core.bool get downgraded => $_getBF(8);
  @$pb.TagNumber(9)
  set downgraded($core.bool value) => $_setBool(8, value);
  @$pb.TagNumber(9)
  $core.bool hasDowngraded() => $_has(8);
  @$pb.TagNumber(9)
  void clearDowngraded() => $_clearField(9);
}

/// PutDraftRequest syncs the cross-device composer draft (800ms client debounce, non-destructive CAS).
class PutDraftRequest extends $pb.GeneratedMessage {
  factory PutDraftRequest({
    $core.String? sessionId,
    $fixnum.Int64? baseRev,
    $core.String? text,
    $core.Iterable<$core.String>? attachmentBlobIds,
  }) {
    final result = PutDraftRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (baseRev != null) result.baseRev = baseRev;
    if (text != null) result.text = text;
    if (attachmentBlobIds != null)
      result.attachmentBlobIds.addAll(attachmentBlobIds);
    return result;
  }

  PutDraftRequest._();

  factory PutDraftRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PutDraftRequest()..mergeFromBuffer(data, registry);
  factory PutDraftRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PutDraftRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PutDraftRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: PutDraftRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..a<$fixnum.Int64>(2, _omitFieldNames ? '' : 'baseRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOS(3, _omitFieldNames ? '' : 'text')
    ..pPS(4, _omitFieldNames ? '' : 'attachmentBlobIds')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PutDraftRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PutDraftRequest copyWith(void Function(PutDraftRequest) updates) =>
      super.copyWith((message) => updates(message as PutDraftRequest))
          as PutDraftRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use PutDraftRequest() / PutDraftRequest.new instead')
  static PutDraftRequest create() => PutDraftRequest._();
  static $pb.GeneratedMessage $_createMessage() => PutDraftRequest._();
  @$core.override
  PutDraftRequest createEmptyInstance() => PutDraftRequest._();
  @$core.pragma('dart2js:noInline')
  static PutDraftRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<PutDraftRequest>(
          PutDraftRequest.$_createMessage);
  static PutDraftRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get baseRev => $_getI64(1);
  @$pb.TagNumber(2)
  set baseRev($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasBaseRev() => $_has(1);
  @$pb.TagNumber(2)
  void clearBaseRev() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get text => $_getSZ(2);
  @$pb.TagNumber(3)
  set text($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasText() => $_has(2);
  @$pb.TagNumber(3)
  void clearText() => $_clearField(3);

  @$pb.TagNumber(4)
  $pb.PbList<$core.String> get attachmentBlobIds => $_getList(3);
}

/// PutDraftResponse returns the authoritative stored draft and whether a non-destructive merge occurred.
class PutDraftResponse extends $pb.GeneratedMessage {
  factory PutDraftResponse({
    $1.SessionDraft? draft,
    $core.bool? merged,
  }) {
    final result = PutDraftResponse._();
    if (draft != null) result.draft = draft;
    if (merged != null) result.merged = merged;
    return result;
  }

  PutDraftResponse._();

  factory PutDraftResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PutDraftResponse()..mergeFromBuffer(data, registry);
  factory PutDraftResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PutDraftResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PutDraftResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: PutDraftResponse.$_createMessage)
    ..aOM<$1.SessionDraft>(1, _omitFieldNames ? '' : 'draft',
        subBuilder: $1.SessionDraft.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'merged')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PutDraftResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PutDraftResponse copyWith(void Function(PutDraftResponse) updates) =>
      super.copyWith((message) => updates(message as PutDraftResponse))
          as PutDraftResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use PutDraftResponse() / PutDraftResponse.new instead')
  static PutDraftResponse create() => PutDraftResponse._();
  static $pb.GeneratedMessage $_createMessage() => PutDraftResponse._();
  @$core.override
  PutDraftResponse createEmptyInstance() => PutDraftResponse._();
  @$core.pragma('dart2js:noInline')
  static PutDraftResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<PutDraftResponse>(
          PutDraftResponse.$_createMessage);
  static PutDraftResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $1.SessionDraft get draft => $_getN(0);
  @$pb.TagNumber(1)
  set draft($1.SessionDraft value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDraft() => $_has(0);
  @$pb.TagNumber(1)
  void clearDraft() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.SessionDraft ensureDraft() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.bool get merged => $_getBF(1);
  @$pb.TagNumber(2)
  set merged($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasMerged() => $_has(1);
  @$pb.TagNumber(2)
  void clearMerged() => $_clearField(2);
}

/// EditQueueItemRequest updates one queued turn's text, attachments, or PINNED/INHERIT config mode.
class EditQueueItemRequest extends $pb.GeneratedMessage {
  factory EditQueueItemRequest({
    $core.String? sessionId,
    $core.String? itemId,
    $fixnum.Int64? expectedQueueVersion,
    $core.String? text,
    $core.Iterable<$core.String>? attachmentBlobIds,
    $1.QueueConfigMode? configMode,
    $0.SessionConfig? configSnapshot,
    $core.String? pinnedAccountId,
  }) {
    final result = EditQueueItemRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (itemId != null) result.itemId = itemId;
    if (expectedQueueVersion != null)
      result.expectedQueueVersion = expectedQueueVersion;
    if (text != null) result.text = text;
    if (attachmentBlobIds != null)
      result.attachmentBlobIds.addAll(attachmentBlobIds);
    if (configMode != null) result.configMode = configMode;
    if (configSnapshot != null) result.configSnapshot = configSnapshot;
    if (pinnedAccountId != null) result.pinnedAccountId = pinnedAccountId;
    return result;
  }

  EditQueueItemRequest._();

  factory EditQueueItemRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      EditQueueItemRequest()..mergeFromBuffer(data, registry);
  factory EditQueueItemRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      EditQueueItemRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'EditQueueItemRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: EditQueueItemRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'itemId')
    ..a<$fixnum.Int64>(
        3, _omitFieldNames ? '' : 'expectedQueueVersion', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOS(4, _omitFieldNames ? '' : 'text')
    ..pPS(5, _omitFieldNames ? '' : 'attachmentBlobIds')
    ..aE<$1.QueueConfigMode>(6, _omitFieldNames ? '' : 'configMode',
        enumValues: $1.QueueConfigMode.values)
    ..aOM<$0.SessionConfig>(7, _omitFieldNames ? '' : 'configSnapshot',
        subBuilder: $0.SessionConfig.$_createMessage)
    ..aOS(8, _omitFieldNames ? '' : 'pinnedAccountId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EditQueueItemRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EditQueueItemRequest copyWith(void Function(EditQueueItemRequest) updates) =>
      super.copyWith((message) => updates(message as EditQueueItemRequest))
          as EditQueueItemRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use EditQueueItemRequest() / EditQueueItemRequest.new instead')
  static EditQueueItemRequest create() => EditQueueItemRequest._();
  static $pb.GeneratedMessage $_createMessage() => EditQueueItemRequest._();
  @$core.override
  EditQueueItemRequest createEmptyInstance() => EditQueueItemRequest._();
  @$core.pragma('dart2js:noInline')
  static EditQueueItemRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<EditQueueItemRequest>(
          EditQueueItemRequest.$_createMessage);
  static EditQueueItemRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get itemId => $_getSZ(1);
  @$pb.TagNumber(2)
  set itemId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasItemId() => $_has(1);
  @$pb.TagNumber(2)
  void clearItemId() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get expectedQueueVersion => $_getI64(2);
  @$pb.TagNumber(3)
  set expectedQueueVersion($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasExpectedQueueVersion() => $_has(2);
  @$pb.TagNumber(3)
  void clearExpectedQueueVersion() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get text => $_getSZ(3);
  @$pb.TagNumber(4)
  set text($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasText() => $_has(3);
  @$pb.TagNumber(4)
  void clearText() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<$core.String> get attachmentBlobIds => $_getList(4);

  @$pb.TagNumber(6)
  $1.QueueConfigMode get configMode => $_getN(5);
  @$pb.TagNumber(6)
  set configMode($1.QueueConfigMode value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasConfigMode() => $_has(5);
  @$pb.TagNumber(6)
  void clearConfigMode() => $_clearField(6);

  @$pb.TagNumber(7)
  $0.SessionConfig get configSnapshot => $_getN(6);
  @$pb.TagNumber(7)
  set configSnapshot($0.SessionConfig value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasConfigSnapshot() => $_has(6);
  @$pb.TagNumber(7)
  void clearConfigSnapshot() => $_clearField(7);
  @$pb.TagNumber(7)
  $0.SessionConfig ensureConfigSnapshot() => $_ensure(6);

  @$pb.TagNumber(8)
  $core.String get pinnedAccountId => $_getSZ(7);
  @$pb.TagNumber(8)
  set pinnedAccountId($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasPinnedAccountId() => $_has(7);
  @$pb.TagNumber(8)
  void clearPinnedAccountId() => $_clearField(8);
}

/// EditQueueItemResponse returns the updated authoritative QueueState.
class EditQueueItemResponse extends $pb.GeneratedMessage {
  factory EditQueueItemResponse({
    $1.QueueState? queue,
    $fixnum.Int64? appliedRev,
  }) {
    final result = EditQueueItemResponse._();
    if (queue != null) result.queue = queue;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  EditQueueItemResponse._();

  factory EditQueueItemResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      EditQueueItemResponse()..mergeFromBuffer(data, registry);
  factory EditQueueItemResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      EditQueueItemResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'EditQueueItemResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: EditQueueItemResponse.$_createMessage)
    ..aOM<$1.QueueState>(1, _omitFieldNames ? '' : 'queue',
        subBuilder: $1.QueueState.$_createMessage)
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EditQueueItemResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EditQueueItemResponse copyWith(
          void Function(EditQueueItemResponse) updates) =>
      super.copyWith((message) => updates(message as EditQueueItemResponse))
          as EditQueueItemResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use EditQueueItemResponse() / EditQueueItemResponse.new instead')
  static EditQueueItemResponse create() => EditQueueItemResponse._();
  static $pb.GeneratedMessage $_createMessage() => EditQueueItemResponse._();
  @$core.override
  EditQueueItemResponse createEmptyInstance() => EditQueueItemResponse._();
  @$core.pragma('dart2js:noInline')
  static EditQueueItemResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<EditQueueItemResponse>(
          EditQueueItemResponse.$_createMessage);
  static EditQueueItemResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $1.QueueState get queue => $_getN(0);
  @$pb.TagNumber(1)
  set queue($1.QueueState value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasQueue() => $_has(0);
  @$pb.TagNumber(1)
  void clearQueue() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.QueueState ensureQueue() => $_ensure(0);

  @$pb.TagNumber(2)
  $fixnum.Int64 get appliedRev => $_getI64(1);
  @$pb.TagNumber(2)
  set appliedRev($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAppliedRev() => $_has(1);
  @$pb.TagNumber(2)
  void clearAppliedRev() => $_clearField(2);
}

/// MoveQueueItemRequest reorders one queued turn to a new 0-based target index with CAS protection.
class MoveQueueItemRequest extends $pb.GeneratedMessage {
  factory MoveQueueItemRequest({
    $core.String? sessionId,
    $core.String? itemId,
    $core.int? targetIndex,
    $fixnum.Int64? expectedQueueVersion,
  }) {
    final result = MoveQueueItemRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (itemId != null) result.itemId = itemId;
    if (targetIndex != null) result.targetIndex = targetIndex;
    if (expectedQueueVersion != null)
      result.expectedQueueVersion = expectedQueueVersion;
    return result;
  }

  MoveQueueItemRequest._();

  factory MoveQueueItemRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MoveQueueItemRequest()..mergeFromBuffer(data, registry);
  factory MoveQueueItemRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MoveQueueItemRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MoveQueueItemRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: MoveQueueItemRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'itemId')
    ..aI(3, _omitFieldNames ? '' : 'targetIndex')
    ..a<$fixnum.Int64>(
        4, _omitFieldNames ? '' : 'expectedQueueVersion', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MoveQueueItemRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MoveQueueItemRequest copyWith(void Function(MoveQueueItemRequest) updates) =>
      super.copyWith((message) => updates(message as MoveQueueItemRequest))
          as MoveQueueItemRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use MoveQueueItemRequest() / MoveQueueItemRequest.new instead')
  static MoveQueueItemRequest create() => MoveQueueItemRequest._();
  static $pb.GeneratedMessage $_createMessage() => MoveQueueItemRequest._();
  @$core.override
  MoveQueueItemRequest createEmptyInstance() => MoveQueueItemRequest._();
  @$core.pragma('dart2js:noInline')
  static MoveQueueItemRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<MoveQueueItemRequest>(
          MoveQueueItemRequest.$_createMessage);
  static MoveQueueItemRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get itemId => $_getSZ(1);
  @$pb.TagNumber(2)
  set itemId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasItemId() => $_has(1);
  @$pb.TagNumber(2)
  void clearItemId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get targetIndex => $_getIZ(2);
  @$pb.TagNumber(3)
  set targetIndex($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTargetIndex() => $_has(2);
  @$pb.TagNumber(3)
  void clearTargetIndex() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get expectedQueueVersion => $_getI64(3);
  @$pb.TagNumber(4)
  set expectedQueueVersion($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasExpectedQueueVersion() => $_has(3);
  @$pb.TagNumber(4)
  void clearExpectedQueueVersion() => $_clearField(4);
}

/// MoveQueueItemResponse returns the updated authoritative QueueState.
class MoveQueueItemResponse extends $pb.GeneratedMessage {
  factory MoveQueueItemResponse({
    $1.QueueState? queue,
    $fixnum.Int64? appliedRev,
  }) {
    final result = MoveQueueItemResponse._();
    if (queue != null) result.queue = queue;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  MoveQueueItemResponse._();

  factory MoveQueueItemResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MoveQueueItemResponse()..mergeFromBuffer(data, registry);
  factory MoveQueueItemResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MoveQueueItemResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MoveQueueItemResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: MoveQueueItemResponse.$_createMessage)
    ..aOM<$1.QueueState>(1, _omitFieldNames ? '' : 'queue',
        subBuilder: $1.QueueState.$_createMessage)
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MoveQueueItemResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MoveQueueItemResponse copyWith(
          void Function(MoveQueueItemResponse) updates) =>
      super.copyWith((message) => updates(message as MoveQueueItemResponse))
          as MoveQueueItemResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use MoveQueueItemResponse() / MoveQueueItemResponse.new instead')
  static MoveQueueItemResponse create() => MoveQueueItemResponse._();
  static $pb.GeneratedMessage $_createMessage() => MoveQueueItemResponse._();
  @$core.override
  MoveQueueItemResponse createEmptyInstance() => MoveQueueItemResponse._();
  @$core.pragma('dart2js:noInline')
  static MoveQueueItemResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<MoveQueueItemResponse>(
          MoveQueueItemResponse.$_createMessage);
  static MoveQueueItemResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $1.QueueState get queue => $_getN(0);
  @$pb.TagNumber(1)
  set queue($1.QueueState value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasQueue() => $_has(0);
  @$pb.TagNumber(1)
  void clearQueue() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.QueueState ensureQueue() => $_ensure(0);

  @$pb.TagNumber(2)
  $fixnum.Int64 get appliedRev => $_getI64(1);
  @$pb.TagNumber(2)
  set appliedRev($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAppliedRev() => $_has(1);
  @$pb.TagNumber(2)
  void clearAppliedRev() => $_clearField(2);
}

/// RemoveQueueItemRequest removes one queued turn by item_id.
class RemoveQueueItemRequest extends $pb.GeneratedMessage {
  factory RemoveQueueItemRequest({
    $core.String? sessionId,
    $core.String? itemId,
    $fixnum.Int64? expectedQueueVersion,
  }) {
    final result = RemoveQueueItemRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (itemId != null) result.itemId = itemId;
    if (expectedQueueVersion != null)
      result.expectedQueueVersion = expectedQueueVersion;
    return result;
  }

  RemoveQueueItemRequest._();

  factory RemoveQueueItemRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoveQueueItemRequest()..mergeFromBuffer(data, registry);
  factory RemoveQueueItemRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoveQueueItemRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoveQueueItemRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: RemoveQueueItemRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'itemId')
    ..a<$fixnum.Int64>(
        3, _omitFieldNames ? '' : 'expectedQueueVersion', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveQueueItemRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveQueueItemRequest copyWith(
          void Function(RemoveQueueItemRequest) updates) =>
      super.copyWith((message) => updates(message as RemoveQueueItemRequest))
          as RemoveQueueItemRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RemoveQueueItemRequest() / RemoveQueueItemRequest.new instead')
  static RemoveQueueItemRequest create() => RemoveQueueItemRequest._();
  static $pb.GeneratedMessage $_createMessage() => RemoveQueueItemRequest._();
  @$core.override
  RemoveQueueItemRequest createEmptyInstance() => RemoveQueueItemRequest._();
  @$core.pragma('dart2js:noInline')
  static RemoveQueueItemRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoveQueueItemRequest>(
          RemoveQueueItemRequest.$_createMessage);
  static RemoveQueueItemRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get itemId => $_getSZ(1);
  @$pb.TagNumber(2)
  set itemId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasItemId() => $_has(1);
  @$pb.TagNumber(2)
  void clearItemId() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get expectedQueueVersion => $_getI64(2);
  @$pb.TagNumber(3)
  set expectedQueueVersion($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasExpectedQueueVersion() => $_has(2);
  @$pb.TagNumber(3)
  void clearExpectedQueueVersion() => $_clearField(3);
}

/// RemoveQueueItemResponse returns the updated authoritative QueueState.
class RemoveQueueItemResponse extends $pb.GeneratedMessage {
  factory RemoveQueueItemResponse({
    $1.QueueState? queue,
    $fixnum.Int64? appliedRev,
  }) {
    final result = RemoveQueueItemResponse._();
    if (queue != null) result.queue = queue;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  RemoveQueueItemResponse._();

  factory RemoveQueueItemResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoveQueueItemResponse()..mergeFromBuffer(data, registry);
  factory RemoveQueueItemResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoveQueueItemResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoveQueueItemResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: RemoveQueueItemResponse.$_createMessage)
    ..aOM<$1.QueueState>(1, _omitFieldNames ? '' : 'queue',
        subBuilder: $1.QueueState.$_createMessage)
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveQueueItemResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveQueueItemResponse copyWith(
          void Function(RemoveQueueItemResponse) updates) =>
      super.copyWith((message) => updates(message as RemoveQueueItemResponse))
          as RemoveQueueItemResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RemoveQueueItemResponse() / RemoveQueueItemResponse.new instead')
  static RemoveQueueItemResponse create() => RemoveQueueItemResponse._();
  static $pb.GeneratedMessage $_createMessage() => RemoveQueueItemResponse._();
  @$core.override
  RemoveQueueItemResponse createEmptyInstance() => RemoveQueueItemResponse._();
  @$core.pragma('dart2js:noInline')
  static RemoveQueueItemResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoveQueueItemResponse>(
          RemoveQueueItemResponse.$_createMessage);
  static RemoveQueueItemResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $1.QueueState get queue => $_getN(0);
  @$pb.TagNumber(1)
  set queue($1.QueueState value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasQueue() => $_has(0);
  @$pb.TagNumber(1)
  void clearQueue() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.QueueState ensureQueue() => $_ensure(0);

  @$pb.TagNumber(2)
  $fixnum.Int64 get appliedRev => $_getI64(1);
  @$pb.TagNumber(2)
  set appliedRev($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAppliedRev() => $_has(1);
  @$pb.TagNumber(2)
  void clearAppliedRev() => $_clearField(2);
}

/// PullQueueItemToDraftRequest atomically deletes a queued turn and merges its text + attachments
/// into the gateway SessionDraft (appending non-destructively if the draft is non-empty).
class PullQueueItemToDraftRequest extends $pb.GeneratedMessage {
  factory PullQueueItemToDraftRequest({
    $core.String? sessionId,
    $core.String? itemId,
    $fixnum.Int64? baseDraftRev,
  }) {
    final result = PullQueueItemToDraftRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (itemId != null) result.itemId = itemId;
    if (baseDraftRev != null) result.baseDraftRev = baseDraftRev;
    return result;
  }

  PullQueueItemToDraftRequest._();

  factory PullQueueItemToDraftRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PullQueueItemToDraftRequest()..mergeFromBuffer(data, registry);
  factory PullQueueItemToDraftRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PullQueueItemToDraftRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PullQueueItemToDraftRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: PullQueueItemToDraftRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'itemId')
    ..a<$fixnum.Int64>(
        3, _omitFieldNames ? '' : 'baseDraftRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PullQueueItemToDraftRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PullQueueItemToDraftRequest copyWith(
          void Function(PullQueueItemToDraftRequest) updates) =>
      super.copyWith(
              (message) => updates(message as PullQueueItemToDraftRequest))
          as PullQueueItemToDraftRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PullQueueItemToDraftRequest() / PullQueueItemToDraftRequest.new instead')
  static PullQueueItemToDraftRequest create() =>
      PullQueueItemToDraftRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      PullQueueItemToDraftRequest._();
  @$core.override
  PullQueueItemToDraftRequest createEmptyInstance() =>
      PullQueueItemToDraftRequest._();
  @$core.pragma('dart2js:noInline')
  static PullQueueItemToDraftRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PullQueueItemToDraftRequest>(
          PullQueueItemToDraftRequest.$_createMessage);
  static PullQueueItemToDraftRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get itemId => $_getSZ(1);
  @$pb.TagNumber(2)
  set itemId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasItemId() => $_has(1);
  @$pb.TagNumber(2)
  void clearItemId() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get baseDraftRev => $_getI64(2);
  @$pb.TagNumber(3)
  set baseDraftRev($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasBaseDraftRev() => $_has(2);
  @$pb.TagNumber(3)
  void clearBaseDraftRev() => $_clearField(3);
}

/// PullQueueItemToDraftResponse returns both the updated QueueState and merged SessionDraft.
class PullQueueItemToDraftResponse extends $pb.GeneratedMessage {
  factory PullQueueItemToDraftResponse({
    $1.QueueState? queue,
    $1.SessionDraft? draft,
    $fixnum.Int64? appliedRev,
  }) {
    final result = PullQueueItemToDraftResponse._();
    if (queue != null) result.queue = queue;
    if (draft != null) result.draft = draft;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  PullQueueItemToDraftResponse._();

  factory PullQueueItemToDraftResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PullQueueItemToDraftResponse()..mergeFromBuffer(data, registry);
  factory PullQueueItemToDraftResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PullQueueItemToDraftResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PullQueueItemToDraftResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: PullQueueItemToDraftResponse.$_createMessage)
    ..aOM<$1.QueueState>(1, _omitFieldNames ? '' : 'queue',
        subBuilder: $1.QueueState.$_createMessage)
    ..aOM<$1.SessionDraft>(2, _omitFieldNames ? '' : 'draft',
        subBuilder: $1.SessionDraft.$_createMessage)
    ..a<$fixnum.Int64>(
        3, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PullQueueItemToDraftResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PullQueueItemToDraftResponse copyWith(
          void Function(PullQueueItemToDraftResponse) updates) =>
      super.copyWith(
              (message) => updates(message as PullQueueItemToDraftResponse))
          as PullQueueItemToDraftResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PullQueueItemToDraftResponse() / PullQueueItemToDraftResponse.new instead')
  static PullQueueItemToDraftResponse create() =>
      PullQueueItemToDraftResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      PullQueueItemToDraftResponse._();
  @$core.override
  PullQueueItemToDraftResponse createEmptyInstance() =>
      PullQueueItemToDraftResponse._();
  @$core.pragma('dart2js:noInline')
  static PullQueueItemToDraftResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PullQueueItemToDraftResponse>(
          PullQueueItemToDraftResponse.$_createMessage);
  static PullQueueItemToDraftResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $1.QueueState get queue => $_getN(0);
  @$pb.TagNumber(1)
  set queue($1.QueueState value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasQueue() => $_has(0);
  @$pb.TagNumber(1)
  void clearQueue() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.QueueState ensureQueue() => $_ensure(0);

  @$pb.TagNumber(2)
  $1.SessionDraft get draft => $_getN(1);
  @$pb.TagNumber(2)
  set draft($1.SessionDraft value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasDraft() => $_has(1);
  @$pb.TagNumber(2)
  void clearDraft() => $_clearField(2);
  @$pb.TagNumber(2)
  $1.SessionDraft ensureDraft() => $_ensure(1);

  @$pb.TagNumber(3)
  $fixnum.Int64 get appliedRev => $_getI64(2);
  @$pb.TagNumber(3)
  set appliedRev($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAppliedRev() => $_has(2);
  @$pb.TagNumber(3)
  void clearAppliedRev() => $_clearField(3);
}

/// FlushQueueItemRequest explicitly dispatches, steers, or atomically interrupt-and-dispatches a queued turn.
class FlushQueueItemRequest extends $pb.GeneratedMessage {
  factory FlushQueueItemRequest({
    $core.String? sessionId,
    $core.String? itemId,
    SubmitInputMode? mode,
  }) {
    final result = FlushQueueItemRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (itemId != null) result.itemId = itemId;
    if (mode != null) result.mode = mode;
    return result;
  }

  FlushQueueItemRequest._();

  factory FlushQueueItemRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FlushQueueItemRequest()..mergeFromBuffer(data, registry);
  factory FlushQueueItemRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FlushQueueItemRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FlushQueueItemRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: FlushQueueItemRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'itemId')
    ..aE<SubmitInputMode>(3, _omitFieldNames ? '' : 'mode',
        enumValues: SubmitInputMode.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FlushQueueItemRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FlushQueueItemRequest copyWith(
          void Function(FlushQueueItemRequest) updates) =>
      super.copyWith((message) => updates(message as FlushQueueItemRequest))
          as FlushQueueItemRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use FlushQueueItemRequest() / FlushQueueItemRequest.new instead')
  static FlushQueueItemRequest create() => FlushQueueItemRequest._();
  static $pb.GeneratedMessage $_createMessage() => FlushQueueItemRequest._();
  @$core.override
  FlushQueueItemRequest createEmptyInstance() => FlushQueueItemRequest._();
  @$core.pragma('dart2js:noInline')
  static FlushQueueItemRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<FlushQueueItemRequest>(
          FlushQueueItemRequest.$_createMessage);
  static FlushQueueItemRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get itemId => $_getSZ(1);
  @$pb.TagNumber(2)
  set itemId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasItemId() => $_has(1);
  @$pb.TagNumber(2)
  void clearItemId() => $_clearField(2);

  @$pb.TagNumber(3)
  SubmitInputMode get mode => $_getN(2);
  @$pb.TagNumber(3)
  set mode(SubmitInputMode value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasMode() => $_has(2);
  @$pb.TagNumber(3)
  void clearMode() => $_clearField(3);
}

/// FlushQueueItemResponse returns the authoritative outcome, turn_id (if dispatched/steered), and updated QueueState.
class FlushQueueItemResponse extends $pb.GeneratedMessage {
  factory FlushQueueItemResponse({
    $core.String? turnId,
    $1.QueueState? queue,
    $fixnum.Int64? appliedRev,
    SubmitDisposition? disposition,
  }) {
    final result = FlushQueueItemResponse._();
    if (turnId != null) result.turnId = turnId;
    if (queue != null) result.queue = queue;
    if (appliedRev != null) result.appliedRev = appliedRev;
    if (disposition != null) result.disposition = disposition;
    return result;
  }

  FlushQueueItemResponse._();

  factory FlushQueueItemResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FlushQueueItemResponse()..mergeFromBuffer(data, registry);
  factory FlushQueueItemResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FlushQueueItemResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FlushQueueItemResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: FlushQueueItemResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'turnId')
    ..aOM<$1.QueueState>(2, _omitFieldNames ? '' : 'queue',
        subBuilder: $1.QueueState.$_createMessage)
    ..a<$fixnum.Int64>(
        3, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aE<SubmitDisposition>(4, _omitFieldNames ? '' : 'disposition',
        enumValues: SubmitDisposition.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FlushQueueItemResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FlushQueueItemResponse copyWith(
          void Function(FlushQueueItemResponse) updates) =>
      super.copyWith((message) => updates(message as FlushQueueItemResponse))
          as FlushQueueItemResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use FlushQueueItemResponse() / FlushQueueItemResponse.new instead')
  static FlushQueueItemResponse create() => FlushQueueItemResponse._();
  static $pb.GeneratedMessage $_createMessage() => FlushQueueItemResponse._();
  @$core.override
  FlushQueueItemResponse createEmptyInstance() => FlushQueueItemResponse._();
  @$core.pragma('dart2js:noInline')
  static FlushQueueItemResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<FlushQueueItemResponse>(
          FlushQueueItemResponse.$_createMessage);
  static FlushQueueItemResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get turnId => $_getSZ(0);
  @$pb.TagNumber(1)
  set turnId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasTurnId() => $_has(0);
  @$pb.TagNumber(1)
  void clearTurnId() => $_clearField(1);

  @$pb.TagNumber(2)
  $1.QueueState get queue => $_getN(1);
  @$pb.TagNumber(2)
  set queue($1.QueueState value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasQueue() => $_has(1);
  @$pb.TagNumber(2)
  void clearQueue() => $_clearField(2);
  @$pb.TagNumber(2)
  $1.QueueState ensureQueue() => $_ensure(1);

  @$pb.TagNumber(3)
  $fixnum.Int64 get appliedRev => $_getI64(2);
  @$pb.TagNumber(3)
  set appliedRev($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAppliedRev() => $_has(2);
  @$pb.TagNumber(3)
  void clearAppliedRev() => $_clearField(3);

  @$pb.TagNumber(4)
  SubmitDisposition get disposition => $_getN(3);
  @$pb.TagNumber(4)
  set disposition(SubmitDisposition value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasDisposition() => $_has(3);
  @$pb.TagNumber(4)
  void clearDisposition() => $_clearField(4);
}

/// SetQueuePausedRequest pauses or resumes automatic queue draining for a session.
/// Resuming automatically clears the ERROR/QUEUE_PAUSED attention flags and triggers DequeuePredicate.
class SetQueuePausedRequest extends $pb.GeneratedMessage {
  factory SetQueuePausedRequest({
    $core.String? sessionId,
    $core.bool? paused,
    $core.String? reason,
  }) {
    final result = SetQueuePausedRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (paused != null) result.paused = paused;
    if (reason != null) result.reason = reason;
    return result;
  }

  SetQueuePausedRequest._();

  factory SetQueuePausedRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetQueuePausedRequest()..mergeFromBuffer(data, registry);
  factory SetQueuePausedRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetQueuePausedRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetQueuePausedRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SetQueuePausedRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOB(2, _omitFieldNames ? '' : 'paused')
    ..aOS(3, _omitFieldNames ? '' : 'reason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetQueuePausedRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetQueuePausedRequest copyWith(
          void Function(SetQueuePausedRequest) updates) =>
      super.copyWith((message) => updates(message as SetQueuePausedRequest))
          as SetQueuePausedRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetQueuePausedRequest() / SetQueuePausedRequest.new instead')
  static SetQueuePausedRequest create() => SetQueuePausedRequest._();
  static $pb.GeneratedMessage $_createMessage() => SetQueuePausedRequest._();
  @$core.override
  SetQueuePausedRequest createEmptyInstance() => SetQueuePausedRequest._();
  @$core.pragma('dart2js:noInline')
  static SetQueuePausedRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetQueuePausedRequest>(
          SetQueuePausedRequest.$_createMessage);
  static SetQueuePausedRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get paused => $_getBF(1);
  @$pb.TagNumber(2)
  set paused($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPaused() => $_has(1);
  @$pb.TagNumber(2)
  void clearPaused() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get reason => $_getSZ(2);
  @$pb.TagNumber(3)
  set reason($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasReason() => $_has(2);
  @$pb.TagNumber(3)
  void clearReason() => $_clearField(3);
}

/// SetQueuePausedResponse returns the updated authoritative QueueState.
class SetQueuePausedResponse extends $pb.GeneratedMessage {
  factory SetQueuePausedResponse({
    $1.QueueState? queue,
    $fixnum.Int64? appliedRev,
  }) {
    final result = SetQueuePausedResponse._();
    if (queue != null) result.queue = queue;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  SetQueuePausedResponse._();

  factory SetQueuePausedResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetQueuePausedResponse()..mergeFromBuffer(data, registry);
  factory SetQueuePausedResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetQueuePausedResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetQueuePausedResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SetQueuePausedResponse.$_createMessage)
    ..aOM<$1.QueueState>(1, _omitFieldNames ? '' : 'queue',
        subBuilder: $1.QueueState.$_createMessage)
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetQueuePausedResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetQueuePausedResponse copyWith(
          void Function(SetQueuePausedResponse) updates) =>
      super.copyWith((message) => updates(message as SetQueuePausedResponse))
          as SetQueuePausedResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetQueuePausedResponse() / SetQueuePausedResponse.new instead')
  static SetQueuePausedResponse create() => SetQueuePausedResponse._();
  static $pb.GeneratedMessage $_createMessage() => SetQueuePausedResponse._();
  @$core.override
  SetQueuePausedResponse createEmptyInstance() => SetQueuePausedResponse._();
  @$core.pragma('dart2js:noInline')
  static SetQueuePausedResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetQueuePausedResponse>(
          SetQueuePausedResponse.$_createMessage);
  static SetQueuePausedResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $1.QueueState get queue => $_getN(0);
  @$pb.TagNumber(1)
  set queue($1.QueueState value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasQueue() => $_has(0);
  @$pb.TagNumber(1)
  void clearQueue() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.QueueState ensureQueue() => $_ensure(0);

  @$pb.TagNumber(2)
  $fixnum.Int64 get appliedRev => $_getI64(1);
  @$pb.TagNumber(2)
  set appliedRev($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAppliedRev() => $_has(1);
  @$pb.TagNumber(2)
  void clearAppliedRev() => $_clearField(2);
}

/// ResolveDispatchConfirmationRequest resolves a NEEDS_CONFIRM item after crash recovery.
class ResolveDispatchConfirmationRequest extends $pb.GeneratedMessage {
  factory ResolveDispatchConfirmationRequest({
    $core.String? sessionId,
    $core.String? itemId,
    DispatchConfirmAction? action,
  }) {
    final result = ResolveDispatchConfirmationRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (itemId != null) result.itemId = itemId;
    if (action != null) result.action = action;
    return result;
  }

  ResolveDispatchConfirmationRequest._();

  factory ResolveDispatchConfirmationRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ResolveDispatchConfirmationRequest()..mergeFromBuffer(data, registry);
  factory ResolveDispatchConfirmationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ResolveDispatchConfirmationRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ResolveDispatchConfirmationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ResolveDispatchConfirmationRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'itemId')
    ..aE<DispatchConfirmAction>(3, _omitFieldNames ? '' : 'action',
        enumValues: DispatchConfirmAction.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResolveDispatchConfirmationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResolveDispatchConfirmationRequest copyWith(
          void Function(ResolveDispatchConfirmationRequest) updates) =>
      super.copyWith((message) =>
              updates(message as ResolveDispatchConfirmationRequest))
          as ResolveDispatchConfirmationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ResolveDispatchConfirmationRequest() / ResolveDispatchConfirmationRequest.new instead')
  static ResolveDispatchConfirmationRequest create() =>
      ResolveDispatchConfirmationRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ResolveDispatchConfirmationRequest._();
  @$core.override
  ResolveDispatchConfirmationRequest createEmptyInstance() =>
      ResolveDispatchConfirmationRequest._();
  @$core.pragma('dart2js:noInline')
  static ResolveDispatchConfirmationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ResolveDispatchConfirmationRequest>(
          ResolveDispatchConfirmationRequest.$_createMessage);
  static ResolveDispatchConfirmationRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get itemId => $_getSZ(1);
  @$pb.TagNumber(2)
  set itemId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasItemId() => $_has(1);
  @$pb.TagNumber(2)
  void clearItemId() => $_clearField(2);

  @$pb.TagNumber(3)
  DispatchConfirmAction get action => $_getN(2);
  @$pb.TagNumber(3)
  set action(DispatchConfirmAction value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasAction() => $_has(2);
  @$pb.TagNumber(3)
  void clearAction() => $_clearField(3);
}

/// ResolveDispatchConfirmationResponse returns the updated QueueState after resend or discard.
class ResolveDispatchConfirmationResponse extends $pb.GeneratedMessage {
  factory ResolveDispatchConfirmationResponse({
    $1.QueueState? queue,
    $fixnum.Int64? appliedRev,
  }) {
    final result = ResolveDispatchConfirmationResponse._();
    if (queue != null) result.queue = queue;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  ResolveDispatchConfirmationResponse._();

  factory ResolveDispatchConfirmationResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ResolveDispatchConfirmationResponse()..mergeFromBuffer(data, registry);
  factory ResolveDispatchConfirmationResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ResolveDispatchConfirmationResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ResolveDispatchConfirmationResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ResolveDispatchConfirmationResponse.$_createMessage)
    ..aOM<$1.QueueState>(1, _omitFieldNames ? '' : 'queue',
        subBuilder: $1.QueueState.$_createMessage)
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResolveDispatchConfirmationResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResolveDispatchConfirmationResponse copyWith(
          void Function(ResolveDispatchConfirmationResponse) updates) =>
      super.copyWith((message) =>
              updates(message as ResolveDispatchConfirmationResponse))
          as ResolveDispatchConfirmationResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ResolveDispatchConfirmationResponse() / ResolveDispatchConfirmationResponse.new instead')
  static ResolveDispatchConfirmationResponse create() =>
      ResolveDispatchConfirmationResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ResolveDispatchConfirmationResponse._();
  @$core.override
  ResolveDispatchConfirmationResponse createEmptyInstance() =>
      ResolveDispatchConfirmationResponse._();
  @$core.pragma('dart2js:noInline')
  static ResolveDispatchConfirmationResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              ResolveDispatchConfirmationResponse>(
          ResolveDispatchConfirmationResponse.$_createMessage);
  static ResolveDispatchConfirmationResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $1.QueueState get queue => $_getN(0);
  @$pb.TagNumber(1)
  set queue($1.QueueState value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasQueue() => $_has(0);
  @$pb.TagNumber(1)
  void clearQueue() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.QueueState ensureQueue() => $_ensure(0);

  @$pb.TagNumber(2)
  $fixnum.Int64 get appliedRev => $_getI64(1);
  @$pb.TagNumber(2)
  set appliedRev($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAppliedRev() => $_has(1);
  @$pb.TagNumber(2)
  void clearAppliedRev() => $_clearField(2);
}

/// GetDirectorySnapshotRequest fetches a fresh full DirectorySnapshot on demand.
class GetDirectorySnapshotRequest extends $pb.GeneratedMessage {
  factory GetDirectorySnapshotRequest({
    $core.bool? includeArchived,
  }) {
    final result = GetDirectorySnapshotRequest._();
    if (includeArchived != null) result.includeArchived = includeArchived;
    return result;
  }

  GetDirectorySnapshotRequest._();

  factory GetDirectorySnapshotRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetDirectorySnapshotRequest()..mergeFromBuffer(data, registry);
  factory GetDirectorySnapshotRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetDirectorySnapshotRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetDirectorySnapshotRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: GetDirectorySnapshotRequest.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'includeArchived')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetDirectorySnapshotRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetDirectorySnapshotRequest copyWith(
          void Function(GetDirectorySnapshotRequest) updates) =>
      super.copyWith(
              (message) => updates(message as GetDirectorySnapshotRequest))
          as GetDirectorySnapshotRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetDirectorySnapshotRequest() / GetDirectorySnapshotRequest.new instead')
  static GetDirectorySnapshotRequest create() =>
      GetDirectorySnapshotRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetDirectorySnapshotRequest._();
  @$core.override
  GetDirectorySnapshotRequest createEmptyInstance() =>
      GetDirectorySnapshotRequest._();
  @$core.pragma('dart2js:noInline')
  static GetDirectorySnapshotRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetDirectorySnapshotRequest>(
          GetDirectorySnapshotRequest.$_createMessage);
  static GetDirectorySnapshotRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get includeArchived => $_getBF(0);
  @$pb.TagNumber(1)
  set includeArchived($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasIncludeArchived() => $_has(0);
  @$pb.TagNumber(1)
  void clearIncludeArchived() => $_clearField(1);
}

/// GetDirectorySnapshotResponse returns the complete current DirectorySnapshot.
class GetDirectorySnapshotResponse extends $pb.GeneratedMessage {
  factory GetDirectorySnapshotResponse({
    $1.DirectorySnapshot? snapshot,
  }) {
    final result = GetDirectorySnapshotResponse._();
    if (snapshot != null) result.snapshot = snapshot;
    return result;
  }

  GetDirectorySnapshotResponse._();

  factory GetDirectorySnapshotResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetDirectorySnapshotResponse()..mergeFromBuffer(data, registry);
  factory GetDirectorySnapshotResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetDirectorySnapshotResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetDirectorySnapshotResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: GetDirectorySnapshotResponse.$_createMessage)
    ..aOM<$1.DirectorySnapshot>(1, _omitFieldNames ? '' : 'snapshot',
        subBuilder: $1.DirectorySnapshot.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetDirectorySnapshotResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetDirectorySnapshotResponse copyWith(
          void Function(GetDirectorySnapshotResponse) updates) =>
      super.copyWith(
              (message) => updates(message as GetDirectorySnapshotResponse))
          as GetDirectorySnapshotResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetDirectorySnapshotResponse() / GetDirectorySnapshotResponse.new instead')
  static GetDirectorySnapshotResponse create() =>
      GetDirectorySnapshotResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetDirectorySnapshotResponse._();
  @$core.override
  GetDirectorySnapshotResponse createEmptyInstance() =>
      GetDirectorySnapshotResponse._();
  @$core.pragma('dart2js:noInline')
  static GetDirectorySnapshotResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetDirectorySnapshotResponse>(
          GetDirectorySnapshotResponse.$_createMessage);
  static GetDirectorySnapshotResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $1.DirectorySnapshot get snapshot => $_getN(0);
  @$pb.TagNumber(1)
  set snapshot($1.DirectorySnapshot value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSnapshot() => $_has(0);
  @$pb.TagNumber(1)
  void clearSnapshot() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.DirectorySnapshot ensureSnapshot() => $_ensure(0);
}

/// ListWorkspacesRequest lists all normalized cross-agent workspaces known to the gateway.
class ListWorkspacesRequest extends $pb.GeneratedMessage {
  factory ListWorkspacesRequest({
    $core.bool? includeHidden,
  }) {
    final result = ListWorkspacesRequest._();
    if (includeHidden != null) result.includeHidden = includeHidden;
    return result;
  }

  ListWorkspacesRequest._();

  factory ListWorkspacesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWorkspacesRequest()..mergeFromBuffer(data, registry);
  factory ListWorkspacesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWorkspacesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListWorkspacesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ListWorkspacesRequest.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'includeHidden')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWorkspacesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWorkspacesRequest copyWith(
          void Function(ListWorkspacesRequest) updates) =>
      super.copyWith((message) => updates(message as ListWorkspacesRequest))
          as ListWorkspacesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListWorkspacesRequest() / ListWorkspacesRequest.new instead')
  static ListWorkspacesRequest create() => ListWorkspacesRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListWorkspacesRequest._();
  @$core.override
  ListWorkspacesRequest createEmptyInstance() => ListWorkspacesRequest._();
  @$core.pragma('dart2js:noInline')
  static ListWorkspacesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListWorkspacesRequest>(
          ListWorkspacesRequest.$_createMessage);
  static ListWorkspacesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get includeHidden => $_getBF(0);
  @$pb.TagNumber(1)
  set includeHidden($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasIncludeHidden() => $_has(0);
  @$pb.TagNumber(1)
  void clearIncludeHidden() => $_clearField(1);
}

/// ListWorkspacesResponse returns all normalized WorkspaceRows.
class ListWorkspacesResponse extends $pb.GeneratedMessage {
  factory ListWorkspacesResponse({
    $core.Iterable<$2.WorkspaceRow>? workspaces,
  }) {
    final result = ListWorkspacesResponse._();
    if (workspaces != null) result.workspaces.addAll(workspaces);
    return result;
  }

  ListWorkspacesResponse._();

  factory ListWorkspacesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWorkspacesResponse()..mergeFromBuffer(data, registry);
  factory ListWorkspacesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWorkspacesResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListWorkspacesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ListWorkspacesResponse.$_createMessage)
    ..pPM<$2.WorkspaceRow>(1, _omitFieldNames ? '' : 'workspaces',
        subBuilder: $2.WorkspaceRow.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWorkspacesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWorkspacesResponse copyWith(
          void Function(ListWorkspacesResponse) updates) =>
      super.copyWith((message) => updates(message as ListWorkspacesResponse))
          as ListWorkspacesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListWorkspacesResponse() / ListWorkspacesResponse.new instead')
  static ListWorkspacesResponse create() => ListWorkspacesResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListWorkspacesResponse._();
  @$core.override
  ListWorkspacesResponse createEmptyInstance() => ListWorkspacesResponse._();
  @$core.pragma('dart2js:noInline')
  static ListWorkspacesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListWorkspacesResponse>(
          ListWorkspacesResponse.$_createMessage);
  static ListWorkspacesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$2.WorkspaceRow> get workspaces => $_getList(0);
}

/// AttachSessionRequest subscribes the client to a session starting strictly after after_seq.
class AttachSessionRequest extends $pb.GeneratedMessage {
  factory AttachSessionRequest({
    $core.String? sessionId,
    $fixnum.Int64? afterSeq,
    $core.bool? preferSnapshot,
    $core.int? maxReplayEvents,
  }) {
    final result = AttachSessionRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (afterSeq != null) result.afterSeq = afterSeq;
    if (preferSnapshot != null) result.preferSnapshot = preferSnapshot;
    if (maxReplayEvents != null) result.maxReplayEvents = maxReplayEvents;
    return result;
  }

  AttachSessionRequest._();

  factory AttachSessionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AttachSessionRequest()..mergeFromBuffer(data, registry);
  factory AttachSessionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AttachSessionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AttachSessionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AttachSessionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'afterSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOB(3, _omitFieldNames ? '' : 'preferSnapshot')
    ..aI(4, _omitFieldNames ? '' : 'maxReplayEvents',
        fieldType: $pb.PbFieldType.OU3)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AttachSessionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AttachSessionRequest copyWith(void Function(AttachSessionRequest) updates) =>
      super.copyWith((message) => updates(message as AttachSessionRequest))
          as AttachSessionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AttachSessionRequest() / AttachSessionRequest.new instead')
  static AttachSessionRequest create() => AttachSessionRequest._();
  static $pb.GeneratedMessage $_createMessage() => AttachSessionRequest._();
  @$core.override
  AttachSessionRequest createEmptyInstance() => AttachSessionRequest._();
  @$core.pragma('dart2js:noInline')
  static AttachSessionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AttachSessionRequest>(
          AttachSessionRequest.$_createMessage);
  static AttachSessionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get afterSeq => $_getI64(1);
  @$pb.TagNumber(2)
  set afterSeq($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAfterSeq() => $_has(1);
  @$pb.TagNumber(2)
  void clearAfterSeq() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get preferSnapshot => $_getBF(2);
  @$pb.TagNumber(3)
  set preferSnapshot($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPreferSnapshot() => $_has(2);
  @$pb.TagNumber(3)
  void clearPreferSnapshot() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.int get maxReplayEvents => $_getIZ(3);
  @$pb.TagNumber(4)
  set maxReplayEvents($core.int value) => $_setUnsignedInt32(3, value);
  @$pb.TagNumber(4)
  $core.bool hasMaxReplayEvents() => $_has(3);
  @$pb.TagNumber(4)
  void clearMaxReplayEvents() => $_clearField(4);
}

/// AttachSessionResponse confirms subscription bounds before Snapshot/Replay/ReplayComplete stream.
class AttachSessionResponse extends $pb.GeneratedMessage {
  factory AttachSessionResponse({
    $2.SessionDetail? detail,
    $fixnum.Int64? headSeq,
    $core.bool? willSendSnapshot,
    $fixnum.Int64? replayFromSeq,
    $fixnum.Int64? replayToSeq,
  }) {
    final result = AttachSessionResponse._();
    if (detail != null) result.detail = detail;
    if (headSeq != null) result.headSeq = headSeq;
    if (willSendSnapshot != null) result.willSendSnapshot = willSendSnapshot;
    if (replayFromSeq != null) result.replayFromSeq = replayFromSeq;
    if (replayToSeq != null) result.replayToSeq = replayToSeq;
    return result;
  }

  AttachSessionResponse._();

  factory AttachSessionResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AttachSessionResponse()..mergeFromBuffer(data, registry);
  factory AttachSessionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AttachSessionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AttachSessionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AttachSessionResponse.$_createMessage)
    ..aOM<$2.SessionDetail>(1, _omitFieldNames ? '' : 'detail',
        subBuilder: $2.SessionDetail.$_createMessage)
    ..a<$fixnum.Int64>(2, _omitFieldNames ? '' : 'headSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOB(3, _omitFieldNames ? '' : 'willSendSnapshot')
    ..a<$fixnum.Int64>(
        4, _omitFieldNames ? '' : 'replayFromSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..a<$fixnum.Int64>(
        5, _omitFieldNames ? '' : 'replayToSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AttachSessionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AttachSessionResponse copyWith(
          void Function(AttachSessionResponse) updates) =>
      super.copyWith((message) => updates(message as AttachSessionResponse))
          as AttachSessionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AttachSessionResponse() / AttachSessionResponse.new instead')
  static AttachSessionResponse create() => AttachSessionResponse._();
  static $pb.GeneratedMessage $_createMessage() => AttachSessionResponse._();
  @$core.override
  AttachSessionResponse createEmptyInstance() => AttachSessionResponse._();
  @$core.pragma('dart2js:noInline')
  static AttachSessionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AttachSessionResponse>(
          AttachSessionResponse.$_createMessage);
  static AttachSessionResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $2.SessionDetail get detail => $_getN(0);
  @$pb.TagNumber(1)
  set detail($2.SessionDetail value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDetail() => $_has(0);
  @$pb.TagNumber(1)
  void clearDetail() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.SessionDetail ensureDetail() => $_ensure(0);

  @$pb.TagNumber(2)
  $fixnum.Int64 get headSeq => $_getI64(1);
  @$pb.TagNumber(2)
  set headSeq($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasHeadSeq() => $_has(1);
  @$pb.TagNumber(2)
  void clearHeadSeq() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get willSendSnapshot => $_getBF(2);
  @$pb.TagNumber(3)
  set willSendSnapshot($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasWillSendSnapshot() => $_has(2);
  @$pb.TagNumber(3)
  void clearWillSendSnapshot() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get replayFromSeq => $_getI64(3);
  @$pb.TagNumber(4)
  set replayFromSeq($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasReplayFromSeq() => $_has(3);
  @$pb.TagNumber(4)
  void clearReplayFromSeq() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get replayToSeq => $_getI64(4);
  @$pb.TagNumber(5)
  set replayToSeq($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasReplayToSeq() => $_has(4);
  @$pb.TagNumber(5)
  void clearReplayToSeq() => $_clearField(5);
}

/// DetachSessionRequest unsubscribes the client from live events for a session.
class DetachSessionRequest extends $pb.GeneratedMessage {
  factory DetachSessionRequest({
    $core.String? sessionId,
  }) {
    final result = DetachSessionRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  DetachSessionRequest._();

  factory DetachSessionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DetachSessionRequest()..mergeFromBuffer(data, registry);
  factory DetachSessionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DetachSessionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DetachSessionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: DetachSessionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DetachSessionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DetachSessionRequest copyWith(void Function(DetachSessionRequest) updates) =>
      super.copyWith((message) => updates(message as DetachSessionRequest))
          as DetachSessionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DetachSessionRequest() / DetachSessionRequest.new instead')
  static DetachSessionRequest create() => DetachSessionRequest._();
  static $pb.GeneratedMessage $_createMessage() => DetachSessionRequest._();
  @$core.override
  DetachSessionRequest createEmptyInstance() => DetachSessionRequest._();
  @$core.pragma('dart2js:noInline')
  static DetachSessionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DetachSessionRequest>(
          DetachSessionRequest.$_createMessage);
  static DetachSessionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);
}

/// DetachSessionResponse confirms unsubscription.
class DetachSessionResponse extends $pb.GeneratedMessage {
  factory DetachSessionResponse({
    $core.String? sessionId,
  }) {
    final result = DetachSessionResponse._();
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  DetachSessionResponse._();

  factory DetachSessionResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DetachSessionResponse()..mergeFromBuffer(data, registry);
  factory DetachSessionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DetachSessionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DetachSessionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: DetachSessionResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DetachSessionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DetachSessionResponse copyWith(
          void Function(DetachSessionResponse) updates) =>
      super.copyWith((message) => updates(message as DetachSessionResponse))
          as DetachSessionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DetachSessionResponse() / DetachSessionResponse.new instead')
  static DetachSessionResponse create() => DetachSessionResponse._();
  static $pb.GeneratedMessage $_createMessage() => DetachSessionResponse._();
  @$core.override
  DetachSessionResponse createEmptyInstance() => DetachSessionResponse._();
  @$core.pragma('dart2js:noInline')
  static DetachSessionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DetachSessionResponse>(
          DetachSessionResponse.$_createMessage);
  static DetachSessionResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);
}

/// FetchHistoryPageRequest retrieves one upward-paginated page of cold historical Items.
class FetchHistoryPageRequest extends $pb.GeneratedMessage {
  factory FetchHistoryPageRequest({
    $core.String? sessionId,
    $core.String? beforeCursor,
    $core.int? limit,
  }) {
    final result = FetchHistoryPageRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (beforeCursor != null) result.beforeCursor = beforeCursor;
    if (limit != null) result.limit = limit;
    return result;
  }

  FetchHistoryPageRequest._();

  factory FetchHistoryPageRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FetchHistoryPageRequest()..mergeFromBuffer(data, registry);
  factory FetchHistoryPageRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FetchHistoryPageRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FetchHistoryPageRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: FetchHistoryPageRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'beforeCursor')
    ..aI(3, _omitFieldNames ? '' : 'limit')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FetchHistoryPageRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FetchHistoryPageRequest copyWith(
          void Function(FetchHistoryPageRequest) updates) =>
      super.copyWith((message) => updates(message as FetchHistoryPageRequest))
          as FetchHistoryPageRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use FetchHistoryPageRequest() / FetchHistoryPageRequest.new instead')
  static FetchHistoryPageRequest create() => FetchHistoryPageRequest._();
  static $pb.GeneratedMessage $_createMessage() => FetchHistoryPageRequest._();
  @$core.override
  FetchHistoryPageRequest createEmptyInstance() => FetchHistoryPageRequest._();
  @$core.pragma('dart2js:noInline')
  static FetchHistoryPageRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<FetchHistoryPageRequest>(
          FetchHistoryPageRequest.$_createMessage);
  static FetchHistoryPageRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get beforeCursor => $_getSZ(1);
  @$pb.TagNumber(2)
  set beforeCursor($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasBeforeCursor() => $_has(1);
  @$pb.TagNumber(2)
  void clearBeforeCursor() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get limit => $_getIZ(2);
  @$pb.TagNumber(3)
  set limit($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasLimit() => $_has(2);
  @$pb.TagNumber(3)
  void clearLimit() => $_clearField(3);
}

/// FetchHistoryPageResponse returns chronologically ordered older Items and pagination cursor.
class FetchHistoryPageResponse extends $pb.GeneratedMessage {
  factory FetchHistoryPageResponse({
    $core.Iterable<$1.Item>? items,
    $core.bool? hasMore,
    $core.String? nextCursor,
  }) {
    final result = FetchHistoryPageResponse._();
    if (items != null) result.items.addAll(items);
    if (hasMore != null) result.hasMore = hasMore;
    if (nextCursor != null) result.nextCursor = nextCursor;
    return result;
  }

  FetchHistoryPageResponse._();

  factory FetchHistoryPageResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FetchHistoryPageResponse()..mergeFromBuffer(data, registry);
  factory FetchHistoryPageResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FetchHistoryPageResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FetchHistoryPageResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: FetchHistoryPageResponse.$_createMessage)
    ..pPM<$1.Item>(1, _omitFieldNames ? '' : 'items',
        subBuilder: $1.Item.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'hasMore')
    ..aOS(3, _omitFieldNames ? '' : 'nextCursor')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FetchHistoryPageResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FetchHistoryPageResponse copyWith(
          void Function(FetchHistoryPageResponse) updates) =>
      super.copyWith((message) => updates(message as FetchHistoryPageResponse))
          as FetchHistoryPageResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use FetchHistoryPageResponse() / FetchHistoryPageResponse.new instead')
  static FetchHistoryPageResponse create() => FetchHistoryPageResponse._();
  static $pb.GeneratedMessage $_createMessage() => FetchHistoryPageResponse._();
  @$core.override
  FetchHistoryPageResponse createEmptyInstance() =>
      FetchHistoryPageResponse._();
  @$core.pragma('dart2js:noInline')
  static FetchHistoryPageResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<FetchHistoryPageResponse>(
          FetchHistoryPageResponse.$_createMessage);
  static FetchHistoryPageResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$1.Item> get items => $_getList(0);

  @$pb.TagNumber(2)
  $core.bool get hasMore => $_getBF(1);
  @$pb.TagNumber(2)
  set hasMore($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasHasMore() => $_has(1);
  @$pb.TagNumber(2)
  void clearHasMore() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get nextCursor => $_getSZ(2);
  @$pb.TagNumber(3)
  set nextCursor($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasNextCursor() => $_has(2);
  @$pb.TagNumber(3)
  void clearNextCursor() => $_clearField(3);
}

/// CancelTurnRequest requests interruption of the active turn if supported by Capabilities.
class CancelTurnRequest extends $pb.GeneratedMessage {
  factory CancelTurnRequest({
    $core.String? sessionId,
    $core.String? turnId,
    $core.String? reason,
  }) {
    final result = CancelTurnRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (turnId != null) result.turnId = turnId;
    if (reason != null) result.reason = reason;
    return result;
  }

  CancelTurnRequest._();

  factory CancelTurnRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelTurnRequest()..mergeFromBuffer(data, registry);
  factory CancelTurnRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelTurnRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CancelTurnRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: CancelTurnRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'turnId')
    ..aOS(3, _omitFieldNames ? '' : 'reason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelTurnRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelTurnRequest copyWith(void Function(CancelTurnRequest) updates) =>
      super.copyWith((message) => updates(message as CancelTurnRequest))
          as CancelTurnRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use CancelTurnRequest() / CancelTurnRequest.new instead')
  static CancelTurnRequest create() => CancelTurnRequest._();
  static $pb.GeneratedMessage $_createMessage() => CancelTurnRequest._();
  @$core.override
  CancelTurnRequest createEmptyInstance() => CancelTurnRequest._();
  @$core.pragma('dart2js:noInline')
  static CancelTurnRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<CancelTurnRequest>(
          CancelTurnRequest.$_createMessage);
  static CancelTurnRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get turnId => $_getSZ(1);
  @$pb.TagNumber(2)
  set turnId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTurnId() => $_has(1);
  @$pb.TagNumber(2)
  void clearTurnId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get reason => $_getSZ(2);
  @$pb.TagNumber(3)
  set reason($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasReason() => $_has(2);
  @$pb.TagNumber(3)
  void clearReason() => $_clearField(3);
}

/// CancelTurnResponse confirms whether the cancellation signal was dispatched.
class CancelTurnResponse extends $pb.GeneratedMessage {
  factory CancelTurnResponse({
    $core.bool? accepted,
    $core.String? message,
  }) {
    final result = CancelTurnResponse._();
    if (accepted != null) result.accepted = accepted;
    if (message != null) result.message = message;
    return result;
  }

  CancelTurnResponse._();

  factory CancelTurnResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelTurnResponse()..mergeFromBuffer(data, registry);
  factory CancelTurnResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelTurnResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CancelTurnResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: CancelTurnResponse.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'accepted')
    ..aOS(2, _omitFieldNames ? '' : 'message')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelTurnResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelTurnResponse copyWith(void Function(CancelTurnResponse) updates) =>
      super.copyWith((message) => updates(message as CancelTurnResponse))
          as CancelTurnResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use CancelTurnResponse() / CancelTurnResponse.new instead')
  static CancelTurnResponse create() => CancelTurnResponse._();
  static $pb.GeneratedMessage $_createMessage() => CancelTurnResponse._();
  @$core.override
  CancelTurnResponse createEmptyInstance() => CancelTurnResponse._();
  @$core.pragma('dart2js:noInline')
  static CancelTurnResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CancelTurnResponse>(
          CancelTurnResponse.$_createMessage);
  static CancelTurnResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get accepted => $_getBF(0);
  @$pb.TagNumber(1)
  set accepted($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAccepted() => $_has(0);
  @$pb.TagNumber(1)
  void clearAccepted() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get message => $_getSZ(1);
  @$pb.TagNumber(2)
  set message($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasMessage() => $_has(1);
  @$pb.TagNumber(2)
  void clearMessage() => $_clearField(2);
}

/// DecideApprovalRequest submits a client's idempotent decision for a pending Approval.
class DecideApprovalRequest extends $pb.GeneratedMessage {
  factory DecideApprovalRequest({
    $3.ApprovalDecision? decision,
  }) {
    final result = DecideApprovalRequest._();
    if (decision != null) result.decision = decision;
    return result;
  }

  DecideApprovalRequest._();

  factory DecideApprovalRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DecideApprovalRequest()..mergeFromBuffer(data, registry);
  factory DecideApprovalRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DecideApprovalRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DecideApprovalRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: DecideApprovalRequest.$_createMessage)
    ..aOM<$3.ApprovalDecision>(1, _omitFieldNames ? '' : 'decision',
        subBuilder: $3.ApprovalDecision.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DecideApprovalRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DecideApprovalRequest copyWith(
          void Function(DecideApprovalRequest) updates) =>
      super.copyWith((message) => updates(message as DecideApprovalRequest))
          as DecideApprovalRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DecideApprovalRequest() / DecideApprovalRequest.new instead')
  static DecideApprovalRequest create() => DecideApprovalRequest._();
  static $pb.GeneratedMessage $_createMessage() => DecideApprovalRequest._();
  @$core.override
  DecideApprovalRequest createEmptyInstance() => DecideApprovalRequest._();
  @$core.pragma('dart2js:noInline')
  static DecideApprovalRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DecideApprovalRequest>(
          DecideApprovalRequest.$_createMessage);
  static DecideApprovalRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $3.ApprovalDecision get decision => $_getN(0);
  @$pb.TagNumber(1)
  set decision($3.ApprovalDecision value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDecision() => $_has(0);
  @$pb.TagNumber(1)
  void clearDecision() => $_clearField(1);
  @$pb.TagNumber(1)
  $3.ApprovalDecision ensureDecision() => $_ensure(0);
}

/// DecideApprovalResponse returns the authoritative Approval record and conflict/replay flags.
class DecideApprovalResponse extends $pb.GeneratedMessage {
  factory DecideApprovalResponse({
    $3.Approval? approval,
    $core.bool? idempotentReplay,
    $core.bool? conflict,
    $fixnum.Int64? appliedRev,
  }) {
    final result = DecideApprovalResponse._();
    if (approval != null) result.approval = approval;
    if (idempotentReplay != null) result.idempotentReplay = idempotentReplay;
    if (conflict != null) result.conflict = conflict;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  DecideApprovalResponse._();

  factory DecideApprovalResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DecideApprovalResponse()..mergeFromBuffer(data, registry);
  factory DecideApprovalResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DecideApprovalResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DecideApprovalResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: DecideApprovalResponse.$_createMessage)
    ..aOM<$3.Approval>(1, _omitFieldNames ? '' : 'approval',
        subBuilder: $3.Approval.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'idempotentReplay')
    ..aOB(3, _omitFieldNames ? '' : 'conflict')
    ..a<$fixnum.Int64>(
        4, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DecideApprovalResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DecideApprovalResponse copyWith(
          void Function(DecideApprovalResponse) updates) =>
      super.copyWith((message) => updates(message as DecideApprovalResponse))
          as DecideApprovalResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DecideApprovalResponse() / DecideApprovalResponse.new instead')
  static DecideApprovalResponse create() => DecideApprovalResponse._();
  static $pb.GeneratedMessage $_createMessage() => DecideApprovalResponse._();
  @$core.override
  DecideApprovalResponse createEmptyInstance() => DecideApprovalResponse._();
  @$core.pragma('dart2js:noInline')
  static DecideApprovalResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DecideApprovalResponse>(
          DecideApprovalResponse.$_createMessage);
  static DecideApprovalResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $3.Approval get approval => $_getN(0);
  @$pb.TagNumber(1)
  set approval($3.Approval value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasApproval() => $_has(0);
  @$pb.TagNumber(1)
  void clearApproval() => $_clearField(1);
  @$pb.TagNumber(1)
  $3.Approval ensureApproval() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.bool get idempotentReplay => $_getBF(1);
  @$pb.TagNumber(2)
  set idempotentReplay($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasIdempotentReplay() => $_has(1);
  @$pb.TagNumber(2)
  void clearIdempotentReplay() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get conflict => $_getBF(2);
  @$pb.TagNumber(3)
  set conflict($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasConflict() => $_has(2);
  @$pb.TagNumber(3)
  void clearConflict() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get appliedRev => $_getI64(3);
  @$pb.TagNumber(4)
  set appliedRev($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAppliedRev() => $_has(3);
  @$pb.TagNumber(4)
  void clearAppliedRev() => $_clearField(4);
}

/// AckAttentionRequest clears orthogonal attention bits (e.g. ERROR, QUOTA) on a session.
class AckAttentionRequest extends $pb.GeneratedMessage {
  factory AckAttentionRequest({
    $core.String? sessionId,
    $core.int? flagsMask,
  }) {
    final result = AckAttentionRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (flagsMask != null) result.flagsMask = flagsMask;
    return result;
  }

  AckAttentionRequest._();

  factory AckAttentionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AckAttentionRequest()..mergeFromBuffer(data, registry);
  factory AckAttentionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AckAttentionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AckAttentionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AckAttentionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aI(2, _omitFieldNames ? '' : 'flagsMask', fieldType: $pb.PbFieldType.OU3)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AckAttentionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AckAttentionRequest copyWith(void Function(AckAttentionRequest) updates) =>
      super.copyWith((message) => updates(message as AckAttentionRequest))
          as AckAttentionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use AckAttentionRequest() / AckAttentionRequest.new instead')
  static AckAttentionRequest create() => AckAttentionRequest._();
  static $pb.GeneratedMessage $_createMessage() => AckAttentionRequest._();
  @$core.override
  AckAttentionRequest createEmptyInstance() => AckAttentionRequest._();
  @$core.pragma('dart2js:noInline')
  static AckAttentionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AckAttentionRequest>(
          AckAttentionRequest.$_createMessage);
  static AckAttentionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  /// Bitmask of AttentionFlag values to clear; 0 clears all dismissible attention bits.
  @$pb.TagNumber(2)
  $core.int get flagsMask => $_getIZ(1);
  @$pb.TagNumber(2)
  set flagsMask($core.int value) => $_setUnsignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasFlagsMask() => $_has(1);
  @$pb.TagNumber(2)
  void clearFlagsMask() => $_clearField(2);
}

/// AckAttentionResponse returns the remaining attention bitmask and applied directory rev.
class AckAttentionResponse extends $pb.GeneratedMessage {
  factory AckAttentionResponse({
    $core.String? sessionId,
    $core.int? remainingFlags,
    $fixnum.Int64? appliedRev,
  }) {
    final result = AckAttentionResponse._();
    if (sessionId != null) result.sessionId = sessionId;
    if (remainingFlags != null) result.remainingFlags = remainingFlags;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  AckAttentionResponse._();

  factory AckAttentionResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AckAttentionResponse()..mergeFromBuffer(data, registry);
  factory AckAttentionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AckAttentionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AckAttentionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AckAttentionResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aI(2, _omitFieldNames ? '' : 'remainingFlags',
        fieldType: $pb.PbFieldType.OU3)
    ..a<$fixnum.Int64>(
        3, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AckAttentionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AckAttentionResponse copyWith(void Function(AckAttentionResponse) updates) =>
      super.copyWith((message) => updates(message as AckAttentionResponse))
          as AckAttentionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AckAttentionResponse() / AckAttentionResponse.new instead')
  static AckAttentionResponse create() => AckAttentionResponse._();
  static $pb.GeneratedMessage $_createMessage() => AckAttentionResponse._();
  @$core.override
  AckAttentionResponse createEmptyInstance() => AckAttentionResponse._();
  @$core.pragma('dart2js:noInline')
  static AckAttentionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AckAttentionResponse>(
          AckAttentionResponse.$_createMessage);
  static AckAttentionResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.int get remainingFlags => $_getIZ(1);
  @$pb.TagNumber(2)
  set remainingFlags($core.int value) => $_setUnsignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRemainingFlags() => $_has(1);
  @$pb.TagNumber(2)
  void clearRemainingFlags() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get appliedRev => $_getI64(2);
  @$pb.TagNumber(3)
  set appliedRev($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAppliedRev() => $_has(2);
  @$pb.TagNumber(3)
  void clearAppliedRev() => $_clearField(3);
}

/// AckNotificationRequest marks one notification (or all notifications for a session) as read
/// and broadcasts NotificationAckedEvent to all paired devices.
class AckNotificationRequest extends $pb.GeneratedMessage {
  factory AckNotificationRequest({
    $core.String? notifId,
    $core.String? sessionId,
    $core.bool? ackAllForSession,
  }) {
    final result = AckNotificationRequest._();
    if (notifId != null) result.notifId = notifId;
    if (sessionId != null) result.sessionId = sessionId;
    if (ackAllForSession != null) result.ackAllForSession = ackAllForSession;
    return result;
  }

  AckNotificationRequest._();

  factory AckNotificationRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AckNotificationRequest()..mergeFromBuffer(data, registry);
  factory AckNotificationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AckNotificationRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AckNotificationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AckNotificationRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'notifId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aOB(3, _omitFieldNames ? '' : 'ackAllForSession')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AckNotificationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AckNotificationRequest copyWith(
          void Function(AckNotificationRequest) updates) =>
      super.copyWith((message) => updates(message as AckNotificationRequest))
          as AckNotificationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AckNotificationRequest() / AckNotificationRequest.new instead')
  static AckNotificationRequest create() => AckNotificationRequest._();
  static $pb.GeneratedMessage $_createMessage() => AckNotificationRequest._();
  @$core.override
  AckNotificationRequest createEmptyInstance() => AckNotificationRequest._();
  @$core.pragma('dart2js:noInline')
  static AckNotificationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AckNotificationRequest>(
          AckNotificationRequest.$_createMessage);
  static AckNotificationRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get notifId => $_getSZ(0);
  @$pb.TagNumber(1)
  set notifId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasNotifId() => $_has(0);
  @$pb.TagNumber(1)
  void clearNotifId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get ackAllForSession => $_getBF(2);
  @$pb.TagNumber(3)
  set ackAllForSession($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAckAllForSession() => $_has(2);
  @$pb.TagNumber(3)
  void clearAckAllForSession() => $_clearField(3);
}

/// AckNotificationResponse confirms acknowledgement.
class AckNotificationResponse extends $pb.GeneratedMessage {
  factory AckNotificationResponse({
    $fixnum.Int64? appliedRev,
  }) {
    final result = AckNotificationResponse._();
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  AckNotificationResponse._();

  factory AckNotificationResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AckNotificationResponse()..mergeFromBuffer(data, registry);
  factory AckNotificationResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AckNotificationResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AckNotificationResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AckNotificationResponse.$_createMessage)
    ..a<$fixnum.Int64>(
        1, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AckNotificationResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AckNotificationResponse copyWith(
          void Function(AckNotificationResponse) updates) =>
      super.copyWith((message) => updates(message as AckNotificationResponse))
          as AckNotificationResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AckNotificationResponse() / AckNotificationResponse.new instead')
  static AckNotificationResponse create() => AckNotificationResponse._();
  static $pb.GeneratedMessage $_createMessage() => AckNotificationResponse._();
  @$core.override
  AckNotificationResponse createEmptyInstance() => AckNotificationResponse._();
  @$core.pragma('dart2js:noInline')
  static AckNotificationResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AckNotificationResponse>(
          AckNotificationResponse.$_createMessage);
  static AckNotificationResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $fixnum.Int64 get appliedRev => $_getI64(0);
  @$pb.TagNumber(1)
  set appliedRev($fixnum.Int64 value) => $_setInt64(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAppliedRev() => $_has(0);
  @$pb.TagNumber(1)
  void clearAppliedRev() => $_clearField(1);
}

/// SetSessionConfigRequest mutates the sticky SessionConfig applied at the next turn boundary.
class SetSessionConfigRequest extends $pb.GeneratedMessage {
  factory SetSessionConfigRequest({
    $core.String? sessionId,
    $0.ModelSelection? model,
    $core.Iterable<$0.SettingValue>? settings,
    $fixnum.Int64? expectedConfigRev,
    $core.bool? confirmed,
  }) {
    final result = SetSessionConfigRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (model != null) result.model = model;
    if (settings != null) result.settings.addAll(settings);
    if (expectedConfigRev != null) result.expectedConfigRev = expectedConfigRev;
    if (confirmed != null) result.confirmed = confirmed;
    return result;
  }

  SetSessionConfigRequest._();

  factory SetSessionConfigRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetSessionConfigRequest()..mergeFromBuffer(data, registry);
  factory SetSessionConfigRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetSessionConfigRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetSessionConfigRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SetSessionConfigRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOM<$0.ModelSelection>(2, _omitFieldNames ? '' : 'model',
        subBuilder: $0.ModelSelection.$_createMessage)
    ..pPM<$0.SettingValue>(3, _omitFieldNames ? '' : 'settings',
        subBuilder: $0.SettingValue.$_createMessage)
    ..a<$fixnum.Int64>(
        4, _omitFieldNames ? '' : 'expectedConfigRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOB(5, _omitFieldNames ? '' : 'confirmed')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetSessionConfigRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetSessionConfigRequest copyWith(
          void Function(SetSessionConfigRequest) updates) =>
      super.copyWith((message) => updates(message as SetSessionConfigRequest))
          as SetSessionConfigRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetSessionConfigRequest() / SetSessionConfigRequest.new instead')
  static SetSessionConfigRequest create() => SetSessionConfigRequest._();
  static $pb.GeneratedMessage $_createMessage() => SetSessionConfigRequest._();
  @$core.override
  SetSessionConfigRequest createEmptyInstance() => SetSessionConfigRequest._();
  @$core.pragma('dart2js:noInline')
  static SetSessionConfigRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetSessionConfigRequest>(
          SetSessionConfigRequest.$_createMessage);
  static SetSessionConfigRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $0.ModelSelection get model => $_getN(1);
  @$pb.TagNumber(2)
  set model($0.ModelSelection value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasModel() => $_has(1);
  @$pb.TagNumber(2)
  void clearModel() => $_clearField(2);
  @$pb.TagNumber(2)
  $0.ModelSelection ensureModel() => $_ensure(1);

  @$pb.TagNumber(3)
  $pb.PbList<$0.SettingValue> get settings => $_getList(2);

  @$pb.TagNumber(4)
  $fixnum.Int64 get expectedConfigRev => $_getI64(3);
  @$pb.TagNumber(4)
  set expectedConfigRev($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasExpectedConfigRev() => $_has(3);
  @$pb.TagNumber(4)
  void clearExpectedConfigRev() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get confirmed => $_getBF(4);
  @$pb.TagNumber(5)
  set confirmed($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasConfirmed() => $_has(4);
  @$pb.TagNumber(5)
  void clearConfirmed() => $_clearField(5);
}

/// SetSessionConfigResponse returns the authoritative updated SessionConfig.
class SetSessionConfigResponse extends $pb.GeneratedMessage {
  factory SetSessionConfigResponse({
    $0.SessionConfig? config,
    $core.bool? effectiveNextTurn,
    $core.String? notice,
    $fixnum.Int64? appliedRev,
  }) {
    final result = SetSessionConfigResponse._();
    if (config != null) result.config = config;
    if (effectiveNextTurn != null) result.effectiveNextTurn = effectiveNextTurn;
    if (notice != null) result.notice = notice;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  SetSessionConfigResponse._();

  factory SetSessionConfigResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetSessionConfigResponse()..mergeFromBuffer(data, registry);
  factory SetSessionConfigResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetSessionConfigResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetSessionConfigResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SetSessionConfigResponse.$_createMessage)
    ..aOM<$0.SessionConfig>(1, _omitFieldNames ? '' : 'config',
        subBuilder: $0.SessionConfig.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'effectiveNextTurn')
    ..aOS(3, _omitFieldNames ? '' : 'notice')
    ..a<$fixnum.Int64>(
        4, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetSessionConfigResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetSessionConfigResponse copyWith(
          void Function(SetSessionConfigResponse) updates) =>
      super.copyWith((message) => updates(message as SetSessionConfigResponse))
          as SetSessionConfigResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetSessionConfigResponse() / SetSessionConfigResponse.new instead')
  static SetSessionConfigResponse create() => SetSessionConfigResponse._();
  static $pb.GeneratedMessage $_createMessage() => SetSessionConfigResponse._();
  @$core.override
  SetSessionConfigResponse createEmptyInstance() =>
      SetSessionConfigResponse._();
  @$core.pragma('dart2js:noInline')
  static SetSessionConfigResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetSessionConfigResponse>(
          SetSessionConfigResponse.$_createMessage);
  static SetSessionConfigResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $0.SessionConfig get config => $_getN(0);
  @$pb.TagNumber(1)
  set config($0.SessionConfig value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasConfig() => $_has(0);
  @$pb.TagNumber(1)
  void clearConfig() => $_clearField(1);
  @$pb.TagNumber(1)
  $0.SessionConfig ensureConfig() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.bool get effectiveNextTurn => $_getBF(1);
  @$pb.TagNumber(2)
  set effectiveNextTurn($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEffectiveNextTurn() => $_has(1);
  @$pb.TagNumber(2)
  void clearEffectiveNextTurn() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get notice => $_getSZ(2);
  @$pb.TagNumber(3)
  set notice($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasNotice() => $_has(2);
  @$pb.TagNumber(3)
  void clearNotice() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get appliedRev => $_getI64(3);
  @$pb.TagNumber(4)
  set appliedRev($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAppliedRev() => $_has(3);
  @$pb.TagNumber(4)
  void clearAppliedRev() => $_clearField(4);
}

/// GetControlCatalogRequest fetches available models, slash commands, settings, context usage,
/// and quota windows for either an active session or a pre-creation (agent, account, workspace) target.
class GetControlCatalogRequest extends $pb.GeneratedMessage {
  factory GetControlCatalogRequest({
    $core.String? agentId,
    $core.String? sessionId,
    $core.String? accountId,
    $core.String? workspaceId,
    $core.String? workspaceRoot,
    $core.String? knownRevision,
    $core.bool? forceRefresh,
  }) {
    final result = GetControlCatalogRequest._();
    if (agentId != null) result.agentId = agentId;
    if (sessionId != null) result.sessionId = sessionId;
    if (accountId != null) result.accountId = accountId;
    if (workspaceId != null) result.workspaceId = workspaceId;
    if (workspaceRoot != null) result.workspaceRoot = workspaceRoot;
    if (knownRevision != null) result.knownRevision = knownRevision;
    if (forceRefresh != null) result.forceRefresh = forceRefresh;
    return result;
  }

  GetControlCatalogRequest._();

  factory GetControlCatalogRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetControlCatalogRequest()..mergeFromBuffer(data, registry);
  factory GetControlCatalogRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetControlCatalogRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetControlCatalogRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: GetControlCatalogRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'agentId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aOS(3, _omitFieldNames ? '' : 'accountId')
    ..aOS(4, _omitFieldNames ? '' : 'workspaceId')
    ..aOS(5, _omitFieldNames ? '' : 'workspaceRoot')
    ..aOS(6, _omitFieldNames ? '' : 'knownRevision')
    ..aOB(7, _omitFieldNames ? '' : 'forceRefresh')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetControlCatalogRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetControlCatalogRequest copyWith(
          void Function(GetControlCatalogRequest) updates) =>
      super.copyWith((message) => updates(message as GetControlCatalogRequest))
          as GetControlCatalogRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetControlCatalogRequest() / GetControlCatalogRequest.new instead')
  static GetControlCatalogRequest create() => GetControlCatalogRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetControlCatalogRequest._();
  @$core.override
  GetControlCatalogRequest createEmptyInstance() =>
      GetControlCatalogRequest._();
  @$core.pragma('dart2js:noInline')
  static GetControlCatalogRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetControlCatalogRequest>(
          GetControlCatalogRequest.$_createMessage);
  static GetControlCatalogRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get agentId => $_getSZ(0);
  @$pb.TagNumber(1)
  set agentId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAgentId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAgentId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get accountId => $_getSZ(2);
  @$pb.TagNumber(3)
  set accountId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAccountId() => $_has(2);
  @$pb.TagNumber(3)
  void clearAccountId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get workspaceId => $_getSZ(3);
  @$pb.TagNumber(4)
  set workspaceId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasWorkspaceId() => $_has(3);
  @$pb.TagNumber(4)
  void clearWorkspaceId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get workspaceRoot => $_getSZ(4);
  @$pb.TagNumber(5)
  set workspaceRoot($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasWorkspaceRoot() => $_has(4);
  @$pb.TagNumber(5)
  void clearWorkspaceRoot() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get knownRevision => $_getSZ(5);
  @$pb.TagNumber(6)
  set knownRevision($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasKnownRevision() => $_has(5);
  @$pb.TagNumber(6)
  void clearKnownRevision() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.bool get forceRefresh => $_getBF(6);
  @$pb.TagNumber(7)
  set forceRefresh($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasForceRefresh() => $_has(6);
  @$pb.TagNumber(7)
  void clearForceRefresh() => $_clearField(7);
}

/// GetControlCatalogResponse returns the revisioned ControlCatalog.
class GetControlCatalogResponse extends $pb.GeneratedMessage {
  factory GetControlCatalogResponse({
    $0.ControlCatalog? catalog,
  }) {
    final result = GetControlCatalogResponse._();
    if (catalog != null) result.catalog = catalog;
    return result;
  }

  GetControlCatalogResponse._();

  factory GetControlCatalogResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetControlCatalogResponse()..mergeFromBuffer(data, registry);
  factory GetControlCatalogResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetControlCatalogResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetControlCatalogResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: GetControlCatalogResponse.$_createMessage)
    ..aOM<$0.ControlCatalog>(1, _omitFieldNames ? '' : 'catalog',
        subBuilder: $0.ControlCatalog.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetControlCatalogResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetControlCatalogResponse copyWith(
          void Function(GetControlCatalogResponse) updates) =>
      super.copyWith((message) => updates(message as GetControlCatalogResponse))
          as GetControlCatalogResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetControlCatalogResponse() / GetControlCatalogResponse.new instead')
  static GetControlCatalogResponse create() => GetControlCatalogResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetControlCatalogResponse._();
  @$core.override
  GetControlCatalogResponse createEmptyInstance() =>
      GetControlCatalogResponse._();
  @$core.pragma('dart2js:noInline')
  static GetControlCatalogResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetControlCatalogResponse>(
          GetControlCatalogResponse.$_createMessage);
  static GetControlCatalogResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $0.ControlCatalog get catalog => $_getN(0);
  @$pb.TagNumber(1)
  set catalog($0.ControlCatalog value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasCatalog() => $_has(0);
  @$pb.TagNumber(1)
  void clearCatalog() => $_clearField(1);
  @$pb.TagNumber(1)
  $0.ControlCatalog ensureCatalog() => $_ensure(0);
}

/// ExecuteSlashCommandRequest invokes a CONTROL_ACTION slash command on the gateway or driver.
class ExecuteSlashCommandRequest extends $pb.GeneratedMessage {
  factory ExecuteSlashCommandRequest({
    $core.String? sessionId,
    $core.String? commandName,
    $core.String? arguments,
    $core.bool? confirmed,
    $core.String? optionsJson,
  }) {
    final result = ExecuteSlashCommandRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (commandName != null) result.commandName = commandName;
    if (arguments != null) result.arguments = arguments;
    if (confirmed != null) result.confirmed = confirmed;
    if (optionsJson != null) result.optionsJson = optionsJson;
    return result;
  }

  ExecuteSlashCommandRequest._();

  factory ExecuteSlashCommandRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ExecuteSlashCommandRequest()..mergeFromBuffer(data, registry);
  factory ExecuteSlashCommandRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ExecuteSlashCommandRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ExecuteSlashCommandRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ExecuteSlashCommandRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'commandName')
    ..aOS(3, _omitFieldNames ? '' : 'arguments')
    ..aOB(4, _omitFieldNames ? '' : 'confirmed')
    ..aOS(5, _omitFieldNames ? '' : 'optionsJson')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ExecuteSlashCommandRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ExecuteSlashCommandRequest copyWith(
          void Function(ExecuteSlashCommandRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ExecuteSlashCommandRequest))
          as ExecuteSlashCommandRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ExecuteSlashCommandRequest() / ExecuteSlashCommandRequest.new instead')
  static ExecuteSlashCommandRequest create() => ExecuteSlashCommandRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ExecuteSlashCommandRequest._();
  @$core.override
  ExecuteSlashCommandRequest createEmptyInstance() =>
      ExecuteSlashCommandRequest._();
  @$core.pragma('dart2js:noInline')
  static ExecuteSlashCommandRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ExecuteSlashCommandRequest>(
          ExecuteSlashCommandRequest.$_createMessage);
  static ExecuteSlashCommandRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get commandName => $_getSZ(1);
  @$pb.TagNumber(2)
  set commandName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCommandName() => $_has(1);
  @$pb.TagNumber(2)
  void clearCommandName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get arguments => $_getSZ(2);
  @$pb.TagNumber(3)
  set arguments($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasArguments() => $_has(2);
  @$pb.TagNumber(3)
  void clearArguments() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get confirmed => $_getBF(3);
  @$pb.TagNumber(4)
  set confirmed($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasConfirmed() => $_has(3);
  @$pb.TagNumber(4)
  void clearConfirmed() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get optionsJson => $_getSZ(4);
  @$pb.TagNumber(5)
  set optionsJson($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasOptionsJson() => $_has(4);
  @$pb.TagNumber(5)
  void clearOptionsJson() => $_clearField(5);
}

/// ExecuteSlashCommandResponse returns the outcome of a CONTROL_ACTION slash command.
class ExecuteSlashCommandResponse extends $pb.GeneratedMessage {
  factory ExecuteSlashCommandResponse({
    $core.bool? accepted,
    $core.String? message,
    $core.String? outputMarkdown,
    $core.String? turnId,
    $fixnum.Int64? acceptedSeq,
    $2.SessionRow? updatedSession,
    $2.SessionRow? createdSession,
    $core.String? detailJson,
    $fixnum.Int64? appliedRev,
  }) {
    final result = ExecuteSlashCommandResponse._();
    if (accepted != null) result.accepted = accepted;
    if (message != null) result.message = message;
    if (outputMarkdown != null) result.outputMarkdown = outputMarkdown;
    if (turnId != null) result.turnId = turnId;
    if (acceptedSeq != null) result.acceptedSeq = acceptedSeq;
    if (updatedSession != null) result.updatedSession = updatedSession;
    if (createdSession != null) result.createdSession = createdSession;
    if (detailJson != null) result.detailJson = detailJson;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  ExecuteSlashCommandResponse._();

  factory ExecuteSlashCommandResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ExecuteSlashCommandResponse()..mergeFromBuffer(data, registry);
  factory ExecuteSlashCommandResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ExecuteSlashCommandResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ExecuteSlashCommandResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ExecuteSlashCommandResponse.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'accepted')
    ..aOS(2, _omitFieldNames ? '' : 'message')
    ..aOS(3, _omitFieldNames ? '' : 'outputMarkdown')
    ..aOS(4, _omitFieldNames ? '' : 'turnId')
    ..a<$fixnum.Int64>(
        5, _omitFieldNames ? '' : 'acceptedSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOM<$2.SessionRow>(6, _omitFieldNames ? '' : 'updatedSession',
        subBuilder: $2.SessionRow.$_createMessage)
    ..aOM<$2.SessionRow>(7, _omitFieldNames ? '' : 'createdSession',
        subBuilder: $2.SessionRow.$_createMessage)
    ..aOS(8, _omitFieldNames ? '' : 'detailJson')
    ..a<$fixnum.Int64>(
        9, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ExecuteSlashCommandResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ExecuteSlashCommandResponse copyWith(
          void Function(ExecuteSlashCommandResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ExecuteSlashCommandResponse))
          as ExecuteSlashCommandResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ExecuteSlashCommandResponse() / ExecuteSlashCommandResponse.new instead')
  static ExecuteSlashCommandResponse create() =>
      ExecuteSlashCommandResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ExecuteSlashCommandResponse._();
  @$core.override
  ExecuteSlashCommandResponse createEmptyInstance() =>
      ExecuteSlashCommandResponse._();
  @$core.pragma('dart2js:noInline')
  static ExecuteSlashCommandResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ExecuteSlashCommandResponse>(
          ExecuteSlashCommandResponse.$_createMessage);
  static ExecuteSlashCommandResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get accepted => $_getBF(0);
  @$pb.TagNumber(1)
  set accepted($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAccepted() => $_has(0);
  @$pb.TagNumber(1)
  void clearAccepted() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get message => $_getSZ(1);
  @$pb.TagNumber(2)
  set message($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasMessage() => $_has(1);
  @$pb.TagNumber(2)
  void clearMessage() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get outputMarkdown => $_getSZ(2);
  @$pb.TagNumber(3)
  set outputMarkdown($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasOutputMarkdown() => $_has(2);
  @$pb.TagNumber(3)
  void clearOutputMarkdown() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get turnId => $_getSZ(3);
  @$pb.TagNumber(4)
  set turnId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTurnId() => $_has(3);
  @$pb.TagNumber(4)
  void clearTurnId() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get acceptedSeq => $_getI64(4);
  @$pb.TagNumber(5)
  set acceptedSeq($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAcceptedSeq() => $_has(4);
  @$pb.TagNumber(5)
  void clearAcceptedSeq() => $_clearField(5);

  @$pb.TagNumber(6)
  $2.SessionRow get updatedSession => $_getN(5);
  @$pb.TagNumber(6)
  set updatedSession($2.SessionRow value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasUpdatedSession() => $_has(5);
  @$pb.TagNumber(6)
  void clearUpdatedSession() => $_clearField(6);
  @$pb.TagNumber(6)
  $2.SessionRow ensureUpdatedSession() => $_ensure(5);

  @$pb.TagNumber(7)
  $2.SessionRow get createdSession => $_getN(6);
  @$pb.TagNumber(7)
  set createdSession($2.SessionRow value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasCreatedSession() => $_has(6);
  @$pb.TagNumber(7)
  void clearCreatedSession() => $_clearField(7);
  @$pb.TagNumber(7)
  $2.SessionRow ensureCreatedSession() => $_ensure(6);

  @$pb.TagNumber(8)
  $core.String get detailJson => $_getSZ(7);
  @$pb.TagNumber(8)
  set detailJson($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasDetailJson() => $_has(7);
  @$pb.TagNumber(8)
  void clearDetailJson() => $_clearField(8);

  @$pb.TagNumber(9)
  $fixnum.Int64 get appliedRev => $_getI64(8);
  @$pb.TagNumber(9)
  set appliedRev($fixnum.Int64 value) => $_setInt64(8, value);
  @$pb.TagNumber(9)
  $core.bool hasAppliedRev() => $_has(8);
  @$pb.TagNumber(9)
  void clearAppliedRev() => $_clearField(9);
}

/// AnnotateSessionRequest writes gateway-owned user annotations (never overwritten by driver sync).
class AnnotateSessionRequest extends $pb.GeneratedMessage {
  factory AnnotateSessionRequest({
    $core.String? sessionId,
    $core.String? title,
    $core.bool? pinned,
    $core.bool? starred,
    $core.bool? archived,
  }) {
    final result = AnnotateSessionRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (title != null) result.title = title;
    if (pinned != null) result.pinned = pinned;
    if (starred != null) result.starred = starred;
    if (archived != null) result.archived = archived;
    return result;
  }

  AnnotateSessionRequest._();

  factory AnnotateSessionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AnnotateSessionRequest()..mergeFromBuffer(data, registry);
  factory AnnotateSessionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AnnotateSessionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AnnotateSessionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AnnotateSessionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'title')
    ..aOB(3, _omitFieldNames ? '' : 'pinned')
    ..aOB(4, _omitFieldNames ? '' : 'starred')
    ..aOB(5, _omitFieldNames ? '' : 'archived')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AnnotateSessionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AnnotateSessionRequest copyWith(
          void Function(AnnotateSessionRequest) updates) =>
      super.copyWith((message) => updates(message as AnnotateSessionRequest))
          as AnnotateSessionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AnnotateSessionRequest() / AnnotateSessionRequest.new instead')
  static AnnotateSessionRequest create() => AnnotateSessionRequest._();
  static $pb.GeneratedMessage $_createMessage() => AnnotateSessionRequest._();
  @$core.override
  AnnotateSessionRequest createEmptyInstance() => AnnotateSessionRequest._();
  @$core.pragma('dart2js:noInline')
  static AnnotateSessionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AnnotateSessionRequest>(
          AnnotateSessionRequest.$_createMessage);
  static AnnotateSessionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get title => $_getSZ(1);
  @$pb.TagNumber(2)
  set title($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTitle() => $_has(1);
  @$pb.TagNumber(2)
  void clearTitle() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get pinned => $_getBF(2);
  @$pb.TagNumber(3)
  set pinned($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPinned() => $_has(2);
  @$pb.TagNumber(3)
  void clearPinned() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get starred => $_getBF(3);
  @$pb.TagNumber(4)
  set starred($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasStarred() => $_has(3);
  @$pb.TagNumber(4)
  void clearStarred() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get archived => $_getBF(4);
  @$pb.TagNumber(5)
  set archived($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasArchived() => $_has(4);
  @$pb.TagNumber(5)
  void clearArchived() => $_clearField(5);
}

/// AnnotateSessionResponse returns the updated SessionRow projection.
class AnnotateSessionResponse extends $pb.GeneratedMessage {
  factory AnnotateSessionResponse({
    $2.SessionRow? session,
    $fixnum.Int64? appliedRev,
  }) {
    final result = AnnotateSessionResponse._();
    if (session != null) result.session = session;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  AnnotateSessionResponse._();

  factory AnnotateSessionResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AnnotateSessionResponse()..mergeFromBuffer(data, registry);
  factory AnnotateSessionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AnnotateSessionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AnnotateSessionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AnnotateSessionResponse.$_createMessage)
    ..aOM<$2.SessionRow>(1, _omitFieldNames ? '' : 'session',
        subBuilder: $2.SessionRow.$_createMessage)
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AnnotateSessionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AnnotateSessionResponse copyWith(
          void Function(AnnotateSessionResponse) updates) =>
      super.copyWith((message) => updates(message as AnnotateSessionResponse))
          as AnnotateSessionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AnnotateSessionResponse() / AnnotateSessionResponse.new instead')
  static AnnotateSessionResponse create() => AnnotateSessionResponse._();
  static $pb.GeneratedMessage $_createMessage() => AnnotateSessionResponse._();
  @$core.override
  AnnotateSessionResponse createEmptyInstance() => AnnotateSessionResponse._();
  @$core.pragma('dart2js:noInline')
  static AnnotateSessionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AnnotateSessionResponse>(
          AnnotateSessionResponse.$_createMessage);
  static AnnotateSessionResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $2.SessionRow get session => $_getN(0);
  @$pb.TagNumber(1)
  set session($2.SessionRow value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSession() => $_has(0);
  @$pb.TagNumber(1)
  void clearSession() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.SessionRow ensureSession() => $_ensure(0);

  @$pb.TagNumber(2)
  $fixnum.Int64 get appliedRev => $_getI64(1);
  @$pb.TagNumber(2)
  set appliedRev($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAppliedRev() => $_has(1);
  @$pb.TagNumber(2)
  void clearAppliedRev() => $_clearField(2);
}

/// DeleteSessionRequest soft-deletes (tombstones) a session locally and optionally deletes remotely.
class DeleteSessionRequest extends $pb.GeneratedMessage {
  factory DeleteSessionRequest({
    $core.String? sessionId,
    $core.bool? localOnly,
  }) {
    final result = DeleteSessionRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (localOnly != null) result.localOnly = localOnly;
    return result;
  }

  DeleteSessionRequest._();

  factory DeleteSessionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteSessionRequest()..mergeFromBuffer(data, registry);
  factory DeleteSessionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteSessionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteSessionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: DeleteSessionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOB(2, _omitFieldNames ? '' : 'localOnly')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteSessionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteSessionRequest copyWith(void Function(DeleteSessionRequest) updates) =>
      super.copyWith((message) => updates(message as DeleteSessionRequest))
          as DeleteSessionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteSessionRequest() / DeleteSessionRequest.new instead')
  static DeleteSessionRequest create() => DeleteSessionRequest._();
  static $pb.GeneratedMessage $_createMessage() => DeleteSessionRequest._();
  @$core.override
  DeleteSessionRequest createEmptyInstance() => DeleteSessionRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteSessionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteSessionRequest>(
          DeleteSessionRequest.$_createMessage);
  static DeleteSessionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get localOnly => $_getBF(1);
  @$pb.TagNumber(2)
  set localOnly($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLocalOnly() => $_has(1);
  @$pb.TagNumber(2)
  void clearLocalOnly() => $_clearField(2);
}

/// DeleteSessionResponse confirms deletion and remote status.
class DeleteSessionResponse extends $pb.GeneratedMessage {
  factory DeleteSessionResponse({
    $core.String? sessionId,
    $core.bool? deleted,
    $core.bool? remoteDeleted,
    $fixnum.Int64? appliedRev,
  }) {
    final result = DeleteSessionResponse._();
    if (sessionId != null) result.sessionId = sessionId;
    if (deleted != null) result.deleted = deleted;
    if (remoteDeleted != null) result.remoteDeleted = remoteDeleted;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  DeleteSessionResponse._();

  factory DeleteSessionResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteSessionResponse()..mergeFromBuffer(data, registry);
  factory DeleteSessionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteSessionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteSessionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: DeleteSessionResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOB(2, _omitFieldNames ? '' : 'deleted')
    ..aOB(3, _omitFieldNames ? '' : 'remoteDeleted')
    ..a<$fixnum.Int64>(
        4, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteSessionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteSessionResponse copyWith(
          void Function(DeleteSessionResponse) updates) =>
      super.copyWith((message) => updates(message as DeleteSessionResponse))
          as DeleteSessionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteSessionResponse() / DeleteSessionResponse.new instead')
  static DeleteSessionResponse create() => DeleteSessionResponse._();
  static $pb.GeneratedMessage $_createMessage() => DeleteSessionResponse._();
  @$core.override
  DeleteSessionResponse createEmptyInstance() => DeleteSessionResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteSessionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteSessionResponse>(
          DeleteSessionResponse.$_createMessage);
  static DeleteSessionResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get deleted => $_getBF(1);
  @$pb.TagNumber(2)
  set deleted($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDeleted() => $_has(1);
  @$pb.TagNumber(2)
  void clearDeleted() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get remoteDeleted => $_getBF(2);
  @$pb.TagNumber(3)
  set remoteDeleted($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRemoteDeleted() => $_has(2);
  @$pb.TagNumber(3)
  void clearRemoteDeleted() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get appliedRev => $_getI64(3);
  @$pb.TagNumber(4)
  set appliedRev($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAppliedRev() => $_has(3);
  @$pb.TagNumber(4)
  void clearAppliedRev() => $_clearField(4);
}

/// AddAccountRequest creates a new isolated provider account profile (OAUTH_HOME or API_KEY).
class AddAccountRequest extends $pb.GeneratedMessage {
  factory AddAccountRequest({
    $core.String? agentId,
    $core.String? label,
    $4.AccountKind? kind,
    $core.String? apiKey,
    $core.String? baseUrl,
    $core.bool? setAsDefault,
    $core.String? badgeColor,
  }) {
    final result = AddAccountRequest._();
    if (agentId != null) result.agentId = agentId;
    if (label != null) result.label = label;
    if (kind != null) result.kind = kind;
    if (apiKey != null) result.apiKey = apiKey;
    if (baseUrl != null) result.baseUrl = baseUrl;
    if (setAsDefault != null) result.setAsDefault = setAsDefault;
    if (badgeColor != null) result.badgeColor = badgeColor;
    return result;
  }

  AddAccountRequest._();

  factory AddAccountRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AddAccountRequest()..mergeFromBuffer(data, registry);
  factory AddAccountRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AddAccountRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AddAccountRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AddAccountRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'agentId')
    ..aOS(2, _omitFieldNames ? '' : 'label')
    ..aE<$4.AccountKind>(3, _omitFieldNames ? '' : 'kind',
        enumValues: $4.AccountKind.values)
    ..aOS(4, _omitFieldNames ? '' : 'apiKey')
    ..aOS(5, _omitFieldNames ? '' : 'baseUrl')
    ..aOB(6, _omitFieldNames ? '' : 'setAsDefault')
    ..aOS(7, _omitFieldNames ? '' : 'badgeColor')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AddAccountRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AddAccountRequest copyWith(void Function(AddAccountRequest) updates) =>
      super.copyWith((message) => updates(message as AddAccountRequest))
          as AddAccountRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AddAccountRequest() / AddAccountRequest.new instead')
  static AddAccountRequest create() => AddAccountRequest._();
  static $pb.GeneratedMessage $_createMessage() => AddAccountRequest._();
  @$core.override
  AddAccountRequest createEmptyInstance() => AddAccountRequest._();
  @$core.pragma('dart2js:noInline')
  static AddAccountRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<AddAccountRequest>(
          AddAccountRequest.$_createMessage);
  static AddAccountRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get agentId => $_getSZ(0);
  @$pb.TagNumber(1)
  set agentId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAgentId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAgentId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get label => $_getSZ(1);
  @$pb.TagNumber(2)
  set label($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLabel() => $_has(1);
  @$pb.TagNumber(2)
  void clearLabel() => $_clearField(2);

  @$pb.TagNumber(3)
  $4.AccountKind get kind => $_getN(2);
  @$pb.TagNumber(3)
  set kind($4.AccountKind value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasKind() => $_has(2);
  @$pb.TagNumber(3)
  void clearKind() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get apiKey => $_getSZ(3);
  @$pb.TagNumber(4)
  set apiKey($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasApiKey() => $_has(3);
  @$pb.TagNumber(4)
  void clearApiKey() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get baseUrl => $_getSZ(4);
  @$pb.TagNumber(5)
  set baseUrl($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasBaseUrl() => $_has(4);
  @$pb.TagNumber(5)
  void clearBaseUrl() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get setAsDefault => $_getBF(5);
  @$pb.TagNumber(6)
  set setAsDefault($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasSetAsDefault() => $_has(5);
  @$pb.TagNumber(6)
  void clearSetAsDefault() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get badgeColor => $_getSZ(6);
  @$pb.TagNumber(7)
  set badgeColor($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasBadgeColor() => $_has(6);
  @$pb.TagNumber(7)
  void clearBadgeColor() => $_clearField(7);
}

/// AddAccountResponse returns the newly created AccountRow projection.
class AddAccountResponse extends $pb.GeneratedMessage {
  factory AddAccountResponse({
    $4.AccountRow? account,
    $fixnum.Int64? appliedRev,
  }) {
    final result = AddAccountResponse._();
    if (account != null) result.account = account;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  AddAccountResponse._();

  factory AddAccountResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AddAccountResponse()..mergeFromBuffer(data, registry);
  factory AddAccountResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AddAccountResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AddAccountResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AddAccountResponse.$_createMessage)
    ..aOM<$4.AccountRow>(1, _omitFieldNames ? '' : 'account',
        subBuilder: $4.AccountRow.$_createMessage)
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AddAccountResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AddAccountResponse copyWith(void Function(AddAccountResponse) updates) =>
      super.copyWith((message) => updates(message as AddAccountResponse))
          as AddAccountResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AddAccountResponse() / AddAccountResponse.new instead')
  static AddAccountResponse create() => AddAccountResponse._();
  static $pb.GeneratedMessage $_createMessage() => AddAccountResponse._();
  @$core.override
  AddAccountResponse createEmptyInstance() => AddAccountResponse._();
  @$core.pragma('dart2js:noInline')
  static AddAccountResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AddAccountResponse>(
          AddAccountResponse.$_createMessage);
  static AddAccountResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.AccountRow get account => $_getN(0);
  @$pb.TagNumber(1)
  set account($4.AccountRow value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAccount() => $_has(0);
  @$pb.TagNumber(1)
  void clearAccount() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.AccountRow ensureAccount() => $_ensure(0);

  @$pb.TagNumber(2)
  $fixnum.Int64 get appliedRev => $_getI64(1);
  @$pb.TagNumber(2)
  set appliedRev($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAppliedRev() => $_has(1);
  @$pb.TagNumber(2)
  void clearAppliedRev() => $_clearField(2);
}

/// UpdateAccountRequest updates an existing account profile's metadata, API key, base URL, or enabled state.
class UpdateAccountRequest extends $pb.GeneratedMessage {
  factory UpdateAccountRequest({
    $core.String? accountId,
    $core.String? label,
    $core.String? apiKey,
    $core.String? baseUrl,
    $core.bool? disabled,
    $core.String? badgeColor,
  }) {
    final result = UpdateAccountRequest._();
    if (accountId != null) result.accountId = accountId;
    if (label != null) result.label = label;
    if (apiKey != null) result.apiKey = apiKey;
    if (baseUrl != null) result.baseUrl = baseUrl;
    if (disabled != null) result.disabled = disabled;
    if (badgeColor != null) result.badgeColor = badgeColor;
    return result;
  }

  UpdateAccountRequest._();

  factory UpdateAccountRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateAccountRequest()..mergeFromBuffer(data, registry);
  factory UpdateAccountRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateAccountRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UpdateAccountRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: UpdateAccountRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'accountId')
    ..aOS(2, _omitFieldNames ? '' : 'label')
    ..aOS(3, _omitFieldNames ? '' : 'apiKey')
    ..aOS(4, _omitFieldNames ? '' : 'baseUrl')
    ..aOB(5, _omitFieldNames ? '' : 'disabled')
    ..aOS(6, _omitFieldNames ? '' : 'badgeColor')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateAccountRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateAccountRequest copyWith(void Function(UpdateAccountRequest) updates) =>
      super.copyWith((message) => updates(message as UpdateAccountRequest))
          as UpdateAccountRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UpdateAccountRequest() / UpdateAccountRequest.new instead')
  static UpdateAccountRequest create() => UpdateAccountRequest._();
  static $pb.GeneratedMessage $_createMessage() => UpdateAccountRequest._();
  @$core.override
  UpdateAccountRequest createEmptyInstance() => UpdateAccountRequest._();
  @$core.pragma('dart2js:noInline')
  static UpdateAccountRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UpdateAccountRequest>(
          UpdateAccountRequest.$_createMessage);
  static UpdateAccountRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get accountId => $_getSZ(0);
  @$pb.TagNumber(1)
  set accountId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAccountId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAccountId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get label => $_getSZ(1);
  @$pb.TagNumber(2)
  set label($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLabel() => $_has(1);
  @$pb.TagNumber(2)
  void clearLabel() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get apiKey => $_getSZ(2);
  @$pb.TagNumber(3)
  set apiKey($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasApiKey() => $_has(2);
  @$pb.TagNumber(3)
  void clearApiKey() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get baseUrl => $_getSZ(3);
  @$pb.TagNumber(4)
  set baseUrl($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasBaseUrl() => $_has(3);
  @$pb.TagNumber(4)
  void clearBaseUrl() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get disabled => $_getBF(4);
  @$pb.TagNumber(5)
  set disabled($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasDisabled() => $_has(4);
  @$pb.TagNumber(5)
  void clearDisabled() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get badgeColor => $_getSZ(5);
  @$pb.TagNumber(6)
  set badgeColor($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasBadgeColor() => $_has(5);
  @$pb.TagNumber(6)
  void clearBadgeColor() => $_clearField(6);
}

/// UpdateAccountResponse returns the updated AccountRow projection.
class UpdateAccountResponse extends $pb.GeneratedMessage {
  factory UpdateAccountResponse({
    $4.AccountRow? account,
    $fixnum.Int64? appliedRev,
  }) {
    final result = UpdateAccountResponse._();
    if (account != null) result.account = account;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  UpdateAccountResponse._();

  factory UpdateAccountResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateAccountResponse()..mergeFromBuffer(data, registry);
  factory UpdateAccountResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateAccountResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UpdateAccountResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: UpdateAccountResponse.$_createMessage)
    ..aOM<$4.AccountRow>(1, _omitFieldNames ? '' : 'account',
        subBuilder: $4.AccountRow.$_createMessage)
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateAccountResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateAccountResponse copyWith(
          void Function(UpdateAccountResponse) updates) =>
      super.copyWith((message) => updates(message as UpdateAccountResponse))
          as UpdateAccountResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UpdateAccountResponse() / UpdateAccountResponse.new instead')
  static UpdateAccountResponse create() => UpdateAccountResponse._();
  static $pb.GeneratedMessage $_createMessage() => UpdateAccountResponse._();
  @$core.override
  UpdateAccountResponse createEmptyInstance() => UpdateAccountResponse._();
  @$core.pragma('dart2js:noInline')
  static UpdateAccountResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UpdateAccountResponse>(
          UpdateAccountResponse.$_createMessage);
  static UpdateAccountResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.AccountRow get account => $_getN(0);
  @$pb.TagNumber(1)
  set account($4.AccountRow value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAccount() => $_has(0);
  @$pb.TagNumber(1)
  void clearAccount() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.AccountRow ensureAccount() => $_ensure(0);

  @$pb.TagNumber(2)
  $fixnum.Int64 get appliedRev => $_getI64(1);
  @$pb.TagNumber(2)
  set appliedRev($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAppliedRev() => $_has(1);
  @$pb.TagNumber(2)
  void clearAppliedRev() => $_clearField(2);
}

/// RemoveAccountRequest removes a non-host-managed account profile (optionally purging isolated home dir).
class RemoveAccountRequest extends $pb.GeneratedMessage {
  factory RemoveAccountRequest({
    $core.String? accountId,
    $core.bool? purgeHomeDir,
  }) {
    final result = RemoveAccountRequest._();
    if (accountId != null) result.accountId = accountId;
    if (purgeHomeDir != null) result.purgeHomeDir = purgeHomeDir;
    return result;
  }

  RemoveAccountRequest._();

  factory RemoveAccountRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoveAccountRequest()..mergeFromBuffer(data, registry);
  factory RemoveAccountRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoveAccountRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoveAccountRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: RemoveAccountRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'accountId')
    ..aOB(2, _omitFieldNames ? '' : 'purgeHomeDir')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveAccountRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveAccountRequest copyWith(void Function(RemoveAccountRequest) updates) =>
      super.copyWith((message) => updates(message as RemoveAccountRequest))
          as RemoveAccountRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RemoveAccountRequest() / RemoveAccountRequest.new instead')
  static RemoveAccountRequest create() => RemoveAccountRequest._();
  static $pb.GeneratedMessage $_createMessage() => RemoveAccountRequest._();
  @$core.override
  RemoveAccountRequest createEmptyInstance() => RemoveAccountRequest._();
  @$core.pragma('dart2js:noInline')
  static RemoveAccountRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoveAccountRequest>(
          RemoveAccountRequest.$_createMessage);
  static RemoveAccountRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get accountId => $_getSZ(0);
  @$pb.TagNumber(1)
  set accountId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAccountId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAccountId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get purgeHomeDir => $_getBF(1);
  @$pb.TagNumber(2)
  set purgeHomeDir($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPurgeHomeDir() => $_has(1);
  @$pb.TagNumber(2)
  void clearPurgeHomeDir() => $_clearField(2);
}

/// RemoveAccountResponse confirms account removal.
class RemoveAccountResponse extends $pb.GeneratedMessage {
  factory RemoveAccountResponse({
    $core.String? accountId,
    $core.bool? removed,
    $fixnum.Int64? appliedRev,
  }) {
    final result = RemoveAccountResponse._();
    if (accountId != null) result.accountId = accountId;
    if (removed != null) result.removed = removed;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  RemoveAccountResponse._();

  factory RemoveAccountResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoveAccountResponse()..mergeFromBuffer(data, registry);
  factory RemoveAccountResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoveAccountResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoveAccountResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: RemoveAccountResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'accountId')
    ..aOB(2, _omitFieldNames ? '' : 'removed')
    ..a<$fixnum.Int64>(
        3, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveAccountResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveAccountResponse copyWith(
          void Function(RemoveAccountResponse) updates) =>
      super.copyWith((message) => updates(message as RemoveAccountResponse))
          as RemoveAccountResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RemoveAccountResponse() / RemoveAccountResponse.new instead')
  static RemoveAccountResponse create() => RemoveAccountResponse._();
  static $pb.GeneratedMessage $_createMessage() => RemoveAccountResponse._();
  @$core.override
  RemoveAccountResponse createEmptyInstance() => RemoveAccountResponse._();
  @$core.pragma('dart2js:noInline')
  static RemoveAccountResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoveAccountResponse>(
          RemoveAccountResponse.$_createMessage);
  static RemoveAccountResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get accountId => $_getSZ(0);
  @$pb.TagNumber(1)
  set accountId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAccountId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAccountId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get removed => $_getBF(1);
  @$pb.TagNumber(2)
  set removed($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRemoved() => $_has(1);
  @$pb.TagNumber(2)
  void clearRemoved() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get appliedRev => $_getI64(2);
  @$pb.TagNumber(3)
  set appliedRev($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAppliedRev() => $_has(2);
  @$pb.TagNumber(3)
  void clearAppliedRev() => $_clearField(3);
}

/// StartAccountLoginRequest initiates an interactive login flow (e.g. chatgptDeviceCode or API key).
class StartAccountLoginRequest extends $pb.GeneratedMessage {
  factory StartAccountLoginRequest({
    $core.String? accountId,
    $4.AccountLoginMethod? method,
    $core.String? apiKey,
  }) {
    final result = StartAccountLoginRequest._();
    if (accountId != null) result.accountId = accountId;
    if (method != null) result.method = method;
    if (apiKey != null) result.apiKey = apiKey;
    return result;
  }

  StartAccountLoginRequest._();

  factory StartAccountLoginRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartAccountLoginRequest()..mergeFromBuffer(data, registry);
  factory StartAccountLoginRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartAccountLoginRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StartAccountLoginRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: StartAccountLoginRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'accountId')
    ..aE<$4.AccountLoginMethod>(2, _omitFieldNames ? '' : 'method',
        enumValues: $4.AccountLoginMethod.values)
    ..aOS(3, _omitFieldNames ? '' : 'apiKey')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartAccountLoginRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartAccountLoginRequest copyWith(
          void Function(StartAccountLoginRequest) updates) =>
      super.copyWith((message) => updates(message as StartAccountLoginRequest))
          as StartAccountLoginRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use StartAccountLoginRequest() / StartAccountLoginRequest.new instead')
  static StartAccountLoginRequest create() => StartAccountLoginRequest._();
  static $pb.GeneratedMessage $_createMessage() => StartAccountLoginRequest._();
  @$core.override
  StartAccountLoginRequest createEmptyInstance() =>
      StartAccountLoginRequest._();
  @$core.pragma('dart2js:noInline')
  static StartAccountLoginRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StartAccountLoginRequest>(
          StartAccountLoginRequest.$_createMessage);
  static StartAccountLoginRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get accountId => $_getSZ(0);
  @$pb.TagNumber(1)
  set accountId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAccountId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAccountId() => $_clearField(1);

  @$pb.TagNumber(2)
  $4.AccountLoginMethod get method => $_getN(1);
  @$pb.TagNumber(2)
  set method($4.AccountLoginMethod value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasMethod() => $_has(1);
  @$pb.TagNumber(2)
  void clearMethod() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get apiKey => $_getSZ(2);
  @$pb.TagNumber(3)
  set apiKey($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasApiKey() => $_has(2);
  @$pb.TagNumber(3)
  void clearApiKey() => $_clearField(3);
}

/// StartAccountLoginResponse returns the initial login challenge (e.g. user_code + verification_url).
class StartAccountLoginResponse extends $pb.GeneratedMessage {
  factory StartAccountLoginResponse({
    $4.AccountLoginChallenge? challenge,
  }) {
    final result = StartAccountLoginResponse._();
    if (challenge != null) result.challenge = challenge;
    return result;
  }

  StartAccountLoginResponse._();

  factory StartAccountLoginResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartAccountLoginResponse()..mergeFromBuffer(data, registry);
  factory StartAccountLoginResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartAccountLoginResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StartAccountLoginResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: StartAccountLoginResponse.$_createMessage)
    ..aOM<$4.AccountLoginChallenge>(1, _omitFieldNames ? '' : 'challenge',
        subBuilder: $4.AccountLoginChallenge.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartAccountLoginResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartAccountLoginResponse copyWith(
          void Function(StartAccountLoginResponse) updates) =>
      super.copyWith((message) => updates(message as StartAccountLoginResponse))
          as StartAccountLoginResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use StartAccountLoginResponse() / StartAccountLoginResponse.new instead')
  static StartAccountLoginResponse create() => StartAccountLoginResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      StartAccountLoginResponse._();
  @$core.override
  StartAccountLoginResponse createEmptyInstance() =>
      StartAccountLoginResponse._();
  @$core.pragma('dart2js:noInline')
  static StartAccountLoginResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StartAccountLoginResponse>(
          StartAccountLoginResponse.$_createMessage);
  static StartAccountLoginResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.AccountLoginChallenge get challenge => $_getN(0);
  @$pb.TagNumber(1)
  set challenge($4.AccountLoginChallenge value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasChallenge() => $_has(0);
  @$pb.TagNumber(1)
  void clearChallenge() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.AccountLoginChallenge ensureChallenge() => $_ensure(0);
}

/// CancelAccountLoginRequest cancels an in-flight interactive login flow.
class CancelAccountLoginRequest extends $pb.GeneratedMessage {
  factory CancelAccountLoginRequest({
    $core.String? accountId,
    $core.String? loginId,
  }) {
    final result = CancelAccountLoginRequest._();
    if (accountId != null) result.accountId = accountId;
    if (loginId != null) result.loginId = loginId;
    return result;
  }

  CancelAccountLoginRequest._();

  factory CancelAccountLoginRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelAccountLoginRequest()..mergeFromBuffer(data, registry);
  factory CancelAccountLoginRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelAccountLoginRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CancelAccountLoginRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: CancelAccountLoginRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'accountId')
    ..aOS(2, _omitFieldNames ? '' : 'loginId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelAccountLoginRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelAccountLoginRequest copyWith(
          void Function(CancelAccountLoginRequest) updates) =>
      super.copyWith((message) => updates(message as CancelAccountLoginRequest))
          as CancelAccountLoginRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CancelAccountLoginRequest() / CancelAccountLoginRequest.new instead')
  static CancelAccountLoginRequest create() => CancelAccountLoginRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      CancelAccountLoginRequest._();
  @$core.override
  CancelAccountLoginRequest createEmptyInstance() =>
      CancelAccountLoginRequest._();
  @$core.pragma('dart2js:noInline')
  static CancelAccountLoginRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CancelAccountLoginRequest>(
          CancelAccountLoginRequest.$_createMessage);
  static CancelAccountLoginRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get accountId => $_getSZ(0);
  @$pb.TagNumber(1)
  set accountId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAccountId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAccountId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get loginId => $_getSZ(1);
  @$pb.TagNumber(2)
  set loginId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLoginId() => $_has(1);
  @$pb.TagNumber(2)
  void clearLoginId() => $_clearField(2);
}

/// CancelAccountLoginResponse confirms login cancellation.
class CancelAccountLoginResponse extends $pb.GeneratedMessage {
  factory CancelAccountLoginResponse({
    $core.bool? cancelled,
  }) {
    final result = CancelAccountLoginResponse._();
    if (cancelled != null) result.cancelled = cancelled;
    return result;
  }

  CancelAccountLoginResponse._();

  factory CancelAccountLoginResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelAccountLoginResponse()..mergeFromBuffer(data, registry);
  factory CancelAccountLoginResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelAccountLoginResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CancelAccountLoginResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: CancelAccountLoginResponse.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'cancelled')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelAccountLoginResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelAccountLoginResponse copyWith(
          void Function(CancelAccountLoginResponse) updates) =>
      super.copyWith(
              (message) => updates(message as CancelAccountLoginResponse))
          as CancelAccountLoginResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CancelAccountLoginResponse() / CancelAccountLoginResponse.new instead')
  static CancelAccountLoginResponse create() => CancelAccountLoginResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      CancelAccountLoginResponse._();
  @$core.override
  CancelAccountLoginResponse createEmptyInstance() =>
      CancelAccountLoginResponse._();
  @$core.pragma('dart2js:noInline')
  static CancelAccountLoginResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CancelAccountLoginResponse>(
          CancelAccountLoginResponse.$_createMessage);
  static CancelAccountLoginResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get cancelled => $_getBF(0);
  @$pb.TagNumber(1)
  set cancelled($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCancelled() => $_has(0);
  @$pb.TagNumber(1)
  void clearCancelled() => $_clearField(1);
}

/// SetAgentDefaultAccountRequest updates which account profile is used for newly created sessions
/// and optionally toggles automatic quota failover for an agent.
class SetAgentDefaultAccountRequest extends $pb.GeneratedMessage {
  factory SetAgentDefaultAccountRequest({
    $core.String? agentId,
    $core.String? accountId,
    $core.bool? autoFailover,
  }) {
    final result = SetAgentDefaultAccountRequest._();
    if (agentId != null) result.agentId = agentId;
    if (accountId != null) result.accountId = accountId;
    if (autoFailover != null) result.autoFailover = autoFailover;
    return result;
  }

  SetAgentDefaultAccountRequest._();

  factory SetAgentDefaultAccountRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetAgentDefaultAccountRequest()..mergeFromBuffer(data, registry);
  factory SetAgentDefaultAccountRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetAgentDefaultAccountRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetAgentDefaultAccountRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SetAgentDefaultAccountRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'agentId')
    ..aOS(2, _omitFieldNames ? '' : 'accountId')
    ..aOB(3, _omitFieldNames ? '' : 'autoFailover')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetAgentDefaultAccountRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetAgentDefaultAccountRequest copyWith(
          void Function(SetAgentDefaultAccountRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SetAgentDefaultAccountRequest))
          as SetAgentDefaultAccountRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetAgentDefaultAccountRequest() / SetAgentDefaultAccountRequest.new instead')
  static SetAgentDefaultAccountRequest create() =>
      SetAgentDefaultAccountRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SetAgentDefaultAccountRequest._();
  @$core.override
  SetAgentDefaultAccountRequest createEmptyInstance() =>
      SetAgentDefaultAccountRequest._();
  @$core.pragma('dart2js:noInline')
  static SetAgentDefaultAccountRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetAgentDefaultAccountRequest>(
          SetAgentDefaultAccountRequest.$_createMessage);
  static SetAgentDefaultAccountRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get agentId => $_getSZ(0);
  @$pb.TagNumber(1)
  set agentId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAgentId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAgentId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get accountId => $_getSZ(1);
  @$pb.TagNumber(2)
  set accountId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAccountId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAccountId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get autoFailover => $_getBF(2);
  @$pb.TagNumber(3)
  set autoFailover($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAutoFailover() => $_has(2);
  @$pb.TagNumber(3)
  void clearAutoFailover() => $_clearField(3);
}

/// SetAgentDefaultAccountResponse returns the updated AgentRow projection.
class SetAgentDefaultAccountResponse extends $pb.GeneratedMessage {
  factory SetAgentDefaultAccountResponse({
    $2.AgentRow? agent,
    $fixnum.Int64? appliedRev,
  }) {
    final result = SetAgentDefaultAccountResponse._();
    if (agent != null) result.agent = agent;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  SetAgentDefaultAccountResponse._();

  factory SetAgentDefaultAccountResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetAgentDefaultAccountResponse()..mergeFromBuffer(data, registry);
  factory SetAgentDefaultAccountResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetAgentDefaultAccountResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetAgentDefaultAccountResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SetAgentDefaultAccountResponse.$_createMessage)
    ..aOM<$2.AgentRow>(1, _omitFieldNames ? '' : 'agent',
        subBuilder: $2.AgentRow.$_createMessage)
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetAgentDefaultAccountResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetAgentDefaultAccountResponse copyWith(
          void Function(SetAgentDefaultAccountResponse) updates) =>
      super.copyWith(
              (message) => updates(message as SetAgentDefaultAccountResponse))
          as SetAgentDefaultAccountResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetAgentDefaultAccountResponse() / SetAgentDefaultAccountResponse.new instead')
  static SetAgentDefaultAccountResponse create() =>
      SetAgentDefaultAccountResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      SetAgentDefaultAccountResponse._();
  @$core.override
  SetAgentDefaultAccountResponse createEmptyInstance() =>
      SetAgentDefaultAccountResponse._();
  @$core.pragma('dart2js:noInline')
  static SetAgentDefaultAccountResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetAgentDefaultAccountResponse>(
          SetAgentDefaultAccountResponse.$_createMessage);
  static SetAgentDefaultAccountResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $2.AgentRow get agent => $_getN(0);
  @$pb.TagNumber(1)
  set agent($2.AgentRow value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAgent() => $_has(0);
  @$pb.TagNumber(1)
  void clearAgent() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.AgentRow ensureAgent() => $_ensure(0);

  @$pb.TagNumber(2)
  $fixnum.Int64 get appliedRev => $_getI64(1);
  @$pb.TagNumber(2)
  set appliedRev($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAppliedRev() => $_has(1);
  @$pb.TagNumber(2)
  void clearAppliedRev() => $_clearField(2);
}

/// SwitchSessionAccountRequest binds a session to a different account profile of the same agent.
/// Applies immediately when IDLE, or at the next Turn boundary (AFTER_CURRENT) / after cancel (INTERRUPT).
class SwitchSessionAccountRequest extends $pb.GeneratedMessage {
  factory SwitchSessionAccountRequest({
    $core.String? sessionId,
    $core.String? targetAccountId,
    $2.SwitchAccountMode? mode,
    $core.bool? autoResumeQueue,
    $core.bool? autoContinueAfterInterrupt,
  }) {
    final result = SwitchSessionAccountRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (targetAccountId != null) result.targetAccountId = targetAccountId;
    if (mode != null) result.mode = mode;
    if (autoResumeQueue != null) result.autoResumeQueue = autoResumeQueue;
    if (autoContinueAfterInterrupt != null)
      result.autoContinueAfterInterrupt = autoContinueAfterInterrupt;
    return result;
  }

  SwitchSessionAccountRequest._();

  factory SwitchSessionAccountRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SwitchSessionAccountRequest()..mergeFromBuffer(data, registry);
  factory SwitchSessionAccountRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SwitchSessionAccountRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SwitchSessionAccountRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SwitchSessionAccountRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'targetAccountId')
    ..aE<$2.SwitchAccountMode>(3, _omitFieldNames ? '' : 'mode',
        enumValues: $2.SwitchAccountMode.values)
    ..aOB(4, _omitFieldNames ? '' : 'autoResumeQueue')
    ..aOB(5, _omitFieldNames ? '' : 'autoContinueAfterInterrupt')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SwitchSessionAccountRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SwitchSessionAccountRequest copyWith(
          void Function(SwitchSessionAccountRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SwitchSessionAccountRequest))
          as SwitchSessionAccountRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SwitchSessionAccountRequest() / SwitchSessionAccountRequest.new instead')
  static SwitchSessionAccountRequest create() =>
      SwitchSessionAccountRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SwitchSessionAccountRequest._();
  @$core.override
  SwitchSessionAccountRequest createEmptyInstance() =>
      SwitchSessionAccountRequest._();
  @$core.pragma('dart2js:noInline')
  static SwitchSessionAccountRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SwitchSessionAccountRequest>(
          SwitchSessionAccountRequest.$_createMessage);
  static SwitchSessionAccountRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get targetAccountId => $_getSZ(1);
  @$pb.TagNumber(2)
  set targetAccountId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTargetAccountId() => $_has(1);
  @$pb.TagNumber(2)
  void clearTargetAccountId() => $_clearField(2);

  @$pb.TagNumber(3)
  $2.SwitchAccountMode get mode => $_getN(2);
  @$pb.TagNumber(3)
  set mode($2.SwitchAccountMode value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasMode() => $_has(2);
  @$pb.TagNumber(3)
  void clearMode() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get autoResumeQueue => $_getBF(3);
  @$pb.TagNumber(4)
  set autoResumeQueue($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAutoResumeQueue() => $_has(3);
  @$pb.TagNumber(4)
  void clearAutoResumeQueue() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get autoContinueAfterInterrupt => $_getBF(4);
  @$pb.TagNumber(5)
  set autoContinueAfterInterrupt($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAutoContinueAfterInterrupt() => $_has(4);
  @$pb.TagNumber(5)
  void clearAutoContinueAfterInterrupt() => $_clearField(5);
}

/// SwitchSessionAccountResponse reports the resolved continuation level and timing.
class SwitchSessionAccountResponse extends $pb.GeneratedMessage {
  factory SwitchSessionAccountResponse({
    $4.AccountSwitchMode? resolvedMode,
    $core.bool? effectiveNextTurn,
    $2.SessionDetail? detail,
    $core.String? notice,
    $fixnum.Int64? appliedRev,
  }) {
    final result = SwitchSessionAccountResponse._();
    if (resolvedMode != null) result.resolvedMode = resolvedMode;
    if (effectiveNextTurn != null) result.effectiveNextTurn = effectiveNextTurn;
    if (detail != null) result.detail = detail;
    if (notice != null) result.notice = notice;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  SwitchSessionAccountResponse._();

  factory SwitchSessionAccountResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SwitchSessionAccountResponse()..mergeFromBuffer(data, registry);
  factory SwitchSessionAccountResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SwitchSessionAccountResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SwitchSessionAccountResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SwitchSessionAccountResponse.$_createMessage)
    ..aE<$4.AccountSwitchMode>(1, _omitFieldNames ? '' : 'resolvedMode',
        enumValues: $4.AccountSwitchMode.values)
    ..aOB(2, _omitFieldNames ? '' : 'effectiveNextTurn')
    ..aOM<$2.SessionDetail>(3, _omitFieldNames ? '' : 'detail',
        subBuilder: $2.SessionDetail.$_createMessage)
    ..aOS(4, _omitFieldNames ? '' : 'notice')
    ..a<$fixnum.Int64>(
        5, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SwitchSessionAccountResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SwitchSessionAccountResponse copyWith(
          void Function(SwitchSessionAccountResponse) updates) =>
      super.copyWith(
              (message) => updates(message as SwitchSessionAccountResponse))
          as SwitchSessionAccountResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SwitchSessionAccountResponse() / SwitchSessionAccountResponse.new instead')
  static SwitchSessionAccountResponse create() =>
      SwitchSessionAccountResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      SwitchSessionAccountResponse._();
  @$core.override
  SwitchSessionAccountResponse createEmptyInstance() =>
      SwitchSessionAccountResponse._();
  @$core.pragma('dart2js:noInline')
  static SwitchSessionAccountResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SwitchSessionAccountResponse>(
          SwitchSessionAccountResponse.$_createMessage);
  static SwitchSessionAccountResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.AccountSwitchMode get resolvedMode => $_getN(0);
  @$pb.TagNumber(1)
  set resolvedMode($4.AccountSwitchMode value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasResolvedMode() => $_has(0);
  @$pb.TagNumber(1)
  void clearResolvedMode() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get effectiveNextTurn => $_getBF(1);
  @$pb.TagNumber(2)
  set effectiveNextTurn($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEffectiveNextTurn() => $_has(1);
  @$pb.TagNumber(2)
  void clearEffectiveNextTurn() => $_clearField(2);

  @$pb.TagNumber(3)
  $2.SessionDetail get detail => $_getN(2);
  @$pb.TagNumber(3)
  set detail($2.SessionDetail value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasDetail() => $_has(2);
  @$pb.TagNumber(3)
  void clearDetail() => $_clearField(3);
  @$pb.TagNumber(3)
  $2.SessionDetail ensureDetail() => $_ensure(2);

  @$pb.TagNumber(4)
  $core.String get notice => $_getSZ(3);
  @$pb.TagNumber(4)
  set notice($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasNotice() => $_has(3);
  @$pb.TagNumber(4)
  void clearNotice() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get appliedRev => $_getI64(4);
  @$pb.TagNumber(5)
  set appliedRev($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAppliedRev() => $_has(4);
  @$pb.TagNumber(5)
  void clearAppliedRev() => $_clearField(5);
}

/// RefreshAccountQuotaRequest triggers an explicit on-demand quota/health refresh for one account.
class RefreshAccountQuotaRequest extends $pb.GeneratedMessage {
  factory RefreshAccountQuotaRequest({
    $core.String? accountId,
  }) {
    final result = RefreshAccountQuotaRequest._();
    if (accountId != null) result.accountId = accountId;
    return result;
  }

  RefreshAccountQuotaRequest._();

  factory RefreshAccountQuotaRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RefreshAccountQuotaRequest()..mergeFromBuffer(data, registry);
  factory RefreshAccountQuotaRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RefreshAccountQuotaRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RefreshAccountQuotaRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: RefreshAccountQuotaRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'accountId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RefreshAccountQuotaRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RefreshAccountQuotaRequest copyWith(
          void Function(RefreshAccountQuotaRequest) updates) =>
      super.copyWith(
              (message) => updates(message as RefreshAccountQuotaRequest))
          as RefreshAccountQuotaRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RefreshAccountQuotaRequest() / RefreshAccountQuotaRequest.new instead')
  static RefreshAccountQuotaRequest create() => RefreshAccountQuotaRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RefreshAccountQuotaRequest._();
  @$core.override
  RefreshAccountQuotaRequest createEmptyInstance() =>
      RefreshAccountQuotaRequest._();
  @$core.pragma('dart2js:noInline')
  static RefreshAccountQuotaRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RefreshAccountQuotaRequest>(
          RefreshAccountQuotaRequest.$_createMessage);
  static RefreshAccountQuotaRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get accountId => $_getSZ(0);
  @$pb.TagNumber(1)
  set accountId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAccountId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAccountId() => $_clearField(1);
}

/// RefreshAccountQuotaResponse returns the refreshed AccountRow projection.
class RefreshAccountQuotaResponse extends $pb.GeneratedMessage {
  factory RefreshAccountQuotaResponse({
    $4.AccountRow? account,
    $fixnum.Int64? appliedRev,
  }) {
    final result = RefreshAccountQuotaResponse._();
    if (account != null) result.account = account;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  RefreshAccountQuotaResponse._();

  factory RefreshAccountQuotaResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RefreshAccountQuotaResponse()..mergeFromBuffer(data, registry);
  factory RefreshAccountQuotaResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RefreshAccountQuotaResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RefreshAccountQuotaResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: RefreshAccountQuotaResponse.$_createMessage)
    ..aOM<$4.AccountRow>(1, _omitFieldNames ? '' : 'account',
        subBuilder: $4.AccountRow.$_createMessage)
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RefreshAccountQuotaResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RefreshAccountQuotaResponse copyWith(
          void Function(RefreshAccountQuotaResponse) updates) =>
      super.copyWith(
              (message) => updates(message as RefreshAccountQuotaResponse))
          as RefreshAccountQuotaResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RefreshAccountQuotaResponse() / RefreshAccountQuotaResponse.new instead')
  static RefreshAccountQuotaResponse create() =>
      RefreshAccountQuotaResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      RefreshAccountQuotaResponse._();
  @$core.override
  RefreshAccountQuotaResponse createEmptyInstance() =>
      RefreshAccountQuotaResponse._();
  @$core.pragma('dart2js:noInline')
  static RefreshAccountQuotaResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RefreshAccountQuotaResponse>(
          RefreshAccountQuotaResponse.$_createMessage);
  static RefreshAccountQuotaResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.AccountRow get account => $_getN(0);
  @$pb.TagNumber(1)
  set account($4.AccountRow value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAccount() => $_has(0);
  @$pb.TagNumber(1)
  void clearAccount() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.AccountRow ensureAccount() => $_ensure(0);

  @$pb.TagNumber(2)
  $fixnum.Int64 get appliedRev => $_getI64(1);
  @$pb.TagNumber(2)
  set appliedRev($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAppliedRev() => $_has(1);
  @$pb.TagNumber(2)
  void clearAppliedRev() => $_clearField(2);
}

/// GetUsageStatsRequest queries gateway usage_ledger/usage_daily analytics across agents and accounts.
class GetUsageStatsRequest extends $pb.GeneratedMessage {
  factory GetUsageStatsRequest({
    $core.String? range,
    $core.String? agentIdFilter,
    $core.String? accountIdFilter,
  }) {
    final result = GetUsageStatsRequest._();
    if (range != null) result.range = range;
    if (agentIdFilter != null) result.agentIdFilter = agentIdFilter;
    if (accountIdFilter != null) result.accountIdFilter = accountIdFilter;
    return result;
  }

  GetUsageStatsRequest._();

  factory GetUsageStatsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetUsageStatsRequest()..mergeFromBuffer(data, registry);
  factory GetUsageStatsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetUsageStatsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetUsageStatsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: GetUsageStatsRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'range')
    ..aOS(2, _omitFieldNames ? '' : 'agentIdFilter')
    ..aOS(3, _omitFieldNames ? '' : 'accountIdFilter')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetUsageStatsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetUsageStatsRequest copyWith(void Function(GetUsageStatsRequest) updates) =>
      super.copyWith((message) => updates(message as GetUsageStatsRequest))
          as GetUsageStatsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetUsageStatsRequest() / GetUsageStatsRequest.new instead')
  static GetUsageStatsRequest create() => GetUsageStatsRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetUsageStatsRequest._();
  @$core.override
  GetUsageStatsRequest createEmptyInstance() => GetUsageStatsRequest._();
  @$core.pragma('dart2js:noInline')
  static GetUsageStatsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetUsageStatsRequest>(
          GetUsageStatsRequest.$_createMessage);
  static GetUsageStatsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get range => $_getSZ(0);
  @$pb.TagNumber(1)
  set range($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRange() => $_has(0);
  @$pb.TagNumber(1)
  void clearRange() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get agentIdFilter => $_getSZ(1);
  @$pb.TagNumber(2)
  set agentIdFilter($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAgentIdFilter() => $_has(1);
  @$pb.TagNumber(2)
  void clearAgentIdFilter() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get accountIdFilter => $_getSZ(2);
  @$pb.TagNumber(3)
  set accountIdFilter($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAccountIdFilter() => $_has(2);
  @$pb.TagNumber(3)
  void clearAccountIdFilter() => $_clearField(3);
}

/// GetUsageStatsResponse returns the aggregated UsageStatsReport.
class GetUsageStatsResponse extends $pb.GeneratedMessage {
  factory GetUsageStatsResponse({
    $0.UsageStatsReport? report,
  }) {
    final result = GetUsageStatsResponse._();
    if (report != null) result.report = report;
    return result;
  }

  GetUsageStatsResponse._();

  factory GetUsageStatsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetUsageStatsResponse()..mergeFromBuffer(data, registry);
  factory GetUsageStatsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetUsageStatsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetUsageStatsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: GetUsageStatsResponse.$_createMessage)
    ..aOM<$0.UsageStatsReport>(1, _omitFieldNames ? '' : 'report',
        subBuilder: $0.UsageStatsReport.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetUsageStatsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetUsageStatsResponse copyWith(
          void Function(GetUsageStatsResponse) updates) =>
      super.copyWith((message) => updates(message as GetUsageStatsResponse))
          as GetUsageStatsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetUsageStatsResponse() / GetUsageStatsResponse.new instead')
  static GetUsageStatsResponse create() => GetUsageStatsResponse._();
  static $pb.GeneratedMessage $_createMessage() => GetUsageStatsResponse._();
  @$core.override
  GetUsageStatsResponse createEmptyInstance() => GetUsageStatsResponse._();
  @$core.pragma('dart2js:noInline')
  static GetUsageStatsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetUsageStatsResponse>(
          GetUsageStatsResponse.$_createMessage);
  static GetUsageStatsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $0.UsageStatsReport get report => $_getN(0);
  @$pb.TagNumber(1)
  set report($0.UsageStatsReport value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasReport() => $_has(0);
  @$pb.TagNumber(1)
  void clearReport() => $_clearField(1);
  @$pb.TagNumber(1)
  $0.UsageStatsReport ensureReport() => $_ensure(0);
}

/// ListAutomationsRequest retrieves host-level automation/sidecar descriptors across drivers.
class ListAutomationsRequest extends $pb.GeneratedMessage {
  factory ListAutomationsRequest({
    $core.String? agentIdFilter,
  }) {
    final result = ListAutomationsRequest._();
    if (agentIdFilter != null) result.agentIdFilter = agentIdFilter;
    return result;
  }

  ListAutomationsRequest._();

  factory ListAutomationsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAutomationsRequest()..mergeFromBuffer(data, registry);
  factory ListAutomationsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAutomationsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListAutomationsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ListAutomationsRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'agentIdFilter')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAutomationsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAutomationsRequest copyWith(
          void Function(ListAutomationsRequest) updates) =>
      super.copyWith((message) => updates(message as ListAutomationsRequest))
          as ListAutomationsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListAutomationsRequest() / ListAutomationsRequest.new instead')
  static ListAutomationsRequest create() => ListAutomationsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListAutomationsRequest._();
  @$core.override
  ListAutomationsRequest createEmptyInstance() => ListAutomationsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListAutomationsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListAutomationsRequest>(
          ListAutomationsRequest.$_createMessage);
  static ListAutomationsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get agentIdFilter => $_getSZ(0);
  @$pb.TagNumber(1)
  set agentIdFilter($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAgentIdFilter() => $_has(0);
  @$pb.TagNumber(1)
  void clearAgentIdFilter() => $_clearField(1);
}

/// ListAutomationsResponse returns all discovered AutomationJob entries.
class ListAutomationsResponse extends $pb.GeneratedMessage {
  factory ListAutomationsResponse({
    $core.Iterable<$2.AutomationJob>? jobs,
  }) {
    final result = ListAutomationsResponse._();
    if (jobs != null) result.jobs.addAll(jobs);
    return result;
  }

  ListAutomationsResponse._();

  factory ListAutomationsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAutomationsResponse()..mergeFromBuffer(data, registry);
  factory ListAutomationsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAutomationsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListAutomationsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ListAutomationsResponse.$_createMessage)
    ..pPM<$2.AutomationJob>(1, _omitFieldNames ? '' : 'jobs',
        subBuilder: $2.AutomationJob.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAutomationsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAutomationsResponse copyWith(
          void Function(ListAutomationsResponse) updates) =>
      super.copyWith((message) => updates(message as ListAutomationsResponse))
          as ListAutomationsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListAutomationsResponse() / ListAutomationsResponse.new instead')
  static ListAutomationsResponse create() => ListAutomationsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListAutomationsResponse._();
  @$core.override
  ListAutomationsResponse createEmptyInstance() => ListAutomationsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListAutomationsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListAutomationsResponse>(
          ListAutomationsResponse.$_createMessage);
  static ListAutomationsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$2.AutomationJob> get jobs => $_getList(0);
}

/// TriggerAutomationRequest safely triggers a non-protected scheduled automation to run once.
class TriggerAutomationRequest extends $pb.GeneratedMessage {
  factory TriggerAutomationRequest({
    $core.String? automationId,
    $core.String? agentId,
  }) {
    final result = TriggerAutomationRequest._();
    if (automationId != null) result.automationId = automationId;
    if (agentId != null) result.agentId = agentId;
    return result;
  }

  TriggerAutomationRequest._();

  factory TriggerAutomationRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TriggerAutomationRequest()..mergeFromBuffer(data, registry);
  factory TriggerAutomationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TriggerAutomationRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'TriggerAutomationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: TriggerAutomationRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'automationId')
    ..aOS(2, _omitFieldNames ? '' : 'agentId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TriggerAutomationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TriggerAutomationRequest copyWith(
          void Function(TriggerAutomationRequest) updates) =>
      super.copyWith((message) => updates(message as TriggerAutomationRequest))
          as TriggerAutomationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use TriggerAutomationRequest() / TriggerAutomationRequest.new instead')
  static TriggerAutomationRequest create() => TriggerAutomationRequest._();
  static $pb.GeneratedMessage $_createMessage() => TriggerAutomationRequest._();
  @$core.override
  TriggerAutomationRequest createEmptyInstance() =>
      TriggerAutomationRequest._();
  @$core.pragma('dart2js:noInline')
  static TriggerAutomationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<TriggerAutomationRequest>(
          TriggerAutomationRequest.$_createMessage);
  static TriggerAutomationRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get automationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set automationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAutomationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAutomationId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get agentId => $_getSZ(1);
  @$pb.TagNumber(2)
  set agentId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAgentId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAgentId() => $_clearField(2);
}

/// TriggerAutomationResponse returns the newly spawned run session_id.
class TriggerAutomationResponse extends $pb.GeneratedMessage {
  factory TriggerAutomationResponse({
    $core.String? automationId,
    $core.String? sessionId,
  }) {
    final result = TriggerAutomationResponse._();
    if (automationId != null) result.automationId = automationId;
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  TriggerAutomationResponse._();

  factory TriggerAutomationResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TriggerAutomationResponse()..mergeFromBuffer(data, registry);
  factory TriggerAutomationResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TriggerAutomationResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'TriggerAutomationResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: TriggerAutomationResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'automationId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TriggerAutomationResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TriggerAutomationResponse copyWith(
          void Function(TriggerAutomationResponse) updates) =>
      super.copyWith((message) => updates(message as TriggerAutomationResponse))
          as TriggerAutomationResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use TriggerAutomationResponse() / TriggerAutomationResponse.new instead')
  static TriggerAutomationResponse create() => TriggerAutomationResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      TriggerAutomationResponse._();
  @$core.override
  TriggerAutomationResponse createEmptyInstance() =>
      TriggerAutomationResponse._();
  @$core.pragma('dart2js:noInline')
  static TriggerAutomationResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<TriggerAutomationResponse>(
          TriggerAutomationResponse.$_createMessage);
  static TriggerAutomationResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get automationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set automationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAutomationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAutomationId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionId() => $_clearField(2);
}

/// GetSubagentGraphRequest retrieves the multi-agent collaboration topology and recent board messages.
class GetSubagentGraphRequest extends $pb.GeneratedMessage {
  factory GetSubagentGraphRequest({
    $core.String? sessionId,
    $core.int? boardLimit,
  }) {
    final result = GetSubagentGraphRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (boardLimit != null) result.boardLimit = boardLimit;
    return result;
  }

  GetSubagentGraphRequest._();

  factory GetSubagentGraphRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSubagentGraphRequest()..mergeFromBuffer(data, registry);
  factory GetSubagentGraphRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSubagentGraphRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSubagentGraphRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: GetSubagentGraphRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aI(2, _omitFieldNames ? '' : 'boardLimit')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSubagentGraphRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSubagentGraphRequest copyWith(
          void Function(GetSubagentGraphRequest) updates) =>
      super.copyWith((message) => updates(message as GetSubagentGraphRequest))
          as GetSubagentGraphRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetSubagentGraphRequest() / GetSubagentGraphRequest.new instead')
  static GetSubagentGraphRequest create() => GetSubagentGraphRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetSubagentGraphRequest._();
  @$core.override
  GetSubagentGraphRequest createEmptyInstance() => GetSubagentGraphRequest._();
  @$core.pragma('dart2js:noInline')
  static GetSubagentGraphRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetSubagentGraphRequest>(
          GetSubagentGraphRequest.$_createMessage);
  static GetSubagentGraphRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.int get boardLimit => $_getIZ(1);
  @$pb.TagNumber(2)
  set boardLimit($core.int value) => $_setSignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasBoardLimit() => $_has(1);
  @$pb.TagNumber(2)
  void clearBoardLimit() => $_clearField(2);
}

/// GetSubagentGraphResponse returns the normalized SubagentGraph.
class GetSubagentGraphResponse extends $pb.GeneratedMessage {
  factory GetSubagentGraphResponse({
    $0.SubagentGraph? graph,
  }) {
    final result = GetSubagentGraphResponse._();
    if (graph != null) result.graph = graph;
    return result;
  }

  GetSubagentGraphResponse._();

  factory GetSubagentGraphResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSubagentGraphResponse()..mergeFromBuffer(data, registry);
  factory GetSubagentGraphResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSubagentGraphResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSubagentGraphResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: GetSubagentGraphResponse.$_createMessage)
    ..aOM<$0.SubagentGraph>(1, _omitFieldNames ? '' : 'graph',
        subBuilder: $0.SubagentGraph.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSubagentGraphResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSubagentGraphResponse copyWith(
          void Function(GetSubagentGraphResponse) updates) =>
      super.copyWith((message) => updates(message as GetSubagentGraphResponse))
          as GetSubagentGraphResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetSubagentGraphResponse() / GetSubagentGraphResponse.new instead')
  static GetSubagentGraphResponse create() => GetSubagentGraphResponse._();
  static $pb.GeneratedMessage $_createMessage() => GetSubagentGraphResponse._();
  @$core.override
  GetSubagentGraphResponse createEmptyInstance() =>
      GetSubagentGraphResponse._();
  @$core.pragma('dart2js:noInline')
  static GetSubagentGraphResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetSubagentGraphResponse>(
          GetSubagentGraphResponse.$_createMessage);
  static GetSubagentGraphResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $0.SubagentGraph get graph => $_getN(0);
  @$pb.TagNumber(1)
  set graph($0.SubagentGraph value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasGraph() => $_has(0);
  @$pb.TagNumber(1)
  void clearGraph() => $_clearField(1);
  @$pb.TagNumber(1)
  $0.SubagentGraph ensureGraph() => $_ensure(0);
}

/// PrepareFileAccessRequest authorizes and inspects a workspace/artifact/inbox file for
/// zero-trust read-only preview or chunked download.
class PrepareFileAccessRequest extends $pb.GeneratedMessage {
  factory PrepareFileAccessRequest({
    $core.String? sessionId,
    $core.String? path,
  }) {
    final result = PrepareFileAccessRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (path != null) result.path = path;
    return result;
  }

  PrepareFileAccessRequest._();

  factory PrepareFileAccessRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PrepareFileAccessRequest()..mergeFromBuffer(data, registry);
  factory PrepareFileAccessRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PrepareFileAccessRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PrepareFileAccessRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: PrepareFileAccessRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'path')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareFileAccessRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareFileAccessRequest copyWith(
          void Function(PrepareFileAccessRequest) updates) =>
      super.copyWith((message) => updates(message as PrepareFileAccessRequest))
          as PrepareFileAccessRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PrepareFileAccessRequest() / PrepareFileAccessRequest.new instead')
  static PrepareFileAccessRequest create() => PrepareFileAccessRequest._();
  static $pb.GeneratedMessage $_createMessage() => PrepareFileAccessRequest._();
  @$core.override
  PrepareFileAccessRequest createEmptyInstance() =>
      PrepareFileAccessRequest._();
  @$core.pragma('dart2js:noInline')
  static PrepareFileAccessRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PrepareFileAccessRequest>(
          PrepareFileAccessRequest.$_createMessage);
  static PrepareFileAccessRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get path => $_getSZ(1);
  @$pb.TagNumber(2)
  set path($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPath() => $_has(1);
  @$pb.TagNumber(2)
  void clearPath() => $_clearField(2);
}

/// PrepareFileAccessResponse returns file metadata, optional inline text preview, and streaming blob_id.
class PrepareFileAccessResponse extends $pb.GeneratedMessage {
  factory PrepareFileAccessResponse({
    $core.String? name,
    $core.String? resolvedPath,
    $fixnum.Int64? sizeBytes,
    $core.String? mimeType,
    $core.bool? isText,
    $core.bool? isImage,
    $core.bool? canPreview,
    $core.String? blobId,
    $core.String? previewText,
  }) {
    final result = PrepareFileAccessResponse._();
    if (name != null) result.name = name;
    if (resolvedPath != null) result.resolvedPath = resolvedPath;
    if (sizeBytes != null) result.sizeBytes = sizeBytes;
    if (mimeType != null) result.mimeType = mimeType;
    if (isText != null) result.isText = isText;
    if (isImage != null) result.isImage = isImage;
    if (canPreview != null) result.canPreview = canPreview;
    if (blobId != null) result.blobId = blobId;
    if (previewText != null) result.previewText = previewText;
    return result;
  }

  PrepareFileAccessResponse._();

  factory PrepareFileAccessResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PrepareFileAccessResponse()..mergeFromBuffer(data, registry);
  factory PrepareFileAccessResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PrepareFileAccessResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PrepareFileAccessResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: PrepareFileAccessResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'name')
    ..aOS(2, _omitFieldNames ? '' : 'resolvedPath')
    ..aInt64(3, _omitFieldNames ? '' : 'sizeBytes')
    ..aOS(4, _omitFieldNames ? '' : 'mimeType')
    ..aOB(5, _omitFieldNames ? '' : 'isText')
    ..aOB(6, _omitFieldNames ? '' : 'isImage')
    ..aOB(7, _omitFieldNames ? '' : 'canPreview')
    ..aOS(8, _omitFieldNames ? '' : 'blobId')
    ..aOS(9, _omitFieldNames ? '' : 'previewText')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareFileAccessResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareFileAccessResponse copyWith(
          void Function(PrepareFileAccessResponse) updates) =>
      super.copyWith((message) => updates(message as PrepareFileAccessResponse))
          as PrepareFileAccessResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PrepareFileAccessResponse() / PrepareFileAccessResponse.new instead')
  static PrepareFileAccessResponse create() => PrepareFileAccessResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      PrepareFileAccessResponse._();
  @$core.override
  PrepareFileAccessResponse createEmptyInstance() =>
      PrepareFileAccessResponse._();
  @$core.pragma('dart2js:noInline')
  static PrepareFileAccessResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PrepareFileAccessResponse>(
          PrepareFileAccessResponse.$_createMessage);
  static PrepareFileAccessResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get name => $_getSZ(0);
  @$pb.TagNumber(1)
  set name($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasName() => $_has(0);
  @$pb.TagNumber(1)
  void clearName() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get resolvedPath => $_getSZ(1);
  @$pb.TagNumber(2)
  set resolvedPath($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasResolvedPath() => $_has(1);
  @$pb.TagNumber(2)
  void clearResolvedPath() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get sizeBytes => $_getI64(2);
  @$pb.TagNumber(3)
  set sizeBytes($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSizeBytes() => $_has(2);
  @$pb.TagNumber(3)
  void clearSizeBytes() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get mimeType => $_getSZ(3);
  @$pb.TagNumber(4)
  set mimeType($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasMimeType() => $_has(3);
  @$pb.TagNumber(4)
  void clearMimeType() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get isText => $_getBF(4);
  @$pb.TagNumber(5)
  set isText($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasIsText() => $_has(4);
  @$pb.TagNumber(5)
  void clearIsText() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get isImage => $_getBF(5);
  @$pb.TagNumber(6)
  set isImage($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasIsImage() => $_has(5);
  @$pb.TagNumber(6)
  void clearIsImage() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.bool get canPreview => $_getBF(6);
  @$pb.TagNumber(7)
  set canPreview($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasCanPreview() => $_has(6);
  @$pb.TagNumber(7)
  void clearCanPreview() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get blobId => $_getSZ(7);
  @$pb.TagNumber(8)
  set blobId($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasBlobId() => $_has(7);
  @$pb.TagNumber(8)
  void clearBlobId() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get previewText => $_getSZ(8);
  @$pb.TagNumber(9)
  set previewText($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasPreviewText() => $_has(8);
  @$pb.TagNumber(9)
  void clearPreviewText() => $_clearField(9);
}

/// ReadFileChunkRequest reads a byte slice from an authorized file path directly (useful for large logs/files).
class ReadFileChunkRequest extends $pb.GeneratedMessage {
  factory ReadFileChunkRequest({
    $core.String? sessionId,
    $core.String? path,
    $fixnum.Int64? offset,
    $core.int? maxBytes,
  }) {
    final result = ReadFileChunkRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (path != null) result.path = path;
    if (offset != null) result.offset = offset;
    if (maxBytes != null) result.maxBytes = maxBytes;
    return result;
  }

  ReadFileChunkRequest._();

  factory ReadFileChunkRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ReadFileChunkRequest()..mergeFromBuffer(data, registry);
  factory ReadFileChunkRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ReadFileChunkRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ReadFileChunkRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ReadFileChunkRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'path')
    ..a<$fixnum.Int64>(3, _omitFieldNames ? '' : 'offset', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aI(4, _omitFieldNames ? '' : 'maxBytes', fieldType: $pb.PbFieldType.OU3)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReadFileChunkRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReadFileChunkRequest copyWith(void Function(ReadFileChunkRequest) updates) =>
      super.copyWith((message) => updates(message as ReadFileChunkRequest))
          as ReadFileChunkRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ReadFileChunkRequest() / ReadFileChunkRequest.new instead')
  static ReadFileChunkRequest create() => ReadFileChunkRequest._();
  static $pb.GeneratedMessage $_createMessage() => ReadFileChunkRequest._();
  @$core.override
  ReadFileChunkRequest createEmptyInstance() => ReadFileChunkRequest._();
  @$core.pragma('dart2js:noInline')
  static ReadFileChunkRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ReadFileChunkRequest>(
          ReadFileChunkRequest.$_createMessage);
  static ReadFileChunkRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get path => $_getSZ(1);
  @$pb.TagNumber(2)
  set path($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPath() => $_has(1);
  @$pb.TagNumber(2)
  void clearPath() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get offset => $_getI64(2);
  @$pb.TagNumber(3)
  set offset($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasOffset() => $_has(2);
  @$pb.TagNumber(3)
  void clearOffset() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.int get maxBytes => $_getIZ(3);
  @$pb.TagNumber(4)
  set maxBytes($core.int value) => $_setUnsignedInt32(3, value);
  @$pb.TagNumber(4)
  $core.bool hasMaxBytes() => $_has(3);
  @$pb.TagNumber(4)
  void clearMaxBytes() => $_clearField(4);
}

/// ReadFileChunkResponse returns one chunk of an authorized file along with EOF metadata.
class ReadFileChunkResponse extends $pb.GeneratedMessage {
  factory ReadFileChunkResponse({
    $core.String? resolvedPath,
    $core.String? mimeType,
    $core.List<$core.int>? data,
    $fixnum.Int64? totalSize,
    $fixnum.Int64? nextOffset,
    $core.bool? eof,
  }) {
    final result = ReadFileChunkResponse._();
    if (resolvedPath != null) result.resolvedPath = resolvedPath;
    if (mimeType != null) result.mimeType = mimeType;
    if (data != null) result.data = data;
    if (totalSize != null) result.totalSize = totalSize;
    if (nextOffset != null) result.nextOffset = nextOffset;
    if (eof != null) result.eof = eof;
    return result;
  }

  ReadFileChunkResponse._();

  factory ReadFileChunkResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ReadFileChunkResponse()..mergeFromBuffer(data, registry);
  factory ReadFileChunkResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ReadFileChunkResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ReadFileChunkResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ReadFileChunkResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'resolvedPath')
    ..aOS(2, _omitFieldNames ? '' : 'mimeType')
    ..a<$core.List<$core.int>>(
        3, _omitFieldNames ? '' : 'data', $pb.PbFieldType.OY)
    ..a<$fixnum.Int64>(
        4, _omitFieldNames ? '' : 'totalSize', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..a<$fixnum.Int64>(
        5, _omitFieldNames ? '' : 'nextOffset', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOB(6, _omitFieldNames ? '' : 'eof')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReadFileChunkResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReadFileChunkResponse copyWith(
          void Function(ReadFileChunkResponse) updates) =>
      super.copyWith((message) => updates(message as ReadFileChunkResponse))
          as ReadFileChunkResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ReadFileChunkResponse() / ReadFileChunkResponse.new instead')
  static ReadFileChunkResponse create() => ReadFileChunkResponse._();
  static $pb.GeneratedMessage $_createMessage() => ReadFileChunkResponse._();
  @$core.override
  ReadFileChunkResponse createEmptyInstance() => ReadFileChunkResponse._();
  @$core.pragma('dart2js:noInline')
  static ReadFileChunkResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ReadFileChunkResponse>(
          ReadFileChunkResponse.$_createMessage);
  static ReadFileChunkResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get resolvedPath => $_getSZ(0);
  @$pb.TagNumber(1)
  set resolvedPath($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasResolvedPath() => $_has(0);
  @$pb.TagNumber(1)
  void clearResolvedPath() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get mimeType => $_getSZ(1);
  @$pb.TagNumber(2)
  set mimeType($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasMimeType() => $_has(1);
  @$pb.TagNumber(2)
  void clearMimeType() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.List<$core.int> get data => $_getN(2);
  @$pb.TagNumber(3)
  set data($core.List<$core.int> value) => $_setBytes(2, value);
  @$pb.TagNumber(3)
  $core.bool hasData() => $_has(2);
  @$pb.TagNumber(3)
  void clearData() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get totalSize => $_getI64(3);
  @$pb.TagNumber(4)
  set totalSize($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTotalSize() => $_has(3);
  @$pb.TagNumber(4)
  void clearTotalSize() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get nextOffset => $_getI64(4);
  @$pb.TagNumber(5)
  set nextOffset($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasNextOffset() => $_has(4);
  @$pb.TagNumber(5)
  void clearNextOffset() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get eof => $_getBF(5);
  @$pb.TagNumber(6)
  set eof($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasEof() => $_has(5);
  @$pb.TagNumber(6)
  void clearEof() => $_clearField(6);
}

/// GetImageThumbnailRequest requests a downscaled compact binary thumbnail for an authorized image.
class GetImageThumbnailRequest extends $pb.GeneratedMessage {
  factory GetImageThumbnailRequest({
    $core.String? sessionId,
    $core.String? path,
    $core.int? maxDim,
  }) {
    final result = GetImageThumbnailRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (path != null) result.path = path;
    if (maxDim != null) result.maxDim = maxDim;
    return result;
  }

  GetImageThumbnailRequest._();

  factory GetImageThumbnailRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetImageThumbnailRequest()..mergeFromBuffer(data, registry);
  factory GetImageThumbnailRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetImageThumbnailRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetImageThumbnailRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: GetImageThumbnailRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'path')
    ..aI(3, _omitFieldNames ? '' : 'maxDim')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetImageThumbnailRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetImageThumbnailRequest copyWith(
          void Function(GetImageThumbnailRequest) updates) =>
      super.copyWith((message) => updates(message as GetImageThumbnailRequest))
          as GetImageThumbnailRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetImageThumbnailRequest() / GetImageThumbnailRequest.new instead')
  static GetImageThumbnailRequest create() => GetImageThumbnailRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetImageThumbnailRequest._();
  @$core.override
  GetImageThumbnailRequest createEmptyInstance() =>
      GetImageThumbnailRequest._();
  @$core.pragma('dart2js:noInline')
  static GetImageThumbnailRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetImageThumbnailRequest>(
          GetImageThumbnailRequest.$_createMessage);
  static GetImageThumbnailRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get path => $_getSZ(1);
  @$pb.TagNumber(2)
  set path($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPath() => $_has(1);
  @$pb.TagNumber(2)
  void clearPath() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get maxDim => $_getIZ(2);
  @$pb.TagNumber(3)
  set maxDim($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasMaxDim() => $_has(2);
  @$pb.TagNumber(3)
  void clearMaxDim() => $_clearField(3);
}

/// GetImageThumbnailResponse returns raw thumbnail bytes directly (zero Base64 bloat).
class GetImageThumbnailResponse extends $pb.GeneratedMessage {
  factory GetImageThumbnailResponse({
    $core.String? mimeType,
    $core.List<$core.int>? thumbnailData,
    $core.int? width,
    $core.int? height,
    $core.String? fallbackBlobId,
  }) {
    final result = GetImageThumbnailResponse._();
    if (mimeType != null) result.mimeType = mimeType;
    if (thumbnailData != null) result.thumbnailData = thumbnailData;
    if (width != null) result.width = width;
    if (height != null) result.height = height;
    if (fallbackBlobId != null) result.fallbackBlobId = fallbackBlobId;
    return result;
  }

  GetImageThumbnailResponse._();

  factory GetImageThumbnailResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetImageThumbnailResponse()..mergeFromBuffer(data, registry);
  factory GetImageThumbnailResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetImageThumbnailResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetImageThumbnailResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: GetImageThumbnailResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'mimeType')
    ..a<$core.List<$core.int>>(
        2, _omitFieldNames ? '' : 'thumbnailData', $pb.PbFieldType.OY)
    ..aI(3, _omitFieldNames ? '' : 'width')
    ..aI(4, _omitFieldNames ? '' : 'height')
    ..aOS(5, _omitFieldNames ? '' : 'fallbackBlobId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetImageThumbnailResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetImageThumbnailResponse copyWith(
          void Function(GetImageThumbnailResponse) updates) =>
      super.copyWith((message) => updates(message as GetImageThumbnailResponse))
          as GetImageThumbnailResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetImageThumbnailResponse() / GetImageThumbnailResponse.new instead')
  static GetImageThumbnailResponse create() => GetImageThumbnailResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetImageThumbnailResponse._();
  @$core.override
  GetImageThumbnailResponse createEmptyInstance() =>
      GetImageThumbnailResponse._();
  @$core.pragma('dart2js:noInline')
  static GetImageThumbnailResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetImageThumbnailResponse>(
          GetImageThumbnailResponse.$_createMessage);
  static GetImageThumbnailResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get mimeType => $_getSZ(0);
  @$pb.TagNumber(1)
  set mimeType($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasMimeType() => $_has(0);
  @$pb.TagNumber(1)
  void clearMimeType() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.List<$core.int> get thumbnailData => $_getN(1);
  @$pb.TagNumber(2)
  set thumbnailData($core.List<$core.int> value) => $_setBytes(1, value);
  @$pb.TagNumber(2)
  $core.bool hasThumbnailData() => $_has(1);
  @$pb.TagNumber(2)
  void clearThumbnailData() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get width => $_getIZ(2);
  @$pb.TagNumber(3)
  set width($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasWidth() => $_has(2);
  @$pb.TagNumber(3)
  void clearWidth() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.int get height => $_getIZ(3);
  @$pb.TagNumber(4)
  set height($core.int value) => $_setSignedInt32(3, value);
  @$pb.TagNumber(4)
  $core.bool hasHeight() => $_has(3);
  @$pb.TagNumber(4)
  void clearHeight() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get fallbackBlobId => $_getSZ(4);
  @$pb.TagNumber(5)
  set fallbackBlobId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasFallbackBlobId() => $_has(4);
  @$pb.TagNumber(5)
  void clearFallbackBlobId() => $_clearField(5);
}

/// FetchBlobRequest retrieves chunked large payloads (logs, full diffs, artifacts, files, images).
class FetchBlobRequest extends $pb.GeneratedMessage {
  factory FetchBlobRequest({
    $core.String? sessionId,
    $core.String? blobId,
    $fixnum.Int64? offset,
    $core.int? maxBytes,
  }) {
    final result = FetchBlobRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (blobId != null) result.blobId = blobId;
    if (offset != null) result.offset = offset;
    if (maxBytes != null) result.maxBytes = maxBytes;
    return result;
  }

  FetchBlobRequest._();

  factory FetchBlobRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FetchBlobRequest()..mergeFromBuffer(data, registry);
  factory FetchBlobRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FetchBlobRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FetchBlobRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: FetchBlobRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'blobId')
    ..a<$fixnum.Int64>(3, _omitFieldNames ? '' : 'offset', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aI(4, _omitFieldNames ? '' : 'maxBytes', fieldType: $pb.PbFieldType.OU3)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FetchBlobRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FetchBlobRequest copyWith(void Function(FetchBlobRequest) updates) =>
      super.copyWith((message) => updates(message as FetchBlobRequest))
          as FetchBlobRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use FetchBlobRequest() / FetchBlobRequest.new instead')
  static FetchBlobRequest create() => FetchBlobRequest._();
  static $pb.GeneratedMessage $_createMessage() => FetchBlobRequest._();
  @$core.override
  FetchBlobRequest createEmptyInstance() => FetchBlobRequest._();
  @$core.pragma('dart2js:noInline')
  static FetchBlobRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<FetchBlobRequest>(
          FetchBlobRequest.$_createMessage);
  static FetchBlobRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get blobId => $_getSZ(1);
  @$pb.TagNumber(2)
  set blobId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasBlobId() => $_has(1);
  @$pb.TagNumber(2)
  void clearBlobId() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get offset => $_getI64(2);
  @$pb.TagNumber(3)
  set offset($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasOffset() => $_has(2);
  @$pb.TagNumber(3)
  void clearOffset() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.int get maxBytes => $_getIZ(3);
  @$pb.TagNumber(4)
  set maxBytes($core.int value) => $_setUnsignedInt32(3, value);
  @$pb.TagNumber(4)
  $core.bool hasMaxBytes() => $_has(3);
  @$pb.TagNumber(4)
  void clearMaxBytes() => $_clearField(4);
}

/// FetchBlobResponse returns a slice of blob bytes for paginated retrieval.
class FetchBlobResponse extends $pb.GeneratedMessage {
  factory FetchBlobResponse({
    $core.String? blobId,
    $core.String? mimeType,
    $core.List<$core.int>? data,
    $fixnum.Int64? totalSize,
    $fixnum.Int64? nextOffset,
    $core.bool? eof,
  }) {
    final result = FetchBlobResponse._();
    if (blobId != null) result.blobId = blobId;
    if (mimeType != null) result.mimeType = mimeType;
    if (data != null) result.data = data;
    if (totalSize != null) result.totalSize = totalSize;
    if (nextOffset != null) result.nextOffset = nextOffset;
    if (eof != null) result.eof = eof;
    return result;
  }

  FetchBlobResponse._();

  factory FetchBlobResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FetchBlobResponse()..mergeFromBuffer(data, registry);
  factory FetchBlobResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FetchBlobResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FetchBlobResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: FetchBlobResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'blobId')
    ..aOS(2, _omitFieldNames ? '' : 'mimeType')
    ..a<$core.List<$core.int>>(
        3, _omitFieldNames ? '' : 'data', $pb.PbFieldType.OY)
    ..a<$fixnum.Int64>(
        4, _omitFieldNames ? '' : 'totalSize', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..a<$fixnum.Int64>(
        5, _omitFieldNames ? '' : 'nextOffset', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOB(6, _omitFieldNames ? '' : 'eof')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FetchBlobResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FetchBlobResponse copyWith(void Function(FetchBlobResponse) updates) =>
      super.copyWith((message) => updates(message as FetchBlobResponse))
          as FetchBlobResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use FetchBlobResponse() / FetchBlobResponse.new instead')
  static FetchBlobResponse create() => FetchBlobResponse._();
  static $pb.GeneratedMessage $_createMessage() => FetchBlobResponse._();
  @$core.override
  FetchBlobResponse createEmptyInstance() => FetchBlobResponse._();
  @$core.pragma('dart2js:noInline')
  static FetchBlobResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<FetchBlobResponse>(
          FetchBlobResponse.$_createMessage);
  static FetchBlobResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get blobId => $_getSZ(0);
  @$pb.TagNumber(1)
  set blobId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasBlobId() => $_has(0);
  @$pb.TagNumber(1)
  void clearBlobId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get mimeType => $_getSZ(1);
  @$pb.TagNumber(2)
  set mimeType($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasMimeType() => $_has(1);
  @$pb.TagNumber(2)
  void clearMimeType() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.List<$core.int> get data => $_getN(2);
  @$pb.TagNumber(3)
  set data($core.List<$core.int> value) => $_setBytes(2, value);
  @$pb.TagNumber(3)
  $core.bool hasData() => $_has(2);
  @$pb.TagNumber(3)
  void clearData() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get totalSize => $_getI64(3);
  @$pb.TagNumber(4)
  set totalSize($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTotalSize() => $_has(3);
  @$pb.TagNumber(4)
  void clearTotalSize() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get nextOffset => $_getI64(4);
  @$pb.TagNumber(5)
  set nextOffset($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasNextOffset() => $_has(4);
  @$pb.TagNumber(5)
  void clearNextOffset() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get eof => $_getBF(5);
  @$pb.TagNumber(6)
  set eof($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasEof() => $_has(5);
  @$pb.TagNumber(6)
  void clearEof() => $_clearField(6);
}

/// UploadBlobChunkRequest streams one chunk of a client attachment over the E2EE transport.
class UploadBlobChunkRequest extends $pb.GeneratedMessage {
  factory UploadBlobChunkRequest({
    $core.String? uploadId,
    $core.String? sessionId,
    $core.String? filename,
    $core.String? mimeType,
    $fixnum.Int64? totalSizeBytes,
    $fixnum.Int64? offset,
    $core.List<$core.int>? data,
    $core.bool? isLast,
  }) {
    final result = UploadBlobChunkRequest._();
    if (uploadId != null) result.uploadId = uploadId;
    if (sessionId != null) result.sessionId = sessionId;
    if (filename != null) result.filename = filename;
    if (mimeType != null) result.mimeType = mimeType;
    if (totalSizeBytes != null) result.totalSizeBytes = totalSizeBytes;
    if (offset != null) result.offset = offset;
    if (data != null) result.data = data;
    if (isLast != null) result.isLast = isLast;
    return result;
  }

  UploadBlobChunkRequest._();

  factory UploadBlobChunkRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UploadBlobChunkRequest()..mergeFromBuffer(data, registry);
  factory UploadBlobChunkRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UploadBlobChunkRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UploadBlobChunkRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: UploadBlobChunkRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'uploadId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aOS(3, _omitFieldNames ? '' : 'filename')
    ..aOS(4, _omitFieldNames ? '' : 'mimeType')
    ..aInt64(5, _omitFieldNames ? '' : 'totalSizeBytes')
    ..aInt64(6, _omitFieldNames ? '' : 'offset')
    ..a<$core.List<$core.int>>(
        7, _omitFieldNames ? '' : 'data', $pb.PbFieldType.OY)
    ..aOB(8, _omitFieldNames ? '' : 'isLast')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UploadBlobChunkRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UploadBlobChunkRequest copyWith(
          void Function(UploadBlobChunkRequest) updates) =>
      super.copyWith((message) => updates(message as UploadBlobChunkRequest))
          as UploadBlobChunkRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UploadBlobChunkRequest() / UploadBlobChunkRequest.new instead')
  static UploadBlobChunkRequest create() => UploadBlobChunkRequest._();
  static $pb.GeneratedMessage $_createMessage() => UploadBlobChunkRequest._();
  @$core.override
  UploadBlobChunkRequest createEmptyInstance() => UploadBlobChunkRequest._();
  @$core.pragma('dart2js:noInline')
  static UploadBlobChunkRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UploadBlobChunkRequest>(
          UploadBlobChunkRequest.$_createMessage);
  static UploadBlobChunkRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get uploadId => $_getSZ(0);
  @$pb.TagNumber(1)
  set uploadId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasUploadId() => $_has(0);
  @$pb.TagNumber(1)
  void clearUploadId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get filename => $_getSZ(2);
  @$pb.TagNumber(3)
  set filename($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasFilename() => $_has(2);
  @$pb.TagNumber(3)
  void clearFilename() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get mimeType => $_getSZ(3);
  @$pb.TagNumber(4)
  set mimeType($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasMimeType() => $_has(3);
  @$pb.TagNumber(4)
  void clearMimeType() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get totalSizeBytes => $_getI64(4);
  @$pb.TagNumber(5)
  set totalSizeBytes($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasTotalSizeBytes() => $_has(4);
  @$pb.TagNumber(5)
  void clearTotalSizeBytes() => $_clearField(5);

  @$pb.TagNumber(6)
  $fixnum.Int64 get offset => $_getI64(5);
  @$pb.TagNumber(6)
  set offset($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasOffset() => $_has(5);
  @$pb.TagNumber(6)
  void clearOffset() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.List<$core.int> get data => $_getN(6);
  @$pb.TagNumber(7)
  set data($core.List<$core.int> value) => $_setBytes(6, value);
  @$pb.TagNumber(7)
  $core.bool hasData() => $_has(6);
  @$pb.TagNumber(7)
  void clearData() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.bool get isLast => $_getBF(7);
  @$pb.TagNumber(8)
  set isLast($core.bool value) => $_setBool(7, value);
  @$pb.TagNumber(8)
  $core.bool hasIsLast() => $_has(7);
  @$pb.TagNumber(8)
  void clearIsLast() => $_clearField(8);
}

/// UploadBlobChunkResponse acknowledges one uploaded chunk and returns AttachmentRef on completion.
class UploadBlobChunkResponse extends $pb.GeneratedMessage {
  factory UploadBlobChunkResponse({
    $core.String? uploadId,
    $fixnum.Int64? receivedBytes,
    $core.bool? completed,
    $core.String? blobId,
    $core.String? sha256Hex,
    $core.String? mimeType,
    $fixnum.Int64? sizeBytes,
    $1.AttachmentRef? attachment,
  }) {
    final result = UploadBlobChunkResponse._();
    if (uploadId != null) result.uploadId = uploadId;
    if (receivedBytes != null) result.receivedBytes = receivedBytes;
    if (completed != null) result.completed = completed;
    if (blobId != null) result.blobId = blobId;
    if (sha256Hex != null) result.sha256Hex = sha256Hex;
    if (mimeType != null) result.mimeType = mimeType;
    if (sizeBytes != null) result.sizeBytes = sizeBytes;
    if (attachment != null) result.attachment = attachment;
    return result;
  }

  UploadBlobChunkResponse._();

  factory UploadBlobChunkResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UploadBlobChunkResponse()..mergeFromBuffer(data, registry);
  factory UploadBlobChunkResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UploadBlobChunkResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UploadBlobChunkResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: UploadBlobChunkResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'uploadId')
    ..aInt64(2, _omitFieldNames ? '' : 'receivedBytes')
    ..aOB(3, _omitFieldNames ? '' : 'completed')
    ..aOS(4, _omitFieldNames ? '' : 'blobId')
    ..aOS(5, _omitFieldNames ? '' : 'sha256Hex')
    ..aOS(6, _omitFieldNames ? '' : 'mimeType')
    ..aInt64(7, _omitFieldNames ? '' : 'sizeBytes')
    ..aOM<$1.AttachmentRef>(8, _omitFieldNames ? '' : 'attachment',
        subBuilder: $1.AttachmentRef.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UploadBlobChunkResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UploadBlobChunkResponse copyWith(
          void Function(UploadBlobChunkResponse) updates) =>
      super.copyWith((message) => updates(message as UploadBlobChunkResponse))
          as UploadBlobChunkResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UploadBlobChunkResponse() / UploadBlobChunkResponse.new instead')
  static UploadBlobChunkResponse create() => UploadBlobChunkResponse._();
  static $pb.GeneratedMessage $_createMessage() => UploadBlobChunkResponse._();
  @$core.override
  UploadBlobChunkResponse createEmptyInstance() => UploadBlobChunkResponse._();
  @$core.pragma('dart2js:noInline')
  static UploadBlobChunkResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UploadBlobChunkResponse>(
          UploadBlobChunkResponse.$_createMessage);
  static UploadBlobChunkResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get uploadId => $_getSZ(0);
  @$pb.TagNumber(1)
  set uploadId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasUploadId() => $_has(0);
  @$pb.TagNumber(1)
  void clearUploadId() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get receivedBytes => $_getI64(1);
  @$pb.TagNumber(2)
  set receivedBytes($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasReceivedBytes() => $_has(1);
  @$pb.TagNumber(2)
  void clearReceivedBytes() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get completed => $_getBF(2);
  @$pb.TagNumber(3)
  set completed($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasCompleted() => $_has(2);
  @$pb.TagNumber(3)
  void clearCompleted() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get blobId => $_getSZ(3);
  @$pb.TagNumber(4)
  set blobId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasBlobId() => $_has(3);
  @$pb.TagNumber(4)
  void clearBlobId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get sha256Hex => $_getSZ(4);
  @$pb.TagNumber(5)
  set sha256Hex($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasSha256Hex() => $_has(4);
  @$pb.TagNumber(5)
  void clearSha256Hex() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get mimeType => $_getSZ(5);
  @$pb.TagNumber(6)
  set mimeType($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasMimeType() => $_has(5);
  @$pb.TagNumber(6)
  void clearMimeType() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get sizeBytes => $_getI64(6);
  @$pb.TagNumber(7)
  set sizeBytes($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasSizeBytes() => $_has(6);
  @$pb.TagNumber(7)
  void clearSizeBytes() => $_clearField(7);

  @$pb.TagNumber(8)
  $1.AttachmentRef get attachment => $_getN(7);
  @$pb.TagNumber(8)
  set attachment($1.AttachmentRef value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasAttachment() => $_has(7);
  @$pb.TagNumber(8)
  void clearAttachment() => $_clearField(8);
  @$pb.TagNumber(8)
  $1.AttachmentRef ensureAttachment() => $_ensure(7);
}

/// InvokeExtensionRequest is strictly reserved as a single-vendor experimental escape hatch.
class InvokeExtensionRequest extends $pb.GeneratedMessage {
  factory InvokeExtensionRequest({
    $core.String? sessionId,
    $core.String? namespace,
    $core.String? method,
    $core.String? payloadJson,
  }) {
    final result = InvokeExtensionRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (namespace != null) result.namespace = namespace;
    if (method != null) result.method = method;
    if (payloadJson != null) result.payloadJson = payloadJson;
    return result;
  }

  InvokeExtensionRequest._();

  factory InvokeExtensionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InvokeExtensionRequest()..mergeFromBuffer(data, registry);
  factory InvokeExtensionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InvokeExtensionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'InvokeExtensionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: InvokeExtensionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'namespace')
    ..aOS(3, _omitFieldNames ? '' : 'method')
    ..aOS(4, _omitFieldNames ? '' : 'payloadJson')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InvokeExtensionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InvokeExtensionRequest copyWith(
          void Function(InvokeExtensionRequest) updates) =>
      super.copyWith((message) => updates(message as InvokeExtensionRequest))
          as InvokeExtensionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use InvokeExtensionRequest() / InvokeExtensionRequest.new instead')
  static InvokeExtensionRequest create() => InvokeExtensionRequest._();
  static $pb.GeneratedMessage $_createMessage() => InvokeExtensionRequest._();
  @$core.override
  InvokeExtensionRequest createEmptyInstance() => InvokeExtensionRequest._();
  @$core.pragma('dart2js:noInline')
  static InvokeExtensionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<InvokeExtensionRequest>(
          InvokeExtensionRequest.$_createMessage);
  static InvokeExtensionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get namespace => $_getSZ(1);
  @$pb.TagNumber(2)
  set namespace($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasNamespace() => $_has(1);
  @$pb.TagNumber(2)
  void clearNamespace() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get method => $_getSZ(2);
  @$pb.TagNumber(3)
  set method($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasMethod() => $_has(2);
  @$pb.TagNumber(3)
  void clearMethod() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get payloadJson => $_getSZ(3);
  @$pb.TagNumber(4)
  set payloadJson($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasPayloadJson() => $_has(3);
  @$pb.TagNumber(4)
  void clearPayloadJson() => $_clearField(4);
}

/// InvokeExtensionResponse returns the structured JSON output of a vendor-only extension RPC.
class InvokeExtensionResponse extends $pb.GeneratedMessage {
  factory InvokeExtensionResponse({
    $core.String? payloadJson,
  }) {
    final result = InvokeExtensionResponse._();
    if (payloadJson != null) result.payloadJson = payloadJson;
    return result;
  }

  InvokeExtensionResponse._();

  factory InvokeExtensionResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InvokeExtensionResponse()..mergeFromBuffer(data, registry);
  factory InvokeExtensionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InvokeExtensionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'InvokeExtensionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: InvokeExtensionResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'payloadJson')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InvokeExtensionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InvokeExtensionResponse copyWith(
          void Function(InvokeExtensionResponse) updates) =>
      super.copyWith((message) => updates(message as InvokeExtensionResponse))
          as InvokeExtensionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use InvokeExtensionResponse() / InvokeExtensionResponse.new instead')
  static InvokeExtensionResponse create() => InvokeExtensionResponse._();
  static $pb.GeneratedMessage $_createMessage() => InvokeExtensionResponse._();
  @$core.override
  InvokeExtensionResponse createEmptyInstance() => InvokeExtensionResponse._();
  @$core.pragma('dart2js:noInline')
  static InvokeExtensionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<InvokeExtensionResponse>(
          InvokeExtensionResponse.$_createMessage);
  static InvokeExtensionResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get payloadJson => $_getSZ(0);
  @$pb.TagNumber(1)
  set payloadJson($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPayloadJson() => $_has(0);
  @$pb.TagNumber(1)
  void clearPayloadJson() => $_clearField(1);
}

enum Command_Body {
  submitInput,
  putDraft,
  editQueueItem,
  moveQueueItem,
  removeQueueItem,
  pullQueueItemToDraft,
  flushQueueItem,
  setQueuePaused,
  resolveDispatchConfirmation,
  getDirectorySnapshot,
  listWorkspaces,
  attachSession,
  detachSession,
  fetchHistoryPage,
  cancelTurn,
  decideApproval,
  ackAttention,
  ackNotification,
  setSessionConfig,
  getControlCatalog,
  executeSlashCommand,
  annotateSession,
  deleteSession,
  addAccount,
  updateAccount,
  removeAccount,
  startAccountLogin,
  cancelAccountLogin,
  setAgentDefaultAccount,
  switchSessionAccount,
  refreshAccountQuota,
  getUsageStats,
  listAutomations,
  triggerAutomation,
  getSubagentGraph,
  prepareFileAccess,
  readFileChunk,
  getImageThumbnail,
  fetchBlob,
  uploadBlobChunk,
  invokeExtension,
  respondInput,
  notSet
}

/// Command is an idempotent client-to-gateway intent keyed by cmd_id.
class Command extends $pb.GeneratedMessage {
  factory Command({
    $core.String? cmdId,
    $fixnum.Int64? sentAtMs,
    SubmitInputRequest? submitInput,
    PutDraftRequest? putDraft,
    EditQueueItemRequest? editQueueItem,
    MoveQueueItemRequest? moveQueueItem,
    RemoveQueueItemRequest? removeQueueItem,
    PullQueueItemToDraftRequest? pullQueueItemToDraft,
    FlushQueueItemRequest? flushQueueItem,
    SetQueuePausedRequest? setQueuePaused,
    ResolveDispatchConfirmationRequest? resolveDispatchConfirmation,
    GetDirectorySnapshotRequest? getDirectorySnapshot,
    ListWorkspacesRequest? listWorkspaces,
    AttachSessionRequest? attachSession,
    DetachSessionRequest? detachSession,
    FetchHistoryPageRequest? fetchHistoryPage,
    CancelTurnRequest? cancelTurn,
    DecideApprovalRequest? decideApproval,
    AckAttentionRequest? ackAttention,
    AckNotificationRequest? ackNotification,
    SetSessionConfigRequest? setSessionConfig,
    GetControlCatalogRequest? getControlCatalog,
    ExecuteSlashCommandRequest? executeSlashCommand,
    AnnotateSessionRequest? annotateSession,
    DeleteSessionRequest? deleteSession,
    AddAccountRequest? addAccount,
    UpdateAccountRequest? updateAccount,
    RemoveAccountRequest? removeAccount,
    StartAccountLoginRequest? startAccountLogin,
    CancelAccountLoginRequest? cancelAccountLogin,
    SetAgentDefaultAccountRequest? setAgentDefaultAccount,
    SwitchSessionAccountRequest? switchSessionAccount,
    RefreshAccountQuotaRequest? refreshAccountQuota,
    GetUsageStatsRequest? getUsageStats,
    ListAutomationsRequest? listAutomations,
    TriggerAutomationRequest? triggerAutomation,
    GetSubagentGraphRequest? getSubagentGraph,
    PrepareFileAccessRequest? prepareFileAccess,
    ReadFileChunkRequest? readFileChunk,
    GetImageThumbnailRequest? getImageThumbnail,
    FetchBlobRequest? fetchBlob,
    UploadBlobChunkRequest? uploadBlobChunk,
    InvokeExtensionRequest? invokeExtension,
    RespondInputRequest? respondInput,
  }) {
    final result = Command._();
    if (cmdId != null) result.cmdId = cmdId;
    if (sentAtMs != null) result.sentAtMs = sentAtMs;
    if (submitInput != null) result.submitInput = submitInput;
    if (putDraft != null) result.putDraft = putDraft;
    if (editQueueItem != null) result.editQueueItem = editQueueItem;
    if (moveQueueItem != null) result.moveQueueItem = moveQueueItem;
    if (removeQueueItem != null) result.removeQueueItem = removeQueueItem;
    if (pullQueueItemToDraft != null)
      result.pullQueueItemToDraft = pullQueueItemToDraft;
    if (flushQueueItem != null) result.flushQueueItem = flushQueueItem;
    if (setQueuePaused != null) result.setQueuePaused = setQueuePaused;
    if (resolveDispatchConfirmation != null)
      result.resolveDispatchConfirmation = resolveDispatchConfirmation;
    if (getDirectorySnapshot != null)
      result.getDirectorySnapshot = getDirectorySnapshot;
    if (listWorkspaces != null) result.listWorkspaces = listWorkspaces;
    if (attachSession != null) result.attachSession = attachSession;
    if (detachSession != null) result.detachSession = detachSession;
    if (fetchHistoryPage != null) result.fetchHistoryPage = fetchHistoryPage;
    if (cancelTurn != null) result.cancelTurn = cancelTurn;
    if (decideApproval != null) result.decideApproval = decideApproval;
    if (ackAttention != null) result.ackAttention = ackAttention;
    if (ackNotification != null) result.ackNotification = ackNotification;
    if (setSessionConfig != null) result.setSessionConfig = setSessionConfig;
    if (getControlCatalog != null) result.getControlCatalog = getControlCatalog;
    if (executeSlashCommand != null)
      result.executeSlashCommand = executeSlashCommand;
    if (annotateSession != null) result.annotateSession = annotateSession;
    if (deleteSession != null) result.deleteSession = deleteSession;
    if (addAccount != null) result.addAccount = addAccount;
    if (updateAccount != null) result.updateAccount = updateAccount;
    if (removeAccount != null) result.removeAccount = removeAccount;
    if (startAccountLogin != null) result.startAccountLogin = startAccountLogin;
    if (cancelAccountLogin != null)
      result.cancelAccountLogin = cancelAccountLogin;
    if (setAgentDefaultAccount != null)
      result.setAgentDefaultAccount = setAgentDefaultAccount;
    if (switchSessionAccount != null)
      result.switchSessionAccount = switchSessionAccount;
    if (refreshAccountQuota != null)
      result.refreshAccountQuota = refreshAccountQuota;
    if (getUsageStats != null) result.getUsageStats = getUsageStats;
    if (listAutomations != null) result.listAutomations = listAutomations;
    if (triggerAutomation != null) result.triggerAutomation = triggerAutomation;
    if (getSubagentGraph != null) result.getSubagentGraph = getSubagentGraph;
    if (prepareFileAccess != null) result.prepareFileAccess = prepareFileAccess;
    if (readFileChunk != null) result.readFileChunk = readFileChunk;
    if (getImageThumbnail != null) result.getImageThumbnail = getImageThumbnail;
    if (fetchBlob != null) result.fetchBlob = fetchBlob;
    if (uploadBlobChunk != null) result.uploadBlobChunk = uploadBlobChunk;
    if (invokeExtension != null) result.invokeExtension = invokeExtension;
    if (respondInput != null) result.respondInput = respondInput;
    return result;
  }

  Command._();

  factory Command.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Command()..mergeFromBuffer(data, registry);
  factory Command.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Command()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, Command_Body> _Command_BodyByTag = {
    10: Command_Body.submitInput,
    11: Command_Body.putDraft,
    12: Command_Body.editQueueItem,
    13: Command_Body.moveQueueItem,
    14: Command_Body.removeQueueItem,
    15: Command_Body.pullQueueItemToDraft,
    16: Command_Body.flushQueueItem,
    17: Command_Body.setQueuePaused,
    18: Command_Body.resolveDispatchConfirmation,
    19: Command_Body.getDirectorySnapshot,
    20: Command_Body.listWorkspaces,
    21: Command_Body.attachSession,
    22: Command_Body.detachSession,
    23: Command_Body.fetchHistoryPage,
    24: Command_Body.cancelTurn,
    25: Command_Body.decideApproval,
    26: Command_Body.ackAttention,
    27: Command_Body.ackNotification,
    28: Command_Body.setSessionConfig,
    29: Command_Body.getControlCatalog,
    30: Command_Body.executeSlashCommand,
    31: Command_Body.annotateSession,
    32: Command_Body.deleteSession,
    33: Command_Body.addAccount,
    34: Command_Body.updateAccount,
    35: Command_Body.removeAccount,
    36: Command_Body.startAccountLogin,
    37: Command_Body.cancelAccountLogin,
    38: Command_Body.setAgentDefaultAccount,
    39: Command_Body.switchSessionAccount,
    40: Command_Body.refreshAccountQuota,
    41: Command_Body.getUsageStats,
    42: Command_Body.listAutomations,
    43: Command_Body.triggerAutomation,
    44: Command_Body.getSubagentGraph,
    45: Command_Body.prepareFileAccess,
    46: Command_Body.readFileChunk,
    47: Command_Body.getImageThumbnail,
    48: Command_Body.fetchBlob,
    49: Command_Body.uploadBlobChunk,
    50: Command_Body.invokeExtension,
    51: Command_Body.respondInput,
    0: Command_Body.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Command',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: Command.$_createMessage)
    ..oo(0, [
      10,
      11,
      12,
      13,
      14,
      15,
      16,
      17,
      18,
      19,
      20,
      21,
      22,
      23,
      24,
      25,
      26,
      27,
      28,
      29,
      30,
      31,
      32,
      33,
      34,
      35,
      36,
      37,
      38,
      39,
      40,
      41,
      42,
      43,
      44,
      45,
      46,
      47,
      48,
      49,
      50,
      51
    ])
    ..aOS(1, _omitFieldNames ? '' : 'cmdId')
    ..aInt64(2, _omitFieldNames ? '' : 'sentAtMs')
    ..aOM<SubmitInputRequest>(10, _omitFieldNames ? '' : 'submitInput',
        subBuilder: SubmitInputRequest.$_createMessage)
    ..aOM<PutDraftRequest>(11, _omitFieldNames ? '' : 'putDraft',
        subBuilder: PutDraftRequest.$_createMessage)
    ..aOM<EditQueueItemRequest>(12, _omitFieldNames ? '' : 'editQueueItem',
        subBuilder: EditQueueItemRequest.$_createMessage)
    ..aOM<MoveQueueItemRequest>(13, _omitFieldNames ? '' : 'moveQueueItem',
        subBuilder: MoveQueueItemRequest.$_createMessage)
    ..aOM<RemoveQueueItemRequest>(14, _omitFieldNames ? '' : 'removeQueueItem',
        subBuilder: RemoveQueueItemRequest.$_createMessage)
    ..aOM<PullQueueItemToDraftRequest>(
        15, _omitFieldNames ? '' : 'pullQueueItemToDraft',
        subBuilder: PullQueueItemToDraftRequest.$_createMessage)
    ..aOM<FlushQueueItemRequest>(16, _omitFieldNames ? '' : 'flushQueueItem',
        subBuilder: FlushQueueItemRequest.$_createMessage)
    ..aOM<SetQueuePausedRequest>(17, _omitFieldNames ? '' : 'setQueuePaused',
        subBuilder: SetQueuePausedRequest.$_createMessage)
    ..aOM<ResolveDispatchConfirmationRequest>(
        18, _omitFieldNames ? '' : 'resolveDispatchConfirmation',
        subBuilder: ResolveDispatchConfirmationRequest.$_createMessage)
    ..aOM<GetDirectorySnapshotRequest>(
        19, _omitFieldNames ? '' : 'getDirectorySnapshot',
        subBuilder: GetDirectorySnapshotRequest.$_createMessage)
    ..aOM<ListWorkspacesRequest>(20, _omitFieldNames ? '' : 'listWorkspaces',
        subBuilder: ListWorkspacesRequest.$_createMessage)
    ..aOM<AttachSessionRequest>(21, _omitFieldNames ? '' : 'attachSession',
        subBuilder: AttachSessionRequest.$_createMessage)
    ..aOM<DetachSessionRequest>(22, _omitFieldNames ? '' : 'detachSession',
        subBuilder: DetachSessionRequest.$_createMessage)
    ..aOM<FetchHistoryPageRequest>(
        23, _omitFieldNames ? '' : 'fetchHistoryPage',
        subBuilder: FetchHistoryPageRequest.$_createMessage)
    ..aOM<CancelTurnRequest>(24, _omitFieldNames ? '' : 'cancelTurn',
        subBuilder: CancelTurnRequest.$_createMessage)
    ..aOM<DecideApprovalRequest>(25, _omitFieldNames ? '' : 'decideApproval',
        subBuilder: DecideApprovalRequest.$_createMessage)
    ..aOM<AckAttentionRequest>(26, _omitFieldNames ? '' : 'ackAttention',
        subBuilder: AckAttentionRequest.$_createMessage)
    ..aOM<AckNotificationRequest>(27, _omitFieldNames ? '' : 'ackNotification',
        subBuilder: AckNotificationRequest.$_createMessage)
    ..aOM<SetSessionConfigRequest>(
        28, _omitFieldNames ? '' : 'setSessionConfig',
        subBuilder: SetSessionConfigRequest.$_createMessage)
    ..aOM<GetControlCatalogRequest>(
        29, _omitFieldNames ? '' : 'getControlCatalog',
        subBuilder: GetControlCatalogRequest.$_createMessage)
    ..aOM<ExecuteSlashCommandRequest>(
        30, _omitFieldNames ? '' : 'executeSlashCommand',
        subBuilder: ExecuteSlashCommandRequest.$_createMessage)
    ..aOM<AnnotateSessionRequest>(31, _omitFieldNames ? '' : 'annotateSession',
        subBuilder: AnnotateSessionRequest.$_createMessage)
    ..aOM<DeleteSessionRequest>(32, _omitFieldNames ? '' : 'deleteSession',
        subBuilder: DeleteSessionRequest.$_createMessage)
    ..aOM<AddAccountRequest>(33, _omitFieldNames ? '' : 'addAccount',
        subBuilder: AddAccountRequest.$_createMessage)
    ..aOM<UpdateAccountRequest>(34, _omitFieldNames ? '' : 'updateAccount',
        subBuilder: UpdateAccountRequest.$_createMessage)
    ..aOM<RemoveAccountRequest>(35, _omitFieldNames ? '' : 'removeAccount',
        subBuilder: RemoveAccountRequest.$_createMessage)
    ..aOM<StartAccountLoginRequest>(
        36, _omitFieldNames ? '' : 'startAccountLogin',
        subBuilder: StartAccountLoginRequest.$_createMessage)
    ..aOM<CancelAccountLoginRequest>(
        37, _omitFieldNames ? '' : 'cancelAccountLogin',
        subBuilder: CancelAccountLoginRequest.$_createMessage)
    ..aOM<SetAgentDefaultAccountRequest>(
        38, _omitFieldNames ? '' : 'setAgentDefaultAccount',
        subBuilder: SetAgentDefaultAccountRequest.$_createMessage)
    ..aOM<SwitchSessionAccountRequest>(
        39, _omitFieldNames ? '' : 'switchSessionAccount',
        subBuilder: SwitchSessionAccountRequest.$_createMessage)
    ..aOM<RefreshAccountQuotaRequest>(
        40, _omitFieldNames ? '' : 'refreshAccountQuota',
        subBuilder: RefreshAccountQuotaRequest.$_createMessage)
    ..aOM<GetUsageStatsRequest>(41, _omitFieldNames ? '' : 'getUsageStats',
        subBuilder: GetUsageStatsRequest.$_createMessage)
    ..aOM<ListAutomationsRequest>(42, _omitFieldNames ? '' : 'listAutomations',
        subBuilder: ListAutomationsRequest.$_createMessage)
    ..aOM<TriggerAutomationRequest>(
        43, _omitFieldNames ? '' : 'triggerAutomation',
        subBuilder: TriggerAutomationRequest.$_createMessage)
    ..aOM<GetSubagentGraphRequest>(
        44, _omitFieldNames ? '' : 'getSubagentGraph',
        subBuilder: GetSubagentGraphRequest.$_createMessage)
    ..aOM<PrepareFileAccessRequest>(
        45, _omitFieldNames ? '' : 'prepareFileAccess',
        subBuilder: PrepareFileAccessRequest.$_createMessage)
    ..aOM<ReadFileChunkRequest>(46, _omitFieldNames ? '' : 'readFileChunk',
        subBuilder: ReadFileChunkRequest.$_createMessage)
    ..aOM<GetImageThumbnailRequest>(
        47, _omitFieldNames ? '' : 'getImageThumbnail',
        subBuilder: GetImageThumbnailRequest.$_createMessage)
    ..aOM<FetchBlobRequest>(48, _omitFieldNames ? '' : 'fetchBlob',
        subBuilder: FetchBlobRequest.$_createMessage)
    ..aOM<UploadBlobChunkRequest>(49, _omitFieldNames ? '' : 'uploadBlobChunk',
        subBuilder: UploadBlobChunkRequest.$_createMessage)
    ..aOM<InvokeExtensionRequest>(50, _omitFieldNames ? '' : 'invokeExtension',
        subBuilder: InvokeExtensionRequest.$_createMessage)
    ..aOM<RespondInputRequest>(51, _omitFieldNames ? '' : 'respondInput',
        subBuilder: RespondInputRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Command clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Command copyWith(void Function(Command) updates) =>
      super.copyWith((message) => updates(message as Command)) as Command;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Command() / Command.new instead')
  static Command create() => Command._();
  static $pb.GeneratedMessage $_createMessage() => Command._();
  @$core.override
  Command createEmptyInstance() => Command._();
  @$core.pragma('dart2js:noInline')
  static Command getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Command>(Command.$_createMessage);
  static Command? _defaultInstance;

  @$pb.TagNumber(10)
  @$pb.TagNumber(11)
  @$pb.TagNumber(12)
  @$pb.TagNumber(13)
  @$pb.TagNumber(14)
  @$pb.TagNumber(15)
  @$pb.TagNumber(16)
  @$pb.TagNumber(17)
  @$pb.TagNumber(18)
  @$pb.TagNumber(19)
  @$pb.TagNumber(20)
  @$pb.TagNumber(21)
  @$pb.TagNumber(22)
  @$pb.TagNumber(23)
  @$pb.TagNumber(24)
  @$pb.TagNumber(25)
  @$pb.TagNumber(26)
  @$pb.TagNumber(27)
  @$pb.TagNumber(28)
  @$pb.TagNumber(29)
  @$pb.TagNumber(30)
  @$pb.TagNumber(31)
  @$pb.TagNumber(32)
  @$pb.TagNumber(33)
  @$pb.TagNumber(34)
  @$pb.TagNumber(35)
  @$pb.TagNumber(36)
  @$pb.TagNumber(37)
  @$pb.TagNumber(38)
  @$pb.TagNumber(39)
  @$pb.TagNumber(40)
  @$pb.TagNumber(41)
  @$pb.TagNumber(42)
  @$pb.TagNumber(43)
  @$pb.TagNumber(44)
  @$pb.TagNumber(45)
  @$pb.TagNumber(46)
  @$pb.TagNumber(47)
  @$pb.TagNumber(48)
  @$pb.TagNumber(49)
  @$pb.TagNumber(50)
  @$pb.TagNumber(51)
  Command_Body whichBody() => _Command_BodyByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(10)
  @$pb.TagNumber(11)
  @$pb.TagNumber(12)
  @$pb.TagNumber(13)
  @$pb.TagNumber(14)
  @$pb.TagNumber(15)
  @$pb.TagNumber(16)
  @$pb.TagNumber(17)
  @$pb.TagNumber(18)
  @$pb.TagNumber(19)
  @$pb.TagNumber(20)
  @$pb.TagNumber(21)
  @$pb.TagNumber(22)
  @$pb.TagNumber(23)
  @$pb.TagNumber(24)
  @$pb.TagNumber(25)
  @$pb.TagNumber(26)
  @$pb.TagNumber(27)
  @$pb.TagNumber(28)
  @$pb.TagNumber(29)
  @$pb.TagNumber(30)
  @$pb.TagNumber(31)
  @$pb.TagNumber(32)
  @$pb.TagNumber(33)
  @$pb.TagNumber(34)
  @$pb.TagNumber(35)
  @$pb.TagNumber(36)
  @$pb.TagNumber(37)
  @$pb.TagNumber(38)
  @$pb.TagNumber(39)
  @$pb.TagNumber(40)
  @$pb.TagNumber(41)
  @$pb.TagNumber(42)
  @$pb.TagNumber(43)
  @$pb.TagNumber(44)
  @$pb.TagNumber(45)
  @$pb.TagNumber(46)
  @$pb.TagNumber(47)
  @$pb.TagNumber(48)
  @$pb.TagNumber(49)
  @$pb.TagNumber(50)
  @$pb.TagNumber(51)
  void clearBody() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  $core.String get cmdId => $_getSZ(0);
  @$pb.TagNumber(1)
  set cmdId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCmdId() => $_has(0);
  @$pb.TagNumber(1)
  void clearCmdId() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get sentAtMs => $_getI64(1);
  @$pb.TagNumber(2)
  set sentAtMs($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSentAtMs() => $_has(1);
  @$pb.TagNumber(2)
  void clearSentAtMs() => $_clearField(2);

  /// Input & Queue Intents
  @$pb.TagNumber(10)
  SubmitInputRequest get submitInput => $_getN(2);
  @$pb.TagNumber(10)
  set submitInput(SubmitInputRequest value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasSubmitInput() => $_has(2);
  @$pb.TagNumber(10)
  void clearSubmitInput() => $_clearField(10);
  @$pb.TagNumber(10)
  SubmitInputRequest ensureSubmitInput() => $_ensure(2);

  @$pb.TagNumber(11)
  PutDraftRequest get putDraft => $_getN(3);
  @$pb.TagNumber(11)
  set putDraft(PutDraftRequest value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasPutDraft() => $_has(3);
  @$pb.TagNumber(11)
  void clearPutDraft() => $_clearField(11);
  @$pb.TagNumber(11)
  PutDraftRequest ensurePutDraft() => $_ensure(3);

  @$pb.TagNumber(12)
  EditQueueItemRequest get editQueueItem => $_getN(4);
  @$pb.TagNumber(12)
  set editQueueItem(EditQueueItemRequest value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasEditQueueItem() => $_has(4);
  @$pb.TagNumber(12)
  void clearEditQueueItem() => $_clearField(12);
  @$pb.TagNumber(12)
  EditQueueItemRequest ensureEditQueueItem() => $_ensure(4);

  @$pb.TagNumber(13)
  MoveQueueItemRequest get moveQueueItem => $_getN(5);
  @$pb.TagNumber(13)
  set moveQueueItem(MoveQueueItemRequest value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasMoveQueueItem() => $_has(5);
  @$pb.TagNumber(13)
  void clearMoveQueueItem() => $_clearField(13);
  @$pb.TagNumber(13)
  MoveQueueItemRequest ensureMoveQueueItem() => $_ensure(5);

  @$pb.TagNumber(14)
  RemoveQueueItemRequest get removeQueueItem => $_getN(6);
  @$pb.TagNumber(14)
  set removeQueueItem(RemoveQueueItemRequest value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasRemoveQueueItem() => $_has(6);
  @$pb.TagNumber(14)
  void clearRemoveQueueItem() => $_clearField(14);
  @$pb.TagNumber(14)
  RemoveQueueItemRequest ensureRemoveQueueItem() => $_ensure(6);

  @$pb.TagNumber(15)
  PullQueueItemToDraftRequest get pullQueueItemToDraft => $_getN(7);
  @$pb.TagNumber(15)
  set pullQueueItemToDraft(PullQueueItemToDraftRequest value) =>
      $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasPullQueueItemToDraft() => $_has(7);
  @$pb.TagNumber(15)
  void clearPullQueueItemToDraft() => $_clearField(15);
  @$pb.TagNumber(15)
  PullQueueItemToDraftRequest ensurePullQueueItemToDraft() => $_ensure(7);

  @$pb.TagNumber(16)
  FlushQueueItemRequest get flushQueueItem => $_getN(8);
  @$pb.TagNumber(16)
  set flushQueueItem(FlushQueueItemRequest value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasFlushQueueItem() => $_has(8);
  @$pb.TagNumber(16)
  void clearFlushQueueItem() => $_clearField(16);
  @$pb.TagNumber(16)
  FlushQueueItemRequest ensureFlushQueueItem() => $_ensure(8);

  @$pb.TagNumber(17)
  SetQueuePausedRequest get setQueuePaused => $_getN(9);
  @$pb.TagNumber(17)
  set setQueuePaused(SetQueuePausedRequest value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasSetQueuePaused() => $_has(9);
  @$pb.TagNumber(17)
  void clearSetQueuePaused() => $_clearField(17);
  @$pb.TagNumber(17)
  SetQueuePausedRequest ensureSetQueuePaused() => $_ensure(9);

  @$pb.TagNumber(18)
  ResolveDispatchConfirmationRequest get resolveDispatchConfirmation =>
      $_getN(10);
  @$pb.TagNumber(18)
  set resolveDispatchConfirmation(ResolveDispatchConfirmationRequest value) =>
      $_setField(18, value);
  @$pb.TagNumber(18)
  $core.bool hasResolveDispatchConfirmation() => $_has(10);
  @$pb.TagNumber(18)
  void clearResolveDispatchConfirmation() => $_clearField(18);
  @$pb.TagNumber(18)
  ResolveDispatchConfirmationRequest ensureResolveDispatchConfirmation() =>
      $_ensure(10);

  /// Directory, Session, Run & Control Intents
  @$pb.TagNumber(19)
  GetDirectorySnapshotRequest get getDirectorySnapshot => $_getN(11);
  @$pb.TagNumber(19)
  set getDirectorySnapshot(GetDirectorySnapshotRequest value) =>
      $_setField(19, value);
  @$pb.TagNumber(19)
  $core.bool hasGetDirectorySnapshot() => $_has(11);
  @$pb.TagNumber(19)
  void clearGetDirectorySnapshot() => $_clearField(19);
  @$pb.TagNumber(19)
  GetDirectorySnapshotRequest ensureGetDirectorySnapshot() => $_ensure(11);

  @$pb.TagNumber(20)
  ListWorkspacesRequest get listWorkspaces => $_getN(12);
  @$pb.TagNumber(20)
  set listWorkspaces(ListWorkspacesRequest value) => $_setField(20, value);
  @$pb.TagNumber(20)
  $core.bool hasListWorkspaces() => $_has(12);
  @$pb.TagNumber(20)
  void clearListWorkspaces() => $_clearField(20);
  @$pb.TagNumber(20)
  ListWorkspacesRequest ensureListWorkspaces() => $_ensure(12);

  @$pb.TagNumber(21)
  AttachSessionRequest get attachSession => $_getN(13);
  @$pb.TagNumber(21)
  set attachSession(AttachSessionRequest value) => $_setField(21, value);
  @$pb.TagNumber(21)
  $core.bool hasAttachSession() => $_has(13);
  @$pb.TagNumber(21)
  void clearAttachSession() => $_clearField(21);
  @$pb.TagNumber(21)
  AttachSessionRequest ensureAttachSession() => $_ensure(13);

  @$pb.TagNumber(22)
  DetachSessionRequest get detachSession => $_getN(14);
  @$pb.TagNumber(22)
  set detachSession(DetachSessionRequest value) => $_setField(22, value);
  @$pb.TagNumber(22)
  $core.bool hasDetachSession() => $_has(14);
  @$pb.TagNumber(22)
  void clearDetachSession() => $_clearField(22);
  @$pb.TagNumber(22)
  DetachSessionRequest ensureDetachSession() => $_ensure(14);

  @$pb.TagNumber(23)
  FetchHistoryPageRequest get fetchHistoryPage => $_getN(15);
  @$pb.TagNumber(23)
  set fetchHistoryPage(FetchHistoryPageRequest value) => $_setField(23, value);
  @$pb.TagNumber(23)
  $core.bool hasFetchHistoryPage() => $_has(15);
  @$pb.TagNumber(23)
  void clearFetchHistoryPage() => $_clearField(23);
  @$pb.TagNumber(23)
  FetchHistoryPageRequest ensureFetchHistoryPage() => $_ensure(15);

  @$pb.TagNumber(24)
  CancelTurnRequest get cancelTurn => $_getN(16);
  @$pb.TagNumber(24)
  set cancelTurn(CancelTurnRequest value) => $_setField(24, value);
  @$pb.TagNumber(24)
  $core.bool hasCancelTurn() => $_has(16);
  @$pb.TagNumber(24)
  void clearCancelTurn() => $_clearField(24);
  @$pb.TagNumber(24)
  CancelTurnRequest ensureCancelTurn() => $_ensure(16);

  @$pb.TagNumber(25)
  DecideApprovalRequest get decideApproval => $_getN(17);
  @$pb.TagNumber(25)
  set decideApproval(DecideApprovalRequest value) => $_setField(25, value);
  @$pb.TagNumber(25)
  $core.bool hasDecideApproval() => $_has(17);
  @$pb.TagNumber(25)
  void clearDecideApproval() => $_clearField(25);
  @$pb.TagNumber(25)
  DecideApprovalRequest ensureDecideApproval() => $_ensure(17);

  @$pb.TagNumber(26)
  AckAttentionRequest get ackAttention => $_getN(18);
  @$pb.TagNumber(26)
  set ackAttention(AckAttentionRequest value) => $_setField(26, value);
  @$pb.TagNumber(26)
  $core.bool hasAckAttention() => $_has(18);
  @$pb.TagNumber(26)
  void clearAckAttention() => $_clearField(26);
  @$pb.TagNumber(26)
  AckAttentionRequest ensureAckAttention() => $_ensure(18);

  @$pb.TagNumber(27)
  AckNotificationRequest get ackNotification => $_getN(19);
  @$pb.TagNumber(27)
  set ackNotification(AckNotificationRequest value) => $_setField(27, value);
  @$pb.TagNumber(27)
  $core.bool hasAckNotification() => $_has(19);
  @$pb.TagNumber(27)
  void clearAckNotification() => $_clearField(27);
  @$pb.TagNumber(27)
  AckNotificationRequest ensureAckNotification() => $_ensure(19);

  @$pb.TagNumber(28)
  SetSessionConfigRequest get setSessionConfig => $_getN(20);
  @$pb.TagNumber(28)
  set setSessionConfig(SetSessionConfigRequest value) => $_setField(28, value);
  @$pb.TagNumber(28)
  $core.bool hasSetSessionConfig() => $_has(20);
  @$pb.TagNumber(28)
  void clearSetSessionConfig() => $_clearField(28);
  @$pb.TagNumber(28)
  SetSessionConfigRequest ensureSetSessionConfig() => $_ensure(20);

  @$pb.TagNumber(29)
  GetControlCatalogRequest get getControlCatalog => $_getN(21);
  @$pb.TagNumber(29)
  set getControlCatalog(GetControlCatalogRequest value) =>
      $_setField(29, value);
  @$pb.TagNumber(29)
  $core.bool hasGetControlCatalog() => $_has(21);
  @$pb.TagNumber(29)
  void clearGetControlCatalog() => $_clearField(29);
  @$pb.TagNumber(29)
  GetControlCatalogRequest ensureGetControlCatalog() => $_ensure(21);

  @$pb.TagNumber(30)
  ExecuteSlashCommandRequest get executeSlashCommand => $_getN(22);
  @$pb.TagNumber(30)
  set executeSlashCommand(ExecuteSlashCommandRequest value) =>
      $_setField(30, value);
  @$pb.TagNumber(30)
  $core.bool hasExecuteSlashCommand() => $_has(22);
  @$pb.TagNumber(30)
  void clearExecuteSlashCommand() => $_clearField(30);
  @$pb.TagNumber(30)
  ExecuteSlashCommandRequest ensureExecuteSlashCommand() => $_ensure(22);

  @$pb.TagNumber(31)
  AnnotateSessionRequest get annotateSession => $_getN(23);
  @$pb.TagNumber(31)
  set annotateSession(AnnotateSessionRequest value) => $_setField(31, value);
  @$pb.TagNumber(31)
  $core.bool hasAnnotateSession() => $_has(23);
  @$pb.TagNumber(31)
  void clearAnnotateSession() => $_clearField(31);
  @$pb.TagNumber(31)
  AnnotateSessionRequest ensureAnnotateSession() => $_ensure(23);

  @$pb.TagNumber(32)
  DeleteSessionRequest get deleteSession => $_getN(24);
  @$pb.TagNumber(32)
  set deleteSession(DeleteSessionRequest value) => $_setField(32, value);
  @$pb.TagNumber(32)
  $core.bool hasDeleteSession() => $_has(24);
  @$pb.TagNumber(32)
  void clearDeleteSession() => $_clearField(32);
  @$pb.TagNumber(32)
  DeleteSessionRequest ensureDeleteSession() => $_ensure(24);

  /// Account Pool & Switching Intents
  @$pb.TagNumber(33)
  AddAccountRequest get addAccount => $_getN(25);
  @$pb.TagNumber(33)
  set addAccount(AddAccountRequest value) => $_setField(33, value);
  @$pb.TagNumber(33)
  $core.bool hasAddAccount() => $_has(25);
  @$pb.TagNumber(33)
  void clearAddAccount() => $_clearField(33);
  @$pb.TagNumber(33)
  AddAccountRequest ensureAddAccount() => $_ensure(25);

  @$pb.TagNumber(34)
  UpdateAccountRequest get updateAccount => $_getN(26);
  @$pb.TagNumber(34)
  set updateAccount(UpdateAccountRequest value) => $_setField(34, value);
  @$pb.TagNumber(34)
  $core.bool hasUpdateAccount() => $_has(26);
  @$pb.TagNumber(34)
  void clearUpdateAccount() => $_clearField(34);
  @$pb.TagNumber(34)
  UpdateAccountRequest ensureUpdateAccount() => $_ensure(26);

  @$pb.TagNumber(35)
  RemoveAccountRequest get removeAccount => $_getN(27);
  @$pb.TagNumber(35)
  set removeAccount(RemoveAccountRequest value) => $_setField(35, value);
  @$pb.TagNumber(35)
  $core.bool hasRemoveAccount() => $_has(27);
  @$pb.TagNumber(35)
  void clearRemoveAccount() => $_clearField(35);
  @$pb.TagNumber(35)
  RemoveAccountRequest ensureRemoveAccount() => $_ensure(27);

  @$pb.TagNumber(36)
  StartAccountLoginRequest get startAccountLogin => $_getN(28);
  @$pb.TagNumber(36)
  set startAccountLogin(StartAccountLoginRequest value) =>
      $_setField(36, value);
  @$pb.TagNumber(36)
  $core.bool hasStartAccountLogin() => $_has(28);
  @$pb.TagNumber(36)
  void clearStartAccountLogin() => $_clearField(36);
  @$pb.TagNumber(36)
  StartAccountLoginRequest ensureStartAccountLogin() => $_ensure(28);

  @$pb.TagNumber(37)
  CancelAccountLoginRequest get cancelAccountLogin => $_getN(29);
  @$pb.TagNumber(37)
  set cancelAccountLogin(CancelAccountLoginRequest value) =>
      $_setField(37, value);
  @$pb.TagNumber(37)
  $core.bool hasCancelAccountLogin() => $_has(29);
  @$pb.TagNumber(37)
  void clearCancelAccountLogin() => $_clearField(37);
  @$pb.TagNumber(37)
  CancelAccountLoginRequest ensureCancelAccountLogin() => $_ensure(29);

  @$pb.TagNumber(38)
  SetAgentDefaultAccountRequest get setAgentDefaultAccount => $_getN(30);
  @$pb.TagNumber(38)
  set setAgentDefaultAccount(SetAgentDefaultAccountRequest value) =>
      $_setField(38, value);
  @$pb.TagNumber(38)
  $core.bool hasSetAgentDefaultAccount() => $_has(30);
  @$pb.TagNumber(38)
  void clearSetAgentDefaultAccount() => $_clearField(38);
  @$pb.TagNumber(38)
  SetAgentDefaultAccountRequest ensureSetAgentDefaultAccount() => $_ensure(30);

  @$pb.TagNumber(39)
  SwitchSessionAccountRequest get switchSessionAccount => $_getN(31);
  @$pb.TagNumber(39)
  set switchSessionAccount(SwitchSessionAccountRequest value) =>
      $_setField(39, value);
  @$pb.TagNumber(39)
  $core.bool hasSwitchSessionAccount() => $_has(31);
  @$pb.TagNumber(39)
  void clearSwitchSessionAccount() => $_clearField(39);
  @$pb.TagNumber(39)
  SwitchSessionAccountRequest ensureSwitchSessionAccount() => $_ensure(31);

  @$pb.TagNumber(40)
  RefreshAccountQuotaRequest get refreshAccountQuota => $_getN(32);
  @$pb.TagNumber(40)
  set refreshAccountQuota(RefreshAccountQuotaRequest value) =>
      $_setField(40, value);
  @$pb.TagNumber(40)
  $core.bool hasRefreshAccountQuota() => $_has(32);
  @$pb.TagNumber(40)
  void clearRefreshAccountQuota() => $_clearField(40);
  @$pb.TagNumber(40)
  RefreshAccountQuotaRequest ensureRefreshAccountQuota() => $_ensure(32);

  /// Analytics, Automations, Collaboration & VFS Intents
  @$pb.TagNumber(41)
  GetUsageStatsRequest get getUsageStats => $_getN(33);
  @$pb.TagNumber(41)
  set getUsageStats(GetUsageStatsRequest value) => $_setField(41, value);
  @$pb.TagNumber(41)
  $core.bool hasGetUsageStats() => $_has(33);
  @$pb.TagNumber(41)
  void clearGetUsageStats() => $_clearField(41);
  @$pb.TagNumber(41)
  GetUsageStatsRequest ensureGetUsageStats() => $_ensure(33);

  @$pb.TagNumber(42)
  ListAutomationsRequest get listAutomations => $_getN(34);
  @$pb.TagNumber(42)
  set listAutomations(ListAutomationsRequest value) => $_setField(42, value);
  @$pb.TagNumber(42)
  $core.bool hasListAutomations() => $_has(34);
  @$pb.TagNumber(42)
  void clearListAutomations() => $_clearField(42);
  @$pb.TagNumber(42)
  ListAutomationsRequest ensureListAutomations() => $_ensure(34);

  @$pb.TagNumber(43)
  TriggerAutomationRequest get triggerAutomation => $_getN(35);
  @$pb.TagNumber(43)
  set triggerAutomation(TriggerAutomationRequest value) =>
      $_setField(43, value);
  @$pb.TagNumber(43)
  $core.bool hasTriggerAutomation() => $_has(35);
  @$pb.TagNumber(43)
  void clearTriggerAutomation() => $_clearField(43);
  @$pb.TagNumber(43)
  TriggerAutomationRequest ensureTriggerAutomation() => $_ensure(35);

  @$pb.TagNumber(44)
  GetSubagentGraphRequest get getSubagentGraph => $_getN(36);
  @$pb.TagNumber(44)
  set getSubagentGraph(GetSubagentGraphRequest value) => $_setField(44, value);
  @$pb.TagNumber(44)
  $core.bool hasGetSubagentGraph() => $_has(36);
  @$pb.TagNumber(44)
  void clearGetSubagentGraph() => $_clearField(44);
  @$pb.TagNumber(44)
  GetSubagentGraphRequest ensureGetSubagentGraph() => $_ensure(36);

  @$pb.TagNumber(45)
  PrepareFileAccessRequest get prepareFileAccess => $_getN(37);
  @$pb.TagNumber(45)
  set prepareFileAccess(PrepareFileAccessRequest value) =>
      $_setField(45, value);
  @$pb.TagNumber(45)
  $core.bool hasPrepareFileAccess() => $_has(37);
  @$pb.TagNumber(45)
  void clearPrepareFileAccess() => $_clearField(45);
  @$pb.TagNumber(45)
  PrepareFileAccessRequest ensurePrepareFileAccess() => $_ensure(37);

  @$pb.TagNumber(46)
  ReadFileChunkRequest get readFileChunk => $_getN(38);
  @$pb.TagNumber(46)
  set readFileChunk(ReadFileChunkRequest value) => $_setField(46, value);
  @$pb.TagNumber(46)
  $core.bool hasReadFileChunk() => $_has(38);
  @$pb.TagNumber(46)
  void clearReadFileChunk() => $_clearField(46);
  @$pb.TagNumber(46)
  ReadFileChunkRequest ensureReadFileChunk() => $_ensure(38);

  @$pb.TagNumber(47)
  GetImageThumbnailRequest get getImageThumbnail => $_getN(39);
  @$pb.TagNumber(47)
  set getImageThumbnail(GetImageThumbnailRequest value) =>
      $_setField(47, value);
  @$pb.TagNumber(47)
  $core.bool hasGetImageThumbnail() => $_has(39);
  @$pb.TagNumber(47)
  void clearGetImageThumbnail() => $_clearField(47);
  @$pb.TagNumber(47)
  GetImageThumbnailRequest ensureGetImageThumbnail() => $_ensure(39);

  @$pb.TagNumber(48)
  FetchBlobRequest get fetchBlob => $_getN(40);
  @$pb.TagNumber(48)
  set fetchBlob(FetchBlobRequest value) => $_setField(48, value);
  @$pb.TagNumber(48)
  $core.bool hasFetchBlob() => $_has(40);
  @$pb.TagNumber(48)
  void clearFetchBlob() => $_clearField(48);
  @$pb.TagNumber(48)
  FetchBlobRequest ensureFetchBlob() => $_ensure(40);

  @$pb.TagNumber(49)
  UploadBlobChunkRequest get uploadBlobChunk => $_getN(41);
  @$pb.TagNumber(49)
  set uploadBlobChunk(UploadBlobChunkRequest value) => $_setField(49, value);
  @$pb.TagNumber(49)
  $core.bool hasUploadBlobChunk() => $_has(41);
  @$pb.TagNumber(49)
  void clearUploadBlobChunk() => $_clearField(49);
  @$pb.TagNumber(49)
  UploadBlobChunkRequest ensureUploadBlobChunk() => $_ensure(41);

  @$pb.TagNumber(50)
  InvokeExtensionRequest get invokeExtension => $_getN(42);
  @$pb.TagNumber(50)
  set invokeExtension(InvokeExtensionRequest value) => $_setField(50, value);
  @$pb.TagNumber(50)
  $core.bool hasInvokeExtension() => $_has(42);
  @$pb.TagNumber(50)
  void clearInvokeExtension() => $_clearField(50);
  @$pb.TagNumber(50)
  InvokeExtensionRequest ensureInvokeExtension() => $_ensure(42);

  @$pb.TagNumber(51)
  RespondInputRequest get respondInput => $_getN(43);
  @$pb.TagNumber(51)
  set respondInput(RespondInputRequest value) => $_setField(51, value);
  @$pb.TagNumber(51)
  $core.bool hasRespondInput() => $_has(43);
  @$pb.TagNumber(51)
  void clearRespondInput() => $_clearField(51);
  @$pb.TagNumber(51)
  RespondInputRequest ensureRespondInput() => $_ensure(43);
}

enum CommandResult_Body {
  submitInput,
  putDraft,
  editQueueItem,
  moveQueueItem,
  removeQueueItem,
  pullQueueItemToDraft,
  flushQueueItem,
  setQueuePaused,
  resolveDispatchConfirmation,
  getDirectorySnapshot,
  listWorkspaces,
  attachSession,
  detachSession,
  fetchHistoryPage,
  cancelTurn,
  decideApproval,
  ackAttention,
  ackNotification,
  setSessionConfig,
  getControlCatalog,
  executeSlashCommand,
  annotateSession,
  deleteSession,
  addAccount,
  updateAccount,
  removeAccount,
  startAccountLogin,
  cancelAccountLogin,
  setAgentDefaultAccount,
  switchSessionAccount,
  refreshAccountQuota,
  getUsageStats,
  listAutomations,
  triggerAutomation,
  getSubagentGraph,
  prepareFileAccess,
  readFileChunk,
  getImageThumbnail,
  fetchBlob,
  uploadBlobChunk,
  invokeExtension,
  respondInput,
  notSet
}

/// CommandResult is the gateway's correlated response to a Command.
class CommandResult extends $pb.GeneratedMessage {
  factory CommandResult({
    $core.String? cmdId,
    $core.bool? ok,
    $5.ProtocolError? error,
    $fixnum.Int64? appliedRev,
    SubmitInputResponse? submitInput,
    PutDraftResponse? putDraft,
    EditQueueItemResponse? editQueueItem,
    MoveQueueItemResponse? moveQueueItem,
    RemoveQueueItemResponse? removeQueueItem,
    PullQueueItemToDraftResponse? pullQueueItemToDraft,
    FlushQueueItemResponse? flushQueueItem,
    SetQueuePausedResponse? setQueuePaused,
    ResolveDispatchConfirmationResponse? resolveDispatchConfirmation,
    GetDirectorySnapshotResponse? getDirectorySnapshot,
    ListWorkspacesResponse? listWorkspaces,
    AttachSessionResponse? attachSession,
    DetachSessionResponse? detachSession,
    FetchHistoryPageResponse? fetchHistoryPage,
    CancelTurnResponse? cancelTurn,
    DecideApprovalResponse? decideApproval,
    AckAttentionResponse? ackAttention,
    AckNotificationResponse? ackNotification,
    SetSessionConfigResponse? setSessionConfig,
    GetControlCatalogResponse? getControlCatalog,
    ExecuteSlashCommandResponse? executeSlashCommand,
    AnnotateSessionResponse? annotateSession,
    DeleteSessionResponse? deleteSession,
    AddAccountResponse? addAccount,
    UpdateAccountResponse? updateAccount,
    RemoveAccountResponse? removeAccount,
    StartAccountLoginResponse? startAccountLogin,
    CancelAccountLoginResponse? cancelAccountLogin,
    SetAgentDefaultAccountResponse? setAgentDefaultAccount,
    SwitchSessionAccountResponse? switchSessionAccount,
    RefreshAccountQuotaResponse? refreshAccountQuota,
    GetUsageStatsResponse? getUsageStats,
    ListAutomationsResponse? listAutomations,
    TriggerAutomationResponse? triggerAutomation,
    GetSubagentGraphResponse? getSubagentGraph,
    PrepareFileAccessResponse? prepareFileAccess,
    ReadFileChunkResponse? readFileChunk,
    GetImageThumbnailResponse? getImageThumbnail,
    FetchBlobResponse? fetchBlob,
    UploadBlobChunkResponse? uploadBlobChunk,
    InvokeExtensionResponse? invokeExtension,
    RespondInputResponse? respondInput,
  }) {
    final result = CommandResult._();
    if (cmdId != null) result.cmdId = cmdId;
    if (ok != null) result.ok = ok;
    if (error != null) result.error = error;
    if (appliedRev != null) result.appliedRev = appliedRev;
    if (submitInput != null) result.submitInput = submitInput;
    if (putDraft != null) result.putDraft = putDraft;
    if (editQueueItem != null) result.editQueueItem = editQueueItem;
    if (moveQueueItem != null) result.moveQueueItem = moveQueueItem;
    if (removeQueueItem != null) result.removeQueueItem = removeQueueItem;
    if (pullQueueItemToDraft != null)
      result.pullQueueItemToDraft = pullQueueItemToDraft;
    if (flushQueueItem != null) result.flushQueueItem = flushQueueItem;
    if (setQueuePaused != null) result.setQueuePaused = setQueuePaused;
    if (resolveDispatchConfirmation != null)
      result.resolveDispatchConfirmation = resolveDispatchConfirmation;
    if (getDirectorySnapshot != null)
      result.getDirectorySnapshot = getDirectorySnapshot;
    if (listWorkspaces != null) result.listWorkspaces = listWorkspaces;
    if (attachSession != null) result.attachSession = attachSession;
    if (detachSession != null) result.detachSession = detachSession;
    if (fetchHistoryPage != null) result.fetchHistoryPage = fetchHistoryPage;
    if (cancelTurn != null) result.cancelTurn = cancelTurn;
    if (decideApproval != null) result.decideApproval = decideApproval;
    if (ackAttention != null) result.ackAttention = ackAttention;
    if (ackNotification != null) result.ackNotification = ackNotification;
    if (setSessionConfig != null) result.setSessionConfig = setSessionConfig;
    if (getControlCatalog != null) result.getControlCatalog = getControlCatalog;
    if (executeSlashCommand != null)
      result.executeSlashCommand = executeSlashCommand;
    if (annotateSession != null) result.annotateSession = annotateSession;
    if (deleteSession != null) result.deleteSession = deleteSession;
    if (addAccount != null) result.addAccount = addAccount;
    if (updateAccount != null) result.updateAccount = updateAccount;
    if (removeAccount != null) result.removeAccount = removeAccount;
    if (startAccountLogin != null) result.startAccountLogin = startAccountLogin;
    if (cancelAccountLogin != null)
      result.cancelAccountLogin = cancelAccountLogin;
    if (setAgentDefaultAccount != null)
      result.setAgentDefaultAccount = setAgentDefaultAccount;
    if (switchSessionAccount != null)
      result.switchSessionAccount = switchSessionAccount;
    if (refreshAccountQuota != null)
      result.refreshAccountQuota = refreshAccountQuota;
    if (getUsageStats != null) result.getUsageStats = getUsageStats;
    if (listAutomations != null) result.listAutomations = listAutomations;
    if (triggerAutomation != null) result.triggerAutomation = triggerAutomation;
    if (getSubagentGraph != null) result.getSubagentGraph = getSubagentGraph;
    if (prepareFileAccess != null) result.prepareFileAccess = prepareFileAccess;
    if (readFileChunk != null) result.readFileChunk = readFileChunk;
    if (getImageThumbnail != null) result.getImageThumbnail = getImageThumbnail;
    if (fetchBlob != null) result.fetchBlob = fetchBlob;
    if (uploadBlobChunk != null) result.uploadBlobChunk = uploadBlobChunk;
    if (invokeExtension != null) result.invokeExtension = invokeExtension;
    if (respondInput != null) result.respondInput = respondInput;
    return result;
  }

  CommandResult._();

  factory CommandResult.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CommandResult()..mergeFromBuffer(data, registry);
  factory CommandResult.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CommandResult()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, CommandResult_Body>
      _CommandResult_BodyByTag = {
    10: CommandResult_Body.submitInput,
    11: CommandResult_Body.putDraft,
    12: CommandResult_Body.editQueueItem,
    13: CommandResult_Body.moveQueueItem,
    14: CommandResult_Body.removeQueueItem,
    15: CommandResult_Body.pullQueueItemToDraft,
    16: CommandResult_Body.flushQueueItem,
    17: CommandResult_Body.setQueuePaused,
    18: CommandResult_Body.resolveDispatchConfirmation,
    19: CommandResult_Body.getDirectorySnapshot,
    20: CommandResult_Body.listWorkspaces,
    21: CommandResult_Body.attachSession,
    22: CommandResult_Body.detachSession,
    23: CommandResult_Body.fetchHistoryPage,
    24: CommandResult_Body.cancelTurn,
    25: CommandResult_Body.decideApproval,
    26: CommandResult_Body.ackAttention,
    27: CommandResult_Body.ackNotification,
    28: CommandResult_Body.setSessionConfig,
    29: CommandResult_Body.getControlCatalog,
    30: CommandResult_Body.executeSlashCommand,
    31: CommandResult_Body.annotateSession,
    32: CommandResult_Body.deleteSession,
    33: CommandResult_Body.addAccount,
    34: CommandResult_Body.updateAccount,
    35: CommandResult_Body.removeAccount,
    36: CommandResult_Body.startAccountLogin,
    37: CommandResult_Body.cancelAccountLogin,
    38: CommandResult_Body.setAgentDefaultAccount,
    39: CommandResult_Body.switchSessionAccount,
    40: CommandResult_Body.refreshAccountQuota,
    41: CommandResult_Body.getUsageStats,
    42: CommandResult_Body.listAutomations,
    43: CommandResult_Body.triggerAutomation,
    44: CommandResult_Body.getSubagentGraph,
    45: CommandResult_Body.prepareFileAccess,
    46: CommandResult_Body.readFileChunk,
    47: CommandResult_Body.getImageThumbnail,
    48: CommandResult_Body.fetchBlob,
    49: CommandResult_Body.uploadBlobChunk,
    50: CommandResult_Body.invokeExtension,
    51: CommandResult_Body.respondInput,
    0: CommandResult_Body.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CommandResult',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: CommandResult.$_createMessage)
    ..oo(0, [
      10,
      11,
      12,
      13,
      14,
      15,
      16,
      17,
      18,
      19,
      20,
      21,
      22,
      23,
      24,
      25,
      26,
      27,
      28,
      29,
      30,
      31,
      32,
      33,
      34,
      35,
      36,
      37,
      38,
      39,
      40,
      41,
      42,
      43,
      44,
      45,
      46,
      47,
      48,
      49,
      50,
      51
    ])
    ..aOS(1, _omitFieldNames ? '' : 'cmdId')
    ..aOB(2, _omitFieldNames ? '' : 'ok')
    ..aOM<$5.ProtocolError>(3, _omitFieldNames ? '' : 'error',
        subBuilder: $5.ProtocolError.$_createMessage)
    ..a<$fixnum.Int64>(
        4, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOM<SubmitInputResponse>(10, _omitFieldNames ? '' : 'submitInput',
        subBuilder: SubmitInputResponse.$_createMessage)
    ..aOM<PutDraftResponse>(11, _omitFieldNames ? '' : 'putDraft',
        subBuilder: PutDraftResponse.$_createMessage)
    ..aOM<EditQueueItemResponse>(12, _omitFieldNames ? '' : 'editQueueItem',
        subBuilder: EditQueueItemResponse.$_createMessage)
    ..aOM<MoveQueueItemResponse>(13, _omitFieldNames ? '' : 'moveQueueItem',
        subBuilder: MoveQueueItemResponse.$_createMessage)
    ..aOM<RemoveQueueItemResponse>(14, _omitFieldNames ? '' : 'removeQueueItem',
        subBuilder: RemoveQueueItemResponse.$_createMessage)
    ..aOM<PullQueueItemToDraftResponse>(
        15, _omitFieldNames ? '' : 'pullQueueItemToDraft',
        subBuilder: PullQueueItemToDraftResponse.$_createMessage)
    ..aOM<FlushQueueItemResponse>(16, _omitFieldNames ? '' : 'flushQueueItem',
        subBuilder: FlushQueueItemResponse.$_createMessage)
    ..aOM<SetQueuePausedResponse>(17, _omitFieldNames ? '' : 'setQueuePaused',
        subBuilder: SetQueuePausedResponse.$_createMessage)
    ..aOM<ResolveDispatchConfirmationResponse>(
        18, _omitFieldNames ? '' : 'resolveDispatchConfirmation',
        subBuilder: ResolveDispatchConfirmationResponse.$_createMessage)
    ..aOM<GetDirectorySnapshotResponse>(
        19, _omitFieldNames ? '' : 'getDirectorySnapshot',
        subBuilder: GetDirectorySnapshotResponse.$_createMessage)
    ..aOM<ListWorkspacesResponse>(20, _omitFieldNames ? '' : 'listWorkspaces',
        subBuilder: ListWorkspacesResponse.$_createMessage)
    ..aOM<AttachSessionResponse>(21, _omitFieldNames ? '' : 'attachSession',
        subBuilder: AttachSessionResponse.$_createMessage)
    ..aOM<DetachSessionResponse>(22, _omitFieldNames ? '' : 'detachSession',
        subBuilder: DetachSessionResponse.$_createMessage)
    ..aOM<FetchHistoryPageResponse>(
        23, _omitFieldNames ? '' : 'fetchHistoryPage',
        subBuilder: FetchHistoryPageResponse.$_createMessage)
    ..aOM<CancelTurnResponse>(24, _omitFieldNames ? '' : 'cancelTurn',
        subBuilder: CancelTurnResponse.$_createMessage)
    ..aOM<DecideApprovalResponse>(25, _omitFieldNames ? '' : 'decideApproval',
        subBuilder: DecideApprovalResponse.$_createMessage)
    ..aOM<AckAttentionResponse>(26, _omitFieldNames ? '' : 'ackAttention',
        subBuilder: AckAttentionResponse.$_createMessage)
    ..aOM<AckNotificationResponse>(27, _omitFieldNames ? '' : 'ackNotification',
        subBuilder: AckNotificationResponse.$_createMessage)
    ..aOM<SetSessionConfigResponse>(
        28, _omitFieldNames ? '' : 'setSessionConfig',
        subBuilder: SetSessionConfigResponse.$_createMessage)
    ..aOM<GetControlCatalogResponse>(
        29, _omitFieldNames ? '' : 'getControlCatalog',
        subBuilder: GetControlCatalogResponse.$_createMessage)
    ..aOM<ExecuteSlashCommandResponse>(
        30, _omitFieldNames ? '' : 'executeSlashCommand',
        subBuilder: ExecuteSlashCommandResponse.$_createMessage)
    ..aOM<AnnotateSessionResponse>(31, _omitFieldNames ? '' : 'annotateSession',
        subBuilder: AnnotateSessionResponse.$_createMessage)
    ..aOM<DeleteSessionResponse>(32, _omitFieldNames ? '' : 'deleteSession',
        subBuilder: DeleteSessionResponse.$_createMessage)
    ..aOM<AddAccountResponse>(33, _omitFieldNames ? '' : 'addAccount',
        subBuilder: AddAccountResponse.$_createMessage)
    ..aOM<UpdateAccountResponse>(34, _omitFieldNames ? '' : 'updateAccount',
        subBuilder: UpdateAccountResponse.$_createMessage)
    ..aOM<RemoveAccountResponse>(35, _omitFieldNames ? '' : 'removeAccount',
        subBuilder: RemoveAccountResponse.$_createMessage)
    ..aOM<StartAccountLoginResponse>(
        36, _omitFieldNames ? '' : 'startAccountLogin',
        subBuilder: StartAccountLoginResponse.$_createMessage)
    ..aOM<CancelAccountLoginResponse>(
        37, _omitFieldNames ? '' : 'cancelAccountLogin',
        subBuilder: CancelAccountLoginResponse.$_createMessage)
    ..aOM<SetAgentDefaultAccountResponse>(
        38, _omitFieldNames ? '' : 'setAgentDefaultAccount',
        subBuilder: SetAgentDefaultAccountResponse.$_createMessage)
    ..aOM<SwitchSessionAccountResponse>(
        39, _omitFieldNames ? '' : 'switchSessionAccount',
        subBuilder: SwitchSessionAccountResponse.$_createMessage)
    ..aOM<RefreshAccountQuotaResponse>(
        40, _omitFieldNames ? '' : 'refreshAccountQuota',
        subBuilder: RefreshAccountQuotaResponse.$_createMessage)
    ..aOM<GetUsageStatsResponse>(41, _omitFieldNames ? '' : 'getUsageStats',
        subBuilder: GetUsageStatsResponse.$_createMessage)
    ..aOM<ListAutomationsResponse>(42, _omitFieldNames ? '' : 'listAutomations',
        subBuilder: ListAutomationsResponse.$_createMessage)
    ..aOM<TriggerAutomationResponse>(
        43, _omitFieldNames ? '' : 'triggerAutomation',
        subBuilder: TriggerAutomationResponse.$_createMessage)
    ..aOM<GetSubagentGraphResponse>(
        44, _omitFieldNames ? '' : 'getSubagentGraph',
        subBuilder: GetSubagentGraphResponse.$_createMessage)
    ..aOM<PrepareFileAccessResponse>(
        45, _omitFieldNames ? '' : 'prepareFileAccess',
        subBuilder: PrepareFileAccessResponse.$_createMessage)
    ..aOM<ReadFileChunkResponse>(46, _omitFieldNames ? '' : 'readFileChunk',
        subBuilder: ReadFileChunkResponse.$_createMessage)
    ..aOM<GetImageThumbnailResponse>(
        47, _omitFieldNames ? '' : 'getImageThumbnail',
        subBuilder: GetImageThumbnailResponse.$_createMessage)
    ..aOM<FetchBlobResponse>(48, _omitFieldNames ? '' : 'fetchBlob',
        subBuilder: FetchBlobResponse.$_createMessage)
    ..aOM<UploadBlobChunkResponse>(49, _omitFieldNames ? '' : 'uploadBlobChunk',
        subBuilder: UploadBlobChunkResponse.$_createMessage)
    ..aOM<InvokeExtensionResponse>(50, _omitFieldNames ? '' : 'invokeExtension',
        subBuilder: InvokeExtensionResponse.$_createMessage)
    ..aOM<RespondInputResponse>(51, _omitFieldNames ? '' : 'respondInput',
        subBuilder: RespondInputResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CommandResult clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CommandResult copyWith(void Function(CommandResult) updates) =>
      super.copyWith((message) => updates(message as CommandResult))
          as CommandResult;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use CommandResult() / CommandResult.new instead')
  static CommandResult create() => CommandResult._();
  static $pb.GeneratedMessage $_createMessage() => CommandResult._();
  @$core.override
  CommandResult createEmptyInstance() => CommandResult._();
  @$core.pragma('dart2js:noInline')
  static CommandResult getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<CommandResult>(
          CommandResult.$_createMessage);
  static CommandResult? _defaultInstance;

  @$pb.TagNumber(10)
  @$pb.TagNumber(11)
  @$pb.TagNumber(12)
  @$pb.TagNumber(13)
  @$pb.TagNumber(14)
  @$pb.TagNumber(15)
  @$pb.TagNumber(16)
  @$pb.TagNumber(17)
  @$pb.TagNumber(18)
  @$pb.TagNumber(19)
  @$pb.TagNumber(20)
  @$pb.TagNumber(21)
  @$pb.TagNumber(22)
  @$pb.TagNumber(23)
  @$pb.TagNumber(24)
  @$pb.TagNumber(25)
  @$pb.TagNumber(26)
  @$pb.TagNumber(27)
  @$pb.TagNumber(28)
  @$pb.TagNumber(29)
  @$pb.TagNumber(30)
  @$pb.TagNumber(31)
  @$pb.TagNumber(32)
  @$pb.TagNumber(33)
  @$pb.TagNumber(34)
  @$pb.TagNumber(35)
  @$pb.TagNumber(36)
  @$pb.TagNumber(37)
  @$pb.TagNumber(38)
  @$pb.TagNumber(39)
  @$pb.TagNumber(40)
  @$pb.TagNumber(41)
  @$pb.TagNumber(42)
  @$pb.TagNumber(43)
  @$pb.TagNumber(44)
  @$pb.TagNumber(45)
  @$pb.TagNumber(46)
  @$pb.TagNumber(47)
  @$pb.TagNumber(48)
  @$pb.TagNumber(49)
  @$pb.TagNumber(50)
  @$pb.TagNumber(51)
  CommandResult_Body whichBody() => _CommandResult_BodyByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(10)
  @$pb.TagNumber(11)
  @$pb.TagNumber(12)
  @$pb.TagNumber(13)
  @$pb.TagNumber(14)
  @$pb.TagNumber(15)
  @$pb.TagNumber(16)
  @$pb.TagNumber(17)
  @$pb.TagNumber(18)
  @$pb.TagNumber(19)
  @$pb.TagNumber(20)
  @$pb.TagNumber(21)
  @$pb.TagNumber(22)
  @$pb.TagNumber(23)
  @$pb.TagNumber(24)
  @$pb.TagNumber(25)
  @$pb.TagNumber(26)
  @$pb.TagNumber(27)
  @$pb.TagNumber(28)
  @$pb.TagNumber(29)
  @$pb.TagNumber(30)
  @$pb.TagNumber(31)
  @$pb.TagNumber(32)
  @$pb.TagNumber(33)
  @$pb.TagNumber(34)
  @$pb.TagNumber(35)
  @$pb.TagNumber(36)
  @$pb.TagNumber(37)
  @$pb.TagNumber(38)
  @$pb.TagNumber(39)
  @$pb.TagNumber(40)
  @$pb.TagNumber(41)
  @$pb.TagNumber(42)
  @$pb.TagNumber(43)
  @$pb.TagNumber(44)
  @$pb.TagNumber(45)
  @$pb.TagNumber(46)
  @$pb.TagNumber(47)
  @$pb.TagNumber(48)
  @$pb.TagNumber(49)
  @$pb.TagNumber(50)
  @$pb.TagNumber(51)
  void clearBody() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  $core.String get cmdId => $_getSZ(0);
  @$pb.TagNumber(1)
  set cmdId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCmdId() => $_has(0);
  @$pb.TagNumber(1)
  void clearCmdId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get ok => $_getBF(1);
  @$pb.TagNumber(2)
  set ok($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasOk() => $_has(1);
  @$pb.TagNumber(2)
  void clearOk() => $_clearField(2);

  @$pb.TagNumber(3)
  $5.ProtocolError get error => $_getN(2);
  @$pb.TagNumber(3)
  set error($5.ProtocolError value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasError() => $_has(2);
  @$pb.TagNumber(3)
  void clearError() => $_clearField(3);
  @$pb.TagNumber(3)
  $5.ProtocolError ensureError() => $_ensure(2);

  @$pb.TagNumber(4)
  $fixnum.Int64 get appliedRev => $_getI64(3);
  @$pb.TagNumber(4)
  set appliedRev($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAppliedRev() => $_has(3);
  @$pb.TagNumber(4)
  void clearAppliedRev() => $_clearField(4);

  @$pb.TagNumber(10)
  SubmitInputResponse get submitInput => $_getN(4);
  @$pb.TagNumber(10)
  set submitInput(SubmitInputResponse value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasSubmitInput() => $_has(4);
  @$pb.TagNumber(10)
  void clearSubmitInput() => $_clearField(10);
  @$pb.TagNumber(10)
  SubmitInputResponse ensureSubmitInput() => $_ensure(4);

  @$pb.TagNumber(11)
  PutDraftResponse get putDraft => $_getN(5);
  @$pb.TagNumber(11)
  set putDraft(PutDraftResponse value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasPutDraft() => $_has(5);
  @$pb.TagNumber(11)
  void clearPutDraft() => $_clearField(11);
  @$pb.TagNumber(11)
  PutDraftResponse ensurePutDraft() => $_ensure(5);

  @$pb.TagNumber(12)
  EditQueueItemResponse get editQueueItem => $_getN(6);
  @$pb.TagNumber(12)
  set editQueueItem(EditQueueItemResponse value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasEditQueueItem() => $_has(6);
  @$pb.TagNumber(12)
  void clearEditQueueItem() => $_clearField(12);
  @$pb.TagNumber(12)
  EditQueueItemResponse ensureEditQueueItem() => $_ensure(6);

  @$pb.TagNumber(13)
  MoveQueueItemResponse get moveQueueItem => $_getN(7);
  @$pb.TagNumber(13)
  set moveQueueItem(MoveQueueItemResponse value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasMoveQueueItem() => $_has(7);
  @$pb.TagNumber(13)
  void clearMoveQueueItem() => $_clearField(13);
  @$pb.TagNumber(13)
  MoveQueueItemResponse ensureMoveQueueItem() => $_ensure(7);

  @$pb.TagNumber(14)
  RemoveQueueItemResponse get removeQueueItem => $_getN(8);
  @$pb.TagNumber(14)
  set removeQueueItem(RemoveQueueItemResponse value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasRemoveQueueItem() => $_has(8);
  @$pb.TagNumber(14)
  void clearRemoveQueueItem() => $_clearField(14);
  @$pb.TagNumber(14)
  RemoveQueueItemResponse ensureRemoveQueueItem() => $_ensure(8);

  @$pb.TagNumber(15)
  PullQueueItemToDraftResponse get pullQueueItemToDraft => $_getN(9);
  @$pb.TagNumber(15)
  set pullQueueItemToDraft(PullQueueItemToDraftResponse value) =>
      $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasPullQueueItemToDraft() => $_has(9);
  @$pb.TagNumber(15)
  void clearPullQueueItemToDraft() => $_clearField(15);
  @$pb.TagNumber(15)
  PullQueueItemToDraftResponse ensurePullQueueItemToDraft() => $_ensure(9);

  @$pb.TagNumber(16)
  FlushQueueItemResponse get flushQueueItem => $_getN(10);
  @$pb.TagNumber(16)
  set flushQueueItem(FlushQueueItemResponse value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasFlushQueueItem() => $_has(10);
  @$pb.TagNumber(16)
  void clearFlushQueueItem() => $_clearField(16);
  @$pb.TagNumber(16)
  FlushQueueItemResponse ensureFlushQueueItem() => $_ensure(10);

  @$pb.TagNumber(17)
  SetQueuePausedResponse get setQueuePaused => $_getN(11);
  @$pb.TagNumber(17)
  set setQueuePaused(SetQueuePausedResponse value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasSetQueuePaused() => $_has(11);
  @$pb.TagNumber(17)
  void clearSetQueuePaused() => $_clearField(17);
  @$pb.TagNumber(17)
  SetQueuePausedResponse ensureSetQueuePaused() => $_ensure(11);

  @$pb.TagNumber(18)
  ResolveDispatchConfirmationResponse get resolveDispatchConfirmation =>
      $_getN(12);
  @$pb.TagNumber(18)
  set resolveDispatchConfirmation(ResolveDispatchConfirmationResponse value) =>
      $_setField(18, value);
  @$pb.TagNumber(18)
  $core.bool hasResolveDispatchConfirmation() => $_has(12);
  @$pb.TagNumber(18)
  void clearResolveDispatchConfirmation() => $_clearField(18);
  @$pb.TagNumber(18)
  ResolveDispatchConfirmationResponse ensureResolveDispatchConfirmation() =>
      $_ensure(12);

  @$pb.TagNumber(19)
  GetDirectorySnapshotResponse get getDirectorySnapshot => $_getN(13);
  @$pb.TagNumber(19)
  set getDirectorySnapshot(GetDirectorySnapshotResponse value) =>
      $_setField(19, value);
  @$pb.TagNumber(19)
  $core.bool hasGetDirectorySnapshot() => $_has(13);
  @$pb.TagNumber(19)
  void clearGetDirectorySnapshot() => $_clearField(19);
  @$pb.TagNumber(19)
  GetDirectorySnapshotResponse ensureGetDirectorySnapshot() => $_ensure(13);

  @$pb.TagNumber(20)
  ListWorkspacesResponse get listWorkspaces => $_getN(14);
  @$pb.TagNumber(20)
  set listWorkspaces(ListWorkspacesResponse value) => $_setField(20, value);
  @$pb.TagNumber(20)
  $core.bool hasListWorkspaces() => $_has(14);
  @$pb.TagNumber(20)
  void clearListWorkspaces() => $_clearField(20);
  @$pb.TagNumber(20)
  ListWorkspacesResponse ensureListWorkspaces() => $_ensure(14);

  @$pb.TagNumber(21)
  AttachSessionResponse get attachSession => $_getN(15);
  @$pb.TagNumber(21)
  set attachSession(AttachSessionResponse value) => $_setField(21, value);
  @$pb.TagNumber(21)
  $core.bool hasAttachSession() => $_has(15);
  @$pb.TagNumber(21)
  void clearAttachSession() => $_clearField(21);
  @$pb.TagNumber(21)
  AttachSessionResponse ensureAttachSession() => $_ensure(15);

  @$pb.TagNumber(22)
  DetachSessionResponse get detachSession => $_getN(16);
  @$pb.TagNumber(22)
  set detachSession(DetachSessionResponse value) => $_setField(22, value);
  @$pb.TagNumber(22)
  $core.bool hasDetachSession() => $_has(16);
  @$pb.TagNumber(22)
  void clearDetachSession() => $_clearField(22);
  @$pb.TagNumber(22)
  DetachSessionResponse ensureDetachSession() => $_ensure(16);

  @$pb.TagNumber(23)
  FetchHistoryPageResponse get fetchHistoryPage => $_getN(17);
  @$pb.TagNumber(23)
  set fetchHistoryPage(FetchHistoryPageResponse value) => $_setField(23, value);
  @$pb.TagNumber(23)
  $core.bool hasFetchHistoryPage() => $_has(17);
  @$pb.TagNumber(23)
  void clearFetchHistoryPage() => $_clearField(23);
  @$pb.TagNumber(23)
  FetchHistoryPageResponse ensureFetchHistoryPage() => $_ensure(17);

  @$pb.TagNumber(24)
  CancelTurnResponse get cancelTurn => $_getN(18);
  @$pb.TagNumber(24)
  set cancelTurn(CancelTurnResponse value) => $_setField(24, value);
  @$pb.TagNumber(24)
  $core.bool hasCancelTurn() => $_has(18);
  @$pb.TagNumber(24)
  void clearCancelTurn() => $_clearField(24);
  @$pb.TagNumber(24)
  CancelTurnResponse ensureCancelTurn() => $_ensure(18);

  @$pb.TagNumber(25)
  DecideApprovalResponse get decideApproval => $_getN(19);
  @$pb.TagNumber(25)
  set decideApproval(DecideApprovalResponse value) => $_setField(25, value);
  @$pb.TagNumber(25)
  $core.bool hasDecideApproval() => $_has(19);
  @$pb.TagNumber(25)
  void clearDecideApproval() => $_clearField(25);
  @$pb.TagNumber(25)
  DecideApprovalResponse ensureDecideApproval() => $_ensure(19);

  @$pb.TagNumber(26)
  AckAttentionResponse get ackAttention => $_getN(20);
  @$pb.TagNumber(26)
  set ackAttention(AckAttentionResponse value) => $_setField(26, value);
  @$pb.TagNumber(26)
  $core.bool hasAckAttention() => $_has(20);
  @$pb.TagNumber(26)
  void clearAckAttention() => $_clearField(26);
  @$pb.TagNumber(26)
  AckAttentionResponse ensureAckAttention() => $_ensure(20);

  @$pb.TagNumber(27)
  AckNotificationResponse get ackNotification => $_getN(21);
  @$pb.TagNumber(27)
  set ackNotification(AckNotificationResponse value) => $_setField(27, value);
  @$pb.TagNumber(27)
  $core.bool hasAckNotification() => $_has(21);
  @$pb.TagNumber(27)
  void clearAckNotification() => $_clearField(27);
  @$pb.TagNumber(27)
  AckNotificationResponse ensureAckNotification() => $_ensure(21);

  @$pb.TagNumber(28)
  SetSessionConfigResponse get setSessionConfig => $_getN(22);
  @$pb.TagNumber(28)
  set setSessionConfig(SetSessionConfigResponse value) => $_setField(28, value);
  @$pb.TagNumber(28)
  $core.bool hasSetSessionConfig() => $_has(22);
  @$pb.TagNumber(28)
  void clearSetSessionConfig() => $_clearField(28);
  @$pb.TagNumber(28)
  SetSessionConfigResponse ensureSetSessionConfig() => $_ensure(22);

  @$pb.TagNumber(29)
  GetControlCatalogResponse get getControlCatalog => $_getN(23);
  @$pb.TagNumber(29)
  set getControlCatalog(GetControlCatalogResponse value) =>
      $_setField(29, value);
  @$pb.TagNumber(29)
  $core.bool hasGetControlCatalog() => $_has(23);
  @$pb.TagNumber(29)
  void clearGetControlCatalog() => $_clearField(29);
  @$pb.TagNumber(29)
  GetControlCatalogResponse ensureGetControlCatalog() => $_ensure(23);

  @$pb.TagNumber(30)
  ExecuteSlashCommandResponse get executeSlashCommand => $_getN(24);
  @$pb.TagNumber(30)
  set executeSlashCommand(ExecuteSlashCommandResponse value) =>
      $_setField(30, value);
  @$pb.TagNumber(30)
  $core.bool hasExecuteSlashCommand() => $_has(24);
  @$pb.TagNumber(30)
  void clearExecuteSlashCommand() => $_clearField(30);
  @$pb.TagNumber(30)
  ExecuteSlashCommandResponse ensureExecuteSlashCommand() => $_ensure(24);

  @$pb.TagNumber(31)
  AnnotateSessionResponse get annotateSession => $_getN(25);
  @$pb.TagNumber(31)
  set annotateSession(AnnotateSessionResponse value) => $_setField(31, value);
  @$pb.TagNumber(31)
  $core.bool hasAnnotateSession() => $_has(25);
  @$pb.TagNumber(31)
  void clearAnnotateSession() => $_clearField(31);
  @$pb.TagNumber(31)
  AnnotateSessionResponse ensureAnnotateSession() => $_ensure(25);

  @$pb.TagNumber(32)
  DeleteSessionResponse get deleteSession => $_getN(26);
  @$pb.TagNumber(32)
  set deleteSession(DeleteSessionResponse value) => $_setField(32, value);
  @$pb.TagNumber(32)
  $core.bool hasDeleteSession() => $_has(26);
  @$pb.TagNumber(32)
  void clearDeleteSession() => $_clearField(32);
  @$pb.TagNumber(32)
  DeleteSessionResponse ensureDeleteSession() => $_ensure(26);

  @$pb.TagNumber(33)
  AddAccountResponse get addAccount => $_getN(27);
  @$pb.TagNumber(33)
  set addAccount(AddAccountResponse value) => $_setField(33, value);
  @$pb.TagNumber(33)
  $core.bool hasAddAccount() => $_has(27);
  @$pb.TagNumber(33)
  void clearAddAccount() => $_clearField(33);
  @$pb.TagNumber(33)
  AddAccountResponse ensureAddAccount() => $_ensure(27);

  @$pb.TagNumber(34)
  UpdateAccountResponse get updateAccount => $_getN(28);
  @$pb.TagNumber(34)
  set updateAccount(UpdateAccountResponse value) => $_setField(34, value);
  @$pb.TagNumber(34)
  $core.bool hasUpdateAccount() => $_has(28);
  @$pb.TagNumber(34)
  void clearUpdateAccount() => $_clearField(34);
  @$pb.TagNumber(34)
  UpdateAccountResponse ensureUpdateAccount() => $_ensure(28);

  @$pb.TagNumber(35)
  RemoveAccountResponse get removeAccount => $_getN(29);
  @$pb.TagNumber(35)
  set removeAccount(RemoveAccountResponse value) => $_setField(35, value);
  @$pb.TagNumber(35)
  $core.bool hasRemoveAccount() => $_has(29);
  @$pb.TagNumber(35)
  void clearRemoveAccount() => $_clearField(35);
  @$pb.TagNumber(35)
  RemoveAccountResponse ensureRemoveAccount() => $_ensure(29);

  @$pb.TagNumber(36)
  StartAccountLoginResponse get startAccountLogin => $_getN(30);
  @$pb.TagNumber(36)
  set startAccountLogin(StartAccountLoginResponse value) =>
      $_setField(36, value);
  @$pb.TagNumber(36)
  $core.bool hasStartAccountLogin() => $_has(30);
  @$pb.TagNumber(36)
  void clearStartAccountLogin() => $_clearField(36);
  @$pb.TagNumber(36)
  StartAccountLoginResponse ensureStartAccountLogin() => $_ensure(30);

  @$pb.TagNumber(37)
  CancelAccountLoginResponse get cancelAccountLogin => $_getN(31);
  @$pb.TagNumber(37)
  set cancelAccountLogin(CancelAccountLoginResponse value) =>
      $_setField(37, value);
  @$pb.TagNumber(37)
  $core.bool hasCancelAccountLogin() => $_has(31);
  @$pb.TagNumber(37)
  void clearCancelAccountLogin() => $_clearField(37);
  @$pb.TagNumber(37)
  CancelAccountLoginResponse ensureCancelAccountLogin() => $_ensure(31);

  @$pb.TagNumber(38)
  SetAgentDefaultAccountResponse get setAgentDefaultAccount => $_getN(32);
  @$pb.TagNumber(38)
  set setAgentDefaultAccount(SetAgentDefaultAccountResponse value) =>
      $_setField(38, value);
  @$pb.TagNumber(38)
  $core.bool hasSetAgentDefaultAccount() => $_has(32);
  @$pb.TagNumber(38)
  void clearSetAgentDefaultAccount() => $_clearField(38);
  @$pb.TagNumber(38)
  SetAgentDefaultAccountResponse ensureSetAgentDefaultAccount() => $_ensure(32);

  @$pb.TagNumber(39)
  SwitchSessionAccountResponse get switchSessionAccount => $_getN(33);
  @$pb.TagNumber(39)
  set switchSessionAccount(SwitchSessionAccountResponse value) =>
      $_setField(39, value);
  @$pb.TagNumber(39)
  $core.bool hasSwitchSessionAccount() => $_has(33);
  @$pb.TagNumber(39)
  void clearSwitchSessionAccount() => $_clearField(39);
  @$pb.TagNumber(39)
  SwitchSessionAccountResponse ensureSwitchSessionAccount() => $_ensure(33);

  @$pb.TagNumber(40)
  RefreshAccountQuotaResponse get refreshAccountQuota => $_getN(34);
  @$pb.TagNumber(40)
  set refreshAccountQuota(RefreshAccountQuotaResponse value) =>
      $_setField(40, value);
  @$pb.TagNumber(40)
  $core.bool hasRefreshAccountQuota() => $_has(34);
  @$pb.TagNumber(40)
  void clearRefreshAccountQuota() => $_clearField(40);
  @$pb.TagNumber(40)
  RefreshAccountQuotaResponse ensureRefreshAccountQuota() => $_ensure(34);

  @$pb.TagNumber(41)
  GetUsageStatsResponse get getUsageStats => $_getN(35);
  @$pb.TagNumber(41)
  set getUsageStats(GetUsageStatsResponse value) => $_setField(41, value);
  @$pb.TagNumber(41)
  $core.bool hasGetUsageStats() => $_has(35);
  @$pb.TagNumber(41)
  void clearGetUsageStats() => $_clearField(41);
  @$pb.TagNumber(41)
  GetUsageStatsResponse ensureGetUsageStats() => $_ensure(35);

  @$pb.TagNumber(42)
  ListAutomationsResponse get listAutomations => $_getN(36);
  @$pb.TagNumber(42)
  set listAutomations(ListAutomationsResponse value) => $_setField(42, value);
  @$pb.TagNumber(42)
  $core.bool hasListAutomations() => $_has(36);
  @$pb.TagNumber(42)
  void clearListAutomations() => $_clearField(42);
  @$pb.TagNumber(42)
  ListAutomationsResponse ensureListAutomations() => $_ensure(36);

  @$pb.TagNumber(43)
  TriggerAutomationResponse get triggerAutomation => $_getN(37);
  @$pb.TagNumber(43)
  set triggerAutomation(TriggerAutomationResponse value) =>
      $_setField(43, value);
  @$pb.TagNumber(43)
  $core.bool hasTriggerAutomation() => $_has(37);
  @$pb.TagNumber(43)
  void clearTriggerAutomation() => $_clearField(43);
  @$pb.TagNumber(43)
  TriggerAutomationResponse ensureTriggerAutomation() => $_ensure(37);

  @$pb.TagNumber(44)
  GetSubagentGraphResponse get getSubagentGraph => $_getN(38);
  @$pb.TagNumber(44)
  set getSubagentGraph(GetSubagentGraphResponse value) => $_setField(44, value);
  @$pb.TagNumber(44)
  $core.bool hasGetSubagentGraph() => $_has(38);
  @$pb.TagNumber(44)
  void clearGetSubagentGraph() => $_clearField(44);
  @$pb.TagNumber(44)
  GetSubagentGraphResponse ensureGetSubagentGraph() => $_ensure(38);

  @$pb.TagNumber(45)
  PrepareFileAccessResponse get prepareFileAccess => $_getN(39);
  @$pb.TagNumber(45)
  set prepareFileAccess(PrepareFileAccessResponse value) =>
      $_setField(45, value);
  @$pb.TagNumber(45)
  $core.bool hasPrepareFileAccess() => $_has(39);
  @$pb.TagNumber(45)
  void clearPrepareFileAccess() => $_clearField(45);
  @$pb.TagNumber(45)
  PrepareFileAccessResponse ensurePrepareFileAccess() => $_ensure(39);

  @$pb.TagNumber(46)
  ReadFileChunkResponse get readFileChunk => $_getN(40);
  @$pb.TagNumber(46)
  set readFileChunk(ReadFileChunkResponse value) => $_setField(46, value);
  @$pb.TagNumber(46)
  $core.bool hasReadFileChunk() => $_has(40);
  @$pb.TagNumber(46)
  void clearReadFileChunk() => $_clearField(46);
  @$pb.TagNumber(46)
  ReadFileChunkResponse ensureReadFileChunk() => $_ensure(40);

  @$pb.TagNumber(47)
  GetImageThumbnailResponse get getImageThumbnail => $_getN(41);
  @$pb.TagNumber(47)
  set getImageThumbnail(GetImageThumbnailResponse value) =>
      $_setField(47, value);
  @$pb.TagNumber(47)
  $core.bool hasGetImageThumbnail() => $_has(41);
  @$pb.TagNumber(47)
  void clearGetImageThumbnail() => $_clearField(47);
  @$pb.TagNumber(47)
  GetImageThumbnailResponse ensureGetImageThumbnail() => $_ensure(41);

  @$pb.TagNumber(48)
  FetchBlobResponse get fetchBlob => $_getN(42);
  @$pb.TagNumber(48)
  set fetchBlob(FetchBlobResponse value) => $_setField(48, value);
  @$pb.TagNumber(48)
  $core.bool hasFetchBlob() => $_has(42);
  @$pb.TagNumber(48)
  void clearFetchBlob() => $_clearField(48);
  @$pb.TagNumber(48)
  FetchBlobResponse ensureFetchBlob() => $_ensure(42);

  @$pb.TagNumber(49)
  UploadBlobChunkResponse get uploadBlobChunk => $_getN(43);
  @$pb.TagNumber(49)
  set uploadBlobChunk(UploadBlobChunkResponse value) => $_setField(49, value);
  @$pb.TagNumber(49)
  $core.bool hasUploadBlobChunk() => $_has(43);
  @$pb.TagNumber(49)
  void clearUploadBlobChunk() => $_clearField(49);
  @$pb.TagNumber(49)
  UploadBlobChunkResponse ensureUploadBlobChunk() => $_ensure(43);

  @$pb.TagNumber(50)
  InvokeExtensionResponse get invokeExtension => $_getN(44);
  @$pb.TagNumber(50)
  set invokeExtension(InvokeExtensionResponse value) => $_setField(50, value);
  @$pb.TagNumber(50)
  $core.bool hasInvokeExtension() => $_has(44);
  @$pb.TagNumber(50)
  void clearInvokeExtension() => $_clearField(50);
  @$pb.TagNumber(50)
  InvokeExtensionResponse ensureInvokeExtension() => $_ensure(44);

  @$pb.TagNumber(51)
  RespondInputResponse get respondInput => $_getN(45);
  @$pb.TagNumber(51)
  set respondInput(RespondInputResponse value) => $_setField(51, value);
  @$pb.TagNumber(51)
  $core.bool hasRespondInput() => $_has(45);
  @$pb.TagNumber(51)
  void clearRespondInput() => $_clearField(51);
  @$pb.TagNumber(51)
  RespondInputResponse ensureRespondInput() => $_ensure(45);
}

/// RespondInputRequest delivers the user's answer to a pending interactive input request (WAITING_INPUT).
class RespondInputRequest extends $pb.GeneratedMessage {
  factory RespondInputRequest({
    $core.String? sessionId,
    $core.String? requestId,
    $core.String? text,
  }) {
    final result = RespondInputRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (requestId != null) result.requestId = requestId;
    if (text != null) result.text = text;
    return result;
  }

  RespondInputRequest._();

  factory RespondInputRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RespondInputRequest()..mergeFromBuffer(data, registry);
  factory RespondInputRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RespondInputRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RespondInputRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: RespondInputRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'requestId')
    ..aOS(3, _omitFieldNames ? '' : 'text')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RespondInputRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RespondInputRequest copyWith(void Function(RespondInputRequest) updates) =>
      super.copyWith((message) => updates(message as RespondInputRequest))
          as RespondInputRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use RespondInputRequest() / RespondInputRequest.new instead')
  static RespondInputRequest create() => RespondInputRequest._();
  static $pb.GeneratedMessage $_createMessage() => RespondInputRequest._();
  @$core.override
  RespondInputRequest createEmptyInstance() => RespondInputRequest._();
  @$core.pragma('dart2js:noInline')
  static RespondInputRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RespondInputRequest>(
          RespondInputRequest.$_createMessage);
  static RespondInputRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get requestId => $_getSZ(1);
  @$pb.TagNumber(2)
  set requestId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRequestId() => $_has(1);
  @$pb.TagNumber(2)
  void clearRequestId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get text => $_getSZ(2);
  @$pb.TagNumber(3)
  set text($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasText() => $_has(2);
  @$pb.TagNumber(3)
  void clearText() => $_clearField(3);
}

/// RespondInputResponse confirms resolution of a pending interactive input request.
class RespondInputResponse extends $pb.GeneratedMessage {
  factory RespondInputResponse({
    $core.String? sessionId,
    $core.String? requestId,
    $core.bool? resolved,
    $fixnum.Int64? appliedRev,
  }) {
    final result = RespondInputResponse._();
    if (sessionId != null) result.sessionId = sessionId;
    if (requestId != null) result.requestId = requestId;
    if (resolved != null) result.resolved = resolved;
    if (appliedRev != null) result.appliedRev = appliedRev;
    return result;
  }

  RespondInputResponse._();

  factory RespondInputResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RespondInputResponse()..mergeFromBuffer(data, registry);
  factory RespondInputResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RespondInputResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RespondInputResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: RespondInputResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'requestId')
    ..aOB(3, _omitFieldNames ? '' : 'resolved')
    ..a<$fixnum.Int64>(
        4, _omitFieldNames ? '' : 'appliedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RespondInputResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RespondInputResponse copyWith(void Function(RespondInputResponse) updates) =>
      super.copyWith((message) => updates(message as RespondInputResponse))
          as RespondInputResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RespondInputResponse() / RespondInputResponse.new instead')
  static RespondInputResponse create() => RespondInputResponse._();
  static $pb.GeneratedMessage $_createMessage() => RespondInputResponse._();
  @$core.override
  RespondInputResponse createEmptyInstance() => RespondInputResponse._();
  @$core.pragma('dart2js:noInline')
  static RespondInputResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RespondInputResponse>(
          RespondInputResponse.$_createMessage);
  static RespondInputResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get requestId => $_getSZ(1);
  @$pb.TagNumber(2)
  set requestId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRequestId() => $_has(1);
  @$pb.TagNumber(2)
  void clearRequestId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get resolved => $_getBF(2);
  @$pb.TagNumber(3)
  set resolved($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasResolved() => $_has(2);
  @$pb.TagNumber(3)
  void clearResolved() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get appliedRev => $_getI64(3);
  @$pb.TagNumber(4)
  set appliedRev($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAppliedRev() => $_has(3);
  @$pb.TagNumber(4)
  void clearAppliedRev() => $_clearField(4);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
