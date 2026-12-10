// This is a generated file - do not edit.
//
// Generated from conduit/v2/envelope.proto.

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

@$core.Deprecated('Use wireEncodingDescriptor instead')
const WireEncoding$json = {
  '1': 'WireEncoding',
  '2': [
    {'1': 'WIRE_ENCODING_UNSPECIFIED', '2': 0},
    {'1': 'WIRE_ENCODING_PROTO_BINARY', '2': 1},
  ],
};

/// Descriptor for `WireEncoding`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List wireEncodingDescriptor = $convert.base64Decode(
    'CgxXaXJlRW5jb2RpbmcSHQoZV0lSRV9FTkNPRElOR19VTlNQRUNJRklFRBAAEh4KGldJUkVfRU'
    '5DT0RJTkdfUFJPVE9fQklOQVJZEAE=');

@$core.Deprecated('Use cipherSuiteDescriptor instead')
const CipherSuite$json = {
  '1': 'CipherSuite',
  '2': [
    {'1': 'CIPHER_SUITE_UNSPECIFIED', '2': 0},
    {'1': 'CIPHER_SUITE_X25519_CHACHA20_POLY1305', '2': 1},
    {'1': 'CIPHER_SUITE_NONE_LOOPBACK_DEV', '2': 2},
  ],
};

/// Descriptor for `CipherSuite`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List cipherSuiteDescriptor = $convert.base64Decode(
    'CgtDaXBoZXJTdWl0ZRIcChhDSVBIRVJfU1VJVEVfVU5TUEVDSUZJRUQQABIpCiVDSVBIRVJfU1'
    'VJVEVfWDI1NTE5X0NIQUNIQTIwX1BPTFkxMzA1EAESIgoeQ0lQSEVSX1NVSVRFX05PTkVfTE9P'
    'UEJBQ0tfREVWEAI=');

@$core.Deprecated('Use pairingTicketDescriptor instead')
const PairingTicket$json = {
  '1': 'PairingTicket',
  '2': [
    {'1': 'version', '3': 1, '4': 1, '5': 13, '10': 'version'},
    {'1': 'host_id', '3': 2, '4': 1, '5': 9, '10': 'hostId'},
    {'1': 'host_display_name', '3': 3, '4': 1, '5': 9, '10': 'hostDisplayName'},
    {'1': 'host_ed25519_pub', '3': 4, '4': 1, '5': 12, '10': 'hostEd25519Pub'},
    {'1': 'pairing_secret', '3': 5, '4': 1, '5': 12, '10': 'pairingSecret'},
    {'1': 'expires_at_ms', '3': 6, '4': 1, '5': 3, '10': 'expiresAtMs'},
    {
      '1': 'endpoints',
      '3': 7,
      '4': 3,
      '5': 11,
      '6': '.conduit.v2.HostEndpoint',
      '10': 'endpoints'
    },
  ],
};

/// Descriptor for `PairingTicket`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List pairingTicketDescriptor = $convert.base64Decode(
    'Cg1QYWlyaW5nVGlja2V0EhgKB3ZlcnNpb24YASABKA1SB3ZlcnNpb24SFwoHaG9zdF9pZBgCIA'
    'EoCVIGaG9zdElkEioKEWhvc3RfZGlzcGxheV9uYW1lGAMgASgJUg9ob3N0RGlzcGxheU5hbWUS'
    'KAoQaG9zdF9lZDI1NTE5X3B1YhgEIAEoDFIOaG9zdEVkMjU1MTlQdWISJQoOcGFpcmluZ19zZW'
    'NyZXQYBSABKAxSDXBhaXJpbmdTZWNyZXQSIgoNZXhwaXJlc19hdF9tcxgGIAEoA1ILZXhwaXJl'
    'c0F0TXMSNgoJZW5kcG9pbnRzGAcgAygLMhguY29uZHVpdC52Mi5Ib3N0RW5kcG9pbnRSCWVuZH'
    'BvaW50cw==');

