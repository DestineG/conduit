// This is a generated file - do not edit.
//
// Generated from conduit/v3/session.proto.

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

@$core.Deprecated('Use sessionPhaseDescriptor instead')
const SessionPhase$json = {
  '1': 'SessionPhase',
  '2': [
    {'1': 'SESSION_PHASE_UNSPECIFIED', '2': 0},
    {'1': 'SESSION_PHASE_IDLE', '2': 1},
    {'1': 'SESSION_PHASE_STARTING', '2': 2},
    {'1': 'SESSION_PHASE_RUNNING', '2': 3},
    {'1': 'SESSION_PHASE_RUNNING_BACKGROUND', '2': 4},
    {'1': 'SESSION_PHASE_WAITING_APPROVAL', '2': 5},
    {'1': 'SESSION_PHASE_WAITING_INPUT', '2': 6},
    {'1': 'SESSION_PHASE_BLOCKED', '2': 7},
    {'1': 'SESSION_PHASE_CANCELLING', '2': 8},
    {'1': 'SESSION_PHASE_UNKNOWN', '2': 9},
  ],
};

/// Descriptor for `SessionPhase`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List sessionPhaseDescriptor = $convert.base64Decode(
    'CgxTZXNzaW9uUGhhc2USHQoZU0VTU0lPTl9QSEFTRV9VTlNQRUNJRklFRBAAEhYKElNFU1NJT0'
    '5fUEhBU0VfSURMRRABEhoKFlNFU1NJT05fUEhBU0VfU1RBUlRJTkcQAhIZChVTRVNTSU9OX1BI'
    'QVNFX1JVTk5JTkcQAxIkCiBTRVNTSU9OX1BIQVNFX1JVTk5JTkdfQkFDS0dST1VORBAEEiIKHl'
    'NFU1NJT05fUEhBU0VfV0FJVElOR19BUFBST1ZBTBAFEh8KG1NFU1NJT05fUEhBU0VfV0FJVElO'
    'R19JTlBVVBAGEhkKFVNFU1NJT05fUEhBU0VfQkxPQ0tFRBAHEhwKGFNFU1NJT05fUEhBU0VfQ0'
    'FOQ0VMTElORxAIEhkKFVNFU1NJT05fUEhBU0VfVU5LTk9XThAJ');

@$core.Deprecated('Use sessionActionFlagDescriptor instead')
const SessionActionFlag$json = {
  '1': 'SessionActionFlag',
  '2': [
    {'1': 'SESSION_ACTION_FLAG_UNSPECIFIED', '2': 0},
    {'1': 'SESSION_ACTION_FLAG_INTERRUPT', '2': 1},
    {'1': 'SESSION_ACTION_FLAG_STEER', '2': 2},
    {'1': 'SESSION_ACTION_FLAG_SEND_NOW', '2': 4},
    {'1': 'SESSION_ACTION_FLAG_DISPATCH_NOW', '2': 8},
    {'1': 'SESSION_ACTION_FLAG_INTERRUPT_AND_SEND', '2': 16},
    {'1': 'SESSION_ACTION_FLAG_ENQUEUE', '2': 32},
  ],
};

/// Descriptor for `SessionActionFlag`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List sessionActionFlagDescriptor = $convert.base64Decode(
    'ChFTZXNzaW9uQWN0aW9uRmxhZxIjCh9TRVNTSU9OX0FDVElPTl9GTEFHX1VOU1BFQ0lGSUVEEA'
    'ASIQodU0VTU0lPTl9BQ1RJT05fRkxBR19JTlRFUlJVUFQQARIdChlTRVNTSU9OX0FDVElPTl9G'
    'TEFHX1NURUVSEAISIAocU0VTU0lPTl9BQ1RJT05fRkxBR19TRU5EX05PVxAEEiQKIFNFU1NJT0'
    '5fQUNUSU9OX0ZMQUdfRElTUEFUQ0hfTk9XEAgSKgomU0VTU0lPTl9BQ1RJT05fRkxBR19JTlRF'
    'UlJVUFRfQU5EX1NFTkQQEBIfChtTRVNTSU9OX0FDVElPTl9GTEFHX0VOUVVFVUUQIA==');

@$core.Deprecated('Use attentionFlagDescriptor instead')
const AttentionFlag$json = {
  '1': 'AttentionFlag',
  '2': [
    {'1': 'ATTENTION_FLAG_UNSPECIFIED', '2': 0},
    {'1': 'ATTENTION_FLAG_APPROVAL', '2': 1},
    {'1': 'ATTENTION_FLAG_ERROR', '2': 2},
    {'1': 'ATTENTION_FLAG_QUOTA', '2': 4},
    {'1': 'ATTENTION_FLAG_QUEUE_PAUSED', '2': 8},
    {'1': 'ATTENTION_FLAG_NEEDS_CONFIRM', '2': 16},
    {'1': 'ATTENTION_FLAG_AUTH_REQUIRED', '2': 32},
    {'1': 'ATTENTION_FLAG_INPUT', '2': 64},
  ],
};

/// Descriptor for `AttentionFlag`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List attentionFlagDescriptor = $convert.base64Decode(
    'Cg1BdHRlbnRpb25GbGFnEh4KGkFUVEVOVElPTl9GTEFHX1VOU1BFQ0lGSUVEEAASGwoXQVRURU'
    '5USU9OX0ZMQUdfQVBQUk9WQUwQARIYChRBVFRFTlRJT05fRkxBR19FUlJPUhACEhgKFEFUVEVO'
    'VElPTl9GTEFHX1FVT1RBEAQSHwobQVRURU5USU9OX0ZMQUdfUVVFVUVfUEFVU0VEEAgSIAocQV'
    'RURU5USU9OX0ZMQUdfTkVFRFNfQ09ORklSTRAQEiAKHEFUVEVOVElPTl9GTEFHX0FVVEhfUkVR'
    'VUlSRUQQIBIYChRBVFRFTlRJT05fRkxBR19JTlBVVBBA');

@$core.Deprecated('Use directorySectionDescriptor instead')
const DirectorySection$json = {
  '1': 'DirectorySection',
  '2': [
    {'1': 'DIRECTORY_SECTION_UNSPECIFIED', '2': 0},
    {'1': 'DIRECTORY_SECTION_ATTENTION', '2': 1},
    {'1': 'DIRECTORY_SECTION_PINNED', '2': 2},
    {'1': 'DIRECTORY_SECTION_WORKSPACE', '2': 3},
    {'1': 'DIRECTORY_SECTION_UNSCOPED', '2': 4},
    {'1': 'DIRECTORY_SECTION_BACKGROUND', '2': 5},
    {'1': 'DIRECTORY_SECTION_READONLY', '2': 6},
  ],
};

/// Descriptor for `DirectorySection`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List directorySectionDescriptor = $convert.base64Decode(
    'ChBEaXJlY3RvcnlTZWN0aW9uEiEKHURJUkVDVE9SWV9TRUNUSU9OX1VOU1BFQ0lGSUVEEAASHw'
    'obRElSRUNUT1JZX1NFQ1RJT05fQVRURU5USU9OEAESHAoYRElSRUNUT1JZX1NFQ1RJT05fUElO'
    'TkVEEAISHwobRElSRUNUT1JZX1NFQ1RJT05fV09SS1NQQUNFEAMSHgoaRElSRUNUT1JZX1NFQ1'
    'RJT05fVU5TQ09QRUQQBBIgChxESVJFQ1RPUllfU0VDVElPTl9CQUNLR1JPVU5EEAUSHgoaRElS'
    'RUNUT1JZX1NFQ1RJT05fUkVBRE9OTFkQBg==');

