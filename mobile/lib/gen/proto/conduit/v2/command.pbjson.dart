// This is a generated file - do not edit.
//
// Generated from conduit/v2/command.proto.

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
      '6': '.conduit.v2.ErrorCode',
      '10': 'code'
    },
    {'1': 'message', '3': 2, '4': 1, '5': 9, '10': 'message'},
    {'1': 'retryable', '3': 3, '4': 1, '5': 8, '10': 'retryable'},
    {'1': 'detail_json', '3': 4, '4': 1, '5': 9, '10': 'detailJson'},
  ],
};

/// Descriptor for `ProtocolError`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List protocolErrorDescriptor = $convert.base64Decode(
    'Cg1Qcm90b2NvbEVycm9yEikKBGNvZGUYASABKA4yFS5jb25kdWl0LnYyLkVycm9yQ29kZVIEY2'
    '9kZRIYCgdtZXNzYWdlGAIgASgJUgdtZXNzYWdlEhwKCXJldHJ5YWJsZRgDIAEoCFIJcmV0cnlh'
    'YmxlEh8KC2RldGFpbF9qc29uGAQgASgJUgpkZXRhaWxKc29u');

@$core.Deprecated('Use listSessionsRequestDescriptor instead')
const ListSessionsRequest$json = {
  '1': 'ListSessionsRequest',
  '2': [
    {'1': 'include_archived', '3': 1, '4': 1, '5': 8, '10': 'includeArchived'},
    {'1': 'agent_id_filter', '3': 2, '4': 1, '5': 9, '10': 'agentIdFilter'},
    {'1': 'page_size', '3': 3, '4': 1, '5': 5, '10': 'pageSize'},
  ],
};

/// Descriptor for `ListSessionsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSessionsRequestDescriptor = $convert.base64Decode(
    'ChNMaXN0U2Vzc2lvbnNSZXF1ZXN0EikKEGluY2x1ZGVfYXJjaGl2ZWQYASABKAhSD2luY2x1ZG'
    'VBcmNoaXZlZBImCg9hZ2VudF9pZF9maWx0ZXIYAiABKAlSDWFnZW50SWRGaWx0ZXISGwoJcGFn'
    'ZV9zaXplGAMgASgFUghwYWdlU2l6ZQ==');

@$core.Deprecated('Use listSessionsResponseDescriptor instead')
const ListSessionsResponse$json = {
  '1': 'ListSessionsResponse',
  '2': [
    {
      '1': 'sessions',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.conduit.v2.Session',
      '10': 'sessions'
    },
    {'1': 'host_seq', '3': 2, '4': 1, '5': 4, '10': 'hostSeq'},
  ],
};

/// Descriptor for `ListSessionsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSessionsResponseDescriptor = $convert.base64Decode(
    'ChRMaXN0U2Vzc2lvbnNSZXNwb25zZRIvCghzZXNzaW9ucxgBIAMoCzITLmNvbmR1aXQudjIuU2'
    'Vzc2lvblIIc2Vzc2lvbnMSGQoIaG9zdF9zZXEYAiABKARSB2hvc3RTZXE=');

@$core.Deprecated('Use createSessionRequestDescriptor instead')
const CreateSessionRequest$json = {
  '1': 'CreateSessionRequest',
  '2': [
    {'1': 'agent_id', '3': 1, '4': 1, '5': 9, '10': 'agentId'},
    {'1': 'workspace_root', '3': 2, '4': 1, '5': 9, '10': 'workspaceRoot'},
    {'1': 'title', '3': 3, '4': 1, '5': 9, '10': 'title'},
    {'1': 'initial_prompt', '3': 4, '4': 1, '5': 9, '10': 'initialPrompt'},
    {
      '1': 'model_override',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ModelSelection',
      '10': 'modelOverride'
    },
    {
      '1': 'setting_overrides',
      '3': 6,
      '4': 3,
      '5': 11,
      '6': '.conduit.v2.SettingValue',
      '10': 'settingOverrides'
    },
    {'1': 'options_json', '3': 7, '4': 1, '5': 9, '10': 'optionsJson'},
  ],
};

/// Descriptor for `CreateSessionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createSessionRequestDescriptor = $convert.base64Decode(
    'ChRDcmVhdGVTZXNzaW9uUmVxdWVzdBIZCghhZ2VudF9pZBgBIAEoCVIHYWdlbnRJZBIlCg53b3'
    'Jrc3BhY2Vfcm9vdBgCIAEoCVINd29ya3NwYWNlUm9vdBIUCgV0aXRsZRgDIAEoCVIFdGl0bGUS'
    'JQoOaW5pdGlhbF9wcm9tcHQYBCABKAlSDWluaXRpYWxQcm9tcHQSQQoObW9kZWxfb3ZlcnJpZG'
    'UYBSABKAsyGi5jb25kdWl0LnYyLk1vZGVsU2VsZWN0aW9uUg1tb2RlbE92ZXJyaWRlEkUKEXNl'
    'dHRpbmdfb3ZlcnJpZGVzGAYgAygLMhguY29uZHVpdC52Mi5TZXR0aW5nVmFsdWVSEHNldHRpbm'
    'dPdmVycmlkZXMSIQoMb3B0aW9uc19qc29uGAcgASgJUgtvcHRpb25zSnNvbg==');

@$core.Deprecated('Use createSessionResponseDescriptor instead')
const CreateSessionResponse$json = {
  '1': 'CreateSessionResponse',
  '2': [
    {
      '1': 'session',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.Session',
      '10': 'session'
    },
  ],
};

/// Descriptor for `CreateSessionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createSessionResponseDescriptor = $convert.base64Decode(
    'ChVDcmVhdGVTZXNzaW9uUmVzcG9uc2USLQoHc2Vzc2lvbhgBIAEoCzITLmNvbmR1aXQudjIuU2'
    'Vzc2lvblIHc2Vzc2lvbg==');

@$core.Deprecated('Use updateSessionRequestDescriptor instead')
const UpdateSessionRequest$json = {
  '1': 'UpdateSessionRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'title', '3': 2, '4': 1, '5': 9, '9': 0, '10': 'title', '17': true},
    {'1': 'pinned', '3': 3, '4': 1, '5': 8, '9': 1, '10': 'pinned', '17': true},
    {
      '1': 'starred',
      '3': 4,
      '4': 1,
      '5': 8,
      '9': 2,
      '10': 'starred',
      '17': true
    },
    {
      '1': 'archived',
      '3': 5,
      '4': 1,
      '5': 8,
      '9': 3,
      '10': 'archived',
      '17': true
    },
  ],
  '8': [
    {'1': '_title'},
    {'1': '_pinned'},
    {'1': '_starred'},
    {'1': '_archived'},
  ],
};

/// Descriptor for `UpdateSessionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateSessionRequestDescriptor = $convert.base64Decode(
    'ChRVcGRhdGVTZXNzaW9uUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQSGQ'
    'oFdGl0bGUYAiABKAlIAFIFdGl0bGWIAQESGwoGcGlubmVkGAMgASgISAFSBnBpbm5lZIgBARId'
    'CgdzdGFycmVkGAQgASgISAJSB3N0YXJyZWSIAQESHwoIYXJjaGl2ZWQYBSABKAhIA1IIYXJjaG'
    'l2ZWSIAQFCCAoGX3RpdGxlQgkKB19waW5uZWRCCgoIX3N0YXJyZWRCCwoJX2FyY2hpdmVk');

