// This is a generated file - do not edit.
//
// Generated from conduit/v3/event.proto.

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

@$core.Deprecated('Use queueConfigModeDescriptor instead')
const QueueConfigMode$json = {
  '1': 'QueueConfigMode',
  '2': [
    {'1': 'QUEUE_CONFIG_MODE_UNSPECIFIED', '2': 0},
    {'1': 'QUEUE_CONFIG_MODE_INHERIT', '2': 1},
    {'1': 'QUEUE_CONFIG_MODE_PINNED', '2': 2},
  ],
};

/// Descriptor for `QueueConfigMode`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List queueConfigModeDescriptor = $convert.base64Decode(
    'Cg9RdWV1ZUNvbmZpZ01vZGUSIQodUVVFVUVfQ09ORklHX01PREVfVU5TUEVDSUZJRUQQABIdCh'
    'lRVUVVRV9DT05GSUdfTU9ERV9JTkhFUklUEAESHAoYUVVFVUVfQ09ORklHX01PREVfUElOTkVE'
    'EAI=');

@$core.Deprecated('Use queueItemStateDescriptor instead')
const QueueItemState$json = {
  '1': 'QueueItemState',
  '2': [
    {'1': 'QUEUE_ITEM_STATE_UNSPECIFIED', '2': 0},
    {'1': 'QUEUE_ITEM_STATE_QUEUED', '2': 1},
    {'1': 'QUEUE_ITEM_STATE_DISPATCHING', '2': 2},
    {'1': 'QUEUE_ITEM_STATE_NEEDS_CONFIRM', '2': 3},
  ],
};

/// Descriptor for `QueueItemState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List queueItemStateDescriptor = $convert.base64Decode(
    'Cg5RdWV1ZUl0ZW1TdGF0ZRIgChxRVUVVRV9JVEVNX1NUQVRFX1VOU1BFQ0lGSUVEEAASGwoXUV'
    'VFVUVfSVRFTV9TVEFURV9RVUVVRUQQARIgChxRVUVVRV9JVEVNX1NUQVRFX0RJU1BBVENISU5H'
    'EAISIgoeUVVFVUVfSVRFTV9TVEFURV9ORUVEU19DT05GSVJNEAM=');

@$core.Deprecated('Use itemKindDescriptor instead')
const ItemKind$json = {
  '1': 'ItemKind',
  '2': [
    {'1': 'ITEM_KIND_UNSPECIFIED', '2': 0},
    {'1': 'ITEM_KIND_USER_MESSAGE', '2': 1},
    {'1': 'ITEM_KIND_MARKDOWN', '2': 2},
    {'1': 'ITEM_KIND_THINKING', '2': 3},
    {'1': 'ITEM_KIND_TOOL_CALL', '2': 4},
    {'1': 'ITEM_KIND_FILE_DIFF', '2': 5},
    {'1': 'ITEM_KIND_TERMINAL_OUTPUT', '2': 6},
    {'1': 'ITEM_KIND_ARTIFACT', '2': 7},
    {'1': 'ITEM_KIND_SUBAGENT_SPAWN', '2': 8},
    {'1': 'ITEM_KIND_SYSTEM_NOTICE', '2': 9},
    {'1': 'ITEM_KIND_ACCOUNT_SWITCHED', '2': 10},
    {'1': 'ITEM_KIND_RETRY_NOTICE', '2': 11},
  ],
};

/// Descriptor for `ItemKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List itemKindDescriptor = $convert.base64Decode(
    'CghJdGVtS2luZBIZChVJVEVNX0tJTkRfVU5TUEVDSUZJRUQQABIaChZJVEVNX0tJTkRfVVNFUl'
    '9NRVNTQUdFEAESFgoSSVRFTV9LSU5EX01BUktET1dOEAISFgoSSVRFTV9LSU5EX1RISU5LSU5H'
    'EAMSFwoTSVRFTV9LSU5EX1RPT0xfQ0FMTBAEEhcKE0lURU1fS0lORF9GSUxFX0RJRkYQBRIdCh'
    'lJVEVNX0tJTkRfVEVSTUlOQUxfT1VUUFVUEAYSFgoSSVRFTV9LSU5EX0FSVElGQUNUEAcSHAoY'
    'SVRFTV9LSU5EX1NVQkFHRU5UX1NQQVdOEAgSGwoXSVRFTV9LSU5EX1NZU1RFTV9OT1RJQ0UQCR'
    'IeChpJVEVNX0tJTkRfQUNDT1VOVF9TV0lUQ0hFRBAKEhoKFklURU1fS0lORF9SRVRSWV9OT1RJ'
    'Q0UQCw==');

@$core.Deprecated('Use itemStatusDescriptor instead')
const ItemStatus$json = {
  '1': 'ItemStatus',
  '2': [
    {'1': 'ITEM_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'ITEM_STATUS_IN_PROGRESS', '2': 1},
    {'1': 'ITEM_STATUS_COMPLETED', '2': 2},
    {'1': 'ITEM_STATUS_FAILED', '2': 3},
    {'1': 'ITEM_STATUS_CANCELLED', '2': 4},
  ],
};

/// Descriptor for `ItemStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List itemStatusDescriptor = $convert.base64Decode(
    'CgpJdGVtU3RhdHVzEhsKF0lURU1fU1RBVFVTX1VOU1BFQ0lGSUVEEAASGwoXSVRFTV9TVEFUVV'
    'NfSU5fUFJPR1JFU1MQARIZChVJVEVNX1NUQVRVU19DT01QTEVURUQQAhIWChJJVEVNX1NUQVRV'
    'U19GQUlMRUQQAxIZChVJVEVNX1NUQVRVU19DQU5DRUxMRUQQBA==');

@$core.Deprecated('Use fileChangeTypeDescriptor instead')
const FileChangeType$json = {
  '1': 'FileChangeType',
  '2': [
    {'1': 'FILE_CHANGE_TYPE_UNSPECIFIED', '2': 0},
    {'1': 'FILE_CHANGE_TYPE_CREATE', '2': 1},
    {'1': 'FILE_CHANGE_TYPE_MODIFY', '2': 2},
    {'1': 'FILE_CHANGE_TYPE_DELETE', '2': 3},
    {'1': 'FILE_CHANGE_TYPE_RENAME', '2': 4},
  ],
};

/// Descriptor for `FileChangeType`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List fileChangeTypeDescriptor = $convert.base64Decode(
    'Cg5GaWxlQ2hhbmdlVHlwZRIgChxGSUxFX0NIQU5HRV9UWVBFX1VOU1BFQ0lGSUVEEAASGwoXRk'
    'lMRV9DSEFOR0VfVFlQRV9DUkVBVEUQARIbChdGSUxFX0NIQU5HRV9UWVBFX01PRElGWRACEhsK'
    'F0ZJTEVfQ0hBTkdFX1RZUEVfREVMRVRFEAMSGwoXRklMRV9DSEFOR0VfVFlQRV9SRU5BTUUQBA'
    '==');

@$core.Deprecated('Use notificationKindDescriptor instead')
const NotificationKind$json = {
  '1': 'NotificationKind',
  '2': [
    {'1': 'NOTIFICATION_KIND_UNSPECIFIED', '2': 0},
    {'1': 'NOTIFICATION_KIND_TURN_DONE', '2': 1},
    {'1': 'NOTIFICATION_KIND_NEEDS_APPROVAL', '2': 2},
    {'1': 'NOTIFICATION_KIND_TURN_ERROR', '2': 3},
    {'1': 'NOTIFICATION_KIND_QUOTA_EXHAUSTED', '2': 4},
    {'1': 'NOTIFICATION_KIND_QUEUE_PAUSED', '2': 5},
    {'1': 'NOTIFICATION_KIND_NEEDS_CONFIRM', '2': 6},
    {'1': 'NOTIFICATION_KIND_ACCOUNT_AUTH_REQUIRED', '2': 7},
    {'1': 'NOTIFICATION_KIND_NEEDS_INPUT', '2': 8},
  ],
};

/// Descriptor for `NotificationKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List notificationKindDescriptor = $convert.base64Decode(
    'ChBOb3RpZmljYXRpb25LaW5kEiEKHU5PVElGSUNBVElPTl9LSU5EX1VOU1BFQ0lGSUVEEAASHw'
    'obTk9USUZJQ0FUSU9OX0tJTkRfVFVSTl9ET05FEAESJAogTk9USUZJQ0FUSU9OX0tJTkRfTkVF'
    'RFNfQVBQUk9WQUwQAhIgChxOT1RJRklDQVRJT05fS0lORF9UVVJOX0VSUk9SEAMSJQohTk9USU'
    'ZJQ0FUSU9OX0tJTkRfUVVPVEFfRVhIQVVTVEVEEAQSIgoeTk9USUZJQ0FUSU9OX0tJTkRfUVVF'
    'VUVfUEFVU0VEEAUSIwofTk9USUZJQ0FUSU9OX0tJTkRfTkVFRFNfQ09ORklSTRAGEisKJ05PVE'
    'lGSUNBVElPTl9LSU5EX0FDQ09VTlRfQVVUSF9SRVFVSVJFRBAHEiEKHU5PVElGSUNBVElPTl9L'
    'SU5EX05FRURTX0lOUFVUEAg=');

@$core.Deprecated('Use attachmentRefDescriptor instead')
const AttachmentRef$json = {
  '1': 'AttachmentRef',
  '2': [
    {'1': 'blob_id', '3': 1, '4': 1, '5': 9, '10': 'blobId'},
    {'1': 'filename', '3': 2, '4': 1, '5': 9, '10': 'filename'},
    {'1': 'mime_type', '3': 3, '4': 1, '5': 9, '10': 'mimeType'},
    {'1': 'size_bytes', '3': 4, '4': 1, '5': 3, '10': 'sizeBytes'},
    {'1': 'sha256_hex', '3': 5, '4': 1, '5': 9, '10': 'sha256Hex'},
    {'1': 'file_path', '3': 6, '4': 1, '5': 9, '10': 'filePath'},
    {'1': 'is_image', '3': 7, '4': 1, '5': 8, '10': 'isImage'},
  ],
};

