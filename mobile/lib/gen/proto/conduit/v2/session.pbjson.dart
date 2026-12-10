// This is a generated file - do not edit.
//
// Generated from conduit/v2/session.proto.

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

@$core.Deprecated('Use capabilitiesDescriptor instead')
const Capabilities$json = {
  '1': 'Capabilities',
  '2': [
    {
      '1': 'interactive_approval',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.conduit.v2.ApprovalCapability',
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
      '6': '.conduit.v2.StreamingGranularity',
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
      '6': '.conduit.v2.InterruptCapability',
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
    {'1': 'raw_terminal', '3': 11, '4': 1, '5': 8, '10': 'rawTerminal'},
    {
      '1': 'history_pagination',
      '3': 12,
      '4': 1,
      '5': 8,
      '10': 'historyPagination'
    },
    {'1': 'message_queue', '3': 13, '4': 1, '5': 8, '10': 'messageQueue'},
    {'1': 'file_access', '3': 14, '4': 1, '5': 8, '10': 'fileAccess'},
    {'1': 'automations', '3': 15, '4': 1, '5': 8, '10': 'automations'},
    {
      '1': 'can_rename_session',
      '3': 16,
      '4': 1,
      '5': 8,
      '10': 'canRenameSession'
    },
    {'1': 'can_pin_session', '3': 17, '4': 1, '5': 8, '10': 'canPinSession'},
    {
      '1': 'can_archive_session',
      '3': 18,
      '4': 1,
      '5': 8,
      '10': 'canArchiveSession'
    },
    {
      '1': 'can_delete_session',
      '3': 19,
      '4': 1,
      '5': 8,
      '10': 'canDeleteSession'
    },
    {
      '1': 'model_scope',
      '3': 20,
      '4': 1,
      '5': 14,
      '6': '.conduit.v2.ControlScope',
      '10': 'modelScope'
    },
    {
      '1': 'slash_command_scope',
      '3': 21,
      '4': 1,
      '5': 14,
      '6': '.conduit.v2.ControlScope',
      '10': 'slashCommandScope'
    },
    {
      '1': 'permission_scope',
      '3': 22,
      '4': 1,
      '5': 14,
      '6': '.conduit.v2.ControlScope',
      '10': 'permissionScope'
    },
    {
      '1': 'supported_attachments',
      '3': 23,
      '4': 3,
      '5': 9,
      '10': 'supportedAttachments'
    },
    {
      '1': 'vendor_extensions',
      '3': 24,
      '4': 3,
      '5': 9,
      '10': 'vendorExtensions'
    },
  ],
};

/// Descriptor for `Capabilities`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List capabilitiesDescriptor = $convert.base64Decode(
    'CgxDYXBhYmlsaXRpZXMSUQoUaW50ZXJhY3RpdmVfYXBwcm92YWwYASABKA4yHi5jb25kdWl0Ln'
    'YyLkFwcHJvdmFsQ2FwYWJpbGl0eVITaW50ZXJhY3RpdmVBcHByb3ZhbBI0ChZhcHByb3ZhbF9h'
    'cmdfb3ZlcndyaXRlGAIgASgIUhRhcHByb3ZhbEFyZ092ZXJ3cml0ZRJVChVzdHJlYW1pbmdfZ3'
    'JhbnVsYXJpdHkYAyABKA4yIC5jb25kdWl0LnYyLlN0cmVhbWluZ0dyYW51bGFyaXR5UhRzdHJl'
    'YW1pbmdHcmFudWxhcml0eRInCg9zdHJ1Y3R1cmVkX2RpZmYYBCABKAhSDnN0cnVjdHVyZWREaW'
    'ZmEiUKDnN1YmFnZW50X2dyYXBoGAUgASgIUg1zdWJhZ2VudEdyYXBoEhwKCWFydGlmYWN0cxgG'
    'IAEoCFIJYXJ0aWZhY3RzEj0KCWludGVycnVwdBgHIAEoDjIfLmNvbmR1aXQudjIuSW50ZXJydX'
    'B0Q2FwYWJpbGl0eVIJaW50ZXJydXB0EiEKDHNlbmRfbWVzc2FnZRgIIAEoCFILc2VuZE1lc3Nh'
    'Z2USJQoOY3JlYXRlX3Nlc3Npb24YCSABKAhSDWNyZWF0ZVNlc3Npb24SRQofYXR0YWNoX2V4aX'
    'N0aW5nX2Rlc2t0b3Bfc2Vzc2lvbhgKIAEoCFIcYXR0YWNoRXhpc3RpbmdEZXNrdG9wU2Vzc2lv'
    'bhIhCgxyYXdfdGVybWluYWwYCyABKAhSC3Jhd1Rlcm1pbmFsEi0KEmhpc3RvcnlfcGFnaW5hdG'
    'lvbhgMIAEoCFIRaGlzdG9yeVBhZ2luYXRpb24SIwoNbWVzc2FnZV9xdWV1ZRgNIAEoCFIMbWVz'
    'c2FnZVF1ZXVlEh8KC2ZpbGVfYWNjZXNzGA4gASgIUgpmaWxlQWNjZXNzEiAKC2F1dG9tYXRpb2'
    '5zGA8gASgIUgthdXRvbWF0aW9ucxIsChJjYW5fcmVuYW1lX3Nlc3Npb24YECABKAhSEGNhblJl'
    'bmFtZVNlc3Npb24SJgoPY2FuX3Bpbl9zZXNzaW9uGBEgASgIUg1jYW5QaW5TZXNzaW9uEi4KE2'
    'Nhbl9hcmNoaXZlX3Nlc3Npb24YEiABKAhSEWNhbkFyY2hpdmVTZXNzaW9uEiwKEmNhbl9kZWxl'
    'dGVfc2Vzc2lvbhgTIAEoCFIQY2FuRGVsZXRlU2Vzc2lvbhI5Cgttb2RlbF9zY29wZRgUIAEoDj'
    'IYLmNvbmR1aXQudjIuQ29udHJvbFNjb3BlUgptb2RlbFNjb3BlEkgKE3NsYXNoX2NvbW1hbmRf'
    'c2NvcGUYFSABKA4yGC5jb25kdWl0LnYyLkNvbnRyb2xTY29wZVIRc2xhc2hDb21tYW5kU2NvcG'
    'USQwoQcGVybWlzc2lvbl9zY29wZRgWIAEoDjIYLmNvbmR1aXQudjIuQ29udHJvbFNjb3BlUg9w'
    'ZXJtaXNzaW9uU2NvcGUSMwoVc3VwcG9ydGVkX2F0dGFjaG1lbnRzGBcgAygJUhRzdXBwb3J0ZW'
    'RBdHRhY2htZW50cxIrChF2ZW5kb3JfZXh0ZW5zaW9ucxgYIAMoCVIQdmVuZG9yRXh0ZW5zaW9u'
    'cw==');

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
      '6': '.conduit.v2.Capabilities',
      '10': 'defaultCapabilities'
    },
  ],
};

