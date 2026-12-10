// This is a generated file - do not edit.
//
// Generated from conduit/wire/v1/wire.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// ErrorCode classifies transport, authentication, capability, and RPC failures consistently.
/// Tags 0..10 match conduit.v2 wire values byte-for-byte for seamless upgrade rejection.
class ErrorCode extends $pb.ProtobufEnum {
  static const ErrorCode ERROR_CODE_UNSPECIFIED =
      ErrorCode._(0, _omitEnumNames ? '' : 'ERROR_CODE_UNSPECIFIED');
  static const ErrorCode ERROR_CODE_INVALID_ARGUMENT =
      ErrorCode._(1, _omitEnumNames ? '' : 'ERROR_CODE_INVALID_ARGUMENT');
  static const ErrorCode ERROR_CODE_UNAUTHORIZED =
      ErrorCode._(2, _omitEnumNames ? '' : 'ERROR_CODE_UNAUTHORIZED');
  static const ErrorCode ERROR_CODE_FORBIDDEN =
      ErrorCode._(3, _omitEnumNames ? '' : 'ERROR_CODE_FORBIDDEN');
  static const ErrorCode ERROR_CODE_NOT_FOUND =
      ErrorCode._(4, _omitEnumNames ? '' : 'ERROR_CODE_NOT_FOUND');
  static const ErrorCode ERROR_CODE_CONFLICT =
      ErrorCode._(5, _omitEnumNames ? '' : 'ERROR_CODE_CONFLICT');
  static const ErrorCode ERROR_CODE_UNSUPPORTED_CAPABILITY =
      ErrorCode._(6, _omitEnumNames ? '' : 'ERROR_CODE_UNSUPPORTED_CAPABILITY');
  static const ErrorCode ERROR_CODE_RATE_LIMITED =
      ErrorCode._(7, _omitEnumNames ? '' : 'ERROR_CODE_RATE_LIMITED');
  static const ErrorCode ERROR_CODE_INTERNAL =
      ErrorCode._(8, _omitEnumNames ? '' : 'ERROR_CODE_INTERNAL');
  static const ErrorCode ERROR_CODE_AGENT_UNAVAILABLE =
      ErrorCode._(9, _omitEnumNames ? '' : 'ERROR_CODE_AGENT_UNAVAILABLE');
  static const ErrorCode ERROR_CODE_TIMEOUT =
      ErrorCode._(10, _omitEnumNames ? '' : 'ERROR_CODE_TIMEOUT');
  static const ErrorCode ERROR_CODE_UPGRADE_REQUIRED =
      ErrorCode._(11, _omitEnumNames ? '' : 'ERROR_CODE_UPGRADE_REQUIRED');
  static const ErrorCode ERROR_CODE_QUOTA_EXHAUSTED =
      ErrorCode._(12, _omitEnumNames ? '' : 'ERROR_CODE_QUOTA_EXHAUSTED');
  static const ErrorCode ERROR_CODE_ACCOUNT_AUTH_REQUIRED =
      ErrorCode._(13, _omitEnumNames ? '' : 'ERROR_CODE_ACCOUNT_AUTH_REQUIRED');

  static const $core.List<ErrorCode> values = <ErrorCode>[
    ERROR_CODE_UNSPECIFIED,
    ERROR_CODE_INVALID_ARGUMENT,
    ERROR_CODE_UNAUTHORIZED,
    ERROR_CODE_FORBIDDEN,
    ERROR_CODE_NOT_FOUND,
    ERROR_CODE_CONFLICT,
    ERROR_CODE_UNSUPPORTED_CAPABILITY,
    ERROR_CODE_RATE_LIMITED,
    ERROR_CODE_INTERNAL,
    ERROR_CODE_AGENT_UNAVAILABLE,
    ERROR_CODE_TIMEOUT,
    ERROR_CODE_UPGRADE_REQUIRED,
    ERROR_CODE_QUOTA_EXHAUSTED,
    ERROR_CODE_ACCOUNT_AUTH_REQUIRED,
  ];

