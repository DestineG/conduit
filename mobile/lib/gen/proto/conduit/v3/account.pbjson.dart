// This is a generated file - do not edit.
//
// Generated from conduit/v3/account.proto.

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

@$core.Deprecated('Use accountKindDescriptor instead')
const AccountKind$json = {
  '1': 'AccountKind',
  '2': [
    {'1': 'ACCOUNT_KIND_UNSPECIFIED', '2': 0},
    {'1': 'ACCOUNT_KIND_OAUTH_HOME', '2': 1},
    {'1': 'ACCOUNT_KIND_API_KEY', '2': 2},
    {'1': 'ACCOUNT_KIND_HOST_MANAGED', '2': 3},
  ],
};

/// Descriptor for `AccountKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List accountKindDescriptor = $convert.base64Decode(
    'CgtBY2NvdW50S2luZBIcChhBQ0NPVU5UX0tJTkRfVU5TUEVDSUZJRUQQABIbChdBQ0NPVU5UX0'
    'tJTkRfT0FVVEhfSE9NRRABEhgKFEFDQ09VTlRfS0lORF9BUElfS0VZEAISHQoZQUNDT1VOVF9L'
    'SU5EX0hPU1RfTUFOQUdFRBAD');

@$core.Deprecated('Use accountStateDescriptor instead')
const AccountState$json = {
  '1': 'AccountState',
  '2': [
    {'1': 'ACCOUNT_STATE_UNSPECIFIED', '2': 0},
    {'1': 'ACCOUNT_STATE_READY', '2': 1},
    {'1': 'ACCOUNT_STATE_LOGGING_IN', '2': 2},
    {'1': 'ACCOUNT_STATE_LOGGED_OUT', '2': 3},
    {'1': 'ACCOUNT_STATE_EXPIRED', '2': 4},
    {'1': 'ACCOUNT_STATE_QUOTA_EXHAUSTED', '2': 5},
    {'1': 'ACCOUNT_STATE_ERROR', '2': 6},
    {'1': 'ACCOUNT_STATE_DISABLED', '2': 7},
  ],
};

/// Descriptor for `AccountState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List accountStateDescriptor = $convert.base64Decode(
    'CgxBY2NvdW50U3RhdGUSHQoZQUNDT1VOVF9TVEFURV9VTlNQRUNJRklFRBAAEhcKE0FDQ09VTl'
    'RfU1RBVEVfUkVBRFkQARIcChhBQ0NPVU5UX1NUQVRFX0xPR0dJTkdfSU4QAhIcChhBQ0NPVU5U'
    'X1NUQVRFX0xPR0dFRF9PVVQQAxIZChVBQ0NPVU5UX1NUQVRFX0VYUElSRUQQBBIhCh1BQ0NPVU'
    '5UX1NUQVRFX1FVT1RBX0VYSEFVU1RFRBAFEhcKE0FDQ09VTlRfU1RBVEVfRVJST1IQBhIaChZB'
    'Q0NPVU5UX1NUQVRFX0RJU0FCTEVEEAc=');

@$core.Deprecated('Use accountSwitchModeDescriptor instead')
const AccountSwitchMode$json = {
  '1': 'AccountSwitchMode',
  '2': [
    {'1': 'ACCOUNT_SWITCH_MODE_UNSPECIFIED', '2': 0},
    {'1': 'ACCOUNT_SWITCH_MODE_HOT', '2': 1},
    {'1': 'ACCOUNT_SWITCH_MODE_PORT', '2': 2},
    {'1': 'ACCOUNT_SWITCH_MODE_REBIND', '2': 3},
    {'1': 'ACCOUNT_SWITCH_MODE_HOST_MANAGED', '2': 4},
  ],
};

