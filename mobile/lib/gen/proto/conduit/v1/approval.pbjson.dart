// This is a generated file - do not edit.
//
// Generated from conduit/v1/approval.proto.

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

@$core.Deprecated('Use approvalKindDescriptor instead')
const ApprovalKind$json = {
  '1': 'ApprovalKind',
  '2': [
    {'1': 'APPROVAL_KIND_UNSPECIFIED', '2': 0},
    {'1': 'APPROVAL_KIND_SHELL_EXEC', '2': 1},
    {'1': 'APPROVAL_KIND_FILE_WRITE', '2': 2},
    {'1': 'APPROVAL_KIND_NETWORK', '2': 3},
    {'1': 'APPROVAL_KIND_MCP_TOOL', '2': 4},
    {'1': 'APPROVAL_KIND_PLAN_REVIEW', '2': 5},
    {'1': 'APPROVAL_KIND_USER_QUESTION', '2': 6},
    {'1': 'APPROVAL_KIND_GENERIC_TOOL', '2': 7},
  ],
};

/// Descriptor for `ApprovalKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List approvalKindDescriptor = $convert.base64Decode(
    'CgxBcHByb3ZhbEtpbmQSHQoZQVBQUk9WQUxfS0lORF9VTlNQRUNJRklFRBAAEhwKGEFQUFJPVk'
    'FMX0tJTkRfU0hFTExfRVhFQxABEhwKGEFQUFJPVkFMX0tJTkRfRklMRV9XUklURRACEhkKFUFQ'
    'UFJPVkFMX0tJTkRfTkVUV09SSxADEhoKFkFQUFJPVkFMX0tJTkRfTUNQX1RPT0wQBBIdChlBUF'
    'BST1ZBTF9LSU5EX1BMQU5fUkVWSUVXEAUSHwobQVBQUk9WQUxfS0lORF9VU0VSX1FVRVNUSU9O'
    'EAYSHgoaQVBQUk9WQUxfS0lORF9HRU5FUklDX1RPT0wQBw==');

@$core.Deprecated('Use riskLevelDescriptor instead')
const RiskLevel$json = {
  '1': 'RiskLevel',
  '2': [
    {'1': 'RISK_LEVEL_UNSPECIFIED', '2': 0},
    {'1': 'RISK_LEVEL_LOW', '2': 1},
    {'1': 'RISK_LEVEL_MEDIUM', '2': 2},
    {'1': 'RISK_LEVEL_HIGH', '2': 3},
    {'1': 'RISK_LEVEL_CRITICAL', '2': 4},
  ],
};

/// Descriptor for `RiskLevel`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List riskLevelDescriptor = $convert.base64Decode(
    'CglSaXNrTGV2ZWwSGgoWUklTS19MRVZFTF9VTlNQRUNJRklFRBAAEhIKDlJJU0tfTEVWRUxfTE'
    '9XEAESFQoRUklTS19MRVZFTF9NRURJVU0QAhITCg9SSVNLX0xFVkVMX0hJR0gQAxIXChNSSVNL'
    'X0xFVkVMX0NSSVRJQ0FMEAQ=');

@$core.Deprecated('Use approvalActionDescriptor instead')
const ApprovalAction$json = {
  '1': 'ApprovalAction',
  '2': [
    {'1': 'APPROVAL_ACTION_UNSPECIFIED', '2': 0},
    {'1': 'APPROVAL_ACTION_APPROVE_ONCE', '2': 1},
    {'1': 'APPROVAL_ACTION_APPROVE_SESSION', '2': 2},
    {'1': 'APPROVAL_ACTION_REJECT', '2': 3},
    {'1': 'APPROVAL_ACTION_EDIT_AND_APPROVE', '2': 4},
    {'1': 'APPROVAL_ACTION_DEFER_TO_DESKTOP', '2': 5},
  ],
};

/// Descriptor for `ApprovalAction`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List approvalActionDescriptor = $convert.base64Decode(
    'Cg5BcHByb3ZhbEFjdGlvbhIfChtBUFBST1ZBTF9BQ1RJT05fVU5TUEVDSUZJRUQQABIgChxBUF'
    'BST1ZBTF9BQ1RJT05fQVBQUk9WRV9PTkNFEAESIwofQVBQUk9WQUxfQUNUSU9OX0FQUFJPVkVf'
    'U0VTU0lPThACEhoKFkFQUFJPVkFMX0FDVElPTl9SRUpFQ1QQAxIkCiBBUFBST1ZBTF9BQ1RJT0'
    '5fRURJVF9BTkRfQVBQUk9WRRAEEiQKIEFQUFJPVkFMX0FDVElPTl9ERUZFUl9UT19ERVNLVE9Q'
    'EAU=');

