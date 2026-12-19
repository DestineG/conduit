import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'transport_limits.dart';

/// Public, secret-free host beacon broadcast by Conduit Gateway on UDP 18421.
class DiscoveredHost {
  const DiscoveredHost({
    required this.version,
    required this.hostId,
    required this.displayName,
    required this.wsPort,
    required this.lanIp,
    required this.ed25519Fingerprint,
    required this.pairingActive,
    required this.seenAt,
  });

  final int version;
  final String hostId;
  final String displayName;
  final int wsPort;
  final String lanIp;
  final String ed25519Fingerprint;
  final bool pairingActive;
  final DateTime seenAt;

  String get wsUrl => 'ws://$lanIp:$wsPort/ws';
  String get pinPairHttpUrl => 'http://$lanIp:$wsPort/api/v1/pair/pin';

  /// Parses a JSON discovery beacon packet. Returns `null` if invalid.
  ///
  /// When [sourceAddress] (the actual UDP datagram source IP) is present, it is
  /// preferred over the JSON `lan_ip` field so DHCP IP changes are reflected
  /// accurately even if a gateway cached an older address.
  static DiscoveredHost? tryParseJson(
    String raw, {
    String? sourceAddress,
    DateTime? now,
  }) {
    final trimmed = raw.trim();
    if (trimmed.isEmpty) return null;
    try {
      final decoded = jsonDecode(trimmed);
      if (decoded is! Map<String, dynamic>) return null;
      if (decoded.containsKey('v') && decoded['v'] != 1) return null;
      final hostId = (decoded['host_id'] as String? ?? '').trim();
      if (hostId.isEmpty) return null;
      final srcIp = (sourceAddress ?? '').trim();
      final jsonIp = (decoded['lan_ip'] as String? ?? '').trim();
      final ip = srcIp.isNotEmpty ? srcIp : jsonIp;
      if (ip.isEmpty) return null;
      final portRaw = decoded['ws_port'];
      final wsPort = portRaw is int
          ? portRaw
          : (portRaw is num ? portRaw.toInt() : kDefaultWsPort);
      if (wsPort <= 0 || wsPort > 65535) return null;
      final versionRaw = decoded['v'];
      final version = versionRaw is int
          ? versionRaw
          : (versionRaw is num ? versionRaw.toInt() : 1);
      final displayName = (decoded['display_name'] as String? ?? '').trim();
      return DiscoveredHost(
        version: version,
        hostId: hostId,
        displayName: displayName.isNotEmpty ? displayName : 'Conduit Host',
        wsPort: wsPort,
        lanIp: ip,
        ed25519Fingerprint: (decoded['ed25519_fingerprint'] as String? ?? '')
            .trim(),
        pairingActive: decoded['pairing_active'] == true,
        seenAt: now ?? DateTime.now(),
      );
    } catch (_) {
      return null;
    }
  }
}

typedef LanDiscoverer = Future<List<DiscoveredHost>> Function({
  Duration timeout,
});

typedef HostProber = Future<DiscoveredHost?> Function(
  String ip, {
  Duration timeout,
  int port,
});

typedef Subnet24Discoverer = Future<DiscoveredHost?> Function({
  required String lastKnownIp,
  required String targetHostId,
  String? expectedFingerprint,
  int port,
});

/// Returns true if [ip] is a private RFC1918 or CGNAT (`100.64.0.0/10`) IPv4 address.
bool isPrivateOrCgnatIpv4(String ip) {
  final parts = ip.trim().split('.');
  if (parts.length != 4) return false;
  final o = parts.map((p) => int.tryParse(p) ?? -1).toList();
  if (o.any((v) => v < 0 || v > 255)) return false;
  if (o[0] == 10) return true;
  if (o[0] == 192 && o[1] == 168) return true;
  if (o[0] == 172 && o[1] >= 16 && o[1] <= 31) return true;
  if (o[0] == 100 && o[1] >= 64 && o[1] <= 127) return true;
  return false;
}

/// UDP 18421 LAN discovery client for locating Conduit Gateways on the local network.
class LanDiscoveryClient {
  const LanDiscoveryClient();

  static const int defaultPort = kDefaultDiscoveryPort;
  static const String probeMagic = 'CONDUIT_DISCOVER_V1';

  /// Broadcasts `CONDUIT_DISCOVER_V1` on UDP [port] and collects beacons until [timeout].
  static Future<List<DiscoveredHost>> discover({
    Duration timeout = const Duration(milliseconds: 1200),
    int port = defaultPort,
  }) async {
    RawDatagramSocket? socket;
    final found = <String, DiscoveredHost>{};
    final probeBytes = utf8.encode(probeMagic);

    try {
      socket = await RawDatagramSocket.bind(
        InternetAddress.anyIPv4,
        0,
        reuseAddress: true,
      );
      socket.broadcastEnabled = true;

      final completer = Completer<void>();
      final sub = socket.listen(
        (event) {
          if (event != RawSocketEvent.read) return;
          final datagram = socket?.receive();
          if (datagram == null) return;
          final payload = utf8.decode(datagram.data, allowMalformed: true);
          final host = DiscoveredHost.tryParseJson(
            payload,
            sourceAddress: datagram.address.address,
          );
          if (host != null) {
            found[host.hostId] = host;
          }
        },
        onError: (_) {},
        onDone: () {
          if (!completer.isCompleted) completer.complete();
        },
      );

      void sendProbe() {
        try {
          socket?.send(probeBytes, InternetAddress('255.255.255.255'), port);
        } catch (_) {
          // Ignore send failures on restricted interfaces.
        }
      }

      sendProbe();
      final secondProbe = Timer(const Duration(milliseconds: 300), sendProbe);
      final timer = Timer(timeout, () {
        if (!completer.isCompleted) completer.complete();
      });

      await completer.future;
      secondProbe.cancel();
      timer.cancel();
      await sub.cancel();
    } catch (_) {
      // Gracefully degrade when UDP broadcast is unavailable (e.g. offline/sandbox).
    } finally {
      socket?.close();
    }

    final list = found.values.toList()
      ..sort((a, b) {
        if (a.pairingActive != b.pairingActive) {
          return a.pairingActive ? -1 : 1;
        }
        return a.displayName.toLowerCase().compareTo(
          b.displayName.toLowerCase(),
        );
      });
    return list;
  }