/// Descriptor for `AttachmentRef`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List attachmentRefDescriptor = $convert.base64Decode(
    'Cg1BdHRhY2htZW50UmVmEhcKB2Jsb2JfaWQYASABKAlSBmJsb2JJZBIaCghmaWxlbmFtZRgCIA'
    'EoCVIIZmlsZW5hbWUSGwoJbWltZV90eXBlGAMgASgJUghtaW1lVHlwZRIdCgpzaXplX2J5dGVz'
    'GAQgASgDUglzaXplQnl0ZXMSHQoKc2hhMjU2X2hleBgFIAEoCVIJc2hhMjU2SGV4EhsKCWZpbG'
    'VfcGF0aBgGIAEoCVIIZmlsZVBhdGgSGQoIaXNfaW1hZ2UYByABKAhSB2lzSW1hZ2U=');

@$core.Deprecated('Use queueItemDescriptor instead')
const QueueItem$json = {
  '1': 'QueueItem',
  '2': [
    {'1': 'item_id', '3': 1, '4': 1, '5': 9, '10': 'itemId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'position', '3': 3, '4': 1, '5': 3, '10': 'position'},
    {'1': 'text', '3': 4, '4': 1, '5': 9, '10': 'text'},
    {
      '1': 'attachments',
      '3': 5,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.AttachmentRef',
      '10': 'attachments'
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
    {
      '1': 'state',
      '3': 9,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.QueueItemState',
      '10': 'state'
    },
    {'1': 'turn_id', '3': 10, '4': 1, '5': 9, '10': 'turnId'},
    {
      '1': 'created_by_device',
      '3': 11,
      '4': 1,
      '5': 9,
      '10': 'createdByDevice'
    },
    {'1': 'created_at_ms', '3': 12, '4': 1, '5': 3, '10': 'createdAtMs'},
    {'1': 'updated_at_ms', '3': 13, '4': 1, '5': 3, '10': 'updatedAtMs'},
    {'1': 'flush_on_idle', '3': 14, '4': 1, '5': 8, '10': 'flushOnIdle'},
  ],
};

/// Descriptor for `QueueItem`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List queueItemDescriptor = $convert.base64Decode(
    'CglRdWV1ZUl0ZW0SFwoHaXRlbV9pZBgBIAEoCVIGaXRlbUlkEh0KCnNlc3Npb25faWQYAiABKA'
    'lSCXNlc3Npb25JZBIaCghwb3NpdGlvbhgDIAEoA1IIcG9zaXRpb24SEgoEdGV4dBgEIAEoCVIE'
    'dGV4dBI7CgthdHRhY2htZW50cxgFIAMoCzIZLmNvbmR1aXQudjMuQXR0YWNobWVudFJlZlILYX'
    'R0YWNobWVudHMSPAoLY29uZmlnX21vZGUYBiABKA4yGy5jb25kdWl0LnYzLlF1ZXVlQ29uZmln'
    'TW9kZVIKY29uZmlnTW9kZRJCCg9jb25maWdfc25hcHNob3QYByABKAsyGS5jb25kdWl0LnYzLl'
    'Nlc3Npb25Db25maWdSDmNvbmZpZ1NuYXBzaG90EioKEXBpbm5lZF9hY2NvdW50X2lkGAggASgJ'
    'Ug9waW5uZWRBY2NvdW50SWQSMAoFc3RhdGUYCSABKA4yGi5jb25kdWl0LnYzLlF1ZXVlSXRlbV'
    'N0YXRlUgVzdGF0ZRIXCgd0dXJuX2lkGAogASgJUgZ0dXJuSWQSKgoRY3JlYXRlZF9ieV9kZXZp'
    'Y2UYCyABKAlSD2NyZWF0ZWRCeURldmljZRIiCg1jcmVhdGVkX2F0X21zGAwgASgDUgtjcmVhdG'
    'VkQXRNcxIiCg11cGRhdGVkX2F0X21zGA0gASgDUgt1cGRhdGVkQXRNcxIiCg1mbHVzaF9vbl9p'
    'ZGxlGA4gASgIUgtmbHVzaE9uSWRsZQ==');

@$core.Deprecated('Use queueStateDescriptor instead')
const QueueState$json = {
  '1': 'QueueState',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {
      '1': 'items',
      '3': 2,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.QueueItem',
      '10': 'items'
    },
    {'1': 'paused', '3': 3, '4': 1, '5': 8, '10': 'paused'},
    {'1': 'paused_reason', '3': 4, '4': 1, '5': 9, '10': 'pausedReason'},
    {'1': 'version', '3': 5, '4': 1, '5': 4, '10': 'version'},
  ],
};

/// Descriptor for `QueueState`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List queueStateDescriptor = $convert.base64Decode(
    'CgpRdWV1ZVN0YXRlEh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZBIrCgVpdGVtcxgCIA'
    'MoCzIVLmNvbmR1aXQudjMuUXVldWVJdGVtUgVpdGVtcxIWCgZwYXVzZWQYAyABKAhSBnBhdXNl'
    'ZBIjCg1wYXVzZWRfcmVhc29uGAQgASgJUgxwYXVzZWRSZWFzb24SGAoHdmVyc2lvbhgFIAEoBF'
    'IHdmVyc2lvbg==');

@$core.Deprecated('Use sessionDraftDescriptor instead')
const SessionDraft$json = {
  '1': 'SessionDraft',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'text', '3': 2, '4': 1, '5': 9, '10': 'text'},
    {
      '1': 'attachments',
      '3': 3,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.AttachmentRef',
      '10': 'attachments'
    },
    {'1': 'rev', '3': 4, '4': 1, '5': 4, '10': 'rev'},
    {'1': 'updated_by_device', '3': 5, '4': 1, '5': 9, '10': 'updatedByDevice'},
    {'1': 'updated_at_ms', '3': 6, '4': 1, '5': 3, '10': 'updatedAtMs'},
  ],
};

/// Descriptor for `SessionDraft`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionDraftDescriptor = $convert.base64Decode(
    'CgxTZXNzaW9uRHJhZnQSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklkEhIKBHRleHQYAi'
    'ABKAlSBHRleHQSOwoLYXR0YWNobWVudHMYAyADKAsyGS5jb25kdWl0LnYzLkF0dGFjaG1lbnRS'
    'ZWZSC2F0dGFjaG1lbnRzEhAKA3JldhgEIAEoBFIDcmV2EioKEXVwZGF0ZWRfYnlfZGV2aWNlGA'
    'UgASgJUg91cGRhdGVkQnlEZXZpY2USIgoNdXBkYXRlZF9hdF9tcxgGIAEoA1ILdXBkYXRlZEF0'
    'TXM=');

@$core.Deprecated('Use stepRetryInfoDescriptor instead')
const StepRetryInfo$json = {
  '1': 'StepRetryInfo',
  '2': [
    {'1': 'retrying_attempt', '3': 1, '4': 1, '5': 5, '10': 'retryingAttempt'},
    {'1': 'max_attempts', '3': 2, '4': 1, '5': 5, '10': 'maxAttempts'},
    {
      '1': 'recovered_attempts',
      '3': 3,
      '4': 1,
      '5': 5,
      '10': 'recoveredAttempts'
    },
    {'1': 'last_error', '3': 4, '4': 1, '5': 9, '10': 'lastError'},
    {'1': 'is_retrying', '3': 5, '4': 1, '5': 8, '10': 'isRetrying'},
  ],
};

/// Descriptor for `StepRetryInfo`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List stepRetryInfoDescriptor = $convert.base64Decode(
    'Cg1TdGVwUmV0cnlJbmZvEikKEHJldHJ5aW5nX2F0dGVtcHQYASABKAVSD3JldHJ5aW5nQXR0ZW'
    '1wdBIhCgxtYXhfYXR0ZW1wdHMYAiABKAVSC21heEF0dGVtcHRzEi0KEnJlY292ZXJlZF9hdHRl'
    'bXB0cxgDIAEoBVIRcmVjb3ZlcmVkQXR0ZW1wdHMSHQoKbGFzdF9lcnJvchgEIAEoCVIJbGFzdE'
    'Vycm9yEh8KC2lzX3JldHJ5aW5nGAUgASgIUgppc1JldHJ5aW5n');

@$core.Deprecated('Use accountSwitchedInfoDescriptor instead')
const AccountSwitchedInfo$json = {
  '1': 'AccountSwitchedInfo',
  '2': [
    {'1': 'from_account_id', '3': 1, '4': 1, '5': 9, '10': 'fromAccountId'},
    {'1': 'from_label', '3': 2, '4': 1, '5': 9, '10': 'fromLabel'},
    {'1': 'to_account_id', '3': 3, '4': 1, '5': 9, '10': 'toAccountId'},
    {'1': 'to_label', '3': 4, '4': 1, '5': 9, '10': 'toLabel'},
    {
      '1': 'mode',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.AccountSwitchMode',
      '10': 'mode'
    },
    {'1': 'port_attempted', '3': 6, '4': 1, '5': 8, '10': 'portAttempted'},
    {'1': 'port_result', '3': 7, '4': 1, '5': 9, '10': 'portResult'},
    {'1': 'handoff_summary', '3': 8, '4': 1, '5': 9, '10': 'handoffSummary'},
  ],
};