@$core.Deprecated('Use approvalStateDescriptor instead')
const ApprovalState$json = {
  '1': 'ApprovalState',
  '2': [
    {'1': 'APPROVAL_STATE_UNSPECIFIED', '2': 0},
    {'1': 'APPROVAL_STATE_PENDING', '2': 1},
    {'1': 'APPROVAL_STATE_APPROVED', '2': 2},
    {'1': 'APPROVAL_STATE_REJECTED', '2': 3},
    {'1': 'APPROVAL_STATE_MODIFIED', '2': 4},
    {'1': 'APPROVAL_STATE_TIMED_OUT', '2': 5},
    {'1': 'APPROVAL_STATE_CANCELLED', '2': 6},
    {'1': 'APPROVAL_STATE_DEFERRED_TO_DESKTOP', '2': 7},
  ],
};

/// Descriptor for `ApprovalState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List approvalStateDescriptor = $convert.base64Decode(
    'Cg1BcHByb3ZhbFN0YXRlEh4KGkFQUFJPVkFMX1NUQVRFX1VOU1BFQ0lGSUVEEAASGgoWQVBQUk'
    '9WQUxfU1RBVEVfUEVORElORxABEhsKF0FQUFJPVkFMX1NUQVRFX0FQUFJPVkVEEAISGwoXQVBQ'
    'Uk9WQUxfU1RBVEVfUkVKRUNURUQQAxIbChdBUFBST1ZBTF9TVEFURV9NT0RJRklFRBAEEhwKGE'
    'FQUFJPVkFMX1NUQVRFX1RJTUVEX09VVBAFEhwKGEFQUFJPVkFMX1NUQVRFX0NBTkNFTExFRBAG'
    'EiYKIkFQUFJPVkFMX1NUQVRFX0RFRkVSUkVEX1RPX0RFU0tUT1AQBw==');

@$core.Deprecated('Use approvalDescriptor instead')
const Approval$json = {
  '1': 'Approval',
  '2': [
    {'1': 'approval_id', '3': 1, '4': 1, '5': 9, '10': 'approvalId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'request_seq', '3': 3, '4': 1, '5': 4, '10': 'requestSeq'},
    {'1': 'turn_id', '3': 4, '4': 1, '5': 9, '10': 'turnId'},
    {'1': 'tool_call_id', '3': 5, '4': 1, '5': 9, '10': 'toolCallId'},
    {'1': 'tool_name', '3': 6, '4': 1, '5': 9, '10': 'toolName'},
    {
      '1': 'kind',
      '3': 7,
      '4': 1,
      '5': 14,
      '6': '.conduit.v1.ApprovalKind',
      '10': 'kind'
    },
    {
      '1': 'risk_level',
      '3': 8,
      '4': 1,
      '5': 14,
      '6': '.conduit.v1.RiskLevel',
      '10': 'riskLevel'
    },
    {'1': 'title', '3': 9, '4': 1, '5': 9, '10': 'title'},
    {'1': 'summary', '3': 10, '4': 1, '5': 9, '10': 'summary'},
    {'1': 'command_line', '3': 11, '4': 1, '5': 9, '10': 'commandLine'},
    {'1': 'file_path', '3': 12, '4': 1, '5': 9, '10': 'filePath'},
    {'1': 'detail_json', '3': 13, '4': 1, '5': 9, '10': 'detailJson'},
    {
      '1': 'allowed_actions',
      '3': 14,
      '4': 3,
      '5': 14,
      '6': '.conduit.v1.ApprovalAction',
      '10': 'allowedActions'
    },
    {
      '1': 'state',
      '3': 15,
      '4': 1,
      '5': 14,
      '6': '.conduit.v1.ApprovalState',
      '10': 'state'
    },
    {'1': 'version', '3': 16, '4': 1, '5': 4, '10': 'version'},
    {'1': 'created_at_ms', '3': 17, '4': 1, '5': 3, '10': 'createdAtMs'},
    {'1': 'expires_at_ms', '3': 18, '4': 1, '5': 3, '10': 'expiresAtMs'},
    {'1': 'resolved_at_ms', '3': 19, '4': 1, '5': 3, '10': 'resolvedAtMs'},
    {'1': 'resolved_by', '3': 20, '4': 1, '5': 9, '10': 'resolvedBy'},
    {
      '1': 'resolution_reason',
      '3': 21,
      '4': 1,
      '5': 9,
      '10': 'resolutionReason'
    },
    {
      '1': 'overwrite_args_json',
      '3': 22,
      '4': 1,
      '5': 9,
      '10': 'overwriteArgsJson'
    },
    {
      '1': 'push_cipher_blob_b64',
      '3': 23,
      '4': 1,
      '5': 9,
      '10': 'pushCipherBlobB64'
    },
  ],
};

/// Descriptor for `Approval`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List approvalDescriptor = $convert.base64Decode(
    'CghBcHByb3ZhbBIfCgthcHByb3ZhbF9pZBgBIAEoCVIKYXBwcm92YWxJZBIdCgpzZXNzaW9uX2'
    'lkGAIgASgJUglzZXNzaW9uSWQSHwoLcmVxdWVzdF9zZXEYAyABKARSCnJlcXVlc3RTZXESFwoH'
    'dHVybl9pZBgEIAEoCVIGdHVybklkEiAKDHRvb2xfY2FsbF9pZBgFIAEoCVIKdG9vbENhbGxJZB'
    'IbCgl0b29sX25hbWUYBiABKAlSCHRvb2xOYW1lEiwKBGtpbmQYByABKA4yGC5jb25kdWl0LnYx'
    'LkFwcHJvdmFsS2luZFIEa2luZBI0CgpyaXNrX2xldmVsGAggASgOMhUuY29uZHVpdC52MS5SaX'
    'NrTGV2ZWxSCXJpc2tMZXZlbBIUCgV0aXRsZRgJIAEoCVIFdGl0bGUSGAoHc3VtbWFyeRgKIAEo'
    'CVIHc3VtbWFyeRIhCgxjb21tYW5kX2xpbmUYCyABKAlSC2NvbW1hbmRMaW5lEhsKCWZpbGVfcG'
    'F0aBgMIAEoCVIIZmlsZVBhdGgSHwoLZGV0YWlsX2pzb24YDSABKAlSCmRldGFpbEpzb24SQwoP'
    'YWxsb3dlZF9hY3Rpb25zGA4gAygOMhouY29uZHVpdC52MS5BcHByb3ZhbEFjdGlvblIOYWxsb3'
    'dlZEFjdGlvbnMSLwoFc3RhdGUYDyABKA4yGS5jb25kdWl0LnYxLkFwcHJvdmFsU3RhdGVSBXN0'
    'YXRlEhgKB3ZlcnNpb24YECABKARSB3ZlcnNpb24SIgoNY3JlYXRlZF9hdF9tcxgRIAEoA1ILY3'
    'JlYXRlZEF0TXMSIgoNZXhwaXJlc19hdF9tcxgSIAEoA1ILZXhwaXJlc0F0TXMSJAoOcmVzb2x2'
    'ZWRfYXRfbXMYEyABKANSDHJlc29sdmVkQXRNcxIfCgtyZXNvbHZlZF9ieRgUIAEoCVIKcmVzb2'
    'x2ZWRCeRIrChFyZXNvbHV0aW9uX3JlYXNvbhgVIAEoCVIQcmVzb2x1dGlvblJlYXNvbhIuChNv'
    'dmVyd3JpdGVfYXJnc19qc29uGBYgASgJUhFvdmVyd3JpdGVBcmdzSnNvbhIvChRwdXNoX2NpcG'
    'hlcl9ibG9iX2I2NBgXIAEoCVIRcHVzaENpcGhlckJsb2JCNjQ=');

