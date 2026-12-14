import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:fixnum/fixnum.dart';
import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/wire/v1/wire.pb.dart';
import '../crypto/conduit_crypto.dart';
import '../crypto/pairing_uri.dart';
import '../crypto/short_code.dart';
import '../platform/keep_alive_service.dart';
import '../storage/device_store.dart';
import 'conduit_connection.dart';
import 'lan_discovery.dart';
import 'rpc_exception.dart';

export 'conduit_connection.dart'
    show ConnectionStatus, HandshakeResult, WebSocketConnector;
export 'lan_discovery.dart'
    show
        DiscoveredHost,
        HostProber,
        LanDiscoverer,
        LanDiscoveryClient,
        Subnet24Discoverer;
export 'rpc_exception.dart' show ConduitRpcException;

typedef PinTicketFetcher = Future<String> Function(
  DiscoveredHost target,
  String pin,
);

/// L1 Link store owning device identity, paired hosts, single-flight
/// `connectEpoch` WebSocket lifecycle, LAN discovery, 3-tier DHCP `/24`
/// self-healing, `server_now_ms` clock skew tracking, persisted
/// `(host_epoch, last_host_rev)` resume cursors, and Android KeepAlive sync.
class LinkStore extends ChangeNotifier {
  LinkStore({
    required this.store,
    this.connector,
    KeepAliveService? keepAliveService,
    LanDiscoverer? lanDiscoverer,
    HostProber? hostProber,
    Subnet24Discoverer? subnet24Discoverer,
    PinTicketFetcher? pinTicketFetcher,
  })  : _keepAliveService = keepAliveService ?? KeepAliveService(),
        _lanDiscoverer = lanDiscoverer ?? LanDiscoveryClient.discover,
        _hostProber = hostProber ?? LanDiscoveryClient.probeHost,
        _subnet24Discoverer =
            subnet24Discoverer ?? LanDiscoveryClient.discoverInSubnet24,
        _pinTicketFetcher = pinTicketFetcher ?? _defaultFetchPinTicket;

  final DeviceStore store;
  final WebSocketConnector? connector;
  final KeepAliveService _keepAliveService;
  final LanDiscoverer _lanDiscoverer;
  final HostProber _hostProber;
  final Subnet24Discoverer _subnet24Discoverer;
  final PinTicketFetcher _pinTicketFetcher;

  DeviceIdentity? _identity;
  List<PairedHost> _pairedHosts = [];
  PairedHost? _activeHost;
  HostInfo? _activeHostInfo;
  String? _connectedUrl;
  ConnectionStatus _status = ConnectionStatus.disconnected;
  String? _error;
  ErrorCode? _errorCode;

  ConduitConnection? _conn;
  StreamSubscription<String>? _disconnectSub;
  StreamSubscription<int>? _serverTimeSub;
  StreamSubscription<ProtocolError>? _protoErrSub;

  Timer? _reconnectTimer;
  int _reconnectAttempt = 0;
  bool _manualDisconnect = false;
  int _connectEpoch = 0;
  bool _disposed = false;

  int _serverClockOffsetMs = 0;
  String _hostEpoch = '';
  Int64 _lastHostRev = Int64.ZERO;
  DateTime? _lastTier3ScanAt;

  List<DiscoveredHost> _discoveredHosts = const [];
  bool _scanningLan = false;
  bool _keepAliveEnabled = false;

  /// Invoked by [ConduitAppScope] whenever a fresh E2EE handshake succeeds.
  void Function(ConduitConnection conn, HandshakeResult result)?
      onConnectedCallback;

  /// Invoked by [ConduitAppScope] whenever the active host is removed/cleared.
  VoidCallback? onHostClearedCallback;