/// Descriptor for `AccountSwitchMode`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List accountSwitchModeDescriptor = $convert.base64Decode(
    'ChFBY2NvdW50U3dpdGNoTW9kZRIjCh9BQ0NPVU5UX1NXSVRDSF9NT0RFX1VOU1BFQ0lGSUVEEA'
    'ASGwoXQUNDT1VOVF9TV0lUQ0hfTU9ERV9IT1QQARIcChhBQ0NPVU5UX1NXSVRDSF9NT0RFX1BP'
    'UlQQAhIeChpBQ0NPVU5UX1NXSVRDSF9NT0RFX1JFQklORBADEiQKIEFDQ09VTlRfU1dJVENIX0'
    '1PREVfSE9TVF9NQU5BR0VEEAQ=');

@$core.Deprecated('Use accountLoginMethodDescriptor instead')
const AccountLoginMethod$json = {
  '1': 'AccountLoginMethod',
  '2': [
    {'1': 'ACCOUNT_LOGIN_METHOD_UNSPECIFIED', '2': 0},
    {'1': 'ACCOUNT_LOGIN_METHOD_CHATGPT_DEVICE_CODE', '2': 1},
    {'1': 'ACCOUNT_LOGIN_METHOD_API_KEY', '2': 2},
    {'1': 'ACCOUNT_LOGIN_METHOD_BROWSER_OAUTH', '2': 3},
  ],
};

/// Descriptor for `AccountLoginMethod`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List accountLoginMethodDescriptor = $convert.base64Decode(
    'ChJBY2NvdW50TG9naW5NZXRob2QSJAogQUNDT1VOVF9MT0dJTl9NRVRIT0RfVU5TUEVDSUZJRU'
    'QQABIsCihBQ0NPVU5UX0xPR0lOX01FVEhPRF9DSEFUR1BUX0RFVklDRV9DT0RFEAESIAocQUND'
    'T1VOVF9MT0dJTl9NRVRIT0RfQVBJX0tFWRACEiYKIkFDQ09VTlRfTE9HSU5fTUVUSE9EX0JST1'
    'dTRVJfT0FVVEgQAw==');

@$core.Deprecated('Use accountLoginStatusDescriptor instead')
const AccountLoginStatus$json = {
  '1': 'AccountLoginStatus',
  '2': [
    {'1': 'ACCOUNT_LOGIN_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'ACCOUNT_LOGIN_STATUS_PENDING', '2': 1},
    {'1': 'ACCOUNT_LOGIN_STATUS_COMPLETED', '2': 2},
    {'1': 'ACCOUNT_LOGIN_STATUS_FAILED', '2': 3},
    {'1': 'ACCOUNT_LOGIN_STATUS_CANCELLED', '2': 4},
    {'1': 'ACCOUNT_LOGIN_STATUS_EXPIRED', '2': 5},
  ],
};

/// Descriptor for `AccountLoginStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List accountLoginStatusDescriptor = $convert.base64Decode(
    'ChJBY2NvdW50TG9naW5TdGF0dXMSJAogQUNDT1VOVF9MT0dJTl9TVEFUVVNfVU5TUEVDSUZJRU'
    'QQABIgChxBQ0NPVU5UX0xPR0lOX1NUQVRVU19QRU5ESU5HEAESIgoeQUNDT1VOVF9MT0dJTl9T'
    'VEFUVVNfQ09NUExFVEVEEAISHwobQUNDT1VOVF9MT0dJTl9TVEFUVVNfRkFJTEVEEAMSIgoeQU'
    'NDT1VOVF9MT0dJTl9TVEFUVVNfQ0FOQ0VMTEVEEAQSIAocQUNDT1VOVF9MT0dJTl9TVEFUVVNf'
    'RVhQSVJFRBAF');

