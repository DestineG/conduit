// This is a generated file - do not edit.
//
// Generated from conduit/v2/event.proto.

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

@$core.Deprecated('Use queuedTurnStateDescriptor instead')
const QueuedTurnState$json = {
  '1': 'QueuedTurnState',
  '2': [
    {'1': 'QUEUED_TURN_STATE_UNSPECIFIED', '2': 0},
    {'1': 'QUEUED_TURN_STATE_QUEUED', '2': 1},
    {'1': 'QUEUED_TURN_STATE_DISPATCHING', '2': 2},
    {'1': 'QUEUED_TURN_STATE_PAUSED', '2': 3},
    {'1': 'QUEUED_TURN_STATE_FAILED', '2': 4},
  ],
};

/// Descriptor for `QueuedTurnState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List queuedTurnStateDescriptor = $convert.base64Decode(
    'Cg9RdWV1ZWRUdXJuU3RhdGUSIQodUVVFVUVEX1RVUk5fU1RBVEVfVU5TUEVDSUZJRUQQABIcCh'
    'hRVUVVRURfVFVSTl9TVEFURV9RVUVVRUQQARIhCh1RVUVVRURfVFVSTl9TVEFURV9ESVNQQVRD'
    'SElORxACEhwKGFFVRVVFRF9UVVJOX1NUQVRFX1BBVVNFRBADEhwKGFFVRVVFRF9UVVJOX1NUQV'
    'RFX0ZBSUxFRBAE');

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
  ],
};

/// Descriptor for `ItemKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List itemKindDescriptor = $convert.base64Decode(
    'CghJdGVtS2luZBIZChVJVEVNX0tJTkRfVU5TUEVDSUZJRUQQABIaChZJVEVNX0tJTkRfVVNFUl'
    '9NRVNTQUdFEAESFgoSSVRFTV9LSU5EX01BUktET1dOEAISFgoSSVRFTV9LSU5EX1RISU5LSU5H'
    'EAMSFwoTSVRFTV9LSU5EX1RPT0xfQ0FMTBAEEhcKE0lURU1fS0lORF9GSUxFX0RJRkYQBRIdCh'
    'lJVEVNX0tJTkRfVEVSTUlOQUxfT1VUUFVUEAYSFgoSSVRFTV9LSU5EX0FSVElGQUNUEAcSHAoY'
    'SVRFTV9LSU5EX1NVQkFHRU5UX1NQQVdOEAgSGwoXSVRFTV9LSU5EX1NZU1RFTV9OT1RJQ0UQCQ'
    '==');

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

@$core.Deprecated('Use queuedTurnDescriptor instead')
const QueuedTurn$json = {
  '1': 'QueuedTurn',
  '2': [
    {'1': 'queue_id', '3': 1, '4': 1, '5': 9, '10': 'queueId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'prompt', '3': 3, '4': 1, '5': 9, '10': 'prompt'},
    {
      '1': 'attachments',
      '3': 4,
      '4': 3,
      '5': 11,
      '6': '.conduit.v2.AttachmentRef',
      '10': 'attachments'
    },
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
    {'1': 'position', '3': 7, '4': 1, '5': 3, '10': 'position'},
    {'1': 'created_at_ms', '3': 8, '4': 1, '5': 3, '10': 'createdAtMs'},
    {
      '1': 'state',
      '3': 9,
      '4': 1,
      '5': 14,
      '6': '.conduit.v2.QueuedTurnState',
      '10': 'state'
    },
  ],
};

/// Descriptor for `QueuedTurn`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List queuedTurnDescriptor = $convert.base64Decode(
    'CgpRdWV1ZWRUdXJuEhkKCHF1ZXVlX2lkGAEgASgJUgdxdWV1ZUlkEh0KCnNlc3Npb25faWQYAi'
    'ABKAlSCXNlc3Npb25JZBIWCgZwcm9tcHQYAyABKAlSBnByb21wdBI7CgthdHRhY2htZW50cxgE'
    'IAMoCzIZLmNvbmR1aXQudjIuQXR0YWNobWVudFJlZlILYXR0YWNobWVudHMSQQoObW9kZWxfb3'
    'ZlcnJpZGUYBSABKAsyGi5jb25kdWl0LnYyLk1vZGVsU2VsZWN0aW9uUg1tb2RlbE92ZXJyaWRl'
    'EkUKEXNldHRpbmdfb3ZlcnJpZGVzGAYgAygLMhguY29uZHVpdC52Mi5TZXR0aW5nVmFsdWVSEH'
    'NldHRpbmdPdmVycmlkZXMSGgoIcG9zaXRpb24YByABKANSCHBvc2l0aW9uEiIKDWNyZWF0ZWRf'
    'YXRfbXMYCCABKANSC2NyZWF0ZWRBdE1zEjEKBXN0YXRlGAkgASgOMhsuY29uZHVpdC52Mi5RdW'
    'V1ZWRUdXJuU3RhdGVSBXN0YXRl');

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
      '6': '.conduit.v2.QueuedTurn',
      '10': 'items'
    },
    {'1': 'paused', '3': 3, '4': 1, '5': 8, '10': 'paused'},
    {'1': 'paused_reason', '3': 4, '4': 1, '5': 9, '10': 'pausedReason'},
    {'1': 'queue_version', '3': 5, '4': 1, '5': 4, '10': 'queueVersion'},
  ],
};

