// This is a generated file - do not edit.
//
// Generated from conduit/v3/control.proto.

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

@$core.Deprecated('Use controlScopeDescriptor instead')
const ControlScope$json = {
  '1': 'ControlScope',
  '2': [
    {'1': 'CONTROL_SCOPE_UNSPECIFIED', '2': 0},
    {'1': 'CONTROL_SCOPE_UNSUPPORTED', '2': 1},
    {'1': 'CONTROL_SCOPE_READ_ONLY', '2': 2},
    {'1': 'CONTROL_SCOPE_CREATE_ONLY', '2': 3},
    {'1': 'CONTROL_SCOPE_NEXT_TURN', '2': 4},
    {'1': 'CONTROL_SCOPE_SESSION_LIVE', '2': 5},
  ],
};

/// Descriptor for `ControlScope`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List controlScopeDescriptor = $convert.base64Decode(
    'CgxDb250cm9sU2NvcGUSHQoZQ09OVFJPTF9TQ09QRV9VTlNQRUNJRklFRBAAEh0KGUNPTlRST0'
    'xfU0NPUEVfVU5TVVBQT1JURUQQARIbChdDT05UUk9MX1NDT1BFX1JFQURfT05MWRACEh0KGUNP'
    'TlRST0xfU0NPUEVfQ1JFQVRFX09OTFkQAxIbChdDT05UUk9MX1NDT1BFX05FWFRfVFVSThAEEh'
    '4KGkNPTlRST0xfU0NPUEVfU0VTU0lPTl9MSVZFEAU=');

@$core.Deprecated('Use slashCommandExecutionModeDescriptor instead')
const SlashCommandExecutionMode$json = {
  '1': 'SlashCommandExecutionMode',
  '2': [
    {'1': 'SLASH_COMMAND_EXECUTION_MODE_UNSPECIFIED', '2': 0},
    {'1': 'SLASH_COMMAND_EXECUTION_MODE_PROMPT_PREFIX', '2': 1},
    {'1': 'SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION', '2': 2},
  ],
};

/// Descriptor for `SlashCommandExecutionMode`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List slashCommandExecutionModeDescriptor = $convert.base64Decode(
    'ChlTbGFzaENvbW1hbmRFeGVjdXRpb25Nb2RlEiwKKFNMQVNIX0NPTU1BTkRfRVhFQ1VUSU9OX0'
    '1PREVfVU5TUEVDSUZJRUQQABIuCipTTEFTSF9DT01NQU5EX0VYRUNVVElPTl9NT0RFX1BST01Q'
    'VF9QUkVGSVgQARIvCitTTEFTSF9DT01NQU5EX0VYRUNVVElPTl9NT0RFX0NPTlRST0xfQUNUSU'
    '9OEAI=');

@$core.Deprecated('Use slashCommandBehaviorDescriptor instead')
const SlashCommandBehavior$json = {
  '1': 'SlashCommandBehavior',
  '2': [
    {'1': 'SLASH_COMMAND_BEHAVIOR_UNSPECIFIED', '2': 0},
    {'1': 'SLASH_COMMAND_BEHAVIOR_FILL_COMPOSER', '2': 1},
    {'1': 'SLASH_COMMAND_BEHAVIOR_IMMEDIATE_SEND', '2': 2},
  ],
};

/// Descriptor for `SlashCommandBehavior`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List slashCommandBehaviorDescriptor = $convert.base64Decode(
    'ChRTbGFzaENvbW1hbmRCZWhhdmlvchImCiJTTEFTSF9DT01NQU5EX0JFSEFWSU9SX1VOU1BFQ0'
    'lGSUVEEAASKAokU0xBU0hfQ09NTUFORF9CRUhBVklPUl9GSUxMX0NPTVBPU0VSEAESKQolU0xB'
    'U0hfQ09NTUFORF9CRUhBVklPUl9JTU1FRElBVEVfU0VORBAC');

@$core.Deprecated('Use slashCommandSourceDescriptor instead')
const SlashCommandSource$json = {
  '1': 'SlashCommandSource',
  '2': [
    {'1': 'SLASH_COMMAND_SOURCE_UNSPECIFIED', '2': 0},
    {'1': 'SLASH_COMMAND_SOURCE_WORKSPACE_SKILL', '2': 1},
    {'1': 'SLASH_COMMAND_SOURCE_USER_SKILL', '2': 2},
    {'1': 'SLASH_COMMAND_SOURCE_PLUGIN', '2': 3},
    {'1': 'SLASH_COMMAND_SOURCE_AGENT_BUILTIN', '2': 4},
    {'1': 'SLASH_COMMAND_SOURCE_GATEWAY_BUILTIN', '2': 5},
  ],
};

/// Descriptor for `SlashCommandSource`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List slashCommandSourceDescriptor = $convert.base64Decode(
    'ChJTbGFzaENvbW1hbmRTb3VyY2USJAogU0xBU0hfQ09NTUFORF9TT1VSQ0VfVU5TUEVDSUZJRU'
    'QQABIoCiRTTEFTSF9DT01NQU5EX1NPVVJDRV9XT1JLU1BBQ0VfU0tJTEwQARIjCh9TTEFTSF9D'
    'T01NQU5EX1NPVVJDRV9VU0VSX1NLSUxMEAISHwobU0xBU0hfQ09NTUFORF9TT1VSQ0VfUExVR0'
    'lOEAMSJgoiU0xBU0hfQ09NTUFORF9TT1VSQ0VfQUdFTlRfQlVJTFRJThAEEigKJFNMQVNIX0NP'
    'TU1BTkRfU09VUkNFX0dBVEVXQVlfQlVJTFRJThAF');

@$core.Deprecated('Use settingCategoryDescriptor instead')
const SettingCategory$json = {
  '1': 'SettingCategory',
  '2': [
    {'1': 'SETTING_CATEGORY_UNSPECIFIED', '2': 0},
    {'1': 'SETTING_CATEGORY_GENERAL', '2': 1},
    {'1': 'SETTING_CATEGORY_PERMISSION', '2': 2},
    {'1': 'SETTING_CATEGORY_SANDBOX', '2': 3},
    {'1': 'SETTING_CATEGORY_EXECUTION', '2': 4},
  ],
};

/// Descriptor for `SettingCategory`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List settingCategoryDescriptor = $convert.base64Decode(
    'Cg9TZXR0aW5nQ2F0ZWdvcnkSIAocU0VUVElOR19DQVRFR09SWV9VTlNQRUNJRklFRBAAEhwKGF'
    'NFVFRJTkdfQ0FURUdPUllfR0VORVJBTBABEh8KG1NFVFRJTkdfQ0FURUdPUllfUEVSTUlTU0lP'
    'ThACEhwKGFNFVFRJTkdfQ0FURUdPUllfU0FOREJPWBADEh4KGlNFVFRJTkdfQ0FURUdPUllfRV'
    'hFQ1VUSU9OEAQ=');