@$core.Deprecated('Use sessionOriginDescriptor instead')
const SessionOrigin$json = {
  '1': 'SessionOrigin',
  '2': [
    {'1': 'SESSION_ORIGIN_UNSPECIFIED', '2': 0},
    {'1': 'SESSION_ORIGIN_MANAGED', '2': 1},
    {'1': 'SESSION_ORIGIN_ATTACHED', '2': 2},
  ],
};

/// Descriptor for `SessionOrigin`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List sessionOriginDescriptor = $convert.base64Decode(
    'Cg1TZXNzaW9uT3JpZ2luEh4KGlNFU1NJT05fT1JJR0lOX1VOU1BFQ0lGSUVEEAASGgoWU0VTU0'
    'lPTl9PUklHSU5fTUFOQUdFRBABEhsKF1NFU1NJT05fT1JJR0lOX0FUVEFDSEVEEAI=');

@$core.Deprecated('Use sessionKindDescriptor instead')
const SessionKind$json = {
  '1': 'SessionKind',
  '2': [
    {'1': 'SESSION_KIND_UNSPECIFIED', '2': 0},
    {'1': 'SESSION_KIND_USER', '2': 1},
    {'1': 'SESSION_KIND_BACKGROUND', '2': 2},
    {'1': 'SESSION_KIND_BRANCH', '2': 3},
    {'1': 'SESSION_KIND_SUBAGENT', '2': 4},
  ],
};

/// Descriptor for `SessionKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List sessionKindDescriptor = $convert.base64Decode(
    'CgtTZXNzaW9uS2luZBIcChhTRVNTSU9OX0tJTkRfVU5TUEVDSUZJRUQQABIVChFTRVNTSU9OX0'
    'tJTkRfVVNFUhABEhsKF1NFU1NJT05fS0lORF9CQUNLR1JPVU5EEAISFwoTU0VTU0lPTl9LSU5E'
    'X0JSQU5DSBADEhkKFVNFU1NJT05fS0lORF9TVUJBR0VOVBAE');

@$core.Deprecated('Use workspaceKindDescriptor instead')
const WorkspaceKind$json = {
  '1': 'WorkspaceKind',
  '2': [
    {'1': 'WORKSPACE_KIND_UNSPECIFIED', '2': 0},
    {'1': 'WORKSPACE_KIND_GIT', '2': 1},
    {'1': 'WORKSPACE_KIND_DIR', '2': 2},
    {'1': 'WORKSPACE_KIND_VIRTUAL', '2': 3},
  ],
};

/// Descriptor for `WorkspaceKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List workspaceKindDescriptor = $convert.base64Decode(
    'Cg1Xb3Jrc3BhY2VLaW5kEh4KGldPUktTUEFDRV9LSU5EX1VOU1BFQ0lGSUVEEAASFgoSV09SS1'
    'NQQUNFX0tJTkRfR0lUEAESFgoSV09SS1NQQUNFX0tJTkRfRElSEAISGgoWV09SS1NQQUNFX0tJ'
    'TkRfVklSVFVBTBAD');

@$core.Deprecated('Use approvalCapabilityDescriptor instead')
const ApprovalCapability$json = {
  '1': 'ApprovalCapability',
  '2': [
    {'1': 'APPROVAL_CAPABILITY_UNSPECIFIED', '2': 0},
    {'1': 'APPROVAL_CAPABILITY_NONE', '2': 1},
    {'1': 'APPROVAL_CAPABILITY_NATIVE_RPC', '2': 2},
    {'1': 'APPROVAL_CAPABILITY_HOOK', '2': 3},
    {'1': 'APPROVAL_CAPABILITY_PTY_HEURISTIC', '2': 4},
  ],
};

/// Descriptor for `ApprovalCapability`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List approvalCapabilityDescriptor = $convert.base64Decode(
    'ChJBcHByb3ZhbENhcGFiaWxpdHkSIwofQVBQUk9WQUxfQ0FQQUJJTElUWV9VTlNQRUNJRklFRB'
    'AAEhwKGEFQUFJPVkFMX0NBUEFCSUxJVFlfTk9ORRABEiIKHkFQUFJPVkFMX0NBUEFCSUxJVFlf'
    'TkFUSVZFX1JQQxACEhwKGEFQUFJPVkFMX0NBUEFCSUxJVFlfSE9PSxADEiUKIUFQUFJPVkFMX0'
    'NBUEFCSUxJVFlfUFRZX0hFVVJJU1RJQxAE');

@$core.Deprecated('Use streamingGranularityDescriptor instead')
const StreamingGranularity$json = {
  '1': 'StreamingGranularity',
  '2': [
    {'1': 'STREAMING_GRANULARITY_UNSPECIFIED', '2': 0},
    {'1': 'STREAMING_GRANULARITY_TURN', '2': 1},
    {'1': 'STREAMING_GRANULARITY_STEP', '2': 2},
    {'1': 'STREAMING_GRANULARITY_BLOCK', '2': 3},
    {'1': 'STREAMING_GRANULARITY_TOKEN', '2': 4},
  ],
};

/// Descriptor for `StreamingGranularity`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List streamingGranularityDescriptor = $convert.base64Decode(
    'ChRTdHJlYW1pbmdHcmFudWxhcml0eRIlCiFTVFJFQU1JTkdfR1JBTlVMQVJJVFlfVU5TUEVDSU'
    'ZJRUQQABIeChpTVFJFQU1JTkdfR1JBTlVMQVJJVFlfVFVSThABEh4KGlNUUkVBTUlOR19HUkFO'
    'VUxBUklUWV9TVEVQEAISHwobU1RSRUFNSU5HX0dSQU5VTEFSSVRZX0JMT0NLEAMSHwobU1RSRU'
    'FNSU5HX0dSQU5VTEFSSVRZX1RPS0VOEAQ=');

@$core.Deprecated('Use interruptCapabilityDescriptor instead')
const InterruptCapability$json = {
  '1': 'InterruptCapability',
  '2': [
    {'1': 'INTERRUPT_CAPABILITY_UNSPECIFIED', '2': 0},
    {'1': 'INTERRUPT_CAPABILITY_NONE', '2': 1},
    {'1': 'INTERRUPT_CAPABILITY_GRACEFUL_RPC', '2': 2},
    {'1': 'INTERRUPT_CAPABILITY_SIGINT', '2': 3},
  ],
};

/// Descriptor for `InterruptCapability`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List interruptCapabilityDescriptor = $convert.base64Decode(
    'ChNJbnRlcnJ1cHRDYXBhYmlsaXR5EiQKIElOVEVSUlVQVF9DQVBBQklMSVRZX1VOU1BFQ0lGSU'
    'VEEAASHQoZSU5URVJSVVBUX0NBUEFCSUxJVFlfTk9ORRABEiUKIUlOVEVSUlVQVF9DQVBBQklM'
    'SVRZX0dSQUNFRlVMX1JQQxACEh8KG0lOVEVSUlVQVF9DQVBBQklMSVRZX1NJR0lOVBAD');

@$core.Deprecated('Use runKindDescriptor instead')
const RunKind$json = {
  '1': 'RunKind',
  '2': [
    {'1': 'RUN_KIND_UNSPECIFIED', '2': 0},
    {'1': 'RUN_KIND_EXTERNAL_TURN', '2': 1},
    {'1': 'RUN_KIND_SUBAGENT', '2': 2},
    {'1': 'RUN_KIND_SWARM_MEMBER', '2': 3},
    {'1': 'RUN_KIND_BACKGROUND_TASK', '2': 4},
    {'1': 'RUN_KIND_BRANCH', '2': 5},
  ],
};

