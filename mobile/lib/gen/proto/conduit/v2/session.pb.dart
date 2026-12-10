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

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;

import 'control.pb.dart' as $0;
import 'session.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'session.pbenum.dart';

/// Capabilities declares what features an agent adapter or specific session genuinely supports.
/// Mobile clients MUST render and gate interactive controls purely from Capabilities and
/// ControlScope rather than hardcoding vendor-specific branches.
class Capabilities extends $pb.GeneratedMessage {
  factory Capabilities({
    ApprovalCapability? interactiveApproval,
    $core.bool? approvalArgOverwrite,
    StreamingGranularity? streamingGranularity,
    $core.bool? structuredDiff,
    $core.bool? subagentGraph,
    $core.bool? artifacts,
    InterruptCapability? interrupt,
    $core.bool? sendMessage,
    $core.bool? createSession,
    $core.bool? attachExistingDesktopSession,
    $core.bool? rawTerminal,
    $core.bool? historyPagination,
    $core.bool? messageQueue,
    $core.bool? fileAccess,
    $core.bool? automations,
    $core.bool? canRenameSession,
    $core.bool? canPinSession,
    $core.bool? canArchiveSession,
    $core.bool? canDeleteSession,
    $0.ControlScope? modelScope,
    $0.ControlScope? slashCommandScope,
    $0.ControlScope? permissionScope,
    $core.Iterable<$core.String>? supportedAttachments,
    $core.Iterable<$core.String>? vendorExtensions,
  }) {
    final result = Capabilities._();
    if (interactiveApproval != null)
      result.interactiveApproval = interactiveApproval;
    if (approvalArgOverwrite != null)
      result.approvalArgOverwrite = approvalArgOverwrite;
    if (streamingGranularity != null)
      result.streamingGranularity = streamingGranularity;
    if (structuredDiff != null) result.structuredDiff = structuredDiff;
    if (subagentGraph != null) result.subagentGraph = subagentGraph;
    if (artifacts != null) result.artifacts = artifacts;
    if (interrupt != null) result.interrupt = interrupt;
    if (sendMessage != null) result.sendMessage = sendMessage;
    if (createSession != null) result.createSession = createSession;
    if (attachExistingDesktopSession != null)
      result.attachExistingDesktopSession = attachExistingDesktopSession;
    if (rawTerminal != null) result.rawTerminal = rawTerminal;
    if (historyPagination != null) result.historyPagination = historyPagination;
    if (messageQueue != null) result.messageQueue = messageQueue;
    if (fileAccess != null) result.fileAccess = fileAccess;
    if (automations != null) result.automations = automations;
    if (canRenameSession != null) result.canRenameSession = canRenameSession;
    if (canPinSession != null) result.canPinSession = canPinSession;
    if (canArchiveSession != null) result.canArchiveSession = canArchiveSession;
    if (canDeleteSession != null) result.canDeleteSession = canDeleteSession;
    if (modelScope != null) result.modelScope = modelScope;
    if (slashCommandScope != null) result.slashCommandScope = slashCommandScope;
    if (permissionScope != null) result.permissionScope = permissionScope;
    if (supportedAttachments != null)
      result.supportedAttachments.addAll(supportedAttachments);
    if (vendorExtensions != null)
      result.vendorExtensions.addAll(vendorExtensions);
    return result;
  }

  Capabilities._();

  factory Capabilities.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Capabilities()..mergeFromBuffer(data, registry);
  factory Capabilities.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Capabilities()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Capabilities',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: Capabilities.$_createMessage)
    ..aE<ApprovalCapability>(1, _omitFieldNames ? '' : 'interactiveApproval',
        enumValues: ApprovalCapability.values)
    ..aOB(2, _omitFieldNames ? '' : 'approvalArgOverwrite')
    ..aE<StreamingGranularity>(3, _omitFieldNames ? '' : 'streamingGranularity',
        enumValues: StreamingGranularity.values)
    ..aOB(4, _omitFieldNames ? '' : 'structuredDiff')
    ..aOB(5, _omitFieldNames ? '' : 'subagentGraph')
    ..aOB(6, _omitFieldNames ? '' : 'artifacts')
    ..aE<InterruptCapability>(7, _omitFieldNames ? '' : 'interrupt',
        enumValues: InterruptCapability.values)
    ..aOB(8, _omitFieldNames ? '' : 'sendMessage')
    ..aOB(9, _omitFieldNames ? '' : 'createSession')
    ..aOB(10, _omitFieldNames ? '' : 'attachExistingDesktopSession')
    ..aOB(11, _omitFieldNames ? '' : 'rawTerminal')
    ..aOB(12, _omitFieldNames ? '' : 'historyPagination')
    ..aOB(13, _omitFieldNames ? '' : 'messageQueue')
    ..aOB(14, _omitFieldNames ? '' : 'fileAccess')
    ..aOB(15, _omitFieldNames ? '' : 'automations')
    ..aOB(16, _omitFieldNames ? '' : 'canRenameSession')
    ..aOB(17, _omitFieldNames ? '' : 'canPinSession')
    ..aOB(18, _omitFieldNames ? '' : 'canArchiveSession')
    ..aOB(19, _omitFieldNames ? '' : 'canDeleteSession')
    ..aE<$0.ControlScope>(20, _omitFieldNames ? '' : 'modelScope',
        enumValues: $0.ControlScope.values)
    ..aE<$0.ControlScope>(21, _omitFieldNames ? '' : 'slashCommandScope',
        enumValues: $0.ControlScope.values)
    ..aE<$0.ControlScope>(22, _omitFieldNames ? '' : 'permissionScope',
        enumValues: $0.ControlScope.values)
    ..pPS(23, _omitFieldNames ? '' : 'supportedAttachments')
    ..pPS(24, _omitFieldNames ? '' : 'vendorExtensions')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Capabilities clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Capabilities copyWith(void Function(Capabilities) updates) =>
      super.copyWith((message) => updates(message as Capabilities))
          as Capabilities;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Capabilities() / Capabilities.new instead')
  static Capabilities create() => Capabilities._();
  static $pb.GeneratedMessage $_createMessage() => Capabilities._();
  @$core.override
  Capabilities createEmptyInstance() => Capabilities._();
  @$core.pragma('dart2js:noInline')
  static Capabilities getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<Capabilities>(
          Capabilities.$_createMessage);
  static Capabilities? _defaultInstance;