@$core.Deprecated('Use settingIconDescriptor instead')
const SettingIcon$json = {
  '1': 'SettingIcon',
  '2': [
    {'1': 'SETTING_ICON_UNSPECIFIED', '2': 0},
    {'1': 'SETTING_ICON_DEFAULT', '2': 1},
    {'1': 'SETTING_ICON_SHIELD', '2': 2},
    {'1': 'SETTING_ICON_LOCK', '2': 3},
    {'1': 'SETTING_ICON_TERMINAL', '2': 4},
    {'1': 'SETTING_ICON_WARNING', '2': 5},
    {'1': 'SETTING_ICON_BOLT', '2': 6},
  ],
};

/// Descriptor for `SettingIcon`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List settingIconDescriptor = $convert.base64Decode(
    'CgtTZXR0aW5nSWNvbhIcChhTRVRUSU5HX0lDT05fVU5TUEVDSUZJRUQQABIYChRTRVRUSU5HX0'
    'lDT05fREVGQVVMVBABEhcKE1NFVFRJTkdfSUNPTl9TSElFTEQQAhIVChFTRVRUSU5HX0lDT05f'
    'TE9DSxADEhkKFVNFVFRJTkdfSUNPTl9URVJNSU5BTBAEEhgKFFNFVFRJTkdfSUNPTl9XQVJOSU'
    '5HEAUSFQoRU0VUVElOR19JQ09OX0JPTFQQBg==');

@$core.Deprecated('Use quotaSourceDescriptor instead')
const QuotaSource$json = {
  '1': 'QuotaSource',
  '2': [
    {'1': 'QUOTA_SOURCE_UNSPECIFIED', '2': 0},
    {'1': 'QUOTA_SOURCE_OFFICIAL_QUOTA', '2': 1},
    {'1': 'QUOTA_SOURCE_LOCAL_TELEMETRY', '2': 2},
  ],
};

/// Descriptor for `QuotaSource`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List quotaSourceDescriptor = $convert.base64Decode(
    'CgtRdW90YVNvdXJjZRIcChhRVU9UQV9TT1VSQ0VfVU5TUEVDSUZJRUQQABIfChtRVU9UQV9TT1'
    'VSQ0VfT0ZGSUNJQUxfUVVPVEEQARIgChxRVU9UQV9TT1VSQ0VfTE9DQUxfVEVMRU1FVFJZEAI=');

@$core.Deprecated('Use subagentStatusDescriptor instead')
const SubagentStatus$json = {
  '1': 'SubagentStatus',
  '2': [
    {'1': 'SUBAGENT_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'SUBAGENT_STATUS_WORKING', '2': 1},
    {'1': 'SUBAGENT_STATUS_WAITING', '2': 2},
    {'1': 'SUBAGENT_STATUS_WAITING_APPROVAL', '2': 3},
    {'1': 'SUBAGENT_STATUS_IDLE', '2': 4},
    {'1': 'SUBAGENT_STATUS_COMPLETED', '2': 5},
    {'1': 'SUBAGENT_STATUS_STOPPED', '2': 6},
    {'1': 'SUBAGENT_STATUS_ERROR', '2': 7},
    {'1': 'SUBAGENT_STATUS_KILLED', '2': 8},
  ],
};

/// Descriptor for `SubagentStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List subagentStatusDescriptor = $convert.base64Decode(
    'Cg5TdWJhZ2VudFN0YXR1cxIfChtTVUJBR0VOVF9TVEFUVVNfVU5TUEVDSUZJRUQQABIbChdTVU'
    'JBR0VOVF9TVEFUVVNfV09SS0lORxABEhsKF1NVQkFHRU5UX1NUQVRVU19XQUlUSU5HEAISJAog'
    'U1VCQUdFTlRfU1RBVFVTX1dBSVRJTkdfQVBQUk9WQUwQAxIYChRTVUJBR0VOVF9TVEFUVVNfSU'
    'RMRRAEEh0KGVNVQkFHRU5UX1NUQVRVU19DT01QTEVURUQQBRIbChdTVUJBR0VOVF9TVEFUVVNf'
    'U1RPUFBFRBAGEhkKFVNVQkFHRU5UX1NUQVRVU19FUlJPUhAHEhoKFlNVQkFHRU5UX1NUQVRVU1'
    '9LSUxMRUQQCA==');

@$core.Deprecated('Use modelSelectionDescriptor instead')
const ModelSelection$json = {
  '1': 'ModelSelection',
  '2': [
    {'1': 'model_id', '3': 1, '4': 1, '5': 9, '10': 'modelId'},
    {'1': 'reasoning_effort', '3': 2, '4': 1, '5': 9, '10': 'reasoningEffort'},
    {'1': 'display_label', '3': 3, '4': 1, '5': 9, '10': 'displayLabel'},
  ],
};

/// Descriptor for `ModelSelection`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List modelSelectionDescriptor = $convert.base64Decode(
    'Cg5Nb2RlbFNlbGVjdGlvbhIZCghtb2RlbF9pZBgBIAEoCVIHbW9kZWxJZBIpChByZWFzb25pbm'
    'dfZWZmb3J0GAIgASgJUg9yZWFzb25pbmdFZmZvcnQSIwoNZGlzcGxheV9sYWJlbBgDIAEoCVIM'
    'ZGlzcGxheUxhYmVs');

@$core.Deprecated('Use reasoningEffortOptionDescriptor instead')
const ReasoningEffortOption$json = {
  '1': 'ReasoningEffortOption',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'label', '3': 2, '4': 1, '5': 9, '10': 'label'},
    {'1': 'description', '3': 3, '4': 1, '5': 9, '10': 'description'},
  ],
};

/// Descriptor for `ReasoningEffortOption`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List reasoningEffortOptionDescriptor = $convert.base64Decode(
    'ChVSZWFzb25pbmdFZmZvcnRPcHRpb24SDgoCaWQYASABKAlSAmlkEhQKBWxhYmVsGAIgASgJUg'
    'VsYWJlbBIgCgtkZXNjcmlwdGlvbhgDIAEoCVILZGVzY3JpcHRpb24=');

@$core.Deprecated('Use modelDescriptorDescriptor instead')
const ModelDescriptor$json = {
  '1': 'ModelDescriptor',
  '2': [
    {'1': 'model_id', '3': 1, '4': 1, '5': 9, '10': 'modelId'},
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'description', '3': 3, '4': 1, '5': 9, '10': 'description'},
    {
      '1': 'reasoning_efforts',
      '3': 4,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.ReasoningEffortOption',
      '10': 'reasoningEfforts'
    },
    {'1': 'is_default', '3': 5, '4': 1, '5': 8, '10': 'isDefault'},
    {'1': 'available', '3': 6, '4': 1, '5': 8, '10': 'available'},
    {
      '1': 'default_reasoning_effort',
      '3': 7,
      '4': 1,
      '5': 9,
      '10': 'defaultReasoningEffort'
    },
  ],
};