@$core.Deprecated('Use pairRequestDescriptor instead')
const PairRequest$json = {
  '1': 'PairRequest',
  '2': [
    {'1': 'device_id', '3': 1, '4': 1, '5': 9, '10': 'deviceId'},
    {'1': 'device_name', '3': 2, '4': 1, '5': 9, '10': 'deviceName'},
    {'1': 'platform', '3': 3, '4': 1, '5': 9, '10': 'platform'},
    {
      '1': 'device_ed25519_pub',
      '3': 4,
      '4': 1,
      '5': 12,
      '10': 'deviceEd25519Pub'
    },
    {
      '1': 'client_x25519_ephemeral_pub',
      '3': 5,
      '4': 1,
      '5': 12,
      '10': 'clientX25519EphemeralPub'
    },
    {
      '1': 'pairing_proof_hmac',
      '3': 6,
      '4': 1,
      '5': 12,
      '10': 'pairingProofHmac'
    },
    {'1': 'client_signature', '3': 7, '4': 1, '5': 12, '10': 'clientSignature'},
  ],
};

/// Descriptor for `PairRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List pairRequestDescriptor = $convert.base64Decode(
    'CgtQYWlyUmVxdWVzdBIbCglkZXZpY2VfaWQYASABKAlSCGRldmljZUlkEh8KC2RldmljZV9uYW'
    '1lGAIgASgJUgpkZXZpY2VOYW1lEhoKCHBsYXRmb3JtGAMgASgJUghwbGF0Zm9ybRIsChJkZXZp'
    'Y2VfZWQyNTUxOV9wdWIYBCABKAxSEGRldmljZUVkMjU1MTlQdWISPQobY2xpZW50X3gyNTUxOV'
    '9lcGhlbWVyYWxfcHViGAUgASgMUhhjbGllbnRYMjU1MTlFcGhlbWVyYWxQdWISLAoScGFpcmlu'
    'Z19wcm9vZl9obWFjGAYgASgMUhBwYWlyaW5nUHJvb2ZIbWFjEikKEGNsaWVudF9zaWduYXR1cm'
    'UYByABKAxSD2NsaWVudFNpZ25hdHVyZQ==');

@$core.Deprecated('Use pairResponseDescriptor instead')
const PairResponse$json = {
  '1': 'PairResponse',
  '2': [
    {'1': 'accepted', '3': 1, '4': 1, '5': 8, '10': 'accepted'},
    {
      '1': 'error',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ProtocolError',
      '10': 'error'
    },
    {
      '1': 'host_info',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.HostInfo',
      '10': 'hostInfo'
    },
    {
      '1': 'server_x25519_ephemeral_pub',
      '3': 4,
      '4': 1,
      '5': 12,
      '10': 'serverX25519EphemeralPub'
    },
    {'1': 'server_signature', '3': 5, '4': 1, '5': 12, '10': 'serverSignature'},
    {'1': 'session_key_id', '3': 6, '4': 1, '5': 9, '10': 'sessionKeyId'},
    {'1': 'server_now_ms', '3': 7, '4': 1, '5': 3, '10': 'serverNowMs'},
    {'1': 'current_host_seq', '3': 8, '4': 1, '5': 4, '10': 'currentHostSeq'},
  ],
};

/// Descriptor for `PairResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List pairResponseDescriptor = $convert.base64Decode(
    'CgxQYWlyUmVzcG9uc2USGgoIYWNjZXB0ZWQYASABKAhSCGFjY2VwdGVkEi8KBWVycm9yGAIgAS'
    'gLMhkuY29uZHVpdC52Mi5Qcm90b2NvbEVycm9yUgVlcnJvchIxCglob3N0X2luZm8YAyABKAsy'
    'FC5jb25kdWl0LnYyLkhvc3RJbmZvUghob3N0SW5mbxI9ChtzZXJ2ZXJfeDI1NTE5X2VwaGVtZX'
    'JhbF9wdWIYBCABKAxSGHNlcnZlclgyNTUxOUVwaGVtZXJhbFB1YhIpChBzZXJ2ZXJfc2lnbmF0'
    'dXJlGAUgASgMUg9zZXJ2ZXJTaWduYXR1cmUSJAoOc2Vzc2lvbl9rZXlfaWQYBiABKAlSDHNlc3'
    'Npb25LZXlJZBIiCg1zZXJ2ZXJfbm93X21zGAcgASgDUgtzZXJ2ZXJOb3dNcxIoChBjdXJyZW50'
    'X2hvc3Rfc2VxGAggASgEUg5jdXJyZW50SG9zdFNlcQ==');

