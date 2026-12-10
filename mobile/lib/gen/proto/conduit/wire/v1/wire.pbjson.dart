// This is a generated file - do not edit.
//
// Generated from conduit/wire/v1/wire.proto.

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
    {'1': 'ERROR_CODE_UPGRADE_REQUIRED', '2': 11},
    {'1': 'ERROR_CODE_QUOTA_EXHAUSTED', '2': 12},
    {'1': 'ERROR_CODE_ACCOUNT_AUTH_REQUIRED', '2': 13},
  ],
};

/// Descriptor for `ErrorCode`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List errorCodeDescriptor = $convert.base64Decode(
    'CglFcnJvckNvZGUSGgoWRVJST1JfQ09ERV9VTlNQRUNJRklFRBAAEh8KG0VSUk9SX0NPREVfSU'
    '5WQUxJRF9BUkdVTUVOVBABEhsKF0VSUk9SX0NPREVfVU5BVVRIT1JJWkVEEAISGAoURVJST1Jf'
    'Q09ERV9GT1JCSURERU4QAxIYChRFUlJPUl9DT0RFX05PVF9GT1VORBAEEhcKE0VSUk9SX0NPRE'
    'VfQ09ORkxJQ1QQBRIlCiFFUlJPUl9DT0RFX1VOU1VQUE9SVEVEX0NBUEFCSUxJVFkQBhIbChdF'
    'UlJPUl9DT0RFX1JBVEVfTElNSVRFRBAHEhcKE0VSUk9SX0NPREVfSU5URVJOQUwQCBIgChxFUl'
    'JPUl9DT0RFX0FHRU5UX1VOQVZBSUxBQkxFEAkSFgoSRVJST1JfQ09ERV9USU1FT1VUEAoSHwob'
    'RVJST1JfQ09ERV9VUEdSQURFX1JFUVVJUkVEEAsSHgoaRVJST1JfQ09ERV9RVU9UQV9FWEhBVV'
    'NURUQQDBIkCiBFUlJPUl9DT0RFX0FDQ09VTlRfQVVUSF9SRVFVSVJFRBAN');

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

@$core.Deprecated('Use protocolErrorDescriptor instead')
const ProtocolError$json = {
  '1': 'ProtocolError',
  '2': [
    {
      '1': 'code',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.conduit.wire.v1.ErrorCode',
      '10': 'code'
    },
    {'1': 'message', '3': 2, '4': 1, '5': 9, '10': 'message'},
    {'1': 'retryable', '3': 3, '4': 1, '5': 8, '10': 'retryable'},
    {'1': 'detail_json', '3': 4, '4': 1, '5': 9, '10': 'detailJson'},
  ],
};

/// Descriptor for `ProtocolError`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List protocolErrorDescriptor = $convert.base64Decode(
    'Cg1Qcm90b2NvbEVycm9yEi4KBGNvZGUYASABKA4yGi5jb25kdWl0LndpcmUudjEuRXJyb3JDb2'
    'RlUgRjb2RlEhgKB21lc3NhZ2UYAiABKAlSB21lc3NhZ2USHAoJcmV0cnlhYmxlGAMgASgIUgly'
    'ZXRyeWFibGUSHwoLZGV0YWlsX2pzb24YBCABKAlSCmRldGFpbEpzb24=');

@$core.Deprecated('Use hostEndpointDescriptor instead')
const HostEndpoint$json = {
  '1': 'HostEndpoint',
  '2': [
    {
      '1': 'kind',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.conduit.wire.v1.EndpointKind',
      '10': 'kind'
    },
    {'1': 'url', '3': 2, '4': 1, '5': 9, '10': 'url'},
    {'1': 'priority', '3': 3, '4': 1, '5': 5, '10': 'priority'},
    {'1': 'mdns_name', '3': 4, '4': 1, '5': 9, '10': 'mdnsName'},
  ],
};

/// Descriptor for `HostEndpoint`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List hostEndpointDescriptor = $convert.base64Decode(
    'CgxIb3N0RW5kcG9pbnQSMQoEa2luZBgBIAEoDjIdLmNvbmR1aXQud2lyZS52MS5FbmRwb2ludE'
    'tpbmRSBGtpbmQSEAoDdXJsGAIgASgJUgN1cmwSGgoIcHJpb3JpdHkYAyABKAVSCHByaW9yaXR5'
    'EhsKCW1kbnNfbmFtZRgEIAEoCVIIbWRuc05hbWU=');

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
      '6': '.conduit.wire.v1.HostEndpoint',
      '10': 'endpoints'
    },
    {'1': 'host_epoch', '3': 9, '4': 1, '5': 9, '10': 'hostEpoch'},
  ],
  '9': [
    {'1': 8, '2': 9},
  ],
};