/// Descriptor for `RunKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List runKindDescriptor = $convert.base64Decode(
    'CgdSdW5LaW5kEhgKFFJVTl9LSU5EX1VOU1BFQ0lGSUVEEAASGgoWUlVOX0tJTkRfRVhURVJOQU'
    'xfVFVSThABEhUKEVJVTl9LSU5EX1NVQkFHRU5UEAISGQoVUlVOX0tJTkRfU1dBUk1fTUVNQkVS'
    'EAMSHAoYUlVOX0tJTkRfQkFDS0dST1VORF9UQVNLEAQSEwoPUlVOX0tJTkRfQlJBTkNIEAU=');

@$core.Deprecated('Use runStateDescriptor instead')
const RunState$json = {
  '1': 'RunState',
  '2': [
    {'1': 'RUN_STATE_UNSPECIFIED', '2': 0},
    {'1': 'RUN_STATE_OPEN', '2': 1},
    {'1': 'RUN_STATE_CLOSED', '2': 2},
    {'1': 'RUN_STATE_FAILED', '2': 3},
    {'1': 'RUN_STATE_STALE', '2': 4},
  ],
};

/// Descriptor for `RunState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List runStateDescriptor = $convert.base64Decode(
    'CghSdW5TdGF0ZRIZChVSVU5fU1RBVEVfVU5TUEVDSUZJRUQQABISCg5SVU5fU1RBVEVfT1BFTh'
    'ABEhQKEFJVTl9TVEFURV9DTE9TRUQQAhIUChBSVU5fU1RBVEVfRkFJTEVEEAMSEwoPUlVOX1NU'
    'QVRFX1NUQUxFEAQ=');

@$core.Deprecated('Use inputCapabilityDescriptor instead')
const InputCapability$json = {
  '1': 'InputCapability',
  '2': [
    {'1': 'INPUT_CAPABILITY_UNSPECIFIED', '2': 0},
    {'1': 'INPUT_CAPABILITY_NONE', '2': 1},
    {'1': 'INPUT_CAPABILITY_OBSERVE_ONLY', '2': 2},
    {'1': 'INPUT_CAPABILITY_NATIVE_RPC', '2': 3},
  ],
};

/// Descriptor for `InputCapability`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List inputCapabilityDescriptor = $convert.base64Decode(
    'Cg9JbnB1dENhcGFiaWxpdHkSIAocSU5QVVRfQ0FQQUJJTElUWV9VTlNQRUNJRklFRBAAEhkKFU'
    'lOUFVUX0NBUEFCSUxJVFlfTk9ORRABEiEKHUlOUFVUX0NBUEFCSUxJVFlfT0JTRVJWRV9PTkxZ'
    'EAISHwobSU5QVVRfQ0FQQUJJTElUWV9OQVRJVkVfUlBDEAM=');

@$core.Deprecated('Use inputReplyModeDescriptor instead')
const InputReplyMode$json = {
  '1': 'InputReplyMode',
  '2': [
    {'1': 'INPUT_REPLY_MODE_UNSPECIFIED', '2': 0},
    {'1': 'INPUT_REPLY_MODE_DESKTOP_ONLY', '2': 1},
    {'1': 'INPUT_REPLY_MODE_TEXT', '2': 2},
  ],
};

/// Descriptor for `InputReplyMode`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List inputReplyModeDescriptor = $convert.base64Decode(
    'Cg5JbnB1dFJlcGx5TW9kZRIgChxJTlBVVF9SRVBMWV9NT0RFX1VOU1BFQ0lGSUVEEAASIQodSU'
    '5QVVRfUkVQTFlfTU9ERV9ERVNLVE9QX09OTFkQARIZChVJTlBVVF9SRVBMWV9NT0RFX1RFWFQQ'
    'Ag==');

@$core.Deprecated('Use automationKindDescriptor instead')
const AutomationKind$json = {
  '1': 'AutomationKind',
  '2': [
    {'1': 'AUTOMATION_KIND_UNSPECIFIED', '2': 0},
    {'1': 'AUTOMATION_KIND_SCHEDULE', '2': 1},
    {'1': 'AUTOMATION_KIND_DAEMON', '2': 2},
  ],
};

/// Descriptor for `AutomationKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List automationKindDescriptor = $convert.base64Decode(
    'Cg5BdXRvbWF0aW9uS2luZBIfChtBVVRPTUFUSU9OX0tJTkRfVU5TUEVDSUZJRUQQABIcChhBVV'
    'RPTUFUSU9OX0tJTkRfU0NIRURVTEUQARIaChZBVVRPTUFUSU9OX0tJTkRfREFFTU9OEAI=');

@$core.Deprecated('Use inputOptionDescriptor instead')
const InputOption$json = {
  '1': 'InputOption',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'label', '3': 2, '4': 1, '5': 9, '10': 'label'},
    {'1': 'description', '3': 3, '4': 1, '5': 9, '10': 'description'},
  ],
};

/// Descriptor for `InputOption`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List inputOptionDescriptor = $convert.base64Decode(
    'CgtJbnB1dE9wdGlvbhIOCgJpZBgBIAEoCVICaWQSFAoFbGFiZWwYAiABKAlSBWxhYmVsEiAKC2'
    'Rlc2NyaXB0aW9uGAMgASgJUgtkZXNjcmlwdGlvbg==');

@$core.Deprecated('Use inputQuestionDescriptor instead')
const InputQuestion$json = {
  '1': 'InputQuestion',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'prompt', '3': 2, '4': 1, '5': 9, '10': 'prompt'},
    {'1': 'multi_select', '3': 3, '4': 1, '5': 8, '10': 'multiSelect'},
    {
      '1': 'options',
      '3': 4,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.InputOption',
      '10': 'options'
    },
  ],
};

/// Descriptor for `InputQuestion`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List inputQuestionDescriptor = $convert.base64Decode(
    'Cg1JbnB1dFF1ZXN0aW9uEg4KAmlkGAEgASgJUgJpZBIWCgZwcm9tcHQYAiABKAlSBnByb21wdB'
    'IhCgxtdWx0aV9zZWxlY3QYAyABKAhSC211bHRpU2VsZWN0EjEKB29wdGlvbnMYBCADKAsyFy5j'
    'b25kdWl0LnYzLklucHV0T3B0aW9uUgdvcHRpb25z');

@$core.Deprecated('Use pendingInputDescriptor instead')
const PendingInput$json = {
  '1': 'PendingInput',
  '2': [
    {'1': 'request_id', '3': 1, '4': 1, '5': 9, '10': 'requestId'},
    {'1': 'turn_id', '3': 2, '4': 1, '5': 9, '10': 'turnId'},
    {'1': 'title', '3': 3, '4': 1, '5': 9, '10': 'title'},
    {'1': 'summary', '3': 4, '4': 1, '5': 9, '10': 'summary'},
    {
      '1': 'questions',
      '3': 5,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.InputQuestion',
      '10': 'questions'
    },
    {
      '1': 'reply_mode',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.InputReplyMode',
      '10': 'replyMode'
    },
    {'1': 'desktop_hint', '3': 7, '4': 1, '5': 9, '10': 'desktopHint'},
    {'1': 'created_at_ms', '3': 8, '4': 1, '5': 3, '10': 'createdAtMs'},
    {'1': 'incomplete', '3': 9, '4': 1, '5': 8, '10': 'incomplete'},
  ],
};