@$core.Deprecated('Use clientHelloDescriptor instead')
const ClientHello$json = {
  '1': 'ClientHello',
  '2': [
    {'1': 'protocol_version', '3': 1, '4': 1, '5': 13, '10': 'protocolVersion'},
    {'1': 'device_id', '3': 2, '4': 1, '5': 9, '10': 'deviceId'},
    {'1': 'client_version', '3': 3, '4': 1, '5': 9, '10': 'clientVersion'},
    {
      '1': 'preferred_encoding',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.conduit.v2.WireEncoding',
      '10': 'preferredEncoding'
    },
    {
      '1': 'cipher_suite',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.conduit.v2.CipherSuite',
      '10': 'cipherSuite'
    },
    {
      '1': 'client_x25519_ephemeral_pub',
      '3': 6,
      '4': 1,
      '5': 12,
      '10': 'clientX25519EphemeralPub'
    },
    {'1': 'client_nonce', '3': 7, '4': 1, '5': 12, '10': 'clientNonce'},
    {'1': 'ts_ms', '3': 8, '4': 1, '5': 3, '10': 'tsMs'},
    {'1': 'client_signature', '3': 9, '4': 1, '5': 12, '10': 'clientSignature'},
    {'1': 'after_host_seq', '3': 10, '4': 1, '5': 4, '10': 'afterHostSeq'},
  ],
};

/// Descriptor for `ClientHello`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List clientHelloDescriptor = $convert.base64Decode(
    'CgtDbGllbnRIZWxsbxIpChBwcm90b2NvbF92ZXJzaW9uGAEgASgNUg9wcm90b2NvbFZlcnNpb2'
    '4SGwoJZGV2aWNlX2lkGAIgASgJUghkZXZpY2VJZBIlCg5jbGllbnRfdmVyc2lvbhgDIAEoCVIN'
    'Y2xpZW50VmVyc2lvbhJHChJwcmVmZXJyZWRfZW5jb2RpbmcYBCABKA4yGC5jb25kdWl0LnYyLl'
    'dpcmVFbmNvZGluZ1IRcHJlZmVycmVkRW5jb2RpbmcSOgoMY2lwaGVyX3N1aXRlGAUgASgOMhcu'
    'Y29uZHVpdC52Mi5DaXBoZXJTdWl0ZVILY2lwaGVyU3VpdGUSPQobY2xpZW50X3gyNTUxOV9lcG'
    'hlbWVyYWxfcHViGAYgASgMUhhjbGllbnRYMjU1MTlFcGhlbWVyYWxQdWISIQoMY2xpZW50X25v'
    'bmNlGAcgASgMUgtjbGllbnROb25jZRITCgV0c19tcxgIIAEoA1IEdHNNcxIpChBjbGllbnRfc2'
    'lnbmF0dXJlGAkgASgMUg9jbGllbnRTaWduYXR1cmUSJAoOYWZ0ZXJfaG9zdF9zZXEYCiABKARS'
    'DGFmdGVySG9zdFNlcQ==');