/// Descriptor for `HostInfo`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List hostInfoDescriptor = $convert.base64Decode(
    'CghIb3N0SW5mbxIXCgdob3N0X2lkGAEgASgJUgZob3N0SWQSIQoMZGlzcGxheV9uYW1lGAIgAS'
    'gJUgtkaXNwbGF5TmFtZRIOCgJvcxgDIAEoCVICb3MSEgoEYXJjaBgEIAEoCVIEYXJjaBInCg9n'
    'YXRld2F5X3ZlcnNpb24YBSABKAlSDmdhdGV3YXlWZXJzaW9uEikKEHByb3RvY29sX3ZlcnNpb2'
    '4YBiABKA1SD3Byb3RvY29sVmVyc2lvbhI7CgllbmRwb2ludHMYByADKAsyHS5jb25kdWl0Lndp'
    'cmUudjEuSG9zdEVuZHBvaW50UgllbmRwb2ludHMSHQoKaG9zdF9lcG9jaBgJIAEoCVIJaG9zdE'
    'Vwb2NoSgQICBAJ');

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
      '6': '.conduit.wire.v1.HostEndpoint',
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
    'c0F0TXMSOwoJZW5kcG9pbnRzGAcgAygLMh0uY29uZHVpdC53aXJlLnYxLkhvc3RFbmRwb2ludF'
    'IJZW5kcG9pbnRz');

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
      '6': '.conduit.wire.v1.ProtocolError',
      '10': 'error'
    },
    {
      '1': 'host_info',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.conduit.wire.v1.HostInfo',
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
    {'1': 'host_epoch', '3': 9, '4': 1, '5': 9, '10': 'hostEpoch'},
    {'1': 'current_host_rev', '3': 10, '4': 1, '5': 4, '10': 'currentHostRev'},
  ],
};

/// Descriptor for `PairResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List pairResponseDescriptor = $convert.base64Decode(
    'CgxQYWlyUmVzcG9uc2USGgoIYWNjZXB0ZWQYASABKAhSCGFjY2VwdGVkEjQKBWVycm9yGAIgAS'
    'gLMh4uY29uZHVpdC53aXJlLnYxLlByb3RvY29sRXJyb3JSBWVycm9yEjYKCWhvc3RfaW5mbxgD'
    'IAEoCzIZLmNvbmR1aXQud2lyZS52MS5Ib3N0SW5mb1IIaG9zdEluZm8SPQobc2VydmVyX3gyNT'
    'UxOV9lcGhlbWVyYWxfcHViGAQgASgMUhhzZXJ2ZXJYMjU1MTlFcGhlbWVyYWxQdWISKQoQc2Vy'
    'dmVyX3NpZ25hdHVyZRgFIAEoDFIPc2VydmVyU2lnbmF0dXJlEiQKDnNlc3Npb25fa2V5X2lkGA'
    'YgASgJUgxzZXNzaW9uS2V5SWQSIgoNc2VydmVyX25vd19tcxgHIAEoA1ILc2VydmVyTm93TXMS'
    'KAoQY3VycmVudF9ob3N0X3NlcRgIIAEoBFIOY3VycmVudEhvc3RTZXESHQoKaG9zdF9lcG9jaB'
    'gJIAEoCVIJaG9zdEVwb2NoEigKEGN1cnJlbnRfaG9zdF9yZXYYCiABKARSDmN1cnJlbnRIb3N0'
    'UmV2');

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
      '6': '.conduit.wire.v1.WireEncoding',
      '10': 'preferredEncoding'
    },
    {
      '1': 'cipher_suite',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.conduit.wire.v1.CipherSuite',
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
    {'1': 'after_host_rev', '3': 10, '4': 1, '5': 4, '10': 'afterHostRev'},
    {'1': 'host_epoch', '3': 11, '4': 1, '5': 9, '10': 'hostEpoch'},
  ],
};

