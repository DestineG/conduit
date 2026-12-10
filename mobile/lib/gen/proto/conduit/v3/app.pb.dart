// This is a generated file - do not edit.
//
// Generated from conduit/v3/app.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

import 'command.pb.dart' as $0;
import 'event.pb.dart' as $1;

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

enum AppEnvelope_Body {
  command,
  commandResult,
  hostResume,
  hostDelta,
  sessionSnapshot,
  sessionEvent,
  replayComplete,
  eventAck,
  notSet
}

/// AppEnvelope is the top-level Conduit v3 business frame serialized inside
/// conduit.wire.v1.WireEnvelope.app_payload (carried within EncryptedFrame post-handshake).
/// This strictly decouples access/wire from business protocol evolution.
class AppEnvelope extends $pb.GeneratedMessage {
  factory AppEnvelope({
    $0.Command? command,
    $0.CommandResult? commandResult,
    $1.HostResume? hostResume,
    $1.HostDelta? hostDelta,
    $1.SessionSnapshot? sessionSnapshot,
    $1.SessionEvent? sessionEvent,
    $1.ReplayComplete? replayComplete,
    $1.EventAck? eventAck,
  }) {
    final result = AppEnvelope._();
    if (command != null) result.command = command;
    if (commandResult != null) result.commandResult = commandResult;
    if (hostResume != null) result.hostResume = hostResume;
    if (hostDelta != null) result.hostDelta = hostDelta;
    if (sessionSnapshot != null) result.sessionSnapshot = sessionSnapshot;
    if (sessionEvent != null) result.sessionEvent = sessionEvent;
    if (replayComplete != null) result.replayComplete = replayComplete;
    if (eventAck != null) result.eventAck = eventAck;
    return result;
  }

  AppEnvelope._();

