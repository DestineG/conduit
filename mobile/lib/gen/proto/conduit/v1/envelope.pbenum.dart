// This is a generated file - do not edit.
//
// Generated from conduit/v1/envelope.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// WireEncoding selects the serialization format for post-handshake WireEnvelope payloads.
class WireEncoding extends $pb.ProtobufEnum {
  static const WireEncoding WIRE_ENCODING_UNSPECIFIED =
      WireEncoding._(0, _omitEnumNames ? '' : 'WIRE_ENCODING_UNSPECIFIED');
  static const WireEncoding WIRE_ENCODING_PROTO_BINARY =
      WireEncoding._(1, _omitEnumNames ? '' : 'WIRE_ENCODING_PROTO_BINARY');
  static const WireEncoding WIRE_ENCODING_PROTO_JSON =
      WireEncoding._(2, _omitEnumNames ? '' : 'WIRE_ENCODING_PROTO_JSON');

  static const $core.List<WireEncoding> values = <WireEncoding>[
    WIRE_ENCODING_UNSPECIFIED,
    WIRE_ENCODING_PROTO_BINARY,
    WIRE_ENCODING_PROTO_JSON,
  ];

  static final $core.List<WireEncoding?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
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

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
