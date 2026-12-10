// This is a generated file - do not edit.
//
// Generated from conduit/v1/control.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// ControlScope communicates when and how a control-plane dimension can be mutated
/// for an agent adapter or specific session, enabling vendor-neutral mobile UI gating.
class ControlScope extends $pb.ProtobufEnum {
  static const ControlScope CONTROL_SCOPE_UNSPECIFIED =
      ControlScope._(0, _omitEnumNames ? '' : 'CONTROL_SCOPE_UNSPECIFIED');
  static const ControlScope CONTROL_SCOPE_UNSUPPORTED =
      ControlScope._(1, _omitEnumNames ? '' : 'CONTROL_SCOPE_UNSUPPORTED');
  static const ControlScope CONTROL_SCOPE_READ_ONLY =
      ControlScope._(2, _omitEnumNames ? '' : 'CONTROL_SCOPE_READ_ONLY');
  static const ControlScope CONTROL_SCOPE_CREATE_ONLY =
      ControlScope._(3, _omitEnumNames ? '' : 'CONTROL_SCOPE_CREATE_ONLY');
  static const ControlScope CONTROL_SCOPE_NEXT_TURN =
      ControlScope._(4, _omitEnumNames ? '' : 'CONTROL_SCOPE_NEXT_TURN');
  static const ControlScope CONTROL_SCOPE_SESSION_LIVE =
      ControlScope._(5, _omitEnumNames ? '' : 'CONTROL_SCOPE_SESSION_LIVE');

  static const $core.List<ControlScope> values = <ControlScope>[
    CONTROL_SCOPE_UNSPECIFIED,
    CONTROL_SCOPE_UNSUPPORTED,
    CONTROL_SCOPE_READ_ONLY,
    CONTROL_SCOPE_CREATE_ONLY,
    CONTROL_SCOPE_NEXT_TURN,
    CONTROL_SCOPE_SESSION_LIVE,
  ];

  static final $core.List<ControlScope?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static ControlScope? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ControlScope._(super.value, super.name);
}

/// SlashCommandExecutionMode distinguishes prompt-injected commands from gateway/adapter RPC actions.
class SlashCommandExecutionMode extends $pb.ProtobufEnum {
  static const SlashCommandExecutionMode
      SLASH_COMMAND_EXECUTION_MODE_UNSPECIFIED = SlashCommandExecutionMode._(
          0, _omitEnumNames ? '' : 'SLASH_COMMAND_EXECUTION_MODE_UNSPECIFIED');
  static const SlashCommandExecutionMode
      SLASH_COMMAND_EXECUTION_MODE_PROMPT_PREFIX = SlashCommandExecutionMode._(
          1,
          _omitEnumNames ? '' : 'SLASH_COMMAND_EXECUTION_MODE_PROMPT_PREFIX');
  static const SlashCommandExecutionMode
      SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION = SlashCommandExecutionMode._(
          2,
          _omitEnumNames ? '' : 'SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION');

  static const $core.List<SlashCommandExecutionMode> values =
      <SlashCommandExecutionMode>[
    SLASH_COMMAND_EXECUTION_MODE_UNSPECIFIED,
    SLASH_COMMAND_EXECUTION_MODE_PROMPT_PREFIX,
    SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION,
  ];

  static final $core.List<SlashCommandExecutionMode?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static SlashCommandExecutionMode? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SlashCommandExecutionMode._(super.value, super.name);
}

/// SlashCommandBehavior tells clients whether selecting a command prefills the composer or runs immediately.
class SlashCommandBehavior extends $pb.ProtobufEnum {
  static const SlashCommandBehavior SLASH_COMMAND_BEHAVIOR_UNSPECIFIED =
      SlashCommandBehavior._(
          0, _omitEnumNames ? '' : 'SLASH_COMMAND_BEHAVIOR_UNSPECIFIED');
  static const SlashCommandBehavior SLASH_COMMAND_BEHAVIOR_FILL_COMPOSER =
      SlashCommandBehavior._(
          1, _omitEnumNames ? '' : 'SLASH_COMMAND_BEHAVIOR_FILL_COMPOSER');
  static const SlashCommandBehavior SLASH_COMMAND_BEHAVIOR_IMMEDIATE_SEND =
      SlashCommandBehavior._(
          2, _omitEnumNames ? '' : 'SLASH_COMMAND_BEHAVIOR_IMMEDIATE_SEND');

