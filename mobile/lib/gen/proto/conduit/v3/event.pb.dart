// This is a generated file - do not edit.
//
// Generated from conduit/v3/event.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;

import 'account.pb.dart' as $3;
import 'approval.pb.dart' as $2;
import 'control.pb.dart' as $0;
import 'event.pbenum.dart';
import 'session.pb.dart' as $1;

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'event.pbenum.dart';

/// AttachmentRef is a first-class, structured attachment reference carried natively by
/// Timeline Items, QueueItems, and SessionDrafts (never injected as magic text).
class AttachmentRef extends $pb.GeneratedMessage {
  factory AttachmentRef({
    $core.String? blobId,
    $core.String? filename,
    $core.String? mimeType,
    $fixnum.Int64? sizeBytes,
    $core.String? sha256Hex,
    $core.String? filePath,
    $core.bool? isImage,
  }) {
    final result = AttachmentRef._();
    if (blobId != null) result.blobId = blobId;
    if (filename != null) result.filename = filename;
    if (mimeType != null) result.mimeType = mimeType;
    if (sizeBytes != null) result.sizeBytes = sizeBytes;
    if (sha256Hex != null) result.sha256Hex = sha256Hex;
    if (filePath != null) result.filePath = filePath;
    if (isImage != null) result.isImage = isImage;
    return result;
  }

  AttachmentRef._();