/// Descriptor for `ModelDescriptor`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List modelDescriptorDescriptor = $convert.base64Decode(
    'Cg9Nb2RlbERlc2NyaXB0b3ISGQoIbW9kZWxfaWQYASABKAlSB21vZGVsSWQSIQoMZGlzcGxheV'
    '9uYW1lGAIgASgJUgtkaXNwbGF5TmFtZRIgCgtkZXNjcmlwdGlvbhgDIAEoCVILZGVzY3JpcHRp'
    'b24STgoRcmVhc29uaW5nX2VmZm9ydHMYBCADKAsyIS5jb25kdWl0LnYzLlJlYXNvbmluZ0VmZm'
    '9ydE9wdGlvblIQcmVhc29uaW5nRWZmb3J0cxIdCgppc19kZWZhdWx0GAUgASgIUglpc0RlZmF1'
    'bHQSHAoJYXZhaWxhYmxlGAYgASgIUglhdmFpbGFibGUSOAoYZGVmYXVsdF9yZWFzb25pbmdfZW'
    'Zmb3J0GAcgASgJUhZkZWZhdWx0UmVhc29uaW5nRWZmb3J0');

@$core.Deprecated('Use slashCommandDescriptor instead')
const SlashCommand$json = {
  '1': 'SlashCommand',
  '2': [
    {'1': 'name', '3': 1, '4': 1, '5': 9, '10': 'name'},
    {'1': 'description', '3': 2, '4': 1, '5': 9, '10': 'description'},
    {'1': 'usage_hint', '3': 3, '4': 1, '5': 9, '10': 'usageHint'},
    {
      '1': 'execution_mode',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.SlashCommandExecutionMode',
      '10': 'executionMode'
    },
    {
      '1': 'behavior',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.SlashCommandBehavior',
      '10': 'behavior'
    },
    {
      '1': 'source',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.SlashCommandSource',
      '10': 'source'
    },
    {
      '1': 'requires_confirmation',
      '3': 7,
      '4': 1,
      '5': 8,
      '10': 'requiresConfirmation'
    },
    {'1': 'available', '3': 8, '4': 1, '5': 8, '10': 'available'},
  ],
};

/// Descriptor for `SlashCommand`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List slashCommandDescriptor = $convert.base64Decode(
    'CgxTbGFzaENvbW1hbmQSEgoEbmFtZRgBIAEoCVIEbmFtZRIgCgtkZXNjcmlwdGlvbhgCIAEoCV'
    'ILZGVzY3JpcHRpb24SHQoKdXNhZ2VfaGludBgDIAEoCVIJdXNhZ2VIaW50EkwKDmV4ZWN1dGlv'
    'bl9tb2RlGAQgASgOMiUuY29uZHVpdC52My5TbGFzaENvbW1hbmRFeGVjdXRpb25Nb2RlUg1leG'
    'VjdXRpb25Nb2RlEjwKCGJlaGF2aW9yGAUgASgOMiAuY29uZHVpdC52My5TbGFzaENvbW1hbmRC'
    'ZWhhdmlvclIIYmVoYXZpb3ISNgoGc291cmNlGAYgASgOMh4uY29uZHVpdC52My5TbGFzaENvbW'
    '1hbmRTb3VyY2VSBnNvdXJjZRIzChVyZXF1aXJlc19jb25maXJtYXRpb24YByABKAhSFHJlcXVp'
    'cmVzQ29uZmlybWF0aW9uEhwKCWF2YWlsYWJsZRgIIAEoCFIJYXZhaWxhYmxl');

@$core.Deprecated('Use settingOptionDescriptor instead')
const SettingOption$json = {
  '1': 'SettingOption',
  '2': [
    {'1': 'value', '3': 1, '4': 1, '5': 9, '10': 'value'},
    {'1': 'label', '3': 2, '4': 1, '5': 9, '10': 'label'},
    {'1': 'description', '3': 3, '4': 1, '5': 9, '10': 'description'},
    {
      '1': 'risk_level',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.RiskLevel',
      '10': 'riskLevel'
    },
    {
      '1': 'requires_confirmation',
      '3': 5,
      '4': 1,
      '5': 8,
      '10': 'requiresConfirmation'
    },
    {
      '1': 'icon',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.SettingIcon',
      '10': 'icon'
    },
  ],
};

/// Descriptor for `SettingOption`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List settingOptionDescriptor = $convert.base64Decode(
    'Cg1TZXR0aW5nT3B0aW9uEhQKBXZhbHVlGAEgASgJUgV2YWx1ZRIUCgVsYWJlbBgCIAEoCVIFbG'
    'FiZWwSIAoLZGVzY3JpcHRpb24YAyABKAlSC2Rlc2NyaXB0aW9uEjQKCnJpc2tfbGV2ZWwYBCAB'
    'KA4yFS5jb25kdWl0LnYzLlJpc2tMZXZlbFIJcmlza0xldmVsEjMKFXJlcXVpcmVzX2NvbmZpcm'
    '1hdGlvbhgFIAEoCFIUcmVxdWlyZXNDb25maXJtYXRpb24SKwoEaWNvbhgGIAEoDjIXLmNvbmR1'
    'aXQudjMuU2V0dGluZ0ljb25SBGljb24=');

@$core.Deprecated('Use settingDescriptorDescriptor instead')
const SettingDescriptor$json = {
  '1': 'SettingDescriptor',
  '2': [
    {'1': 'key', '3': 1, '4': 1, '5': 9, '10': 'key'},
    {'1': 'label', '3': 2, '4': 1, '5': 9, '10': 'label'},
    {'1': 'description', '3': 3, '4': 1, '5': 9, '10': 'description'},
    {
      '1': 'category',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.SettingCategory',
      '10': 'category'
    },
    {
      '1': 'scope',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.ControlScope',
      '10': 'scope'
    },
    {'1': 'read_only_reason', '3': 6, '4': 1, '5': 9, '10': 'readOnlyReason'},
    {
      '1': 'options',
      '3': 7,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.SettingOption',
      '10': 'options'
    },
    {'1': 'default_value', '3': 8, '4': 1, '5': 9, '10': 'defaultValue'},
    {
      '1': 'icon',
      '3': 9,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.SettingIcon',
      '10': 'icon'
    },
  ],
};

/// Descriptor for `SettingDescriptor`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List settingDescriptorDescriptor = $convert.base64Decode(
    'ChFTZXR0aW5nRGVzY3JpcHRvchIQCgNrZXkYASABKAlSA2tleRIUCgVsYWJlbBgCIAEoCVIFbG'
    'FiZWwSIAoLZGVzY3JpcHRpb24YAyABKAlSC2Rlc2NyaXB0aW9uEjcKCGNhdGVnb3J5GAQgASgO'
    'MhsuY29uZHVpdC52My5TZXR0aW5nQ2F0ZWdvcnlSCGNhdGVnb3J5Ei4KBXNjb3BlGAUgASgOMh'
    'guY29uZHVpdC52My5Db250cm9sU2NvcGVSBXNjb3BlEigKEHJlYWRfb25seV9yZWFzb24YBiAB'
    'KAlSDnJlYWRPbmx5UmVhc29uEjMKB29wdGlvbnMYByADKAsyGS5jb25kdWl0LnYzLlNldHRpbm'
    'dPcHRpb25SB29wdGlvbnMSIwoNZGVmYXVsdF92YWx1ZRgIIAEoCVIMZGVmYXVsdFZhbHVlEisK'
    'BGljb24YCSABKA4yFy5jb25kdWl0LnYzLlNldHRpbmdJY29uUgRpY29u');