  static final $core.List<ErrorCode?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 13);
  static ErrorCode? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ErrorCode._(super.value, super.name);
}

/// WireEncoding selects the serialization format for post-handshake WireEnvelope payloads.
class WireEncoding extends $pb.ProtobufEnum {
  static const WireEncoding WIRE_ENCODING_UNSPECIFIED =
      WireEncoding._(0, _omitEnumNames ? '' : 'WIRE_ENCODING_UNSPECIFIED');
  static const WireEncoding WIRE_ENCODING_PROTO_BINARY =
      WireEncoding._(1, _omitEnumNames ? '' : 'WIRE_ENCODING_PROTO_BINARY');

  static const $core.List<WireEncoding> values = <WireEncoding>[
    WIRE_ENCODING_UNSPECIFIED,
    WIRE_ENCODING_PROTO_BINARY,
  ];

  static final $core.List<WireEncoding?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 1);
  static WireEncoding? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const WireEncoding._(super.value, super.name);
}

/// CipherSuite selects the transport-independent application-layer AEAD cipher.
class CipherSuite extends $pb.ProtobufEnum {
  static const CipherSuite CIPHER_SUITE_UNSPECIFIED =
      CipherSuite._(0, _omitEnumNames ? '' : 'CIPHER_SUITE_UNSPECIFIED');
  static const CipherSuite CIPHER_SUITE_X25519_CHACHA20_POLY1305 =
      CipherSuite._(
          1, _omitEnumNames ? '' : 'CIPHER_SUITE_X25519_CHACHA20_POLY1305');

  /// CIPHER_SUITE_NONE_LOOPBACK_DEV is permitted ONLY on 127.0.0.1 loopback for local debugging.
  static const CipherSuite CIPHER_SUITE_NONE_LOOPBACK_DEV =
      CipherSuite._(2, _omitEnumNames ? '' : 'CIPHER_SUITE_NONE_LOOPBACK_DEV');

  static const $core.List<CipherSuite> values = <CipherSuite>[
    CIPHER_SUITE_UNSPECIFIED,
    CIPHER_SUITE_X25519_CHACHA20_POLY1305,
    CIPHER_SUITE_NONE_LOOPBACK_DEV,
  ];

  static final $core.List<CipherSuite?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static CipherSuite? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const CipherSuite._(super.value, super.name);
}

/// EndpointKind identifies the network transport class for reaching a paired gateway host.
class EndpointKind extends $pb.ProtobufEnum {
  static const EndpointKind ENDPOINT_KIND_UNSPECIFIED =
      EndpointKind._(0, _omitEnumNames ? '' : 'ENDPOINT_KIND_UNSPECIFIED');
  static const EndpointKind ENDPOINT_KIND_LOOPBACK =
      EndpointKind._(1, _omitEnumNames ? '' : 'ENDPOINT_KIND_LOOPBACK');
  static const EndpointKind ENDPOINT_KIND_LAN =
      EndpointKind._(2, _omitEnumNames ? '' : 'ENDPOINT_KIND_LAN');
  static const EndpointKind ENDPOINT_KIND_TAILSCALE =
      EndpointKind._(3, _omitEnumNames ? '' : 'ENDPOINT_KIND_TAILSCALE');
  static const EndpointKind ENDPOINT_KIND_RELAY =
      EndpointKind._(4, _omitEnumNames ? '' : 'ENDPOINT_KIND_RELAY');

  static const $core.List<EndpointKind> values = <EndpointKind>[
    ENDPOINT_KIND_UNSPECIFIED,
    ENDPOINT_KIND_LOOPBACK,
    ENDPOINT_KIND_LAN,
    ENDPOINT_KIND_TAILSCALE,
    ENDPOINT_KIND_RELAY,
  ];

  static final $core.List<EndpointKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static EndpointKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const EndpointKind._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