/// Descriptor for `AccountSwitchedInfo`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List accountSwitchedInfoDescriptor = $convert.base64Decode(
    'ChNBY2NvdW50U3dpdGNoZWRJbmZvEiYKD2Zyb21fYWNjb3VudF9pZBgBIAEoCVINZnJvbUFjY2'
    '91bnRJZBIdCgpmcm9tX2xhYmVsGAIgASgJUglmcm9tTGFiZWwSIgoNdG9fYWNjb3VudF9pZBgD'
    'IAEoCVILdG9BY2NvdW50SWQSGQoIdG9fbGFiZWwYBCABKAlSB3RvTGFiZWwSMQoEbW9kZRgFIA'
    'EoDjIdLmNvbmR1aXQudjMuQWNjb3VudFN3aXRjaE1vZGVSBG1vZGUSJQoOcG9ydF9hdHRlbXB0'
    'ZWQYBiABKAhSDXBvcnRBdHRlbXB0ZWQSHwoLcG9ydF9yZXN1bHQYByABKAlSCnBvcnRSZXN1bH'
    'QSJwoPaGFuZG9mZl9zdW1tYXJ5GAggASgJUg5oYW5kb2ZmU3VtbWFyeQ==');

@$core.Deprecated('Use toolCallDataDescriptor instead')
const ToolCallData$json = {
  '1': 'ToolCallData',
  '2': [
    {'1': 'tool_call_id', '3': 1, '4': 1, '5': 9, '10': 'toolCallId'},
    {'1': 'tool_name', '3': 2, '4': 1, '5': 9, '10': 'toolName'},
    {'1': 'args_json', '3': 3, '4': 1, '5': 9, '10': 'argsJson'},
    {'1': 'result_preview', '3': 4, '4': 1, '5': 9, '10': 'resultPreview'},
    {'1': 'result_blob_id', '3': 5, '4': 1, '5': 9, '10': 'resultBlobId'},
    {'1': 'truncated', '3': 6, '4': 1, '5': 8, '10': 'truncated'},
    {'1': 'error_message', '3': 7, '4': 1, '5': 9, '10': 'errorMessage'},
    {'1': 'duration_ms', '3': 8, '4': 1, '5': 3, '10': 'durationMs'},
  ],
};

/// Descriptor for `ToolCallData`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List toolCallDataDescriptor = $convert.base64Decode(
    'CgxUb29sQ2FsbERhdGESIAoMdG9vbF9jYWxsX2lkGAEgASgJUgp0b29sQ2FsbElkEhsKCXRvb2'
    'xfbmFtZRgCIAEoCVIIdG9vbE5hbWUSGwoJYXJnc19qc29uGAMgASgJUghhcmdzSnNvbhIlCg5y'
    'ZXN1bHRfcHJldmlldxgEIAEoCVINcmVzdWx0UHJldmlldxIkCg5yZXN1bHRfYmxvYl9pZBgFIA'
    'EoCVIMcmVzdWx0QmxvYklkEhwKCXRydW5jYXRlZBgGIAEoCFIJdHJ1bmNhdGVkEiMKDWVycm9y'
    'X21lc3NhZ2UYByABKAlSDGVycm9yTWVzc2FnZRIfCgtkdXJhdGlvbl9tcxgIIAEoA1IKZHVyYX'
    'Rpb25Ncw==');

@$core.Deprecated('Use fileDiffDataDescriptor instead')
const FileDiffData$json = {
  '1': 'FileDiffData',
  '2': [
    {'1': 'file_path', '3': 1, '4': 1, '5': 9, '10': 'filePath'},
    {
      '1': 'change_type',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.FileChangeType',
      '10': 'changeType'
    },
    {'1': 'old_path', '3': 3, '4': 1, '5': 9, '10': 'oldPath'},
    {'1': 'unified_diff', '3': 4, '4': 1, '5': 9, '10': 'unifiedDiff'},
    {'1': 'additions', '3': 5, '4': 1, '5': 5, '10': 'additions'},
    {'1': 'deletions', '3': 6, '4': 1, '5': 5, '10': 'deletions'},
    {'1': 'truncated', '3': 7, '4': 1, '5': 8, '10': 'truncated'},
    {'1': 'full_blob_id', '3': 8, '4': 1, '5': 9, '10': 'fullBlobId'},
  ],
};

/// Descriptor for `FileDiffData`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List fileDiffDataDescriptor = $convert.base64Decode(
    'CgxGaWxlRGlmZkRhdGESGwoJZmlsZV9wYXRoGAEgASgJUghmaWxlUGF0aBI7CgtjaGFuZ2VfdH'
    'lwZRgCIAEoDjIaLmNvbmR1aXQudjMuRmlsZUNoYW5nZVR5cGVSCmNoYW5nZVR5cGUSGQoIb2xk'
    'X3BhdGgYAyABKAlSB29sZFBhdGgSIQoMdW5pZmllZF9kaWZmGAQgASgJUgt1bmlmaWVkRGlmZh'
    'IcCglhZGRpdGlvbnMYBSABKAVSCWFkZGl0aW9ucxIcCglkZWxldGlvbnMYBiABKAVSCWRlbGV0'
    'aW9ucxIcCgl0cnVuY2F0ZWQYByABKAhSCXRydW5jYXRlZBIgCgxmdWxsX2Jsb2JfaWQYCCABKA'
    'lSCmZ1bGxCbG9iSWQ=');

@$core.Deprecated('Use terminalOutputDataDescriptor instead')
const TerminalOutputData$json = {
  '1': 'TerminalOutputData',
  '2': [
    {'1': 'command_line', '3': 1, '4': 1, '5': 9, '10': 'commandLine'},
    {'1': 'cwd', '3': 2, '4': 1, '5': 9, '10': 'cwd'},
    {
      '1': 'exit_code',
      '3': 3,
      '4': 1,
      '5': 5,
      '9': 0,
      '10': 'exitCode',
      '17': true
    },
    {'1': 'chunk_text', '3': 4, '4': 1, '5': 9, '10': 'chunkText'},
    {'1': 'is_ansi', '3': 5, '4': 1, '5': 8, '10': 'isAnsi'},
    {'1': 'truncated', '3': 6, '4': 1, '5': 8, '10': 'truncated'},
    {'1': 'full_blob_id', '3': 7, '4': 1, '5': 9, '10': 'fullBlobId'},
  ],
  '8': [
    {'1': '_exit_code'},
  ],
};

/// Descriptor for `TerminalOutputData`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List terminalOutputDataDescriptor = $convert.base64Decode(
    'ChJUZXJtaW5hbE91dHB1dERhdGESIQoMY29tbWFuZF9saW5lGAEgASgJUgtjb21tYW5kTGluZR'
    'IQCgNjd2QYAiABKAlSA2N3ZBIgCglleGl0X2NvZGUYAyABKAVIAFIIZXhpdENvZGWIAQESHQoK'
    'Y2h1bmtfdGV4dBgEIAEoCVIJY2h1bmtUZXh0EhcKB2lzX2Fuc2kYBSABKAhSBmlzQW5zaRIcCg'
    'l0cnVuY2F0ZWQYBiABKAhSCXRydW5jYXRlZBIgCgxmdWxsX2Jsb2JfaWQYByABKAlSCmZ1bGxC'
    'bG9iSWRCDAoKX2V4aXRfY29kZQ==');

@$core.Deprecated('Use artifactDataDescriptor instead')
const ArtifactData$json = {
  '1': 'ArtifactData',
  '2': [
    {'1': 'artifact_id', '3': 1, '4': 1, '5': 9, '10': 'artifactId'},
    {'1': 'title', '3': 2, '4': 1, '5': 9, '10': 'title'},
    {'1': 'mime_type', '3': 3, '4': 1, '5': 9, '10': 'mimeType'},
    {'1': 'relative_path', '3': 4, '4': 1, '5': 9, '10': 'relativePath'},
    {'1': 'preview_text', '3': 5, '4': 1, '5': 9, '10': 'previewText'},
    {'1': 'blob_id', '3': 6, '4': 1, '5': 9, '10': 'blobId'},
    {'1': 'size_bytes', '3': 7, '4': 1, '5': 4, '10': 'sizeBytes'},
    {
      '1': 'rendered_svg_blob_id',
      '3': 8,
      '4': 1,
      '5': 9,
      '10': 'renderedSvgBlobId'
    },
  ],
};

/// Descriptor for `ArtifactData`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List artifactDataDescriptor = $convert.base64Decode(
    'CgxBcnRpZmFjdERhdGESHwoLYXJ0aWZhY3RfaWQYASABKAlSCmFydGlmYWN0SWQSFAoFdGl0bG'
    'UYAiABKAlSBXRpdGxlEhsKCW1pbWVfdHlwZRgDIAEoCVIIbWltZVR5cGUSIwoNcmVsYXRpdmVf'
    'cGF0aBgEIAEoCVIMcmVsYXRpdmVQYXRoEiEKDHByZXZpZXdfdGV4dBgFIAEoCVILcHJldmlld1'
    'RleHQSFwoHYmxvYl9pZBgGIAEoCVIGYmxvYklkEh0KCnNpemVfYnl0ZXMYByABKARSCXNpemVC'
    'eXRlcxIvChRyZW5kZXJlZF9zdmdfYmxvYl9pZBgIIAEoCVIRcmVuZGVyZWRTdmdCbG9iSWQ=');

@$core.Deprecated('Use subagentSpawnDataDescriptor instead')
const SubagentSpawnData$json = {
  '1': 'SubagentSpawnData',
  '2': [
    {'1': 'child_session_id', '3': 1, '4': 1, '5': 9, '10': 'childSessionId'},
    {'1': 'child_agent_id', '3': 2, '4': 1, '5': 9, '10': 'childAgentId'},
    {'1': 'role_name', '3': 3, '4': 1, '5': 9, '10': 'roleName'},
    {'1': 'task_summary', '3': 4, '4': 1, '5': 9, '10': 'taskSummary'},
    {
      '1': 'child_phase',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.SessionPhase',
      '10': 'childPhase'
    },
  ],
};