/// Descriptor for `QueueState`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List queueStateDescriptor = $convert.base64Decode(
    'CgpRdWV1ZVN0YXRlEh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZBIsCgVpdGVtcxgCIA'
    'MoCzIWLmNvbmR1aXQudjIuUXVldWVkVHVyblIFaXRlbXMSFgoGcGF1c2VkGAMgASgIUgZwYXVz'
    'ZWQSIwoNcGF1c2VkX3JlYXNvbhgEIAEoCVIMcGF1c2VkUmVhc29uEiMKDXF1ZXVlX3ZlcnNpb2'
    '4YBSABKARSDHF1ZXVlVmVyc2lvbg==');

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
      '6': '.conduit.v2.FileChangeType',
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
    'lwZRgCIAEoDjIaLmNvbmR1aXQudjIuRmlsZUNoYW5nZVR5cGVSCmNoYW5nZVR5cGUSGQoIb2xk'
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
    {'1': 'exit_code', '3': 3, '4': 1, '5': 5, '10': 'exitCode'},
    {'1': 'has_exit_code', '3': 4, '4': 1, '5': 8, '10': 'hasExitCode'},
    {'1': 'chunk_text', '3': 5, '4': 1, '5': 9, '10': 'chunkText'},
    {'1': 'is_ansi', '3': 6, '4': 1, '5': 8, '10': 'isAnsi'},
    {'1': 'truncated', '3': 7, '4': 1, '5': 8, '10': 'truncated'},
    {'1': 'full_blob_id', '3': 8, '4': 1, '5': 9, '10': 'fullBlobId'},
  ],
};

/// Descriptor for `TerminalOutputData`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List terminalOutputDataDescriptor = $convert.base64Decode(
    'ChJUZXJtaW5hbE91dHB1dERhdGESIQoMY29tbWFuZF9saW5lGAEgASgJUgtjb21tYW5kTGluZR'
    'IQCgNjd2QYAiABKAlSA2N3ZBIbCglleGl0X2NvZGUYAyABKAVSCGV4aXRDb2RlEiIKDWhhc19l'
    'eGl0X2NvZGUYBCABKAhSC2hhc0V4aXRDb2RlEh0KCmNodW5rX3RleHQYBSABKAlSCWNodW5rVG'
    'V4dBIXCgdpc19hbnNpGAYgASgIUgZpc0Fuc2kSHAoJdHJ1bmNhdGVkGAcgASgIUgl0cnVuY2F0'
    'ZWQSIAoMZnVsbF9ibG9iX2lkGAggASgJUgpmdWxsQmxvYklk');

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
      '1': 'child_status',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.conduit.v2.SessionStatus',
      '10': 'childStatus'
    },
  ],
};

/// Descriptor for `SubagentSpawnData`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List subagentSpawnDataDescriptor = $convert.base64Decode(
    'ChFTdWJhZ2VudFNwYXduRGF0YRIoChBjaGlsZF9zZXNzaW9uX2lkGAEgASgJUg5jaGlsZFNlc3'
    'Npb25JZBIkCg5jaGlsZF9hZ2VudF9pZBgCIAEoCVIMY2hpbGRBZ2VudElkEhsKCXJvbGVfbmFt'
    'ZRgDIAEoCVIIcm9sZU5hbWUSIQoMdGFza19zdW1tYXJ5GAQgASgJUgt0YXNrU3VtbWFyeRI8Cg'
    'xjaGlsZF9zdGF0dXMYBSABKA4yGS5jb25kdWl0LnYyLlNlc3Npb25TdGF0dXNSC2NoaWxkU3Rh'
    'dHVz');

