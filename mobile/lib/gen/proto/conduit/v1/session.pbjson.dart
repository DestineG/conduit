// This is a generated file - do not edit.
//
// Generated from conduit/v1/session.proto.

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

@$core.Deprecated('Use sessionStatusDescriptor instead')
const SessionStatus$json = {
  '1': 'SessionStatus',
  '2': [
    {'1': 'SESSION_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'SESSION_STATUS_IDLE', '2': 1},
    {'1': 'SESSION_STATUS_RUNNING', '2': 2},
    {'1': 'SESSION_STATUS_WAITING_APPROVAL', '2': 3},
    {'1': 'SESSION_STATUS_WAITING_INPUT', '2': 4},
    {'1': 'SESSION_STATUS_PAUSED', '2': 5},
    {'1': 'SESSION_STATUS_COMPLETED', '2': 6},
    {'1': 'SESSION_STATUS_ERROR', '2': 7},
    {'1': 'SESSION_STATUS_CANCELLED', '2': 8},
  ],
};

/// Descriptor for `SessionStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List sessionStatusDescriptor = $convert.base64Decode(
    'Cg1TZXNzaW9uU3RhdHVzEh4KGlNFU1NJT05fU1RBVFVTX1VOU1BFQ0lGSUVEEAASFwoTU0VTU0'
    'lPTl9TVEFUVVNfSURMRRABEhoKFlNFU1NJT05fU1RBVFVTX1JVTk5JTkcQAhIjCh9TRVNTSU9O'
    'X1NUQVRVU19XQUlUSU5HX0FQUFJPVkFMEAMSIAocU0VTU0lPTl9TVEFUVVNfV0FJVElOR19JTl'
    'BVVBAEEhkKFVNFU1NJT05fU1RBVFVTX1BBVVNFRBAFEhwKGFNFU1NJT05fU1RBVFVTX0NPTVBM'
    'RVRFRBAGEhgKFFNFU1NJT05fU1RBVFVTX0VSUk9SEAcSHAoYU0VTU0lPTl9TVEFUVVNfQ0FOQ0'
    'VMTEVEEAg=');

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

@$core.Deprecated('Use endpointKindDescriptor instead')
const EndpointKind$json = {
  '1': 'EndpointKind',
  '2': [
    {'1': 'ENDPOINT_KIND_UNSPECIFIED', '2': 0},
    {'1': 'ENDPOINT_KIND_LOOPBACK', '2': 1},
    {'1': 'ENDPOINT_KIND_LAN', '2': 2},
    {'1': 'ENDPOINT_KIND_TAILSCALE', '2': 3},
    {'1': 'ENDPOINT_KIND_RELAY', '2': 4},
  ],
};

/// Descriptor for `EndpointKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List endpointKindDescriptor = $convert.base64Decode(
    'CgxFbmRwb2ludEtpbmQSHQoZRU5EUE9JTlRfS0lORF9VTlNQRUNJRklFRBAAEhoKFkVORFBPSU'
    '5UX0tJTkRfTE9PUEJBQ0sQARIVChFFTkRQT0lOVF9LSU5EX0xBThACEhsKF0VORFBPSU5UX0tJ'
    'TkRfVEFJTFNDQUxFEAMSFwoTRU5EUE9JTlRfS0lORF9SRUxBWRAE');