@$core.Deprecated('Use accountRowDescriptor instead')
const AccountRow$json = {
  '1': 'AccountRow',
  '2': [
    {'1': 'account_id', '3': 1, '4': 1, '5': 9, '10': 'accountId'},
    {'1': 'agent_id', '3': 2, '4': 1, '5': 9, '10': 'agentId'},
    {'1': 'label', '3': 3, '4': 1, '5': 9, '10': 'label'},
    {
      '1': 'kind',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.AccountKind',
      '10': 'kind'
    },
    {
      '1': 'state',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.AccountState',
      '10': 'state'
    },
    {'1': 'state_reason', '3': 6, '4': 1, '5': 9, '10': 'stateReason'},
    {'1': 'plan', '3': 7, '4': 1, '5': 9, '10': 'plan'},
    {'1': 'identity_hint', '3': 8, '4': 1, '5': 9, '10': 'identityHint'},
    {'1': 'is_default', '3': 9, '4': 1, '5': 8, '10': 'isDefault'},
    {
      '1': 'switch_mode',
      '3': 10,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.AccountSwitchMode',
      '10': 'switchMode'
    },
    {'1': 'base_url', '3': 11, '4': 1, '5': 9, '10': 'baseUrl'},
    {'1': 'badge_color', '3': 12, '4': 1, '5': 9, '10': 'badgeColor'},
    {
      '1': 'quota_windows',
      '3': 13,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.QuotaWindow',
      '10': 'quotaWindows'
    },
    {'1': 'as_of_ms', '3': 14, '4': 1, '5': 3, '10': 'asOfMs'},
    {'1': 'stale', '3': 15, '4': 1, '5': 8, '10': 'stale'},
    {'1': 'runtime_active', '3': 16, '4': 1, '5': 8, '10': 'runtimeActive'},
    {'1': 'created_at_ms', '3': 17, '4': 1, '5': 3, '10': 'createdAtMs'},
    {'1': 'updated_at_ms', '3': 18, '4': 1, '5': 3, '10': 'updatedAtMs'},
  ],
};

/// Descriptor for `AccountRow`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List accountRowDescriptor = $convert.base64Decode(
    'CgpBY2NvdW50Um93Eh0KCmFjY291bnRfaWQYASABKAlSCWFjY291bnRJZBIZCghhZ2VudF9pZB'
    'gCIAEoCVIHYWdlbnRJZBIUCgVsYWJlbBgDIAEoCVIFbGFiZWwSKwoEa2luZBgEIAEoDjIXLmNv'
    'bmR1aXQudjMuQWNjb3VudEtpbmRSBGtpbmQSLgoFc3RhdGUYBSABKA4yGC5jb25kdWl0LnYzLk'
    'FjY291bnRTdGF0ZVIFc3RhdGUSIQoMc3RhdGVfcmVhc29uGAYgASgJUgtzdGF0ZVJlYXNvbhIS'
    'CgRwbGFuGAcgASgJUgRwbGFuEiMKDWlkZW50aXR5X2hpbnQYCCABKAlSDGlkZW50aXR5SGludB'
    'IdCgppc19kZWZhdWx0GAkgASgIUglpc0RlZmF1bHQSPgoLc3dpdGNoX21vZGUYCiABKA4yHS5j'
    'b25kdWl0LnYzLkFjY291bnRTd2l0Y2hNb2RlUgpzd2l0Y2hNb2RlEhkKCGJhc2VfdXJsGAsgAS'
    'gJUgdiYXNlVXJsEh8KC2JhZGdlX2NvbG9yGAwgASgJUgpiYWRnZUNvbG9yEjwKDXF1b3RhX3dp'
    'bmRvd3MYDSADKAsyFy5jb25kdWl0LnYzLlF1b3RhV2luZG93UgxxdW90YVdpbmRvd3MSGAoIYX'
    'Nfb2ZfbXMYDiABKANSBmFzT2ZNcxIUCgVzdGFsZRgPIAEoCFIFc3RhbGUSJQoOcnVudGltZV9h'
    'Y3RpdmUYECABKAhSDXJ1bnRpbWVBY3RpdmUSIgoNY3JlYXRlZF9hdF9tcxgRIAEoA1ILY3JlYX'
    'RlZEF0TXMSIgoNdXBkYXRlZF9hdF9tcxgSIAEoA1ILdXBkYXRlZEF0TXM=');