/// Descriptor for `PendingInput`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List pendingInputDescriptor = $convert.base64Decode(
    'CgxQZW5kaW5nSW5wdXQSHQoKcmVxdWVzdF9pZBgBIAEoCVIJcmVxdWVzdElkEhcKB3R1cm5faW'
    'QYAiABKAlSBnR1cm5JZBIUCgV0aXRsZRgDIAEoCVIFdGl0bGUSGAoHc3VtbWFyeRgEIAEoCVIH'
    'c3VtbWFyeRI3CglxdWVzdGlvbnMYBSADKAsyGS5jb25kdWl0LnYzLklucHV0UXVlc3Rpb25SCX'
    'F1ZXN0aW9ucxI5CgpyZXBseV9tb2RlGAYgASgOMhouY29uZHVpdC52My5JbnB1dFJlcGx5TW9k'
    'ZVIJcmVwbHlNb2RlEiEKDGRlc2t0b3BfaGludBgHIAEoCVILZGVza3RvcEhpbnQSIgoNY3JlYX'
    'RlZF9hdF9tcxgIIAEoA1ILY3JlYXRlZEF0TXMSHgoKaW5jb21wbGV0ZRgJIAEoCFIKaW5jb21w'
    'bGV0ZQ==');

@$core.Deprecated('Use capabilitiesDescriptor instead')
const Capabilities$json = {
  '1': 'Capabilities',
  '2': [
    {
      '1': 'interactive_approval',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.ApprovalCapability',
      '10': 'interactiveApproval'
    },
    {
      '1': 'approval_arg_overwrite',
      '3': 2,
      '4': 1,
      '5': 8,
      '10': 'approvalArgOverwrite'
    },
    {
      '1': 'streaming_granularity',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.StreamingGranularity',
      '10': 'streamingGranularity'
    },
    {'1': 'structured_diff', '3': 4, '4': 1, '5': 8, '10': 'structuredDiff'},
    {'1': 'subagent_graph', '3': 5, '4': 1, '5': 8, '10': 'subagentGraph'},
    {'1': 'artifacts', '3': 6, '4': 1, '5': 8, '10': 'artifacts'},
    {
      '1': 'interrupt',
      '3': 7,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.InterruptCapability',
      '10': 'interrupt'
    },
    {'1': 'steer', '3': 8, '4': 1, '5': 8, '10': 'steer'},
    {'1': 'send_message', '3': 9, '4': 1, '5': 8, '10': 'sendMessage'},
    {'1': 'create_session', '3': 10, '4': 1, '5': 8, '10': 'createSession'},
    {
      '1': 'attach_existing_desktop_session',
      '3': 11,
      '4': 1,
      '5': 8,
      '10': 'attachExistingDesktopSession'
    },
    {'1': 'raw_terminal', '3': 12, '4': 1, '5': 8, '10': 'rawTerminal'},
    {
      '1': 'history_pagination',
      '3': 13,
      '4': 1,
      '5': 8,
      '10': 'historyPagination'
    },
    {'1': 'message_queue', '3': 14, '4': 1, '5': 8, '10': 'messageQueue'},
    {'1': 'file_access', '3': 15, '4': 1, '5': 8, '10': 'fileAccess'},
    {'1': 'automations', '3': 16, '4': 1, '5': 8, '10': 'automations'},
    {
      '1': 'can_rename_session',
      '3': 17,
      '4': 1,
      '5': 8,
      '10': 'canRenameSession'
    },
    {'1': 'can_pin_session', '3': 18, '4': 1, '5': 8, '10': 'canPinSession'},
    {
      '1': 'can_archive_session',
      '3': 19,
      '4': 1,
      '5': 8,
      '10': 'canArchiveSession'
    },
    {
      '1': 'can_delete_session',
      '3': 20,
      '4': 1,
      '5': 8,
      '10': 'canDeleteSession'
    },
    {
      '1': 'model_scope',
      '3': 21,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.ControlScope',
      '10': 'modelScope'
    },
    {
      '1': 'slash_command_scope',
      '3': 22,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.ControlScope',
      '10': 'slashCommandScope'
    },
    {
      '1': 'permission_scope',
      '3': 23,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.ControlScope',
      '10': 'permissionScope'
    },
    {
      '1': 'supported_attachments',
      '3': 24,
      '4': 3,
      '5': 9,
      '10': 'supportedAttachments'
    },
    {
      '1': 'vendor_extensions',
      '3': 29,
      '4': 3,
      '5': 9,
      '10': 'vendorExtensions'
    },
    {
      '1': 'interactive_input',
      '3': 30,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.InputCapability',
      '10': 'interactiveInput'
    },
  ],
  '9': [
    {'1': 25, '2': 26},
    {'1': 26, '2': 27},
    {'1': 27, '2': 28},
    {'1': 28, '2': 29},
  ],
  '10': [
    'account_switch_mode',
    'device_code_login',
    'api_key_profile',
    'oauth_home_profile'
  ],
};

/// Descriptor for `Capabilities`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List capabilitiesDescriptor = $convert.base64Decode(
    'CgxDYXBhYmlsaXRpZXMSUQoUaW50ZXJhY3RpdmVfYXBwcm92YWwYASABKA4yHi5jb25kdWl0Ln'
    'YzLkFwcHJvdmFsQ2FwYWJpbGl0eVITaW50ZXJhY3RpdmVBcHByb3ZhbBI0ChZhcHByb3ZhbF9h'
    'cmdfb3ZlcndyaXRlGAIgASgIUhRhcHByb3ZhbEFyZ092ZXJ3cml0ZRJVChVzdHJlYW1pbmdfZ3'
    'JhbnVsYXJpdHkYAyABKA4yIC5jb25kdWl0LnYzLlN0cmVhbWluZ0dyYW51bGFyaXR5UhRzdHJl'
    'YW1pbmdHcmFudWxhcml0eRInCg9zdHJ1Y3R1cmVkX2RpZmYYBCABKAhSDnN0cnVjdHVyZWREaW'
    'ZmEiUKDnN1YmFnZW50X2dyYXBoGAUgASgIUg1zdWJhZ2VudEdyYXBoEhwKCWFydGlmYWN0cxgG'
    'IAEoCFIJYXJ0aWZhY3RzEj0KCWludGVycnVwdBgHIAEoDjIfLmNvbmR1aXQudjMuSW50ZXJydX'
    'B0Q2FwYWJpbGl0eVIJaW50ZXJydXB0EhQKBXN0ZWVyGAggASgIUgVzdGVlchIhCgxzZW5kX21l'
    'c3NhZ2UYCSABKAhSC3NlbmRNZXNzYWdlEiUKDmNyZWF0ZV9zZXNzaW9uGAogASgIUg1jcmVhdG'
    'VTZXNzaW9uEkUKH2F0dGFjaF9leGlzdGluZ19kZXNrdG9wX3Nlc3Npb24YCyABKAhSHGF0dGFj'
    'aEV4aXN0aW5nRGVza3RvcFNlc3Npb24SIQoMcmF3X3Rlcm1pbmFsGAwgASgIUgtyYXdUZXJtaW'
    '5hbBItChJoaXN0b3J5X3BhZ2luYXRpb24YDSABKAhSEWhpc3RvcnlQYWdpbmF0aW9uEiMKDW1l'
    'c3NhZ2VfcXVldWUYDiABKAhSDG1lc3NhZ2VRdWV1ZRIfCgtmaWxlX2FjY2VzcxgPIAEoCFIKZm'
    'lsZUFjY2VzcxIgCgthdXRvbWF0aW9ucxgQIAEoCFILYXV0b21hdGlvbnMSLAoSY2FuX3JlbmFt'
    'ZV9zZXNzaW9uGBEgASgIUhBjYW5SZW5hbWVTZXNzaW9uEiYKD2Nhbl9waW5fc2Vzc2lvbhgSIA'
    'EoCFINY2FuUGluU2Vzc2lvbhIuChNjYW5fYXJjaGl2ZV9zZXNzaW9uGBMgASgIUhFjYW5BcmNo'
    'aXZlU2Vzc2lvbhIsChJjYW5fZGVsZXRlX3Nlc3Npb24YFCABKAhSEGNhbkRlbGV0ZVNlc3Npb2'
    '4SOQoLbW9kZWxfc2NvcGUYFSABKA4yGC5jb25kdWl0LnYzLkNvbnRyb2xTY29wZVIKbW9kZWxT'
    'Y29wZRJIChNzbGFzaF9jb21tYW5kX3Njb3BlGBYgASgOMhguY29uZHVpdC52My5Db250cm9sU2'
    'NvcGVSEXNsYXNoQ29tbWFuZFNjb3BlEkMKEHBlcm1pc3Npb25fc2NvcGUYFyABKA4yGC5jb25k'
    'dWl0LnYzLkNvbnRyb2xTY29wZVIPcGVybWlzc2lvblNjb3BlEjMKFXN1cHBvcnRlZF9hdHRhY2'
    'htZW50cxgYIAMoCVIUc3VwcG9ydGVkQXR0YWNobWVudHMSKwoRdmVuZG9yX2V4dGVuc2lvbnMY'
    'HSADKAlSEHZlbmRvckV4dGVuc2lvbnMSSAoRaW50ZXJhY3RpdmVfaW5wdXQYHiABKA4yGy5jb2'
    '5kdWl0LnYzLklucHV0Q2FwYWJpbGl0eVIQaW50ZXJhY3RpdmVJbnB1dEoECBkQGkoECBoQG0oE'
    'CBsQHEoECBwQHVITYWNjb3VudF9zd2l0Y2hfbW9kZVIRZGV2aWNlX2NvZGVfbG9naW5SD2FwaV'
    '9rZXlfcHJvZmlsZVISb2F1dGhfaG9tZV9wcm9maWxl');