  factory AttachmentRef.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AttachmentRef()..mergeFromBuffer(data, registry);
  factory AttachmentRef.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AttachmentRef()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AttachmentRef',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AttachmentRef.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'blobId')
    ..aOS(2, _omitFieldNames ? '' : 'filename')
    ..aOS(3, _omitFieldNames ? '' : 'mimeType')
    ..aInt64(4, _omitFieldNames ? '' : 'sizeBytes')
    ..aOS(5, _omitFieldNames ? '' : 'sha256Hex')
    ..aOS(6, _omitFieldNames ? '' : 'filePath')
    ..aOB(7, _omitFieldNames ? '' : 'isImage')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AttachmentRef clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AttachmentRef copyWith(void Function(AttachmentRef) updates) =>
      super.copyWith((message) => updates(message as AttachmentRef))
          as AttachmentRef;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AttachmentRef() / AttachmentRef.new instead')
  static AttachmentRef create() => AttachmentRef._();
  static $pb.GeneratedMessage $_createMessage() => AttachmentRef._();
  @$core.override
  AttachmentRef createEmptyInstance() => AttachmentRef._();
  @$core.pragma('dart2js:noInline')
  static AttachmentRef getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<AttachmentRef>(
          AttachmentRef.$_createMessage);
  static AttachmentRef? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get blobId => $_getSZ(0);
  @$pb.TagNumber(1)
  set blobId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasBlobId() => $_has(0);
  @$pb.TagNumber(1)
  void clearBlobId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get filename => $_getSZ(1);
  @$pb.TagNumber(2)
  set filename($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasFilename() => $_has(1);
  @$pb.TagNumber(2)
  void clearFilename() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get mimeType => $_getSZ(2);
  @$pb.TagNumber(3)
  set mimeType($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasMimeType() => $_has(2);
  @$pb.TagNumber(3)
  void clearMimeType() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get sizeBytes => $_getI64(3);
  @$pb.TagNumber(4)
  set sizeBytes($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasSizeBytes() => $_has(3);
  @$pb.TagNumber(4)
  void clearSizeBytes() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get sha256Hex => $_getSZ(4);
  @$pb.TagNumber(5)
  set sha256Hex($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasSha256Hex() => $_has(4);
  @$pb.TagNumber(5)
  void clearSha256Hex() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get filePath => $_getSZ(5);
  @$pb.TagNumber(6)
  set filePath($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasFilePath() => $_has(5);
  @$pb.TagNumber(6)
  void clearFilePath() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.bool get isImage => $_getBF(6);
  @$pb.TagNumber(7)
  set isImage($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasIsImage() => $_has(6);
  @$pb.TagNumber(7)
  void clearIsImage() => $_clearField(7);
}

/// QueueItem represents one persisted message waiting in a session's gateway message queue.
class QueueItem extends $pb.GeneratedMessage {
  factory QueueItem({
    $core.String? itemId,
    $core.String? sessionId,
    $fixnum.Int64? position,
    $core.String? text,
    $core.Iterable<AttachmentRef>? attachments,
    QueueConfigMode? configMode,
    $0.SessionConfig? configSnapshot,
    $core.String? pinnedAccountId,
    QueueItemState? state,
    $core.String? turnId,
    $core.String? createdByDevice,
    $fixnum.Int64? createdAtMs,
    $fixnum.Int64? updatedAtMs,
    $core.bool? flushOnIdle,
  }) {
    final result = QueueItem._();
    if (itemId != null) result.itemId = itemId;
    if (sessionId != null) result.sessionId = sessionId;
    if (position != null) result.position = position;
    if (text != null) result.text = text;
    if (attachments != null) result.attachments.addAll(attachments);
    if (configMode != null) result.configMode = configMode;
    if (configSnapshot != null) result.configSnapshot = configSnapshot;
    if (pinnedAccountId != null) result.pinnedAccountId = pinnedAccountId;
    if (state != null) result.state = state;
    if (turnId != null) result.turnId = turnId;
    if (createdByDevice != null) result.createdByDevice = createdByDevice;
    if (createdAtMs != null) result.createdAtMs = createdAtMs;
    if (updatedAtMs != null) result.updatedAtMs = updatedAtMs;
    if (flushOnIdle != null) result.flushOnIdle = flushOnIdle;
    return result;
  }

  QueueItem._();

  factory QueueItem.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      QueueItem()..mergeFromBuffer(data, registry);
  factory QueueItem.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      QueueItem()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'QueueItem',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: QueueItem.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'itemId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aInt64(3, _omitFieldNames ? '' : 'position')
    ..aOS(4, _omitFieldNames ? '' : 'text')
    ..pPM<AttachmentRef>(5, _omitFieldNames ? '' : 'attachments',
        subBuilder: AttachmentRef.$_createMessage)
    ..aE<QueueConfigMode>(6, _omitFieldNames ? '' : 'configMode',
        enumValues: QueueConfigMode.values)
    ..aOM<$0.SessionConfig>(7, _omitFieldNames ? '' : 'configSnapshot',
        subBuilder: $0.SessionConfig.$_createMessage)
    ..aOS(8, _omitFieldNames ? '' : 'pinnedAccountId')
    ..aE<QueueItemState>(9, _omitFieldNames ? '' : 'state',
        enumValues: QueueItemState.values)
    ..aOS(10, _omitFieldNames ? '' : 'turnId')
    ..aOS(11, _omitFieldNames ? '' : 'createdByDevice')
    ..aInt64(12, _omitFieldNames ? '' : 'createdAtMs')
    ..aInt64(13, _omitFieldNames ? '' : 'updatedAtMs')
    ..aOB(14, _omitFieldNames ? '' : 'flushOnIdle')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  QueueItem clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  QueueItem copyWith(void Function(QueueItem) updates) =>
      super.copyWith((message) => updates(message as QueueItem)) as QueueItem;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use QueueItem() / QueueItem.new instead')
  static QueueItem create() => QueueItem._();
  static $pb.GeneratedMessage $_createMessage() => QueueItem._();
  @$core.override
  QueueItem createEmptyInstance() => QueueItem._();
  @$core.pragma('dart2js:noInline')
  static QueueItem getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<QueueItem>(QueueItem.$_createMessage);
  static QueueItem? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get itemId => $_getSZ(0);
  @$pb.TagNumber(1)
  set itemId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasItemId() => $_has(0);
  @$pb.TagNumber(1)
  void clearItemId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionId() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get position => $_getI64(2);
  @$pb.TagNumber(3)
  set position($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPosition() => $_has(2);
  @$pb.TagNumber(3)
  void clearPosition() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get text => $_getSZ(3);
  @$pb.TagNumber(4)
  set text($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasText() => $_has(3);
  @$pb.TagNumber(4)
  void clearText() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<AttachmentRef> get attachments => $_getList(4);

  @$pb.TagNumber(6)
  QueueConfigMode get configMode => $_getN(5);
  @$pb.TagNumber(6)
  set configMode(QueueConfigMode value) => $_setField(6, value);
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

  @$pb.TagNumber(9)
  QueueItemState get state => $_getN(8);
  @$pb.TagNumber(9)
  set state(QueueItemState value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasState() => $_has(8);
  @$pb.TagNumber(9)
  void clearState() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get turnId => $_getSZ(9);
  @$pb.TagNumber(10)
  set turnId($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasTurnId() => $_has(9);
  @$pb.TagNumber(10)
  void clearTurnId() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.String get createdByDevice => $_getSZ(10);
  @$pb.TagNumber(11)
  set createdByDevice($core.String value) => $_setString(10, value);
  @$pb.TagNumber(11)
  $core.bool hasCreatedByDevice() => $_has(10);
  @$pb.TagNumber(11)
  void clearCreatedByDevice() => $_clearField(11);

  @$pb.TagNumber(12)
  $fixnum.Int64 get createdAtMs => $_getI64(11);
  @$pb.TagNumber(12)
  set createdAtMs($fixnum.Int64 value) => $_setInt64(11, value);
  @$pb.TagNumber(12)
  $core.bool hasCreatedAtMs() => $_has(11);
  @$pb.TagNumber(12)
  void clearCreatedAtMs() => $_clearField(12);

  @$pb.TagNumber(13)
  $fixnum.Int64 get updatedAtMs => $_getI64(12);
  @$pb.TagNumber(13)
  set updatedAtMs($fixnum.Int64 value) => $_setInt64(12, value);
  @$pb.TagNumber(13)
  $core.bool hasUpdatedAtMs() => $_has(12);
  @$pb.TagNumber(13)
  void clearUpdatedAtMs() => $_clearField(13);

  /// Durable marker for atomic Cancel-Then-Dispatch: dispatches immediately upon foreground cancellation/completion.
  @$pb.TagNumber(14)
  $core.bool get flushOnIdle => $_getBF(13);
  @$pb.TagNumber(14)
  set flushOnIdle($core.bool value) => $_setBool(13, value);
  @$pb.TagNumber(14)
  $core.bool hasFlushOnIdle() => $_has(13);
  @$pb.TagNumber(14)
  void clearFlushOnIdle() => $_clearField(14);
}

/// QueueState is the authoritative, monotonically versioned snapshot of a session's message queue.
class QueueState extends $pb.GeneratedMessage {
  factory QueueState({
    $core.String? sessionId,
    $core.Iterable<QueueItem>? items,
    $core.bool? paused,
    $core.String? pausedReason,
    $fixnum.Int64? version,
  }) {
    final result = QueueState._();
    if (sessionId != null) result.sessionId = sessionId;
    if (items != null) result.items.addAll(items);
    if (paused != null) result.paused = paused;
    if (pausedReason != null) result.pausedReason = pausedReason;
    if (version != null) result.version = version;
    return result;
  }

  QueueState._();

  factory QueueState.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      QueueState()..mergeFromBuffer(data, registry);
  factory QueueState.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      QueueState()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'QueueState',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: QueueState.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..pPM<QueueItem>(2, _omitFieldNames ? '' : 'items',
        subBuilder: QueueItem.$_createMessage)
    ..aOB(3, _omitFieldNames ? '' : 'paused')
    ..aOS(4, _omitFieldNames ? '' : 'pausedReason')
    ..a<$fixnum.Int64>(5, _omitFieldNames ? '' : 'version', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  QueueState clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  QueueState copyWith(void Function(QueueState) updates) =>
      super.copyWith((message) => updates(message as QueueState)) as QueueState;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use QueueState() / QueueState.new instead')
  static QueueState create() => QueueState._();
  static $pb.GeneratedMessage $_createMessage() => QueueState._();
  @$core.override
  QueueState createEmptyInstance() => QueueState._();
  @$core.pragma('dart2js:noInline')
  static QueueState getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<QueueState>(QueueState.$_createMessage);
  static QueueState? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $pb.PbList<QueueItem> get items => $_getList(1);

  @$pb.TagNumber(3)
  $core.bool get paused => $_getBF(2);
  @$pb.TagNumber(3)
  set paused($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPaused() => $_has(2);
  @$pb.TagNumber(3)
  void clearPaused() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get pausedReason => $_getSZ(3);
  @$pb.TagNumber(4)
  set pausedReason($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasPausedReason() => $_has(3);
  @$pb.TagNumber(4)
  void clearPausedReason() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get version => $_getI64(4);
  @$pb.TagNumber(5)
  set version($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasVersion() => $_has(4);
  @$pb.TagNumber(5)
  void clearVersion() => $_clearField(5);
}

/// SessionDraft holds the gateway-persisted cross-device composer draft (text + uploaded attachments).
/// Sticky model/settings live on SessionDetail.config rather than SessionDraft.
class SessionDraft extends $pb.GeneratedMessage {
  factory SessionDraft({
    $core.String? sessionId,
    $core.String? text,
    $core.Iterable<AttachmentRef>? attachments,
    $fixnum.Int64? rev,
    $core.String? updatedByDevice,
    $fixnum.Int64? updatedAtMs,
  }) {
    final result = SessionDraft._();
    if (sessionId != null) result.sessionId = sessionId;
    if (text != null) result.text = text;
    if (attachments != null) result.attachments.addAll(attachments);
    if (rev != null) result.rev = rev;
    if (updatedByDevice != null) result.updatedByDevice = updatedByDevice;
    if (updatedAtMs != null) result.updatedAtMs = updatedAtMs;
    return result;
  }

  SessionDraft._();

  factory SessionDraft.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionDraft()..mergeFromBuffer(data, registry);
  factory SessionDraft.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionDraft()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SessionDraft',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SessionDraft.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'text')
    ..pPM<AttachmentRef>(3, _omitFieldNames ? '' : 'attachments',
        subBuilder: AttachmentRef.$_createMessage)
    ..a<$fixnum.Int64>(4, _omitFieldNames ? '' : 'rev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOS(5, _omitFieldNames ? '' : 'updatedByDevice')
    ..aInt64(6, _omitFieldNames ? '' : 'updatedAtMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionDraft clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionDraft copyWith(void Function(SessionDraft) updates) =>
      super.copyWith((message) => updates(message as SessionDraft))
          as SessionDraft;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SessionDraft() / SessionDraft.new instead')
  static SessionDraft create() => SessionDraft._();
  static $pb.GeneratedMessage $_createMessage() => SessionDraft._();
  @$core.override
  SessionDraft createEmptyInstance() => SessionDraft._();
  @$core.pragma('dart2js:noInline')
  static SessionDraft getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SessionDraft>(
          SessionDraft.$_createMessage);
  static SessionDraft? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get text => $_getSZ(1);
  @$pb.TagNumber(2)
  set text($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasText() => $_has(1);
  @$pb.TagNumber(2)
  void clearText() => $_clearField(2);

  @$pb.TagNumber(3)
  $pb.PbList<AttachmentRef> get attachments => $_getList(2);

  @$pb.TagNumber(4)
  $fixnum.Int64 get rev => $_getI64(3);
  @$pb.TagNumber(4)
  set rev($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRev() => $_has(3);
  @$pb.TagNumber(4)
  void clearRev() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get updatedByDevice => $_getSZ(4);
  @$pb.TagNumber(5)
  set updatedByDevice($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasUpdatedByDevice() => $_has(4);
  @$pb.TagNumber(5)
  void clearUpdatedByDevice() => $_clearField(5);

  @$pb.TagNumber(6)
  $fixnum.Int64 get updatedAtMs => $_getI64(5);
  @$pb.TagNumber(6)
  set updatedAtMs($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasUpdatedAtMs() => $_has(5);
  @$pb.TagNumber(6)
  void clearUpdatedAtMs() => $_clearField(6);
}

/// StepRetryInfo captures kernel-converged transient retry attempts on a step/item
/// so auto-recovered API errors fold cleanly instead of splitting step groups with red banners.
class StepRetryInfo extends $pb.GeneratedMessage {
  factory StepRetryInfo({
    $core.int? retryingAttempt,
    $core.int? maxAttempts,
    $core.int? recoveredAttempts,
    $core.String? lastError,
    $core.bool? isRetrying,
  }) {
    final result = StepRetryInfo._();
    if (retryingAttempt != null) result.retryingAttempt = retryingAttempt;
    if (maxAttempts != null) result.maxAttempts = maxAttempts;
    if (recoveredAttempts != null) result.recoveredAttempts = recoveredAttempts;
    if (lastError != null) result.lastError = lastError;
    if (isRetrying != null) result.isRetrying = isRetrying;
    return result;
  }

  StepRetryInfo._();

  factory StepRetryInfo.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StepRetryInfo()..mergeFromBuffer(data, registry);
  factory StepRetryInfo.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StepRetryInfo()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StepRetryInfo',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: StepRetryInfo.$_createMessage)
    ..aI(1, _omitFieldNames ? '' : 'retryingAttempt')
    ..aI(2, _omitFieldNames ? '' : 'maxAttempts')
    ..aI(3, _omitFieldNames ? '' : 'recoveredAttempts')
    ..aOS(4, _omitFieldNames ? '' : 'lastError')
    ..aOB(5, _omitFieldNames ? '' : 'isRetrying')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StepRetryInfo clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StepRetryInfo copyWith(void Function(StepRetryInfo) updates) =>
      super.copyWith((message) => updates(message as StepRetryInfo))
          as StepRetryInfo;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use StepRetryInfo() / StepRetryInfo.new instead')
  static StepRetryInfo create() => StepRetryInfo._();
  static $pb.GeneratedMessage $_createMessage() => StepRetryInfo._();
  @$core.override
  StepRetryInfo createEmptyInstance() => StepRetryInfo._();
  @$core.pragma('dart2js:noInline')
  static StepRetryInfo getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<StepRetryInfo>(
          StepRetryInfo.$_createMessage);
  static StepRetryInfo? _defaultInstance;

  @$pb.TagNumber(1)
  $core.int get retryingAttempt => $_getIZ(0);
  @$pb.TagNumber(1)
  set retryingAttempt($core.int value) => $_setSignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRetryingAttempt() => $_has(0);
  @$pb.TagNumber(1)
  void clearRetryingAttempt() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.int get maxAttempts => $_getIZ(1);
  @$pb.TagNumber(2)
  set maxAttempts($core.int value) => $_setSignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasMaxAttempts() => $_has(1);
  @$pb.TagNumber(2)
  void clearMaxAttempts() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get recoveredAttempts => $_getIZ(2);
  @$pb.TagNumber(3)
  set recoveredAttempts($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRecoveredAttempts() => $_has(2);
  @$pb.TagNumber(3)
  void clearRecoveredAttempts() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get lastError => $_getSZ(3);
  @$pb.TagNumber(4)
  set lastError($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasLastError() => $_has(3);
  @$pb.TagNumber(4)
  void clearLastError() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get isRetrying => $_getBF(4);
  @$pb.TagNumber(5)
  set isRetrying($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasIsRetrying() => $_has(4);
  @$pb.TagNumber(5)
  void clearIsRetrying() => $_clearField(5);
}

/// AccountSwitchedInfo renders a clear timeline divider whenever a session switches accounts
/// while keeping the user-facing conduit session_id continuous.
class AccountSwitchedInfo extends $pb.GeneratedMessage {
  factory AccountSwitchedInfo({
    $core.String? fromAccountId,
    $core.String? fromLabel,
    $core.String? toAccountId,
    $core.String? toLabel,
    $3.AccountSwitchMode? mode,
    $core.bool? portAttempted,
    $core.String? portResult,
    $core.String? handoffSummary,
  }) {
    final result = AccountSwitchedInfo._();
    if (fromAccountId != null) result.fromAccountId = fromAccountId;
    if (fromLabel != null) result.fromLabel = fromLabel;
    if (toAccountId != null) result.toAccountId = toAccountId;
    if (toLabel != null) result.toLabel = toLabel;
    if (mode != null) result.mode = mode;
    if (portAttempted != null) result.portAttempted = portAttempted;
    if (portResult != null) result.portResult = portResult;
    if (handoffSummary != null) result.handoffSummary = handoffSummary;
    return result;
  }

  AccountSwitchedInfo._();

  factory AccountSwitchedInfo.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AccountSwitchedInfo()..mergeFromBuffer(data, registry);
  factory AccountSwitchedInfo.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AccountSwitchedInfo()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AccountSwitchedInfo',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AccountSwitchedInfo.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'fromAccountId')
    ..aOS(2, _omitFieldNames ? '' : 'fromLabel')
    ..aOS(3, _omitFieldNames ? '' : 'toAccountId')
    ..aOS(4, _omitFieldNames ? '' : 'toLabel')
    ..aE<$3.AccountSwitchMode>(5, _omitFieldNames ? '' : 'mode',
        enumValues: $3.AccountSwitchMode.values)
    ..aOB(6, _omitFieldNames ? '' : 'portAttempted')
    ..aOS(7, _omitFieldNames ? '' : 'portResult')
    ..aOS(8, _omitFieldNames ? '' : 'handoffSummary')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AccountSwitchedInfo clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AccountSwitchedInfo copyWith(void Function(AccountSwitchedInfo) updates) =>
      super.copyWith((message) => updates(message as AccountSwitchedInfo))
          as AccountSwitchedInfo;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use AccountSwitchedInfo() / AccountSwitchedInfo.new instead')
  static AccountSwitchedInfo create() => AccountSwitchedInfo._();
  static $pb.GeneratedMessage $_createMessage() => AccountSwitchedInfo._();
  @$core.override
  AccountSwitchedInfo createEmptyInstance() => AccountSwitchedInfo._();
  @$core.pragma('dart2js:noInline')
  static AccountSwitchedInfo getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AccountSwitchedInfo>(
          AccountSwitchedInfo.$_createMessage);
  static AccountSwitchedInfo? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get fromAccountId => $_getSZ(0);
  @$pb.TagNumber(1)
  set fromAccountId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasFromAccountId() => $_has(0);
  @$pb.TagNumber(1)
  void clearFromAccountId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get fromLabel => $_getSZ(1);
  @$pb.TagNumber(2)
  set fromLabel($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasFromLabel() => $_has(1);
  @$pb.TagNumber(2)
  void clearFromLabel() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get toAccountId => $_getSZ(2);
  @$pb.TagNumber(3)
  set toAccountId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasToAccountId() => $_has(2);
  @$pb.TagNumber(3)
  void clearToAccountId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get toLabel => $_getSZ(3);
  @$pb.TagNumber(4)
  set toLabel($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasToLabel() => $_has(3);
  @$pb.TagNumber(4)
  void clearToLabel() => $_clearField(4);

  @$pb.TagNumber(5)
  $3.AccountSwitchMode get mode => $_getN(4);
  @$pb.TagNumber(5)
  set mode($3.AccountSwitchMode value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasMode() => $_has(4);
  @$pb.TagNumber(5)
  void clearMode() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get portAttempted => $_getBF(5);
  @$pb.TagNumber(6)
  set portAttempted($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasPortAttempted() => $_has(5);
  @$pb.TagNumber(6)
  void clearPortAttempted() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get portResult => $_getSZ(6);
  @$pb.TagNumber(7)
  set portResult($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasPortResult() => $_has(6);
  @$pb.TagNumber(7)
  void clearPortResult() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get handoffSummary => $_getSZ(7);
  @$pb.TagNumber(8)
  set handoffSummary($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasHandoffSummary() => $_has(7);
  @$pb.TagNumber(8)
  void clearHandoffSummary() => $_clearField(8);
}

/// ToolCallData holds structured tool invocation metadata and bounded result previews.
class ToolCallData extends $pb.GeneratedMessage {
  factory ToolCallData({
    $core.String? toolCallId,
    $core.String? toolName,
    $core.String? argsJson,
    $core.String? resultPreview,
    $core.String? resultBlobId,
    $core.bool? truncated,
    $core.String? errorMessage,
    $fixnum.Int64? durationMs,
  }) {
    final result = ToolCallData._();
    if (toolCallId != null) result.toolCallId = toolCallId;
    if (toolName != null) result.toolName = toolName;
    if (argsJson != null) result.argsJson = argsJson;
    if (resultPreview != null) result.resultPreview = resultPreview;
    if (resultBlobId != null) result.resultBlobId = resultBlobId;
    if (truncated != null) result.truncated = truncated;
    if (errorMessage != null) result.errorMessage = errorMessage;
    if (durationMs != null) result.durationMs = durationMs;
    return result;
  }

  ToolCallData._();

  factory ToolCallData.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ToolCallData()..mergeFromBuffer(data, registry);
  factory ToolCallData.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ToolCallData()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ToolCallData',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ToolCallData.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'toolCallId')
    ..aOS(2, _omitFieldNames ? '' : 'toolName')
    ..aOS(3, _omitFieldNames ? '' : 'argsJson')
    ..aOS(4, _omitFieldNames ? '' : 'resultPreview')
    ..aOS(5, _omitFieldNames ? '' : 'resultBlobId')
    ..aOB(6, _omitFieldNames ? '' : 'truncated')
    ..aOS(7, _omitFieldNames ? '' : 'errorMessage')
    ..aInt64(8, _omitFieldNames ? '' : 'durationMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ToolCallData clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ToolCallData copyWith(void Function(ToolCallData) updates) =>
      super.copyWith((message) => updates(message as ToolCallData))
          as ToolCallData;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ToolCallData() / ToolCallData.new instead')
  static ToolCallData create() => ToolCallData._();
  static $pb.GeneratedMessage $_createMessage() => ToolCallData._();
  @$core.override
  ToolCallData createEmptyInstance() => ToolCallData._();
  @$core.pragma('dart2js:noInline')
  static ToolCallData getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ToolCallData>(
          ToolCallData.$_createMessage);
  static ToolCallData? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get toolCallId => $_getSZ(0);
  @$pb.TagNumber(1)
  set toolCallId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasToolCallId() => $_has(0);
  @$pb.TagNumber(1)
  void clearToolCallId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get toolName => $_getSZ(1);
  @$pb.TagNumber(2)
  set toolName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasToolName() => $_has(1);
  @$pb.TagNumber(2)
  void clearToolName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get argsJson => $_getSZ(2);
  @$pb.TagNumber(3)
  set argsJson($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasArgsJson() => $_has(2);
  @$pb.TagNumber(3)
  void clearArgsJson() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get resultPreview => $_getSZ(3);
  @$pb.TagNumber(4)
  set resultPreview($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasResultPreview() => $_has(3);
  @$pb.TagNumber(4)
  void clearResultPreview() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get resultBlobId => $_getSZ(4);
  @$pb.TagNumber(5)
  set resultBlobId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasResultBlobId() => $_has(4);
  @$pb.TagNumber(5)
  void clearResultBlobId() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get truncated => $_getBF(5);
  @$pb.TagNumber(6)
  set truncated($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasTruncated() => $_has(5);
  @$pb.TagNumber(6)
  void clearTruncated() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get errorMessage => $_getSZ(6);
  @$pb.TagNumber(7)
  set errorMessage($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasErrorMessage() => $_has(6);
  @$pb.TagNumber(7)
  void clearErrorMessage() => $_clearField(7);

  @$pb.TagNumber(8)
  $fixnum.Int64 get durationMs => $_getI64(7);
  @$pb.TagNumber(8)
  set durationMs($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasDurationMs() => $_has(7);
  @$pb.TagNumber(8)
  void clearDurationMs() => $_clearField(8);
}

/// FileDiffData carries a structured unified diff suitable for native client Diff UI.
class FileDiffData extends $pb.GeneratedMessage {
  factory FileDiffData({
    $core.String? filePath,
    FileChangeType? changeType,
    $core.String? oldPath,
    $core.String? unifiedDiff,
    $core.int? additions,
    $core.int? deletions,
    $core.bool? truncated,
    $core.String? fullBlobId,
  }) {
    final result = FileDiffData._();
    if (filePath != null) result.filePath = filePath;
    if (changeType != null) result.changeType = changeType;
    if (oldPath != null) result.oldPath = oldPath;
    if (unifiedDiff != null) result.unifiedDiff = unifiedDiff;
    if (additions != null) result.additions = additions;
    if (deletions != null) result.deletions = deletions;
    if (truncated != null) result.truncated = truncated;
    if (fullBlobId != null) result.fullBlobId = fullBlobId;
    return result;
  }

  FileDiffData._();

  factory FileDiffData.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FileDiffData()..mergeFromBuffer(data, registry);
  factory FileDiffData.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FileDiffData()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FileDiffData',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: FileDiffData.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'filePath')
    ..aE<FileChangeType>(2, _omitFieldNames ? '' : 'changeType',
        enumValues: FileChangeType.values)
    ..aOS(3, _omitFieldNames ? '' : 'oldPath')
    ..aOS(4, _omitFieldNames ? '' : 'unifiedDiff')
    ..aI(5, _omitFieldNames ? '' : 'additions')
    ..aI(6, _omitFieldNames ? '' : 'deletions')
    ..aOB(7, _omitFieldNames ? '' : 'truncated')
    ..aOS(8, _omitFieldNames ? '' : 'fullBlobId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FileDiffData clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FileDiffData copyWith(void Function(FileDiffData) updates) =>
      super.copyWith((message) => updates(message as FileDiffData))
          as FileDiffData;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use FileDiffData() / FileDiffData.new instead')
  static FileDiffData create() => FileDiffData._();
  static $pb.GeneratedMessage $_createMessage() => FileDiffData._();
  @$core.override
  FileDiffData createEmptyInstance() => FileDiffData._();
  @$core.pragma('dart2js:noInline')
  static FileDiffData getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<FileDiffData>(
          FileDiffData.$_createMessage);
  static FileDiffData? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get filePath => $_getSZ(0);
  @$pb.TagNumber(1)
  set filePath($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasFilePath() => $_has(0);
  @$pb.TagNumber(1)
  void clearFilePath() => $_clearField(1);

  @$pb.TagNumber(2)
  FileChangeType get changeType => $_getN(1);
  @$pb.TagNumber(2)
  set changeType(FileChangeType value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasChangeType() => $_has(1);
  @$pb.TagNumber(2)
  void clearChangeType() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get oldPath => $_getSZ(2);
  @$pb.TagNumber(3)
  set oldPath($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasOldPath() => $_has(2);
  @$pb.TagNumber(3)
  void clearOldPath() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get unifiedDiff => $_getSZ(3);
  @$pb.TagNumber(4)
  set unifiedDiff($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasUnifiedDiff() => $_has(3);
  @$pb.TagNumber(4)
  void clearUnifiedDiff() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.int get additions => $_getIZ(4);
  @$pb.TagNumber(5)
  set additions($core.int value) => $_setSignedInt32(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAdditions() => $_has(4);
  @$pb.TagNumber(5)
  void clearAdditions() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.int get deletions => $_getIZ(5);
  @$pb.TagNumber(6)
  set deletions($core.int value) => $_setSignedInt32(5, value);
  @$pb.TagNumber(6)
  $core.bool hasDeletions() => $_has(5);
  @$pb.TagNumber(6)
  void clearDeletions() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.bool get truncated => $_getBF(6);
  @$pb.TagNumber(7)
  set truncated($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasTruncated() => $_has(6);
  @$pb.TagNumber(7)
  void clearTruncated() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get fullBlobId => $_getSZ(7);
  @$pb.TagNumber(8)
  set fullBlobId($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasFullBlobId() => $_has(7);
  @$pb.TagNumber(8)
  void clearFullBlobId() => $_clearField(8);
}

/// TerminalOutputData captures bounded command output chunks and optional exit status.
class TerminalOutputData extends $pb.GeneratedMessage {
  factory TerminalOutputData({
    $core.String? commandLine,
    $core.String? cwd,
    $core.int? exitCode,
    $core.String? chunkText,
    $core.bool? isAnsi,
    $core.bool? truncated,
    $core.String? fullBlobId,
  }) {
    final result = TerminalOutputData._();
    if (commandLine != null) result.commandLine = commandLine;
    if (cwd != null) result.cwd = cwd;
    if (exitCode != null) result.exitCode = exitCode;
    if (chunkText != null) result.chunkText = chunkText;
    if (isAnsi != null) result.isAnsi = isAnsi;
    if (truncated != null) result.truncated = truncated;
    if (fullBlobId != null) result.fullBlobId = fullBlobId;
    return result;
  }

  TerminalOutputData._();

  factory TerminalOutputData.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TerminalOutputData()..mergeFromBuffer(data, registry);
  factory TerminalOutputData.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TerminalOutputData()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'TerminalOutputData',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: TerminalOutputData.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'commandLine')
    ..aOS(2, _omitFieldNames ? '' : 'cwd')
    ..aI(3, _omitFieldNames ? '' : 'exitCode')
    ..aOS(4, _omitFieldNames ? '' : 'chunkText')
    ..aOB(5, _omitFieldNames ? '' : 'isAnsi')
    ..aOB(6, _omitFieldNames ? '' : 'truncated')
    ..aOS(7, _omitFieldNames ? '' : 'fullBlobId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TerminalOutputData clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TerminalOutputData copyWith(void Function(TerminalOutputData) updates) =>
      super.copyWith((message) => updates(message as TerminalOutputData))
          as TerminalOutputData;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use TerminalOutputData() / TerminalOutputData.new instead')
  static TerminalOutputData create() => TerminalOutputData._();
  static $pb.GeneratedMessage $_createMessage() => TerminalOutputData._();
  @$core.override
  TerminalOutputData createEmptyInstance() => TerminalOutputData._();
  @$core.pragma('dart2js:noInline')
  static TerminalOutputData getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<TerminalOutputData>(
          TerminalOutputData.$_createMessage);
  static TerminalOutputData? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get commandLine => $_getSZ(0);
  @$pb.TagNumber(1)
  set commandLine($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCommandLine() => $_has(0);
  @$pb.TagNumber(1)
  void clearCommandLine() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get cwd => $_getSZ(1);
  @$pb.TagNumber(2)
  set cwd($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCwd() => $_has(1);
  @$pb.TagNumber(2)
  void clearCwd() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get exitCode => $_getIZ(2);
  @$pb.TagNumber(3)
  set exitCode($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasExitCode() => $_has(2);
  @$pb.TagNumber(3)
  void clearExitCode() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get chunkText => $_getSZ(3);
  @$pb.TagNumber(4)
  set chunkText($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasChunkText() => $_has(3);
  @$pb.TagNumber(4)
  void clearChunkText() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get isAnsi => $_getBF(4);
  @$pb.TagNumber(5)
  set isAnsi($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasIsAnsi() => $_has(4);
  @$pb.TagNumber(5)
  void clearIsAnsi() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get truncated => $_getBF(5);
  @$pb.TagNumber(6)
  set truncated($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasTruncated() => $_has(5);
  @$pb.TagNumber(6)
  void clearTruncated() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get fullBlobId => $_getSZ(6);
  @$pb.TagNumber(7)
  set fullBlobId($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasFullBlobId() => $_has(6);
  @$pb.TagNumber(7)
  void clearFullBlobId() => $_clearField(7);
}

/// ArtifactData references a user-visible agent artifact (vendor internal sidecars are filtered in gateway).
class ArtifactData extends $pb.GeneratedMessage {
  factory ArtifactData({
    $core.String? artifactId,
    $core.String? title,
    $core.String? mimeType,
    $core.String? relativePath,
    $core.String? previewText,
    $core.String? blobId,
    $fixnum.Int64? sizeBytes,
    $core.String? renderedSvgBlobId,
  }) {
    final result = ArtifactData._();
    if (artifactId != null) result.artifactId = artifactId;
    if (title != null) result.title = title;
    if (mimeType != null) result.mimeType = mimeType;
    if (relativePath != null) result.relativePath = relativePath;
    if (previewText != null) result.previewText = previewText;
    if (blobId != null) result.blobId = blobId;
    if (sizeBytes != null) result.sizeBytes = sizeBytes;
    if (renderedSvgBlobId != null) result.renderedSvgBlobId = renderedSvgBlobId;
    return result;
  }

  ArtifactData._();

  factory ArtifactData.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ArtifactData()..mergeFromBuffer(data, registry);
  factory ArtifactData.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ArtifactData()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ArtifactData',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ArtifactData.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'artifactId')
    ..aOS(2, _omitFieldNames ? '' : 'title')
    ..aOS(3, _omitFieldNames ? '' : 'mimeType')
    ..aOS(4, _omitFieldNames ? '' : 'relativePath')
    ..aOS(5, _omitFieldNames ? '' : 'previewText')
    ..aOS(6, _omitFieldNames ? '' : 'blobId')
    ..a<$fixnum.Int64>(
        7, _omitFieldNames ? '' : 'sizeBytes', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOS(8, _omitFieldNames ? '' : 'renderedSvgBlobId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ArtifactData clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ArtifactData copyWith(void Function(ArtifactData) updates) =>
      super.copyWith((message) => updates(message as ArtifactData))
          as ArtifactData;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ArtifactData() / ArtifactData.new instead')
  static ArtifactData create() => ArtifactData._();
  static $pb.GeneratedMessage $_createMessage() => ArtifactData._();
  @$core.override
  ArtifactData createEmptyInstance() => ArtifactData._();
  @$core.pragma('dart2js:noInline')
  static ArtifactData getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ArtifactData>(
          ArtifactData.$_createMessage);
  static ArtifactData? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get artifactId => $_getSZ(0);
  @$pb.TagNumber(1)
  set artifactId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasArtifactId() => $_has(0);
  @$pb.TagNumber(1)
  void clearArtifactId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get title => $_getSZ(1);
  @$pb.TagNumber(2)
  set title($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTitle() => $_has(1);
  @$pb.TagNumber(2)
  void clearTitle() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get mimeType => $_getSZ(2);
  @$pb.TagNumber(3)
  set mimeType($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasMimeType() => $_has(2);
  @$pb.TagNumber(3)
  void clearMimeType() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get relativePath => $_getSZ(3);
  @$pb.TagNumber(4)
  set relativePath($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRelativePath() => $_has(3);
  @$pb.TagNumber(4)
  void clearRelativePath() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get previewText => $_getSZ(4);
  @$pb.TagNumber(5)
  set previewText($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasPreviewText() => $_has(4);
  @$pb.TagNumber(5)
  void clearPreviewText() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get blobId => $_getSZ(5);
  @$pb.TagNumber(6)
  set blobId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasBlobId() => $_has(5);
  @$pb.TagNumber(6)
  void clearBlobId() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get sizeBytes => $_getI64(6);
  @$pb.TagNumber(7)
  set sizeBytes($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasSizeBytes() => $_has(6);
  @$pb.TagNumber(7)
  void clearSizeBytes() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get renderedSvgBlobId => $_getSZ(7);
  @$pb.TagNumber(8)
  set renderedSvgBlobId($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasRenderedSvgBlobId() => $_has(7);
  @$pb.TagNumber(8)
  void clearRenderedSvgBlobId() => $_clearField(8);
}

/// SubagentSpawnData links a child session so clients can navigate a live topology tree.
class SubagentSpawnData extends $pb.GeneratedMessage {
  factory SubagentSpawnData({
    $core.String? childSessionId,
    $core.String? childAgentId,
    $core.String? roleName,
    $core.String? taskSummary,
    $1.SessionPhase? childPhase,
  }) {
    final result = SubagentSpawnData._();
    if (childSessionId != null) result.childSessionId = childSessionId;
    if (childAgentId != null) result.childAgentId = childAgentId;
    if (roleName != null) result.roleName = roleName;
    if (taskSummary != null) result.taskSummary = taskSummary;
    if (childPhase != null) result.childPhase = childPhase;
    return result;
  }

  SubagentSpawnData._();

  factory SubagentSpawnData.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubagentSpawnData()..mergeFromBuffer(data, registry);
  factory SubagentSpawnData.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubagentSpawnData()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SubagentSpawnData',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SubagentSpawnData.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'childSessionId')
    ..aOS(2, _omitFieldNames ? '' : 'childAgentId')
    ..aOS(3, _omitFieldNames ? '' : 'roleName')
    ..aOS(4, _omitFieldNames ? '' : 'taskSummary')
    ..aE<$1.SessionPhase>(5, _omitFieldNames ? '' : 'childPhase',
        enumValues: $1.SessionPhase.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubagentSpawnData clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubagentSpawnData copyWith(void Function(SubagentSpawnData) updates) =>
      super.copyWith((message) => updates(message as SubagentSpawnData))
          as SubagentSpawnData;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SubagentSpawnData() / SubagentSpawnData.new instead')
  static SubagentSpawnData create() => SubagentSpawnData._();
  static $pb.GeneratedMessage $_createMessage() => SubagentSpawnData._();
  @$core.override
  SubagentSpawnData createEmptyInstance() => SubagentSpawnData._();
  @$core.pragma('dart2js:noInline')
  static SubagentSpawnData getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SubagentSpawnData>(
          SubagentSpawnData.$_createMessage);
  static SubagentSpawnData? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get childSessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set childSessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasChildSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearChildSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get childAgentId => $_getSZ(1);
  @$pb.TagNumber(2)
  set childAgentId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasChildAgentId() => $_has(1);
  @$pb.TagNumber(2)
  void clearChildAgentId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get roleName => $_getSZ(2);
  @$pb.TagNumber(3)
  set roleName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRoleName() => $_has(2);
  @$pb.TagNumber(3)
  void clearRoleName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get taskSummary => $_getSZ(3);
  @$pb.TagNumber(4)
  set taskSummary($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTaskSummary() => $_has(3);
  @$pb.TagNumber(4)
  void clearTaskSummary() => $_clearField(4);

  @$pb.TagNumber(5)
  $1.SessionPhase get childPhase => $_getN(4);
  @$pb.TagNumber(5)
  set childPhase($1.SessionPhase value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasChildPhase() => $_has(4);
  @$pb.TagNumber(5)
  void clearChildPhase() => $_clearField(5);
}

/// Item is a logical timeline block used both during live updates and in compacted snapshots.
class Item extends $pb.GeneratedMessage {
  factory Item({
    $core.String? itemId,
    $core.String? turnId,
    $core.String? stepId,
    ItemKind? kind,
    ItemStatus? status,
    $core.String? text,
    ToolCallData? toolCall,
    FileDiffData? fileDiff,
    TerminalOutputData? terminal,
    ArtifactData? artifact,
    SubagentSpawnData? subagent,
    $fixnum.Int64? startedAtMs,
    $fixnum.Int64? updatedAtMs,
    $fixnum.Int64? lastSeq,
    $core.Iterable<AttachmentRef>? attachments,
    StepRetryInfo? retryInfo,
    AccountSwitchedInfo? accountSwitched,
  }) {
    final result = Item._();
    if (itemId != null) result.itemId = itemId;
    if (turnId != null) result.turnId = turnId;
    if (stepId != null) result.stepId = stepId;
    if (kind != null) result.kind = kind;
    if (status != null) result.status = status;
    if (text != null) result.text = text;
    if (toolCall != null) result.toolCall = toolCall;
    if (fileDiff != null) result.fileDiff = fileDiff;
    if (terminal != null) result.terminal = terminal;
    if (artifact != null) result.artifact = artifact;
    if (subagent != null) result.subagent = subagent;
    if (startedAtMs != null) result.startedAtMs = startedAtMs;
    if (updatedAtMs != null) result.updatedAtMs = updatedAtMs;
    if (lastSeq != null) result.lastSeq = lastSeq;
    if (attachments != null) result.attachments.addAll(attachments);
    if (retryInfo != null) result.retryInfo = retryInfo;
    if (accountSwitched != null) result.accountSwitched = accountSwitched;
    return result;
  }

  Item._();

  factory Item.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Item()..mergeFromBuffer(data, registry);
  factory Item.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Item()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Item',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: Item.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'itemId')
    ..aOS(2, _omitFieldNames ? '' : 'turnId')
    ..aOS(3, _omitFieldNames ? '' : 'stepId')
    ..aE<ItemKind>(4, _omitFieldNames ? '' : 'kind',
        enumValues: ItemKind.values)
    ..aE<ItemStatus>(5, _omitFieldNames ? '' : 'status',
        enumValues: ItemStatus.values)
    ..aOS(6, _omitFieldNames ? '' : 'text')
    ..aOM<ToolCallData>(7, _omitFieldNames ? '' : 'toolCall',
        subBuilder: ToolCallData.$_createMessage)
    ..aOM<FileDiffData>(8, _omitFieldNames ? '' : 'fileDiff',
        subBuilder: FileDiffData.$_createMessage)
    ..aOM<TerminalOutputData>(9, _omitFieldNames ? '' : 'terminal',
        subBuilder: TerminalOutputData.$_createMessage)
    ..aOM<ArtifactData>(10, _omitFieldNames ? '' : 'artifact',
        subBuilder: ArtifactData.$_createMessage)
    ..aOM<SubagentSpawnData>(11, _omitFieldNames ? '' : 'subagent',
        subBuilder: SubagentSpawnData.$_createMessage)
    ..aInt64(12, _omitFieldNames ? '' : 'startedAtMs')
    ..aInt64(13, _omitFieldNames ? '' : 'updatedAtMs')
    ..a<$fixnum.Int64>(
        14, _omitFieldNames ? '' : 'lastSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..pPM<AttachmentRef>(15, _omitFieldNames ? '' : 'attachments',
        subBuilder: AttachmentRef.$_createMessage)
    ..aOM<StepRetryInfo>(16, _omitFieldNames ? '' : 'retryInfo',
        subBuilder: StepRetryInfo.$_createMessage)
    ..aOM<AccountSwitchedInfo>(17, _omitFieldNames ? '' : 'accountSwitched',
        subBuilder: AccountSwitchedInfo.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Item clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Item copyWith(void Function(Item) updates) =>
      super.copyWith((message) => updates(message as Item)) as Item;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Item() / Item.new instead')
  static Item create() => Item._();
  static $pb.GeneratedMessage $_createMessage() => Item._();
  @$core.override
  Item createEmptyInstance() => Item._();
  @$core.pragma('dart2js:noInline')
  static Item getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Item>(Item.$_createMessage);
  static Item? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get itemId => $_getSZ(0);
  @$pb.TagNumber(1)
  set itemId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasItemId() => $_has(0);
  @$pb.TagNumber(1)
  void clearItemId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get turnId => $_getSZ(1);
  @$pb.TagNumber(2)
  set turnId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTurnId() => $_has(1);
  @$pb.TagNumber(2)
  void clearTurnId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get stepId => $_getSZ(2);
  @$pb.TagNumber(3)
  set stepId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasStepId() => $_has(2);
  @$pb.TagNumber(3)
  void clearStepId() => $_clearField(3);

  @$pb.TagNumber(4)
  ItemKind get kind => $_getN(3);
  @$pb.TagNumber(4)
  set kind(ItemKind value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasKind() => $_has(3);
  @$pb.TagNumber(4)
  void clearKind() => $_clearField(4);

  @$pb.TagNumber(5)
  ItemStatus get status => $_getN(4);
  @$pb.TagNumber(5)
  set status(ItemStatus value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasStatus() => $_has(4);
  @$pb.TagNumber(5)
  void clearStatus() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get text => $_getSZ(5);
  @$pb.TagNumber(6)
  set text($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasText() => $_has(5);
  @$pb.TagNumber(6)
  void clearText() => $_clearField(6);

  @$pb.TagNumber(7)
  ToolCallData get toolCall => $_getN(6);
  @$pb.TagNumber(7)
  set toolCall(ToolCallData value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasToolCall() => $_has(6);
  @$pb.TagNumber(7)
  void clearToolCall() => $_clearField(7);
  @$pb.TagNumber(7)
  ToolCallData ensureToolCall() => $_ensure(6);

  @$pb.TagNumber(8)
  FileDiffData get fileDiff => $_getN(7);
  @$pb.TagNumber(8)
  set fileDiff(FileDiffData value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasFileDiff() => $_has(7);
  @$pb.TagNumber(8)
  void clearFileDiff() => $_clearField(8);
  @$pb.TagNumber(8)
  FileDiffData ensureFileDiff() => $_ensure(7);

  @$pb.TagNumber(9)
  TerminalOutputData get terminal => $_getN(8);
  @$pb.TagNumber(9)
  set terminal(TerminalOutputData value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasTerminal() => $_has(8);
  @$pb.TagNumber(9)
  void clearTerminal() => $_clearField(9);
  @$pb.TagNumber(9)
  TerminalOutputData ensureTerminal() => $_ensure(8);

  @$pb.TagNumber(10)
  ArtifactData get artifact => $_getN(9);
  @$pb.TagNumber(10)
  set artifact(ArtifactData value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasArtifact() => $_has(9);
  @$pb.TagNumber(10)
  void clearArtifact() => $_clearField(10);
  @$pb.TagNumber(10)
  ArtifactData ensureArtifact() => $_ensure(9);

  @$pb.TagNumber(11)
  SubagentSpawnData get subagent => $_getN(10);
  @$pb.TagNumber(11)
  set subagent(SubagentSpawnData value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasSubagent() => $_has(10);
  @$pb.TagNumber(11)
  void clearSubagent() => $_clearField(11);
  @$pb.TagNumber(11)
  SubagentSpawnData ensureSubagent() => $_ensure(10);

  @$pb.TagNumber(12)
  $fixnum.Int64 get startedAtMs => $_getI64(11);
  @$pb.TagNumber(12)
  set startedAtMs($fixnum.Int64 value) => $_setInt64(11, value);
  @$pb.TagNumber(12)
  $core.bool hasStartedAtMs() => $_has(11);
  @$pb.TagNumber(12)
  void clearStartedAtMs() => $_clearField(12);

  @$pb.TagNumber(13)
  $fixnum.Int64 get updatedAtMs => $_getI64(12);
  @$pb.TagNumber(13)
  set updatedAtMs($fixnum.Int64 value) => $_setInt64(12, value);
  @$pb.TagNumber(13)
  $core.bool hasUpdatedAtMs() => $_has(12);
  @$pb.TagNumber(13)
  void clearUpdatedAtMs() => $_clearField(13);

  @$pb.TagNumber(14)
  $fixnum.Int64 get lastSeq => $_getI64(13);
  @$pb.TagNumber(14)
  set lastSeq($fixnum.Int64 value) => $_setInt64(13, value);
  @$pb.TagNumber(14)
  $core.bool hasLastSeq() => $_has(13);
  @$pb.TagNumber(14)
  void clearLastSeq() => $_clearField(14);

  @$pb.TagNumber(15)
  $pb.PbList<AttachmentRef> get attachments => $_getList(14);

  @$pb.TagNumber(16)
  StepRetryInfo get retryInfo => $_getN(15);
  @$pb.TagNumber(16)
  set retryInfo(StepRetryInfo value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasRetryInfo() => $_has(15);
  @$pb.TagNumber(16)
  void clearRetryInfo() => $_clearField(16);
  @$pb.TagNumber(16)
  StepRetryInfo ensureRetryInfo() => $_ensure(15);

  @$pb.TagNumber(17)
  AccountSwitchedInfo get accountSwitched => $_getN(16);
  @$pb.TagNumber(17)
  set accountSwitched(AccountSwitchedInfo value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasAccountSwitched() => $_has(16);
  @$pb.TagNumber(17)
  void clearAccountSwitched() => $_clearField(17);
  @$pb.TagNumber(17)
  AccountSwitchedInfo ensureAccountSwitched() => $_ensure(16);
}

/// TurnStartedEvent marks the start of a new user/agent execution turn.
class TurnStartedEvent extends $pb.GeneratedMessage {
  factory TurnStartedEvent({
    $core.String? turnId,
    $core.String? accountId,
    $core.String? promptPreview,
  }) {
    final result = TurnStartedEvent._();
    if (turnId != null) result.turnId = turnId;
    if (accountId != null) result.accountId = accountId;
    if (promptPreview != null) result.promptPreview = promptPreview;
    return result;
  }

  TurnStartedEvent._();

  factory TurnStartedEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TurnStartedEvent()..mergeFromBuffer(data, registry);
  factory TurnStartedEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TurnStartedEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'TurnStartedEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: TurnStartedEvent.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'turnId')
    ..aOS(2, _omitFieldNames ? '' : 'accountId')
    ..aOS(3, _omitFieldNames ? '' : 'promptPreview')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TurnStartedEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TurnStartedEvent copyWith(void Function(TurnStartedEvent) updates) =>
      super.copyWith((message) => updates(message as TurnStartedEvent))
          as TurnStartedEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use TurnStartedEvent() / TurnStartedEvent.new instead')
  static TurnStartedEvent create() => TurnStartedEvent._();
  static $pb.GeneratedMessage $_createMessage() => TurnStartedEvent._();
  @$core.override
  TurnStartedEvent createEmptyInstance() => TurnStartedEvent._();
  @$core.pragma('dart2js:noInline')
  static TurnStartedEvent getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<TurnStartedEvent>(
          TurnStartedEvent.$_createMessage);
  static TurnStartedEvent? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get turnId => $_getSZ(0);
  @$pb.TagNumber(1)
  set turnId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasTurnId() => $_has(0);
  @$pb.TagNumber(1)
  void clearTurnId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get accountId => $_getSZ(1);
  @$pb.TagNumber(2)
  set accountId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAccountId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAccountId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get promptPreview => $_getSZ(2);
  @$pb.TagNumber(3)
  set promptPreview($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPromptPreview() => $_has(2);
  @$pb.TagNumber(3)
  void clearPromptPreview() => $_clearField(3);
}

/// TurnCompletedEvent marks the end of a turn along with outcome and token usage.
class TurnCompletedEvent extends $pb.GeneratedMessage {
  factory TurnCompletedEvent({
    $core.String? turnId,
    $core.String? outcome,
    $core.String? errorClass,
    $core.String? errorMessage,
    $1.UsageMetrics? usage,
  }) {
    final result = TurnCompletedEvent._();
    if (turnId != null) result.turnId = turnId;
    if (outcome != null) result.outcome = outcome;
    if (errorClass != null) result.errorClass = errorClass;
    if (errorMessage != null) result.errorMessage = errorMessage;
    if (usage != null) result.usage = usage;
    return result;
  }

  TurnCompletedEvent._();

  factory TurnCompletedEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TurnCompletedEvent()..mergeFromBuffer(data, registry);
  factory TurnCompletedEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TurnCompletedEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'TurnCompletedEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: TurnCompletedEvent.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'turnId')
    ..aOS(2, _omitFieldNames ? '' : 'outcome')
    ..aOS(3, _omitFieldNames ? '' : 'errorClass')
    ..aOS(4, _omitFieldNames ? '' : 'errorMessage')
    ..aOM<$1.UsageMetrics>(5, _omitFieldNames ? '' : 'usage',
        subBuilder: $1.UsageMetrics.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TurnCompletedEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TurnCompletedEvent copyWith(void Function(TurnCompletedEvent) updates) =>
      super.copyWith((message) => updates(message as TurnCompletedEvent))
          as TurnCompletedEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use TurnCompletedEvent() / TurnCompletedEvent.new instead')
  static TurnCompletedEvent create() => TurnCompletedEvent._();
  static $pb.GeneratedMessage $_createMessage() => TurnCompletedEvent._();
  @$core.override
  TurnCompletedEvent createEmptyInstance() => TurnCompletedEvent._();
  @$core.pragma('dart2js:noInline')
  static TurnCompletedEvent getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<TurnCompletedEvent>(
          TurnCompletedEvent.$_createMessage);
  static TurnCompletedEvent? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get turnId => $_getSZ(0);
  @$pb.TagNumber(1)
  set turnId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasTurnId() => $_has(0);
  @$pb.TagNumber(1)
  void clearTurnId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get outcome => $_getSZ(1);
  @$pb.TagNumber(2)
  set outcome($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasOutcome() => $_has(1);
  @$pb.TagNumber(2)
  void clearOutcome() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get errorClass => $_getSZ(2);
  @$pb.TagNumber(3)
  set errorClass($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasErrorClass() => $_has(2);
  @$pb.TagNumber(3)
  void clearErrorClass() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get errorMessage => $_getSZ(3);
  @$pb.TagNumber(4)
  set errorMessage($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasErrorMessage() => $_has(3);
  @$pb.TagNumber(4)
  void clearErrorMessage() => $_clearField(4);

  @$pb.TagNumber(5)
  $1.UsageMetrics get usage => $_getN(4);
  @$pb.TagNumber(5)
  set usage($1.UsageMetrics value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasUsage() => $_has(4);
  @$pb.TagNumber(5)
  void clearUsage() => $_clearField(5);
  @$pb.TagNumber(5)
  $1.UsageMetrics ensureUsage() => $_ensure(4);
}

/// ItemUpsertEvent creates or atomically updates a timeline item (covers started, retry-converged, completed).
class ItemUpsertEvent extends $pb.GeneratedMessage {
  factory ItemUpsertEvent({
    Item? item,
  }) {
    final result = ItemUpsertEvent._();
    if (item != null) result.item = item;
    return result;
  }

  ItemUpsertEvent._();

  factory ItemUpsertEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ItemUpsertEvent()..mergeFromBuffer(data, registry);
  factory ItemUpsertEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ItemUpsertEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ItemUpsertEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ItemUpsertEvent.$_createMessage)
    ..aOM<Item>(1, _omitFieldNames ? '' : 'item',
        subBuilder: Item.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ItemUpsertEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ItemUpsertEvent copyWith(void Function(ItemUpsertEvent) updates) =>
      super.copyWith((message) => updates(message as ItemUpsertEvent))
          as ItemUpsertEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ItemUpsertEvent() / ItemUpsertEvent.new instead')
  static ItemUpsertEvent create() => ItemUpsertEvent._();
  static $pb.GeneratedMessage $_createMessage() => ItemUpsertEvent._();
  @$core.override
  ItemUpsertEvent createEmptyInstance() => ItemUpsertEvent._();
  @$core.pragma('dart2js:noInline')
  static ItemUpsertEvent getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ItemUpsertEvent>(
          ItemUpsertEvent.$_createMessage);
  static ItemUpsertEvent? _defaultInstance;

  @$pb.TagNumber(1)
  Item get item => $_getN(0);
  @$pb.TagNumber(1)
  set item(Item value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasItem() => $_has(0);
  @$pb.TagNumber(1)
  void clearItem() => $_clearField(1);
  @$pb.TagNumber(1)
  Item ensureItem() => $_ensure(0);
}

/// ItemDeltaEvent carries an incremental (often 40ms micro-batched) update to an active item.
class ItemDeltaEvent extends $pb.GeneratedMessage {
  factory ItemDeltaEvent({
    $core.String? itemId,
    ItemKind? kind,
    $core.String? textDelta,
    $core.String? terminalChunk,
    $core.int? chunkIndex,
    $core.bool? isBatched,
  }) {
    final result = ItemDeltaEvent._();
    if (itemId != null) result.itemId = itemId;
    if (kind != null) result.kind = kind;
    if (textDelta != null) result.textDelta = textDelta;
    if (terminalChunk != null) result.terminalChunk = terminalChunk;
    if (chunkIndex != null) result.chunkIndex = chunkIndex;
    if (isBatched != null) result.isBatched = isBatched;
    return result;
  }

  ItemDeltaEvent._();

  factory ItemDeltaEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ItemDeltaEvent()..mergeFromBuffer(data, registry);
  factory ItemDeltaEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ItemDeltaEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ItemDeltaEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ItemDeltaEvent.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'itemId')
    ..aE<ItemKind>(2, _omitFieldNames ? '' : 'kind',
        enumValues: ItemKind.values)
    ..aOS(3, _omitFieldNames ? '' : 'textDelta')
    ..aOS(4, _omitFieldNames ? '' : 'terminalChunk')
    ..aI(5, _omitFieldNames ? '' : 'chunkIndex', fieldType: $pb.PbFieldType.OU3)
    ..aOB(6, _omitFieldNames ? '' : 'isBatched')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ItemDeltaEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ItemDeltaEvent copyWith(void Function(ItemDeltaEvent) updates) =>
      super.copyWith((message) => updates(message as ItemDeltaEvent))
          as ItemDeltaEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ItemDeltaEvent() / ItemDeltaEvent.new instead')
  static ItemDeltaEvent create() => ItemDeltaEvent._();
  static $pb.GeneratedMessage $_createMessage() => ItemDeltaEvent._();
  @$core.override
  ItemDeltaEvent createEmptyInstance() => ItemDeltaEvent._();
  @$core.pragma('dart2js:noInline')
  static ItemDeltaEvent getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ItemDeltaEvent>(
          ItemDeltaEvent.$_createMessage);
  static ItemDeltaEvent? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get itemId => $_getSZ(0);
  @$pb.TagNumber(1)
  set itemId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasItemId() => $_has(0);
  @$pb.TagNumber(1)
  void clearItemId() => $_clearField(1);

  @$pb.TagNumber(2)
  ItemKind get kind => $_getN(1);
  @$pb.TagNumber(2)
  set kind(ItemKind value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasKind() => $_has(1);
  @$pb.TagNumber(2)
  void clearKind() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get textDelta => $_getSZ(2);
  @$pb.TagNumber(3)
  set textDelta($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTextDelta() => $_has(2);
  @$pb.TagNumber(3)
  void clearTextDelta() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get terminalChunk => $_getSZ(3);
  @$pb.TagNumber(4)
  set terminalChunk($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTerminalChunk() => $_has(3);
  @$pb.TagNumber(4)
  void clearTerminalChunk() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.int get chunkIndex => $_getIZ(4);
  @$pb.TagNumber(5)
  set chunkIndex($core.int value) => $_setUnsignedInt32(4, value);
  @$pb.TagNumber(5)
  $core.bool hasChunkIndex() => $_has(4);
  @$pb.TagNumber(5)
  void clearChunkIndex() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get isBatched => $_getBF(5);
  @$pb.TagNumber(6)
  set isBatched($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasIsBatched() => $_has(5);
  @$pb.TagNumber(6)
  void clearIsBatched() => $_clearField(6);
}

/// ApprovalRequestedEvent notifies attached clients that human confirmation is needed.
class ApprovalRequestedEvent extends $pb.GeneratedMessage {
  factory ApprovalRequestedEvent({
    $2.Approval? approval,
  }) {
    final result = ApprovalRequestedEvent._();
    if (approval != null) result.approval = approval;
    return result;
  }

  ApprovalRequestedEvent._();

  factory ApprovalRequestedEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApprovalRequestedEvent()..mergeFromBuffer(data, registry);
  factory ApprovalRequestedEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApprovalRequestedEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ApprovalRequestedEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ApprovalRequestedEvent.$_createMessage)
    ..aOM<$2.Approval>(1, _omitFieldNames ? '' : 'approval',
        subBuilder: $2.Approval.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApprovalRequestedEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApprovalRequestedEvent copyWith(
          void Function(ApprovalRequestedEvent) updates) =>
      super.copyWith((message) => updates(message as ApprovalRequestedEvent))
          as ApprovalRequestedEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ApprovalRequestedEvent() / ApprovalRequestedEvent.new instead')
  static ApprovalRequestedEvent create() => ApprovalRequestedEvent._();
  static $pb.GeneratedMessage $_createMessage() => ApprovalRequestedEvent._();
  @$core.override
  ApprovalRequestedEvent createEmptyInstance() => ApprovalRequestedEvent._();
  @$core.pragma('dart2js:noInline')
  static ApprovalRequestedEvent getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ApprovalRequestedEvent>(
          ApprovalRequestedEvent.$_createMessage);
  static ApprovalRequestedEvent? _defaultInstance;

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
}

/// ApprovalResolvedEvent broadcasts the authoritative resolution of an approval.
class ApprovalResolvedEvent extends $pb.GeneratedMessage {
  factory ApprovalResolvedEvent({
    $2.Approval? approval,
  }) {
    final result = ApprovalResolvedEvent._();
    if (approval != null) result.approval = approval;
    return result;
  }

  ApprovalResolvedEvent._();

  factory ApprovalResolvedEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApprovalResolvedEvent()..mergeFromBuffer(data, registry);
  factory ApprovalResolvedEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApprovalResolvedEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ApprovalResolvedEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ApprovalResolvedEvent.$_createMessage)
    ..aOM<$2.Approval>(1, _omitFieldNames ? '' : 'approval',
        subBuilder: $2.Approval.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApprovalResolvedEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApprovalResolvedEvent copyWith(
          void Function(ApprovalResolvedEvent) updates) =>
      super.copyWith((message) => updates(message as ApprovalResolvedEvent))
          as ApprovalResolvedEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ApprovalResolvedEvent() / ApprovalResolvedEvent.new instead')
  static ApprovalResolvedEvent create() => ApprovalResolvedEvent._();
  static $pb.GeneratedMessage $_createMessage() => ApprovalResolvedEvent._();
  @$core.override
  ApprovalResolvedEvent createEmptyInstance() => ApprovalResolvedEvent._();
  @$core.pragma('dart2js:noInline')
  static ApprovalResolvedEvent getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ApprovalResolvedEvent>(
          ApprovalResolvedEvent.$_createMessage);
  static ApprovalResolvedEvent? _defaultInstance;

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
}

/// SessionDetailPatch carries partial authoritative updates to per-session state for attached clients.
/// Omitted message fields leave existing client mirror fields untouched.
class SessionDetailPatch extends $pb.GeneratedMessage {
  factory SessionDetailPatch({
    $1.SessionDetail? detail,
    QueueState? queue,
    SessionDraft? draft,
    $0.SessionConfig? config,
    $1.PendingAccountSwitch? pendingAccountSwitch,
    $core.bool? pendingAccountSwitchCleared,
    $core.Iterable<$1.RunInfo>? runs,
    $core.bool? replaceRuns,
    $1.Capabilities? capabilities,
    $core.String? activeAccountId,
    $0.ContextUsageSnapshot? contextUsage,
    $0.SubagentGraph? subagentGraph,
  }) {
    final result = SessionDetailPatch._();
    if (detail != null) result.detail = detail;
    if (queue != null) result.queue = queue;
    if (draft != null) result.draft = draft;
    if (config != null) result.config = config;
    if (pendingAccountSwitch != null)
      result.pendingAccountSwitch = pendingAccountSwitch;
    if (pendingAccountSwitchCleared != null)
      result.pendingAccountSwitchCleared = pendingAccountSwitchCleared;
    if (runs != null) result.runs.addAll(runs);
    if (replaceRuns != null) result.replaceRuns = replaceRuns;
    if (capabilities != null) result.capabilities = capabilities;
    if (activeAccountId != null) result.activeAccountId = activeAccountId;
    if (contextUsage != null) result.contextUsage = contextUsage;
    if (subagentGraph != null) result.subagentGraph = subagentGraph;
    return result;
  }

  SessionDetailPatch._();

  factory SessionDetailPatch.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionDetailPatch()..mergeFromBuffer(data, registry);
  factory SessionDetailPatch.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionDetailPatch()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SessionDetailPatch',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SessionDetailPatch.$_createMessage)
    ..aOM<$1.SessionDetail>(1, _omitFieldNames ? '' : 'detail',
        subBuilder: $1.SessionDetail.$_createMessage)
    ..aOM<QueueState>(2, _omitFieldNames ? '' : 'queue',
        subBuilder: QueueState.$_createMessage)
    ..aOM<SessionDraft>(3, _omitFieldNames ? '' : 'draft',
        subBuilder: SessionDraft.$_createMessage)
    ..aOM<$0.SessionConfig>(4, _omitFieldNames ? '' : 'config',
        subBuilder: $0.SessionConfig.$_createMessage)
    ..aOM<$1.PendingAccountSwitch>(
        5, _omitFieldNames ? '' : 'pendingAccountSwitch',
        subBuilder: $1.PendingAccountSwitch.$_createMessage)
    ..aOB(6, _omitFieldNames ? '' : 'pendingAccountSwitchCleared')
    ..pPM<$1.RunInfo>(7, _omitFieldNames ? '' : 'runs',
        subBuilder: $1.RunInfo.$_createMessage)
    ..aOB(8, _omitFieldNames ? '' : 'replaceRuns')
    ..aOM<$1.Capabilities>(9, _omitFieldNames ? '' : 'capabilities',
        subBuilder: $1.Capabilities.$_createMessage)
    ..aOS(10, _omitFieldNames ? '' : 'activeAccountId')
    ..aOM<$0.ContextUsageSnapshot>(11, _omitFieldNames ? '' : 'contextUsage',
        subBuilder: $0.ContextUsageSnapshot.$_createMessage)
    ..aOM<$0.SubagentGraph>(12, _omitFieldNames ? '' : 'subagentGraph',
        subBuilder: $0.SubagentGraph.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionDetailPatch clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionDetailPatch copyWith(void Function(SessionDetailPatch) updates) =>
      super.copyWith((message) => updates(message as SessionDetailPatch))
          as SessionDetailPatch;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SessionDetailPatch() / SessionDetailPatch.new instead')
  static SessionDetailPatch create() => SessionDetailPatch._();
  static $pb.GeneratedMessage $_createMessage() => SessionDetailPatch._();
  @$core.override
  SessionDetailPatch createEmptyInstance() => SessionDetailPatch._();
  @$core.pragma('dart2js:noInline')
  static SessionDetailPatch getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SessionDetailPatch>(
          SessionDetailPatch.$_createMessage);
  static SessionDetailPatch? _defaultInstance;

  @$pb.TagNumber(1)
  $1.SessionDetail get detail => $_getN(0);
  @$pb.TagNumber(1)
  set detail($1.SessionDetail value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDetail() => $_has(0);
  @$pb.TagNumber(1)
  void clearDetail() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.SessionDetail ensureDetail() => $_ensure(0);

  @$pb.TagNumber(2)
  QueueState get queue => $_getN(1);
  @$pb.TagNumber(2)
  set queue(QueueState value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasQueue() => $_has(1);
  @$pb.TagNumber(2)
  void clearQueue() => $_clearField(2);
  @$pb.TagNumber(2)
  QueueState ensureQueue() => $_ensure(1);

  @$pb.TagNumber(3)
  SessionDraft get draft => $_getN(2);
  @$pb.TagNumber(3)
  set draft(SessionDraft value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasDraft() => $_has(2);
  @$pb.TagNumber(3)
  void clearDraft() => $_clearField(3);
  @$pb.TagNumber(3)
  SessionDraft ensureDraft() => $_ensure(2);

  @$pb.TagNumber(4)
  $0.SessionConfig get config => $_getN(3);
  @$pb.TagNumber(4)
  set config($0.SessionConfig value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasConfig() => $_has(3);
  @$pb.TagNumber(4)
  void clearConfig() => $_clearField(4);
  @$pb.TagNumber(4)
  $0.SessionConfig ensureConfig() => $_ensure(3);

  @$pb.TagNumber(5)
  $1.PendingAccountSwitch get pendingAccountSwitch => $_getN(4);
  @$pb.TagNumber(5)
  set pendingAccountSwitch($1.PendingAccountSwitch value) =>
      $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasPendingAccountSwitch() => $_has(4);
  @$pb.TagNumber(5)
  void clearPendingAccountSwitch() => $_clearField(5);
  @$pb.TagNumber(5)
  $1.PendingAccountSwitch ensurePendingAccountSwitch() => $_ensure(4);

  @$pb.TagNumber(6)
  $core.bool get pendingAccountSwitchCleared => $_getBF(5);
  @$pb.TagNumber(6)
  set pendingAccountSwitchCleared($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasPendingAccountSwitchCleared() => $_has(5);
  @$pb.TagNumber(6)
  void clearPendingAccountSwitchCleared() => $_clearField(6);

  @$pb.TagNumber(7)
  $pb.PbList<$1.RunInfo> get runs => $_getList(6);

  @$pb.TagNumber(8)
  $core.bool get replaceRuns => $_getBF(7);
  @$pb.TagNumber(8)
  set replaceRuns($core.bool value) => $_setBool(7, value);
  @$pb.TagNumber(8)
  $core.bool hasReplaceRuns() => $_has(7);
  @$pb.TagNumber(8)
  void clearReplaceRuns() => $_clearField(8);

  @$pb.TagNumber(9)
  $1.Capabilities get capabilities => $_getN(8);
  @$pb.TagNumber(9)
  set capabilities($1.Capabilities value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasCapabilities() => $_has(8);
  @$pb.TagNumber(9)
  void clearCapabilities() => $_clearField(9);
  @$pb.TagNumber(9)
  $1.Capabilities ensureCapabilities() => $_ensure(8);

  @$pb.TagNumber(10)
  $core.String get activeAccountId => $_getSZ(9);
  @$pb.TagNumber(10)
  set activeAccountId($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasActiveAccountId() => $_has(9);
  @$pb.TagNumber(10)
  void clearActiveAccountId() => $_clearField(10);

  @$pb.TagNumber(11)
  $0.ContextUsageSnapshot get contextUsage => $_getN(10);
  @$pb.TagNumber(11)
  set contextUsage($0.ContextUsageSnapshot value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasContextUsage() => $_has(10);
  @$pb.TagNumber(11)
  void clearContextUsage() => $_clearField(11);
  @$pb.TagNumber(11)
  $0.ContextUsageSnapshot ensureContextUsage() => $_ensure(10);

  @$pb.TagNumber(12)
  $0.SubagentGraph get subagentGraph => $_getN(11);
  @$pb.TagNumber(12)
  set subagentGraph($0.SubagentGraph value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasSubagentGraph() => $_has(11);
  @$pb.TagNumber(12)
  void clearSubagentGraph() => $_clearField(12);
  @$pb.TagNumber(12)
  $0.SubagentGraph ensureSubagentGraph() => $_ensure(11);
}

/// ExtensionEvent preserves rare single-vendor semantics without breaking generic clients.
class ExtensionEvent extends $pb.GeneratedMessage {
  factory ExtensionEvent({
    $core.String? namespace,
    $core.String? eventName,
    $core.String? payloadJson,
    $core.String? fallbackMarkdown,
  }) {
    final result = ExtensionEvent._();
    if (namespace != null) result.namespace = namespace;
    if (eventName != null) result.eventName = eventName;
    if (payloadJson != null) result.payloadJson = payloadJson;
    if (fallbackMarkdown != null) result.fallbackMarkdown = fallbackMarkdown;
    return result;
  }

  ExtensionEvent._();

  factory ExtensionEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ExtensionEvent()..mergeFromBuffer(data, registry);
  factory ExtensionEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ExtensionEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ExtensionEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ExtensionEvent.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'namespace')
    ..aOS(2, _omitFieldNames ? '' : 'eventName')
    ..aOS(3, _omitFieldNames ? '' : 'payloadJson')
    ..aOS(4, _omitFieldNames ? '' : 'fallbackMarkdown')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ExtensionEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ExtensionEvent copyWith(void Function(ExtensionEvent) updates) =>
      super.copyWith((message) => updates(message as ExtensionEvent))
          as ExtensionEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ExtensionEvent() / ExtensionEvent.new instead')
  static ExtensionEvent create() => ExtensionEvent._();
  static $pb.GeneratedMessage $_createMessage() => ExtensionEvent._();
  @$core.override
  ExtensionEvent createEmptyInstance() => ExtensionEvent._();
  @$core.pragma('dart2js:noInline')
  static ExtensionEvent getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ExtensionEvent>(
          ExtensionEvent.$_createMessage);
  static ExtensionEvent? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get namespace => $_getSZ(0);
  @$pb.TagNumber(1)
  set namespace($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasNamespace() => $_has(0);
  @$pb.TagNumber(1)
  void clearNamespace() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get eventName => $_getSZ(1);
  @$pb.TagNumber(2)
  set eventName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEventName() => $_has(1);
  @$pb.TagNumber(2)
  void clearEventName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get payloadJson => $_getSZ(2);
  @$pb.TagNumber(3)
  set payloadJson($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPayloadJson() => $_has(2);
  @$pb.TagNumber(3)
  void clearPayloadJson() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get fallbackMarkdown => $_getSZ(3);
  @$pb.TagNumber(4)
  set fallbackMarkdown($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasFallbackMarkdown() => $_has(3);
  @$pb.TagNumber(4)
  void clearFallbackMarkdown() => $_clearField(4);
}

enum SessionEvent_Payload {
  turnStarted,
  turnCompleted,
  itemUpsert,
  itemDelta,
  approvalRequested,
  approvalResolved,
  detailPatch,
  vendorExtension,
  notSet
}

/// SessionEvent is an immutable, strictly ordered append-only log record per session.
class SessionEvent extends $pb.GeneratedMessage {
  factory SessionEvent({
    $core.int? schemaVersion,
    $core.String? sessionId,
    $fixnum.Int64? seq,
    $fixnum.Int64? tsMs,
    $core.String? turnId,
    $core.String? stepId,
    $core.String? itemId,
    TurnStartedEvent? turnStarted,
    TurnCompletedEvent? turnCompleted,
    ItemUpsertEvent? itemUpsert,
    ItemDeltaEvent? itemDelta,
    ApprovalRequestedEvent? approvalRequested,
    ApprovalResolvedEvent? approvalResolved,
    SessionDetailPatch? detailPatch,
    ExtensionEvent? vendorExtension,
  }) {
    final result = SessionEvent._();
    if (schemaVersion != null) result.schemaVersion = schemaVersion;
    if (sessionId != null) result.sessionId = sessionId;
    if (seq != null) result.seq = seq;
    if (tsMs != null) result.tsMs = tsMs;
    if (turnId != null) result.turnId = turnId;
    if (stepId != null) result.stepId = stepId;
    if (itemId != null) result.itemId = itemId;
    if (turnStarted != null) result.turnStarted = turnStarted;
    if (turnCompleted != null) result.turnCompleted = turnCompleted;
    if (itemUpsert != null) result.itemUpsert = itemUpsert;
    if (itemDelta != null) result.itemDelta = itemDelta;
    if (approvalRequested != null) result.approvalRequested = approvalRequested;
    if (approvalResolved != null) result.approvalResolved = approvalResolved;
    if (detailPatch != null) result.detailPatch = detailPatch;
    if (vendorExtension != null) result.vendorExtension = vendorExtension;
    return result;
  }

  SessionEvent._();

  factory SessionEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionEvent()..mergeFromBuffer(data, registry);
  factory SessionEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionEvent()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, SessionEvent_Payload>
      _SessionEvent_PayloadByTag = {
    10: SessionEvent_Payload.turnStarted,
    11: SessionEvent_Payload.turnCompleted,
    12: SessionEvent_Payload.itemUpsert,
    13: SessionEvent_Payload.itemDelta,
    14: SessionEvent_Payload.approvalRequested,
    15: SessionEvent_Payload.approvalResolved,
    16: SessionEvent_Payload.detailPatch,
    17: SessionEvent_Payload.vendorExtension,
    0: SessionEvent_Payload.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SessionEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SessionEvent.$_createMessage)
    ..oo(0, [10, 11, 12, 13, 14, 15, 16, 17])
    ..aI(1, _omitFieldNames ? '' : 'schemaVersion',
        fieldType: $pb.PbFieldType.OU3)
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..a<$fixnum.Int64>(3, _omitFieldNames ? '' : 'seq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aInt64(4, _omitFieldNames ? '' : 'tsMs')
    ..aOS(5, _omitFieldNames ? '' : 'turnId')
    ..aOS(6, _omitFieldNames ? '' : 'stepId')
    ..aOS(7, _omitFieldNames ? '' : 'itemId')
    ..aOM<TurnStartedEvent>(10, _omitFieldNames ? '' : 'turnStarted',
        subBuilder: TurnStartedEvent.$_createMessage)
    ..aOM<TurnCompletedEvent>(11, _omitFieldNames ? '' : 'turnCompleted',
        subBuilder: TurnCompletedEvent.$_createMessage)
    ..aOM<ItemUpsertEvent>(12, _omitFieldNames ? '' : 'itemUpsert',
        subBuilder: ItemUpsertEvent.$_createMessage)
    ..aOM<ItemDeltaEvent>(13, _omitFieldNames ? '' : 'itemDelta',
        subBuilder: ItemDeltaEvent.$_createMessage)
    ..aOM<ApprovalRequestedEvent>(
        14, _omitFieldNames ? '' : 'approvalRequested',
        subBuilder: ApprovalRequestedEvent.$_createMessage)
    ..aOM<ApprovalResolvedEvent>(15, _omitFieldNames ? '' : 'approvalResolved',
        subBuilder: ApprovalResolvedEvent.$_createMessage)
    ..aOM<SessionDetailPatch>(16, _omitFieldNames ? '' : 'detailPatch',
        subBuilder: SessionDetailPatch.$_createMessage)
    ..aOM<ExtensionEvent>(17, _omitFieldNames ? '' : 'vendorExtension',
        subBuilder: ExtensionEvent.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionEvent copyWith(void Function(SessionEvent) updates) =>
      super.copyWith((message) => updates(message as SessionEvent))
          as SessionEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SessionEvent() / SessionEvent.new instead')
  static SessionEvent create() => SessionEvent._();
  static $pb.GeneratedMessage $_createMessage() => SessionEvent._();
  @$core.override
  SessionEvent createEmptyInstance() => SessionEvent._();
  @$core.pragma('dart2js:noInline')
  static SessionEvent getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SessionEvent>(
          SessionEvent.$_createMessage);
  static SessionEvent? _defaultInstance;

  @$pb.TagNumber(10)
  @$pb.TagNumber(11)
  @$pb.TagNumber(12)
  @$pb.TagNumber(13)
  @$pb.TagNumber(14)
  @$pb.TagNumber(15)
  @$pb.TagNumber(16)
  @$pb.TagNumber(17)
  SessionEvent_Payload whichPayload() =>
      _SessionEvent_PayloadByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(10)
  @$pb.TagNumber(11)
  @$pb.TagNumber(12)
  @$pb.TagNumber(13)
  @$pb.TagNumber(14)
  @$pb.TagNumber(15)
  @$pb.TagNumber(16)
  @$pb.TagNumber(17)
  void clearPayload() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  $core.int get schemaVersion => $_getIZ(0);
  @$pb.TagNumber(1)
  set schemaVersion($core.int value) => $_setUnsignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSchemaVersion() => $_has(0);
  @$pb.TagNumber(1)
  void clearSchemaVersion() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionId() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get seq => $_getI64(2);
  @$pb.TagNumber(3)
  set seq($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSeq() => $_has(2);
  @$pb.TagNumber(3)
  void clearSeq() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get tsMs => $_getI64(3);
  @$pb.TagNumber(4)
  set tsMs($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTsMs() => $_has(3);
  @$pb.TagNumber(4)
  void clearTsMs() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get turnId => $_getSZ(4);
  @$pb.TagNumber(5)
  set turnId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasTurnId() => $_has(4);
  @$pb.TagNumber(5)
  void clearTurnId() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get stepId => $_getSZ(5);
  @$pb.TagNumber(6)
  set stepId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasStepId() => $_has(5);
  @$pb.TagNumber(6)
  void clearStepId() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get itemId => $_getSZ(6);
  @$pb.TagNumber(7)
  set itemId($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasItemId() => $_has(6);
  @$pb.TagNumber(7)
  void clearItemId() => $_clearField(7);

  @$pb.TagNumber(10)
  TurnStartedEvent get turnStarted => $_getN(7);
  @$pb.TagNumber(10)
  set turnStarted(TurnStartedEvent value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasTurnStarted() => $_has(7);
  @$pb.TagNumber(10)
  void clearTurnStarted() => $_clearField(10);
  @$pb.TagNumber(10)
  TurnStartedEvent ensureTurnStarted() => $_ensure(7);

  @$pb.TagNumber(11)
  TurnCompletedEvent get turnCompleted => $_getN(8);
  @$pb.TagNumber(11)
  set turnCompleted(TurnCompletedEvent value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasTurnCompleted() => $_has(8);
  @$pb.TagNumber(11)
  void clearTurnCompleted() => $_clearField(11);
  @$pb.TagNumber(11)
  TurnCompletedEvent ensureTurnCompleted() => $_ensure(8);

  @$pb.TagNumber(12)
  ItemUpsertEvent get itemUpsert => $_getN(9);
  @$pb.TagNumber(12)
  set itemUpsert(ItemUpsertEvent value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasItemUpsert() => $_has(9);
  @$pb.TagNumber(12)
  void clearItemUpsert() => $_clearField(12);
  @$pb.TagNumber(12)
  ItemUpsertEvent ensureItemUpsert() => $_ensure(9);

  @$pb.TagNumber(13)
  ItemDeltaEvent get itemDelta => $_getN(10);
  @$pb.TagNumber(13)
  set itemDelta(ItemDeltaEvent value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasItemDelta() => $_has(10);
  @$pb.TagNumber(13)
  void clearItemDelta() => $_clearField(13);
  @$pb.TagNumber(13)
  ItemDeltaEvent ensureItemDelta() => $_ensure(10);

  @$pb.TagNumber(14)
  ApprovalRequestedEvent get approvalRequested => $_getN(11);
  @$pb.TagNumber(14)
  set approvalRequested(ApprovalRequestedEvent value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasApprovalRequested() => $_has(11);
  @$pb.TagNumber(14)
  void clearApprovalRequested() => $_clearField(14);
  @$pb.TagNumber(14)
  ApprovalRequestedEvent ensureApprovalRequested() => $_ensure(11);

  @$pb.TagNumber(15)
  ApprovalResolvedEvent get approvalResolved => $_getN(12);
  @$pb.TagNumber(15)
  set approvalResolved(ApprovalResolvedEvent value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasApprovalResolved() => $_has(12);
  @$pb.TagNumber(15)
  void clearApprovalResolved() => $_clearField(15);
  @$pb.TagNumber(15)
  ApprovalResolvedEvent ensureApprovalResolved() => $_ensure(12);

  @$pb.TagNumber(16)
  SessionDetailPatch get detailPatch => $_getN(13);
  @$pb.TagNumber(16)
  set detailPatch(SessionDetailPatch value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasDetailPatch() => $_has(13);
  @$pb.TagNumber(16)
  void clearDetailPatch() => $_clearField(16);
  @$pb.TagNumber(16)
  SessionDetailPatch ensureDetailPatch() => $_ensure(13);

  @$pb.TagNumber(17)
  ExtensionEvent get vendorExtension => $_getN(14);
  @$pb.TagNumber(17)
  set vendorExtension(ExtensionEvent value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasVendorExtension() => $_has(14);
  @$pb.TagNumber(17)
  void clearVendorExtension() => $_clearField(17);
  @$pb.TagNumber(17)
  ExtensionEvent ensureVendorExtension() => $_ensure(14);
}

/// SessionSnapshot folds historical deltas up to snapshot_seq into compacted items,
/// active pending approvals, authoritative queue, cross-device draft, and detail state.
class SessionSnapshot extends $pb.GeneratedMessage {
  factory SessionSnapshot({
    $1.SessionDetail? detail,
    $fixnum.Int64? snapshotSeq,
    $core.Iterable<Item>? items,
    $core.Iterable<$2.Approval>? pendingApprovals,
    QueueState? queue,
    SessionDraft? draft,
    $0.SubagentGraph? subagentGraph,
    $fixnum.Int64? generatedAtMs,
  }) {
    final result = SessionSnapshot._();
    if (detail != null) result.detail = detail;
    if (snapshotSeq != null) result.snapshotSeq = snapshotSeq;
    if (items != null) result.items.addAll(items);
    if (pendingApprovals != null)
      result.pendingApprovals.addAll(pendingApprovals);
    if (queue != null) result.queue = queue;
    if (draft != null) result.draft = draft;
    if (subagentGraph != null) result.subagentGraph = subagentGraph;
    if (generatedAtMs != null) result.generatedAtMs = generatedAtMs;
    return result;
  }

  SessionSnapshot._();

  factory SessionSnapshot.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionSnapshot()..mergeFromBuffer(data, registry);
  factory SessionSnapshot.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionSnapshot()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SessionSnapshot',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SessionSnapshot.$_createMessage)
    ..aOM<$1.SessionDetail>(1, _omitFieldNames ? '' : 'detail',
        subBuilder: $1.SessionDetail.$_createMessage)
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'snapshotSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..pPM<Item>(3, _omitFieldNames ? '' : 'items',
        subBuilder: Item.$_createMessage)
    ..pPM<$2.Approval>(4, _omitFieldNames ? '' : 'pendingApprovals',
        subBuilder: $2.Approval.$_createMessage)
    ..aOM<QueueState>(5, _omitFieldNames ? '' : 'queue',
        subBuilder: QueueState.$_createMessage)
    ..aOM<SessionDraft>(6, _omitFieldNames ? '' : 'draft',
        subBuilder: SessionDraft.$_createMessage)
    ..aOM<$0.SubagentGraph>(7, _omitFieldNames ? '' : 'subagentGraph',
        subBuilder: $0.SubagentGraph.$_createMessage)
    ..aInt64(8, _omitFieldNames ? '' : 'generatedAtMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionSnapshot clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionSnapshot copyWith(void Function(SessionSnapshot) updates) =>
      super.copyWith((message) => updates(message as SessionSnapshot))
          as SessionSnapshot;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SessionSnapshot() / SessionSnapshot.new instead')
  static SessionSnapshot create() => SessionSnapshot._();
  static $pb.GeneratedMessage $_createMessage() => SessionSnapshot._();
  @$core.override
  SessionSnapshot createEmptyInstance() => SessionSnapshot._();
  @$core.pragma('dart2js:noInline')
  static SessionSnapshot getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SessionSnapshot>(
          SessionSnapshot.$_createMessage);
  static SessionSnapshot? _defaultInstance;

  @$pb.TagNumber(1)
  $1.SessionDetail get detail => $_getN(0);
  @$pb.TagNumber(1)
  set detail($1.SessionDetail value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDetail() => $_has(0);
  @$pb.TagNumber(1)
  void clearDetail() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.SessionDetail ensureDetail() => $_ensure(0);

  @$pb.TagNumber(2)
  $fixnum.Int64 get snapshotSeq => $_getI64(1);
  @$pb.TagNumber(2)
  set snapshotSeq($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSnapshotSeq() => $_has(1);
  @$pb.TagNumber(2)
  void clearSnapshotSeq() => $_clearField(2);

  @$pb.TagNumber(3)
  $pb.PbList<Item> get items => $_getList(2);

  @$pb.TagNumber(4)
  $pb.PbList<$2.Approval> get pendingApprovals => $_getList(3);

  @$pb.TagNumber(5)
  QueueState get queue => $_getN(4);
  @$pb.TagNumber(5)
  set queue(QueueState value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasQueue() => $_has(4);
  @$pb.TagNumber(5)
  void clearQueue() => $_clearField(5);
  @$pb.TagNumber(5)
  QueueState ensureQueue() => $_ensure(4);

  @$pb.TagNumber(6)
  SessionDraft get draft => $_getN(5);
  @$pb.TagNumber(6)
  set draft(SessionDraft value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasDraft() => $_has(5);
  @$pb.TagNumber(6)
  void clearDraft() => $_clearField(6);
  @$pb.TagNumber(6)
  SessionDraft ensureDraft() => $_ensure(5);

  @$pb.TagNumber(7)
  $0.SubagentGraph get subagentGraph => $_getN(6);
  @$pb.TagNumber(7)
  set subagentGraph($0.SubagentGraph value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasSubagentGraph() => $_has(6);
  @$pb.TagNumber(7)
  void clearSubagentGraph() => $_clearField(7);
  @$pb.TagNumber(7)
  $0.SubagentGraph ensureSubagentGraph() => $_ensure(6);

  @$pb.TagNumber(8)
  $fixnum.Int64 get generatedAtMs => $_getI64(7);
  @$pb.TagNumber(8)
  set generatedAtMs($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasGeneratedAtMs() => $_has(7);
  @$pb.TagNumber(8)
  void clearGeneratedAtMs() => $_clearField(8);
}

/// ReplayComplete signals the exact boundary between historical catch-up events and live tailing.
class ReplayComplete extends $pb.GeneratedMessage {
  factory ReplayComplete({
    $core.String? sessionId,
    $fixnum.Int64? replayToSeq,
  }) {
    final result = ReplayComplete._();
    if (sessionId != null) result.sessionId = sessionId;
    if (replayToSeq != null) result.replayToSeq = replayToSeq;
    return result;
  }

  ReplayComplete._();

  factory ReplayComplete.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ReplayComplete()..mergeFromBuffer(data, registry);
  factory ReplayComplete.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ReplayComplete()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ReplayComplete',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ReplayComplete.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'replayToSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReplayComplete clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReplayComplete copyWith(void Function(ReplayComplete) updates) =>
      super.copyWith((message) => updates(message as ReplayComplete))
          as ReplayComplete;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ReplayComplete() / ReplayComplete.new instead')
  static ReplayComplete create() => ReplayComplete._();
  static $pb.GeneratedMessage $_createMessage() => ReplayComplete._();
  @$core.override
  ReplayComplete createEmptyInstance() => ReplayComplete._();
  @$core.pragma('dart2js:noInline')
  static ReplayComplete getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ReplayComplete>(
          ReplayComplete.$_createMessage);
  static ReplayComplete? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get replayToSeq => $_getI64(1);
  @$pb.TagNumber(2)
  set replayToSeq($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasReplayToSeq() => $_has(1);
  @$pb.TagNumber(2)
  void clearReplayToSeq() => $_clearField(2);
}

/// EventAck informs the gateway of the highest durably processed session seq and/or host projection rev.
class EventAck extends $pb.GeneratedMessage {
  factory EventAck({
    $core.String? sessionId,
    $fixnum.Int64? ackedSeq,
    $core.String? hostEpoch,
    $fixnum.Int64? hostAckedRev,
  }) {
    final result = EventAck._();
    if (sessionId != null) result.sessionId = sessionId;
    if (ackedSeq != null) result.ackedSeq = ackedSeq;
    if (hostEpoch != null) result.hostEpoch = hostEpoch;
    if (hostAckedRev != null) result.hostAckedRev = hostAckedRev;
    return result;
  }

  EventAck._();

  factory EventAck.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      EventAck()..mergeFromBuffer(data, registry);
  factory EventAck.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      EventAck()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'EventAck',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: EventAck.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'ackedSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOS(3, _omitFieldNames ? '' : 'hostEpoch')
    ..a<$fixnum.Int64>(
        4, _omitFieldNames ? '' : 'hostAckedRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EventAck clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EventAck copyWith(void Function(EventAck) updates) =>
      super.copyWith((message) => updates(message as EventAck)) as EventAck;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use EventAck() / EventAck.new instead')
  static EventAck create() => EventAck._();
  static $pb.GeneratedMessage $_createMessage() => EventAck._();
  @$core.override
  EventAck createEmptyInstance() => EventAck._();
  @$core.pragma('dart2js:noInline')
  static EventAck getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<EventAck>(EventAck.$_createMessage);
  static EventAck? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get ackedSeq => $_getI64(1);
  @$pb.TagNumber(2)
  set ackedSeq($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAckedSeq() => $_has(1);
  @$pb.TagNumber(2)
  void clearAckedSeq() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get hostEpoch => $_getSZ(2);
  @$pb.TagNumber(3)
  set hostEpoch($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasHostEpoch() => $_has(2);
  @$pb.TagNumber(3)
  void clearHostEpoch() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get hostAckedRev => $_getI64(3);
  @$pb.TagNumber(4)
  set hostAckedRev($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasHostAckedRev() => $_has(3);
  @$pb.TagNumber(4)
  void clearHostAckedRev() => $_clearField(4);
}

/// HostResume subscribes or resumes the durable host-wide projection stream from (host_epoch, after_rev).
class HostResume extends $pb.GeneratedMessage {
  factory HostResume({
    $core.String? hostEpoch,
    $fixnum.Int64? afterRev,
    $core.bool? includeArchived,
  }) {
    final result = HostResume._();
    if (hostEpoch != null) result.hostEpoch = hostEpoch;
    if (afterRev != null) result.afterRev = afterRev;
    if (includeArchived != null) result.includeArchived = includeArchived;
    return result;
  }

  HostResume._();

  factory HostResume.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      HostResume()..mergeFromBuffer(data, registry);
  factory HostResume.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      HostResume()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'HostResume',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: HostResume.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'hostEpoch')
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'afterRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOB(3, _omitFieldNames ? '' : 'includeArchived')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HostResume clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HostResume copyWith(void Function(HostResume) updates) =>
      super.copyWith((message) => updates(message as HostResume)) as HostResume;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use HostResume() / HostResume.new instead')
  static HostResume create() => HostResume._();
  static $pb.GeneratedMessage $_createMessage() => HostResume._();
  @$core.override
  HostResume createEmptyInstance() => HostResume._();
  @$core.pragma('dart2js:noInline')
  static HostResume getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<HostResume>(HostResume.$_createMessage);
  static HostResume? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get hostEpoch => $_getSZ(0);
  @$pb.TagNumber(1)
  set hostEpoch($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasHostEpoch() => $_has(0);
  @$pb.TagNumber(1)
  void clearHostEpoch() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get afterRev => $_getI64(1);
  @$pb.TagNumber(2)
  set afterRev($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAfterRev() => $_has(1);
  @$pb.TagNumber(2)
  void clearAfterRev() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get includeArchived => $_getBF(2);
  @$pb.TagNumber(3)
  set includeArchived($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasIncludeArchived() => $_has(2);
  @$pb.TagNumber(3)
  void clearIncludeArchived() => $_clearField(3);
}

/// DirectorySnapshot delivers the complete initial host mirror on first connect or after ResyncRequired.
class DirectorySnapshot extends $pb.GeneratedMessage {
  factory DirectorySnapshot({
    $core.String? hostEpoch,
    $fixnum.Int64? rev,
    $core.Iterable<$1.SessionRow>? sessions,
    $core.Iterable<$1.WorkspaceRow>? workspaces,
    $core.Iterable<$3.AccountRow>? accounts,
    $core.Iterable<$1.AgentRow>? agents,
    HostSummary? summary,
    $core.Iterable<HostNotification>? unreadNotifications,
    $core.Iterable<$1.AutomationJob>? automations,
    $fixnum.Int64? generatedAtMs,
    @$core.Deprecated('This field is deprecated.')
    $core.List<$core.int>? widgetSecret,
  }) {
    final result = DirectorySnapshot._();
    if (hostEpoch != null) result.hostEpoch = hostEpoch;
    if (rev != null) result.rev = rev;
    if (sessions != null) result.sessions.addAll(sessions);
    if (workspaces != null) result.workspaces.addAll(workspaces);
    if (accounts != null) result.accounts.addAll(accounts);
    if (agents != null) result.agents.addAll(agents);
    if (summary != null) result.summary = summary;
    if (unreadNotifications != null)
      result.unreadNotifications.addAll(unreadNotifications);
    if (automations != null) result.automations.addAll(automations);
    if (generatedAtMs != null) result.generatedAtMs = generatedAtMs;
    if (widgetSecret != null) result.widgetSecret = widgetSecret;
    return result;
  }

  DirectorySnapshot._();

  factory DirectorySnapshot.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DirectorySnapshot()..mergeFromBuffer(data, registry);
  factory DirectorySnapshot.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DirectorySnapshot()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DirectorySnapshot',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: DirectorySnapshot.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'hostEpoch')
    ..a<$fixnum.Int64>(2, _omitFieldNames ? '' : 'rev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..pPM<$1.SessionRow>(3, _omitFieldNames ? '' : 'sessions',
        subBuilder: $1.SessionRow.$_createMessage)
    ..pPM<$1.WorkspaceRow>(4, _omitFieldNames ? '' : 'workspaces',
        subBuilder: $1.WorkspaceRow.$_createMessage)
    ..pPM<$3.AccountRow>(5, _omitFieldNames ? '' : 'accounts',
        subBuilder: $3.AccountRow.$_createMessage)
    ..pPM<$1.AgentRow>(6, _omitFieldNames ? '' : 'agents',
        subBuilder: $1.AgentRow.$_createMessage)
    ..aOM<HostSummary>(7, _omitFieldNames ? '' : 'summary',
        subBuilder: HostSummary.$_createMessage)
    ..pPM<HostNotification>(8, _omitFieldNames ? '' : 'unreadNotifications',
        subBuilder: HostNotification.$_createMessage)
    ..pPM<$1.AutomationJob>(9, _omitFieldNames ? '' : 'automations',
        subBuilder: $1.AutomationJob.$_createMessage)
    ..aInt64(10, _omitFieldNames ? '' : 'generatedAtMs')
    ..a<$core.List<$core.int>>(
        11, _omitFieldNames ? '' : 'widgetSecret', $pb.PbFieldType.OY)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DirectorySnapshot clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DirectorySnapshot copyWith(void Function(DirectorySnapshot) updates) =>
      super.copyWith((message) => updates(message as DirectorySnapshot))
          as DirectorySnapshot;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use DirectorySnapshot() / DirectorySnapshot.new instead')
  static DirectorySnapshot create() => DirectorySnapshot._();
  static $pb.GeneratedMessage $_createMessage() => DirectorySnapshot._();
  @$core.override
  DirectorySnapshot createEmptyInstance() => DirectorySnapshot._();
  @$core.pragma('dart2js:noInline')
  static DirectorySnapshot getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<DirectorySnapshot>(
          DirectorySnapshot.$_createMessage);
  static DirectorySnapshot? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get hostEpoch => $_getSZ(0);
  @$pb.TagNumber(1)
  set hostEpoch($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasHostEpoch() => $_has(0);
  @$pb.TagNumber(1)
  void clearHostEpoch() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get rev => $_getI64(1);
  @$pb.TagNumber(2)
  set rev($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRev() => $_has(1);
  @$pb.TagNumber(2)
  void clearRev() => $_clearField(2);

  @$pb.TagNumber(3)
  $pb.PbList<$1.SessionRow> get sessions => $_getList(2);

  @$pb.TagNumber(4)
  $pb.PbList<$1.WorkspaceRow> get workspaces => $_getList(3);

  @$pb.TagNumber(5)
  $pb.PbList<$3.AccountRow> get accounts => $_getList(4);

  @$pb.TagNumber(6)
  $pb.PbList<$1.AgentRow> get agents => $_getList(5);

  @$pb.TagNumber(7)
  HostSummary get summary => $_getN(6);
  @$pb.TagNumber(7)
  set summary(HostSummary value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasSummary() => $_has(6);
  @$pb.TagNumber(7)
  void clearSummary() => $_clearField(7);
  @$pb.TagNumber(7)
  HostSummary ensureSummary() => $_ensure(6);

  @$pb.TagNumber(8)
  $pb.PbList<HostNotification> get unreadNotifications => $_getList(7);

  @$pb.TagNumber(9)
  $pb.PbList<$1.AutomationJob> get automations => $_getList(8);

  @$pb.TagNumber(10)
  $fixnum.Int64 get generatedAtMs => $_getI64(9);
  @$pb.TagNumber(10)
  set generatedAtMs($fixnum.Int64 value) => $_setInt64(9, value);
  @$pb.TagNumber(10)
  $core.bool hasGeneratedAtMs() => $_has(9);
  @$pb.TagNumber(10)
  void clearGeneratedAtMs() => $_clearField(10);

  /// Retired. Kept for wire compatibility.
  @$core.Deprecated('This field is deprecated.')
  @$pb.TagNumber(11)
  $core.List<$core.int> get widgetSecret => $_getN(10);
  @$core.Deprecated('This field is deprecated.')
  @$pb.TagNumber(11)
  set widgetSecret($core.List<$core.int> value) => $_setBytes(10, value);
  @$core.Deprecated('This field is deprecated.')
  @$pb.TagNumber(11)
  $core.bool hasWidgetSecret() => $_has(10);
  @$core.Deprecated('This field is deprecated.')
  @$pb.TagNumber(11)
  void clearWidgetSecret() => $_clearField(11);
}

/// DirectoryPatch carries incremental row-level directory mutations (thin ~200B SessionRows).
class DirectoryPatch extends $pb.GeneratedMessage {
  factory DirectoryPatch({
    $core.Iterable<$1.SessionRow>? upsertedSessions,
    $core.Iterable<$core.String>? removedSessionIds,
    $core.Iterable<$1.WorkspaceRow>? upsertedWorkspaces,
    $core.Iterable<$core.String>? removedWorkspaceIds,
  }) {
    final result = DirectoryPatch._();
    if (upsertedSessions != null)
      result.upsertedSessions.addAll(upsertedSessions);
    if (removedSessionIds != null)
      result.removedSessionIds.addAll(removedSessionIds);
    if (upsertedWorkspaces != null)
      result.upsertedWorkspaces.addAll(upsertedWorkspaces);
    if (removedWorkspaceIds != null)
      result.removedWorkspaceIds.addAll(removedWorkspaceIds);
    return result;
  }

  DirectoryPatch._();

  factory DirectoryPatch.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DirectoryPatch()..mergeFromBuffer(data, registry);
  factory DirectoryPatch.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DirectoryPatch()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DirectoryPatch',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: DirectoryPatch.$_createMessage)
    ..pPM<$1.SessionRow>(1, _omitFieldNames ? '' : 'upsertedSessions',
        subBuilder: $1.SessionRow.$_createMessage)
    ..pPS(2, _omitFieldNames ? '' : 'removedSessionIds')
    ..pPM<$1.WorkspaceRow>(3, _omitFieldNames ? '' : 'upsertedWorkspaces',
        subBuilder: $1.WorkspaceRow.$_createMessage)
    ..pPS(4, _omitFieldNames ? '' : 'removedWorkspaceIds')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DirectoryPatch clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DirectoryPatch copyWith(void Function(DirectoryPatch) updates) =>
      super.copyWith((message) => updates(message as DirectoryPatch))
          as DirectoryPatch;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use DirectoryPatch() / DirectoryPatch.new instead')
  static DirectoryPatch create() => DirectoryPatch._();
  static $pb.GeneratedMessage $_createMessage() => DirectoryPatch._();
  @$core.override
  DirectoryPatch createEmptyInstance() => DirectoryPatch._();
  @$core.pragma('dart2js:noInline')
  static DirectoryPatch getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<DirectoryPatch>(
          DirectoryPatch.$_createMessage);
  static DirectoryPatch? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$1.SessionRow> get upsertedSessions => $_getList(0);

  @$pb.TagNumber(2)
  $pb.PbList<$core.String> get removedSessionIds => $_getList(1);

  @$pb.TagNumber(3)
  $pb.PbList<$1.WorkspaceRow> get upsertedWorkspaces => $_getList(2);

  @$pb.TagNumber(4)
  $pb.PbList<$core.String> get removedWorkspaceIds => $_getList(3);
}

/// AccountsPatch carries incremental updates to provider account profiles and quota snapshots.
class AccountsPatch extends $pb.GeneratedMessage {
  factory AccountsPatch({
    $core.Iterable<$3.AccountRow>? upsertedAccounts,
    $core.Iterable<$core.String>? removedAccountIds,
  }) {
    final result = AccountsPatch._();
    if (upsertedAccounts != null)
      result.upsertedAccounts.addAll(upsertedAccounts);
    if (removedAccountIds != null)
      result.removedAccountIds.addAll(removedAccountIds);
    return result;
  }

  AccountsPatch._();

  factory AccountsPatch.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AccountsPatch()..mergeFromBuffer(data, registry);
  factory AccountsPatch.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AccountsPatch()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AccountsPatch',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AccountsPatch.$_createMessage)
    ..pPM<$3.AccountRow>(1, _omitFieldNames ? '' : 'upsertedAccounts',
        subBuilder: $3.AccountRow.$_createMessage)
    ..pPS(2, _omitFieldNames ? '' : 'removedAccountIds')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AccountsPatch clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AccountsPatch copyWith(void Function(AccountsPatch) updates) =>
      super.copyWith((message) => updates(message as AccountsPatch))
          as AccountsPatch;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AccountsPatch() / AccountsPatch.new instead')
  static AccountsPatch create() => AccountsPatch._();
  static $pb.GeneratedMessage $_createMessage() => AccountsPatch._();
  @$core.override
  AccountsPatch createEmptyInstance() => AccountsPatch._();
  @$core.pragma('dart2js:noInline')
  static AccountsPatch getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<AccountsPatch>(
          AccountsPatch.$_createMessage);
  static AccountsPatch? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$3.AccountRow> get upsertedAccounts => $_getList(0);

  @$pb.TagNumber(2)
  $pb.PbList<$core.String> get removedAccountIds => $_getList(1);
}

/// AgentsPatch carries runtime availability, default account, and capability updates for drivers.
class AgentsPatch extends $pb.GeneratedMessage {
  factory AgentsPatch({
    $core.Iterable<$1.AgentRow>? upsertedAgents,
  }) {
    final result = AgentsPatch._();
    if (upsertedAgents != null) result.upsertedAgents.addAll(upsertedAgents);
    return result;
  }

  AgentsPatch._();

  factory AgentsPatch.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentsPatch()..mergeFromBuffer(data, registry);
  factory AgentsPatch.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentsPatch()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AgentsPatch',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AgentsPatch.$_createMessage)
    ..pPM<$1.AgentRow>(1, _omitFieldNames ? '' : 'upsertedAgents',
        subBuilder: $1.AgentRow.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentsPatch clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentsPatch copyWith(void Function(AgentsPatch) updates) =>
      super.copyWith((message) => updates(message as AgentsPatch))
          as AgentsPatch;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AgentsPatch() / AgentsPatch.new instead')
  static AgentsPatch create() => AgentsPatch._();
  static $pb.GeneratedMessage $_createMessage() => AgentsPatch._();
  @$core.override
  AgentsPatch createEmptyInstance() => AgentsPatch._();
  @$core.pragma('dart2js:noInline')
  static AgentsPatch getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<AgentsPatch>(
          AgentsPatch.$_createMessage);
  static AgentsPatch? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$1.AgentRow> get upsertedAgents => $_getList(0);
}

/// HostSummary is a compact (<=1KB, 1s-throttled) pre-computed digest for Android home widgets and PC trays.
class HostSummary extends $pb.GeneratedMessage {
  factory HostSummary({
    $core.int? runningCount,
    $core.int? waitingApprovalCount,
    $core.int? errorCount,
    $core.int? queueTotal,
    $core.Iterable<$1.SessionRow>? topRows,
    $core.String? quotaSummaryLine,
    $core.Iterable<$3.AccountBrief>? accounts,
    $fixnum.Int64? updatedAtMs,
  }) {
    final result = HostSummary._();
    if (runningCount != null) result.runningCount = runningCount;
    if (waitingApprovalCount != null)
      result.waitingApprovalCount = waitingApprovalCount;
    if (errorCount != null) result.errorCount = errorCount;
    if (queueTotal != null) result.queueTotal = queueTotal;
    if (topRows != null) result.topRows.addAll(topRows);
    if (quotaSummaryLine != null) result.quotaSummaryLine = quotaSummaryLine;
    if (accounts != null) result.accounts.addAll(accounts);
    if (updatedAtMs != null) result.updatedAtMs = updatedAtMs;
    return result;
  }

  HostSummary._();

  factory HostSummary.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      HostSummary()..mergeFromBuffer(data, registry);
  factory HostSummary.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      HostSummary()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'HostSummary',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: HostSummary.$_createMessage)
    ..aI(1, _omitFieldNames ? '' : 'runningCount')
    ..aI(2, _omitFieldNames ? '' : 'waitingApprovalCount')
    ..aI(3, _omitFieldNames ? '' : 'errorCount')
    ..aI(4, _omitFieldNames ? '' : 'queueTotal')
    ..pPM<$1.SessionRow>(5, _omitFieldNames ? '' : 'topRows',
        subBuilder: $1.SessionRow.$_createMessage)
    ..aOS(6, _omitFieldNames ? '' : 'quotaSummaryLine')
    ..pPM<$3.AccountBrief>(7, _omitFieldNames ? '' : 'accounts',
        subBuilder: $3.AccountBrief.$_createMessage)
    ..aInt64(8, _omitFieldNames ? '' : 'updatedAtMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HostSummary clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HostSummary copyWith(void Function(HostSummary) updates) =>
      super.copyWith((message) => updates(message as HostSummary))
          as HostSummary;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use HostSummary() / HostSummary.new instead')
  static HostSummary create() => HostSummary._();
  static $pb.GeneratedMessage $_createMessage() => HostSummary._();
  @$core.override
  HostSummary createEmptyInstance() => HostSummary._();
  @$core.pragma('dart2js:noInline')
  static HostSummary getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<HostSummary>(
          HostSummary.$_createMessage);
  static HostSummary? _defaultInstance;

  @$pb.TagNumber(1)
  $core.int get runningCount => $_getIZ(0);
  @$pb.TagNumber(1)
  set runningCount($core.int value) => $_setSignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRunningCount() => $_has(0);
  @$pb.TagNumber(1)
  void clearRunningCount() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.int get waitingApprovalCount => $_getIZ(1);
  @$pb.TagNumber(2)
  set waitingApprovalCount($core.int value) => $_setSignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasWaitingApprovalCount() => $_has(1);
  @$pb.TagNumber(2)
  void clearWaitingApprovalCount() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get errorCount => $_getIZ(2);
  @$pb.TagNumber(3)
  set errorCount($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasErrorCount() => $_has(2);
  @$pb.TagNumber(3)
  void clearErrorCount() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.int get queueTotal => $_getIZ(3);
  @$pb.TagNumber(4)
  set queueTotal($core.int value) => $_setSignedInt32(3, value);
  @$pb.TagNumber(4)
  $core.bool hasQueueTotal() => $_has(3);
  @$pb.TagNumber(4)
  void clearQueueTotal() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<$1.SessionRow> get topRows => $_getList(4);

  @$pb.TagNumber(6)
  $core.String get quotaSummaryLine => $_getSZ(5);
  @$pb.TagNumber(6)
  set quotaSummaryLine($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasQuotaSummaryLine() => $_has(5);
  @$pb.TagNumber(6)
  void clearQuotaSummaryLine() => $_clearField(6);

  @$pb.TagNumber(7)
  $pb.PbList<$3.AccountBrief> get accounts => $_getList(6);

  @$pb.TagNumber(8)
  $fixnum.Int64 get updatedAtMs => $_getI64(7);
  @$pb.TagNumber(8)
  set updatedAtMs($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasUpdatedAtMs() => $_has(7);
  @$pb.TagNumber(8)
  void clearUpdatedAtMs() => $_clearField(8);
}

/// HostNotification is broadcast to all connected devices; each client locally decides OS banner
/// suppression when its own foreground screen is viewing session_id, and syncs reads via AckNotification.
class HostNotification extends $pb.GeneratedMessage {
  factory HostNotification({
    $core.String? notifId,
    NotificationKind? kind,
    $core.String? sessionId,
    $core.String? title,
    $core.String? body,
    $core.String? collapseKey,
    $core.bool? highPriority,
    $3.AccountSwitchSuggestion? switchAccountSuggestion,
    $fixnum.Int64? createdAtMs,
    $core.bool? acked,
  }) {
    final result = HostNotification._();
    if (notifId != null) result.notifId = notifId;
    if (kind != null) result.kind = kind;
    if (sessionId != null) result.sessionId = sessionId;
    if (title != null) result.title = title;
    if (body != null) result.body = body;
    if (collapseKey != null) result.collapseKey = collapseKey;
    if (highPriority != null) result.highPriority = highPriority;
    if (switchAccountSuggestion != null)
      result.switchAccountSuggestion = switchAccountSuggestion;
    if (createdAtMs != null) result.createdAtMs = createdAtMs;
    if (acked != null) result.acked = acked;
    return result;
  }

  HostNotification._();

  factory HostNotification.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      HostNotification()..mergeFromBuffer(data, registry);
  factory HostNotification.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      HostNotification()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'HostNotification',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: HostNotification.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'notifId')
    ..aE<NotificationKind>(2, _omitFieldNames ? '' : 'kind',
        enumValues: NotificationKind.values)
    ..aOS(3, _omitFieldNames ? '' : 'sessionId')
    ..aOS(4, _omitFieldNames ? '' : 'title')
    ..aOS(5, _omitFieldNames ? '' : 'body')
    ..aOS(6, _omitFieldNames ? '' : 'collapseKey')
    ..aOB(7, _omitFieldNames ? '' : 'highPriority')
    ..aOM<$3.AccountSwitchSuggestion>(
        8, _omitFieldNames ? '' : 'switchAccountSuggestion',
        subBuilder: $3.AccountSwitchSuggestion.$_createMessage)
    ..aInt64(9, _omitFieldNames ? '' : 'createdAtMs')
    ..aOB(10, _omitFieldNames ? '' : 'acked')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HostNotification clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HostNotification copyWith(void Function(HostNotification) updates) =>
      super.copyWith((message) => updates(message as HostNotification))
          as HostNotification;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use HostNotification() / HostNotification.new instead')
  static HostNotification create() => HostNotification._();
  static $pb.GeneratedMessage $_createMessage() => HostNotification._();
  @$core.override
  HostNotification createEmptyInstance() => HostNotification._();
  @$core.pragma('dart2js:noInline')
  static HostNotification getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<HostNotification>(
          HostNotification.$_createMessage);
  static HostNotification? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get notifId => $_getSZ(0);
  @$pb.TagNumber(1)
  set notifId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasNotifId() => $_has(0);
  @$pb.TagNumber(1)
  void clearNotifId() => $_clearField(1);

  @$pb.TagNumber(2)
  NotificationKind get kind => $_getN(1);
  @$pb.TagNumber(2)
  set kind(NotificationKind value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasKind() => $_has(1);
  @$pb.TagNumber(2)
  void clearKind() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get sessionId => $_getSZ(2);
  @$pb.TagNumber(3)
  set sessionId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSessionId() => $_has(2);
  @$pb.TagNumber(3)
  void clearSessionId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get title => $_getSZ(3);
  @$pb.TagNumber(4)
  set title($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTitle() => $_has(3);
  @$pb.TagNumber(4)
  void clearTitle() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get body => $_getSZ(4);
  @$pb.TagNumber(5)
  set body($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasBody() => $_has(4);
  @$pb.TagNumber(5)
  void clearBody() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get collapseKey => $_getSZ(5);
  @$pb.TagNumber(6)
  set collapseKey($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasCollapseKey() => $_has(5);
  @$pb.TagNumber(6)
  void clearCollapseKey() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.bool get highPriority => $_getBF(6);
  @$pb.TagNumber(7)
  set highPriority($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasHighPriority() => $_has(6);
  @$pb.TagNumber(7)
  void clearHighPriority() => $_clearField(7);

  @$pb.TagNumber(8)
  $3.AccountSwitchSuggestion get switchAccountSuggestion => $_getN(7);
  @$pb.TagNumber(8)
  set switchAccountSuggestion($3.AccountSwitchSuggestion value) =>
      $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasSwitchAccountSuggestion() => $_has(7);
  @$pb.TagNumber(8)
  void clearSwitchAccountSuggestion() => $_clearField(8);
  @$pb.TagNumber(8)
  $3.AccountSwitchSuggestion ensureSwitchAccountSuggestion() => $_ensure(7);

  @$pb.TagNumber(9)
  $fixnum.Int64 get createdAtMs => $_getI64(8);
  @$pb.TagNumber(9)
  set createdAtMs($fixnum.Int64 value) => $_setInt64(8, value);
  @$pb.TagNumber(9)
  $core.bool hasCreatedAtMs() => $_has(8);
  @$pb.TagNumber(9)
  void clearCreatedAtMs() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.bool get acked => $_getBF(9);
  @$pb.TagNumber(10)
  set acked($core.bool value) => $_setBool(9, value);
  @$pb.TagNumber(10)
  $core.bool hasAcked() => $_has(9);
  @$pb.TagNumber(10)
  void clearAcked() => $_clearField(10);
}

/// NotificationAckedEvent synchronizes read/dismissed notification state across all paired devices.
class NotificationAckedEvent extends $pb.GeneratedMessage {
  factory NotificationAckedEvent({
    $core.String? notifId,
    $core.String? sessionId,
    $core.bool? ackedAllForSession,
    $core.String? ackedByDeviceId,
    $fixnum.Int64? ackedAtMs,
  }) {
    final result = NotificationAckedEvent._();
    if (notifId != null) result.notifId = notifId;
    if (sessionId != null) result.sessionId = sessionId;
    if (ackedAllForSession != null)
      result.ackedAllForSession = ackedAllForSession;
    if (ackedByDeviceId != null) result.ackedByDeviceId = ackedByDeviceId;
    if (ackedAtMs != null) result.ackedAtMs = ackedAtMs;
    return result;
  }

  NotificationAckedEvent._();

  factory NotificationAckedEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      NotificationAckedEvent()..mergeFromBuffer(data, registry);
  factory NotificationAckedEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      NotificationAckedEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'NotificationAckedEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: NotificationAckedEvent.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'notifId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aOB(3, _omitFieldNames ? '' : 'ackedAllForSession')
    ..aOS(4, _omitFieldNames ? '' : 'ackedByDeviceId')
    ..aInt64(5, _omitFieldNames ? '' : 'ackedAtMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  NotificationAckedEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  NotificationAckedEvent copyWith(
          void Function(NotificationAckedEvent) updates) =>
      super.copyWith((message) => updates(message as NotificationAckedEvent))
          as NotificationAckedEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use NotificationAckedEvent() / NotificationAckedEvent.new instead')
  static NotificationAckedEvent create() => NotificationAckedEvent._();
  static $pb.GeneratedMessage $_createMessage() => NotificationAckedEvent._();
  @$core.override
  NotificationAckedEvent createEmptyInstance() => NotificationAckedEvent._();
  @$core.pragma('dart2js:noInline')
  static NotificationAckedEvent getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<NotificationAckedEvent>(
          NotificationAckedEvent.$_createMessage);
  static NotificationAckedEvent? _defaultInstance;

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
  $core.bool get ackedAllForSession => $_getBF(2);
  @$pb.TagNumber(3)
  set ackedAllForSession($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAckedAllForSession() => $_has(2);
  @$pb.TagNumber(3)
  void clearAckedAllForSession() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get ackedByDeviceId => $_getSZ(3);
  @$pb.TagNumber(4)
  set ackedByDeviceId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAckedByDeviceId() => $_has(3);
  @$pb.TagNumber(4)
  void clearAckedByDeviceId() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get ackedAtMs => $_getI64(4);
  @$pb.TagNumber(5)
  set ackedAtMs($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAckedAtMs() => $_has(4);
  @$pb.TagNumber(5)
  void clearAckedAtMs() => $_clearField(5);
}

/// AccountLoginUpdatedEvent streams asynchronous state transitions for an interactive account login flow.
class AccountLoginUpdatedEvent extends $pb.GeneratedMessage {
  factory AccountLoginUpdatedEvent({
    $3.AccountLoginChallenge? challenge,
  }) {
    final result = AccountLoginUpdatedEvent._();
    if (challenge != null) result.challenge = challenge;
    return result;
  }

  AccountLoginUpdatedEvent._();

  factory AccountLoginUpdatedEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AccountLoginUpdatedEvent()..mergeFromBuffer(data, registry);
  factory AccountLoginUpdatedEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AccountLoginUpdatedEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AccountLoginUpdatedEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AccountLoginUpdatedEvent.$_createMessage)
    ..aOM<$3.AccountLoginChallenge>(1, _omitFieldNames ? '' : 'challenge',
        subBuilder: $3.AccountLoginChallenge.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AccountLoginUpdatedEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AccountLoginUpdatedEvent copyWith(
          void Function(AccountLoginUpdatedEvent) updates) =>
      super.copyWith((message) => updates(message as AccountLoginUpdatedEvent))
          as AccountLoginUpdatedEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AccountLoginUpdatedEvent() / AccountLoginUpdatedEvent.new instead')
  static AccountLoginUpdatedEvent create() => AccountLoginUpdatedEvent._();
  static $pb.GeneratedMessage $_createMessage() => AccountLoginUpdatedEvent._();
  @$core.override
  AccountLoginUpdatedEvent createEmptyInstance() =>
      AccountLoginUpdatedEvent._();
  @$core.pragma('dart2js:noInline')
  static AccountLoginUpdatedEvent getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AccountLoginUpdatedEvent>(
          AccountLoginUpdatedEvent.$_createMessage);
  static AccountLoginUpdatedEvent? _defaultInstance;

  @$pb.TagNumber(1)
  $3.AccountLoginChallenge get challenge => $_getN(0);
  @$pb.TagNumber(1)
  set challenge($3.AccountLoginChallenge value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasChallenge() => $_has(0);
  @$pb.TagNumber(1)
  void clearChallenge() => $_clearField(1);
  @$pb.TagNumber(1)
  $3.AccountLoginChallenge ensureChallenge() => $_ensure(0);
}

/// SubagentGraphUpdatedEvent pushes updated multi-agent collaboration topology snapshots.
class SubagentGraphUpdatedEvent extends $pb.GeneratedMessage {
  factory SubagentGraphUpdatedEvent({
    $0.SubagentGraph? graph,
  }) {
    final result = SubagentGraphUpdatedEvent._();
    if (graph != null) result.graph = graph;
    return result;
  }

  SubagentGraphUpdatedEvent._();

  factory SubagentGraphUpdatedEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubagentGraphUpdatedEvent()..mergeFromBuffer(data, registry);
  factory SubagentGraphUpdatedEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubagentGraphUpdatedEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SubagentGraphUpdatedEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SubagentGraphUpdatedEvent.$_createMessage)
    ..aOM<$0.SubagentGraph>(1, _omitFieldNames ? '' : 'graph',
        subBuilder: $0.SubagentGraph.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubagentGraphUpdatedEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubagentGraphUpdatedEvent copyWith(
          void Function(SubagentGraphUpdatedEvent) updates) =>
      super.copyWith((message) => updates(message as SubagentGraphUpdatedEvent))
          as SubagentGraphUpdatedEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SubagentGraphUpdatedEvent() / SubagentGraphUpdatedEvent.new instead')
  static SubagentGraphUpdatedEvent create() => SubagentGraphUpdatedEvent._();
  static $pb.GeneratedMessage $_createMessage() =>
      SubagentGraphUpdatedEvent._();
  @$core.override
  SubagentGraphUpdatedEvent createEmptyInstance() =>
      SubagentGraphUpdatedEvent._();
  @$core.pragma('dart2js:noInline')
  static SubagentGraphUpdatedEvent getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SubagentGraphUpdatedEvent>(
          SubagentGraphUpdatedEvent.$_createMessage);
  static SubagentGraphUpdatedEvent? _defaultInstance;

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

/// AutomationUpdatedEvent pushes status updates for host-level automation jobs.
class AutomationUpdatedEvent extends $pb.GeneratedMessage {
  factory AutomationUpdatedEvent({
    $1.AutomationJob? job,
  }) {
    final result = AutomationUpdatedEvent._();
    if (job != null) result.job = job;
    return result;
  }

  AutomationUpdatedEvent._();

  factory AutomationUpdatedEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AutomationUpdatedEvent()..mergeFromBuffer(data, registry);
  factory AutomationUpdatedEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AutomationUpdatedEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AutomationUpdatedEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AutomationUpdatedEvent.$_createMessage)
    ..aOM<$1.AutomationJob>(1, _omitFieldNames ? '' : 'job',
        subBuilder: $1.AutomationJob.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AutomationUpdatedEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AutomationUpdatedEvent copyWith(
          void Function(AutomationUpdatedEvent) updates) =>
      super.copyWith((message) => updates(message as AutomationUpdatedEvent))
          as AutomationUpdatedEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AutomationUpdatedEvent() / AutomationUpdatedEvent.new instead')
  static AutomationUpdatedEvent create() => AutomationUpdatedEvent._();
  static $pb.GeneratedMessage $_createMessage() => AutomationUpdatedEvent._();
  @$core.override
  AutomationUpdatedEvent createEmptyInstance() => AutomationUpdatedEvent._();
  @$core.pragma('dart2js:noInline')
  static AutomationUpdatedEvent getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AutomationUpdatedEvent>(
          AutomationUpdatedEvent.$_createMessage);
  static AutomationUpdatedEvent? _defaultInstance;

  @$pb.TagNumber(1)
  $1.AutomationJob get job => $_getN(0);
  @$pb.TagNumber(1)
  set job($1.AutomationJob value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasJob() => $_has(0);
  @$pb.TagNumber(1)
  void clearJob() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.AutomationJob ensureJob() => $_ensure(0);
}

/// ApprovalUpdatedEvent pushes cross-session approval mutations regardless of which session is open.
class ApprovalUpdatedEvent extends $pb.GeneratedMessage {
  factory ApprovalUpdatedEvent({
    $2.Approval? approval,
    $core.int? sessionPendingCount,
    $core.int? hostPendingCount,
  }) {
    final result = ApprovalUpdatedEvent._();
    if (approval != null) result.approval = approval;
    if (sessionPendingCount != null)
      result.sessionPendingCount = sessionPendingCount;
    if (hostPendingCount != null) result.hostPendingCount = hostPendingCount;
    return result;
  }

  ApprovalUpdatedEvent._();

  factory ApprovalUpdatedEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApprovalUpdatedEvent()..mergeFromBuffer(data, registry);
  factory ApprovalUpdatedEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApprovalUpdatedEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ApprovalUpdatedEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ApprovalUpdatedEvent.$_createMessage)
    ..aOM<$2.Approval>(1, _omitFieldNames ? '' : 'approval',
        subBuilder: $2.Approval.$_createMessage)
    ..aI(2, _omitFieldNames ? '' : 'sessionPendingCount')
    ..aI(3, _omitFieldNames ? '' : 'hostPendingCount')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApprovalUpdatedEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApprovalUpdatedEvent copyWith(void Function(ApprovalUpdatedEvent) updates) =>
      super.copyWith((message) => updates(message as ApprovalUpdatedEvent))
          as ApprovalUpdatedEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ApprovalUpdatedEvent() / ApprovalUpdatedEvent.new instead')
  static ApprovalUpdatedEvent create() => ApprovalUpdatedEvent._();
  static $pb.GeneratedMessage $_createMessage() => ApprovalUpdatedEvent._();
  @$core.override
  ApprovalUpdatedEvent createEmptyInstance() => ApprovalUpdatedEvent._();
  @$core.pragma('dart2js:noInline')
  static ApprovalUpdatedEvent getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ApprovalUpdatedEvent>(
          ApprovalUpdatedEvent.$_createMessage);
  static ApprovalUpdatedEvent? _defaultInstance;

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
  $core.int get sessionPendingCount => $_getIZ(1);
  @$pb.TagNumber(2)
  set sessionPendingCount($core.int value) => $_setSignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionPendingCount() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionPendingCount() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get hostPendingCount => $_getIZ(2);
  @$pb.TagNumber(3)
  set hostPendingCount($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasHostPendingCount() => $_has(2);
  @$pb.TagNumber(3)
  void clearHostPendingCount() => $_clearField(3);
}

/// ResyncRequired informs a client that its host_epoch changed or after_rev fell out of retention;
/// clients clear their L2 mirror and ingest the immediately following DirectorySnapshot.
class ResyncRequired extends $pb.GeneratedMessage {
  factory ResyncRequired({
    $core.String? hostEpoch,
    $fixnum.Int64? currentRev,
    $core.String? reason,
  }) {
    final result = ResyncRequired._();
    if (hostEpoch != null) result.hostEpoch = hostEpoch;
    if (currentRev != null) result.currentRev = currentRev;
    if (reason != null) result.reason = reason;
    return result;
  }

  ResyncRequired._();

  factory ResyncRequired.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ResyncRequired()..mergeFromBuffer(data, registry);
  factory ResyncRequired.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ResyncRequired()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ResyncRequired',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ResyncRequired.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'hostEpoch')
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'currentRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOS(3, _omitFieldNames ? '' : 'reason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResyncRequired clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResyncRequired copyWith(void Function(ResyncRequired) updates) =>
      super.copyWith((message) => updates(message as ResyncRequired))
          as ResyncRequired;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ResyncRequired() / ResyncRequired.new instead')
  static ResyncRequired create() => ResyncRequired._();
  static $pb.GeneratedMessage $_createMessage() => ResyncRequired._();
  @$core.override
  ResyncRequired createEmptyInstance() => ResyncRequired._();
  @$core.pragma('dart2js:noInline')
  static ResyncRequired getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ResyncRequired>(
          ResyncRequired.$_createMessage);
  static ResyncRequired? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get hostEpoch => $_getSZ(0);
  @$pb.TagNumber(1)
  set hostEpoch($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasHostEpoch() => $_has(0);
  @$pb.TagNumber(1)
  void clearHostEpoch() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get currentRev => $_getI64(1);
  @$pb.TagNumber(2)
  set currentRev($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCurrentRev() => $_has(1);
  @$pb.TagNumber(2)
  void clearCurrentRev() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get reason => $_getSZ(2);
  @$pb.TagNumber(3)
  set reason($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasReason() => $_has(2);
  @$pb.TagNumber(3)
  void clearReason() => $_clearField(3);
}

enum HostDelta_Body {
  directorySnapshot,
  directory,
  accounts,
  agents,
  summary,
  notification,
  notificationAcked,
  accountLoginUpdated,
  subagentGraph,
  automation,
  approval,
  resync,
  notSet
}

/// HostDelta is one ordered frame on the durable host-wide projection log keyed by (host_epoch, rev).
class HostDelta extends $pb.GeneratedMessage {
  factory HostDelta({
    $core.String? hostEpoch,
    $fixnum.Int64? rev,
    $fixnum.Int64? tsMs,
    DirectorySnapshot? directorySnapshot,
    DirectoryPatch? directory,
    AccountsPatch? accounts,
    AgentsPatch? agents,
    HostSummary? summary,
    HostNotification? notification,
    NotificationAckedEvent? notificationAcked,
    AccountLoginUpdatedEvent? accountLoginUpdated,
    SubagentGraphUpdatedEvent? subagentGraph,
    AutomationUpdatedEvent? automation,
    ApprovalUpdatedEvent? approval,
    ResyncRequired? resync,
  }) {
    final result = HostDelta._();
    if (hostEpoch != null) result.hostEpoch = hostEpoch;
    if (rev != null) result.rev = rev;
    if (tsMs != null) result.tsMs = tsMs;
    if (directorySnapshot != null) result.directorySnapshot = directorySnapshot;
    if (directory != null) result.directory = directory;
    if (accounts != null) result.accounts = accounts;
    if (agents != null) result.agents = agents;
    if (summary != null) result.summary = summary;
    if (notification != null) result.notification = notification;
    if (notificationAcked != null) result.notificationAcked = notificationAcked;
    if (accountLoginUpdated != null)
      result.accountLoginUpdated = accountLoginUpdated;
    if (subagentGraph != null) result.subagentGraph = subagentGraph;
    if (automation != null) result.automation = automation;
    if (approval != null) result.approval = approval;
    if (resync != null) result.resync = resync;
    return result;
  }

  HostDelta._();

  factory HostDelta.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      HostDelta()..mergeFromBuffer(data, registry);
  factory HostDelta.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      HostDelta()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, HostDelta_Body> _HostDelta_BodyByTag = {
    10: HostDelta_Body.directorySnapshot,
    11: HostDelta_Body.directory,
    12: HostDelta_Body.accounts,
    13: HostDelta_Body.agents,
    14: HostDelta_Body.summary,
    15: HostDelta_Body.notification,
    16: HostDelta_Body.notificationAcked,
    17: HostDelta_Body.accountLoginUpdated,
    18: HostDelta_Body.subagentGraph,
    19: HostDelta_Body.automation,
    20: HostDelta_Body.approval,
    21: HostDelta_Body.resync,
    0: HostDelta_Body.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'HostDelta',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: HostDelta.$_createMessage)
    ..oo(0, [10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21])
    ..aOS(1, _omitFieldNames ? '' : 'hostEpoch')
    ..a<$fixnum.Int64>(2, _omitFieldNames ? '' : 'rev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aInt64(3, _omitFieldNames ? '' : 'tsMs')
    ..aOM<DirectorySnapshot>(10, _omitFieldNames ? '' : 'directorySnapshot',
        subBuilder: DirectorySnapshot.$_createMessage)
    ..aOM<DirectoryPatch>(11, _omitFieldNames ? '' : 'directory',
        subBuilder: DirectoryPatch.$_createMessage)
    ..aOM<AccountsPatch>(12, _omitFieldNames ? '' : 'accounts',
        subBuilder: AccountsPatch.$_createMessage)
    ..aOM<AgentsPatch>(13, _omitFieldNames ? '' : 'agents',
        subBuilder: AgentsPatch.$_createMessage)
    ..aOM<HostSummary>(14, _omitFieldNames ? '' : 'summary',
        subBuilder: HostSummary.$_createMessage)
    ..aOM<HostNotification>(15, _omitFieldNames ? '' : 'notification',
        subBuilder: HostNotification.$_createMessage)
    ..aOM<NotificationAckedEvent>(
        16, _omitFieldNames ? '' : 'notificationAcked',
        subBuilder: NotificationAckedEvent.$_createMessage)
    ..aOM<AccountLoginUpdatedEvent>(
        17, _omitFieldNames ? '' : 'accountLoginUpdated',
        subBuilder: AccountLoginUpdatedEvent.$_createMessage)
    ..aOM<SubagentGraphUpdatedEvent>(18, _omitFieldNames ? '' : 'subagentGraph',
        subBuilder: SubagentGraphUpdatedEvent.$_createMessage)
    ..aOM<AutomationUpdatedEvent>(19, _omitFieldNames ? '' : 'automation',
        subBuilder: AutomationUpdatedEvent.$_createMessage)
    ..aOM<ApprovalUpdatedEvent>(20, _omitFieldNames ? '' : 'approval',
        subBuilder: ApprovalUpdatedEvent.$_createMessage)
    ..aOM<ResyncRequired>(21, _omitFieldNames ? '' : 'resync',
        subBuilder: ResyncRequired.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HostDelta clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HostDelta copyWith(void Function(HostDelta) updates) =>
      super.copyWith((message) => updates(message as HostDelta)) as HostDelta;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use HostDelta() / HostDelta.new instead')
  static HostDelta create() => HostDelta._();
  static $pb.GeneratedMessage $_createMessage() => HostDelta._();
  @$core.override
  HostDelta createEmptyInstance() => HostDelta._();
  @$core.pragma('dart2js:noInline')
  static HostDelta getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<HostDelta>(HostDelta.$_createMessage);
  static HostDelta? _defaultInstance;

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
  HostDelta_Body whichBody() => _HostDelta_BodyByTag[$_whichOneof(0)]!;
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
  void clearBody() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  $core.String get hostEpoch => $_getSZ(0);
  @$pb.TagNumber(1)
  set hostEpoch($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasHostEpoch() => $_has(0);
  @$pb.TagNumber(1)
  void clearHostEpoch() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get rev => $_getI64(1);
  @$pb.TagNumber(2)
  set rev($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRev() => $_has(1);
  @$pb.TagNumber(2)
  void clearRev() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get tsMs => $_getI64(2);
  @$pb.TagNumber(3)
  set tsMs($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTsMs() => $_has(2);
  @$pb.TagNumber(3)
  void clearTsMs() => $_clearField(3);

  @$pb.TagNumber(10)
  DirectorySnapshot get directorySnapshot => $_getN(3);
  @$pb.TagNumber(10)
  set directorySnapshot(DirectorySnapshot value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasDirectorySnapshot() => $_has(3);
  @$pb.TagNumber(10)
  void clearDirectorySnapshot() => $_clearField(10);
  @$pb.TagNumber(10)
  DirectorySnapshot ensureDirectorySnapshot() => $_ensure(3);

  @$pb.TagNumber(11)
  DirectoryPatch get directory => $_getN(4);
  @$pb.TagNumber(11)
  set directory(DirectoryPatch value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasDirectory() => $_has(4);
  @$pb.TagNumber(11)
  void clearDirectory() => $_clearField(11);
  @$pb.TagNumber(11)
  DirectoryPatch ensureDirectory() => $_ensure(4);

  @$pb.TagNumber(12)
  AccountsPatch get accounts => $_getN(5);
  @$pb.TagNumber(12)
  set accounts(AccountsPatch value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasAccounts() => $_has(5);
  @$pb.TagNumber(12)
  void clearAccounts() => $_clearField(12);
  @$pb.TagNumber(12)
  AccountsPatch ensureAccounts() => $_ensure(5);

  @$pb.TagNumber(13)
  AgentsPatch get agents => $_getN(6);
  @$pb.TagNumber(13)
  set agents(AgentsPatch value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasAgents() => $_has(6);
  @$pb.TagNumber(13)
  void clearAgents() => $_clearField(13);
  @$pb.TagNumber(13)
  AgentsPatch ensureAgents() => $_ensure(6);

  @$pb.TagNumber(14)
  HostSummary get summary => $_getN(7);
  @$pb.TagNumber(14)
  set summary(HostSummary value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasSummary() => $_has(7);
  @$pb.TagNumber(14)
  void clearSummary() => $_clearField(14);
  @$pb.TagNumber(14)
  HostSummary ensureSummary() => $_ensure(7);

  @$pb.TagNumber(15)
  HostNotification get notification => $_getN(8);
  @$pb.TagNumber(15)
  set notification(HostNotification value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasNotification() => $_has(8);
  @$pb.TagNumber(15)
  void clearNotification() => $_clearField(15);
  @$pb.TagNumber(15)
  HostNotification ensureNotification() => $_ensure(8);

  @$pb.TagNumber(16)
  NotificationAckedEvent get notificationAcked => $_getN(9);
  @$pb.TagNumber(16)
  set notificationAcked(NotificationAckedEvent value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasNotificationAcked() => $_has(9);
  @$pb.TagNumber(16)
  void clearNotificationAcked() => $_clearField(16);
  @$pb.TagNumber(16)
  NotificationAckedEvent ensureNotificationAcked() => $_ensure(9);

  @$pb.TagNumber(17)
  AccountLoginUpdatedEvent get accountLoginUpdated => $_getN(10);
  @$pb.TagNumber(17)
  set accountLoginUpdated(AccountLoginUpdatedEvent value) =>
      $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasAccountLoginUpdated() => $_has(10);
  @$pb.TagNumber(17)
  void clearAccountLoginUpdated() => $_clearField(17);
  @$pb.TagNumber(17)
  AccountLoginUpdatedEvent ensureAccountLoginUpdated() => $_ensure(10);

  @$pb.TagNumber(18)
  SubagentGraphUpdatedEvent get subagentGraph => $_getN(11);
  @$pb.TagNumber(18)
  set subagentGraph(SubagentGraphUpdatedEvent value) => $_setField(18, value);
  @$pb.TagNumber(18)
  $core.bool hasSubagentGraph() => $_has(11);
  @$pb.TagNumber(18)
  void clearSubagentGraph() => $_clearField(18);
  @$pb.TagNumber(18)
  SubagentGraphUpdatedEvent ensureSubagentGraph() => $_ensure(11);

  @$pb.TagNumber(19)
  AutomationUpdatedEvent get automation => $_getN(12);
  @$pb.TagNumber(19)
  set automation(AutomationUpdatedEvent value) => $_setField(19, value);
  @$pb.TagNumber(19)
  $core.bool hasAutomation() => $_has(12);
  @$pb.TagNumber(19)
  void clearAutomation() => $_clearField(19);
  @$pb.TagNumber(19)
  AutomationUpdatedEvent ensureAutomation() => $_ensure(12);

  @$pb.TagNumber(20)
  ApprovalUpdatedEvent get approval => $_getN(13);
  @$pb.TagNumber(20)
  set approval(ApprovalUpdatedEvent value) => $_setField(20, value);
  @$pb.TagNumber(20)
  $core.bool hasApproval() => $_has(13);
  @$pb.TagNumber(20)
  void clearApproval() => $_clearField(20);
  @$pb.TagNumber(20)
  ApprovalUpdatedEvent ensureApproval() => $_ensure(13);

  @$pb.TagNumber(21)
  ResyncRequired get resync => $_getN(14);
  @$pb.TagNumber(21)
  set resync(ResyncRequired value) => $_setField(21, value);
  @$pb.TagNumber(21)
  $core.bool hasResync() => $_has(14);
  @$pb.TagNumber(21)
  void clearResync() => $_clearField(21);
  @$pb.TagNumber(21)
  ResyncRequired ensureResync() => $_ensure(14);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
