// This is a generated file - do not edit.
//
// Generated from conduit/v3/command.proto.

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

@$core.Deprecated('Use submitInputModeDescriptor instead')
const SubmitInputMode$json = {
  '1': 'SubmitInputMode',
  '2': [
    {'1': 'SUBMIT_INPUT_MODE_UNSPECIFIED', '2': 0},
    {'1': 'SUBMIT_INPUT_MODE_AUTO', '2': 1},
    {'1': 'SUBMIT_INPUT_MODE_ENQUEUE', '2': 2},
    {'1': 'SUBMIT_INPUT_MODE_STEER', '2': 3},
    {'1': 'SUBMIT_INPUT_MODE_INTERRUPT_AND_SEND', '2': 4},
    {'1': 'SUBMIT_INPUT_MODE_DISPATCH_NOW', '2': 5},
  ],
};

/// Descriptor for `SubmitInputMode`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List submitInputModeDescriptor = $convert.base64Decode(
    'Cg9TdWJtaXRJbnB1dE1vZGUSIQodU1VCTUlUX0lOUFVUX01PREVfVU5TUEVDSUZJRUQQABIaCh'
    'ZTVUJNSVRfSU5QVVRfTU9ERV9BVVRPEAESHQoZU1VCTUlUX0lOUFVUX01PREVfRU5RVUVVRRAC'
    'EhsKF1NVQk1JVF9JTlBVVF9NT0RFX1NURUVSEAMSKAokU1VCTUlUX0lOUFVUX01PREVfSU5URV'
    'JSVVBUX0FORF9TRU5EEAQSIgoeU1VCTUlUX0lOUFVUX01PREVfRElTUEFUQ0hfTk9XEAU=');

@$core.Deprecated('Use submitDispositionDescriptor instead')
const SubmitDisposition$json = {
  '1': 'SubmitDisposition',
  '2': [
    {'1': 'SUBMIT_DISPOSITION_UNSPECIFIED', '2': 0},
    {'1': 'SUBMIT_DISPOSITION_DISPATCHING', '2': 1},
    {'1': 'SUBMIT_DISPOSITION_QUEUED', '2': 2},
    {'1': 'SUBMIT_DISPOSITION_STEERED', '2': 3},
    {'1': 'SUBMIT_DISPOSITION_REJECTED', '2': 4},
    {'1': 'SUBMIT_DISPOSITION_INPUT_ANSWERED', '2': 5},
  ],
};

/// Descriptor for `SubmitDisposition`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List submitDispositionDescriptor = $convert.base64Decode(
    'ChFTdWJtaXREaXNwb3NpdGlvbhIiCh5TVUJNSVRfRElTUE9TSVRJT05fVU5TUEVDSUZJRUQQAB'
    'IiCh5TVUJNSVRfRElTUE9TSVRJT05fRElTUEFUQ0hJTkcQARIdChlTVUJNSVRfRElTUE9TSVRJ'
    'T05fUVVFVUVEEAISHgoaU1VCTUlUX0RJU1BPU0lUSU9OX1NURUVSRUQQAxIfChtTVUJNSVRfRE'
    'lTUE9TSVRJT05fUkVKRUNURUQQBBIlCiFTVUJNSVRfRElTUE9TSVRJT05fSU5QVVRfQU5TV0VS'
    'RUQQBQ==');

@$core.Deprecated('Use dispatchConfirmActionDescriptor instead')
const DispatchConfirmAction$json = {
  '1': 'DispatchConfirmAction',
  '2': [
    {'1': 'DISPATCH_CONFIRM_ACTION_UNSPECIFIED', '2': 0},
    {'1': 'DISPATCH_CONFIRM_ACTION_RESEND', '2': 1},
    {'1': 'DISPATCH_CONFIRM_ACTION_DISCARD', '2': 2},
  ],
};

/// Descriptor for `DispatchConfirmAction`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List dispatchConfirmActionDescriptor = $convert.base64Decode(
    'ChVEaXNwYXRjaENvbmZpcm1BY3Rpb24SJwojRElTUEFUQ0hfQ09ORklSTV9BQ1RJT05fVU5TUE'
    'VDSUZJRUQQABIiCh5ESVNQQVRDSF9DT05GSVJNX0FDVElPTl9SRVNFTkQQARIjCh9ESVNQQVRD'
    'SF9DT05GSVJNX0FDVElPTl9ESVNDQVJEEAI=');

@$core.Deprecated('Use newSessionTargetDescriptor instead')
const NewSessionTarget$json = {
  '1': 'NewSessionTarget',
  '2': [
    {'1': 'agent_id', '3': 1, '4': 1, '5': 9, '10': 'agentId'},
    {'1': 'workspace_id', '3': 2, '4': 1, '5': 9, '10': 'workspaceId'},
    {'1': 'workspace_root', '3': 3, '4': 1, '5': 9, '10': 'workspaceRoot'},
    {'1': 'account_id', '3': 4, '4': 1, '5': 9, '10': 'accountId'},
    {'1': 'title', '3': 5, '4': 1, '5': 9, '10': 'title'},
    {
      '1': 'initial_config',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionConfig',
      '10': 'initialConfig'
    },
  ],
};

/// Descriptor for `NewSessionTarget`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List newSessionTargetDescriptor = $convert.base64Decode(
    'ChBOZXdTZXNzaW9uVGFyZ2V0EhkKCGFnZW50X2lkGAEgASgJUgdhZ2VudElkEiEKDHdvcmtzcG'
    'FjZV9pZBgCIAEoCVILd29ya3NwYWNlSWQSJQoOd29ya3NwYWNlX3Jvb3QYAyABKAlSDXdvcmtz'
    'cGFjZVJvb3QSHQoKYWNjb3VudF9pZBgEIAEoCVIJYWNjb3VudElkEhQKBXRpdGxlGAUgASgJUg'
    'V0aXRsZRJACg5pbml0aWFsX2NvbmZpZxgGIAEoCzIZLmNvbmR1aXQudjMuU2Vzc2lvbkNvbmZp'
    'Z1INaW5pdGlhbENvbmZpZw==');

@$core.Deprecated('Use submitInputRequestDescriptor instead')
const SubmitInputRequest$json = {
  '1': 'SubmitInputRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '9': 0, '10': 'sessionId'},
    {
      '1': 'new_session',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.NewSessionTarget',
      '9': 0,
      '10': 'newSession'
    },
    {'1': 'text', '3': 3, '4': 1, '5': 9, '10': 'text'},
    {'1': 'blob_ids', '3': 4, '4': 3, '5': 9, '10': 'blobIds'},
    {
      '1': 'mode',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.SubmitInputMode',
      '10': 'mode'
    },
    {'1': 'base_draft_rev', '3': 6, '4': 1, '5': 4, '10': 'baseDraftRev'},
    {'1': 'clear_draft', '3': 7, '4': 1, '5': 8, '10': 'clearDraft'},
  ],
  '8': [
    {'1': 'target'},
  ],
};

/// Descriptor for `SubmitInputRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List submitInputRequestDescriptor = $convert.base64Decode(
    'ChJTdWJtaXRJbnB1dFJlcXVlc3QSHwoKc2Vzc2lvbl9pZBgBIAEoCUgAUglzZXNzaW9uSWQSPw'
    'oLbmV3X3Nlc3Npb24YAiABKAsyHC5jb25kdWl0LnYzLk5ld1Nlc3Npb25UYXJnZXRIAFIKbmV3'
    'U2Vzc2lvbhISCgR0ZXh0GAMgASgJUgR0ZXh0EhkKCGJsb2JfaWRzGAQgAygJUgdibG9iSWRzEi'
    '8KBG1vZGUYBSABKA4yGy5jb25kdWl0LnYzLlN1Ym1pdElucHV0TW9kZVIEbW9kZRIkCg5iYXNl'
    'X2RyYWZ0X3JldhgGIAEoBFIMYmFzZURyYWZ0UmV2Eh8KC2NsZWFyX2RyYWZ0GAcgASgIUgpjbG'
    'VhckRyYWZ0QggKBnRhcmdldA==');

@$core.Deprecated('Use submitInputResponseDescriptor instead')
const SubmitInputResponse$json = {
  '1': 'SubmitInputResponse',
  '2': [
    {
      '1': 'disposition',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.SubmitDisposition',
      '10': 'disposition'
    },
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'turn_id', '3': 3, '4': 1, '5': 9, '10': 'turnId'},
    {'1': 'queue_item_id', '3': 4, '4': 1, '5': 9, '10': 'queueItemId'},
    {'1': 'queue_position', '3': 5, '4': 1, '5': 5, '10': 'queuePosition'},
    {'1': 'applied_rev', '3': 6, '4': 1, '5': 4, '10': 'appliedRev'},
    {
      '1': 'queue',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.QueueState',
      '10': 'queue'
    },
    {
      '1': 'draft',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionDraft',
      '10': 'draft'
    },
    {'1': 'downgraded', '3': 9, '4': 1, '5': 8, '10': 'downgraded'},
  ],
};

/// Descriptor for `SubmitInputResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List submitInputResponseDescriptor = $convert.base64Decode(
    'ChNTdWJtaXRJbnB1dFJlc3BvbnNlEj8KC2Rpc3Bvc2l0aW9uGAEgASgOMh0uY29uZHVpdC52My'
    '5TdWJtaXREaXNwb3NpdGlvblILZGlzcG9zaXRpb24SHQoKc2Vzc2lvbl9pZBgCIAEoCVIJc2Vz'
    'c2lvbklkEhcKB3R1cm5faWQYAyABKAlSBnR1cm5JZBIiCg1xdWV1ZV9pdGVtX2lkGAQgASgJUg'
    'txdWV1ZUl0ZW1JZBIlCg5xdWV1ZV9wb3NpdGlvbhgFIAEoBVINcXVldWVQb3NpdGlvbhIfCgth'
    'cHBsaWVkX3JldhgGIAEoBFIKYXBwbGllZFJldhIsCgVxdWV1ZRgHIAEoCzIWLmNvbmR1aXQudj'
    'MuUXVldWVTdGF0ZVIFcXVldWUSLgoFZHJhZnQYCCABKAsyGC5jb25kdWl0LnYzLlNlc3Npb25E'
    'cmFmdFIFZHJhZnQSHgoKZG93bmdyYWRlZBgJIAEoCFIKZG93bmdyYWRlZA==');

@$core.Deprecated('Use putDraftRequestDescriptor instead')
const PutDraftRequest$json = {
  '1': 'PutDraftRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'base_rev', '3': 2, '4': 1, '5': 4, '10': 'baseRev'},
    {'1': 'text', '3': 3, '4': 1, '5': 9, '10': 'text'},
    {
      '1': 'attachment_blob_ids',
      '3': 4,
      '4': 3,
      '5': 9,
      '10': 'attachmentBlobIds'
    },
  ],
};

/// Descriptor for `PutDraftRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List putDraftRequestDescriptor = $convert.base64Decode(
    'Cg9QdXREcmFmdFJlcXVlc3QSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklkEhkKCGJhc2'
    'VfcmV2GAIgASgEUgdiYXNlUmV2EhIKBHRleHQYAyABKAlSBHRleHQSLgoTYXR0YWNobWVudF9i'
    'bG9iX2lkcxgEIAMoCVIRYXR0YWNobWVudEJsb2JJZHM=');

@$core.Deprecated('Use putDraftResponseDescriptor instead')
const PutDraftResponse$json = {
  '1': 'PutDraftResponse',
  '2': [
    {
      '1': 'draft',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionDraft',
      '10': 'draft'
    },
    {'1': 'merged', '3': 2, '4': 1, '5': 8, '10': 'merged'},
  ],
};

/// Descriptor for `PutDraftResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List putDraftResponseDescriptor = $convert.base64Decode(
    'ChBQdXREcmFmdFJlc3BvbnNlEi4KBWRyYWZ0GAEgASgLMhguY29uZHVpdC52My5TZXNzaW9uRH'
    'JhZnRSBWRyYWZ0EhYKBm1lcmdlZBgCIAEoCFIGbWVyZ2Vk');

@$core.Deprecated('Use editQueueItemRequestDescriptor instead')
const EditQueueItemRequest$json = {
  '1': 'EditQueueItemRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'item_id', '3': 2, '4': 1, '5': 9, '10': 'itemId'},
    {
      '1': 'expected_queue_version',
      '3': 3,
      '4': 1,
      '5': 4,
      '10': 'expectedQueueVersion'
    },
    {'1': 'text', '3': 4, '4': 1, '5': 9, '10': 'text'},
    {
      '1': 'attachment_blob_ids',
      '3': 5,
      '4': 3,
      '5': 9,
      '10': 'attachmentBlobIds'
    },
    {
      '1': 'config_mode',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.QueueConfigMode',
      '10': 'configMode'
    },
    {
      '1': 'config_snapshot',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionConfig',
      '10': 'configSnapshot'
    },
    {'1': 'pinned_account_id', '3': 8, '4': 1, '5': 9, '10': 'pinnedAccountId'},
  ],
};