  /// Sends a single unicast UDP probe to [ip]:[port] (default 150ms timeout) to
  /// fetch the host's display name and Ed25519 fingerprint before PIN pairing.
  static Future<DiscoveredHost?> probeHost(
    String ip, {
    Duration timeout = const Duration(milliseconds: 150),
    int port = defaultPort,
  }) async {
    final targetAddr = InternetAddress.tryParse(ip.trim());
    if (targetAddr == null || targetAddr.type != InternetAddressType.IPv4) {
      return null;
    }

    RawDatagramSocket? socket;
    try {
      socket = await RawDatagramSocket.bind(
        InternetAddress.anyIPv4,
        0,
        reuseAddress: true,
      );
      final completer = Completer<DiscoveredHost?>();
      final sub = socket.listen(
        (event) {
          if (event != RawSocketEvent.read || completer.isCompleted) return;
          final datagram = socket?.receive();
          if (datagram == null) return;
          final payload = utf8.decode(datagram.data, allowMalformed: true);
          final host = DiscoveredHost.tryParseJson(
            payload,
            sourceAddress: datagram.address.address,
          );
          if (host != null && !completer.isCompleted) {
            completer.complete(host);
          }
        },
        onError: (_) {},
        onDone: () {
          if (!completer.isCompleted) completer.complete(null);
        },
      );

      socket.send(utf8.encode(probeMagic), targetAddr, port);
      final timer = Timer(timeout, () {
        if (!completer.isCompleted) completer.complete(null);
      });

      final result = await completer.future;
      timer.cancel();
      await sub.cancel();
      return result;
    } catch (_) {
      return null;
    } finally {
      socket?.close();
    }
  }

  /// Tier 3 DHCP IP-change self-healing: scans the last-known private `/24`
  /// subnet in rate-limited batches (32 IPs / 15ms) with immediate early stop
  /// once [targetHostId] (and optional [expectedFingerprint]) responds.
  static Future<DiscoveredHost?> discoverInSubnet24({
    required String lastKnownIp,
    required String targetHostId,
    String? expectedFingerprint,
    int port = defaultPort,
    int batchSize = 32,
    Duration batchInterval = const Duration(milliseconds: 15),
    Duration settleTimeout = const Duration(milliseconds: 280),
  }) async {
    if (!isPrivateOrCgnatIpv4(lastKnownIp) || targetHostId.trim().isEmpty) {
      return null;
    }
    final parts = lastKnownIp.trim().split('.');
    final prefix = '${parts[0]}.${parts[1]}.${parts[2]}';
    final skipLast = int.tryParse(parts[3]) ?? -1;
    final expectedFp = (expectedFingerprint ?? '').trim().toLowerCase();

    RawDatagramSocket? socket;
    try {
      socket = await RawDatagramSocket.bind(
        InternetAddress.anyIPv4,
        0,
        reuseAddress: true,
      );
      final probeBytes = utf8.encode(probeMagic);
      final completer = Completer<DiscoveredHost?>();

      final sub = socket.listen(
        (event) {
          if (event != RawSocketEvent.read || completer.isCompleted) return;
          final datagram = socket?.receive();
          if (datagram == null) return;
          final payload = utf8.decode(datagram.data, allowMalformed: true);
          final host = DiscoveredHost.tryParseJson(
            payload,
            sourceAddress: datagram.address.address,
          );
          if (host == null || host.hostId != targetHostId) return;
          if (expectedFp.isNotEmpty &&
              host.ed25519Fingerprint.isNotEmpty &&
              host.ed25519Fingerprint.toLowerCase() != expectedFp) {
            return;
          }
          if (!completer.isCompleted) {
            completer.complete(host);
          }
        },
        onError: (_) {},
        onDone: () {
          if (!completer.isCompleted) completer.complete(null);
        },
      );

      var sentInBatch = 0;
      for (var last = 1; last <= 254; last++) {
        if (completer.isCompleted) break;
        if (last == skipLast) continue;
        final addr = InternetAddress.tryParse('$prefix.$last');
        if (addr != null) {
          try {
            socket.send(probeBytes, addr, port);
          } catch (_) {
            // Ignore per-address send errors.
          }
        }
        sentInBatch++;
        if (sentInBatch >= batchSize) {
          sentInBatch = 0;
          await Future.any<void>([
            Future<void>.delayed(batchInterval),
            completer.future.then((_) {}),
          ]);
        }
      }

      if (!completer.isCompleted) {
        final timer = Timer(settleTimeout, () {
          if (!completer.isCompleted) completer.complete(null);
        });
        await completer.future;
        timer.cancel();
      }
      await sub.cancel();
      return await completer.future;
    } catch (_) {
      return null;
    } finally {
      socket?.close();
    }
  }
}
