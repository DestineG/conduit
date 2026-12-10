// This is a generated file - do not edit.
//
// Generated from conduit/v1/command.proto.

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

@$core.Deprecated('Use errorCodeDescriptor instead')
const ErrorCode$json = {
  '1': 'ErrorCode',
  '2': [
    {'1': 'ERROR_CODE_UNSPECIFIED', '2': 0},
    {'1': 'ERROR_CODE_INVALID_ARGUMENT', '2': 1},
    {'1': 'ERROR_CODE_UNAUTHORIZED', '2': 2},
    {'1': 'ERROR_CODE_FORBIDDEN', '2': 3},
    {'1': 'ERROR_CODE_NOT_FOUND', '2': 4},
    {'1': 'ERROR_CODE_CONFLICT', '2': 5},
    {'1': 'ERROR_CODE_UNSUPPORTED_CAPABILITY', '2': 6},
    {'1': 'ERROR_CODE_RATE_LIMITED', '2': 7},
    {'1': 'ERROR_CODE_INTERNAL', '2': 8},
    {'1': 'ERROR_CODE_AGENT_UNAVAILABLE', '2': 9},
    {'1': 'ERROR_CODE_TIMEOUT', '2': 10},
  ],
};

/// Descriptor for `ErrorCode`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List errorCodeDescriptor = $convert.base64Decode(
    'CglFcnJvckNvZGUSGgoWRVJST1JfQ09ERV9VTlNQRUNJRklFRBAAEh8KG0VSUk9SX0NPREVfSU'
    '5WQUxJRF9BUkdVTUVOVBABEhsKF0VSUk9SX0NPREVfVU5BVVRIT1JJWkVEEAISGAoURVJST1Jf'
    'Q09ERV9GT1JCSURERU4QAxIYChRFUlJPUl9DT0RFX05PVF9GT1VORBAEEhcKE0VSUk9SX0NPRE'
    'VfQ09ORkxJQ1QQBRIlCiFFUlJPUl9DT0RFX1VOU1VQUE9SVEVEX0NBUEFCSUxJVFkQBhIbChdF'
    'UlJPUl9DT0RFX1JBVEVfTElNSVRFRBAHEhcKE0VSUk9SX0NPREVfSU5URVJOQUwQCBIgChxFUl'
    'JPUl9DT0RFX0FHRU5UX1VOQVZBSUxBQkxFEAkSFgoSRVJST1JfQ09ERV9USU1FT1VUEAo=');

@$core.Deprecated('Use protocolErrorDescriptor instead')
const ProtocolError$json = {
  '1': 'ProtocolError',
  '2': [
    {
      '1': 'code',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.conduit.v1.ErrorCode',
      '10': 'code'
    },
    {'1': 'message', '3': 2, '4': 1, '5': 9, '10': 'message'},
    {'1': 'retryable', '3': 3, '4': 1, '5': 8, '10': 'retryable'},
    {'1': 'detail_json', '3': 4, '4': 1, '5': 9, '10': 'detailJson'},
  ],
};

/// Descriptor for `ProtocolError`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List protocolErrorDescriptor = $convert.base64Decode(
    'Cg1Qcm90b2NvbEVycm9yEikKBGNvZGUYASABKA4yFS5jb25kdWl0LnYxLkVycm9yQ29kZVIEY2'
    '9kZRIYCgdtZXNzYWdlGAIgASgJUgdtZXNzYWdlEhwKCXJldHJ5YWJsZRgDIAEoCFIJcmV0cnlh'
    'YmxlEh8KC2RldGFpbF9qc29uGAQgASgJUgpkZXRhaWxKc29u');

@$core.Deprecated('Use listSessionsRequestDescriptor instead')
const ListSessionsRequest$json = {
  '1': 'ListSessionsRequest',
  '2': [
    {'1': 'include_archived', '3': 1, '4': 1, '5': 8, '10': 'includeArchived'},
    {'1': 'agent_id_filter', '3': 2, '4': 1, '5': 9, '10': 'agentIdFilter'},
    {'1': 'page_size', '3': 3, '4': 1, '5': 5, '10': 'pageSize'},
    {'1': 'page_token', '3': 4, '4': 1, '5': 9, '10': 'pageToken'},
  ],
};

/// Descriptor for `ListSessionsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSessionsRequestDescriptor = $convert.base64Decode(
    'ChNMaXN0U2Vzc2lvbnNSZXF1ZXN0EikKEGluY2x1ZGVfYXJjaGl2ZWQYASABKAhSD2luY2x1ZG'
    'VBcmNoaXZlZBImCg9hZ2VudF9pZF9maWx0ZXIYAiABKAlSDWFnZW50SWRGaWx0ZXISGwoJcGFn'
    'ZV9zaXplGAMgASgFUghwYWdlU2l6ZRIdCgpwYWdlX3Rva2VuGAQgASgJUglwYWdlVG9rZW4=');

@$core.Deprecated('Use listSessionsResponseDescriptor instead')
const ListSessionsResponse$json = {
  '1': 'ListSessionsResponse',
  '2': [
    {
      '1': 'sessions',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.conduit.v1.Session',
      '10': 'sessions'
    },
    {'1': 'next_page_token', '3': 2, '4': 1, '5': 9, '10': 'nextPageToken'},
  ],
};

/// Descriptor for `ListSessionsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSessionsResponseDescriptor = $convert.base64Decode(
    'ChRMaXN0U2Vzc2lvbnNSZXNwb25zZRIvCghzZXNzaW9ucxgBIAMoCzITLmNvbmR1aXQudjEuU2'
    'Vzc2lvblIIc2Vzc2lvbnMSJgoPbmV4dF9wYWdlX3Rva2VuGAIgASgJUg1uZXh0UGFnZVRva2Vu');

@$core.Deprecated('Use createSessionRequestDescriptor instead')
const CreateSessionRequest$json = {
  '1': 'CreateSessionRequest',
  '2': [
    {'1': 'agent_id', '3': 1, '4': 1, '5': 9, '10': 'agentId'},
    {'1': 'workspace_root', '3': 2, '4': 1, '5': 9, '10': 'workspaceRoot'},
    {'1': 'title', '3': 3, '4': 1, '5': 9, '10': 'title'},
    {'1': 'model_name', '3': 4, '4': 1, '5': 9, '10': 'modelName'},
    {'1': 'initial_prompt', '3': 5, '4': 1, '5': 9, '10': 'initialPrompt'},
    {'1': 'options_json', '3': 6, '4': 1, '5': 9, '10': 'optionsJson'},
    {
      '1': 'model_override',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.ModelSelection',
      '10': 'modelOverride'
    },
    {
      '1': 'setting_overrides',
      '3': 8,
      '4': 3,
      '5': 11,
      '6': '.conduit.v1.SettingValue',
      '10': 'settingOverrides'
    },
  ],
};