@$core.Deprecated('Use approvalDecisionDescriptor instead')
const ApprovalDecision$json = {
  '1': 'ApprovalDecision',
  '2': [
    {'1': 'approval_id', '3': 1, '4': 1, '5': 9, '10': 'approvalId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {
      '1': 'action',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.conduit.v1.ApprovalAction',
      '10': 'action'
    },
    {'1': 'expected_version', '3': 4, '4': 1, '5': 4, '10': 'expectedVersion'},
    {'1': 'reason', '3': 5, '4': 1, '5': 9, '10': 'reason'},
    {
      '1': 'overwrite_args_json',
      '3': 6,
      '4': 1,
      '5': 9,
      '10': 'overwriteArgsJson'
    },
    {
      '1': 'permission_overrides',
      '3': 7,
      '4': 3,
      '5': 9,
      '10': 'permissionOverrides'
    },
  ],
};

/// Descriptor for `ApprovalDecision`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List approvalDecisionDescriptor = $convert.base64Decode(
    'ChBBcHByb3ZhbERlY2lzaW9uEh8KC2FwcHJvdmFsX2lkGAEgASgJUgphcHByb3ZhbElkEh0KCn'
    'Nlc3Npb25faWQYAiABKAlSCXNlc3Npb25JZBIyCgZhY3Rpb24YAyABKA4yGi5jb25kdWl0LnYx'
    'LkFwcHJvdmFsQWN0aW9uUgZhY3Rpb24SKQoQZXhwZWN0ZWRfdmVyc2lvbhgEIAEoBFIPZXhwZW'
    'N0ZWRWZXJzaW9uEhYKBnJlYXNvbhgFIAEoCVIGcmVhc29uEi4KE292ZXJ3cml0ZV9hcmdzX2pz'
    'b24YBiABKAlSEW92ZXJ3cml0ZUFyZ3NKc29uEjEKFHBlcm1pc3Npb25fb3ZlcnJpZGVzGAcgAy'
    'gJUhNwZXJtaXNzaW9uT3ZlcnJpZGVz');