@$core.Deprecated('Use agentRowDescriptor instead')
const AgentRow$json = {
  '1': 'AgentRow',
  '2': [
    {'1': 'agent_id', '3': 1, '4': 1, '5': 9, '10': 'agentId'},
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'version', '3': 3, '4': 1, '5': 9, '10': 'version'},
    {'1': 'available', '3': 4, '4': 1, '5': 8, '10': 'available'},
    {
      '1': 'unavailable_reason',
      '3': 5,
      '4': 1,
      '5': 9,
      '10': 'unavailableReason'
    },
    {
      '1': 'default_capabilities',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.Capabilities',
      '10': 'defaultCapabilities'
    },
    {
      '1': 'quota',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.AgentQuota',
      '10': 'quota'
    },
    {'1': 'sources_rev', '3': 10, '4': 1, '5': 4, '10': 'sourcesRev'},
    {'1': 'usage_rev', '3': 11, '4': 1, '5': 4, '10': 'usageRev'},
    {'1': 'indexing', '3': 12, '4': 1, '5': 8, '10': 'indexing'},
    {'1': 'catalog_rev', '3': 13, '4': 1, '5': 4, '10': 'catalogRev'},
    {'1': 'can_create', '3': 14, '4': 1, '5': 8, '10': 'canCreate'},
    {
      '1': 'session_source_count',
      '3': 15,
      '4': 1,
      '5': 13,
      '10': 'sessionSourceCount'
    },
    {
      '1': 'usage_source_count',
      '3': 16,
      '4': 1,
      '5': 13,
      '10': 'usageSourceCount'
    },
  ],
  '9': [
    {'1': 6, '2': 7},
    {'1': 7, '2': 8},
  ],
  '10': ['default_account_id', 'auto_failover'],
};

/// Descriptor for `AgentRow`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List agentRowDescriptor = $convert.base64Decode(
    'CghBZ2VudFJvdxIZCghhZ2VudF9pZBgBIAEoCVIHYWdlbnRJZBIhCgxkaXNwbGF5X25hbWUYAi'
    'ABKAlSC2Rpc3BsYXlOYW1lEhgKB3ZlcnNpb24YAyABKAlSB3ZlcnNpb24SHAoJYXZhaWxhYmxl'
    'GAQgASgIUglhdmFpbGFibGUSLQoSdW5hdmFpbGFibGVfcmVhc29uGAUgASgJUhF1bmF2YWlsYW'
    'JsZVJlYXNvbhJLChRkZWZhdWx0X2NhcGFiaWxpdGllcxgIIAEoCzIYLmNvbmR1aXQudjMuQ2Fw'
    'YWJpbGl0aWVzUhNkZWZhdWx0Q2FwYWJpbGl0aWVzEiwKBXF1b3RhGAkgASgLMhYuY29uZHVpdC'
    '52My5BZ2VudFF1b3RhUgVxdW90YRIfCgtzb3VyY2VzX3JldhgKIAEoBFIKc291cmNlc1JldhIb'
    'Cgl1c2FnZV9yZXYYCyABKARSCHVzYWdlUmV2EhoKCGluZGV4aW5nGAwgASgIUghpbmRleGluZx'
    'IfCgtjYXRhbG9nX3JldhgNIAEoBFIKY2F0YWxvZ1JldhIdCgpjYW5fY3JlYXRlGA4gASgIUglj'
    'YW5DcmVhdGUSMAoUc2Vzc2lvbl9zb3VyY2VfY291bnQYDyABKA1SEnNlc3Npb25Tb3VyY2VDb3'
    'VudBIsChJ1c2FnZV9zb3VyY2VfY291bnQYECABKA1SEHVzYWdlU291cmNlQ291bnRKBAgGEAdK'
    'BAgHEAhSEmRlZmF1bHRfYWNjb3VudF9pZFINYXV0b19mYWlsb3Zlcg==');

@$core.Deprecated('Use workspaceRowDescriptor instead')
const WorkspaceRow$json = {
  '1': 'WorkspaceRow',
  '2': [
    {'1': 'workspace_id', '3': 1, '4': 1, '5': 9, '10': 'workspaceId'},
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'root_display', '3': 3, '4': 1, '5': 9, '10': 'rootDisplay'},
    {
      '1': 'kind',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.WorkspaceKind',
      '10': 'kind'
    },
    {'1': 'git_branch', '3': 5, '4': 1, '5': 9, '10': 'gitBranch'},
    {'1': 'sort_key', '3': 6, '4': 1, '5': 9, '10': 'sortKey'},
    {'1': 'running_count', '3': 7, '4': 1, '5': 5, '10': 'runningCount'},
    {'1': 'attention_count', '3': 8, '4': 1, '5': 5, '10': 'attentionCount'},
    {'1': 'session_count', '3': 9, '4': 1, '5': 5, '10': 'sessionCount'},
    {'1': 'hidden', '3': 10, '4': 1, '5': 8, '10': 'hidden'},
  ],
};

/// Descriptor for `WorkspaceRow`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List workspaceRowDescriptor = $convert.base64Decode(
    'CgxXb3Jrc3BhY2VSb3cSIQoMd29ya3NwYWNlX2lkGAEgASgJUgt3b3Jrc3BhY2VJZBIhCgxkaX'
    'NwbGF5X25hbWUYAiABKAlSC2Rpc3BsYXlOYW1lEiEKDHJvb3RfZGlzcGxheRgDIAEoCVILcm9v'
    'dERpc3BsYXkSLQoEa2luZBgEIAEoDjIZLmNvbmR1aXQudjMuV29ya3NwYWNlS2luZFIEa2luZB'
    'IdCgpnaXRfYnJhbmNoGAUgASgJUglnaXRCcmFuY2gSGQoIc29ydF9rZXkYBiABKAlSB3NvcnRL'
    'ZXkSIwoNcnVubmluZ19jb3VudBgHIAEoBVIMcnVubmluZ0NvdW50EicKD2F0dGVudGlvbl9jb3'
    'VudBgIIAEoBVIOYXR0ZW50aW9uQ291bnQSIwoNc2Vzc2lvbl9jb3VudBgJIAEoBVIMc2Vzc2lv'
    'bkNvdW50EhYKBmhpZGRlbhgKIAEoCFIGaGlkZGVu');