@$core.Deprecated('Use updateSessionResponseDescriptor instead')
const UpdateSessionResponse$json = {
  '1': 'UpdateSessionResponse',
  '2': [
    {
      '1': 'session',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.Session',
      '10': 'session'
    },
  ],
};

/// Descriptor for `UpdateSessionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateSessionResponseDescriptor = $convert.base64Decode(
    'ChVVcGRhdGVTZXNzaW9uUmVzcG9uc2USLQoHc2Vzc2lvbhgBIAEoCzITLmNvbmR1aXQudjIuU2'
    'Vzc2lvblIHc2Vzc2lvbg==');

@$core.Deprecated('Use deleteSessionRequestDescriptor instead')
const DeleteSessionRequest$json = {
  '1': 'DeleteSessionRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'local_only', '3': 2, '4': 1, '5': 8, '10': 'localOnly'},
  ],
};

/// Descriptor for `DeleteSessionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteSessionRequestDescriptor = $convert.base64Decode(
    'ChREZWxldGVTZXNzaW9uUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQSHQ'
    'oKbG9jYWxfb25seRgCIAEoCFIJbG9jYWxPbmx5');

@$core.Deprecated('Use deleteSessionResponseDescriptor instead')
const DeleteSessionResponse$json = {
  '1': 'DeleteSessionResponse',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'deleted', '3': 2, '4': 1, '5': 8, '10': 'deleted'},
    {'1': 'remote_deleted', '3': 3, '4': 1, '5': 8, '10': 'remoteDeleted'},
  ],
};

/// Descriptor for `DeleteSessionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteSessionResponseDescriptor = $convert.base64Decode(
    'ChVEZWxldGVTZXNzaW9uUmVzcG9uc2USHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklkEh'
    'gKB2RlbGV0ZWQYAiABKAhSB2RlbGV0ZWQSJQoOcmVtb3RlX2RlbGV0ZWQYAyABKAhSDXJlbW90'
    'ZURlbGV0ZWQ=');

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
      '6': '.conduit.v2.Session',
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
    'ChVBdHRhY2hTZXNzaW9uUmVzcG9uc2USLQoHc2Vzc2lvbhgBIAEoCzITLmNvbmR1aXQudjIuU2'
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

@$core.Deprecated('Use fetchHistoryPageRequestDescriptor instead')
const FetchHistoryPageRequest$json = {
  '1': 'FetchHistoryPageRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'before_cursor', '3': 2, '4': 1, '5': 9, '10': 'beforeCursor'},
    {'1': 'limit', '3': 3, '4': 1, '5': 5, '10': 'limit'},
  ],
};

/// Descriptor for `FetchHistoryPageRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List fetchHistoryPageRequestDescriptor = $convert.base64Decode(
    'ChdGZXRjaEhpc3RvcnlQYWdlUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSW'
    'QSIwoNYmVmb3JlX2N1cnNvchgCIAEoCVIMYmVmb3JlQ3Vyc29yEhQKBWxpbWl0GAMgASgFUgVs'
    'aW1pdA==');

@$core.Deprecated('Use fetchHistoryPageResponseDescriptor instead')
const FetchHistoryPageResponse$json = {
  '1': 'FetchHistoryPageResponse',
  '2': [
    {
      '1': 'items',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.conduit.v2.Item',
      '10': 'items'
    },
    {'1': 'has_more', '3': 2, '4': 1, '5': 8, '10': 'hasMore'},
    {'1': 'next_cursor', '3': 3, '4': 1, '5': 9, '10': 'nextCursor'},
  ],
};

/// Descriptor for `FetchHistoryPageResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List fetchHistoryPageResponseDescriptor = $convert.base64Decode(
    'ChhGZXRjaEhpc3RvcnlQYWdlUmVzcG9uc2USJgoFaXRlbXMYASADKAsyEC5jb25kdWl0LnYyLk'
    'l0ZW1SBWl0ZW1zEhkKCGhhc19tb3JlGAIgASgIUgdoYXNNb3JlEh8KC25leHRfY3Vyc29yGAMg'
    'ASgJUgpuZXh0Q3Vyc29y');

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
    {
      '1': 'model_override',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ModelSelection',
      '10': 'modelOverride'
    },
    {
      '1': 'setting_overrides',
      '3': 5,
      '4': 3,
      '5': 11,
      '6': '.conduit.v2.SettingValue',
      '10': 'settingOverrides'
    },
    {'1': 'options_json', '3': 6, '4': 1, '5': 9, '10': 'optionsJson'},
  ],
};

/// Descriptor for `SendTurnRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sendTurnRequestDescriptor = $convert.base64Decode(
    'Cg9TZW5kVHVyblJlcXVlc3QSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklkEhYKBnByb2'
    '1wdBgCIAEoCVIGcHJvbXB0Ei4KE2F0dGFjaG1lbnRfYmxvYl9pZHMYAyADKAlSEWF0dGFjaG1l'
    'bnRCbG9iSWRzEkEKDm1vZGVsX292ZXJyaWRlGAQgASgLMhouY29uZHVpdC52Mi5Nb2RlbFNlbG'
    'VjdGlvblINbW9kZWxPdmVycmlkZRJFChFzZXR0aW5nX292ZXJyaWRlcxgFIAMoCzIYLmNvbmR1'
    'aXQudjIuU2V0dGluZ1ZhbHVlUhBzZXR0aW5nT3ZlcnJpZGVzEiEKDG9wdGlvbnNfanNvbhgGIA'
    'EoCVILb3B0aW9uc0pzb24=');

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

@$core.Deprecated('Use listQueuedTurnsRequestDescriptor instead')
const ListQueuedTurnsRequest$json = {
  '1': 'ListQueuedTurnsRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
  ],
};

/// Descriptor for `ListQueuedTurnsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listQueuedTurnsRequestDescriptor =
    $convert.base64Decode(
        'ChZMaXN0UXVldWVkVHVybnNSZXF1ZXN0Eh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZA'
        '==');

@$core.Deprecated('Use listQueuedTurnsResponseDescriptor instead')
const ListQueuedTurnsResponse$json = {
  '1': 'ListQueuedTurnsResponse',
  '2': [
    {
      '1': 'queue',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.QueueState',
      '10': 'queue'
    },
  ],
};

/// Descriptor for `ListQueuedTurnsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listQueuedTurnsResponseDescriptor =
    $convert.base64Decode(
        'ChdMaXN0UXVldWVkVHVybnNSZXNwb25zZRIsCgVxdWV1ZRgBIAEoCzIWLmNvbmR1aXQudjIuUX'
        'VldWVTdGF0ZVIFcXVldWU=');

@$core.Deprecated('Use enqueueTurnRequestDescriptor instead')
const EnqueueTurnRequest$json = {
  '1': 'EnqueueTurnRequest',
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
    {
      '1': 'model_override',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ModelSelection',
      '10': 'modelOverride'
    },
    {
      '1': 'setting_overrides',
      '3': 5,
      '4': 3,
      '5': 11,
      '6': '.conduit.v2.SettingValue',
      '10': 'settingOverrides'
    },
  ],
};