/// Descriptor for `SubagentSpawnData`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List subagentSpawnDataDescriptor = $convert.base64Decode(
    'ChFTdWJhZ2VudFNwYXduRGF0YRIoChBjaGlsZF9zZXNzaW9uX2lkGAEgASgJUg5jaGlsZFNlc3'
    'Npb25JZBIkCg5jaGlsZF9hZ2VudF9pZBgCIAEoCVIMY2hpbGRBZ2VudElkEhsKCXJvbGVfbmFt'
    'ZRgDIAEoCVIIcm9sZU5hbWUSIQoMdGFza19zdW1tYXJ5GAQgASgJUgt0YXNrU3VtbWFyeRI5Cg'
    'tjaGlsZF9waGFzZRgFIAEoDjIYLmNvbmR1aXQudjMuU2Vzc2lvblBoYXNlUgpjaGlsZFBoYXNl');

@$core.Deprecated('Use itemDescriptor instead')
const Item$json = {
  '1': 'Item',
  '2': [
    {'1': 'item_id', '3': 1, '4': 1, '5': 9, '10': 'itemId'},
    {'1': 'turn_id', '3': 2, '4': 1, '5': 9, '10': 'turnId'},
    {'1': 'step_id', '3': 3, '4': 1, '5': 9, '10': 'stepId'},
    {
      '1': 'kind',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.ItemKind',
      '10': 'kind'
    },
    {
      '1': 'status',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.ItemStatus',
      '10': 'status'
    },
    {'1': 'text', '3': 6, '4': 1, '5': 9, '10': 'text'},
    {
      '1': 'tool_call',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ToolCallData',
      '10': 'toolCall'
    },
    {
      '1': 'file_diff',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.FileDiffData',
      '10': 'fileDiff'
    },
    {
      '1': 'terminal',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.TerminalOutputData',
      '10': 'terminal'
    },
    {
      '1': 'artifact',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ArtifactData',
      '10': 'artifact'
    },
    {
      '1': 'subagent',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SubagentSpawnData',
      '10': 'subagent'
    },
    {'1': 'started_at_ms', '3': 12, '4': 1, '5': 3, '10': 'startedAtMs'},
    {'1': 'updated_at_ms', '3': 13, '4': 1, '5': 3, '10': 'updatedAtMs'},
    {'1': 'last_seq', '3': 14, '4': 1, '5': 4, '10': 'lastSeq'},
    {
      '1': 'attachments',
      '3': 15,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.AttachmentRef',
      '10': 'attachments'
    },
    {
      '1': 'retry_info',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.StepRetryInfo',
      '10': 'retryInfo'
    },
    {
      '1': 'account_switched',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AccountSwitchedInfo',
      '10': 'accountSwitched'
    },
  ],
};

/// Descriptor for `Item`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List itemDescriptor = $convert.base64Decode(
    'CgRJdGVtEhcKB2l0ZW1faWQYASABKAlSBml0ZW1JZBIXCgd0dXJuX2lkGAIgASgJUgZ0dXJuSW'
    'QSFwoHc3RlcF9pZBgDIAEoCVIGc3RlcElkEigKBGtpbmQYBCABKA4yFC5jb25kdWl0LnYzLkl0'
    'ZW1LaW5kUgRraW5kEi4KBnN0YXR1cxgFIAEoDjIWLmNvbmR1aXQudjMuSXRlbVN0YXR1c1IGc3'
    'RhdHVzEhIKBHRleHQYBiABKAlSBHRleHQSNQoJdG9vbF9jYWxsGAcgASgLMhguY29uZHVpdC52'
    'My5Ub29sQ2FsbERhdGFSCHRvb2xDYWxsEjUKCWZpbGVfZGlmZhgIIAEoCzIYLmNvbmR1aXQudj'
    'MuRmlsZURpZmZEYXRhUghmaWxlRGlmZhI6Cgh0ZXJtaW5hbBgJIAEoCzIeLmNvbmR1aXQudjMu'
    'VGVybWluYWxPdXRwdXREYXRhUgh0ZXJtaW5hbBI0CghhcnRpZmFjdBgKIAEoCzIYLmNvbmR1aX'
    'QudjMuQXJ0aWZhY3REYXRhUghhcnRpZmFjdBI5CghzdWJhZ2VudBgLIAEoCzIdLmNvbmR1aXQu'
    'djMuU3ViYWdlbnRTcGF3bkRhdGFSCHN1YmFnZW50EiIKDXN0YXJ0ZWRfYXRfbXMYDCABKANSC3'
    'N0YXJ0ZWRBdE1zEiIKDXVwZGF0ZWRfYXRfbXMYDSABKANSC3VwZGF0ZWRBdE1zEhkKCGxhc3Rf'
    'c2VxGA4gASgEUgdsYXN0U2VxEjsKC2F0dGFjaG1lbnRzGA8gAygLMhkuY29uZHVpdC52My5BdH'
    'RhY2htZW50UmVmUgthdHRhY2htZW50cxI4CgpyZXRyeV9pbmZvGBAgASgLMhkuY29uZHVpdC52'
    'My5TdGVwUmV0cnlJbmZvUglyZXRyeUluZm8SSgoQYWNjb3VudF9zd2l0Y2hlZBgRIAEoCzIfLm'
    'NvbmR1aXQudjMuQWNjb3VudFN3aXRjaGVkSW5mb1IPYWNjb3VudFN3aXRjaGVk');

@$core.Deprecated('Use turnStartedEventDescriptor instead')
const TurnStartedEvent$json = {
  '1': 'TurnStartedEvent',
  '2': [
    {'1': 'turn_id', '3': 1, '4': 1, '5': 9, '10': 'turnId'},
    {'1': 'account_id', '3': 2, '4': 1, '5': 9, '10': 'accountId'},
    {'1': 'prompt_preview', '3': 3, '4': 1, '5': 9, '10': 'promptPreview'},
  ],
};

/// Descriptor for `TurnStartedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List turnStartedEventDescriptor = $convert.base64Decode(
    'ChBUdXJuU3RhcnRlZEV2ZW50EhcKB3R1cm5faWQYASABKAlSBnR1cm5JZBIdCgphY2NvdW50X2'
    'lkGAIgASgJUglhY2NvdW50SWQSJQoOcHJvbXB0X3ByZXZpZXcYAyABKAlSDXByb21wdFByZXZp'
    'ZXc=');

@$core.Deprecated('Use turnCompletedEventDescriptor instead')
const TurnCompletedEvent$json = {
  '1': 'TurnCompletedEvent',
  '2': [
    {'1': 'turn_id', '3': 1, '4': 1, '5': 9, '10': 'turnId'},
    {'1': 'outcome', '3': 2, '4': 1, '5': 9, '10': 'outcome'},
    {'1': 'error_class', '3': 3, '4': 1, '5': 9, '10': 'errorClass'},
    {'1': 'error_message', '3': 4, '4': 1, '5': 9, '10': 'errorMessage'},
    {
      '1': 'usage',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.UsageMetrics',
      '10': 'usage'
    },
  ],
};

/// Descriptor for `TurnCompletedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List turnCompletedEventDescriptor = $convert.base64Decode(
    'ChJUdXJuQ29tcGxldGVkRXZlbnQSFwoHdHVybl9pZBgBIAEoCVIGdHVybklkEhgKB291dGNvbW'
    'UYAiABKAlSB291dGNvbWUSHwoLZXJyb3JfY2xhc3MYAyABKAlSCmVycm9yQ2xhc3MSIwoNZXJy'
    'b3JfbWVzc2FnZRgEIAEoCVIMZXJyb3JNZXNzYWdlEi4KBXVzYWdlGAUgASgLMhguY29uZHVpdC'
    '52My5Vc2FnZU1ldHJpY3NSBXVzYWdl');

@$core.Deprecated('Use itemUpsertEventDescriptor instead')
const ItemUpsertEvent$json = {
  '1': 'ItemUpsertEvent',
  '2': [
    {
      '1': 'item',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.Item',
      '10': 'item'
    },
  ],
};

/// Descriptor for `ItemUpsertEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List itemUpsertEventDescriptor = $convert.base64Decode(
    'Cg9JdGVtVXBzZXJ0RXZlbnQSJAoEaXRlbRgBIAEoCzIQLmNvbmR1aXQudjMuSXRlbVIEaXRlbQ'
    '==');

@$core.Deprecated('Use itemDeltaEventDescriptor instead')
const ItemDeltaEvent$json = {
  '1': 'ItemDeltaEvent',
  '2': [
    {'1': 'item_id', '3': 1, '4': 1, '5': 9, '10': 'itemId'},
    {
      '1': 'kind',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.ItemKind',
      '10': 'kind'
    },
    {'1': 'text_delta', '3': 3, '4': 1, '5': 9, '10': 'textDelta'},
    {'1': 'terminal_chunk', '3': 4, '4': 1, '5': 9, '10': 'terminalChunk'},
    {'1': 'chunk_index', '3': 5, '4': 1, '5': 13, '10': 'chunkIndex'},
    {'1': 'is_batched', '3': 6, '4': 1, '5': 8, '10': 'isBatched'},
  ],
};

