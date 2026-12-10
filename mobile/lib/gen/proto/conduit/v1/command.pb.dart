// This is a generated file - do not edit.
//
// Generated from conduit/v1/command.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;

import 'approval.pb.dart' as $2;
import 'command.pbenum.dart';
import 'control.pb.dart' as $1;
import 'session.pb.dart' as $0;

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'command.pbenum.dart';

/// ProtocolError carries machine-readable and human-readable failure context.
class ProtocolError extends $pb.GeneratedMessage {
  factory ProtocolError({
    ErrorCode? code,
    $core.String? message,
    $core.bool? retryable,
    $core.String? detailJson,
  }) {
    final result = ProtocolError._();
    if (code != null) result.code = code;
    if (message != null) result.message = message;
    if (retryable != null) result.retryable = retryable;
    if (detailJson != null) result.detailJson = detailJson;
    return result;
  }

  ProtocolError._();

  factory ProtocolError.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ProtocolError()..mergeFromBuffer(data, registry);
  factory ProtocolError.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ProtocolError()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ProtocolError',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: ProtocolError.$_createMessage)
    ..aE<ErrorCode>(1, _omitFieldNames ? '' : 'code',
        enumValues: ErrorCode.values)
    ..aOS(2, _omitFieldNames ? '' : 'message')
    ..aOB(3, _omitFieldNames ? '' : 'retryable')
    ..aOS(4, _omitFieldNames ? '' : 'detailJson')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ProtocolError clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ProtocolError copyWith(void Function(ProtocolError) updates) =>
      super.copyWith((message) => updates(message as ProtocolError))
          as ProtocolError;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ProtocolError() / ProtocolError.new instead')
  static ProtocolError create() => ProtocolError._();
  static $pb.GeneratedMessage $_createMessage() => ProtocolError._();
  @$core.override
  ProtocolError createEmptyInstance() => ProtocolError._();
  @$core.pragma('dart2js:noInline')
  static ProtocolError getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ProtocolError>(
          ProtocolError.$_createMessage);
  static ProtocolError? _defaultInstance;