/// Descriptor for `ClientHello`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List clientHelloDescriptor = $convert.base64Decode(
    'CgtDbGllbnRIZWxsbxIpChBwcm90b2NvbF92ZXJzaW9uGAEgASgNUg9wcm90b2NvbFZlcnNpb2'
    '4SGwoJZGV2aWNlX2lkGAIgASgJUghkZXZpY2VJZBIlCg5jbGllbnRfdmVyc2lvbhgDIAEoCVIN'
    'Y2xpZW50VmVyc2lvbhJMChJwcmVmZXJyZWRfZW5jb2RpbmcYBCABKA4yHS5jb25kdWl0Lndpcm'
    'UudjEuV2lyZUVuY29kaW5nUhFwcmVmZXJyZWRFbmNvZGluZxI/CgxjaXBoZXJfc3VpdGUYBSAB'
    'KA4yHC5jb25kdWl0LndpcmUudjEuQ2lwaGVyU3VpdGVSC2NpcGhlclN1aXRlEj0KG2NsaWVudF'
    '94MjU1MTlfZXBoZW1lcmFsX3B1YhgGIAEoDFIYY2xpZW50WDI1NTE5RXBoZW1lcmFsUHViEiEK'
    'DGNsaWVudF9ub25jZRgHIAEoDFILY2xpZW50Tm9uY2USEwoFdHNfbXMYCCABKANSBHRzTXMSKQ'
    'oQY2xpZW50X3NpZ25hdHVyZRgJIAEoDFIPY2xpZW50U2lnbmF0dXJlEiQKDmFmdGVyX2hvc3Rf'
    'cmV2GAogASgEUgxhZnRlckhvc3RSZXYSHQoKaG9zdF9lcG9jaBgLIAEoCVIJaG9zdEVwb2No');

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
      '6': '.conduit.wire.v1.ProtocolError',
      '10': 'error'
    },
    {'1': 'protocol_version', '3': 3, '4': 1, '5': 13, '10': 'protocolVersion'},
    {
      '1': 'selected_encoding',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.conduit.wire.v1.WireEncoding',
      '10': 'selectedEncoding'
    },
    {
      '1': 'selected_cipher_suite',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.conduit.wire.v1.CipherSuite',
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
      '6': '.conduit.wire.v1.HostInfo',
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
    {'1': 'current_host_rev', '3': 12, '4': 1, '5': 4, '10': 'currentHostRev'},
    {'1': 'host_epoch', '3': 13, '4': 1, '5': 9, '10': 'hostEpoch'},
    {
      '1': 'min_client_version',
      '3': 14,
      '4': 1,
      '5': 9,
      '10': 'minClientVersion'
    },
  ],
};

