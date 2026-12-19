import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:cryptography/cryptography.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter/foundation.dart' show kReleaseMode, kDebugMode;
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'paired_host.dart';
export 'paired_host.dart';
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

enum AccessMode { auto, lanOnly, relayOnly }

class SecureStorageUnavailableException implements Exception {
  const SecureStorageUnavailableException();
  @override
  String toString() => '无法安全读取或保存设备身份，请检查系统安全存储后重试。';
}

/// Abstract persistence layer for device identity, paired hosts, and replay cursors.
abstract class DeviceStore {
  Future<AccessMode> loadAccessMode();
  Future<void> saveAccessMode(AccessMode mode);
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
/// never requiring StrongBox). Plaintext fallback is disabled in release.
class LocalDeviceStore implements DeviceStore {
  LocalDeviceStore({
    FlutterSecureStorage? secureStorage,
    SharedPreferences? prefs,
    bool allowPlaintextFallback = kDebugMode,
  }) : _secureStorage =
           secureStorage ??
           const FlutterSecureStorage(aOptions: AndroidOptions()),
       _allowPlaintextFallback = !kReleaseMode && allowPlaintextFallback,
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
    return _prefsOverride ??
        (_prefsCache ??= await SharedPreferences.getInstance());
  }

  final bool _allowPlaintextFallback;
  static const _modeKey = 'conduit.access_mode.v1';
  @override
  Future<AccessMode> loadAccessMode() async {
    final value = (await _prefs()).getString(_modeKey);
    return AccessMode.values.asNameMap()[value] ?? AccessMode.auto;
  }

  @override
  Future<void> saveAccessMode(AccessMode mode) async {
    await (await _prefs()).setString(_modeKey, mode.name);
  }

  static Future<void> _identityLock = Future.value();
  @override
  Future<DeviceIdentity> loadOrCreateIdentity({String? customDeviceName}) {
    final result = _identityLock.then((_) => _loadIdentity(customDeviceName));
    _identityLock = result.then<void>((_) {}, onError: (Object _) {});
    return result;
  }

  Uint8List _decode(String value) {
    final seed = base64Decode(value);
    if (seed.length != 32) throw const SecureStorageUnavailableException();
    return seed;
  }

  Future<String> _id(Uint8List seed) async {
    final pair = await ConduitCrypto.ed25519KeyPairFromSeed(seed);
    return ConduitCrypto.deriveEntityId(
      await ConduitCrypto.extractPublicKeyBytes(pair),
    );
  }

  Future<Uint8List> _loadSeed(SharedPreferences prefs) async {
    const fallback = 'fallback.$_seedKey';
    final legacy = prefs.getString(fallback);
    String? stored;
    try {
      stored = await _secureStorage.read(key: _seedKey);
    } catch (_) {
      if (!_allowPlaintextFallback) {
        throw const SecureStorageUnavailableException();
      }
      if (legacy != null) return _decode(legacy);
      final seed = ConduitCrypto.generateEd25519Seed();
      await prefs.setString(fallback, base64Encode(seed));
      return seed;
    }
    if (stored != null && legacy == null) return _decode(stored);
    final seed = legacy == null
        ? ConduitCrypto.generateEd25519Seed()
        : _decode(legacy);
    if (stored == null) {
      try {
        await _secureStorage.write(key: _seedKey, value: base64Encode(seed));
        stored = await _secureStorage.read(key: _seedKey);
      } catch (_) {
        if (!_allowPlaintextFallback) {
          throw const SecureStorageUnavailableException();
        }
        if (legacy == null) await prefs.setString(fallback, base64Encode(seed));
        return seed;
      }
    }
    if (stored == null || await _id(_decode(stored)) != await _id(seed)) {
      throw const SecureStorageUnavailableException();
    }
    if (legacy != null) await prefs.remove(fallback);
    return seed;
  }

  Future<DeviceIdentity> _loadIdentity(String? customDeviceName) async {
    final prefs = await _prefs();
    final Uint8List seed;
    try {
      seed = await _loadSeed(prefs);
    } catch (_) {
      throw const SecureStorageUnavailableException();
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

  AccessMode _mode = AccessMode.auto;
  @override
  Future<AccessMode> loadAccessMode() async => _mode;
  @override
  Future<void> saveAccessMode(AccessMode mode) async {
    _mode = mode;
  }

  Uint8List? _seed;
  final List<PairedHost> _hosts = [];
  String? _activeHostId;
  final Map<String, Int64> _seqs = {};
  final Map<String, ({String hostEpoch, Int64 rev})> _hostCursors = {};

  @override
  Future<DeviceIdentity> loadOrCreateIdentity({
    String? customDeviceName,
  }) async {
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
