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

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;

import 'account.pbenum.dart';
import 'control.pb.dart' as $0;

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'account.pbenum.dart';

/// AccountRow is the authoritative client-ready projection of one compute account profile.
class AccountRow extends $pb.GeneratedMessage {
  factory AccountRow({
    $core.String? accountId,
    $core.String? agentId,
    $core.String? label,
    AccountKind? kind,
    AccountState? state,
    $core.String? stateReason,
    $core.String? plan,
    $core.String? identityHint,
    $core.bool? isDefault,
    AccountSwitchMode? switchMode,
    $core.String? baseUrl,
    $core.String? badgeColor,
    $core.Iterable<$0.QuotaWindow>? quotaWindows,
    $fixnum.Int64? asOfMs,
    $core.bool? stale,
    $core.bool? runtimeActive,
    $fixnum.Int64? createdAtMs,
    $fixnum.Int64? updatedAtMs,
  }) {
    final result = AccountRow._();
    if (accountId != null) result.accountId = accountId;
    if (agentId != null) result.agentId = agentId;
    if (label != null) result.label = label;
    if (kind != null) result.kind = kind;
    if (state != null) result.state = state;
    if (stateReason != null) result.stateReason = stateReason;
    if (plan != null) result.plan = plan;
    if (identityHint != null) result.identityHint = identityHint;
    if (isDefault != null) result.isDefault = isDefault;
    if (switchMode != null) result.switchMode = switchMode;
    if (baseUrl != null) result.baseUrl = baseUrl;
    if (badgeColor != null) result.badgeColor = badgeColor;
    if (quotaWindows != null) result.quotaWindows.addAll(quotaWindows);
    if (asOfMs != null) result.asOfMs = asOfMs;
    if (stale != null) result.stale = stale;
    if (runtimeActive != null) result.runtimeActive = runtimeActive;
    if (createdAtMs != null) result.createdAtMs = createdAtMs;
    if (updatedAtMs != null) result.updatedAtMs = updatedAtMs;
    return result;
  }

  AccountRow._();