@$core.Deprecated('Use accountLoginChallengeDescriptor instead')
const AccountLoginChallenge$json = {
  '1': 'AccountLoginChallenge',
  '2': [
    {'1': 'login_id', '3': 1, '4': 1, '5': 9, '10': 'loginId'},
    {'1': 'account_id', '3': 2, '4': 1, '5': 9, '10': 'accountId'},
    {
      '1': 'method',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.AccountLoginMethod',
      '10': 'method'
    },
    {
      '1': 'status',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.AccountLoginStatus',
      '10': 'status'
    },
    {'1': 'user_code', '3': 5, '4': 1, '5': 9, '10': 'userCode'},
    {'1': 'verification_url', '3': 6, '4': 1, '5': 9, '10': 'verificationUrl'},
    {'1': 'expires_at_ms', '3': 7, '4': 1, '5': 3, '10': 'expiresAtMs'},
    {'1': 'message', '3': 8, '4': 1, '5': 9, '10': 'message'},
  ],
};

/// Descriptor for `AccountLoginChallenge`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List accountLoginChallengeDescriptor = $convert.base64Decode(
    'ChVBY2NvdW50TG9naW5DaGFsbGVuZ2USGQoIbG9naW5faWQYASABKAlSB2xvZ2luSWQSHQoKYW'
    'Njb3VudF9pZBgCIAEoCVIJYWNjb3VudElkEjYKBm1ldGhvZBgDIAEoDjIeLmNvbmR1aXQudjMu'
    'QWNjb3VudExvZ2luTWV0aG9kUgZtZXRob2QSNgoGc3RhdHVzGAQgASgOMh4uY29uZHVpdC52My'
    '5BY2NvdW50TG9naW5TdGF0dXNSBnN0YXR1cxIbCgl1c2VyX2NvZGUYBSABKAlSCHVzZXJDb2Rl'
    'EikKEHZlcmlmaWNhdGlvbl91cmwYBiABKAlSD3ZlcmlmaWNhdGlvblVybBIiCg1leHBpcmVzX2'
    'F0X21zGAcgASgDUgtleHBpcmVzQXRNcxIYCgdtZXNzYWdlGAggASgJUgdtZXNzYWdl');

@$core.Deprecated('Use accountSwitchSuggestionDescriptor instead')
const AccountSwitchSuggestion$json = {
  '1': 'AccountSwitchSuggestion',
  '2': [
    {'1': 'target_account_id', '3': 1, '4': 1, '5': 9, '10': 'targetAccountId'},
    {
      '1': 'target_account_label',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'targetAccountLabel'
    },
    {'1': 'summary', '3': 3, '4': 1, '5': 9, '10': 'summary'},
    {
      '1': 'remaining_percent',
      '3': 4,
      '4': 1,
      '5': 1,
      '10': 'remainingPercent'
    },
    {'1': 'auto_resume_queue', '3': 5, '4': 1, '5': 8, '10': 'autoResumeQueue'},
  ],
};

/// Descriptor for `AccountSwitchSuggestion`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List accountSwitchSuggestionDescriptor = $convert.base64Decode(
    'ChdBY2NvdW50U3dpdGNoU3VnZ2VzdGlvbhIqChF0YXJnZXRfYWNjb3VudF9pZBgBIAEoCVIPdG'
    'FyZ2V0QWNjb3VudElkEjAKFHRhcmdldF9hY2NvdW50X2xhYmVsGAIgASgJUhJ0YXJnZXRBY2Nv'
    'dW50TGFiZWwSGAoHc3VtbWFyeRgDIAEoCVIHc3VtbWFyeRIrChFyZW1haW5pbmdfcGVyY2VudB'
    'gEIAEoAVIQcmVtYWluaW5nUGVyY2VudBIqChFhdXRvX3Jlc3VtZV9xdWV1ZRgFIAEoCFIPYXV0'
    'b1Jlc3VtZVF1ZXVl');