@$core.Deprecated('Use itemDescriptor instead')
const Item$json = {
  '1': 'Item',
  '2': [
    {'1': 'item_id', '3': 1, '4': 1, '5': 9, '10': 'itemId'},
    {'1': 'turn_id', '3': 2, '4': 1, '5': 9, '10': 'turnId'},
    {
      '1': 'kind',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.conduit.v2.ItemKind',
      '10': 'kind'
    },
    {
      '1': 'status',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.conduit.v2.ItemStatus',
      '10': 'status'
    },
    {'1': 'text', '3': 5, '4': 1, '5': 9, '10': 'text'},
    {
      '1': 'tool_call',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ToolCallData',
      '10': 'toolCall'
    },
    {
      '1': 'file_diff',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.FileDiffData',
      '10': 'fileDiff'
    },
    {
      '1': 'terminal',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.TerminalOutputData',
      '10': 'terminal'
    },
    {
      '1': 'artifact',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ArtifactData',
      '10': 'artifact'
    },
    {
      '1': 'subagent',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.SubagentSpawnData',
      '10': 'subagent'
    },
    {'1': 'started_at_ms', '3': 11, '4': 1, '5': 3, '10': 'startedAtMs'},
    {'1': 'updated_at_ms', '3': 12, '4': 1, '5': 3, '10': 'updatedAtMs'},
    {'1': 'last_seq', '3': 13, '4': 1, '5': 4, '10': 'lastSeq'},
    {
      '1': 'attachments',
      '3': 14,
      '4': 3,
      '5': 11,
      '6': '.conduit.v2.AttachmentRef',
      '10': 'attachments'
    },
  ],
};

/// Descriptor for `Item`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List itemDescriptor = $convert.base64Decode(
    'CgRJdGVtEhcKB2l0ZW1faWQYASABKAlSBml0ZW1JZBIXCgd0dXJuX2lkGAIgASgJUgZ0dXJuSW'
    'QSKAoEa2luZBgDIAEoDjIULmNvbmR1aXQudjIuSXRlbUtpbmRSBGtpbmQSLgoGc3RhdHVzGAQg'
    'ASgOMhYuY29uZHVpdC52Mi5JdGVtU3RhdHVzUgZzdGF0dXMSEgoEdGV4dBgFIAEoCVIEdGV4dB'
    'I1Cgl0b29sX2NhbGwYBiABKAsyGC5jb25kdWl0LnYyLlRvb2xDYWxsRGF0YVIIdG9vbENhbGwS'
    'NQoJZmlsZV9kaWZmGAcgASgLMhguY29uZHVpdC52Mi5GaWxlRGlmZkRhdGFSCGZpbGVEaWZmEj'
    'oKCHRlcm1pbmFsGAggASgLMh4uY29uZHVpdC52Mi5UZXJtaW5hbE91dHB1dERhdGFSCHRlcm1p'
    'bmFsEjQKCGFydGlmYWN0GAkgASgLMhguY29uZHVpdC52Mi5BcnRpZmFjdERhdGFSCGFydGlmYW'
    'N0EjkKCHN1YmFnZW50GAogASgLMh0uY29uZHVpdC52Mi5TdWJhZ2VudFNwYXduRGF0YVIIc3Vi'
    'YWdlbnQSIgoNc3RhcnRlZF9hdF9tcxgLIAEoA1ILc3RhcnRlZEF0TXMSIgoNdXBkYXRlZF9hdF'
    '9tcxgMIAEoA1ILdXBkYXRlZEF0TXMSGQoIbGFzdF9zZXEYDSABKARSB2xhc3RTZXESOwoLYXR0'
    'YWNobWVudHMYDiADKAsyGS5jb25kdWl0LnYyLkF0dGFjaG1lbnRSZWZSC2F0dGFjaG1lbnRz');

@$core.Deprecated('Use sessionStateChangedEventDescriptor instead')
const SessionStateChangedEvent$json = {
  '1': 'SessionStateChangedEvent',
  '2': [
    {
      '1': 'previous_status',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.conduit.v2.SessionStatus',
      '10': 'previousStatus'
    },
    {
      '1': 'current_status',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.conduit.v2.SessionStatus',
      '10': 'currentStatus'
    },
    {'1': 'reason', '3': 3, '4': 1, '5': 9, '10': 'reason'},
    {
      '1': 'session',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.Session',
      '10': 'session'
    },
  ],
};