/// Descriptor for `CreateSessionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createSessionRequestDescriptor = $convert.base64Decode(
    'ChRDcmVhdGVTZXNzaW9uUmVxdWVzdBIZCghhZ2VudF9pZBgBIAEoCVIHYWdlbnRJZBIlCg53b3'
    'Jrc3BhY2Vfcm9vdBgCIAEoCVINd29ya3NwYWNlUm9vdBIUCgV0aXRsZRgDIAEoCVIFdGl0bGUS'
    'HQoKbW9kZWxfbmFtZRgEIAEoCVIJbW9kZWxOYW1lEiUKDmluaXRpYWxfcHJvbXB0GAUgASgJUg'
    '1pbml0aWFsUHJvbXB0EiEKDG9wdGlvbnNfanNvbhgGIAEoCVILb3B0aW9uc0pzb24SQQoObW9k'
    'ZWxfb3ZlcnJpZGUYByABKAsyGi5jb25kdWl0LnYxLk1vZGVsU2VsZWN0aW9uUg1tb2RlbE92ZX'
    'JyaWRlEkUKEXNldHRpbmdfb3ZlcnJpZGVzGAggAygLMhguY29uZHVpdC52MS5TZXR0aW5nVmFs'
    'dWVSEHNldHRpbmdPdmVycmlkZXM=');

@$core.Deprecated('Use createSessionResponseDescriptor instead')
const CreateSessionResponse$json = {
  '1': 'CreateSessionResponse',
  '2': [
    {
      '1': 'session',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.Session',
      '10': 'session'
    },
  ],
};

/// Descriptor for `CreateSessionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createSessionResponseDescriptor = $convert.base64Decode(
    'ChVDcmVhdGVTZXNzaW9uUmVzcG9uc2USLQoHc2Vzc2lvbhgBIAEoCzITLmNvbmR1aXQudjEuU2'
    'Vzc2lvblIHc2Vzc2lvbg==');

@$core.Deprecated('Use attachSessionRequestDescriptor instead')
const AttachSessionRequest$json = {
  '1': 'AttachSessionRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'after_seq', '3': 2, '4': 1, '5': 4, '10': 'afterSeq'},
    {'1': 'prefer_snapshot', '3': 3, '4': 1, '5': 8, '10': 'preferSnapshot'},
    {
      '1': 'max_replay_events',
      '3': 4,
      '4': 1,
      '5': 13,
      '10': 'maxReplayEvents'
    },
  ],
};

/// Descriptor for `AttachSessionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List attachSessionRequestDescriptor = $convert.base64Decode(
    'ChRBdHRhY2hTZXNzaW9uUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQSGw'
    'oJYWZ0ZXJfc2VxGAIgASgEUghhZnRlclNlcRInCg9wcmVmZXJfc25hcHNob3QYAyABKAhSDnBy'
    'ZWZlclNuYXBzaG90EioKEW1heF9yZXBsYXlfZXZlbnRzGAQgASgNUg9tYXhSZXBsYXlFdmVudH'
    'M=');

@$core.Deprecated('Use attachSessionResponseDescriptor instead')
const AttachSessionResponse$json = {
  '1': 'AttachSessionResponse',
  '2': [
    {
      '1': 'session',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.Session',
      '10': 'session'
    },
    {'1': 'head_seq', '3': 2, '4': 1, '5': 4, '10': 'headSeq'},
    {
      '1': 'will_send_snapshot',
      '3': 3,
      '4': 1,
      '5': 8,
      '10': 'willSendSnapshot'
    },
    {'1': 'replay_from_seq', '3': 4, '4': 1, '5': 4, '10': 'replayFromSeq'},
    {'1': 'replay_to_seq', '3': 5, '4': 1, '5': 4, '10': 'replayToSeq'},
  ],
};

/// Descriptor for `AttachSessionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List attachSessionResponseDescriptor = $convert.base64Decode(
    'ChVBdHRhY2hTZXNzaW9uUmVzcG9uc2USLQoHc2Vzc2lvbhgBIAEoCzITLmNvbmR1aXQudjEuU2'
    'Vzc2lvblIHc2Vzc2lvbhIZCghoZWFkX3NlcRgCIAEoBFIHaGVhZFNlcRIsChJ3aWxsX3NlbmRf'
    'c25hcHNob3QYAyABKAhSEHdpbGxTZW5kU25hcHNob3QSJgoPcmVwbGF5X2Zyb21fc2VxGAQgAS'
    'gEUg1yZXBsYXlGcm9tU2VxEiIKDXJlcGxheV90b19zZXEYBSABKARSC3JlcGxheVRvU2Vx');

@$core.Deprecated('Use detachSessionRequestDescriptor instead')
const DetachSessionRequest$json = {
  '1': 'DetachSessionRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
  ],
};

/// Descriptor for `DetachSessionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List detachSessionRequestDescriptor = $convert.base64Decode(
    'ChREZXRhY2hTZXNzaW9uUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQ=');

@$core.Deprecated('Use detachSessionResponseDescriptor instead')
const DetachSessionResponse$json = {
  '1': 'DetachSessionResponse',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
  ],
};

/// Descriptor for `DetachSessionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List detachSessionResponseDescriptor = $convert.base64Decode(
    'ChVEZXRhY2hTZXNzaW9uUmVzcG9uc2USHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklk');

@$core.Deprecated('Use sendTurnRequestDescriptor instead')
const SendTurnRequest$json = {
  '1': 'SendTurnRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'prompt', '3': 2, '4': 1, '5': 9, '10': 'prompt'},
    {
      '1': 'attachment_blob_ids',
      '3': 3,
      '4': 3,
      '5': 9,
      '10': 'attachmentBlobIds'
    },
    {'1': 'options_json', '3': 4, '4': 1, '5': 9, '10': 'optionsJson'},
    {
      '1': 'model_override',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.ModelSelection',
      '10': 'modelOverride'
    },
    {
      '1': 'setting_overrides',
      '3': 6,
      '4': 3,
      '5': 11,
      '6': '.conduit.v1.SettingValue',
      '10': 'settingOverrides'
    },
  ],
};