@$core.Deprecated('Use settingValueDescriptor instead')
const SettingValue$json = {
  '1': 'SettingValue',
  '2': [
    {'1': 'key', '3': 1, '4': 1, '5': 9, '10': 'key'},
    {'1': 'value', '3': 2, '4': 1, '5': 9, '10': 'value'},
    {'1': 'display_label', '3': 3, '4': 1, '5': 9, '10': 'displayLabel'},
    {
      '1': 'risk_level',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.RiskLevel',
      '10': 'riskLevel'
    },
  ],
};

/// Descriptor for `SettingValue`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List settingValueDescriptor = $convert.base64Decode(
    'CgxTZXR0aW5nVmFsdWUSEAoDa2V5GAEgASgJUgNrZXkSFAoFdmFsdWUYAiABKAlSBXZhbHVlEi'
    'MKDWRpc3BsYXlfbGFiZWwYAyABKAlSDGRpc3BsYXlMYWJlbBI0CgpyaXNrX2xldmVsGAQgASgO'
    'MhUuY29uZHVpdC52My5SaXNrTGV2ZWxSCXJpc2tMZXZlbA==');

@$core.Deprecated('Use sessionConfigDescriptor instead')
const SessionConfig$json = {
  '1': 'SessionConfig',
  '2': [
    {
      '1': 'model',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ModelSelection',
      '10': 'model'
    },
    {
      '1': 'settings',
      '3': 2,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.SettingValue',
      '10': 'settings'
    },
    {'1': 'config_rev', '3': 3, '4': 1, '5': 4, '10': 'configRev'},
  ],
};

/// Descriptor for `SessionConfig`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionConfigDescriptor = $convert.base64Decode(
    'Cg1TZXNzaW9uQ29uZmlnEjAKBW1vZGVsGAEgASgLMhouY29uZHVpdC52My5Nb2RlbFNlbGVjdG'
    'lvblIFbW9kZWwSNAoIc2V0dGluZ3MYAiADKAsyGC5jb25kdWl0LnYzLlNldHRpbmdWYWx1ZVII'
    'c2V0dGluZ3MSHQoKY29uZmlnX3JldhgDIAEoBFIJY29uZmlnUmV2');

@$core.Deprecated('Use contextUsageSnapshotDescriptor instead')
const ContextUsageSnapshot$json = {
  '1': 'ContextUsageSnapshot',
  '2': [
    {
      '1': 'context_window_tokens',
      '3': 1,
      '4': 1,
      '5': 3,
      '10': 'contextWindowTokens'
    },
    {'1': 'used_tokens', '3': 2, '4': 1, '5': 3, '10': 'usedTokens'},
    {'1': 'remaining_tokens', '3': 3, '4': 1, '5': 3, '10': 'remainingTokens'},
    {'1': 'used_percent', '3': 4, '4': 1, '5': 1, '10': 'usedPercent'},
    {
      '1': 'remaining_percent',
      '3': 5,
      '4': 1,
      '5': 1,
      '10': 'remainingPercent'
    },
    {'1': 'input_tokens', '3': 6, '4': 1, '5': 3, '10': 'inputTokens'},
    {'1': 'cache_read_tokens', '3': 7, '4': 1, '5': 3, '10': 'cacheReadTokens'},
    {
      '1': 'cache_write_tokens',
      '3': 8,
      '4': 1,
      '5': 3,
      '10': 'cacheWriteTokens'
    },
    {'1': 'output_tokens', '3': 9, '4': 1, '5': 3, '10': 'outputTokens'},
    {'1': 'reasoning_tokens', '3': 10, '4': 1, '5': 3, '10': 'reasoningTokens'},
    {
      '1': 'reasoning_tokens_available',
      '3': 11,
      '4': 1,
      '5': 8,
      '10': 'reasoningTokensAvailable'
    },
    {
      '1': 'session_total_input_tokens',
      '3': 12,
      '4': 1,
      '5': 3,
      '10': 'sessionTotalInputTokens'
    },
    {
      '1': 'session_total_cache_read_tokens',
      '3': 13,
      '4': 1,
      '5': 3,
      '10': 'sessionTotalCacheReadTokens'
    },
    {
      '1': 'session_total_output_tokens',
      '3': 14,
      '4': 1,
      '5': 3,
      '10': 'sessionTotalOutputTokens'
    },
    {
      '1': 'is_window_estimated',
      '3': 15,
      '4': 1,
      '5': 8,
      '10': 'isWindowEstimated'
    },
    {'1': 'model_id', '3': 16, '4': 1, '5': 9, '10': 'modelId'},
  ],
};

/// Descriptor for `ContextUsageSnapshot`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List contextUsageSnapshotDescriptor = $convert.base64Decode(
    'ChRDb250ZXh0VXNhZ2VTbmFwc2hvdBIyChVjb250ZXh0X3dpbmRvd190b2tlbnMYASABKANSE2'
    'NvbnRleHRXaW5kb3dUb2tlbnMSHwoLdXNlZF90b2tlbnMYAiABKANSCnVzZWRUb2tlbnMSKQoQ'
    'cmVtYWluaW5nX3Rva2VucxgDIAEoA1IPcmVtYWluaW5nVG9rZW5zEiEKDHVzZWRfcGVyY2VudB'
    'gEIAEoAVILdXNlZFBlcmNlbnQSKwoRcmVtYWluaW5nX3BlcmNlbnQYBSABKAFSEHJlbWFpbmlu'
    'Z1BlcmNlbnQSIQoMaW5wdXRfdG9rZW5zGAYgASgDUgtpbnB1dFRva2VucxIqChFjYWNoZV9yZW'
    'FkX3Rva2VucxgHIAEoA1IPY2FjaGVSZWFkVG9rZW5zEiwKEmNhY2hlX3dyaXRlX3Rva2VucxgI'
    'IAEoA1IQY2FjaGVXcml0ZVRva2VucxIjCg1vdXRwdXRfdG9rZW5zGAkgASgDUgxvdXRwdXRUb2'
    'tlbnMSKQoQcmVhc29uaW5nX3Rva2VucxgKIAEoA1IPcmVhc29uaW5nVG9rZW5zEjwKGnJlYXNv'
    'bmluZ190b2tlbnNfYXZhaWxhYmxlGAsgASgIUhhyZWFzb25pbmdUb2tlbnNBdmFpbGFibGUSOw'
    'oac2Vzc2lvbl90b3RhbF9pbnB1dF90b2tlbnMYDCABKANSF3Nlc3Npb25Ub3RhbElucHV0VG9r'
    'ZW5zEkQKH3Nlc3Npb25fdG90YWxfY2FjaGVfcmVhZF90b2tlbnMYDSABKANSG3Nlc3Npb25Ub3'
    'RhbENhY2hlUmVhZFRva2VucxI9ChtzZXNzaW9uX3RvdGFsX291dHB1dF90b2tlbnMYDiABKANS'
    'GHNlc3Npb25Ub3RhbE91dHB1dFRva2VucxIuChNpc193aW5kb3dfZXN0aW1hdGVkGA8gASgIUh'
    'Fpc1dpbmRvd0VzdGltYXRlZBIZCghtb2RlbF9pZBgQIAEoCVIHbW9kZWxJZA==');

