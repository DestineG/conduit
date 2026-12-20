// This is a generated file - do not edit.
//
// Generated from conduit/v3/sources.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;

import 'control.pb.dart' as $0;
import 'sources.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'sources.pbenum.dart';

class DataSource extends $pb.GeneratedMessage {
  factory DataSource({
    $core.String? sourceId,
    SourceKind? kind,
    $core.String? label,
    $core.String? pathHint,
    $core.bool? sessionsEnabled,
    $core.bool? usageEnabled,
    $core.bool? readOnly,
    $core.bool? available,
    ScanState? scanState,
    $fixnum.Int64? lastScanMs,
    $core.String? errorCode,
    $core.bool? supportsUsage,
    $core.bool? supportsSessions,
    $fixnum.Int64? recentSessionCount,
    $fixnum.Int64? lastActivityMs,
  }) {
    final result = DataSource._();
    if (sourceId != null) result.sourceId = sourceId;
    if (kind != null) result.kind = kind;
    if (label != null) result.label = label;
    if (pathHint != null) result.pathHint = pathHint;
    if (sessionsEnabled != null) result.sessionsEnabled = sessionsEnabled;
    if (usageEnabled != null) result.usageEnabled = usageEnabled;
    if (readOnly != null) result.readOnly = readOnly;
    if (available != null) result.available = available;
    if (scanState != null) result.scanState = scanState;
    if (lastScanMs != null) result.lastScanMs = lastScanMs;
    if (errorCode != null) result.errorCode = errorCode;
    if (supportsUsage != null) result.supportsUsage = supportsUsage;
    if (supportsSessions != null) result.supportsSessions = supportsSessions;
    if (recentSessionCount != null)
      result.recentSessionCount = recentSessionCount;
    if (lastActivityMs != null) result.lastActivityMs = lastActivityMs;
    return result;
  }

  DataSource._();