/// Descriptor for `ItemDeltaEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List itemDeltaEventDescriptor = $convert.base64Decode(
    'Cg5JdGVtRGVsdGFFdmVudBIXCgdpdGVtX2lkGAEgASgJUgZpdGVtSWQSKAoEa2luZBgCIAEoDj'
    'IULmNvbmR1aXQudjMuSXRlbUtpbmRSBGtpbmQSHQoKdGV4dF9kZWx0YRgDIAEoCVIJdGV4dERl'
    'bHRhEiUKDnRlcm1pbmFsX2NodW5rGAQgASgJUg10ZXJtaW5hbENodW5rEh8KC2NodW5rX2luZG'
    'V4GAUgASgNUgpjaHVua0luZGV4Eh0KCmlzX2JhdGNoZWQYBiABKAhSCWlzQmF0Y2hlZA==');

@$core.Deprecated('Use approvalRequestedEventDescriptor instead')
const ApprovalRequestedEvent$json = {
  '1': 'ApprovalRequestedEvent',
  '2': [
    {
      '1': 'approval',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.Approval',
      '10': 'approval'
    },
  ],
};

/// Descriptor for `ApprovalRequestedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List approvalRequestedEventDescriptor =
    $convert.base64Decode(
        'ChZBcHByb3ZhbFJlcXVlc3RlZEV2ZW50EjAKCGFwcHJvdmFsGAEgASgLMhQuY29uZHVpdC52My'
        '5BcHByb3ZhbFIIYXBwcm92YWw=');

@$core.Deprecated('Use approvalResolvedEventDescriptor instead')
const ApprovalResolvedEvent$json = {
  '1': 'ApprovalResolvedEvent',
  '2': [
    {
      '1': 'approval',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.Approval',
      '10': 'approval'
    },
  ],
};

/// Descriptor for `ApprovalResolvedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List approvalResolvedEventDescriptor = $convert.base64Decode(
    'ChVBcHByb3ZhbFJlc29sdmVkRXZlbnQSMAoIYXBwcm92YWwYASABKAsyFC5jb25kdWl0LnYzLk'
    'FwcHJvdmFsUghhcHByb3ZhbA==');

@$core.Deprecated('Use sessionDetailPatchDescriptor instead')
const SessionDetailPatch$json = {
  '1': 'SessionDetailPatch',
  '2': [
    {
      '1': 'detail',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionDetail',
      '10': 'detail'
    },
    {
      '1': 'queue',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.QueueState',
      '10': 'queue'
    },
    {
      '1': 'draft',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionDraft',
      '10': 'draft'
    },
    {
      '1': 'config',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionConfig',
      '10': 'config'
    },
    {
      '1': 'pending_account_switch',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.PendingAccountSwitch',
      '10': 'pendingAccountSwitch'
    },
    {
      '1': 'pending_account_switch_cleared',
      '3': 6,
      '4': 1,
      '5': 8,
      '10': 'pendingAccountSwitchCleared'
    },
    {
      '1': 'runs',
      '3': 7,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.RunInfo',
      '10': 'runs'
    },
    {'1': 'replace_runs', '3': 8, '4': 1, '5': 8, '10': 'replaceRuns'},
    {
      '1': 'capabilities',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.Capabilities',
      '10': 'capabilities'
    },
    {
      '1': 'active_account_id',
      '3': 10,
      '4': 1,
      '5': 9,
      '10': 'activeAccountId'
    },
    {
      '1': 'context_usage',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ContextUsageSnapshot',
      '10': 'contextUsage'
    },
    {
      '1': 'subagent_graph',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SubagentGraph',
      '10': 'subagentGraph'
    },
  ],
};

/// Descriptor for `SessionDetailPatch`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionDetailPatchDescriptor = $convert.base64Decode(
    'ChJTZXNzaW9uRGV0YWlsUGF0Y2gSMQoGZGV0YWlsGAEgASgLMhkuY29uZHVpdC52My5TZXNzaW'
    '9uRGV0YWlsUgZkZXRhaWwSLAoFcXVldWUYAiABKAsyFi5jb25kdWl0LnYzLlF1ZXVlU3RhdGVS'
    'BXF1ZXVlEi4KBWRyYWZ0GAMgASgLMhguY29uZHVpdC52My5TZXNzaW9uRHJhZnRSBWRyYWZ0Ej'
    'EKBmNvbmZpZxgEIAEoCzIZLmNvbmR1aXQudjMuU2Vzc2lvbkNvbmZpZ1IGY29uZmlnElYKFnBl'
    'bmRpbmdfYWNjb3VudF9zd2l0Y2gYBSABKAsyIC5jb25kdWl0LnYzLlBlbmRpbmdBY2NvdW50U3'
    'dpdGNoUhRwZW5kaW5nQWNjb3VudFN3aXRjaBJDCh5wZW5kaW5nX2FjY291bnRfc3dpdGNoX2Ns'
    'ZWFyZWQYBiABKAhSG3BlbmRpbmdBY2NvdW50U3dpdGNoQ2xlYXJlZBInCgRydW5zGAcgAygLMh'
    'MuY29uZHVpdC52My5SdW5JbmZvUgRydW5zEiEKDHJlcGxhY2VfcnVucxgIIAEoCFILcmVwbGFj'
    'ZVJ1bnMSPAoMY2FwYWJpbGl0aWVzGAkgASgLMhguY29uZHVpdC52My5DYXBhYmlsaXRpZXNSDG'
    'NhcGFiaWxpdGllcxIqChFhY3RpdmVfYWNjb3VudF9pZBgKIAEoCVIPYWN0aXZlQWNjb3VudElk'
    'EkUKDWNvbnRleHRfdXNhZ2UYCyABKAsyIC5jb25kdWl0LnYzLkNvbnRleHRVc2FnZVNuYXBzaG'
    '90Ugxjb250ZXh0VXNhZ2USQAoOc3ViYWdlbnRfZ3JhcGgYDCABKAsyGS5jb25kdWl0LnYzLlN1'
    'YmFnZW50R3JhcGhSDXN1YmFnZW50R3JhcGg=');

@$core.Deprecated('Use extensionEventDescriptor instead')
const ExtensionEvent$json = {
  '1': 'ExtensionEvent',
  '2': [
    {'1': 'namespace', '3': 1, '4': 1, '5': 9, '10': 'namespace'},
    {'1': 'event_name', '3': 2, '4': 1, '5': 9, '10': 'eventName'},
    {'1': 'payload_json', '3': 3, '4': 1, '5': 9, '10': 'payloadJson'},
    {
      '1': 'fallback_markdown',
      '3': 4,
      '4': 1,
      '5': 9,
      '10': 'fallbackMarkdown'
    },
  ],
};

/// Descriptor for `ExtensionEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List extensionEventDescriptor = $convert.base64Decode(
    'Cg5FeHRlbnNpb25FdmVudBIcCgluYW1lc3BhY2UYASABKAlSCW5hbWVzcGFjZRIdCgpldmVudF'
    '9uYW1lGAIgASgJUglldmVudE5hbWUSIQoMcGF5bG9hZF9qc29uGAMgASgJUgtwYXlsb2FkSnNv'
    'bhIrChFmYWxsYmFja19tYXJrZG93bhgEIAEoCVIQZmFsbGJhY2tNYXJrZG93bg==');

@$core.Deprecated('Use sessionEventDescriptor instead')
const SessionEvent$json = {
  '1': 'SessionEvent',
  '2': [
    {'1': 'schema_version', '3': 1, '4': 1, '5': 13, '10': 'schemaVersion'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'seq', '3': 3, '4': 1, '5': 4, '10': 'seq'},
    {'1': 'ts_ms', '3': 4, '4': 1, '5': 3, '10': 'tsMs'},
    {'1': 'turn_id', '3': 5, '4': 1, '5': 9, '10': 'turnId'},
    {'1': 'step_id', '3': 6, '4': 1, '5': 9, '10': 'stepId'},
    {'1': 'item_id', '3': 7, '4': 1, '5': 9, '10': 'itemId'},
    {
      '1': 'turn_started',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.TurnStartedEvent',
      '9': 0,
      '10': 'turnStarted'
    },
    {
      '1': 'turn_completed',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.TurnCompletedEvent',
      '9': 0,
      '10': 'turnCompleted'
    },
    {
      '1': 'item_upsert',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ItemUpsertEvent',
      '9': 0,
      '10': 'itemUpsert'
    },
    {
      '1': 'item_delta',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ItemDeltaEvent',
      '9': 0,
      '10': 'itemDelta'
    },
    {
      '1': 'approval_requested',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ApprovalRequestedEvent',
      '9': 0,
      '10': 'approvalRequested'
    },
    {
      '1': 'approval_resolved',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ApprovalResolvedEvent',
      '9': 0,
      '10': 'approvalResolved'
    },
    {
      '1': 'detail_patch',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionDetailPatch',
      '9': 0,
      '10': 'detailPatch'
    },
    {
      '1': 'vendor_extension',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ExtensionEvent',
      '9': 0,
      '10': 'vendorExtension'
    },
  ],
  '8': [
    {'1': 'payload'},
  ],
};