@$core.Deprecated('Use runInfoDescriptor instead')
const RunInfo$json = {
  '1': 'RunInfo',
  '2': [
    {'1': 'run_id', '3': 1, '4': 1, '5': 9, '10': 'runId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {
      '1': 'kind',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.RunKind',
      '10': 'kind'
    },
    {
      '1': 'state',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.RunState',
      '10': 'state'
    },
    {'1': 'label', '3': 5, '4': 1, '5': 9, '10': 'label'},
    {'1': 'child_session_id', '3': 6, '4': 1, '5': 9, '10': 'childSessionId'},
    {'1': 'opened_at_ms', '3': 7, '4': 1, '5': 3, '10': 'openedAtMs'},
    {'1': 'last_seen_at_ms', '3': 8, '4': 1, '5': 3, '10': 'lastSeenAtMs'},
    {'1': 'closed_at_ms', '3': 9, '4': 1, '5': 3, '10': 'closedAtMs'},
  ],
};

/// Descriptor for `RunInfo`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runInfoDescriptor = $convert.base64Decode(
    'CgdSdW5JbmZvEhUKBnJ1bl9pZBgBIAEoCVIFcnVuSWQSHQoKc2Vzc2lvbl9pZBgCIAEoCVIJc2'
    'Vzc2lvbklkEicKBGtpbmQYAyABKA4yEy5jb25kdWl0LnYzLlJ1bktpbmRSBGtpbmQSKgoFc3Rh'
    'dGUYBCABKA4yFC5jb25kdWl0LnYzLlJ1blN0YXRlUgVzdGF0ZRIUCgVsYWJlbBgFIAEoCVIFbG'
    'FiZWwSKAoQY2hpbGRfc2Vzc2lvbl9pZBgGIAEoCVIOY2hpbGRTZXNzaW9uSWQSIAoMb3BlbmVk'
    'X2F0X21zGAcgASgDUgpvcGVuZWRBdE1zEiUKD2xhc3Rfc2Vlbl9hdF9tcxgIIAEoA1IMbGFzdF'
    'NlZW5BdE1zEiAKDGNsb3NlZF9hdF9tcxgJIAEoA1IKY2xvc2VkQXRNcw==');

@$core.Deprecated('Use historyWindowDescriptor instead')
const HistoryWindow$json = {
  '1': 'HistoryWindow',
  '2': [
    {'1': 'has_older', '3': 1, '4': 1, '5': 8, '10': 'hasOlder'},
    {'1': 'oldest_cursor', '3': 2, '4': 1, '5': 9, '10': 'oldestCursor'},
  ],
};

/// Descriptor for `HistoryWindow`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List historyWindowDescriptor = $convert.base64Decode(
    'Cg1IaXN0b3J5V2luZG93EhsKCWhhc19vbGRlchgBIAEoCFIIaGFzT2xkZXISIwoNb2xkZXN0X2'
    'N1cnNvchgCIAEoCVIMb2xkZXN0Q3Vyc29y');

@$core.Deprecated('Use collaborationSummaryDescriptor instead')
const CollaborationSummary$json = {
  '1': 'CollaborationSummary',
  '2': [
    {
      '1': 'has_subagent_graph',
      '3': 1,
      '4': 1,
      '5': 8,
      '10': 'hasSubagentGraph'
    },
    {'1': 'branch_count', '3': 2, '4': 1, '5': 5, '10': 'branchCount'},
    {'1': 'parent_session_id', '3': 3, '4': 1, '5': 9, '10': 'parentSessionId'},
    {'1': 'root_session_id', '3': 4, '4': 1, '5': 9, '10': 'rootSessionId'},
    {'1': 'parent_title', '3': 5, '4': 1, '5': 9, '10': 'parentTitle'},
  ],
};

/// Descriptor for `CollaborationSummary`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List collaborationSummaryDescriptor = $convert.base64Decode(
    'ChRDb2xsYWJvcmF0aW9uU3VtbWFyeRIsChJoYXNfc3ViYWdlbnRfZ3JhcGgYASABKAhSEGhhc1'
    'N1YmFnZW50R3JhcGgSIQoMYnJhbmNoX2NvdW50GAIgASgFUgticmFuY2hDb3VudBIqChFwYXJl'
    'bnRfc2Vzc2lvbl9pZBgDIAEoCVIPcGFyZW50U2Vzc2lvbklkEiYKD3Jvb3Rfc2Vzc2lvbl9pZB'
    'gEIAEoCVINcm9vdFNlc3Npb25JZBIhCgxwYXJlbnRfdGl0bGUYBSABKAlSC3BhcmVudFRpdGxl');

@$core.Deprecated('Use usageMetricsDescriptor instead')
const UsageMetrics$json = {
  '1': 'UsageMetrics',
  '2': [
    {'1': 'input_tokens', '3': 1, '4': 1, '5': 3, '10': 'inputTokens'},
    {'1': 'output_tokens', '3': 2, '4': 1, '5': 3, '10': 'outputTokens'},
    {
      '1': 'cached_input_tokens',
      '3': 3,
      '4': 1,
      '5': 3,
      '10': 'cachedInputTokens'
    },
    {'1': 'reasoning_tokens', '3': 4, '4': 1, '5': 3, '10': 'reasoningTokens'},
    {
      '1': 'estimated_cost_usd',
      '3': 5,
      '4': 1,
      '5': 1,
      '10': 'estimatedCostUsd'
    },
  ],
};

/// Descriptor for `UsageMetrics`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List usageMetricsDescriptor = $convert.base64Decode(
    'CgxVc2FnZU1ldHJpY3MSIQoMaW5wdXRfdG9rZW5zGAEgASgDUgtpbnB1dFRva2VucxIjCg1vdX'
    'RwdXRfdG9rZW5zGAIgASgDUgxvdXRwdXRUb2tlbnMSLgoTY2FjaGVkX2lucHV0X3Rva2VucxgD'
    'IAEoA1IRY2FjaGVkSW5wdXRUb2tlbnMSKQoQcmVhc29uaW5nX3Rva2VucxgEIAEoA1IPcmVhc2'
    '9uaW5nVG9rZW5zEiwKEmVzdGltYXRlZF9jb3N0X3VzZBgFIAEoAVIQZXN0aW1hdGVkQ29zdFVz'
    'ZA==');

