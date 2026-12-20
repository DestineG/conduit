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

import 'package:protobuf/protobuf.dart' as $pb;

class SourceKind extends $pb.ProtobufEnum {
  static const SourceKind SOURCE_KIND_UNSPECIFIED =
      SourceKind._(0, _omitEnumNames ? '' : 'SOURCE_KIND_UNSPECIFIED');
  static const SourceKind SOURCE_KIND_STANDARD =
      SourceKind._(1, _omitEnumNames ? '' : 'SOURCE_KIND_STANDARD');
  static const SourceKind SOURCE_KIND_DISCOVERED =
      SourceKind._(2, _omitEnumNames ? '' : 'SOURCE_KIND_DISCOVERED');
  static const SourceKind SOURCE_KIND_CUSTOM =
      SourceKind._(3, _omitEnumNames ? '' : 'SOURCE_KIND_CUSTOM');
  static const SourceKind SOURCE_KIND_HISTORY =
      SourceKind._(4, _omitEnumNames ? '' : 'SOURCE_KIND_HISTORY');

  static const $core.List<SourceKind> values = <SourceKind>[
    SOURCE_KIND_UNSPECIFIED,
    SOURCE_KIND_STANDARD,
    SOURCE_KIND_DISCOVERED,
    SOURCE_KIND_CUSTOM,
    SOURCE_KIND_HISTORY,
  ];

  static final $core.List<SourceKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static SourceKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SourceKind._(super.value, super.name);
}

class ScanState extends $pb.ProtobufEnum {
  static const ScanState SCAN_STATE_UNSPECIFIED =
      ScanState._(0, _omitEnumNames ? '' : 'SCAN_STATE_UNSPECIFIED');
  static const ScanState SCAN_STATE_IDLE =
      ScanState._(1, _omitEnumNames ? '' : 'SCAN_STATE_IDLE');
  static const ScanState SCAN_STATE_PENDING =
      ScanState._(2, _omitEnumNames ? '' : 'SCAN_STATE_PENDING');
  static const ScanState SCAN_STATE_SCANNING =
      ScanState._(3, _omitEnumNames ? '' : 'SCAN_STATE_SCANNING');
  static const ScanState SCAN_STATE_READY =
      ScanState._(4, _omitEnumNames ? '' : 'SCAN_STATE_READY');
  static const ScanState SCAN_STATE_UNAVAILABLE =
      ScanState._(5, _omitEnumNames ? '' : 'SCAN_STATE_UNAVAILABLE');
  static const ScanState SCAN_STATE_ERROR =
      ScanState._(6, _omitEnumNames ? '' : 'SCAN_STATE_ERROR');

  static const $core.List<ScanState> values = <ScanState>[
    SCAN_STATE_UNSPECIFIED,
    SCAN_STATE_IDLE,
    SCAN_STATE_PENDING,
    SCAN_STATE_SCANNING,
    SCAN_STATE_READY,
    SCAN_STATE_UNAVAILABLE,
    SCAN_STATE_ERROR,
  ];

  static final $core.List<ScanState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 6);
  static ScanState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ScanState._(super.value, super.name);
}

class QuotaSignal extends $pb.ProtobufEnum {
  static const QuotaSignal QUOTA_SIGNAL_UNSPECIFIED =
      QuotaSignal._(0, _omitEnumNames ? '' : 'QUOTA_SIGNAL_UNSPECIFIED');
  static const QuotaSignal QUOTA_SIGNAL_DESKTOP_RPC =
      QuotaSignal._(1, _omitEnumNames ? '' : 'QUOTA_SIGNAL_DESKTOP_RPC');
  static const QuotaSignal QUOTA_SIGNAL_DESKTOP_CLI =
      QuotaSignal._(2, _omitEnumNames ? '' : 'QUOTA_SIGNAL_DESKTOP_CLI');
  static const QuotaSignal QUOTA_SIGNAL_ROLLOUT =
      QuotaSignal._(3, _omitEnumNames ? '' : 'QUOTA_SIGNAL_ROLLOUT');
  static const QuotaSignal QUOTA_SIGNAL_LOCAL =
      QuotaSignal._(4, _omitEnumNames ? '' : 'QUOTA_SIGNAL_LOCAL');

  static const $core.List<QuotaSignal> values = <QuotaSignal>[
    QUOTA_SIGNAL_UNSPECIFIED,
    QUOTA_SIGNAL_DESKTOP_RPC,
    QUOTA_SIGNAL_DESKTOP_CLI,
    QUOTA_SIGNAL_ROLLOUT,
    QUOTA_SIGNAL_LOCAL,
  ];

  static final $core.List<QuotaSignal?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static QuotaSignal? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const QuotaSignal._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
