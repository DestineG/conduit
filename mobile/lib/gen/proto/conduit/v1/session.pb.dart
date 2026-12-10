// This is a generated file - do not edit.
//
// Generated from conduit/v1/session.proto.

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

/// Capabilities declares what features an agent adapter or specific session actually supports.
/// Mobile clients MUST render and gate interactive controls using Capabilities rather than
/// hardcoding vendor-specific branches.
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
    $core.bool? modelSwitchMidSession,
    $core.bool? rawTerminal,
    $core.Iterable<$core.String>? supportedAttachments,
    $core.Iterable<$core.String>? extensions,
    $0.ControlScope? modelScope,
    $0.ControlScope? slashCommandScope,
    $0.ControlScope? permissionScope,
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
    if (modelSwitchMidSession != null)
      result.modelSwitchMidSession = modelSwitchMidSession;
    if (rawTerminal != null) result.rawTerminal = rawTerminal;
    if (supportedAttachments != null)
      result.supportedAttachments.addAll(supportedAttachments);
    if (extensions != null) result.extensions.addAll(extensions);
    if (modelScope != null) result.modelScope = modelScope;
    if (slashCommandScope != null) result.slashCommandScope = slashCommandScope;
    if (permissionScope != null) result.permissionScope = permissionScope;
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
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
    ..aOB(11, _omitFieldNames ? '' : 'modelSwitchMidSession')
    ..aOB(12, _omitFieldNames ? '' : 'rawTerminal')
    ..pPS(13, _omitFieldNames ? '' : 'supportedAttachments')
    ..pPS(14, _omitFieldNames ? '' : 'extensions')
    ..aE<$0.ControlScope>(15, _omitFieldNames ? '' : 'modelScope',
        enumValues: $0.ControlScope.values)
    ..aE<$0.ControlScope>(16, _omitFieldNames ? '' : 'slashCommandScope',
        enumValues: $0.ControlScope.values)
    ..aE<$0.ControlScope>(17, _omitFieldNames ? '' : 'permissionScope',
        enumValues: $0.ControlScope.values)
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
  $core.bool get modelSwitchMidSession => $_getBF(10);
  @$pb.TagNumber(11)
  set modelSwitchMidSession($core.bool value) => $_setBool(10, value);
  @$pb.TagNumber(11)
  $core.bool hasModelSwitchMidSession() => $_has(10);
  @$pb.TagNumber(11)
  void clearModelSwitchMidSession() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.bool get rawTerminal => $_getBF(11);
  @$pb.TagNumber(12)
  set rawTerminal($core.bool value) => $_setBool(11, value);
  @$pb.TagNumber(12)
  $core.bool hasRawTerminal() => $_has(11);
  @$pb.TagNumber(12)
  void clearRawTerminal() => $_clearField(12);

  @$pb.TagNumber(13)
  $pb.PbList<$core.String> get supportedAttachments => $_getList(12);

  @$pb.TagNumber(14)
  $pb.PbList<$core.String> get extensions => $_getList(13);

  @$pb.TagNumber(15)
  $0.ControlScope get modelScope => $_getN(14);
  @$pb.TagNumber(15)
  set modelScope($0.ControlScope value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasModelScope() => $_has(14);
  @$pb.TagNumber(15)
  void clearModelScope() => $_clearField(15);

  @$pb.TagNumber(16)
  $0.ControlScope get slashCommandScope => $_getN(15);
  @$pb.TagNumber(16)
  set slashCommandScope($0.ControlScope value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasSlashCommandScope() => $_has(15);
  @$pb.TagNumber(16)
  void clearSlashCommandScope() => $_clearField(16);

  @$pb.TagNumber(17)
  $0.ControlScope get permissionScope => $_getN(16);
  @$pb.TagNumber(17)
  set permissionScope($0.ControlScope value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasPermissionScope() => $_has(16);
  @$pb.TagNumber(17)
  void clearPermissionScope() => $_clearField(17);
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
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

/// Session is the first-class logical conversation, task, or subagent execution context.
class Session extends $pb.GeneratedMessage {
  factory Session({
    $core.String? sessionId,
    $core.String? agentId,
    $core.String? nativeId,
    SessionOrigin? origin,
    $core.String? title,
    $core.String? workspaceRoot,
    $core.String? parentSessionId,
    $core.String? rootSessionId,
    SessionStatus? status,
    $fixnum.Int64? headSeq,
    $core.int? pendingApprovalCount,
    $core.String? modelName,
    $core.String? gitBranch,
    Capabilities? capabilities,
    UsageMetrics? usage,
    $fixnum.Int64? createdAtMs,
    $fixnum.Int64? updatedAtMs,
    $core.bool? archived,
    $core.bool? pinned,
    $core.Iterable<$core.String>? tags,
    $core.String? metadataJson,
    $0.ModelSelection? activeModel,
    $core.Iterable<$0.SettingValue>? activeSettings,
    $core.String? controlRevision,
  }) {
    final result = Session._();
    if (sessionId != null) result.sessionId = sessionId;
    if (agentId != null) result.agentId = agentId;
    if (nativeId != null) result.nativeId = nativeId;
    if (origin != null) result.origin = origin;
    if (title != null) result.title = title;
    if (workspaceRoot != null) result.workspaceRoot = workspaceRoot;
    if (parentSessionId != null) result.parentSessionId = parentSessionId;
    if (rootSessionId != null) result.rootSessionId = rootSessionId;
    if (status != null) result.status = status;
    if (headSeq != null) result.headSeq = headSeq;
    if (pendingApprovalCount != null)
      result.pendingApprovalCount = pendingApprovalCount;
    if (modelName != null) result.modelName = modelName;
    if (gitBranch != null) result.gitBranch = gitBranch;
    if (capabilities != null) result.capabilities = capabilities;
    if (usage != null) result.usage = usage;
    if (createdAtMs != null) result.createdAtMs = createdAtMs;
    if (updatedAtMs != null) result.updatedAtMs = updatedAtMs;
    if (archived != null) result.archived = archived;
    if (pinned != null) result.pinned = pinned;
    if (tags != null) result.tags.addAll(tags);
    if (metadataJson != null) result.metadataJson = metadataJson;
    if (activeModel != null) result.activeModel = activeModel;
    if (activeSettings != null) result.activeSettings.addAll(activeSettings);
    if (controlRevision != null) result.controlRevision = controlRevision;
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: Session.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'agentId')
    ..aOS(3, _omitFieldNames ? '' : 'nativeId')
    ..aE<SessionOrigin>(4, _omitFieldNames ? '' : 'origin',
        enumValues: SessionOrigin.values)
    ..aOS(5, _omitFieldNames ? '' : 'title')
    ..aOS(6, _omitFieldNames ? '' : 'workspaceRoot')
    ..aOS(7, _omitFieldNames ? '' : 'parentSessionId')
    ..aOS(8, _omitFieldNames ? '' : 'rootSessionId')
    ..aE<SessionStatus>(9, _omitFieldNames ? '' : 'status',
        enumValues: SessionStatus.values)
    ..a<$fixnum.Int64>(
        10, _omitFieldNames ? '' : 'headSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aI(11, _omitFieldNames ? '' : 'pendingApprovalCount')
    ..aOS(12, _omitFieldNames ? '' : 'modelName')
    ..aOS(13, _omitFieldNames ? '' : 'gitBranch')
    ..aOM<Capabilities>(14, _omitFieldNames ? '' : 'capabilities',
        subBuilder: Capabilities.$_createMessage)
    ..aOM<UsageMetrics>(15, _omitFieldNames ? '' : 'usage',
        subBuilder: UsageMetrics.$_createMessage)
    ..aInt64(16, _omitFieldNames ? '' : 'createdAtMs')
    ..aInt64(17, _omitFieldNames ? '' : 'updatedAtMs')
    ..aOB(18, _omitFieldNames ? '' : 'archived')
    ..aOB(19, _omitFieldNames ? '' : 'pinned')
    ..pPS(20, _omitFieldNames ? '' : 'tags')
    ..aOS(21, _omitFieldNames ? '' : 'metadataJson')
    ..aOM<$0.ModelSelection>(22, _omitFieldNames ? '' : 'activeModel',
        subBuilder: $0.ModelSelection.$_createMessage)
    ..pPM<$0.SettingValue>(23, _omitFieldNames ? '' : 'activeSettings',
        subBuilder: $0.SettingValue.$_createMessage)
    ..aOS(24, _omitFieldNames ? '' : 'controlRevision')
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
  $core.String get title => $_getSZ(4);
  @$pb.TagNumber(5)
  set title($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasTitle() => $_has(4);
  @$pb.TagNumber(5)
  void clearTitle() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get workspaceRoot => $_getSZ(5);
  @$pb.TagNumber(6)
  set workspaceRoot($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasWorkspaceRoot() => $_has(5);
  @$pb.TagNumber(6)
  void clearWorkspaceRoot() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get parentSessionId => $_getSZ(6);
  @$pb.TagNumber(7)
  set parentSessionId($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasParentSessionId() => $_has(6);
  @$pb.TagNumber(7)
  void clearParentSessionId() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get rootSessionId => $_getSZ(7);
  @$pb.TagNumber(8)
  set rootSessionId($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasRootSessionId() => $_has(7);
  @$pb.TagNumber(8)
  void clearRootSessionId() => $_clearField(8);

  @$pb.TagNumber(9)
  SessionStatus get status => $_getN(8);
  @$pb.TagNumber(9)
  set status(SessionStatus value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasStatus() => $_has(8);
  @$pb.TagNumber(9)
  void clearStatus() => $_clearField(9);

  @$pb.TagNumber(10)
  $fixnum.Int64 get headSeq => $_getI64(9);
  @$pb.TagNumber(10)
  set headSeq($fixnum.Int64 value) => $_setInt64(9, value);
  @$pb.TagNumber(10)
  $core.bool hasHeadSeq() => $_has(9);
  @$pb.TagNumber(10)
  void clearHeadSeq() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.int get pendingApprovalCount => $_getIZ(10);
  @$pb.TagNumber(11)
  set pendingApprovalCount($core.int value) => $_setSignedInt32(10, value);
  @$pb.TagNumber(11)
  $core.bool hasPendingApprovalCount() => $_has(10);
  @$pb.TagNumber(11)
  void clearPendingApprovalCount() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.String get modelName => $_getSZ(11);
  @$pb.TagNumber(12)
  set modelName($core.String value) => $_setString(11, value);
  @$pb.TagNumber(12)
  $core.bool hasModelName() => $_has(11);
  @$pb.TagNumber(12)
  void clearModelName() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.String get gitBranch => $_getSZ(12);
  @$pb.TagNumber(13)
  set gitBranch($core.String value) => $_setString(12, value);
  @$pb.TagNumber(13)
  $core.bool hasGitBranch() => $_has(12);
  @$pb.TagNumber(13)
  void clearGitBranch() => $_clearField(13);

  @$pb.TagNumber(14)
  Capabilities get capabilities => $_getN(13);
  @$pb.TagNumber(14)
  set capabilities(Capabilities value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasCapabilities() => $_has(13);
  @$pb.TagNumber(14)
  void clearCapabilities() => $_clearField(14);
  @$pb.TagNumber(14)
  Capabilities ensureCapabilities() => $_ensure(13);

  @$pb.TagNumber(15)
  UsageMetrics get usage => $_getN(14);
  @$pb.TagNumber(15)
  set usage(UsageMetrics value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasUsage() => $_has(14);
  @$pb.TagNumber(15)
  void clearUsage() => $_clearField(15);
  @$pb.TagNumber(15)
  UsageMetrics ensureUsage() => $_ensure(14);

  @$pb.TagNumber(16)
  $fixnum.Int64 get createdAtMs => $_getI64(15);
  @$pb.TagNumber(16)
  set createdAtMs($fixnum.Int64 value) => $_setInt64(15, value);
  @$pb.TagNumber(16)
  $core.bool hasCreatedAtMs() => $_has(15);
  @$pb.TagNumber(16)
  void clearCreatedAtMs() => $_clearField(16);

  @$pb.TagNumber(17)
  $fixnum.Int64 get updatedAtMs => $_getI64(16);
  @$pb.TagNumber(17)
  set updatedAtMs($fixnum.Int64 value) => $_setInt64(16, value);
  @$pb.TagNumber(17)
  $core.bool hasUpdatedAtMs() => $_has(16);
  @$pb.TagNumber(17)
  void clearUpdatedAtMs() => $_clearField(17);

  @$pb.TagNumber(18)
  $core.bool get archived => $_getBF(17);
  @$pb.TagNumber(18)
  set archived($core.bool value) => $_setBool(17, value);
  @$pb.TagNumber(18)
  $core.bool hasArchived() => $_has(17);
  @$pb.TagNumber(18)
  void clearArchived() => $_clearField(18);

  @$pb.TagNumber(19)
  $core.bool get pinned => $_getBF(18);
  @$pb.TagNumber(19)
  set pinned($core.bool value) => $_setBool(18, value);
  @$pb.TagNumber(19)
  $core.bool hasPinned() => $_has(18);
  @$pb.TagNumber(19)
  void clearPinned() => $_clearField(19);

  @$pb.TagNumber(20)
  $pb.PbList<$core.String> get tags => $_getList(19);

  @$pb.TagNumber(21)
  $core.String get metadataJson => $_getSZ(20);
  @$pb.TagNumber(21)
  set metadataJson($core.String value) => $_setString(20, value);
  @$pb.TagNumber(21)
  $core.bool hasMetadataJson() => $_has(20);
  @$pb.TagNumber(21)
  void clearMetadataJson() => $_clearField(21);

  @$pb.TagNumber(22)
  $0.ModelSelection get activeModel => $_getN(21);
  @$pb.TagNumber(22)
  set activeModel($0.ModelSelection value) => $_setField(22, value);
  @$pb.TagNumber(22)
  $core.bool hasActiveModel() => $_has(21);
  @$pb.TagNumber(22)
  void clearActiveModel() => $_clearField(22);
  @$pb.TagNumber(22)
  $0.ModelSelection ensureActiveModel() => $_ensure(21);

  @$pb.TagNumber(23)
  $pb.PbList<$0.SettingValue> get activeSettings => $_getList(22);

  @$pb.TagNumber(24)
  $core.String get controlRevision => $_getSZ(23);
  @$pb.TagNumber(24)
  set controlRevision($core.String value) => $_setString(23, value);
  @$pb.TagNumber(24)
  $core.bool hasControlRevision() => $_has(23);
  @$pb.TagNumber(24)
  void clearControlRevision() => $_clearField(24);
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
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