/// Descriptor for `EnqueueTurnRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List enqueueTurnRequestDescriptor = $convert.base64Decode(
    'ChJFbnF1ZXVlVHVyblJlcXVlc3QSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklkEhYKBn'
    'Byb21wdBgCIAEoCVIGcHJvbXB0Ei4KE2F0dGFjaG1lbnRfYmxvYl9pZHMYAyADKAlSEWF0dGFj'
    'aG1lbnRCbG9iSWRzEkEKDm1vZGVsX292ZXJyaWRlGAQgASgLMhouY29uZHVpdC52Mi5Nb2RlbF'
    'NlbGVjdGlvblINbW9kZWxPdmVycmlkZRJFChFzZXR0aW5nX292ZXJyaWRlcxgFIAMoCzIYLmNv'
    'bmR1aXQudjIuU2V0dGluZ1ZhbHVlUhBzZXR0aW5nT3ZlcnJpZGVz');

@$core.Deprecated('Use enqueueTurnResponseDescriptor instead')
const EnqueueTurnResponse$json = {
  '1': 'EnqueueTurnResponse',
  '2': [
    {
      '1': 'queued_turn',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.QueuedTurn',
      '10': 'queuedTurn'
    },
    {
      '1': 'queue',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.QueueState',
      '10': 'queue'
    },
  ],
};

/// Descriptor for `EnqueueTurnResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List enqueueTurnResponseDescriptor = $convert.base64Decode(
    'ChNFbnF1ZXVlVHVyblJlc3BvbnNlEjcKC3F1ZXVlZF90dXJuGAEgASgLMhYuY29uZHVpdC52Mi'
    '5RdWV1ZWRUdXJuUgpxdWV1ZWRUdXJuEiwKBXF1ZXVlGAIgASgLMhYuY29uZHVpdC52Mi5RdWV1'
    'ZVN0YXRlUgVxdWV1ZQ==');

@$core.Deprecated('Use removeQueuedTurnRequestDescriptor instead')
const RemoveQueuedTurnRequest$json = {
  '1': 'RemoveQueuedTurnRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'queue_id', '3': 2, '4': 1, '5': 9, '10': 'queueId'},
  ],
};

/// Descriptor for `RemoveQueuedTurnRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List removeQueuedTurnRequestDescriptor =
    $convert.base64Decode(
        'ChdSZW1vdmVRdWV1ZWRUdXJuUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSW'
        'QSGQoIcXVldWVfaWQYAiABKAlSB3F1ZXVlSWQ=');

@$core.Deprecated('Use removeQueuedTurnResponseDescriptor instead')
const RemoveQueuedTurnResponse$json = {
  '1': 'RemoveQueuedTurnResponse',
  '2': [
    {
      '1': 'queue',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.QueueState',
      '10': 'queue'
    },
  ],
};

/// Descriptor for `RemoveQueuedTurnResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List removeQueuedTurnResponseDescriptor =
    $convert.base64Decode(
        'ChhSZW1vdmVRdWV1ZWRUdXJuUmVzcG9uc2USLAoFcXVldWUYASABKAsyFi5jb25kdWl0LnYyLl'
        'F1ZXVlU3RhdGVSBXF1ZXVl');

@$core.Deprecated('Use flushQueueNowRequestDescriptor instead')
const FlushQueueNowRequest$json = {
  '1': 'FlushQueueNowRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'queue_id', '3': 2, '4': 1, '5': 9, '10': 'queueId'},
  ],
};

/// Descriptor for `FlushQueueNowRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List flushQueueNowRequestDescriptor = $convert.base64Decode(
    'ChRGbHVzaFF1ZXVlTm93UmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQSGQ'
    'oIcXVldWVfaWQYAiABKAlSB3F1ZXVlSWQ=');

@$core.Deprecated('Use flushQueueNowResponseDescriptor instead')
const FlushQueueNowResponse$json = {
  '1': 'FlushQueueNowResponse',
  '2': [
    {'1': 'turn_id', '3': 1, '4': 1, '5': 9, '10': 'turnId'},
    {
      '1': 'queue',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.QueueState',
      '10': 'queue'
    },
  ],
};

/// Descriptor for `FlushQueueNowResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List flushQueueNowResponseDescriptor = $convert.base64Decode(
    'ChVGbHVzaFF1ZXVlTm93UmVzcG9uc2USFwoHdHVybl9pZBgBIAEoCVIGdHVybklkEiwKBXF1ZX'
    'VlGAIgASgLMhYuY29uZHVpdC52Mi5RdWV1ZVN0YXRlUgVxdWV1ZQ==');

@$core.Deprecated('Use resumeQueueRequestDescriptor instead')
const ResumeQueueRequest$json = {
  '1': 'ResumeQueueRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
  ],
};

/// Descriptor for `ResumeQueueRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List resumeQueueRequestDescriptor =
    $convert.base64Decode(
        'ChJSZXN1bWVRdWV1ZVJlcXVlc3QSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklk');

@$core.Deprecated('Use resumeQueueResponseDescriptor instead')
const ResumeQueueResponse$json = {
  '1': 'ResumeQueueResponse',
  '2': [
    {
      '1': 'queue',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.QueueState',
      '10': 'queue'
    },
  ],
};

/// Descriptor for `ResumeQueueResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List resumeQueueResponseDescriptor = $convert.base64Decode(
    'ChNSZXN1bWVRdWV1ZVJlc3BvbnNlEiwKBXF1ZXVlGAEgASgLMhYuY29uZHVpdC52Mi5RdWV1ZV'
    'N0YXRlUgVxdWV1ZQ==');

@$core.Deprecated('Use decideApprovalRequestDescriptor instead')
const DecideApprovalRequest$json = {
  '1': 'DecideApprovalRequest',
  '2': [
    {
      '1': 'decision',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ApprovalDecision',
      '10': 'decision'
    },
  ],
};

/// Descriptor for `DecideApprovalRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List decideApprovalRequestDescriptor = $convert.base64Decode(
    'ChVEZWNpZGVBcHByb3ZhbFJlcXVlc3QSOAoIZGVjaXNpb24YASABKAsyHC5jb25kdWl0LnYyLk'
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
      '6': '.conduit.v2.Approval',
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
    'ChZEZWNpZGVBcHByb3ZhbFJlc3BvbnNlEjAKCGFwcHJvdmFsGAEgASgLMhQuY29uZHVpdC52Mi'
    '5BcHByb3ZhbFIIYXBwcm92YWwSKwoRaWRlbXBvdGVudF9yZXBsYXkYAiABKAhSEGlkZW1wb3Rl'
    'bnRSZXBsYXkSGgoIY29uZmxpY3QYAyABKAhSCGNvbmZsaWN0');

@$core.Deprecated('Use prepareFileAccessRequestDescriptor instead')
const PrepareFileAccessRequest$json = {
  '1': 'PrepareFileAccessRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'path', '3': 2, '4': 1, '5': 9, '10': 'path'},
  ],
};

/// Descriptor for `PrepareFileAccessRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List prepareFileAccessRequestDescriptor =
    $convert.base64Decode(
        'ChhQcmVwYXJlRmlsZUFjY2Vzc1JlcXVlc3QSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbk'
        'lkEhIKBHBhdGgYAiABKAlSBHBhdGg=');