  static const $core.List<SlashCommandBehavior> values = <SlashCommandBehavior>[
    SLASH_COMMAND_BEHAVIOR_UNSPECIFIED,
    SLASH_COMMAND_BEHAVIOR_FILL_COMPOSER,
    SLASH_COMMAND_BEHAVIOR_IMMEDIATE_SEND,
  ];

  static final $core.List<SlashCommandBehavior?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static SlashCommandBehavior? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SlashCommandBehavior._(super.value, super.name);
}

/// SlashCommandSource identifies the discovery origin of a slash command for grouping and badges.
class SlashCommandSource extends $pb.ProtobufEnum {
  static const SlashCommandSource SLASH_COMMAND_SOURCE_UNSPECIFIED =
      SlashCommandSource._(
          0, _omitEnumNames ? '' : 'SLASH_COMMAND_SOURCE_UNSPECIFIED');
  static const SlashCommandSource SLASH_COMMAND_SOURCE_WORKSPACE_SKILL =
      SlashCommandSource._(
          1, _omitEnumNames ? '' : 'SLASH_COMMAND_SOURCE_WORKSPACE_SKILL');
  static const SlashCommandSource SLASH_COMMAND_SOURCE_USER_SKILL =
      SlashCommandSource._(
          2, _omitEnumNames ? '' : 'SLASH_COMMAND_SOURCE_USER_SKILL');
  static const SlashCommandSource SLASH_COMMAND_SOURCE_PLUGIN =
      SlashCommandSource._(
          3, _omitEnumNames ? '' : 'SLASH_COMMAND_SOURCE_PLUGIN');
  static const SlashCommandSource SLASH_COMMAND_SOURCE_AGENT_BUILTIN =
      SlashCommandSource._(
          4, _omitEnumNames ? '' : 'SLASH_COMMAND_SOURCE_AGENT_BUILTIN');
  static const SlashCommandSource SLASH_COMMAND_SOURCE_GATEWAY_BUILTIN =
      SlashCommandSource._(
          5, _omitEnumNames ? '' : 'SLASH_COMMAND_SOURCE_GATEWAY_BUILTIN');

  static const $core.List<SlashCommandSource> values = <SlashCommandSource>[
    SLASH_COMMAND_SOURCE_UNSPECIFIED,
    SLASH_COMMAND_SOURCE_WORKSPACE_SKILL,
    SLASH_COMMAND_SOURCE_USER_SKILL,
    SLASH_COMMAND_SOURCE_PLUGIN,
    SLASH_COMMAND_SOURCE_AGENT_BUILTIN,
    SLASH_COMMAND_SOURCE_GATEWAY_BUILTIN,
  ];

  static final $core.List<SlashCommandSource?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static SlashCommandSource? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SlashCommandSource._(super.value, super.name);
}

/// SettingCategory groups schema-driven settings in mobile control drawers and session sheets.
class SettingCategory extends $pb.ProtobufEnum {
  static const SettingCategory SETTING_CATEGORY_UNSPECIFIED = SettingCategory._(
      0, _omitEnumNames ? '' : 'SETTING_CATEGORY_UNSPECIFIED');
  static const SettingCategory SETTING_CATEGORY_GENERAL =
      SettingCategory._(1, _omitEnumNames ? '' : 'SETTING_CATEGORY_GENERAL');
  static const SettingCategory SETTING_CATEGORY_PERMISSION =
      SettingCategory._(2, _omitEnumNames ? '' : 'SETTING_CATEGORY_PERMISSION');
  static const SettingCategory SETTING_CATEGORY_SANDBOX =
      SettingCategory._(3, _omitEnumNames ? '' : 'SETTING_CATEGORY_SANDBOX');
  static const SettingCategory SETTING_CATEGORY_EXECUTION =
      SettingCategory._(4, _omitEnumNames ? '' : 'SETTING_CATEGORY_EXECUTION');

