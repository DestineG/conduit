import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import '../../gen/proto/conduit/wire/v1/wire.pb.dart';

/// Persisted metadata for a paired Conduit Gateway host.
class PairedHost {
  const PairedHost({
    required this.hostId,
    required this.displayName,
    required this.hostEd25519Pub,
    required this.endpoints,
    required this.pairedAtMs,
    this.preferredUrl,
    this.relayOverride,
    this.os = '',
    this.arch = '',
    this.gatewayVersion = '',
  });

  final String hostId;
  final String displayName;
  final Uint8List hostEd25519Pub;
  final List<HostEndpoint> endpoints;
  final int pairedAtMs;
  final String? preferredUrl;
  final String? relayOverride;
  String? get relayUrl =>
      relayOverride ??
      endpoints
          .where((e) => e.kind == EndpointKind.ENDPOINT_KIND_RELAY)
          .firstOrNull
          ?.url;
  final String os;
  final String arch;
  final String gatewayVersion;

  PairedHost copyWith({
    String? displayName,
    List<HostEndpoint>? endpoints,
    String? preferredUrl,
    String? relayOverride,
    bool clearRelayOverride = false,
    bool clearPreferredUrl = false,
    String? os,
    String? arch,
    String? gatewayVersion,
  }) {
    return PairedHost(
      hostId: hostId,
      displayName: displayName ?? this.displayName,
      hostEd25519Pub: hostEd25519Pub,
      endpoints: endpoints ?? this.endpoints,
      pairedAtMs: pairedAtMs,
      relayOverride: clearRelayOverride
          ? null
          : relayOverride ?? this.relayOverride,
      preferredUrl: clearPreferredUrl
          ? null
          : (preferredUrl ?? this.preferredUrl),
      os: os ?? this.os,
      arch: arch ?? this.arch,
      gatewayVersion: gatewayVersion ?? this.gatewayVersion,
    );
  }

  /// Returns candidate WebSocket URLs ordered by user override then endpoint priority.
  List<String> candidateUrls() {
    final result = <String>[];
    if (preferredUrl != null && preferredUrl!.trim().isNotEmpty) {
      result.add(normalizeWsUrl(preferredUrl!));
    }
    final sorted = List<HostEndpoint>.from(endpoints)
      ..sort((a, b) => a.priority.compareTo(b.priority));
    for (final ep in sorted) {
      final url = normalizeWsUrl(ep.url);
      if (url.isNotEmpty && !result.contains(url)) {
        result.add(url);
      }
    }
    return result;
  }

  static String normalizeWsUrl(String raw) {
    final trimmed = raw.trim();
    if (trimmed.isEmpty) return '';
    if (trimmed.startsWith('ws://') || trimmed.startsWith('wss://')) {
      return trimmed;
    }
    if (trimmed.startsWith('http://')) {
      return 'ws://${trimmed.substring(7)}';
    }
    if (trimmed.startsWith('https://')) {
      return 'wss://${trimmed.substring(8)}';
    }
    final uri = Uri.parse('ws://$trimmed');
    final address = InternetAddress.tryParse(uri.host);
    final bytes = address?.rawAddress;
    final local =
        uri.host == 'localhost' ||
        address?.isLoopback == true ||
        (bytes != null &&
            bytes.length == 4 &&
            (bytes[0] == 10 ||
                (bytes[0] == 172 && bytes[1] >= 16 && bytes[1] <= 31) ||
                (bytes[0] == 192 && bytes[1] == 168)));
    return uri
        .replace(
          scheme: local ? 'ws' : 'wss',
          path: uri.path.isEmpty ? '/ws' : uri.path,
        )
        .toString();
  }

  Map<String, dynamic> toJson() => {
    'hostId': hostId,
    'displayName': displayName,
    'hostEd25519PubB64': base64Encode(hostEd25519Pub),
    'pairedAtMs': pairedAtMs,
    'preferredUrl': preferredUrl,
    if (relayOverride != null) 'relayOverride': relayOverride,
    'os': os,
    'arch': arch,
    'gatewayVersion': gatewayVersion,
    'endpoints': endpoints
        .map(
          (e) => {
            'kind': e.kind.value,
            'url': e.url,
            'priority': e.priority,
            'mdnsName': e.mdnsName,
          },
        )
        .toList(),
  };

  static PairedHost fromJson(Map<String, dynamic> json) {
    final rawEndpoints = (json['endpoints'] as List<dynamic>? ?? const []);
    final endpoints = rawEndpoints.map((item) {
      final m = item as Map<String, dynamic>;
      return HostEndpoint(
        kind:
            EndpointKind.valueOf(
              m['kind'] as int? ?? EndpointKind.ENDPOINT_KIND_LAN.value,
            ) ??
            EndpointKind.ENDPOINT_KIND_UNSPECIFIED,
        url: m['url'] as String? ?? '',
        priority: m['priority'] as int? ?? 0,
        mdnsName: m['mdnsName'] as String? ?? '',
      );
    }).toList();

    return PairedHost(
      hostId: json['hostId'] as String,
      displayName: json['displayName'] as String? ?? 'Conduit Host',
      hostEd25519Pub: Uint8List.fromList(
        base64Decode(json['hostEd25519PubB64'] as String),
      ),
      endpoints: endpoints,
      pairedAtMs: json['pairedAtMs'] as int? ?? 0,
      relayOverride: json['relayOverride'] as String?,
      preferredUrl: json['preferredUrl'] as String?,
      os: json['os'] as String? ?? '',
      arch: json['arch'] as String? ?? '',
      gatewayVersion: json['gatewayVersion'] as String? ?? '',
    );
  }
}
