import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:cryptography/cryptography.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../../gen/proto/conduit/wire/v1/wire.pb.dart';
import '../crypto/conduit_crypto.dart';

/// Persistent Ed25519 identity of this mobile device.
class DeviceIdentity {
  const DeviceIdentity({
    required this.deviceId,
    required this.deviceName,
    required this.platform,
    required this.seed,
    required this.publicKeyBytes,
    required this.keyPair,
  });

  final String deviceId;
  final String deviceName;
  final String platform;
  final Uint8List seed;
  final Uint8List publicKeyBytes;
  final SimpleKeyPair keyPair;
}

/// Persisted metadata for a paired Conduit Gateway host.
class PairedHost {
  const PairedHost({
    required this.hostId,
    required this.displayName,
    required this.hostEd25519Pub,
    required this.endpoints,
    required this.pairedAtMs,
    this.preferredUrl,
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
  final String os;
  final String arch;
  final String gatewayVersion;

  PairedHost copyWith({
    String? displayName,
    List<HostEndpoint>? endpoints,
    String? preferredUrl,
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
      preferredUrl:
          clearPreferredUrl ? null : (preferredUrl ?? this.preferredUrl),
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
    // Convenience: "127.0.0.1:18420" -> "ws://127.0.0.1:18420/ws"
    if (trimmed.contains('/')) {
      return 'ws://$trimmed';
    }
    return 'ws://$trimmed/ws';
  }

  Map<String, dynamic> toJson() => {
        'hostId': hostId,
        'displayName': displayName,
        'hostEd25519PubB64': base64Encode(hostEd25519Pub),
        'pairedAtMs': pairedAtMs,
        'preferredUrl': preferredUrl,
        'os': os,
        'arch': arch,
        'gatewayVersion': gatewayVersion,
        'endpoints': endpoints
            .map((e) => {
                  'kind': e.kind.value,
                  'url': e.url,
                  'priority': e.priority,
                  'mdnsName': e.mdnsName,
                })
            .toList(),
      };

  static PairedHost fromJson(Map<String, dynamic> json) {
    final rawEndpoints = (json['endpoints'] as List<dynamic>? ?? const []);
    final endpoints = rawEndpoints.map((item) {
      final m = item as Map<String, dynamic>;
      return HostEndpoint(
        kind: EndpointKind.valueOf(m['kind'] as int? ?? 0) ??
            EndpointKind.ENDPOINT_KIND_UNSPECIFIED,
        url: m['url'] as String? ?? '',
        priority: m['priority'] as int? ?? 0,
        mdnsName: m['mdnsName'] as String? ?? '',
      );
    }).toList();

    return PairedHost(
      hostId: json['hostId'] as String,
      displayName: json['displayName'] as String? ?? 'Conduit Host',
      hostEd25519Pub:
          Uint8List.fromList(base64Decode(json['hostEd25519PubB64'] as String)),
      endpoints: endpoints,
      pairedAtMs: json['pairedAtMs'] as int? ?? 0,
      preferredUrl: json['preferredUrl'] as String?,
      os: json['os'] as String? ?? '',
      arch: json['arch'] as String? ?? '',
      gatewayVersion: json['gatewayVersion'] as String? ?? '',
    );
  }
}

/// Abstract persistence layer for device identity, paired hosts, and replay cursors.
abstract class DeviceStore {
  Future<DeviceIdentity> loadOrCreateIdentity({String? customDeviceName});
  Future<List<PairedHost>> loadPairedHosts();
  Future<void> savePairedHost(PairedHost host);
  Future<void> removePairedHost(String hostId);
  Future<String?> loadActiveHostId();
  Future<void> saveActiveHostId(String? hostId);
  Future<Int64> loadLastAckedSeq(String hostId, String sessionId);
  Future<void> saveLastAckedSeq(String hostId, String sessionId, Int64 seq);
  Future<({String hostEpoch, Int64 rev})> loadHostCursor(String hostId);
  Future<void> saveHostCursor(String hostId, String hostEpoch, Int64 rev);
}

/// Production store backed by `FlutterSecureStorage` (software-Keystore friendly,
/// never requiring StrongBox) with graceful fallback to `SharedPreferences`.
class LocalDeviceStore implements DeviceStore {
  LocalDeviceStore({
    FlutterSecureStorage? secureStorage,
    SharedPreferences? prefs,
  })  : _secureStorage = secureStorage ??
            const FlutterSecureStorage(
              aOptions: AndroidOptions(),
            ),
        _prefsOverride = prefs;

  static const String _seedKey = 'conduit.device.ed25519_seed.v1';
  static const String _deviceNameKey = 'conduit.device.name.v1';
  static const String _hostsKey = 'conduit.paired_hosts.v1';
  static const String _activeHostKey = 'conduit.active_host_id.v1';
  static const String _seqPrefix = 'conduit.last_seq.v1.';
  static const String _hostCursorPrefix = 'conduit.host_cursor.v3.';

  final FlutterSecureStorage _secureStorage;
  final SharedPreferences? _prefsOverride;
  SharedPreferences? _prefsCache;

  Future<SharedPreferences> _prefs() async {
    return _prefsOverride ?? (_prefsCache ??= await SharedPreferences.getInstance());
  }

  Future<String?> _readSecret(String key) async {
    try {
      final val = await _secureStorage.read(key: key);
      if (val != null && val.isNotEmpty) return val;
    } catch (_) {
      // Fallback for emulators or headless environments without Keystore.
    }
    final prefs = await _prefs();
    return prefs.getString('fallback.$key');
  }

  Future<void> _writeSecret(String key, String value) async {
    var wroteSecure = false;
    try {
      await _secureStorage.write(key: key, value: value);
      wroteSecure = true;
    } catch (_) {
      // Fallback below for emulators where Keystore is unavailable.
    }
    if (!wroteSecure) {
      final prefs = await _prefs();
      await prefs.setString('fallback.$key', value);
    }
  }

  @override
  Future<DeviceIdentity> loadOrCreateIdentity({String? customDeviceName}) async {
    final prefs = await _prefs();
    var seedB64 = await _readSecret(_seedKey);
    Uint8List seed;
    if (seedB64 != null && seedB64.isNotEmpty) {
      seed = Uint8List.fromList(base64Decode(seedB64));
    } else {
      seed = ConduitCrypto.generateEd25519Seed();
      await _writeSecret(_seedKey, base64Encode(seed));
    }

    var deviceName = customDeviceName ?? prefs.getString(_deviceNameKey);
    if (deviceName == null || deviceName.trim().isEmpty) {
      deviceName = _defaultDeviceName();
      await prefs.setString(_deviceNameKey, deviceName);
    }

    final keyPair = await ConduitCrypto.ed25519KeyPairFromSeed(seed);
    final pub = await ConduitCrypto.extractPublicKeyBytes(keyPair);
    final deviceId = await ConduitCrypto.deriveEntityId(pub);

    return DeviceIdentity(
      deviceId: deviceId,
      deviceName: deviceName,
      platform: _detectPlatform(),
      seed: seed,
      publicKeyBytes: pub,
      keyPair: keyPair,
    );
  }

  static String _detectPlatform() {
    try {
      if (Platform.isAndroid) return 'android';
      if (Platform.isIOS) return 'ios';
      if (Platform.isWindows) return 'windows';
      if (Platform.isMacOS) return 'macos';
      if (Platform.isLinux) return 'linux';
    } catch (_) {
      // Web / unsupported platform.
    }
    return 'flutter';
  }

  static String _defaultDeviceName() {
    try {
      if (Platform.isAndroid) return 'Conduit Android';
      if (Platform.isIOS) return 'Conduit iOS';
      return Platform.localHostname;
    } catch (_) {
      return 'Conduit Mobile';
    }
  }

  @override
  Future<List<PairedHost>> loadPairedHosts() async {
    final prefs = await _prefs();
    final raw = prefs.getString(_hostsKey);
    if (raw == null || raw.isEmpty) return [];
    final list = jsonDecode(raw) as List<dynamic>;
    return list
        .map((e) => PairedHost.fromJson(e as Map<String, dynamic>))
        .toList();
  }

  @override
  Future<void> savePairedHost(PairedHost host) async {
    final hosts = await loadPairedHosts();
    final idx = hosts.indexWhere((h) => h.hostId == host.hostId);
    if (idx >= 0) {
      hosts[idx] = host;
    } else {
      hosts.insert(0, host);
    }
    final prefs = await _prefs();
    await prefs.setString(
      _hostsKey,
      jsonEncode(hosts.map((h) => h.toJson()).toList()),
    );
  }

  @override
  Future<void> removePairedHost(String hostId) async {
    final hosts = await loadPairedHosts();
    hosts.removeWhere((h) => h.hostId == hostId);
    final prefs = await _prefs();
    await prefs.setString(
      _hostsKey,
      jsonEncode(hosts.map((h) => h.toJson()).toList()),
    );
    final active = await loadActiveHostId();
    if (active == hostId) {
      await saveActiveHostId(hosts.isEmpty ? null : hosts.first.hostId);
    }
  }

  @override
  Future<String?> loadActiveHostId() async {
    final prefs = await _prefs();
    return prefs.getString(_activeHostKey);
  }

  @override
  Future<void> saveActiveHostId(String? hostId) async {
    final prefs = await _prefs();
    if (hostId == null || hostId.isEmpty) {
      await prefs.remove(_activeHostKey);
    } else {
      await prefs.setString(_activeHostKey, hostId);
    }
  }

  @override
  Future<Int64> loadLastAckedSeq(String hostId, String sessionId) async {
    final prefs = await _prefs();
    final val = prefs.getString('$_seqPrefix$hostId.$sessionId');
    if (val == null || val.isEmpty) return Int64.ZERO;
    return Int64.parseInt(val);
  }

  @override
  Future<void> saveLastAckedSeq(
    String hostId,
    String sessionId,
    Int64 seq,
  ) async {
    final prefs = await _prefs();
    await prefs.setString('$_seqPrefix$hostId.$sessionId', seq.toString());
  }

  @override
  Future<({String hostEpoch, Int64 rev})> loadHostCursor(String hostId) async {
    final prefs = await _prefs();
    final raw = prefs.getString('$_hostCursorPrefix$hostId');
    if (raw == null || raw.isEmpty) {
      return (hostEpoch: '', rev: Int64.ZERO);
    }
    try {
      final map = jsonDecode(raw) as Map<String, dynamic>;
      final epoch = map['epoch'] as String? ?? '';
      final revStr = map['rev']?.toString() ?? '0';
      return (hostEpoch: epoch, rev: Int64.parseInt(revStr));
    } catch (_) {
      return (hostEpoch: '', rev: Int64.ZERO);
    }
  }

  @override
  Future<void> saveHostCursor(
    String hostId,
    String hostEpoch,
    Int64 rev,
  ) async {
    final prefs = await _prefs();
    await prefs.setString(
      '$_hostCursorPrefix$hostId',
      jsonEncode({'epoch': hostEpoch, 'rev': rev.toString()}),
    );
  }
}

/// In-memory [DeviceStore] for deterministic unit and widget tests.
class InMemoryDeviceStore implements DeviceStore {
  InMemoryDeviceStore({Uint8List? initialSeed}) : _seed = initialSeed;

  Uint8List? _seed;
  final List<PairedHost> _hosts = [];
  String? _activeHostId;
  final Map<String, Int64> _seqs = {};
  final Map<String, ({String hostEpoch, Int64 rev})> _hostCursors = {};

  @override
  Future<DeviceIdentity> loadOrCreateIdentity({String? customDeviceName}) async {
    _seed ??= ConduitCrypto.generateEd25519Seed();
    final keyPair = await ConduitCrypto.ed25519KeyPairFromSeed(_seed!);
    final pub = await ConduitCrypto.extractPublicKeyBytes(keyPair);
    final deviceId = await ConduitCrypto.deriveEntityId(pub);
    return DeviceIdentity(
      deviceId: deviceId,
      deviceName: customDeviceName ?? 'Test Device',
      platform: 'android',
      seed: _seed!,
      publicKeyBytes: pub,
      keyPair: keyPair,
    );
  }

  @override
  Future<List<PairedHost>> loadPairedHosts() async => List.of(_hosts);

  @override
  Future<void> savePairedHost(PairedHost host) async {
    final idx = _hosts.indexWhere((h) => h.hostId == host.hostId);
    if (idx >= 0) {
      _hosts[idx] = host;
    } else {
      _hosts.insert(0, host);
    }
  }

  @override
  Future<void> removePairedHost(String hostId) async {
    _hosts.removeWhere((h) => h.hostId == hostId);
    if (_activeHostId == hostId) {
      _activeHostId = _hosts.isEmpty ? null : _hosts.first.hostId;
    }
  }

  @override
  Future<String?> loadActiveHostId() async => _activeHostId;

  @override
  Future<void> saveActiveHostId(String? hostId) async {
    _activeHostId = hostId;
  }

  @override
  Future<Int64> loadLastAckedSeq(String hostId, String sessionId) async {
    return _seqs['$hostId.$sessionId'] ?? Int64.ZERO;
  }

  @override
  Future<void> saveLastAckedSeq(
    String hostId,
    String sessionId,
    Int64 seq,
  ) async {
    _seqs['$hostId.$sessionId'] = seq;
  }

  @override
  Future<({String hostEpoch, Int64 rev})> loadHostCursor(String hostId) async {
    return _hostCursors[hostId] ?? (hostEpoch: '', rev: Int64.ZERO);
  }

  @override
  Future<void> saveHostCursor(
    String hostId,
    String hostEpoch,
    Int64 rev,
  ) async {
    _hostCursors[hostId] = (hostEpoch: hostEpoch, rev: rev);
  }
}