/// Descriptor for `SessionStateChangedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionStateChangedEventDescriptor = $convert.base64Decode(
    'ChhTZXNzaW9uU3RhdGVDaGFuZ2VkRXZlbnQSQgoPcHJldmlvdXNfc3RhdHVzGAEgASgOMhkuY2'
    '9uZHVpdC52Mi5TZXNzaW9uU3RhdHVzUg5wcmV2aW91c1N0YXR1cxJACg5jdXJyZW50X3N0YXR1'
    'cxgCIAEoDjIZLmNvbmR1aXQudjIuU2Vzc2lvblN0YXR1c1INY3VycmVudFN0YXR1cxIWCgZyZW'
    'Fzb24YAyABKAlSBnJlYXNvbhItCgdzZXNzaW9uGAQgASgLMhMuY29uZHVpdC52Mi5TZXNzaW9u'
    'UgdzZXNzaW9u');

@$core.Deprecated('Use turnStartedEventDescriptor instead')
const TurnStartedEvent$json = {
  '1': 'TurnStartedEvent',
  '2': [
    {'1': 'turn_id', '3': 1, '4': 1, '5': 9, '10': 'turnId'},
    {'1': 'prompt_preview', '3': 2, '4': 1, '5': 9, '10': 'promptPreview'},
  ],
};

/// Descriptor for `TurnStartedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List turnStartedEventDescriptor = $convert.base64Decode(
    'ChBUdXJuU3RhcnRlZEV2ZW50EhcKB3R1cm5faWQYASABKAlSBnR1cm5JZBIlCg5wcm9tcHRfcH'
    'JldmlldxgCIAEoCVINcHJvbXB0UHJldmlldw==');

@$core.Deprecated('Use turnCompletedEventDescriptor instead')
const TurnCompletedEvent$json = {
  '1': 'TurnCompletedEvent',
  '2': [
    {'1': 'turn_id', '3': 1, '4': 1, '5': 9, '10': 'turnId'},
    {
      '1': 'termination_reason',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'terminationReason'
    },
    {
      '1': 'usage',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.UsageMetrics',
      '10': 'usage'
    },
    {'1': 'error_message', '3': 4, '4': 1, '5': 9, '10': 'errorMessage'},
  ],
};

/// Descriptor for `TurnCompletedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List turnCompletedEventDescriptor = $convert.base64Decode(
    'ChJUdXJuQ29tcGxldGVkRXZlbnQSFwoHdHVybl9pZBgBIAEoCVIGdHVybklkEi0KEnRlcm1pbm'
    'F0aW9uX3JlYXNvbhgCIAEoCVIRdGVybWluYXRpb25SZWFzb24SLgoFdXNhZ2UYAyABKAsyGC5j'
    'b25kdWl0LnYyLlVzYWdlTWV0cmljc1IFdXNhZ2USIwoNZXJyb3JfbWVzc2FnZRgEIAEoCVIMZX'
    'Jyb3JNZXNzYWdl');

@$core.Deprecated('Use itemStartedEventDescriptor instead')
const ItemStartedEvent$json = {
  '1': 'ItemStartedEvent',
  '2': [
    {
      '1': 'item',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.Item',
      '10': 'item'
    },
  ],
};

/// Descriptor for `ItemStartedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List itemStartedEventDescriptor = $convert.base64Decode(
    'ChBJdGVtU3RhcnRlZEV2ZW50EiQKBGl0ZW0YASABKAsyEC5jb25kdWl0LnYyLkl0ZW1SBGl0ZW'
    '0=');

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
      '6': '.conduit.v2.ItemKind',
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
    'IULmNvbmR1aXQudjIuSXRlbUtpbmRSBGtpbmQSHQoKdGV4dF9kZWx0YRgDIAEoCVIJdGV4dERl'
    'bHRhEiUKDnRlcm1pbmFsX2NodW5rGAQgASgJUg10ZXJtaW5hbENodW5rEh8KC2NodW5rX2luZG'
    'V4GAUgASgNUgpjaHVua0luZGV4Eh0KCmlzX2JhdGNoZWQYBiABKAhSCWlzQmF0Y2hlZA==');