  DeviceIdentity? get identity => _identity;
  List<PairedHost> get pairedHosts => List.unmodifiable(_pairedHosts);
  PairedHost? get activeHost => _activeHost;
  HostInfo? get activeHostInfo => _activeHostInfo;
  String? get connectedUrl => _connectedUrl;
  ConnectionStatus get status => _status;
  String? get error => _error;
  ErrorCode? get errorCode => _errorCode;
  bool get isUpgradeRequired =>
      _errorCode == ErrorCode.ERROR_CODE_UPGRADE_REQUIRED;
  bool get isConnected =>
      _status == ConnectionStatus.connected && (_conn?.isConnected ?? false);
  ConduitConnection? get activeConnection => _conn;
  List<DiscoveredHost> get discoveredHosts =>
      List.unmodifiable(_discoveredHosts);
  bool get scanningLan => _scanningLan;
  String get hostEpoch => _hostEpoch;
  Int64 get lastHostRev => _lastHostRev;
  int get serverClockOffsetMs => _serverClockOffsetMs;

  /// Converts a WebSocket endpoint (`ws://...` or `wss://...`) into its HTTP(S)
  /// origin (`http://host:port` or `https://host:port`) for native widget sync.
  static String wsToHttpBaseUrl(String rawWsUrl) {
    final trimmed = rawWsUrl.trim();
    if (trimmed.isEmpty) return '';
    final uri = Uri.tryParse(trimmed);
    if (uri == null || uri.host.isEmpty) return '';
    final scheme = switch (uri.scheme.toLowerCase()) {
      'wss' || 'https' => 'https',
      'ws' || 'http' => 'http',
      _ => 'http',
    };
    final hostPart = uri.host.contains(':') ? '[${uri.host}]' : uri.host;
    final portPart = uri.hasPort ? ':${uri.port}' : '';
    return '$scheme://$hostPart$portPart';
  }

  /// Ordered, deduplicated HTTP base URLs for native Android widget polling,
  /// placing the currently connected endpoint first.
  List<String> candidateHttpBaseUrls() {
    final result = <String>[];
    void addWs(String? raw) {
      if (raw == null || raw.isEmpty) return;
      final base = wsToHttpBaseUrl(raw);
      if (base.isNotEmpty && !result.contains(base)) {
        result.add(base);
      }
    }

    addWs(_connectedUrl);
    final host = _activeHost;
    if (host != null) {
      for (final u in host.candidateUrls()) {
        addWs(u);
      }
    }
    return result;
  }

  /// Test-only helper to deterministically drive connection state in widget tests.
  @visibleForTesting
  void debugSetConnectionState({
    PairedHost? activeHost,
    bool clearActiveHost = false,
    ConnectionStatus? status,
    ConduitConnection? connection,
  }) {
    if (clearActiveHost) {
      _activeHost = null;
    } else if (activeHost != null) {
      _activeHost = activeHost;
    }
    if (status != null) {
      _status = status;
    }
    if (connection != null) {
      _conn = connection;
    }
    _notify();
  }

  /// Authoritative current timestamp adjusted by gateway `server_now_ms`.
  int serverNowMs() =>
      DateTime.now().millisecondsSinceEpoch + _serverClockOffsetMs;

  void updateServerClock(int serverNowMsVal) {
    if (serverNowMsVal <= 0) return;
    _serverClockOffsetMs =
        serverNowMsVal - DateTime.now().millisecondsSinceEpoch;
  }

  /// Resets the in-memory cursor on `ResyncRequired` without persisting so a
  /// disconnect before `DirectorySnapshot` still triggers a full snapshot.
  void resetHostCursorInMemory() {
    _hostEpoch = '';
    _lastHostRev = Int64.ZERO;
  }

  /// Advances the durable `(host_epoch, rev)` cursor and persists it.
  void updateHostCursor(String epoch, Int64 rev) {
    if (epoch.isEmpty) return;
    final epochChanged = epoch != _hostEpoch;
    if (epochChanged || rev > _lastHostRev) {
      _hostEpoch = epoch;
      _lastHostRev = rev;
      final hostId = _activeHost?.hostId;
      if (hostId != null && hostId.isNotEmpty) {
        unawaited(store.saveHostCursor(hostId, epoch, rev));
      }
    }
  }