/// Descriptor for `SendTurnRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sendTurnRequestDescriptor = $convert.base64Decode(
    'Cg9TZW5kVHVyblJlcXVlc3QSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklkEhYKBnByb2'
    '1wdBgCIAEoCVIGcHJvbXB0Ei4KE2F0dGFjaG1lbnRfYmxvYl9pZHMYAyADKAlSEWF0dGFjaG1l'
    'bnRCbG9iSWRzEiEKDG9wdGlvbnNfanNvbhgEIAEoCVILb3B0aW9uc0pzb24SQQoObW9kZWxfb3'
    'ZlcnJpZGUYBSABKAsyGi5jb25kdWl0LnYxLk1vZGVsU2VsZWN0aW9uUg1tb2RlbE92ZXJyaWRl'
    'EkUKEXNldHRpbmdfb3ZlcnJpZGVzGAYgAygLMhguY29uZHVpdC52MS5TZXR0aW5nVmFsdWVSEH'
    'NldHRpbmdPdmVycmlkZXM=');

@$core.Deprecated('Use sendTurnResponseDescriptor instead')
const SendTurnResponse$json = {
  '1': 'SendTurnResponse',
  '2': [
    {'1': 'turn_id', '3': 1, '4': 1, '5': 9, '10': 'turnId'},
    {'1': 'accepted_seq', '3': 2, '4': 1, '5': 4, '10': 'acceptedSeq'},
  ],
};

/// Descriptor for `SendTurnResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sendTurnResponseDescriptor = $convert.base64Decode(
    'ChBTZW5kVHVyblJlc3BvbnNlEhcKB3R1cm5faWQYASABKAlSBnR1cm5JZBIhCgxhY2NlcHRlZF'
    '9zZXEYAiABKARSC2FjY2VwdGVkU2Vx');

@$core.Deprecated('Use cancelTurnRequestDescriptor instead')
const CancelTurnRequest$json = {
  '1': 'CancelTurnRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'turn_id', '3': 2, '4': 1, '5': 9, '10': 'turnId'},
    {'1': 'reason', '3': 3, '4': 1, '5': 9, '10': 'reason'},
  ],
};

/// Descriptor for `CancelTurnRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List cancelTurnRequestDescriptor = $convert.base64Decode(
    'ChFDYW5jZWxUdXJuUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQSFwoHdH'
    'Vybl9pZBgCIAEoCVIGdHVybklkEhYKBnJlYXNvbhgDIAEoCVIGcmVhc29u');

@$core.Deprecated('Use cancelTurnResponseDescriptor instead')
const CancelTurnResponse$json = {
  '1': 'CancelTurnResponse',
  '2': [
    {'1': 'accepted', '3': 1, '4': 1, '5': 8, '10': 'accepted'},
    {'1': 'message', '3': 2, '4': 1, '5': 9, '10': 'message'},
  ],
};

/// Descriptor for `CancelTurnResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List cancelTurnResponseDescriptor = $convert.base64Decode(
    'ChJDYW5jZWxUdXJuUmVzcG9uc2USGgoIYWNjZXB0ZWQYASABKAhSCGFjY2VwdGVkEhgKB21lc3'
    'NhZ2UYAiABKAlSB21lc3NhZ2U=');

@$core.Deprecated('Use decideApprovalRequestDescriptor instead')
const DecideApprovalRequest$json = {
  '1': 'DecideApprovalRequest',
  '2': [
    {
      '1': 'decision',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.ApprovalDecision',
      '10': 'decision'
    },
  ],
};

/// Descriptor for `DecideApprovalRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List decideApprovalRequestDescriptor = $convert.base64Decode(
    'ChVEZWNpZGVBcHByb3ZhbFJlcXVlc3QSOAoIZGVjaXNpb24YASABKAsyHC5jb25kdWl0LnYxLk'
    'FwcHJvdmFsRGVjaXNpb25SCGRlY2lzaW9u');

@$core.Deprecated('Use decideApprovalResponseDescriptor instead')
const DecideApprovalResponse$json = {
  '1': 'DecideApprovalResponse',
  '2': [
    {
      '1': 'approval',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.Approval',
      '10': 'approval'
    },
    {
      '1': 'idempotent_replay',
      '3': 2,
      '4': 1,
      '5': 8,
      '10': 'idempotentReplay'
    },
    {'1': 'conflict', '3': 3, '4': 1, '5': 8, '10': 'conflict'},
  ],
};

/// Descriptor for `DecideApprovalResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List decideApprovalResponseDescriptor = $convert.base64Decode(
    'ChZEZWNpZGVBcHByb3ZhbFJlc3BvbnNlEjAKCGFwcHJvdmFsGAEgASgLMhQuY29uZHVpdC52MS'
    '5BcHByb3ZhbFIIYXBwcm92YWwSKwoRaWRlbXBvdGVudF9yZXBsYXkYAiABKAhSEGlkZW1wb3Rl'
    'bnRSZXBsYXkSGgoIY29uZmxpY3QYAyABKAhSCGNvbmZsaWN0');

@$core.Deprecated('Use fetchBlobRequestDescriptor instead')
const FetchBlobRequest$json = {
  '1': 'FetchBlobRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'blob_id', '3': 2, '4': 1, '5': 9, '10': 'blobId'},
    {'1': 'offset', '3': 3, '4': 1, '5': 4, '10': 'offset'},
    {'1': 'max_bytes', '3': 4, '4': 1, '5': 13, '10': 'maxBytes'},
  ],
};

/// Descriptor for `FetchBlobRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List fetchBlobRequestDescriptor = $convert.base64Decode(
    'ChBGZXRjaEJsb2JSZXF1ZXN0Eh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZBIXCgdibG'
    '9iX2lkGAIgASgJUgZibG9iSWQSFgoGb2Zmc2V0GAMgASgEUgZvZmZzZXQSGwoJbWF4X2J5dGVz'
    'GAQgASgNUghtYXhCeXRlcw==');

@$core.Deprecated('Use fetchBlobResponseDescriptor instead')
const FetchBlobResponse$json = {
  '1': 'FetchBlobResponse',
  '2': [
    {'1': 'blob_id', '3': 1, '4': 1, '5': 9, '10': 'blobId'},
    {'1': 'mime_type', '3': 2, '4': 1, '5': 9, '10': 'mimeType'},
    {'1': 'data', '3': 3, '4': 1, '5': 12, '10': 'data'},
    {'1': 'total_size', '3': 4, '4': 1, '5': 4, '10': 'totalSize'},
    {'1': 'next_offset', '3': 5, '4': 1, '5': 4, '10': 'nextOffset'},
    {'1': 'eof', '3': 6, '4': 1, '5': 8, '10': 'eof'},
  ],
};