@$core.Deprecated('Use itemCompletedEventDescriptor instead')
const ItemCompletedEvent$json = {
  '1': 'ItemCompletedEvent',
  '2': [
    {
      '1': 'item',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.Item',
      '10': 'item'
    },
  ],
};

/// Descriptor for `ItemCompletedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List itemCompletedEventDescriptor = $convert.base64Decode(
    'ChJJdGVtQ29tcGxldGVkRXZlbnQSJAoEaXRlbRgBIAEoCzIQLmNvbmR1aXQudjIuSXRlbVIEaX'
    'RlbQ==');

@$core.Deprecated('Use approvalRequestedEventDescriptor instead')
const ApprovalRequestedEvent$json = {
  '1': 'ApprovalRequestedEvent',
  '2': [
    {
      '1': 'approval',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.Approval',
      '10': 'approval'
    },
  ],
};

/// Descriptor for `ApprovalRequestedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List approvalRequestedEventDescriptor =
    $convert.base64Decode(
        'ChZBcHByb3ZhbFJlcXVlc3RlZEV2ZW50EjAKCGFwcHJvdmFsGAEgASgLMhQuY29uZHVpdC52Mi'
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
      '6': '.conduit.v2.Approval',
      '10': 'approval'
    },
  ],
};

/// Descriptor for `ApprovalResolvedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List approvalResolvedEventDescriptor = $convert.base64Decode(
    'ChVBcHByb3ZhbFJlc29sdmVkRXZlbnQSMAoIYXBwcm92YWwYASABKAsyFC5jb25kdWl0LnYyLk'
    'FwcHJvdmFsUghhcHByb3ZhbA==');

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

@$core.Deprecated('Use sessionControlsChangedEventDescriptor instead')
const SessionControlsChangedEvent$json = {
  '1': 'SessionControlsChangedEvent',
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
  ],
};

/// Descriptor for `SessionControlsChangedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionControlsChangedEventDescriptor = $convert.base64Decode(
    'ChtTZXNzaW9uQ29udHJvbHNDaGFuZ2VkRXZlbnQSLQoHc2Vzc2lvbhgBIAEoCzITLmNvbmR1aX'
    'QudjIuU2Vzc2lvblIHc2Vzc2lvbhI9CgxhY3RpdmVfbW9kZWwYAiABKAsyGi5jb25kdWl0LnYy'
    'Lk1vZGVsU2VsZWN0aW9uUgthY3RpdmVNb2RlbBJBCg9hY3RpdmVfc2V0dGluZ3MYAyADKAsyGC'
    '5jb25kdWl0LnYyLlNldHRpbmdWYWx1ZVIOYWN0aXZlU2V0dGluZ3MSKQoQY29udHJvbF9yZXZp'
    'c2lvbhgEIAEoCVIPY29udHJvbFJldmlzaW9u');