@$core.Deprecated('Use capabilitiesDescriptor instead')
const Capabilities$json = {
  '1': 'Capabilities',
  '2': [
    {
      '1': 'interactive_approval',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.conduit.v1.ApprovalCapability',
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
      '6': '.conduit.v1.StreamingGranularity',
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
      '6': '.conduit.v1.InterruptCapability',
      '10': 'interrupt'
    },
    {'1': 'send_message', '3': 8, '4': 1, '5': 8, '10': 'sendMessage'},
    {'1': 'create_session', '3': 9, '4': 1, '5': 8, '10': 'createSession'},
    {
      '1': 'attach_existing_desktop_session',
      '3': 10,
      '4': 1,
      '5': 8,
      '10': 'attachExistingDesktopSession'
    },
    {
      '1': 'model_switch_mid_session',
      '3': 11,
      '4': 1,
      '5': 8,
      '10': 'modelSwitchMidSession'
    },
    {'1': 'raw_terminal', '3': 12, '4': 1, '5': 8, '10': 'rawTerminal'},
    {
      '1': 'supported_attachments',
      '3': 13,
      '4': 3,
      '5': 9,
      '10': 'supportedAttachments'
    },
    {'1': 'extensions', '3': 14, '4': 3, '5': 9, '10': 'extensions'},
    {
      '1': 'model_scope',
      '3': 15,
      '4': 1,
      '5': 14,
      '6': '.conduit.v1.ControlScope',
      '10': 'modelScope'
    },
    {
      '1': 'slash_command_scope',
      '3': 16,
      '4': 1,
      '5': 14,
      '6': '.conduit.v1.ControlScope',
      '10': 'slashCommandScope'
    },
    {
      '1': 'permission_scope',
      '3': 17,
      '4': 1,
      '5': 14,
      '6': '.conduit.v1.ControlScope',
      '10': 'permissionScope'
    },
  ],
};

/// Descriptor for `Capabilities`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List capabilitiesDescriptor = $convert.base64Decode(
    'CgxDYXBhYmlsaXRpZXMSUQoUaW50ZXJhY3RpdmVfYXBwcm92YWwYASABKA4yHi5jb25kdWl0Ln'
    'YxLkFwcHJvdmFsQ2FwYWJpbGl0eVITaW50ZXJhY3RpdmVBcHByb3ZhbBI0ChZhcHByb3ZhbF9h'
    'cmdfb3ZlcndyaXRlGAIgASgIUhRhcHByb3ZhbEFyZ092ZXJ3cml0ZRJVChVzdHJlYW1pbmdfZ3'
    'JhbnVsYXJpdHkYAyABKA4yIC5jb25kdWl0LnYxLlN0cmVhbWluZ0dyYW51bGFyaXR5UhRzdHJl'
    'YW1pbmdHcmFudWxhcml0eRInCg9zdHJ1Y3R1cmVkX2RpZmYYBCABKAhSDnN0cnVjdHVyZWREaW'
    'ZmEiUKDnN1YmFnZW50X2dyYXBoGAUgASgIUg1zdWJhZ2VudEdyYXBoEhwKCWFydGlmYWN0cxgG'
    'IAEoCFIJYXJ0aWZhY3RzEj0KCWludGVycnVwdBgHIAEoDjIfLmNvbmR1aXQudjEuSW50ZXJydX'
    'B0Q2FwYWJpbGl0eVIJaW50ZXJydXB0EiEKDHNlbmRfbWVzc2FnZRgIIAEoCFILc2VuZE1lc3Nh'
    'Z2USJQoOY3JlYXRlX3Nlc3Npb24YCSABKAhSDWNyZWF0ZVNlc3Npb24SRQofYXR0YWNoX2V4aX'
    'N0aW5nX2Rlc2t0b3Bfc2Vzc2lvbhgKIAEoCFIcYXR0YWNoRXhpc3RpbmdEZXNrdG9wU2Vzc2lv'
    'bhI3Chhtb2RlbF9zd2l0Y2hfbWlkX3Nlc3Npb24YCyABKAhSFW1vZGVsU3dpdGNoTWlkU2Vzc2'
    'lvbhIhCgxyYXdfdGVybWluYWwYDCABKAhSC3Jhd1Rlcm1pbmFsEjMKFXN1cHBvcnRlZF9hdHRh'
    'Y2htZW50cxgNIAMoCVIUc3VwcG9ydGVkQXR0YWNobWVudHMSHgoKZXh0ZW5zaW9ucxgOIAMoCV'
    'IKZXh0ZW5zaW9ucxI5Cgttb2RlbF9zY29wZRgPIAEoDjIYLmNvbmR1aXQudjEuQ29udHJvbFNj'
    'b3BlUgptb2RlbFNjb3BlEkgKE3NsYXNoX2NvbW1hbmRfc2NvcGUYECABKA4yGC5jb25kdWl0Ln'
    'YxLkNvbnRyb2xTY29wZVIRc2xhc2hDb21tYW5kU2NvcGUSQwoQcGVybWlzc2lvbl9zY29wZRgR'
    'IAEoDjIYLmNvbmR1aXQudjEuQ29udHJvbFNjb3BlUg9wZXJtaXNzaW9uU2NvcGU=');