/// Descriptor for `FetchBlobResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List fetchBlobResponseDescriptor = $convert.base64Decode(
    'ChFGZXRjaEJsb2JSZXNwb25zZRIXCgdibG9iX2lkGAEgASgJUgZibG9iSWQSGwoJbWltZV90eX'
    'BlGAIgASgJUghtaW1lVHlwZRISCgRkYXRhGAMgASgMUgRkYXRhEh0KCnRvdGFsX3NpemUYBCAB'
    'KARSCXRvdGFsU2l6ZRIfCgtuZXh0X29mZnNldBgFIAEoBFIKbmV4dE9mZnNldBIQCgNlb2YYBi'
    'ABKAhSA2VvZg==');

@$core.Deprecated('Use invokeExtensionRequestDescriptor instead')
const InvokeExtensionRequest$json = {
  '1': 'InvokeExtensionRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'namespace', '3': 2, '4': 1, '5': 9, '10': 'namespace'},
    {'1': 'method', '3': 3, '4': 1, '5': 9, '10': 'method'},
    {'1': 'payload_json', '3': 4, '4': 1, '5': 9, '10': 'payloadJson'},
  ],
};

/// Descriptor for `InvokeExtensionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List invokeExtensionRequestDescriptor = $convert.base64Decode(
    'ChZJbnZva2VFeHRlbnNpb25SZXF1ZXN0Eh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZB'
    'IcCgluYW1lc3BhY2UYAiABKAlSCW5hbWVzcGFjZRIWCgZtZXRob2QYAyABKAlSBm1ldGhvZBIh'
    'CgxwYXlsb2FkX2pzb24YBCABKAlSC3BheWxvYWRKc29u');

@$core.Deprecated('Use invokeExtensionResponseDescriptor instead')
const InvokeExtensionResponse$json = {
  '1': 'InvokeExtensionResponse',
  '2': [
    {'1': 'payload_json', '3': 1, '4': 1, '5': 9, '10': 'payloadJson'},
  ],
};

/// Descriptor for `InvokeExtensionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List invokeExtensionResponseDescriptor =
    $convert.base64Decode(
        'ChdJbnZva2VFeHRlbnNpb25SZXNwb25zZRIhCgxwYXlsb2FkX2pzb24YASABKAlSC3BheWxvYW'
        'RKc29u');

@$core.Deprecated('Use getControlCatalogRequestDescriptor instead')
const GetControlCatalogRequest$json = {
  '1': 'GetControlCatalogRequest',
  '2': [
    {'1': 'agent_id', '3': 1, '4': 1, '5': 9, '10': 'agentId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'workspace_root', '3': 3, '4': 1, '5': 9, '10': 'workspaceRoot'},
    {'1': 'known_revision', '3': 4, '4': 1, '5': 9, '10': 'knownRevision'},
    {'1': 'force_refresh', '3': 5, '4': 1, '5': 8, '10': 'forceRefresh'},
  ],
};

/// Descriptor for `GetControlCatalogRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getControlCatalogRequestDescriptor = $convert.base64Decode(
    'ChhHZXRDb250cm9sQ2F0YWxvZ1JlcXVlc3QSGQoIYWdlbnRfaWQYASABKAlSB2FnZW50SWQSHQ'
    'oKc2Vzc2lvbl9pZBgCIAEoCVIJc2Vzc2lvbklkEiUKDndvcmtzcGFjZV9yb290GAMgASgJUg13'
    'b3Jrc3BhY2VSb290EiUKDmtub3duX3JldmlzaW9uGAQgASgJUg1rbm93blJldmlzaW9uEiMKDW'
    'ZvcmNlX3JlZnJlc2gYBSABKAhSDGZvcmNlUmVmcmVzaA==');

@$core.Deprecated('Use getControlCatalogResponseDescriptor instead')
const GetControlCatalogResponse$json = {
  '1': 'GetControlCatalogResponse',
  '2': [
    {
      '1': 'catalog',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.ControlCatalog',
      '10': 'catalog'
    },
  ],
};

/// Descriptor for `GetControlCatalogResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getControlCatalogResponseDescriptor =
    $convert.base64Decode(
        'ChlHZXRDb250cm9sQ2F0YWxvZ1Jlc3BvbnNlEjQKB2NhdGFsb2cYASABKAsyGi5jb25kdWl0Ln'
        'YxLkNvbnRyb2xDYXRhbG9nUgdjYXRhbG9n');

@$core.Deprecated('Use updateSessionConfigRequestDescriptor instead')
const UpdateSessionConfigRequest$json = {
  '1': 'UpdateSessionConfigRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {
      '1': 'model',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.ModelSelection',
      '10': 'model'
    },
    {
      '1': 'settings',
      '3': 3,
      '4': 3,
      '5': 11,
      '6': '.conduit.v1.SettingValue',
      '10': 'settings'
    },
    {
      '1': 'expected_control_revision',
      '3': 4,
      '4': 1,
      '5': 9,
      '10': 'expectedControlRevision'
    },
    {'1': 'confirmed', '3': 5, '4': 1, '5': 8, '10': 'confirmed'},
  ],
};

/// Descriptor for `UpdateSessionConfigRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateSessionConfigRequestDescriptor = $convert.base64Decode(
    'ChpVcGRhdGVTZXNzaW9uQ29uZmlnUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW'
    '9uSWQSMAoFbW9kZWwYAiABKAsyGi5jb25kdWl0LnYxLk1vZGVsU2VsZWN0aW9uUgVtb2RlbBI0'
    'CghzZXR0aW5ncxgDIAMoCzIYLmNvbmR1aXQudjEuU2V0dGluZ1ZhbHVlUghzZXR0aW5ncxI6Ch'
    'lleHBlY3RlZF9jb250cm9sX3JldmlzaW9uGAQgASgJUhdleHBlY3RlZENvbnRyb2xSZXZpc2lv'
    'bhIcCgljb25maXJtZWQYBSABKAhSCWNvbmZpcm1lZA==');