@$core.Deprecated('Use modelUsageBreakdownDescriptor instead')
const ModelUsageBreakdown$json = {
  '1': 'ModelUsageBreakdown',
  '2': [
    {'1': 'model_id', '3': 1, '4': 1, '5': 9, '10': 'modelId'},
    {'1': 'display_label', '3': 2, '4': 1, '5': 9, '10': 'displayLabel'},
    {'1': 'group', '3': 3, '4': 1, '5': 9, '10': 'group'},
    {'1': 'calls', '3': 4, '4': 1, '5': 3, '10': 'calls'},
    {'1': 'input_tokens', '3': 5, '4': 1, '5': 3, '10': 'inputTokens'},
    {'1': 'cache_read_tokens', '3': 6, '4': 1, '5': 3, '10': 'cacheReadTokens'},
    {'1': 'output_tokens', '3': 7, '4': 1, '5': 3, '10': 'outputTokens'},
    {'1': 'cache_hit_rate', '3': 8, '4': 1, '5': 1, '10': 'cacheHitRate'},
    {'1': 'agent_id', '3': 9, '4': 1, '5': 9, '10': 'agentId'},
  ],
  '9': [
    {'1': 10, '2': 11},
  ],
  '10': ['account_id'],
};

/// Descriptor for `ModelUsageBreakdown`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List modelUsageBreakdownDescriptor = $convert.base64Decode(
    'ChNNb2RlbFVzYWdlQnJlYWtkb3duEhkKCG1vZGVsX2lkGAEgASgJUgdtb2RlbElkEiMKDWRpc3'
    'BsYXlfbGFiZWwYAiABKAlSDGRpc3BsYXlMYWJlbBIUCgVncm91cBgDIAEoCVIFZ3JvdXASFAoF'
    'Y2FsbHMYBCABKANSBWNhbGxzEiEKDGlucHV0X3Rva2VucxgFIAEoA1ILaW5wdXRUb2tlbnMSKg'
    'oRY2FjaGVfcmVhZF90b2tlbnMYBiABKANSD2NhY2hlUmVhZFRva2VucxIjCg1vdXRwdXRfdG9r'
    'ZW5zGAcgASgDUgxvdXRwdXRUb2tlbnMSJAoOY2FjaGVfaGl0X3JhdGUYCCABKAFSDGNhY2hlSG'
    'l0UmF0ZRIZCghhZ2VudF9pZBgJIAEoCVIHYWdlbnRJZEoECAoQC1IKYWNjb3VudF9pZA==');

@$core.Deprecated('Use usageBucketDescriptor instead')
const UsageBucket$json = {
  '1': 'UsageBucket',
  '2': [
    {'1': 'label', '3': 1, '4': 1, '5': 9, '10': 'label'},
    {'1': 'bucket_start_ms', '3': 2, '4': 1, '5': 3, '10': 'bucketStartMs'},
    {'1': 'total_tokens', '3': 3, '4': 1, '5': 3, '10': 'totalTokens'},
    {'1': 'input_tokens', '3': 4, '4': 1, '5': 3, '10': 'inputTokens'},
    {'1': 'cache_read_tokens', '3': 5, '4': 1, '5': 3, '10': 'cacheReadTokens'},
    {'1': 'output_tokens', '3': 6, '4': 1, '5': 3, '10': 'outputTokens'},
    {'1': 'calls', '3': 7, '4': 1, '5': 3, '10': 'calls'},
  ],
};

/// Descriptor for `UsageBucket`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List usageBucketDescriptor = $convert.base64Decode(
    'CgtVc2FnZUJ1Y2tldBIUCgVsYWJlbBgBIAEoCVIFbGFiZWwSJgoPYnVja2V0X3N0YXJ0X21zGA'
    'IgASgDUg1idWNrZXRTdGFydE1zEiEKDHRvdGFsX3Rva2VucxgDIAEoA1ILdG90YWxUb2tlbnMS'
    'IQoMaW5wdXRfdG9rZW5zGAQgASgDUgtpbnB1dFRva2VucxIqChFjYWNoZV9yZWFkX3Rva2Vucx'
    'gFIAEoA1IPY2FjaGVSZWFkVG9rZW5zEiMKDW91dHB1dF90b2tlbnMYBiABKANSDG91dHB1dFRv'
    'a2VucxIUCgVjYWxscxgHIAEoA1IFY2FsbHM=');

@$core.Deprecated('Use sessionUsageSummaryDescriptor instead')
const SessionUsageSummary$json = {
  '1': 'SessionUsageSummary',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'agent_id', '3': 2, '4': 1, '5': 9, '10': 'agentId'},
    {'1': 'title', '3': 4, '4': 1, '5': 9, '10': 'title'},
    {'1': 'model_label', '3': 5, '4': 1, '5': 9, '10': 'modelLabel'},
    {'1': 'total_tokens', '3': 6, '4': 1, '5': 3, '10': 'totalTokens'},
    {'1': 'calls', '3': 7, '4': 1, '5': 3, '10': 'calls'},
    {'1': 'updated_at_ms', '3': 8, '4': 1, '5': 3, '10': 'updatedAtMs'},
    {'1': 'source_id', '3': 9, '4': 1, '5': 9, '10': 'sourceId'},
  ],
  '9': [
    {'1': 3, '2': 4},
  ],
  '10': ['account_id'],
};

/// Descriptor for `SessionUsageSummary`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionUsageSummaryDescriptor = $convert.base64Decode(
    'ChNTZXNzaW9uVXNhZ2VTdW1tYXJ5Eh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZBIZCg'
    'hhZ2VudF9pZBgCIAEoCVIHYWdlbnRJZBIUCgV0aXRsZRgEIAEoCVIFdGl0bGUSHwoLbW9kZWxf'
    'bGFiZWwYBSABKAlSCm1vZGVsTGFiZWwSIQoMdG90YWxfdG9rZW5zGAYgASgDUgt0b3RhbFRva2'
    'VucxIUCgVjYWxscxgHIAEoA1IFY2FsbHMSIgoNdXBkYXRlZF9hdF9tcxgIIAEoA1ILdXBkYXRl'
    'ZEF0TXMSGwoJc291cmNlX2lkGAkgASgJUghzb3VyY2VJZEoECAMQBFIKYWNjb3VudF9pZA==');