@$core.Deprecated('Use serverHelloDescriptor instead')
const ServerHello$json = {
  '1': 'ServerHello',
  '2': [
    {'1': 'accepted', '3': 1, '4': 1, '5': 8, '10': 'accepted'},
    {
      '1': 'error',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ProtocolError',
      '10': 'error'
    },
    {'1': 'protocol_version', '3': 3, '4': 1, '5': 13, '10': 'protocolVersion'},
    {
      '1': 'selected_encoding',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.conduit.v2.WireEncoding',
      '10': 'selectedEncoding'
    },
    {
      '1': 'selected_cipher_suite',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.conduit.v2.CipherSuite',
      '10': 'selectedCipherSuite'
    },
    {
      '1': 'server_x25519_ephemeral_pub',
      '3': 6,
      '4': 1,
      '5': 12,
      '10': 'serverX25519EphemeralPub'
    },
    {'1': 'server_nonce', '3': 7, '4': 1, '5': 12, '10': 'serverNonce'},
    {'1': 'server_signature', '3': 8, '4': 1, '5': 12, '10': 'serverSignature'},
    {
      '1': 'host_info',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.HostInfo',
      '10': 'hostInfo'
    },
    {
      '1': 'heartbeat_interval_ms',
      '3': 10,
      '4': 1,
      '5': 13,
      '10': 'heartbeatIntervalMs'
    },
    {'1': 'server_now_ms', '3': 11, '4': 1, '5': 3, '10': 'serverNowMs'},
    {'1': 'current_host_seq', '3': 12, '4': 1, '5': 4, '10': 'currentHostSeq'},
  ],
};

/// Descriptor for `ServerHello`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List serverHelloDescriptor = $convert.base64Decode(
    'CgtTZXJ2ZXJIZWxsbxIaCghhY2NlcHRlZBgBIAEoCFIIYWNjZXB0ZWQSLwoFZXJyb3IYAiABKA'
    'syGS5jb25kdWl0LnYyLlByb3RvY29sRXJyb3JSBWVycm9yEikKEHByb3RvY29sX3ZlcnNpb24Y'
    'AyABKA1SD3Byb3RvY29sVmVyc2lvbhJFChFzZWxlY3RlZF9lbmNvZGluZxgEIAEoDjIYLmNvbm'
    'R1aXQudjIuV2lyZUVuY29kaW5nUhBzZWxlY3RlZEVuY29kaW5nEksKFXNlbGVjdGVkX2NpcGhl'
    'cl9zdWl0ZRgFIAEoDjIXLmNvbmR1aXQudjIuQ2lwaGVyU3VpdGVSE3NlbGVjdGVkQ2lwaGVyU3'
    'VpdGUSPQobc2VydmVyX3gyNTUxOV9lcGhlbWVyYWxfcHViGAYgASgMUhhzZXJ2ZXJYMjU1MTlF'
    'cGhlbWVyYWxQdWISIQoMc2VydmVyX25vbmNlGAcgASgMUgtzZXJ2ZXJOb25jZRIpChBzZXJ2ZX'
    'Jfc2lnbmF0dXJlGAggASgMUg9zZXJ2ZXJTaWduYXR1cmUSMQoJaG9zdF9pbmZvGAkgASgLMhQu'
    'Y29uZHVpdC52Mi5Ib3N0SW5mb1IIaG9zdEluZm8SMgoVaGVhcnRiZWF0X2ludGVydmFsX21zGA'
    'ogASgNUhNoZWFydGJlYXRJbnRlcnZhbE1zEiIKDXNlcnZlcl9ub3dfbXMYCyABKANSC3NlcnZl'
    'ck5vd01zEigKEGN1cnJlbnRfaG9zdF9zZXEYDCABKARSDmN1cnJlbnRIb3N0U2Vx');

@$core.Deprecated('Use encryptedFrameDescriptor instead')
const EncryptedFrame$json = {
  '1': 'EncryptedFrame',
  '2': [
    {'1': 'key_epoch', '3': 1, '4': 1, '5': 13, '10': 'keyEpoch'},
    {'1': 'counter', '3': 2, '4': 1, '5': 4, '10': 'counter'},
    {'1': 'ciphertext', '3': 3, '4': 1, '5': 12, '10': 'ciphertext'},
  ],
};