/// Descriptor for `AgentInfo`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List agentInfoDescriptor = $convert.base64Decode(
    'CglBZ2VudEluZm8SGQoIYWdlbnRfaWQYASABKAlSB2FnZW50SWQSIQoMZGlzcGxheV9uYW1lGA'
    'IgASgJUgtkaXNwbGF5TmFtZRIYCgd2ZXJzaW9uGAMgASgJUgd2ZXJzaW9uEhwKCWF2YWlsYWJs'
    'ZRgEIAEoCFIJYXZhaWxhYmxlEi0KEnVuYXZhaWxhYmxlX3JlYXNvbhgFIAEoCVIRdW5hdmFpbG'
    'FibGVSZWFzb24SSwoUZGVmYXVsdF9jYXBhYmlsaXRpZXMYBiABKAsyGC5jb25kdWl0LnYyLkNh'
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

@$core.Deprecated('Use projectRefDescriptor instead')
const ProjectRef$json = {
  '1': 'ProjectRef',
  '2': [
    {'1': 'project_id', '3': 1, '4': 1, '5': 9, '10': 'projectId'},
    {'1': 'project_name', '3': 2, '4': 1, '5': 9, '10': 'projectName'},
    {'1': 'workspace_root', '3': 3, '4': 1, '5': 9, '10': 'workspaceRoot'},
    {'1': 'git_branch', '3': 4, '4': 1, '5': 9, '10': 'gitBranch'},
  ],
};

/// Descriptor for `ProjectRef`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List projectRefDescriptor = $convert.base64Decode(
    'CgpQcm9qZWN0UmVmEh0KCnByb2plY3RfaWQYASABKAlSCXByb2plY3RJZBIhCgxwcm9qZWN0X2'
    '5hbWUYAiABKAlSC3Byb2plY3ROYW1lEiUKDndvcmtzcGFjZV9yb290GAMgASgJUg13b3Jrc3Bh'
    'Y2VSb290Eh0KCmdpdF9icmFuY2gYBCABKAlSCWdpdEJyYW5jaA==');

