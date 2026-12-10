// This is a generated file - do not edit.
//
// Generated from conduit/v3/account.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// AccountKind describes how a provider account profile stores and supplies credentials.
class AccountKind extends $pb.ProtobufEnum {
  static const AccountKind ACCOUNT_KIND_UNSPECIFIED =
      AccountKind._(0, _omitEnumNames ? '' : 'ACCOUNT_KIND_UNSPECIFIED');

  /// Isolated CLI home directory (e.g. per-account CODEX_HOME or CLAUDE_CONFIG_DIR).
  static const AccountKind ACCOUNT_KIND_OAUTH_HOME =
      AccountKind._(1, _omitEnumNames ? '' : 'ACCOUNT_KIND_OAUTH_HOME');

  /// API key (+ optional custom base_url) stored encrypted via OS credential store / master key.
  static const AccountKind ACCOUNT_KIND_API_KEY =
      AccountKind._(2, _omitEnumNames ? '' : 'ACCOUNT_KIND_API_KEY');

  /// Read-only account globally managed by an attached desktop host process (e.g. desktop Sidecar).
  static const AccountKind ACCOUNT_KIND_HOST_MANAGED =
      AccountKind._(3, _omitEnumNames ? '' : 'ACCOUNT_KIND_HOST_MANAGED');

  static const $core.List<AccountKind> values = <AccountKind>[
    ACCOUNT_KIND_UNSPECIFIED,
    ACCOUNT_KIND_OAUTH_HOME,
    ACCOUNT_KIND_API_KEY,
    ACCOUNT_KIND_HOST_MANAGED,
  ];

  static final $core.List<AccountKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static AccountKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const AccountKind._(super.value, super.name);
}

/// AccountState represents the live operational health of an account profile.
class AccountState extends $pb.ProtobufEnum {
  static const AccountState ACCOUNT_STATE_UNSPECIFIED =
      AccountState._(0, _omitEnumNames ? '' : 'ACCOUNT_STATE_UNSPECIFIED');
  static const AccountState ACCOUNT_STATE_READY =
      AccountState._(1, _omitEnumNames ? '' : 'ACCOUNT_STATE_READY');
  static const AccountState ACCOUNT_STATE_LOGGING_IN =
      AccountState._(2, _omitEnumNames ? '' : 'ACCOUNT_STATE_LOGGING_IN');
  static const AccountState ACCOUNT_STATE_LOGGED_OUT =
      AccountState._(3, _omitEnumNames ? '' : 'ACCOUNT_STATE_LOGGED_OUT');
  static const AccountState ACCOUNT_STATE_EXPIRED =
      AccountState._(4, _omitEnumNames ? '' : 'ACCOUNT_STATE_EXPIRED');
  static const AccountState ACCOUNT_STATE_QUOTA_EXHAUSTED =
      AccountState._(5, _omitEnumNames ? '' : 'ACCOUNT_STATE_QUOTA_EXHAUSTED');
  static const AccountState ACCOUNT_STATE_ERROR =
      AccountState._(6, _omitEnumNames ? '' : 'ACCOUNT_STATE_ERROR');
  static const AccountState ACCOUNT_STATE_DISABLED =
      AccountState._(7, _omitEnumNames ? '' : 'ACCOUNT_STATE_DISABLED');

  static const $core.List<AccountState> values = <AccountState>[
    ACCOUNT_STATE_UNSPECIFIED,
    ACCOUNT_STATE_READY,
    ACCOUNT_STATE_LOGGING_IN,
    ACCOUNT_STATE_LOGGED_OUT,
    ACCOUNT_STATE_EXPIRED,
    ACCOUNT_STATE_QUOTA_EXHAUSTED,
    ACCOUNT_STATE_ERROR,
    ACCOUNT_STATE_DISABLED,
  ];

  static final $core.List<AccountState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 7);
  static AccountState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const AccountState._(super.value, super.name);
}

/// AccountSwitchMode declares the highest-fidelity cross-account continuation mechanism
/// supported by a driver without splitting the user-facing conduit session_id.
class AccountSwitchMode extends $pb.ProtobufEnum {
  static const AccountSwitchMode ACCOUNT_SWITCH_MODE_UNSPECIFIED =
      AccountSwitchMode._(
          0, _omitEnumNames ? '' : 'ACCOUNT_SWITCH_MODE_UNSPECIFIED');

  /// Seamless in-place hot switch (stateless API backend).
  static const AccountSwitchMode ACCOUNT_SWITCH_MODE_HOT =
      AccountSwitchMode._(1, _omitEnumNames ? '' : 'ACCOUNT_SWITCH_MODE_HOT');

  /// Driver-owned PortHistory (atomic local rollout transfer + thread/resume), auto-falling back to REBIND once.
  static const AccountSwitchMode ACCOUNT_SWITCH_MODE_PORT =
      AccountSwitchMode._(2, _omitEnumNames ? '' : 'ACCOUNT_SWITCH_MODE_PORT');