/// Descriptor for `EncryptedFrame`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List encryptedFrameDescriptor = $convert.base64Decode(
    'Cg5FbmNyeXB0ZWRGcmFtZRIbCglrZXlfZXBvY2gYASABKA1SCGtleUVwb2NoEhgKB2NvdW50ZX'
    'IYAiABKARSB2NvdW50ZXISHgoKY2lwaGVydGV4dBgDIAEoDFIKY2lwaGVydGV4dA==');

@$core.Deprecated('Use pingDescriptor instead')
const Ping$json = {
  '1': 'Ping',
  '2': [
    {'1': 'nonce', '3': 1, '4': 1, '5': 4, '10': 'nonce'},
    {'1': 'ts_ms', '3': 2, '4': 1, '5': 3, '10': 'tsMs'},
  ],
};

/// Descriptor for `Ping`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List pingDescriptor = $convert.base64Decode(
    'CgRQaW5nEhQKBW5vbmNlGAEgASgEUgVub25jZRITCgV0c19tcxgCIAEoA1IEdHNNcw==');

@$core.Deprecated('Use pongDescriptor instead')
const Pong$json = {
  '1': 'Pong',
  '2': [
    {'1': 'nonce', '3': 1, '4': 1, '5': 4, '10': 'nonce'},
    {'1': 'ts_ms', '3': 2, '4': 1, '5': 3, '10': 'tsMs'},
    {'1': 'server_now_ms', '3': 3, '4': 1, '5': 3, '10': 'serverNowMs'},
  ],
};

/// Descriptor for `Pong`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List pongDescriptor = $convert.base64Decode(
    'CgRQb25nEhQKBW5vbmNlGAEgASgEUgVub25jZRITCgV0c19tcxgCIAEoA1IEdHNNcxIiCg1zZX'
    'J2ZXJfbm93X21zGAMgASgDUgtzZXJ2ZXJOb3dNcw==');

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
    {'1': 'host_acked_seq', '3': 3, '4': 1, '5': 4, '10': 'hostAckedSeq'},
  ],
};

/// Descriptor for `EventAck`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List eventAckDescriptor = $convert.base64Decode(
    'CghFdmVudEFjaxIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQSGwoJYWNrZWRfc2VxGA'
    'IgASgEUghhY2tlZFNlcRIkCg5ob3N0X2Fja2VkX3NlcRgDIAEoBFIMaG9zdEFja2VkU2Vx');

@$core.Deprecated('Use wireEnvelopeDescriptor instead')
const WireEnvelope$json = {
  '1': 'WireEnvelope',
  '2': [
    {'1': 'v', '3': 1, '4': 1, '5': 13, '10': 'v'},
    {'1': 'trace_id', '3': 2, '4': 1, '5': 9, '10': 'traceId'},
    {
      '1': 'pair_request',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.PairRequest',
      '9': 0,
      '10': 'pairRequest'
    },
    {
      '1': 'pair_response',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.PairResponse',
      '9': 0,
      '10': 'pairResponse'
    },
    {
      '1': 'client_hello',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ClientHello',
      '9': 0,
      '10': 'clientHello'
    },
    {
      '1': 'server_hello',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ServerHello',
      '9': 0,
      '10': 'serverHello'
    },
    {
      '1': 'encrypted_frame',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.EncryptedFrame',
      '9': 0,
      '10': 'encryptedFrame'
    },
    {
      '1': 'ping',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.Ping',
      '9': 0,
      '10': 'ping'
    },
    {
      '1': 'pong',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.Pong',
      '9': 0,
      '10': 'pong'
    },
    {
      '1': 'command',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.Command',
      '9': 0,
      '10': 'command'
    },
    {
      '1': 'command_result',
      '3': 18,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.CommandResult',
      '9': 0,
      '10': 'commandResult'
    },
    {
      '1': 'session_event',
      '3': 19,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.SessionEvent',
      '9': 0,
      '10': 'sessionEvent'
    },
    {
      '1': 'session_snapshot',
      '3': 20,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.SessionSnapshot',
      '9': 0,
      '10': 'sessionSnapshot'
    },
    {
      '1': 'replay_complete',
      '3': 21,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ReplayComplete',
      '9': 0,
      '10': 'replayComplete'
    },
    {
      '1': 'event_ack',
      '3': 22,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.EventAck',
      '9': 0,
      '10': 'eventAck'
    },
    {
      '1': 'protocol_error',
      '3': 23,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.ProtocolError',
      '9': 0,
      '10': 'protocolError'
    },
    {
      '1': 'host_event',
      '3': 24,
      '4': 1,
      '5': 11,
      '6': '.conduit.v2.HostEvent',
      '9': 0,
      '10': 'hostEvent'
    },
  ],
  '8': [
    {'1': 'message'},
  ],
};