@$core.Deprecated('Use accountBriefDescriptor instead')
const AccountBrief$json = {
  '1': 'AccountBrief',
  '2': [
    {'1': 'account_id', '3': 1, '4': 1, '5': 9, '10': 'accountId'},
    {'1': 'agent_id', '3': 2, '4': 1, '5': 9, '10': 'agentId'},
    {'1': 'label', '3': 3, '4': 1, '5': 9, '10': 'label'},
    {
      '1': 'state',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.AccountState',
      '10': 'state'
    },
    {'1': 'has_h5_official', '3': 5, '4': 1, '5': 8, '10': 'hasH5Official'},
    {
      '1': 'h5_remaining_percent',
      '3': 6,
      '4': 1,
      '5': 1,
      '10': 'h5RemainingPercent'
    },
    {'1': 'h5_reset_at_ms', '3': 7, '4': 1, '5': 3, '10': 'h5ResetAtMs'},
    {'1': 'h5_local_tokens', '3': 8, '4': 1, '5': 3, '10': 'h5LocalTokens'},
    {'1': 'has_d7_official', '3': 9, '4': 1, '5': 8, '10': 'hasD7Official'},
    {
      '1': 'd7_remaining_percent',
      '3': 10,
      '4': 1,
      '5': 1,
      '10': 'd7RemainingPercent'
    },
    {'1': 'd7_reset_at_ms', '3': 11, '4': 1, '5': 3, '10': 'd7ResetAtMs'},
    {'1': 'd7_local_tokens', '3': 12, '4': 1, '5': 3, '10': 'd7LocalTokens'},
    {'1': 'as_of_ms', '3': 13, '4': 1, '5': 3, '10': 'asOfMs'},
    {'1': 'stale', '3': 14, '4': 1, '5': 8, '10': 'stale'},
  ],
};

/// Descriptor for `AccountBrief`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List accountBriefDescriptor = $convert.base64Decode(
    'CgxBY2NvdW50QnJpZWYSHQoKYWNjb3VudF9pZBgBIAEoCVIJYWNjb3VudElkEhkKCGFnZW50X2'
    'lkGAIgASgJUgdhZ2VudElkEhQKBWxhYmVsGAMgASgJUgVsYWJlbBIuCgVzdGF0ZRgEIAEoDjIY'
    'LmNvbmR1aXQudjMuQWNjb3VudFN0YXRlUgVzdGF0ZRImCg9oYXNfaDVfb2ZmaWNpYWwYBSABKA'
    'hSDWhhc0g1T2ZmaWNpYWwSMAoUaDVfcmVtYWluaW5nX3BlcmNlbnQYBiABKAFSEmg1UmVtYWlu'
    'aW5nUGVyY2VudBIjCg5oNV9yZXNldF9hdF9tcxgHIAEoA1ILaDVSZXNldEF0TXMSJgoPaDVfbG'
    '9jYWxfdG9rZW5zGAggASgDUg1oNUxvY2FsVG9rZW5zEiYKD2hhc19kN19vZmZpY2lhbBgJIAEo'
    'CFINaGFzRDdPZmZpY2lhbBIwChRkN19yZW1haW5pbmdfcGVyY2VudBgKIAEoAVISZDdSZW1haW'
    '5pbmdQZXJjZW50EiMKDmQ3X3Jlc2V0X2F0X21zGAsgASgDUgtkN1Jlc2V0QXRNcxImCg9kN19s'
    'b2NhbF90b2tlbnMYDCABKANSDWQ3TG9jYWxUb2tlbnMSGAoIYXNfb2ZfbXMYDSABKANSBmFzT2'
    'ZNcxIUCgVzdGFsZRgOIAEoCFIFc3RhbGU=');