/// Descriptor for `SessionEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionEventDescriptor = $convert.base64Decode(
    'CgxTZXNzaW9uRXZlbnQSJQoOc2NoZW1hX3ZlcnNpb24YASABKA1SDXNjaGVtYVZlcnNpb24SHQ'
    'oKc2Vzc2lvbl9pZBgCIAEoCVIJc2Vzc2lvbklkEhAKA3NlcRgDIAEoBFIDc2VxEhMKBXRzX21z'
    'GAQgASgDUgR0c01zEhcKB3R1cm5faWQYBSABKAlSBnR1cm5JZBIXCgdzdGVwX2lkGAYgASgJUg'
    'ZzdGVwSWQSFwoHaXRlbV9pZBgHIAEoCVIGaXRlbUlkEkEKDHR1cm5fc3RhcnRlZBgKIAEoCzIc'
    'LmNvbmR1aXQudjMuVHVyblN0YXJ0ZWRFdmVudEgAUgt0dXJuU3RhcnRlZBJHCg50dXJuX2NvbX'
    'BsZXRlZBgLIAEoCzIeLmNvbmR1aXQudjMuVHVybkNvbXBsZXRlZEV2ZW50SABSDXR1cm5Db21w'
    'bGV0ZWQSPgoLaXRlbV91cHNlcnQYDCABKAsyGy5jb25kdWl0LnYzLkl0ZW1VcHNlcnRFdmVudE'
    'gAUgppdGVtVXBzZXJ0EjsKCml0ZW1fZGVsdGEYDSABKAsyGi5jb25kdWl0LnYzLkl0ZW1EZWx0'
    'YUV2ZW50SABSCWl0ZW1EZWx0YRJTChJhcHByb3ZhbF9yZXF1ZXN0ZWQYDiABKAsyIi5jb25kdW'
    'l0LnYzLkFwcHJvdmFsUmVxdWVzdGVkRXZlbnRIAFIRYXBwcm92YWxSZXF1ZXN0ZWQSUAoRYXBw'
    'cm92YWxfcmVzb2x2ZWQYDyABKAsyIS5jb25kdWl0LnYzLkFwcHJvdmFsUmVzb2x2ZWRFdmVudE'
    'gAUhBhcHByb3ZhbFJlc29sdmVkEkMKDGRldGFpbF9wYXRjaBgQIAEoCzIeLmNvbmR1aXQudjMu'
    'U2Vzc2lvbkRldGFpbFBhdGNoSABSC2RldGFpbFBhdGNoEkcKEHZlbmRvcl9leHRlbnNpb24YES'
    'ABKAsyGi5jb25kdWl0LnYzLkV4dGVuc2lvbkV2ZW50SABSD3ZlbmRvckV4dGVuc2lvbkIJCgdw'
    'YXlsb2Fk');

@$core.Deprecated('Use sessionSnapshotDescriptor instead')
const SessionSnapshot$json = {
  '1': 'SessionSnapshot',
  '2': [
    {
      '1': 'detail',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionDetail',
      '10': 'detail'
    },
    {'1': 'snapshot_seq', '3': 2, '4': 1, '5': 4, '10': 'snapshotSeq'},
    {
      '1': 'items',
      '3': 3,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.Item',
      '10': 'items'
    },
    {
      '1': 'pending_approvals',
      '3': 4,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.Approval',
      '10': 'pendingApprovals'
    },
    {
      '1': 'queue',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.QueueState',
      '10': 'queue'
    },
    {
      '1': 'draft',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionDraft',
      '10': 'draft'
    },
    {
      '1': 'subagent_graph',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SubagentGraph',
      '10': 'subagentGraph'
    },
    {'1': 'generated_at_ms', '3': 8, '4': 1, '5': 3, '10': 'generatedAtMs'},
  ],
};

/// Descriptor for `SessionSnapshot`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionSnapshotDescriptor = $convert.base64Decode(
    'Cg9TZXNzaW9uU25hcHNob3QSMQoGZGV0YWlsGAEgASgLMhkuY29uZHVpdC52My5TZXNzaW9uRG'
    'V0YWlsUgZkZXRhaWwSIQoMc25hcHNob3Rfc2VxGAIgASgEUgtzbmFwc2hvdFNlcRImCgVpdGVt'
    'cxgDIAMoCzIQLmNvbmR1aXQudjMuSXRlbVIFaXRlbXMSQQoRcGVuZGluZ19hcHByb3ZhbHMYBC'
    'ADKAsyFC5jb25kdWl0LnYzLkFwcHJvdmFsUhBwZW5kaW5nQXBwcm92YWxzEiwKBXF1ZXVlGAUg'
    'ASgLMhYuY29uZHVpdC52My5RdWV1ZVN0YXRlUgVxdWV1ZRIuCgVkcmFmdBgGIAEoCzIYLmNvbm'
    'R1aXQudjMuU2Vzc2lvbkRyYWZ0UgVkcmFmdBJACg5zdWJhZ2VudF9ncmFwaBgHIAEoCzIZLmNv'
    'bmR1aXQudjMuU3ViYWdlbnRHcmFwaFINc3ViYWdlbnRHcmFwaBImCg9nZW5lcmF0ZWRfYXRfbX'
    'MYCCABKANSDWdlbmVyYXRlZEF0TXM=');

@$core.Deprecated('Use replayCompleteDescriptor instead')
const ReplayComplete$json = {
  '1': 'ReplayComplete',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'replay_to_seq', '3': 2, '4': 1, '5': 4, '10': 'replayToSeq'},
  ],
};

/// Descriptor for `ReplayComplete`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List replayCompleteDescriptor = $convert.base64Decode(
    'Cg5SZXBsYXlDb21wbGV0ZRIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQSIgoNcmVwbG'
    'F5X3RvX3NlcRgCIAEoBFILcmVwbGF5VG9TZXE=');

@$core.Deprecated('Use eventAckDescriptor instead')
const EventAck$json = {
  '1': 'EventAck',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'acked_seq', '3': 2, '4': 1, '5': 4, '10': 'ackedSeq'},
    {'1': 'host_epoch', '3': 3, '4': 1, '5': 9, '10': 'hostEpoch'},
    {'1': 'host_acked_rev', '3': 4, '4': 1, '5': 4, '10': 'hostAckedRev'},
  ],
};

/// Descriptor for `EventAck`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List eventAckDescriptor = $convert.base64Decode(
    'CghFdmVudEFjaxIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQSGwoJYWNrZWRfc2VxGA'
    'IgASgEUghhY2tlZFNlcRIdCgpob3N0X2Vwb2NoGAMgASgJUglob3N0RXBvY2gSJAoOaG9zdF9h'
    'Y2tlZF9yZXYYBCABKARSDGhvc3RBY2tlZFJldg==');

@$core.Deprecated('Use hostResumeDescriptor instead')
const HostResume$json = {
  '1': 'HostResume',
  '2': [
    {'1': 'host_epoch', '3': 1, '4': 1, '5': 9, '10': 'hostEpoch'},
    {'1': 'after_rev', '3': 2, '4': 1, '5': 4, '10': 'afterRev'},
    {'1': 'include_archived', '3': 3, '4': 1, '5': 8, '10': 'includeArchived'},
  ],
};

/// Descriptor for `HostResume`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List hostResumeDescriptor = $convert.base64Decode(
    'CgpIb3N0UmVzdW1lEh0KCmhvc3RfZXBvY2gYASABKAlSCWhvc3RFcG9jaBIbCglhZnRlcl9yZX'
    'YYAiABKARSCGFmdGVyUmV2EikKEGluY2x1ZGVfYXJjaGl2ZWQYAyABKAhSD2luY2x1ZGVBcmNo'
    'aXZlZA==');

@$core.Deprecated('Use directorySnapshotDescriptor instead')
const DirectorySnapshot$json = {
  '1': 'DirectorySnapshot',
  '2': [
    {'1': 'host_epoch', '3': 1, '4': 1, '5': 9, '10': 'hostEpoch'},
    {'1': 'rev', '3': 2, '4': 1, '5': 4, '10': 'rev'},
    {
      '1': 'sessions',
      '3': 3,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.SessionRow',
      '10': 'sessions'
    },
    {
      '1': 'workspaces',
      '3': 4,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.WorkspaceRow',
      '10': 'workspaces'
    },
    {
      '1': 'accounts',
      '3': 5,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.AccountRow',
      '10': 'accounts'
    },
    {
      '1': 'agents',
      '3': 6,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.AgentRow',
      '10': 'agents'
    },
    {
      '1': 'summary',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.HostSummary',
      '10': 'summary'
    },
    {
      '1': 'unread_notifications',
      '3': 8,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.HostNotification',
      '10': 'unreadNotifications'
    },
    {
      '1': 'automations',
      '3': 9,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.AutomationJob',
      '10': 'automations'
    },
    {'1': 'generated_at_ms', '3': 10, '4': 1, '5': 3, '10': 'generatedAtMs'},
    {
      '1': 'widget_secret',
      '3': 11,
      '4': 1,
      '5': 12,
      '8': {'3': true},
      '10': 'widgetSecret',
    },
  ],
};

/// Descriptor for `DirectorySnapshot`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List directorySnapshotDescriptor = $convert.base64Decode(
    'ChFEaXJlY3RvcnlTbmFwc2hvdBIdCgpob3N0X2Vwb2NoGAEgASgJUglob3N0RXBvY2gSEAoDcm'
    'V2GAIgASgEUgNyZXYSMgoIc2Vzc2lvbnMYAyADKAsyFi5jb25kdWl0LnYzLlNlc3Npb25Sb3dS'
    'CHNlc3Npb25zEjgKCndvcmtzcGFjZXMYBCADKAsyGC5jb25kdWl0LnYzLldvcmtzcGFjZVJvd1'
    'IKd29ya3NwYWNlcxIyCghhY2NvdW50cxgFIAMoCzIWLmNvbmR1aXQudjMuQWNjb3VudFJvd1II'
    'YWNjb3VudHMSLAoGYWdlbnRzGAYgAygLMhQuY29uZHVpdC52My5BZ2VudFJvd1IGYWdlbnRzEj'
    'EKB3N1bW1hcnkYByABKAsyFy5jb25kdWl0LnYzLkhvc3RTdW1tYXJ5UgdzdW1tYXJ5Ek8KFHVu'
    'cmVhZF9ub3RpZmljYXRpb25zGAggAygLMhwuY29uZHVpdC52My5Ib3N0Tm90aWZpY2F0aW9uUh'
    'N1bnJlYWROb3RpZmljYXRpb25zEjsKC2F1dG9tYXRpb25zGAkgAygLMhkuY29uZHVpdC52My5B'
    'dXRvbWF0aW9uSm9iUgthdXRvbWF0aW9ucxImCg9nZW5lcmF0ZWRfYXRfbXMYCiABKANSDWdlbm'
    'VyYXRlZEF0TXMSJwoNd2lkZ2V0X3NlY3JldBgLIAEoDEICGAFSDHdpZGdldFNlY3JldA==');