@$core.Deprecated('Use prepareFileAccessResponseDescriptor instead')
const PrepareFileAccessResponse$json = {
  '1': 'PrepareFileAccessResponse',
  '2': [
    {'1': 'name', '3': 1, '4': 1, '5': 9, '10': 'name'},
    {'1': 'resolved_path', '3': 2, '4': 1, '5': 9, '10': 'resolvedPath'},
    {'1': 'size_bytes', '3': 3, '4': 1, '5': 3, '10': 'sizeBytes'},
    {'1': 'mime_type', '3': 4, '4': 1, '5': 9, '10': 'mimeType'},
    {'1': 'is_text', '3': 5, '4': 1, '5': 8, '10': 'isText'},
    {'1': 'is_image', '3': 6, '4': 1, '5': 8, '10': 'isImage'},
    {'1': 'can_preview', '3': 7, '4': 1, '5': 8, '10': 'canPreview'},
    {'1': 'blob_id', '3': 8, '4': 1, '5': 9, '10': 'blobId'},
    {'1': 'preview_text', '3': 9, '4': 1, '5': 9, '10': 'previewText'},
  ],
};

/// Descriptor for `PrepareFileAccessResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List prepareFileAccessResponseDescriptor = $convert.base64Decode(
    'ChlQcmVwYXJlRmlsZUFjY2Vzc1Jlc3BvbnNlEhIKBG5hbWUYASABKAlSBG5hbWUSIwoNcmVzb2'
    'x2ZWRfcGF0aBgCIAEoCVIMcmVzb2x2ZWRQYXRoEh0KCnNpemVfYnl0ZXMYAyABKANSCXNpemVC'
    'eXRlcxIbCgltaW1lX3R5cGUYBCABKAlSCG1pbWVUeXBlEhcKB2lzX3RleHQYBSABKAhSBmlzVG'
    'V4dBIZCghpc19pbWFnZRgGIAEoCFIHaXNJbWFnZRIfCgtjYW5fcHJldmlldxgHIAEoCFIKY2Fu'
    'UHJldmlldxIXCgdibG9iX2lkGAggASgJUgZibG9iSWQSIQoMcHJldmlld190ZXh0GAkgASgJUg'
    'twcmV2aWV3VGV4dA==');

@$core.Deprecated('Use getImageThumbnailRequestDescriptor instead')
const GetImageThumbnailRequest$json = {
  '1': 'GetImageThumbnailRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'path', '3': 2, '4': 1, '5': 9, '10': 'path'},
    {'1': 'max_dim', '3': 3, '4': 1, '5': 5, '10': 'maxDim'},
  ],
};

/// Descriptor for `GetImageThumbnailRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getImageThumbnailRequestDescriptor =
    $convert.base64Decode(
        'ChhHZXRJbWFnZVRodW1ibmFpbFJlcXVlc3QSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbk'
        'lkEhIKBHBhdGgYAiABKAlSBHBhdGgSFwoHbWF4X2RpbRgDIAEoBVIGbWF4RGlt');

@$core.Deprecated('Use getImageThumbnailResponseDescriptor instead')
const GetImageThumbnailResponse$json = {
  '1': 'GetImageThumbnailResponse',
  '2': [
    {'1': 'mime_type', '3': 1, '4': 1, '5': 9, '10': 'mimeType'},
    {'1': 'thumbnail_data', '3': 2, '4': 1, '5': 12, '10': 'thumbnailData'},
    {'1': 'width', '3': 3, '4': 1, '5': 5, '10': 'width'},
    {'1': 'height', '3': 4, '4': 1, '5': 5, '10': 'height'},
    {'1': 'fallback_blob_id', '3': 5, '4': 1, '5': 9, '10': 'fallbackBlobId'},
  ],
};

/// Descriptor for `GetImageThumbnailResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getImageThumbnailResponseDescriptor = $convert.base64Decode(
    'ChlHZXRJbWFnZVRodW1ibmFpbFJlc3BvbnNlEhsKCW1pbWVfdHlwZRgBIAEoCVIIbWltZVR5cG'
    'USJQoOdGh1bWJuYWlsX2RhdGEYAiABKAxSDXRodW1ibmFpbERhdGESFAoFd2lkdGgYAyABKAVS'
    'BXdpZHRoEhYKBmhlaWdodBgEIAEoBVIGaGVpZ2h0EigKEGZhbGxiYWNrX2Jsb2JfaWQYBSABKA'
    'lSDmZhbGxiYWNrQmxvYklk');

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
    {
      '1': 'attachment',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.AttachmentRef',
      '10': 'attachment'
    },
  ],
};

/// Descriptor for `UploadBlobChunkResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List uploadBlobChunkResponseDescriptor = $convert.base64Decode(
    'ChdVcGxvYWRCbG9iQ2h1bmtSZXNwb25zZRIbCgl1cGxvYWRfaWQYASABKAlSCHVwbG9hZElkEi'
    'UKDnJlY2VpdmVkX2J5dGVzGAIgASgDUg1yZWNlaXZlZEJ5dGVzEhwKCWNvbXBsZXRlZBgDIAEo'
    'CFIJY29tcGxldGVkEhcKB2Jsb2JfaWQYBCABKAlSBmJsb2JJZBIdCgpzaGEyNTZfaGV4GAUgAS'
    'gJUglzaGEyNTZIZXgSGwoJbWltZV90eXBlGAYgASgJUghtaW1lVHlwZRIdCgpzaXplX2J5dGVz'
    'GAcgASgDUglzaXplQnl0ZXMSOQoKYXR0YWNobWVudBgIIAEoCzIZLmNvbmR1aXQudjIuQXR0YW'
    'NobWVudFJlZlIKYXR0YWNobWVudA==');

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
      '6': '.conduit.v2.ControlCatalog',
      '10': 'catalog'
    },
  ],
};