@$core.Deprecated('Use updateSessionConfigResponseDescriptor instead')
const UpdateSessionConfigResponse$json = {
  '1': 'UpdateSessionConfigResponse',
  '2': [
    {
      '1': 'session',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.Session',
      '10': 'session'
    },
    {
      '1': 'active_model',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.ModelSelection',
      '10': 'activeModel'
    },
    {
      '1': 'active_settings',
      '3': 3,
      '4': 3,
      '5': 11,
      '6': '.conduit.v1.SettingValue',
      '10': 'activeSettings'
    },
    {'1': 'control_revision', '3': 4, '4': 1, '5': 9, '10': 'controlRevision'},
    {
      '1': 'effective_next_turn',
      '3': 5,
      '4': 1,
      '5': 8,
      '10': 'effectiveNextTurn'
    },
    {'1': 'notice', '3': 6, '4': 1, '5': 9, '10': 'notice'},
  ],
};

/// Descriptor for `UpdateSessionConfigResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateSessionConfigResponseDescriptor = $convert.base64Decode(
    'ChtVcGRhdGVTZXNzaW9uQ29uZmlnUmVzcG9uc2USLQoHc2Vzc2lvbhgBIAEoCzITLmNvbmR1aX'
    'QudjEuU2Vzc2lvblIHc2Vzc2lvbhI9CgxhY3RpdmVfbW9kZWwYAiABKAsyGi5jb25kdWl0LnYx'
    'Lk1vZGVsU2VsZWN0aW9uUgthY3RpdmVNb2RlbBJBCg9hY3RpdmVfc2V0dGluZ3MYAyADKAsyGC'
    '5jb25kdWl0LnYxLlNldHRpbmdWYWx1ZVIOYWN0aXZlU2V0dGluZ3MSKQoQY29udHJvbF9yZXZp'
    'c2lvbhgEIAEoCVIPY29udHJvbFJldmlzaW9uEi4KE2VmZmVjdGl2ZV9uZXh0X3R1cm4YBSABKA'
    'hSEWVmZmVjdGl2ZU5leHRUdXJuEhYKBm5vdGljZRgGIAEoCVIGbm90aWNl');

@$core.Deprecated('Use executeSlashCommandRequestDescriptor instead')
const ExecuteSlashCommandRequest$json = {
  '1': 'ExecuteSlashCommandRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'command_name', '3': 2, '4': 1, '5': 9, '10': 'commandName'},
    {'1': 'arguments', '3': 3, '4': 1, '5': 9, '10': 'arguments'},
    {'1': 'confirmed', '3': 4, '4': 1, '5': 8, '10': 'confirmed'},
    {'1': 'options_json', '3': 5, '4': 1, '5': 9, '10': 'optionsJson'},
  ],
};

/// Descriptor for `ExecuteSlashCommandRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List executeSlashCommandRequestDescriptor = $convert.base64Decode(
    'ChpFeGVjdXRlU2xhc2hDb21tYW5kUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW'
    '9uSWQSIQoMY29tbWFuZF9uYW1lGAIgASgJUgtjb21tYW5kTmFtZRIcCglhcmd1bWVudHMYAyAB'
    'KAlSCWFyZ3VtZW50cxIcCgljb25maXJtZWQYBCABKAhSCWNvbmZpcm1lZBIhCgxvcHRpb25zX2'
    'pzb24YBSABKAlSC29wdGlvbnNKc29u');

@$core.Deprecated('Use executeSlashCommandResponseDescriptor instead')
const ExecuteSlashCommandResponse$json = {
  '1': 'ExecuteSlashCommandResponse',
  '2': [
    {'1': 'accepted', '3': 1, '4': 1, '5': 8, '10': 'accepted'},
    {'1': 'message', '3': 2, '4': 1, '5': 9, '10': 'message'},
    {'1': 'output_markdown', '3': 3, '4': 1, '5': 9, '10': 'outputMarkdown'},
    {'1': 'turn_id', '3': 4, '4': 1, '5': 9, '10': 'turnId'},
    {'1': 'accepted_seq', '3': 5, '4': 1, '5': 4, '10': 'acceptedSeq'},
    {
      '1': 'updated_session',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.Session',
      '10': 'updatedSession'
    },
    {
      '1': 'created_session',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.Session',
      '10': 'createdSession'
    },
    {'1': 'detail_json', '3': 8, '4': 1, '5': 9, '10': 'detailJson'},
  ],
};

/// Descriptor for `ExecuteSlashCommandResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List executeSlashCommandResponseDescriptor = $convert.base64Decode(
    'ChtFeGVjdXRlU2xhc2hDb21tYW5kUmVzcG9uc2USGgoIYWNjZXB0ZWQYASABKAhSCGFjY2VwdG'
    'VkEhgKB21lc3NhZ2UYAiABKAlSB21lc3NhZ2USJwoPb3V0cHV0X21hcmtkb3duGAMgASgJUg5v'
    'dXRwdXRNYXJrZG93bhIXCgd0dXJuX2lkGAQgASgJUgZ0dXJuSWQSIQoMYWNjZXB0ZWRfc2VxGA'
    'UgASgEUgthY2NlcHRlZFNlcRI8Cg91cGRhdGVkX3Nlc3Npb24YBiABKAsyEy5jb25kdWl0LnYx'
    'LlNlc3Npb25SDnVwZGF0ZWRTZXNzaW9uEjwKD2NyZWF0ZWRfc2Vzc2lvbhgHIAEoCzITLmNvbm'
    'R1aXQudjEuU2Vzc2lvblIOY3JlYXRlZFNlc3Npb24SHwoLZGV0YWlsX2pzb24YCCABKAlSCmRl'
    'dGFpbEpzb24=');

@$core.Deprecated('Use getSubagentGraphRequestDescriptor instead')
const GetSubagentGraphRequest$json = {
  '1': 'GetSubagentGraphRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'board_limit', '3': 2, '4': 1, '5': 5, '10': 'boardLimit'},
  ],
};

/// Descriptor for `GetSubagentGraphRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getSubagentGraphRequestDescriptor =
    $convert.base64Decode(
        'ChdHZXRTdWJhZ2VudEdyYXBoUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSW'
        'QSHwoLYm9hcmRfbGltaXQYAiABKAVSCmJvYXJkTGltaXQ=');

@$core.Deprecated('Use getSubagentGraphResponseDescriptor instead')
const GetSubagentGraphResponse$json = {
  '1': 'GetSubagentGraphResponse',
  '2': [
    {
      '1': 'graph',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.SubagentGraph',
      '10': 'graph'
    },
  ],
};

/// Descriptor for `GetSubagentGraphResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getSubagentGraphResponseDescriptor =
    $convert.base64Decode(
        'ChhHZXRTdWJhZ2VudEdyYXBoUmVzcG9uc2USLwoFZ3JhcGgYASABKAsyGS5jb25kdWl0LnYxLl'
        'N1YmFnZW50R3JhcGhSBWdyYXBo');