@$core.Deprecated('Use directoryPatchDescriptor instead')
const DirectoryPatch$json = {
  '1': 'DirectoryPatch',
  '2': [
    {
      '1': 'upserted_sessions',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.SessionRow',
      '10': 'upsertedSessions'
    },
    {
      '1': 'removed_session_ids',
      '3': 2,
      '4': 3,
      '5': 9,
      '10': 'removedSessionIds'
    },
    {
      '1': 'upserted_workspaces',
      '3': 3,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.WorkspaceRow',
      '10': 'upsertedWorkspaces'
    },
    {
      '1': 'removed_workspace_ids',
      '3': 4,
      '4': 3,
      '5': 9,
      '10': 'removedWorkspaceIds'
    },
  ],
};

/// Descriptor for `DirectoryPatch`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List directoryPatchDescriptor = $convert.base64Decode(
    'Cg5EaXJlY3RvcnlQYXRjaBJDChF1cHNlcnRlZF9zZXNzaW9ucxgBIAMoCzIWLmNvbmR1aXQudj'
    'MuU2Vzc2lvblJvd1IQdXBzZXJ0ZWRTZXNzaW9ucxIuChNyZW1vdmVkX3Nlc3Npb25faWRzGAIg'
    'AygJUhFyZW1vdmVkU2Vzc2lvbklkcxJJChN1cHNlcnRlZF93b3Jrc3BhY2VzGAMgAygLMhguY2'
    '9uZHVpdC52My5Xb3Jrc3BhY2VSb3dSEnVwc2VydGVkV29ya3NwYWNlcxIyChVyZW1vdmVkX3dv'
    'cmtzcGFjZV9pZHMYBCADKAlSE3JlbW92ZWRXb3Jrc3BhY2VJZHM=');

@$core.Deprecated('Use accountsPatchDescriptor instead')
const AccountsPatch$json = {
  '1': 'AccountsPatch',
  '2': [
    {
      '1': 'upserted_accounts',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.AccountRow',
      '10': 'upsertedAccounts'
    },
    {
      '1': 'removed_account_ids',
      '3': 2,
      '4': 3,
      '5': 9,
      '10': 'removedAccountIds'
    },
  ],
};

/// Descriptor for `AccountsPatch`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List accountsPatchDescriptor = $convert.base64Decode(
    'Cg1BY2NvdW50c1BhdGNoEkMKEXVwc2VydGVkX2FjY291bnRzGAEgAygLMhYuY29uZHVpdC52My'
    '5BY2NvdW50Um93UhB1cHNlcnRlZEFjY291bnRzEi4KE3JlbW92ZWRfYWNjb3VudF9pZHMYAiAD'
    'KAlSEXJlbW92ZWRBY2NvdW50SWRz');

@$core.Deprecated('Use agentsPatchDescriptor instead')
const AgentsPatch$json = {
  '1': 'AgentsPatch',
  '2': [
    {
      '1': 'upserted_agents',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.AgentRow',
      '10': 'upsertedAgents'
    },
  ],
};

/// Descriptor for `AgentsPatch`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List agentsPatchDescriptor = $convert.base64Decode(
    'CgtBZ2VudHNQYXRjaBI9Cg91cHNlcnRlZF9hZ2VudHMYASADKAsyFC5jb25kdWl0LnYzLkFnZW'
    '50Um93Ug51cHNlcnRlZEFnZW50cw==');

@$core.Deprecated('Use hostSummaryDescriptor instead')
const HostSummary$json = {
  '1': 'HostSummary',
  '2': [
    {'1': 'running_count', '3': 1, '4': 1, '5': 5, '10': 'runningCount'},
    {
      '1': 'waiting_approval_count',
      '3': 2,
      '4': 1,
      '5': 5,
      '10': 'waitingApprovalCount'
    },
    {'1': 'error_count', '3': 3, '4': 1, '5': 5, '10': 'errorCount'},
    {'1': 'queue_total', '3': 4, '4': 1, '5': 5, '10': 'queueTotal'},
    {
      '1': 'top_rows',
      '3': 5,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.SessionRow',
      '10': 'topRows'
    },
    {
      '1': 'quota_summary_line',
      '3': 6,
      '4': 1,
      '5': 9,
      '10': 'quotaSummaryLine'
    },
    {
      '1': 'accounts',
      '3': 7,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.AccountBrief',
      '10': 'accounts'
    },
    {'1': 'updated_at_ms', '3': 8, '4': 1, '5': 3, '10': 'updatedAtMs'},
  ],
};

/// Descriptor for `HostSummary`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List hostSummaryDescriptor = $convert.base64Decode(
    'CgtIb3N0U3VtbWFyeRIjCg1ydW5uaW5nX2NvdW50GAEgASgFUgxydW5uaW5nQ291bnQSNAoWd2'
    'FpdGluZ19hcHByb3ZhbF9jb3VudBgCIAEoBVIUd2FpdGluZ0FwcHJvdmFsQ291bnQSHwoLZXJy'
    'b3JfY291bnQYAyABKAVSCmVycm9yQ291bnQSHwoLcXVldWVfdG90YWwYBCABKAVSCnF1ZXVlVG'
    '90YWwSMQoIdG9wX3Jvd3MYBSADKAsyFi5jb25kdWl0LnYzLlNlc3Npb25Sb3dSB3RvcFJvd3MS'
    'LAoScXVvdGFfc3VtbWFyeV9saW5lGAYgASgJUhBxdW90YVN1bW1hcnlMaW5lEjQKCGFjY291bn'
    'RzGAcgAygLMhguY29uZHVpdC52My5BY2NvdW50QnJpZWZSCGFjY291bnRzEiIKDXVwZGF0ZWRf'
    'YXRfbXMYCCABKANSC3VwZGF0ZWRBdE1z');

@$core.Deprecated('Use hostNotificationDescriptor instead')
const HostNotification$json = {
  '1': 'HostNotification',
  '2': [
    {'1': 'notif_id', '3': 1, '4': 1, '5': 9, '10': 'notifId'},
    {
      '1': 'kind',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.NotificationKind',
      '10': 'kind'
    },
    {'1': 'session_id', '3': 3, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'title', '3': 4, '4': 1, '5': 9, '10': 'title'},
    {'1': 'body', '3': 5, '4': 1, '5': 9, '10': 'body'},
    {'1': 'collapse_key', '3': 6, '4': 1, '5': 9, '10': 'collapseKey'},
    {'1': 'high_priority', '3': 7, '4': 1, '5': 8, '10': 'highPriority'},
    {
      '1': 'switch_account_suggestion',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AccountSwitchSuggestion',
      '10': 'switchAccountSuggestion'
    },
    {'1': 'created_at_ms', '3': 9, '4': 1, '5': 3, '10': 'createdAtMs'},
    {'1': 'acked', '3': 10, '4': 1, '5': 8, '10': 'acked'},
  ],
};

/// Descriptor for `HostNotification`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List hostNotificationDescriptor = $convert.base64Decode(
    'ChBIb3N0Tm90aWZpY2F0aW9uEhkKCG5vdGlmX2lkGAEgASgJUgdub3RpZklkEjAKBGtpbmQYAi'
    'ABKA4yHC5jb25kdWl0LnYzLk5vdGlmaWNhdGlvbktpbmRSBGtpbmQSHQoKc2Vzc2lvbl9pZBgD'
    'IAEoCVIJc2Vzc2lvbklkEhQKBXRpdGxlGAQgASgJUgV0aXRsZRISCgRib2R5GAUgASgJUgRib2'
    'R5EiEKDGNvbGxhcHNlX2tleRgGIAEoCVILY29sbGFwc2VLZXkSIwoNaGlnaF9wcmlvcml0eRgH'
    'IAEoCFIMaGlnaFByaW9yaXR5El8KGXN3aXRjaF9hY2NvdW50X3N1Z2dlc3Rpb24YCCABKAsyIy'
    '5jb25kdWl0LnYzLkFjY291bnRTd2l0Y2hTdWdnZXN0aW9uUhdzd2l0Y2hBY2NvdW50U3VnZ2Vz'
    'dGlvbhIiCg1jcmVhdGVkX2F0X21zGAkgASgDUgtjcmVhdGVkQXRNcxIUCgVhY2tlZBgKIAEoCF'
    'IFYWNrZWQ=');

@$core.Deprecated('Use notificationAckedEventDescriptor instead')
const NotificationAckedEvent$json = {
  '1': 'NotificationAckedEvent',
  '2': [
    {'1': 'notif_id', '3': 1, '4': 1, '5': 9, '10': 'notifId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {
      '1': 'acked_all_for_session',
      '3': 3,
      '4': 1,
      '5': 8,
      '10': 'ackedAllForSession'
    },
    {
      '1': 'acked_by_device_id',
      '3': 4,
      '4': 1,
      '5': 9,
      '10': 'ackedByDeviceId'
    },
    {'1': 'acked_at_ms', '3': 5, '4': 1, '5': 3, '10': 'ackedAtMs'},
  ],
};