  /// New native thread under target account seeded with a structured gateway HandoffPacket.
  static const AccountSwitchMode ACCOUNT_SWITCH_MODE_REBIND =
      AccountSwitchMode._(
          3, _omitEnumNames ? '' : 'ACCOUNT_SWITCH_MODE_REBIND');

  /// Account is locked by desktop host; in-session switch is unsupported.
  static const AccountSwitchMode ACCOUNT_SWITCH_MODE_HOST_MANAGED =
      AccountSwitchMode._(
          4, _omitEnumNames ? '' : 'ACCOUNT_SWITCH_MODE_HOST_MANAGED');

  static const $core.List<AccountSwitchMode> values = <AccountSwitchMode>[
    ACCOUNT_SWITCH_MODE_UNSPECIFIED,
    ACCOUNT_SWITCH_MODE_HOT,
    ACCOUNT_SWITCH_MODE_PORT,
    ACCOUNT_SWITCH_MODE_REBIND,
    ACCOUNT_SWITCH_MODE_HOST_MANAGED,
  ];

  static final $core.List<AccountSwitchMode?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static AccountSwitchMode? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const AccountSwitchMode._(super.value, super.name);
}

/// AccountLoginMethod selects the interactive authentication flow for an account profile.
class AccountLoginMethod extends $pb.ProtobufEnum {
  static const AccountLoginMethod ACCOUNT_LOGIN_METHOD_UNSPECIFIED =
      AccountLoginMethod._(
          0, _omitEnumNames ? '' : 'ACCOUNT_LOGIN_METHOD_UNSPECIFIED');
  static const AccountLoginMethod ACCOUNT_LOGIN_METHOD_CHATGPT_DEVICE_CODE =
      AccountLoginMethod._(
          1, _omitEnumNames ? '' : 'ACCOUNT_LOGIN_METHOD_CHATGPT_DEVICE_CODE');
  static const AccountLoginMethod ACCOUNT_LOGIN_METHOD_API_KEY =
      AccountLoginMethod._(
          2, _omitEnumNames ? '' : 'ACCOUNT_LOGIN_METHOD_API_KEY');
  static const AccountLoginMethod ACCOUNT_LOGIN_METHOD_BROWSER_OAUTH =
      AccountLoginMethod._(
          3, _omitEnumNames ? '' : 'ACCOUNT_LOGIN_METHOD_BROWSER_OAUTH');

  static const $core.List<AccountLoginMethod> values = <AccountLoginMethod>[
    ACCOUNT_LOGIN_METHOD_UNSPECIFIED,
    ACCOUNT_LOGIN_METHOD_CHATGPT_DEVICE_CODE,
    ACCOUNT_LOGIN_METHOD_API_KEY,
    ACCOUNT_LOGIN_METHOD_BROWSER_OAUTH,
  ];

  static final $core.List<AccountLoginMethod?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static AccountLoginMethod? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const AccountLoginMethod._(super.value, super.name);
}

/// AccountLoginStatus tracks the progress of an in-flight interactive account login flow.
class AccountLoginStatus extends $pb.ProtobufEnum {
  static const AccountLoginStatus ACCOUNT_LOGIN_STATUS_UNSPECIFIED =
      AccountLoginStatus._(
          0, _omitEnumNames ? '' : 'ACCOUNT_LOGIN_STATUS_UNSPECIFIED');
  static const AccountLoginStatus ACCOUNT_LOGIN_STATUS_PENDING =
      AccountLoginStatus._(
          1, _omitEnumNames ? '' : 'ACCOUNT_LOGIN_STATUS_PENDING');
  static const AccountLoginStatus ACCOUNT_LOGIN_STATUS_COMPLETED =
      AccountLoginStatus._(
          2, _omitEnumNames ? '' : 'ACCOUNT_LOGIN_STATUS_COMPLETED');
  static const AccountLoginStatus ACCOUNT_LOGIN_STATUS_FAILED =
      AccountLoginStatus._(
          3, _omitEnumNames ? '' : 'ACCOUNT_LOGIN_STATUS_FAILED');
  static const AccountLoginStatus ACCOUNT_LOGIN_STATUS_CANCELLED =
      AccountLoginStatus._(
          4, _omitEnumNames ? '' : 'ACCOUNT_LOGIN_STATUS_CANCELLED');
  static const AccountLoginStatus ACCOUNT_LOGIN_STATUS_EXPIRED =
      AccountLoginStatus._(
          5, _omitEnumNames ? '' : 'ACCOUNT_LOGIN_STATUS_EXPIRED');

  static const $core.List<AccountLoginStatus> values = <AccountLoginStatus>[
    ACCOUNT_LOGIN_STATUS_UNSPECIFIED,
    ACCOUNT_LOGIN_STATUS_PENDING,
    ACCOUNT_LOGIN_STATUS_COMPLETED,
    ACCOUNT_LOGIN_STATUS_FAILED,
    ACCOUNT_LOGIN_STATUS_CANCELLED,
    ACCOUNT_LOGIN_STATUS_EXPIRED,
  ];

  static final $core.List<AccountLoginStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static AccountLoginStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const AccountLoginStatus._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
