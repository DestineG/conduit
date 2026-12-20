// This is a generated file - do not edit.
//
// Generated from conduit/v3/sources.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports
// ignore_for_file: unused_import

import 'dart:convert' as $convert;
import 'dart:core' as $core;
import 'dart:typed_data' as $typed_data;

@$core.Deprecated('Use sourceKindDescriptor instead')
const SourceKind$json = {
  '1': 'SourceKind',
  '2': [
    {'1': 'SOURCE_KIND_UNSPECIFIED', '2': 0},
    {'1': 'SOURCE_KIND_STANDARD', '2': 1},
    {'1': 'SOURCE_KIND_DISCOVERED', '2': 2},
    {'1': 'SOURCE_KIND_CUSTOM', '2': 3},
    {'1': 'SOURCE_KIND_HISTORY', '2': 4},
  ],
};

/// Descriptor for `SourceKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List sourceKindDescriptor = $convert.base64Decode(
    'CgpTb3VyY2VLaW5kEhsKF1NPVVJDRV9LSU5EX1VOU1BFQ0lGSUVEEAASGAoUU09VUkNFX0tJTk'
    'RfU1RBTkRBUkQQARIaChZTT1VSQ0VfS0lORF9ESVNDT1ZFUkVEEAISFgoSU09VUkNFX0tJTkRf'
    'Q1VTVE9NEAMSFwoTU09VUkNFX0tJTkRfSElTVE9SWRAE');

@$core.Deprecated('Use scanStateDescriptor instead')
const ScanState$json = {
  '1': 'ScanState',
  '2': [
    {'1': 'SCAN_STATE_UNSPECIFIED', '2': 0},
    {'1': 'SCAN_STATE_IDLE', '2': 1},
    {'1': 'SCAN_STATE_PENDING', '2': 2},
    {'1': 'SCAN_STATE_SCANNING', '2': 3},
    {'1': 'SCAN_STATE_READY', '2': 4},
    {'1': 'SCAN_STATE_UNAVAILABLE', '2': 5},
    {'1': 'SCAN_STATE_ERROR', '2': 6},
  ],
};

/// Descriptor for `ScanState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List scanStateDescriptor = $convert.base64Decode(
    'CglTY2FuU3RhdGUSGgoWU0NBTl9TVEFURV9VTlNQRUNJRklFRBAAEhMKD1NDQU5fU1RBVEVfSU'
    'RMRRABEhYKElNDQU5fU1RBVEVfUEVORElORxACEhcKE1NDQU5fU1RBVEVfU0NBTk5JTkcQAxIU'
    'ChBTQ0FOX1NUQVRFX1JFQURZEAQSGgoWU0NBTl9TVEFURV9VTkFWQUlMQUJMRRAFEhQKEFNDQU'
    '5fU1RBVEVfRVJST1IQBg==');

@$core.Deprecated('Use quotaSignalDescriptor instead')
const QuotaSignal$json = {
  '1': 'QuotaSignal',
  '2': [
    {'1': 'QUOTA_SIGNAL_UNSPECIFIED', '2': 0},
    {'1': 'QUOTA_SIGNAL_DESKTOP_RPC', '2': 1},
    {'1': 'QUOTA_SIGNAL_DESKTOP_CLI', '2': 2},
    {'1': 'QUOTA_SIGNAL_ROLLOUT', '2': 3},
    {'1': 'QUOTA_SIGNAL_LOCAL', '2': 4},
  ],
};

/// Descriptor for `QuotaSignal`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List quotaSignalDescriptor = $convert.base64Decode(
    'CgtRdW90YVNpZ25hbBIcChhRVU9UQV9TSUdOQUxfVU5TUEVDSUZJRUQQABIcChhRVU9UQV9TSU'
    'dOQUxfREVTS1RPUF9SUEMQARIcChhRVU9UQV9TSUdOQUxfREVTS1RPUF9DTEkQAhIYChRRVU9U'
    'QV9TSUdOQUxfUk9MTE9VVBADEhYKElFVT1RBX1NJR05BTF9MT0NBTBAE');