@$core.Deprecated('Use usageStatsReportDescriptor instead')
const UsageStatsReport$json = {
  '1': 'UsageStatsReport',
  '2': [
    {'1': 'range', '3': 1, '4': 1, '5': 9, '10': 'range'},
    {'1': 'agent_id_filter', '3': 2, '4': 1, '5': 9, '10': 'agentIdFilter'},
    {'1': 'total_tokens', '3': 4, '4': 1, '5': 3, '10': 'totalTokens'},
    {'1': 'input_tokens', '3': 5, '4': 1, '5': 3, '10': 'inputTokens'},
    {'1': 'cache_read_tokens', '3': 6, '4': 1, '5': 3, '10': 'cacheReadTokens'},
    {'1': 'output_tokens', '3': 7, '4': 1, '5': 3, '10': 'outputTokens'},
    {'1': 'calls', '3': 8, '4': 1, '5': 3, '10': 'calls'},
    {'1': 'cache_hit_rate', '3': 9, '4': 1, '5': 1, '10': 'cacheHitRate'},
    {'1': 'available_agents', '3': 10, '4': 3, '5': 9, '10': 'availableAgents'},
    {
      '1': 'buckets',
      '3': 12,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.UsageBucket',
      '10': 'buckets'
    },
    {
      '1': 'by_model',
      '3': 13,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.ModelUsageBreakdown',
      '10': 'byModel'
    },
    {
      '1': 'top_sessions',
      '3': 14,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.SessionUsageSummary',
      '10': 'topSessions'
    },
    {'1': 'generated_at_ms', '3': 15, '4': 1, '5': 3, '10': 'generatedAtMs'},
    {'1': 'revision', '3': 16, '4': 1, '5': 4, '10': 'revision'},
    {'1': 'indexing', '3': 17, '4': 1, '5': 8, '10': 'indexing'},
    {'1': 'incomplete', '3': 18, '4': 1, '5': 8, '10': 'incomplete'},
    {
      '1': 'by_source',
      '3': 19,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.SourceUsageSummary',
      '10': 'bySource'
    },
    {'1': 'source_id_filter', '3': 20, '4': 1, '5': 9, '10': 'sourceIdFilter'},
  ],
  '9': [
    {'1': 3, '2': 4},
    {'1': 11, '2': 12},
  ],
  '10': ['account_id_filter', 'available_accounts'],
};

/// Descriptor for `UsageStatsReport`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List usageStatsReportDescriptor = $convert.base64Decode(
    'ChBVc2FnZVN0YXRzUmVwb3J0EhQKBXJhbmdlGAEgASgJUgVyYW5nZRImCg9hZ2VudF9pZF9maW'
    'x0ZXIYAiABKAlSDWFnZW50SWRGaWx0ZXISIQoMdG90YWxfdG9rZW5zGAQgASgDUgt0b3RhbFRv'
    'a2VucxIhCgxpbnB1dF90b2tlbnMYBSABKANSC2lucHV0VG9rZW5zEioKEWNhY2hlX3JlYWRfdG'
    '9rZW5zGAYgASgDUg9jYWNoZVJlYWRUb2tlbnMSIwoNb3V0cHV0X3Rva2VucxgHIAEoA1IMb3V0'
    'cHV0VG9rZW5zEhQKBWNhbGxzGAggASgDUgVjYWxscxIkCg5jYWNoZV9oaXRfcmF0ZRgJIAEoAV'
    'IMY2FjaGVIaXRSYXRlEikKEGF2YWlsYWJsZV9hZ2VudHMYCiADKAlSD2F2YWlsYWJsZUFnZW50'
    'cxIxCgdidWNrZXRzGAwgAygLMhcuY29uZHVpdC52My5Vc2FnZUJ1Y2tldFIHYnVja2V0cxI6Cg'
    'hieV9tb2RlbBgNIAMoCzIfLmNvbmR1aXQudjMuTW9kZWxVc2FnZUJyZWFrZG93blIHYnlNb2Rl'
    'bBJCCgx0b3Bfc2Vzc2lvbnMYDiADKAsyHy5jb25kdWl0LnYzLlNlc3Npb25Vc2FnZVN1bW1hcn'
    'lSC3RvcFNlc3Npb25zEiYKD2dlbmVyYXRlZF9hdF9tcxgPIAEoA1INZ2VuZXJhdGVkQXRNcxIa'
    'CghyZXZpc2lvbhgQIAEoBFIIcmV2aXNpb24SGgoIaW5kZXhpbmcYESABKAhSCGluZGV4aW5nEh'
    '4KCmluY29tcGxldGUYEiABKAhSCmluY29tcGxldGUSOwoJYnlfc291cmNlGBMgAygLMh4uY29u'
    'ZHVpdC52My5Tb3VyY2VVc2FnZVN1bW1hcnlSCGJ5U291cmNlEigKEHNvdXJjZV9pZF9maWx0ZX'
    'IYFCABKAlSDnNvdXJjZUlkRmlsdGVySgQIAxAESgQICxAMUhFhY2NvdW50X2lkX2ZpbHRlclIS'
    'YXZhaWxhYmxlX2FjY291bnRz');

@$core.Deprecated('Use quotaWindowDescriptor instead')
const QuotaWindow$json = {
  '1': 'QuotaWindow',
  '2': [
    {'1': 'window_id', '3': 1, '4': 1, '5': 9, '10': 'windowId'},
    {'1': 'label', '3': 2, '4': 1, '5': 9, '10': 'label'},
    {
      '1': 'source',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.QuotaSource',
      '10': 'source'
    },
    {
      '1': 'has_official_quota',
      '3': 4,
      '4': 1,
      '5': 8,
      '10': 'hasOfficialQuota'
    },
    {'1': 'used_percent', '3': 5, '4': 1, '5': 1, '10': 'usedPercent'},
    {
      '1': 'remaining_percent',
      '3': 6,
      '4': 1,
      '5': 1,
      '10': 'remainingPercent'
    },
    {'1': 'reset_at_ms', '3': 7, '4': 1, '5': 3, '10': 'resetAtMs'},
    {'1': 'calls', '3': 8, '4': 1, '5': 3, '10': 'calls'},
    {'1': 'input_tokens', '3': 9, '4': 1, '5': 3, '10': 'inputTokens'},
    {
      '1': 'cache_read_tokens',
      '3': 10,
      '4': 1,
      '5': 3,
      '10': 'cacheReadTokens'
    },
    {'1': 'output_tokens', '3': 11, '4': 1, '5': 3, '10': 'outputTokens'},
    {'1': 'cache_hit_rate', '3': 12, '4': 1, '5': 1, '10': 'cacheHitRate'},
    {
      '1': 'by_model',
      '3': 13,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.ModelUsageBreakdown',
      '10': 'byModel'
    },
    {'1': 'note', '3': 14, '4': 1, '5': 9, '10': 'note'},
    {'1': 'as_of_ms', '3': 15, '4': 1, '5': 3, '10': 'asOfMs'},
    {'1': 'stale', '3': 16, '4': 1, '5': 8, '10': 'stale'},
    {'1': 'group_label', '3': 17, '4': 1, '5': 9, '10': 'groupLabel'},
    {'1': 'disabled', '3': 18, '4': 1, '5': 8, '10': 'disabled'},
  ],
};