@$core.Deprecated('Use sessionEventDescriptor instead')
const SessionEvent$json = {
  '1': 'SessionEvent',
  '2': [
    {'1': 'schema_version', '3': 1, '4': 1, '5': 13, '10': 'schemaVersion'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'seq', '3': 3, '4': 1, '5': 4, '10': 'seq'},
    {'1': 'ts_ms', '3': 4, '4': 1, '5': 3, '10': 'tsMs'},
    {'1': 'turn_id', '3': 5, '4': 1, '5': 9, '10': 'turnId'},
    {'1': 'item_id', '3': 6, '4': 1, '5': 9, '10': 'itemId'},
    {
      '1': 'session_state_changed',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.SessionStateChangedEvent',
      '9': 0,
      '10': 'sessionStateChanged'
    },
    {
      '1': 'turn_started',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.TurnStartedEvent',
      '9': 0,
      '10': 'turnStarted'
    },
    {
      '1': 'turn_completed',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.TurnCompletedEvent',
      '9': 0,
      '10': 'turnCompleted'
    },
    {
      '1': 'item_started',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ItemStartedEvent',
      '9': 0,
      '10': 'itemStarted'
    },
    {
      '1': 'item_delta',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ItemDeltaEvent',
      '9': 0,
      '10': 'itemDelta'
    },
    {
      '1': 'item_completed',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ItemCompletedEvent',
      '9': 0,
      '10': 'itemCompleted'
    },
    {
      '1': 'approval_requested',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ApprovalRequestedEvent',
      '9': 0,
      '10': 'approvalRequested'
    },
    {
      '1': 'approval_resolved',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ApprovalResolvedEvent',
      '9': 0,
      '10': 'approvalResolved'
    },
    {
      '1': 'extension',
      '3': 18,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ExtensionEvent',
      '9': 0,
      '10': 'extension'
    },
    {
      '1': 'session_controls_changed',
      '3': 19,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.SessionControlsChangedEvent',
      '9': 0,
      '10': 'sessionControlsChanged'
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
    'GAQgASgDUgR0c01zEhcKB3R1cm5faWQYBSABKAlSBnR1cm5JZBIXCgdpdGVtX2lkGAYgASgJUg'
    'ZpdGVtSWQSWgoVc2Vzc2lvbl9zdGF0ZV9jaGFuZ2VkGAogASgLMiQuY29uZHVpdC52Mi5TZXNz'
    'aW9uU3RhdGVDaGFuZ2VkRXZlbnRIAFITc2Vzc2lvblN0YXRlQ2hhbmdlZBJBCgx0dXJuX3N0YX'
    'J0ZWQYCyABKAsyHC5jb25kdWl0LnYyLlR1cm5TdGFydGVkRXZlbnRIAFILdHVyblN0YXJ0ZWQS'
    'RwoOdHVybl9jb21wbGV0ZWQYDCABKAsyHi5jb25kdWl0LnYyLlR1cm5Db21wbGV0ZWRFdmVudE'
    'gAUg10dXJuQ29tcGxldGVkEkEKDGl0ZW1fc3RhcnRlZBgNIAEoCzIcLmNvbmR1aXQudjIuSXRl'
    'bVN0YXJ0ZWRFdmVudEgAUgtpdGVtU3RhcnRlZBI7CgppdGVtX2RlbHRhGA4gASgLMhouY29uZH'
    'VpdC52Mi5JdGVtRGVsdGFFdmVudEgAUglpdGVtRGVsdGESRwoOaXRlbV9jb21wbGV0ZWQYDyAB'
    'KAsyHi5jb25kdWl0LnYyLkl0ZW1Db21wbGV0ZWRFdmVudEgAUg1pdGVtQ29tcGxldGVkElMKEm'
    'FwcHJvdmFsX3JlcXVlc3RlZBgQIAEoCzIiLmNvbmR1aXQudjIuQXBwcm92YWxSZXF1ZXN0ZWRF'
    'dmVudEgAUhFhcHByb3ZhbFJlcXVlc3RlZBJQChFhcHByb3ZhbF9yZXNvbHZlZBgRIAEoCzIhLm'
    'NvbmR1aXQudjIuQXBwcm92YWxSZXNvbHZlZEV2ZW50SABSEGFwcHJvdmFsUmVzb2x2ZWQSOgoJ'
    'ZXh0ZW5zaW9uGBIgASgLMhouY29uZHVpdC52Mi5FeHRlbnNpb25FdmVudEgAUglleHRlbnNpb2'
    '4SYwoYc2Vzc2lvbl9jb250cm9sc19jaGFuZ2VkGBMgASgLMicuY29uZHVpdC52Mi5TZXNzaW9u'
    'Q29udHJvbHNDaGFuZ2VkRXZlbnRIAFIWc2Vzc2lvbkNvbnRyb2xzQ2hhbmdlZEIJCgdwYXlsb2'
    'Fk');

@$core.Deprecated('Use sessionSnapshotDescriptor instead')
const SessionSnapshot$json = {
  '1': 'SessionSnapshot',
  '2': [
    {
      '1': 'session',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.Session',
      '10': 'session'
    },
    {'1': 'snapshot_seq', '3': 2, '4': 1, '5': 4, '10': 'snapshotSeq'},
    {
      '1': 'items',
      '3': 3,
      '4': 3,
      '5': 11,
      '6': '.conduit.v2.Item',
      '10': 'items'
    },
    {
      '1': 'pending_approvals',
      '3': 4,
      '4': 3,
      '5': 11,
      '6': '.conduit.v2.Approval',
      '10': 'pendingApprovals'
    },
    {
      '1': 'queue_state',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.QueueState',
      '10': 'queueState'
    },
    {'1': 'generated_at_ms', '3': 6, '4': 1, '5': 3, '10': 'generatedAtMs'},
  ],
};

/// Descriptor for `SessionSnapshot`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionSnapshotDescriptor = $convert.base64Decode(
    'Cg9TZXNzaW9uU25hcHNob3QSLQoHc2Vzc2lvbhgBIAEoCzITLmNvbmR1aXQudjIuU2Vzc2lvbl'
    'IHc2Vzc2lvbhIhCgxzbmFwc2hvdF9zZXEYAiABKARSC3NuYXBzaG90U2VxEiYKBWl0ZW1zGAMg'
    'AygLMhAuY29uZHVpdC52Mi5JdGVtUgVpdGVtcxJBChFwZW5kaW5nX2FwcHJvdmFscxgEIAMoCz'
    'IULmNvbmR1aXQudjIuQXBwcm92YWxSEHBlbmRpbmdBcHByb3ZhbHMSNwoLcXVldWVfc3RhdGUY'
    'BSABKAsyFi5jb25kdWl0LnYyLlF1ZXVlU3RhdGVSCnF1ZXVlU3RhdGUSJgoPZ2VuZXJhdGVkX2'
    'F0X21zGAYgASgDUg1nZW5lcmF0ZWRBdE1z');

@$core.Deprecated('Use sessionUpsertedEventDescriptor instead')
const SessionUpsertedEvent$json = {
  '1': 'SessionUpsertedEvent',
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

/// Descriptor for `SessionUpsertedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionUpsertedEventDescriptor = $convert.base64Decode(
    'ChRTZXNzaW9uVXBzZXJ0ZWRFdmVudBItCgdzZXNzaW9uGAEgASgLMhMuY29uZHVpdC52Mi5TZX'
    'NzaW9uUgdzZXNzaW9u');

@$core.Deprecated('Use sessionDeletedEventDescriptor instead')
const SessionDeletedEvent$json = {
  '1': 'SessionDeletedEvent',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'remote_deleted', '3': 2, '4': 1, '5': 8, '10': 'remoteDeleted'},
  ],
};