@$core.Deprecated('Use uploadBlobChunkRequestDescriptor instead')
const UploadBlobChunkRequest$json = {
  '1': 'UploadBlobChunkRequest',
  '2': [
    {'1': 'upload_id', '3': 1, '4': 1, '5': 9, '10': 'uploadId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'filename', '3': 3, '4': 1, '5': 9, '10': 'filename'},
    {'1': 'mime_type', '3': 4, '4': 1, '5': 9, '10': 'mimeType'},
    {'1': 'total_size_bytes', '3': 5, '4': 1, '5': 3, '10': 'totalSizeBytes'},
    {'1': 'offset', '3': 6, '4': 1, '5': 3, '10': 'offset'},
    {'1': 'data', '3': 7, '4': 1, '5': 12, '10': 'data'},
    {'1': 'is_last', '3': 8, '4': 1, '5': 8, '10': 'isLast'},
  ],
};

/// Descriptor for `UploadBlobChunkRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List uploadBlobChunkRequestDescriptor = $convert.base64Decode(
    'ChZVcGxvYWRCbG9iQ2h1bmtSZXF1ZXN0EhsKCXVwbG9hZF9pZBgBIAEoCVIIdXBsb2FkSWQSHQ'
    'oKc2Vzc2lvbl9pZBgCIAEoCVIJc2Vzc2lvbklkEhoKCGZpbGVuYW1lGAMgASgJUghmaWxlbmFt'
    'ZRIbCgltaW1lX3R5cGUYBCABKAlSCG1pbWVUeXBlEigKEHRvdGFsX3NpemVfYnl0ZXMYBSABKA'
    'NSDnRvdGFsU2l6ZUJ5dGVzEhYKBm9mZnNldBgGIAEoA1IGb2Zmc2V0EhIKBGRhdGEYByABKAxS'
    'BGRhdGESFwoHaXNfbGFzdBgIIAEoCFIGaXNMYXN0');

@$core.Deprecated('Use uploadBlobChunkResponseDescriptor instead')
const UploadBlobChunkResponse$json = {
  '1': 'UploadBlobChunkResponse',
  '2': [
    {'1': 'upload_id', '3': 1, '4': 1, '5': 9, '10': 'uploadId'},
    {'1': 'received_bytes', '3': 2, '4': 1, '5': 3, '10': 'receivedBytes'},
    {'1': 'completed', '3': 3, '4': 1, '5': 8, '10': 'completed'},
    {'1': 'blob_id', '3': 4, '4': 1, '5': 9, '10': 'blobId'},
    {'1': 'sha256_hex', '3': 5, '4': 1, '5': 9, '10': 'sha256Hex'},
    {'1': 'mime_type', '3': 6, '4': 1, '5': 9, '10': 'mimeType'},
    {'1': 'size_bytes', '3': 7, '4': 1, '5': 3, '10': 'sizeBytes'},
  ],
};

/// Descriptor for `UploadBlobChunkResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List uploadBlobChunkResponseDescriptor = $convert.base64Decode(
    'ChdVcGxvYWRCbG9iQ2h1bmtSZXNwb25zZRIbCgl1cGxvYWRfaWQYASABKAlSCHVwbG9hZElkEi'
    'UKDnJlY2VpdmVkX2J5dGVzGAIgASgDUg1yZWNlaXZlZEJ5dGVzEhwKCWNvbXBsZXRlZBgDIAEo'
    'CFIJY29tcGxldGVkEhcKB2Jsb2JfaWQYBCABKAlSBmJsb2JJZBIdCgpzaGEyNTZfaGV4GAUgAS'
    'gJUglzaGEyNTZIZXgSGwoJbWltZV90eXBlGAYgASgJUghtaW1lVHlwZRIdCgpzaXplX2J5dGVz'
    'GAcgASgDUglzaXplQnl0ZXM=');

@$core.Deprecated('Use getUsageStatsRequestDescriptor instead')
const GetUsageStatsRequest$json = {
  '1': 'GetUsageStatsRequest',
  '2': [
    {'1': 'range', '3': 1, '4': 1, '5': 9, '10': 'range'},
    {'1': 'agent_id_filter', '3': 2, '4': 1, '5': 9, '10': 'agentIdFilter'},
  ],
};

/// Descriptor for `GetUsageStatsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getUsageStatsRequestDescriptor = $convert.base64Decode(
    'ChRHZXRVc2FnZVN0YXRzUmVxdWVzdBIUCgVyYW5nZRgBIAEoCVIFcmFuZ2USJgoPYWdlbnRfaW'
    'RfZmlsdGVyGAIgASgJUg1hZ2VudElkRmlsdGVy');

@$core.Deprecated('Use getUsageStatsResponseDescriptor instead')
const GetUsageStatsResponse$json = {
  '1': 'GetUsageStatsResponse',
  '2': [
    {
      '1': 'report',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.UsageStatsReport',
      '10': 'report'
    },
  ],
};

/// Descriptor for `GetUsageStatsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getUsageStatsResponseDescriptor = $convert.base64Decode(
    'ChVHZXRVc2FnZVN0YXRzUmVzcG9uc2USNAoGcmVwb3J0GAEgASgLMhwuY29uZHVpdC52MS5Vc2'
    'FnZVN0YXRzUmVwb3J0UgZyZXBvcnQ=');