/// Descriptor for `QuotaWindow`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List quotaWindowDescriptor = $convert.base64Decode(
    'CgtRdW90YVdpbmRvdxIbCgl3aW5kb3dfaWQYASABKAlSCHdpbmRvd0lkEhQKBWxhYmVsGAIgAS'
    'gJUgVsYWJlbBIvCgZzb3VyY2UYAyABKA4yFy5jb25kdWl0LnYzLlF1b3RhU291cmNlUgZzb3Vy'
    'Y2USLAoSaGFzX29mZmljaWFsX3F1b3RhGAQgASgIUhBoYXNPZmZpY2lhbFF1b3RhEiEKDHVzZW'
    'RfcGVyY2VudBgFIAEoAVILdXNlZFBlcmNlbnQSKwoRcmVtYWluaW5nX3BlcmNlbnQYBiABKAFS'
    'EHJlbWFpbmluZ1BlcmNlbnQSHgoLcmVzZXRfYXRfbXMYByABKANSCXJlc2V0QXRNcxIUCgVjYW'
    'xscxgIIAEoA1IFY2FsbHMSIQoMaW5wdXRfdG9rZW5zGAkgASgDUgtpbnB1dFRva2VucxIqChFj'
    'YWNoZV9yZWFkX3Rva2VucxgKIAEoA1IPY2FjaGVSZWFkVG9rZW5zEiMKDW91dHB1dF90b2tlbn'
    'MYCyABKANSDG91dHB1dFRva2VucxIkCg5jYWNoZV9oaXRfcmF0ZRgMIAEoAVIMY2FjaGVIaXRS'
    'YXRlEjoKCGJ5X21vZGVsGA0gAygLMh8uY29uZHVpdC52My5Nb2RlbFVzYWdlQnJlYWtkb3duUg'
    'dieU1vZGVsEhIKBG5vdGUYDiABKAlSBG5vdGUSGAoIYXNfb2ZfbXMYDyABKANSBmFzT2ZNcxIU'
    'CgVzdGFsZRgQIAEoCFIFc3RhbGUSHwoLZ3JvdXBfbGFiZWwYESABKAlSCmdyb3VwTGFiZWwSGg'
    'oIZGlzYWJsZWQYEiABKAhSCGRpc2FibGVk');

@$core.Deprecated('Use subagentNodeDescriptor instead')
const SubagentNode$json = {
  '1': 'SubagentNode',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'name', '3': 2, '4': 1, '5': 9, '10': 'name'},
    {'1': 'role', '3': 3, '4': 1, '5': 9, '10': 'role'},
    {'1': 'model', '3': 4, '4': 1, '5': 9, '10': 'model'},
    {
      '1': 'status',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.SubagentStatus',
      '10': 'status'
    },
    {'1': 'task_summary', '3': 6, '4': 1, '5': 9, '10': 'taskSummary'},
    {'1': 'updated_at_ms', '3': 7, '4': 1, '5': 3, '10': 'updatedAtMs'},
    {'1': 'is_coordinator', '3': 8, '4': 1, '5': 8, '10': 'isCoordinator'},
  ],
};

/// Descriptor for `SubagentNode`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List subagentNodeDescriptor = $convert.base64Decode(
    'CgxTdWJhZ2VudE5vZGUSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklkEhIKBG5hbWUYAi'
    'ABKAlSBG5hbWUSEgoEcm9sZRgDIAEoCVIEcm9sZRIUCgVtb2RlbBgEIAEoCVIFbW9kZWwSMgoG'
    'c3RhdHVzGAUgASgOMhouY29uZHVpdC52My5TdWJhZ2VudFN0YXR1c1IGc3RhdHVzEiEKDHRhc2'
    'tfc3VtbWFyeRgGIAEoCVILdGFza1N1bW1hcnkSIgoNdXBkYXRlZF9hdF9tcxgHIAEoA1ILdXBk'
    'YXRlZEF0TXMSJQoOaXNfY29vcmRpbmF0b3IYCCABKAhSDWlzQ29vcmRpbmF0b3I=');

@$core.Deprecated('Use subagentThreadDescriptor instead')
const SubagentThread$json = {
  '1': 'SubagentThread',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'title', '3': 2, '4': 1, '5': 9, '10': 'title'},
    {'1': 'goal', '3': 3, '4': 1, '5': 9, '10': 'goal'},
    {'1': 'member_names', '3': 4, '4': 3, '5': 9, '10': 'memberNames'},
  ],
};

/// Descriptor for `SubagentThread`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List subagentThreadDescriptor = $convert.base64Decode(
    'Cg5TdWJhZ2VudFRocmVhZBIOCgJpZBgBIAEoCVICaWQSFAoFdGl0bGUYAiABKAlSBXRpdGxlEh'
    'IKBGdvYWwYAyABKAlSBGdvYWwSIQoMbWVtYmVyX25hbWVzGAQgAygJUgttZW1iZXJOYW1lcw==');

@$core.Deprecated('Use swarmBoardMessageDescriptor instead')
const SwarmBoardMessage$json = {
  '1': 'SwarmBoardMessage',
  '2': [
    {'1': 'seq', '3': 1, '4': 1, '5': 4, '10': 'seq'},
    {'1': 'sender', '3': 2, '4': 1, '5': 9, '10': 'sender'},
    {'1': 'text', '3': 3, '4': 1, '5': 9, '10': 'text'},
    {'1': 'timestamp_ms', '3': 4, '4': 1, '5': 3, '10': 'timestampMs'},
    {'1': 'kind', '3': 5, '4': 1, '5': 9, '10': 'kind'},
  ],
};

/// Descriptor for `SwarmBoardMessage`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List swarmBoardMessageDescriptor = $convert.base64Decode(
    'ChFTd2FybUJvYXJkTWVzc2FnZRIQCgNzZXEYASABKARSA3NlcRIWCgZzZW5kZXIYAiABKAlSBn'
    'NlbmRlchISCgR0ZXh0GAMgASgJUgR0ZXh0EiEKDHRpbWVzdGFtcF9tcxgEIAEoA1ILdGltZXN0'
    'YW1wTXMSEgoEa2luZBgFIAEoCVIEa2luZA==');

@$core.Deprecated('Use subagentGraphDescriptor instead')
const SubagentGraph$json = {
  '1': 'SubagentGraph',
  '2': [
    {'1': 'parent_session_id', '3': 1, '4': 1, '5': 9, '10': 'parentSessionId'},
    {'1': 'title', '3': 2, '4': 1, '5': 9, '10': 'title'},
    {'1': 'goal_title', '3': 3, '4': 1, '5': 9, '10': 'goalTitle'},
    {'1': 'goal_line', '3': 4, '4': 1, '5': 9, '10': 'goalLine'},
    {
      '1': 'nodes',
      '3': 5,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.SubagentNode',
      '10': 'nodes'
    },
    {
      '1': 'threads',
      '3': 6,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.SubagentThread',
      '10': 'threads'
    },
    {
      '1': 'board_messages',
      '3': 7,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.SwarmBoardMessage',
      '10': 'boardMessages'
    },
    {'1': 'updated_at_ms', '3': 8, '4': 1, '5': 3, '10': 'updatedAtMs'},
  ],
};