/// Descriptor for `SessionDeletedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionDeletedEventDescriptor = $convert.base64Decode(
    'ChNTZXNzaW9uRGVsZXRlZEV2ZW50Eh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZBIlCg'
    '5yZW1vdGVfZGVsZXRlZBgCIAEoCFINcmVtb3RlRGVsZXRlZA==');

@$core.Deprecated('Use approvalUpdatedEventDescriptor instead')
const ApprovalUpdatedEvent$json = {
  '1': 'ApprovalUpdatedEvent',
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
    'ChRBcHByb3ZhbFVwZGF0ZWRFdmVudBIwCghhcHByb3ZhbBgBIAEoCzIULmNvbmR1aXQudjIuQX'
    'Bwcm92YWxSCGFwcHJvdmFsEjIKFXNlc3Npb25fcGVuZGluZ19jb3VudBgCIAEoBVITc2Vzc2lv'
    'blBlbmRpbmdDb3VudBIsChJob3N0X3BlbmRpbmdfY291bnQYAyABKAVSEGhvc3RQZW5kaW5nQ2'
    '91bnQ=');

@$core.Deprecated('Use queueUpdatedEventDescriptor instead')
const QueueUpdatedEvent$json = {
  '1': 'QueueUpdatedEvent',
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

/// Descriptor for `QueueUpdatedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List queueUpdatedEventDescriptor = $convert.base64Decode(
    'ChFRdWV1ZVVwZGF0ZWRFdmVudBIsCgVxdWV1ZRgBIAEoCzIWLmNvbmR1aXQudjIuUXVldWVTdG'
    'F0ZVIFcXVldWU=');

@$core.Deprecated('Use subagentGraphUpdatedEventDescriptor instead')
const SubagentGraphUpdatedEvent$json = {
  '1': 'SubagentGraphUpdatedEvent',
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

/// Descriptor for `SubagentGraphUpdatedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List subagentGraphUpdatedEventDescriptor =
    $convert.base64Decode(
        'ChlTdWJhZ2VudEdyYXBoVXBkYXRlZEV2ZW50Ei8KBWdyYXBoGAEgASgLMhkuY29uZHVpdC52Mi'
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
      '6': '.conduit.v2.AutomationJob',
      '10': 'job'
    },
  ],
};

/// Descriptor for `AutomationUpdatedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List automationUpdatedEventDescriptor =
    $convert.base64Decode(
        'ChZBdXRvbWF0aW9uVXBkYXRlZEV2ZW50EisKA2pvYhgBIAEoCzIZLmNvbmR1aXQudjIuQXV0b2'
        '1hdGlvbkpvYlIDam9i');