@$core.Deprecated('Use agentInfoDescriptor instead')
const AgentInfo$json = {
  '1': 'AgentInfo',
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
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.Capabilities',
      '10': 'defaultCapabilities'
    },
  ],
};

/// Descriptor for `AgentInfo`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List agentInfoDescriptor = $convert.base64Decode(
    'CglBZ2VudEluZm8SGQoIYWdlbnRfaWQYASABKAlSB2FnZW50SWQSIQoMZGlzcGxheV9uYW1lGA'
    'IgASgJUgtkaXNwbGF5TmFtZRIYCgd2ZXJzaW9uGAMgASgJUgd2ZXJzaW9uEhwKCWF2YWlsYWJs'
    'ZRgEIAEoCFIJYXZhaWxhYmxlEi0KEnVuYXZhaWxhYmxlX3JlYXNvbhgFIAEoCVIRdW5hdmFpbG'
    'FibGVSZWFzb24SSwoUZGVmYXVsdF9jYXBhYmlsaXRpZXMYBiABKAsyGC5jb25kdWl0LnYxLkNh'
    'cGFiaWxpdGllc1ITZGVmYXVsdENhcGFiaWxpdGllcw==');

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
    {
      '1': 'estimated_cost_usd',
      '3': 4,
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
    'IAEoA1IRY2FjaGVkSW5wdXRUb2tlbnMSLAoSZXN0aW1hdGVkX2Nvc3RfdXNkGAQgASgBUhBlc3'
    'RpbWF0ZWRDb3N0VXNk');

@$core.Deprecated('Use sessionDescriptor instead')
const Session$json = {
  '1': 'Session',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'agent_id', '3': 2, '4': 1, '5': 9, '10': 'agentId'},
    {'1': 'native_id', '3': 3, '4': 1, '5': 9, '10': 'nativeId'},
    {
      '1': 'origin',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.conduit.v1.SessionOrigin',
      '10': 'origin'
    },
    {'1': 'title', '3': 5, '4': 1, '5': 9, '10': 'title'},
    {'1': 'workspace_root', '3': 6, '4': 1, '5': 9, '10': 'workspaceRoot'},
    {'1': 'parent_session_id', '3': 7, '4': 1, '5': 9, '10': 'parentSessionId'},
    {'1': 'root_session_id', '3': 8, '4': 1, '5': 9, '10': 'rootSessionId'},
    {
      '1': 'status',
      '3': 9,
      '4': 1,
      '5': 14,
      '6': '.conduit.v1.SessionStatus',
      '10': 'status'
    },
    {'1': 'head_seq', '3': 10, '4': 1, '5': 4, '10': 'headSeq'},
    {
      '1': 'pending_approval_count',
      '3': 11,
      '4': 1,
      '5': 5,
      '10': 'pendingApprovalCount'
    },
    {'1': 'model_name', '3': 12, '4': 1, '5': 9, '10': 'modelName'},
    {'1': 'git_branch', '3': 13, '4': 1, '5': 9, '10': 'gitBranch'},
    {
      '1': 'capabilities',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.Capabilities',
      '10': 'capabilities'
    },
    {
      '1': 'usage',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.UsageMetrics',
      '10': 'usage'
    },
    {'1': 'created_at_ms', '3': 16, '4': 1, '5': 3, '10': 'createdAtMs'},
    {'1': 'updated_at_ms', '3': 17, '4': 1, '5': 3, '10': 'updatedAtMs'},
    {'1': 'archived', '3': 18, '4': 1, '5': 8, '10': 'archived'},
    {'1': 'pinned', '3': 19, '4': 1, '5': 8, '10': 'pinned'},
    {'1': 'tags', '3': 20, '4': 3, '5': 9, '10': 'tags'},
    {'1': 'metadata_json', '3': 21, '4': 1, '5': 9, '10': 'metadataJson'},
    {
      '1': 'active_model',
      '3': 22,
      '4': 1,
      '5': 11,
      '6': '.conduit.v1.ModelSelection',
      '10': 'activeModel'
    },
    {
      '1': 'active_settings',
      '3': 23,
      '4': 3,
      '5': 11,
      '6': '.conduit.v1.SettingValue',
      '10': 'activeSettings'
    },
    {'1': 'control_revision', '3': 24, '4': 1, '5': 9, '10': 'controlRevision'},
  ],
};