/// Descriptor for `ServerHello`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List serverHelloDescriptor = $convert.base64Decode(
    'CgtTZXJ2ZXJIZWxsbxIaCghhY2NlcHRlZBgBIAEoCFIIYWNjZXB0ZWQSNAoFZXJyb3IYAiABKA'
    'syHi5jb25kdWl0LndpcmUudjEuUHJvdG9jb2xFcnJvclIFZXJyb3ISKQoQcHJvdG9jb2xfdmVy'
    'c2lvbhgDIAEoDVIPcHJvdG9jb2xWZXJzaW9uEkoKEXNlbGVjdGVkX2VuY29kaW5nGAQgASgOMh'
    '0uY29uZHVpdC53aXJlLnYxLldpcmVFbmNvZGluZ1IQc2VsZWN0ZWRFbmNvZGluZxJQChVzZWxl'
    'Y3RlZF9jaXBoZXJfc3VpdGUYBSABKA4yHC5jb25kdWl0LndpcmUudjEuQ2lwaGVyU3VpdGVSE3'
    'NlbGVjdGVkQ2lwaGVyU3VpdGUSPQobc2VydmVyX3gyNTUxOV9lcGhlbWVyYWxfcHViGAYgASgM'
    'UhhzZXJ2ZXJYMjU1MTlFcGhlbWVyYWxQdWISIQoMc2VydmVyX25vbmNlGAcgASgMUgtzZXJ2ZX'
    'JOb25jZRIpChBzZXJ2ZXJfc2lnbmF0dXJlGAggASgMUg9zZXJ2ZXJTaWduYXR1cmUSNgoJaG9z'
    'dF9pbmZvGAkgASgLMhkuY29uZHVpdC53aXJlLnYxLkhvc3RJbmZvUghob3N0SW5mbxIyChVoZW'
    'FydGJlYXRfaW50ZXJ2YWxfbXMYCiABKA1SE2hlYXJ0YmVhdEludGVydmFsTXMSIgoNc2VydmVy'
    'X25vd19tcxgLIAEoA1ILc2VydmVyTm93TXMSKAoQY3VycmVudF9ob3N0X3JldhgMIAEoBFIOY3'
    'VycmVudEhvc3RSZXYSHQoKaG9zdF9lcG9jaBgNIAEoCVIJaG9zdEVwb2NoEiwKEm1pbl9jbGll'
    'bnRfdmVyc2lvbhgOIAEoCVIQbWluQ2xpZW50VmVyc2lvbg==');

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
      '6': '.conduit.wire.v1.PairRequest',
      '9': 0,
      '10': 'pairRequest'
    },
    {
      '1': 'pair_response',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.conduit.wire.v1.PairResponse',
      '9': 0,
      '10': 'pairResponse'
    },
    {
      '1': 'client_hello',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.conduit.wire.v1.ClientHello',
      '9': 0,
      '10': 'clientHello'
    },
    {
      '1': 'server_hello',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.conduit.wire.v1.ServerHello',
      '9': 0,
      '10': 'serverHello'
    },
    {
      '1': 'encrypted_frame',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.conduit.wire.v1.EncryptedFrame',
      '9': 0,
      '10': 'encryptedFrame'
    },
    {
      '1': 'ping',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.conduit.wire.v1.Ping',
      '9': 0,
      '10': 'ping'
    },
    {
      '1': 'pong',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.conduit.wire.v1.Pong',
      '9': 0,
      '10': 'pong'
    },
    {
      '1': 'protocol_error',
      '3': 23,
      '4': 1,
      '5': 11,
      '6': '.conduit.wire.v1.ProtocolError',
      '9': 0,
      '10': 'protocolError'
    },
    {'1': 'app_payload', '3': 30, '4': 1, '5': 12, '9': 0, '10': 'appPayload'},
  ],
  '8': [
    {'1': 'message'},
  ],
  '9': [
    {'1': 17, '2': 18},
    {'1': 18, '2': 19},
    {'1': 19, '2': 20},
    {'1': 20, '2': 21},
    {'1': 21, '2': 22},
    {'1': 22, '2': 23},
    {'1': 24, '2': 25},
  ],
};

/// Descriptor for `WireEnvelope`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List wireEnvelopeDescriptor = $convert.base64Decode(
    'CgxXaXJlRW52ZWxvcGUSDAoBdhgBIAEoDVIBdhIZCgh0cmFjZV9pZBgCIAEoCVIHdHJhY2VJZB'
    'JBCgxwYWlyX3JlcXVlc3QYCiABKAsyHC5jb25kdWl0LndpcmUudjEuUGFpclJlcXVlc3RIAFIL'
    'cGFpclJlcXVlc3QSRAoNcGFpcl9yZXNwb25zZRgLIAEoCzIdLmNvbmR1aXQud2lyZS52MS5QYW'
    'lyUmVzcG9uc2VIAFIMcGFpclJlc3BvbnNlEkEKDGNsaWVudF9oZWxsbxgMIAEoCzIcLmNvbmR1'
    'aXQud2lyZS52MS5DbGllbnRIZWxsb0gAUgtjbGllbnRIZWxsbxJBCgxzZXJ2ZXJfaGVsbG8YDS'
    'ABKAsyHC5jb25kdWl0LndpcmUudjEuU2VydmVySGVsbG9IAFILc2VydmVySGVsbG8SSgoPZW5j'
    'cnlwdGVkX2ZyYW1lGA4gASgLMh8uY29uZHVpdC53aXJlLnYxLkVuY3J5cHRlZEZyYW1lSABSDm'
    'VuY3J5cHRlZEZyYW1lEisKBHBpbmcYDyABKAsyFS5jb25kdWl0LndpcmUudjEuUGluZ0gAUgRw'
    'aW5nEisKBHBvbmcYECABKAsyFS5jb25kdWl0LndpcmUudjEuUG9uZ0gAUgRwb25nEkcKDnByb3'
    'RvY29sX2Vycm9yGBcgASgLMh4uY29uZHVpdC53aXJlLnYxLlByb3RvY29sRXJyb3JIAFINcHJv'
    'dG9jb2xFcnJvchIhCgthcHBfcGF5bG9hZBgeIAEoDEgAUgphcHBQYXlsb2FkQgkKB21lc3NhZ2'
    'VKBAgREBJKBAgSEBNKBAgTEBRKBAgUEBVKBAgVEBZKBAgWEBdKBAgYEBk=');