  factory AccountRow.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AccountRow()..mergeFromBuffer(data, registry);
  factory AccountRow.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AccountRow()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AccountRow',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AccountRow.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'accountId')
    ..aOS(2, _omitFieldNames ? '' : 'agentId')
    ..aOS(3, _omitFieldNames ? '' : 'label')
    ..aE<AccountKind>(4, _omitFieldNames ? '' : 'kind',
        enumValues: AccountKind.values)
    ..aE<AccountState>(5, _omitFieldNames ? '' : 'state',
        enumValues: AccountState.values)
    ..aOS(6, _omitFieldNames ? '' : 'stateReason')
    ..aOS(7, _omitFieldNames ? '' : 'plan')
    ..aOS(8, _omitFieldNames ? '' : 'identityHint')
    ..aOB(9, _omitFieldNames ? '' : 'isDefault')
    ..aE<AccountSwitchMode>(10, _omitFieldNames ? '' : 'switchMode',
        enumValues: AccountSwitchMode.values)
    ..aOS(11, _omitFieldNames ? '' : 'baseUrl')
    ..aOS(12, _omitFieldNames ? '' : 'badgeColor')
    ..pPM<$0.QuotaWindow>(13, _omitFieldNames ? '' : 'quotaWindows',
        subBuilder: $0.QuotaWindow.$_createMessage)
    ..aInt64(14, _omitFieldNames ? '' : 'asOfMs')
    ..aOB(15, _omitFieldNames ? '' : 'stale')
    ..aOB(16, _omitFieldNames ? '' : 'runtimeActive')
    ..aInt64(17, _omitFieldNames ? '' : 'createdAtMs')
    ..aInt64(18, _omitFieldNames ? '' : 'updatedAtMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AccountRow clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AccountRow copyWith(void Function(AccountRow) updates) =>
      super.copyWith((message) => updates(message as AccountRow)) as AccountRow;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AccountRow() / AccountRow.new instead')
  static AccountRow create() => AccountRow._();
  static $pb.GeneratedMessage $_createMessage() => AccountRow._();
  @$core.override
  AccountRow createEmptyInstance() => AccountRow._();
  @$core.pragma('dart2js:noInline')
  static AccountRow getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AccountRow>(AccountRow.$_createMessage);
  static AccountRow? _defaultInstance;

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
  AccountKind get kind => $_getN(3);
  @$pb.TagNumber(4)
  set kind(AccountKind value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasKind() => $_has(3);
  @$pb.TagNumber(4)
  void clearKind() => $_clearField(4);

  @$pb.TagNumber(5)
  AccountState get state => $_getN(4);
  @$pb.TagNumber(5)
  set state(AccountState value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasState() => $_has(4);
  @$pb.TagNumber(5)
  void clearState() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get stateReason => $_getSZ(5);
  @$pb.TagNumber(6)
  set stateReason($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasStateReason() => $_has(5);
  @$pb.TagNumber(6)
  void clearStateReason() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get plan => $_getSZ(6);
  @$pb.TagNumber(7)
  set plan($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasPlan() => $_has(6);
  @$pb.TagNumber(7)
  void clearPlan() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get identityHint => $_getSZ(7);
  @$pb.TagNumber(8)
  set identityHint($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasIdentityHint() => $_has(7);
  @$pb.TagNumber(8)
  void clearIdentityHint() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.bool get isDefault => $_getBF(8);
  @$pb.TagNumber(9)
  set isDefault($core.bool value) => $_setBool(8, value);
  @$pb.TagNumber(9)
  $core.bool hasIsDefault() => $_has(8);
  @$pb.TagNumber(9)
  void clearIsDefault() => $_clearField(9);

  @$pb.TagNumber(10)
  AccountSwitchMode get switchMode => $_getN(9);
  @$pb.TagNumber(10)
  set switchMode(AccountSwitchMode value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasSwitchMode() => $_has(9);
  @$pb.TagNumber(10)
  void clearSwitchMode() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.String get baseUrl => $_getSZ(10);
  @$pb.TagNumber(11)
  set baseUrl($core.String value) => $_setString(10, value);
  @$pb.TagNumber(11)
  $core.bool hasBaseUrl() => $_has(10);
  @$pb.TagNumber(11)
  void clearBaseUrl() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.String get badgeColor => $_getSZ(11);
  @$pb.TagNumber(12)
  set badgeColor($core.String value) => $_setString(11, value);
  @$pb.TagNumber(12)
  $core.bool hasBadgeColor() => $_has(11);
  @$pb.TagNumber(12)
  void clearBadgeColor() => $_clearField(12);

  @$pb.TagNumber(13)
  $pb.PbList<$0.QuotaWindow> get quotaWindows => $_getList(12);

  @$pb.TagNumber(14)
  $fixnum.Int64 get asOfMs => $_getI64(13);
  @$pb.TagNumber(14)
  set asOfMs($fixnum.Int64 value) => $_setInt64(13, value);
  @$pb.TagNumber(14)
  $core.bool hasAsOfMs() => $_has(13);
  @$pb.TagNumber(14)
  void clearAsOfMs() => $_clearField(14);

  @$pb.TagNumber(15)
  $core.bool get stale => $_getBF(14);
  @$pb.TagNumber(15)
  set stale($core.bool value) => $_setBool(14, value);
  @$pb.TagNumber(15)
  $core.bool hasStale() => $_has(14);
  @$pb.TagNumber(15)
  void clearStale() => $_clearField(15);

  @$pb.TagNumber(16)
  $core.bool get runtimeActive => $_getBF(15);
  @$pb.TagNumber(16)
  set runtimeActive($core.bool value) => $_setBool(15, value);
  @$pb.TagNumber(16)
  $core.bool hasRuntimeActive() => $_has(15);
  @$pb.TagNumber(16)
  void clearRuntimeActive() => $_clearField(16);

  @$pb.TagNumber(17)
  $fixnum.Int64 get createdAtMs => $_getI64(16);
  @$pb.TagNumber(17)
  set createdAtMs($fixnum.Int64 value) => $_setInt64(16, value);
  @$pb.TagNumber(17)
  $core.bool hasCreatedAtMs() => $_has(16);
  @$pb.TagNumber(17)
  void clearCreatedAtMs() => $_clearField(17);

  @$pb.TagNumber(18)
  $fixnum.Int64 get updatedAtMs => $_getI64(17);
  @$pb.TagNumber(18)
  set updatedAtMs($fixnum.Int64 value) => $_setInt64(17, value);
  @$pb.TagNumber(18)
  $core.bool hasUpdatedAtMs() => $_has(17);
  @$pb.TagNumber(18)
  void clearUpdatedAtMs() => $_clearField(18);
}

/// AccountLoginChallenge carries device-code or browser OAuth instructions to thin clients.
class AccountLoginChallenge extends $pb.GeneratedMessage {
  factory AccountLoginChallenge({
    $core.String? loginId,
    $core.String? accountId,
    AccountLoginMethod? method,
    AccountLoginStatus? status,
    $core.String? userCode,
    $core.String? verificationUrl,
    $fixnum.Int64? expiresAtMs,
    $core.String? message,
  }) {
    final result = AccountLoginChallenge._();
    if (loginId != null) result.loginId = loginId;
    if (accountId != null) result.accountId = accountId;
    if (method != null) result.method = method;
    if (status != null) result.status = status;
    if (userCode != null) result.userCode = userCode;
    if (verificationUrl != null) result.verificationUrl = verificationUrl;
    if (expiresAtMs != null) result.expiresAtMs = expiresAtMs;
    if (message != null) result.message = message;
    return result;
  }

  AccountLoginChallenge._();

  factory AccountLoginChallenge.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AccountLoginChallenge()..mergeFromBuffer(data, registry);
  factory AccountLoginChallenge.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AccountLoginChallenge()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AccountLoginChallenge',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AccountLoginChallenge.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'loginId')
    ..aOS(2, _omitFieldNames ? '' : 'accountId')
    ..aE<AccountLoginMethod>(3, _omitFieldNames ? '' : 'method',
        enumValues: AccountLoginMethod.values)
    ..aE<AccountLoginStatus>(4, _omitFieldNames ? '' : 'status',
        enumValues: AccountLoginStatus.values)
    ..aOS(5, _omitFieldNames ? '' : 'userCode')
    ..aOS(6, _omitFieldNames ? '' : 'verificationUrl')
    ..aInt64(7, _omitFieldNames ? '' : 'expiresAtMs')
    ..aOS(8, _omitFieldNames ? '' : 'message')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AccountLoginChallenge clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AccountLoginChallenge copyWith(
          void Function(AccountLoginChallenge) updates) =>
      super.copyWith((message) => updates(message as AccountLoginChallenge))
          as AccountLoginChallenge;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AccountLoginChallenge() / AccountLoginChallenge.new instead')
  static AccountLoginChallenge create() => AccountLoginChallenge._();
  static $pb.GeneratedMessage $_createMessage() => AccountLoginChallenge._();
  @$core.override
  AccountLoginChallenge createEmptyInstance() => AccountLoginChallenge._();
  @$core.pragma('dart2js:noInline')
  static AccountLoginChallenge getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AccountLoginChallenge>(
          AccountLoginChallenge.$_createMessage);
  static AccountLoginChallenge? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get loginId => $_getSZ(0);
  @$pb.TagNumber(1)
  set loginId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasLoginId() => $_has(0);
  @$pb.TagNumber(1)
  void clearLoginId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get accountId => $_getSZ(1);
  @$pb.TagNumber(2)
  set accountId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAccountId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAccountId() => $_clearField(2);

  @$pb.TagNumber(3)
  AccountLoginMethod get method => $_getN(2);
  @$pb.TagNumber(3)
  set method(AccountLoginMethod value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasMethod() => $_has(2);
  @$pb.TagNumber(3)
  void clearMethod() => $_clearField(3);

  @$pb.TagNumber(4)
  AccountLoginStatus get status => $_getN(3);
  @$pb.TagNumber(4)
  set status(AccountLoginStatus value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasStatus() => $_has(3);
  @$pb.TagNumber(4)
  void clearStatus() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get userCode => $_getSZ(4);
  @$pb.TagNumber(5)
  set userCode($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasUserCode() => $_has(4);
  @$pb.TagNumber(5)
  void clearUserCode() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get verificationUrl => $_getSZ(5);
  @$pb.TagNumber(6)
  set verificationUrl($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasVerificationUrl() => $_has(5);
  @$pb.TagNumber(6)
  void clearVerificationUrl() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get expiresAtMs => $_getI64(6);
  @$pb.TagNumber(7)
  set expiresAtMs($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasExpiresAtMs() => $_has(6);
  @$pb.TagNumber(7)
  void clearExpiresAtMs() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get message => $_getSZ(7);
  @$pb.TagNumber(8)
  set message($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasMessage() => $_has(7);
  @$pb.TagNumber(8)
  void clearMessage() => $_clearField(8);
}

/// AccountSwitchSuggestion recommends a healthy fallback account (e.g. on 5h quota exhaustion)
/// so clients can render a one-tap switch trigger without client-side heuristics.
class AccountSwitchSuggestion extends $pb.GeneratedMessage {
  factory AccountSwitchSuggestion({
    $core.String? targetAccountId,
    $core.String? targetAccountLabel,
    $core.String? summary,
    $core.double? remainingPercent,
    $core.bool? autoResumeQueue,
  }) {
    final result = AccountSwitchSuggestion._();
    if (targetAccountId != null) result.targetAccountId = targetAccountId;
    if (targetAccountLabel != null)
      result.targetAccountLabel = targetAccountLabel;
    if (summary != null) result.summary = summary;
    if (remainingPercent != null) result.remainingPercent = remainingPercent;
    if (autoResumeQueue != null) result.autoResumeQueue = autoResumeQueue;
    return result;
  }

  AccountSwitchSuggestion._();

  factory AccountSwitchSuggestion.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AccountSwitchSuggestion()..mergeFromBuffer(data, registry);
  factory AccountSwitchSuggestion.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AccountSwitchSuggestion()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AccountSwitchSuggestion',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AccountSwitchSuggestion.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'targetAccountId')
    ..aOS(2, _omitFieldNames ? '' : 'targetAccountLabel')
    ..aOS(3, _omitFieldNames ? '' : 'summary')
    ..aD(4, _omitFieldNames ? '' : 'remainingPercent')
    ..aOB(5, _omitFieldNames ? '' : 'autoResumeQueue')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AccountSwitchSuggestion clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AccountSwitchSuggestion copyWith(
          void Function(AccountSwitchSuggestion) updates) =>
      super.copyWith((message) => updates(message as AccountSwitchSuggestion))
          as AccountSwitchSuggestion;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AccountSwitchSuggestion() / AccountSwitchSuggestion.new instead')
  static AccountSwitchSuggestion create() => AccountSwitchSuggestion._();
  static $pb.GeneratedMessage $_createMessage() => AccountSwitchSuggestion._();
  @$core.override
  AccountSwitchSuggestion createEmptyInstance() => AccountSwitchSuggestion._();
  @$core.pragma('dart2js:noInline')
  static AccountSwitchSuggestion getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AccountSwitchSuggestion>(
          AccountSwitchSuggestion.$_createMessage);
  static AccountSwitchSuggestion? _defaultInstance;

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
  $core.String get summary => $_getSZ(2);
  @$pb.TagNumber(3)
  set summary($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSummary() => $_has(2);
  @$pb.TagNumber(3)
  void clearSummary() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.double get remainingPercent => $_getN(3);
  @$pb.TagNumber(4)
  set remainingPercent($core.double value) => $_setDouble(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRemainingPercent() => $_has(3);
  @$pb.TagNumber(4)
  void clearRemainingPercent() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get autoResumeQueue => $_getBF(4);
  @$pb.TagNumber(5)
  set autoResumeQueue($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAutoResumeQueue() => $_has(4);
  @$pb.TagNumber(5)
  void clearAutoResumeQueue() => $_clearField(5);
}

/// AccountBrief is a compact per-account quota digest embedded in HostSummary for widgets and trays.
class AccountBrief extends $pb.GeneratedMessage {
  factory AccountBrief({
    $core.String? accountId,
    $core.String? agentId,
    $core.String? label,
    AccountState? state,
    $core.bool? hasH5Official,
    $core.double? h5RemainingPercent,
    $fixnum.Int64? h5ResetAtMs,
    $fixnum.Int64? h5LocalTokens,
    $core.bool? hasD7Official,
    $core.double? d7RemainingPercent,
    $fixnum.Int64? d7ResetAtMs,
    $fixnum.Int64? d7LocalTokens,
    $fixnum.Int64? asOfMs,
    $core.bool? stale,
  }) {
    final result = AccountBrief._();
    if (accountId != null) result.accountId = accountId;
    if (agentId != null) result.agentId = agentId;
    if (label != null) result.label = label;
    if (state != null) result.state = state;
    if (hasH5Official != null) result.hasH5Official = hasH5Official;
    if (h5RemainingPercent != null)
      result.h5RemainingPercent = h5RemainingPercent;
    if (h5ResetAtMs != null) result.h5ResetAtMs = h5ResetAtMs;
    if (h5LocalTokens != null) result.h5LocalTokens = h5LocalTokens;
    if (hasD7Official != null) result.hasD7Official = hasD7Official;
    if (d7RemainingPercent != null)
      result.d7RemainingPercent = d7RemainingPercent;
    if (d7ResetAtMs != null) result.d7ResetAtMs = d7ResetAtMs;
    if (d7LocalTokens != null) result.d7LocalTokens = d7LocalTokens;
    if (asOfMs != null) result.asOfMs = asOfMs;
    if (stale != null) result.stale = stale;
    return result;
  }

  AccountBrief._();

  factory AccountBrief.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AccountBrief()..mergeFromBuffer(data, registry);
  factory AccountBrief.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AccountBrief()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AccountBrief',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v3'),
      createEmptyInstance: AccountBrief.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'accountId')
    ..aOS(2, _omitFieldNames ? '' : 'agentId')
    ..aOS(3, _omitFieldNames ? '' : 'label')
    ..aE<AccountState>(4, _omitFieldNames ? '' : 'state',
        enumValues: AccountState.values)
    ..aOB(5, _omitFieldNames ? '' : 'hasH5Official')
    ..aD(6, _omitFieldNames ? '' : 'h5RemainingPercent')
    ..aInt64(7, _omitFieldNames ? '' : 'h5ResetAtMs')
    ..aInt64(8, _omitFieldNames ? '' : 'h5LocalTokens')
    ..aOB(9, _omitFieldNames ? '' : 'hasD7Official')
    ..aD(10, _omitFieldNames ? '' : 'd7RemainingPercent')
    ..aInt64(11, _omitFieldNames ? '' : 'd7ResetAtMs')
    ..aInt64(12, _omitFieldNames ? '' : 'd7LocalTokens')
    ..aInt64(13, _omitFieldNames ? '' : 'asOfMs')
    ..aOB(14, _omitFieldNames ? '' : 'stale')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AccountBrief clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AccountBrief copyWith(void Function(AccountBrief) updates) =>
      super.copyWith((message) => updates(message as AccountBrief))
          as AccountBrief;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AccountBrief() / AccountBrief.new instead')
  static AccountBrief create() => AccountBrief._();
  static $pb.GeneratedMessage $_createMessage() => AccountBrief._();
  @$core.override
  AccountBrief createEmptyInstance() => AccountBrief._();
  @$core.pragma('dart2js:noInline')
  static AccountBrief getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<AccountBrief>(
          AccountBrief.$_createMessage);
  static AccountBrief? _defaultInstance;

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
  AccountState get state => $_getN(3);
  @$pb.TagNumber(4)
  set state(AccountState value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasState() => $_has(3);
  @$pb.TagNumber(4)
  void clearState() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get hasH5Official => $_getBF(4);
  @$pb.TagNumber(5)
  set hasH5Official($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasHasH5Official() => $_has(4);
  @$pb.TagNumber(5)
  void clearHasH5Official() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.double get h5RemainingPercent => $_getN(5);
  @$pb.TagNumber(6)
  set h5RemainingPercent($core.double value) => $_setDouble(5, value);
  @$pb.TagNumber(6)
  $core.bool hasH5RemainingPercent() => $_has(5);
  @$pb.TagNumber(6)
  void clearH5RemainingPercent() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get h5ResetAtMs => $_getI64(6);
  @$pb.TagNumber(7)
  set h5ResetAtMs($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasH5ResetAtMs() => $_has(6);
  @$pb.TagNumber(7)
  void clearH5ResetAtMs() => $_clearField(7);

  @$pb.TagNumber(8)
  $fixnum.Int64 get h5LocalTokens => $_getI64(7);
  @$pb.TagNumber(8)
  set h5LocalTokens($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasH5LocalTokens() => $_has(7);
  @$pb.TagNumber(8)
  void clearH5LocalTokens() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.bool get hasD7Official => $_getBF(8);
  @$pb.TagNumber(9)
  set hasD7Official($core.bool value) => $_setBool(8, value);
  @$pb.TagNumber(9)
  $core.bool hasHasD7Official() => $_has(8);
  @$pb.TagNumber(9)
  void clearHasD7Official() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.double get d7RemainingPercent => $_getN(9);
  @$pb.TagNumber(10)
  set d7RemainingPercent($core.double value) => $_setDouble(9, value);
  @$pb.TagNumber(10)
  $core.bool hasD7RemainingPercent() => $_has(9);
  @$pb.TagNumber(10)
  void clearD7RemainingPercent() => $_clearField(10);

  @$pb.TagNumber(11)
  $fixnum.Int64 get d7ResetAtMs => $_getI64(10);
  @$pb.TagNumber(11)
  set d7ResetAtMs($fixnum.Int64 value) => $_setInt64(10, value);
  @$pb.TagNumber(11)
  $core.bool hasD7ResetAtMs() => $_has(10);
  @$pb.TagNumber(11)
  void clearD7ResetAtMs() => $_clearField(11);

  @$pb.TagNumber(12)
  $fixnum.Int64 get d7LocalTokens => $_getI64(11);
  @$pb.TagNumber(12)
  set d7LocalTokens($fixnum.Int64 value) => $_setInt64(11, value);
  @$pb.TagNumber(12)
  $core.bool hasD7LocalTokens() => $_has(11);
  @$pb.TagNumber(12)
  void clearD7LocalTokens() => $_clearField(12);

  @$pb.TagNumber(13)
  $fixnum.Int64 get asOfMs => $_getI64(12);
  @$pb.TagNumber(13)
  set asOfMs($fixnum.Int64 value) => $_setInt64(12, value);
  @$pb.TagNumber(13)
  $core.bool hasAsOfMs() => $_has(12);
  @$pb.TagNumber(13)
  void clearAsOfMs() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.bool get stale => $_getBF(13);
  @$pb.TagNumber(14)
  set stale($core.bool value) => $_setBool(13, value);
  @$pb.TagNumber(14)
  $core.bool hasStale() => $_has(13);
  @$pb.TagNumber(14)
  void clearStale() => $_clearField(14);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