/// Descriptor for `GetControlCatalogResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getControlCatalogResponseDescriptor =
    $convert.base64Decode(
        'ChlHZXRDb250cm9sQ2F0YWxvZ1Jlc3BvbnNlEjQKB2NhdGFsb2cYASABKAsyGi5jb25kdWl0Ln'
        'YyLkNvbnRyb2xDYXRhbG9nUgdjYXRhbG9n');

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
      '6': '.conduit.v2.ModelSelection',
      '10': 'model'
    },
    {
      '1': 'settings',
      '3': 3,
      '4': 3,
      '5': 11,
      '6': '.conduit.v2.SettingValue',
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
    '9uSWQSMAoFbW9kZWwYAiABKAsyGi5jb25kdWl0LnYyLk1vZGVsU2VsZWN0aW9uUgVtb2RlbBI0'
    'CghzZXR0aW5ncxgDIAMoCzIYLmNvbmR1aXQudjIuU2V0dGluZ1ZhbHVlUghzZXR0aW5ncxI6Ch'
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
      '6': '.conduit.v2.Session',
      '10': 'session'
    },
    {
      '1': 'active_model',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ModelSelection',
      '10': 'activeModel'
    },
    {
      '1': 'active_settings',
      '3': 3,
      '4': 3,
      '5': 11,
      '6': '.conduit.v2.SettingValue',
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
    'QudjIuU2Vzc2lvblIHc2Vzc2lvbhI9CgxhY3RpdmVfbW9kZWwYAiABKAsyGi5jb25kdWl0LnYy'
    'Lk1vZGVsU2VsZWN0aW9uUgthY3RpdmVNb2RlbBJBCg9hY3RpdmVfc2V0dGluZ3MYAyADKAsyGC'
    '5jb25kdWl0LnYyLlNldHRpbmdWYWx1ZVIOYWN0aXZlU2V0dGluZ3MSKQoQY29udHJvbF9yZXZp'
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
      '6': '.conduit.v2.Session',
      '10': 'updatedSession'
    },
    {
      '1': 'created_session',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.Session',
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
    'UgASgEUgthY2NlcHRlZFNlcRI8Cg91cGRhdGVkX3Nlc3Npb24YBiABKAsyEy5jb25kdWl0LnYy'
    'LlNlc3Npb25SDnVwZGF0ZWRTZXNzaW9uEjwKD2NyZWF0ZWRfc2Vzc2lvbhgHIAEoCzITLmNvbm'
    'R1aXQudjIuU2Vzc2lvblIOY3JlYXRlZFNlc3Npb24SHwoLZGV0YWlsX2pzb24YCCABKAlSCmRl'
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
      '6': '.conduit.v2.SubagentGraph',
      '10': 'graph'
    },
  ],
};

/// Descriptor for `GetSubagentGraphResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getSubagentGraphResponseDescriptor =
    $convert.base64Decode(
        'ChhHZXRTdWJhZ2VudEdyYXBoUmVzcG9uc2USLwoFZ3JhcGgYASABKAsyGS5jb25kdWl0LnYyLl'
        'N1YmFnZW50R3JhcGhSBWdyYXBo');

@$core.Deprecated('Use listAutomationsRequestDescriptor instead')
const ListAutomationsRequest$json = {
  '1': 'ListAutomationsRequest',
  '2': [
    {'1': 'agent_id_filter', '3': 1, '4': 1, '5': 9, '10': 'agentIdFilter'},
  ],
};

/// Descriptor for `ListAutomationsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listAutomationsRequestDescriptor =
    $convert.base64Decode(
        'ChZMaXN0QXV0b21hdGlvbnNSZXF1ZXN0EiYKD2FnZW50X2lkX2ZpbHRlchgBIAEoCVINYWdlbn'
        'RJZEZpbHRlcg==');

@$core.Deprecated('Use listAutomationsResponseDescriptor instead')
const ListAutomationsResponse$json = {
  '1': 'ListAutomationsResponse',
  '2': [
    {
      '1': 'jobs',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.conduit.v2.AutomationJob',
      '10': 'jobs'
    },
  ],
};

/// Descriptor for `ListAutomationsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listAutomationsResponseDescriptor =
    $convert.base64Decode(
        'ChdMaXN0QXV0b21hdGlvbnNSZXNwb25zZRItCgRqb2JzGAEgAygLMhkuY29uZHVpdC52Mi5BdX'
        'RvbWF0aW9uSm9iUgRqb2Jz');

@$core.Deprecated('Use triggerAutomationRequestDescriptor instead')
const TriggerAutomationRequest$json = {
  '1': 'TriggerAutomationRequest',
  '2': [
    {'1': 'automation_id', '3': 1, '4': 1, '5': 9, '10': 'automationId'},
    {'1': 'agent_id', '3': 2, '4': 1, '5': 9, '10': 'agentId'},
  ],
};

/// Descriptor for `TriggerAutomationRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List triggerAutomationRequestDescriptor =
    $convert.base64Decode(
        'ChhUcmlnZ2VyQXV0b21hdGlvblJlcXVlc3QSIwoNYXV0b21hdGlvbl9pZBgBIAEoCVIMYXV0b2'
        '1hdGlvbklkEhkKCGFnZW50X2lkGAIgASgJUgdhZ2VudElk');

@$core.Deprecated('Use triggerAutomationResponseDescriptor instead')
const TriggerAutomationResponse$json = {
  '1': 'TriggerAutomationResponse',
  '2': [
    {'1': 'automation_id', '3': 1, '4': 1, '5': 9, '10': 'automationId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
  ],
};

/// Descriptor for `TriggerAutomationResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List triggerAutomationResponseDescriptor =
    $convert.base64Decode(
        'ChlUcmlnZ2VyQXV0b21hdGlvblJlc3BvbnNlEiMKDWF1dG9tYXRpb25faWQYASABKAlSDGF1dG'
        '9tYXRpb25JZBIdCgpzZXNzaW9uX2lkGAIgASgJUglzZXNzaW9uSWQ=');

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
      '6': '.conduit.v2.UsageStatsReport',
      '10': 'report'
    },
  ],
};

/// Descriptor for `GetUsageStatsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getUsageStatsResponseDescriptor = $convert.base64Decode(
    'ChVHZXRVc2FnZVN0YXRzUmVzcG9uc2USNAoGcmVwb3J0GAEgASgLMhwuY29uZHVpdC52Mi5Vc2'
    'FnZVN0YXRzUmVwb3J0UgZyZXBvcnQ=');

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
      '6': '.conduit.v2.ListSessionsRequest',
      '9': 0,
      '10': 'listSessions'
    },
    {
      '1': 'create_session',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.CreateSessionRequest',
      '9': 0,
      '10': 'createSession'
    },
    {
      '1': 'update_session',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.UpdateSessionRequest',
      '9': 0,
      '10': 'updateSession'
    },
    {
      '1': 'delete_session',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.DeleteSessionRequest',
      '9': 0,
      '10': 'deleteSession'
    },
    {
      '1': 'attach_session',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.AttachSessionRequest',
      '9': 0,
      '10': 'attachSession'
    },
    {
      '1': 'detach_session',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.DetachSessionRequest',
      '9': 0,
      '10': 'detachSession'
    },
    {
      '1': 'fetch_history_page',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.FetchHistoryPageRequest',
      '9': 0,
      '10': 'fetchHistoryPage'
    },
    {
      '1': 'send_turn',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.SendTurnRequest',
      '9': 0,
      '10': 'sendTurn'
    },
    {
      '1': 'cancel_turn',
      '3': 18,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.CancelTurnRequest',
      '9': 0,
      '10': 'cancelTurn'
    },
    {
      '1': 'list_queued_turns',
      '3': 19,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ListQueuedTurnsRequest',
      '9': 0,
      '10': 'listQueuedTurns'
    },
    {
      '1': 'enqueue_turn',
      '3': 20,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.EnqueueTurnRequest',
      '9': 0,
      '10': 'enqueueTurn'
    },
    {
      '1': 'remove_queued_turn',
      '3': 21,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.RemoveQueuedTurnRequest',
      '9': 0,
      '10': 'removeQueuedTurn'
    },
    {
      '1': 'flush_queue_now',
      '3': 22,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.FlushQueueNowRequest',
      '9': 0,
      '10': 'flushQueueNow'
    },
    {
      '1': 'resume_queue',
      '3': 23,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ResumeQueueRequest',
      '9': 0,
      '10': 'resumeQueue'
    },
    {
      '1': 'decide_approval',
      '3': 24,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.DecideApprovalRequest',
      '9': 0,
      '10': 'decideApproval'
    },
    {
      '1': 'prepare_file_access',
      '3': 25,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.PrepareFileAccessRequest',
      '9': 0,
      '10': 'prepareFileAccess'
    },
    {
      '1': 'get_image_thumbnail',
      '3': 26,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.GetImageThumbnailRequest',
      '9': 0,
      '10': 'getImageThumbnail'
    },
    {
      '1': 'fetch_blob',
      '3': 27,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.FetchBlobRequest',
      '9': 0,
      '10': 'fetchBlob'
    },
    {
      '1': 'upload_blob_chunk',
      '3': 28,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.UploadBlobChunkRequest',
      '9': 0,
      '10': 'uploadBlobChunk'
    },
    {
      '1': 'get_control_catalog',
      '3': 29,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.GetControlCatalogRequest',
      '9': 0,
      '10': 'getControlCatalog'
    },
    {
      '1': 'update_session_config',
      '3': 30,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.UpdateSessionConfigRequest',
      '9': 0,
      '10': 'updateSessionConfig'
    },
    {
      '1': 'execute_slash_command',
      '3': 31,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ExecuteSlashCommandRequest',
      '9': 0,
      '10': 'executeSlashCommand'
    },
    {
      '1': 'get_subagent_graph',
      '3': 32,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.GetSubagentGraphRequest',
      '9': 0,
      '10': 'getSubagentGraph'
    },
    {
      '1': 'list_automations',
      '3': 33,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ListAutomationsRequest',
      '9': 0,
      '10': 'listAutomations'
    },
    {
      '1': 'trigger_automation',
      '3': 34,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.TriggerAutomationRequest',
      '9': 0,
      '10': 'triggerAutomation'
    },
    {
      '1': 'get_usage_stats',
      '3': 35,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.GetUsageStatsRequest',
      '9': 0,
      '10': 'getUsageStats'
    },
    {
      '1': 'invoke_extension',
      '3': 36,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.InvokeExtensionRequest',
      '9': 0,
      '10': 'invokeExtension'
    },
  ],
  '8': [
    {'1': 'body'},
  ],
};