  Future<void> loadStoredState() async {
    _identity = await store.loadOrCreateIdentity();
    _pairedHosts = await store.loadPairedHosts();
    final activeId = await store.loadActiveHostId();
    if (activeId != null && _pairedHosts.isNotEmpty) {
      _activeHost = _pairedHosts.firstWhere(
        (h) => h.hostId == activeId,
        orElse: () => _pairedHosts.first,
      );
    } else if (_pairedHosts.isNotEmpty) {
      _activeHost = _pairedHosts.first;
    }
    if (_activeHost != null) {
      final cursor = await store.loadHostCursor(_activeHost!.hostId);
      _hostEpoch = cursor.hostEpoch;
      _lastHostRev = cursor.rev;
    }
    _notify();
  }

  Future<void> syncKeepAlive(bool enabled) async {
    _keepAliveEnabled = enabled;
    if (!enabled) {
      await _keepAliveService.setEnabled(enabled: false);
      return;
    }
    if (isConnected) {
      final name = _activeHost?.displayName ?? 'Conduit Host';
      await _keepAliveService.setEnabled(enabled: true, hostName: name);
    }
  }

  Future<List<DiscoveredHost>> discoverLanHosts({
    Duration timeout = const Duration(milliseconds: 1200),
  }) =>
      scanLanHosts(timeout: timeout);

  Future<void> updateHostPreferredUrl(String hostId, String newUrl) async {
    final idx = _pairedHosts.indexWhere((h) => h.hostId == hostId);
    if (idx < 0) return;
    final updated = _pairedHosts[idx].copyWith(
      preferredUrl: PairedHost.normalizeWsUrl(newUrl),
    );
    await store.savePairedHost(updated);
    _pairedHosts = await store.loadPairedHosts();
    if (_activeHost?.hostId == hostId) {
      _activeHost = updated;
    }
    _notify();
  }

  Future<List<DiscoveredHost>> scanLanHosts({
    Duration timeout = const Duration(milliseconds: 1200),
  }) async {
    _scanningLan = true;
    _notify();
    try {
      final hosts = await _lanDiscoverer(timeout: timeout);
      _discoveredHosts = hosts;
      return hosts;
    } catch (_) {
      return _discoveredHosts;
    } finally {
      _scanningLan = false;
      _notify();
    }
  }

  Future<PairedHost> pairWithUri(
    String rawUri, {
    String? overrideUrl,
  }) async {
    final ticket = await PairingUriCodec.parse(rawUri);
    return _pairWithTicket(ticket, overrideUrl: overrideUrl);
  }