@$core.Deprecated('Use sessionRowDescriptor instead')
const SessionRow$json = {
  '1': 'SessionRow',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'workspace_id', '3': 2, '4': 1, '5': 9, '10': 'workspaceId'},
    {'1': 'workspace_name', '3': 3, '4': 1, '5': 9, '10': 'workspaceName'},
    {'1': 'agent_id', '3': 4, '4': 1, '5': 9, '10': 'agentId'},
    {'1': 'title', '3': 7, '4': 1, '5': 9, '10': 'title'},
    {
      '1': 'phase',
      '3': 8,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.SessionPhase',
      '10': 'phase'
    },
    {'1': 'phase_label', '3': 9, '4': 1, '5': 9, '10': 'phaseLabel'},
    {'1': 'phase_since_ms', '3': 10, '4': 1, '5': 3, '10': 'phaseSinceMs'},
    {'1': 'attention_flags', '3': 11, '4': 1, '5': 13, '10': 'attentionFlags'},
    {
      '1': 'attention_summary',
      '3': 12,
      '4': 1,
      '5': 9,
      '10': 'attentionSummary'
    },
    {
      '1': 'pending_approval_count',
      '3': 13,
      '4': 1,
      '5': 5,
      '10': 'pendingApprovalCount'
    },
    {'1': 'queue_count', '3': 14, '4': 1, '5': 5, '10': 'queueCount'},
    {'1': 'queue_paused', '3': 15, '4': 1, '5': 8, '10': 'queuePaused'},
    {'1': 'active_children', '3': 16, '4': 1, '5': 5, '10': 'activeChildren'},
    {'1': 'active_runs', '3': 17, '4': 1, '5': 5, '10': 'activeRuns'},
    {
      '1': 'active_model_label',
      '3': 18,
      '4': 1,
      '5': 9,
      '10': 'activeModelLabel'
    },
    {'1': 'has_draft', '3': 19, '4': 1, '5': 8, '10': 'hasDraft'},
    {'1': 'pinned', '3': 20, '4': 1, '5': 8, '10': 'pinned'},
    {'1': 'starred', '3': 21, '4': 1, '5': 8, '10': 'starred'},
    {'1': 'archived', '3': 22, '4': 1, '5': 8, '10': 'archived'},
    {
      '1': 'kind',
      '3': 23,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.SessionKind',
      '10': 'kind'
    },
    {
      '1': 'origin',
      '3': 24,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.SessionOrigin',
      '10': 'origin'
    },
    {
      '1': 'parent_session_id',
      '3': 25,
      '4': 1,
      '5': 9,
      '10': 'parentSessionId'
    },
    {'1': 'branch_count', '3': 26, '4': 1, '5': 5, '10': 'branchCount'},
    {
      '1': 'section',
      '3': 27,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.DirectorySection',
      '10': 'section'
    },
    {'1': 'visible_in_main', '3': 28, '4': 1, '5': 8, '10': 'visibleInMain'},
    {'1': 'sort_key', '3': 29, '4': 1, '5': 9, '10': 'sortKey'},
    {'1': 'created_at_ms', '3': 30, '4': 1, '5': 3, '10': 'createdAtMs'},
    {'1': 'updated_at_ms', '3': 31, '4': 1, '5': 3, '10': 'updatedAtMs'},
    {
      '1': 'pending_input_count',
      '3': 32,
      '4': 1,
      '5': 5,
      '10': 'pendingInputCount'
    },
    {'1': 'phase_reason', '3': 33, '4': 1, '5': 9, '10': 'phaseReason'},
    {'1': 'action_mask', '3': 34, '4': 1, '5': 13, '10': 'actionMask'},
    {
      '1': 'action_block_reason',
      '3': 35,
      '4': 1,
      '5': 9,
      '10': 'actionBlockReason'
    },
    {'1': 'source_id', '3': 36, '4': 1, '5': 9, '10': 'sourceId'},
    {'1': 'source_label', '3': 37, '4': 1, '5': 9, '10': 'sourceLabel'},
    {'1': 'source_read_only', '3': 38, '4': 1, '5': 8, '10': 'sourceReadOnly'},
  ],
  '9': [
    {'1': 5, '2': 6},
    {'1': 6, '2': 7},
  ],
  '10': ['account_id', 'account_label'],
};

/// Descriptor for `SessionRow`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionRowDescriptor = $convert.base64Decode(
    'CgpTZXNzaW9uUm93Eh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZBIhCgx3b3Jrc3BhY2'
    'VfaWQYAiABKAlSC3dvcmtzcGFjZUlkEiUKDndvcmtzcGFjZV9uYW1lGAMgASgJUg13b3Jrc3Bh'
    'Y2VOYW1lEhkKCGFnZW50X2lkGAQgASgJUgdhZ2VudElkEhQKBXRpdGxlGAcgASgJUgV0aXRsZR'
    'IuCgVwaGFzZRgIIAEoDjIYLmNvbmR1aXQudjMuU2Vzc2lvblBoYXNlUgVwaGFzZRIfCgtwaGFz'
    'ZV9sYWJlbBgJIAEoCVIKcGhhc2VMYWJlbBIkCg5waGFzZV9zaW5jZV9tcxgKIAEoA1IMcGhhc2'
    'VTaW5jZU1zEicKD2F0dGVudGlvbl9mbGFncxgLIAEoDVIOYXR0ZW50aW9uRmxhZ3MSKwoRYXR0'
    'ZW50aW9uX3N1bW1hcnkYDCABKAlSEGF0dGVudGlvblN1bW1hcnkSNAoWcGVuZGluZ19hcHByb3'
    'ZhbF9jb3VudBgNIAEoBVIUcGVuZGluZ0FwcHJvdmFsQ291bnQSHwoLcXVldWVfY291bnQYDiAB'
    'KAVSCnF1ZXVlQ291bnQSIQoMcXVldWVfcGF1c2VkGA8gASgIUgtxdWV1ZVBhdXNlZBInCg9hY3'
    'RpdmVfY2hpbGRyZW4YECABKAVSDmFjdGl2ZUNoaWxkcmVuEh8KC2FjdGl2ZV9ydW5zGBEgASgF'
    'UgphY3RpdmVSdW5zEiwKEmFjdGl2ZV9tb2RlbF9sYWJlbBgSIAEoCVIQYWN0aXZlTW9kZWxMYW'
    'JlbBIbCgloYXNfZHJhZnQYEyABKAhSCGhhc0RyYWZ0EhYKBnBpbm5lZBgUIAEoCFIGcGlubmVk'
    'EhgKB3N0YXJyZWQYFSABKAhSB3N0YXJyZWQSGgoIYXJjaGl2ZWQYFiABKAhSCGFyY2hpdmVkEi'
    'sKBGtpbmQYFyABKA4yFy5jb25kdWl0LnYzLlNlc3Npb25LaW5kUgRraW5kEjEKBm9yaWdpbhgY'
    'IAEoDjIZLmNvbmR1aXQudjMuU2Vzc2lvbk9yaWdpblIGb3JpZ2luEioKEXBhcmVudF9zZXNzaW'
    '9uX2lkGBkgASgJUg9wYXJlbnRTZXNzaW9uSWQSIQoMYnJhbmNoX2NvdW50GBogASgFUgticmFu'
    'Y2hDb3VudBI2CgdzZWN0aW9uGBsgASgOMhwuY29uZHVpdC52My5EaXJlY3RvcnlTZWN0aW9uUg'
    'dzZWN0aW9uEiYKD3Zpc2libGVfaW5fbWFpbhgcIAEoCFINdmlzaWJsZUluTWFpbhIZCghzb3J0'
    'X2tleRgdIAEoCVIHc29ydEtleRIiCg1jcmVhdGVkX2F0X21zGB4gASgDUgtjcmVhdGVkQXRNcx'
    'IiCg11cGRhdGVkX2F0X21zGB8gASgDUgt1cGRhdGVkQXRNcxIuChNwZW5kaW5nX2lucHV0X2Nv'
    'dW50GCAgASgFUhFwZW5kaW5nSW5wdXRDb3VudBIhCgxwaGFzZV9yZWFzb24YISABKAlSC3BoYX'
    'NlUmVhc29uEh8KC2FjdGlvbl9tYXNrGCIgASgNUgphY3Rpb25NYXNrEi4KE2FjdGlvbl9ibG9j'
    'a19yZWFzb24YIyABKAlSEWFjdGlvbkJsb2NrUmVhc29uEhsKCXNvdXJjZV9pZBgkIAEoCVIIc2'
    '91cmNlSWQSIQoMc291cmNlX2xhYmVsGCUgASgJUgtzb3VyY2VMYWJlbBIoChBzb3VyY2VfcmVh'
    'ZF9vbmx5GCYgASgIUg5zb3VyY2VSZWFkT25seUoECAUQBkoECAYQB1IKYWNjb3VudF9pZFINYW'
    'Njb3VudF9sYWJlbA==');