/// Descriptor for `Command`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List commandDescriptor = $convert.base64Decode(
    'CgdDb21tYW5kEhUKBmNtZF9pZBgBIAEoCVIFY21kSWQSHAoKc2VudF9hdF9tcxgCIAEoA1IIc2'
    'VudEF0TXMSRgoNbGlzdF9zZXNzaW9ucxgKIAEoCzIfLmNvbmR1aXQudjIuTGlzdFNlc3Npb25z'
    'UmVxdWVzdEgAUgxsaXN0U2Vzc2lvbnMSSQoOY3JlYXRlX3Nlc3Npb24YCyABKAsyIC5jb25kdW'
    'l0LnYyLkNyZWF0ZVNlc3Npb25SZXF1ZXN0SABSDWNyZWF0ZVNlc3Npb24SSQoOdXBkYXRlX3Nl'
    'c3Npb24YDCABKAsyIC5jb25kdWl0LnYyLlVwZGF0ZVNlc3Npb25SZXF1ZXN0SABSDXVwZGF0ZV'
    'Nlc3Npb24SSQoOZGVsZXRlX3Nlc3Npb24YDSABKAsyIC5jb25kdWl0LnYyLkRlbGV0ZVNlc3Np'
    'b25SZXF1ZXN0SABSDWRlbGV0ZVNlc3Npb24SSQoOYXR0YWNoX3Nlc3Npb24YDiABKAsyIC5jb2'
    '5kdWl0LnYyLkF0dGFjaFNlc3Npb25SZXF1ZXN0SABSDWF0dGFjaFNlc3Npb24SSQoOZGV0YWNo'
    'X3Nlc3Npb24YDyABKAsyIC5jb25kdWl0LnYyLkRldGFjaFNlc3Npb25SZXF1ZXN0SABSDWRldG'
    'FjaFNlc3Npb24SUwoSZmV0Y2hfaGlzdG9yeV9wYWdlGBAgASgLMiMuY29uZHVpdC52Mi5GZXRj'
    'aEhpc3RvcnlQYWdlUmVxdWVzdEgAUhBmZXRjaEhpc3RvcnlQYWdlEjoKCXNlbmRfdHVybhgRIA'
    'EoCzIbLmNvbmR1aXQudjIuU2VuZFR1cm5SZXF1ZXN0SABSCHNlbmRUdXJuEkAKC2NhbmNlbF90'
    'dXJuGBIgASgLMh0uY29uZHVpdC52Mi5DYW5jZWxUdXJuUmVxdWVzdEgAUgpjYW5jZWxUdXJuEl'
    'AKEWxpc3RfcXVldWVkX3R1cm5zGBMgASgLMiIuY29uZHVpdC52Mi5MaXN0UXVldWVkVHVybnNS'
    'ZXF1ZXN0SABSD2xpc3RRdWV1ZWRUdXJucxJDCgxlbnF1ZXVlX3R1cm4YFCABKAsyHi5jb25kdW'
    'l0LnYyLkVucXVldWVUdXJuUmVxdWVzdEgAUgtlbnF1ZXVlVHVybhJTChJyZW1vdmVfcXVldWVk'
    'X3R1cm4YFSABKAsyIy5jb25kdWl0LnYyLlJlbW92ZVF1ZXVlZFR1cm5SZXF1ZXN0SABSEHJlbW'
    '92ZVF1ZXVlZFR1cm4SSgoPZmx1c2hfcXVldWVfbm93GBYgASgLMiAuY29uZHVpdC52Mi5GbHVz'
    'aFF1ZXVlTm93UmVxdWVzdEgAUg1mbHVzaFF1ZXVlTm93EkMKDHJlc3VtZV9xdWV1ZRgXIAEoCz'
    'IeLmNvbmR1aXQudjIuUmVzdW1lUXVldWVSZXF1ZXN0SABSC3Jlc3VtZVF1ZXVlEkwKD2RlY2lk'
    'ZV9hcHByb3ZhbBgYIAEoCzIhLmNvbmR1aXQudjIuRGVjaWRlQXBwcm92YWxSZXF1ZXN0SABSDm'
    'RlY2lkZUFwcHJvdmFsElYKE3ByZXBhcmVfZmlsZV9hY2Nlc3MYGSABKAsyJC5jb25kdWl0LnYy'
    'LlByZXBhcmVGaWxlQWNjZXNzUmVxdWVzdEgAUhFwcmVwYXJlRmlsZUFjY2VzcxJWChNnZXRfaW'
    '1hZ2VfdGh1bWJuYWlsGBogASgLMiQuY29uZHVpdC52Mi5HZXRJbWFnZVRodW1ibmFpbFJlcXVl'
    'c3RIAFIRZ2V0SW1hZ2VUaHVtYm5haWwSPQoKZmV0Y2hfYmxvYhgbIAEoCzIcLmNvbmR1aXQudj'
    'IuRmV0Y2hCbG9iUmVxdWVzdEgAUglmZXRjaEJsb2ISUAoRdXBsb2FkX2Jsb2JfY2h1bmsYHCAB'
    'KAsyIi5jb25kdWl0LnYyLlVwbG9hZEJsb2JDaHVua1JlcXVlc3RIAFIPdXBsb2FkQmxvYkNodW'
    '5rElYKE2dldF9jb250cm9sX2NhdGFsb2cYHSABKAsyJC5jb25kdWl0LnYyLkdldENvbnRyb2xD'
    'YXRhbG9nUmVxdWVzdEgAUhFnZXRDb250cm9sQ2F0YWxvZxJcChV1cGRhdGVfc2Vzc2lvbl9jb2'
    '5maWcYHiABKAsyJi5jb25kdWl0LnYyLlVwZGF0ZVNlc3Npb25Db25maWdSZXF1ZXN0SABSE3Vw'
    'ZGF0ZVNlc3Npb25Db25maWcSXAoVZXhlY3V0ZV9zbGFzaF9jb21tYW5kGB8gASgLMiYuY29uZH'
    'VpdC52Mi5FeGVjdXRlU2xhc2hDb21tYW5kUmVxdWVzdEgAUhNleGVjdXRlU2xhc2hDb21tYW5k'
    'ElMKEmdldF9zdWJhZ2VudF9ncmFwaBggIAEoCzIjLmNvbmR1aXQudjIuR2V0U3ViYWdlbnRHcm'
    'FwaFJlcXVlc3RIAFIQZ2V0U3ViYWdlbnRHcmFwaBJPChBsaXN0X2F1dG9tYXRpb25zGCEgASgL'
    'MiIuY29uZHVpdC52Mi5MaXN0QXV0b21hdGlvbnNSZXF1ZXN0SABSD2xpc3RBdXRvbWF0aW9ucx'
    'JVChJ0cmlnZ2VyX2F1dG9tYXRpb24YIiABKAsyJC5jb25kdWl0LnYyLlRyaWdnZXJBdXRvbWF0'
    'aW9uUmVxdWVzdEgAUhF0cmlnZ2VyQXV0b21hdGlvbhJKCg9nZXRfdXNhZ2Vfc3RhdHMYIyABKA'
    'syIC5jb25kdWl0LnYyLkdldFVzYWdlU3RhdHNSZXF1ZXN0SABSDWdldFVzYWdlU3RhdHMSTwoQ'
    'aW52b2tlX2V4dGVuc2lvbhgkIAEoCzIiLmNvbmR1aXQudjIuSW52b2tlRXh0ZW5zaW9uUmVxdW'
    'VzdEgAUg9pbnZva2VFeHRlbnNpb25CBgoEYm9keQ==');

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
      '6': '.conduit.v2.ProtocolError',
      '10': 'error'
    },
    {
      '1': 'list_sessions',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ListSessionsResponse',
      '9': 0,
      '10': 'listSessions'
    },
    {
      '1': 'create_session',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.CreateSessionResponse',
      '9': 0,
      '10': 'createSession'
    },
    {
      '1': 'update_session',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.UpdateSessionResponse',
      '9': 0,
      '10': 'updateSession'
    },
    {
      '1': 'delete_session',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.DeleteSessionResponse',
      '9': 0,
      '10': 'deleteSession'
    },
    {
      '1': 'attach_session',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.AttachSessionResponse',
      '9': 0,
      '10': 'attachSession'
    },
    {
      '1': 'detach_session',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.DetachSessionResponse',
      '9': 0,
      '10': 'detachSession'
    },
    {
      '1': 'fetch_history_page',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.FetchHistoryPageResponse',
      '9': 0,
      '10': 'fetchHistoryPage'
    },
    {
      '1': 'send_turn',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.SendTurnResponse',
      '9': 0,
      '10': 'sendTurn'
    },
    {
      '1': 'cancel_turn',
      '3': 18,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.CancelTurnResponse',
      '9': 0,
      '10': 'cancelTurn'
    },
    {
      '1': 'list_queued_turns',
      '3': 19,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ListQueuedTurnsResponse',
      '9': 0,
      '10': 'listQueuedTurns'
    },
    {
      '1': 'enqueue_turn',
      '3': 20,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.EnqueueTurnResponse',
      '9': 0,
      '10': 'enqueueTurn'
    },
    {
      '1': 'remove_queued_turn',
      '3': 21,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.RemoveQueuedTurnResponse',
      '9': 0,
      '10': 'removeQueuedTurn'
    },
    {
      '1': 'flush_queue_now',
      '3': 22,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.FlushQueueNowResponse',
      '9': 0,
      '10': 'flushQueueNow'
    },
    {
      '1': 'resume_queue',
      '3': 23,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ResumeQueueResponse',
      '9': 0,
      '10': 'resumeQueue'
    },
    {
      '1': 'decide_approval',
      '3': 24,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.DecideApprovalResponse',
      '9': 0,
      '10': 'decideApproval'
    },
    {
      '1': 'prepare_file_access',
      '3': 25,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.PrepareFileAccessResponse',
      '9': 0,
      '10': 'prepareFileAccess'
    },
    {
      '1': 'get_image_thumbnail',
      '3': 26,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.GetImageThumbnailResponse',
      '9': 0,
      '10': 'getImageThumbnail'
    },
    {
      '1': 'fetch_blob',
      '3': 27,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.FetchBlobResponse',
      '9': 0,
      '10': 'fetchBlob'
    },
    {
      '1': 'upload_blob_chunk',
      '3': 28,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.UploadBlobChunkResponse',
      '9': 0,
      '10': 'uploadBlobChunk'
    },
    {
      '1': 'get_control_catalog',
      '3': 29,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.GetControlCatalogResponse',
      '9': 0,
      '10': 'getControlCatalog'
    },
    {
      '1': 'update_session_config',
      '3': 30,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.UpdateSessionConfigResponse',
      '9': 0,
      '10': 'updateSessionConfig'
    },
    {
      '1': 'execute_slash_command',
      '3': 31,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ExecuteSlashCommandResponse',
      '9': 0,
      '10': 'executeSlashCommand'
    },
    {
      '1': 'get_subagent_graph',
      '3': 32,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.GetSubagentGraphResponse',
      '9': 0,
      '10': 'getSubagentGraph'
    },
    {
      '1': 'list_automations',
      '3': 33,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ListAutomationsResponse',
      '9': 0,
      '10': 'listAutomations'
    },
    {
      '1': 'trigger_automation',
      '3': 34,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.TriggerAutomationResponse',
      '9': 0,
      '10': 'triggerAutomation'
    },
    {
      '1': 'get_usage_stats',
      '3': 35,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.GetUsageStatsResponse',
      '9': 0,
      '10': 'getUsageStats'
    },
    {
      '1': 'invoke_extension',
      '3': 36,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.InvokeExtensionResponse',
      '9': 0,
      '10': 'invokeExtension'
    },
  ],
  '8': [
    {'1': 'body'},
  ],
};