  static const $core.List<SettingCategory> values = <SettingCategory>[
    SETTING_CATEGORY_UNSPECIFIED,
    SETTING_CATEGORY_GENERAL,
    SETTING_CATEGORY_PERMISSION,
    SETTING_CATEGORY_SANDBOX,
    SETTING_CATEGORY_EXECUTION,
  ];

  static final $core.List<SettingCategory?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static SettingCategory? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SettingCategory._(super.value, super.name);
}

/// SettingIcon provides vendor-neutral semantic iconography for mobile setting pickers and badges.
class SettingIcon extends $pb.ProtobufEnum {
  static const SettingIcon SETTING_ICON_UNSPECIFIED =
      SettingIcon._(0, _omitEnumNames ? '' : 'SETTING_ICON_UNSPECIFIED');
  static const SettingIcon SETTING_ICON_DEFAULT =
      SettingIcon._(1, _omitEnumNames ? '' : 'SETTING_ICON_DEFAULT');
  static const SettingIcon SETTING_ICON_SHIELD =
      SettingIcon._(2, _omitEnumNames ? '' : 'SETTING_ICON_SHIELD');
  static const SettingIcon SETTING_ICON_LOCK =
      SettingIcon._(3, _omitEnumNames ? '' : 'SETTING_ICON_LOCK');
  static const SettingIcon SETTING_ICON_TERMINAL =
      SettingIcon._(4, _omitEnumNames ? '' : 'SETTING_ICON_TERMINAL');
  static const SettingIcon SETTING_ICON_WARNING =
      SettingIcon._(5, _omitEnumNames ? '' : 'SETTING_ICON_WARNING');
  static const SettingIcon SETTING_ICON_BOLT =
      SettingIcon._(6, _omitEnumNames ? '' : 'SETTING_ICON_BOLT');

  static const $core.List<SettingIcon> values = <SettingIcon>[
    SETTING_ICON_UNSPECIFIED,
    SETTING_ICON_DEFAULT,
    SETTING_ICON_SHIELD,
    SETTING_ICON_LOCK,
    SETTING_ICON_TERMINAL,
    SETTING_ICON_WARNING,
    SETTING_ICON_BOLT,
  ];

  static final $core.List<SettingIcon?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 6);
  static SettingIcon? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SettingIcon._(super.value, super.name);
}

/// QuotaSource distinguishes authoritative provider quota responses from local telemetry estimates.
class QuotaSource extends $pb.ProtobufEnum {
  static const QuotaSource QUOTA_SOURCE_UNSPECIFIED =
      QuotaSource._(0, _omitEnumNames ? '' : 'QUOTA_SOURCE_UNSPECIFIED');
  static const QuotaSource QUOTA_SOURCE_OFFICIAL_QUOTA =
      QuotaSource._(1, _omitEnumNames ? '' : 'QUOTA_SOURCE_OFFICIAL_QUOTA');
  static const QuotaSource QUOTA_SOURCE_LOCAL_TELEMETRY =
      QuotaSource._(2, _omitEnumNames ? '' : 'QUOTA_SOURCE_LOCAL_TELEMETRY');

  static const $core.List<QuotaSource> values = <QuotaSource>[
    QUOTA_SOURCE_UNSPECIFIED,
    QUOTA_SOURCE_OFFICIAL_QUOTA,
    QUOTA_SOURCE_LOCAL_TELEMETRY,
  ];

  static final $core.List<QuotaSource?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static QuotaSource? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const QuotaSource._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