/// Descriptor for `Session`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionDescriptor = $convert.base64Decode(
    'CgdTZXNzaW9uEh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZBIZCghhZ2VudF9pZBgCIA'
    'EoCVIHYWdlbnRJZBIbCgluYXRpdmVfaWQYAyABKAlSCG5hdGl2ZUlkEjEKBm9yaWdpbhgEIAEo'
    'DjIZLmNvbmR1aXQudjEuU2Vzc2lvbk9yaWdpblIGb3JpZ2luEhQKBXRpdGxlGAUgASgJUgV0aX'
    'RsZRIlCg53b3Jrc3BhY2Vfcm9vdBgGIAEoCVINd29ya3NwYWNlUm9vdBIqChFwYXJlbnRfc2Vz'
    'c2lvbl9pZBgHIAEoCVIPcGFyZW50U2Vzc2lvbklkEiYKD3Jvb3Rfc2Vzc2lvbl9pZBgIIAEoCV'
    'INcm9vdFNlc3Npb25JZBIxCgZzdGF0dXMYCSABKA4yGS5jb25kdWl0LnYxLlNlc3Npb25TdGF0'
    'dXNSBnN0YXR1cxIZCghoZWFkX3NlcRgKIAEoBFIHaGVhZFNlcRI0ChZwZW5kaW5nX2FwcHJvdm'
    'FsX2NvdW50GAsgASgFUhRwZW5kaW5nQXBwcm92YWxDb3VudBIdCgptb2RlbF9uYW1lGAwgASgJ'
    'Ugltb2RlbE5hbWUSHQoKZ2l0X2JyYW5jaBgNIAEoCVIJZ2l0QnJhbmNoEjwKDGNhcGFiaWxpdG'
    'llcxgOIAEoCzIYLmNvbmR1aXQudjEuQ2FwYWJpbGl0aWVzUgxjYXBhYmlsaXRpZXMSLgoFdXNh'
    'Z2UYDyABKAsyGC5jb25kdWl0LnYxLlVzYWdlTWV0cmljc1IFdXNhZ2USIgoNY3JlYXRlZF9hdF'
    '9tcxgQIAEoA1ILY3JlYXRlZEF0TXMSIgoNdXBkYXRlZF9hdF9tcxgRIAEoA1ILdXBkYXRlZEF0'
    'TXMSGgoIYXJjaGl2ZWQYEiABKAhSCGFyY2hpdmVkEhYKBnBpbm5lZBgTIAEoCFIGcGlubmVkEh'
    'IKBHRhZ3MYFCADKAlSBHRhZ3MSIwoNbWV0YWRhdGFfanNvbhgVIAEoCVIMbWV0YWRhdGFKc29u'
    'Ej0KDGFjdGl2ZV9tb2RlbBgWIAEoCzIaLmNvbmR1aXQudjEuTW9kZWxTZWxlY3Rpb25SC2FjdG'
    'l2ZU1vZGVsEkEKD2FjdGl2ZV9zZXR0aW5ncxgXIAMoCzIYLmNvbmR1aXQudjEuU2V0dGluZ1Zh'
    'bHVlUg5hY3RpdmVTZXR0aW5ncxIpChBjb250cm9sX3JldmlzaW9uGBggASgJUg9jb250cm9sUm'
    'V2aXNpb24=');