/// Descriptor for `NotificationAckedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List notificationAckedEventDescriptor = $convert.base64Decode(
    'ChZOb3RpZmljYXRpb25BY2tlZEV2ZW50EhkKCG5vdGlmX2lkGAEgASgJUgdub3RpZklkEh0KCn'
    'Nlc3Npb25faWQYAiABKAlSCXNlc3Npb25JZBIxChVhY2tlZF9hbGxfZm9yX3Nlc3Npb24YAyAB'
    'KAhSEmFja2VkQWxsRm9yU2Vzc2lvbhIrChJhY2tlZF9ieV9kZXZpY2VfaWQYBCABKAlSD2Fja2'
    'VkQnlEZXZpY2VJZBIeCgthY2tlZF9hdF9tcxgFIAEoA1IJYWNrZWRBdE1z');

@$core.Deprecated('Use accountLoginUpdatedEventDescriptor instead')
const AccountLoginUpdatedEvent$json = {
  '1': 'AccountLoginUpdatedEvent',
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

/// Descriptor for `AccountLoginUpdatedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List accountLoginUpdatedEventDescriptor =
    $convert.base64Decode(
        'ChhBY2NvdW50TG9naW5VcGRhdGVkRXZlbnQSPwoJY2hhbGxlbmdlGAEgASgLMiEuY29uZHVpdC'
        '52My5BY2NvdW50TG9naW5DaGFsbGVuZ2VSCWNoYWxsZW5nZQ==');

@$core.Deprecated('Use subagentGraphUpdatedEventDescriptor instead')
const SubagentGraphUpdatedEvent$json = {
  '1': 'SubagentGraphUpdatedEvent',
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

/// Descriptor for `SubagentGraphUpdatedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List subagentGraphUpdatedEventDescriptor =
    $convert.base64Decode(
        'ChlTdWJhZ2VudEdyYXBoVXBkYXRlZEV2ZW50Ei8KBWdyYXBoGAEgASgLMhkuY29uZHVpdC52My'
        '5TdWJhZ2VudEdyYXBoUgVncmFwaA==');

@$core.Deprecated('Use automationUpdatedEventDescriptor instead')
const AutomationUpdatedEvent$json = {
  '1': 'AutomationUpdatedEvent',
  '2': [
    {
      '1': 'job',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AutomationJob',
      '10': 'job'
    },
  ],
};

/// Descriptor for `AutomationUpdatedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List automationUpdatedEventDescriptor =
    $convert.base64Decode(
        'ChZBdXRvbWF0aW9uVXBkYXRlZEV2ZW50EisKA2pvYhgBIAEoCzIZLmNvbmR1aXQudjMuQXV0b2'
        '1hdGlvbkpvYlIDam9i');

@$core.Deprecated('Use approvalUpdatedEventDescriptor instead')
const ApprovalUpdatedEvent$json = {
  '1': 'ApprovalUpdatedEvent',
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
      '1': 'session_pending_count',
      '3': 2,
      '4': 1,
      '5': 5,
      '10': 'sessionPendingCount'
    },
    {
      '1': 'host_pending_count',
      '3': 3,
      '4': 1,
      '5': 5,
      '10': 'hostPendingCount'
    },
  ],
};

/// Descriptor for `ApprovalUpdatedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List approvalUpdatedEventDescriptor = $convert.base64Decode(
    'ChRBcHByb3ZhbFVwZGF0ZWRFdmVudBIwCghhcHByb3ZhbBgBIAEoCzIULmNvbmR1aXQudjMuQX'
    'Bwcm92YWxSCGFwcHJvdmFsEjIKFXNlc3Npb25fcGVuZGluZ19jb3VudBgCIAEoBVITc2Vzc2lv'
    'blBlbmRpbmdDb3VudBIsChJob3N0X3BlbmRpbmdfY291bnQYAyABKAVSEGhvc3RQZW5kaW5nQ2'
    '91bnQ=');

@$core.Deprecated('Use resyncRequiredDescriptor instead')
const ResyncRequired$json = {
  '1': 'ResyncRequired',
  '2': [
    {'1': 'host_epoch', '3': 1, '4': 1, '5': 9, '10': 'hostEpoch'},
    {'1': 'current_rev', '3': 2, '4': 1, '5': 4, '10': 'currentRev'},
    {'1': 'reason', '3': 3, '4': 1, '5': 9, '10': 'reason'},
  ],
};

/// Descriptor for `ResyncRequired`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List resyncRequiredDescriptor = $convert.base64Decode(
    'Cg5SZXN5bmNSZXF1aXJlZBIdCgpob3N0X2Vwb2NoGAEgASgJUglob3N0RXBvY2gSHwoLY3Vycm'
    'VudF9yZXYYAiABKARSCmN1cnJlbnRSZXYSFgoGcmVhc29uGAMgASgJUgZyZWFzb24=');

@$core.Deprecated('Use hostDeltaDescriptor instead')
const HostDelta$json = {
  '1': 'HostDelta',
  '2': [
    {'1': 'host_epoch', '3': 1, '4': 1, '5': 9, '10': 'hostEpoch'},
    {'1': 'rev', '3': 2, '4': 1, '5': 4, '10': 'rev'},
    {'1': 'ts_ms', '3': 3, '4': 1, '5': 3, '10': 'tsMs'},
    {
      '1': 'directory_snapshot',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.DirectorySnapshot',
      '9': 0,
      '10': 'directorySnapshot'
    },
    {
      '1': 'directory',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.DirectoryPatch',
      '9': 0,
      '10': 'directory'
    },
    {
      '1': 'accounts',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AccountsPatch',
      '9': 0,
      '10': 'accounts'
    },
    {
      '1': 'agents',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AgentsPatch',
      '9': 0,
      '10': 'agents'
    },
    {
      '1': 'summary',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.HostSummary',
      '9': 0,
      '10': 'summary'
    },
    {
      '1': 'notification',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.HostNotification',
      '9': 0,
      '10': 'notification'
    },
    {
      '1': 'notification_acked',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.NotificationAckedEvent',
      '9': 0,
      '10': 'notificationAcked'
    },
    {
      '1': 'account_login_updated',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AccountLoginUpdatedEvent',
      '9': 0,
      '10': 'accountLoginUpdated'
    },
    {
      '1': 'subagent_graph',
      '3': 18,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SubagentGraphUpdatedEvent',
      '9': 0,
      '10': 'subagentGraph'
    },
    {
      '1': 'automation',
      '3': 19,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AutomationUpdatedEvent',
      '9': 0,
      '10': 'automation'
    },
    {
      '1': 'approval',
      '3': 20,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ApprovalUpdatedEvent',
      '9': 0,
      '10': 'approval'
    },
    {
      '1': 'resync',
      '3': 21,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ResyncRequired',
      '9': 0,
      '10': 'resync'
    },
  ],
  '8': [
    {'1': 'body'},
  ],
};

/// Descriptor for `HostDelta`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List hostDeltaDescriptor = $convert.base64Decode(
    'CglIb3N0RGVsdGESHQoKaG9zdF9lcG9jaBgBIAEoCVIJaG9zdEVwb2NoEhAKA3JldhgCIAEoBF'
    'IDcmV2EhMKBXRzX21zGAMgASgDUgR0c01zEk4KEmRpcmVjdG9yeV9zbmFwc2hvdBgKIAEoCzId'
    'LmNvbmR1aXQudjMuRGlyZWN0b3J5U25hcHNob3RIAFIRZGlyZWN0b3J5U25hcHNob3QSOgoJZG'
    'lyZWN0b3J5GAsgASgLMhouY29uZHVpdC52My5EaXJlY3RvcnlQYXRjaEgAUglkaXJlY3RvcnkS'
    'NwoIYWNjb3VudHMYDCABKAsyGS5jb25kdWl0LnYzLkFjY291bnRzUGF0Y2hIAFIIYWNjb3VudH'
    'MSMQoGYWdlbnRzGA0gASgLMhcuY29uZHVpdC52My5BZ2VudHNQYXRjaEgAUgZhZ2VudHMSMwoH'
    'c3VtbWFyeRgOIAEoCzIXLmNvbmR1aXQudjMuSG9zdFN1bW1hcnlIAFIHc3VtbWFyeRJCCgxub3'
    'RpZmljYXRpb24YDyABKAsyHC5jb25kdWl0LnYzLkhvc3ROb3RpZmljYXRpb25IAFIMbm90aWZp'
    'Y2F0aW9uElMKEm5vdGlmaWNhdGlvbl9hY2tlZBgQIAEoCzIiLmNvbmR1aXQudjMuTm90aWZpY2'
    'F0aW9uQWNrZWRFdmVudEgAUhFub3RpZmljYXRpb25BY2tlZBJaChVhY2NvdW50X2xvZ2luX3Vw'
    'ZGF0ZWQYESABKAsyJC5jb25kdWl0LnYzLkFjY291bnRMb2dpblVwZGF0ZWRFdmVudEgAUhNhY2'
    'NvdW50TG9naW5VcGRhdGVkEk4KDnN1YmFnZW50X2dyYXBoGBIgASgLMiUuY29uZHVpdC52My5T'
    'dWJhZ2VudEdyYXBoVXBkYXRlZEV2ZW50SABSDXN1YmFnZW50R3JhcGgSRAoKYXV0b21hdGlvbh'
    'gTIAEoCzIiLmNvbmR1aXQudjMuQXV0b21hdGlvblVwZGF0ZWRFdmVudEgAUgphdXRvbWF0aW9u'
    'Ej4KCGFwcHJvdmFsGBQgASgLMiAuY29uZHVpdC52My5BcHByb3ZhbFVwZGF0ZWRFdmVudEgAUg'
    'hhcHByb3ZhbBI0CgZyZXN5bmMYFSABKAsyGi5jb25kdWl0LnYzLlJlc3luY1JlcXVpcmVkSABS'
    'BnJlc3luY0IGCgRib2R5');