@$core.Deprecated('Use activityStateDescriptor instead')
const ActivityState$json = {
  '1': 'ActivityState',
  '2': [
    {
      '1': 'status',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.conduit.v2.SessionStatus',
      '10': 'status'
    },
    {'1': 'label', '3': 2, '4': 1, '5': 9, '10': 'label'},
    {'1': 'started_at_ms', '3': 3, '4': 1, '5': 3, '10': 'startedAtMs'},
    {'1': 'active_subagents', '3': 4, '4': 1, '5': 5, '10': 'activeSubagents'},
    {'1': 'active_branches', '3': 5, '4': 1, '5': 5, '10': 'activeBranches'},
  ],
};

/// Descriptor for `ActivityState`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List activityStateDescriptor = $convert.base64Decode(
    'Cg1BY3Rpdml0eVN0YXRlEjEKBnN0YXR1cxgBIAEoDjIZLmNvbmR1aXQudjIuU2Vzc2lvblN0YX'
    'R1c1IGc3RhdHVzEhQKBWxhYmVsGAIgASgJUgVsYWJlbBIiCg1zdGFydGVkX2F0X21zGAMgASgD'
    'UgtzdGFydGVkQXRNcxIpChBhY3RpdmVfc3ViYWdlbnRzGAQgASgFUg9hY3RpdmVTdWJhZ2VudH'
    'MSJwoPYWN0aXZlX2JyYW5jaGVzGAUgASgFUg5hY3RpdmVCcmFuY2hlcw==');

@$core.Deprecated('Use queueSummaryDescriptor instead')
const QueueSummary$json = {
  '1': 'QueueSummary',
  '2': [
    {'1': 'count', '3': 1, '4': 1, '5': 5, '10': 'count'},
    {'1': 'paused', '3': 2, '4': 1, '5': 8, '10': 'paused'},
    {'1': 'paused_reason', '3': 3, '4': 1, '5': 9, '10': 'pausedReason'},
    {'1': 'queue_version', '3': 4, '4': 1, '5': 4, '10': 'queueVersion'},
  ],
};

/// Descriptor for `QueueSummary`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List queueSummaryDescriptor = $convert.base64Decode(
    'CgxRdWV1ZVN1bW1hcnkSFAoFY291bnQYASABKAVSBWNvdW50EhYKBnBhdXNlZBgCIAEoCFIGcG'
    'F1c2VkEiMKDXBhdXNlZF9yZWFzb24YAyABKAlSDHBhdXNlZFJlYXNvbhIjCg1xdWV1ZV92ZXJz'
    'aW9uGAQgASgEUgxxdWV1ZVZlcnNpb24=');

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
      '6': '.conduit.v2.SessionOrigin',
      '10': 'origin'
    },
    {
      '1': 'kind',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.conduit.v2.SessionKind',
      '10': 'kind'
    },
    {'1': 'title', '3': 6, '4': 1, '5': 9, '10': 'title'},
    {
      '1': 'project',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ProjectRef',
      '10': 'project'
    },
    {
      '1': 'activity',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ActivityState',
      '10': 'activity'
    },
    {'1': 'head_seq', '3': 9, '4': 1, '5': 4, '10': 'headSeq'},
    {
      '1': 'pending_approval_count',
      '3': 10,
      '4': 1,
      '5': 5,
      '10': 'pendingApprovalCount'
    },
    {
      '1': 'capabilities',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.Capabilities',
      '10': 'capabilities'
    },
    {
      '1': 'usage',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.UsageMetrics',
      '10': 'usage'
    },
    {
      '1': 'active_model',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ModelSelection',
      '10': 'activeModel'
    },
    {
      '1': 'active_settings',
      '3': 14,
      '4': 3,
      '5': 11,
      '6': '.conduit.v2.SettingValue',
      '10': 'activeSettings'
    },
    {'1': 'control_revision', '3': 15, '4': 1, '5': 9, '10': 'controlRevision'},
    {
      '1': 'queue',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.QueueSummary',
      '10': 'queue'
    },
    {
      '1': 'history',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.HistoryWindow',
      '10': 'history'
    },
    {
      '1': 'collaboration',
      '3': 18,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.CollaborationSummary',
      '10': 'collaboration'
    },
    {'1': 'readonly_hint', '3': 19, '4': 1, '5': 9, '10': 'readonlyHint'},
    {'1': 'pinned', '3': 20, '4': 1, '5': 8, '10': 'pinned'},
    {'1': 'starred', '3': 21, '4': 1, '5': 8, '10': 'starred'},
    {'1': 'archived', '3': 22, '4': 1, '5': 8, '10': 'archived'},
    {
      '1': 'conversation_group_id',
      '3': 23,
      '4': 1,
      '5': 9,
      '10': 'conversationGroupId'
    },
    {'1': 'tags', '3': 24, '4': 3, '5': 9, '10': 'tags'},
    {'1': 'created_at_ms', '3': 25, '4': 1, '5': 3, '10': 'createdAtMs'},
    {'1': 'updated_at_ms', '3': 26, '4': 1, '5': 3, '10': 'updatedAtMs'},
  ],
};