/// Descriptor for `WireEnvelope`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List wireEnvelopeDescriptor = $convert.base64Decode(
    'CgxXaXJlRW52ZWxvcGUSDAoBdhgBIAEoDVIBdhIZCgh0cmFjZV9pZBgCIAEoCVIHdHJhY2VJZB'
    'I8CgxwYWlyX3JlcXVlc3QYCiABKAsyFy5jb25kdWl0LnYyLlBhaXJSZXF1ZXN0SABSC3BhaXJS'
    'ZXF1ZXN0Ej8KDXBhaXJfcmVzcG9uc2UYCyABKAsyGC5jb25kdWl0LnYyLlBhaXJSZXNwb25zZU'
    'gAUgxwYWlyUmVzcG9uc2USPAoMY2xpZW50X2hlbGxvGAwgASgLMhcuY29uZHVpdC52Mi5DbGll'
    'bnRIZWxsb0gAUgtjbGllbnRIZWxsbxI8CgxzZXJ2ZXJfaGVsbG8YDSABKAsyFy5jb25kdWl0Ln'
    'YyLlNlcnZlckhlbGxvSABSC3NlcnZlckhlbGxvEkUKD2VuY3J5cHRlZF9mcmFtZRgOIAEoCzIa'
    'LmNvbmR1aXQudjIuRW5jcnlwdGVkRnJhbWVIAFIOZW5jcnlwdGVkRnJhbWUSJgoEcGluZxgPIA'
    'EoCzIQLmNvbmR1aXQudjIuUGluZ0gAUgRwaW5nEiYKBHBvbmcYECABKAsyEC5jb25kdWl0LnYy'
    'LlBvbmdIAFIEcG9uZxIvCgdjb21tYW5kGBEgASgLMhMuY29uZHVpdC52Mi5Db21tYW5kSABSB2'
    'NvbW1hbmQSQgoOY29tbWFuZF9yZXN1bHQYEiABKAsyGS5jb25kdWl0LnYyLkNvbW1hbmRSZXN1'
    'bHRIAFINY29tbWFuZFJlc3VsdBI/Cg1zZXNzaW9uX2V2ZW50GBMgASgLMhguY29uZHVpdC52Mi'
    '5TZXNzaW9uRXZlbnRIAFIMc2Vzc2lvbkV2ZW50EkgKEHNlc3Npb25fc25hcHNob3QYFCABKAsy'
    'Gy5jb25kdWl0LnYyLlNlc3Npb25TbmFwc2hvdEgAUg9zZXNzaW9uU25hcHNob3QSRQoPcmVwbG'
    'F5X2NvbXBsZXRlGBUgASgLMhouY29uZHVpdC52Mi5SZXBsYXlDb21wbGV0ZUgAUg5yZXBsYXlD'
    'b21wbGV0ZRIzCglldmVudF9hY2sYFiABKAsyFC5jb25kdWl0LnYyLkV2ZW50QWNrSABSCGV2ZW'
    '50QWNrEkIKDnByb3RvY29sX2Vycm9yGBcgASgLMhkuY29uZHVpdC52Mi5Qcm90b2NvbEVycm9y'
    'SABSDXByb3RvY29sRXJyb3ISNgoKaG9zdF9ldmVudBgYIAEoCzIVLmNvbmR1aXQudjIuSG9zdE'
    'V2ZW50SABSCWhvc3RFdmVudEIJCgdtZXNzYWdl');