  @$pb.TagNumber(1)
  ApprovalCapability get interactiveApproval => $_getN(0);
  @$pb.TagNumber(1)
  set interactiveApproval(ApprovalCapability value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasInteractiveApproval() => $_has(0);
  @$pb.TagNumber(1)
  void clearInteractiveApproval() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get approvalArgOverwrite => $_getBF(1);
  @$pb.TagNumber(2)
  set approvalArgOverwrite($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasApprovalArgOverwrite() => $_has(1);
  @$pb.TagNumber(2)
  void clearApprovalArgOverwrite() => $_clearField(2);

  @$pb.TagNumber(3)
  StreamingGranularity get streamingGranularity => $_getN(2);
  @$pb.TagNumber(3)
  set streamingGranularity(StreamingGranularity value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasStreamingGranularity() => $_has(2);
  @$pb.TagNumber(3)
  void clearStreamingGranularity() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get structuredDiff => $_getBF(3);
  @$pb.TagNumber(4)
  set structuredDiff($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasStructuredDiff() => $_has(3);
  @$pb.TagNumber(4)
  void clearStructuredDiff() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get subagentGraph => $_getBF(4);
  @$pb.TagNumber(5)
  set subagentGraph($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasSubagentGraph() => $_has(4);
  @$pb.TagNumber(5)
  void clearSubagentGraph() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get artifacts => $_getBF(5);
  @$pb.TagNumber(6)
  set artifacts($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasArtifacts() => $_has(5);
  @$pb.TagNumber(6)
  void clearArtifacts() => $_clearField(6);

  @$pb.TagNumber(7)
  InterruptCapability get interrupt => $_getN(6);
  @$pb.TagNumber(7)
  set interrupt(InterruptCapability value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasInterrupt() => $_has(6);
  @$pb.TagNumber(7)
  void clearInterrupt() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.bool get sendMessage => $_getBF(7);
  @$pb.TagNumber(8)
  set sendMessage($core.bool value) => $_setBool(7, value);
  @$pb.TagNumber(8)
  $core.bool hasSendMessage() => $_has(7);
  @$pb.TagNumber(8)
  void clearSendMessage() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.bool get createSession => $_getBF(8);
  @$pb.TagNumber(9)
  set createSession($core.bool value) => $_setBool(8, value);
  @$pb.TagNumber(9)
  $core.bool hasCreateSession() => $_has(8);
  @$pb.TagNumber(9)
  void clearCreateSession() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.bool get attachExistingDesktopSession => $_getBF(9);
  @$pb.TagNumber(10)
  set attachExistingDesktopSession($core.bool value) => $_setBool(9, value);
  @$pb.TagNumber(10)
  $core.bool hasAttachExistingDesktopSession() => $_has(9);
  @$pb.TagNumber(10)
  void clearAttachExistingDesktopSession() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.bool get rawTerminal => $_getBF(10);
  @$pb.TagNumber(11)
  set rawTerminal($core.bool value) => $_setBool(10, value);
  @$pb.TagNumber(11)
  $core.bool hasRawTerminal() => $_has(10);
  @$pb.TagNumber(11)
  void clearRawTerminal() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.bool get historyPagination => $_getBF(11);
  @$pb.TagNumber(12)
  set historyPagination($core.bool value) => $_setBool(11, value);
  @$pb.TagNumber(12)
  $core.bool hasHistoryPagination() => $_has(11);
  @$pb.TagNumber(12)
  void clearHistoryPagination() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.bool get messageQueue => $_getBF(12);
  @$pb.TagNumber(13)
  set messageQueue($core.bool value) => $_setBool(12, value);
  @$pb.TagNumber(13)
  $core.bool hasMessageQueue() => $_has(12);
  @$pb.TagNumber(13)
  void clearMessageQueue() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.bool get fileAccess => $_getBF(13);
  @$pb.TagNumber(14)
  set fileAccess($core.bool value) => $_setBool(13, value);
  @$pb.TagNumber(14)
  $core.bool hasFileAccess() => $_has(13);
  @$pb.TagNumber(14)
  void clearFileAccess() => $_clearField(14);

  @$pb.TagNumber(15)
  $core.bool get automations => $_getBF(14);
  @$pb.TagNumber(15)
  set automations($core.bool value) => $_setBool(14, value);
  @$pb.TagNumber(15)
  $core.bool hasAutomations() => $_has(14);
  @$pb.TagNumber(15)
  void clearAutomations() => $_clearField(15);

  @$pb.TagNumber(16)
  $core.bool get canRenameSession => $_getBF(15);
  @$pb.TagNumber(16)
  set canRenameSession($core.bool value) => $_setBool(15, value);
  @$pb.TagNumber(16)
  $core.bool hasCanRenameSession() => $_has(15);
  @$pb.TagNumber(16)
  void clearCanRenameSession() => $_clearField(16);

  @$pb.TagNumber(17)
  $core.bool get canPinSession => $_getBF(16);
  @$pb.TagNumber(17)
  set canPinSession($core.bool value) => $_setBool(16, value);
  @$pb.TagNumber(17)
  $core.bool hasCanPinSession() => $_has(16);
  @$pb.TagNumber(17)
  void clearCanPinSession() => $_clearField(17);

  @$pb.TagNumber(18)
  $core.bool get canArchiveSession => $_getBF(17);
  @$pb.TagNumber(18)
  set canArchiveSession($core.bool value) => $_setBool(17, value);
  @$pb.TagNumber(18)
  $core.bool hasCanArchiveSession() => $_has(17);
  @$pb.TagNumber(18)
  void clearCanArchiveSession() => $_clearField(18);

  @$pb.TagNumber(19)
  $core.bool get canDeleteSession => $_getBF(18);
  @$pb.TagNumber(19)
  set canDeleteSession($core.bool value) => $_setBool(18, value);
  @$pb.TagNumber(19)
  $core.bool hasCanDeleteSession() => $_has(18);
  @$pb.TagNumber(19)
  void clearCanDeleteSession() => $_clearField(19);

  @$pb.TagNumber(20)
  $0.ControlScope get modelScope => $_getN(19);
  @$pb.TagNumber(20)
  set modelScope($0.ControlScope value) => $_setField(20, value);
  @$pb.TagNumber(20)
  $core.bool hasModelScope() => $_has(19);
  @$pb.TagNumber(20)
  void clearModelScope() => $_clearField(20);

  @$pb.TagNumber(21)
  $0.ControlScope get slashCommandScope => $_getN(20);
  @$pb.TagNumber(21)
  set slashCommandScope($0.ControlScope value) => $_setField(21, value);
  @$pb.TagNumber(21)
  $core.bool hasSlashCommandScope() => $_has(20);
  @$pb.TagNumber(21)
  void clearSlashCommandScope() => $_clearField(21);

  @$pb.TagNumber(22)
  $0.ControlScope get permissionScope => $_getN(21);
  @$pb.TagNumber(22)
  set permissionScope($0.ControlScope value) => $_setField(22, value);
  @$pb.TagNumber(22)
  $core.bool hasPermissionScope() => $_has(21);
  @$pb.TagNumber(22)
  void clearPermissionScope() => $_clearField(22);

  @$pb.TagNumber(23)
  $pb.PbList<$core.String> get supportedAttachments => $_getList(22);

  /// Strictly reserved for true single-vendor experimental extensions; never for core features.
  @$pb.TagNumber(24)
  $pb.PbList<$core.String> get vendorExtensions => $_getList(23);
}

/// AgentInfo describes a backend agent adapter registered with the local gateway.
class AgentInfo extends $pb.GeneratedMessage {
  factory AgentInfo({
    $core.String? agentId,
    $core.String? displayName,
    $core.String? version,
    $core.bool? available,
    $core.String? unavailableReason,
    Capabilities? defaultCapabilities,
  }) {
    final result = AgentInfo._();
    if (agentId != null) result.agentId = agentId;
    if (displayName != null) result.displayName = displayName;
    if (version != null) result.version = version;
    if (available != null) result.available = available;
    if (unavailableReason != null) result.unavailableReason = unavailableReason;
    if (defaultCapabilities != null)
      result.defaultCapabilities = defaultCapabilities;
    return result;
  }

  AgentInfo._();

  factory AgentInfo.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentInfo()..mergeFromBuffer(data, registry);
  factory AgentInfo.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentInfo()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AgentInfo',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: AgentInfo.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'agentId')
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOS(3, _omitFieldNames ? '' : 'version')
    ..aOB(4, _omitFieldNames ? '' : 'available')
    ..aOS(5, _omitFieldNames ? '' : 'unavailableReason')
    ..aOM<Capabilities>(6, _omitFieldNames ? '' : 'defaultCapabilities',
        subBuilder: Capabilities.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentInfo clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentInfo copyWith(void Function(AgentInfo) updates) =>
      super.copyWith((message) => updates(message as AgentInfo)) as AgentInfo;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AgentInfo() / AgentInfo.new instead')
  static AgentInfo create() => AgentInfo._();
  static $pb.GeneratedMessage $_createMessage() => AgentInfo._();
  @$core.override
  AgentInfo createEmptyInstance() => AgentInfo._();
  @$core.pragma('dart2js:noInline')
  static AgentInfo getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AgentInfo>(AgentInfo.$_createMessage);
  static AgentInfo? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get agentId => $_getSZ(0);
  @$pb.TagNumber(1)
  set agentId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAgentId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAgentId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get version => $_getSZ(2);
  @$pb.TagNumber(3)
  set version($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasVersion() => $_has(2);
  @$pb.TagNumber(3)
  void clearVersion() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get available => $_getBF(3);
  @$pb.TagNumber(4)
  set available($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAvailable() => $_has(3);
  @$pb.TagNumber(4)
  void clearAvailable() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get unavailableReason => $_getSZ(4);
  @$pb.TagNumber(5)
  set unavailableReason($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasUnavailableReason() => $_has(4);
  @$pb.TagNumber(5)
  void clearUnavailableReason() => $_clearField(5);

  @$pb.TagNumber(6)
  Capabilities get defaultCapabilities => $_getN(5);
  @$pb.TagNumber(6)
  set defaultCapabilities(Capabilities value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasDefaultCapabilities() => $_has(5);
  @$pb.TagNumber(6)
  void clearDefaultCapabilities() => $_clearField(6);
  @$pb.TagNumber(6)
  Capabilities ensureDefaultCapabilities() => $_ensure(5);
}

/// UsageMetrics captures cumulative token and cost accounting when reported by an adapter.
class UsageMetrics extends $pb.GeneratedMessage {
  factory UsageMetrics({
    $fixnum.Int64? inputTokens,
    $fixnum.Int64? outputTokens,
    $fixnum.Int64? cachedInputTokens,
    $core.double? estimatedCostUsd,
  }) {
    final result = UsageMetrics._();
    if (inputTokens != null) result.inputTokens = inputTokens;
    if (outputTokens != null) result.outputTokens = outputTokens;
    if (cachedInputTokens != null) result.cachedInputTokens = cachedInputTokens;
    if (estimatedCostUsd != null) result.estimatedCostUsd = estimatedCostUsd;
    return result;
  }

  UsageMetrics._();

  factory UsageMetrics.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UsageMetrics()..mergeFromBuffer(data, registry);
  factory UsageMetrics.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UsageMetrics()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UsageMetrics',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: UsageMetrics.$_createMessage)
    ..aInt64(1, _omitFieldNames ? '' : 'inputTokens')
    ..aInt64(2, _omitFieldNames ? '' : 'outputTokens')
    ..aInt64(3, _omitFieldNames ? '' : 'cachedInputTokens')
    ..aD(4, _omitFieldNames ? '' : 'estimatedCostUsd')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UsageMetrics clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UsageMetrics copyWith(void Function(UsageMetrics) updates) =>
      super.copyWith((message) => updates(message as UsageMetrics))
          as UsageMetrics;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use UsageMetrics() / UsageMetrics.new instead')
  static UsageMetrics create() => UsageMetrics._();
  static $pb.GeneratedMessage $_createMessage() => UsageMetrics._();
  @$core.override
  UsageMetrics createEmptyInstance() => UsageMetrics._();
  @$core.pragma('dart2js:noInline')
  static UsageMetrics getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<UsageMetrics>(
          UsageMetrics.$_createMessage);
  static UsageMetrics? _defaultInstance;

  @$pb.TagNumber(1)
  $fixnum.Int64 get inputTokens => $_getI64(0);
  @$pb.TagNumber(1)
  set inputTokens($fixnum.Int64 value) => $_setInt64(0, value);
  @$pb.TagNumber(1)
  $core.bool hasInputTokens() => $_has(0);
  @$pb.TagNumber(1)
  void clearInputTokens() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get outputTokens => $_getI64(1);
  @$pb.TagNumber(2)
  set outputTokens($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasOutputTokens() => $_has(1);
  @$pb.TagNumber(2)
  void clearOutputTokens() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get cachedInputTokens => $_getI64(2);
  @$pb.TagNumber(3)
  set cachedInputTokens($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasCachedInputTokens() => $_has(2);
  @$pb.TagNumber(3)
  void clearCachedInputTokens() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.double get estimatedCostUsd => $_getN(3);
  @$pb.TagNumber(4)
  set estimatedCostUsd($core.double value) => $_setDouble(3, value);
  @$pb.TagNumber(4)
  $core.bool hasEstimatedCostUsd() => $_has(3);
  @$pb.TagNumber(4)
  void clearEstimatedCostUsd() => $_clearField(4);
}

/// ProjectRef identifies the workspace/project and repository context bound to a Session.
class ProjectRef extends $pb.GeneratedMessage {
  factory ProjectRef({
    $core.String? projectId,
    $core.String? projectName,
    $core.String? workspaceRoot,
    $core.String? gitBranch,
  }) {
    final result = ProjectRef._();
    if (projectId != null) result.projectId = projectId;
    if (projectName != null) result.projectName = projectName;
    if (workspaceRoot != null) result.workspaceRoot = workspaceRoot;
    if (gitBranch != null) result.gitBranch = gitBranch;
    return result;
  }

  ProjectRef._();

  factory ProjectRef.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ProjectRef()..mergeFromBuffer(data, registry);
  factory ProjectRef.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ProjectRef()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ProjectRef',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: ProjectRef.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'projectId')
    ..aOS(2, _omitFieldNames ? '' : 'projectName')
    ..aOS(3, _omitFieldNames ? '' : 'workspaceRoot')
    ..aOS(4, _omitFieldNames ? '' : 'gitBranch')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ProjectRef clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ProjectRef copyWith(void Function(ProjectRef) updates) =>
      super.copyWith((message) => updates(message as ProjectRef)) as ProjectRef;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ProjectRef() / ProjectRef.new instead')
  static ProjectRef create() => ProjectRef._();
  static $pb.GeneratedMessage $_createMessage() => ProjectRef._();
  @$core.override
  ProjectRef createEmptyInstance() => ProjectRef._();
  @$core.pragma('dart2js:noInline')
  static ProjectRef getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ProjectRef>(ProjectRef.$_createMessage);
  static ProjectRef? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get projectId => $_getSZ(0);
  @$pb.TagNumber(1)
  set projectId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasProjectId() => $_has(0);
  @$pb.TagNumber(1)
  void clearProjectId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get projectName => $_getSZ(1);
  @$pb.TagNumber(2)
  set projectName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasProjectName() => $_has(1);
  @$pb.TagNumber(2)
  void clearProjectName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get workspaceRoot => $_getSZ(2);
  @$pb.TagNumber(3)
  set workspaceRoot($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasWorkspaceRoot() => $_has(2);
  @$pb.TagNumber(3)
  void clearWorkspaceRoot() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get gitBranch => $_getSZ(3);
  @$pb.TagNumber(4)
  set gitBranch($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasGitBranch() => $_has(3);
  @$pb.TagNumber(4)
  void clearGitBranch() => $_clearField(4);
}

/// ActivityState holds authoritative live execution status and wall-clock anchor owned by the gateway.
class ActivityState extends $pb.GeneratedMessage {
  factory ActivityState({
    SessionStatus? status,
    $core.String? label,
    $fixnum.Int64? startedAtMs,
    $core.int? activeSubagents,
    $core.int? activeBranches,
  }) {
    final result = ActivityState._();
    if (status != null) result.status = status;
    if (label != null) result.label = label;
    if (startedAtMs != null) result.startedAtMs = startedAtMs;
    if (activeSubagents != null) result.activeSubagents = activeSubagents;
    if (activeBranches != null) result.activeBranches = activeBranches;
    return result;
  }

  ActivityState._();

  factory ActivityState.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ActivityState()..mergeFromBuffer(data, registry);
  factory ActivityState.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ActivityState()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ActivityState',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: ActivityState.$_createMessage)
    ..aE<SessionStatus>(1, _omitFieldNames ? '' : 'status',
        enumValues: SessionStatus.values)
    ..aOS(2, _omitFieldNames ? '' : 'label')
    ..aInt64(3, _omitFieldNames ? '' : 'startedAtMs')
    ..aI(4, _omitFieldNames ? '' : 'activeSubagents')
    ..aI(5, _omitFieldNames ? '' : 'activeBranches')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ActivityState clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ActivityState copyWith(void Function(ActivityState) updates) =>
      super.copyWith((message) => updates(message as ActivityState))
          as ActivityState;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ActivityState() / ActivityState.new instead')
  static ActivityState create() => ActivityState._();
  static $pb.GeneratedMessage $_createMessage() => ActivityState._();
  @$core.override
  ActivityState createEmptyInstance() => ActivityState._();
  @$core.pragma('dart2js:noInline')
  static ActivityState getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ActivityState>(
          ActivityState.$_createMessage);
  static ActivityState? _defaultInstance;

  @$pb.TagNumber(1)
  SessionStatus get status => $_getN(0);
  @$pb.TagNumber(1)
  set status(SessionStatus value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasStatus() => $_has(0);
  @$pb.TagNumber(1)
  void clearStatus() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get label => $_getSZ(1);
  @$pb.TagNumber(2)
  set label($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLabel() => $_has(1);
  @$pb.TagNumber(2)
  void clearLabel() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get startedAtMs => $_getI64(2);
  @$pb.TagNumber(3)
  set startedAtMs($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasStartedAtMs() => $_has(2);
  @$pb.TagNumber(3)
  void clearStartedAtMs() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.int get activeSubagents => $_getIZ(3);
  @$pb.TagNumber(4)
  set activeSubagents($core.int value) => $_setSignedInt32(3, value);
  @$pb.TagNumber(4)
  $core.bool hasActiveSubagents() => $_has(3);
  @$pb.TagNumber(4)
  void clearActiveSubagents() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.int get activeBranches => $_getIZ(4);
  @$pb.TagNumber(5)
  set activeBranches($core.int value) => $_setSignedInt32(4, value);
  @$pb.TagNumber(5)
  $core.bool hasActiveBranches() => $_has(4);
  @$pb.TagNumber(5)
  void clearActiveBranches() => $_clearField(5);
}

/// QueueSummary exposes compact, monotonically versioned queue metadata on Session summaries.
class QueueSummary extends $pb.GeneratedMessage {
  factory QueueSummary({
    $core.int? count,
    $core.bool? paused,
    $core.String? pausedReason,
    $fixnum.Int64? queueVersion,
  }) {
    final result = QueueSummary._();
    if (count != null) result.count = count;
    if (paused != null) result.paused = paused;
    if (pausedReason != null) result.pausedReason = pausedReason;
    if (queueVersion != null) result.queueVersion = queueVersion;
    return result;
  }

  QueueSummary._();

  factory QueueSummary.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      QueueSummary()..mergeFromBuffer(data, registry);
  factory QueueSummary.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      QueueSummary()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'QueueSummary',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: QueueSummary.$_createMessage)
    ..aI(1, _omitFieldNames ? '' : 'count')
    ..aOB(2, _omitFieldNames ? '' : 'paused')
    ..aOS(3, _omitFieldNames ? '' : 'pausedReason')
    ..a<$fixnum.Int64>(
        4, _omitFieldNames ? '' : 'queueVersion', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  QueueSummary clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  QueueSummary copyWith(void Function(QueueSummary) updates) =>
      super.copyWith((message) => updates(message as QueueSummary))
          as QueueSummary;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use QueueSummary() / QueueSummary.new instead')
  static QueueSummary create() => QueueSummary._();
  static $pb.GeneratedMessage $_createMessage() => QueueSummary._();
  @$core.override
  QueueSummary createEmptyInstance() => QueueSummary._();
  @$core.pragma('dart2js:noInline')
  static QueueSummary getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<QueueSummary>(
          QueueSummary.$_createMessage);
  static QueueSummary? _defaultInstance;

  @$pb.TagNumber(1)
  $core.int get count => $_getIZ(0);
  @$pb.TagNumber(1)
  set count($core.int value) => $_setSignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCount() => $_has(0);
  @$pb.TagNumber(1)
  void clearCount() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get paused => $_getBF(1);
  @$pb.TagNumber(2)
  set paused($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPaused() => $_has(1);
  @$pb.TagNumber(2)
  void clearPaused() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get pausedReason => $_getSZ(2);
  @$pb.TagNumber(3)
  set pausedReason($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPausedReason() => $_has(2);
  @$pb.TagNumber(3)
  void clearPausedReason() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get queueVersion => $_getI64(3);
  @$pb.TagNumber(4)
  set queueVersion($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasQueueVersion() => $_has(3);
  @$pb.TagNumber(4)
  void clearQueueVersion() => $_clearField(4);
}

/// HistoryWindow tracks upward pagination availability for cold historical transcript pages.
class HistoryWindow extends $pb.GeneratedMessage {
  factory HistoryWindow({
    $core.bool? hasOlder,
    $core.String? oldestCursor,
  }) {
    final result = HistoryWindow._();
    if (hasOlder != null) result.hasOlder = hasOlder;
    if (oldestCursor != null) result.oldestCursor = oldestCursor;
    return result;
  }

  HistoryWindow._();

  factory HistoryWindow.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      HistoryWindow()..mergeFromBuffer(data, registry);
  factory HistoryWindow.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      HistoryWindow()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'HistoryWindow',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: HistoryWindow.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'hasOlder')
    ..aOS(2, _omitFieldNames ? '' : 'oldestCursor')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HistoryWindow clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HistoryWindow copyWith(void Function(HistoryWindow) updates) =>
      super.copyWith((message) => updates(message as HistoryWindow))
          as HistoryWindow;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use HistoryWindow() / HistoryWindow.new instead')
  static HistoryWindow create() => HistoryWindow._();
  static $pb.GeneratedMessage $_createMessage() => HistoryWindow._();
  @$core.override
  HistoryWindow createEmptyInstance() => HistoryWindow._();
  @$core.pragma('dart2js:noInline')
  static HistoryWindow getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<HistoryWindow>(
          HistoryWindow.$_createMessage);
  static HistoryWindow? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get hasOlder => $_getBF(0);
  @$pb.TagNumber(1)
  set hasOlder($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasHasOlder() => $_has(0);
  @$pb.TagNumber(1)
  void clearHasOlder() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get oldestCursor => $_getSZ(1);
  @$pb.TagNumber(2)
  set oldestCursor($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasOldestCursor() => $_has(1);
  @$pb.TagNumber(2)
  void clearOldestCursor() => $_clearField(2);
}

/// CollaborationSummary holds parent/branch/subagent topology pointers without untyped JSON bags.
class CollaborationSummary extends $pb.GeneratedMessage {
  factory CollaborationSummary({
    $core.bool? hasSubagentGraph,
    $core.int? branchCount,
    $core.String? parentSessionId,
    $core.String? rootSessionId,
    $core.String? parentTitle,
  }) {
    final result = CollaborationSummary._();
    if (hasSubagentGraph != null) result.hasSubagentGraph = hasSubagentGraph;
    if (branchCount != null) result.branchCount = branchCount;
    if (parentSessionId != null) result.parentSessionId = parentSessionId;
    if (rootSessionId != null) result.rootSessionId = rootSessionId;
    if (parentTitle != null) result.parentTitle = parentTitle;
    return result;
  }

  CollaborationSummary._();

  factory CollaborationSummary.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CollaborationSummary()..mergeFromBuffer(data, registry);
  factory CollaborationSummary.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CollaborationSummary()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CollaborationSummary',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: CollaborationSummary.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'hasSubagentGraph')
    ..aI(2, _omitFieldNames ? '' : 'branchCount')
    ..aOS(3, _omitFieldNames ? '' : 'parentSessionId')
    ..aOS(4, _omitFieldNames ? '' : 'rootSessionId')
    ..aOS(5, _omitFieldNames ? '' : 'parentTitle')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CollaborationSummary clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CollaborationSummary copyWith(void Function(CollaborationSummary) updates) =>
      super.copyWith((message) => updates(message as CollaborationSummary))
          as CollaborationSummary;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CollaborationSummary() / CollaborationSummary.new instead')
  static CollaborationSummary create() => CollaborationSummary._();
  static $pb.GeneratedMessage $_createMessage() => CollaborationSummary._();
  @$core.override
  CollaborationSummary createEmptyInstance() => CollaborationSummary._();
  @$core.pragma('dart2js:noInline')
  static CollaborationSummary getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CollaborationSummary>(
          CollaborationSummary.$_createMessage);
  static CollaborationSummary? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get hasSubagentGraph => $_getBF(0);
  @$pb.TagNumber(1)
  set hasSubagentGraph($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasHasSubagentGraph() => $_has(0);
  @$pb.TagNumber(1)
  void clearHasSubagentGraph() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.int get branchCount => $_getIZ(1);
  @$pb.TagNumber(2)
  set branchCount($core.int value) => $_setSignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasBranchCount() => $_has(1);
  @$pb.TagNumber(2)
  void clearBranchCount() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get parentSessionId => $_getSZ(2);
  @$pb.TagNumber(3)
  set parentSessionId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasParentSessionId() => $_has(2);
  @$pb.TagNumber(3)
  void clearParentSessionId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get rootSessionId => $_getSZ(3);
  @$pb.TagNumber(4)
  set rootSessionId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRootSessionId() => $_has(3);
  @$pb.TagNumber(4)
  void clearRootSessionId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get parentTitle => $_getSZ(4);
  @$pb.TagNumber(5)
  set parentTitle($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasParentTitle() => $_has(4);
  @$pb.TagNumber(5)
  void clearParentTitle() => $_clearField(5);
}

/// Session is the first-class, strictly typed conversation, branch, background job, or subagent entity.
class Session extends $pb.GeneratedMessage {
  factory Session({
    $core.String? sessionId,
    $core.String? agentId,
    $core.String? nativeId,
    SessionOrigin? origin,
    SessionKind? kind,
    $core.String? title,
    ProjectRef? project,
    ActivityState? activity,
    $fixnum.Int64? headSeq,
    $core.int? pendingApprovalCount,
    Capabilities? capabilities,
    UsageMetrics? usage,
    $0.ModelSelection? activeModel,
    $core.Iterable<$0.SettingValue>? activeSettings,
    $core.String? controlRevision,
    QueueSummary? queue,
    HistoryWindow? history,
    CollaborationSummary? collaboration,
    $core.String? readonlyHint,
    $core.bool? pinned,
    $core.bool? starred,
    $core.bool? archived,
    $core.String? conversationGroupId,
    $core.Iterable<$core.String>? tags,
    $fixnum.Int64? createdAtMs,
    $fixnum.Int64? updatedAtMs,
  }) {
    final result = Session._();
    if (sessionId != null) result.sessionId = sessionId;
    if (agentId != null) result.agentId = agentId;
    if (nativeId != null) result.nativeId = nativeId;
    if (origin != null) result.origin = origin;
    if (kind != null) result.kind = kind;
    if (title != null) result.title = title;
    if (project != null) result.project = project;
    if (activity != null) result.activity = activity;
    if (headSeq != null) result.headSeq = headSeq;
    if (pendingApprovalCount != null)
      result.pendingApprovalCount = pendingApprovalCount;
    if (capabilities != null) result.capabilities = capabilities;
    if (usage != null) result.usage = usage;
    if (activeModel != null) result.activeModel = activeModel;
    if (activeSettings != null) result.activeSettings.addAll(activeSettings);
    if (controlRevision != null) result.controlRevision = controlRevision;
    if (queue != null) result.queue = queue;
    if (history != null) result.history = history;
    if (collaboration != null) result.collaboration = collaboration;
    if (readonlyHint != null) result.readonlyHint = readonlyHint;
    if (pinned != null) result.pinned = pinned;
    if (starred != null) result.starred = starred;
    if (archived != null) result.archived = archived;
    if (conversationGroupId != null)
      result.conversationGroupId = conversationGroupId;
    if (tags != null) result.tags.addAll(tags);
    if (createdAtMs != null) result.createdAtMs = createdAtMs;
    if (updatedAtMs != null) result.updatedAtMs = updatedAtMs;
    return result;
  }

  Session._();

  factory Session.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Session()..mergeFromBuffer(data, registry);
  factory Session.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Session()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Session',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: Session.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'agentId')
    ..aOS(3, _omitFieldNames ? '' : 'nativeId')
    ..aE<SessionOrigin>(4, _omitFieldNames ? '' : 'origin',
        enumValues: SessionOrigin.values)
    ..aE<SessionKind>(5, _omitFieldNames ? '' : 'kind',
        enumValues: SessionKind.values)
    ..aOS(6, _omitFieldNames ? '' : 'title')
    ..aOM<ProjectRef>(7, _omitFieldNames ? '' : 'project',
        subBuilder: ProjectRef.$_createMessage)
    ..aOM<ActivityState>(8, _omitFieldNames ? '' : 'activity',
        subBuilder: ActivityState.$_createMessage)
    ..a<$fixnum.Int64>(9, _omitFieldNames ? '' : 'headSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aI(10, _omitFieldNames ? '' : 'pendingApprovalCount')
    ..aOM<Capabilities>(11, _omitFieldNames ? '' : 'capabilities',
        subBuilder: Capabilities.$_createMessage)
    ..aOM<UsageMetrics>(12, _omitFieldNames ? '' : 'usage',
        subBuilder: UsageMetrics.$_createMessage)
    ..aOM<$0.ModelSelection>(13, _omitFieldNames ? '' : 'activeModel',
        subBuilder: $0.ModelSelection.$_createMessage)
    ..pPM<$0.SettingValue>(14, _omitFieldNames ? '' : 'activeSettings',
        subBuilder: $0.SettingValue.$_createMessage)
    ..aOS(15, _omitFieldNames ? '' : 'controlRevision')
    ..aOM<QueueSummary>(16, _omitFieldNames ? '' : 'queue',
        subBuilder: QueueSummary.$_createMessage)
    ..aOM<HistoryWindow>(17, _omitFieldNames ? '' : 'history',
        subBuilder: HistoryWindow.$_createMessage)
    ..aOM<CollaborationSummary>(18, _omitFieldNames ? '' : 'collaboration',
        subBuilder: CollaborationSummary.$_createMessage)
    ..aOS(19, _omitFieldNames ? '' : 'readonlyHint')
    ..aOB(20, _omitFieldNames ? '' : 'pinned')
    ..aOB(21, _omitFieldNames ? '' : 'starred')
    ..aOB(22, _omitFieldNames ? '' : 'archived')
    ..aOS(23, _omitFieldNames ? '' : 'conversationGroupId')
    ..pPS(24, _omitFieldNames ? '' : 'tags')
    ..aInt64(25, _omitFieldNames ? '' : 'createdAtMs')
    ..aInt64(26, _omitFieldNames ? '' : 'updatedAtMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Session clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Session copyWith(void Function(Session) updates) =>
      super.copyWith((message) => updates(message as Session)) as Session;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Session() / Session.new instead')
  static Session create() => Session._();
  static $pb.GeneratedMessage $_createMessage() => Session._();
  @$core.override
  Session createEmptyInstance() => Session._();
  @$core.pragma('dart2js:noInline')
  static Session getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Session>(Session.$_createMessage);
  static Session? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get agentId => $_getSZ(1);
  @$pb.TagNumber(2)
  set agentId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAgentId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAgentId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get nativeId => $_getSZ(2);
  @$pb.TagNumber(3)
  set nativeId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasNativeId() => $_has(2);
  @$pb.TagNumber(3)
  void clearNativeId() => $_clearField(3);

  @$pb.TagNumber(4)
  SessionOrigin get origin => $_getN(3);
  @$pb.TagNumber(4)
  set origin(SessionOrigin value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasOrigin() => $_has(3);
  @$pb.TagNumber(4)
  void clearOrigin() => $_clearField(4);

  @$pb.TagNumber(5)
  SessionKind get kind => $_getN(4);
  @$pb.TagNumber(5)
  set kind(SessionKind value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasKind() => $_has(4);
  @$pb.TagNumber(5)
  void clearKind() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get title => $_getSZ(5);
  @$pb.TagNumber(6)
  set title($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasTitle() => $_has(5);
  @$pb.TagNumber(6)
  void clearTitle() => $_clearField(6);

  @$pb.TagNumber(7)
  ProjectRef get project => $_getN(6);
  @$pb.TagNumber(7)
  set project(ProjectRef value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasProject() => $_has(6);
  @$pb.TagNumber(7)
  void clearProject() => $_clearField(7);
  @$pb.TagNumber(7)
  ProjectRef ensureProject() => $_ensure(6);

  @$pb.TagNumber(8)
  ActivityState get activity => $_getN(7);
  @$pb.TagNumber(8)
  set activity(ActivityState value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasActivity() => $_has(7);
  @$pb.TagNumber(8)
  void clearActivity() => $_clearField(8);
  @$pb.TagNumber(8)
  ActivityState ensureActivity() => $_ensure(7);

  @$pb.TagNumber(9)
  $fixnum.Int64 get headSeq => $_getI64(8);
  @$pb.TagNumber(9)
  set headSeq($fixnum.Int64 value) => $_setInt64(8, value);
  @$pb.TagNumber(9)
  $core.bool hasHeadSeq() => $_has(8);
  @$pb.TagNumber(9)
  void clearHeadSeq() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.int get pendingApprovalCount => $_getIZ(9);
  @$pb.TagNumber(10)
  set pendingApprovalCount($core.int value) => $_setSignedInt32(9, value);
  @$pb.TagNumber(10)
  $core.bool hasPendingApprovalCount() => $_has(9);
  @$pb.TagNumber(10)
  void clearPendingApprovalCount() => $_clearField(10);

  @$pb.TagNumber(11)
  Capabilities get capabilities => $_getN(10);
  @$pb.TagNumber(11)
  set capabilities(Capabilities value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasCapabilities() => $_has(10);
  @$pb.TagNumber(11)
  void clearCapabilities() => $_clearField(11);
  @$pb.TagNumber(11)
  Capabilities ensureCapabilities() => $_ensure(10);

  @$pb.TagNumber(12)
  UsageMetrics get usage => $_getN(11);
  @$pb.TagNumber(12)
  set usage(UsageMetrics value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasUsage() => $_has(11);
  @$pb.TagNumber(12)
  void clearUsage() => $_clearField(12);
  @$pb.TagNumber(12)
  UsageMetrics ensureUsage() => $_ensure(11);

  @$pb.TagNumber(13)
  $0.ModelSelection get activeModel => $_getN(12);
  @$pb.TagNumber(13)
  set activeModel($0.ModelSelection value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasActiveModel() => $_has(12);
  @$pb.TagNumber(13)
  void clearActiveModel() => $_clearField(13);
  @$pb.TagNumber(13)
  $0.ModelSelection ensureActiveModel() => $_ensure(12);

  @$pb.TagNumber(14)
  $pb.PbList<$0.SettingValue> get activeSettings => $_getList(13);

  @$pb.TagNumber(15)
  $core.String get controlRevision => $_getSZ(14);
  @$pb.TagNumber(15)
  set controlRevision($core.String value) => $_setString(14, value);
  @$pb.TagNumber(15)
  $core.bool hasControlRevision() => $_has(14);
  @$pb.TagNumber(15)
  void clearControlRevision() => $_clearField(15);

  @$pb.TagNumber(16)
  QueueSummary get queue => $_getN(15);
  @$pb.TagNumber(16)
  set queue(QueueSummary value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasQueue() => $_has(15);
  @$pb.TagNumber(16)
  void clearQueue() => $_clearField(16);
  @$pb.TagNumber(16)
  QueueSummary ensureQueue() => $_ensure(15);

  @$pb.TagNumber(17)
  HistoryWindow get history => $_getN(16);
  @$pb.TagNumber(17)
  set history(HistoryWindow value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasHistory() => $_has(16);
  @$pb.TagNumber(17)
  void clearHistory() => $_clearField(17);
  @$pb.TagNumber(17)
  HistoryWindow ensureHistory() => $_ensure(16);

  @$pb.TagNumber(18)
  CollaborationSummary get collaboration => $_getN(17);
  @$pb.TagNumber(18)
  set collaboration(CollaborationSummary value) => $_setField(18, value);
  @$pb.TagNumber(18)
  $core.bool hasCollaboration() => $_has(17);
  @$pb.TagNumber(18)
  void clearCollaboration() => $_clearField(18);
  @$pb.TagNumber(18)
  CollaborationSummary ensureCollaboration() => $_ensure(17);

  @$pb.TagNumber(19)
  $core.String get readonlyHint => $_getSZ(18);
  @$pb.TagNumber(19)
  set readonlyHint($core.String value) => $_setString(18, value);
  @$pb.TagNumber(19)
  $core.bool hasReadonlyHint() => $_has(18);
  @$pb.TagNumber(19)
  void clearReadonlyHint() => $_clearField(19);

  @$pb.TagNumber(20)
  $core.bool get pinned => $_getBF(19);
  @$pb.TagNumber(20)
  set pinned($core.bool value) => $_setBool(19, value);
  @$pb.TagNumber(20)
  $core.bool hasPinned() => $_has(19);
  @$pb.TagNumber(20)
  void clearPinned() => $_clearField(20);

  @$pb.TagNumber(21)
  $core.bool get starred => $_getBF(20);
  @$pb.TagNumber(21)
  set starred($core.bool value) => $_setBool(20, value);
  @$pb.TagNumber(21)
  $core.bool hasStarred() => $_has(20);
  @$pb.TagNumber(21)
  void clearStarred() => $_clearField(21);

  @$pb.TagNumber(22)
  $core.bool get archived => $_getBF(21);
  @$pb.TagNumber(22)
  set archived($core.bool value) => $_setBool(21, value);
  @$pb.TagNumber(22)
  $core.bool hasArchived() => $_has(21);
  @$pb.TagNumber(22)
  void clearArchived() => $_clearField(22);

  @$pb.TagNumber(23)
  $core.String get conversationGroupId => $_getSZ(22);
  @$pb.TagNumber(23)
  set conversationGroupId($core.String value) => $_setString(22, value);
  @$pb.TagNumber(23)
  $core.bool hasConversationGroupId() => $_has(22);
  @$pb.TagNumber(23)
  void clearConversationGroupId() => $_clearField(23);

  @$pb.TagNumber(24)
  $pb.PbList<$core.String> get tags => $_getList(23);

  @$pb.TagNumber(25)
  $fixnum.Int64 get createdAtMs => $_getI64(24);
  @$pb.TagNumber(25)
  set createdAtMs($fixnum.Int64 value) => $_setInt64(24, value);
  @$pb.TagNumber(25)
  $core.bool hasCreatedAtMs() => $_has(24);
  @$pb.TagNumber(25)
  void clearCreatedAtMs() => $_clearField(25);

  @$pb.TagNumber(26)
  $fixnum.Int64 get updatedAtMs => $_getI64(25);
  @$pb.TagNumber(26)
  set updatedAtMs($fixnum.Int64 value) => $_setInt64(25, value);
  @$pb.TagNumber(26)
  $core.bool hasUpdatedAtMs() => $_has(25);
  @$pb.TagNumber(26)
  void clearUpdatedAtMs() => $_clearField(26);
}

/// AutomationJob describes a read-only or safely triggerable host-level automation/sidecar item.
class AutomationJob extends $pb.GeneratedMessage {
  factory AutomationJob({
    $core.String? id,
    $core.String? agentId,
    $core.String? name,
    $core.String? description,
    AutomationKind? kind,
    $core.String? scheduleText,
    $core.String? prompt,
    $core.String? model,
    $core.String? restartPolicy,
    $core.bool? canRunNow,
    $core.bool? canToggle,
    $core.bool? protected,
    $core.String? lastRunSessionId,
    SessionStatus? lastRunStatus,
    $fixnum.Int64? lastRunAtMs,
  }) {
    final result = AutomationJob._();
    if (id != null) result.id = id;
    if (agentId != null) result.agentId = agentId;
    if (name != null) result.name = name;
    if (description != null) result.description = description;
    if (kind != null) result.kind = kind;
    if (scheduleText != null) result.scheduleText = scheduleText;
    if (prompt != null) result.prompt = prompt;
    if (model != null) result.model = model;
    if (restartPolicy != null) result.restartPolicy = restartPolicy;
    if (canRunNow != null) result.canRunNow = canRunNow;
    if (canToggle != null) result.canToggle = canToggle;
    if (protected != null) result.protected = protected;
    if (lastRunSessionId != null) result.lastRunSessionId = lastRunSessionId;
    if (lastRunStatus != null) result.lastRunStatus = lastRunStatus;
    if (lastRunAtMs != null) result.lastRunAtMs = lastRunAtMs;
    return result;
  }

  AutomationJob._();

  factory AutomationJob.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AutomationJob()..mergeFromBuffer(data, registry);
  factory AutomationJob.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AutomationJob()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AutomationJob',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
      createEmptyInstance: AutomationJob.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'id')
    ..aOS(2, _omitFieldNames ? '' : 'agentId')
    ..aOS(3, _omitFieldNames ? '' : 'name')
    ..aOS(4, _omitFieldNames ? '' : 'description')
    ..aE<AutomationKind>(5, _omitFieldNames ? '' : 'kind',
        enumValues: AutomationKind.values)
    ..aOS(6, _omitFieldNames ? '' : 'scheduleText')
    ..aOS(7, _omitFieldNames ? '' : 'prompt')
    ..aOS(8, _omitFieldNames ? '' : 'model')
    ..aOS(9, _omitFieldNames ? '' : 'restartPolicy')
    ..aOB(10, _omitFieldNames ? '' : 'canRunNow')
    ..aOB(11, _omitFieldNames ? '' : 'canToggle')
    ..aOB(12, _omitFieldNames ? '' : 'protected')
    ..aOS(13, _omitFieldNames ? '' : 'lastRunSessionId')
    ..aE<SessionStatus>(14, _omitFieldNames ? '' : 'lastRunStatus',
        enumValues: SessionStatus.values)
    ..aInt64(15, _omitFieldNames ? '' : 'lastRunAtMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AutomationJob clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AutomationJob copyWith(void Function(AutomationJob) updates) =>
      super.copyWith((message) => updates(message as AutomationJob))
          as AutomationJob;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AutomationJob() / AutomationJob.new instead')
  static AutomationJob create() => AutomationJob._();
  static $pb.GeneratedMessage $_createMessage() => AutomationJob._();
  @$core.override
  AutomationJob createEmptyInstance() => AutomationJob._();
  @$core.pragma('dart2js:noInline')
  static AutomationJob getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<AutomationJob>(
          AutomationJob.$_createMessage);
  static AutomationJob? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get id => $_getSZ(0);
  @$pb.TagNumber(1)
  set id($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasId() => $_has(0);
  @$pb.TagNumber(1)
  void clearId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get agentId => $_getSZ(1);
  @$pb.TagNumber(2)
  set agentId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAgentId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAgentId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get name => $_getSZ(2);
  @$pb.TagNumber(3)
  set name($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasName() => $_has(2);
  @$pb.TagNumber(3)
  void clearName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get description => $_getSZ(3);
  @$pb.TagNumber(4)
  set description($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasDescription() => $_has(3);
  @$pb.TagNumber(4)
  void clearDescription() => $_clearField(4);

  @$pb.TagNumber(5)
  AutomationKind get kind => $_getN(4);
  @$pb.TagNumber(5)
  set kind(AutomationKind value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasKind() => $_has(4);
  @$pb.TagNumber(5)
  void clearKind() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get scheduleText => $_getSZ(5);
  @$pb.TagNumber(6)
  set scheduleText($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasScheduleText() => $_has(5);
  @$pb.TagNumber(6)
  void clearScheduleText() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get prompt => $_getSZ(6);
  @$pb.TagNumber(7)
  set prompt($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasPrompt() => $_has(6);
  @$pb.TagNumber(7)
  void clearPrompt() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get model => $_getSZ(7);
  @$pb.TagNumber(8)
  set model($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasModel() => $_has(7);
  @$pb.TagNumber(8)
  void clearModel() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get restartPolicy => $_getSZ(8);
  @$pb.TagNumber(9)
  set restartPolicy($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasRestartPolicy() => $_has(8);
  @$pb.TagNumber(9)
  void clearRestartPolicy() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.bool get canRunNow => $_getBF(9);
  @$pb.TagNumber(10)
  set canRunNow($core.bool value) => $_setBool(9, value);
  @$pb.TagNumber(10)
  $core.bool hasCanRunNow() => $_has(9);
  @$pb.TagNumber(10)
  void clearCanRunNow() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.bool get canToggle => $_getBF(10);
  @$pb.TagNumber(11)
  set canToggle($core.bool value) => $_setBool(10, value);
  @$pb.TagNumber(11)
  $core.bool hasCanToggle() => $_has(10);
  @$pb.TagNumber(11)
  void clearCanToggle() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.bool get protected => $_getBF(11);
  @$pb.TagNumber(12)
  set protected($core.bool value) => $_setBool(11, value);
  @$pb.TagNumber(12)
  $core.bool hasProtected() => $_has(11);
  @$pb.TagNumber(12)
  void clearProtected() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.String get lastRunSessionId => $_getSZ(12);
  @$pb.TagNumber(13)
  set lastRunSessionId($core.String value) => $_setString(12, value);
  @$pb.TagNumber(13)
  $core.bool hasLastRunSessionId() => $_has(12);
  @$pb.TagNumber(13)
  void clearLastRunSessionId() => $_clearField(13);

  @$pb.TagNumber(14)
  SessionStatus get lastRunStatus => $_getN(13);
  @$pb.TagNumber(14)
  set lastRunStatus(SessionStatus value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasLastRunStatus() => $_has(13);
  @$pb.TagNumber(14)
  void clearLastRunStatus() => $_clearField(14);

  @$pb.TagNumber(15)
  $fixnum.Int64 get lastRunAtMs => $_getI64(14);
  @$pb.TagNumber(15)
  set lastRunAtMs($fixnum.Int64 value) => $_setInt64(14, value);
  @$pb.TagNumber(15)
  $core.bool hasLastRunAtMs() => $_has(14);
  @$pb.TagNumber(15)
  void clearLastRunAtMs() => $_clearField(15);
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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

/// HostInfo describes the computer-side Conduit gateway instance.
class HostInfo extends $pb.GeneratedMessage {
  factory HostInfo({
    $core.String? hostId,
    $core.String? displayName,
    $core.String? os,
    $core.String? arch,
    $core.String? gatewayVersion,
    $core.int? protocolVersion,
    $core.Iterable<HostEndpoint>? endpoints,
    $core.Iterable<AgentInfo>? agents,
  }) {
    final result = HostInfo._();
    if (hostId != null) result.hostId = hostId;
    if (displayName != null) result.displayName = displayName;
    if (os != null) result.os = os;
    if (arch != null) result.arch = arch;
    if (gatewayVersion != null) result.gatewayVersion = gatewayVersion;
    if (protocolVersion != null) result.protocolVersion = protocolVersion;
    if (endpoints != null) result.endpoints.addAll(endpoints);
    if (agents != null) result.agents.addAll(agents);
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v2'),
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
    ..pPM<AgentInfo>(8, _omitFieldNames ? '' : 'agents',
        subBuilder: AgentInfo.$_createMessage)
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

  @$pb.TagNumber(8)
  $pb.PbList<AgentInfo> get agents => $_getList(7);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