@$core.Deprecated('Use agentRuntimeUpdatedEventDescriptor instead')
const AgentRuntimeUpdatedEvent$json = {
  '1': 'AgentRuntimeUpdatedEvent',
  '2': [
    {
      '1': 'agent',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.AgentInfo',
      '10': 'agent'
    },
  ],
};

/// Descriptor for `AgentRuntimeUpdatedEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List agentRuntimeUpdatedEventDescriptor =
    $convert.base64Decode(
        'ChhBZ2VudFJ1bnRpbWVVcGRhdGVkRXZlbnQSKwoFYWdlbnQYASABKAsyFS5jb25kdWl0LnYyLk'
        'FnZW50SW5mb1IFYWdlbnQ=');

@$core.Deprecated('Use hostEventDescriptor instead')
const HostEvent$json = {
  '1': 'HostEvent',
  '2': [
    {'1': 'host_seq', '3': 1, '4': 1, '5': 4, '10': 'hostSeq'},
    {'1': 'ts_ms', '3': 2, '4': 1, '5': 3, '10': 'tsMs'},
    {
      '1': 'session_upserted',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.SessionUpsertedEvent',
      '9': 0,
      '10': 'sessionUpserted'
    },
    {
      '1': 'session_deleted',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.SessionDeletedEvent',
      '9': 0,
      '10': 'sessionDeleted'
    },
    {
      '1': 'approval_updated',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ApprovalUpdatedEvent',
      '9': 0,
      '10': 'approvalUpdated'
    },
    {
      '1': 'queue_updated',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.QueueUpdatedEvent',
      '9': 0,
      '10': 'queueUpdated'
    },
    {
      '1': 'subagent_graph_updated',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.SubagentGraphUpdatedEvent',
      '9': 0,
      '10': 'subagentGraphUpdated'
    },
    {
      '1': 'automation_updated',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.AutomationUpdatedEvent',
      '9': 0,
      '10': 'automationUpdated'
    },
    {
      '1': 'agent_runtime_updated',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.AgentRuntimeUpdatedEvent',
      '9': 0,
      '10': 'agentRuntimeUpdated'
    },
  ],
  '8': [
    {'1': 'payload'},
  ],
};

/// Descriptor for `HostEvent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List hostEventDescriptor = $convert.base64Decode(
    'CglIb3N0RXZlbnQSGQoIaG9zdF9zZXEYASABKARSB2hvc3RTZXESEwoFdHNfbXMYAiABKANSBH'
    'RzTXMSTQoQc2Vzc2lvbl91cHNlcnRlZBgKIAEoCzIgLmNvbmR1aXQudjIuU2Vzc2lvblVwc2Vy'
    'dGVkRXZlbnRIAFIPc2Vzc2lvblVwc2VydGVkEkoKD3Nlc3Npb25fZGVsZXRlZBgLIAEoCzIfLm'
    'NvbmR1aXQudjIuU2Vzc2lvbkRlbGV0ZWRFdmVudEgAUg5zZXNzaW9uRGVsZXRlZBJNChBhcHBy'
    'b3ZhbF91cGRhdGVkGAwgASgLMiAuY29uZHVpdC52Mi5BcHByb3ZhbFVwZGF0ZWRFdmVudEgAUg'
    '9hcHByb3ZhbFVwZGF0ZWQSRAoNcXVldWVfdXBkYXRlZBgNIAEoCzIdLmNvbmR1aXQudjIuUXVl'
    'dWVVcGRhdGVkRXZlbnRIAFIMcXVldWVVcGRhdGVkEl0KFnN1YmFnZW50X2dyYXBoX3VwZGF0ZW'
    'QYDiABKAsyJS5jb25kdWl0LnYyLlN1YmFnZW50R3JhcGhVcGRhdGVkRXZlbnRIAFIUc3ViYWdl'
    'bnRHcmFwaFVwZGF0ZWQSUwoSYXV0b21hdGlvbl91cGRhdGVkGA8gASgLMiIuY29uZHVpdC52Mi'
    '5BdXRvbWF0aW9uVXBkYXRlZEV2ZW50SABSEWF1dG9tYXRpb25VcGRhdGVkEloKFWFnZW50X3J1'
    'bnRpbWVfdXBkYXRlZBgQIAEoCzIkLmNvbmR1aXQudjIuQWdlbnRSdW50aW1lVXBkYXRlZEV2ZW'
    '50SABSE2FnZW50UnVudGltZVVwZGF0ZWRCCQoHcGF5bG9hZA==');