  @$pb.TagNumber(1)
  ErrorCode get code => $_getN(0);
  @$pb.TagNumber(1)
  set code(ErrorCode value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasCode() => $_has(0);
  @$pb.TagNumber(1)
  void clearCode() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get message => $_getSZ(1);
  @$pb.TagNumber(2)
  set message($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasMessage() => $_has(1);
  @$pb.TagNumber(2)
  void clearMessage() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get retryable => $_getBF(2);
  @$pb.TagNumber(3)
  set retryable($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRetryable() => $_has(2);
  @$pb.TagNumber(3)
  void clearRetryable() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get detailJson => $_getSZ(3);
  @$pb.TagNumber(4)
  set detailJson($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasDetailJson() => $_has(3);
  @$pb.TagNumber(4)
  void clearDetailJson() => $_clearField(4);
}

/// ListSessionsRequest queries known sessions across all or selected adapters.
class ListSessionsRequest extends $pb.GeneratedMessage {
  factory ListSessionsRequest({
    $core.bool? includeArchived,
    $core.String? agentIdFilter,
    $core.int? pageSize,
    $core.String? pageToken,
  }) {
    final result = ListSessionsRequest._();
    if (includeArchived != null) result.includeArchived = includeArchived;
    if (agentIdFilter != null) result.agentIdFilter = agentIdFilter;
    if (pageSize != null) result.pageSize = pageSize;
    if (pageToken != null) result.pageToken = pageToken;
    return result;
  }

  ListSessionsRequest._();

  factory ListSessionsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionsRequest()..mergeFromBuffer(data, registry);
  factory ListSessionsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSessionsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: ListSessionsRequest.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'includeArchived')
    ..aOS(2, _omitFieldNames ? '' : 'agentIdFilter')
    ..aI(3, _omitFieldNames ? '' : 'pageSize')
    ..aOS(4, _omitFieldNames ? '' : 'pageToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionsRequest copyWith(void Function(ListSessionsRequest) updates) =>
      super.copyWith((message) => updates(message as ListSessionsRequest))
          as ListSessionsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use ListSessionsRequest() / ListSessionsRequest.new instead')
  static ListSessionsRequest create() => ListSessionsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListSessionsRequest._();
  @$core.override
  ListSessionsRequest createEmptyInstance() => ListSessionsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListSessionsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListSessionsRequest>(
          ListSessionsRequest.$_createMessage);
  static ListSessionsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get includeArchived => $_getBF(0);
  @$pb.TagNumber(1)
  set includeArchived($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasIncludeArchived() => $_has(0);
  @$pb.TagNumber(1)
  void clearIncludeArchived() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get agentIdFilter => $_getSZ(1);
  @$pb.TagNumber(2)
  set agentIdFilter($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAgentIdFilter() => $_has(1);
  @$pb.TagNumber(2)
  void clearAgentIdFilter() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get pageSize => $_getIZ(2);
  @$pb.TagNumber(3)
  set pageSize($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPageSize() => $_has(2);
  @$pb.TagNumber(3)
  void clearPageSize() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get pageToken => $_getSZ(3);
  @$pb.TagNumber(4)
  set pageToken($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasPageToken() => $_has(3);
  @$pb.TagNumber(4)
  void clearPageToken() => $_clearField(4);
}

/// ListSessionsResponse returns matching sessions ordered by updated_at_ms descending.
class ListSessionsResponse extends $pb.GeneratedMessage {
  factory ListSessionsResponse({
    $core.Iterable<$0.Session>? sessions,
    $core.String? nextPageToken,
  }) {
    final result = ListSessionsResponse._();
    if (sessions != null) result.sessions.addAll(sessions);
    if (nextPageToken != null) result.nextPageToken = nextPageToken;
    return result;
  }

  ListSessionsResponse._();

  factory ListSessionsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionsResponse()..mergeFromBuffer(data, registry);
  factory ListSessionsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSessionsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: ListSessionsResponse.$_createMessage)
    ..pPM<$0.Session>(1, _omitFieldNames ? '' : 'sessions',
        subBuilder: $0.Session.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'nextPageToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionsResponse copyWith(void Function(ListSessionsResponse) updates) =>
      super.copyWith((message) => updates(message as ListSessionsResponse))
          as ListSessionsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListSessionsResponse() / ListSessionsResponse.new instead')
  static ListSessionsResponse create() => ListSessionsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListSessionsResponse._();
  @$core.override
  ListSessionsResponse createEmptyInstance() => ListSessionsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListSessionsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListSessionsResponse>(
          ListSessionsResponse.$_createMessage);
  static ListSessionsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$0.Session> get sessions => $_getList(0);

  @$pb.TagNumber(2)
  $core.String get nextPageToken => $_getSZ(1);
  @$pb.TagNumber(2)
  set nextPageToken($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasNextPageToken() => $_has(1);
  @$pb.TagNumber(2)
  void clearNextPageToken() => $_clearField(2);
}

/// CreateSessionRequest asks an adapter to spawn a new managed session.
class CreateSessionRequest extends $pb.GeneratedMessage {
  factory CreateSessionRequest({
    $core.String? agentId,
    $core.String? workspaceRoot,
    $core.String? title,
    $core.String? modelName,
    $core.String? initialPrompt,
    $core.String? optionsJson,
    $1.ModelSelection? modelOverride,
    $core.Iterable<$1.SettingValue>? settingOverrides,
  }) {
    final result = CreateSessionRequest._();
    if (agentId != null) result.agentId = agentId;
    if (workspaceRoot != null) result.workspaceRoot = workspaceRoot;
    if (title != null) result.title = title;
    if (modelName != null) result.modelName = modelName;
    if (initialPrompt != null) result.initialPrompt = initialPrompt;
    if (optionsJson != null) result.optionsJson = optionsJson;
    if (modelOverride != null) result.modelOverride = modelOverride;
    if (settingOverrides != null)
      result.settingOverrides.addAll(settingOverrides);
    return result;
  }

  CreateSessionRequest._();

  factory CreateSessionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateSessionRequest()..mergeFromBuffer(data, registry);
  factory CreateSessionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateSessionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateSessionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: CreateSessionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'agentId')
    ..aOS(2, _omitFieldNames ? '' : 'workspaceRoot')
    ..aOS(3, _omitFieldNames ? '' : 'title')
    ..aOS(4, _omitFieldNames ? '' : 'modelName')
    ..aOS(5, _omitFieldNames ? '' : 'initialPrompt')
    ..aOS(6, _omitFieldNames ? '' : 'optionsJson')
    ..aOM<$1.ModelSelection>(7, _omitFieldNames ? '' : 'modelOverride',
        subBuilder: $1.ModelSelection.$_createMessage)
    ..pPM<$1.SettingValue>(8, _omitFieldNames ? '' : 'settingOverrides',
        subBuilder: $1.SettingValue.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateSessionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateSessionRequest copyWith(void Function(CreateSessionRequest) updates) =>
      super.copyWith((message) => updates(message as CreateSessionRequest))
          as CreateSessionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CreateSessionRequest() / CreateSessionRequest.new instead')
  static CreateSessionRequest create() => CreateSessionRequest._();
  static $pb.GeneratedMessage $_createMessage() => CreateSessionRequest._();
  @$core.override
  CreateSessionRequest createEmptyInstance() => CreateSessionRequest._();
  @$core.pragma('dart2js:noInline')
  static CreateSessionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateSessionRequest>(
          CreateSessionRequest.$_createMessage);
  static CreateSessionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get agentId => $_getSZ(0);
  @$pb.TagNumber(1)
  set agentId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAgentId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAgentId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get workspaceRoot => $_getSZ(1);
  @$pb.TagNumber(2)
  set workspaceRoot($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasWorkspaceRoot() => $_has(1);
  @$pb.TagNumber(2)
  void clearWorkspaceRoot() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get title => $_getSZ(2);
  @$pb.TagNumber(3)
  set title($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTitle() => $_has(2);
  @$pb.TagNumber(3)
  void clearTitle() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get modelName => $_getSZ(3);
  @$pb.TagNumber(4)
  set modelName($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasModelName() => $_has(3);
  @$pb.TagNumber(4)
  void clearModelName() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get initialPrompt => $_getSZ(4);
  @$pb.TagNumber(5)
  set initialPrompt($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasInitialPrompt() => $_has(4);
  @$pb.TagNumber(5)
  void clearInitialPrompt() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get optionsJson => $_getSZ(5);
  @$pb.TagNumber(6)
  set optionsJson($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasOptionsJson() => $_has(5);
  @$pb.TagNumber(6)
  void clearOptionsJson() => $_clearField(6);

  @$pb.TagNumber(7)
  $1.ModelSelection get modelOverride => $_getN(6);
  @$pb.TagNumber(7)
  set modelOverride($1.ModelSelection value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasModelOverride() => $_has(6);
  @$pb.TagNumber(7)
  void clearModelOverride() => $_clearField(7);
  @$pb.TagNumber(7)
  $1.ModelSelection ensureModelOverride() => $_ensure(6);

  @$pb.TagNumber(8)
  $pb.PbList<$1.SettingValue> get settingOverrides => $_getList(7);
}

/// CreateSessionResponse returns the newly created session metadata.
class CreateSessionResponse extends $pb.GeneratedMessage {
  factory CreateSessionResponse({
    $0.Session? session,
  }) {
    final result = CreateSessionResponse._();
    if (session != null) result.session = session;
    return result;
  }

  CreateSessionResponse._();

  factory CreateSessionResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateSessionResponse()..mergeFromBuffer(data, registry);
  factory CreateSessionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateSessionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateSessionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: CreateSessionResponse.$_createMessage)
    ..aOM<$0.Session>(1, _omitFieldNames ? '' : 'session',
        subBuilder: $0.Session.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateSessionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateSessionResponse copyWith(
          void Function(CreateSessionResponse) updates) =>
      super.copyWith((message) => updates(message as CreateSessionResponse))
          as CreateSessionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CreateSessionResponse() / CreateSessionResponse.new instead')
  static CreateSessionResponse create() => CreateSessionResponse._();
  static $pb.GeneratedMessage $_createMessage() => CreateSessionResponse._();
  @$core.override
  CreateSessionResponse createEmptyInstance() => CreateSessionResponse._();
  @$core.pragma('dart2js:noInline')
  static CreateSessionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateSessionResponse>(
          CreateSessionResponse.$_createMessage);
  static CreateSessionResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $0.Session get session => $_getN(0);
  @$pb.TagNumber(1)
  set session($0.Session value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSession() => $_has(0);
  @$pb.TagNumber(1)
  void clearSession() => $_clearField(1);
  @$pb.TagNumber(1)
  $0.Session ensureSession() => $_ensure(0);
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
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

/// AttachSessionResponse confirms subscription bounds before replay and live frames stream.
class AttachSessionResponse extends $pb.GeneratedMessage {
  factory AttachSessionResponse({
    $0.Session? session,
    $fixnum.Int64? headSeq,
    $core.bool? willSendSnapshot,
    $fixnum.Int64? replayFromSeq,
    $fixnum.Int64? replayToSeq,
  }) {
    final result = AttachSessionResponse._();
    if (session != null) result.session = session;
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: AttachSessionResponse.$_createMessage)
    ..aOM<$0.Session>(1, _omitFieldNames ? '' : 'session',
        subBuilder: $0.Session.$_createMessage)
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
  $0.Session get session => $_getN(0);
  @$pb.TagNumber(1)
  set session($0.Session value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSession() => $_has(0);
  @$pb.TagNumber(1)
  void clearSession() => $_clearField(1);
  @$pb.TagNumber(1)
  $0.Session ensureSession() => $_ensure(0);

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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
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

/// SendTurnRequest submits a new user prompt to a session supporting send_message.
class SendTurnRequest extends $pb.GeneratedMessage {
  factory SendTurnRequest({
    $core.String? sessionId,
    $core.String? prompt,
    $core.Iterable<$core.String>? attachmentBlobIds,
    $core.String? optionsJson,
    $1.ModelSelection? modelOverride,
    $core.Iterable<$1.SettingValue>? settingOverrides,
  }) {
    final result = SendTurnRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (prompt != null) result.prompt = prompt;
    if (attachmentBlobIds != null)
      result.attachmentBlobIds.addAll(attachmentBlobIds);
    if (optionsJson != null) result.optionsJson = optionsJson;
    if (modelOverride != null) result.modelOverride = modelOverride;
    if (settingOverrides != null)
      result.settingOverrides.addAll(settingOverrides);
    return result;
  }

  SendTurnRequest._();

  factory SendTurnRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SendTurnRequest()..mergeFromBuffer(data, registry);
  factory SendTurnRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SendTurnRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SendTurnRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: SendTurnRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'prompt')
    ..pPS(3, _omitFieldNames ? '' : 'attachmentBlobIds')
    ..aOS(4, _omitFieldNames ? '' : 'optionsJson')
    ..aOM<$1.ModelSelection>(5, _omitFieldNames ? '' : 'modelOverride',
        subBuilder: $1.ModelSelection.$_createMessage)
    ..pPM<$1.SettingValue>(6, _omitFieldNames ? '' : 'settingOverrides',
        subBuilder: $1.SettingValue.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SendTurnRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SendTurnRequest copyWith(void Function(SendTurnRequest) updates) =>
      super.copyWith((message) => updates(message as SendTurnRequest))
          as SendTurnRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SendTurnRequest() / SendTurnRequest.new instead')
  static SendTurnRequest create() => SendTurnRequest._();
  static $pb.GeneratedMessage $_createMessage() => SendTurnRequest._();
  @$core.override
  SendTurnRequest createEmptyInstance() => SendTurnRequest._();
  @$core.pragma('dart2js:noInline')
  static SendTurnRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SendTurnRequest>(
          SendTurnRequest.$_createMessage);
  static SendTurnRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get prompt => $_getSZ(1);
  @$pb.TagNumber(2)
  set prompt($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPrompt() => $_has(1);
  @$pb.TagNumber(2)
  void clearPrompt() => $_clearField(2);

  @$pb.TagNumber(3)
  $pb.PbList<$core.String> get attachmentBlobIds => $_getList(2);

  @$pb.TagNumber(4)
  $core.String get optionsJson => $_getSZ(3);
  @$pb.TagNumber(4)
  set optionsJson($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasOptionsJson() => $_has(3);
  @$pb.TagNumber(4)
  void clearOptionsJson() => $_clearField(4);

  @$pb.TagNumber(5)
  $1.ModelSelection get modelOverride => $_getN(4);
  @$pb.TagNumber(5)
  set modelOverride($1.ModelSelection value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasModelOverride() => $_has(4);
  @$pb.TagNumber(5)
  void clearModelOverride() => $_clearField(5);
  @$pb.TagNumber(5)
  $1.ModelSelection ensureModelOverride() => $_ensure(4);

  @$pb.TagNumber(6)
  $pb.PbList<$1.SettingValue> get settingOverrides => $_getList(5);
}

/// SendTurnResponse acknowledges turn acceptance.
class SendTurnResponse extends $pb.GeneratedMessage {
  factory SendTurnResponse({
    $core.String? turnId,
    $fixnum.Int64? acceptedSeq,
  }) {
    final result = SendTurnResponse._();
    if (turnId != null) result.turnId = turnId;
    if (acceptedSeq != null) result.acceptedSeq = acceptedSeq;
    return result;
  }

  SendTurnResponse._();

  factory SendTurnResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SendTurnResponse()..mergeFromBuffer(data, registry);
  factory SendTurnResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SendTurnResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SendTurnResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: SendTurnResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'turnId')
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'acceptedSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SendTurnResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SendTurnResponse copyWith(void Function(SendTurnResponse) updates) =>
      super.copyWith((message) => updates(message as SendTurnResponse))
          as SendTurnResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SendTurnResponse() / SendTurnResponse.new instead')
  static SendTurnResponse create() => SendTurnResponse._();
  static $pb.GeneratedMessage $_createMessage() => SendTurnResponse._();
  @$core.override
  SendTurnResponse createEmptyInstance() => SendTurnResponse._();
  @$core.pragma('dart2js:noInline')
  static SendTurnResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SendTurnResponse>(
          SendTurnResponse.$_createMessage);
  static SendTurnResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get turnId => $_getSZ(0);
  @$pb.TagNumber(1)
  set turnId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasTurnId() => $_has(0);
  @$pb.TagNumber(1)
  void clearTurnId() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get acceptedSeq => $_getI64(1);
  @$pb.TagNumber(2)
  set acceptedSeq($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAcceptedSeq() => $_has(1);
  @$pb.TagNumber(2)
  void clearAcceptedSeq() => $_clearField(2);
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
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
    $2.ApprovalDecision? decision,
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: DecideApprovalRequest.$_createMessage)
    ..aOM<$2.ApprovalDecision>(1, _omitFieldNames ? '' : 'decision',
        subBuilder: $2.ApprovalDecision.$_createMessage)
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
  $2.ApprovalDecision get decision => $_getN(0);
  @$pb.TagNumber(1)
  set decision($2.ApprovalDecision value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDecision() => $_has(0);
  @$pb.TagNumber(1)
  void clearDecision() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.ApprovalDecision ensureDecision() => $_ensure(0);
}

/// DecideApprovalResponse returns the authoritative Approval record and conflict/replay flags.
class DecideApprovalResponse extends $pb.GeneratedMessage {
  factory DecideApprovalResponse({
    $2.Approval? approval,
    $core.bool? idempotentReplay,
    $core.bool? conflict,
  }) {
    final result = DecideApprovalResponse._();
    if (approval != null) result.approval = approval;
    if (idempotentReplay != null) result.idempotentReplay = idempotentReplay;
    if (conflict != null) result.conflict = conflict;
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: DecideApprovalResponse.$_createMessage)
    ..aOM<$2.Approval>(1, _omitFieldNames ? '' : 'approval',
        subBuilder: $2.Approval.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'idempotentReplay')
    ..aOB(3, _omitFieldNames ? '' : 'conflict')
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
  $2.Approval get approval => $_getN(0);
  @$pb.TagNumber(1)
  set approval($2.Approval value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasApproval() => $_has(0);
  @$pb.TagNumber(1)
  void clearApproval() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.Approval ensureApproval() => $_ensure(0);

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
}

/// FetchBlobRequest retrieves chunked large payloads (logs, full diffs, artifacts, SVGs).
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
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

/// FetchBlobResponse returns a slice of blob bytes for paginated mobile retrieval.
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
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

/// InvokeExtensionRequest executes a capability-gated vendor-specific RPC.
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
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

/// InvokeExtensionResponse returns the structured JSON output of an extension RPC.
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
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

/// GetControlCatalogRequest fetches available models, slash commands, and schema-driven settings
/// for either an existing session (session_id) or a pre-creation target (agent_id + workspace_root).
class GetControlCatalogRequest extends $pb.GeneratedMessage {
  factory GetControlCatalogRequest({
    $core.String? agentId,
    $core.String? sessionId,
    $core.String? workspaceRoot,
    $core.String? knownRevision,
    $core.bool? forceRefresh,
  }) {
    final result = GetControlCatalogRequest._();
    if (agentId != null) result.agentId = agentId;
    if (sessionId != null) result.sessionId = sessionId;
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: GetControlCatalogRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'agentId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aOS(3, _omitFieldNames ? '' : 'workspaceRoot')
    ..aOS(4, _omitFieldNames ? '' : 'knownRevision')
    ..aOB(5, _omitFieldNames ? '' : 'forceRefresh')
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
  $core.String get workspaceRoot => $_getSZ(2);
  @$pb.TagNumber(3)
  set workspaceRoot($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasWorkspaceRoot() => $_has(2);
  @$pb.TagNumber(3)
  void clearWorkspaceRoot() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get knownRevision => $_getSZ(3);
  @$pb.TagNumber(4)
  set knownRevision($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasKnownRevision() => $_has(3);
  @$pb.TagNumber(4)
  void clearKnownRevision() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get forceRefresh => $_getBF(4);
  @$pb.TagNumber(5)
  set forceRefresh($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasForceRefresh() => $_has(4);
  @$pb.TagNumber(5)
  void clearForceRefresh() => $_clearField(5);
}

/// GetControlCatalogResponse returns the agent/session ControlCatalog (or a not_modified stub
/// when known_revision matches the current catalog revision).
class GetControlCatalogResponse extends $pb.GeneratedMessage {
  factory GetControlCatalogResponse({
    $1.ControlCatalog? catalog,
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: GetControlCatalogResponse.$_createMessage)
    ..aOM<$1.ControlCatalog>(1, _omitFieldNames ? '' : 'catalog',
        subBuilder: $1.ControlCatalog.$_createMessage)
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
  $1.ControlCatalog get catalog => $_getN(0);
  @$pb.TagNumber(1)
  set catalog($1.ControlCatalog value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasCatalog() => $_has(0);
  @$pb.TagNumber(1)
  void clearCatalog() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.ControlCatalog ensureCatalog() => $_ensure(0);
}

/// UpdateSessionConfigRequest updates live or next-turn-staged model and/or settings on a session.
/// Omitting model leaves the active model unchanged; settings acts as a partial update by key.
class UpdateSessionConfigRequest extends $pb.GeneratedMessage {
  factory UpdateSessionConfigRequest({
    $core.String? sessionId,
    $1.ModelSelection? model,
    $core.Iterable<$1.SettingValue>? settings,
    $core.String? expectedControlRevision,
    $core.bool? confirmed,
  }) {
    final result = UpdateSessionConfigRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (model != null) result.model = model;
    if (settings != null) result.settings.addAll(settings);
    if (expectedControlRevision != null)
      result.expectedControlRevision = expectedControlRevision;
    if (confirmed != null) result.confirmed = confirmed;
    return result;
  }

  UpdateSessionConfigRequest._();

  factory UpdateSessionConfigRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateSessionConfigRequest()..mergeFromBuffer(data, registry);
  factory UpdateSessionConfigRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateSessionConfigRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UpdateSessionConfigRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: UpdateSessionConfigRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOM<$1.ModelSelection>(2, _omitFieldNames ? '' : 'model',
        subBuilder: $1.ModelSelection.$_createMessage)
    ..pPM<$1.SettingValue>(3, _omitFieldNames ? '' : 'settings',
        subBuilder: $1.SettingValue.$_createMessage)
    ..aOS(4, _omitFieldNames ? '' : 'expectedControlRevision')
    ..aOB(5, _omitFieldNames ? '' : 'confirmed')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateSessionConfigRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateSessionConfigRequest copyWith(
          void Function(UpdateSessionConfigRequest) updates) =>
      super.copyWith(
              (message) => updates(message as UpdateSessionConfigRequest))
          as UpdateSessionConfigRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UpdateSessionConfigRequest() / UpdateSessionConfigRequest.new instead')
  static UpdateSessionConfigRequest create() => UpdateSessionConfigRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      UpdateSessionConfigRequest._();
  @$core.override
  UpdateSessionConfigRequest createEmptyInstance() =>
      UpdateSessionConfigRequest._();
  @$core.pragma('dart2js:noInline')
  static UpdateSessionConfigRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UpdateSessionConfigRequest>(
          UpdateSessionConfigRequest.$_createMessage);
  static UpdateSessionConfigRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $1.ModelSelection get model => $_getN(1);
  @$pb.TagNumber(2)
  set model($1.ModelSelection value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasModel() => $_has(1);
  @$pb.TagNumber(2)
  void clearModel() => $_clearField(2);
  @$pb.TagNumber(2)
  $1.ModelSelection ensureModel() => $_ensure(1);

  @$pb.TagNumber(3)
  $pb.PbList<$1.SettingValue> get settings => $_getList(2);

  @$pb.TagNumber(4)
  $core.String get expectedControlRevision => $_getSZ(3);
  @$pb.TagNumber(4)
  set expectedControlRevision($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasExpectedControlRevision() => $_has(3);
  @$pb.TagNumber(4)
  void clearExpectedControlRevision() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get confirmed => $_getBF(4);
  @$pb.TagNumber(5)
  set confirmed($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasConfirmed() => $_has(4);
  @$pb.TagNumber(5)
  void clearConfirmed() => $_clearField(5);
}

/// UpdateSessionConfigResponse returns the authoritative session control state after mutation.
class UpdateSessionConfigResponse extends $pb.GeneratedMessage {
  factory UpdateSessionConfigResponse({
    $0.Session? session,
    $1.ModelSelection? activeModel,
    $core.Iterable<$1.SettingValue>? activeSettings,
    $core.String? controlRevision,
    $core.bool? effectiveNextTurn,
    $core.String? notice,
  }) {
    final result = UpdateSessionConfigResponse._();
    if (session != null) result.session = session;
    if (activeModel != null) result.activeModel = activeModel;
    if (activeSettings != null) result.activeSettings.addAll(activeSettings);
    if (controlRevision != null) result.controlRevision = controlRevision;
    if (effectiveNextTurn != null) result.effectiveNextTurn = effectiveNextTurn;
    if (notice != null) result.notice = notice;
    return result;
  }

  UpdateSessionConfigResponse._();

  factory UpdateSessionConfigResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateSessionConfigResponse()..mergeFromBuffer(data, registry);
  factory UpdateSessionConfigResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateSessionConfigResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UpdateSessionConfigResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: UpdateSessionConfigResponse.$_createMessage)
    ..aOM<$0.Session>(1, _omitFieldNames ? '' : 'session',
        subBuilder: $0.Session.$_createMessage)
    ..aOM<$1.ModelSelection>(2, _omitFieldNames ? '' : 'activeModel',
        subBuilder: $1.ModelSelection.$_createMessage)
    ..pPM<$1.SettingValue>(3, _omitFieldNames ? '' : 'activeSettings',
        subBuilder: $1.SettingValue.$_createMessage)
    ..aOS(4, _omitFieldNames ? '' : 'controlRevision')
    ..aOB(5, _omitFieldNames ? '' : 'effectiveNextTurn')
    ..aOS(6, _omitFieldNames ? '' : 'notice')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateSessionConfigResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateSessionConfigResponse copyWith(
          void Function(UpdateSessionConfigResponse) updates) =>
      super.copyWith(
              (message) => updates(message as UpdateSessionConfigResponse))
          as UpdateSessionConfigResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UpdateSessionConfigResponse() / UpdateSessionConfigResponse.new instead')
  static UpdateSessionConfigResponse create() =>
      UpdateSessionConfigResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      UpdateSessionConfigResponse._();
  @$core.override
  UpdateSessionConfigResponse createEmptyInstance() =>
      UpdateSessionConfigResponse._();
  @$core.pragma('dart2js:noInline')
  static UpdateSessionConfigResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UpdateSessionConfigResponse>(
          UpdateSessionConfigResponse.$_createMessage);
  static UpdateSessionConfigResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $0.Session get session => $_getN(0);
  @$pb.TagNumber(1)
  set session($0.Session value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSession() => $_has(0);
  @$pb.TagNumber(1)
  void clearSession() => $_clearField(1);
  @$pb.TagNumber(1)
  $0.Session ensureSession() => $_ensure(0);

  @$pb.TagNumber(2)
  $1.ModelSelection get activeModel => $_getN(1);
  @$pb.TagNumber(2)
  set activeModel($1.ModelSelection value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasActiveModel() => $_has(1);
  @$pb.TagNumber(2)
  void clearActiveModel() => $_clearField(2);
  @$pb.TagNumber(2)
  $1.ModelSelection ensureActiveModel() => $_ensure(1);

  @$pb.TagNumber(3)
  $pb.PbList<$1.SettingValue> get activeSettings => $_getList(2);

  @$pb.TagNumber(4)
  $core.String get controlRevision => $_getSZ(3);
  @$pb.TagNumber(4)
  set controlRevision($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasControlRevision() => $_has(3);
  @$pb.TagNumber(4)
  void clearControlRevision() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get effectiveNextTurn => $_getBF(4);
  @$pb.TagNumber(5)
  set effectiveNextTurn($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasEffectiveNextTurn() => $_has(4);
  @$pb.TagNumber(5)
  void clearEffectiveNextTurn() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get notice => $_getSZ(5);
  @$pb.TagNumber(6)
  set notice($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasNotice() => $_has(5);
  @$pb.TagNumber(6)
  void clearNotice() => $_clearField(6);
}

/// ExecuteSlashCommandRequest invokes a CONTROL_ACTION slash command on the gateway or adapter.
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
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

/// ExecuteSlashCommandResponse returns the outcome of a CONTROL_ACTION slash command,
/// supporting inline notices, triggered turns, session updates, or newly spawned sessions/branches.
class ExecuteSlashCommandResponse extends $pb.GeneratedMessage {
  factory ExecuteSlashCommandResponse({
    $core.bool? accepted,
    $core.String? message,
    $core.String? outputMarkdown,
    $core.String? turnId,
    $fixnum.Int64? acceptedSeq,
    $0.Session? updatedSession,
    $0.Session? createdSession,
    $core.String? detailJson,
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: ExecuteSlashCommandResponse.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'accepted')
    ..aOS(2, _omitFieldNames ? '' : 'message')
    ..aOS(3, _omitFieldNames ? '' : 'outputMarkdown')
    ..aOS(4, _omitFieldNames ? '' : 'turnId')
    ..a<$fixnum.Int64>(
        5, _omitFieldNames ? '' : 'acceptedSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOM<$0.Session>(6, _omitFieldNames ? '' : 'updatedSession',
        subBuilder: $0.Session.$_createMessage)
    ..aOM<$0.Session>(7, _omitFieldNames ? '' : 'createdSession',
        subBuilder: $0.Session.$_createMessage)
    ..aOS(8, _omitFieldNames ? '' : 'detailJson')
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
  $0.Session get updatedSession => $_getN(5);
  @$pb.TagNumber(6)
  set updatedSession($0.Session value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasUpdatedSession() => $_has(5);
  @$pb.TagNumber(6)
  void clearUpdatedSession() => $_clearField(6);
  @$pb.TagNumber(6)
  $0.Session ensureUpdatedSession() => $_ensure(5);

  @$pb.TagNumber(7)
  $0.Session get createdSession => $_getN(6);
  @$pb.TagNumber(7)
  set createdSession($0.Session value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasCreatedSession() => $_has(6);
  @$pb.TagNumber(7)
  void clearCreatedSession() => $_clearField(7);
  @$pb.TagNumber(7)
  $0.Session ensureCreatedSession() => $_ensure(6);

  @$pb.TagNumber(8)
  $core.String get detailJson => $_getSZ(7);
  @$pb.TagNumber(8)
  set detailJson($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasDetailJson() => $_has(7);
  @$pb.TagNumber(8)
  void clearDetailJson() => $_clearField(8);
}

/// GetSubagentGraphRequest retrieves the multi-agent collaboration topology,
/// member roster, workstream threads, and recent board messages for a session.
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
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

/// GetSubagentGraphResponse returns the normalized multi-agent SubagentGraph.
class GetSubagentGraphResponse extends $pb.GeneratedMessage {
  factory GetSubagentGraphResponse({
    $1.SubagentGraph? graph,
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: GetSubagentGraphResponse.$_createMessage)
    ..aOM<$1.SubagentGraph>(1, _omitFieldNames ? '' : 'graph',
        subBuilder: $1.SubagentGraph.$_createMessage)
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
  $1.SubagentGraph get graph => $_getN(0);
  @$pb.TagNumber(1)
  set graph($1.SubagentGraph value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasGraph() => $_has(0);
  @$pb.TagNumber(1)
  void clearGraph() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.SubagentGraph ensureGraph() => $_ensure(0);
}

/// UploadBlobChunkRequest streams one chunk of a client attachment (image/file) over the
/// authenticated E2EE transport channel without exposing a plaintext HTTP upload endpoint.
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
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

/// UploadBlobChunkResponse acknowledges one uploaded chunk and returns the finalized
/// blob_id + SHA-256 digest once is_last completes.
class UploadBlobChunkResponse extends $pb.GeneratedMessage {
  factory UploadBlobChunkResponse({
    $core.String? uploadId,
    $fixnum.Int64? receivedBytes,
    $core.bool? completed,
    $core.String? blobId,
    $core.String? sha256Hex,
    $core.String? mimeType,
    $fixnum.Int64? sizeBytes,
  }) {
    final result = UploadBlobChunkResponse._();
    if (uploadId != null) result.uploadId = uploadId;
    if (receivedBytes != null) result.receivedBytes = receivedBytes;
    if (completed != null) result.completed = completed;
    if (blobId != null) result.blobId = blobId;
    if (sha256Hex != null) result.sha256Hex = sha256Hex;
    if (mimeType != null) result.mimeType = mimeType;
    if (sizeBytes != null) result.sizeBytes = sizeBytes;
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: UploadBlobChunkResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'uploadId')
    ..aInt64(2, _omitFieldNames ? '' : 'receivedBytes')
    ..aOB(3, _omitFieldNames ? '' : 'completed')
    ..aOS(4, _omitFieldNames ? '' : 'blobId')
    ..aOS(5, _omitFieldNames ? '' : 'sha256Hex')
    ..aOS(6, _omitFieldNames ? '' : 'mimeType')
    ..aInt64(7, _omitFieldNames ? '' : 'sizeBytes')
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
}

/// GetUsageStatsRequest queries cross-agent local token usage analytics for the standalone
/// Usage Statistics page (range: "today", "7d", "30d", "all").
class GetUsageStatsRequest extends $pb.GeneratedMessage {
  factory GetUsageStatsRequest({
    $core.String? range,
    $core.String? agentIdFilter,
  }) {
    final result = GetUsageStatsRequest._();
    if (range != null) result.range = range;
    if (agentIdFilter != null) result.agentIdFilter = agentIdFilter;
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: GetUsageStatsRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'range')
    ..aOS(2, _omitFieldNames ? '' : 'agentIdFilter')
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
}

/// GetUsageStatsResponse returns the aggregated UsageStatsReport.
class GetUsageStatsResponse extends $pb.GeneratedMessage {
  factory GetUsageStatsResponse({
    $1.UsageStatsReport? report,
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: GetUsageStatsResponse.$_createMessage)
    ..aOM<$1.UsageStatsReport>(1, _omitFieldNames ? '' : 'report',
        subBuilder: $1.UsageStatsReport.$_createMessage)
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
  $1.UsageStatsReport get report => $_getN(0);
  @$pb.TagNumber(1)
  set report($1.UsageStatsReport value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasReport() => $_has(0);
  @$pb.TagNumber(1)
  void clearReport() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.UsageStatsReport ensureReport() => $_ensure(0);
}

enum Command_Body {
  listSessions,
  createSession,
  attachSession,
  detachSession,
  sendTurn,
  cancelTurn,
  decideApproval,
  fetchBlob,
  invokeExtension,
  getControlCatalog,
  updateSessionConfig,
  executeSlashCommand,
  getSubagentGraph,
  uploadBlobChunk,
  getUsageStats,
  notSet
}

/// Command is an idempotent client-to-gateway request keyed by cmd_id.
class Command extends $pb.GeneratedMessage {
  factory Command({
    $core.String? cmdId,
    $fixnum.Int64? sentAtMs,
    ListSessionsRequest? listSessions,
    CreateSessionRequest? createSession,
    AttachSessionRequest? attachSession,
    DetachSessionRequest? detachSession,
    SendTurnRequest? sendTurn,
    CancelTurnRequest? cancelTurn,
    DecideApprovalRequest? decideApproval,
    FetchBlobRequest? fetchBlob,
    InvokeExtensionRequest? invokeExtension,
    GetControlCatalogRequest? getControlCatalog,
    UpdateSessionConfigRequest? updateSessionConfig,
    ExecuteSlashCommandRequest? executeSlashCommand,
    GetSubagentGraphRequest? getSubagentGraph,
    UploadBlobChunkRequest? uploadBlobChunk,
    GetUsageStatsRequest? getUsageStats,
  }) {
    final result = Command._();
    if (cmdId != null) result.cmdId = cmdId;
    if (sentAtMs != null) result.sentAtMs = sentAtMs;
    if (listSessions != null) result.listSessions = listSessions;
    if (createSession != null) result.createSession = createSession;
    if (attachSession != null) result.attachSession = attachSession;
    if (detachSession != null) result.detachSession = detachSession;
    if (sendTurn != null) result.sendTurn = sendTurn;
    if (cancelTurn != null) result.cancelTurn = cancelTurn;
    if (decideApproval != null) result.decideApproval = decideApproval;
    if (fetchBlob != null) result.fetchBlob = fetchBlob;
    if (invokeExtension != null) result.invokeExtension = invokeExtension;
    if (getControlCatalog != null) result.getControlCatalog = getControlCatalog;
    if (updateSessionConfig != null)
      result.updateSessionConfig = updateSessionConfig;
    if (executeSlashCommand != null)
      result.executeSlashCommand = executeSlashCommand;
    if (getSubagentGraph != null) result.getSubagentGraph = getSubagentGraph;
    if (uploadBlobChunk != null) result.uploadBlobChunk = uploadBlobChunk;
    if (getUsageStats != null) result.getUsageStats = getUsageStats;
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
    10: Command_Body.listSessions,
    11: Command_Body.createSession,
    12: Command_Body.attachSession,
    13: Command_Body.detachSession,
    14: Command_Body.sendTurn,
    15: Command_Body.cancelTurn,
    16: Command_Body.decideApproval,
    17: Command_Body.fetchBlob,
    18: Command_Body.invokeExtension,
    19: Command_Body.getControlCatalog,
    20: Command_Body.updateSessionConfig,
    21: Command_Body.executeSlashCommand,
    22: Command_Body.getSubagentGraph,
    23: Command_Body.uploadBlobChunk,
    24: Command_Body.getUsageStats,
    0: Command_Body.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Command',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: Command.$_createMessage)
    ..oo(0, [10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24])
    ..aOS(1, _omitFieldNames ? '' : 'cmdId')
    ..aInt64(2, _omitFieldNames ? '' : 'sentAtMs')
    ..aOM<ListSessionsRequest>(10, _omitFieldNames ? '' : 'listSessions',
        subBuilder: ListSessionsRequest.$_createMessage)
    ..aOM<CreateSessionRequest>(11, _omitFieldNames ? '' : 'createSession',
        subBuilder: CreateSessionRequest.$_createMessage)
    ..aOM<AttachSessionRequest>(12, _omitFieldNames ? '' : 'attachSession',
        subBuilder: AttachSessionRequest.$_createMessage)
    ..aOM<DetachSessionRequest>(13, _omitFieldNames ? '' : 'detachSession',
        subBuilder: DetachSessionRequest.$_createMessage)
    ..aOM<SendTurnRequest>(14, _omitFieldNames ? '' : 'sendTurn',
        subBuilder: SendTurnRequest.$_createMessage)
    ..aOM<CancelTurnRequest>(15, _omitFieldNames ? '' : 'cancelTurn',
        subBuilder: CancelTurnRequest.$_createMessage)
    ..aOM<DecideApprovalRequest>(16, _omitFieldNames ? '' : 'decideApproval',
        subBuilder: DecideApprovalRequest.$_createMessage)
    ..aOM<FetchBlobRequest>(17, _omitFieldNames ? '' : 'fetchBlob',
        subBuilder: FetchBlobRequest.$_createMessage)
    ..aOM<InvokeExtensionRequest>(18, _omitFieldNames ? '' : 'invokeExtension',
        subBuilder: InvokeExtensionRequest.$_createMessage)
    ..aOM<GetControlCatalogRequest>(
        19, _omitFieldNames ? '' : 'getControlCatalog',
        subBuilder: GetControlCatalogRequest.$_createMessage)
    ..aOM<UpdateSessionConfigRequest>(
        20, _omitFieldNames ? '' : 'updateSessionConfig',
        subBuilder: UpdateSessionConfigRequest.$_createMessage)
    ..aOM<ExecuteSlashCommandRequest>(
        21, _omitFieldNames ? '' : 'executeSlashCommand',
        subBuilder: ExecuteSlashCommandRequest.$_createMessage)
    ..aOM<GetSubagentGraphRequest>(
        22, _omitFieldNames ? '' : 'getSubagentGraph',
        subBuilder: GetSubagentGraphRequest.$_createMessage)
    ..aOM<UploadBlobChunkRequest>(23, _omitFieldNames ? '' : 'uploadBlobChunk',
        subBuilder: UploadBlobChunkRequest.$_createMessage)
    ..aOM<GetUsageStatsRequest>(24, _omitFieldNames ? '' : 'getUsageStats',
        subBuilder: GetUsageStatsRequest.$_createMessage)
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

  @$pb.TagNumber(10)
  ListSessionsRequest get listSessions => $_getN(2);
  @$pb.TagNumber(10)
  set listSessions(ListSessionsRequest value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasListSessions() => $_has(2);
  @$pb.TagNumber(10)
  void clearListSessions() => $_clearField(10);
  @$pb.TagNumber(10)
  ListSessionsRequest ensureListSessions() => $_ensure(2);

  @$pb.TagNumber(11)
  CreateSessionRequest get createSession => $_getN(3);
  @$pb.TagNumber(11)
  set createSession(CreateSessionRequest value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasCreateSession() => $_has(3);
  @$pb.TagNumber(11)
  void clearCreateSession() => $_clearField(11);
  @$pb.TagNumber(11)
  CreateSessionRequest ensureCreateSession() => $_ensure(3);

  @$pb.TagNumber(12)
  AttachSessionRequest get attachSession => $_getN(4);
  @$pb.TagNumber(12)
  set attachSession(AttachSessionRequest value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasAttachSession() => $_has(4);
  @$pb.TagNumber(12)
  void clearAttachSession() => $_clearField(12);
  @$pb.TagNumber(12)
  AttachSessionRequest ensureAttachSession() => $_ensure(4);

  @$pb.TagNumber(13)
  DetachSessionRequest get detachSession => $_getN(5);
  @$pb.TagNumber(13)
  set detachSession(DetachSessionRequest value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasDetachSession() => $_has(5);
  @$pb.TagNumber(13)
  void clearDetachSession() => $_clearField(13);
  @$pb.TagNumber(13)
  DetachSessionRequest ensureDetachSession() => $_ensure(5);

  @$pb.TagNumber(14)
  SendTurnRequest get sendTurn => $_getN(6);
  @$pb.TagNumber(14)
  set sendTurn(SendTurnRequest value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasSendTurn() => $_has(6);
  @$pb.TagNumber(14)
  void clearSendTurn() => $_clearField(14);
  @$pb.TagNumber(14)
  SendTurnRequest ensureSendTurn() => $_ensure(6);

  @$pb.TagNumber(15)
  CancelTurnRequest get cancelTurn => $_getN(7);
  @$pb.TagNumber(15)
  set cancelTurn(CancelTurnRequest value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasCancelTurn() => $_has(7);
  @$pb.TagNumber(15)
  void clearCancelTurn() => $_clearField(15);
  @$pb.TagNumber(15)
  CancelTurnRequest ensureCancelTurn() => $_ensure(7);

  @$pb.TagNumber(16)
  DecideApprovalRequest get decideApproval => $_getN(8);
  @$pb.TagNumber(16)
  set decideApproval(DecideApprovalRequest value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasDecideApproval() => $_has(8);
  @$pb.TagNumber(16)
  void clearDecideApproval() => $_clearField(16);
  @$pb.TagNumber(16)
  DecideApprovalRequest ensureDecideApproval() => $_ensure(8);

  @$pb.TagNumber(17)
  FetchBlobRequest get fetchBlob => $_getN(9);
  @$pb.TagNumber(17)
  set fetchBlob(FetchBlobRequest value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasFetchBlob() => $_has(9);
  @$pb.TagNumber(17)
  void clearFetchBlob() => $_clearField(17);
  @$pb.TagNumber(17)
  FetchBlobRequest ensureFetchBlob() => $_ensure(9);

  @$pb.TagNumber(18)
  InvokeExtensionRequest get invokeExtension => $_getN(10);
  @$pb.TagNumber(18)
  set invokeExtension(InvokeExtensionRequest value) => $_setField(18, value);
  @$pb.TagNumber(18)
  $core.bool hasInvokeExtension() => $_has(10);
  @$pb.TagNumber(18)
  void clearInvokeExtension() => $_clearField(18);
  @$pb.TagNumber(18)
  InvokeExtensionRequest ensureInvokeExtension() => $_ensure(10);

  @$pb.TagNumber(19)
  GetControlCatalogRequest get getControlCatalog => $_getN(11);
  @$pb.TagNumber(19)
  set getControlCatalog(GetControlCatalogRequest value) =>
      $_setField(19, value);
  @$pb.TagNumber(19)
  $core.bool hasGetControlCatalog() => $_has(11);
  @$pb.TagNumber(19)
  void clearGetControlCatalog() => $_clearField(19);
  @$pb.TagNumber(19)
  GetControlCatalogRequest ensureGetControlCatalog() => $_ensure(11);

  @$pb.TagNumber(20)
  UpdateSessionConfigRequest get updateSessionConfig => $_getN(12);
  @$pb.TagNumber(20)
  set updateSessionConfig(UpdateSessionConfigRequest value) =>
      $_setField(20, value);
  @$pb.TagNumber(20)
  $core.bool hasUpdateSessionConfig() => $_has(12);
  @$pb.TagNumber(20)
  void clearUpdateSessionConfig() => $_clearField(20);
  @$pb.TagNumber(20)
  UpdateSessionConfigRequest ensureUpdateSessionConfig() => $_ensure(12);

  @$pb.TagNumber(21)
  ExecuteSlashCommandRequest get executeSlashCommand => $_getN(13);
  @$pb.TagNumber(21)
  set executeSlashCommand(ExecuteSlashCommandRequest value) =>
      $_setField(21, value);
  @$pb.TagNumber(21)
  $core.bool hasExecuteSlashCommand() => $_has(13);
  @$pb.TagNumber(21)
  void clearExecuteSlashCommand() => $_clearField(21);
  @$pb.TagNumber(21)
  ExecuteSlashCommandRequest ensureExecuteSlashCommand() => $_ensure(13);

  @$pb.TagNumber(22)
  GetSubagentGraphRequest get getSubagentGraph => $_getN(14);
  @$pb.TagNumber(22)
  set getSubagentGraph(GetSubagentGraphRequest value) => $_setField(22, value);
  @$pb.TagNumber(22)
  $core.bool hasGetSubagentGraph() => $_has(14);
  @$pb.TagNumber(22)
  void clearGetSubagentGraph() => $_clearField(22);
  @$pb.TagNumber(22)
  GetSubagentGraphRequest ensureGetSubagentGraph() => $_ensure(14);

  @$pb.TagNumber(23)
  UploadBlobChunkRequest get uploadBlobChunk => $_getN(15);
  @$pb.TagNumber(23)
  set uploadBlobChunk(UploadBlobChunkRequest value) => $_setField(23, value);
  @$pb.TagNumber(23)
  $core.bool hasUploadBlobChunk() => $_has(15);
  @$pb.TagNumber(23)
  void clearUploadBlobChunk() => $_clearField(23);
  @$pb.TagNumber(23)
  UploadBlobChunkRequest ensureUploadBlobChunk() => $_ensure(15);

  @$pb.TagNumber(24)
  GetUsageStatsRequest get getUsageStats => $_getN(16);
  @$pb.TagNumber(24)
  set getUsageStats(GetUsageStatsRequest value) => $_setField(24, value);
  @$pb.TagNumber(24)
  $core.bool hasGetUsageStats() => $_has(16);
  @$pb.TagNumber(24)
  void clearGetUsageStats() => $_clearField(24);
  @$pb.TagNumber(24)
  GetUsageStatsRequest ensureGetUsageStats() => $_ensure(16);
}

enum CommandResult_Body {
  listSessions,
  createSession,
  attachSession,
  detachSession,
  sendTurn,
  cancelTurn,
  decideApproval,
  fetchBlob,
  invokeExtension,
  getControlCatalog,
  updateSessionConfig,
  executeSlashCommand,
  getSubagentGraph,
  uploadBlobChunk,
  getUsageStats,
  notSet
}

/// CommandResult is the gateway's correlated response to a Command.
class CommandResult extends $pb.GeneratedMessage {
  factory CommandResult({
    $core.String? cmdId,
    $core.bool? ok,
    ProtocolError? error,
    ListSessionsResponse? listSessions,
    CreateSessionResponse? createSession,
    AttachSessionResponse? attachSession,
    DetachSessionResponse? detachSession,
    SendTurnResponse? sendTurn,
    CancelTurnResponse? cancelTurn,
    DecideApprovalResponse? decideApproval,
    FetchBlobResponse? fetchBlob,
    InvokeExtensionResponse? invokeExtension,
    GetControlCatalogResponse? getControlCatalog,
    UpdateSessionConfigResponse? updateSessionConfig,
    ExecuteSlashCommandResponse? executeSlashCommand,
    GetSubagentGraphResponse? getSubagentGraph,
    UploadBlobChunkResponse? uploadBlobChunk,
    GetUsageStatsResponse? getUsageStats,
  }) {
    final result = CommandResult._();
    if (cmdId != null) result.cmdId = cmdId;
    if (ok != null) result.ok = ok;
    if (error != null) result.error = error;
    if (listSessions != null) result.listSessions = listSessions;
    if (createSession != null) result.createSession = createSession;
    if (attachSession != null) result.attachSession = attachSession;
    if (detachSession != null) result.detachSession = detachSession;
    if (sendTurn != null) result.sendTurn = sendTurn;
    if (cancelTurn != null) result.cancelTurn = cancelTurn;
    if (decideApproval != null) result.decideApproval = decideApproval;
    if (fetchBlob != null) result.fetchBlob = fetchBlob;
    if (invokeExtension != null) result.invokeExtension = invokeExtension;
    if (getControlCatalog != null) result.getControlCatalog = getControlCatalog;
    if (updateSessionConfig != null)
      result.updateSessionConfig = updateSessionConfig;
    if (executeSlashCommand != null)
      result.executeSlashCommand = executeSlashCommand;
    if (getSubagentGraph != null) result.getSubagentGraph = getSubagentGraph;
    if (uploadBlobChunk != null) result.uploadBlobChunk = uploadBlobChunk;
    if (getUsageStats != null) result.getUsageStats = getUsageStats;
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
    10: CommandResult_Body.listSessions,
    11: CommandResult_Body.createSession,
    12: CommandResult_Body.attachSession,
    13: CommandResult_Body.detachSession,
    14: CommandResult_Body.sendTurn,
    15: CommandResult_Body.cancelTurn,
    16: CommandResult_Body.decideApproval,
    17: CommandResult_Body.fetchBlob,
    18: CommandResult_Body.invokeExtension,
    19: CommandResult_Body.getControlCatalog,
    20: CommandResult_Body.updateSessionConfig,
    21: CommandResult_Body.executeSlashCommand,
    22: CommandResult_Body.getSubagentGraph,
    23: CommandResult_Body.uploadBlobChunk,
    24: CommandResult_Body.getUsageStats,
    0: CommandResult_Body.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CommandResult',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: CommandResult.$_createMessage)
    ..oo(0, [10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24])
    ..aOS(1, _omitFieldNames ? '' : 'cmdId')
    ..aOB(2, _omitFieldNames ? '' : 'ok')
    ..aOM<ProtocolError>(3, _omitFieldNames ? '' : 'error',
        subBuilder: ProtocolError.$_createMessage)
    ..aOM<ListSessionsResponse>(10, _omitFieldNames ? '' : 'listSessions',
        subBuilder: ListSessionsResponse.$_createMessage)
    ..aOM<CreateSessionResponse>(11, _omitFieldNames ? '' : 'createSession',
        subBuilder: CreateSessionResponse.$_createMessage)
    ..aOM<AttachSessionResponse>(12, _omitFieldNames ? '' : 'attachSession',
        subBuilder: AttachSessionResponse.$_createMessage)
    ..aOM<DetachSessionResponse>(13, _omitFieldNames ? '' : 'detachSession',
        subBuilder: DetachSessionResponse.$_createMessage)
    ..aOM<SendTurnResponse>(14, _omitFieldNames ? '' : 'sendTurn',
        subBuilder: SendTurnResponse.$_createMessage)
    ..aOM<CancelTurnResponse>(15, _omitFieldNames ? '' : 'cancelTurn',
        subBuilder: CancelTurnResponse.$_createMessage)
    ..aOM<DecideApprovalResponse>(16, _omitFieldNames ? '' : 'decideApproval',
        subBuilder: DecideApprovalResponse.$_createMessage)
    ..aOM<FetchBlobResponse>(17, _omitFieldNames ? '' : 'fetchBlob',
        subBuilder: FetchBlobResponse.$_createMessage)
    ..aOM<InvokeExtensionResponse>(18, _omitFieldNames ? '' : 'invokeExtension',
        subBuilder: InvokeExtensionResponse.$_createMessage)
    ..aOM<GetControlCatalogResponse>(
        19, _omitFieldNames ? '' : 'getControlCatalog',
        subBuilder: GetControlCatalogResponse.$_createMessage)
    ..aOM<UpdateSessionConfigResponse>(
        20, _omitFieldNames ? '' : 'updateSessionConfig',
        subBuilder: UpdateSessionConfigResponse.$_createMessage)
    ..aOM<ExecuteSlashCommandResponse>(
        21, _omitFieldNames ? '' : 'executeSlashCommand',
        subBuilder: ExecuteSlashCommandResponse.$_createMessage)
    ..aOM<GetSubagentGraphResponse>(
        22, _omitFieldNames ? '' : 'getSubagentGraph',
        subBuilder: GetSubagentGraphResponse.$_createMessage)
    ..aOM<UploadBlobChunkResponse>(23, _omitFieldNames ? '' : 'uploadBlobChunk',
        subBuilder: UploadBlobChunkResponse.$_createMessage)
    ..aOM<GetUsageStatsResponse>(24, _omitFieldNames ? '' : 'getUsageStats',
        subBuilder: GetUsageStatsResponse.$_createMessage)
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
  ProtocolError get error => $_getN(2);
  @$pb.TagNumber(3)
  set error(ProtocolError value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasError() => $_has(2);
  @$pb.TagNumber(3)
  void clearError() => $_clearField(3);
  @$pb.TagNumber(3)
  ProtocolError ensureError() => $_ensure(2);

  @$pb.TagNumber(10)
  ListSessionsResponse get listSessions => $_getN(3);
  @$pb.TagNumber(10)
  set listSessions(ListSessionsResponse value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasListSessions() => $_has(3);
  @$pb.TagNumber(10)
  void clearListSessions() => $_clearField(10);
  @$pb.TagNumber(10)
  ListSessionsResponse ensureListSessions() => $_ensure(3);

  @$pb.TagNumber(11)
  CreateSessionResponse get createSession => $_getN(4);
  @$pb.TagNumber(11)
  set createSession(CreateSessionResponse value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasCreateSession() => $_has(4);
  @$pb.TagNumber(11)
  void clearCreateSession() => $_clearField(11);
  @$pb.TagNumber(11)
  CreateSessionResponse ensureCreateSession() => $_ensure(4);

  @$pb.TagNumber(12)
  AttachSessionResponse get attachSession => $_getN(5);
  @$pb.TagNumber(12)
  set attachSession(AttachSessionResponse value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasAttachSession() => $_has(5);
  @$pb.TagNumber(12)
  void clearAttachSession() => $_clearField(12);
  @$pb.TagNumber(12)
  AttachSessionResponse ensureAttachSession() => $_ensure(5);

  @$pb.TagNumber(13)
  DetachSessionResponse get detachSession => $_getN(6);
  @$pb.TagNumber(13)
  set detachSession(DetachSessionResponse value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasDetachSession() => $_has(6);
  @$pb.TagNumber(13)
  void clearDetachSession() => $_clearField(13);
  @$pb.TagNumber(13)
  DetachSessionResponse ensureDetachSession() => $_ensure(6);

  @$pb.TagNumber(14)
  SendTurnResponse get sendTurn => $_getN(7);
  @$pb.TagNumber(14)
  set sendTurn(SendTurnResponse value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasSendTurn() => $_has(7);
  @$pb.TagNumber(14)
  void clearSendTurn() => $_clearField(14);
  @$pb.TagNumber(14)
  SendTurnResponse ensureSendTurn() => $_ensure(7);

  @$pb.TagNumber(15)
  CancelTurnResponse get cancelTurn => $_getN(8);
  @$pb.TagNumber(15)
  set cancelTurn(CancelTurnResponse value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasCancelTurn() => $_has(8);
  @$pb.TagNumber(15)
  void clearCancelTurn() => $_clearField(15);
  @$pb.TagNumber(15)
  CancelTurnResponse ensureCancelTurn() => $_ensure(8);

  @$pb.TagNumber(16)
  DecideApprovalResponse get decideApproval => $_getN(9);
  @$pb.TagNumber(16)
  set decideApproval(DecideApprovalResponse value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasDecideApproval() => $_has(9);
  @$pb.TagNumber(16)
  void clearDecideApproval() => $_clearField(16);
  @$pb.TagNumber(16)
  DecideApprovalResponse ensureDecideApproval() => $_ensure(9);

  @$pb.TagNumber(17)
  FetchBlobResponse get fetchBlob => $_getN(10);
  @$pb.TagNumber(17)
  set fetchBlob(FetchBlobResponse value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasFetchBlob() => $_has(10);
  @$pb.TagNumber(17)
  void clearFetchBlob() => $_clearField(17);
  @$pb.TagNumber(17)
  FetchBlobResponse ensureFetchBlob() => $_ensure(10);

  @$pb.TagNumber(18)
  InvokeExtensionResponse get invokeExtension => $_getN(11);
  @$pb.TagNumber(18)
  set invokeExtension(InvokeExtensionResponse value) => $_setField(18, value);
  @$pb.TagNumber(18)
  $core.bool hasInvokeExtension() => $_has(11);
  @$pb.TagNumber(18)
  void clearInvokeExtension() => $_clearField(18);
  @$pb.TagNumber(18)
  InvokeExtensionResponse ensureInvokeExtension() => $_ensure(11);

  @$pb.TagNumber(19)
  GetControlCatalogResponse get getControlCatalog => $_getN(12);
  @$pb.TagNumber(19)
  set getControlCatalog(GetControlCatalogResponse value) =>
      $_setField(19, value);
  @$pb.TagNumber(19)
  $core.bool hasGetControlCatalog() => $_has(12);
  @$pb.TagNumber(19)
  void clearGetControlCatalog() => $_clearField(19);
  @$pb.TagNumber(19)
  GetControlCatalogResponse ensureGetControlCatalog() => $_ensure(12);

  @$pb.TagNumber(20)
  UpdateSessionConfigResponse get updateSessionConfig => $_getN(13);
  @$pb.TagNumber(20)
  set updateSessionConfig(UpdateSessionConfigResponse value) =>
      $_setField(20, value);
  @$pb.TagNumber(20)
  $core.bool hasUpdateSessionConfig() => $_has(13);
  @$pb.TagNumber(20)
  void clearUpdateSessionConfig() => $_clearField(20);
  @$pb.TagNumber(20)
  UpdateSessionConfigResponse ensureUpdateSessionConfig() => $_ensure(13);

  @$pb.TagNumber(21)
  ExecuteSlashCommandResponse get executeSlashCommand => $_getN(14);
  @$pb.TagNumber(21)
  set executeSlashCommand(ExecuteSlashCommandResponse value) =>
      $_setField(21, value);
  @$pb.TagNumber(21)
  $core.bool hasExecuteSlashCommand() => $_has(14);
  @$pb.TagNumber(21)
  void clearExecuteSlashCommand() => $_clearField(21);
  @$pb.TagNumber(21)
  ExecuteSlashCommandResponse ensureExecuteSlashCommand() => $_ensure(14);

  @$pb.TagNumber(22)
  GetSubagentGraphResponse get getSubagentGraph => $_getN(15);
  @$pb.TagNumber(22)
  set getSubagentGraph(GetSubagentGraphResponse value) => $_setField(22, value);
  @$pb.TagNumber(22)
  $core.bool hasGetSubagentGraph() => $_has(15);
  @$pb.TagNumber(22)
  void clearGetSubagentGraph() => $_clearField(22);
  @$pb.TagNumber(22)
  GetSubagentGraphResponse ensureGetSubagentGraph() => $_ensure(15);

  @$pb.TagNumber(23)
  UploadBlobChunkResponse get uploadBlobChunk => $_getN(16);
  @$pb.TagNumber(23)
  set uploadBlobChunk(UploadBlobChunkResponse value) => $_setField(23, value);
  @$pb.TagNumber(23)
  $core.bool hasUploadBlobChunk() => $_has(16);
  @$pb.TagNumber(23)
  void clearUploadBlobChunk() => $_clearField(23);
  @$pb.TagNumber(23)
  UploadBlobChunkResponse ensureUploadBlobChunk() => $_ensure(16);

  @$pb.TagNumber(24)
  GetUsageStatsResponse get getUsageStats => $_getN(17);
  @$pb.TagNumber(24)
  set getUsageStats(GetUsageStatsResponse value) => $_setField(24, value);
  @$pb.TagNumber(24)
  $core.bool hasGetUsageStats() => $_has(17);
  @$pb.TagNumber(24)
  void clearGetUsageStats() => $_clearField(24);
  @$pb.TagNumber(24)
  GetUsageStatsResponse ensureGetUsageStats() => $_ensure(17);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