@$core.Deprecated('Use sessionDetailDescriptor instead')
const SessionDetail$json = {
  '1': 'SessionDetail',
  '2': [
    {
      '1': 'row',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionRow',
      '10': 'row'
    },
    {'1': 'native_id', '3': 2, '4': 1, '5': 9, '10': 'nativeId'},
    {
      '1': 'capabilities',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.Capabilities',
      '10': 'capabilities'
    },
    {'1': 'readonly_hint', '3': 4, '4': 1, '5': 9, '10': 'readonlyHint'},
    {
      '1': 'config',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionConfig',
      '10': 'config'
    },
    {
      '1': 'runs',
      '3': 7,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.RunInfo',
      '10': 'runs'
    },
    {
      '1': 'history',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.HistoryWindow',
      '10': 'history'
    },
    {
      '1': 'collaboration',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.CollaborationSummary',
      '10': 'collaboration'
    },
    {
      '1': 'usage',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.UsageMetrics',
      '10': 'usage'
    },
    {
      '1': 'context_usage',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ContextUsageSnapshot',
      '10': 'contextUsage'
    },
    {'1': 'tags', '3': 12, '4': 3, '5': 9, '10': 'tags'},
    {'1': 'head_seq', '3': 14, '4': 1, '5': 4, '10': 'headSeq'},
    {
      '1': 'pending_inputs',
      '3': 15,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.PendingInput',
      '10': 'pendingInputs'
    },
  ],
  '9': [
    {'1': 6, '2': 7},
    {'1': 13, '2': 14},
  ],
  '10': ['pending_account_switch', 'account_switch_suggestion'],
};

/// Descriptor for `SessionDetail`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionDetailDescriptor = $convert.base64Decode(
    'Cg1TZXNzaW9uRGV0YWlsEigKA3JvdxgBIAEoCzIWLmNvbmR1aXQudjMuU2Vzc2lvblJvd1IDcm'
    '93EhsKCW5hdGl2ZV9pZBgCIAEoCVIIbmF0aXZlSWQSPAoMY2FwYWJpbGl0aWVzGAMgASgLMhgu'
    'Y29uZHVpdC52My5DYXBhYmlsaXRpZXNSDGNhcGFiaWxpdGllcxIjCg1yZWFkb25seV9oaW50GA'
    'QgASgJUgxyZWFkb25seUhpbnQSMQoGY29uZmlnGAUgASgLMhkuY29uZHVpdC52My5TZXNzaW9u'
    'Q29uZmlnUgZjb25maWcSJwoEcnVucxgHIAMoCzITLmNvbmR1aXQudjMuUnVuSW5mb1IEcnVucx'
    'IzCgdoaXN0b3J5GAggASgLMhkuY29uZHVpdC52My5IaXN0b3J5V2luZG93UgdoaXN0b3J5EkYK'
    'DWNvbGxhYm9yYXRpb24YCSABKAsyIC5jb25kdWl0LnYzLkNvbGxhYm9yYXRpb25TdW1tYXJ5Ug'
    '1jb2xsYWJvcmF0aW9uEi4KBXVzYWdlGAogASgLMhguY29uZHVpdC52My5Vc2FnZU1ldHJpY3NS'
    'BXVzYWdlEkUKDWNvbnRleHRfdXNhZ2UYCyABKAsyIC5jb25kdWl0LnYzLkNvbnRleHRVc2FnZV'
    'NuYXBzaG90Ugxjb250ZXh0VXNhZ2USEgoEdGFncxgMIAMoCVIEdGFncxIZCghoZWFkX3NlcRgO'
    'IAEoBFIHaGVhZFNlcRI/Cg5wZW5kaW5nX2lucHV0cxgPIAMoCzIYLmNvbmR1aXQudjMuUGVuZG'
    'luZ0lucHV0Ug1wZW5kaW5nSW5wdXRzSgQIBhAHSgQIDRAOUhZwZW5kaW5nX2FjY291bnRfc3dp'
    'dGNoUhlhY2NvdW50X3N3aXRjaF9zdWdnZXN0aW9u');

@$core.Deprecated('Use automationJobDescriptor instead')
const AutomationJob$json = {
  '1': 'AutomationJob',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'agent_id', '3': 2, '4': 1, '5': 9, '10': 'agentId'},
    {'1': 'name', '3': 3, '4': 1, '5': 9, '10': 'name'},
    {'1': 'description', '3': 4, '4': 1, '5': 9, '10': 'description'},
    {
      '1': 'kind',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.AutomationKind',
      '10': 'kind'
    },
    {'1': 'schedule_text', '3': 6, '4': 1, '5': 9, '10': 'scheduleText'},
    {'1': 'prompt', '3': 7, '4': 1, '5': 9, '10': 'prompt'},
    {'1': 'model', '3': 8, '4': 1, '5': 9, '10': 'model'},
    {'1': 'restart_policy', '3': 9, '4': 1, '5': 9, '10': 'restartPolicy'},
    {'1': 'can_run_now', '3': 10, '4': 1, '5': 8, '10': 'canRunNow'},
    {'1': 'can_toggle', '3': 11, '4': 1, '5': 8, '10': 'canToggle'},
    {'1': 'protected', '3': 12, '4': 1, '5': 8, '10': 'protected'},
    {
      '1': 'last_run_session_id',
      '3': 13,
      '4': 1,
      '5': 9,
      '10': 'lastRunSessionId'
    },
    {
      '1': 'last_run_phase',
      '3': 14,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.SessionPhase',
      '10': 'lastRunPhase'
    },
    {'1': 'last_run_at_ms', '3': 15, '4': 1, '5': 3, '10': 'lastRunAtMs'},
  ],
};

/// Descriptor for `AutomationJob`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List automationJobDescriptor = $convert.base64Decode(
    'Cg1BdXRvbWF0aW9uSm9iEg4KAmlkGAEgASgJUgJpZBIZCghhZ2VudF9pZBgCIAEoCVIHYWdlbn'
    'RJZBISCgRuYW1lGAMgASgJUgRuYW1lEiAKC2Rlc2NyaXB0aW9uGAQgASgJUgtkZXNjcmlwdGlv'
    'bhIuCgRraW5kGAUgASgOMhouY29uZHVpdC52My5BdXRvbWF0aW9uS2luZFIEa2luZBIjCg1zY2'
    'hlZHVsZV90ZXh0GAYgASgJUgxzY2hlZHVsZVRleHQSFgoGcHJvbXB0GAcgASgJUgZwcm9tcHQS'
    'FAoFbW9kZWwYCCABKAlSBW1vZGVsEiUKDnJlc3RhcnRfcG9saWN5GAkgASgJUg1yZXN0YXJ0UG'
    '9saWN5Eh4KC2Nhbl9ydW5fbm93GAogASgIUgljYW5SdW5Ob3cSHQoKY2FuX3RvZ2dsZRgLIAEo'
    'CFIJY2FuVG9nZ2xlEhwKCXByb3RlY3RlZBgMIAEoCFIJcHJvdGVjdGVkEi0KE2xhc3RfcnVuX3'
    'Nlc3Npb25faWQYDSABKAlSEGxhc3RSdW5TZXNzaW9uSWQSPgoObGFzdF9ydW5fcGhhc2UYDiAB'
    'KA4yGC5jb25kdWl0LnYzLlNlc3Npb25QaGFzZVIMbGFzdFJ1blBoYXNlEiMKDmxhc3RfcnVuX2'
    'F0X21zGA8gASgDUgtsYXN0UnVuQXRNcw==');