/// Descriptor for `SubagentGraph`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List subagentGraphDescriptor = $convert.base64Decode(
    'Cg1TdWJhZ2VudEdyYXBoEioKEXBhcmVudF9zZXNzaW9uX2lkGAEgASgJUg9wYXJlbnRTZXNzaW'
    '9uSWQSFAoFdGl0bGUYAiABKAlSBXRpdGxlEh0KCmdvYWxfdGl0bGUYAyABKAlSCWdvYWxUaXRs'
    'ZRIbCglnb2FsX2xpbmUYBCABKAlSCGdvYWxMaW5lEi4KBW5vZGVzGAUgAygLMhguY29uZHVpdC'
    '52My5TdWJhZ2VudE5vZGVSBW5vZGVzEjQKB3RocmVhZHMYBiADKAsyGi5jb25kdWl0LnYzLlN1'
    'YmFnZW50VGhyZWFkUgd0aHJlYWRzEkQKDmJvYXJkX21lc3NhZ2VzGAcgAygLMh0uY29uZHVpdC'
    '52My5Td2FybUJvYXJkTWVzc2FnZVINYm9hcmRNZXNzYWdlcxIiCg11cGRhdGVkX2F0X21zGAgg'
    'ASgDUgt1cGRhdGVkQXRNcw==');

@$core.Deprecated('Use controlCatalogDescriptor instead')
const ControlCatalog$json = {
  '1': 'ControlCatalog',
  '2': [
    {'1': 'agent_id', '3': 1, '4': 1, '5': 9, '10': 'agentId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'revision', '3': 4, '4': 1, '5': 9, '10': 'revision'},
    {'1': 'not_modified', '3': 5, '4': 1, '5': 8, '10': 'notModified'},
    {
      '1': 'model_scope',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.ControlScope',
      '10': 'modelScope'
    },
    {
      '1': 'model_read_only_reason',
      '3': 7,
      '4': 1,
      '5': 9,
      '10': 'modelReadOnlyReason'
    },
    {
      '1': 'models',
      '3': 8,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.ModelDescriptor',
      '10': 'models'
    },
    {
      '1': 'slash_command_scope',
      '3': 9,
      '4': 1,
      '5': 14,
      '6': '.conduit.v3.ControlScope',
      '10': 'slashCommandScope'
    },
    {
      '1': 'slash_commands',
      '3': 10,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.SlashCommand',
      '10': 'slashCommands'
    },
    {
      '1': 'settings',
      '3': 11,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.SettingDescriptor',
      '10': 'settings'
    },
    {
      '1': 'context_usage',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ContextUsageSnapshot',
      '10': 'contextUsage'
    },
    {
      '1': 'quota_windows',
      '3': 13,
      '4': 3,
      '5': 11,
      '6': '.conduit.v3.QuotaWindow',
      '10': 'quotaWindows'
    },
  ],
  '9': [
    {'1': 3, '2': 4},
  ],
  '10': ['account_id'],
};

/// Descriptor for `ControlCatalog`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List controlCatalogDescriptor = $convert.base64Decode(
    'Cg5Db250cm9sQ2F0YWxvZxIZCghhZ2VudF9pZBgBIAEoCVIHYWdlbnRJZBIdCgpzZXNzaW9uX2'
    'lkGAIgASgJUglzZXNzaW9uSWQSGgoIcmV2aXNpb24YBCABKAlSCHJldmlzaW9uEiEKDG5vdF9t'
    'b2RpZmllZBgFIAEoCFILbm90TW9kaWZpZWQSOQoLbW9kZWxfc2NvcGUYBiABKA4yGC5jb25kdW'
    'l0LnYzLkNvbnRyb2xTY29wZVIKbW9kZWxTY29wZRIzChZtb2RlbF9yZWFkX29ubHlfcmVhc29u'
    'GAcgASgJUhNtb2RlbFJlYWRPbmx5UmVhc29uEjMKBm1vZGVscxgIIAMoCzIbLmNvbmR1aXQudj'
    'MuTW9kZWxEZXNjcmlwdG9yUgZtb2RlbHMSSAoTc2xhc2hfY29tbWFuZF9zY29wZRgJIAEoDjIY'
    'LmNvbmR1aXQudjMuQ29udHJvbFNjb3BlUhFzbGFzaENvbW1hbmRTY29wZRI/Cg5zbGFzaF9jb2'
    '1tYW5kcxgKIAMoCzIYLmNvbmR1aXQudjMuU2xhc2hDb21tYW5kUg1zbGFzaENvbW1hbmRzEjkK'
    'CHNldHRpbmdzGAsgAygLMh0uY29uZHVpdC52My5TZXR0aW5nRGVzY3JpcHRvclIIc2V0dGluZ3'
    'MSRQoNY29udGV4dF91c2FnZRgMIAEoCzIgLmNvbmR1aXQudjMuQ29udGV4dFVzYWdlU25hcHNo'
    'b3RSDGNvbnRleHRVc2FnZRI8Cg1xdW90YV93aW5kb3dzGA0gAygLMhcuY29uZHVpdC52My5RdW'
    '90YVdpbmRvd1IMcXVvdGFXaW5kb3dzSgQIAxAEUgphY2NvdW50X2lk');

@$core.Deprecated('Use sourceUsageSummaryDescriptor instead')
const SourceUsageSummary$json = {
  '1': 'SourceUsageSummary',
  '2': [
    {'1': 'source_id', '3': 1, '4': 1, '5': 9, '10': 'sourceId'},
    {'1': 'agent_id', '3': 2, '4': 1, '5': 9, '10': 'agentId'},
    {'1': 'label', '3': 3, '4': 1, '5': 9, '10': 'label'},
    {'1': 'total_tokens', '3': 4, '4': 1, '5': 3, '10': 'totalTokens'},
    {'1': 'input_tokens', '3': 5, '4': 1, '5': 3, '10': 'inputTokens'},
    {'1': 'cache_read_tokens', '3': 6, '4': 1, '5': 3, '10': 'cacheReadTokens'},
    {'1': 'output_tokens', '3': 7, '4': 1, '5': 3, '10': 'outputTokens'},
    {'1': 'calls', '3': 8, '4': 1, '5': 3, '10': 'calls'},
  ],
};

/// Descriptor for `SourceUsageSummary`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sourceUsageSummaryDescriptor = $convert.base64Decode(
    'ChJTb3VyY2VVc2FnZVN1bW1hcnkSGwoJc291cmNlX2lkGAEgASgJUghzb3VyY2VJZBIZCghhZ2'
    'VudF9pZBgCIAEoCVIHYWdlbnRJZBIUCgVsYWJlbBgDIAEoCVIFbGFiZWwSIQoMdG90YWxfdG9r'
    'ZW5zGAQgASgDUgt0b3RhbFRva2VucxIhCgxpbnB1dF90b2tlbnMYBSABKANSC2lucHV0VG9rZW'
    '5zEioKEWNhY2hlX3JlYWRfdG9rZW5zGAYgASgDUg9jYWNoZVJlYWRUb2tlbnMSIwoNb3V0cHV0'
    'X3Rva2VucxgHIAEoA1IMb3V0cHV0VG9rZW5zEhQKBWNhbGxzGAggASgDUgVjYWxscw==');