/// Descriptor for `CommandResult`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List commandResultDescriptor = $convert.base64Decode(
    'Cg1Db21tYW5kUmVzdWx0EhUKBmNtZF9pZBgBIAEoCVIFY21kSWQSDgoCb2sYAiABKAhSAm9rEi'
    '8KBWVycm9yGAMgASgLMhkuY29uZHVpdC52Mi5Qcm90b2NvbEVycm9yUgVlcnJvchJHCg1saXN0'
    'X3Nlc3Npb25zGAogASgLMiAuY29uZHVpdC52Mi5MaXN0U2Vzc2lvbnNSZXNwb25zZUgAUgxsaX'
    'N0U2Vzc2lvbnMSSgoOY3JlYXRlX3Nlc3Npb24YCyABKAsyIS5jb25kdWl0LnYyLkNyZWF0ZVNl'
    'c3Npb25SZXNwb25zZUgAUg1jcmVhdGVTZXNzaW9uEkoKDnVwZGF0ZV9zZXNzaW9uGAwgASgLMi'
    'EuY29uZHVpdC52Mi5VcGRhdGVTZXNzaW9uUmVzcG9uc2VIAFINdXBkYXRlU2Vzc2lvbhJKCg5k'
    'ZWxldGVfc2Vzc2lvbhgNIAEoCzIhLmNvbmR1aXQudjIuRGVsZXRlU2Vzc2lvblJlc3BvbnNlSA'
    'BSDWRlbGV0ZVNlc3Npb24SSgoOYXR0YWNoX3Nlc3Npb24YDiABKAsyIS5jb25kdWl0LnYyLkF0'
    'dGFjaFNlc3Npb25SZXNwb25zZUgAUg1hdHRhY2hTZXNzaW9uEkoKDmRldGFjaF9zZXNzaW9uGA'
    '8gASgLMiEuY29uZHVpdC52Mi5EZXRhY2hTZXNzaW9uUmVzcG9uc2VIAFINZGV0YWNoU2Vzc2lv'
    'bhJUChJmZXRjaF9oaXN0b3J5X3BhZ2UYECABKAsyJC5jb25kdWl0LnYyLkZldGNoSGlzdG9yeV'
    'BhZ2VSZXNwb25zZUgAUhBmZXRjaEhpc3RvcnlQYWdlEjsKCXNlbmRfdHVybhgRIAEoCzIcLmNv'
    'bmR1aXQudjIuU2VuZFR1cm5SZXNwb25zZUgAUghzZW5kVHVybhJBCgtjYW5jZWxfdHVybhgSIA'
    'EoCzIeLmNvbmR1aXQudjIuQ2FuY2VsVHVyblJlc3BvbnNlSABSCmNhbmNlbFR1cm4SUQoRbGlz'
    'dF9xdWV1ZWRfdHVybnMYEyABKAsyIy5jb25kdWl0LnYyLkxpc3RRdWV1ZWRUdXJuc1Jlc3Bvbn'
    'NlSABSD2xpc3RRdWV1ZWRUdXJucxJECgxlbnF1ZXVlX3R1cm4YFCABKAsyHy5jb25kdWl0LnYy'
    'LkVucXVldWVUdXJuUmVzcG9uc2VIAFILZW5xdWV1ZVR1cm4SVAoScmVtb3ZlX3F1ZXVlZF90dX'
    'JuGBUgASgLMiQuY29uZHVpdC52Mi5SZW1vdmVRdWV1ZWRUdXJuUmVzcG9uc2VIAFIQcmVtb3Zl'
    'UXVldWVkVHVybhJLCg9mbHVzaF9xdWV1ZV9ub3cYFiABKAsyIS5jb25kdWl0LnYyLkZsdXNoUX'
    'VldWVOb3dSZXNwb25zZUgAUg1mbHVzaFF1ZXVlTm93EkQKDHJlc3VtZV9xdWV1ZRgXIAEoCzIf'
    'LmNvbmR1aXQudjIuUmVzdW1lUXVldWVSZXNwb25zZUgAUgtyZXN1bWVRdWV1ZRJNCg9kZWNpZG'
    'VfYXBwcm92YWwYGCABKAsyIi5jb25kdWl0LnYyLkRlY2lkZUFwcHJvdmFsUmVzcG9uc2VIAFIO'
    'ZGVjaWRlQXBwcm92YWwSVwoTcHJlcGFyZV9maWxlX2FjY2VzcxgZIAEoCzIlLmNvbmR1aXQudj'
    'IuUHJlcGFyZUZpbGVBY2Nlc3NSZXNwb25zZUgAUhFwcmVwYXJlRmlsZUFjY2VzcxJXChNnZXRf'
    'aW1hZ2VfdGh1bWJuYWlsGBogASgLMiUuY29uZHVpdC52Mi5HZXRJbWFnZVRodW1ibmFpbFJlc3'
    'BvbnNlSABSEWdldEltYWdlVGh1bWJuYWlsEj4KCmZldGNoX2Jsb2IYGyABKAsyHS5jb25kdWl0'
    'LnYyLkZldGNoQmxvYlJlc3BvbnNlSABSCWZldGNoQmxvYhJRChF1cGxvYWRfYmxvYl9jaHVuax'
    'gcIAEoCzIjLmNvbmR1aXQudjIuVXBsb2FkQmxvYkNodW5rUmVzcG9uc2VIAFIPdXBsb2FkQmxv'
    'YkNodW5rElcKE2dldF9jb250cm9sX2NhdGFsb2cYHSABKAsyJS5jb25kdWl0LnYyLkdldENvbn'
    'Ryb2xDYXRhbG9nUmVzcG9uc2VIAFIRZ2V0Q29udHJvbENhdGFsb2cSXQoVdXBkYXRlX3Nlc3Np'
    'b25fY29uZmlnGB4gASgLMicuY29uZHVpdC52Mi5VcGRhdGVTZXNzaW9uQ29uZmlnUmVzcG9uc2'
    'VIAFITdXBkYXRlU2Vzc2lvbkNvbmZpZxJdChVleGVjdXRlX3NsYXNoX2NvbW1hbmQYHyABKAsy'
    'Jy5jb25kdWl0LnYyLkV4ZWN1dGVTbGFzaENvbW1hbmRSZXNwb25zZUgAUhNleGVjdXRlU2xhc2'
    'hDb21tYW5kElQKEmdldF9zdWJhZ2VudF9ncmFwaBggIAEoCzIkLmNvbmR1aXQudjIuR2V0U3Vi'
    'YWdlbnRHcmFwaFJlc3BvbnNlSABSEGdldFN1YmFnZW50R3JhcGgSUAoQbGlzdF9hdXRvbWF0aW'
    '9ucxghIAEoCzIjLmNvbmR1aXQudjIuTGlzdEF1dG9tYXRpb25zUmVzcG9uc2VIAFIPbGlzdEF1'
    'dG9tYXRpb25zElYKEnRyaWdnZXJfYXV0b21hdGlvbhgiIAEoCzIlLmNvbmR1aXQudjIuVHJpZ2'
    'dlckF1dG9tYXRpb25SZXNwb25zZUgAUhF0cmlnZ2VyQXV0b21hdGlvbhJLCg9nZXRfdXNhZ2Vf'
    'c3RhdHMYIyABKAsyIS5jb25kdWl0LnYyLkdldFVzYWdlU3RhdHNSZXNwb25zZUgAUg1nZXRVc2'
    'FnZVN0YXRzElAKEGludm9rZV9leHRlbnNpb24YJCABKAsyIy5jb25kdWl0LnYyLkludm9rZUV4'
    'dGVuc2lvblJlc3BvbnNlSABSD2ludm9rZUV4dGVuc2lvbkIGCgRib2R5');
