// This is a generated file - do not edit.
//
// Generated from conduit/v3/session.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;

import 'account.pb.dart' as $1;
import 'control.pb.dart' as $0;
import 'session.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'session.pbenum.dart';

class InputOption extends $pb.GeneratedMessage {
  factory InputOption({
    $core.String? id,
    $core.String? label,
    $core.String? description,
  }) {
    final result = InputOption._();
    if (id != null) result.id = id;
    if (label != null) result.label = label;
    if (description != null) result.description = description;
    return result;
  }

  InputOption._();

  factory InputOption.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InputOption()..mergeFromBuffer(data, registry);
  factory InputOption.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InputOption()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'InputOption',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: InputOption.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'id')
    ..aOS(2, _omitFieldNames ? '' : 'label')
    ..aOS(3, _omitFieldNames ? '' : 'description')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InputOption clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InputOption copyWith(void Function(InputOption) updates) =>
      super.copyWith((message) => updates(message as InputOption))
          as InputOption;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use InputOption() / InputOption.new instead')
  static InputOption create() => InputOption._();
  static $pb.GeneratedMessage $_createMessage() => InputOption._();
  @$core.override
  InputOption createEmptyInstance() => InputOption._();
  @$core.pragma('dart2js:noInline')
  static InputOption getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<InputOption>(
          InputOption.$_createMessage);
  static InputOption? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get id => $_getSZ(0);
  @$pb.TagNumber(1)
  set id($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasId() => $_has(0);
  @$pb.TagNumber(1)
  void clearId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get label => $_getSZ(1);
  @$pb.TagNumber(2)
  set label($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLabel() => $_has(1);
  @$pb.TagNumber(2)
  void clearLabel() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get description => $_getSZ(2);
  @$pb.TagNumber(3)
  set description($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDescription() => $_has(2);
  @$pb.TagNumber(3)
  void clearDescription() => $_clearField(3);
}

class InputQuestion extends $pb.GeneratedMessage {
  factory InputQuestion({
    $core.String? id,
    $core.String? prompt,
    $core.bool? multiSelect,
    $core.Iterable<InputOption>? options,
  }) {
    final result = InputQuestion._();
    if (id != null) result.id = id;
    if (prompt != null) result.prompt = prompt;
    if (multiSelect != null) result.multiSelect = multiSelect;
    if (options != null) result.options.addAll(options);
    return result;
  }

  InputQuestion._();

  factory InputQuestion.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InputQuestion()..mergeFromBuffer(data, registry);
  factory InputQuestion.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InputQuestion()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'InputQuestion',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: InputQuestion.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'id')
    ..aOS(2, _omitFieldNames ? '' : 'prompt')
    ..aOB(3, _omitFieldNames ? '' : 'multiSelect')
    ..pPM<InputOption>(4, _omitFieldNames ? '' : 'options',
        subBuilder: InputOption.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InputQuestion clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InputQuestion copyWith(void Function(InputQuestion) updates) =>
      super.copyWith((message) => updates(message as InputQuestion))
          as InputQuestion;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use InputQuestion() / InputQuestion.new instead')
  static InputQuestion create() => InputQuestion._();
  static $pb.GeneratedMessage $_createMessage() => InputQuestion._();
  @$core.override
  InputQuestion createEmptyInstance() => InputQuestion._();
  @$core.pragma('dart2js:noInline')
  static InputQuestion getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<InputQuestion>(
          InputQuestion.$_createMessage);
  static InputQuestion? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get id => $_getSZ(0);
  @$pb.TagNumber(1)
  set id($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasId() => $_has(0);
  @$pb.TagNumber(1)
  void clearId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get prompt => $_getSZ(1);
  @$pb.TagNumber(2)
  set prompt($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPrompt() => $_has(1);
  @$pb.TagNumber(2)
  void clearPrompt() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get multiSelect => $_getBF(2);
  @$pb.TagNumber(3)
  set multiSelect($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasMultiSelect() => $_has(2);
  @$pb.TagNumber(3)
  void clearMultiSelect() => $_clearField(3);

  @$pb.TagNumber(4)
  $pb.PbList<InputOption> get options => $_getList(3);
}

class PendingInput extends $pb.GeneratedMessage {
  factory PendingInput({
    $core.String? requestId,
    $core.String? turnId,
    $core.String? title,
    $core.String? summary,
    $core.Iterable<InputQuestion>? questions,
    InputReplyMode? replyMode,
    $core.String? desktopHint,
    $fixnum.Int64? createdAtMs,
    $core.bool? incomplete,
  }) {
    final result = PendingInput._();
    if (requestId != null) result.requestId = requestId;
    if (turnId != null) result.turnId = turnId;
    if (title != null) result.title = title;
    if (summary != null) result.summary = summary;
    if (questions != null) result.questions.addAll(questions);
    if (replyMode != null) result.replyMode = replyMode;
    if (desktopHint != null) result.desktopHint = desktopHint;
    if (createdAtMs != null) result.createdAtMs = createdAtMs;
    if (incomplete != null) result.incomplete = incomplete;
    return result;
  }

  PendingInput._();

  factory PendingInput.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PendingInput()..mergeFromBuffer(data, registry);
  factory PendingInput.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PendingInput()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PendingInput',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: PendingInput.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'requestId')
    ..aOS(2, _omitFieldNames ? '' : 'turnId')
    ..aOS(3, _omitFieldNames ? '' : 'title')
    ..aOS(4, _omitFieldNames ? '' : 'summary')
    ..pPM<InputQuestion>(5, _omitFieldNames ? '' : 'questions',
        subBuilder: InputQuestion.$_createMessage)
    ..aE<InputReplyMode>(6, _omitFieldNames ? '' : 'replyMode',
        enumValues: InputReplyMode.values)
    ..aOS(7, _omitFieldNames ? '' : 'desktopHint')
    ..aInt64(8, _omitFieldNames ? '' : 'createdAtMs')
    ..aOB(9, _omitFieldNames ? '' : 'incomplete')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PendingInput clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PendingInput copyWith(void Function(PendingInput) updates) =>
      super.copyWith((message) => updates(message as PendingInput))
          as PendingInput;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use PendingInput() / PendingInput.new instead')
  static PendingInput create() => PendingInput._();
  static $pb.GeneratedMessage $_createMessage() => PendingInput._();
  @$core.override
  PendingInput createEmptyInstance() => PendingInput._();
  @$core.pragma('dart2js:noInline')
  static PendingInput getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<PendingInput>(
          PendingInput.$_createMessage);
  static PendingInput? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get requestId => $_getSZ(0);
  @$pb.TagNumber(1)
  set requestId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRequestId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRequestId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get turnId => $_getSZ(1);
  @$pb.TagNumber(2)
  set turnId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTurnId() => $_has(1);
  @$pb.TagNumber(2)
  void clearTurnId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get title => $_getSZ(2);
  @$pb.TagNumber(3)
  set title($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTitle() => $_has(2);
  @$pb.TagNumber(3)
  void clearTitle() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get summary => $_getSZ(3);
  @$pb.TagNumber(4)
  set summary($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasSummary() => $_has(3);
  @$pb.TagNumber(4)
  void clearSummary() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<InputQuestion> get questions => $_getList(4);

  @$pb.TagNumber(6)
  InputReplyMode get replyMode => $_getN(5);
  @$pb.TagNumber(6)
  set replyMode(InputReplyMode value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasReplyMode() => $_has(5);
  @$pb.TagNumber(6)
  void clearReplyMode() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get desktopHint => $_getSZ(6);
  @$pb.TagNumber(7)
  set desktopHint($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasDesktopHint() => $_has(6);
  @$pb.TagNumber(7)
  void clearDesktopHint() => $_clearField(7);

  @$pb.TagNumber(8)
  $fixnum.Int64 get createdAtMs => $_getI64(7);
  @$pb.TagNumber(8)
  set createdAtMs($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasCreatedAtMs() => $_has(7);
  @$pb.TagNumber(8)
  void clearCreatedAtMs() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.bool get incomplete => $_getBF(8);
  @$pb.TagNumber(9)
  set incomplete($core.bool value) => $_setBool(8, value);
  @$pb.TagNumber(9)
  $core.bool hasIncomplete() => $_has(8);
  @$pb.TagNumber(9)
  void clearIncomplete() => $_clearField(9);
}

/// Capabilities declares what features a driver or specific session genuinely supports.
/// Clients MUST gate controls purely from Capabilities and ControlScope (zero vendor checks).
class Capabilities extends $pb.GeneratedMessage {
  factory Capabilities({
    ApprovalCapability? interactiveApproval,
    $core.bool? approvalArgOverwrite,
    StreamingGranularity? streamingGranularity,
    $core.bool? structuredDiff,
    $core.bool? subagentGraph,
    $core.bool? artifacts,
    InterruptCapability? interrupt,
    $core.bool? steer,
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
    $1.AccountSwitchMode? accountSwitchMode,
    $core.bool? deviceCodeLogin,
    $core.bool? apiKeyProfile,
    $core.bool? oauthHomeProfile,
    $core.Iterable<$core.String>? vendorExtensions,
    InputCapability? interactiveInput,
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
    if (steer != null) result.steer = steer;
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
    if (accountSwitchMode != null) result.accountSwitchMode = accountSwitchMode;
    if (deviceCodeLogin != null) result.deviceCodeLogin = deviceCodeLogin;
    if (apiKeyProfile != null) result.apiKeyProfile = apiKeyProfile;
    if (oauthHomeProfile != null) result.oauthHomeProfile = oauthHomeProfile;
    if (vendorExtensions != null)
      result.vendorExtensions.addAll(vendorExtensions);
    if (interactiveInput != null) result.interactiveInput = interactiveInput;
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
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
    ..aOB(8, _omitFieldNames ? '' : 'steer')
    ..aOB(9, _omitFieldNames ? '' : 'sendMessage')
    ..aOB(10, _omitFieldNames ? '' : 'createSession')
    ..aOB(11, _omitFieldNames ? '' : 'attachExistingDesktopSession')
    ..aOB(12, _omitFieldNames ? '' : 'rawTerminal')
    ..aOB(13, _omitFieldNames ? '' : 'historyPagination')
    ..aOB(14, _omitFieldNames ? '' : 'messageQueue')
    ..aOB(15, _omitFieldNames ? '' : 'fileAccess')
    ..aOB(16, _omitFieldNames ? '' : 'automations')
    ..aOB(17, _omitFieldNames ? '' : 'canRenameSession')
    ..aOB(18, _omitFieldNames ? '' : 'canPinSession')
    ..aOB(19, _omitFieldNames ? '' : 'canArchiveSession')
    ..aOB(20, _omitFieldNames ? '' : 'canDeleteSession')
    ..aE<$0.ControlScope>(21, _omitFieldNames ? '' : 'modelScope',
        enumValues: $0.ControlScope.values)
    ..aE<$0.ControlScope>(22, _omitFieldNames ? '' : 'slashCommandScope',
        enumValues: $0.ControlScope.values)
    ..aE<$0.ControlScope>(23, _omitFieldNames ? '' : 'permissionScope',
        enumValues: $0.ControlScope.values)
    ..pPS(24, _omitFieldNames ? '' : 'supportedAttachments')
    ..aE<$1.AccountSwitchMode>(25, _omitFieldNames ? '' : 'accountSwitchMode',
        enumValues: $1.AccountSwitchMode.values)
    ..aOB(26, _omitFieldNames ? '' : 'deviceCodeLogin')
    ..aOB(27, _omitFieldNames ? '' : 'apiKeyProfile')
    ..aOB(28, _omitFieldNames ? '' : 'oauthHomeProfile')
    ..pPS(29, _omitFieldNames ? '' : 'vendorExtensions')
    ..aE<InputCapability>(30, _omitFieldNames ? '' : 'interactiveInput',
        enumValues: InputCapability.values)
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
  $core.bool get steer => $_getBF(7);
  @$pb.TagNumber(8)
  set steer($core.bool value) => $_setBool(7, value);
  @$pb.TagNumber(8)
  $core.bool hasSteer() => $_has(7);
  @$pb.TagNumber(8)
  void clearSteer() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.bool get sendMessage => $_getBF(8);
  @$pb.TagNumber(9)
  set sendMessage($core.bool value) => $_setBool(8, value);
  @$pb.TagNumber(9)
  $core.bool hasSendMessage() => $_has(8);
  @$pb.TagNumber(9)
  void clearSendMessage() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.bool get createSession => $_getBF(9);
  @$pb.TagNumber(10)
  set createSession($core.bool value) => $_setBool(9, value);
  @$pb.TagNumber(10)
  $core.bool hasCreateSession() => $_has(9);
  @$pb.TagNumber(10)
  void clearCreateSession() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.bool get attachExistingDesktopSession => $_getBF(10);
  @$pb.TagNumber(11)
  set attachExistingDesktopSession($core.bool value) => $_setBool(10, value);
  @$pb.TagNumber(11)
  $core.bool hasAttachExistingDesktopSession() => $_has(10);
  @$pb.TagNumber(11)
  void clearAttachExistingDesktopSession() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.bool get rawTerminal => $_getBF(11);
  @$pb.TagNumber(12)
  set rawTerminal($core.bool value) => $_setBool(11, value);
  @$pb.TagNumber(12)
  $core.bool hasRawTerminal() => $_has(11);
  @$pb.TagNumber(12)
  void clearRawTerminal() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.bool get historyPagination => $_getBF(12);
  @$pb.TagNumber(13)
  set historyPagination($core.bool value) => $_setBool(12, value);
  @$pb.TagNumber(13)
  $core.bool hasHistoryPagination() => $_has(12);
  @$pb.TagNumber(13)
  void clearHistoryPagination() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.bool get messageQueue => $_getBF(13);
  @$pb.TagNumber(14)
  set messageQueue($core.bool value) => $_setBool(13, value);
  @$pb.TagNumber(14)
  $core.bool hasMessageQueue() => $_has(13);
  @$pb.TagNumber(14)
  void clearMessageQueue() => $_clearField(14);

  @$pb.TagNumber(15)
  $core.bool get fileAccess => $_getBF(14);
  @$pb.TagNumber(15)
  set fileAccess($core.bool value) => $_setBool(14, value);
  @$pb.TagNumber(15)
  $core.bool hasFileAccess() => $_has(14);
  @$pb.TagNumber(15)
  void clearFileAccess() => $_clearField(15);

  @$pb.TagNumber(16)
  $core.bool get automations => $_getBF(15);
  @$pb.TagNumber(16)
  set automations($core.bool value) => $_setBool(15, value);
  @$pb.TagNumber(16)
  $core.bool hasAutomations() => $_has(15);
  @$pb.TagNumber(16)
  void clearAutomations() => $_clearField(16);

  @$pb.TagNumber(17)
  $core.bool get canRenameSession => $_getBF(16);
  @$pb.TagNumber(17)
  set canRenameSession($core.bool value) => $_setBool(16, value);
  @$pb.TagNumber(17)
  $core.bool hasCanRenameSession() => $_has(16);
  @$pb.TagNumber(17)
  void clearCanRenameSession() => $_clearField(17);

  @$pb.TagNumber(18)
  $core.bool get canPinSession => $_getBF(17);
  @$pb.TagNumber(18)
  set canPinSession($core.bool value) => $_setBool(17, value);
  @$pb.TagNumber(18)
  $core.bool hasCanPinSession() => $_has(17);
  @$pb.TagNumber(18)
  void clearCanPinSession() => $_clearField(18);

  @$pb.TagNumber(19)
  $core.bool get canArchiveSession => $_getBF(18);
  @$pb.TagNumber(19)
  set canArchiveSession($core.bool value) => $_setBool(18, value);
  @$pb.TagNumber(19)
  $core.bool hasCanArchiveSession() => $_has(18);
  @$pb.TagNumber(19)
  void clearCanArchiveSession() => $_clearField(19);

  @$pb.TagNumber(20)
  $core.bool get canDeleteSession => $_getBF(19);
  @$pb.TagNumber(20)
  set canDeleteSession($core.bool value) => $_setBool(19, value);
  @$pb.TagNumber(20)
  $core.bool hasCanDeleteSession() => $_has(19);
  @$pb.TagNumber(20)
  void clearCanDeleteSession() => $_clearField(20);

  @$pb.TagNumber(21)
  $0.ControlScope get modelScope => $_getN(20);
  @$pb.TagNumber(21)
  set modelScope($0.ControlScope value) => $_setField(21, value);
  @$pb.TagNumber(21)
  $core.bool hasModelScope() => $_has(20);
  @$pb.TagNumber(21)
  void clearModelScope() => $_clearField(21);

  @$pb.TagNumber(22)
  $0.ControlScope get slashCommandScope => $_getN(21);
  @$pb.TagNumber(22)
  set slashCommandScope($0.ControlScope value) => $_setField(22, value);
  @$pb.TagNumber(22)
  $core.bool hasSlashCommandScope() => $_has(21);
  @$pb.TagNumber(22)
  void clearSlashCommandScope() => $_clearField(22);

  @$pb.TagNumber(23)
  $0.ControlScope get permissionScope => $_getN(22);
  @$pb.TagNumber(23)
  set permissionScope($0.ControlScope value) => $_setField(23, value);
  @$pb.TagNumber(23)
  $core.bool hasPermissionScope() => $_has(22);
  @$pb.TagNumber(23)
  void clearPermissionScope() => $_clearField(23);

  @$pb.TagNumber(24)
  $pb.PbList<$core.String> get supportedAttachments => $_getList(23);

  @$pb.TagNumber(25)
  $1.AccountSwitchMode get accountSwitchMode => $_getN(24);
  @$pb.TagNumber(25)
  set accountSwitchMode($1.AccountSwitchMode value) => $_setField(25, value);
  @$pb.TagNumber(25)
  $core.bool hasAccountSwitchMode() => $_has(24);
  @$pb.TagNumber(25)
  void clearAccountSwitchMode() => $_clearField(25);

  @$pb.TagNumber(26)
  $core.bool get deviceCodeLogin => $_getBF(25);
  @$pb.TagNumber(26)
  set deviceCodeLogin($core.bool value) => $_setBool(25, value);
  @$pb.TagNumber(26)
  $core.bool hasDeviceCodeLogin() => $_has(25);
  @$pb.TagNumber(26)
  void clearDeviceCodeLogin() => $_clearField(26);

  @$pb.TagNumber(27)
  $core.bool get apiKeyProfile => $_getBF(26);
  @$pb.TagNumber(27)
  set apiKeyProfile($core.bool value) => $_setBool(26, value);
  @$pb.TagNumber(27)
  $core.bool hasApiKeyProfile() => $_has(26);
  @$pb.TagNumber(27)
  void clearApiKeyProfile() => $_clearField(27);

  @$pb.TagNumber(28)
  $core.bool get oauthHomeProfile => $_getBF(27);
  @$pb.TagNumber(28)
  set oauthHomeProfile($core.bool value) => $_setBool(27, value);
  @$pb.TagNumber(28)
  $core.bool hasOauthHomeProfile() => $_has(27);
  @$pb.TagNumber(28)
  void clearOauthHomeProfile() => $_clearField(28);

  /// Strictly reserved for true single-vendor experimental extensions; never for core features.
  @$pb.TagNumber(29)
  $pb.PbList<$core.String> get vendorExtensions => $_getList(28);

  @$pb.TagNumber(30)
  InputCapability get interactiveInput => $_getN(29);
  @$pb.TagNumber(30)
  set interactiveInput(InputCapability value) => $_setField(30, value);
  @$pb.TagNumber(30)
  $core.bool hasInteractiveInput() => $_has(29);
  @$pb.TagNumber(30)
  void clearInteractiveInput() => $_clearField(30);
}

/// AgentRow describes one backend code agent driver registered in the gateway.
class AgentRow extends $pb.GeneratedMessage {
  factory AgentRow({
    $core.String? agentId,
    $core.String? displayName,
    $core.String? version,
    $core.bool? available,
    $core.String? unavailableReason,
    $core.String? defaultAccountId,
    $core.bool? autoFailover,
    Capabilities? defaultCapabilities,
  }) {
    final result = AgentRow._();
    if (agentId != null) result.agentId = agentId;
    if (displayName != null) result.displayName = displayName;
    if (version != null) result.version = version;
    if (available != null) result.available = available;
    if (unavailableReason != null) result.unavailableReason = unavailableReason;
    if (defaultAccountId != null) result.defaultAccountId = defaultAccountId;
    if (autoFailover != null) result.autoFailover = autoFailover;
    if (defaultCapabilities != null)
      result.defaultCapabilities = defaultCapabilities;
    return result;
  }

  AgentRow._();

  factory AgentRow.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentRow()..mergeFromBuffer(data, registry);
  factory AgentRow.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentRow()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AgentRow',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AgentRow.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'agentId')
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOS(3, _omitFieldNames ? '' : 'version')
    ..aOB(4, _omitFieldNames ? '' : 'available')
    ..aOS(5, _omitFieldNames ? '' : 'unavailableReason')
    ..aOS(6, _omitFieldNames ? '' : 'defaultAccountId')
    ..aOB(7, _omitFieldNames ? '' : 'autoFailover')
    ..aOM<Capabilities>(8, _omitFieldNames ? '' : 'defaultCapabilities',
        subBuilder: Capabilities.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentRow clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentRow copyWith(void Function(AgentRow) updates) =>
      super.copyWith((message) => updates(message as AgentRow)) as AgentRow;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AgentRow() / AgentRow.new instead')
  static AgentRow create() => AgentRow._();
  static $pb.GeneratedMessage $_createMessage() => AgentRow._();
  @$core.override
  AgentRow createEmptyInstance() => AgentRow._();
  @$core.pragma('dart2js:noInline')
  static AgentRow getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AgentRow>(AgentRow.$_createMessage);
  static AgentRow? _defaultInstance;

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
  $core.String get defaultAccountId => $_getSZ(5);
  @$pb.TagNumber(6)
  set defaultAccountId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasDefaultAccountId() => $_has(5);
  @$pb.TagNumber(6)
  void clearDefaultAccountId() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.bool get autoFailover => $_getBF(6);
  @$pb.TagNumber(7)
  set autoFailover($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasAutoFailover() => $_has(6);
  @$pb.TagNumber(7)
  void clearAutoFailover() => $_clearField(7);

  @$pb.TagNumber(8)
  Capabilities get defaultCapabilities => $_getN(7);
  @$pb.TagNumber(8)
  set defaultCapabilities(Capabilities value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasDefaultCapabilities() => $_has(7);
  @$pb.TagNumber(8)
  void clearDefaultCapabilities() => $_clearField(8);
  @$pb.TagNumber(8)
  Capabilities ensureDefaultCapabilities() => $_ensure(7);
}

/// WorkspaceRow is the normalized cross-agent project/repository anchor owned by the gateway.
class WorkspaceRow extends $pb.GeneratedMessage {
  factory WorkspaceRow({
    $core.String? workspaceId,
    $core.String? displayName,
    $core.String? rootDisplay,
    WorkspaceKind? kind,
    $core.String? gitBranch,
    $core.String? sortKey,
    $core.int? runningCount,
    $core.int? attentionCount,
    $core.int? sessionCount,
    $core.bool? hidden,
  }) {
    final result = WorkspaceRow._();
    if (workspaceId != null) result.workspaceId = workspaceId;
    if (displayName != null) result.displayName = displayName;
    if (rootDisplay != null) result.rootDisplay = rootDisplay;
    if (kind != null) result.kind = kind;
    if (gitBranch != null) result.gitBranch = gitBranch;
    if (sortKey != null) result.sortKey = sortKey;
    if (runningCount != null) result.runningCount = runningCount;
    if (attentionCount != null) result.attentionCount = attentionCount;
    if (sessionCount != null) result.sessionCount = sessionCount;
    if (hidden != null) result.hidden = hidden;
    return result;
  }

  WorkspaceRow._();

  factory WorkspaceRow.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WorkspaceRow()..mergeFromBuffer(data, registry);
  factory WorkspaceRow.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WorkspaceRow()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WorkspaceRow',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: WorkspaceRow.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'workspaceId')
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOS(3, _omitFieldNames ? '' : 'rootDisplay')
    ..aE<WorkspaceKind>(4, _omitFieldNames ? '' : 'kind',
        enumValues: WorkspaceKind.values)
    ..aOS(5, _omitFieldNames ? '' : 'gitBranch')
    ..aOS(6, _omitFieldNames ? '' : 'sortKey')
    ..aI(7, _omitFieldNames ? '' : 'runningCount')
    ..aI(8, _omitFieldNames ? '' : 'attentionCount')
    ..aI(9, _omitFieldNames ? '' : 'sessionCount')
    ..aOB(10, _omitFieldNames ? '' : 'hidden')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WorkspaceRow clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WorkspaceRow copyWith(void Function(WorkspaceRow) updates) =>
      super.copyWith((message) => updates(message as WorkspaceRow))
          as WorkspaceRow;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use WorkspaceRow() / WorkspaceRow.new instead')
  static WorkspaceRow create() => WorkspaceRow._();
  static $pb.GeneratedMessage $_createMessage() => WorkspaceRow._();
  @$core.override
  WorkspaceRow createEmptyInstance() => WorkspaceRow._();
  @$core.pragma('dart2js:noInline')
  static WorkspaceRow getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<WorkspaceRow>(
          WorkspaceRow.$_createMessage);
  static WorkspaceRow? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get workspaceId => $_getSZ(0);
  @$pb.TagNumber(1)
  set workspaceId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasWorkspaceId() => $_has(0);
  @$pb.TagNumber(1)
  void clearWorkspaceId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get rootDisplay => $_getSZ(2);
  @$pb.TagNumber(3)
  set rootDisplay($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRootDisplay() => $_has(2);
  @$pb.TagNumber(3)
  void clearRootDisplay() => $_clearField(3);

  @$pb.TagNumber(4)
  WorkspaceKind get kind => $_getN(3);
  @$pb.TagNumber(4)
  set kind(WorkspaceKind value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasKind() => $_has(3);
  @$pb.TagNumber(4)
  void clearKind() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get gitBranch => $_getSZ(4);
  @$pb.TagNumber(5)
  set gitBranch($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasGitBranch() => $_has(4);
  @$pb.TagNumber(5)
  void clearGitBranch() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get sortKey => $_getSZ(5);
  @$pb.TagNumber(6)
  set sortKey($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasSortKey() => $_has(5);
  @$pb.TagNumber(6)
  void clearSortKey() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.int get runningCount => $_getIZ(6);
  @$pb.TagNumber(7)
  set runningCount($core.int value) => $_setSignedInt32(6, value);
  @$pb.TagNumber(7)
  $core.bool hasRunningCount() => $_has(6);
  @$pb.TagNumber(7)
  void clearRunningCount() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.int get attentionCount => $_getIZ(7);
  @$pb.TagNumber(8)
  set attentionCount($core.int value) => $_setSignedInt32(7, value);
  @$pb.TagNumber(8)
  $core.bool hasAttentionCount() => $_has(7);
  @$pb.TagNumber(8)
  void clearAttentionCount() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.int get sessionCount => $_getIZ(8);
  @$pb.TagNumber(9)
  set sessionCount($core.int value) => $_setSignedInt32(8, value);
  @$pb.TagNumber(9)
  $core.bool hasSessionCount() => $_has(8);
  @$pb.TagNumber(9)
  void clearSessionCount() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.bool get hidden => $_getBF(9);
  @$pb.TagNumber(10)
  set hidden($core.bool value) => $_setBool(9, value);
  @$pb.TagNumber(10)
  $core.bool hasHidden() => $_has(9);
  @$pb.TagNumber(10)
  void clearHidden() => $_clearField(10);
}

/// RunInfo describes one active or recently completed background/subagent/external run on a session.
class RunInfo extends $pb.GeneratedMessage {
  factory RunInfo({
    $core.String? runId,
    $core.String? sessionId,
    RunKind? kind,
    RunState? state,
    $core.String? label,
    $core.String? childSessionId,
    $fixnum.Int64? openedAtMs,
    $fixnum.Int64? lastSeenAtMs,
    $fixnum.Int64? closedAtMs,
  }) {
    final result = RunInfo._();
    if (runId != null) result.runId = runId;
    if (sessionId != null) result.sessionId = sessionId;
    if (kind != null) result.kind = kind;
    if (state != null) result.state = state;
    if (label != null) result.label = label;
    if (childSessionId != null) result.childSessionId = childSessionId;
    if (openedAtMs != null) result.openedAtMs = openedAtMs;
    if (lastSeenAtMs != null) result.lastSeenAtMs = lastSeenAtMs;
    if (closedAtMs != null) result.closedAtMs = closedAtMs;
    return result;
  }

  RunInfo._();

  factory RunInfo.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RunInfo()..mergeFromBuffer(data, registry);
  factory RunInfo.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RunInfo()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RunInfo',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: RunInfo.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aE<RunKind>(3, _omitFieldNames ? '' : 'kind', enumValues: RunKind.values)
    ..aE<RunState>(4, _omitFieldNames ? '' : 'state',
        enumValues: RunState.values)
    ..aOS(5, _omitFieldNames ? '' : 'label')
    ..aOS(6, _omitFieldNames ? '' : 'childSessionId')
    ..aInt64(7, _omitFieldNames ? '' : 'openedAtMs')
    ..aInt64(8, _omitFieldNames ? '' : 'lastSeenAtMs')
    ..aInt64(9, _omitFieldNames ? '' : 'closedAtMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RunInfo clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RunInfo copyWith(void Function(RunInfo) updates) =>
      super.copyWith((message) => updates(message as RunInfo)) as RunInfo;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use RunInfo() / RunInfo.new instead')
  static RunInfo create() => RunInfo._();
  static $pb.GeneratedMessage $_createMessage() => RunInfo._();
  @$core.override
  RunInfo createEmptyInstance() => RunInfo._();
  @$core.pragma('dart2js:noInline')
  static RunInfo getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RunInfo>(RunInfo.$_createMessage);
  static RunInfo? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get runId => $_getSZ(0);
  @$pb.TagNumber(1)
  set runId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRunId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRunId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionId() => $_clearField(2);

  @$pb.TagNumber(3)
  RunKind get kind => $_getN(2);
  @$pb.TagNumber(3)
  set kind(RunKind value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasKind() => $_has(2);
  @$pb.TagNumber(3)
  void clearKind() => $_clearField(3);

  @$pb.TagNumber(4)
  RunState get state => $_getN(3);
  @$pb.TagNumber(4)
  set state(RunState value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasState() => $_has(3);
  @$pb.TagNumber(4)
  void clearState() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get label => $_getSZ(4);
  @$pb.TagNumber(5)
  set label($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasLabel() => $_has(4);
  @$pb.TagNumber(5)
  void clearLabel() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get childSessionId => $_getSZ(5);
  @$pb.TagNumber(6)
  set childSessionId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasChildSessionId() => $_has(5);
  @$pb.TagNumber(6)
  void clearChildSessionId() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get openedAtMs => $_getI64(6);
  @$pb.TagNumber(7)
  set openedAtMs($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasOpenedAtMs() => $_has(6);
  @$pb.TagNumber(7)
  void clearOpenedAtMs() => $_clearField(7);

  @$pb.TagNumber(8)
  $fixnum.Int64 get lastSeenAtMs => $_getI64(7);
  @$pb.TagNumber(8)
  set lastSeenAtMs($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasLastSeenAtMs() => $_has(7);
  @$pb.TagNumber(8)
  void clearLastSeenAtMs() => $_clearField(8);

  @$pb.TagNumber(9)
  $fixnum.Int64 get closedAtMs => $_getI64(8);
  @$pb.TagNumber(9)
  set closedAtMs($fixnum.Int64 value) => $_setInt64(8, value);
  @$pb.TagNumber(9)
  $core.bool hasClosedAtMs() => $_has(8);
  @$pb.TagNumber(9)
  void clearClosedAtMs() => $_clearField(9);
}

/// PendingAccountSwitch indicates an account switch scheduled for the next turn boundary.
class PendingAccountSwitch extends $pb.GeneratedMessage {
  factory PendingAccountSwitch({
    $core.String? targetAccountId,
    $core.String? targetAccountLabel,
    SwitchAccountMode? mode,
    $fixnum.Int64? requestedAtMs,
  }) {
    final result = PendingAccountSwitch._();
    if (targetAccountId != null) result.targetAccountId = targetAccountId;
    if (targetAccountLabel != null)
      result.targetAccountLabel = targetAccountLabel;
    if (mode != null) result.mode = mode;
    if (requestedAtMs != null) result.requestedAtMs = requestedAtMs;
    return result;
  }

  PendingAccountSwitch._();

  factory PendingAccountSwitch.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PendingAccountSwitch()..mergeFromBuffer(data, registry);
  factory PendingAccountSwitch.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PendingAccountSwitch()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PendingAccountSwitch',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: PendingAccountSwitch.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'targetAccountId')
    ..aOS(2, _omitFieldNames ? '' : 'targetAccountLabel')
    ..aE<SwitchAccountMode>(3, _omitFieldNames ? '' : 'mode',
        enumValues: SwitchAccountMode.values)
    ..aInt64(4, _omitFieldNames ? '' : 'requestedAtMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PendingAccountSwitch clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PendingAccountSwitch copyWith(void Function(PendingAccountSwitch) updates) =>
      super.copyWith((message) => updates(message as PendingAccountSwitch))
          as PendingAccountSwitch;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PendingAccountSwitch() / PendingAccountSwitch.new instead')
  static PendingAccountSwitch create() => PendingAccountSwitch._();
  static $pb.GeneratedMessage $_createMessage() => PendingAccountSwitch._();
  @$core.override
  PendingAccountSwitch createEmptyInstance() => PendingAccountSwitch._();
  @$core.pragma('dart2js:noInline')
  static PendingAccountSwitch getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PendingAccountSwitch>(
          PendingAccountSwitch.$_createMessage);
  static PendingAccountSwitch? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get targetAccountId => $_getSZ(0);
  @$pb.TagNumber(1)
  set targetAccountId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasTargetAccountId() => $_has(0);
  @$pb.TagNumber(1)
  void clearTargetAccountId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get targetAccountLabel => $_getSZ(1);
  @$pb.TagNumber(2)
  set targetAccountLabel($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTargetAccountLabel() => $_has(1);
  @$pb.TagNumber(2)
  void clearTargetAccountLabel() => $_clearField(2);

  @$pb.TagNumber(3)
  SwitchAccountMode get mode => $_getN(2);
  @$pb.TagNumber(3)
  set mode(SwitchAccountMode value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasMode() => $_has(2);
  @$pb.TagNumber(3)
  void clearMode() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get requestedAtMs => $_getI64(3);
  @$pb.TagNumber(4)
  set requestedAtMs($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRequestedAtMs() => $_has(3);
  @$pb.TagNumber(4)
  void clearRequestedAtMs() => $_clearField(4);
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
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

/// CollaborationSummary holds parent/branch/subagent lineage pointers without untyped JSON bags.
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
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

/// UsageMetrics captures cumulative token and cost accounting on a session.
class UsageMetrics extends $pb.GeneratedMessage {
  factory UsageMetrics({
    $fixnum.Int64? inputTokens,
    $fixnum.Int64? outputTokens,
    $fixnum.Int64? cachedInputTokens,
    $fixnum.Int64? reasoningTokens,
    $core.double? estimatedCostUsd,
  }) {
    final result = UsageMetrics._();
    if (inputTokens != null) result.inputTokens = inputTokens;
    if (outputTokens != null) result.outputTokens = outputTokens;
    if (cachedInputTokens != null) result.cachedInputTokens = cachedInputTokens;
    if (reasoningTokens != null) result.reasoningTokens = reasoningTokens;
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: UsageMetrics.$_createMessage)
    ..aInt64(1, _omitFieldNames ? '' : 'inputTokens')
    ..aInt64(2, _omitFieldNames ? '' : 'outputTokens')
    ..aInt64(3, _omitFieldNames ? '' : 'cachedInputTokens')
    ..aInt64(4, _omitFieldNames ? '' : 'reasoningTokens')
    ..aD(5, _omitFieldNames ? '' : 'estimatedCostUsd')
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
  $fixnum.Int64 get reasoningTokens => $_getI64(3);
  @$pb.TagNumber(4)
  set reasoningTokens($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasReasoningTokens() => $_has(3);
  @$pb.TagNumber(4)
  void clearReasoningTokens() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.double get estimatedCostUsd => $_getN(4);
  @$pb.TagNumber(5)
  set estimatedCostUsd($core.double value) => $_setDouble(4, value);
  @$pb.TagNumber(5)
  $core.bool hasEstimatedCostUsd() => $_has(4);
  @$pb.TagNumber(5)
  void clearEstimatedCostUsd() => $_clearField(5);
}

/// SessionRow is the compact (~200B) directory projection card streamed via DirectorySnapshot /
/// DirectoryPatch. Heavy fields (Capabilities, ActiveSettings, Runs) are intentionally excluded
/// and delivered only inside SessionDetail on AttachSession.
class SessionRow extends $pb.GeneratedMessage {
  factory SessionRow({
    $core.String? sessionId,
    $core.String? workspaceId,
    $core.String? workspaceName,
    $core.String? agentId,
    $core.String? accountId,
    $core.String? accountLabel,
    $core.String? title,
    SessionPhase? phase,
    $core.String? phaseLabel,
    $fixnum.Int64? phaseSinceMs,
    $core.int? attentionFlags,
    $core.String? attentionSummary,
    $core.int? pendingApprovalCount,
    $core.int? queueCount,
    $core.bool? queuePaused,
    $core.int? activeChildren,
    $core.int? activeRuns,
    $core.String? activeModelLabel,
    $core.bool? hasDraft,
    $core.bool? pinned,
    $core.bool? starred,
    $core.bool? archived,
    SessionKind? kind,
    SessionOrigin? origin,
    $core.String? parentSessionId,
    $core.int? branchCount,
    DirectorySection? section,
    $core.bool? visibleInMain,
    $core.String? sortKey,
    $fixnum.Int64? createdAtMs,
    $fixnum.Int64? updatedAtMs,
    $core.int? pendingInputCount,
    $core.String? phaseReason,
    $core.int? actionMask,
    $core.String? actionBlockReason,
  }) {
    final result = SessionRow._();
    if (sessionId != null) result.sessionId = sessionId;
    if (workspaceId != null) result.workspaceId = workspaceId;
    if (workspaceName != null) result.workspaceName = workspaceName;
    if (agentId != null) result.agentId = agentId;
    if (accountId != null) result.accountId = accountId;
    if (accountLabel != null) result.accountLabel = accountLabel;
    if (title != null) result.title = title;
    if (phase != null) result.phase = phase;
    if (phaseLabel != null) result.phaseLabel = phaseLabel;
    if (phaseSinceMs != null) result.phaseSinceMs = phaseSinceMs;
    if (attentionFlags != null) result.attentionFlags = attentionFlags;
    if (attentionSummary != null) result.attentionSummary = attentionSummary;
    if (pendingApprovalCount != null)
      result.pendingApprovalCount = pendingApprovalCount;
    if (queueCount != null) result.queueCount = queueCount;
    if (queuePaused != null) result.queuePaused = queuePaused;
    if (activeChildren != null) result.activeChildren = activeChildren;
    if (activeRuns != null) result.activeRuns = activeRuns;
    if (activeModelLabel != null) result.activeModelLabel = activeModelLabel;
    if (hasDraft != null) result.hasDraft = hasDraft;
    if (pinned != null) result.pinned = pinned;
    if (starred != null) result.starred = starred;
    if (archived != null) result.archived = archived;
    if (kind != null) result.kind = kind;
    if (origin != null) result.origin = origin;
    if (parentSessionId != null) result.parentSessionId = parentSessionId;
    if (branchCount != null) result.branchCount = branchCount;
    if (section != null) result.section = section;
    if (visibleInMain != null) result.visibleInMain = visibleInMain;
    if (sortKey != null) result.sortKey = sortKey;
    if (createdAtMs != null) result.createdAtMs = createdAtMs;
    if (updatedAtMs != null) result.updatedAtMs = updatedAtMs;
    if (pendingInputCount != null) result.pendingInputCount = pendingInputCount;
    if (phaseReason != null) result.phaseReason = phaseReason;
    if (actionMask != null) result.actionMask = actionMask;
    if (actionBlockReason != null) result.actionBlockReason = actionBlockReason;
    return result;
  }

  SessionRow._();

  factory SessionRow.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionRow()..mergeFromBuffer(data, registry);
  factory SessionRow.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionRow()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SessionRow',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SessionRow.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'workspaceId')
    ..aOS(3, _omitFieldNames ? '' : 'workspaceName')
    ..aOS(4, _omitFieldNames ? '' : 'agentId')
    ..aOS(5, _omitFieldNames ? '' : 'accountId')
    ..aOS(6, _omitFieldNames ? '' : 'accountLabel')
    ..aOS(7, _omitFieldNames ? '' : 'title')
    ..aE<SessionPhase>(8, _omitFieldNames ? '' : 'phase',
        enumValues: SessionPhase.values)
    ..aOS(9, _omitFieldNames ? '' : 'phaseLabel')
    ..aInt64(10, _omitFieldNames ? '' : 'phaseSinceMs')
    ..aI(11, _omitFieldNames ? '' : 'attentionFlags',
        fieldType: $pb.PbFieldType.OU3)
    ..aOS(12, _omitFieldNames ? '' : 'attentionSummary')
    ..aI(13, _omitFieldNames ? '' : 'pendingApprovalCount')
    ..aI(14, _omitFieldNames ? '' : 'queueCount')
    ..aOB(15, _omitFieldNames ? '' : 'queuePaused')
    ..aI(16, _omitFieldNames ? '' : 'activeChildren')
    ..aI(17, _omitFieldNames ? '' : 'activeRuns')
    ..aOS(18, _omitFieldNames ? '' : 'activeModelLabel')
    ..aOB(19, _omitFieldNames ? '' : 'hasDraft')
    ..aOB(20, _omitFieldNames ? '' : 'pinned')
    ..aOB(21, _omitFieldNames ? '' : 'starred')
    ..aOB(22, _omitFieldNames ? '' : 'archived')
    ..aE<SessionKind>(23, _omitFieldNames ? '' : 'kind',
        enumValues: SessionKind.values)
    ..aE<SessionOrigin>(24, _omitFieldNames ? '' : 'origin',
        enumValues: SessionOrigin.values)
    ..aOS(25, _omitFieldNames ? '' : 'parentSessionId')
    ..aI(26, _omitFieldNames ? '' : 'branchCount')
    ..aE<DirectorySection>(27, _omitFieldNames ? '' : 'section',
        enumValues: DirectorySection.values)
    ..aOB(28, _omitFieldNames ? '' : 'visibleInMain')
    ..aOS(29, _omitFieldNames ? '' : 'sortKey')
    ..aInt64(30, _omitFieldNames ? '' : 'createdAtMs')
    ..aInt64(31, _omitFieldNames ? '' : 'updatedAtMs')
    ..aI(32, _omitFieldNames ? '' : 'pendingInputCount')
    ..aOS(33, _omitFieldNames ? '' : 'phaseReason')
    ..aI(34, _omitFieldNames ? '' : 'actionMask',
        fieldType: $pb.PbFieldType.OU3)
    ..aOS(35, _omitFieldNames ? '' : 'actionBlockReason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionRow clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionRow copyWith(void Function(SessionRow) updates) =>
      super.copyWith((message) => updates(message as SessionRow)) as SessionRow;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SessionRow() / SessionRow.new instead')
  static SessionRow create() => SessionRow._();
  static $pb.GeneratedMessage $_createMessage() => SessionRow._();
  @$core.override
  SessionRow createEmptyInstance() => SessionRow._();
  @$core.pragma('dart2js:noInline')
  static SessionRow getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SessionRow>(SessionRow.$_createMessage);
  static SessionRow? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get workspaceId => $_getSZ(1);
  @$pb.TagNumber(2)
  set workspaceId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasWorkspaceId() => $_has(1);
  @$pb.TagNumber(2)
  void clearWorkspaceId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get workspaceName => $_getSZ(2);
  @$pb.TagNumber(3)
  set workspaceName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasWorkspaceName() => $_has(2);
  @$pb.TagNumber(3)
  void clearWorkspaceName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get agentId => $_getSZ(3);
  @$pb.TagNumber(4)
  set agentId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAgentId() => $_has(3);
  @$pb.TagNumber(4)
  void clearAgentId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get accountId => $_getSZ(4);
  @$pb.TagNumber(5)
  set accountId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAccountId() => $_has(4);
  @$pb.TagNumber(5)
  void clearAccountId() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get accountLabel => $_getSZ(5);
  @$pb.TagNumber(6)
  set accountLabel($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasAccountLabel() => $_has(5);
  @$pb.TagNumber(6)
  void clearAccountLabel() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get title => $_getSZ(6);
  @$pb.TagNumber(7)
  set title($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasTitle() => $_has(6);
  @$pb.TagNumber(7)
  void clearTitle() => $_clearField(7);

  @$pb.TagNumber(8)
  SessionPhase get phase => $_getN(7);
  @$pb.TagNumber(8)
  set phase(SessionPhase value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasPhase() => $_has(7);
  @$pb.TagNumber(8)
  void clearPhase() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get phaseLabel => $_getSZ(8);
  @$pb.TagNumber(9)
  set phaseLabel($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasPhaseLabel() => $_has(8);
  @$pb.TagNumber(9)
  void clearPhaseLabel() => $_clearField(9);

  @$pb.TagNumber(10)
  $fixnum.Int64 get phaseSinceMs => $_getI64(9);
  @$pb.TagNumber(10)
  set phaseSinceMs($fixnum.Int64 value) => $_setInt64(9, value);
  @$pb.TagNumber(10)
  $core.bool hasPhaseSinceMs() => $_has(9);
  @$pb.TagNumber(10)
  void clearPhaseSinceMs() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.int get attentionFlags => $_getIZ(10);
  @$pb.TagNumber(11)
  set attentionFlags($core.int value) => $_setUnsignedInt32(10, value);
  @$pb.TagNumber(11)
  $core.bool hasAttentionFlags() => $_has(10);
  @$pb.TagNumber(11)
  void clearAttentionFlags() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.String get attentionSummary => $_getSZ(11);
  @$pb.TagNumber(12)
  set attentionSummary($core.String value) => $_setString(11, value);
  @$pb.TagNumber(12)
  $core.bool hasAttentionSummary() => $_has(11);
  @$pb.TagNumber(12)
  void clearAttentionSummary() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.int get pendingApprovalCount => $_getIZ(12);
  @$pb.TagNumber(13)
  set pendingApprovalCount($core.int value) => $_setSignedInt32(12, value);
  @$pb.TagNumber(13)
  $core.bool hasPendingApprovalCount() => $_has(12);
  @$pb.TagNumber(13)
  void clearPendingApprovalCount() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.int get queueCount => $_getIZ(13);
  @$pb.TagNumber(14)
  set queueCount($core.int value) => $_setSignedInt32(13, value);
  @$pb.TagNumber(14)
  $core.bool hasQueueCount() => $_has(13);
  @$pb.TagNumber(14)
  void clearQueueCount() => $_clearField(14);

  @$pb.TagNumber(15)
  $core.bool get queuePaused => $_getBF(14);
  @$pb.TagNumber(15)
  set queuePaused($core.bool value) => $_setBool(14, value);
  @$pb.TagNumber(15)
  $core.bool hasQueuePaused() => $_has(14);
  @$pb.TagNumber(15)
  void clearQueuePaused() => $_clearField(15);

  @$pb.TagNumber(16)
  $core.int get activeChildren => $_getIZ(15);
  @$pb.TagNumber(16)
  set activeChildren($core.int value) => $_setSignedInt32(15, value);
  @$pb.TagNumber(16)
  $core.bool hasActiveChildren() => $_has(15);
  @$pb.TagNumber(16)
  void clearActiveChildren() => $_clearField(16);

  @$pb.TagNumber(17)
  $core.int get activeRuns => $_getIZ(16);
  @$pb.TagNumber(17)
  set activeRuns($core.int value) => $_setSignedInt32(16, value);
  @$pb.TagNumber(17)
  $core.bool hasActiveRuns() => $_has(16);
  @$pb.TagNumber(17)
  void clearActiveRuns() => $_clearField(17);

  @$pb.TagNumber(18)
  $core.String get activeModelLabel => $_getSZ(17);
  @$pb.TagNumber(18)
  set activeModelLabel($core.String value) => $_setString(17, value);
  @$pb.TagNumber(18)
  $core.bool hasActiveModelLabel() => $_has(17);
  @$pb.TagNumber(18)
  void clearActiveModelLabel() => $_clearField(18);

  @$pb.TagNumber(19)
  $core.bool get hasDraft => $_getBF(18);
  @$pb.TagNumber(19)
  set hasDraft($core.bool value) => $_setBool(18, value);
  @$pb.TagNumber(19)
  $core.bool hasHasDraft() => $_has(18);
  @$pb.TagNumber(19)
  void clearHasDraft() => $_clearField(19);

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
  SessionKind get kind => $_getN(22);
  @$pb.TagNumber(23)
  set kind(SessionKind value) => $_setField(23, value);
  @$pb.TagNumber(23)
  $core.bool hasKind() => $_has(22);
  @$pb.TagNumber(23)
  void clearKind() => $_clearField(23);

  @$pb.TagNumber(24)
  SessionOrigin get origin => $_getN(23);
  @$pb.TagNumber(24)
  set origin(SessionOrigin value) => $_setField(24, value);
  @$pb.TagNumber(24)
  $core.bool hasOrigin() => $_has(23);
  @$pb.TagNumber(24)
  void clearOrigin() => $_clearField(24);

  @$pb.TagNumber(25)
  $core.String get parentSessionId => $_getSZ(24);
  @$pb.TagNumber(25)
  set parentSessionId($core.String value) => $_setString(24, value);
  @$pb.TagNumber(25)
  $core.bool hasParentSessionId() => $_has(24);
  @$pb.TagNumber(25)
  void clearParentSessionId() => $_clearField(25);

  @$pb.TagNumber(26)
  $core.int get branchCount => $_getIZ(25);
  @$pb.TagNumber(26)
  set branchCount($core.int value) => $_setSignedInt32(25, value);
  @$pb.TagNumber(26)
  $core.bool hasBranchCount() => $_has(25);
  @$pb.TagNumber(26)
  void clearBranchCount() => $_clearField(26);

  @$pb.TagNumber(27)
  DirectorySection get section => $_getN(26);
  @$pb.TagNumber(27)
  set section(DirectorySection value) => $_setField(27, value);
  @$pb.TagNumber(27)
  $core.bool hasSection() => $_has(26);
  @$pb.TagNumber(27)
  void clearSection() => $_clearField(27);

  @$pb.TagNumber(28)
  $core.bool get visibleInMain => $_getBF(27);
  @$pb.TagNumber(28)
  set visibleInMain($core.bool value) => $_setBool(27, value);
  @$pb.TagNumber(28)
  $core.bool hasVisibleInMain() => $_has(27);
  @$pb.TagNumber(28)
  void clearVisibleInMain() => $_clearField(28);

  @$pb.TagNumber(29)
  $core.String get sortKey => $_getSZ(28);
  @$pb.TagNumber(29)
  set sortKey($core.String value) => $_setString(28, value);
  @$pb.TagNumber(29)
  $core.bool hasSortKey() => $_has(28);
  @$pb.TagNumber(29)
  void clearSortKey() => $_clearField(29);

  @$pb.TagNumber(30)
  $fixnum.Int64 get createdAtMs => $_getI64(29);
  @$pb.TagNumber(30)
  set createdAtMs($fixnum.Int64 value) => $_setInt64(29, value);
  @$pb.TagNumber(30)
  $core.bool hasCreatedAtMs() => $_has(29);
  @$pb.TagNumber(30)
  void clearCreatedAtMs() => $_clearField(30);

  /// Updated ONLY on turn boundaries or new user-visible Items (1s coalesced; NEVER per ItemDelta).
  @$pb.TagNumber(31)
  $fixnum.Int64 get updatedAtMs => $_getI64(30);
  @$pb.TagNumber(31)
  set updatedAtMs($fixnum.Int64 value) => $_setInt64(30, value);
  @$pb.TagNumber(31)
  $core.bool hasUpdatedAtMs() => $_has(30);
  @$pb.TagNumber(31)
  void clearUpdatedAtMs() => $_clearField(31);

  @$pb.TagNumber(32)
  $core.int get pendingInputCount => $_getIZ(31);
  @$pb.TagNumber(32)
  set pendingInputCount($core.int value) => $_setSignedInt32(31, value);
  @$pb.TagNumber(32)
  $core.bool hasPendingInputCount() => $_has(31);
  @$pb.TagNumber(32)
  void clearPendingInputCount() => $_clearField(32);

  /// Static human-readable provenance of current phase (no ticking seconds; e.g. "正在回复", "子代理 architect 工作中").
  @$pb.TagNumber(33)
  $core.String get phaseReason => $_getSZ(32);
  @$pb.TagNumber(33)
  set phaseReason($core.String value) => $_setString(32, value);
  @$pb.TagNumber(33)
  $core.bool hasPhaseReason() => $_has(32);
  @$pb.TagNumber(33)
  void clearPhaseReason() => $_clearField(33);

  /// Bitmask of SessionActionFlag values currently permitted on this session.
  @$pb.TagNumber(34)
  $core.int get actionMask => $_getIZ(33);
  @$pb.TagNumber(34)
  set actionMask($core.int value) => $_setUnsignedInt32(33, value);
  @$pb.TagNumber(34)
  $core.bool hasActionMask() => $_has(33);
  @$pb.TagNumber(34)
  void clearActionMask() => $_clearField(34);

  /// Human-readable reason explaining why immediate dispatch/flush is currently unavailable.
  @$pb.TagNumber(35)
  $core.String get actionBlockReason => $_getSZ(34);
  @$pb.TagNumber(35)
  set actionBlockReason($core.String value) => $_setString(34, value);
  @$pb.TagNumber(35)
  $core.bool hasActionBlockReason() => $_has(34);
  @$pb.TagNumber(35)
  void clearActionBlockReason() => $_clearField(35);
}

/// SessionDetail carries the complete per-session control/runtime state delivered on AttachSession,
/// SessionSnapshot, and incremental SessionDetailPatch frames.
class SessionDetail extends $pb.GeneratedMessage {
  factory SessionDetail({
    SessionRow? row,
    $core.String? nativeId,
    Capabilities? capabilities,
    $core.String? readonlyHint,
    $0.SessionConfig? config,
    PendingAccountSwitch? pendingAccountSwitch,
    $core.Iterable<RunInfo>? runs,
    HistoryWindow? history,
    CollaborationSummary? collaboration,
    UsageMetrics? usage,
    $0.ContextUsageSnapshot? contextUsage,
    $core.Iterable<$core.String>? tags,
    $1.AccountSwitchSuggestion? accountSwitchSuggestion,
    $fixnum.Int64? headSeq,
    $core.Iterable<PendingInput>? pendingInputs,
  }) {
    final result = SessionDetail._();
    if (row != null) result.row = row;
    if (nativeId != null) result.nativeId = nativeId;
    if (capabilities != null) result.capabilities = capabilities;
    if (readonlyHint != null) result.readonlyHint = readonlyHint;
    if (config != null) result.config = config;
    if (pendingAccountSwitch != null)
      result.pendingAccountSwitch = pendingAccountSwitch;
    if (runs != null) result.runs.addAll(runs);
    if (history != null) result.history = history;
    if (collaboration != null) result.collaboration = collaboration;
    if (usage != null) result.usage = usage;
    if (contextUsage != null) result.contextUsage = contextUsage;
    if (tags != null) result.tags.addAll(tags);
    if (accountSwitchSuggestion != null)
      result.accountSwitchSuggestion = accountSwitchSuggestion;
    if (headSeq != null) result.headSeq = headSeq;
    if (pendingInputs != null) result.pendingInputs.addAll(pendingInputs);
    return result;
  }

  SessionDetail._();

  factory SessionDetail.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionDetail()..mergeFromBuffer(data, registry);
  factory SessionDetail.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionDetail()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SessionDetail',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SessionDetail.$_createMessage)
    ..aOM<SessionRow>(1, _omitFieldNames ? '' : 'row',
        subBuilder: SessionRow.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'nativeId')
    ..aOM<Capabilities>(3, _omitFieldNames ? '' : 'capabilities',
        subBuilder: Capabilities.$_createMessage)
    ..aOS(4, _omitFieldNames ? '' : 'readonlyHint')
    ..aOM<$0.SessionConfig>(5, _omitFieldNames ? '' : 'config',
        subBuilder: $0.SessionConfig.$_createMessage)
    ..aOM<PendingAccountSwitch>(
        6, _omitFieldNames ? '' : 'pendingAccountSwitch',
        subBuilder: PendingAccountSwitch.$_createMessage)
    ..pPM<RunInfo>(7, _omitFieldNames ? '' : 'runs',
        subBuilder: RunInfo.$_createMessage)
    ..aOM<HistoryWindow>(8, _omitFieldNames ? '' : 'history',
        subBuilder: HistoryWindow.$_createMessage)
    ..aOM<CollaborationSummary>(9, _omitFieldNames ? '' : 'collaboration',
        subBuilder: CollaborationSummary.$_createMessage)
    ..aOM<UsageMetrics>(10, _omitFieldNames ? '' : 'usage',
        subBuilder: UsageMetrics.$_createMessage)
    ..aOM<$0.ContextUsageSnapshot>(11, _omitFieldNames ? '' : 'contextUsage',
        subBuilder: $0.ContextUsageSnapshot.$_createMessage)
    ..pPS(12, _omitFieldNames ? '' : 'tags')
    ..aOM<$1.AccountSwitchSuggestion>(
        13, _omitFieldNames ? '' : 'accountSwitchSuggestion',
        subBuilder: $1.AccountSwitchSuggestion.$_createMessage)
    ..a<$fixnum.Int64>(
        14, _omitFieldNames ? '' : 'headSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..pPM<PendingInput>(15, _omitFieldNames ? '' : 'pendingInputs',
        subBuilder: PendingInput.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionDetail clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionDetail copyWith(void Function(SessionDetail) updates) =>
      super.copyWith((message) => updates(message as SessionDetail))
          as SessionDetail;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SessionDetail() / SessionDetail.new instead')
  static SessionDetail create() => SessionDetail._();
  static $pb.GeneratedMessage $_createMessage() => SessionDetail._();
  @$core.override
  SessionDetail createEmptyInstance() => SessionDetail._();
  @$core.pragma('dart2js:noInline')
  static SessionDetail getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SessionDetail>(
          SessionDetail.$_createMessage);
  static SessionDetail? _defaultInstance;

  @$pb.TagNumber(1)
  SessionRow get row => $_getN(0);
  @$pb.TagNumber(1)
  set row(SessionRow value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasRow() => $_has(0);
  @$pb.TagNumber(1)
  void clearRow() => $_clearField(1);
  @$pb.TagNumber(1)
  SessionRow ensureRow() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get nativeId => $_getSZ(1);
  @$pb.TagNumber(2)
  set nativeId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasNativeId() => $_has(1);
  @$pb.TagNumber(2)
  void clearNativeId() => $_clearField(2);

  @$pb.TagNumber(3)
  Capabilities get capabilities => $_getN(2);
  @$pb.TagNumber(3)
  set capabilities(Capabilities value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasCapabilities() => $_has(2);
  @$pb.TagNumber(3)
  void clearCapabilities() => $_clearField(3);
  @$pb.TagNumber(3)
  Capabilities ensureCapabilities() => $_ensure(2);

  @$pb.TagNumber(4)
  $core.String get readonlyHint => $_getSZ(3);
  @$pb.TagNumber(4)
  set readonlyHint($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasReadonlyHint() => $_has(3);
  @$pb.TagNumber(4)
  void clearReadonlyHint() => $_clearField(4);

  @$pb.TagNumber(5)
  $0.SessionConfig get config => $_getN(4);
  @$pb.TagNumber(5)
  set config($0.SessionConfig value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasConfig() => $_has(4);
  @$pb.TagNumber(5)
  void clearConfig() => $_clearField(5);
  @$pb.TagNumber(5)
  $0.SessionConfig ensureConfig() => $_ensure(4);

  @$pb.TagNumber(6)
  PendingAccountSwitch get pendingAccountSwitch => $_getN(5);
  @$pb.TagNumber(6)
  set pendingAccountSwitch(PendingAccountSwitch value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasPendingAccountSwitch() => $_has(5);
  @$pb.TagNumber(6)
  void clearPendingAccountSwitch() => $_clearField(6);
  @$pb.TagNumber(6)
  PendingAccountSwitch ensurePendingAccountSwitch() => $_ensure(5);

  @$pb.TagNumber(7)
  $pb.PbList<RunInfo> get runs => $_getList(6);

  @$pb.TagNumber(8)
  HistoryWindow get history => $_getN(7);
  @$pb.TagNumber(8)
  set history(HistoryWindow value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasHistory() => $_has(7);
  @$pb.TagNumber(8)
  void clearHistory() => $_clearField(8);
  @$pb.TagNumber(8)
  HistoryWindow ensureHistory() => $_ensure(7);

  @$pb.TagNumber(9)
  CollaborationSummary get collaboration => $_getN(8);
  @$pb.TagNumber(9)
  set collaboration(CollaborationSummary value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasCollaboration() => $_has(8);
  @$pb.TagNumber(9)
  void clearCollaboration() => $_clearField(9);
  @$pb.TagNumber(9)
  CollaborationSummary ensureCollaboration() => $_ensure(8);

  @$pb.TagNumber(10)
  UsageMetrics get usage => $_getN(9);
  @$pb.TagNumber(10)
  set usage(UsageMetrics value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasUsage() => $_has(9);
  @$pb.TagNumber(10)
  void clearUsage() => $_clearField(10);
  @$pb.TagNumber(10)
  UsageMetrics ensureUsage() => $_ensure(9);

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
  $pb.PbList<$core.String> get tags => $_getList(11);

  @$pb.TagNumber(13)
  $1.AccountSwitchSuggestion get accountSwitchSuggestion => $_getN(12);
  @$pb.TagNumber(13)
  set accountSwitchSuggestion($1.AccountSwitchSuggestion value) =>
      $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasAccountSwitchSuggestion() => $_has(12);
  @$pb.TagNumber(13)
  void clearAccountSwitchSuggestion() => $_clearField(13);
  @$pb.TagNumber(13)
  $1.AccountSwitchSuggestion ensureAccountSwitchSuggestion() => $_ensure(12);

  @$pb.TagNumber(14)
  $fixnum.Int64 get headSeq => $_getI64(13);
  @$pb.TagNumber(14)
  set headSeq($fixnum.Int64 value) => $_setInt64(13, value);
  @$pb.TagNumber(14)
  $core.bool hasHeadSeq() => $_has(13);
  @$pb.TagNumber(14)
  void clearHeadSeq() => $_clearField(14);

  @$pb.TagNumber(15)
  $pb.PbList<PendingInput> get pendingInputs => $_getList(14);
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
    SessionPhase? lastRunPhase,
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
    if (lastRunPhase != null) result.lastRunPhase = lastRunPhase;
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
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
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
    ..aE<SessionPhase>(14, _omitFieldNames ? '' : 'lastRunPhase',
        enumValues: SessionPhase.values)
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
  SessionPhase get lastRunPhase => $_getN(13);
  @$pb.TagNumber(14)
  set lastRunPhase(SessionPhase value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasLastRunPhase() => $_has(13);
  @$pb.TagNumber(14)
  void clearLastRunPhase() => $_clearField(14);

  @$pb.TagNumber(15)
  $fixnum.Int64 get lastRunAtMs => $_getI64(14);
  @$pb.TagNumber(15)
  set lastRunAtMs($fixnum.Int64 value) => $_setInt64(14, value);
  @$pb.TagNumber(15)
  $core.bool hasLastRunAtMs() => $_has(14);
  @$pb.TagNumber(15)
  void clearLastRunAtMs() => $_clearField(15);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