  factory DataSource.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DataSource()..mergeFromBuffer(data, registry);
  factory DataSource.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DataSource()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DataSource',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: DataSource.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sourceId')
    ..aE<SourceKind>(2, _omitFieldNames ? '' : 'kind',
        enumValues: SourceKind.values)
    ..aOS(3, _omitFieldNames ? '' : 'label')
    ..aOS(4, _omitFieldNames ? '' : 'pathHint')
    ..aOB(5, _omitFieldNames ? '' : 'sessionsEnabled')
    ..aOB(6, _omitFieldNames ? '' : 'usageEnabled')
    ..aOB(7, _omitFieldNames ? '' : 'readOnly')
    ..aOB(8, _omitFieldNames ? '' : 'available')
    ..aE<ScanState>(9, _omitFieldNames ? '' : 'scanState',
        enumValues: ScanState.values)
    ..aInt64(10, _omitFieldNames ? '' : 'lastScanMs')
    ..aOS(11, _omitFieldNames ? '' : 'errorCode')
    ..aOB(12, _omitFieldNames ? '' : 'supportsUsage')
    ..aOB(13, _omitFieldNames ? '' : 'supportsSessions')
    ..aInt64(14, _omitFieldNames ? '' : 'recentSessionCount')
    ..aInt64(15, _omitFieldNames ? '' : 'lastActivityMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DataSource clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DataSource copyWith(void Function(DataSource) updates) =>
      super.copyWith((message) => updates(message as DataSource)) as DataSource;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use DataSource() / DataSource.new instead')
  static DataSource create() => DataSource._();
  static $pb.GeneratedMessage $_createMessage() => DataSource._();
  @$core.override
  DataSource createEmptyInstance() => DataSource._();
  @$core.pragma('dart2js:noInline')
  static DataSource getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DataSource>(DataSource.$_createMessage);
  static DataSource? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sourceId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sourceId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSourceId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSourceId() => $_clearField(1);

  @$pb.TagNumber(2)
  SourceKind get kind => $_getN(1);
  @$pb.TagNumber(2)
  set kind(SourceKind value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasKind() => $_has(1);
  @$pb.TagNumber(2)
  void clearKind() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get label => $_getSZ(2);
  @$pb.TagNumber(3)
  set label($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasLabel() => $_has(2);
  @$pb.TagNumber(3)
  void clearLabel() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get pathHint => $_getSZ(3);
  @$pb.TagNumber(4)
  set pathHint($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasPathHint() => $_has(3);
  @$pb.TagNumber(4)
  void clearPathHint() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get sessionsEnabled => $_getBF(4);
  @$pb.TagNumber(5)
  set sessionsEnabled($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasSessionsEnabled() => $_has(4);
  @$pb.TagNumber(5)
  void clearSessionsEnabled() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get usageEnabled => $_getBF(5);
  @$pb.TagNumber(6)
  set usageEnabled($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasUsageEnabled() => $_has(5);
  @$pb.TagNumber(6)
  void clearUsageEnabled() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.bool get readOnly => $_getBF(6);
  @$pb.TagNumber(7)
  set readOnly($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasReadOnly() => $_has(6);
  @$pb.TagNumber(7)
  void clearReadOnly() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.bool get available => $_getBF(7);
  @$pb.TagNumber(8)
  set available($core.bool value) => $_setBool(7, value);
  @$pb.TagNumber(8)
  $core.bool hasAvailable() => $_has(7);
  @$pb.TagNumber(8)
  void clearAvailable() => $_clearField(8);

  @$pb.TagNumber(9)
  ScanState get scanState => $_getN(8);
  @$pb.TagNumber(9)
  set scanState(ScanState value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasScanState() => $_has(8);
  @$pb.TagNumber(9)
  void clearScanState() => $_clearField(9);

  @$pb.TagNumber(10)
  $fixnum.Int64 get lastScanMs => $_getI64(9);
  @$pb.TagNumber(10)
  set lastScanMs($fixnum.Int64 value) => $_setInt64(9, value);
  @$pb.TagNumber(10)
  $core.bool hasLastScanMs() => $_has(9);
  @$pb.TagNumber(10)
  void clearLastScanMs() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.String get errorCode => $_getSZ(10);
  @$pb.TagNumber(11)
  set errorCode($core.String value) => $_setString(10, value);
  @$pb.TagNumber(11)
  $core.bool hasErrorCode() => $_has(10);
  @$pb.TagNumber(11)
  void clearErrorCode() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.bool get supportsUsage => $_getBF(11);
  @$pb.TagNumber(12)
  set supportsUsage($core.bool value) => $_setBool(11, value);
  @$pb.TagNumber(12)
  $core.bool hasSupportsUsage() => $_has(11);
  @$pb.TagNumber(12)
  void clearSupportsUsage() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.bool get supportsSessions => $_getBF(12);
  @$pb.TagNumber(13)
  set supportsSessions($core.bool value) => $_setBool(12, value);
  @$pb.TagNumber(13)
  $core.bool hasSupportsSessions() => $_has(12);
  @$pb.TagNumber(13)
  void clearSupportsSessions() => $_clearField(13);

  @$pb.TagNumber(14)
  $fixnum.Int64 get recentSessionCount => $_getI64(13);
  @$pb.TagNumber(14)
  set recentSessionCount($fixnum.Int64 value) => $_setInt64(13, value);
  @$pb.TagNumber(14)
  $core.bool hasRecentSessionCount() => $_has(13);
  @$pb.TagNumber(14)
  void clearRecentSessionCount() => $_clearField(14);

  @$pb.TagNumber(15)
  $fixnum.Int64 get lastActivityMs => $_getI64(14);
  @$pb.TagNumber(15)
  set lastActivityMs($fixnum.Int64 value) => $_setInt64(14, value);
  @$pb.TagNumber(15)
  $core.bool hasLastActivityMs() => $_has(14);
  @$pb.TagNumber(15)
  void clearLastActivityMs() => $_clearField(15);
}

class AgentSources extends $pb.GeneratedMessage {
  factory AgentSources({
    $core.String? agentId,
    $fixnum.Int64? configRev,
    $core.Iterable<DataSource>? sources,
    $fixnum.Int64? usageRev,
  }) {
    final result = AgentSources._();
    if (agentId != null) result.agentId = agentId;
    if (configRev != null) result.configRev = configRev;
    if (sources != null) result.sources.addAll(sources);
    if (usageRev != null) result.usageRev = usageRev;
    return result;
  }

  AgentSources._();

  factory AgentSources.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentSources()..mergeFromBuffer(data, registry);
  factory AgentSources.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentSources()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AgentSources',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AgentSources.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'agentId')
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'configRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..pPM<DataSource>(3, _omitFieldNames ? '' : 'sources',
        subBuilder: DataSource.$_createMessage)
    ..a<$fixnum.Int64>(
        4, _omitFieldNames ? '' : 'usageRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentSources clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentSources copyWith(void Function(AgentSources) updates) =>
      super.copyWith((message) => updates(message as AgentSources))
          as AgentSources;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AgentSources() / AgentSources.new instead')
  static AgentSources create() => AgentSources._();
  static $pb.GeneratedMessage $_createMessage() => AgentSources._();
  @$core.override
  AgentSources createEmptyInstance() => AgentSources._();
  @$core.pragma('dart2js:noInline')
  static AgentSources getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<AgentSources>(
          AgentSources.$_createMessage);
  static AgentSources? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get agentId => $_getSZ(0);
  @$pb.TagNumber(1)
  set agentId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAgentId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAgentId() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get configRev => $_getI64(1);
  @$pb.TagNumber(2)
  set configRev($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasConfigRev() => $_has(1);
  @$pb.TagNumber(2)
  void clearConfigRev() => $_clearField(2);

  @$pb.TagNumber(3)
  $pb.PbList<DataSource> get sources => $_getList(2);

  @$pb.TagNumber(4)
  $fixnum.Int64 get usageRev => $_getI64(3);
  @$pb.TagNumber(4)
  set usageRev($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasUsageRev() => $_has(3);
  @$pb.TagNumber(4)
  void clearUsageRev() => $_clearField(4);
}

class SourceSelection extends $pb.GeneratedMessage {
  factory SourceSelection({
    $core.String? sourceId,
    $core.bool? sessionsEnabled,
    $core.bool? usageEnabled,
  }) {
    final result = SourceSelection._();
    if (sourceId != null) result.sourceId = sourceId;
    if (sessionsEnabled != null) result.sessionsEnabled = sessionsEnabled;
    if (usageEnabled != null) result.usageEnabled = usageEnabled;
    return result;
  }

  SourceSelection._();

  factory SourceSelection.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SourceSelection()..mergeFromBuffer(data, registry);
  factory SourceSelection.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SourceSelection()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SourceSelection',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SourceSelection.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sourceId')
    ..aOB(2, _omitFieldNames ? '' : 'sessionsEnabled')
    ..aOB(3, _omitFieldNames ? '' : 'usageEnabled')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SourceSelection clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SourceSelection copyWith(void Function(SourceSelection) updates) =>
      super.copyWith((message) => updates(message as SourceSelection))
          as SourceSelection;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SourceSelection() / SourceSelection.new instead')
  static SourceSelection create() => SourceSelection._();
  static $pb.GeneratedMessage $_createMessage() => SourceSelection._();
  @$core.override
  SourceSelection createEmptyInstance() => SourceSelection._();
  @$core.pragma('dart2js:noInline')
  static SourceSelection getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SourceSelection>(
          SourceSelection.$_createMessage);
  static SourceSelection? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sourceId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sourceId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSourceId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSourceId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get sessionsEnabled => $_getBF(1);
  @$pb.TagNumber(2)
  set sessionsEnabled($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionsEnabled() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionsEnabled() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get usageEnabled => $_getBF(2);
  @$pb.TagNumber(3)
  set usageEnabled($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasUsageEnabled() => $_has(2);
  @$pb.TagNumber(3)
  void clearUsageEnabled() => $_clearField(3);
}

class CustomSource extends $pb.GeneratedMessage {
  factory CustomSource({
    $core.String? root,
    $core.String? label,
    $core.bool? sessionsEnabled,
    $core.bool? usageEnabled,
  }) {
    final result = CustomSource._();
    if (root != null) result.root = root;
    if (label != null) result.label = label;
    if (sessionsEnabled != null) result.sessionsEnabled = sessionsEnabled;
    if (usageEnabled != null) result.usageEnabled = usageEnabled;
    return result;
  }

  CustomSource._();

  factory CustomSource.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CustomSource()..mergeFromBuffer(data, registry);
  factory CustomSource.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CustomSource()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CustomSource',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: CustomSource.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'root')
    ..aOS(2, _omitFieldNames ? '' : 'label')
    ..aOB(3, _omitFieldNames ? '' : 'sessionsEnabled')
    ..aOB(4, _omitFieldNames ? '' : 'usageEnabled')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CustomSource clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CustomSource copyWith(void Function(CustomSource) updates) =>
      super.copyWith((message) => updates(message as CustomSource))
          as CustomSource;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use CustomSource() / CustomSource.new instead')
  static CustomSource create() => CustomSource._();
  static $pb.GeneratedMessage $_createMessage() => CustomSource._();
  @$core.override
  CustomSource createEmptyInstance() => CustomSource._();
  @$core.pragma('dart2js:noInline')
  static CustomSource getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<CustomSource>(
          CustomSource.$_createMessage);
  static CustomSource? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get root => $_getSZ(0);
  @$pb.TagNumber(1)
  set root($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRoot() => $_has(0);
  @$pb.TagNumber(1)
  void clearRoot() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get label => $_getSZ(1);
  @$pb.TagNumber(2)
  set label($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLabel() => $_has(1);
  @$pb.TagNumber(2)
  void clearLabel() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get sessionsEnabled => $_getBF(2);
  @$pb.TagNumber(3)
  set sessionsEnabled($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSessionsEnabled() => $_has(2);
  @$pb.TagNumber(3)
  void clearSessionsEnabled() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get usageEnabled => $_getBF(3);
  @$pb.TagNumber(4)
  set usageEnabled($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasUsageEnabled() => $_has(3);
  @$pb.TagNumber(4)
  void clearUsageEnabled() => $_clearField(4);
}

class AgentQuota extends $pb.GeneratedMessage {
  factory AgentQuota({
    $core.Iterable<$0.QuotaWindow>? windows,
    QuotaSignal? signal,
    $core.String? sourceId,
    $core.String? sourceLabel,
    $fixnum.Int64? observedMs,
    $core.bool? stale,
    $core.String? statusCode,
    $core.String? sourceNote,
  }) {
    final result = AgentQuota._();
    if (windows != null) result.windows.addAll(windows);
    if (signal != null) result.signal = signal;
    if (sourceId != null) result.sourceId = sourceId;
    if (sourceLabel != null) result.sourceLabel = sourceLabel;
    if (observedMs != null) result.observedMs = observedMs;
    if (stale != null) result.stale = stale;
    if (statusCode != null) result.statusCode = statusCode;
    if (sourceNote != null) result.sourceNote = sourceNote;
    return result;
  }

  AgentQuota._();

  factory AgentQuota.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentQuota()..mergeFromBuffer(data, registry);
  factory AgentQuota.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentQuota()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AgentQuota',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AgentQuota.$_createMessage)
    ..pPM<$0.QuotaWindow>(1, _omitFieldNames ? '' : 'windows',
        subBuilder: $0.QuotaWindow.$_createMessage)
    ..aE<QuotaSignal>(2, _omitFieldNames ? '' : 'signal',
        enumValues: QuotaSignal.values)
    ..aOS(3, _omitFieldNames ? '' : 'sourceId')
    ..aOS(4, _omitFieldNames ? '' : 'sourceLabel')
    ..aInt64(5, _omitFieldNames ? '' : 'observedMs')
    ..aOB(6, _omitFieldNames ? '' : 'stale')
    ..aOS(7, _omitFieldNames ? '' : 'statusCode')
    ..aOS(8, _omitFieldNames ? '' : 'sourceNote')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentQuota clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentQuota copyWith(void Function(AgentQuota) updates) =>
      super.copyWith((message) => updates(message as AgentQuota)) as AgentQuota;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AgentQuota() / AgentQuota.new instead')
  static AgentQuota create() => AgentQuota._();
  static $pb.GeneratedMessage $_createMessage() => AgentQuota._();
  @$core.override
  AgentQuota createEmptyInstance() => AgentQuota._();
  @$core.pragma('dart2js:noInline')
  static AgentQuota getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AgentQuota>(AgentQuota.$_createMessage);
  static AgentQuota? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$0.QuotaWindow> get windows => $_getList(0);

  @$pb.TagNumber(2)
  QuotaSignal get signal => $_getN(1);
  @$pb.TagNumber(2)
  set signal(QuotaSignal value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasSignal() => $_has(1);
  @$pb.TagNumber(2)
  void clearSignal() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get sourceId => $_getSZ(2);
  @$pb.TagNumber(3)
  set sourceId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSourceId() => $_has(2);
  @$pb.TagNumber(3)
  void clearSourceId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get sourceLabel => $_getSZ(3);
  @$pb.TagNumber(4)
  set sourceLabel($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasSourceLabel() => $_has(3);
  @$pb.TagNumber(4)
  void clearSourceLabel() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get observedMs => $_getI64(4);
  @$pb.TagNumber(5)
  set observedMs($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasObservedMs() => $_has(4);
  @$pb.TagNumber(5)
  void clearObservedMs() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get stale => $_getBF(5);
  @$pb.TagNumber(6)
  set stale($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasStale() => $_has(5);
  @$pb.TagNumber(6)
  void clearStale() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get statusCode => $_getSZ(6);
  @$pb.TagNumber(7)
  set statusCode($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasStatusCode() => $_has(6);
  @$pb.TagNumber(7)
  void clearStatusCode() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get sourceNote => $_getSZ(7);
  @$pb.TagNumber(8)
  set sourceNote($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasSourceNote() => $_has(7);
  @$pb.TagNumber(8)
  void clearSourceNote() => $_clearField(8);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
