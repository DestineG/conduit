// This is a generated file - do not edit.
//
// Generated from conduit/v3/app.proto.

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

@$core.Deprecated('Use appEnvelopeDescriptor instead')
const AppEnvelope$json = {
  '1': 'AppEnvelope',
  '2': [
    {
      '1': 'command',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.Command',
      '9': 0,
      '10': 'command'
    },
    {
      '1': 'command_result',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.CommandResult',
      '9': 0,
      '10': 'commandResult'
    },
    {
      '1': 'host_resume',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.HostResume',
      '9': 0,
      '10': 'hostResume'
    },
    {
      '1': 'host_delta',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.HostDelta',
      '9': 0,
      '10': 'hostDelta'
    },
    {
      '1': 'session_snapshot',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionSnapshot',
      '9': 0,
      '10': 'sessionSnapshot'
    },
    {
      '1': 'session_event',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.SessionEvent',
      '9': 0,
      '10': 'sessionEvent'
    },
    {
      '1': 'replay_complete',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.ReplayComplete',
      '9': 0,
      '10': 'replayComplete'
    },
    {
      '1': 'event_ack',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.conduit.v3.EventAck',
      '9': 0,
      '10': 'eventAck'
    },
  ],
  '8': [
    {'1': 'body'},
  ],
};

/// Descriptor for `AppEnvelope`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List appEnvelopeDescriptor = $convert.base64Decode(
    'CgtBcHBFbnZlbG9wZRIvCgdjb21tYW5kGAogASgLMhMuY29uZHVpdC52My5Db21tYW5kSABSB2'
    'NvbW1hbmQSQgoOY29tbWFuZF9yZXN1bHQYCyABKAsyGS5jb25kdWl0LnYzLkNvbW1hbmRSZXN1'
    'bHRIAFINY29tbWFuZFJlc3VsdBI5Cgtob3N0X3Jlc3VtZRgMIAEoCzIWLmNvbmR1aXQudjMuSG'
    '9zdFJlc3VtZUgAUgpob3N0UmVzdW1lEjYKCmhvc3RfZGVsdGEYDSABKAsyFS5jb25kdWl0LnYz'
    'Lkhvc3REZWx0YUgAUglob3N0RGVsdGESSAoQc2Vzc2lvbl9zbmFwc2hvdBgOIAEoCzIbLmNvbm'
    'R1aXQudjMuU2Vzc2lvblNuYXBzaG90SABSD3Nlc3Npb25TbmFwc2hvdBI/Cg1zZXNzaW9uX2V2'
    'ZW50GA8gASgLMhguY29uZHVpdC52My5TZXNzaW9uRXZlbnRIAFIMc2Vzc2lvbkV2ZW50EkUKD3'
    'JlcGxheV9jb21wbGV0ZRgQIAEoCzIaLmNvbmR1aXQudjMuUmVwbGF5Q29tcGxldGVIAFIOcmVw'
    'bGF5Q29tcGxldGUSMwoJZXZlbnRfYWNrGBEgASgLMhQuY29uZHVpdC52My5FdmVudEFja0gAUg'
    'hldmVudEFja0IGCgRib2R5');