@$core.Deprecated('Use dataSourceDescriptor instead')
const DataSource$json = {
  '1': 'DataSource',
  '2': [
    {'1': 'source_id', '3': 1, '4': 1, '5': 9, '10': 'sourceId'},
    {
      '1': 'kind',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.SourceKind',
      '10': 'kind'
    },
    {'1': 'label', '3': 3, '4': 1, '5': 9, '10': 'label'},
    {'1': 'path_hint', '3': 4, '4': 1, '5': 9, '10': 'pathHint'},
    {'1': 'sessions_enabled', '3': 5, '4': 1, '5': 8, '10': 'sessionsEnabled'},
    {'1': 'usage_enabled', '3': 6, '4': 1, '5': 8, '10': 'usageEnabled'},
    {'1': 'read_only', '3': 7, '4': 1, '5': 8, '10': 'readOnly'},
    {'1': 'available', '3': 8, '4': 1, '5': 8, '10': 'available'},
    {
      '1': 'scan_state',
      '3': 9,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.ScanState',
      '10': 'scanState'
    },
    {'1': 'last_scan_ms', '3': 10, '4': 1, '5': 3, '10': 'lastScanMs'},
    {'1': 'error_code', '3': 11, '4': 1, '5': 9, '10': 'errorCode'},
    {'1': 'supports_usage', '3': 12, '4': 1, '5': 8, '10': 'supportsUsage'},
    {
      '1': 'supports_sessions',
      '3': 13,
      '4': 1,
      '5': 8,
      '10': 'supportsSessions'
    },
    {
      '1': 'recent_session_count',
      '3': 14,
      '4': 1,
      '5': 3,
      '10': 'recentSessionCount'
    },
    {'1': 'last_activity_ms', '3': 15, '4': 1, '5': 3, '10': 'lastActivityMs'},
  ],
};

/// Descriptor for `DataSource`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List dataSourceDescriptor = $convert.base64Decode(
    'CgpEYXRhU291cmNlEhsKCXNvdXJjZV9pZBgBIAEoCVIIc291cmNlSWQSKgoEa2luZBgCIAEoDj'
    'IWLmNvbmR1aXQudjMuU291cmNlS2luZFIEa2luZBIUCgVsYWJlbBgDIAEoCVIFbGFiZWwSGwoJ'
    'cGF0aF9oaW50GAQgASgJUghwYXRoSGludBIpChBzZXNzaW9uc19lbmFibGVkGAUgASgIUg9zZX'
    'NzaW9uc0VuYWJsZWQSIwoNdXNhZ2VfZW5hYmxlZBgGIAEoCFIMdXNhZ2VFbmFibGVkEhsKCXJl'
    'YWRfb25seRgHIAEoCFIIcmVhZE9ubHkSHAoJYXZhaWxhYmxlGAggASgIUglhdmFpbGFibGUSNA'
    'oKc2Nhbl9zdGF0ZRgJIAEoDjIVLmNvbmR1aXQudjMuU2NhblN0YXRlUglzY2FuU3RhdGUSIAoM'
    'bGFzdF9zY2FuX21zGAogASgDUgpsYXN0U2Nhbk1zEh0KCmVycm9yX2NvZGUYCyABKAlSCWVycm'
    '9yQ29kZRIlCg5zdXBwb3J0c191c2FnZRgMIAEoCFINc3VwcG9ydHNVc2FnZRIrChFzdXBwb3J0'
    'c19zZXNzaW9ucxgNIAEoCFIQc3VwcG9ydHNTZXNzaW9ucxIwChRyZWNlbnRfc2Vzc2lvbl9jb3'
    'VudBgOIAEoA1IScmVjZW50U2Vzc2lvbkNvdW50EigKEGxhc3RfYWN0aXZpdHlfbXMYDyABKANS'
    'Dmxhc3RBY3Rpdml0eU1z');

@$core.Deprecated('Use agentSourcesDescriptor instead')
const AgentSources$json = {
  '1': 'AgentSources',
  '2': [
    {'1': 'agent_id', '3': 1, '4': 1, '5': 9, '10': 'agentId'},
    {'1': 'config_rev', '3': 2, '4': 1, '5': 4, '10': 'configRev'},
    {
      '1': 'sources',
      '3': 3,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.DataSource',
      '10': 'sources'
    },
    {'1': 'usage_rev', '3': 4, '4': 1, '5': 4, '10': 'usageRev'},
  ],
};

/// Descriptor for `AgentSources`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List agentSourcesDescriptor = $convert.base64Decode(
    'CgxBZ2VudFNvdXJjZXMSGQoIYWdlbnRfaWQYASABKAlSB2FnZW50SWQSHQoKY29uZmlnX3Jldh'
    'gCIAEoBFIJY29uZmlnUmV2EjAKB3NvdXJjZXMYAyADKAsyFi5jb25kdWl0LnYzLkRhdGFTb3Vy'
    'Y2VSB3NvdXJjZXMSGwoJdXNhZ2VfcmV2GAQgASgEUgh1c2FnZVJldg==');

