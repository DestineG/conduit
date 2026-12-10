// This is a generated file - do not edit.
//
// Generated from conduit/v2/command.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;

import 'approval.pb.dart' as $3;
import 'command.pbenum.dart';
import 'control.pb.dart' as $1;
import 'event.pb.dart' as $2;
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
  }) {
    final result = ListSessionsRequest._();
    if (includeArchived != null) result.includeArchived = includeArchived;
    if (agentIdFilter != null) result.agentIdFilter = agentIdFilter;
    if (pageSize != null) result.pageSize = pageSize;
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: ListSessionsRequest.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'includeArchived')
    ..aOS(2, _omitFieldNames ? '' : 'agentIdFilter')
    ..aI(3, _omitFieldNames ? '' : 'pageSize')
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
}

/// ListSessionsResponse returns matching sessions ordered by updated_at_ms descending
/// alongside the host_seq watermark at the time of the snapshot.
class ListSessionsResponse extends $pb.GeneratedMessage {
  factory ListSessionsResponse({
    $core.Iterable<$0.Session>? sessions,
    $fixnum.Int64? hostSeq,
  }) {
    final result = ListSessionsResponse._();
    if (sessions != null) result.sessions.addAll(sessions);
    if (hostSeq != null) result.hostSeq = hostSeq;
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: ListSessionsResponse.$_createMessage)
    ..pPM<$0.Session>(1, _omitFieldNames ? '' : 'sessions',
        subBuilder: $0.Session.$_createMessage)
    ..a<$fixnum.Int64>(2, _omitFieldNames ? '' : 'hostSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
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
  $fixnum.Int64 get hostSeq => $_getI64(1);
  @$pb.TagNumber(2)
  set hostSeq($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasHostSeq() => $_has(1);
  @$pb.TagNumber(2)
  void clearHostSeq() => $_clearField(2);
}

/// CreateSessionRequest asks an adapter to spawn a new managed session.
class CreateSessionRequest extends $pb.GeneratedMessage {
  factory CreateSessionRequest({
    $core.String? agentId,
    $core.String? workspaceRoot,
    $core.String? title,
    $core.String? initialPrompt,
    $1.ModelSelection? modelOverride,
    $core.Iterable<$1.SettingValue>? settingOverrides,
    $core.String? optionsJson,
  }) {
    final result = CreateSessionRequest._();
    if (agentId != null) result.agentId = agentId;
    if (workspaceRoot != null) result.workspaceRoot = workspaceRoot;
    if (title != null) result.title = title;
    if (initialPrompt != null) result.initialPrompt = initialPrompt;
    if (modelOverride != null) result.modelOverride = modelOverride;
    if (settingOverrides != null)
      result.settingOverrides.addAll(settingOverrides);
    if (optionsJson != null) result.optionsJson = optionsJson;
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: CreateSessionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'agentId')
    ..aOS(2, _omitFieldNames ? '' : 'workspaceRoot')
    ..aOS(3, _omitFieldNames ? '' : 'title')
    ..aOS(4, _omitFieldNames ? '' : 'initialPrompt')
    ..aOM<$1.ModelSelection>(5, _omitFieldNames ? '' : 'modelOverride',
        subBuilder: $1.ModelSelection.$_createMessage)
    ..pPM<$1.SettingValue>(6, _omitFieldNames ? '' : 'settingOverrides',
        subBuilder: $1.SettingValue.$_createMessage)
    ..aOS(7, _omitFieldNames ? '' : 'optionsJson')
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
  $core.String get initialPrompt => $_getSZ(3);
  @$pb.TagNumber(4)
  set initialPrompt($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasInitialPrompt() => $_has(3);
  @$pb.TagNumber(4)
  void clearInitialPrompt() => $_clearField(4);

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

  @$pb.TagNumber(7)
  $core.String get optionsJson => $_getSZ(6);
  @$pb.TagNumber(7)
  set optionsJson($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasOptionsJson() => $_has(6);
  @$pb.TagNumber(7)
  void clearOptionsJson() => $_clearField(7);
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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

/// UpdateSessionRequest performs strongly-typed partial updates to session organization metadata.
class UpdateSessionRequest extends $pb.GeneratedMessage {
  factory UpdateSessionRequest({
    $core.String? sessionId,
    $core.String? title,
    $core.bool? pinned,
    $core.bool? starred,
    $core.bool? archived,
  }) {
    final result = UpdateSessionRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (title != null) result.title = title;
    if (pinned != null) result.pinned = pinned;
    if (starred != null) result.starred = starred;
    if (archived != null) result.archived = archived;
    return result;
  }

  UpdateSessionRequest._();

  factory UpdateSessionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateSessionRequest()..mergeFromBuffer(data, registry);
  factory UpdateSessionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateSessionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UpdateSessionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: UpdateSessionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'title')
    ..aOB(3, _omitFieldNames ? '' : 'pinned')
    ..aOB(4, _omitFieldNames ? '' : 'starred')
    ..aOB(5, _omitFieldNames ? '' : 'archived')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateSessionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateSessionRequest copyWith(void Function(UpdateSessionRequest) updates) =>
      super.copyWith((message) => updates(message as UpdateSessionRequest))
          as UpdateSessionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UpdateSessionRequest() / UpdateSessionRequest.new instead')
  static UpdateSessionRequest create() => UpdateSessionRequest._();
  static $pb.GeneratedMessage $_createMessage() => UpdateSessionRequest._();
  @$core.override
  UpdateSessionRequest createEmptyInstance() => UpdateSessionRequest._();
  @$core.pragma('dart2js:noInline')
  static UpdateSessionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UpdateSessionRequest>(
          UpdateSessionRequest.$_createMessage);
  static UpdateSessionRequest? _defaultInstance;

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

/// UpdateSessionResponse returns the authoritative updated Session entity.
class UpdateSessionResponse extends $pb.GeneratedMessage {
  factory UpdateSessionResponse({
    $0.Session? session,
  }) {
    final result = UpdateSessionResponse._();
    if (session != null) result.session = session;
    return result;
  }

  UpdateSessionResponse._();

  factory UpdateSessionResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateSessionResponse()..mergeFromBuffer(data, registry);
  factory UpdateSessionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateSessionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UpdateSessionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: UpdateSessionResponse.$_createMessage)
    ..aOM<$0.Session>(1, _omitFieldNames ? '' : 'session',
        subBuilder: $0.Session.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateSessionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateSessionResponse copyWith(
          void Function(UpdateSessionResponse) updates) =>
      super.copyWith((message) => updates(message as UpdateSessionResponse))
          as UpdateSessionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UpdateSessionResponse() / UpdateSessionResponse.new instead')
  static UpdateSessionResponse create() => UpdateSessionResponse._();
  static $pb.GeneratedMessage $_createMessage() => UpdateSessionResponse._();
  @$core.override
  UpdateSessionResponse createEmptyInstance() => UpdateSessionResponse._();
  @$core.pragma('dart2js:noInline')
  static UpdateSessionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UpdateSessionResponse>(
          UpdateSessionResponse.$_createMessage);
  static UpdateSessionResponse? _defaultInstance;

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

/// DeleteSessionRequest removes a session locally and optionally on the remote backend agent.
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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

/// DeleteSessionResponse confirms deletion and whether the backend agent also deleted it.
class DeleteSessionResponse extends $pb.GeneratedMessage {
  factory DeleteSessionResponse({
    $core.String? sessionId,
    $core.bool? deleted,
    $core.bool? remoteDeleted,
  }) {
    final result = DeleteSessionResponse._();
    if (sessionId != null) result.sessionId = sessionId;
    if (deleted != null) result.deleted = deleted;
    if (remoteDeleted != null) result.remoteDeleted = remoteDeleted;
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: DeleteSessionResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOB(2, _omitFieldNames ? '' : 'deleted')
    ..aOB(3, _omitFieldNames ? '' : 'remoteDeleted')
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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

/// AttachSessionResponse confirms subscription bounds before Snapshot/Replay/ReplayComplete frames stream.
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
    $core.Iterable<$2.Item>? items,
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: FetchHistoryPageResponse.$_createMessage)
    ..pPM<$2.Item>(1, _omitFieldNames ? '' : 'items',
        subBuilder: $2.Item.$_createMessage)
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
  $pb.PbList<$2.Item> get items => $_getList(0);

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

/// SendTurnRequest submits a new user prompt and optional structured attachment blobs to a session.
class SendTurnRequest extends $pb.GeneratedMessage {
  factory SendTurnRequest({
    $core.String? sessionId,
    $core.String? prompt,
    $core.Iterable<$core.String>? attachmentBlobIds,
    $1.ModelSelection? modelOverride,
    $core.Iterable<$1.SettingValue>? settingOverrides,
    $core.String? optionsJson,
  }) {
    final result = SendTurnRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (prompt != null) result.prompt = prompt;
    if (attachmentBlobIds != null)
      result.attachmentBlobIds.addAll(attachmentBlobIds);
    if (modelOverride != null) result.modelOverride = modelOverride;
    if (settingOverrides != null)
      result.settingOverrides.addAll(settingOverrides);
    if (optionsJson != null) result.optionsJson = optionsJson;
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: SendTurnRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'prompt')
    ..pPS(3, _omitFieldNames ? '' : 'attachmentBlobIds')
    ..aOM<$1.ModelSelection>(4, _omitFieldNames ? '' : 'modelOverride',
        subBuilder: $1.ModelSelection.$_createMessage)
    ..pPM<$1.SettingValue>(5, _omitFieldNames ? '' : 'settingOverrides',
        subBuilder: $1.SettingValue.$_createMessage)
    ..aOS(6, _omitFieldNames ? '' : 'optionsJson')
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
  $1.ModelSelection get modelOverride => $_getN(3);
  @$pb.TagNumber(4)
  set modelOverride($1.ModelSelection value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasModelOverride() => $_has(3);
  @$pb.TagNumber(4)
  void clearModelOverride() => $_clearField(4);
  @$pb.TagNumber(4)
  $1.ModelSelection ensureModelOverride() => $_ensure(3);

  @$pb.TagNumber(5)
  $pb.PbList<$1.SettingValue> get settingOverrides => $_getList(4);

  @$pb.TagNumber(6)
  $core.String get optionsJson => $_getSZ(5);
  @$pb.TagNumber(6)
  set optionsJson($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasOptionsJson() => $_has(5);
  @$pb.TagNumber(6)
  void clearOptionsJson() => $_clearField(6);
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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

/// ListQueuedTurnsRequest retrieves the authoritative QueueState for a session.
class ListQueuedTurnsRequest extends $pb.GeneratedMessage {
  factory ListQueuedTurnsRequest({
    $core.String? sessionId,
  }) {
    final result = ListQueuedTurnsRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  ListQueuedTurnsRequest._();

  factory ListQueuedTurnsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListQueuedTurnsRequest()..mergeFromBuffer(data, registry);
  factory ListQueuedTurnsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListQueuedTurnsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListQueuedTurnsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: ListQueuedTurnsRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListQueuedTurnsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListQueuedTurnsRequest copyWith(
          void Function(ListQueuedTurnsRequest) updates) =>
      super.copyWith((message) => updates(message as ListQueuedTurnsRequest))
          as ListQueuedTurnsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListQueuedTurnsRequest() / ListQueuedTurnsRequest.new instead')
  static ListQueuedTurnsRequest create() => ListQueuedTurnsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListQueuedTurnsRequest._();
  @$core.override
  ListQueuedTurnsRequest createEmptyInstance() => ListQueuedTurnsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListQueuedTurnsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListQueuedTurnsRequest>(
          ListQueuedTurnsRequest.$_createMessage);
  static ListQueuedTurnsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);
}

/// ListQueuedTurnsResponse returns the current QueueState.
class ListQueuedTurnsResponse extends $pb.GeneratedMessage {
  factory ListQueuedTurnsResponse({
    $2.QueueState? queue,
  }) {
    final result = ListQueuedTurnsResponse._();
    if (queue != null) result.queue = queue;
    return result;
  }

  ListQueuedTurnsResponse._();

  factory ListQueuedTurnsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListQueuedTurnsResponse()..mergeFromBuffer(data, registry);
  factory ListQueuedTurnsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListQueuedTurnsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListQueuedTurnsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: ListQueuedTurnsResponse.$_createMessage)
    ..aOM<$2.QueueState>(1, _omitFieldNames ? '' : 'queue',
        subBuilder: $2.QueueState.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListQueuedTurnsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListQueuedTurnsResponse copyWith(
          void Function(ListQueuedTurnsResponse) updates) =>
      super.copyWith((message) => updates(message as ListQueuedTurnsResponse))
          as ListQueuedTurnsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListQueuedTurnsResponse() / ListQueuedTurnsResponse.new instead')
  static ListQueuedTurnsResponse create() => ListQueuedTurnsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListQueuedTurnsResponse._();
  @$core.override
  ListQueuedTurnsResponse createEmptyInstance() => ListQueuedTurnsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListQueuedTurnsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListQueuedTurnsResponse>(
          ListQueuedTurnsResponse.$_createMessage);
  static ListQueuedTurnsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $2.QueueState get queue => $_getN(0);
  @$pb.TagNumber(1)
  set queue($2.QueueState value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasQueue() => $_has(0);
  @$pb.TagNumber(1)
  void clearQueue() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.QueueState ensureQueue() => $_ensure(0);
}

/// EnqueueTurnRequest appends a turn (with optional attachment blobs and control overrides)
/// to a session's persistent gateway message queue.
class EnqueueTurnRequest extends $pb.GeneratedMessage {
  factory EnqueueTurnRequest({
    $core.String? sessionId,
    $core.String? prompt,
    $core.Iterable<$core.String>? attachmentBlobIds,
    $1.ModelSelection? modelOverride,
    $core.Iterable<$1.SettingValue>? settingOverrides,
  }) {
    final result = EnqueueTurnRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (prompt != null) result.prompt = prompt;
    if (attachmentBlobIds != null)
      result.attachmentBlobIds.addAll(attachmentBlobIds);
    if (modelOverride != null) result.modelOverride = modelOverride;
    if (settingOverrides != null)
      result.settingOverrides.addAll(settingOverrides);
    return result;
  }

  EnqueueTurnRequest._();

  factory EnqueueTurnRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      EnqueueTurnRequest()..mergeFromBuffer(data, registry);
  factory EnqueueTurnRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      EnqueueTurnRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'EnqueueTurnRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: EnqueueTurnRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'prompt')
    ..pPS(3, _omitFieldNames ? '' : 'attachmentBlobIds')
    ..aOM<$1.ModelSelection>(4, _omitFieldNames ? '' : 'modelOverride',
        subBuilder: $1.ModelSelection.$_createMessage)
    ..pPM<$1.SettingValue>(5, _omitFieldNames ? '' : 'settingOverrides',
        subBuilder: $1.SettingValue.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EnqueueTurnRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EnqueueTurnRequest copyWith(void Function(EnqueueTurnRequest) updates) =>
      super.copyWith((message) => updates(message as EnqueueTurnRequest))
          as EnqueueTurnRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use EnqueueTurnRequest() / EnqueueTurnRequest.new instead')
  static EnqueueTurnRequest create() => EnqueueTurnRequest._();
  static $pb.GeneratedMessage $_createMessage() => EnqueueTurnRequest._();
  @$core.override
  EnqueueTurnRequest createEmptyInstance() => EnqueueTurnRequest._();
  @$core.pragma('dart2js:noInline')
  static EnqueueTurnRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<EnqueueTurnRequest>(
          EnqueueTurnRequest.$_createMessage);
  static EnqueueTurnRequest? _defaultInstance;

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
  $1.ModelSelection get modelOverride => $_getN(3);
  @$pb.TagNumber(4)
  set modelOverride($1.ModelSelection value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasModelOverride() => $_has(3);
  @$pb.TagNumber(4)
  void clearModelOverride() => $_clearField(4);
  @$pb.TagNumber(4)
  $1.ModelSelection ensureModelOverride() => $_ensure(3);

  @$pb.TagNumber(5)
  $pb.PbList<$1.SettingValue> get settingOverrides => $_getList(4);
}

/// EnqueueTurnResponse returns the newly enqueued turn and updated authoritative QueueState.
class EnqueueTurnResponse extends $pb.GeneratedMessage {
  factory EnqueueTurnResponse({
    $2.QueuedTurn? queuedTurn,
    $2.QueueState? queue,
  }) {
    final result = EnqueueTurnResponse._();
    if (queuedTurn != null) result.queuedTurn = queuedTurn;
    if (queue != null) result.queue = queue;
    return result;
  }

  EnqueueTurnResponse._();

  factory EnqueueTurnResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      EnqueueTurnResponse()..mergeFromBuffer(data, registry);
  factory EnqueueTurnResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      EnqueueTurnResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'EnqueueTurnResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: EnqueueTurnResponse.$_createMessage)
    ..aOM<$2.QueuedTurn>(1, _omitFieldNames ? '' : 'queuedTurn',
        subBuilder: $2.QueuedTurn.$_createMessage)
    ..aOM<$2.QueueState>(2, _omitFieldNames ? '' : 'queue',
        subBuilder: $2.QueueState.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EnqueueTurnResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EnqueueTurnResponse copyWith(void Function(EnqueueTurnResponse) updates) =>
      super.copyWith((message) => updates(message as EnqueueTurnResponse))
          as EnqueueTurnResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use EnqueueTurnResponse() / EnqueueTurnResponse.new instead')
  static EnqueueTurnResponse create() => EnqueueTurnResponse._();
  static $pb.GeneratedMessage $_createMessage() => EnqueueTurnResponse._();
  @$core.override
  EnqueueTurnResponse createEmptyInstance() => EnqueueTurnResponse._();
  @$core.pragma('dart2js:noInline')
  static EnqueueTurnResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<EnqueueTurnResponse>(
          EnqueueTurnResponse.$_createMessage);
  static EnqueueTurnResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $2.QueuedTurn get queuedTurn => $_getN(0);
  @$pb.TagNumber(1)
  set queuedTurn($2.QueuedTurn value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasQueuedTurn() => $_has(0);
  @$pb.TagNumber(1)
  void clearQueuedTurn() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.QueuedTurn ensureQueuedTurn() => $_ensure(0);

  @$pb.TagNumber(2)
  $2.QueueState get queue => $_getN(1);
  @$pb.TagNumber(2)
  set queue($2.QueueState value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasQueue() => $_has(1);
  @$pb.TagNumber(2)
  void clearQueue() => $_clearField(2);
  @$pb.TagNumber(2)
  $2.QueueState ensureQueue() => $_ensure(1);
}

/// RemoveQueuedTurnRequest removes one queued turn by queue_id (e.g. delete or pull-to-edit).
class RemoveQueuedTurnRequest extends $pb.GeneratedMessage {
  factory RemoveQueuedTurnRequest({
    $core.String? sessionId,
    $core.String? queueId,
  }) {
    final result = RemoveQueuedTurnRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (queueId != null) result.queueId = queueId;
    return result;
  }

  RemoveQueuedTurnRequest._();

  factory RemoveQueuedTurnRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoveQueuedTurnRequest()..mergeFromBuffer(data, registry);
  factory RemoveQueuedTurnRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoveQueuedTurnRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoveQueuedTurnRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: RemoveQueuedTurnRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'queueId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveQueuedTurnRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveQueuedTurnRequest copyWith(
          void Function(RemoveQueuedTurnRequest) updates) =>
      super.copyWith((message) => updates(message as RemoveQueuedTurnRequest))
          as RemoveQueuedTurnRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RemoveQueuedTurnRequest() / RemoveQueuedTurnRequest.new instead')
  static RemoveQueuedTurnRequest create() => RemoveQueuedTurnRequest._();
  static $pb.GeneratedMessage $_createMessage() => RemoveQueuedTurnRequest._();
  @$core.override
  RemoveQueuedTurnRequest createEmptyInstance() => RemoveQueuedTurnRequest._();
  @$core.pragma('dart2js:noInline')
  static RemoveQueuedTurnRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoveQueuedTurnRequest>(
          RemoveQueuedTurnRequest.$_createMessage);
  static RemoveQueuedTurnRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get queueId => $_getSZ(1);
  @$pb.TagNumber(2)
  set queueId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasQueueId() => $_has(1);
  @$pb.TagNumber(2)
  void clearQueueId() => $_clearField(2);
}

/// RemoveQueuedTurnResponse returns the updated authoritative QueueState.
class RemoveQueuedTurnResponse extends $pb.GeneratedMessage {
  factory RemoveQueuedTurnResponse({
    $2.QueueState? queue,
  }) {
    final result = RemoveQueuedTurnResponse._();
    if (queue != null) result.queue = queue;
    return result;
  }

  RemoveQueuedTurnResponse._();

  factory RemoveQueuedTurnResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoveQueuedTurnResponse()..mergeFromBuffer(data, registry);
  factory RemoveQueuedTurnResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoveQueuedTurnResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoveQueuedTurnResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: RemoveQueuedTurnResponse.$_createMessage)
    ..aOM<$2.QueueState>(1, _omitFieldNames ? '' : 'queue',
        subBuilder: $2.QueueState.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveQueuedTurnResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveQueuedTurnResponse copyWith(
          void Function(RemoveQueuedTurnResponse) updates) =>
      super.copyWith((message) => updates(message as RemoveQueuedTurnResponse))
          as RemoveQueuedTurnResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RemoveQueuedTurnResponse() / RemoveQueuedTurnResponse.new instead')
  static RemoveQueuedTurnResponse create() => RemoveQueuedTurnResponse._();
  static $pb.GeneratedMessage $_createMessage() => RemoveQueuedTurnResponse._();
  @$core.override
  RemoveQueuedTurnResponse createEmptyInstance() =>
      RemoveQueuedTurnResponse._();
  @$core.pragma('dart2js:noInline')
  static RemoveQueuedTurnResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoveQueuedTurnResponse>(
          RemoveQueuedTurnResponse.$_createMessage);
  static RemoveQueuedTurnResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $2.QueueState get queue => $_getN(0);
  @$pb.TagNumber(1)
  set queue($2.QueueState value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasQueue() => $_has(0);
  @$pb.TagNumber(1)
  void clearQueue() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.QueueState ensureQueue() => $_ensure(0);
}

/// FlushQueueNowRequest immediately dispatches a specific queued turn (or the queue head if empty).
class FlushQueueNowRequest extends $pb.GeneratedMessage {
  factory FlushQueueNowRequest({
    $core.String? sessionId,
    $core.String? queueId,
  }) {
    final result = FlushQueueNowRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (queueId != null) result.queueId = queueId;
    return result;
  }

  FlushQueueNowRequest._();

  factory FlushQueueNowRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FlushQueueNowRequest()..mergeFromBuffer(data, registry);
  factory FlushQueueNowRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FlushQueueNowRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FlushQueueNowRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: FlushQueueNowRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'queueId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FlushQueueNowRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FlushQueueNowRequest copyWith(void Function(FlushQueueNowRequest) updates) =>
      super.copyWith((message) => updates(message as FlushQueueNowRequest))
          as FlushQueueNowRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use FlushQueueNowRequest() / FlushQueueNowRequest.new instead')
  static FlushQueueNowRequest create() => FlushQueueNowRequest._();
  static $pb.GeneratedMessage $_createMessage() => FlushQueueNowRequest._();
  @$core.override
  FlushQueueNowRequest createEmptyInstance() => FlushQueueNowRequest._();
  @$core.pragma('dart2js:noInline')
  static FlushQueueNowRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<FlushQueueNowRequest>(
          FlushQueueNowRequest.$_createMessage);
  static FlushQueueNowRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get queueId => $_getSZ(1);
  @$pb.TagNumber(2)
  set queueId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasQueueId() => $_has(1);
  @$pb.TagNumber(2)
  void clearQueueId() => $_clearField(2);
}

/// FlushQueueNowResponse returns the dispatched turn_id and updated QueueState.
class FlushQueueNowResponse extends $pb.GeneratedMessage {
  factory FlushQueueNowResponse({
    $core.String? turnId,
    $2.QueueState? queue,
  }) {
    final result = FlushQueueNowResponse._();
    if (turnId != null) result.turnId = turnId;
    if (queue != null) result.queue = queue;
    return result;
  }

  FlushQueueNowResponse._();

  factory FlushQueueNowResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FlushQueueNowResponse()..mergeFromBuffer(data, registry);
  factory FlushQueueNowResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FlushQueueNowResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FlushQueueNowResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: FlushQueueNowResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'turnId')
    ..aOM<$2.QueueState>(2, _omitFieldNames ? '' : 'queue',
        subBuilder: $2.QueueState.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FlushQueueNowResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FlushQueueNowResponse copyWith(
          void Function(FlushQueueNowResponse) updates) =>
      super.copyWith((message) => updates(message as FlushQueueNowResponse))
          as FlushQueueNowResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use FlushQueueNowResponse() / FlushQueueNowResponse.new instead')
  static FlushQueueNowResponse create() => FlushQueueNowResponse._();
  static $pb.GeneratedMessage $_createMessage() => FlushQueueNowResponse._();
  @$core.override
  FlushQueueNowResponse createEmptyInstance() => FlushQueueNowResponse._();
  @$core.pragma('dart2js:noInline')
  static FlushQueueNowResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<FlushQueueNowResponse>(
          FlushQueueNowResponse.$_createMessage);
  static FlushQueueNowResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get turnId => $_getSZ(0);
  @$pb.TagNumber(1)
  set turnId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasTurnId() => $_has(0);
  @$pb.TagNumber(1)
  void clearTurnId() => $_clearField(1);

  @$pb.TagNumber(2)
  $2.QueueState get queue => $_getN(1);
  @$pb.TagNumber(2)
  set queue($2.QueueState value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasQueue() => $_has(1);
  @$pb.TagNumber(2)
  void clearQueue() => $_clearField(2);
  @$pb.TagNumber(2)
  $2.QueueState ensureQueue() => $_ensure(1);
}

/// ResumeQueueRequest unpauses a paused session queue and triggers debounced dispatch if idle.
class ResumeQueueRequest extends $pb.GeneratedMessage {
  factory ResumeQueueRequest({
    $core.String? sessionId,
  }) {
    final result = ResumeQueueRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  ResumeQueueRequest._();

  factory ResumeQueueRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ResumeQueueRequest()..mergeFromBuffer(data, registry);
  factory ResumeQueueRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ResumeQueueRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ResumeQueueRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: ResumeQueueRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResumeQueueRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResumeQueueRequest copyWith(void Function(ResumeQueueRequest) updates) =>
      super.copyWith((message) => updates(message as ResumeQueueRequest))
          as ResumeQueueRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ResumeQueueRequest() / ResumeQueueRequest.new instead')
  static ResumeQueueRequest create() => ResumeQueueRequest._();
  static $pb.GeneratedMessage $_createMessage() => ResumeQueueRequest._();
  @$core.override
  ResumeQueueRequest createEmptyInstance() => ResumeQueueRequest._();
  @$core.pragma('dart2js:noInline')
  static ResumeQueueRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ResumeQueueRequest>(
          ResumeQueueRequest.$_createMessage);
  static ResumeQueueRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);
}

/// ResumeQueueResponse returns the updated authoritative QueueState.
class ResumeQueueResponse extends $pb.GeneratedMessage {
  factory ResumeQueueResponse({
    $2.QueueState? queue,
  }) {
    final result = ResumeQueueResponse._();
    if (queue != null) result.queue = queue;
    return result;
  }

  ResumeQueueResponse._();

  factory ResumeQueueResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ResumeQueueResponse()..mergeFromBuffer(data, registry);
  factory ResumeQueueResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ResumeQueueResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ResumeQueueResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: ResumeQueueResponse.$_createMessage)
    ..aOM<$2.QueueState>(1, _omitFieldNames ? '' : 'queue',
        subBuilder: $2.QueueState.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResumeQueueResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResumeQueueResponse copyWith(void Function(ResumeQueueResponse) updates) =>
      super.copyWith((message) => updates(message as ResumeQueueResponse))
          as ResumeQueueResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use ResumeQueueResponse() / ResumeQueueResponse.new instead')
  static ResumeQueueResponse create() => ResumeQueueResponse._();
  static $pb.GeneratedMessage $_createMessage() => ResumeQueueResponse._();
  @$core.override
  ResumeQueueResponse createEmptyInstance() => ResumeQueueResponse._();
  @$core.pragma('dart2js:noInline')
  static ResumeQueueResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ResumeQueueResponse>(
          ResumeQueueResponse.$_createMessage);
  static ResumeQueueResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $2.QueueState get queue => $_getN(0);
  @$pb.TagNumber(1)
  set queue($2.QueueState value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasQueue() => $_has(0);
  @$pb.TagNumber(1)
  void clearQueue() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.QueueState ensureQueue() => $_ensure(0);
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: DecideApprovalResponse.$_createMessage)
    ..aOM<$3.Approval>(1, _omitFieldNames ? '' : 'approval',
        subBuilder: $3.Approval.$_createMessage)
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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

/// GetImageThumbnailResponse returns raw thumbnail bytes directly (zero Base64 bloat), or a
/// fallback_blob_id when the image format cannot be downscaled inline and exceeds inline threshold.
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
/// AttachmentRef once is_last completes.
class UploadBlobChunkResponse extends $pb.GeneratedMessage {
  factory UploadBlobChunkResponse({
    $core.String? uploadId,
    $fixnum.Int64? receivedBytes,
    $core.bool? completed,
    $core.String? blobId,
    $core.String? sha256Hex,
    $core.String? mimeType,
    $fixnum.Int64? sizeBytes,
    $2.AttachmentRef? attachment,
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: UploadBlobChunkResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'uploadId')
    ..aInt64(2, _omitFieldNames ? '' : 'receivedBytes')
    ..aOB(3, _omitFieldNames ? '' : 'completed')
    ..aOS(4, _omitFieldNames ? '' : 'blobId')
    ..aOS(5, _omitFieldNames ? '' : 'sha256Hex')
    ..aOS(6, _omitFieldNames ? '' : 'mimeType')
    ..aInt64(7, _omitFieldNames ? '' : 'sizeBytes')
    ..aOM<$2.AttachmentRef>(8, _omitFieldNames ? '' : 'attachment',
        subBuilder: $2.AttachmentRef.$_createMessage)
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
  $2.AttachmentRef get attachment => $_getN(7);
  @$pb.TagNumber(8)
  set attachment($2.AttachmentRef value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasAttachment() => $_has(7);
  @$pb.TagNumber(8)
  void clearAttachment() => $_clearField(8);
  @$pb.TagNumber(8)
  $2.AttachmentRef ensureAttachment() => $_ensure(7);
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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

/// ListAutomationsRequest retrieves host-level automation/sidecar descriptors across adapters.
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
    $core.Iterable<$0.AutomationJob>? jobs,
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: ListAutomationsResponse.$_createMessage)
    ..pPM<$0.AutomationJob>(1, _omitFieldNames ? '' : 'jobs',
        subBuilder: $0.AutomationJob.$_createMessage)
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
  $pb.PbList<$0.AutomationJob> get jobs => $_getList(0);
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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

/// InvokeExtensionRequest is strictly reserved as a single-vendor experimental escape hatch.
/// Cross-platform core features MUST NOT be routed through InvokeExtension.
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
  listSessions,
  createSession,
  updateSession,
  deleteSession,
  attachSession,
  detachSession,
  fetchHistoryPage,
  sendTurn,
  cancelTurn,
  listQueuedTurns,
  enqueueTurn,
  removeQueuedTurn,
  flushQueueNow,
  resumeQueue,
  decideApproval,
  prepareFileAccess,
  getImageThumbnail,
  fetchBlob,
  uploadBlobChunk,
  getControlCatalog,
  updateSessionConfig,
  executeSlashCommand,
  getSubagentGraph,
  listAutomations,
  triggerAutomation,
  getUsageStats,
  invokeExtension,
  notSet
}

/// Command is an idempotent client-to-gateway request keyed by cmd_id.
class Command extends $pb.GeneratedMessage {
  factory Command({
    $core.String? cmdId,
    $fixnum.Int64? sentAtMs,
    ListSessionsRequest? listSessions,
    CreateSessionRequest? createSession,
    UpdateSessionRequest? updateSession,
    DeleteSessionRequest? deleteSession,
    AttachSessionRequest? attachSession,
    DetachSessionRequest? detachSession,
    FetchHistoryPageRequest? fetchHistoryPage,
    SendTurnRequest? sendTurn,
    CancelTurnRequest? cancelTurn,
    ListQueuedTurnsRequest? listQueuedTurns,
    EnqueueTurnRequest? enqueueTurn,
    RemoveQueuedTurnRequest? removeQueuedTurn,
    FlushQueueNowRequest? flushQueueNow,
    ResumeQueueRequest? resumeQueue,
    DecideApprovalRequest? decideApproval,
    PrepareFileAccessRequest? prepareFileAccess,
    GetImageThumbnailRequest? getImageThumbnail,
    FetchBlobRequest? fetchBlob,
    UploadBlobChunkRequest? uploadBlobChunk,
    GetControlCatalogRequest? getControlCatalog,
    UpdateSessionConfigRequest? updateSessionConfig,
    ExecuteSlashCommandRequest? executeSlashCommand,
    GetSubagentGraphRequest? getSubagentGraph,
    ListAutomationsRequest? listAutomations,
    TriggerAutomationRequest? triggerAutomation,
    GetUsageStatsRequest? getUsageStats,
    InvokeExtensionRequest? invokeExtension,
  }) {
    final result = Command._();
    if (cmdId != null) result.cmdId = cmdId;
    if (sentAtMs != null) result.sentAtMs = sentAtMs;
    if (listSessions != null) result.listSessions = listSessions;
    if (createSession != null) result.createSession = createSession;
    if (updateSession != null) result.updateSession = updateSession;
    if (deleteSession != null) result.deleteSession = deleteSession;
    if (attachSession != null) result.attachSession = attachSession;
    if (detachSession != null) result.detachSession = detachSession;
    if (fetchHistoryPage != null) result.fetchHistoryPage = fetchHistoryPage;
    if (sendTurn != null) result.sendTurn = sendTurn;
    if (cancelTurn != null) result.cancelTurn = cancelTurn;
    if (listQueuedTurns != null) result.listQueuedTurns = listQueuedTurns;
    if (enqueueTurn != null) result.enqueueTurn = enqueueTurn;
    if (removeQueuedTurn != null) result.removeQueuedTurn = removeQueuedTurn;
    if (flushQueueNow != null) result.flushQueueNow = flushQueueNow;
    if (resumeQueue != null) result.resumeQueue = resumeQueue;
    if (decideApproval != null) result.decideApproval = decideApproval;
    if (prepareFileAccess != null) result.prepareFileAccess = prepareFileAccess;
    if (getImageThumbnail != null) result.getImageThumbnail = getImageThumbnail;
    if (fetchBlob != null) result.fetchBlob = fetchBlob;
    if (uploadBlobChunk != null) result.uploadBlobChunk = uploadBlobChunk;
    if (getControlCatalog != null) result.getControlCatalog = getControlCatalog;
    if (updateSessionConfig != null)
      result.updateSessionConfig = updateSessionConfig;
    if (executeSlashCommand != null)
      result.executeSlashCommand = executeSlashCommand;
    if (getSubagentGraph != null) result.getSubagentGraph = getSubagentGraph;
    if (listAutomations != null) result.listAutomations = listAutomations;
    if (triggerAutomation != null) result.triggerAutomation = triggerAutomation;
    if (getUsageStats != null) result.getUsageStats = getUsageStats;
    if (invokeExtension != null) result.invokeExtension = invokeExtension;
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
    12: Command_Body.updateSession,
    13: Command_Body.deleteSession,
    14: Command_Body.attachSession,
    15: Command_Body.detachSession,
    16: Command_Body.fetchHistoryPage,
    17: Command_Body.sendTurn,
    18: Command_Body.cancelTurn,
    19: Command_Body.listQueuedTurns,
    20: Command_Body.enqueueTurn,
    21: Command_Body.removeQueuedTurn,
    22: Command_Body.flushQueueNow,
    23: Command_Body.resumeQueue,
    24: Command_Body.decideApproval,
    25: Command_Body.prepareFileAccess,
    26: Command_Body.getImageThumbnail,
    27: Command_Body.fetchBlob,
    28: Command_Body.uploadBlobChunk,
    29: Command_Body.getControlCatalog,
    30: Command_Body.updateSessionConfig,
    31: Command_Body.executeSlashCommand,
    32: Command_Body.getSubagentGraph,
    33: Command_Body.listAutomations,
    34: Command_Body.triggerAutomation,
    35: Command_Body.getUsageStats,
    36: Command_Body.invokeExtension,
    0: Command_Body.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Command',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      36
    ])
    ..aOS(1, _omitFieldNames ? '' : 'cmdId')
    ..aInt64(2, _omitFieldNames ? '' : 'sentAtMs')
    ..aOM<ListSessionsRequest>(10, _omitFieldNames ? '' : 'listSessions',
        subBuilder: ListSessionsRequest.$_createMessage)
    ..aOM<CreateSessionRequest>(11, _omitFieldNames ? '' : 'createSession',
        subBuilder: CreateSessionRequest.$_createMessage)
    ..aOM<UpdateSessionRequest>(12, _omitFieldNames ? '' : 'updateSession',
        subBuilder: UpdateSessionRequest.$_createMessage)
    ..aOM<DeleteSessionRequest>(13, _omitFieldNames ? '' : 'deleteSession',
        subBuilder: DeleteSessionRequest.$_createMessage)
    ..aOM<AttachSessionRequest>(14, _omitFieldNames ? '' : 'attachSession',
        subBuilder: AttachSessionRequest.$_createMessage)
    ..aOM<DetachSessionRequest>(15, _omitFieldNames ? '' : 'detachSession',
        subBuilder: DetachSessionRequest.$_createMessage)
    ..aOM<FetchHistoryPageRequest>(
        16, _omitFieldNames ? '' : 'fetchHistoryPage',
        subBuilder: FetchHistoryPageRequest.$_createMessage)
    ..aOM<SendTurnRequest>(17, _omitFieldNames ? '' : 'sendTurn',
        subBuilder: SendTurnRequest.$_createMessage)
    ..aOM<CancelTurnRequest>(18, _omitFieldNames ? '' : 'cancelTurn',
        subBuilder: CancelTurnRequest.$_createMessage)
    ..aOM<ListQueuedTurnsRequest>(19, _omitFieldNames ? '' : 'listQueuedTurns',
        subBuilder: ListQueuedTurnsRequest.$_createMessage)
    ..aOM<EnqueueTurnRequest>(20, _omitFieldNames ? '' : 'enqueueTurn',
        subBuilder: EnqueueTurnRequest.$_createMessage)
    ..aOM<RemoveQueuedTurnRequest>(
        21, _omitFieldNames ? '' : 'removeQueuedTurn',
        subBuilder: RemoveQueuedTurnRequest.$_createMessage)
    ..aOM<FlushQueueNowRequest>(22, _omitFieldNames ? '' : 'flushQueueNow',
        subBuilder: FlushQueueNowRequest.$_createMessage)
    ..aOM<ResumeQueueRequest>(23, _omitFieldNames ? '' : 'resumeQueue',
        subBuilder: ResumeQueueRequest.$_createMessage)
    ..aOM<DecideApprovalRequest>(24, _omitFieldNames ? '' : 'decideApproval',
        subBuilder: DecideApprovalRequest.$_createMessage)
    ..aOM<PrepareFileAccessRequest>(
        25, _omitFieldNames ? '' : 'prepareFileAccess',
        subBuilder: PrepareFileAccessRequest.$_createMessage)
    ..aOM<GetImageThumbnailRequest>(
        26, _omitFieldNames ? '' : 'getImageThumbnail',
        subBuilder: GetImageThumbnailRequest.$_createMessage)
    ..aOM<FetchBlobRequest>(27, _omitFieldNames ? '' : 'fetchBlob',
        subBuilder: FetchBlobRequest.$_createMessage)
    ..aOM<UploadBlobChunkRequest>(28, _omitFieldNames ? '' : 'uploadBlobChunk',
        subBuilder: UploadBlobChunkRequest.$_createMessage)
    ..aOM<GetControlCatalogRequest>(
        29, _omitFieldNames ? '' : 'getControlCatalog',
        subBuilder: GetControlCatalogRequest.$_createMessage)
    ..aOM<UpdateSessionConfigRequest>(
        30, _omitFieldNames ? '' : 'updateSessionConfig',
        subBuilder: UpdateSessionConfigRequest.$_createMessage)
    ..aOM<ExecuteSlashCommandRequest>(
        31, _omitFieldNames ? '' : 'executeSlashCommand',
        subBuilder: ExecuteSlashCommandRequest.$_createMessage)
    ..aOM<GetSubagentGraphRequest>(
        32, _omitFieldNames ? '' : 'getSubagentGraph',
        subBuilder: GetSubagentGraphRequest.$_createMessage)
    ..aOM<ListAutomationsRequest>(33, _omitFieldNames ? '' : 'listAutomations',
        subBuilder: ListAutomationsRequest.$_createMessage)
    ..aOM<TriggerAutomationRequest>(
        34, _omitFieldNames ? '' : 'triggerAutomation',
        subBuilder: TriggerAutomationRequest.$_createMessage)
    ..aOM<GetUsageStatsRequest>(35, _omitFieldNames ? '' : 'getUsageStats',
        subBuilder: GetUsageStatsRequest.$_createMessage)
    ..aOM<InvokeExtensionRequest>(36, _omitFieldNames ? '' : 'invokeExtension',
        subBuilder: InvokeExtensionRequest.$_createMessage)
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
  UpdateSessionRequest get updateSession => $_getN(4);
  @$pb.TagNumber(12)
  set updateSession(UpdateSessionRequest value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasUpdateSession() => $_has(4);
  @$pb.TagNumber(12)
  void clearUpdateSession() => $_clearField(12);
  @$pb.TagNumber(12)
  UpdateSessionRequest ensureUpdateSession() => $_ensure(4);

  @$pb.TagNumber(13)
  DeleteSessionRequest get deleteSession => $_getN(5);
  @$pb.TagNumber(13)
  set deleteSession(DeleteSessionRequest value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasDeleteSession() => $_has(5);
  @$pb.TagNumber(13)
  void clearDeleteSession() => $_clearField(13);
  @$pb.TagNumber(13)
  DeleteSessionRequest ensureDeleteSession() => $_ensure(5);

  @$pb.TagNumber(14)
  AttachSessionRequest get attachSession => $_getN(6);
  @$pb.TagNumber(14)
  set attachSession(AttachSessionRequest value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasAttachSession() => $_has(6);
  @$pb.TagNumber(14)
  void clearAttachSession() => $_clearField(14);
  @$pb.TagNumber(14)
  AttachSessionRequest ensureAttachSession() => $_ensure(6);

  @$pb.TagNumber(15)
  DetachSessionRequest get detachSession => $_getN(7);
  @$pb.TagNumber(15)
  set detachSession(DetachSessionRequest value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasDetachSession() => $_has(7);
  @$pb.TagNumber(15)
  void clearDetachSession() => $_clearField(15);
  @$pb.TagNumber(15)
  DetachSessionRequest ensureDetachSession() => $_ensure(7);

  @$pb.TagNumber(16)
  FetchHistoryPageRequest get fetchHistoryPage => $_getN(8);
  @$pb.TagNumber(16)
  set fetchHistoryPage(FetchHistoryPageRequest value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasFetchHistoryPage() => $_has(8);
  @$pb.TagNumber(16)
  void clearFetchHistoryPage() => $_clearField(16);
  @$pb.TagNumber(16)
  FetchHistoryPageRequest ensureFetchHistoryPage() => $_ensure(8);

  @$pb.TagNumber(17)
  SendTurnRequest get sendTurn => $_getN(9);
  @$pb.TagNumber(17)
  set sendTurn(SendTurnRequest value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasSendTurn() => $_has(9);
  @$pb.TagNumber(17)
  void clearSendTurn() => $_clearField(17);
  @$pb.TagNumber(17)
  SendTurnRequest ensureSendTurn() => $_ensure(9);

  @$pb.TagNumber(18)
  CancelTurnRequest get cancelTurn => $_getN(10);
  @$pb.TagNumber(18)
  set cancelTurn(CancelTurnRequest value) => $_setField(18, value);
  @$pb.TagNumber(18)
  $core.bool hasCancelTurn() => $_has(10);
  @$pb.TagNumber(18)
  void clearCancelTurn() => $_clearField(18);
  @$pb.TagNumber(18)
  CancelTurnRequest ensureCancelTurn() => $_ensure(10);

  @$pb.TagNumber(19)
  ListQueuedTurnsRequest get listQueuedTurns => $_getN(11);
  @$pb.TagNumber(19)
  set listQueuedTurns(ListQueuedTurnsRequest value) => $_setField(19, value);
  @$pb.TagNumber(19)
  $core.bool hasListQueuedTurns() => $_has(11);
  @$pb.TagNumber(19)
  void clearListQueuedTurns() => $_clearField(19);
  @$pb.TagNumber(19)
  ListQueuedTurnsRequest ensureListQueuedTurns() => $_ensure(11);

  @$pb.TagNumber(20)
  EnqueueTurnRequest get enqueueTurn => $_getN(12);
  @$pb.TagNumber(20)
  set enqueueTurn(EnqueueTurnRequest value) => $_setField(20, value);
  @$pb.TagNumber(20)
  $core.bool hasEnqueueTurn() => $_has(12);
  @$pb.TagNumber(20)
  void clearEnqueueTurn() => $_clearField(20);
  @$pb.TagNumber(20)
  EnqueueTurnRequest ensureEnqueueTurn() => $_ensure(12);

  @$pb.TagNumber(21)
  RemoveQueuedTurnRequest get removeQueuedTurn => $_getN(13);
  @$pb.TagNumber(21)
  set removeQueuedTurn(RemoveQueuedTurnRequest value) => $_setField(21, value);
  @$pb.TagNumber(21)
  $core.bool hasRemoveQueuedTurn() => $_has(13);
  @$pb.TagNumber(21)
  void clearRemoveQueuedTurn() => $_clearField(21);
  @$pb.TagNumber(21)
  RemoveQueuedTurnRequest ensureRemoveQueuedTurn() => $_ensure(13);

  @$pb.TagNumber(22)
  FlushQueueNowRequest get flushQueueNow => $_getN(14);
  @$pb.TagNumber(22)
  set flushQueueNow(FlushQueueNowRequest value) => $_setField(22, value);
  @$pb.TagNumber(22)
  $core.bool hasFlushQueueNow() => $_has(14);
  @$pb.TagNumber(22)
  void clearFlushQueueNow() => $_clearField(22);
  @$pb.TagNumber(22)
  FlushQueueNowRequest ensureFlushQueueNow() => $_ensure(14);

  @$pb.TagNumber(23)
  ResumeQueueRequest get resumeQueue => $_getN(15);
  @$pb.TagNumber(23)
  set resumeQueue(ResumeQueueRequest value) => $_setField(23, value);
  @$pb.TagNumber(23)
  $core.bool hasResumeQueue() => $_has(15);
  @$pb.TagNumber(23)
  void clearResumeQueue() => $_clearField(23);
  @$pb.TagNumber(23)
  ResumeQueueRequest ensureResumeQueue() => $_ensure(15);

  @$pb.TagNumber(24)
  DecideApprovalRequest get decideApproval => $_getN(16);
  @$pb.TagNumber(24)
  set decideApproval(DecideApprovalRequest value) => $_setField(24, value);
  @$pb.TagNumber(24)
  $core.bool hasDecideApproval() => $_has(16);
  @$pb.TagNumber(24)
  void clearDecideApproval() => $_clearField(24);
  @$pb.TagNumber(24)
  DecideApprovalRequest ensureDecideApproval() => $_ensure(16);

  @$pb.TagNumber(25)
  PrepareFileAccessRequest get prepareFileAccess => $_getN(17);
  @$pb.TagNumber(25)
  set prepareFileAccess(PrepareFileAccessRequest value) =>
      $_setField(25, value);
  @$pb.TagNumber(25)
  $core.bool hasPrepareFileAccess() => $_has(17);
  @$pb.TagNumber(25)
  void clearPrepareFileAccess() => $_clearField(25);
  @$pb.TagNumber(25)
  PrepareFileAccessRequest ensurePrepareFileAccess() => $_ensure(17);

  @$pb.TagNumber(26)
  GetImageThumbnailRequest get getImageThumbnail => $_getN(18);
  @$pb.TagNumber(26)
  set getImageThumbnail(GetImageThumbnailRequest value) =>
      $_setField(26, value);
  @$pb.TagNumber(26)
  $core.bool hasGetImageThumbnail() => $_has(18);
  @$pb.TagNumber(26)
  void clearGetImageThumbnail() => $_clearField(26);
  @$pb.TagNumber(26)
  GetImageThumbnailRequest ensureGetImageThumbnail() => $_ensure(18);

  @$pb.TagNumber(27)
  FetchBlobRequest get fetchBlob => $_getN(19);
  @$pb.TagNumber(27)
  set fetchBlob(FetchBlobRequest value) => $_setField(27, value);
  @$pb.TagNumber(27)
  $core.bool hasFetchBlob() => $_has(19);
  @$pb.TagNumber(27)
  void clearFetchBlob() => $_clearField(27);
  @$pb.TagNumber(27)
  FetchBlobRequest ensureFetchBlob() => $_ensure(19);

  @$pb.TagNumber(28)
  UploadBlobChunkRequest get uploadBlobChunk => $_getN(20);
  @$pb.TagNumber(28)
  set uploadBlobChunk(UploadBlobChunkRequest value) => $_setField(28, value);
  @$pb.TagNumber(28)
  $core.bool hasUploadBlobChunk() => $_has(20);
  @$pb.TagNumber(28)
  void clearUploadBlobChunk() => $_clearField(28);
  @$pb.TagNumber(28)
  UploadBlobChunkRequest ensureUploadBlobChunk() => $_ensure(20);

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
  UpdateSessionConfigRequest get updateSessionConfig => $_getN(22);
  @$pb.TagNumber(30)
  set updateSessionConfig(UpdateSessionConfigRequest value) =>
      $_setField(30, value);
  @$pb.TagNumber(30)
  $core.bool hasUpdateSessionConfig() => $_has(22);
  @$pb.TagNumber(30)
  void clearUpdateSessionConfig() => $_clearField(30);
  @$pb.TagNumber(30)
  UpdateSessionConfigRequest ensureUpdateSessionConfig() => $_ensure(22);

  @$pb.TagNumber(31)
  ExecuteSlashCommandRequest get executeSlashCommand => $_getN(23);
  @$pb.TagNumber(31)
  set executeSlashCommand(ExecuteSlashCommandRequest value) =>
      $_setField(31, value);
  @$pb.TagNumber(31)
  $core.bool hasExecuteSlashCommand() => $_has(23);
  @$pb.TagNumber(31)
  void clearExecuteSlashCommand() => $_clearField(31);
  @$pb.TagNumber(31)
  ExecuteSlashCommandRequest ensureExecuteSlashCommand() => $_ensure(23);

  @$pb.TagNumber(32)
  GetSubagentGraphRequest get getSubagentGraph => $_getN(24);
  @$pb.TagNumber(32)
  set getSubagentGraph(GetSubagentGraphRequest value) => $_setField(32, value);
  @$pb.TagNumber(32)
  $core.bool hasGetSubagentGraph() => $_has(24);
  @$pb.TagNumber(32)
  void clearGetSubagentGraph() => $_clearField(32);
  @$pb.TagNumber(32)
  GetSubagentGraphRequest ensureGetSubagentGraph() => $_ensure(24);

  @$pb.TagNumber(33)
  ListAutomationsRequest get listAutomations => $_getN(25);
  @$pb.TagNumber(33)
  set listAutomations(ListAutomationsRequest value) => $_setField(33, value);
  @$pb.TagNumber(33)
  $core.bool hasListAutomations() => $_has(25);
  @$pb.TagNumber(33)
  void clearListAutomations() => $_clearField(33);
  @$pb.TagNumber(33)
  ListAutomationsRequest ensureListAutomations() => $_ensure(25);

  @$pb.TagNumber(34)
  TriggerAutomationRequest get triggerAutomation => $_getN(26);
  @$pb.TagNumber(34)
  set triggerAutomation(TriggerAutomationRequest value) =>
      $_setField(34, value);
  @$pb.TagNumber(34)
  $core.bool hasTriggerAutomation() => $_has(26);
  @$pb.TagNumber(34)
  void clearTriggerAutomation() => $_clearField(34);
  @$pb.TagNumber(34)
  TriggerAutomationRequest ensureTriggerAutomation() => $_ensure(26);

  @$pb.TagNumber(35)
  GetUsageStatsRequest get getUsageStats => $_getN(27);
  @$pb.TagNumber(35)
  set getUsageStats(GetUsageStatsRequest value) => $_setField(35, value);
  @$pb.TagNumber(35)
  $core.bool hasGetUsageStats() => $_has(27);
  @$pb.TagNumber(35)
  void clearGetUsageStats() => $_clearField(35);
  @$pb.TagNumber(35)
  GetUsageStatsRequest ensureGetUsageStats() => $_ensure(27);

  @$pb.TagNumber(36)
  InvokeExtensionRequest get invokeExtension => $_getN(28);
  @$pb.TagNumber(36)
  set invokeExtension(InvokeExtensionRequest value) => $_setField(36, value);
  @$pb.TagNumber(36)
  $core.bool hasInvokeExtension() => $_has(28);
  @$pb.TagNumber(36)
  void clearInvokeExtension() => $_clearField(36);
  @$pb.TagNumber(36)
  InvokeExtensionRequest ensureInvokeExtension() => $_ensure(28);
}

enum CommandResult_Body {
  listSessions,
  createSession,
  updateSession,
  deleteSession,
  attachSession,
  detachSession,
  fetchHistoryPage,
  sendTurn,
  cancelTurn,
  listQueuedTurns,
  enqueueTurn,
  removeQueuedTurn,
  flushQueueNow,
  resumeQueue,
  decideApproval,
  prepareFileAccess,
  getImageThumbnail,
  fetchBlob,
  uploadBlobChunk,
  getControlCatalog,
  updateSessionConfig,
  executeSlashCommand,
  getSubagentGraph,
  listAutomations,
  triggerAutomation,
  getUsageStats,
  invokeExtension,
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
    UpdateSessionResponse? updateSession,
    DeleteSessionResponse? deleteSession,
    AttachSessionResponse? attachSession,
    DetachSessionResponse? detachSession,
    FetchHistoryPageResponse? fetchHistoryPage,
    SendTurnResponse? sendTurn,
    CancelTurnResponse? cancelTurn,
    ListQueuedTurnsResponse? listQueuedTurns,
    EnqueueTurnResponse? enqueueTurn,
    RemoveQueuedTurnResponse? removeQueuedTurn,
    FlushQueueNowResponse? flushQueueNow,
    ResumeQueueResponse? resumeQueue,
    DecideApprovalResponse? decideApproval,
    PrepareFileAccessResponse? prepareFileAccess,
    GetImageThumbnailResponse? getImageThumbnail,
    FetchBlobResponse? fetchBlob,
    UploadBlobChunkResponse? uploadBlobChunk,
    GetControlCatalogResponse? getControlCatalog,
    UpdateSessionConfigResponse? updateSessionConfig,
    ExecuteSlashCommandResponse? executeSlashCommand,
    GetSubagentGraphResponse? getSubagentGraph,
    ListAutomationsResponse? listAutomations,
    TriggerAutomationResponse? triggerAutomation,
    GetUsageStatsResponse? getUsageStats,
    InvokeExtensionResponse? invokeExtension,
  }) {
    final result = CommandResult._();
    if (cmdId != null) result.cmdId = cmdId;
    if (ok != null) result.ok = ok;
    if (error != null) result.error = error;
    if (listSessions != null) result.listSessions = listSessions;
    if (createSession != null) result.createSession = createSession;
    if (updateSession != null) result.updateSession = updateSession;
    if (deleteSession != null) result.deleteSession = deleteSession;
    if (attachSession != null) result.attachSession = attachSession;
    if (detachSession != null) result.detachSession = detachSession;
    if (fetchHistoryPage != null) result.fetchHistoryPage = fetchHistoryPage;
    if (sendTurn != null) result.sendTurn = sendTurn;
    if (cancelTurn != null) result.cancelTurn = cancelTurn;
    if (listQueuedTurns != null) result.listQueuedTurns = listQueuedTurns;
    if (enqueueTurn != null) result.enqueueTurn = enqueueTurn;
    if (removeQueuedTurn != null) result.removeQueuedTurn = removeQueuedTurn;
    if (flushQueueNow != null) result.flushQueueNow = flushQueueNow;
    if (resumeQueue != null) result.resumeQueue = resumeQueue;
    if (decideApproval != null) result.decideApproval = decideApproval;
    if (prepareFileAccess != null) result.prepareFileAccess = prepareFileAccess;
    if (getImageThumbnail != null) result.getImageThumbnail = getImageThumbnail;
    if (fetchBlob != null) result.fetchBlob = fetchBlob;
    if (uploadBlobChunk != null) result.uploadBlobChunk = uploadBlobChunk;
    if (getControlCatalog != null) result.getControlCatalog = getControlCatalog;
    if (updateSessionConfig != null)
      result.updateSessionConfig = updateSessionConfig;
    if (executeSlashCommand != null)
      result.executeSlashCommand = executeSlashCommand;
    if (getSubagentGraph != null) result.getSubagentGraph = getSubagentGraph;
    if (listAutomations != null) result.listAutomations = listAutomations;
    if (triggerAutomation != null) result.triggerAutomation = triggerAutomation;
    if (getUsageStats != null) result.getUsageStats = getUsageStats;
    if (invokeExtension != null) result.invokeExtension = invokeExtension;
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
    12: CommandResult_Body.updateSession,
    13: CommandResult_Body.deleteSession,
    14: CommandResult_Body.attachSession,
    15: CommandResult_Body.detachSession,
    16: CommandResult_Body.fetchHistoryPage,
    17: CommandResult_Body.sendTurn,
    18: CommandResult_Body.cancelTurn,
    19: CommandResult_Body.listQueuedTurns,
    20: CommandResult_Body.enqueueTurn,
    21: CommandResult_Body.removeQueuedTurn,
    22: CommandResult_Body.flushQueueNow,
    23: CommandResult_Body.resumeQueue,
    24: CommandResult_Body.decideApproval,
    25: CommandResult_Body.prepareFileAccess,
    26: CommandResult_Body.getImageThumbnail,
    27: CommandResult_Body.fetchBlob,
    28: CommandResult_Body.uploadBlobChunk,
    29: CommandResult_Body.getControlCatalog,
    30: CommandResult_Body.updateSessionConfig,
    31: CommandResult_Body.executeSlashCommand,
    32: CommandResult_Body.getSubagentGraph,
    33: CommandResult_Body.listAutomations,
    34: CommandResult_Body.triggerAutomation,
    35: CommandResult_Body.getUsageStats,
    36: CommandResult_Body.invokeExtension,
    0: CommandResult_Body.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CommandResult',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
      36
    ])
    ..aOS(1, _omitFieldNames ? '' : 'cmdId')
    ..aOB(2, _omitFieldNames ? '' : 'ok')
    ..aOM<ProtocolError>(3, _omitFieldNames ? '' : 'error',
        subBuilder: ProtocolError.$_createMessage)
    ..aOM<ListSessionsResponse>(10, _omitFieldNames ? '' : 'listSessions',
        subBuilder: ListSessionsResponse.$_createMessage)
    ..aOM<CreateSessionResponse>(11, _omitFieldNames ? '' : 'createSession',
        subBuilder: CreateSessionResponse.$_createMessage)
    ..aOM<UpdateSessionResponse>(12, _omitFieldNames ? '' : 'updateSession',
        subBuilder: UpdateSessionResponse.$_createMessage)
    ..aOM<DeleteSessionResponse>(13, _omitFieldNames ? '' : 'deleteSession',
        subBuilder: DeleteSessionResponse.$_createMessage)
    ..aOM<AttachSessionResponse>(14, _omitFieldNames ? '' : 'attachSession',
        subBuilder: AttachSessionResponse.$_createMessage)
    ..aOM<DetachSessionResponse>(15, _omitFieldNames ? '' : 'detachSession',
        subBuilder: DetachSessionResponse.$_createMessage)
    ..aOM<FetchHistoryPageResponse>(
        16, _omitFieldNames ? '' : 'fetchHistoryPage',
        subBuilder: FetchHistoryPageResponse.$_createMessage)
    ..aOM<SendTurnResponse>(17, _omitFieldNames ? '' : 'sendTurn',
        subBuilder: SendTurnResponse.$_createMessage)
    ..aOM<CancelTurnResponse>(18, _omitFieldNames ? '' : 'cancelTurn',
        subBuilder: CancelTurnResponse.$_createMessage)
    ..aOM<ListQueuedTurnsResponse>(19, _omitFieldNames ? '' : 'listQueuedTurns',
        subBuilder: ListQueuedTurnsResponse.$_createMessage)
    ..aOM<EnqueueTurnResponse>(20, _omitFieldNames ? '' : 'enqueueTurn',
        subBuilder: EnqueueTurnResponse.$_createMessage)
    ..aOM<RemoveQueuedTurnResponse>(
        21, _omitFieldNames ? '' : 'removeQueuedTurn',
        subBuilder: RemoveQueuedTurnResponse.$_createMessage)
    ..aOM<FlushQueueNowResponse>(22, _omitFieldNames ? '' : 'flushQueueNow',
        subBuilder: FlushQueueNowResponse.$_createMessage)
    ..aOM<ResumeQueueResponse>(23, _omitFieldNames ? '' : 'resumeQueue',
        subBuilder: ResumeQueueResponse.$_createMessage)
    ..aOM<DecideApprovalResponse>(24, _omitFieldNames ? '' : 'decideApproval',
        subBuilder: DecideApprovalResponse.$_createMessage)
    ..aOM<PrepareFileAccessResponse>(
        25, _omitFieldNames ? '' : 'prepareFileAccess',
        subBuilder: PrepareFileAccessResponse.$_createMessage)
    ..aOM<GetImageThumbnailResponse>(
        26, _omitFieldNames ? '' : 'getImageThumbnail',
        subBuilder: GetImageThumbnailResponse.$_createMessage)
    ..aOM<FetchBlobResponse>(27, _omitFieldNames ? '' : 'fetchBlob',
        subBuilder: FetchBlobResponse.$_createMessage)
    ..aOM<UploadBlobChunkResponse>(28, _omitFieldNames ? '' : 'uploadBlobChunk',
        subBuilder: UploadBlobChunkResponse.$_createMessage)
    ..aOM<GetControlCatalogResponse>(
        29, _omitFieldNames ? '' : 'getControlCatalog',
        subBuilder: GetControlCatalogResponse.$_createMessage)
    ..aOM<UpdateSessionConfigResponse>(
        30, _omitFieldNames ? '' : 'updateSessionConfig',
        subBuilder: UpdateSessionConfigResponse.$_createMessage)
    ..aOM<ExecuteSlashCommandResponse>(
        31, _omitFieldNames ? '' : 'executeSlashCommand',
        subBuilder: ExecuteSlashCommandResponse.$_createMessage)
    ..aOM<GetSubagentGraphResponse>(
        32, _omitFieldNames ? '' : 'getSubagentGraph',
        subBuilder: GetSubagentGraphResponse.$_createMessage)
    ..aOM<ListAutomationsResponse>(33, _omitFieldNames ? '' : 'listAutomations',
        subBuilder: ListAutomationsResponse.$_createMessage)
    ..aOM<TriggerAutomationResponse>(
        34, _omitFieldNames ? '' : 'triggerAutomation',
        subBuilder: TriggerAutomationResponse.$_createMessage)
    ..aOM<GetUsageStatsResponse>(35, _omitFieldNames ? '' : 'getUsageStats',
        subBuilder: GetUsageStatsResponse.$_createMessage)
    ..aOM<InvokeExtensionResponse>(36, _omitFieldNames ? '' : 'invokeExtension',
        subBuilder: InvokeExtensionResponse.$_createMessage)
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
  UpdateSessionResponse get updateSession => $_getN(5);
  @$pb.TagNumber(12)
  set updateSession(UpdateSessionResponse value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasUpdateSession() => $_has(5);
  @$pb.TagNumber(12)
  void clearUpdateSession() => $_clearField(12);
  @$pb.TagNumber(12)
  UpdateSessionResponse ensureUpdateSession() => $_ensure(5);

  @$pb.TagNumber(13)
  DeleteSessionResponse get deleteSession => $_getN(6);
  @$pb.TagNumber(13)
  set deleteSession(DeleteSessionResponse value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasDeleteSession() => $_has(6);
  @$pb.TagNumber(13)
  void clearDeleteSession() => $_clearField(13);
  @$pb.TagNumber(13)
  DeleteSessionResponse ensureDeleteSession() => $_ensure(6);

  @$pb.TagNumber(14)
  AttachSessionResponse get attachSession => $_getN(7);
  @$pb.TagNumber(14)
  set attachSession(AttachSessionResponse value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasAttachSession() => $_has(7);
  @$pb.TagNumber(14)
  void clearAttachSession() => $_clearField(14);
  @$pb.TagNumber(14)
  AttachSessionResponse ensureAttachSession() => $_ensure(7);

  @$pb.TagNumber(15)
  DetachSessionResponse get detachSession => $_getN(8);
  @$pb.TagNumber(15)
  set detachSession(DetachSessionResponse value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasDetachSession() => $_has(8);
  @$pb.TagNumber(15)
  void clearDetachSession() => $_clearField(15);
  @$pb.TagNumber(15)
  DetachSessionResponse ensureDetachSession() => $_ensure(8);

  @$pb.TagNumber(16)
  FetchHistoryPageResponse get fetchHistoryPage => $_getN(9);
  @$pb.TagNumber(16)
  set fetchHistoryPage(FetchHistoryPageResponse value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasFetchHistoryPage() => $_has(9);
  @$pb.TagNumber(16)
  void clearFetchHistoryPage() => $_clearField(16);
  @$pb.TagNumber(16)
  FetchHistoryPageResponse ensureFetchHistoryPage() => $_ensure(9);

  @$pb.TagNumber(17)
  SendTurnResponse get sendTurn => $_getN(10);
  @$pb.TagNumber(17)
  set sendTurn(SendTurnResponse value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasSendTurn() => $_has(10);
  @$pb.TagNumber(17)
  void clearSendTurn() => $_clearField(17);
  @$pb.TagNumber(17)
  SendTurnResponse ensureSendTurn() => $_ensure(10);

  @$pb.TagNumber(18)
  CancelTurnResponse get cancelTurn => $_getN(11);
  @$pb.TagNumber(18)
  set cancelTurn(CancelTurnResponse value) => $_setField(18, value);
  @$pb.TagNumber(18)
  $core.bool hasCancelTurn() => $_has(11);
  @$pb.TagNumber(18)
  void clearCancelTurn() => $_clearField(18);
  @$pb.TagNumber(18)
  CancelTurnResponse ensureCancelTurn() => $_ensure(11);

  @$pb.TagNumber(19)
  ListQueuedTurnsResponse get listQueuedTurns => $_getN(12);
  @$pb.TagNumber(19)
  set listQueuedTurns(ListQueuedTurnsResponse value) => $_setField(19, value);
  @$pb.TagNumber(19)
  $core.bool hasListQueuedTurns() => $_has(12);
  @$pb.TagNumber(19)
  void clearListQueuedTurns() => $_clearField(19);
  @$pb.TagNumber(19)
  ListQueuedTurnsResponse ensureListQueuedTurns() => $_ensure(12);

  @$pb.TagNumber(20)
  EnqueueTurnResponse get enqueueTurn => $_getN(13);
  @$pb.TagNumber(20)
  set enqueueTurn(EnqueueTurnResponse value) => $_setField(20, value);
  @$pb.TagNumber(20)
  $core.bool hasEnqueueTurn() => $_has(13);
  @$pb.TagNumber(20)
  void clearEnqueueTurn() => $_clearField(20);
  @$pb.TagNumber(20)
  EnqueueTurnResponse ensureEnqueueTurn() => $_ensure(13);

  @$pb.TagNumber(21)
  RemoveQueuedTurnResponse get removeQueuedTurn => $_getN(14);
  @$pb.TagNumber(21)
  set removeQueuedTurn(RemoveQueuedTurnResponse value) => $_setField(21, value);
  @$pb.TagNumber(21)
  $core.bool hasRemoveQueuedTurn() => $_has(14);
  @$pb.TagNumber(21)
  void clearRemoveQueuedTurn() => $_clearField(21);
  @$pb.TagNumber(21)
  RemoveQueuedTurnResponse ensureRemoveQueuedTurn() => $_ensure(14);

  @$pb.TagNumber(22)
  FlushQueueNowResponse get flushQueueNow => $_getN(15);
  @$pb.TagNumber(22)
  set flushQueueNow(FlushQueueNowResponse value) => $_setField(22, value);
  @$pb.TagNumber(22)
  $core.bool hasFlushQueueNow() => $_has(15);
  @$pb.TagNumber(22)
  void clearFlushQueueNow() => $_clearField(22);
  @$pb.TagNumber(22)
  FlushQueueNowResponse ensureFlushQueueNow() => $_ensure(15);

  @$pb.TagNumber(23)
  ResumeQueueResponse get resumeQueue => $_getN(16);
  @$pb.TagNumber(23)
  set resumeQueue(ResumeQueueResponse value) => $_setField(23, value);
  @$pb.TagNumber(23)
  $core.bool hasResumeQueue() => $_has(16);
  @$pb.TagNumber(23)
  void clearResumeQueue() => $_clearField(23);
  @$pb.TagNumber(23)
  ResumeQueueResponse ensureResumeQueue() => $_ensure(16);

  @$pb.TagNumber(24)
  DecideApprovalResponse get decideApproval => $_getN(17);
  @$pb.TagNumber(24)
  set decideApproval(DecideApprovalResponse value) => $_setField(24, value);
  @$pb.TagNumber(24)
  $core.bool hasDecideApproval() => $_has(17);
  @$pb.TagNumber(24)
  void clearDecideApproval() => $_clearField(24);
  @$pb.TagNumber(24)
  DecideApprovalResponse ensureDecideApproval() => $_ensure(17);

  @$pb.TagNumber(25)
  PrepareFileAccessResponse get prepareFileAccess => $_getN(18);
  @$pb.TagNumber(25)
  set prepareFileAccess(PrepareFileAccessResponse value) =>
      $_setField(25, value);
  @$pb.TagNumber(25)
  $core.bool hasPrepareFileAccess() => $_has(18);
  @$pb.TagNumber(25)
  void clearPrepareFileAccess() => $_clearField(25);
  @$pb.TagNumber(25)
  PrepareFileAccessResponse ensurePrepareFileAccess() => $_ensure(18);

  @$pb.TagNumber(26)
  GetImageThumbnailResponse get getImageThumbnail => $_getN(19);
  @$pb.TagNumber(26)
  set getImageThumbnail(GetImageThumbnailResponse value) =>
      $_setField(26, value);
  @$pb.TagNumber(26)
  $core.bool hasGetImageThumbnail() => $_has(19);
  @$pb.TagNumber(26)
  void clearGetImageThumbnail() => $_clearField(26);
  @$pb.TagNumber(26)
  GetImageThumbnailResponse ensureGetImageThumbnail() => $_ensure(19);

  @$pb.TagNumber(27)
  FetchBlobResponse get fetchBlob => $_getN(20);
  @$pb.TagNumber(27)
  set fetchBlob(FetchBlobResponse value) => $_setField(27, value);
  @$pb.TagNumber(27)
  $core.bool hasFetchBlob() => $_has(20);
  @$pb.TagNumber(27)
  void clearFetchBlob() => $_clearField(27);
  @$pb.TagNumber(27)
  FetchBlobResponse ensureFetchBlob() => $_ensure(20);

  @$pb.TagNumber(28)
  UploadBlobChunkResponse get uploadBlobChunk => $_getN(21);
  @$pb.TagNumber(28)
  set uploadBlobChunk(UploadBlobChunkResponse value) => $_setField(28, value);
  @$pb.TagNumber(28)
  $core.bool hasUploadBlobChunk() => $_has(21);
  @$pb.TagNumber(28)
  void clearUploadBlobChunk() => $_clearField(28);
  @$pb.TagNumber(28)
  UploadBlobChunkResponse ensureUploadBlobChunk() => $_ensure(21);

  @$pb.TagNumber(29)
  GetControlCatalogResponse get getControlCatalog => $_getN(22);
  @$pb.TagNumber(29)
  set getControlCatalog(GetControlCatalogResponse value) =>
      $_setField(29, value);
  @$pb.TagNumber(29)
  $core.bool hasGetControlCatalog() => $_has(22);
  @$pb.TagNumber(29)
  void clearGetControlCatalog() => $_clearField(29);
  @$pb.TagNumber(29)
  GetControlCatalogResponse ensureGetControlCatalog() => $_ensure(22);

  @$pb.TagNumber(30)
  UpdateSessionConfigResponse get updateSessionConfig => $_getN(23);
  @$pb.TagNumber(30)
  set updateSessionConfig(UpdateSessionConfigResponse value) =>
      $_setField(30, value);
  @$pb.TagNumber(30)
  $core.bool hasUpdateSessionConfig() => $_has(23);
  @$pb.TagNumber(30)
  void clearUpdateSessionConfig() => $_clearField(30);
  @$pb.TagNumber(30)
  UpdateSessionConfigResponse ensureUpdateSessionConfig() => $_ensure(23);

  @$pb.TagNumber(31)
  ExecuteSlashCommandResponse get executeSlashCommand => $_getN(24);
  @$pb.TagNumber(31)
  set executeSlashCommand(ExecuteSlashCommandResponse value) =>
      $_setField(31, value);
  @$pb.TagNumber(31)
  $core.bool hasExecuteSlashCommand() => $_has(24);
  @$pb.TagNumber(31)
  void clearExecuteSlashCommand() => $_clearField(31);
  @$pb.TagNumber(31)
  ExecuteSlashCommandResponse ensureExecuteSlashCommand() => $_ensure(24);

  @$pb.TagNumber(32)
  GetSubagentGraphResponse get getSubagentGraph => $_getN(25);
  @$pb.TagNumber(32)
  set getSubagentGraph(GetSubagentGraphResponse value) => $_setField(32, value);
  @$pb.TagNumber(32)
  $core.bool hasGetSubagentGraph() => $_has(25);
  @$pb.TagNumber(32)
  void clearGetSubagentGraph() => $_clearField(32);
  @$pb.TagNumber(32)
  GetSubagentGraphResponse ensureGetSubagentGraph() => $_ensure(25);

  @$pb.TagNumber(33)
  ListAutomationsResponse get listAutomations => $_getN(26);
  @$pb.TagNumber(33)
  set listAutomations(ListAutomationsResponse value) => $_setField(33, value);
  @$pb.TagNumber(33)
  $core.bool hasListAutomations() => $_has(26);
  @$pb.TagNumber(33)
  void clearListAutomations() => $_clearField(33);
  @$pb.TagNumber(33)
  ListAutomationsResponse ensureListAutomations() => $_ensure(26);

  @$pb.TagNumber(34)
  TriggerAutomationResponse get triggerAutomation => $_getN(27);
  @$pb.TagNumber(34)
  set triggerAutomation(TriggerAutomationResponse value) =>
      $_setField(34, value);
  @$pb.TagNumber(34)
  $core.bool hasTriggerAutomation() => $_has(27);
  @$pb.TagNumber(34)
  void clearTriggerAutomation() => $_clearField(34);
  @$pb.TagNumber(34)
  TriggerAutomationResponse ensureTriggerAutomation() => $_ensure(27);

  @$pb.TagNumber(35)
  GetUsageStatsResponse get getUsageStats => $_getN(28);
  @$pb.TagNumber(35)
  set getUsageStats(GetUsageStatsResponse value) => $_setField(35, value);
  @$pb.TagNumber(35)
  $core.bool hasGetUsageStats() => $_has(28);
  @$pb.TagNumber(35)
  void clearGetUsageStats() => $_clearField(35);
  @$pb.TagNumber(35)
  GetUsageStatsResponse ensureGetUsageStats() => $_ensure(28);

  @$pb.TagNumber(36)
  InvokeExtensionResponse get invokeExtension => $_getN(29);
  @$pb.TagNumber(36)
  set invokeExtension(InvokeExtensionResponse value) => $_setField(36, value);
  @$pb.TagNumber(36)
  $core.bool hasInvokeExtension() => $_has(29);
  @$pb.TagNumber(36)
  void clearInvokeExtension() => $_clearField(36);
  @$pb.TagNumber(36)
  InvokeExtensionResponse ensureInvokeExtension() => $_ensure(29);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