/// Descriptor for `EditQueueItemRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List editQueueItemRequestDescriptor = $convert.base64Decode(
    'ChRFZGl0UXVldWVJdGVtUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQSFw'
    'oHaXRlbV9pZBgCIAEoCVIGaXRlbUlkEjQKFmV4cGVjdGVkX3F1ZXVlX3ZlcnNpb24YAyABKARS'
    'FGV4cGVjdGVkUXVldWVWZXJzaW9uEhIKBHRleHQYBCABKAlSBHRleHQSLgoTYXR0YWNobWVudF'
    '9ibG9iX2lkcxgFIAMoCVIRYXR0YWNobWVudEJsb2JJZHMSPAoLY29uZmlnX21vZGUYBiABKA4y'
    'Gy5jb25kdWl0LnYzLlF1ZXVlQ29uZmlnTW9kZVIKY29uZmlnTW9kZRJCCg9jb25maWdfc25hcH'
    'Nob3QYByABKAsyGS5jb25kdWl0LnYzLlNlc3Npb25Db25maWdSDmNvbmZpZ1NuYXBzaG90EioK'
    'EXBpbm5lZF9hY2NvdW50X2lkGAggASgJUg9waW5uZWRBY2NvdW50SWQ=');

@$core.Deprecated('Use editQueueItemResponseDescriptor instead')
const EditQueueItemResponse$json = {
  '1': 'EditQueueItemResponse',
  '2': [
    {
      '1': 'queue',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.QueueState',
      '10': 'queue'
    },
    {'1': 'applied_rev', '3': 2, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `EditQueueItemResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List editQueueItemResponseDescriptor = $convert.base64Decode(
    'ChVFZGl0UXVldWVJdGVtUmVzcG9uc2USLAoFcXVldWUYASABKAsyFi5jb25kdWl0LnYzLlF1ZX'
    'VlU3RhdGVSBXF1ZXVlEh8KC2FwcGxpZWRfcmV2GAIgASgEUgphcHBsaWVkUmV2');

@$core.Deprecated('Use moveQueueItemRequestDescriptor instead')
const MoveQueueItemRequest$json = {
  '1': 'MoveQueueItemRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'item_id', '3': 2, '4': 1, '5': 9, '10': 'itemId'},
    {'1': 'target_index', '3': 3, '4': 1, '5': 5, '10': 'targetIndex'},
    {
      '1': 'expected_queue_version',
      '3': 4,
      '4': 1,
      '5': 4,
      '10': 'expectedQueueVersion'
    },
  ],
};

/// Descriptor for `MoveQueueItemRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List moveQueueItemRequestDescriptor = $convert.base64Decode(
    'ChRNb3ZlUXVldWVJdGVtUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQSFw'
    'oHaXRlbV9pZBgCIAEoCVIGaXRlbUlkEiEKDHRhcmdldF9pbmRleBgDIAEoBVILdGFyZ2V0SW5k'
    'ZXgSNAoWZXhwZWN0ZWRfcXVldWVfdmVyc2lvbhgEIAEoBFIUZXhwZWN0ZWRRdWV1ZVZlcnNpb2'
    '4=');

@$core.Deprecated('Use moveQueueItemResponseDescriptor instead')
const MoveQueueItemResponse$json = {
  '1': 'MoveQueueItemResponse',
  '2': [
    {
      '1': 'queue',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.QueueState',
      '10': 'queue'
    },
    {'1': 'applied_rev', '3': 2, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `MoveQueueItemResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List moveQueueItemResponseDescriptor = $convert.base64Decode(
    'ChVNb3ZlUXVldWVJdGVtUmVzcG9uc2USLAoFcXVldWUYASABKAsyFi5jb25kdWl0LnYzLlF1ZX'
    'VlU3RhdGVSBXF1ZXVlEh8KC2FwcGxpZWRfcmV2GAIgASgEUgphcHBsaWVkUmV2');

@$core.Deprecated('Use removeQueueItemRequestDescriptor instead')
const RemoveQueueItemRequest$json = {
  '1': 'RemoveQueueItemRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'item_id', '3': 2, '4': 1, '5': 9, '10': 'itemId'},
    {
      '1': 'expected_queue_version',
      '3': 3,
      '4': 1,
      '5': 4,
      '10': 'expectedQueueVersion'
    },
  ],
};

/// Descriptor for `RemoveQueueItemRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List removeQueueItemRequestDescriptor = $convert.base64Decode(
    'ChZSZW1vdmVRdWV1ZUl0ZW1SZXF1ZXN0Eh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZB'
    'IXCgdpdGVtX2lkGAIgASgJUgZpdGVtSWQSNAoWZXhwZWN0ZWRfcXVldWVfdmVyc2lvbhgDIAEo'
    'BFIUZXhwZWN0ZWRRdWV1ZVZlcnNpb24=');

@$core.Deprecated('Use removeQueueItemResponseDescriptor instead')
const RemoveQueueItemResponse$json = {
  '1': 'RemoveQueueItemResponse',
  '2': [
    {
      '1': 'queue',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.QueueState',
      '10': 'queue'
    },
    {'1': 'applied_rev', '3': 2, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `RemoveQueueItemResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List removeQueueItemResponseDescriptor =
    $convert.base64Decode(
        'ChdSZW1vdmVRdWV1ZUl0ZW1SZXNwb25zZRIsCgVxdWV1ZRgBIAEoCzIWLmNvbmR1aXQudjMuUX'
        'VldWVTdGF0ZVIFcXVldWUSHwoLYXBwbGllZF9yZXYYAiABKARSCmFwcGxpZWRSZXY=');

@$core.Deprecated('Use pullQueueItemToDraftRequestDescriptor instead')
const PullQueueItemToDraftRequest$json = {
  '1': 'PullQueueItemToDraftRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'item_id', '3': 2, '4': 1, '5': 9, '10': 'itemId'},
    {'1': 'base_draft_rev', '3': 3, '4': 1, '5': 4, '10': 'baseDraftRev'},
  ],
};

/// Descriptor for `PullQueueItemToDraftRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List pullQueueItemToDraftRequestDescriptor =
    $convert.base64Decode(
        'ChtQdWxsUXVldWVJdGVtVG9EcmFmdFJlcXVlc3QSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2'
        'lvbklkEhcKB2l0ZW1faWQYAiABKAlSBml0ZW1JZBIkCg5iYXNlX2RyYWZ0X3JldhgDIAEoBFIM'
        'YmFzZURyYWZ0UmV2');

@$core.Deprecated('Use pullQueueItemToDraftResponseDescriptor instead')
const PullQueueItemToDraftResponse$json = {
  '1': 'PullQueueItemToDraftResponse',
  '2': [
    {
      '1': 'queue',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.QueueState',
      '10': 'queue'
    },
    {
      '1': 'draft',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionDraft',
      '10': 'draft'
    },
    {'1': 'applied_rev', '3': 3, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `PullQueueItemToDraftResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List pullQueueItemToDraftResponseDescriptor =
    $convert.base64Decode(
        'ChxQdWxsUXVldWVJdGVtVG9EcmFmdFJlc3BvbnNlEiwKBXF1ZXVlGAEgASgLMhYuY29uZHVpdC'
        '52My5RdWV1ZVN0YXRlUgVxdWV1ZRIuCgVkcmFmdBgCIAEoCzIYLmNvbmR1aXQudjMuU2Vzc2lv'
        'bkRyYWZ0UgVkcmFmdBIfCgthcHBsaWVkX3JldhgDIAEoBFIKYXBwbGllZFJldg==');

@$core.Deprecated('Use flushQueueItemRequestDescriptor instead')
const FlushQueueItemRequest$json = {
  '1': 'FlushQueueItemRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'item_id', '3': 2, '4': 1, '5': 9, '10': 'itemId'},
    {
      '1': 'mode',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.SubmitInputMode',
      '10': 'mode'
    },
  ],
};

/// Descriptor for `FlushQueueItemRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List flushQueueItemRequestDescriptor = $convert.base64Decode(
    'ChVGbHVzaFF1ZXVlSXRlbVJlcXVlc3QSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklkEh'
    'cKB2l0ZW1faWQYAiABKAlSBml0ZW1JZBIvCgRtb2RlGAMgASgOMhsuY29uZHVpdC52My5TdWJt'
    'aXRJbnB1dE1vZGVSBG1vZGU=');

@$core.Deprecated('Use flushQueueItemResponseDescriptor instead')
const FlushQueueItemResponse$json = {
  '1': 'FlushQueueItemResponse',
  '2': [
    {'1': 'turn_id', '3': 1, '4': 1, '5': 9, '10': 'turnId'},
    {
      '1': 'queue',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.QueueState',
      '10': 'queue'
    },
    {'1': 'applied_rev', '3': 3, '4': 1, '5': 4, '10': 'appliedRev'},
    {
      '1': 'disposition',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.SubmitDisposition',
      '10': 'disposition'
    },
  ],
};

/// Descriptor for `FlushQueueItemResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List flushQueueItemResponseDescriptor = $convert.base64Decode(
    'ChZGbHVzaFF1ZXVlSXRlbVJlc3BvbnNlEhcKB3R1cm5faWQYASABKAlSBnR1cm5JZBIsCgVxdW'
    'V1ZRgCIAEoCzIWLmNvbmR1aXQudjMuUXVldWVTdGF0ZVIFcXVldWUSHwoLYXBwbGllZF9yZXYY'
    'AyABKARSCmFwcGxpZWRSZXYSPwoLZGlzcG9zaXRpb24YBCABKA4yHS5jb25kdWl0LnYzLlN1Ym'
    '1pdERpc3Bvc2l0aW9uUgtkaXNwb3NpdGlvbg==');

@$core.Deprecated('Use setQueuePausedRequestDescriptor instead')
const SetQueuePausedRequest$json = {
  '1': 'SetQueuePausedRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'paused', '3': 2, '4': 1, '5': 8, '10': 'paused'},
    {'1': 'reason', '3': 3, '4': 1, '5': 9, '10': 'reason'},
  ],
};

/// Descriptor for `SetQueuePausedRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setQueuePausedRequestDescriptor = $convert.base64Decode(
    'ChVTZXRRdWV1ZVBhdXNlZFJlcXVlc3QSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklkEh'
    'YKBnBhdXNlZBgCIAEoCFIGcGF1c2VkEhYKBnJlYXNvbhgDIAEoCVIGcmVhc29u');

@$core.Deprecated('Use setQueuePausedResponseDescriptor instead')
const SetQueuePausedResponse$json = {
  '1': 'SetQueuePausedResponse',
  '2': [
    {
      '1': 'queue',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.QueueState',
      '10': 'queue'
    },
    {'1': 'applied_rev', '3': 2, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `SetQueuePausedResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setQueuePausedResponseDescriptor =
    $convert.base64Decode(
        'ChZTZXRRdWV1ZVBhdXNlZFJlc3BvbnNlEiwKBXF1ZXVlGAEgASgLMhYuY29uZHVpdC52My5RdW'
        'V1ZVN0YXRlUgVxdWV1ZRIfCgthcHBsaWVkX3JldhgCIAEoBFIKYXBwbGllZFJldg==');

@$core.Deprecated('Use resolveDispatchConfirmationRequestDescriptor instead')
const ResolveDispatchConfirmationRequest$json = {
  '1': 'ResolveDispatchConfirmationRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'item_id', '3': 2, '4': 1, '5': 9, '10': 'itemId'},
    {
      '1': 'action',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.DispatchConfirmAction',
      '10': 'action'
    },
  ],
};

/// Descriptor for `ResolveDispatchConfirmationRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List resolveDispatchConfirmationRequestDescriptor =
    $convert.base64Decode(
        'CiJSZXNvbHZlRGlzcGF0Y2hDb25maXJtYXRpb25SZXF1ZXN0Eh0KCnNlc3Npb25faWQYASABKA'
        'lSCXNlc3Npb25JZBIXCgdpdGVtX2lkGAIgASgJUgZpdGVtSWQSOQoGYWN0aW9uGAMgASgOMiEu'
        'Y29uZHVpdC52My5EaXNwYXRjaENvbmZpcm1BY3Rpb25SBmFjdGlvbg==');

@$core.Deprecated('Use resolveDispatchConfirmationResponseDescriptor instead')
const ResolveDispatchConfirmationResponse$json = {
  '1': 'ResolveDispatchConfirmationResponse',
  '2': [
    {
      '1': 'queue',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.QueueState',
      '10': 'queue'
    },
    {'1': 'applied_rev', '3': 2, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `ResolveDispatchConfirmationResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List resolveDispatchConfirmationResponseDescriptor =
    $convert.base64Decode(
        'CiNSZXNvbHZlRGlzcGF0Y2hDb25maXJtYXRpb25SZXNwb25zZRIsCgVxdWV1ZRgBIAEoCzIWLm'
        'NvbmR1aXQudjMuUXVldWVTdGF0ZVIFcXVldWUSHwoLYXBwbGllZF9yZXYYAiABKARSCmFwcGxp'
        'ZWRSZXY=');

@$core.Deprecated('Use getDirectorySnapshotRequestDescriptor instead')
const GetDirectorySnapshotRequest$json = {
  '1': 'GetDirectorySnapshotRequest',
  '2': [
    {'1': 'include_archived', '3': 1, '4': 1, '5': 8, '10': 'includeArchived'},
  ],
};

/// Descriptor for `GetDirectorySnapshotRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getDirectorySnapshotRequestDescriptor =
    $convert.base64Decode(
        'ChtHZXREaXJlY3RvcnlTbmFwc2hvdFJlcXVlc3QSKQoQaW5jbHVkZV9hcmNoaXZlZBgBIAEoCF'
        'IPaW5jbHVkZUFyY2hpdmVk');

@$core.Deprecated('Use getDirectorySnapshotResponseDescriptor instead')
const GetDirectorySnapshotResponse$json = {
  '1': 'GetDirectorySnapshotResponse',
  '2': [
    {
      '1': 'snapshot',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.DirectorySnapshot',
      '10': 'snapshot'
    },
  ],
};

/// Descriptor for `GetDirectorySnapshotResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getDirectorySnapshotResponseDescriptor =
    $convert.base64Decode(
        'ChxHZXREaXJlY3RvcnlTbmFwc2hvdFJlc3BvbnNlEjkKCHNuYXBzaG90GAEgASgLMh0uY29uZH'
        'VpdC52My5EaXJlY3RvcnlTbmFwc2hvdFIIc25hcHNob3Q=');

@$core.Deprecated('Use listWorkspacesRequestDescriptor instead')
const ListWorkspacesRequest$json = {
  '1': 'ListWorkspacesRequest',
  '2': [
    {'1': 'include_hidden', '3': 1, '4': 1, '5': 8, '10': 'includeHidden'},
  ],
};

/// Descriptor for `ListWorkspacesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listWorkspacesRequestDescriptor = $convert.base64Decode(
    'ChVMaXN0V29ya3NwYWNlc1JlcXVlc3QSJQoOaW5jbHVkZV9oaWRkZW4YASABKAhSDWluY2x1ZG'
    'VIaWRkZW4=');

@$core.Deprecated('Use listWorkspacesResponseDescriptor instead')
const ListWorkspacesResponse$json = {
  '1': 'ListWorkspacesResponse',
  '2': [
    {
      '1': 'workspaces',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.WorkspaceRow',
      '10': 'workspaces'
    },
  ],
};

/// Descriptor for `ListWorkspacesResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listWorkspacesResponseDescriptor =
    $convert.base64Decode(
        'ChZMaXN0V29ya3NwYWNlc1Jlc3BvbnNlEjgKCndvcmtzcGFjZXMYASADKAsyGC5jb25kdWl0Ln'
        'YzLldvcmtzcGFjZVJvd1IKd29ya3NwYWNlcw==');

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
      '1': 'detail',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionDetail',
      '10': 'detail'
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
    'ChVBdHRhY2hTZXNzaW9uUmVzcG9uc2USMQoGZGV0YWlsGAEgASgLMhkuY29uZHVpdC52My5TZX'
    'NzaW9uRGV0YWlsUgZkZXRhaWwSGQoIaGVhZF9zZXEYAiABKARSB2hlYWRTZXESLAoSd2lsbF9z'
    'ZW5kX3NuYXBzaG90GAMgASgIUhB3aWxsU2VuZFNuYXBzaG90EiYKD3JlcGxheV9mcm9tX3NlcR'
    'gEIAEoBFINcmVwbGF5RnJvbVNlcRIiCg1yZXBsYXlfdG9fc2VxGAUgASgEUgtyZXBsYXlUb1Nl'
    'cQ==');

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
      '6': '.conduit.v3.Item',
      '10': 'items'
    },
    {'1': 'has_more', '3': 2, '4': 1, '5': 8, '10': 'hasMore'},
    {'1': 'next_cursor', '3': 3, '4': 1, '5': 9, '10': 'nextCursor'},
  ],
};

/// Descriptor for `FetchHistoryPageResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List fetchHistoryPageResponseDescriptor = $convert.base64Decode(
    'ChhGZXRjaEhpc3RvcnlQYWdlUmVzcG9uc2USJgoFaXRlbXMYASADKAsyEC5jb25kdWl0LnYzLk'
    'l0ZW1SBWl0ZW1zEhkKCGhhc19tb3JlGAIgASgIUgdoYXNNb3JlEh8KC25leHRfY3Vyc29yGAMg'
    'ASgJUgpuZXh0Q3Vyc29y');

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
      '6': '.conduit.v3.ApprovalDecision',
      '10': 'decision'
    },
  ],
};

/// Descriptor for `DecideApprovalRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List decideApprovalRequestDescriptor = $convert.base64Decode(
    'ChVEZWNpZGVBcHByb3ZhbFJlcXVlc3QSOAoIZGVjaXNpb24YASABKAsyHC5jb25kdWl0LnYzLk'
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
      '6': '.conduit.v3.Approval',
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
    {'1': 'applied_rev', '3': 4, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `DecideApprovalResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List decideApprovalResponseDescriptor = $convert.base64Decode(
    'ChZEZWNpZGVBcHByb3ZhbFJlc3BvbnNlEjAKCGFwcHJvdmFsGAEgASgLMhQuY29uZHVpdC52My'
    '5BcHByb3ZhbFIIYXBwcm92YWwSKwoRaWRlbXBvdGVudF9yZXBsYXkYAiABKAhSEGlkZW1wb3Rl'
    'bnRSZXBsYXkSGgoIY29uZmxpY3QYAyABKAhSCGNvbmZsaWN0Eh8KC2FwcGxpZWRfcmV2GAQgAS'
    'gEUgphcHBsaWVkUmV2');

@$core.Deprecated('Use ackAttentionRequestDescriptor instead')
const AckAttentionRequest$json = {
  '1': 'AckAttentionRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'flags_mask', '3': 2, '4': 1, '5': 13, '10': 'flagsMask'},
  ],
};

/// Descriptor for `AckAttentionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List ackAttentionRequestDescriptor = $convert.base64Decode(
    'ChNBY2tBdHRlbnRpb25SZXF1ZXN0Eh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZBIdCg'
    'pmbGFnc19tYXNrGAIgASgNUglmbGFnc01hc2s=');

@$core.Deprecated('Use ackAttentionResponseDescriptor instead')
const AckAttentionResponse$json = {
  '1': 'AckAttentionResponse',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'remaining_flags', '3': 2, '4': 1, '5': 13, '10': 'remainingFlags'},
    {'1': 'applied_rev', '3': 3, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `AckAttentionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List ackAttentionResponseDescriptor = $convert.base64Decode(
    'ChRBY2tBdHRlbnRpb25SZXNwb25zZRIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQSJw'
    'oPcmVtYWluaW5nX2ZsYWdzGAIgASgNUg5yZW1haW5pbmdGbGFncxIfCgthcHBsaWVkX3JldhgD'
    'IAEoBFIKYXBwbGllZFJldg==');

@$core.Deprecated('Use ackNotificationRequestDescriptor instead')
const AckNotificationRequest$json = {
  '1': 'AckNotificationRequest',
  '2': [
    {'1': 'notif_id', '3': 1, '4': 1, '5': 9, '10': 'notifId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {
      '1': 'ack_all_for_session',
      '3': 3,
      '4': 1,
      '5': 8,
      '10': 'ackAllForSession'
    },
  ],
};

/// Descriptor for `AckNotificationRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List ackNotificationRequestDescriptor = $convert.base64Decode(
    'ChZBY2tOb3RpZmljYXRpb25SZXF1ZXN0EhkKCG5vdGlmX2lkGAEgASgJUgdub3RpZklkEh0KCn'
    'Nlc3Npb25faWQYAiABKAlSCXNlc3Npb25JZBItChNhY2tfYWxsX2Zvcl9zZXNzaW9uGAMgASgI'
    'UhBhY2tBbGxGb3JTZXNzaW9u');

@$core.Deprecated('Use ackNotificationResponseDescriptor instead')
const AckNotificationResponse$json = {
  '1': 'AckNotificationResponse',
  '2': [
    {'1': 'applied_rev', '3': 1, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `AckNotificationResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List ackNotificationResponseDescriptor =
    $convert.base64Decode(
        'ChdBY2tOb3RpZmljYXRpb25SZXNwb25zZRIfCgthcHBsaWVkX3JldhgBIAEoBFIKYXBwbGllZF'
        'Jldg==');

@$core.Deprecated('Use setSessionConfigRequestDescriptor instead')
const SetSessionConfigRequest$json = {
  '1': 'SetSessionConfigRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {
      '1': 'model',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ModelSelection',
      '10': 'model'
    },
    {
      '1': 'settings',
      '3': 3,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.SettingValue',
      '10': 'settings'
    },
    {
      '1': 'expected_config_rev',
      '3': 4,
      '4': 1,
      '5': 4,
      '10': 'expectedConfigRev'
    },
    {'1': 'confirmed', '3': 5, '4': 1, '5': 8, '10': 'confirmed'},
  ],
};

/// Descriptor for `SetSessionConfigRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setSessionConfigRequestDescriptor = $convert.base64Decode(
    'ChdTZXRTZXNzaW9uQ29uZmlnUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSW'
    'QSMAoFbW9kZWwYAiABKAsyGi5jb25kdWl0LnYzLk1vZGVsU2VsZWN0aW9uUgVtb2RlbBI0Cghz'
    'ZXR0aW5ncxgDIAMoCzIYLmNvbmR1aXQudjMuU2V0dGluZ1ZhbHVlUghzZXR0aW5ncxIuChNleH'
    'BlY3RlZF9jb25maWdfcmV2GAQgASgEUhFleHBlY3RlZENvbmZpZ1JldhIcCgljb25maXJtZWQY'
    'BSABKAhSCWNvbmZpcm1lZA==');

@$core.Deprecated('Use setSessionConfigResponseDescriptor instead')
const SetSessionConfigResponse$json = {
  '1': 'SetSessionConfigResponse',
  '2': [
    {
      '1': 'config',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionConfig',
      '10': 'config'
    },
    {
      '1': 'effective_next_turn',
      '3': 2,
      '4': 1,
      '5': 8,
      '10': 'effectiveNextTurn'
    },
    {'1': 'notice', '3': 3, '4': 1, '5': 9, '10': 'notice'},
    {'1': 'applied_rev', '3': 4, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `SetSessionConfigResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setSessionConfigResponseDescriptor = $convert.base64Decode(
    'ChhTZXRTZXNzaW9uQ29uZmlnUmVzcG9uc2USMQoGY29uZmlnGAEgASgLMhkuY29uZHVpdC52My'
    '5TZXNzaW9uQ29uZmlnUgZjb25maWcSLgoTZWZmZWN0aXZlX25leHRfdHVybhgCIAEoCFIRZWZm'
    'ZWN0aXZlTmV4dFR1cm4SFgoGbm90aWNlGAMgASgJUgZub3RpY2USHwoLYXBwbGllZF9yZXYYBC'
    'ABKARSCmFwcGxpZWRSZXY=');

@$core.Deprecated('Use getControlCatalogRequestDescriptor instead')
const GetControlCatalogRequest$json = {
  '1': 'GetControlCatalogRequest',
  '2': [
    {'1': 'agent_id', '3': 1, '4': 1, '5': 9, '10': 'agentId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'account_id', '3': 3, '4': 1, '5': 9, '10': 'accountId'},
    {'1': 'workspace_id', '3': 4, '4': 1, '5': 9, '10': 'workspaceId'},
    {'1': 'workspace_root', '3': 5, '4': 1, '5': 9, '10': 'workspaceRoot'},
    {'1': 'known_revision', '3': 6, '4': 1, '5': 9, '10': 'knownRevision'},
    {'1': 'force_refresh', '3': 7, '4': 1, '5': 8, '10': 'forceRefresh'},
  ],
};

/// Descriptor for `GetControlCatalogRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getControlCatalogRequestDescriptor = $convert.base64Decode(
    'ChhHZXRDb250cm9sQ2F0YWxvZ1JlcXVlc3QSGQoIYWdlbnRfaWQYASABKAlSB2FnZW50SWQSHQ'
    'oKc2Vzc2lvbl9pZBgCIAEoCVIJc2Vzc2lvbklkEh0KCmFjY291bnRfaWQYAyABKAlSCWFjY291'
    'bnRJZBIhCgx3b3Jrc3BhY2VfaWQYBCABKAlSC3dvcmtzcGFjZUlkEiUKDndvcmtzcGFjZV9yb2'
    '90GAUgASgJUg13b3Jrc3BhY2VSb290EiUKDmtub3duX3JldmlzaW9uGAYgASgJUg1rbm93blJl'
    'dmlzaW9uEiMKDWZvcmNlX3JlZnJlc2gYByABKAhSDGZvcmNlUmVmcmVzaA==');

@$core.Deprecated('Use getControlCatalogResponseDescriptor instead')
const GetControlCatalogResponse$json = {
  '1': 'GetControlCatalogResponse',
  '2': [
    {
      '1': 'catalog',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ControlCatalog',
      '10': 'catalog'
    },
  ],
};

/// Descriptor for `GetControlCatalogResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getControlCatalogResponseDescriptor =
    $convert.base64Decode(
        'ChlHZXRDb250cm9sQ2F0YWxvZ1Jlc3BvbnNlEjQKB2NhdGFsb2cYASABKAsyGi5jb25kdWl0Ln'
        'YzLkNvbnRyb2xDYXRhbG9nUgdjYXRhbG9n');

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
      '6': '.conduit.v3.SessionRow',
      '10': 'updatedSession'
    },
    {
      '1': 'created_session',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionRow',
      '10': 'createdSession'
    },
    {'1': 'detail_json', '3': 8, '4': 1, '5': 9, '10': 'detailJson'},
    {'1': 'applied_rev', '3': 9, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `ExecuteSlashCommandResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List executeSlashCommandResponseDescriptor = $convert.base64Decode(
    'ChtFeGVjdXRlU2xhc2hDb21tYW5kUmVzcG9uc2USGgoIYWNjZXB0ZWQYASABKAhSCGFjY2VwdG'
    'VkEhgKB21lc3NhZ2UYAiABKAlSB21lc3NhZ2USJwoPb3V0cHV0X21hcmtkb3duGAMgASgJUg5v'
    'dXRwdXRNYXJrZG93bhIXCgd0dXJuX2lkGAQgASgJUgZ0dXJuSWQSIQoMYWNjZXB0ZWRfc2VxGA'
    'UgASgEUgthY2NlcHRlZFNlcRI/Cg91cGRhdGVkX3Nlc3Npb24YBiABKAsyFi5jb25kdWl0LnYz'
    'LlNlc3Npb25Sb3dSDnVwZGF0ZWRTZXNzaW9uEj8KD2NyZWF0ZWRfc2Vzc2lvbhgHIAEoCzIWLm'
    'NvbmR1aXQudjMuU2Vzc2lvblJvd1IOY3JlYXRlZFNlc3Npb24SHwoLZGV0YWlsX2pzb24YCCAB'
    'KAlSCmRldGFpbEpzb24SHwoLYXBwbGllZF9yZXYYCSABKARSCmFwcGxpZWRSZXY=');

@$core.Deprecated('Use annotateSessionRequestDescriptor instead')
const AnnotateSessionRequest$json = {
  '1': 'AnnotateSessionRequest',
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

/// Descriptor for `AnnotateSessionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List annotateSessionRequestDescriptor = $convert.base64Decode(
    'ChZBbm5vdGF0ZVNlc3Npb25SZXF1ZXN0Eh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZB'
    'IZCgV0aXRsZRgCIAEoCUgAUgV0aXRsZYgBARIbCgZwaW5uZWQYAyABKAhIAVIGcGlubmVkiAEB'
    'Eh0KB3N0YXJyZWQYBCABKAhIAlIHc3RhcnJlZIgBARIfCghhcmNoaXZlZBgFIAEoCEgDUghhcm'
    'NoaXZlZIgBAUIICgZfdGl0bGVCCQoHX3Bpbm5lZEIKCghfc3RhcnJlZEILCglfYXJjaGl2ZWQ=');

@$core.Deprecated('Use annotateSessionResponseDescriptor instead')
const AnnotateSessionResponse$json = {
  '1': 'AnnotateSessionResponse',
  '2': [
    {
      '1': 'session',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionRow',
      '10': 'session'
    },
    {'1': 'applied_rev', '3': 2, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `AnnotateSessionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List annotateSessionResponseDescriptor = $convert.base64Decode(
    'ChdBbm5vdGF0ZVNlc3Npb25SZXNwb25zZRIwCgdzZXNzaW9uGAEgASgLMhYuY29uZHVpdC52My'
    '5TZXNzaW9uUm93UgdzZXNzaW9uEh8KC2FwcGxpZWRfcmV2GAIgASgEUgphcHBsaWVkUmV2');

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
    {'1': 'applied_rev', '3': 4, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `DeleteSessionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteSessionResponseDescriptor = $convert.base64Decode(
    'ChVEZWxldGVTZXNzaW9uUmVzcG9uc2USHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklkEh'
    'gKB2RlbGV0ZWQYAiABKAhSB2RlbGV0ZWQSJQoOcmVtb3RlX2RlbGV0ZWQYAyABKAhSDXJlbW90'
    'ZURlbGV0ZWQSHwoLYXBwbGllZF9yZXYYBCABKARSCmFwcGxpZWRSZXY=');

@$core.Deprecated('Use addAccountRequestDescriptor instead')
const AddAccountRequest$json = {
  '1': 'AddAccountRequest',
  '2': [
    {'1': 'agent_id', '3': 1, '4': 1, '5': 9, '10': 'agentId'},
    {'1': 'label', '3': 2, '4': 1, '5': 9, '10': 'label'},
    {
      '1': 'kind',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.AccountKind',
      '10': 'kind'
    },
    {'1': 'api_key', '3': 4, '4': 1, '5': 9, '10': 'apiKey'},
    {'1': 'base_url', '3': 5, '4': 1, '5': 9, '10': 'baseUrl'},
    {'1': 'set_as_default', '3': 6, '4': 1, '5': 8, '10': 'setAsDefault'},
    {'1': 'badge_color', '3': 7, '4': 1, '5': 9, '10': 'badgeColor'},
  ],
};

/// Descriptor for `AddAccountRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List addAccountRequestDescriptor = $convert.base64Decode(
    'ChFBZGRBY2NvdW50UmVxdWVzdBIZCghhZ2VudF9pZBgBIAEoCVIHYWdlbnRJZBIUCgVsYWJlbB'
    'gCIAEoCVIFbGFiZWwSKwoEa2luZBgDIAEoDjIXLmNvbmR1aXQudjMuQWNjb3VudEtpbmRSBGtp'
    'bmQSFwoHYXBpX2tleRgEIAEoCVIGYXBpS2V5EhkKCGJhc2VfdXJsGAUgASgJUgdiYXNlVXJsEi'
    'QKDnNldF9hc19kZWZhdWx0GAYgASgIUgxzZXRBc0RlZmF1bHQSHwoLYmFkZ2VfY29sb3IYByAB'
    'KAlSCmJhZGdlQ29sb3I=');

@$core.Deprecated('Use addAccountResponseDescriptor instead')
const AddAccountResponse$json = {
  '1': 'AddAccountResponse',
  '2': [
    {
      '1': 'account',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AccountRow',
      '10': 'account'
    },
    {'1': 'applied_rev', '3': 2, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `AddAccountResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List addAccountResponseDescriptor = $convert.base64Decode(
    'ChJBZGRBY2NvdW50UmVzcG9uc2USMAoHYWNjb3VudBgBIAEoCzIWLmNvbmR1aXQudjMuQWNjb3'
    'VudFJvd1IHYWNjb3VudBIfCgthcHBsaWVkX3JldhgCIAEoBFIKYXBwbGllZFJldg==');

@$core.Deprecated('Use updateAccountRequestDescriptor instead')
const UpdateAccountRequest$json = {
  '1': 'UpdateAccountRequest',
  '2': [
    {'1': 'account_id', '3': 1, '4': 1, '5': 9, '10': 'accountId'},
    {'1': 'label', '3': 2, '4': 1, '5': 9, '9': 0, '10': 'label', '17': true},
    {
      '1': 'api_key',
      '3': 3,
      '4': 1,
      '5': 9,
      '9': 1,
      '10': 'apiKey',
      '17': true
    },
    {
      '1': 'base_url',
      '3': 4,
      '4': 1,
      '5': 9,
      '9': 2,
      '10': 'baseUrl',
      '17': true
    },
    {
      '1': 'disabled',
      '3': 5,
      '4': 1,
      '5': 8,
      '9': 3,
      '10': 'disabled',
      '17': true
    },
    {
      '1': 'badge_color',
      '3': 6,
      '4': 1,
      '5': 9,
      '9': 4,
      '10': 'badgeColor',
      '17': true
    },
  ],
  '8': [
    {'1': '_label'},
    {'1': '_api_key'},
    {'1': '_base_url'},
    {'1': '_disabled'},
    {'1': '_badge_color'},
  ],
};

/// Descriptor for `UpdateAccountRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateAccountRequestDescriptor = $convert.base64Decode(
    'ChRVcGRhdGVBY2NvdW50UmVxdWVzdBIdCgphY2NvdW50X2lkGAEgASgJUglhY2NvdW50SWQSGQ'
    'oFbGFiZWwYAiABKAlIAFIFbGFiZWyIAQESHAoHYXBpX2tleRgDIAEoCUgBUgZhcGlLZXmIAQES'
    'HgoIYmFzZV91cmwYBCABKAlIAlIHYmFzZVVybIgBARIfCghkaXNhYmxlZBgFIAEoCEgDUghkaX'
    'NhYmxlZIgBARIkCgtiYWRnZV9jb2xvchgGIAEoCUgEUgpiYWRnZUNvbG9yiAEBQggKBl9sYWJl'
    'bEIKCghfYXBpX2tleUILCglfYmFzZV91cmxCCwoJX2Rpc2FibGVkQg4KDF9iYWRnZV9jb2xvcg'
    '==');

@$core.Deprecated('Use updateAccountResponseDescriptor instead')
const UpdateAccountResponse$json = {
  '1': 'UpdateAccountResponse',
  '2': [
    {
      '1': 'account',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AccountRow',
      '10': 'account'
    },
    {'1': 'applied_rev', '3': 2, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `UpdateAccountResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateAccountResponseDescriptor = $convert.base64Decode(
    'ChVVcGRhdGVBY2NvdW50UmVzcG9uc2USMAoHYWNjb3VudBgBIAEoCzIWLmNvbmR1aXQudjMuQW'
    'Njb3VudFJvd1IHYWNjb3VudBIfCgthcHBsaWVkX3JldhgCIAEoBFIKYXBwbGllZFJldg==');

@$core.Deprecated('Use removeAccountRequestDescriptor instead')
const RemoveAccountRequest$json = {
  '1': 'RemoveAccountRequest',
  '2': [
    {'1': 'account_id', '3': 1, '4': 1, '5': 9, '10': 'accountId'},
    {'1': 'purge_home_dir', '3': 2, '4': 1, '5': 8, '10': 'purgeHomeDir'},
  ],
};

/// Descriptor for `RemoveAccountRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List removeAccountRequestDescriptor = $convert.base64Decode(
    'ChRSZW1vdmVBY2NvdW50UmVxdWVzdBIdCgphY2NvdW50X2lkGAEgASgJUglhY2NvdW50SWQSJA'
    'oOcHVyZ2VfaG9tZV9kaXIYAiABKAhSDHB1cmdlSG9tZURpcg==');

@$core.Deprecated('Use removeAccountResponseDescriptor instead')
const RemoveAccountResponse$json = {
  '1': 'RemoveAccountResponse',
  '2': [
    {'1': 'account_id', '3': 1, '4': 1, '5': 9, '10': 'accountId'},
    {'1': 'removed', '3': 2, '4': 1, '5': 8, '10': 'removed'},
    {'1': 'applied_rev', '3': 3, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `RemoveAccountResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List removeAccountResponseDescriptor = $convert.base64Decode(
    'ChVSZW1vdmVBY2NvdW50UmVzcG9uc2USHQoKYWNjb3VudF9pZBgBIAEoCVIJYWNjb3VudElkEh'
    'gKB3JlbW92ZWQYAiABKAhSB3JlbW92ZWQSHwoLYXBwbGllZF9yZXYYAyABKARSCmFwcGxpZWRS'
    'ZXY=');

@$core.Deprecated('Use startAccountLoginRequestDescriptor instead')
const StartAccountLoginRequest$json = {
  '1': 'StartAccountLoginRequest',
  '2': [
    {'1': 'account_id', '3': 1, '4': 1, '5': 9, '10': 'accountId'},
    {
      '1': 'method',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.AccountLoginMethod',
      '10': 'method'
    },
    {'1': 'api_key', '3': 3, '4': 1, '5': 9, '10': 'apiKey'},
  ],
};

/// Descriptor for `StartAccountLoginRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List startAccountLoginRequestDescriptor = $convert.base64Decode(
    'ChhTdGFydEFjY291bnRMb2dpblJlcXVlc3QSHQoKYWNjb3VudF9pZBgBIAEoCVIJYWNjb3VudE'
    'lkEjYKBm1ldGhvZBgCIAEoDjIeLmNvbmR1aXQudjMuQWNjb3VudExvZ2luTWV0aG9kUgZtZXRo'
    'b2QSFwoHYXBpX2tleRgDIAEoCVIGYXBpS2V5');

@$core.Deprecated('Use startAccountLoginResponseDescriptor instead')
const StartAccountLoginResponse$json = {
  '1': 'StartAccountLoginResponse',
  '2': [
    {
      '1': 'challenge',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AccountLoginChallenge',
      '10': 'challenge'
    },
  ],
};

/// Descriptor for `StartAccountLoginResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List startAccountLoginResponseDescriptor =
    $convert.base64Decode(
        'ChlTdGFydEFjY291bnRMb2dpblJlc3BvbnNlEj8KCWNoYWxsZW5nZRgBIAEoCzIhLmNvbmR1aX'
        'QudjMuQWNjb3VudExvZ2luQ2hhbGxlbmdlUgljaGFsbGVuZ2U=');

@$core.Deprecated('Use cancelAccountLoginRequestDescriptor instead')
const CancelAccountLoginRequest$json = {
  '1': 'CancelAccountLoginRequest',
  '2': [
    {'1': 'account_id', '3': 1, '4': 1, '5': 9, '10': 'accountId'},
    {'1': 'login_id', '3': 2, '4': 1, '5': 9, '10': 'loginId'},
  ],
};

/// Descriptor for `CancelAccountLoginRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List cancelAccountLoginRequestDescriptor =
    $convert.base64Decode(
        'ChlDYW5jZWxBY2NvdW50TG9naW5SZXF1ZXN0Eh0KCmFjY291bnRfaWQYASABKAlSCWFjY291bn'
        'RJZBIZCghsb2dpbl9pZBgCIAEoCVIHbG9naW5JZA==');

@$core.Deprecated('Use cancelAccountLoginResponseDescriptor instead')
const CancelAccountLoginResponse$json = {
  '1': 'CancelAccountLoginResponse',
  '2': [
    {'1': 'cancelled', '3': 1, '4': 1, '5': 8, '10': 'cancelled'},
  ],
};

/// Descriptor for `CancelAccountLoginResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List cancelAccountLoginResponseDescriptor =
    $convert.base64Decode(
        'ChpDYW5jZWxBY2NvdW50TG9naW5SZXNwb25zZRIcCgljYW5jZWxsZWQYASABKAhSCWNhbmNlbG'
        'xlZA==');

@$core.Deprecated('Use setAgentDefaultAccountRequestDescriptor instead')
const SetAgentDefaultAccountRequest$json = {
  '1': 'SetAgentDefaultAccountRequest',
  '2': [
    {'1': 'agent_id', '3': 1, '4': 1, '5': 9, '10': 'agentId'},
    {'1': 'account_id', '3': 2, '4': 1, '5': 9, '10': 'accountId'},
    {
      '1': 'auto_failover',
      '3': 3,
      '4': 1,
      '5': 8,
      '9': 0,
      '10': 'autoFailover',
      '17': true
    },
  ],
  '8': [
    {'1': '_auto_failover'},
  ],
};

/// Descriptor for `SetAgentDefaultAccountRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setAgentDefaultAccountRequestDescriptor =
    $convert.base64Decode(
        'Ch1TZXRBZ2VudERlZmF1bHRBY2NvdW50UmVxdWVzdBIZCghhZ2VudF9pZBgBIAEoCVIHYWdlbn'
        'RJZBIdCgphY2NvdW50X2lkGAIgASgJUglhY2NvdW50SWQSKAoNYXV0b19mYWlsb3ZlchgDIAEo'
        'CEgAUgxhdXRvRmFpbG92ZXKIAQFCEAoOX2F1dG9fZmFpbG92ZXI=');

@$core.Deprecated('Use setAgentDefaultAccountResponseDescriptor instead')
const SetAgentDefaultAccountResponse$json = {
  '1': 'SetAgentDefaultAccountResponse',
  '2': [
    {
      '1': 'agent',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AgentRow',
      '10': 'agent'
    },
    {'1': 'applied_rev', '3': 2, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `SetAgentDefaultAccountResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setAgentDefaultAccountResponseDescriptor =
    $convert.base64Decode(
        'Ch5TZXRBZ2VudERlZmF1bHRBY2NvdW50UmVzcG9uc2USKgoFYWdlbnQYASABKAsyFC5jb25kdW'
        'l0LnYzLkFnZW50Um93UgVhZ2VudBIfCgthcHBsaWVkX3JldhgCIAEoBFIKYXBwbGllZFJldg==');

@$core.Deprecated('Use switchSessionAccountRequestDescriptor instead')
const SwitchSessionAccountRequest$json = {
  '1': 'SwitchSessionAccountRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'target_account_id', '3': 2, '4': 1, '5': 9, '10': 'targetAccountId'},
    {
      '1': 'mode',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.SwitchAccountMode',
      '10': 'mode'
    },
    {'1': 'auto_resume_queue', '3': 4, '4': 1, '5': 8, '10': 'autoResumeQueue'},
    {
      '1': 'auto_continue_after_interrupt',
      '3': 5,
      '4': 1,
      '5': 8,
      '10': 'autoContinueAfterInterrupt'
    },
  ],
};

/// Descriptor for `SwitchSessionAccountRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List switchSessionAccountRequestDescriptor = $convert.base64Decode(
    'ChtTd2l0Y2hTZXNzaW9uQWNjb3VudFJlcXVlc3QSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2'
    'lvbklkEioKEXRhcmdldF9hY2NvdW50X2lkGAIgASgJUg90YXJnZXRBY2NvdW50SWQSMQoEbW9k'
    'ZRgDIAEoDjIdLmNvbmR1aXQudjMuU3dpdGNoQWNjb3VudE1vZGVSBG1vZGUSKgoRYXV0b19yZX'
    'N1bWVfcXVldWUYBCABKAhSD2F1dG9SZXN1bWVRdWV1ZRJBCh1hdXRvX2NvbnRpbnVlX2FmdGVy'
    'X2ludGVycnVwdBgFIAEoCFIaYXV0b0NvbnRpbnVlQWZ0ZXJJbnRlcnJ1cHQ=');

@$core.Deprecated('Use switchSessionAccountResponseDescriptor instead')
const SwitchSessionAccountResponse$json = {
  '1': 'SwitchSessionAccountResponse',
  '2': [
    {
      '1': 'resolved_mode',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.AccountSwitchMode',
      '10': 'resolvedMode'
    },
    {
      '1': 'effective_next_turn',
      '3': 2,
      '4': 1,
      '5': 8,
      '10': 'effectiveNextTurn'
    },
    {
      '1': 'detail',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionDetail',
      '10': 'detail'
    },
    {'1': 'notice', '3': 4, '4': 1, '5': 9, '10': 'notice'},
    {'1': 'applied_rev', '3': 5, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `SwitchSessionAccountResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List switchSessionAccountResponseDescriptor = $convert.base64Decode(
    'ChxTd2l0Y2hTZXNzaW9uQWNjb3VudFJlc3BvbnNlEkIKDXJlc29sdmVkX21vZGUYASABKA4yHS'
    '5jb25kdWl0LnYzLkFjY291bnRTd2l0Y2hNb2RlUgxyZXNvbHZlZE1vZGUSLgoTZWZmZWN0aXZl'
    'X25leHRfdHVybhgCIAEoCFIRZWZmZWN0aXZlTmV4dFR1cm4SMQoGZGV0YWlsGAMgASgLMhkuY2'
    '9uZHVpdC52My5TZXNzaW9uRGV0YWlsUgZkZXRhaWwSFgoGbm90aWNlGAQgASgJUgZub3RpY2US'
    'HwoLYXBwbGllZF9yZXYYBSABKARSCmFwcGxpZWRSZXY=');

@$core.Deprecated('Use refreshAccountQuotaRequestDescriptor instead')
const RefreshAccountQuotaRequest$json = {
  '1': 'RefreshAccountQuotaRequest',
  '2': [
    {'1': 'account_id', '3': 1, '4': 1, '5': 9, '10': 'accountId'},
  ],
};

/// Descriptor for `RefreshAccountQuotaRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List refreshAccountQuotaRequestDescriptor =
    $convert.base64Decode(
        'ChpSZWZyZXNoQWNjb3VudFF1b3RhUmVxdWVzdBIdCgphY2NvdW50X2lkGAEgASgJUglhY2NvdW'
        '50SWQ=');

@$core.Deprecated('Use refreshAccountQuotaResponseDescriptor instead')
const RefreshAccountQuotaResponse$json = {
  '1': 'RefreshAccountQuotaResponse',
  '2': [
    {
      '1': 'account',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AccountRow',
      '10': 'account'
    },
    {'1': 'applied_rev', '3': 2, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `RefreshAccountQuotaResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List refreshAccountQuotaResponseDescriptor =
    $convert.base64Decode(
        'ChtSZWZyZXNoQWNjb3VudFF1b3RhUmVzcG9uc2USMAoHYWNjb3VudBgBIAEoCzIWLmNvbmR1aX'
        'QudjMuQWNjb3VudFJvd1IHYWNjb3VudBIfCgthcHBsaWVkX3JldhgCIAEoBFIKYXBwbGllZFJl'
        'dg==');

@$core.Deprecated('Use getUsageStatsRequestDescriptor instead')
const GetUsageStatsRequest$json = {
  '1': 'GetUsageStatsRequest',
  '2': [
    {'1': 'range', '3': 1, '4': 1, '5': 9, '10': 'range'},
    {'1': 'agent_id_filter', '3': 2, '4': 1, '5': 9, '10': 'agentIdFilter'},
    {'1': 'account_id_filter', '3': 3, '4': 1, '5': 9, '10': 'accountIdFilter'},
  ],
};

/// Descriptor for `GetUsageStatsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getUsageStatsRequestDescriptor = $convert.base64Decode(
    'ChRHZXRVc2FnZVN0YXRzUmVxdWVzdBIUCgVyYW5nZRgBIAEoCVIFcmFuZ2USJgoPYWdlbnRfaW'
    'RfZmlsdGVyGAIgASgJUg1hZ2VudElkRmlsdGVyEioKEWFjY291bnRfaWRfZmlsdGVyGAMgASgJ'
    'Ug9hY2NvdW50SWRGaWx0ZXI=');

@$core.Deprecated('Use getUsageStatsResponseDescriptor instead')
const GetUsageStatsResponse$json = {
  '1': 'GetUsageStatsResponse',
  '2': [
    {
      '1': 'report',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.UsageStatsReport',
      '10': 'report'
    },
  ],
};

/// Descriptor for `GetUsageStatsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getUsageStatsResponseDescriptor = $convert.base64Decode(
    'ChVHZXRVc2FnZVN0YXRzUmVzcG9uc2USNAoGcmVwb3J0GAEgASgLMhwuY29uZHVpdC52My5Vc2'
    'FnZVN0YXRzUmVwb3J0UgZyZXBvcnQ=');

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
      '6': '.conduit.v3.AutomationJob',
      '10': 'jobs'
    },
  ],
};

/// Descriptor for `ListAutomationsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listAutomationsResponseDescriptor =
    $convert.base64Decode(
        'ChdMaXN0QXV0b21hdGlvbnNSZXNwb25zZRItCgRqb2JzGAEgAygLMhkuY29uZHVpdC52My5BdX'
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
      '6': '.conduit.v3.SubagentGraph',
      '10': 'graph'
    },
  ],
};

/// Descriptor for `GetSubagentGraphResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getSubagentGraphResponseDescriptor =
    $convert.base64Decode(
        'ChhHZXRTdWJhZ2VudEdyYXBoUmVzcG9uc2USLwoFZ3JhcGgYASABKAsyGS5jb25kdWl0LnYzLl'
        'N1YmFnZW50R3JhcGhSBWdyYXBo');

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

@$core.Deprecated('Use readFileChunkRequestDescriptor instead')
const ReadFileChunkRequest$json = {
  '1': 'ReadFileChunkRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'path', '3': 2, '4': 1, '5': 9, '10': 'path'},
    {'1': 'offset', '3': 3, '4': 1, '5': 4, '10': 'offset'},
    {'1': 'max_bytes', '3': 4, '4': 1, '5': 13, '10': 'maxBytes'},
  ],
};

/// Descriptor for `ReadFileChunkRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List readFileChunkRequestDescriptor = $convert.base64Decode(
    'ChRSZWFkRmlsZUNodW5rUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQSEg'
    'oEcGF0aBgCIAEoCVIEcGF0aBIWCgZvZmZzZXQYAyABKARSBm9mZnNldBIbCgltYXhfYnl0ZXMY'
    'BCABKA1SCG1heEJ5dGVz');

@$core.Deprecated('Use readFileChunkResponseDescriptor instead')
const ReadFileChunkResponse$json = {
  '1': 'ReadFileChunkResponse',
  '2': [
    {'1': 'resolved_path', '3': 1, '4': 1, '5': 9, '10': 'resolvedPath'},
    {'1': 'mime_type', '3': 2, '4': 1, '5': 9, '10': 'mimeType'},
    {'1': 'data', '3': 3, '4': 1, '5': 12, '10': 'data'},
    {'1': 'total_size', '3': 4, '4': 1, '5': 4, '10': 'totalSize'},
    {'1': 'next_offset', '3': 5, '4': 1, '5': 4, '10': 'nextOffset'},
    {'1': 'eof', '3': 6, '4': 1, '5': 8, '10': 'eof'},
  ],
};

/// Descriptor for `ReadFileChunkResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List readFileChunkResponseDescriptor = $convert.base64Decode(
    'ChVSZWFkRmlsZUNodW5rUmVzcG9uc2USIwoNcmVzb2x2ZWRfcGF0aBgBIAEoCVIMcmVzb2x2ZW'
    'RQYXRoEhsKCW1pbWVfdHlwZRgCIAEoCVIIbWltZVR5cGUSEgoEZGF0YRgDIAEoDFIEZGF0YRId'
    'Cgp0b3RhbF9zaXplGAQgASgEUgl0b3RhbFNpemUSHwoLbmV4dF9vZmZzZXQYBSABKARSCm5leH'
    'RPZmZzZXQSEAoDZW9mGAYgASgIUgNlb2Y=');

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
      '6': '.conduit.v3.AttachmentRef',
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
    'GAcgASgDUglzaXplQnl0ZXMSOQoKYXR0YWNobWVudBgIIAEoCzIZLmNvbmR1aXQudjMuQXR0YW'
    'NobWVudFJlZlIKYXR0YWNobWVudA==');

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
      '1': 'submit_input',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SubmitInputRequest',
      '9': 0,
      '10': 'submitInput'
    },
    {
      '1': 'put_draft',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.PutDraftRequest',
      '9': 0,
      '10': 'putDraft'
    },
    {
      '1': 'edit_queue_item',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.EditQueueItemRequest',
      '9': 0,
      '10': 'editQueueItem'
    },
    {
      '1': 'move_queue_item',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.MoveQueueItemRequest',
      '9': 0,
      '10': 'moveQueueItem'
    },
    {
      '1': 'remove_queue_item',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.RemoveQueueItemRequest',
      '9': 0,
      '10': 'removeQueueItem'
    },
    {
      '1': 'pull_queue_item_to_draft',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.PullQueueItemToDraftRequest',
      '9': 0,
      '10': 'pullQueueItemToDraft'
    },
    {
      '1': 'flush_queue_item',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.FlushQueueItemRequest',
      '9': 0,
      '10': 'flushQueueItem'
    },
    {
      '1': 'set_queue_paused',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SetQueuePausedRequest',
      '9': 0,
      '10': 'setQueuePaused'
    },
    {
      '1': 'resolve_dispatch_confirmation',
      '3': 18,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ResolveDispatchConfirmationRequest',
      '9': 0,
      '10': 'resolveDispatchConfirmation'
    },
    {
      '1': 'get_directory_snapshot',
      '3': 19,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.GetDirectorySnapshotRequest',
      '9': 0,
      '10': 'getDirectorySnapshot'
    },
    {
      '1': 'list_workspaces',
      '3': 20,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ListWorkspacesRequest',
      '9': 0,
      '10': 'listWorkspaces'
    },
    {
      '1': 'attach_session',
      '3': 21,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AttachSessionRequest',
      '9': 0,
      '10': 'attachSession'
    },
    {
      '1': 'detach_session',
      '3': 22,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.DetachSessionRequest',
      '9': 0,
      '10': 'detachSession'
    },
    {
      '1': 'fetch_history_page',
      '3': 23,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.FetchHistoryPageRequest',
      '9': 0,
      '10': 'fetchHistoryPage'
    },
    {
      '1': 'cancel_turn',
      '3': 24,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.CancelTurnRequest',
      '9': 0,
      '10': 'cancelTurn'
    },
    {
      '1': 'decide_approval',
      '3': 25,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.DecideApprovalRequest',
      '9': 0,
      '10': 'decideApproval'
    },
    {
      '1': 'ack_attention',
      '3': 26,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AckAttentionRequest',
      '9': 0,
      '10': 'ackAttention'
    },
    {
      '1': 'ack_notification',
      '3': 27,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AckNotificationRequest',
      '9': 0,
      '10': 'ackNotification'
    },
    {
      '1': 'set_session_config',
      '3': 28,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SetSessionConfigRequest',
      '9': 0,
      '10': 'setSessionConfig'
    },
    {
      '1': 'get_control_catalog',
      '3': 29,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.GetControlCatalogRequest',
      '9': 0,
      '10': 'getControlCatalog'
    },
    {
      '1': 'execute_slash_command',
      '3': 30,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ExecuteSlashCommandRequest',
      '9': 0,
      '10': 'executeSlashCommand'
    },
    {
      '1': 'annotate_session',
      '3': 31,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AnnotateSessionRequest',
      '9': 0,
      '10': 'annotateSession'
    },
    {
      '1': 'delete_session',
      '3': 32,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.DeleteSessionRequest',
      '9': 0,
      '10': 'deleteSession'
    },
    {
      '1': 'add_account',
      '3': 33,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AddAccountRequest',
      '9': 0,
      '10': 'addAccount'
    },
    {
      '1': 'update_account',
      '3': 34,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.UpdateAccountRequest',
      '9': 0,
      '10': 'updateAccount'
    },
    {
      '1': 'remove_account',
      '3': 35,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.RemoveAccountRequest',
      '9': 0,
      '10': 'removeAccount'
    },
    {
      '1': 'start_account_login',
      '3': 36,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.StartAccountLoginRequest',
      '9': 0,
      '10': 'startAccountLogin'
    },
    {
      '1': 'cancel_account_login',
      '3': 37,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.CancelAccountLoginRequest',
      '9': 0,
      '10': 'cancelAccountLogin'
    },
    {
      '1': 'set_agent_default_account',
      '3': 38,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SetAgentDefaultAccountRequest',
      '9': 0,
      '10': 'setAgentDefaultAccount'
    },
    {
      '1': 'switch_session_account',
      '3': 39,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SwitchSessionAccountRequest',
      '9': 0,
      '10': 'switchSessionAccount'
    },
    {
      '1': 'refresh_account_quota',
      '3': 40,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.RefreshAccountQuotaRequest',
      '9': 0,
      '10': 'refreshAccountQuota'
    },
    {
      '1': 'get_usage_stats',
      '3': 41,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.GetUsageStatsRequest',
      '9': 0,
      '10': 'getUsageStats'
    },
    {
      '1': 'list_automations',
      '3': 42,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ListAutomationsRequest',
      '9': 0,
      '10': 'listAutomations'
    },
    {
      '1': 'trigger_automation',
      '3': 43,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.TriggerAutomationRequest',
      '9': 0,
      '10': 'triggerAutomation'
    },
    {
      '1': 'get_subagent_graph',
      '3': 44,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.GetSubagentGraphRequest',
      '9': 0,
      '10': 'getSubagentGraph'
    },
    {
      '1': 'prepare_file_access',
      '3': 45,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.PrepareFileAccessRequest',
      '9': 0,
      '10': 'prepareFileAccess'
    },
    {
      '1': 'read_file_chunk',
      '3': 46,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ReadFileChunkRequest',
      '9': 0,
      '10': 'readFileChunk'
    },
    {
      '1': 'get_image_thumbnail',
      '3': 47,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.GetImageThumbnailRequest',
      '9': 0,
      '10': 'getImageThumbnail'
    },
    {
      '1': 'fetch_blob',
      '3': 48,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.FetchBlobRequest',
      '9': 0,
      '10': 'fetchBlob'
    },
    {
      '1': 'upload_blob_chunk',
      '3': 49,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.UploadBlobChunkRequest',
      '9': 0,
      '10': 'uploadBlobChunk'
    },
    {
      '1': 'invoke_extension',
      '3': 50,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.InvokeExtensionRequest',
      '9': 0,
      '10': 'invokeExtension'
    },
    {
      '1': 'respond_input',
      '3': 51,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.RespondInputRequest',
      '9': 0,
      '10': 'respondInput'
    },
  ],
  '8': [
    {'1': 'body'},
  ],
};

/// Descriptor for `Command`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List commandDescriptor = $convert.base64Decode(
    'CgdDb21tYW5kEhUKBmNtZF9pZBgBIAEoCVIFY21kSWQSHAoKc2VudF9hdF9tcxgCIAEoA1IIc2'
    'VudEF0TXMSQwoMc3VibWl0X2lucHV0GAogASgLMh4uY29uZHVpdC52My5TdWJtaXRJbnB1dFJl'
    'cXVlc3RIAFILc3VibWl0SW5wdXQSOgoJcHV0X2RyYWZ0GAsgASgLMhsuY29uZHVpdC52My5QdX'
    'REcmFmdFJlcXVlc3RIAFIIcHV0RHJhZnQSSgoPZWRpdF9xdWV1ZV9pdGVtGAwgASgLMiAuY29u'
    'ZHVpdC52My5FZGl0UXVldWVJdGVtUmVxdWVzdEgAUg1lZGl0UXVldWVJdGVtEkoKD21vdmVfcX'
    'VldWVfaXRlbRgNIAEoCzIgLmNvbmR1aXQudjMuTW92ZVF1ZXVlSXRlbVJlcXVlc3RIAFINbW92'
    'ZVF1ZXVlSXRlbRJQChFyZW1vdmVfcXVldWVfaXRlbRgOIAEoCzIiLmNvbmR1aXQudjMuUmVtb3'
    'ZlUXVldWVJdGVtUmVxdWVzdEgAUg9yZW1vdmVRdWV1ZUl0ZW0SYQoYcHVsbF9xdWV1ZV9pdGVt'
    'X3RvX2RyYWZ0GA8gASgLMicuY29uZHVpdC52My5QdWxsUXVldWVJdGVtVG9EcmFmdFJlcXVlc3'
    'RIAFIUcHVsbFF1ZXVlSXRlbVRvRHJhZnQSTQoQZmx1c2hfcXVldWVfaXRlbRgQIAEoCzIhLmNv'
    'bmR1aXQudjMuRmx1c2hRdWV1ZUl0ZW1SZXF1ZXN0SABSDmZsdXNoUXVldWVJdGVtEk0KEHNldF'
    '9xdWV1ZV9wYXVzZWQYESABKAsyIS5jb25kdWl0LnYzLlNldFF1ZXVlUGF1c2VkUmVxdWVzdEgA'
    'Ug5zZXRRdWV1ZVBhdXNlZBJ0Ch1yZXNvbHZlX2Rpc3BhdGNoX2NvbmZpcm1hdGlvbhgSIAEoCz'
    'IuLmNvbmR1aXQudjMuUmVzb2x2ZURpc3BhdGNoQ29uZmlybWF0aW9uUmVxdWVzdEgAUhtyZXNv'
    'bHZlRGlzcGF0Y2hDb25maXJtYXRpb24SXwoWZ2V0X2RpcmVjdG9yeV9zbmFwc2hvdBgTIAEoCz'
    'InLmNvbmR1aXQudjMuR2V0RGlyZWN0b3J5U25hcHNob3RSZXF1ZXN0SABSFGdldERpcmVjdG9y'
    'eVNuYXBzaG90EkwKD2xpc3Rfd29ya3NwYWNlcxgUIAEoCzIhLmNvbmR1aXQudjMuTGlzdFdvcm'
    'tzcGFjZXNSZXF1ZXN0SABSDmxpc3RXb3Jrc3BhY2VzEkkKDmF0dGFjaF9zZXNzaW9uGBUgASgL'
    'MiAuY29uZHVpdC52My5BdHRhY2hTZXNzaW9uUmVxdWVzdEgAUg1hdHRhY2hTZXNzaW9uEkkKDm'
    'RldGFjaF9zZXNzaW9uGBYgASgLMiAuY29uZHVpdC52My5EZXRhY2hTZXNzaW9uUmVxdWVzdEgA'
    'Ug1kZXRhY2hTZXNzaW9uElMKEmZldGNoX2hpc3RvcnlfcGFnZRgXIAEoCzIjLmNvbmR1aXQudj'
    'MuRmV0Y2hIaXN0b3J5UGFnZVJlcXVlc3RIAFIQZmV0Y2hIaXN0b3J5UGFnZRJACgtjYW5jZWxf'
    'dHVybhgYIAEoCzIdLmNvbmR1aXQudjMuQ2FuY2VsVHVyblJlcXVlc3RIAFIKY2FuY2VsVHVybh'
    'JMCg9kZWNpZGVfYXBwcm92YWwYGSABKAsyIS5jb25kdWl0LnYzLkRlY2lkZUFwcHJvdmFsUmVx'
    'dWVzdEgAUg5kZWNpZGVBcHByb3ZhbBJGCg1hY2tfYXR0ZW50aW9uGBogASgLMh8uY29uZHVpdC'
    '52My5BY2tBdHRlbnRpb25SZXF1ZXN0SABSDGFja0F0dGVudGlvbhJPChBhY2tfbm90aWZpY2F0'
    'aW9uGBsgASgLMiIuY29uZHVpdC52My5BY2tOb3RpZmljYXRpb25SZXF1ZXN0SABSD2Fja05vdG'
    'lmaWNhdGlvbhJTChJzZXRfc2Vzc2lvbl9jb25maWcYHCABKAsyIy5jb25kdWl0LnYzLlNldFNl'
    'c3Npb25Db25maWdSZXF1ZXN0SABSEHNldFNlc3Npb25Db25maWcSVgoTZ2V0X2NvbnRyb2xfY2'
    'F0YWxvZxgdIAEoCzIkLmNvbmR1aXQudjMuR2V0Q29udHJvbENhdGFsb2dSZXF1ZXN0SABSEWdl'
    'dENvbnRyb2xDYXRhbG9nElwKFWV4ZWN1dGVfc2xhc2hfY29tbWFuZBgeIAEoCzImLmNvbmR1aX'
    'QudjMuRXhlY3V0ZVNsYXNoQ29tbWFuZFJlcXVlc3RIAFITZXhlY3V0ZVNsYXNoQ29tbWFuZBJP'
    'ChBhbm5vdGF0ZV9zZXNzaW9uGB8gASgLMiIuY29uZHVpdC52My5Bbm5vdGF0ZVNlc3Npb25SZX'
    'F1ZXN0SABSD2Fubm90YXRlU2Vzc2lvbhJJCg5kZWxldGVfc2Vzc2lvbhggIAEoCzIgLmNvbmR1'
    'aXQudjMuRGVsZXRlU2Vzc2lvblJlcXVlc3RIAFINZGVsZXRlU2Vzc2lvbhJACgthZGRfYWNjb3'
    'VudBghIAEoCzIdLmNvbmR1aXQudjMuQWRkQWNjb3VudFJlcXVlc3RIAFIKYWRkQWNjb3VudBJJ'
    'Cg51cGRhdGVfYWNjb3VudBgiIAEoCzIgLmNvbmR1aXQudjMuVXBkYXRlQWNjb3VudFJlcXVlc3'
    'RIAFINdXBkYXRlQWNjb3VudBJJCg5yZW1vdmVfYWNjb3VudBgjIAEoCzIgLmNvbmR1aXQudjMu'
    'UmVtb3ZlQWNjb3VudFJlcXVlc3RIAFINcmVtb3ZlQWNjb3VudBJWChNzdGFydF9hY2NvdW50X2'
    'xvZ2luGCQgASgLMiQuY29uZHVpdC52My5TdGFydEFjY291bnRMb2dpblJlcXVlc3RIAFIRc3Rh'
    'cnRBY2NvdW50TG9naW4SWQoUY2FuY2VsX2FjY291bnRfbG9naW4YJSABKAsyJS5jb25kdWl0Ln'
    'YzLkNhbmNlbEFjY291bnRMb2dpblJlcXVlc3RIAFISY2FuY2VsQWNjb3VudExvZ2luEmYKGXNl'
    'dF9hZ2VudF9kZWZhdWx0X2FjY291bnQYJiABKAsyKS5jb25kdWl0LnYzLlNldEFnZW50RGVmYX'
    'VsdEFjY291bnRSZXF1ZXN0SABSFnNldEFnZW50RGVmYXVsdEFjY291bnQSXwoWc3dpdGNoX3Nl'
    'c3Npb25fYWNjb3VudBgnIAEoCzInLmNvbmR1aXQudjMuU3dpdGNoU2Vzc2lvbkFjY291bnRSZX'
    'F1ZXN0SABSFHN3aXRjaFNlc3Npb25BY2NvdW50ElwKFXJlZnJlc2hfYWNjb3VudF9xdW90YRgo'
    'IAEoCzImLmNvbmR1aXQudjMuUmVmcmVzaEFjY291bnRRdW90YVJlcXVlc3RIAFITcmVmcmVzaE'
    'FjY291bnRRdW90YRJKCg9nZXRfdXNhZ2Vfc3RhdHMYKSABKAsyIC5jb25kdWl0LnYzLkdldFVz'
    'YWdlU3RhdHNSZXF1ZXN0SABSDWdldFVzYWdlU3RhdHMSTwoQbGlzdF9hdXRvbWF0aW9ucxgqIA'
    'EoCzIiLmNvbmR1aXQudjMuTGlzdEF1dG9tYXRpb25zUmVxdWVzdEgAUg9saXN0QXV0b21hdGlv'
    'bnMSVQoSdHJpZ2dlcl9hdXRvbWF0aW9uGCsgASgLMiQuY29uZHVpdC52My5UcmlnZ2VyQXV0b2'
    '1hdGlvblJlcXVlc3RIAFIRdHJpZ2dlckF1dG9tYXRpb24SUwoSZ2V0X3N1YmFnZW50X2dyYXBo'
    'GCwgASgLMiMuY29uZHVpdC52My5HZXRTdWJhZ2VudEdyYXBoUmVxdWVzdEgAUhBnZXRTdWJhZ2'
    'VudEdyYXBoElYKE3ByZXBhcmVfZmlsZV9hY2Nlc3MYLSABKAsyJC5jb25kdWl0LnYzLlByZXBh'
    'cmVGaWxlQWNjZXNzUmVxdWVzdEgAUhFwcmVwYXJlRmlsZUFjY2VzcxJKCg9yZWFkX2ZpbGVfY2'
    'h1bmsYLiABKAsyIC5jb25kdWl0LnYzLlJlYWRGaWxlQ2h1bmtSZXF1ZXN0SABSDXJlYWRGaWxl'
    'Q2h1bmsSVgoTZ2V0X2ltYWdlX3RodW1ibmFpbBgvIAEoCzIkLmNvbmR1aXQudjMuR2V0SW1hZ2'
    'VUaHVtYm5haWxSZXF1ZXN0SABSEWdldEltYWdlVGh1bWJuYWlsEj0KCmZldGNoX2Jsb2IYMCAB'
    'KAsyHC5jb25kdWl0LnYzLkZldGNoQmxvYlJlcXVlc3RIAFIJZmV0Y2hCbG9iElAKEXVwbG9hZF'
    '9ibG9iX2NodW5rGDEgASgLMiIuY29uZHVpdC52My5VcGxvYWRCbG9iQ2h1bmtSZXF1ZXN0SABS'
    'D3VwbG9hZEJsb2JDaHVuaxJPChBpbnZva2VfZXh0ZW5zaW9uGDIgASgLMiIuY29uZHVpdC52My'
    '5JbnZva2VFeHRlbnNpb25SZXF1ZXN0SABSD2ludm9rZUV4dGVuc2lvbhJGCg1yZXNwb25kX2lu'
    'cHV0GDMgASgLMh8uY29uZHVpdC52My5SZXNwb25kSW5wdXRSZXF1ZXN0SABSDHJlc3BvbmRJbn'
    'B1dEIGCgRib2R5');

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
      '6': '.conduit.wire.v1.ProtocolError',
      '10': 'error'
    },
    {'1': 'applied_rev', '3': 4, '4': 1, '5': 4, '10': 'appliedRev'},
    {
      '1': 'submit_input',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SubmitInputResponse',
      '9': 0,
      '10': 'submitInput'
    },
    {
      '1': 'put_draft',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.PutDraftResponse',
      '9': 0,
      '10': 'putDraft'
    },
    {
      '1': 'edit_queue_item',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.EditQueueItemResponse',
      '9': 0,
      '10': 'editQueueItem'
    },
    {
      '1': 'move_queue_item',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.MoveQueueItemResponse',
      '9': 0,
      '10': 'moveQueueItem'
    },
    {
      '1': 'remove_queue_item',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.RemoveQueueItemResponse',
      '9': 0,
      '10': 'removeQueueItem'
    },
    {
      '1': 'pull_queue_item_to_draft',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.PullQueueItemToDraftResponse',
      '9': 0,
      '10': 'pullQueueItemToDraft'
    },
    {
      '1': 'flush_queue_item',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.FlushQueueItemResponse',
      '9': 0,
      '10': 'flushQueueItem'
    },
    {
      '1': 'set_queue_paused',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SetQueuePausedResponse',
      '9': 0,
      '10': 'setQueuePaused'
    },
    {
      '1': 'resolve_dispatch_confirmation',
      '3': 18,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ResolveDispatchConfirmationResponse',
      '9': 0,
      '10': 'resolveDispatchConfirmation'
    },
    {
      '1': 'get_directory_snapshot',
      '3': 19,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.GetDirectorySnapshotResponse',
      '9': 0,
      '10': 'getDirectorySnapshot'
    },
    {
      '1': 'list_workspaces',
      '3': 20,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ListWorkspacesResponse',
      '9': 0,
      '10': 'listWorkspaces'
    },
    {
      '1': 'attach_session',
      '3': 21,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AttachSessionResponse',
      '9': 0,
      '10': 'attachSession'
    },
    {
      '1': 'detach_session',
      '3': 22,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.DetachSessionResponse',
      '9': 0,
      '10': 'detachSession'
    },
    {
      '1': 'fetch_history_page',
      '3': 23,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.FetchHistoryPageResponse',
      '9': 0,
      '10': 'fetchHistoryPage'
    },
    {
      '1': 'cancel_turn',
      '3': 24,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.CancelTurnResponse',
      '9': 0,
      '10': 'cancelTurn'
    },
    {
      '1': 'decide_approval',
      '3': 25,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.DecideApprovalResponse',
      '9': 0,
      '10': 'decideApproval'
    },
    {
      '1': 'ack_attention',
      '3': 26,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AckAttentionResponse',
      '9': 0,
      '10': 'ackAttention'
    },
    {
      '1': 'ack_notification',
      '3': 27,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AckNotificationResponse',
      '9': 0,
      '10': 'ackNotification'
    },
    {
      '1': 'set_session_config',
      '3': 28,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SetSessionConfigResponse',
      '9': 0,
      '10': 'setSessionConfig'
    },
    {
      '1': 'get_control_catalog',
      '3': 29,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.GetControlCatalogResponse',
      '9': 0,
      '10': 'getControlCatalog'
    },
    {
      '1': 'execute_slash_command',
      '3': 30,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ExecuteSlashCommandResponse',
      '9': 0,
      '10': 'executeSlashCommand'
    },
    {
      '1': 'annotate_session',
      '3': 31,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AnnotateSessionResponse',
      '9': 0,
      '10': 'annotateSession'
    },
    {
      '1': 'delete_session',
      '3': 32,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.DeleteSessionResponse',
      '9': 0,
      '10': 'deleteSession'
    },
    {
      '1': 'add_account',
      '3': 33,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AddAccountResponse',
      '9': 0,
      '10': 'addAccount'
    },
    {
      '1': 'update_account',
      '3': 34,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.UpdateAccountResponse',
      '9': 0,
      '10': 'updateAccount'
    },
    {
      '1': 'remove_account',
      '3': 35,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.RemoveAccountResponse',
      '9': 0,
      '10': 'removeAccount'
    },
    {
      '1': 'start_account_login',
      '3': 36,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.StartAccountLoginResponse',
      '9': 0,
      '10': 'startAccountLogin'
    },
    {
      '1': 'cancel_account_login',
      '3': 37,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.CancelAccountLoginResponse',
      '9': 0,
      '10': 'cancelAccountLogin'
    },
    {
      '1': 'set_agent_default_account',
      '3': 38,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SetAgentDefaultAccountResponse',
      '9': 0,
      '10': 'setAgentDefaultAccount'
    },
    {
      '1': 'switch_session_account',
      '3': 39,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SwitchSessionAccountResponse',
      '9': 0,
      '10': 'switchSessionAccount'
    },
    {
      '1': 'refresh_account_quota',
      '3': 40,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.RefreshAccountQuotaResponse',
      '9': 0,
      '10': 'refreshAccountQuota'
    },
    {
      '1': 'get_usage_stats',
      '3': 41,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.GetUsageStatsResponse',
      '9': 0,
      '10': 'getUsageStats'
    },
    {
      '1': 'list_automations',
      '3': 42,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ListAutomationsResponse',
      '9': 0,
      '10': 'listAutomations'
    },
    {
      '1': 'trigger_automation',
      '3': 43,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.TriggerAutomationResponse',
      '9': 0,
      '10': 'triggerAutomation'
    },
    {
      '1': 'get_subagent_graph',
      '3': 44,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.GetSubagentGraphResponse',
      '9': 0,
      '10': 'getSubagentGraph'
    },
    {
      '1': 'prepare_file_access',
      '3': 45,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.PrepareFileAccessResponse',
      '9': 0,
      '10': 'prepareFileAccess'
    },
    {
      '1': 'read_file_chunk',
      '3': 46,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ReadFileChunkResponse',
      '9': 0,
      '10': 'readFileChunk'
    },
    {
      '1': 'get_image_thumbnail',
      '3': 47,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.GetImageThumbnailResponse',
      '9': 0,
      '10': 'getImageThumbnail'
    },
    {
      '1': 'fetch_blob',
      '3': 48,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.FetchBlobResponse',
      '9': 0,
      '10': 'fetchBlob'
    },
    {
      '1': 'upload_blob_chunk',
      '3': 49,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.UploadBlobChunkResponse',
      '9': 0,
      '10': 'uploadBlobChunk'
    },
    {
      '1': 'invoke_extension',
      '3': 50,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.InvokeExtensionResponse',
      '9': 0,
      '10': 'invokeExtension'
    },
    {
      '1': 'respond_input',
      '3': 51,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.RespondInputResponse',
      '9': 0,
      '10': 'respondInput'
    },
  ],
  '8': [
    {'1': 'body'},
  ],
};

/// Descriptor for `CommandResult`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List commandResultDescriptor = $convert.base64Decode(
    'Cg1Db21tYW5kUmVzdWx0EhUKBmNtZF9pZBgBIAEoCVIFY21kSWQSDgoCb2sYAiABKAhSAm9rEj'
    'QKBWVycm9yGAMgASgLMh4uY29uZHVpdC53aXJlLnYxLlByb3RvY29sRXJyb3JSBWVycm9yEh8K'
    'C2FwcGxpZWRfcmV2GAQgASgEUgphcHBsaWVkUmV2EkQKDHN1Ym1pdF9pbnB1dBgKIAEoCzIfLm'
    'NvbmR1aXQudjMuU3VibWl0SW5wdXRSZXNwb25zZUgAUgtzdWJtaXRJbnB1dBI7CglwdXRfZHJh'
    'ZnQYCyABKAsyHC5jb25kdWl0LnYzLlB1dERyYWZ0UmVzcG9uc2VIAFIIcHV0RHJhZnQSSwoPZW'
    'RpdF9xdWV1ZV9pdGVtGAwgASgLMiEuY29uZHVpdC52My5FZGl0UXVldWVJdGVtUmVzcG9uc2VI'
    'AFINZWRpdFF1ZXVlSXRlbRJLCg9tb3ZlX3F1ZXVlX2l0ZW0YDSABKAsyIS5jb25kdWl0LnYzLk'
    '1vdmVRdWV1ZUl0ZW1SZXNwb25zZUgAUg1tb3ZlUXVldWVJdGVtElEKEXJlbW92ZV9xdWV1ZV9p'
    'dGVtGA4gASgLMiMuY29uZHVpdC52My5SZW1vdmVRdWV1ZUl0ZW1SZXNwb25zZUgAUg9yZW1vdm'
    'VRdWV1ZUl0ZW0SYgoYcHVsbF9xdWV1ZV9pdGVtX3RvX2RyYWZ0GA8gASgLMiguY29uZHVpdC52'
    'My5QdWxsUXVldWVJdGVtVG9EcmFmdFJlc3BvbnNlSABSFHB1bGxRdWV1ZUl0ZW1Ub0RyYWZ0Ek'
    '4KEGZsdXNoX3F1ZXVlX2l0ZW0YECABKAsyIi5jb25kdWl0LnYzLkZsdXNoUXVldWVJdGVtUmVz'
    'cG9uc2VIAFIOZmx1c2hRdWV1ZUl0ZW0STgoQc2V0X3F1ZXVlX3BhdXNlZBgRIAEoCzIiLmNvbm'
    'R1aXQudjMuU2V0UXVldWVQYXVzZWRSZXNwb25zZUgAUg5zZXRRdWV1ZVBhdXNlZBJ1Ch1yZXNv'
    'bHZlX2Rpc3BhdGNoX2NvbmZpcm1hdGlvbhgSIAEoCzIvLmNvbmR1aXQudjMuUmVzb2x2ZURpc3'
    'BhdGNoQ29uZmlybWF0aW9uUmVzcG9uc2VIAFIbcmVzb2x2ZURpc3BhdGNoQ29uZmlybWF0aW9u'
    'EmAKFmdldF9kaXJlY3Rvcnlfc25hcHNob3QYEyABKAsyKC5jb25kdWl0LnYzLkdldERpcmVjdG'
    '9yeVNuYXBzaG90UmVzcG9uc2VIAFIUZ2V0RGlyZWN0b3J5U25hcHNob3QSTQoPbGlzdF93b3Jr'
    'c3BhY2VzGBQgASgLMiIuY29uZHVpdC52My5MaXN0V29ya3NwYWNlc1Jlc3BvbnNlSABSDmxpc3'
    'RXb3Jrc3BhY2VzEkoKDmF0dGFjaF9zZXNzaW9uGBUgASgLMiEuY29uZHVpdC52My5BdHRhY2hT'
    'ZXNzaW9uUmVzcG9uc2VIAFINYXR0YWNoU2Vzc2lvbhJKCg5kZXRhY2hfc2Vzc2lvbhgWIAEoCz'
    'IhLmNvbmR1aXQudjMuRGV0YWNoU2Vzc2lvblJlc3BvbnNlSABSDWRldGFjaFNlc3Npb24SVAoS'
    'ZmV0Y2hfaGlzdG9yeV9wYWdlGBcgASgLMiQuY29uZHVpdC52My5GZXRjaEhpc3RvcnlQYWdlUm'
    'VzcG9uc2VIAFIQZmV0Y2hIaXN0b3J5UGFnZRJBCgtjYW5jZWxfdHVybhgYIAEoCzIeLmNvbmR1'
    'aXQudjMuQ2FuY2VsVHVyblJlc3BvbnNlSABSCmNhbmNlbFR1cm4STQoPZGVjaWRlX2FwcHJvdm'
    'FsGBkgASgLMiIuY29uZHVpdC52My5EZWNpZGVBcHByb3ZhbFJlc3BvbnNlSABSDmRlY2lkZUFw'
    'cHJvdmFsEkcKDWFja19hdHRlbnRpb24YGiABKAsyIC5jb25kdWl0LnYzLkFja0F0dGVudGlvbl'
    'Jlc3BvbnNlSABSDGFja0F0dGVudGlvbhJQChBhY2tfbm90aWZpY2F0aW9uGBsgASgLMiMuY29u'
    'ZHVpdC52My5BY2tOb3RpZmljYXRpb25SZXNwb25zZUgAUg9hY2tOb3RpZmljYXRpb24SVAoSc2'
    'V0X3Nlc3Npb25fY29uZmlnGBwgASgLMiQuY29uZHVpdC52My5TZXRTZXNzaW9uQ29uZmlnUmVz'
    'cG9uc2VIAFIQc2V0U2Vzc2lvbkNvbmZpZxJXChNnZXRfY29udHJvbF9jYXRhbG9nGB0gASgLMi'
    'UuY29uZHVpdC52My5HZXRDb250cm9sQ2F0YWxvZ1Jlc3BvbnNlSABSEWdldENvbnRyb2xDYXRh'
    'bG9nEl0KFWV4ZWN1dGVfc2xhc2hfY29tbWFuZBgeIAEoCzInLmNvbmR1aXQudjMuRXhlY3V0ZV'
    'NsYXNoQ29tbWFuZFJlc3BvbnNlSABSE2V4ZWN1dGVTbGFzaENvbW1hbmQSUAoQYW5ub3RhdGVf'
    'c2Vzc2lvbhgfIAEoCzIjLmNvbmR1aXQudjMuQW5ub3RhdGVTZXNzaW9uUmVzcG9uc2VIAFIPYW'
    '5ub3RhdGVTZXNzaW9uEkoKDmRlbGV0ZV9zZXNzaW9uGCAgASgLMiEuY29uZHVpdC52My5EZWxl'
    'dGVTZXNzaW9uUmVzcG9uc2VIAFINZGVsZXRlU2Vzc2lvbhJBCgthZGRfYWNjb3VudBghIAEoCz'
    'IeLmNvbmR1aXQudjMuQWRkQWNjb3VudFJlc3BvbnNlSABSCmFkZEFjY291bnQSSgoOdXBkYXRl'
    'X2FjY291bnQYIiABKAsyIS5jb25kdWl0LnYzLlVwZGF0ZUFjY291bnRSZXNwb25zZUgAUg11cG'
    'RhdGVBY2NvdW50EkoKDnJlbW92ZV9hY2NvdW50GCMgASgLMiEuY29uZHVpdC52My5SZW1vdmVB'
    'Y2NvdW50UmVzcG9uc2VIAFINcmVtb3ZlQWNjb3VudBJXChNzdGFydF9hY2NvdW50X2xvZ2luGC'
    'QgASgLMiUuY29uZHVpdC52My5TdGFydEFjY291bnRMb2dpblJlc3BvbnNlSABSEXN0YXJ0QWNj'
    'b3VudExvZ2luEloKFGNhbmNlbF9hY2NvdW50X2xvZ2luGCUgASgLMiYuY29uZHVpdC52My5DYW'
    '5jZWxBY2NvdW50TG9naW5SZXNwb25zZUgAUhJjYW5jZWxBY2NvdW50TG9naW4SZwoZc2V0X2Fn'
    'ZW50X2RlZmF1bHRfYWNjb3VudBgmIAEoCzIqLmNvbmR1aXQudjMuU2V0QWdlbnREZWZhdWx0QW'
    'Njb3VudFJlc3BvbnNlSABSFnNldEFnZW50RGVmYXVsdEFjY291bnQSYAoWc3dpdGNoX3Nlc3Np'
    'b25fYWNjb3VudBgnIAEoCzIoLmNvbmR1aXQudjMuU3dpdGNoU2Vzc2lvbkFjY291bnRSZXNwb2'
    '5zZUgAUhRzd2l0Y2hTZXNzaW9uQWNjb3VudBJdChVyZWZyZXNoX2FjY291bnRfcXVvdGEYKCAB'
    'KAsyJy5jb25kdWl0LnYzLlJlZnJlc2hBY2NvdW50UXVvdGFSZXNwb25zZUgAUhNyZWZyZXNoQW'
    'Njb3VudFF1b3RhEksKD2dldF91c2FnZV9zdGF0cxgpIAEoCzIhLmNvbmR1aXQudjMuR2V0VXNh'
    'Z2VTdGF0c1Jlc3BvbnNlSABSDWdldFVzYWdlU3RhdHMSUAoQbGlzdF9hdXRvbWF0aW9ucxgqIA'
    'EoCzIjLmNvbmR1aXQudjMuTGlzdEF1dG9tYXRpb25zUmVzcG9uc2VIAFIPbGlzdEF1dG9tYXRp'
    'b25zElYKEnRyaWdnZXJfYXV0b21hdGlvbhgrIAEoCzIlLmNvbmR1aXQudjMuVHJpZ2dlckF1dG'
    '9tYXRpb25SZXNwb25zZUgAUhF0cmlnZ2VyQXV0b21hdGlvbhJUChJnZXRfc3ViYWdlbnRfZ3Jh'
    'cGgYLCABKAsyJC5jb25kdWl0LnYzLkdldFN1YmFnZW50R3JhcGhSZXNwb25zZUgAUhBnZXRTdW'
    'JhZ2VudEdyYXBoElcKE3ByZXBhcmVfZmlsZV9hY2Nlc3MYLSABKAsyJS5jb25kdWl0LnYzLlBy'
    'ZXBhcmVGaWxlQWNjZXNzUmVzcG9uc2VIAFIRcHJlcGFyZUZpbGVBY2Nlc3MSSwoPcmVhZF9maW'
    'xlX2NodW5rGC4gASgLMiEuY29uZHVpdC52My5SZWFkRmlsZUNodW5rUmVzcG9uc2VIAFINcmVh'
    'ZEZpbGVDaHVuaxJXChNnZXRfaW1hZ2VfdGh1bWJuYWlsGC8gASgLMiUuY29uZHVpdC52My5HZX'
    'RJbWFnZVRodW1ibmFpbFJlc3BvbnNlSABSEWdldEltYWdlVGh1bWJuYWlsEj4KCmZldGNoX2Js'
    'b2IYMCABKAsyHS5jb25kdWl0LnYzLkZldGNoQmxvYlJlc3BvbnNlSABSCWZldGNoQmxvYhJRCh'
    'F1cGxvYWRfYmxvYl9jaHVuaxgxIAEoCzIjLmNvbmR1aXQudjMuVXBsb2FkQmxvYkNodW5rUmVz'
    'cG9uc2VIAFIPdXBsb2FkQmxvYkNodW5rElAKEGludm9rZV9leHRlbnNpb24YMiABKAsyIy5jb2'
    '5kdWl0LnYzLkludm9rZUV4dGVuc2lvblJlc3BvbnNlSABSD2ludm9rZUV4dGVuc2lvbhJHCg1y'
    'ZXNwb25kX2lucHV0GDMgASgLMiAuY29uZHVpdC52My5SZXNwb25kSW5wdXRSZXNwb25zZUgAUg'
    'xyZXNwb25kSW5wdXRCBgoEYm9keQ==');

@$core.Deprecated('Use respondInputRequestDescriptor instead')
const RespondInputRequest$json = {
  '1': 'RespondInputRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'request_id', '3': 2, '4': 1, '5': 9, '10': 'requestId'},
    {'1': 'text', '3': 3, '4': 1, '5': 9, '10': 'text'},
  ],
};

/// Descriptor for `RespondInputRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List respondInputRequestDescriptor = $convert.base64Decode(
    'ChNSZXNwb25kSW5wdXRSZXF1ZXN0Eh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZBIdCg'
    'pyZXF1ZXN0X2lkGAIgASgJUglyZXF1ZXN0SWQSEgoEdGV4dBgDIAEoCVIEdGV4dA==');

@$core.Deprecated('Use respondInputResponseDescriptor instead')
const RespondInputResponse$json = {
  '1': 'RespondInputResponse',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'request_id', '3': 2, '4': 1, '5': 9, '10': 'requestId'},
    {'1': 'resolved', '3': 3, '4': 1, '5': 8, '10': 'resolved'},
    {'1': 'applied_rev', '3': 4, '4': 1, '5': 4, '10': 'appliedRev'},
  ],
};

/// Descriptor for `RespondInputResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List respondInputResponseDescriptor = $convert.base64Decode(
    'ChRSZXNwb25kSW5wdXRSZXNwb25zZRIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQSHQ'
    'oKcmVxdWVzdF9pZBgCIAEoCVIJcmVxdWVzdElkEhoKCHJlc29sdmVkGAMgASgIUghyZXNvbHZl'
    'ZBIfCgthcHBsaWVkX3JldhgEIAEoBFIKYXBwbGllZFJldg==');