@$core.Deprecated('Use hostEndpointDescriptor instead')
const HostEndpoint$json = {
  '1': 'HostEndpoint',
  '2': [
    {
      '1': 'kind',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.conduit.v1.EndpointKind',
      '10': 'kind'
    },
    {'1': 'url', '3': 2, '4': 1, '5': 9, '10': 'url'},
    {'1': 'priority', '3': 3, '4': 1, '5': 5, '10': 'priority'},
    {'1': 'mdns_name', '3': 4, '4': 1, '5': 9, '10': 'mdnsName'},
  ],
};

/// Descriptor for `HostEndpoint`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List hostEndpointDescriptor = $convert.base64Decode(
    'CgxIb3N0RW5kcG9pbnQSLAoEa2luZBgBIAEoDjIYLmNvbmR1aXQudjEuRW5kcG9pbnRLaW5kUg'
    'RraW5kEhAKA3VybBgCIAEoCVIDdXJsEhoKCHByaW9yaXR5GAMgASgFUghwcmlvcml0eRIbCglt'
    'ZG5zX25hbWUYBCABKAlSCG1kbnNOYW1l');

@$core.Deprecated('Use hostInfoDescriptor instead')
const HostInfo$json = {
  '1': 'HostInfo',
  '2': [
    {'1': 'host_id', '3': 1, '4': 1, '5': 9, '10': 'hostId'},
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'os', '3': 3, '4': 1, '5': 9, '10': 'os'},
    {'1': 'arch', '3': 4, '4': 1, '5': 9, '10': 'arch'},
    {'1': 'gateway_version', '3': 5, '4': 1, '5': 9, '10': 'gatewayVersion'},
    {'1': 'protocol_version', '3': 6, '4': 1, '5': 13, '10': 'protocolVersion'},
    {
      '1': 'endpoints',
      '3': 7,
      '4': 3,
      '5': 11,
      '6': '.conduit.v1.HostEndpoint',
      '10': 'endpoints'
    },
    {
      '1': 'agents',
      '3': 8,
      '4': 3,
      '5': 11,
      '6': '.conduit.v1.AgentInfo',
      '10': 'agents'
    },
  ],
};

/// Descriptor for `HostInfo`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List hostInfoDescriptor = $convert.base64Decode(
    'CghIb3N0SW5mbxIXCgdob3N0X2lkGAEgASgJUgZob3N0SWQSIQoMZGlzcGxheV9uYW1lGAIgAS'
    'gJUgtkaXNwbGF5TmFtZRIOCgJvcxgDIAEoCVICb3MSEgoEYXJjaBgEIAEoCVIEYXJjaBInCg9n'
    'YXRld2F5X3ZlcnNpb24YBSABKAlSDmdhdGV3YXlWZXJzaW9uEikKEHByb3RvY29sX3ZlcnNpb2'
    '4YBiABKA1SD3Byb3RvY29sVmVyc2lvbhI2CgllbmRwb2ludHMYByADKAsyGC5jb25kdWl0LnYx'
    'Lkhvc3RFbmRwb2ludFIJZW5kcG9pbnRzEi0KBmFnZW50cxgIIAMoCzIVLmNvbmR1aXQudjEuQW'
    'dlbnRJbmZvUgZhZ2VudHM=');