/// Descriptor for `Session`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionDescriptor = $convert.base64Decode(
    'CgdTZXNzaW9uEh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZBIZCghhZ2VudF9pZBgCIA'
    'EoCVIHYWdlbnRJZBIbCgluYXRpdmVfaWQYAyABKAlSCG5hdGl2ZUlkEjEKBm9yaWdpbhgEIAEo'
    'DjIZLmNvbmR1aXQudjIuU2Vzc2lvbk9yaWdpblIGb3JpZ2luEisKBGtpbmQYBSABKA4yFy5jb2'
    '5kdWl0LnYyLlNlc3Npb25LaW5kUgRraW5kEhQKBXRpdGxlGAYgASgJUgV0aXRsZRIwCgdwcm9q'
    'ZWN0GAcgASgLMhYuY29uZHVpdC52Mi5Qcm9qZWN0UmVmUgdwcm9qZWN0EjUKCGFjdGl2aXR5GA'
    'ggASgLMhkuY29uZHVpdC52Mi5BY3Rpdml0eVN0YXRlUghhY3Rpdml0eRIZCghoZWFkX3NlcRgJ'
    'IAEoBFIHaGVhZFNlcRI0ChZwZW5kaW5nX2FwcHJvdmFsX2NvdW50GAogASgFUhRwZW5kaW5nQX'
    'Bwcm92YWxDb3VudBI8CgxjYXBhYmlsaXRpZXMYCyABKAsyGC5jb25kdWl0LnYyLkNhcGFiaWxp'
    'dGllc1IMY2FwYWJpbGl0aWVzEi4KBXVzYWdlGAwgASgLMhguY29uZHVpdC52Mi5Vc2FnZU1ldH'
    'JpY3NSBXVzYWdlEj0KDGFjdGl2ZV9tb2RlbBgNIAEoCzIaLmNvbmR1aXQudjIuTW9kZWxTZWxl'
    'Y3Rpb25SC2FjdGl2ZU1vZGVsEkEKD2FjdGl2ZV9zZXR0aW5ncxgOIAMoCzIYLmNvbmR1aXQudj'
    'IuU2V0dGluZ1ZhbHVlUg5hY3RpdmVTZXR0aW5ncxIpChBjb250cm9sX3JldmlzaW9uGA8gASgJ'
    'Ug9jb250cm9sUmV2aXNpb24SLgoFcXVldWUYECABKAsyGC5jb25kdWl0LnYyLlF1ZXVlU3VtbW'
    'FyeVIFcXVldWUSMwoHaGlzdG9yeRgRIAEoCzIZLmNvbmR1aXQudjIuSGlzdG9yeVdpbmRvd1IH'
    'aGlzdG9yeRJGCg1jb2xsYWJvcmF0aW9uGBIgASgLMiAuY29uZHVpdC52Mi5Db2xsYWJvcmF0aW'
    '9uU3VtbWFyeVINY29sbGFib3JhdGlvbhIjCg1yZWFkb25seV9oaW50GBMgASgJUgxyZWFkb25s'
    'eUhpbnQSFgoGcGlubmVkGBQgASgIUgZwaW5uZWQSGAoHc3RhcnJlZBgVIAEoCFIHc3RhcnJlZB'
    'IaCghhcmNoaXZlZBgWIAEoCFIIYXJjaGl2ZWQSMgoVY29udmVyc2F0aW9uX2dyb3VwX2lkGBcg'
    'ASgJUhNjb252ZXJzYXRpb25Hcm91cElkEhIKBHRhZ3MYGCADKAlSBHRhZ3MSIgoNY3JlYXRlZF'
    '9hdF9tcxgZIAEoA1ILY3JlYXRlZEF0TXMSIgoNdXBkYXRlZF9hdF9tcxgaIAEoA1ILdXBkYXRl'
    'ZEF0TXM=');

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
      '6': '.conduit.v2.AutomationKind',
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
      '1': 'last_run_status',
      '3': 14,
      '4': 1,
      '5': 14,
      '6': '.conduit.v2.SessionStatus',
      '10': 'lastRunStatus'
    },
    {'1': 'last_run_at_ms', '3': 15, '4': 1, '5': 3, '10': 'lastRunAtMs'},
  ],
};

