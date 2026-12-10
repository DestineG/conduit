// This is a generated file - do not edit.
//
// Generated from conduit/wire/v1/wire.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;

import 'wire.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'wire.pbenum.dart';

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
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'conduit.wire.v1'),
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

/// HostEndpoint describes one reachable address for a paired gateway host.
class HostEndpoint extends $pb.GeneratedMessage {
  factory HostEndpoint({
    EndpointKind? kind,
    $core.String? url,
    $core.int? priority,
    $core.String? mdnsName,
  }) {
    final result = HostEndpoint._();
    if (kind != null) result.kind = kind;
    if (url != null) result.url = url;
    if (priority != null) result.priority = priority;
    if (mdnsName != null) result.mdnsName = mdnsName;
    return result;
  }

  HostEndpoint._();

  factory HostEndpoint.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      HostEndpoint()..mergeFromBuffer(data, registry);
  factory HostEndpoint.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      HostEndpoint()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'HostEndpoint',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'conduit.wire.v1'),
      createEmptyInstance: HostEndpoint.$_createMessage)
    ..aE<EndpointKind>(1, _omitFieldNames ? '' : 'kind',
        enumValues: EndpointKind.values)
    ..aOS(2, _omitFieldNames ? '' : 'url')
    ..aI(3, _omitFieldNames ? '' : 'priority')
    ..aOS(4, _omitFieldNames ? '' : 'mdnsName')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HostEndpoint clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HostEndpoint copyWith(void Function(HostEndpoint) updates) =>
      super.copyWith((message) => updates(message as HostEndpoint))
          as HostEndpoint;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use HostEndpoint() / HostEndpoint.new instead')
  static HostEndpoint create() => HostEndpoint._();
  static $pb.GeneratedMessage $_createMessage() => HostEndpoint._();
  @$core.override
  HostEndpoint createEmptyInstance() => HostEndpoint._();
  @$core.pragma('dart2js:noInline')
  static HostEndpoint getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<HostEndpoint>(
          HostEndpoint.$_createMessage);
  static HostEndpoint? _defaultInstance;

  @$pb.TagNumber(1)
  EndpointKind get kind => $_getN(0);
  @$pb.TagNumber(1)
  set kind(EndpointKind value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasKind() => $_has(0);
  @$pb.TagNumber(1)
  void clearKind() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get url => $_getSZ(1);
  @$pb.TagNumber(2)
  set url($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasUrl() => $_has(1);
  @$pb.TagNumber(2)
  void clearUrl() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get priority => $_getIZ(2);
  @$pb.TagNumber(3)
  set priority($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPriority() => $_has(2);
  @$pb.TagNumber(3)
  void clearPriority() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get mdnsName => $_getSZ(3);
  @$pb.TagNumber(4)
  set mdnsName($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasMdnsName() => $_has(3);
  @$pb.TagNumber(4)
  void clearMdnsName() => $_clearField(4);
}

/// HostInfo describes the computer-side Conduit gateway instance during handshake.
/// Tags 1..7 remain byte-for-byte compatible with v2; tag 8 (legacy agents) is reserved.
class HostInfo extends $pb.GeneratedMessage {
  factory HostInfo({
    $core.String? hostId,
    $core.String? displayName,
    $core.String? os,
    $core.String? arch,
    $core.String? gatewayVersion,
    $core.int? protocolVersion,
    $core.Iterable<HostEndpoint>? endpoints,
    $core.String? hostEpoch,
  }) {
    final result = HostInfo._();
    if (hostId != null) result.hostId = hostId;
    if (displayName != null) result.displayName = displayName;
    if (os != null) result.os = os;
    if (arch != null) result.arch = arch;
    if (gatewayVersion != null) result.gatewayVersion = gatewayVersion;
    if (protocolVersion != null) result.protocolVersion = protocolVersion;
    if (endpoints != null) result.endpoints.addAll(endpoints);
    if (hostEpoch != null) result.hostEpoch = hostEpoch;
    return result;
  }

  HostInfo._();

  factory HostInfo.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      HostInfo()..mergeFromBuffer(data, registry);
  factory HostInfo.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      HostInfo()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'HostInfo',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'conduit.wire.v1'),
      createEmptyInstance: HostInfo.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'hostId')
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOS(3, _omitFieldNames ? '' : 'os')
    ..aOS(4, _omitFieldNames ? '' : 'arch')
    ..aOS(5, _omitFieldNames ? '' : 'gatewayVersion')
    ..aI(6, _omitFieldNames ? '' : 'protocolVersion',
        fieldType: $pb.PbFieldType.OU3)
    ..pPM<HostEndpoint>(7, _omitFieldNames ? '' : 'endpoints',
        subBuilder: HostEndpoint.$_createMessage)
    ..aOS(9, _omitFieldNames ? '' : 'hostEpoch')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HostInfo clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HostInfo copyWith(void Function(HostInfo) updates) =>
      super.copyWith((message) => updates(message as HostInfo)) as HostInfo;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use HostInfo() / HostInfo.new instead')
  static HostInfo create() => HostInfo._();
  static $pb.GeneratedMessage $_createMessage() => HostInfo._();
  @$core.override
  HostInfo createEmptyInstance() => HostInfo._();
  @$core.pragma('dart2js:noInline')
  static HostInfo getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<HostInfo>(HostInfo.$_createMessage);
  static HostInfo? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get hostId => $_getSZ(0);
  @$pb.TagNumber(1)
  set hostId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasHostId() => $_has(0);
  @$pb.TagNumber(1)
  void clearHostId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get os => $_getSZ(2);
  @$pb.TagNumber(3)
  set os($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasOs() => $_has(2);
  @$pb.TagNumber(3)
  void clearOs() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get arch => $_getSZ(3);
  @$pb.TagNumber(4)
  set arch($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasArch() => $_has(3);
  @$pb.TagNumber(4)
  void clearArch() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get gatewayVersion => $_getSZ(4);
  @$pb.TagNumber(5)
  set gatewayVersion($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasGatewayVersion() => $_has(4);
  @$pb.TagNumber(5)
  void clearGatewayVersion() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.int get protocolVersion => $_getIZ(5);
  @$pb.TagNumber(6)
  set protocolVersion($core.int value) => $_setUnsignedInt32(5, value);
  @$pb.TagNumber(6)
  $core.bool hasProtocolVersion() => $_has(5);
  @$pb.TagNumber(6)
  void clearProtocolVersion() => $_clearField(6);

  @$pb.TagNumber(7)
  $pb.PbList<HostEndpoint> get endpoints => $_getList(6);

  @$pb.TagNumber(9)
  $core.String get hostEpoch => $_getSZ(7);
  @$pb.TagNumber(9)
  set hostEpoch($core.String value) => $_setString(7, value);
  @$pb.TagNumber(9)
  $core.bool hasHostEpoch() => $_has(7);
  @$pb.TagNumber(9)
  void clearHostEpoch() => $_clearField(9);
}

/// PairingTicket is serialized (base64url) inside conduit://pair?v=1&data=... QR/deep links.
/// Field tags 1..7 and ticket version (1/2) are preserved identically so paired identities stay seamless.
class PairingTicket extends $pb.GeneratedMessage {
  factory PairingTicket({
    $core.int? version,
    $core.String? hostId,
    $core.String? hostDisplayName,
    $core.List<$core.int>? hostEd25519Pub,
    $core.List<$core.int>? pairingSecret,
    $fixnum.Int64? expiresAtMs,
    $core.Iterable<HostEndpoint>? endpoints,
  }) {
    final result = PairingTicket._();
    if (version != null) result.version = version;
    if (hostId != null) result.hostId = hostId;
    if (hostDisplayName != null) result.hostDisplayName = hostDisplayName;
    if (hostEd25519Pub != null) result.hostEd25519Pub = hostEd25519Pub;
    if (pairingSecret != null) result.pairingSecret = pairingSecret;
    if (expiresAtMs != null) result.expiresAtMs = expiresAtMs;
    if (endpoints != null) result.endpoints.addAll(endpoints);
    return result;
  }

  PairingTicket._();

  factory PairingTicket.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PairingTicket()..mergeFromBuffer(data, registry);
  factory PairingTicket.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PairingTicket()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PairingTicket',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'conduit.wire.v1'),
      createEmptyInstance: PairingTicket.$_createMessage)
    ..aI(1, _omitFieldNames ? '' : 'version', fieldType: $pb.PbFieldType.OU3)
    ..aOS(2, _omitFieldNames ? '' : 'hostId')
    ..aOS(3, _omitFieldNames ? '' : 'hostDisplayName')
    ..a<$core.List<$core.int>>(
        4, _omitFieldNames ? '' : 'hostEd25519Pub', $pb.PbFieldType.OY)
    ..a<$core.List<$core.int>>(
        5, _omitFieldNames ? '' : 'pairingSecret', $pb.PbFieldType.OY)
    ..aInt64(6, _omitFieldNames ? '' : 'expiresAtMs')
    ..pPM<HostEndpoint>(7, _omitFieldNames ? '' : 'endpoints',
        subBuilder: HostEndpoint.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PairingTicket clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PairingTicket copyWith(void Function(PairingTicket) updates) =>
      super.copyWith((message) => updates(message as PairingTicket))
          as PairingTicket;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use PairingTicket() / PairingTicket.new instead')
  static PairingTicket create() => PairingTicket._();
  static $pb.GeneratedMessage $_createMessage() => PairingTicket._();
  @$core.override
  PairingTicket createEmptyInstance() => PairingTicket._();
  @$core.pragma('dart2js:noInline')
  static PairingTicket getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<PairingTicket>(
          PairingTicket.$_createMessage);
  static PairingTicket? _defaultInstance;

  @$pb.TagNumber(1)
  $core.int get version => $_getIZ(0);
  @$pb.TagNumber(1)
  set version($core.int value) => $_setUnsignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasVersion() => $_has(0);
  @$pb.TagNumber(1)
  void clearVersion() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get hostId => $_getSZ(1);
  @$pb.TagNumber(2)
  set hostId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasHostId() => $_has(1);
  @$pb.TagNumber(2)
  void clearHostId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get hostDisplayName => $_getSZ(2);
  @$pb.TagNumber(3)
  set hostDisplayName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasHostDisplayName() => $_has(2);
  @$pb.TagNumber(3)
  void clearHostDisplayName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.List<$core.int> get hostEd25519Pub => $_getN(3);
  @$pb.TagNumber(4)
  set hostEd25519Pub($core.List<$core.int> value) => $_setBytes(3, value);
  @$pb.TagNumber(4)
  $core.bool hasHostEd25519Pub() => $_has(3);
  @$pb.TagNumber(4)
  void clearHostEd25519Pub() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.List<$core.int> get pairingSecret => $_getN(4);
  @$pb.TagNumber(5)
  set pairingSecret($core.List<$core.int> value) => $_setBytes(4, value);
  @$pb.TagNumber(5)
  $core.bool hasPairingSecret() => $_has(4);
  @$pb.TagNumber(5)
  void clearPairingSecret() => $_clearField(5);

  @$pb.TagNumber(6)
  $fixnum.Int64 get expiresAtMs => $_getI64(5);
  @$pb.TagNumber(6)
  set expiresAtMs($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasExpiresAtMs() => $_has(5);
  @$pb.TagNumber(6)
  void clearExpiresAtMs() => $_clearField(6);

  @$pb.TagNumber(7)
  $pb.PbList<HostEndpoint> get endpoints => $_getList(6);
}

/// PairRequest registers a new mobile or desktop device with a gateway using a one-time PairingTicket.
class PairRequest extends $pb.GeneratedMessage {
  factory PairRequest({
    $core.String? deviceId,
    $core.String? deviceName,
    $core.String? platform,
    $core.List<$core.int>? deviceEd25519Pub,
    $core.List<$core.int>? clientX25519EphemeralPub,
    $core.List<$core.int>? pairingProofHmac,
    $core.List<$core.int>? clientSignature,
  }) {
    final result = PairRequest._();
    if (deviceId != null) result.deviceId = deviceId;
    if (deviceName != null) result.deviceName = deviceName;
    if (platform != null) result.platform = platform;
    if (deviceEd25519Pub != null) result.deviceEd25519Pub = deviceEd25519Pub;
    if (clientX25519EphemeralPub != null)
      result.clientX25519EphemeralPub = clientX25519EphemeralPub;
    if (pairingProofHmac != null) result.pairingProofHmac = pairingProofHmac;
    if (clientSignature != null) result.clientSignature = clientSignature;
    return result;
  }

  PairRequest._();

  factory PairRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PairRequest()..mergeFromBuffer(data, registry);
  factory PairRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PairRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PairRequest',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'conduit.wire.v1'),
      createEmptyInstance: PairRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'deviceId')
    ..aOS(2, _omitFieldNames ? '' : 'deviceName')
    ..aOS(3, _omitFieldNames ? '' : 'platform')
    ..a<$core.List<$core.int>>(
        4, _omitFieldNames ? '' : 'deviceEd25519Pub', $pb.PbFieldType.OY)
    ..a<$core.List<$core.int>>(5,
        _omitFieldNames ? '' : 'clientX25519EphemeralPub', $pb.PbFieldType.OY)
    ..a<$core.List<$core.int>>(
        6, _omitFieldNames ? '' : 'pairingProofHmac', $pb.PbFieldType.OY)
    ..a<$core.List<$core.int>>(
        7, _omitFieldNames ? '' : 'clientSignature', $pb.PbFieldType.OY)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PairRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PairRequest copyWith(void Function(PairRequest) updates) =>
      super.copyWith((message) => updates(message as PairRequest))
          as PairRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use PairRequest() / PairRequest.new instead')
  static PairRequest create() => PairRequest._();
  static $pb.GeneratedMessage $_createMessage() => PairRequest._();
  @$core.override
  PairRequest createEmptyInstance() => PairRequest._();
  @$core.pragma('dart2js:noInline')
  static PairRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<PairRequest>(
          PairRequest.$_createMessage);
  static PairRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get deviceId => $_getSZ(0);
  @$pb.TagNumber(1)
  set deviceId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDeviceId() => $_has(0);
  @$pb.TagNumber(1)
  void clearDeviceId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get deviceName => $_getSZ(1);
  @$pb.TagNumber(2)
  set deviceName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDeviceName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDeviceName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get platform => $_getSZ(2);
  @$pb.TagNumber(3)
  set platform($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPlatform() => $_has(2);
  @$pb.TagNumber(3)
  void clearPlatform() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.List<$core.int> get deviceEd25519Pub => $_getN(3);
  @$pb.TagNumber(4)
  set deviceEd25519Pub($core.List<$core.int> value) => $_setBytes(3, value);
  @$pb.TagNumber(4)
  $core.bool hasDeviceEd25519Pub() => $_has(3);
  @$pb.TagNumber(4)
  void clearDeviceEd25519Pub() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.List<$core.int> get clientX25519EphemeralPub => $_getN(4);
  @$pb.TagNumber(5)
  set clientX25519EphemeralPub($core.List<$core.int> value) =>
      $_setBytes(4, value);
  @$pb.TagNumber(5)
  $core.bool hasClientX25519EphemeralPub() => $_has(4);
  @$pb.TagNumber(5)
  void clearClientX25519EphemeralPub() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.List<$core.int> get pairingProofHmac => $_getN(5);
  @$pb.TagNumber(6)
  set pairingProofHmac($core.List<$core.int> value) => $_setBytes(5, value);
  @$pb.TagNumber(6)
  $core.bool hasPairingProofHmac() => $_has(5);
  @$pb.TagNumber(6)
  void clearPairingProofHmac() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.List<$core.int> get clientSignature => $_getN(6);
  @$pb.TagNumber(7)
  set clientSignature($core.List<$core.int> value) => $_setBytes(6, value);
  @$pb.TagNumber(7)
  $core.bool hasClientSignature() => $_has(6);
  @$pb.TagNumber(7)
  void clearClientSignature() => $_clearField(7);
}

/// PairResponse completes device registration and establishes the initial encrypted session keys.
class PairResponse extends $pb.GeneratedMessage {
  factory PairResponse({
    $core.bool? accepted,
    ProtocolError? error,
    HostInfo? hostInfo,
    $core.List<$core.int>? serverX25519EphemeralPub,
    $core.List<$core.int>? serverSignature,
    $core.String? sessionKeyId,
    $fixnum.Int64? serverNowMs,
    $fixnum.Int64? currentHostSeq,
    $core.String? hostEpoch,
    $fixnum.Int64? currentHostRev,
  }) {
    final result = PairResponse._();
    if (accepted != null) result.accepted = accepted;
    if (error != null) result.error = error;
    if (hostInfo != null) result.hostInfo = hostInfo;
    if (serverX25519EphemeralPub != null)
      result.serverX25519EphemeralPub = serverX25519EphemeralPub;
    if (serverSignature != null) result.serverSignature = serverSignature;
    if (sessionKeyId != null) result.sessionKeyId = sessionKeyId;
    if (serverNowMs != null) result.serverNowMs = serverNowMs;
    if (currentHostSeq != null) result.currentHostSeq = currentHostSeq;
    if (hostEpoch != null) result.hostEpoch = hostEpoch;
    if (currentHostRev != null) result.currentHostRev = currentHostRev;
    return result;
  }

  PairResponse._();

  factory PairResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PairResponse()..mergeFromBuffer(data, registry);
  factory PairResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PairResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PairResponse',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'conduit.wire.v1'),
      createEmptyInstance: PairResponse.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'accepted')
    ..aOM<ProtocolError>(2, _omitFieldNames ? '' : 'error',
        subBuilder: ProtocolError.$_createMessage)
    ..aOM<HostInfo>(3, _omitFieldNames ? '' : 'hostInfo',
        subBuilder: HostInfo.$_createMessage)
    ..a<$core.List<$core.int>>(4,
        _omitFieldNames ? '' : 'serverX25519EphemeralPub', $pb.PbFieldType.OY)
    ..a<$core.List<$core.int>>(
        5, _omitFieldNames ? '' : 'serverSignature', $pb.PbFieldType.OY)
    ..aOS(6, _omitFieldNames ? '' : 'sessionKeyId')
    ..aInt64(7, _omitFieldNames ? '' : 'serverNowMs')
    ..a<$fixnum.Int64>(
        8, _omitFieldNames ? '' : 'currentHostSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOS(9, _omitFieldNames ? '' : 'hostEpoch')
    ..a<$fixnum.Int64>(
        10, _omitFieldNames ? '' : 'currentHostRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PairResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PairResponse copyWith(void Function(PairResponse) updates) =>
      super.copyWith((message) => updates(message as PairResponse))
          as PairResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use PairResponse() / PairResponse.new instead')
  static PairResponse create() => PairResponse._();
  static $pb.GeneratedMessage $_createMessage() => PairResponse._();
  @$core.override
  PairResponse createEmptyInstance() => PairResponse._();
  @$core.pragma('dart2js:noInline')
  static PairResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<PairResponse>(
          PairResponse.$_createMessage);
  static PairResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get accepted => $_getBF(0);
  @$pb.TagNumber(1)
  set accepted($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAccepted() => $_has(0);
  @$pb.TagNumber(1)
  void clearAccepted() => $_clearField(1);

  @$pb.TagNumber(2)
  ProtocolError get error => $_getN(1);
  @$pb.TagNumber(2)
  set error(ProtocolError value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasError() => $_has(1);
  @$pb.TagNumber(2)
  void clearError() => $_clearField(2);
  @$pb.TagNumber(2)
  ProtocolError ensureError() => $_ensure(1);

  @$pb.TagNumber(3)
  HostInfo get hostInfo => $_getN(2);
  @$pb.TagNumber(3)
  set hostInfo(HostInfo value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasHostInfo() => $_has(2);
  @$pb.TagNumber(3)
  void clearHostInfo() => $_clearField(3);
  @$pb.TagNumber(3)
  HostInfo ensureHostInfo() => $_ensure(2);

  @$pb.TagNumber(4)
  $core.List<$core.int> get serverX25519EphemeralPub => $_getN(3);
  @$pb.TagNumber(4)
  set serverX25519EphemeralPub($core.List<$core.int> value) =>
      $_setBytes(3, value);
  @$pb.TagNumber(4)
  $core.bool hasServerX25519EphemeralPub() => $_has(3);
  @$pb.TagNumber(4)
  void clearServerX25519EphemeralPub() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.List<$core.int> get serverSignature => $_getN(4);
  @$pb.TagNumber(5)
  set serverSignature($core.List<$core.int> value) => $_setBytes(4, value);
  @$pb.TagNumber(5)
  $core.bool hasServerSignature() => $_has(4);
  @$pb.TagNumber(5)
  void clearServerSignature() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get sessionKeyId => $_getSZ(5);
  @$pb.TagNumber(6)
  set sessionKeyId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasSessionKeyId() => $_has(5);
  @$pb.TagNumber(6)
  void clearSessionKeyId() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get serverNowMs => $_getI64(6);
  @$pb.TagNumber(7)
  set serverNowMs($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasServerNowMs() => $_has(6);
  @$pb.TagNumber(7)
  void clearServerNowMs() => $_clearField(7);

  /// Legacy v2 in-memory sequence; v3 clients use host_epoch + current_host_rev.
  @$pb.TagNumber(8)
  $fixnum.Int64 get currentHostSeq => $_getI64(7);
  @$pb.TagNumber(8)
  set currentHostSeq($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasCurrentHostSeq() => $_has(7);
  @$pb.TagNumber(8)
  void clearCurrentHostSeq() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get hostEpoch => $_getSZ(8);
  @$pb.TagNumber(9)
  set hostEpoch($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasHostEpoch() => $_has(8);
  @$pb.TagNumber(9)
  void clearHostEpoch() => $_clearField(9);

  @$pb.TagNumber(10)
  $fixnum.Int64 get currentHostRev => $_getI64(9);
  @$pb.TagNumber(10)
  set currentHostRev($fixnum.Int64 value) => $_setInt64(9, value);
  @$pb.TagNumber(10)
  $core.bool hasCurrentHostRev() => $_has(9);
  @$pb.TagNumber(10)
  void clearCurrentHostRev() => $_clearField(10);
}

/// ClientHello authenticates an already-paired device and negotiates ephemeral session keys.
/// Tags 1..10 match conduit.v2 byte-for-byte so v3 gateway can cleanly reject v2 clients with UPGRADE_REQUIRED.
class ClientHello extends $pb.GeneratedMessage {
  factory ClientHello({
    $core.int? protocolVersion,
    $core.String? deviceId,
    $core.String? clientVersion,
    WireEncoding? preferredEncoding,
    CipherSuite? cipherSuite,
    $core.List<$core.int>? clientX25519EphemeralPub,
    $core.List<$core.int>? clientNonce,
    $fixnum.Int64? tsMs,
    $core.List<$core.int>? clientSignature,
    $fixnum.Int64? afterHostRev,
    $core.String? hostEpoch,
  }) {
    final result = ClientHello._();
    if (protocolVersion != null) result.protocolVersion = protocolVersion;
    if (deviceId != null) result.deviceId = deviceId;
    if (clientVersion != null) result.clientVersion = clientVersion;
    if (preferredEncoding != null) result.preferredEncoding = preferredEncoding;
    if (cipherSuite != null) result.cipherSuite = cipherSuite;
    if (clientX25519EphemeralPub != null)
      result.clientX25519EphemeralPub = clientX25519EphemeralPub;
    if (clientNonce != null) result.clientNonce = clientNonce;
    if (tsMs != null) result.tsMs = tsMs;
    if (clientSignature != null) result.clientSignature = clientSignature;
    if (afterHostRev != null) result.afterHostRev = afterHostRev;
    if (hostEpoch != null) result.hostEpoch = hostEpoch;
    return result;
  }

  ClientHello._();

  factory ClientHello.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ClientHello()..mergeFromBuffer(data, registry);
  factory ClientHello.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ClientHello()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ClientHello',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'conduit.wire.v1'),
      createEmptyInstance: ClientHello.$_createMessage)
    ..aI(1, _omitFieldNames ? '' : 'protocolVersion',
        fieldType: $pb.PbFieldType.OU3)
    ..aOS(2, _omitFieldNames ? '' : 'deviceId')
    ..aOS(3, _omitFieldNames ? '' : 'clientVersion')
    ..aE<WireEncoding>(4, _omitFieldNames ? '' : 'preferredEncoding',
        enumValues: WireEncoding.values)
    ..aE<CipherSuite>(5, _omitFieldNames ? '' : 'cipherSuite',
        enumValues: CipherSuite.values)
    ..a<$core.List<$core.int>>(6,
        _omitFieldNames ? '' : 'clientX25519EphemeralPub', $pb.PbFieldType.OY)
    ..a<$core.List<$core.int>>(
        7, _omitFieldNames ? '' : 'clientNonce', $pb.PbFieldType.OY)
    ..aInt64(8, _omitFieldNames ? '' : 'tsMs')
    ..a<$core.List<$core.int>>(
        9, _omitFieldNames ? '' : 'clientSignature', $pb.PbFieldType.OY)
    ..a<$fixnum.Int64>(
        10, _omitFieldNames ? '' : 'afterHostRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOS(11, _omitFieldNames ? '' : 'hostEpoch')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ClientHello clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ClientHello copyWith(void Function(ClientHello) updates) =>
      super.copyWith((message) => updates(message as ClientHello))
          as ClientHello;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ClientHello() / ClientHello.new instead')
  static ClientHello create() => ClientHello._();
  static $pb.GeneratedMessage $_createMessage() => ClientHello._();
  @$core.override
  ClientHello createEmptyInstance() => ClientHello._();
  @$core.pragma('dart2js:noInline')
  static ClientHello getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ClientHello>(
          ClientHello.$_createMessage);
  static ClientHello? _defaultInstance;

  @$pb.TagNumber(1)
  $core.int get protocolVersion => $_getIZ(0);
  @$pb.TagNumber(1)
  set protocolVersion($core.int value) => $_setUnsignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasProtocolVersion() => $_has(0);
  @$pb.TagNumber(1)
  void clearProtocolVersion() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get deviceId => $_getSZ(1);
  @$pb.TagNumber(2)
  set deviceId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDeviceId() => $_has(1);
  @$pb.TagNumber(2)
  void clearDeviceId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get clientVersion => $_getSZ(2);
  @$pb.TagNumber(3)
  set clientVersion($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasClientVersion() => $_has(2);
  @$pb.TagNumber(3)
  void clearClientVersion() => $_clearField(3);

  @$pb.TagNumber(4)
  WireEncoding get preferredEncoding => $_getN(3);
  @$pb.TagNumber(4)
  set preferredEncoding(WireEncoding value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasPreferredEncoding() => $_has(3);
  @$pb.TagNumber(4)
  void clearPreferredEncoding() => $_clearField(4);

  @$pb.TagNumber(5)
  CipherSuite get cipherSuite => $_getN(4);
  @$pb.TagNumber(5)
  set cipherSuite(CipherSuite value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasCipherSuite() => $_has(4);
  @$pb.TagNumber(5)
  void clearCipherSuite() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.List<$core.int> get clientX25519EphemeralPub => $_getN(5);
  @$pb.TagNumber(6)
  set clientX25519EphemeralPub($core.List<$core.int> value) =>
      $_setBytes(5, value);
  @$pb.TagNumber(6)
  $core.bool hasClientX25519EphemeralPub() => $_has(5);
  @$pb.TagNumber(6)
  void clearClientX25519EphemeralPub() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.List<$core.int> get clientNonce => $_getN(6);
  @$pb.TagNumber(7)
  set clientNonce($core.List<$core.int> value) => $_setBytes(6, value);
  @$pb.TagNumber(7)
  $core.bool hasClientNonce() => $_has(6);
  @$pb.TagNumber(7)
  void clearClientNonce() => $_clearField(7);

  @$pb.TagNumber(8)
  $fixnum.Int64 get tsMs => $_getI64(7);
  @$pb.TagNumber(8)
  set tsMs($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasTsMs() => $_has(7);
  @$pb.TagNumber(8)
  void clearTsMs() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.List<$core.int> get clientSignature => $_getN(8);
  @$pb.TagNumber(9)
  set clientSignature($core.List<$core.int> value) => $_setBytes(8, value);
  @$pb.TagNumber(9)
  $core.bool hasClientSignature() => $_has(8);
  @$pb.TagNumber(9)
  void clearClientSignature() => $_clearField(9);

  /// Highest persisted host projection rev already processed by this device (compatible with v2 tag 10).
  @$pb.TagNumber(10)
  $fixnum.Int64 get afterHostRev => $_getI64(9);
  @$pb.TagNumber(10)
  set afterHostRev($fixnum.Int64 value) => $_setInt64(9, value);
  @$pb.TagNumber(10)
  $core.bool hasAfterHostRev() => $_has(9);
  @$pb.TagNumber(10)
  void clearAfterHostRev() => $_clearField(10);

  /// Host epoch associated with after_host_rev for deterministic ResyncRequired detection.
  @$pb.TagNumber(11)
  $core.String get hostEpoch => $_getSZ(10);
  @$pb.TagNumber(11)
  set hostEpoch($core.String value) => $_setString(10, value);
  @$pb.TagNumber(11)
  $core.bool hasHostEpoch() => $_has(10);
  @$pb.TagNumber(11)
  void clearHostEpoch() => $_clearField(11);
}

/// ServerHello completes mutual authentication, supplies host_epoch + current_host_rev + server_now_ms,
/// or rejects outdated clients with ERROR_CODE_UPGRADE_REQUIRED without invalidating device keys.
class ServerHello extends $pb.GeneratedMessage {
  factory ServerHello({
    $core.bool? accepted,
    ProtocolError? error,
    $core.int? protocolVersion,
    WireEncoding? selectedEncoding,
    CipherSuite? selectedCipherSuite,
    $core.List<$core.int>? serverX25519EphemeralPub,
    $core.List<$core.int>? serverNonce,
    $core.List<$core.int>? serverSignature,
    HostInfo? hostInfo,
    $core.int? heartbeatIntervalMs,
    $fixnum.Int64? serverNowMs,
    $fixnum.Int64? currentHostRev,
    $core.String? hostEpoch,
    $core.String? minClientVersion,
  }) {
    final result = ServerHello._();
    if (accepted != null) result.accepted = accepted;
    if (error != null) result.error = error;
    if (protocolVersion != null) result.protocolVersion = protocolVersion;
    if (selectedEncoding != null) result.selectedEncoding = selectedEncoding;
    if (selectedCipherSuite != null)
      result.selectedCipherSuite = selectedCipherSuite;
    if (serverX25519EphemeralPub != null)
      result.serverX25519EphemeralPub = serverX25519EphemeralPub;
    if (serverNonce != null) result.serverNonce = serverNonce;
    if (serverSignature != null) result.serverSignature = serverSignature;
    if (hostInfo != null) result.hostInfo = hostInfo;
    if (heartbeatIntervalMs != null)
      result.heartbeatIntervalMs = heartbeatIntervalMs;
    if (serverNowMs != null) result.serverNowMs = serverNowMs;
    if (currentHostRev != null) result.currentHostRev = currentHostRev;
    if (hostEpoch != null) result.hostEpoch = hostEpoch;
    if (minClientVersion != null) result.minClientVersion = minClientVersion;
    return result;
  }

  ServerHello._();

  factory ServerHello.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ServerHello()..mergeFromBuffer(data, registry);
  factory ServerHello.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ServerHello()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ServerHello',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'conduit.wire.v1'),
      createEmptyInstance: ServerHello.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'accepted')
    ..aOM<ProtocolError>(2, _omitFieldNames ? '' : 'error',
        subBuilder: ProtocolError.$_createMessage)
    ..aI(3, _omitFieldNames ? '' : 'protocolVersion',
        fieldType: $pb.PbFieldType.OU3)
    ..aE<WireEncoding>(4, _omitFieldNames ? '' : 'selectedEncoding',
        enumValues: WireEncoding.values)
    ..aE<CipherSuite>(5, _omitFieldNames ? '' : 'selectedCipherSuite',
        enumValues: CipherSuite.values)
    ..a<$core.List<$core.int>>(6,
        _omitFieldNames ? '' : 'serverX25519EphemeralPub', $pb.PbFieldType.OY)
    ..a<$core.List<$core.int>>(
        7, _omitFieldNames ? '' : 'serverNonce', $pb.PbFieldType.OY)
    ..a<$core.List<$core.int>>(
        8, _omitFieldNames ? '' : 'serverSignature', $pb.PbFieldType.OY)
    ..aOM<HostInfo>(9, _omitFieldNames ? '' : 'hostInfo',
        subBuilder: HostInfo.$_createMessage)
    ..aI(10, _omitFieldNames ? '' : 'heartbeatIntervalMs',
        fieldType: $pb.PbFieldType.OU3)
    ..aInt64(11, _omitFieldNames ? '' : 'serverNowMs')
    ..a<$fixnum.Int64>(
        12, _omitFieldNames ? '' : 'currentHostRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOS(13, _omitFieldNames ? '' : 'hostEpoch')
    ..aOS(14, _omitFieldNames ? '' : 'minClientVersion')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ServerHello clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ServerHello copyWith(void Function(ServerHello) updates) =>
      super.copyWith((message) => updates(message as ServerHello))
          as ServerHello;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ServerHello() / ServerHello.new instead')
  static ServerHello create() => ServerHello._();
  static $pb.GeneratedMessage $_createMessage() => ServerHello._();
  @$core.override
  ServerHello createEmptyInstance() => ServerHello._();
  @$core.pragma('dart2js:noInline')
  static ServerHello getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ServerHello>(
          ServerHello.$_createMessage);
  static ServerHello? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get accepted => $_getBF(0);
  @$pb.TagNumber(1)
  set accepted($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAccepted() => $_has(0);
  @$pb.TagNumber(1)
  void clearAccepted() => $_clearField(1);

  @$pb.TagNumber(2)
  ProtocolError get error => $_getN(1);
  @$pb.TagNumber(2)
  set error(ProtocolError value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasError() => $_has(1);
  @$pb.TagNumber(2)
  void clearError() => $_clearField(2);
  @$pb.TagNumber(2)
  ProtocolError ensureError() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.int get protocolVersion => $_getIZ(2);
  @$pb.TagNumber(3)
  set protocolVersion($core.int value) => $_setUnsignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasProtocolVersion() => $_has(2);
  @$pb.TagNumber(3)
  void clearProtocolVersion() => $_clearField(3);

  @$pb.TagNumber(4)
  WireEncoding get selectedEncoding => $_getN(3);
  @$pb.TagNumber(4)
  set selectedEncoding(WireEncoding value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasSelectedEncoding() => $_has(3);
  @$pb.TagNumber(4)
  void clearSelectedEncoding() => $_clearField(4);

  @$pb.TagNumber(5)
  CipherSuite get selectedCipherSuite => $_getN(4);
  @$pb.TagNumber(5)
  set selectedCipherSuite(CipherSuite value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasSelectedCipherSuite() => $_has(4);
  @$pb.TagNumber(5)
  void clearSelectedCipherSuite() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.List<$core.int> get serverX25519EphemeralPub => $_getN(5);
  @$pb.TagNumber(6)
  set serverX25519EphemeralPub($core.List<$core.int> value) =>
      $_setBytes(5, value);
  @$pb.TagNumber(6)
  $core.bool hasServerX25519EphemeralPub() => $_has(5);
  @$pb.TagNumber(6)
  void clearServerX25519EphemeralPub() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.List<$core.int> get serverNonce => $_getN(6);
  @$pb.TagNumber(7)
  set serverNonce($core.List<$core.int> value) => $_setBytes(6, value);
  @$pb.TagNumber(7)
  $core.bool hasServerNonce() => $_has(6);
  @$pb.TagNumber(7)
  void clearServerNonce() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.List<$core.int> get serverSignature => $_getN(7);
  @$pb.TagNumber(8)
  set serverSignature($core.List<$core.int> value) => $_setBytes(7, value);
  @$pb.TagNumber(8)
  $core.bool hasServerSignature() => $_has(7);
  @$pb.TagNumber(8)
  void clearServerSignature() => $_clearField(8);

  @$pb.TagNumber(9)
  HostInfo get hostInfo => $_getN(8);
  @$pb.TagNumber(9)
  set hostInfo(HostInfo value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasHostInfo() => $_has(8);
  @$pb.TagNumber(9)
  void clearHostInfo() => $_clearField(9);
  @$pb.TagNumber(9)
  HostInfo ensureHostInfo() => $_ensure(8);

  @$pb.TagNumber(10)
  $core.int get heartbeatIntervalMs => $_getIZ(9);
  @$pb.TagNumber(10)
  set heartbeatIntervalMs($core.int value) => $_setUnsignedInt32(9, value);
  @$pb.TagNumber(10)
  $core.bool hasHeartbeatIntervalMs() => $_has(9);
  @$pb.TagNumber(10)
  void clearHeartbeatIntervalMs() => $_clearField(10);

  @$pb.TagNumber(11)
  $fixnum.Int64 get serverNowMs => $_getI64(10);
  @$pb.TagNumber(11)
  set serverNowMs($fixnum.Int64 value) => $_setInt64(10, value);
  @$pb.TagNumber(11)
  $core.bool hasServerNowMs() => $_has(10);
  @$pb.TagNumber(11)
  void clearServerNowMs() => $_clearField(11);

  @$pb.TagNumber(12)
  $fixnum.Int64 get currentHostRev => $_getI64(11);
  @$pb.TagNumber(12)
  set currentHostRev($fixnum.Int64 value) => $_setInt64(11, value);
  @$pb.TagNumber(12)
  $core.bool hasCurrentHostRev() => $_has(11);
  @$pb.TagNumber(12)
  void clearCurrentHostRev() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.String get hostEpoch => $_getSZ(12);
  @$pb.TagNumber(13)
  set hostEpoch($core.String value) => $_setString(12, value);
  @$pb.TagNumber(13)
  $core.bool hasHostEpoch() => $_has(12);
  @$pb.TagNumber(13)
  void clearHostEpoch() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.String get minClientVersion => $_getSZ(13);
  @$pb.TagNumber(14)
  set minClientVersion($core.String value) => $_setString(13, value);
  @$pb.TagNumber(14)
  $core.bool hasMinClientVersion() => $_has(13);
  @$pb.TagNumber(14)
  void clearMinClientVersion() => $_clearField(14);
}

/// EncryptedFrame wraps a serialized inner WireEnvelope using ChaCha20-Poly1305 AEAD so the
/// transport stays end-to-end encrypted across LAN, Tailscale, and untrusted relays.
class EncryptedFrame extends $pb.GeneratedMessage {
  factory EncryptedFrame({
    $core.int? keyEpoch,
    $fixnum.Int64? counter,
    $core.List<$core.int>? ciphertext,
  }) {
    final result = EncryptedFrame._();
    if (keyEpoch != null) result.keyEpoch = keyEpoch;
    if (counter != null) result.counter = counter;
    if (ciphertext != null) result.ciphertext = ciphertext;
    return result;
  }

  EncryptedFrame._();

  factory EncryptedFrame.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      EncryptedFrame()..mergeFromBuffer(data, registry);
  factory EncryptedFrame.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      EncryptedFrame()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'EncryptedFrame',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'conduit.wire.v1'),
      createEmptyInstance: EncryptedFrame.$_createMessage)
    ..aI(1, _omitFieldNames ? '' : 'keyEpoch', fieldType: $pb.PbFieldType.OU3)
    ..a<$fixnum.Int64>(2, _omitFieldNames ? '' : 'counter', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..a<$core.List<$core.int>>(
        3, _omitFieldNames ? '' : 'ciphertext', $pb.PbFieldType.OY)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EncryptedFrame clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EncryptedFrame copyWith(void Function(EncryptedFrame) updates) =>
      super.copyWith((message) => updates(message as EncryptedFrame))
          as EncryptedFrame;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use EncryptedFrame() / EncryptedFrame.new instead')
  static EncryptedFrame create() => EncryptedFrame._();
  static $pb.GeneratedMessage $_createMessage() => EncryptedFrame._();
  @$core.override
  EncryptedFrame createEmptyInstance() => EncryptedFrame._();
  @$core.pragma('dart2js:noInline')
  static EncryptedFrame getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<EncryptedFrame>(
          EncryptedFrame.$_createMessage);
  static EncryptedFrame? _defaultInstance;

  @$pb.TagNumber(1)
  $core.int get keyEpoch => $_getIZ(0);
  @$pb.TagNumber(1)
  set keyEpoch($core.int value) => $_setUnsignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasKeyEpoch() => $_has(0);
  @$pb.TagNumber(1)
  void clearKeyEpoch() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get counter => $_getI64(1);
  @$pb.TagNumber(2)
  set counter($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCounter() => $_has(1);
  @$pb.TagNumber(2)
  void clearCounter() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.List<$core.int> get ciphertext => $_getN(2);
  @$pb.TagNumber(3)
  set ciphertext($core.List<$core.int> value) => $_setBytes(2, value);
  @$pb.TagNumber(3)
  $core.bool hasCiphertext() => $_has(2);
  @$pb.TagNumber(3)
  void clearCiphertext() => $_clearField(3);
}

/// Ping tests application-layer liveness across flaky mobile networks and OS sleep states.
class Ping extends $pb.GeneratedMessage {
  factory Ping({
    $fixnum.Int64? nonce,
    $fixnum.Int64? tsMs,
  }) {
    final result = Ping._();
    if (nonce != null) result.nonce = nonce;
    if (tsMs != null) result.tsMs = tsMs;
    return result;
  }

  Ping._();

  factory Ping.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Ping()..mergeFromBuffer(data, registry);
  factory Ping.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Ping()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Ping',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'conduit.wire.v1'),
      createEmptyInstance: Ping.$_createMessage)
    ..a<$fixnum.Int64>(1, _omitFieldNames ? '' : 'nonce', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aInt64(2, _omitFieldNames ? '' : 'tsMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Ping clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Ping copyWith(void Function(Ping) updates) =>
      super.copyWith((message) => updates(message as Ping)) as Ping;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Ping() / Ping.new instead')
  static Ping create() => Ping._();
  static $pb.GeneratedMessage $_createMessage() => Ping._();
  @$core.override
  Ping createEmptyInstance() => Ping._();
  @$core.pragma('dart2js:noInline')
  static Ping getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Ping>(Ping.$_createMessage);
  static Ping? _defaultInstance;

  @$pb.TagNumber(1)
  $fixnum.Int64 get nonce => $_getI64(0);
  @$pb.TagNumber(1)
  set nonce($fixnum.Int64 value) => $_setInt64(0, value);
  @$pb.TagNumber(1)
  $core.bool hasNonce() => $_has(0);
  @$pb.TagNumber(1)
  void clearNonce() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get tsMs => $_getI64(1);
  @$pb.TagNumber(2)
  set tsMs($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTsMs() => $_has(1);
  @$pb.TagNumber(2)
  void clearTsMs() => $_clearField(2);
}

/// Pong replies to Ping with the matching nonce and authoritative server_now_ms for clock sync.
class Pong extends $pb.GeneratedMessage {
  factory Pong({
    $fixnum.Int64? nonce,
    $fixnum.Int64? tsMs,
    $fixnum.Int64? serverNowMs,
  }) {
    final result = Pong._();
    if (nonce != null) result.nonce = nonce;
    if (tsMs != null) result.tsMs = tsMs;
    if (serverNowMs != null) result.serverNowMs = serverNowMs;
    return result;
  }

  Pong._();

  factory Pong.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Pong()..mergeFromBuffer(data, registry);
  factory Pong.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Pong()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Pong',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'conduit.wire.v1'),
      createEmptyInstance: Pong.$_createMessage)
    ..a<$fixnum.Int64>(1, _omitFieldNames ? '' : 'nonce', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aInt64(2, _omitFieldNames ? '' : 'tsMs')
    ..aInt64(3, _omitFieldNames ? '' : 'serverNowMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Pong clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Pong copyWith(void Function(Pong) updates) =>
      super.copyWith((message) => updates(message as Pong)) as Pong;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Pong() / Pong.new instead')
  static Pong create() => Pong._();
  static $pb.GeneratedMessage $_createMessage() => Pong._();
  @$core.override
  Pong createEmptyInstance() => Pong._();
  @$core.pragma('dart2js:noInline')
  static Pong getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Pong>(Pong.$_createMessage);
  static Pong? _defaultInstance;

  @$pb.TagNumber(1)
  $fixnum.Int64 get nonce => $_getI64(0);
  @$pb.TagNumber(1)
  set nonce($fixnum.Int64 value) => $_setInt64(0, value);
  @$pb.TagNumber(1)
  $core.bool hasNonce() => $_has(0);
  @$pb.TagNumber(1)
  void clearNonce() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get tsMs => $_getI64(1);
  @$pb.TagNumber(2)
  set tsMs($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTsMs() => $_has(1);
  @$pb.TagNumber(2)
  void clearTsMs() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get serverNowMs => $_getI64(2);
  @$pb.TagNumber(3)
  set serverNowMs($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasServerNowMs() => $_has(2);
  @$pb.TagNumber(3)
  void clearServerNowMs() => $_clearField(3);
}

enum WireEnvelope_Message {
  pairRequest,
  pairResponse,
  clientHello,
  serverHello,
  encryptedFrame,
  ping,
  pong,
  protocolError,
  appPayload,
  notSet
}

/// WireEnvelope is the top-level transport frame exchanged over WebSocket / local IPC.
/// Legacy v2 business payload tags (17..22, 24) are permanently reserved; v3 business
/// payloads travel via opaque app_payload (tag 30) inside EncryptedFrame so access/wire
/// has ZERO compile-time dependency on business protocol versions.
class WireEnvelope extends $pb.GeneratedMessage {
  factory WireEnvelope({
    $core.int? v,
    $core.String? traceId,
    PairRequest? pairRequest,
    PairResponse? pairResponse,
    ClientHello? clientHello,
    ServerHello? serverHello,
    EncryptedFrame? encryptedFrame,
    Ping? ping,
    Pong? pong,
    ProtocolError? protocolError,
    $core.List<$core.int>? appPayload,
  }) {
    final result = WireEnvelope._();
    if (v != null) result.v = v;
    if (traceId != null) result.traceId = traceId;
    if (pairRequest != null) result.pairRequest = pairRequest;
    if (pairResponse != null) result.pairResponse = pairResponse;
    if (clientHello != null) result.clientHello = clientHello;
    if (serverHello != null) result.serverHello = serverHello;
    if (encryptedFrame != null) result.encryptedFrame = encryptedFrame;
    if (ping != null) result.ping = ping;
    if (pong != null) result.pong = pong;
    if (protocolError != null) result.protocolError = protocolError;
    if (appPayload != null) result.appPayload = appPayload;
    return result;
  }

  WireEnvelope._();

  factory WireEnvelope.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WireEnvelope()..mergeFromBuffer(data, registry);
  factory WireEnvelope.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WireEnvelope()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, WireEnvelope_Message>
      _WireEnvelope_MessageByTag = {
    10: WireEnvelope_Message.pairRequest,
    11: WireEnvelope_Message.pairResponse,
    12: WireEnvelope_Message.clientHello,
    13: WireEnvelope_Message.serverHello,
    14: WireEnvelope_Message.encryptedFrame,
    15: WireEnvelope_Message.ping,
    16: WireEnvelope_Message.pong,
    23: WireEnvelope_Message.protocolError,
    30: WireEnvelope_Message.appPayload,
    0: WireEnvelope_Message.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WireEnvelope',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'conduit.wire.v1'),
      createEmptyInstance: WireEnvelope.$_createMessage)
    ..oo(0, [10, 11, 12, 13, 14, 15, 16, 23, 30])
    ..aI(1, _omitFieldNames ? '' : 'v', fieldType: $pb.PbFieldType.OU3)
    ..aOS(2, _omitFieldNames ? '' : 'traceId')
    ..aOM<PairRequest>(10, _omitFieldNames ? '' : 'pairRequest',
        subBuilder: PairRequest.$_createMessage)
    ..aOM<PairResponse>(11, _omitFieldNames ? '' : 'pairResponse',
        subBuilder: PairResponse.$_createMessage)
    ..aOM<ClientHello>(12, _omitFieldNames ? '' : 'clientHello',
        subBuilder: ClientHello.$_createMessage)
    ..aOM<ServerHello>(13, _omitFieldNames ? '' : 'serverHello',
        subBuilder: ServerHello.$_createMessage)
    ..aOM<EncryptedFrame>(14, _omitFieldNames ? '' : 'encryptedFrame',
        subBuilder: EncryptedFrame.$_createMessage)
    ..aOM<Ping>(15, _omitFieldNames ? '' : 'ping',
        subBuilder: Ping.$_createMessage)
    ..aOM<Pong>(16, _omitFieldNames ? '' : 'pong',
        subBuilder: Pong.$_createMessage)
    ..aOM<ProtocolError>(23, _omitFieldNames ? '' : 'protocolError',
        subBuilder: ProtocolError.$_createMessage)
    ..a<$core.List<$core.int>>(
        30, _omitFieldNames ? '' : 'appPayload', $pb.PbFieldType.OY)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WireEnvelope clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WireEnvelope copyWith(void Function(WireEnvelope) updates) =>
      super.copyWith((message) => updates(message as WireEnvelope))
          as WireEnvelope;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use WireEnvelope() / WireEnvelope.new instead')
  static WireEnvelope create() => WireEnvelope._();
  static $pb.GeneratedMessage $_createMessage() => WireEnvelope._();
  @$core.override
  WireEnvelope createEmptyInstance() => WireEnvelope._();
  @$core.pragma('dart2js:noInline')
  static WireEnvelope getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<WireEnvelope>(
          WireEnvelope.$_createMessage);
  static WireEnvelope? _defaultInstance;

  @$pb.TagNumber(10)
  @$pb.TagNumber(11)
  @$pb.TagNumber(12)
  @$pb.TagNumber(13)
  @$pb.TagNumber(14)
  @$pb.TagNumber(15)
  @$pb.TagNumber(16)
  @$pb.TagNumber(23)
  @$pb.TagNumber(30)
  WireEnvelope_Message whichMessage() =>
      _WireEnvelope_MessageByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(10)
  @$pb.TagNumber(11)
  @$pb.TagNumber(12)
  @$pb.TagNumber(13)
  @$pb.TagNumber(14)
  @$pb.TagNumber(15)
  @$pb.TagNumber(16)
  @$pb.TagNumber(23)
  @$pb.TagNumber(30)
  void clearMessage() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  $core.int get v => $_getIZ(0);
  @$pb.TagNumber(1)
  set v($core.int value) => $_setUnsignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasV() => $_has(0);
  @$pb.TagNumber(1)
  void clearV() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get traceId => $_getSZ(1);
  @$pb.TagNumber(2)
  set traceId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTraceId() => $_has(1);
  @$pb.TagNumber(2)
  void clearTraceId() => $_clearField(2);

  @$pb.TagNumber(10)
  PairRequest get pairRequest => $_getN(2);
  @$pb.TagNumber(10)
  set pairRequest(PairRequest value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasPairRequest() => $_has(2);
  @$pb.TagNumber(10)
  void clearPairRequest() => $_clearField(10);
  @$pb.TagNumber(10)
  PairRequest ensurePairRequest() => $_ensure(2);

  @$pb.TagNumber(11)
  PairResponse get pairResponse => $_getN(3);
  @$pb.TagNumber(11)
  set pairResponse(PairResponse value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasPairResponse() => $_has(3);
  @$pb.TagNumber(11)
  void clearPairResponse() => $_clearField(11);
  @$pb.TagNumber(11)
  PairResponse ensurePairResponse() => $_ensure(3);

  @$pb.TagNumber(12)
  ClientHello get clientHello => $_getN(4);
  @$pb.TagNumber(12)
  set clientHello(ClientHello value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasClientHello() => $_has(4);
  @$pb.TagNumber(12)
  void clearClientHello() => $_clearField(12);
  @$pb.TagNumber(12)
  ClientHello ensureClientHello() => $_ensure(4);

  @$pb.TagNumber(13)
  ServerHello get serverHello => $_getN(5);
  @$pb.TagNumber(13)
  set serverHello(ServerHello value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasServerHello() => $_has(5);
  @$pb.TagNumber(13)
  void clearServerHello() => $_clearField(13);
  @$pb.TagNumber(13)
  ServerHello ensureServerHello() => $_ensure(5);

  @$pb.TagNumber(14)
  EncryptedFrame get encryptedFrame => $_getN(6);
  @$pb.TagNumber(14)
  set encryptedFrame(EncryptedFrame value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasEncryptedFrame() => $_has(6);
  @$pb.TagNumber(14)
  void clearEncryptedFrame() => $_clearField(14);
  @$pb.TagNumber(14)
  EncryptedFrame ensureEncryptedFrame() => $_ensure(6);

  @$pb.TagNumber(15)
  Ping get ping => $_getN(7);
  @$pb.TagNumber(15)
  set ping(Ping value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasPing() => $_has(7);
  @$pb.TagNumber(15)
  void clearPing() => $_clearField(15);
  @$pb.TagNumber(15)
  Ping ensurePing() => $_ensure(7);

  @$pb.TagNumber(16)
  Pong get pong => $_getN(8);
  @$pb.TagNumber(16)
  set pong(Pong value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasPong() => $_has(8);
  @$pb.TagNumber(16)
  void clearPong() => $_clearField(16);
  @$pb.TagNumber(16)
  Pong ensurePong() => $_ensure(8);

  @$pb.TagNumber(23)
  ProtocolError get protocolError => $_getN(9);
  @$pb.TagNumber(23)
  set protocolError(ProtocolError value) => $_setField(23, value);
  @$pb.TagNumber(23)
  $core.bool hasProtocolError() => $_has(9);
  @$pb.TagNumber(23)
  void clearProtocolError() => $_clearField(23);
  @$pb.TagNumber(23)
  ProtocolError ensureProtocolError() => $_ensure(9);

  /// Serialized application-layer envelope (e.g. conduit.v3.AppEnvelope) carried post-handshake.
  @$pb.TagNumber(30)
  $core.List<$core.int> get appPayload => $_getN(10);
  @$pb.TagNumber(30)
  set appPayload($core.List<$core.int> value) => $_setBytes(10, value);
  @$pb.TagNumber(30)
  $core.bool hasAppPayload() => $_has(10);
  @$pb.TagNumber(30)
  void clearAppPayload() => $_clearField(30);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