@$core.Deprecated('Use sourceSelectionDescriptor instead')
const SourceSelection$json = {
  '1': 'SourceSelection',
  '2': [
    {'1': 'source_id', '3': 1, '4': 1, '5': 9, '10': 'sourceId'},
    {'1': 'sessions_enabled', '3': 2, '4': 1, '5': 8, '10': 'sessionsEnabled'},
    {'1': 'usage_enabled', '3': 3, '4': 1, '5': 8, '10': 'usageEnabled'},
  ],
};

/// Descriptor for `SourceSelection`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sourceSelectionDescriptor = $convert.base64Decode(
    'Cg9Tb3VyY2VTZWxlY3Rpb24SGwoJc291cmNlX2lkGAEgASgJUghzb3VyY2VJZBIpChBzZXNzaW'
    '9uc19lbmFibGVkGAIgASgIUg9zZXNzaW9uc0VuYWJsZWQSIwoNdXNhZ2VfZW5hYmxlZBgDIAEo'
    'CFIMdXNhZ2VFbmFibGVk');

@$core.Deprecated('Use customSourceDescriptor instead')
const CustomSource$json = {
  '1': 'CustomSource',
  '2': [
    {'1': 'root', '3': 1, '4': 1, '5': 9, '10': 'root'},
    {'1': 'label', '3': 2, '4': 1, '5': 9, '10': 'label'},
    {'1': 'sessions_enabled', '3': 3, '4': 1, '5': 8, '10': 'sessionsEnabled'},
    {'1': 'usage_enabled', '3': 4, '4': 1, '5': 8, '10': 'usageEnabled'},
  ],
};

/// Descriptor for `CustomSource`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List customSourceDescriptor = $convert.base64Decode(
    'CgxDdXN0b21Tb3VyY2USEgoEcm9vdBgBIAEoCVIEcm9vdBIUCgVsYWJlbBgCIAEoCVIFbGFiZW'
    'wSKQoQc2Vzc2lvbnNfZW5hYmxlZBgDIAEoCFIPc2Vzc2lvbnNFbmFibGVkEiMKDXVzYWdlX2Vu'
    'YWJsZWQYBCABKAhSDHVzYWdlRW5hYmxlZA==');

@$core.Deprecated('Use agentQuotaDescriptor instead')
const AgentQuota$json = {
  '1': 'AgentQuota',
  '2': [
    {
      '1': 'windows',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.QuotaWindow',
      '10': 'windows'
    },
    {
      '1': 'signal',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.QuotaSignal',
      '10': 'signal'
    },
    {'1': 'source_id', '3': 3, '4': 1, '5': 9, '10': 'sourceId'},
    {'1': 'source_label', '3': 4, '4': 1, '5': 9, '10': 'sourceLabel'},
    {'1': 'observed_ms', '3': 5, '4': 1, '5': 3, '10': 'observedMs'},
    {'1': 'stale', '3': 6, '4': 1, '5': 8, '10': 'stale'},
    {'1': 'status_code', '3': 7, '4': 1, '5': 9, '10': 'statusCode'},
    {'1': 'source_note', '3': 8, '4': 1, '5': 9, '10': 'sourceNote'},
  ],
};

/// Descriptor for `AgentQuota`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List agentQuotaDescriptor = $convert.base64Decode(
    'CgpBZ2VudFF1b3RhEjEKB3dpbmRvd3MYASADKAsyFy5jb25kdWl0LnYzLlF1b3RhV2luZG93Ug'
    'd3aW5kb3dzEi8KBnNpZ25hbBgCIAEoDjIXLmNvbmR1aXQudjMuUXVvdGFTaWduYWxSBnNpZ25h'
    'bBIbCglzb3VyY2VfaWQYAyABKAlSCHNvdXJjZUlkEiEKDHNvdXJjZV9sYWJlbBgEIAEoCVILc2'
    '91cmNlTGFiZWwSHwoLb2JzZXJ2ZWRfbXMYBSABKANSCm9ic2VydmVkTXMSFAoFc3RhbGUYBiAB'
    'KAhSBXN0YWxlEh8KC3N0YXR1c19jb2RlGAcgASgJUgpzdGF0dXNDb2RlEh8KC3NvdXJjZV9ub3'
    'RlGAggASgJUgpzb3VyY2VOb3Rl');