@$core.Deprecated('Use commandDescriptor instead')
const Command$json = {
  '1': 'Command',
  '2': [
    {'1': 'cmd_id', '3': 1, '4': 1, '5': 9, '10': 'cmdId'},
    {'1': 'sent_at_ms', '3': 2, '4': 1, '5': 3, '10': 'sentAtMs'},
    {
      '1': 'list_sessions',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.ListSessionsRequest',
      '9': 0,
      '10': 'listSessions'
    },
    {
      '1': 'create_session',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.CreateSessionRequest',
      '9': 0,
      '10': 'createSession'
    },
    {
      '1': 'attach_session',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.AttachSessionRequest',
      '9': 0,
      '10': 'attachSession'
    },
    {
      '1': 'detach_session',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.DetachSessionRequest',
      '9': 0,
      '10': 'detachSession'
    },
    {
      '1': 'send_turn',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.SendTurnRequest',
      '9': 0,
      '10': 'sendTurn'
    },
    {
      '1': 'cancel_turn',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.CancelTurnRequest',
      '9': 0,
      '10': 'cancelTurn'
    },
    {
      '1': 'decide_approval',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.DecideApprovalRequest',
      '9': 0,
      '10': 'decideApproval'
    },
    {
      '1': 'fetch_blob',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.FetchBlobRequest',
      '9': 0,
      '10': 'fetchBlob'
    },
    {
      '1': 'invoke_extension',
      '3': 18,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.InvokeExtensionRequest',
      '9': 0,
      '10': 'invokeExtension'
    },
    {
      '1': 'get_control_catalog',
      '3': 19,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.GetControlCatalogRequest',
      '9': 0,
      '10': 'getControlCatalog'
    },
    {
      '1': 'update_session_config',
      '3': 20,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.UpdateSessionConfigRequest',
      '9': 0,
      '10': 'updateSessionConfig'
    },
    {
      '1': 'execute_slash_command',
      '3': 21,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.ExecuteSlashCommandRequest',
      '9': 0,
      '10': 'executeSlashCommand'
    },
    {
      '1': 'get_subagent_graph',
      '3': 22,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.GetSubagentGraphRequest',
      '9': 0,
      '10': 'getSubagentGraph'
    },
    {
      '1': 'upload_blob_chunk',
      '3': 23,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.UploadBlobChunkRequest',
      '9': 0,
      '10': 'uploadBlobChunk'
    },
    {
      '1': 'get_usage_stats',
      '3': 24,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.GetUsageStatsRequest',
      '9': 0,
      '10': 'getUsageStats'
    },
  ],
  '8': [
    {'1': 'body'},
  ],
};

/// Descriptor for `Command`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List commandDescriptor = $convert.base64Decode(
    'CgdDb21tYW5kEhUKBmNtZF9pZBgBIAEoCVIFY21kSWQSHAoKc2VudF9hdF9tcxgCIAEoA1IIc2'
    'VudEF0TXMSRgoNbGlzdF9zZXNzaW9ucxgKIAEoCzIfLmNvbmR1aXQudjEuTGlzdFNlc3Npb25z'
    'UmVxdWVzdEgAUgxsaXN0U2Vzc2lvbnMSSQoOY3JlYXRlX3Nlc3Npb24YCyABKAsyIC5jb25kdW'
    'l0LnYxLkNyZWF0ZVNlc3Npb25SZXF1ZXN0SABSDWNyZWF0ZVNlc3Npb24SSQoOYXR0YWNoX3Nl'
    'c3Npb24YDCABKAsyIC5jb25kdWl0LnYxLkF0dGFjaFNlc3Npb25SZXF1ZXN0SABSDWF0dGFjaF'
    'Nlc3Npb24SSQoOZGV0YWNoX3Nlc3Npb24YDSABKAsyIC5jb25kdWl0LnYxLkRldGFjaFNlc3Np'
    'b25SZXF1ZXN0SABSDWRldGFjaFNlc3Npb24SOgoJc2VuZF90dXJuGA4gASgLMhsuY29uZHVpdC'
    '52MS5TZW5kVHVyblJlcXVlc3RIAFIIc2VuZFR1cm4SQAoLY2FuY2VsX3R1cm4YDyABKAsyHS5j'
    'b25kdWl0LnYxLkNhbmNlbFR1cm5SZXF1ZXN0SABSCmNhbmNlbFR1cm4STAoPZGVjaWRlX2FwcH'
    'JvdmFsGBAgASgLMiEuY29uZHVpdC52MS5EZWNpZGVBcHByb3ZhbFJlcXVlc3RIAFIOZGVjaWRl'
    'QXBwcm92YWwSPQoKZmV0Y2hfYmxvYhgRIAEoCzIcLmNvbmR1aXQudjEuRmV0Y2hCbG9iUmVxdW'
    'VzdEgAUglmZXRjaEJsb2ISTwoQaW52b2tlX2V4dGVuc2lvbhgSIAEoCzIiLmNvbmR1aXQudjEu'
    'SW52b2tlRXh0ZW5zaW9uUmVxdWVzdEgAUg9pbnZva2VFeHRlbnNpb24SVgoTZ2V0X2NvbnRyb2'
    'xfY2F0YWxvZxgTIAEoCzIkLmNvbmR1aXQudjEuR2V0Q29udHJvbENhdGFsb2dSZXF1ZXN0SABS'
    'EWdldENvbnRyb2xDYXRhbG9nElwKFXVwZGF0ZV9zZXNzaW9uX2NvbmZpZxgUIAEoCzImLmNvbm'
    'R1aXQudjEuVXBkYXRlU2Vzc2lvbkNvbmZpZ1JlcXVlc3RIAFITdXBkYXRlU2Vzc2lvbkNvbmZp'
    'ZxJcChVleGVjdXRlX3NsYXNoX2NvbW1hbmQYFSABKAsyJi5jb25kdWl0LnYxLkV4ZWN1dGVTbG'
    'FzaENvbW1hbmRSZXF1ZXN0SABSE2V4ZWN1dGVTbGFzaENvbW1hbmQSUwoSZ2V0X3N1YmFnZW50'
    'X2dyYXBoGBYgASgLMiMuY29uZHVpdC52MS5HZXRTdWJhZ2VudEdyYXBoUmVxdWVzdEgAUhBnZX'
    'RTdWJhZ2VudEdyYXBoElAKEXVwbG9hZF9ibG9iX2NodW5rGBcgASgLMiIuY29uZHVpdC52MS5V'
    'cGxvYWRCbG9iQ2h1bmtSZXF1ZXN0SABSD3VwbG9hZEJsb2JDaHVuaxJKCg9nZXRfdXNhZ2Vfc3'
    'RhdHMYGCABKAsyIC5jb25kdWl0LnYxLkdldFVzYWdlU3RhdHNSZXF1ZXN0SABSDWdldFVzYWdl'
    'U3RhdHNCBgoEYm9keQ==');