  Future<PairedHost> pairWithPin({
    required DiscoveredHost target,
    required String pin,
  }) async {
    final cleanedPin = pin.replaceAll(RegExp(r'\D'), '');
    if (cleanedPin.length != 6) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_INVALID_ARGUMENT,
        message: '请输入 6 位数字配对码',
      );
    }
    final pairUri = await _pinTicketFetcher(target, cleanedPin);
    final ticket = await PairingUriCodec.parse(pairUri);
    if (target.ed25519Fingerprint.isNotEmpty) {
      final fp = ConduitCrypto.bytesToHex(ticket.hostEd25519Pub);
      if (!fp.startsWith(target.ed25519Fingerprint.toLowerCase())) {
        throw const ConduitRpcException(
          code: ErrorCode.ERROR_CODE_UNAUTHORIZED,
          message: '主机公钥指纹与局域网广播不匹配，已拒绝配对',
        );
      }
    }
    return _pairWithTicket(ticket, overrideUrl: target.wsUrl);
  }

  Future<PairedHost> pairWithUniversalInput(String rawInput) async {
    final parsed = UniversalPairInput.parse(rawInput);
    switch (parsed.kind) {
      case UniversalPairKind.pairingUri:
        return pairWithUri(parsed.uri!);
      case UniversalPairKind.shortCode:
      case UniversalPairKind.ipAndPin:
        return pairWithManualIpAndPin(
          ip: parsed.ip!,
          port: parsed.port,
          pin: parsed.pin!,
        );
      case UniversalPairKind.pinOnly:
        var hosts = _discoveredHosts;
        if (hosts.isEmpty) {
          hosts = await scanLanHosts(
            timeout: const Duration(milliseconds: 1000),
          );
        }
        if (hosts.isEmpty) {
          throw const ConduitRpcException(
            code: ErrorCode.ERROR_CODE_NOT_FOUND,
            message: '未在局域网发现电脑端，请输入电脑显示的 10 位短码（如 X7K9-M2P4-Q8）或扫码配对',
          );
        }
        final active = hosts.where((h) => h.pairingActive).toList();
        final target = active.length == 1
            ? active.first
            : (hosts.length == 1
                ? hosts.first
                : throw const ConduitRpcException(
                    code: ErrorCode.ERROR_CODE_CONFLICT,
                    message: '发现多台电脑，请先在下方点选目标电脑后再输入配对码',
                  ));
        return pairWithPin(target: target, pin: parsed.pin!);
    }
  }

  Future<PairedHost> pairWithManualIpAndPin({
    required String ip,
    required String pin,
    int port = 18420,
  }) async {
    final probed = await _hostProber(ip, port: port);
    final target = DiscoveredHost(
      version: probed?.version ?? 1,
      hostId: probed?.hostId ?? '',
      displayName: probed?.displayName ?? ip,
      wsPort: port,
      lanIp: ip,
      ed25519Fingerprint: probed?.ed25519Fingerprint ?? '',
      pairingActive: true,
      seenAt: DateTime.now(),
    );
    return pairWithPin(target: target, pin: pin);
  }

  Future<PairedHost> _pairWithTicket(
    PairingTicket ticket, {
    String? overrideUrl,
  }) async {
    final epoch = ++_connectEpoch;
    _identity ??= await store.loadOrCreateIdentity();
    if (epoch != _connectEpoch || _disposed) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_CONFLICT,
        message: '连接已被新请求取代',
      );
    }
    _cancelReconnect();
    await _disposeConnection();
    if (epoch != _connectEpoch || _disposed) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_CONFLICT,
        message: '连接已被新请求取代',
      );
    }

    _manualDisconnect = false;
    _status = ConnectionStatus.handshaking;
    _error = null;
    _errorCode = null;
    _notify();

    final conn = ConduitConnection(connector: connector);
    try {
      final result = await conn.connectAndPair(
        ticket: ticket,
        identity: _identity!,
        overrideUrl: overrideUrl,
      );
      if (epoch != _connectEpoch || _disposed) {
        await conn.dispose();
        throw const ConduitRpcException(
          code: ErrorCode.ERROR_CODE_CONFLICT,
          message: '连接已被新请求取代',
        );
      }
      final host = PairedHost(
        hostId: ticket.hostId,
        displayName: result.hostInfo.displayName.isNotEmpty
            ? result.hostInfo.displayName
            : ticket.hostDisplayName,
        hostEd25519Pub: Uint8List.fromList(ticket.hostEd25519Pub),
        endpoints: result.hostInfo.endpoints.isNotEmpty
            ? List<HostEndpoint>.of(result.hostInfo.endpoints)
            : List<HostEndpoint>.of(ticket.endpoints),
        preferredUrl: overrideUrl != null && overrideUrl.trim().isNotEmpty
            ? PairedHost.normalizeWsUrl(overrideUrl)
            : result.connectedUrl,
        os: result.hostInfo.os,
        arch: result.hostInfo.arch,
        gatewayVersion: result.hostInfo.gatewayVersion,
        pairedAtMs: DateTime.now().millisecondsSinceEpoch,
      );
      await store.savePairedHost(host);
      await store.saveActiveHostId(host.hostId);
      final hosts = await store.loadPairedHosts();
      if (epoch != _connectEpoch || _disposed) {
        await conn.dispose();
        throw const ConduitRpcException(
          code: ErrorCode.ERROR_CODE_CONFLICT,
          message: '连接已被新请求取代',
        );
      }
      _pairedHosts = hosts;
      _activeHost = host;
      _hostEpoch = '';
      _lastHostRev = Int64.ZERO;
      _finishConnection(conn, result);
      return host;
    } catch (e) {
      await conn.dispose();
      if (epoch == _connectEpoch && !_disposed) {
        _status = ConnectionStatus.error;
        _setError(e);
        _notify();
      }
      rethrow;
    }
  }

  /// Single-flight `connectEpoch` reconnect with 3-tier DHCP `/24` self-healing.
  Future<void> connectToHost(
    PairedHost host, {
    String? overrideUrl,
    bool allowImmediateTier3 = true,
  }) async {
    final epoch = ++_connectEpoch;
    _identity ??= await store.loadOrCreateIdentity();
    if (epoch != _connectEpoch || _disposed) return;
    _cancelReconnect();
    await _disposeConnection();
    if (epoch != _connectEpoch || _disposed) return;

    _manualDisconnect = false;
    final switchedHost = _activeHost?.hostId != host.hostId;
    _activeHost = host;
    if (switchedHost) {
      final cursor = await store.loadHostCursor(host.hostId);
      if (epoch != _connectEpoch || _disposed) return;
      _hostEpoch = cursor.hostEpoch;
      _lastHostRev = cursor.rev;
    }
    await store.saveActiveHostId(host.hostId);
    if (epoch != _connectEpoch || _disposed) return;

    _status = ConnectionStatus.connecting;
    _error = null;
    _errorCode = null;
    _notify();

    var conn = ConduitConnection(connector: connector);
    try {
      HandshakeResult result;
      String? effectiveOverride = overrideUrl;
      try {
        result = await conn.connectPaired(
          host: host,
          identity: _identity!,
          overrideUrl: effectiveOverride,
          hostEpoch: _hostEpoch,
          afterHostRev: _lastHostRev,
        );
      } catch (directErr) {
        if (epoch != _connectEpoch || _disposed) {
          await conn.dispose();
          return;
        }
        // Never trigger LAN scan on deterministic auth/version rejection.
        if (directErr is ConduitRpcException &&
            (directErr.isUnauthorized ||
                directErr.isForbidden ||
                directErr.isUpgradeRequired)) {
          rethrow;
        }
        final healedUrl = await _attemptLanSelfHeal(
          host,
          allowTier3: allowImmediateTier3,
        );
        if (epoch != _connectEpoch || _disposed) {
          await conn.dispose();
          return;
        }
        if (healedUrl == null) rethrow;
        await conn.dispose();
        conn = ConduitConnection(connector: connector);
        effectiveOverride = healedUrl;
        result = await conn.connectPaired(
          host: host,
          identity: _identity!,
          overrideUrl: healedUrl,
          hostEpoch: _hostEpoch,
          afterHostRev: _lastHostRev,
        );
      }

      if (epoch != _connectEpoch || _disposed) {
        await conn.dispose();
        return;
      }

      final updated = host.copyWith(
        displayName: result.hostInfo.displayName.isNotEmpty
            ? result.hostInfo.displayName
            : host.displayName,
        endpoints: result.hostInfo.endpoints.isNotEmpty
            ? List<HostEndpoint>.of(result.hostInfo.endpoints)
            : host.endpoints,
        preferredUrl:
            effectiveOverride != null && effectiveOverride.trim().isNotEmpty
                ? PairedHost.normalizeWsUrl(effectiveOverride)
                : result.connectedUrl,
        os: result.hostInfo.os,
        arch: result.hostInfo.arch,
        gatewayVersion: result.hostInfo.gatewayVersion,
      );
      await store.savePairedHost(updated);
      final hosts = await store.loadPairedHosts();
      if (epoch != _connectEpoch || _disposed) {
        await conn.dispose();
        return;
      }
      _pairedHosts = hosts;
      _activeHost = updated;
      _finishConnection(conn, result);
    } catch (e) {
      await conn.dispose();
      if (epoch == _connectEpoch && !_disposed) {
        _status = ConnectionStatus.error;
        _setError(e);
        _notify();
        // Do not auto-retry on deterministic upgrade/auth rejection.
        final nonRetryable = e is ConduitRpcException &&
            (e.isUpgradeRequired || e.isUnauthorized || e.isForbidden);
        if (!_manualDisconnect && !nonRetryable) {
          _scheduleReconnect();
        }
      }
    }
  }

  Future<String?> _attemptLanSelfHeal(
    PairedHost host, {
    required bool allowTier3,
  }) async {
    // Tier 2: UDP 18421 LAN broadcast discovery
    try {
      final found = await _lanDiscoverer(
        timeout: const Duration(milliseconds: 900),
      );
      for (final d in found) {
        if (d.hostId == host.hostId) return d.wsUrl;
      }
    } catch (_) {}

    // Tier 3: Bounded /24 subnet probe with 30s cooldown
    if (!allowTier3) return null;
    final now = DateTime.now();
    if (_lastTier3ScanAt != null &&
        now.difference(_lastTier3ScanAt!) < const Duration(seconds: 30)) {
      return null;
    }
    final lastIp = _extractLastKnownLanIp(host);
    if (lastIp == null) return null;
    _lastTier3ScanAt = now;
    try {
      final fp = ConduitCrypto.bytesToHex(host.hostEd25519Pub);
      final found = await _subnet24Discoverer(
        lastKnownIp: lastIp.ip,
        targetHostId: host.hostId,
        expectedFingerprint: fp.length >= 16 ? fp.substring(0, 16) : fp,
        port: lastIp.port,
      );
      return found?.wsUrl;
    } catch (_) {
      return null;
    }
  }

  static String? extractLastPrivateIp(PairedHost host) {
    for (final raw in host.candidateUrls()) {
      final uri = Uri.tryParse(raw);
      if (uri == null) continue;
      final h = uri.host;
      if (h.isEmpty || h == '127.0.0.1' || h == 'localhost') continue;
      if (isPrivateOrCgnatIpv4(h)) return h;
    }
    return null;
  }

  ({String ip, int port})? _extractLastKnownLanIp(PairedHost host) {
    for (final raw in host.candidateUrls()) {
      final uri = Uri.tryParse(raw);
      if (uri == null) continue;
      final h = uri.host;
      if (h.isEmpty || h == '127.0.0.1' || h == 'localhost') continue;
      if (isPrivateOrCgnatIpv4(h)) {
        return (ip: h, port: uri.hasPort ? uri.port : 18420);
      }
    }
    return null;
  }

  void _finishConnection(ConduitConnection conn, HandshakeResult result) {
    _conn = conn;
    _activeHostInfo = result.hostInfo;
    _connectedUrl = result.connectedUrl;
    _status = ConnectionStatus.connected;
    _error = null;
    _errorCode = null;
    _reconnectAttempt = 0;

    if (result.serverNowMs > 0) {
      updateServerClock(result.serverNowMs);
    }

    _serverTimeSub = conn.serverTimeUpdates.listen(updateServerClock);
    _protoErrSub = conn.protocolErrors.listen((err) {
      _errorCode = err.code;
      _error = err.message;
      _notify();
    });
    _disconnectSub = conn.disconnections.listen((reason) {
      if (_conn != conn || _disposed) return;
      _conn = null;
      if (_manualDisconnect) {
        _status = ConnectionStatus.disconnected;
        _notify();
      } else {
        _status = ConnectionStatus.reconnecting;
        _error = reason;
        _notify();
        _scheduleReconnect();
      }
    });

    if (_keepAliveEnabled) {
      final name = _activeHost?.displayName ?? 'Conduit Host';
      unawaited(_keepAliveService.setEnabled(enabled: true, hostName: name));
    }

    _notify();
    onConnectedCallback?.call(conn, result);
  }

  void _scheduleReconnect() {
    if (_manualDisconnect || _activeHost == null || _disposed) return;
    _cancelReconnect();
    final delaySec = (1 << _reconnectAttempt).clamp(1, 30);
    _reconnectAttempt = (_reconnectAttempt + 1).clamp(0, 6);
    _reconnectTimer = Timer(Duration(seconds: delaySec), () {
      final host = _activeHost;
      if (host != null && !_manualDisconnect && !_disposed) {
        unawaited(connectToHost(host, allowImmediateTier3: true));
      }
    });
  }

  void _cancelReconnect() {
    _reconnectTimer?.cancel();
    _reconnectTimer = null;
  }

  Future<void> disconnect() async {
    _manualDisconnect = true;
    _connectEpoch++;
    _cancelReconnect();
    await _disposeConnection();
    await _keepAliveService.setEnabled(enabled: false);
    _status = ConnectionStatus.disconnected;
    _error = null;
    _errorCode = null;
    _notify();
  }

  Future<void> removeHost(String hostId) async {
    final wasActive = _activeHost?.hostId == hostId;
    await store.removePairedHost(hostId);
    _pairedHosts = await store.loadPairedHosts();
    if (wasActive) {
      await disconnect();
      _activeHost = _pairedHosts.isNotEmpty ? _pairedHosts.first : null;
      _activeHostInfo = null;
      _connectedUrl = null;
      _hostEpoch = '';
      _lastHostRev = Int64.ZERO;
      onHostClearedCallback?.call();
    }
    _notify();
  }

  Future<void> onAppResumed() async {
    if (_disposed || _manualDisconnect) return;
    if (_activeHost != null && !isConnected) {
      _reconnectAttempt = 0;
      await connectToHost(_activeHost!, allowImmediateTier3: true);
    }
  }

  Future<void> _disposeConnection() async {
    await _disconnectSub?.cancel();
    _disconnectSub = null;
    await _serverTimeSub?.cancel();
    _serverTimeSub = null;
    await _protoErrSub?.cancel();
    _protoErrSub = null;
    final old = _conn;
    _conn = null;
    if (old != null) {
      await old.dispose();
    }
  }

  void _setError(Object e) {
    if (e is ConduitRpcException) {
      _errorCode = e.code;
      _error = e.message;
    } else {
      _errorCode = ErrorCode.ERROR_CODE_INTERNAL;
      _error = e
          .toString()
          .replaceFirst('Bad state: ', '')
          .replaceFirst('PairingUriException: ', '');
    }
  }

  void _notify() {
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    _connectEpoch++;
    _cancelReconnect();
    unawaited(_disposeConnection());
    super.dispose();
  }

  static Future<String> _defaultFetchPinTicket(
    DiscoveredHost target,
    String pin,
  ) async {
    final client = HttpClient()
      ..connectionTimeout = const Duration(seconds: 6);
    try {
      final req = await client.postUrl(Uri.parse(target.pinPairHttpUrl));
      req.headers.contentType = ContentType.json;
      req.write(jsonEncode({'pin': pin}));
      final resp = await req.close().timeout(const Duration(seconds: 6));
      final body = await resp.transform(utf8.decoder).join();
      final decoded = jsonDecode(body);
      if (resp.statusCode != 200) {
        final msg = decoded is Map<String, dynamic>
            ? (decoded['error'] as String? ?? '配对码无效或已过期')
            : '配对码无效或已过期';
        throw ConduitRpcException(
          code: ErrorCode.ERROR_CODE_UNAUTHORIZED,
          message: msg,
        );
      }
      if (decoded is! Map<String, dynamic>) {
        throw const ConduitRpcException(
          code: ErrorCode.ERROR_CODE_INTERNAL,
          message: '主机返回了无效的配对响应',
        );
      }
      final uri = (decoded['pair_uri'] as String? ?? '').trim();
      if (uri.isEmpty) {
        throw const ConduitRpcException(
          code: ErrorCode.ERROR_CODE_INTERNAL,
          message: '主机未返回有效的配对 URI',
        );
      }
      return uri;
    } finally {
      client.close(force: true);
    }
  }
}