/// Descriptor for `AutomationJob`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List automationJobDescriptor = $convert.base64Decode(
    'Cg1BdXRvbWF0aW9uSm9iEg4KAmlkGAEgASgJUgJpZBIZCghhZ2VudF9pZBgCIAEoCVIHYWdlbn'
    'RJZBISCgRuYW1lGAMgASgJUgRuYW1lEiAKC2Rlc2NyaXB0aW9uGAQgASgJUgtkZXNjcmlwdGlv'
    'bhIuCgRraW5kGAUgASgOMhouY29uZHVpdC52Mi5BdXRvbWF0aW9uS2luZFIEa2luZBIjCg1zY2'
    'hlZHVsZV90ZXh0GAYgASgJUgxzY2hlZHVsZVRleHQSFgoGcHJvbXB0GAcgASgJUgZwcm9tcHQS'
    'FAoFbW9kZWwYCCABKAlSBW1vZGVsEiUKDnJlc3RhcnRfcG9saWN5GAkgASgJUg1yZXN0YXJ0UG'
    '9saWN5Eh4KC2Nhbl9ydW5fbm93GAogASgIUgljYW5SdW5Ob3cSHQoKY2FuX3RvZ2dsZRgLIAEo'
    'CFIJY2FuVG9nZ2xlEhwKCXByb3RlY3RlZBgMIAEoCFIJcHJvdGVjdGVkEi0KE2xhc3RfcnVuX3'
    'Nlc3Npb25faWQYDSABKAlSEGxhc3RSdW5TZXNzaW9uSWQSQQoPbGFzdF9ydW5fc3RhdHVzGA4g'
    'ASgOMhkuY29uZHVpdC52Mi5TZXNzaW9uU3RhdHVzUg1sYXN0UnVuU3RhdHVzEiMKDmxhc3Rfcn'
    'VuX2F0X21zGA8gASgDUgtsYXN0UnVuQXRNcw==');

@$core.Deprecated('Use hostEndpointDescriptor instead')
const HostEndpoint$json = {
  '1': 'HostEndpoint',
  '2': [
    {
      '1': 'kind',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.conduit.v2.EndpointKind',
      '10': 'kind'
    },
    {'1': 'url', '3': 2, '4': 1, '5': 9, '10': 'url'},
    {'1': 'priority', '3': 3, '4': 1, '5': 5, '10': 'priority'},
    {'1': 'mdns_name', '3': 4, '4': 1, '5': 9, '10': 'mdnsName'},
  ],
};

/// Descriptor for `HostEndpoint`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List hostEndpointDescriptor = $convert.base64Decode(
    'CgxIb3N0RW5kcG9pbnQSLAoEa2luZBgBIAEoDjIYLmNvbmR1aXQudjIuRW5kcG9pbnRLaW5kUg'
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
      '6': '.conduit.v2.HostEndpoint',
      '10': 'endpoints'
    },
    {
      '1': 'agents',
      '3': 8,
      '4': 3,
      '5': 11,
      '6': '.conduit.v2.AgentInfo',
      '10': 'agents'
    },
  ],
};

/// Descriptor for `HostInfo`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List hostInfoDescriptor = $convert.base64Decode(
    'CghIb3N0SW5mbxIXCgdob3N0X2lkGAEgASgJUgZob3N0SWQSIQoMZGlzcGxheV9uYW1lGAIgAS'
    'gJUgtkaXNwbGF5TmFtZRIOCgJvcxgDIAEoCVICb3MSEgoEYXJjaBgEIAEoCVIEYXJjaBInCg9n'
    'YXRld2F5X3ZlcnNpb24YBSABKAlSDmdhdGV3YXlWZXJzaW9uEikKEHByb3RvY29sX3ZlcnNpb2'
    '4YBiABKA1SD3Byb3RvY29sVmVyc2lvbhI2CgllbmRwb2ludHMYByADKAsyGC5jb25kdWl0LnYy'
    'Lkhvc3RFbmRwb2ludFIJZW5kcG9pbnRzEi0KBmFnZW50cxgIIAMoCzIVLmNvbmR1aXQudjIuQW'
    'dlbnRJbmZvUgZhZ2VudHM=');