  factory AppEnvelope.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AppEnvelope()..mergeFromBuffer(data, registry);
  factory AppEnvelope.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AppEnvelope()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, AppEnvelope_Body> _AppEnvelope_BodyByTag = {
    10: AppEnvelope_Body.command,
    11: AppEnvelope_Body.commandResult,
    12: AppEnvelope_Body.hostResume,
    13: AppEnvelope_Body.hostDelta,
    14: AppEnvelope_Body.sessionSnapshot,
    15: AppEnvelope_Body.sessionEvent,
    16: AppEnvelope_Body.replayComplete,
    17: AppEnvelope_Body.eventAck,
    0: AppEnvelope_Body.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AppEnvelope',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AppEnvelope.$_createMessage)
    ..oo(0, [10, 11, 12, 13, 14, 15, 16, 17])
    ..aOM<$0.Command>(10, _omitFieldNames ? '' : 'command',
        subBuilder: $0.Command.$_createMessage)
    ..aOM<$0.CommandResult>(11, _omitFieldNames ? '' : 'commandResult',
        subBuilder: $0.CommandResult.$_createMessage)
    ..aOM<$1.HostResume>(12, _omitFieldNames ? '' : 'hostResume',
        subBuilder: $1.HostResume.$_createMessage)
    ..aOM<$1.HostDelta>(13, _omitFieldNames ? '' : 'hostDelta',
        subBuilder: $1.HostDelta.$_createMessage)
    ..aOM<$1.SessionSnapshot>(14, _omitFieldNames ? '' : 'sessionSnapshot',
        subBuilder: $1.SessionSnapshot.$_createMessage)
    ..aOM<$1.SessionEvent>(15, _omitFieldNames ? '' : 'sessionEvent',
        subBuilder: $1.SessionEvent.$_createMessage)
    ..aOM<$1.ReplayComplete>(16, _omitFieldNames ? '' : 'replayComplete',
        subBuilder: $1.ReplayComplete.$_createMessage)
    ..aOM<$1.EventAck>(17, _omitFieldNames ? '' : 'eventAck',
        subBuilder: $1.EventAck.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AppEnvelope clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AppEnvelope copyWith(void Function(AppEnvelope) updates) =>
      super.copyWith((message) => updates(message as AppEnvelope))
          as AppEnvelope;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AppEnvelope() / AppEnvelope.new instead')
  static AppEnvelope create() => AppEnvelope._();
  static $pb.GeneratedMessage $_createMessage() => AppEnvelope._();
  @$core.override
  AppEnvelope createEmptyInstance() => AppEnvelope._();
  @$core.pragma('dart2js:noInline')
  static AppEnvelope getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<AppEnvelope>(
          AppEnvelope.$_createMessage);
  static AppEnvelope? _defaultInstance;

  @$pb.TagNumber(10)
  @$pb.TagNumber(11)
  @$pb.TagNumber(12)
  @$pb.TagNumber(13)
  @$pb.TagNumber(14)
  @$pb.TagNumber(15)
  @$pb.TagNumber(16)
  @$pb.TagNumber(17)
  AppEnvelope_Body whichBody() => _AppEnvelope_BodyByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(10)
  @$pb.TagNumber(11)
  @$pb.TagNumber(12)
  @$pb.TagNumber(13)
  @$pb.TagNumber(14)
  @$pb.TagNumber(15)
  @$pb.TagNumber(16)
  @$pb.TagNumber(17)
  void clearBody() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(10)
  $0.Command get command => $_getN(0);
  @$pb.TagNumber(10)
  set command($0.Command value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasCommand() => $_has(0);
  @$pb.TagNumber(10)
  void clearCommand() => $_clearField(10);
  @$pb.TagNumber(10)
  $0.Command ensureCommand() => $_ensure(0);

  @$pb.TagNumber(11)
  $0.CommandResult get commandResult => $_getN(1);
  @$pb.TagNumber(11)
  set commandResult($0.CommandResult value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasCommandResult() => $_has(1);
  @$pb.TagNumber(11)
  void clearCommandResult() => $_clearField(11);
  @$pb.TagNumber(11)
  $0.CommandResult ensureCommandResult() => $_ensure(1);

  @$pb.TagNumber(12)
  $1.HostResume get hostResume => $_getN(2);
  @$pb.TagNumber(12)
  set hostResume($1.HostResume value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasHostResume() => $_has(2);
  @$pb.TagNumber(12)
  void clearHostResume() => $_clearField(12);
  @$pb.TagNumber(12)
  $1.HostResume ensureHostResume() => $_ensure(2);

  @$pb.TagNumber(13)
  $1.HostDelta get hostDelta => $_getN(3);
  @$pb.TagNumber(13)
  set hostDelta($1.HostDelta value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasHostDelta() => $_has(3);
  @$pb.TagNumber(13)
  void clearHostDelta() => $_clearField(13);
  @$pb.TagNumber(13)
  $1.HostDelta ensureHostDelta() => $_ensure(3);

  @$pb.TagNumber(14)
  $1.SessionSnapshot get sessionSnapshot => $_getN(4);
  @$pb.TagNumber(14)
  set sessionSnapshot($1.SessionSnapshot value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasSessionSnapshot() => $_has(4);
  @$pb.TagNumber(14)
  void clearSessionSnapshot() => $_clearField(14);
  @$pb.TagNumber(14)
  $1.SessionSnapshot ensureSessionSnapshot() => $_ensure(4);

  @$pb.TagNumber(15)
  $1.SessionEvent get sessionEvent => $_getN(5);
  @$pb.TagNumber(15)
  set sessionEvent($1.SessionEvent value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasSessionEvent() => $_has(5);
  @$pb.TagNumber(15)
  void clearSessionEvent() => $_clearField(15);
  @$pb.TagNumber(15)
  $1.SessionEvent ensureSessionEvent() => $_ensure(5);

  @$pb.TagNumber(16)
  $1.ReplayComplete get replayComplete => $_getN(6);
  @$pb.TagNumber(16)
  set replayComplete($1.ReplayComplete value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasReplayComplete() => $_has(6);
  @$pb.TagNumber(16)
  void clearReplayComplete() => $_clearField(16);
  @$pb.TagNumber(16)
  $1.ReplayComplete ensureReplayComplete() => $_ensure(6);

  @$pb.TagNumber(17)
  $1.EventAck get eventAck => $_getN(7);
  @$pb.TagNumber(17)
  set eventAck($1.EventAck value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasEventAck() => $_has(7);
  @$pb.TagNumber(17)
  void clearEventAck() => $_clearField(17);
  @$pb.TagNumber(17)
  $1.EventAck ensureEventAck() => $_ensure(7);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