@$core.Deprecated('Use commandResultDescriptor instead')
const CommandResult$json = {
  '1': 'CommandResult',
  '2': [
    {'1': 'cmd_id', '3': 1, '4': 1, '5': 9, '10': 'cmdId'},
    {'1': 'ok', '3': 2, '4': 1, '5': 8, '10': 'ok'},
    {
      '1': 'error',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.ProtocolError',
      '10': 'error'
    },
    {
      '1': 'list_sessions',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.ListSessionsResponse',
      '9': 0,
      '10': 'listSessions'
    },
    {
      '1': 'create_session',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.CreateSessionResponse',
      '9': 0,
      '10': 'createSession'
    },
    {
      '1': 'attach_session',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.AttachSessionResponse',
      '9': 0,
      '10': 'attachSession'
    },
    {
      '1': 'detach_session',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.DetachSessionResponse',
      '9': 0,
      '10': 'detachSession'
    },
    {
      '1': 'send_turn',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.SendTurnResponse',
      '9': 0,
      '10': 'sendTurn'
    },
    {
      '1': 'cancel_turn',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.CancelTurnResponse',
      '9': 0,
      '10': 'cancelTurn'
    },
    {
      '1': 'decide_approval',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.DecideApprovalResponse',
      '9': 0,
      '10': 'decideApproval'
    },
    {
      '1': 'fetch_blob',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.FetchBlobResponse',
      '9': 0,
      '10': 'fetchBlob'
    },
    {
      '1': 'invoke_extension',
      '3': 18,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.InvokeExtensionResponse',
      '9': 0,
      '10': 'invokeExtension'
    },
    {
      '1': 'get_control_catalog',
      '3': 19,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.GetControlCatalogResponse',
      '9': 0,
      '10': 'getControlCatalog'
    },
    {
      '1': 'update_session_config',
      '3': 20,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.UpdateSessionConfigResponse',
      '9': 0,
      '10': 'updateSessionConfig'
    },
    {
      '1': 'execute_slash_command',
      '3': 21,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.ExecuteSlashCommandResponse',
      '9': 0,
      '10': 'executeSlashCommand'
    },
    {
      '1': 'get_subagent_graph',
      '3': 22,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.GetSubagentGraphResponse',
      '9': 0,
      '10': 'getSubagentGraph'
    },
    {
      '1': 'upload_blob_chunk',
      '3': 23,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.UploadBlobChunkResponse',
      '9': 0,
      '10': 'uploadBlobChunk'
    },
    {
      '1': 'get_usage_stats',
      '3': 24,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.GetUsageStatsResponse',
      '9': 0,
      '10': 'getUsageStats'
    },
  ],
  '8': [
    {'1': 'body'},
  ],
};

/// Descriptor for `CommandResult`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List commandResultDescriptor = $convert.base64Decode(
    'Cg1Db21tYW5kUmVzdWx0EhUKBmNtZF9pZBgBIAEoCVIFY21kSWQSDgoCb2sYAiABKAhSAm9rEi'
    '8KBWVycm9yGAMgASgLMhkuY29uZHVpdC52MS5Qcm90b2NvbEVycm9yUgVlcnJvchJHCg1saXN0'
    'X3Nlc3Npb25zGAogASgLMiAuY29uZHVpdC52MS5MaXN0U2Vzc2lvbnNSZXNwb25zZUgAUgxsaX'
    'N0U2Vzc2lvbnMSSgoOY3JlYXRlX3Nlc3Npb24YCyABKAsyIS5jb25kdWl0LnYxLkNyZWF0ZVNl'
    'c3Npb25SZXNwb25zZUgAUg1jcmVhdGVTZXNzaW9uEkoKDmF0dGFjaF9zZXNzaW9uGAwgASgLMi'
    'EuY29uZHVpdC52MS5BdHRhY2hTZXNzaW9uUmVzcG9uc2VIAFINYXR0YWNoU2Vzc2lvbhJKCg5k'
    'ZXRhY2hfc2Vzc2lvbhgNIAEoCzIhLmNvbmR1aXQudjEuRGV0YWNoU2Vzc2lvblJlc3BvbnNlSA'
    'BSDWRldGFjaFNlc3Npb24SOwoJc2VuZF90dXJuGA4gASgLMhwuY29uZHVpdC52MS5TZW5kVHVy'
    'blJlc3BvbnNlSABSCHNlbmRUdXJuEkEKC2NhbmNlbF90dXJuGA8gASgLMh4uY29uZHVpdC52MS'
    '5DYW5jZWxUdXJuUmVzcG9uc2VIAFIKY2FuY2VsVHVybhJNCg9kZWNpZGVfYXBwcm92YWwYECAB'
    'KAsyIi5jb25kdWl0LnYxLkRlY2lkZUFwcHJvdmFsUmVzcG9uc2VIAFIOZGVjaWRlQXBwcm92YW'
    'wSPgoKZmV0Y2hfYmxvYhgRIAEoCzIdLmNvbmR1aXQudjEuRmV0Y2hCbG9iUmVzcG9uc2VIAFIJ'
    'ZmV0Y2hCbG9iElAKEGludm9rZV9leHRlbnNpb24YEiABKAsyIy5jb25kdWl0LnYxLkludm9rZU'
    'V4dGVuc2lvblJlc3BvbnNlSABSD2ludm9rZUV4dGVuc2lvbhJXChNnZXRfY29udHJvbF9jYXRh'
    'bG9nGBMgASgLMiUuY29uZHVpdC52MS5HZXRDb250cm9sQ2F0YWxvZ1Jlc3BvbnNlSABSEWdldE'
    'NvbnRyb2xDYXRhbG9nEl0KFXVwZGF0ZV9zZXNzaW9uX2NvbmZpZxgUIAEoCzInLmNvbmR1aXQu'
    'djEuVXBkYXRlU2Vzc2lvbkNvbmZpZ1Jlc3BvbnNlSABSE3VwZGF0ZVNlc3Npb25Db25maWcSXQ'
    'oVZXhlY3V0ZV9zbGFzaF9jb21tYW5kGBUgASgLMicuY29uZHVpdC52MS5FeGVjdXRlU2xhc2hD'
    'b21tYW5kUmVzcG9uc2VIAFITZXhlY3V0ZVNsYXNoQ29tbWFuZBJUChJnZXRfc3ViYWdlbnRfZ3'
    'JhcGgYFiABKAsyJC5jb25kdWl0LnYxLkdldFN1YmFnZW50R3JhcGhSZXNwb25zZUgAUhBnZXRT'
    'dWJhZ2VudEdyYXBoElEKEXVwbG9hZF9ibG9iX2NodW5rGBcgASgLMiMuY29uZHVpdC52MS5VcG'
    'xvYWRCbG9iQ2h1bmtSZXNwb25zZUgAUg91cGxvYWRCbG9iQ2h1bmsSSwoPZ2V0X3VzYWdlX3N0'
    'YXRzGBggASgLMiEuY29uZHVpdC52MS5HZXRVc2FnZVN0YXRzUmVzcG9uc2VIAFINZ2V0VXNhZ2'
    'VTdGF0c0IGCgRib2R5');
