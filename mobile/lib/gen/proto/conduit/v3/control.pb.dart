// This is a generated file - do not edit.
//
// Generated from conduit/v3/control.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;

import 'approval.pbenum.dart' as $0;
import 'control.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'control.pbenum.dart';

/// ModelSelection identifies a concrete model and optional reasoning intensity tier.
class ModelSelection extends $pb.GeneratedMessage {
  factory ModelSelection({
    $core.String? modelId,
    $core.String? reasoningEffort,
    $core.String? displayLabel,
  }) {
    final result = ModelSelection._();
    if (modelId != null) result.modelId = modelId;
    if (reasoningEffort != null) result.reasoningEffort = reasoningEffort;
    if (displayLabel != null) result.displayLabel = displayLabel;
    return result;
  }

  ModelSelection._();

  factory ModelSelection.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ModelSelection()..mergeFromBuffer(data, registry);
  factory ModelSelection.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ModelSelection()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ModelSelection',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ModelSelection.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'modelId')
    ..aOS(2, _omitFieldNames ? '' : 'reasoningEffort')
    ..aOS(3, _omitFieldNames ? '' : 'displayLabel')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ModelSelection clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ModelSelection copyWith(void Function(ModelSelection) updates) =>
      super.copyWith((message) => updates(message as ModelSelection))
          as ModelSelection;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ModelSelection() / ModelSelection.new instead')
  static ModelSelection create() => ModelSelection._();
  static $pb.GeneratedMessage $_createMessage() => ModelSelection._();
  @$core.override
  ModelSelection createEmptyInstance() => ModelSelection._();
  @$core.pragma('dart2js:noInline')
  static ModelSelection getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ModelSelection>(
          ModelSelection.$_createMessage);
  static ModelSelection? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get modelId => $_getSZ(0);
  @$pb.TagNumber(1)
  set modelId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasModelId() => $_has(0);
  @$pb.TagNumber(1)
  void clearModelId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get reasoningEffort => $_getSZ(1);
  @$pb.TagNumber(2)
  set reasoningEffort($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasReasoningEffort() => $_has(1);
  @$pb.TagNumber(2)
  void clearReasoningEffort() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get displayLabel => $_getSZ(2);
  @$pb.TagNumber(3)
  set displayLabel($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDisplayLabel() => $_has(2);
  @$pb.TagNumber(3)
  void clearDisplayLabel() => $_clearField(3);
}

/// ReasoningEffortOption describes one selectable reasoning intensity tier for a model.
class ReasoningEffortOption extends $pb.GeneratedMessage {
  factory ReasoningEffortOption({
    $core.String? id,
    $core.String? label,
    $core.String? description,
  }) {
    final result = ReasoningEffortOption._();
    if (id != null) result.id = id;
    if (label != null) result.label = label;
    if (description != null) result.description = description;
    return result;
  }

  ReasoningEffortOption._();

  factory ReasoningEffortOption.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ReasoningEffortOption()..mergeFromBuffer(data, registry);
  factory ReasoningEffortOption.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ReasoningEffortOption()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ReasoningEffortOption',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ReasoningEffortOption.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'id')
    ..aOS(2, _omitFieldNames ? '' : 'label')
    ..aOS(3, _omitFieldNames ? '' : 'description')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReasoningEffortOption clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReasoningEffortOption copyWith(
          void Function(ReasoningEffortOption) updates) =>
      super.copyWith((message) => updates(message as ReasoningEffortOption))
          as ReasoningEffortOption;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ReasoningEffortOption() / ReasoningEffortOption.new instead')
  static ReasoningEffortOption create() => ReasoningEffortOption._();
  static $pb.GeneratedMessage $_createMessage() => ReasoningEffortOption._();
  @$core.override
  ReasoningEffortOption createEmptyInstance() => ReasoningEffortOption._();
  @$core.pragma('dart2js:noInline')
  static ReasoningEffortOption getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ReasoningEffortOption>(
          ReasoningEffortOption.$_createMessage);
  static ReasoningEffortOption? _defaultInstance;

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

/// ModelDescriptor advertises a model offered by a driver along with supported reasoning tiers.
class ModelDescriptor extends $pb.GeneratedMessage {
  factory ModelDescriptor({
    $core.String? modelId,
    $core.String? displayName,
    $core.String? description,
    $core.Iterable<ReasoningEffortOption>? reasoningEfforts,
    $core.bool? isDefault,
    $core.bool? available,
    $core.String? defaultReasoningEffort,
  }) {
    final result = ModelDescriptor._();
    if (modelId != null) result.modelId = modelId;
    if (displayName != null) result.displayName = displayName;
    if (description != null) result.description = description;
    if (reasoningEfforts != null)
      result.reasoningEfforts.addAll(reasoningEfforts);
    if (isDefault != null) result.isDefault = isDefault;
    if (available != null) result.available = available;
    if (defaultReasoningEffort != null)
      result.defaultReasoningEffort = defaultReasoningEffort;
    return result;
  }

  ModelDescriptor._();

  factory ModelDescriptor.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ModelDescriptor()..mergeFromBuffer(data, registry);
  factory ModelDescriptor.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ModelDescriptor()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ModelDescriptor',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ModelDescriptor.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'modelId')
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOS(3, _omitFieldNames ? '' : 'description')
    ..pPM<ReasoningEffortOption>(4, _omitFieldNames ? '' : 'reasoningEfforts',
        subBuilder: ReasoningEffortOption.$_createMessage)
    ..aOB(5, _omitFieldNames ? '' : 'isDefault')
    ..aOB(6, _omitFieldNames ? '' : 'available')
    ..aOS(7, _omitFieldNames ? '' : 'defaultReasoningEffort')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ModelDescriptor clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ModelDescriptor copyWith(void Function(ModelDescriptor) updates) =>
      super.copyWith((message) => updates(message as ModelDescriptor))
          as ModelDescriptor;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ModelDescriptor() / ModelDescriptor.new instead')
  static ModelDescriptor create() => ModelDescriptor._();
  static $pb.GeneratedMessage $_createMessage() => ModelDescriptor._();
  @$core.override
  ModelDescriptor createEmptyInstance() => ModelDescriptor._();
  @$core.pragma('dart2js:noInline')
  static ModelDescriptor getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ModelDescriptor>(
          ModelDescriptor.$_createMessage);
  static ModelDescriptor? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get modelId => $_getSZ(0);
  @$pb.TagNumber(1)
  set modelId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasModelId() => $_has(0);
  @$pb.TagNumber(1)
  void clearModelId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get description => $_getSZ(2);
  @$pb.TagNumber(3)
  set description($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDescription() => $_has(2);
  @$pb.TagNumber(3)
  void clearDescription() => $_clearField(3);

  @$pb.TagNumber(4)
  $pb.PbList<ReasoningEffortOption> get reasoningEfforts => $_getList(3);

  @$pb.TagNumber(5)
  $core.bool get isDefault => $_getBF(4);
  @$pb.TagNumber(5)
  set isDefault($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasIsDefault() => $_has(4);
  @$pb.TagNumber(5)
  void clearIsDefault() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get available => $_getBF(5);
  @$pb.TagNumber(6)
  set available($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasAvailable() => $_has(5);
  @$pb.TagNumber(6)
  void clearAvailable() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get defaultReasoningEffort => $_getSZ(6);
  @$pb.TagNumber(7)
  set defaultReasoningEffort($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasDefaultReasoningEffort() => $_has(6);
  @$pb.TagNumber(7)
  void clearDefaultReasoningEffort() => $_clearField(7);
}

/// SlashCommand describes an invokable /command exposed by a driver, skill, plugin, or gateway.
/// By convention, name omits the leading slash (e.g. "plan", "compact", "btw").
class SlashCommand extends $pb.GeneratedMessage {
  factory SlashCommand({
    $core.String? name,
    $core.String? description,
    $core.String? usageHint,
    SlashCommandExecutionMode? executionMode,
    SlashCommandBehavior? behavior,
    SlashCommandSource? source,
    $core.bool? requiresConfirmation,
    $core.bool? available,
  }) {
    final result = SlashCommand._();
    if (name != null) result.name = name;
    if (description != null) result.description = description;
    if (usageHint != null) result.usageHint = usageHint;
    if (executionMode != null) result.executionMode = executionMode;
    if (behavior != null) result.behavior = behavior;
    if (source != null) result.source = source;
    if (requiresConfirmation != null)
      result.requiresConfirmation = requiresConfirmation;
    if (available != null) result.available = available;
    return result;
  }

  SlashCommand._();

  factory SlashCommand.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SlashCommand()..mergeFromBuffer(data, registry);
  factory SlashCommand.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SlashCommand()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SlashCommand',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SlashCommand.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'name')
    ..aOS(2, _omitFieldNames ? '' : 'description')
    ..aOS(3, _omitFieldNames ? '' : 'usageHint')
    ..aE<SlashCommandExecutionMode>(4, _omitFieldNames ? '' : 'executionMode',
        enumValues: SlashCommandExecutionMode.values)
    ..aE<SlashCommandBehavior>(5, _omitFieldNames ? '' : 'behavior',
        enumValues: SlashCommandBehavior.values)
    ..aE<SlashCommandSource>(6, _omitFieldNames ? '' : 'source',
        enumValues: SlashCommandSource.values)
    ..aOB(7, _omitFieldNames ? '' : 'requiresConfirmation')
    ..aOB(8, _omitFieldNames ? '' : 'available')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SlashCommand clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SlashCommand copyWith(void Function(SlashCommand) updates) =>
      super.copyWith((message) => updates(message as SlashCommand))
          as SlashCommand;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SlashCommand() / SlashCommand.new instead')
  static SlashCommand create() => SlashCommand._();
  static $pb.GeneratedMessage $_createMessage() => SlashCommand._();
  @$core.override
  SlashCommand createEmptyInstance() => SlashCommand._();
  @$core.pragma('dart2js:noInline')
  static SlashCommand getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SlashCommand>(
          SlashCommand.$_createMessage);
  static SlashCommand? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get name => $_getSZ(0);
  @$pb.TagNumber(1)
  set name($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasName() => $_has(0);
  @$pb.TagNumber(1)
  void clearName() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get description => $_getSZ(1);
  @$pb.TagNumber(2)
  set description($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDescription() => $_has(1);
  @$pb.TagNumber(2)
  void clearDescription() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get usageHint => $_getSZ(2);
  @$pb.TagNumber(3)
  set usageHint($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasUsageHint() => $_has(2);
  @$pb.TagNumber(3)
  void clearUsageHint() => $_clearField(3);

  @$pb.TagNumber(4)
  SlashCommandExecutionMode get executionMode => $_getN(3);
  @$pb.TagNumber(4)
  set executionMode(SlashCommandExecutionMode value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasExecutionMode() => $_has(3);
  @$pb.TagNumber(4)
  void clearExecutionMode() => $_clearField(4);

  @$pb.TagNumber(5)
  SlashCommandBehavior get behavior => $_getN(4);
  @$pb.TagNumber(5)
  set behavior(SlashCommandBehavior value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasBehavior() => $_has(4);
  @$pb.TagNumber(5)
  void clearBehavior() => $_clearField(5);

  @$pb.TagNumber(6)
  SlashCommandSource get source => $_getN(5);
  @$pb.TagNumber(6)
  set source(SlashCommandSource value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasSource() => $_has(5);
  @$pb.TagNumber(6)
  void clearSource() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.bool get requiresConfirmation => $_getBF(6);
  @$pb.TagNumber(7)
  set requiresConfirmation($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasRequiresConfirmation() => $_has(6);
  @$pb.TagNumber(7)
  void clearRequiresConfirmation() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.bool get available => $_getBF(7);
  @$pb.TagNumber(8)
  set available($core.bool value) => $_setBool(7, value);
  @$pb.TagNumber(8)
  $core.bool hasAvailable() => $_has(7);
  @$pb.TagNumber(8)
  void clearAvailable() => $_clearField(8);
}

/// SettingOption describes one discrete choice for a schema-driven SettingDescriptor.
class SettingOption extends $pb.GeneratedMessage {
  factory SettingOption({
    $core.String? value,
    $core.String? label,
    $core.String? description,
    $0.RiskLevel? riskLevel,
    $core.bool? requiresConfirmation,
    SettingIcon? icon,
  }) {
    final result = SettingOption._();
    if (value != null) result.value = value;
    if (label != null) result.label = label;
    if (description != null) result.description = description;
    if (riskLevel != null) result.riskLevel = riskLevel;
    if (requiresConfirmation != null)
      result.requiresConfirmation = requiresConfirmation;
    if (icon != null) result.icon = icon;
    return result;
  }

  SettingOption._();

  factory SettingOption.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SettingOption()..mergeFromBuffer(data, registry);
  factory SettingOption.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SettingOption()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SettingOption',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SettingOption.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'value')
    ..aOS(2, _omitFieldNames ? '' : 'label')
    ..aOS(3, _omitFieldNames ? '' : 'description')
    ..aE<$0.RiskLevel>(4, _omitFieldNames ? '' : 'riskLevel',
        enumValues: $0.RiskLevel.values)
    ..aOB(5, _omitFieldNames ? '' : 'requiresConfirmation')
    ..aE<SettingIcon>(6, _omitFieldNames ? '' : 'icon',
        enumValues: SettingIcon.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SettingOption clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SettingOption copyWith(void Function(SettingOption) updates) =>
      super.copyWith((message) => updates(message as SettingOption))
          as SettingOption;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SettingOption() / SettingOption.new instead')
  static SettingOption create() => SettingOption._();
  static $pb.GeneratedMessage $_createMessage() => SettingOption._();
  @$core.override
  SettingOption createEmptyInstance() => SettingOption._();
  @$core.pragma('dart2js:noInline')
  static SettingOption getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SettingOption>(
          SettingOption.$_createMessage);
  static SettingOption? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get value => $_getSZ(0);
  @$pb.TagNumber(1)
  set value($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasValue() => $_has(0);
  @$pb.TagNumber(1)
  void clearValue() => $_clearField(1);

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

  @$pb.TagNumber(4)
  $0.RiskLevel get riskLevel => $_getN(3);
  @$pb.TagNumber(4)
  set riskLevel($0.RiskLevel value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasRiskLevel() => $_has(3);
  @$pb.TagNumber(4)
  void clearRiskLevel() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get requiresConfirmation => $_getBF(4);
  @$pb.TagNumber(5)
  set requiresConfirmation($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasRequiresConfirmation() => $_has(4);
  @$pb.TagNumber(5)
  void clearRequiresConfirmation() => $_clearField(5);

  @$pb.TagNumber(6)
  SettingIcon get icon => $_getN(5);
  @$pb.TagNumber(6)
  set icon(SettingIcon value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasIcon() => $_has(5);
  @$pb.TagNumber(6)
  void clearIcon() => $_clearField(6);
}

/// SettingDescriptor defines one driver-declared control setting (e.g. permission policy,
/// sandbox boundary, execution mode) rendered purely from schema on clients.
class SettingDescriptor extends $pb.GeneratedMessage {
  factory SettingDescriptor({
    $core.String? key,
    $core.String? label,
    $core.String? description,
    SettingCategory? category,
    ControlScope? scope,
    $core.String? readOnlyReason,
    $core.Iterable<SettingOption>? options,
    $core.String? defaultValue,
    SettingIcon? icon,
  }) {
    final result = SettingDescriptor._();
    if (key != null) result.key = key;
    if (label != null) result.label = label;
    if (description != null) result.description = description;
    if (category != null) result.category = category;
    if (scope != null) result.scope = scope;
    if (readOnlyReason != null) result.readOnlyReason = readOnlyReason;
    if (options != null) result.options.addAll(options);
    if (defaultValue != null) result.defaultValue = defaultValue;
    if (icon != null) result.icon = icon;
    return result;
  }

  SettingDescriptor._();

  factory SettingDescriptor.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SettingDescriptor()..mergeFromBuffer(data, registry);
  factory SettingDescriptor.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SettingDescriptor()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SettingDescriptor',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SettingDescriptor.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'key')
    ..aOS(2, _omitFieldNames ? '' : 'label')
    ..aOS(3, _omitFieldNames ? '' : 'description')
    ..aE<SettingCategory>(4, _omitFieldNames ? '' : 'category',
        enumValues: SettingCategory.values)
    ..aE<ControlScope>(5, _omitFieldNames ? '' : 'scope',
        enumValues: ControlScope.values)
    ..aOS(6, _omitFieldNames ? '' : 'readOnlyReason')
    ..pPM<SettingOption>(7, _omitFieldNames ? '' : 'options',
        subBuilder: SettingOption.$_createMessage)
    ..aOS(8, _omitFieldNames ? '' : 'defaultValue')
    ..aE<SettingIcon>(9, _omitFieldNames ? '' : 'icon',
        enumValues: SettingIcon.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SettingDescriptor clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SettingDescriptor copyWith(void Function(SettingDescriptor) updates) =>
      super.copyWith((message) => updates(message as SettingDescriptor))
          as SettingDescriptor;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SettingDescriptor() / SettingDescriptor.new instead')
  static SettingDescriptor create() => SettingDescriptor._();
  static $pb.GeneratedMessage $_createMessage() => SettingDescriptor._();
  @$core.override
  SettingDescriptor createEmptyInstance() => SettingDescriptor._();
  @$core.pragma('dart2js:noInline')
  static SettingDescriptor getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SettingDescriptor>(
          SettingDescriptor.$_createMessage);
  static SettingDescriptor? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get key => $_getSZ(0);
  @$pb.TagNumber(1)
  set key($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasKey() => $_has(0);
  @$pb.TagNumber(1)
  void clearKey() => $_clearField(1);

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

  @$pb.TagNumber(4)
  SettingCategory get category => $_getN(3);
  @$pb.TagNumber(4)
  set category(SettingCategory value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasCategory() => $_has(3);
  @$pb.TagNumber(4)
  void clearCategory() => $_clearField(4);

  @$pb.TagNumber(5)
  ControlScope get scope => $_getN(4);
  @$pb.TagNumber(5)
  set scope(ControlScope value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasScope() => $_has(4);
  @$pb.TagNumber(5)
  void clearScope() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get readOnlyReason => $_getSZ(5);
  @$pb.TagNumber(6)
  set readOnlyReason($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasReadOnlyReason() => $_has(5);
  @$pb.TagNumber(6)
  void clearReadOnlyReason() => $_clearField(6);

  @$pb.TagNumber(7)
  $pb.PbList<SettingOption> get options => $_getList(6);

  @$pb.TagNumber(8)
  $core.String get defaultValue => $_getSZ(7);
  @$pb.TagNumber(8)
  set defaultValue($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasDefaultValue() => $_has(7);
  @$pb.TagNumber(8)
  void clearDefaultValue() => $_clearField(8);

  @$pb.TagNumber(9)
  SettingIcon get icon => $_getN(8);
  @$pb.TagNumber(9)
  set icon(SettingIcon value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasIcon() => $_has(8);
  @$pb.TagNumber(9)
  void clearIcon() => $_clearField(9);
}

/// SettingValue represents the active or requested value of a schema-driven setting.
/// On write requests, clients only need to set key and value; display_label and risk_level
/// are populated authoritatively by the gateway.
class SettingValue extends $pb.GeneratedMessage {
  factory SettingValue({
    $core.String? key,
    $core.String? value,
    $core.String? displayLabel,
    $0.RiskLevel? riskLevel,
  }) {
    final result = SettingValue._();
    if (key != null) result.key = key;
    if (value != null) result.value = value;
    if (displayLabel != null) result.displayLabel = displayLabel;
    if (riskLevel != null) result.riskLevel = riskLevel;
    return result;
  }

  SettingValue._();

  factory SettingValue.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SettingValue()..mergeFromBuffer(data, registry);
  factory SettingValue.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SettingValue()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SettingValue',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SettingValue.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'key')
    ..aOS(2, _omitFieldNames ? '' : 'value')
    ..aOS(3, _omitFieldNames ? '' : 'displayLabel')
    ..aE<$0.RiskLevel>(4, _omitFieldNames ? '' : 'riskLevel',
        enumValues: $0.RiskLevel.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SettingValue clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SettingValue copyWith(void Function(SettingValue) updates) =>
      super.copyWith((message) => updates(message as SettingValue))
          as SettingValue;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SettingValue() / SettingValue.new instead')
  static SettingValue create() => SettingValue._();
  static $pb.GeneratedMessage $_createMessage() => SettingValue._();
  @$core.override
  SettingValue createEmptyInstance() => SettingValue._();
  @$core.pragma('dart2js:noInline')
  static SettingValue getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SettingValue>(
          SettingValue.$_createMessage);
  static SettingValue? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get key => $_getSZ(0);
  @$pb.TagNumber(1)
  set key($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasKey() => $_has(0);
  @$pb.TagNumber(1)
  void clearKey() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get value => $_getSZ(1);
  @$pb.TagNumber(2)
  set value($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasValue() => $_has(1);
  @$pb.TagNumber(2)
  void clearValue() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get displayLabel => $_getSZ(2);
  @$pb.TagNumber(3)
  set displayLabel($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDisplayLabel() => $_has(2);
  @$pb.TagNumber(3)
  void clearDisplayLabel() => $_clearField(3);

  @$pb.TagNumber(4)
  $0.RiskLevel get riskLevel => $_getN(3);
  @$pb.TagNumber(4)
  set riskLevel($0.RiskLevel value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasRiskLevel() => $_has(3);
  @$pb.TagNumber(4)
  void clearRiskLevel() => $_clearField(4);
}

/// SessionConfig is the sticky per-session execution configuration owned by the gateway kernel.
/// Mutations apply at the next Turn boundary; individual QueueItems either INHERIT this config
/// at dispatch time or hold a PINNED snapshot.
class SessionConfig extends $pb.GeneratedMessage {
  factory SessionConfig({
    ModelSelection? model,
    $core.Iterable<SettingValue>? settings,
    $fixnum.Int64? configRev,
  }) {
    final result = SessionConfig._();
    if (model != null) result.model = model;
    if (settings != null) result.settings.addAll(settings);
    if (configRev != null) result.configRev = configRev;
    return result;
  }

  SessionConfig._();

  factory SessionConfig.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionConfig()..mergeFromBuffer(data, registry);
  factory SessionConfig.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionConfig()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SessionConfig',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SessionConfig.$_createMessage)
    ..aOM<ModelSelection>(1, _omitFieldNames ? '' : 'model',
        subBuilder: ModelSelection.$_createMessage)
    ..pPM<SettingValue>(2, _omitFieldNames ? '' : 'settings',
        subBuilder: SettingValue.$_createMessage)
    ..a<$fixnum.Int64>(
        3, _omitFieldNames ? '' : 'configRev', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionConfig clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionConfig copyWith(void Function(SessionConfig) updates) =>
      super.copyWith((message) => updates(message as SessionConfig))
          as SessionConfig;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SessionConfig() / SessionConfig.new instead')
  static SessionConfig create() => SessionConfig._();
  static $pb.GeneratedMessage $_createMessage() => SessionConfig._();
  @$core.override
  SessionConfig createEmptyInstance() => SessionConfig._();
  @$core.pragma('dart2js:noInline')
  static SessionConfig getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SessionConfig>(
          SessionConfig.$_createMessage);
  static SessionConfig? _defaultInstance;

  @$pb.TagNumber(1)
  ModelSelection get model => $_getN(0);
  @$pb.TagNumber(1)
  set model(ModelSelection value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasModel() => $_has(0);
  @$pb.TagNumber(1)
  void clearModel() => $_clearField(1);
  @$pb.TagNumber(1)
  ModelSelection ensureModel() => $_ensure(0);

  @$pb.TagNumber(2)
  $pb.PbList<SettingValue> get settings => $_getList(1);

  @$pb.TagNumber(3)
  $fixnum.Int64 get configRev => $_getI64(2);
  @$pb.TagNumber(3)
  set configRev($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasConfigRev() => $_has(2);
  @$pb.TagNumber(3)
  void clearConfigRev() => $_clearField(3);
}

/// ContextUsageSnapshot reports the latest-turn context window occupancy and token breakdown
/// for a session, alongside cumulative session token totals.
class ContextUsageSnapshot extends $pb.GeneratedMessage {
  factory ContextUsageSnapshot({
    $fixnum.Int64? contextWindowTokens,
    $fixnum.Int64? usedTokens,
    $fixnum.Int64? remainingTokens,
    $core.double? usedPercent,
    $core.double? remainingPercent,
    $fixnum.Int64? inputTokens,
    $fixnum.Int64? cacheReadTokens,
    $fixnum.Int64? cacheWriteTokens,
    $fixnum.Int64? outputTokens,
    $fixnum.Int64? reasoningTokens,
    $core.bool? reasoningTokensAvailable,
    $fixnum.Int64? sessionTotalInputTokens,
    $fixnum.Int64? sessionTotalCacheReadTokens,
    $fixnum.Int64? sessionTotalOutputTokens,
    $core.bool? isWindowEstimated,
    $core.String? modelId,
  }) {
    final result = ContextUsageSnapshot._();
    if (contextWindowTokens != null)
      result.contextWindowTokens = contextWindowTokens;
    if (usedTokens != null) result.usedTokens = usedTokens;
    if (remainingTokens != null) result.remainingTokens = remainingTokens;
    if (usedPercent != null) result.usedPercent = usedPercent;
    if (remainingPercent != null) result.remainingPercent = remainingPercent;
    if (inputTokens != null) result.inputTokens = inputTokens;
    if (cacheReadTokens != null) result.cacheReadTokens = cacheReadTokens;
    if (cacheWriteTokens != null) result.cacheWriteTokens = cacheWriteTokens;
    if (outputTokens != null) result.outputTokens = outputTokens;
    if (reasoningTokens != null) result.reasoningTokens = reasoningTokens;
    if (reasoningTokensAvailable != null)
      result.reasoningTokensAvailable = reasoningTokensAvailable;
    if (sessionTotalInputTokens != null)
      result.sessionTotalInputTokens = sessionTotalInputTokens;
    if (sessionTotalCacheReadTokens != null)
      result.sessionTotalCacheReadTokens = sessionTotalCacheReadTokens;
    if (sessionTotalOutputTokens != null)
      result.sessionTotalOutputTokens = sessionTotalOutputTokens;
    if (isWindowEstimated != null) result.isWindowEstimated = isWindowEstimated;
    if (modelId != null) result.modelId = modelId;
    return result;
  }

  ContextUsageSnapshot._();

  factory ContextUsageSnapshot.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ContextUsageSnapshot()..mergeFromBuffer(data, registry);
  factory ContextUsageSnapshot.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ContextUsageSnapshot()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ContextUsageSnapshot',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ContextUsageSnapshot.$_createMessage)
    ..aInt64(1, _omitFieldNames ? '' : 'contextWindowTokens')
    ..aInt64(2, _omitFieldNames ? '' : 'usedTokens')
    ..aInt64(3, _omitFieldNames ? '' : 'remainingTokens')
    ..aD(4, _omitFieldNames ? '' : 'usedPercent')
    ..aD(5, _omitFieldNames ? '' : 'remainingPercent')
    ..aInt64(6, _omitFieldNames ? '' : 'inputTokens')
    ..aInt64(7, _omitFieldNames ? '' : 'cacheReadTokens')
    ..aInt64(8, _omitFieldNames ? '' : 'cacheWriteTokens')
    ..aInt64(9, _omitFieldNames ? '' : 'outputTokens')
    ..aInt64(10, _omitFieldNames ? '' : 'reasoningTokens')
    ..aOB(11, _omitFieldNames ? '' : 'reasoningTokensAvailable')
    ..aInt64(12, _omitFieldNames ? '' : 'sessionTotalInputTokens')
    ..aInt64(13, _omitFieldNames ? '' : 'sessionTotalCacheReadTokens')
    ..aInt64(14, _omitFieldNames ? '' : 'sessionTotalOutputTokens')
    ..aOB(15, _omitFieldNames ? '' : 'isWindowEstimated')
    ..aOS(16, _omitFieldNames ? '' : 'modelId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ContextUsageSnapshot clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ContextUsageSnapshot copyWith(void Function(ContextUsageSnapshot) updates) =>
      super.copyWith((message) => updates(message as ContextUsageSnapshot))
          as ContextUsageSnapshot;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ContextUsageSnapshot() / ContextUsageSnapshot.new instead')
  static ContextUsageSnapshot create() => ContextUsageSnapshot._();
  static $pb.GeneratedMessage $_createMessage() => ContextUsageSnapshot._();
  @$core.override
  ContextUsageSnapshot createEmptyInstance() => ContextUsageSnapshot._();
  @$core.pragma('dart2js:noInline')
  static ContextUsageSnapshot getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ContextUsageSnapshot>(
          ContextUsageSnapshot.$_createMessage);
  static ContextUsageSnapshot? _defaultInstance;

  @$pb.TagNumber(1)
  $fixnum.Int64 get contextWindowTokens => $_getI64(0);
  @$pb.TagNumber(1)
  set contextWindowTokens($fixnum.Int64 value) => $_setInt64(0, value);
  @$pb.TagNumber(1)
  $core.bool hasContextWindowTokens() => $_has(0);
  @$pb.TagNumber(1)
  void clearContextWindowTokens() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get usedTokens => $_getI64(1);
  @$pb.TagNumber(2)
  set usedTokens($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasUsedTokens() => $_has(1);
  @$pb.TagNumber(2)
  void clearUsedTokens() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get remainingTokens => $_getI64(2);
  @$pb.TagNumber(3)
  set remainingTokens($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRemainingTokens() => $_has(2);
  @$pb.TagNumber(3)
  void clearRemainingTokens() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.double get usedPercent => $_getN(3);
  @$pb.TagNumber(4)
  set usedPercent($core.double value) => $_setDouble(3, value);
  @$pb.TagNumber(4)
  $core.bool hasUsedPercent() => $_has(3);
  @$pb.TagNumber(4)
  void clearUsedPercent() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.double get remainingPercent => $_getN(4);
  @$pb.TagNumber(5)
  set remainingPercent($core.double value) => $_setDouble(4, value);
  @$pb.TagNumber(5)
  $core.bool hasRemainingPercent() => $_has(4);
  @$pb.TagNumber(5)
  void clearRemainingPercent() => $_clearField(5);

  @$pb.TagNumber(6)
  $fixnum.Int64 get inputTokens => $_getI64(5);
  @$pb.TagNumber(6)
  set inputTokens($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasInputTokens() => $_has(5);
  @$pb.TagNumber(6)
  void clearInputTokens() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get cacheReadTokens => $_getI64(6);
  @$pb.TagNumber(7)
  set cacheReadTokens($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasCacheReadTokens() => $_has(6);
  @$pb.TagNumber(7)
  void clearCacheReadTokens() => $_clearField(7);

  @$pb.TagNumber(8)
  $fixnum.Int64 get cacheWriteTokens => $_getI64(7);
  @$pb.TagNumber(8)
  set cacheWriteTokens($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasCacheWriteTokens() => $_has(7);
  @$pb.TagNumber(8)
  void clearCacheWriteTokens() => $_clearField(8);

  @$pb.TagNumber(9)
  $fixnum.Int64 get outputTokens => $_getI64(8);
  @$pb.TagNumber(9)
  set outputTokens($fixnum.Int64 value) => $_setInt64(8, value);
  @$pb.TagNumber(9)
  $core.bool hasOutputTokens() => $_has(8);
  @$pb.TagNumber(9)
  void clearOutputTokens() => $_clearField(9);

  @$pb.TagNumber(10)
  $fixnum.Int64 get reasoningTokens => $_getI64(9);
  @$pb.TagNumber(10)
  set reasoningTokens($fixnum.Int64 value) => $_setInt64(9, value);
  @$pb.TagNumber(10)
  $core.bool hasReasoningTokens() => $_has(9);
  @$pb.TagNumber(10)
  void clearReasoningTokens() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.bool get reasoningTokensAvailable => $_getBF(10);
  @$pb.TagNumber(11)
  set reasoningTokensAvailable($core.bool value) => $_setBool(10, value);
  @$pb.TagNumber(11)
  $core.bool hasReasoningTokensAvailable() => $_has(10);
  @$pb.TagNumber(11)
  void clearReasoningTokensAvailable() => $_clearField(11);

  @$pb.TagNumber(12)
  $fixnum.Int64 get sessionTotalInputTokens => $_getI64(11);
  @$pb.TagNumber(12)
  set sessionTotalInputTokens($fixnum.Int64 value) => $_setInt64(11, value);
  @$pb.TagNumber(12)
  $core.bool hasSessionTotalInputTokens() => $_has(11);
  @$pb.TagNumber(12)
  void clearSessionTotalInputTokens() => $_clearField(12);

  @$pb.TagNumber(13)
  $fixnum.Int64 get sessionTotalCacheReadTokens => $_getI64(12);
  @$pb.TagNumber(13)
  set sessionTotalCacheReadTokens($fixnum.Int64 value) => $_setInt64(12, value);
  @$pb.TagNumber(13)
  $core.bool hasSessionTotalCacheReadTokens() => $_has(12);
  @$pb.TagNumber(13)
  void clearSessionTotalCacheReadTokens() => $_clearField(13);

  @$pb.TagNumber(14)
  $fixnum.Int64 get sessionTotalOutputTokens => $_getI64(13);
  @$pb.TagNumber(14)
  set sessionTotalOutputTokens($fixnum.Int64 value) => $_setInt64(13, value);
  @$pb.TagNumber(14)
  $core.bool hasSessionTotalOutputTokens() => $_has(13);
  @$pb.TagNumber(14)
  void clearSessionTotalOutputTokens() => $_clearField(14);

  @$pb.TagNumber(15)
  $core.bool get isWindowEstimated => $_getBF(14);
  @$pb.TagNumber(15)
  set isWindowEstimated($core.bool value) => $_setBool(14, value);
  @$pb.TagNumber(15)
  $core.bool hasIsWindowEstimated() => $_has(14);
  @$pb.TagNumber(15)
  void clearIsWindowEstimated() => $_clearField(15);

  @$pb.TagNumber(16)
  $core.String get modelId => $_getSZ(15);
  @$pb.TagNumber(16)
  set modelId($core.String value) => $_setString(15, value);
  @$pb.TagNumber(16)
  $core.bool hasModelId() => $_has(15);
  @$pb.TagNumber(16)
  void clearModelId() => $_clearField(16);
}

/// ModelUsageBreakdown summarizes token consumption for one model inside a QuotaWindow
/// or a cross-agent UsageStatsReport.
class ModelUsageBreakdown extends $pb.GeneratedMessage {
  factory ModelUsageBreakdown({
    $core.String? modelId,
    $core.String? displayLabel,
    $core.String? group,
    $fixnum.Int64? calls,
    $fixnum.Int64? inputTokens,
    $fixnum.Int64? cacheReadTokens,
    $fixnum.Int64? outputTokens,
    $core.double? cacheHitRate,
    $core.String? agentId,
    $core.String? accountId,
  }) {
    final result = ModelUsageBreakdown._();
    if (modelId != null) result.modelId = modelId;
    if (displayLabel != null) result.displayLabel = displayLabel;
    if (group != null) result.group = group;
    if (calls != null) result.calls = calls;
    if (inputTokens != null) result.inputTokens = inputTokens;
    if (cacheReadTokens != null) result.cacheReadTokens = cacheReadTokens;
    if (outputTokens != null) result.outputTokens = outputTokens;
    if (cacheHitRate != null) result.cacheHitRate = cacheHitRate;
    if (agentId != null) result.agentId = agentId;
    if (accountId != null) result.accountId = accountId;
    return result;
  }

  ModelUsageBreakdown._();

  factory ModelUsageBreakdown.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ModelUsageBreakdown()..mergeFromBuffer(data, registry);
  factory ModelUsageBreakdown.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ModelUsageBreakdown()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ModelUsageBreakdown',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ModelUsageBreakdown.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'modelId')
    ..aOS(2, _omitFieldNames ? '' : 'displayLabel')
    ..aOS(3, _omitFieldNames ? '' : 'group')
    ..aInt64(4, _omitFieldNames ? '' : 'calls')
    ..aInt64(5, _omitFieldNames ? '' : 'inputTokens')
    ..aInt64(6, _omitFieldNames ? '' : 'cacheReadTokens')
    ..aInt64(7, _omitFieldNames ? '' : 'outputTokens')
    ..aD(8, _omitFieldNames ? '' : 'cacheHitRate')
    ..aOS(9, _omitFieldNames ? '' : 'agentId')
    ..aOS(10, _omitFieldNames ? '' : 'accountId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ModelUsageBreakdown clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ModelUsageBreakdown copyWith(void Function(ModelUsageBreakdown) updates) =>
      super.copyWith((message) => updates(message as ModelUsageBreakdown))
          as ModelUsageBreakdown;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use ModelUsageBreakdown() / ModelUsageBreakdown.new instead')
  static ModelUsageBreakdown create() => ModelUsageBreakdown._();
  static $pb.GeneratedMessage $_createMessage() => ModelUsageBreakdown._();
  @$core.override
  ModelUsageBreakdown createEmptyInstance() => ModelUsageBreakdown._();
  @$core.pragma('dart2js:noInline')
  static ModelUsageBreakdown getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ModelUsageBreakdown>(
          ModelUsageBreakdown.$_createMessage);
  static ModelUsageBreakdown? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get modelId => $_getSZ(0);
  @$pb.TagNumber(1)
  set modelId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasModelId() => $_has(0);
  @$pb.TagNumber(1)
  void clearModelId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayLabel => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayLabel($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayLabel() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayLabel() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get group => $_getSZ(2);
  @$pb.TagNumber(3)
  set group($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasGroup() => $_has(2);
  @$pb.TagNumber(3)
  void clearGroup() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get calls => $_getI64(3);
  @$pb.TagNumber(4)
  set calls($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasCalls() => $_has(3);
  @$pb.TagNumber(4)
  void clearCalls() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get inputTokens => $_getI64(4);
  @$pb.TagNumber(5)
  set inputTokens($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasInputTokens() => $_has(4);
  @$pb.TagNumber(5)
  void clearInputTokens() => $_clearField(5);

  @$pb.TagNumber(6)
  $fixnum.Int64 get cacheReadTokens => $_getI64(5);
  @$pb.TagNumber(6)
  set cacheReadTokens($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasCacheReadTokens() => $_has(5);
  @$pb.TagNumber(6)
  void clearCacheReadTokens() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get outputTokens => $_getI64(6);
  @$pb.TagNumber(7)
  set outputTokens($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasOutputTokens() => $_has(6);
  @$pb.TagNumber(7)
  void clearOutputTokens() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.double get cacheHitRate => $_getN(7);
  @$pb.TagNumber(8)
  set cacheHitRate($core.double value) => $_setDouble(7, value);
  @$pb.TagNumber(8)
  $core.bool hasCacheHitRate() => $_has(7);
  @$pb.TagNumber(8)
  void clearCacheHitRate() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get agentId => $_getSZ(8);
  @$pb.TagNumber(9)
  set agentId($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasAgentId() => $_has(8);
  @$pb.TagNumber(9)
  void clearAgentId() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get accountId => $_getSZ(9);
  @$pb.TagNumber(10)
  set accountId($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasAccountId() => $_has(9);
  @$pb.TagNumber(10)
  void clearAccountId() => $_clearField(10);
}

/// UsageBucket aggregates token consumption for one time bucket (e.g. 2h bucket for "today"
/// or daily bucket for 7d/30d/all windows).
class UsageBucket extends $pb.GeneratedMessage {
  factory UsageBucket({
    $core.String? label,
    $fixnum.Int64? bucketStartMs,
    $fixnum.Int64? totalTokens,
    $fixnum.Int64? inputTokens,
    $fixnum.Int64? cacheReadTokens,
    $fixnum.Int64? outputTokens,
    $fixnum.Int64? calls,
  }) {
    final result = UsageBucket._();
    if (label != null) result.label = label;
    if (bucketStartMs != null) result.bucketStartMs = bucketStartMs;
    if (totalTokens != null) result.totalTokens = totalTokens;
    if (inputTokens != null) result.inputTokens = inputTokens;
    if (cacheReadTokens != null) result.cacheReadTokens = cacheReadTokens;
    if (outputTokens != null) result.outputTokens = outputTokens;
    if (calls != null) result.calls = calls;
    return result;
  }

  UsageBucket._();

  factory UsageBucket.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UsageBucket()..mergeFromBuffer(data, registry);
  factory UsageBucket.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UsageBucket()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UsageBucket',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: UsageBucket.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'label')
    ..aInt64(2, _omitFieldNames ? '' : 'bucketStartMs')
    ..aInt64(3, _omitFieldNames ? '' : 'totalTokens')
    ..aInt64(4, _omitFieldNames ? '' : 'inputTokens')
    ..aInt64(5, _omitFieldNames ? '' : 'cacheReadTokens')
    ..aInt64(6, _omitFieldNames ? '' : 'outputTokens')
    ..aInt64(7, _omitFieldNames ? '' : 'calls')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UsageBucket clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UsageBucket copyWith(void Function(UsageBucket) updates) =>
      super.copyWith((message) => updates(message as UsageBucket))
          as UsageBucket;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use UsageBucket() / UsageBucket.new instead')
  static UsageBucket create() => UsageBucket._();
  static $pb.GeneratedMessage $_createMessage() => UsageBucket._();
  @$core.override
  UsageBucket createEmptyInstance() => UsageBucket._();
  @$core.pragma('dart2js:noInline')
  static UsageBucket getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<UsageBucket>(
          UsageBucket.$_createMessage);
  static UsageBucket? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get label => $_getSZ(0);
  @$pb.TagNumber(1)
  set label($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasLabel() => $_has(0);
  @$pb.TagNumber(1)
  void clearLabel() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get bucketStartMs => $_getI64(1);
  @$pb.TagNumber(2)
  set bucketStartMs($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasBucketStartMs() => $_has(1);
  @$pb.TagNumber(2)
  void clearBucketStartMs() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get totalTokens => $_getI64(2);
  @$pb.TagNumber(3)
  set totalTokens($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTotalTokens() => $_has(2);
  @$pb.TagNumber(3)
  void clearTotalTokens() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get inputTokens => $_getI64(3);
  @$pb.TagNumber(4)
  set inputTokens($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasInputTokens() => $_has(3);
  @$pb.TagNumber(4)
  void clearInputTokens() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get cacheReadTokens => $_getI64(4);
  @$pb.TagNumber(5)
  set cacheReadTokens($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasCacheReadTokens() => $_has(4);
  @$pb.TagNumber(5)
  void clearCacheReadTokens() => $_clearField(5);

  @$pb.TagNumber(6)
  $fixnum.Int64 get outputTokens => $_getI64(5);
  @$pb.TagNumber(6)
  set outputTokens($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasOutputTokens() => $_has(5);
  @$pb.TagNumber(6)
  void clearOutputTokens() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get calls => $_getI64(6);
  @$pb.TagNumber(7)
  set calls($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasCalls() => $_has(6);
  @$pb.TagNumber(7)
  void clearCalls() => $_clearField(7);
}

/// SessionUsageSummary ranks one high-consumption session within a UsageStatsReport window.
class SessionUsageSummary extends $pb.GeneratedMessage {
  factory SessionUsageSummary({
    $core.String? sessionId,
    $core.String? agentId,
    $core.String? accountId,
    $core.String? title,
    $core.String? modelLabel,
    $fixnum.Int64? totalTokens,
    $fixnum.Int64? calls,
    $fixnum.Int64? updatedAtMs,
  }) {
    final result = SessionUsageSummary._();
    if (sessionId != null) result.sessionId = sessionId;
    if (agentId != null) result.agentId = agentId;
    if (accountId != null) result.accountId = accountId;
    if (title != null) result.title = title;
    if (modelLabel != null) result.modelLabel = modelLabel;
    if (totalTokens != null) result.totalTokens = totalTokens;
    if (calls != null) result.calls = calls;
    if (updatedAtMs != null) result.updatedAtMs = updatedAtMs;
    return result;
  }

  SessionUsageSummary._();

  factory SessionUsageSummary.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionUsageSummary()..mergeFromBuffer(data, registry);
  factory SessionUsageSummary.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionUsageSummary()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SessionUsageSummary',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SessionUsageSummary.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'agentId')
    ..aOS(3, _omitFieldNames ? '' : 'accountId')
    ..aOS(4, _omitFieldNames ? '' : 'title')
    ..aOS(5, _omitFieldNames ? '' : 'modelLabel')
    ..aInt64(6, _omitFieldNames ? '' : 'totalTokens')
    ..aInt64(7, _omitFieldNames ? '' : 'calls')
    ..aInt64(8, _omitFieldNames ? '' : 'updatedAtMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionUsageSummary clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionUsageSummary copyWith(void Function(SessionUsageSummary) updates) =>
      super.copyWith((message) => updates(message as SessionUsageSummary))
          as SessionUsageSummary;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use SessionUsageSummary() / SessionUsageSummary.new instead')
  static SessionUsageSummary create() => SessionUsageSummary._();
  static $pb.GeneratedMessage $_createMessage() => SessionUsageSummary._();
  @$core.override
  SessionUsageSummary createEmptyInstance() => SessionUsageSummary._();
  @$core.pragma('dart2js:noInline')
  static SessionUsageSummary getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SessionUsageSummary>(
          SessionUsageSummary.$_createMessage);
  static SessionUsageSummary? _defaultInstance;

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
  $core.String get accountId => $_getSZ(2);
  @$pb.TagNumber(3)
  set accountId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAccountId() => $_has(2);
  @$pb.TagNumber(3)
  void clearAccountId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get title => $_getSZ(3);
  @$pb.TagNumber(4)
  set title($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTitle() => $_has(3);
  @$pb.TagNumber(4)
  void clearTitle() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get modelLabel => $_getSZ(4);
  @$pb.TagNumber(5)
  set modelLabel($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasModelLabel() => $_has(4);
  @$pb.TagNumber(5)
  void clearModelLabel() => $_clearField(5);

  @$pb.TagNumber(6)
  $fixnum.Int64 get totalTokens => $_getI64(5);
  @$pb.TagNumber(6)
  set totalTokens($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasTotalTokens() => $_has(5);
  @$pb.TagNumber(6)
  void clearTotalTokens() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get calls => $_getI64(6);
  @$pb.TagNumber(7)
  set calls($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasCalls() => $_has(6);
  @$pb.TagNumber(7)
  void clearCalls() => $_clearField(7);

  @$pb.TagNumber(8)
  $fixnum.Int64 get updatedAtMs => $_getI64(7);
  @$pb.TagNumber(8)
  set updatedAtMs($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasUpdatedAtMs() => $_has(7);
  @$pb.TagNumber(8)
  void clearUpdatedAtMs() => $_clearField(8);
}

/// AccountUsageSummary aggregates ledger token consumption for one account profile.
class AccountUsageSummary extends $pb.GeneratedMessage {
  factory AccountUsageSummary({
    $core.String? accountId,
    $core.String? agentId,
    $core.String? label,
    $fixnum.Int64? totalTokens,
    $fixnum.Int64? inputTokens,
    $fixnum.Int64? cacheReadTokens,
    $fixnum.Int64? outputTokens,
    $fixnum.Int64? calls,
    $core.double? cacheHitRate,
  }) {
    final result = AccountUsageSummary._();
    if (accountId != null) result.accountId = accountId;
    if (agentId != null) result.agentId = agentId;
    if (label != null) result.label = label;
    if (totalTokens != null) result.totalTokens = totalTokens;
    if (inputTokens != null) result.inputTokens = inputTokens;
    if (cacheReadTokens != null) result.cacheReadTokens = cacheReadTokens;
    if (outputTokens != null) result.outputTokens = outputTokens;
    if (calls != null) result.calls = calls;
    if (cacheHitRate != null) result.cacheHitRate = cacheHitRate;
    return result;
  }

  AccountUsageSummary._();

  factory AccountUsageSummary.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AccountUsageSummary()..mergeFromBuffer(data, registry);
  factory AccountUsageSummary.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AccountUsageSummary()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AccountUsageSummary',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AccountUsageSummary.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'accountId')
    ..aOS(2, _omitFieldNames ? '' : 'agentId')
    ..aOS(3, _omitFieldNames ? '' : 'label')
    ..aInt64(4, _omitFieldNames ? '' : 'totalTokens')
    ..aInt64(5, _omitFieldNames ? '' : 'inputTokens')
    ..aInt64(6, _omitFieldNames ? '' : 'cacheReadTokens')
    ..aInt64(7, _omitFieldNames ? '' : 'outputTokens')
    ..aInt64(8, _omitFieldNames ? '' : 'calls')
    ..aD(9, _omitFieldNames ? '' : 'cacheHitRate')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AccountUsageSummary clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AccountUsageSummary copyWith(void Function(AccountUsageSummary) updates) =>
      super.copyWith((message) => updates(message as AccountUsageSummary))
          as AccountUsageSummary;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use AccountUsageSummary() / AccountUsageSummary.new instead')
  static AccountUsageSummary create() => AccountUsageSummary._();
  static $pb.GeneratedMessage $_createMessage() => AccountUsageSummary._();
  @$core.override
  AccountUsageSummary createEmptyInstance() => AccountUsageSummary._();
  @$core.pragma('dart2js:noInline')
  static AccountUsageSummary getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AccountUsageSummary>(
          AccountUsageSummary.$_createMessage);
  static AccountUsageSummary? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get accountId => $_getSZ(0);
  @$pb.TagNumber(1)
  set accountId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAccountId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAccountId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get agentId => $_getSZ(1);
  @$pb.TagNumber(2)
  set agentId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAgentId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAgentId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get label => $_getSZ(2);
  @$pb.TagNumber(3)
  set label($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasLabel() => $_has(2);
  @$pb.TagNumber(3)
  void clearLabel() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get totalTokens => $_getI64(3);
  @$pb.TagNumber(4)
  set totalTokens($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTotalTokens() => $_has(3);
  @$pb.TagNumber(4)
  void clearTotalTokens() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get inputTokens => $_getI64(4);
  @$pb.TagNumber(5)
  set inputTokens($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasInputTokens() => $_has(4);
  @$pb.TagNumber(5)
  void clearInputTokens() => $_clearField(5);

  @$pb.TagNumber(6)
  $fixnum.Int64 get cacheReadTokens => $_getI64(5);
  @$pb.TagNumber(6)
  set cacheReadTokens($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasCacheReadTokens() => $_has(5);
  @$pb.TagNumber(6)
  void clearCacheReadTokens() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get outputTokens => $_getI64(6);
  @$pb.TagNumber(7)
  set outputTokens($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasOutputTokens() => $_has(6);
  @$pb.TagNumber(7)
  void clearOutputTokens() => $_clearField(7);

  @$pb.TagNumber(8)
  $fixnum.Int64 get calls => $_getI64(7);
  @$pb.TagNumber(8)
  set calls($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasCalls() => $_has(7);
  @$pb.TagNumber(8)
  void clearCalls() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.double get cacheHitRate => $_getN(8);
  @$pb.TagNumber(9)
  set cacheHitRate($core.double value) => $_setDouble(8, value);
  @$pb.TagNumber(9)
  $core.bool hasCacheHitRate() => $_has(8);
  @$pb.TagNumber(9)
  void clearCacheHitRate() => $_clearField(9);
}

/// UsageStatsReport aggregates gateway usage_ledger/usage_daily telemetry across agents and accounts.
class UsageStatsReport extends $pb.GeneratedMessage {
  factory UsageStatsReport({
    $core.String? range,
    $core.String? agentIdFilter,
    $core.String? accountIdFilter,
    $fixnum.Int64? totalTokens,
    $fixnum.Int64? inputTokens,
    $fixnum.Int64? cacheReadTokens,
    $fixnum.Int64? outputTokens,
    $fixnum.Int64? calls,
    $core.double? cacheHitRate,
    $core.Iterable<$core.String>? availableAgents,
    $core.Iterable<AccountUsageSummary>? availableAccounts,
    $core.Iterable<UsageBucket>? buckets,
    $core.Iterable<ModelUsageBreakdown>? byModel,
    $core.Iterable<SessionUsageSummary>? topSessions,
    $fixnum.Int64? generatedAtMs,
  }) {
    final result = UsageStatsReport._();
    if (range != null) result.range = range;
    if (agentIdFilter != null) result.agentIdFilter = agentIdFilter;
    if (accountIdFilter != null) result.accountIdFilter = accountIdFilter;
    if (totalTokens != null) result.totalTokens = totalTokens;
    if (inputTokens != null) result.inputTokens = inputTokens;
    if (cacheReadTokens != null) result.cacheReadTokens = cacheReadTokens;
    if (outputTokens != null) result.outputTokens = outputTokens;
    if (calls != null) result.calls = calls;
    if (cacheHitRate != null) result.cacheHitRate = cacheHitRate;
    if (availableAgents != null) result.availableAgents.addAll(availableAgents);
    if (availableAccounts != null)
      result.availableAccounts.addAll(availableAccounts);
    if (buckets != null) result.buckets.addAll(buckets);
    if (byModel != null) result.byModel.addAll(byModel);
    if (topSessions != null) result.topSessions.addAll(topSessions);
    if (generatedAtMs != null) result.generatedAtMs = generatedAtMs;
    return result;
  }

  UsageStatsReport._();

  factory UsageStatsReport.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UsageStatsReport()..mergeFromBuffer(data, registry);
  factory UsageStatsReport.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UsageStatsReport()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UsageStatsReport',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: UsageStatsReport.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'range')
    ..aOS(2, _omitFieldNames ? '' : 'agentIdFilter')
    ..aOS(3, _omitFieldNames ? '' : 'accountIdFilter')
    ..aInt64(4, _omitFieldNames ? '' : 'totalTokens')
    ..aInt64(5, _omitFieldNames ? '' : 'inputTokens')
    ..aInt64(6, _omitFieldNames ? '' : 'cacheReadTokens')
    ..aInt64(7, _omitFieldNames ? '' : 'outputTokens')
    ..aInt64(8, _omitFieldNames ? '' : 'calls')
    ..aD(9, _omitFieldNames ? '' : 'cacheHitRate')
    ..pPS(10, _omitFieldNames ? '' : 'availableAgents')
    ..pPM<AccountUsageSummary>(11, _omitFieldNames ? '' : 'availableAccounts',
        subBuilder: AccountUsageSummary.$_createMessage)
    ..pPM<UsageBucket>(12, _omitFieldNames ? '' : 'buckets',
        subBuilder: UsageBucket.$_createMessage)
    ..pPM<ModelUsageBreakdown>(13, _omitFieldNames ? '' : 'byModel',
        subBuilder: ModelUsageBreakdown.$_createMessage)
    ..pPM<SessionUsageSummary>(14, _omitFieldNames ? '' : 'topSessions',
        subBuilder: SessionUsageSummary.$_createMessage)
    ..aInt64(15, _omitFieldNames ? '' : 'generatedAtMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UsageStatsReport clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UsageStatsReport copyWith(void Function(UsageStatsReport) updates) =>
      super.copyWith((message) => updates(message as UsageStatsReport))
          as UsageStatsReport;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use UsageStatsReport() / UsageStatsReport.new instead')
  static UsageStatsReport create() => UsageStatsReport._();
  static $pb.GeneratedMessage $_createMessage() => UsageStatsReport._();
  @$core.override
  UsageStatsReport createEmptyInstance() => UsageStatsReport._();
  @$core.pragma('dart2js:noInline')
  static UsageStatsReport getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<UsageStatsReport>(
          UsageStatsReport.$_createMessage);
  static UsageStatsReport? _defaultInstance;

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

  @$pb.TagNumber(4)
  $fixnum.Int64 get totalTokens => $_getI64(3);
  @$pb.TagNumber(4)
  set totalTokens($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTotalTokens() => $_has(3);
  @$pb.TagNumber(4)
  void clearTotalTokens() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get inputTokens => $_getI64(4);
  @$pb.TagNumber(5)
  set inputTokens($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasInputTokens() => $_has(4);
  @$pb.TagNumber(5)
  void clearInputTokens() => $_clearField(5);

  @$pb.TagNumber(6)
  $fixnum.Int64 get cacheReadTokens => $_getI64(5);
  @$pb.TagNumber(6)
  set cacheReadTokens($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasCacheReadTokens() => $_has(5);
  @$pb.TagNumber(6)
  void clearCacheReadTokens() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get outputTokens => $_getI64(6);
  @$pb.TagNumber(7)
  set outputTokens($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasOutputTokens() => $_has(6);
  @$pb.TagNumber(7)
  void clearOutputTokens() => $_clearField(7);

  @$pb.TagNumber(8)
  $fixnum.Int64 get calls => $_getI64(7);
  @$pb.TagNumber(8)
  set calls($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasCalls() => $_has(7);
  @$pb.TagNumber(8)
  void clearCalls() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.double get cacheHitRate => $_getN(8);
  @$pb.TagNumber(9)
  set cacheHitRate($core.double value) => $_setDouble(8, value);
  @$pb.TagNumber(9)
  $core.bool hasCacheHitRate() => $_has(8);
  @$pb.TagNumber(9)
  void clearCacheHitRate() => $_clearField(9);

  @$pb.TagNumber(10)
  $pb.PbList<$core.String> get availableAgents => $_getList(9);

  @$pb.TagNumber(11)
  $pb.PbList<AccountUsageSummary> get availableAccounts => $_getList(10);

  @$pb.TagNumber(12)
  $pb.PbList<UsageBucket> get buckets => $_getList(11);

  @$pb.TagNumber(13)
  $pb.PbList<ModelUsageBreakdown> get byModel => $_getList(12);

  @$pb.TagNumber(14)
  $pb.PbList<SessionUsageSummary> get topSessions => $_getList(13);

  @$pb.TagNumber(15)
  $fixnum.Int64 get generatedAtMs => $_getI64(14);
  @$pb.TagNumber(15)
  set generatedAtMs($fixnum.Int64 value) => $_setInt64(14, value);
  @$pb.TagNumber(15)
  $core.bool hasGeneratedAtMs() => $_has(14);
  @$pb.TagNumber(15)
  void clearGeneratedAtMs() => $_clearField(15);
}

/// QuotaWindow represents either an official provider rate-limit window (e.g. 5h / 7d)
/// or an honest local-telemetry aggregation when no public quota API is exposed.
class QuotaWindow extends $pb.GeneratedMessage {
  factory QuotaWindow({
    $core.String? windowId,
    $core.String? label,
    QuotaSource? source,
    $core.bool? hasOfficialQuota,
    $core.double? usedPercent,
    $core.double? remainingPercent,
    $fixnum.Int64? resetAtMs,
    $fixnum.Int64? calls,
    $fixnum.Int64? inputTokens,
    $fixnum.Int64? cacheReadTokens,
    $fixnum.Int64? outputTokens,
    $core.double? cacheHitRate,
    $core.Iterable<ModelUsageBreakdown>? byModel,
    $core.String? note,
    $fixnum.Int64? asOfMs,
    $core.bool? stale,
    $core.String? groupLabel,
    $core.bool? disabled,
  }) {
    final result = QuotaWindow._();
    if (windowId != null) result.windowId = windowId;
    if (label != null) result.label = label;
    if (source != null) result.source = source;
    if (hasOfficialQuota != null) result.hasOfficialQuota = hasOfficialQuota;
    if (usedPercent != null) result.usedPercent = usedPercent;
    if (remainingPercent != null) result.remainingPercent = remainingPercent;
    if (resetAtMs != null) result.resetAtMs = resetAtMs;
    if (calls != null) result.calls = calls;
    if (inputTokens != null) result.inputTokens = inputTokens;
    if (cacheReadTokens != null) result.cacheReadTokens = cacheReadTokens;
    if (outputTokens != null) result.outputTokens = outputTokens;
    if (cacheHitRate != null) result.cacheHitRate = cacheHitRate;
    if (byModel != null) result.byModel.addAll(byModel);
    if (note != null) result.note = note;
    if (asOfMs != null) result.asOfMs = asOfMs;
    if (stale != null) result.stale = stale;
    if (groupLabel != null) result.groupLabel = groupLabel;
    if (disabled != null) result.disabled = disabled;
    return result;
  }

  QuotaWindow._();

  factory QuotaWindow.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      QuotaWindow()..mergeFromBuffer(data, registry);
  factory QuotaWindow.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      QuotaWindow()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'QuotaWindow',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: QuotaWindow.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'windowId')
    ..aOS(2, _omitFieldNames ? '' : 'label')
    ..aE<QuotaSource>(3, _omitFieldNames ? '' : 'source',
        enumValues: QuotaSource.values)
    ..aOB(4, _omitFieldNames ? '' : 'hasOfficialQuota')
    ..aD(5, _omitFieldNames ? '' : 'usedPercent')
    ..aD(6, _omitFieldNames ? '' : 'remainingPercent')
    ..aInt64(7, _omitFieldNames ? '' : 'resetAtMs')
    ..aInt64(8, _omitFieldNames ? '' : 'calls')
    ..aInt64(9, _omitFieldNames ? '' : 'inputTokens')
    ..aInt64(10, _omitFieldNames ? '' : 'cacheReadTokens')
    ..aInt64(11, _omitFieldNames ? '' : 'outputTokens')
    ..aD(12, _omitFieldNames ? '' : 'cacheHitRate')
    ..pPM<ModelUsageBreakdown>(13, _omitFieldNames ? '' : 'byModel',
        subBuilder: ModelUsageBreakdown.$_createMessage)
    ..aOS(14, _omitFieldNames ? '' : 'note')
    ..aInt64(15, _omitFieldNames ? '' : 'asOfMs')
    ..aOB(16, _omitFieldNames ? '' : 'stale')
    ..aOS(17, _omitFieldNames ? '' : 'groupLabel')
    ..aOB(18, _omitFieldNames ? '' : 'disabled')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  QuotaWindow clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  QuotaWindow copyWith(void Function(QuotaWindow) updates) =>
      super.copyWith((message) => updates(message as QuotaWindow))
          as QuotaWindow;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use QuotaWindow() / QuotaWindow.new instead')
  static QuotaWindow create() => QuotaWindow._();
  static $pb.GeneratedMessage $_createMessage() => QuotaWindow._();
  @$core.override
  QuotaWindow createEmptyInstance() => QuotaWindow._();
  @$core.pragma('dart2js:noInline')
  static QuotaWindow getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<QuotaWindow>(
          QuotaWindow.$_createMessage);
  static QuotaWindow? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get windowId => $_getSZ(0);
  @$pb.TagNumber(1)
  set windowId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasWindowId() => $_has(0);
  @$pb.TagNumber(1)
  void clearWindowId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get label => $_getSZ(1);
  @$pb.TagNumber(2)
  set label($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLabel() => $_has(1);
  @$pb.TagNumber(2)
  void clearLabel() => $_clearField(2);

  @$pb.TagNumber(3)
  QuotaSource get source => $_getN(2);
  @$pb.TagNumber(3)
  set source(QuotaSource value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasSource() => $_has(2);
  @$pb.TagNumber(3)
  void clearSource() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get hasOfficialQuota => $_getBF(3);
  @$pb.TagNumber(4)
  set hasOfficialQuota($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasHasOfficialQuota() => $_has(3);
  @$pb.TagNumber(4)
  void clearHasOfficialQuota() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.double get usedPercent => $_getN(4);
  @$pb.TagNumber(5)
  set usedPercent($core.double value) => $_setDouble(4, value);
  @$pb.TagNumber(5)
  $core.bool hasUsedPercent() => $_has(4);
  @$pb.TagNumber(5)
  void clearUsedPercent() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.double get remainingPercent => $_getN(5);
  @$pb.TagNumber(6)
  set remainingPercent($core.double value) => $_setDouble(5, value);
  @$pb.TagNumber(6)
  $core.bool hasRemainingPercent() => $_has(5);
  @$pb.TagNumber(6)
  void clearRemainingPercent() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get resetAtMs => $_getI64(6);
  @$pb.TagNumber(7)
  set resetAtMs($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasResetAtMs() => $_has(6);
  @$pb.TagNumber(7)
  void clearResetAtMs() => $_clearField(7);

  @$pb.TagNumber(8)
  $fixnum.Int64 get calls => $_getI64(7);
  @$pb.TagNumber(8)
  set calls($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasCalls() => $_has(7);
  @$pb.TagNumber(8)
  void clearCalls() => $_clearField(8);

  @$pb.TagNumber(9)
  $fixnum.Int64 get inputTokens => $_getI64(8);
  @$pb.TagNumber(9)
  set inputTokens($fixnum.Int64 value) => $_setInt64(8, value);
  @$pb.TagNumber(9)
  $core.bool hasInputTokens() => $_has(8);
  @$pb.TagNumber(9)
  void clearInputTokens() => $_clearField(9);

  @$pb.TagNumber(10)
  $fixnum.Int64 get cacheReadTokens => $_getI64(9);
  @$pb.TagNumber(10)
  set cacheReadTokens($fixnum.Int64 value) => $_setInt64(9, value);
  @$pb.TagNumber(10)
  $core.bool hasCacheReadTokens() => $_has(9);
  @$pb.TagNumber(10)
  void clearCacheReadTokens() => $_clearField(10);

  @$pb.TagNumber(11)
  $fixnum.Int64 get outputTokens => $_getI64(10);
  @$pb.TagNumber(11)
  set outputTokens($fixnum.Int64 value) => $_setInt64(10, value);
  @$pb.TagNumber(11)
  $core.bool hasOutputTokens() => $_has(10);
  @$pb.TagNumber(11)
  void clearOutputTokens() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.double get cacheHitRate => $_getN(11);
  @$pb.TagNumber(12)
  set cacheHitRate($core.double value) => $_setDouble(11, value);
  @$pb.TagNumber(12)
  $core.bool hasCacheHitRate() => $_has(11);
  @$pb.TagNumber(12)
  void clearCacheHitRate() => $_clearField(12);

  @$pb.TagNumber(13)
  $pb.PbList<ModelUsageBreakdown> get byModel => $_getList(12);

  @$pb.TagNumber(14)
  $core.String get note => $_getSZ(13);
  @$pb.TagNumber(14)
  set note($core.String value) => $_setString(13, value);
  @$pb.TagNumber(14)
  $core.bool hasNote() => $_has(13);
  @$pb.TagNumber(14)
  void clearNote() => $_clearField(14);

  @$pb.TagNumber(15)
  $fixnum.Int64 get asOfMs => $_getI64(14);
  @$pb.TagNumber(15)
  set asOfMs($fixnum.Int64 value) => $_setInt64(14, value);
  @$pb.TagNumber(15)
  $core.bool hasAsOfMs() => $_has(14);
  @$pb.TagNumber(15)
  void clearAsOfMs() => $_clearField(15);

  @$pb.TagNumber(16)
  $core.bool get stale => $_getBF(15);
  @$pb.TagNumber(16)
  set stale($core.bool value) => $_setBool(15, value);
  @$pb.TagNumber(16)
  $core.bool hasStale() => $_has(15);
  @$pb.TagNumber(16)
  void clearStale() => $_clearField(16);

  /// Optional provider quota group label (e.g. "Gemini", "Claude & GPT"); empty for single-group providers.
  @$pb.TagNumber(17)
  $core.String get groupLabel => $_getSZ(16);
  @$pb.TagNumber(17)
  set groupLabel($core.String value) => $_setString(16, value);
  @$pb.TagNumber(17)
  $core.bool hasGroupLabel() => $_has(16);
  @$pb.TagNumber(17)
  void clearGroupLabel() => $_clearField(17);

  /// True when the provider explicitly marks this quota window disabled/not-applicable (e.g. 5h window when weekly quota is exhausted).
  @$pb.TagNumber(18)
  $core.bool get disabled => $_getBF(17);
  @$pb.TagNumber(18)
  set disabled($core.bool value) => $_setBool(17, value);
  @$pb.TagNumber(18)
  $core.bool hasDisabled() => $_has(17);
  @$pb.TagNumber(18)
  void clearDisabled() => $_clearField(18);
}

/// SubagentNode represents one participant in a multi-agent collaboration topology.
class SubagentNode extends $pb.GeneratedMessage {
  factory SubagentNode({
    $core.String? sessionId,
    $core.String? name,
    $core.String? role,
    $core.String? model,
    SubagentStatus? status,
    $core.String? taskSummary,
    $fixnum.Int64? updatedAtMs,
    $core.bool? isCoordinator,
  }) {
    final result = SubagentNode._();
    if (sessionId != null) result.sessionId = sessionId;
    if (name != null) result.name = name;
    if (role != null) result.role = role;
    if (model != null) result.model = model;
    if (status != null) result.status = status;
    if (taskSummary != null) result.taskSummary = taskSummary;
    if (updatedAtMs != null) result.updatedAtMs = updatedAtMs;
    if (isCoordinator != null) result.isCoordinator = isCoordinator;
    return result;
  }

  SubagentNode._();

  factory SubagentNode.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubagentNode()..mergeFromBuffer(data, registry);
  factory SubagentNode.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubagentNode()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SubagentNode',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SubagentNode.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'name')
    ..aOS(3, _omitFieldNames ? '' : 'role')
    ..aOS(4, _omitFieldNames ? '' : 'model')
    ..aE<SubagentStatus>(5, _omitFieldNames ? '' : 'status',
        enumValues: SubagentStatus.values)
    ..aOS(6, _omitFieldNames ? '' : 'taskSummary')
    ..aInt64(7, _omitFieldNames ? '' : 'updatedAtMs')
    ..aOB(8, _omitFieldNames ? '' : 'isCoordinator')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubagentNode clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubagentNode copyWith(void Function(SubagentNode) updates) =>
      super.copyWith((message) => updates(message as SubagentNode))
          as SubagentNode;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SubagentNode() / SubagentNode.new instead')
  static SubagentNode create() => SubagentNode._();
  static $pb.GeneratedMessage $_createMessage() => SubagentNode._();
  @$core.override
  SubagentNode createEmptyInstance() => SubagentNode._();
  @$core.pragma('dart2js:noInline')
  static SubagentNode getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SubagentNode>(
          SubagentNode.$_createMessage);
  static SubagentNode? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get name => $_getSZ(1);
  @$pb.TagNumber(2)
  set name($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasName() => $_has(1);
  @$pb.TagNumber(2)
  void clearName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get role => $_getSZ(2);
  @$pb.TagNumber(3)
  set role($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRole() => $_has(2);
  @$pb.TagNumber(3)
  void clearRole() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get model => $_getSZ(3);
  @$pb.TagNumber(4)
  set model($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasModel() => $_has(3);
  @$pb.TagNumber(4)
  void clearModel() => $_clearField(4);

  @$pb.TagNumber(5)
  SubagentStatus get status => $_getN(4);
  @$pb.TagNumber(5)
  set status(SubagentStatus value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasStatus() => $_has(4);
  @$pb.TagNumber(5)
  void clearStatus() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get taskSummary => $_getSZ(5);
  @$pb.TagNumber(6)
  set taskSummary($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasTaskSummary() => $_has(5);
  @$pb.TagNumber(6)
  void clearTaskSummary() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get updatedAtMs => $_getI64(6);
  @$pb.TagNumber(7)
  set updatedAtMs($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasUpdatedAtMs() => $_has(6);
  @$pb.TagNumber(7)
  void clearUpdatedAtMs() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.bool get isCoordinator => $_getBF(7);
  @$pb.TagNumber(8)
  set isCoordinator($core.bool value) => $_setBool(7, value);
  @$pb.TagNumber(8)
  $core.bool hasIsCoordinator() => $_has(7);
  @$pb.TagNumber(8)
  void clearIsCoordinator() => $_clearField(8);
}

/// SubagentThread groups related subagent members working toward a shared milestone/workstream.
class SubagentThread extends $pb.GeneratedMessage {
  factory SubagentThread({
    $core.String? id,
    $core.String? title,
    $core.String? goal,
    $core.Iterable<$core.String>? memberNames,
  }) {
    final result = SubagentThread._();
    if (id != null) result.id = id;
    if (title != null) result.title = title;
    if (goal != null) result.goal = goal;
    if (memberNames != null) result.memberNames.addAll(memberNames);
    return result;
  }

  SubagentThread._();

  factory SubagentThread.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubagentThread()..mergeFromBuffer(data, registry);
  factory SubagentThread.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubagentThread()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SubagentThread',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SubagentThread.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'id')
    ..aOS(2, _omitFieldNames ? '' : 'title')
    ..aOS(3, _omitFieldNames ? '' : 'goal')
    ..pPS(4, _omitFieldNames ? '' : 'memberNames')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubagentThread clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubagentThread copyWith(void Function(SubagentThread) updates) =>
      super.copyWith((message) => updates(message as SubagentThread))
          as SubagentThread;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SubagentThread() / SubagentThread.new instead')
  static SubagentThread create() => SubagentThread._();
  static $pb.GeneratedMessage $_createMessage() => SubagentThread._();
  @$core.override
  SubagentThread createEmptyInstance() => SubagentThread._();
  @$core.pragma('dart2js:noInline')
  static SubagentThread getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SubagentThread>(
          SubagentThread.$_createMessage);
  static SubagentThread? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get id => $_getSZ(0);
  @$pb.TagNumber(1)
  set id($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasId() => $_has(0);
  @$pb.TagNumber(1)
  void clearId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get title => $_getSZ(1);
  @$pb.TagNumber(2)
  set title($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTitle() => $_has(1);
  @$pb.TagNumber(2)
  void clearTitle() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get goal => $_getSZ(2);
  @$pb.TagNumber(3)
  set goal($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasGoal() => $_has(2);
  @$pb.TagNumber(3)
  void clearGoal() => $_clearField(3);

  @$pb.TagNumber(4)
  $pb.PbList<$core.String> get memberNames => $_getList(3);
}

/// SwarmBoardMessage represents one ordered post on a shared multi-agent collaboration board.
class SwarmBoardMessage extends $pb.GeneratedMessage {
  factory SwarmBoardMessage({
    $fixnum.Int64? seq,
    $core.String? sender,
    $core.String? text,
    $fixnum.Int64? timestampMs,
    $core.String? kind,
  }) {
    final result = SwarmBoardMessage._();
    if (seq != null) result.seq = seq;
    if (sender != null) result.sender = sender;
    if (text != null) result.text = text;
    if (timestampMs != null) result.timestampMs = timestampMs;
    if (kind != null) result.kind = kind;
    return result;
  }

  SwarmBoardMessage._();

  factory SwarmBoardMessage.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SwarmBoardMessage()..mergeFromBuffer(data, registry);
  factory SwarmBoardMessage.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SwarmBoardMessage()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SwarmBoardMessage',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SwarmBoardMessage.$_createMessage)
    ..a<$fixnum.Int64>(1, _omitFieldNames ? '' : 'seq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOS(2, _omitFieldNames ? '' : 'sender')
    ..aOS(3, _omitFieldNames ? '' : 'text')
    ..aInt64(4, _omitFieldNames ? '' : 'timestampMs')
    ..aOS(5, _omitFieldNames ? '' : 'kind')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SwarmBoardMessage clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SwarmBoardMessage copyWith(void Function(SwarmBoardMessage) updates) =>
      super.copyWith((message) => updates(message as SwarmBoardMessage))
          as SwarmBoardMessage;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SwarmBoardMessage() / SwarmBoardMessage.new instead')
  static SwarmBoardMessage create() => SwarmBoardMessage._();
  static $pb.GeneratedMessage $_createMessage() => SwarmBoardMessage._();
  @$core.override
  SwarmBoardMessage createEmptyInstance() => SwarmBoardMessage._();
  @$core.pragma('dart2js:noInline')
  static SwarmBoardMessage getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SwarmBoardMessage>(
          SwarmBoardMessage.$_createMessage);
  static SwarmBoardMessage? _defaultInstance;

  @$pb.TagNumber(1)
  $fixnum.Int64 get seq => $_getI64(0);
  @$pb.TagNumber(1)
  set seq($fixnum.Int64 value) => $_setInt64(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSeq() => $_has(0);
  @$pb.TagNumber(1)
  void clearSeq() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sender => $_getSZ(1);
  @$pb.TagNumber(2)
  set sender($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSender() => $_has(1);
  @$pb.TagNumber(2)
  void clearSender() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get text => $_getSZ(2);
  @$pb.TagNumber(3)
  set text($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasText() => $_has(2);
  @$pb.TagNumber(3)
  void clearText() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get timestampMs => $_getI64(3);
  @$pb.TagNumber(4)
  set timestampMs($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTimestampMs() => $_has(3);
  @$pb.TagNumber(4)
  void clearTimestampMs() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get kind => $_getSZ(4);
  @$pb.TagNumber(5)
  set kind($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasKind() => $_has(4);
  @$pb.TagNumber(5)
  void clearKind() => $_clearField(5);
}

/// SubagentGraph provides a normalized view of a parent session's multi-agent topology,
/// active plan threads, and recent shared collaboration board messages.
class SubagentGraph extends $pb.GeneratedMessage {
  factory SubagentGraph({
    $core.String? parentSessionId,
    $core.String? title,
    $core.String? goalTitle,
    $core.String? goalLine,
    $core.Iterable<SubagentNode>? nodes,
    $core.Iterable<SubagentThread>? threads,
    $core.Iterable<SwarmBoardMessage>? boardMessages,
    $fixnum.Int64? updatedAtMs,
  }) {
    final result = SubagentGraph._();
    if (parentSessionId != null) result.parentSessionId = parentSessionId;
    if (title != null) result.title = title;
    if (goalTitle != null) result.goalTitle = goalTitle;
    if (goalLine != null) result.goalLine = goalLine;
    if (nodes != null) result.nodes.addAll(nodes);
    if (threads != null) result.threads.addAll(threads);
    if (boardMessages != null) result.boardMessages.addAll(boardMessages);
    if (updatedAtMs != null) result.updatedAtMs = updatedAtMs;
    return result;
  }

  SubagentGraph._();

  factory SubagentGraph.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubagentGraph()..mergeFromBuffer(data, registry);
  factory SubagentGraph.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubagentGraph()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SubagentGraph',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: SubagentGraph.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'parentSessionId')
    ..aOS(2, _omitFieldNames ? '' : 'title')
    ..aOS(3, _omitFieldNames ? '' : 'goalTitle')
    ..aOS(4, _omitFieldNames ? '' : 'goalLine')
    ..pPM<SubagentNode>(5, _omitFieldNames ? '' : 'nodes',
        subBuilder: SubagentNode.$_createMessage)
    ..pPM<SubagentThread>(6, _omitFieldNames ? '' : 'threads',
        subBuilder: SubagentThread.$_createMessage)
    ..pPM<SwarmBoardMessage>(7, _omitFieldNames ? '' : 'boardMessages',
        subBuilder: SwarmBoardMessage.$_createMessage)
    ..aInt64(8, _omitFieldNames ? '' : 'updatedAtMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubagentGraph clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubagentGraph copyWith(void Function(SubagentGraph) updates) =>
      super.copyWith((message) => updates(message as SubagentGraph))
          as SubagentGraph;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SubagentGraph() / SubagentGraph.new instead')
  static SubagentGraph create() => SubagentGraph._();
  static $pb.GeneratedMessage $_createMessage() => SubagentGraph._();
  @$core.override
  SubagentGraph createEmptyInstance() => SubagentGraph._();
  @$core.pragma('dart2js:noInline')
  static SubagentGraph getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SubagentGraph>(
          SubagentGraph.$_createMessage);
  static SubagentGraph? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get parentSessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set parentSessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasParentSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearParentSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get title => $_getSZ(1);
  @$pb.TagNumber(2)
  set title($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTitle() => $_has(1);
  @$pb.TagNumber(2)
  void clearTitle() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get goalTitle => $_getSZ(2);
  @$pb.TagNumber(3)
  set goalTitle($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasGoalTitle() => $_has(2);
  @$pb.TagNumber(3)
  void clearGoalTitle() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get goalLine => $_getSZ(3);
  @$pb.TagNumber(4)
  set goalLine($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasGoalLine() => $_has(3);
  @$pb.TagNumber(4)
  void clearGoalLine() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<SubagentNode> get nodes => $_getList(4);

  @$pb.TagNumber(6)
  $pb.PbList<SubagentThread> get threads => $_getList(5);

  @$pb.TagNumber(7)
  $pb.PbList<SwarmBoardMessage> get boardMessages => $_getList(6);

  @$pb.TagNumber(8)
  $fixnum.Int64 get updatedAtMs => $_getI64(7);
  @$pb.TagNumber(8)
  set updatedAtMs($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasUpdatedAtMs() => $_has(7);
  @$pb.TagNumber(8)
  void clearUpdatedAtMs() => $_clearField(8);
}

/// ControlCatalog is the unified, revisioned snapshot of control-plane capabilities and options
/// available for a given agent/account (pre-creation) or active session.
class ControlCatalog extends $pb.GeneratedMessage {
  factory ControlCatalog({
    $core.String? agentId,
    $core.String? sessionId,
    $core.String? accountId,
    $core.String? revision,
    $core.bool? notModified,
    ControlScope? modelScope,
    $core.String? modelReadOnlyReason,
    $core.Iterable<ModelDescriptor>? models,
    ControlScope? slashCommandScope,
    $core.Iterable<SlashCommand>? slashCommands,
    $core.Iterable<SettingDescriptor>? settings,
    ContextUsageSnapshot? contextUsage,
    $core.Iterable<QuotaWindow>? quotaWindows,
  }) {
    final result = ControlCatalog._();
    if (agentId != null) result.agentId = agentId;
    if (sessionId != null) result.sessionId = sessionId;
    if (accountId != null) result.accountId = accountId;
    if (revision != null) result.revision = revision;
    if (notModified != null) result.notModified = notModified;
    if (modelScope != null) result.modelScope = modelScope;
    if (modelReadOnlyReason != null)
      result.modelReadOnlyReason = modelReadOnlyReason;
    if (models != null) result.models.addAll(models);
    if (slashCommandScope != null) result.slashCommandScope = slashCommandScope;
    if (slashCommands != null) result.slashCommands.addAll(slashCommands);
    if (settings != null) result.settings.addAll(settings);
    if (contextUsage != null) result.contextUsage = contextUsage;
    if (quotaWindows != null) result.quotaWindows.addAll(quotaWindows);
    return result;
  }

  ControlCatalog._();

  factory ControlCatalog.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ControlCatalog()..mergeFromBuffer(data, registry);
  factory ControlCatalog.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ControlCatalog()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ControlCatalog',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: ControlCatalog.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'agentId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aOS(3, _omitFieldNames ? '' : 'accountId')
    ..aOS(4, _omitFieldNames ? '' : 'revision')
    ..aOB(5, _omitFieldNames ? '' : 'notModified')
    ..aE<ControlScope>(6, _omitFieldNames ? '' : 'modelScope',
        enumValues: ControlScope.values)
    ..aOS(7, _omitFieldNames ? '' : 'modelReadOnlyReason')
    ..pPM<ModelDescriptor>(8, _omitFieldNames ? '' : 'models',
        subBuilder: ModelDescriptor.$_createMessage)
    ..aE<ControlScope>(9, _omitFieldNames ? '' : 'slashCommandScope',
        enumValues: ControlScope.values)
    ..pPM<SlashCommand>(10, _omitFieldNames ? '' : 'slashCommands',
        subBuilder: SlashCommand.$_createMessage)
    ..pPM<SettingDescriptor>(11, _omitFieldNames ? '' : 'settings',
        subBuilder: SettingDescriptor.$_createMessage)
    ..aOM<ContextUsageSnapshot>(12, _omitFieldNames ? '' : 'contextUsage',
        subBuilder: ContextUsageSnapshot.$_createMessage)
    ..pPM<QuotaWindow>(13, _omitFieldNames ? '' : 'quotaWindows',
        subBuilder: QuotaWindow.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ControlCatalog clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ControlCatalog copyWith(void Function(ControlCatalog) updates) =>
      super.copyWith((message) => updates(message as ControlCatalog))
          as ControlCatalog;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ControlCatalog() / ControlCatalog.new instead')
  static ControlCatalog create() => ControlCatalog._();
  static $pb.GeneratedMessage $_createMessage() => ControlCatalog._();
  @$core.override
  ControlCatalog createEmptyInstance() => ControlCatalog._();
  @$core.pragma('dart2js:noInline')
  static ControlCatalog getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ControlCatalog>(
          ControlCatalog.$_createMessage);
  static ControlCatalog? _defaultInstance;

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
  $core.String get revision => $_getSZ(3);
  @$pb.TagNumber(4)
  set revision($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRevision() => $_has(3);
  @$pb.TagNumber(4)
  void clearRevision() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get notModified => $_getBF(4);
  @$pb.TagNumber(5)
  set notModified($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasNotModified() => $_has(4);
  @$pb.TagNumber(5)
  void clearNotModified() => $_clearField(5);

  @$pb.TagNumber(6)
  ControlScope get modelScope => $_getN(5);
  @$pb.TagNumber(6)
  set modelScope(ControlScope value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasModelScope() => $_has(5);
  @$pb.TagNumber(6)
  void clearModelScope() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get modelReadOnlyReason => $_getSZ(6);
  @$pb.TagNumber(7)
  set modelReadOnlyReason($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasModelReadOnlyReason() => $_has(6);
  @$pb.TagNumber(7)
  void clearModelReadOnlyReason() => $_clearField(7);

  @$pb.TagNumber(8)
  $pb.PbList<ModelDescriptor> get models => $_getList(7);

  @$pb.TagNumber(9)
  ControlScope get slashCommandScope => $_getN(8);
  @$pb.TagNumber(9)
  set slashCommandScope(ControlScope value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasSlashCommandScope() => $_has(8);
  @$pb.TagNumber(9)
  void clearSlashCommandScope() => $_clearField(9);

  @$pb.TagNumber(10)
  $pb.PbList<SlashCommand> get slashCommands => $_getList(9);

  @$pb.TagNumber(11)
  $pb.PbList<SettingDescriptor> get settings => $_getList(10);

  @$pb.TagNumber(12)
  ContextUsageSnapshot get contextUsage => $_getN(11);
  @$pb.TagNumber(12)
  set contextUsage(ContextUsageSnapshot value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasContextUsage() => $_has(11);
  @$pb.TagNumber(12)
  void clearContextUsage() => $_clearField(12);
  @$pb.TagNumber(12)
  ContextUsageSnapshot ensureContextUsage() => $_ensure(11);

  @$pb.TagNumber(13)
  $pb.PbList<QuotaWindow> get quotaWindows => $_getList(12);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
