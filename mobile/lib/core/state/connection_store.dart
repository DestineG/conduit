import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:math';

import 'package:fixnum/fixnum.dart';
import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/v2/command.pb.dart';
import '../../gen/proto/conduit/v2/envelope.pb.dart';
import '../../gen/proto/conduit/v2/session.pb.dart';
import '../crypto/pairing_uri.dart';
import '../platform/keep_alive_service.dart';
import '../storage/device_store.dart';
import '../transport/conduit_connection.dart';
import '../transport/lan_discovery.dart';

typedef LanDiscoverer = Future<List<DiscoveredHost>> Function({
  Duration timeout,
  int port,
});
typedef HostProber = Future<DiscoveredHost?> Function(
  String ip, {
  Duration timeout,
  int port,
});
typedef Subnet24Discoverer = Future<DiscoveredHost?> Function({
  required String lastKnownIp,
  required String targetHostId,
  String expectedFingerprint,
  int port,
});

/// Single-flight connection manager with `connectEpoch` cancellation, 3-tier
/// DHCP `/24` self-healing, `server_now_ms` clock-skew compensation, pairing,
/// and optional Android foreground keep-alive synchronization.
class ConnectionStore extends ChangeNotifier {
  ConnectionStore({
    required this.store,
    this.connector,
    KeepAliveService? keepAliveService,
    LanDiscoverer? lanDiscoverer,
    HostProber? hostProber,
    Subnet24Discoverer? subnet24Discoverer,
    HttpClient Function()? httpClientFactory,
  })  : _keepAliveService = keepAliveService ?? KeepAliveService(),
        _lanDiscoverer = lanDiscoverer ?? LanDiscoveryClient.discover,
        _hostProber = hostProber ?? LanDiscoveryClient.probeHost,
        _subnet24Discoverer =
            subnet24Discoverer ?? LanDiscoveryClient.discoverInSubnet24,
        _httpClientFactory = httpClientFactory ?? HttpClient.new;

  final DeviceStore store;
  final WebSocketConnector? connector;
  final KeepAliveService _keepAliveService;
  final LanDiscoverer _lanDiscoverer;
  final HostProber _hostProber;
  final Subnet24Discoverer _subnet24Discoverer;
  final HttpClient Function() _httpClientFactory;

  DeviceIdentity? _identity;
  List<PairedHost> _pairedHosts = [];
  PairedHost? _activeHost;
  HostInfo? _hostInfo;
  String? _connectedUrl;
  ConnectionStatus _status = ConnectionStatus.disconnected;
  String? _error;

  ConduitConnection? _connection;
  StreamSubscription<String>? _disconnectSub;
  StreamSubscription<ProtocolError>? _protoErrSub;
  StreamSubscription<int>? _serverTimeSub;

  /// Monotonically increasing epoch cancelling any concurrent in-flight connect.
  int _connectEpoch = 0;
  bool _manualDisconnect = false;
  bool _disposed = false;
  bool _keepAliveDesired = false;
  int _reconnectAttempt = 0;
  Timer? _reconnectTimer;

  int _clockSkewMs = 0;
  Int64 _lastHostSeq = Int64.ZERO;

  List<DiscoveredHost> _discoveredHosts = [];
  bool _isDiscoveringHosts = false;
  final Map<String, DateTime> _lastTier3ScanAt = {};
  static const Duration _tier3Cooldown = Duration(seconds: 60);

  void Function(ConduitConnection conn, HandshakeResult result)?
      onConnectedCallback;
  VoidCallback? onHostClearedCallback;

  DeviceStore get deviceStore => store;
  DeviceIdentity? get identity => _identity;
  List<PairedHost> get pairedHosts => List.unmodifiable(_pairedHosts);
  PairedHost? get activeHost => _activeHost;
  HostInfo? get hostInfo => _hostInfo;
  String? get connectedUrl => _connectedUrl;
  ConnectionStatus get status => _status;
  String? get error => _error;
  bool get isConnected =>
      _status == ConnectionStatus.connected &&
      (_connection?.isConnected ?? false);
  ConduitConnection? get activeConnection => _connection;
  List<DiscoveredHost> get discoveredHosts =>
      List.unmodifiable(_discoveredHosts);
  bool get isDiscoveringHosts => _isDiscoveringHosts;
  int get clockSkewMs => _clockSkewMs;
  Int64 get lastHostSeq => _lastHostSeq;

  /// Server-aligned wall-clock time (ms) compensating for client/host skew.
  int nowServerMs() => DateTime.now().millisecondsSinceEpoch + _clockSkewMs;

  void updateLastHostSeq(Int64 seq) {
    if (seq > _lastHostSeq) _lastHostSeq = seq;
  }

  void updateServerTime(int serverNowMs) {
    if (serverNowMs <= 0) return;
    _clockSkewMs = serverNowMs - DateTime.now().millisecondsSinceEpoch;
  }

  void updateAgentInfo(AgentInfo updated) {
    if (_hostInfo == null || updated.agentId.isEmpty) return;
    final copy = _hostInfo!.deepCopy();
    final idx = copy.agents.indexWhere((a) => a.agentId == updated.agentId);
    if (idx >= 0) {
      copy.agents[idx] = updated.deepCopy();
    } else {
      copy.agents.add(updated.deepCopy());
    }
    _hostInfo = copy;
    _notify();
  }

  Future<void> syncKeepAlive(bool enabled) async {
    _keepAliveDesired = enabled;
    final shouldRun = enabled && _activeHost != null;
    await _keepAliveService.setEnabled(
      enabled: shouldRun,
      hostName: _activeHost?.displayName ?? 'Conduit',
    );
  }

  Future<void> loadStoredState() async {
    _identity = await store.loadOrCreateIdentity();
    _pairedHosts = await store.loadPairedHosts();
    final activeId = await store.loadActiveHostId();
    if (activeId != null) {
      _activeHost =
          _pairedHosts.where((h) => h.hostId == activeId).firstOrNull;
    }
    _activeHost ??= _pairedHosts.isNotEmpty ? _pairedHosts.first : null;
    _notify();
  }

  Future<void> onAppResumed() async {
    if (_activeHost == null || _manualDisconnect) return;
    if (isConnected && _connection != null) {
      final alive = await _connection!.probeLiveness();
      if (alive) return;
    }
    await connectToHost(_activeHost!, allowImmediateTier3: false);
  }

  Future<List<DiscoveredHost>> discoverLanHosts({
    Duration timeout = const Duration(milliseconds: 1600),
  }) async {
    if (_isDiscoveringHosts) return _discoveredHosts;
    _isDiscoveringHosts = true;
    _notify();
    try {
      final found = await _lanDiscoverer(timeout: timeout);
      _discoveredHosts = found;
      return found;
    } catch (e) {
      debugPrint('[ConnectionStore] discoverLanHosts error: $e');
      return _discoveredHosts;
    } finally {
      _isDiscoveringHosts = false;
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
    final normalizedPin = pin.trim().replaceAll(RegExp(r'\s+'), '');
    if (!RegExp(r'^\d{6}$').hasMatch(normalizedPin)) {
      throw StateError('请输入 6 位数字配对码');
    }
    final client = _httpClientFactory();
    try {
      client.connectionTimeout = const Duration(seconds: 6);
      final req = await client.postUrl(
        Uri.parse('http://${target.lanIp}:${target.wsPort}/api/pair/exchange'),
      );
      req.headers.contentType = ContentType.json;
      req.write(jsonEncode({'pin': normalizedPin}));
      final resp = await req.close().timeout(const Duration(seconds: 8));
      final body = await resp.transform(utf8.decoder).join();
      final decoded = jsonDecode(body);
      if (resp.statusCode != 200 || decoded is! Map<String, dynamic>) {
        final errMsg = decoded is Map<String, dynamic>
            ? (decoded['error'] as String? ?? '配对码验证失败')
            : '配对码验证失败 (${resp.statusCode})';
        throw StateError(errMsg);
      }
      final uri = (decoded['uri'] as String? ?? '').trim();
      if (uri.isEmpty) throw StateError('网关未返回有效的配对票据');
      final ticket = await PairingUriCodec.parse(uri);
      if (target.ed25519Fingerprint.isNotEmpty) {
        final expectedFp = ticket.hostId.length >= 16
            ? ticket.hostId.substring(0, 16)
            : ticket.hostId;
        if (expectedFp != target.ed25519Fingerprint) {
          throw StateError('主机公钥指纹与局域网广播不匹配，已中止配对');
        }
      }
      return await _pairWithTicket(ticket, overrideUrl: target.wsUrl);
    } finally {
      client.close(force: true);
    }
  }

  Future<PairedHost> pairWithManualIpAndPin({
    required String ip,
    int port = 18420,
    required String pin,
  }) async {
    DiscoveredHost? probed;
    try {
      probed = await _hostProber(
        ip,
        timeout: const Duration(milliseconds: 150),
        port: LanDiscoveryClient.defaultPort,
      );
    } catch (_) {
      probed = null;
    }
    final target = DiscoveredHost(
      version: probed?.version ?? 2,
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
      throw StateError('连接已被新请求取代');
    }
    _cancelReconnect();
    await _disposeConnection();
    if (epoch != _connectEpoch || _disposed) {
      throw StateError('连接已被新请求取代');
    }

    _manualDisconnect = false;
    _status = ConnectionStatus.handshaking;
    _error = null;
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
        throw StateError('连接已被新请求取代');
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
        throw StateError('连接已被新请求取代');
      }
      _pairedHosts = hosts;
      _activeHost = host;
      _finishConnection(conn, result);
      return host;
    } catch (e) {
      await conn.dispose();
      if (epoch == _connectEpoch && !_disposed) {
        _status = ConnectionStatus.error;
        _error = _friendlyError(e);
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
    _activeHost = host;
    await store.saveActiveHostId(host.hostId);
    if (epoch != _connectEpoch || _disposed) return;
    _status = ConnectionStatus.connecting;
    _error = null;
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
          afterHostSeq: _lastHostSeq,
        );
      } catch (directErr) {
        if (epoch != _connectEpoch || _disposed) {
          await conn.dispose();
          return;
        }
        // Never trigger LAN scan if host explicitly rejected auth/signature.
        final msg = directErr.toString();
        if (msg.contains('认证被拒绝') ||
            msg.contains('签名校验失败') ||
            (effectiveOverride != null &&
                effectiveOverride.trim().isNotEmpty)) {
          rethrow;
        }

        final healedUrl = await _discoverHealedUrl(
          host,
          allowImmediateTier3: allowImmediateTier3,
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
          overrideUrl: effectiveOverride,
          afterHostSeq: _lastHostSeq,
        );
      }

      if (epoch != _connectEpoch || _disposed) {
        await conn.dispose();
        return;
      }

      final seenUrls = <String>{};
      final uniqueEndpoints = <HostEndpoint>[];
      void addEp(HostEndpoint ep) {
        if (ep.url.isEmpty || !seenUrls.add(ep.url)) return;
        uniqueEndpoints.add(ep);
      }
      if (effectiveOverride != null && effectiveOverride.trim().isNotEmpty) {
        addEp(
          HostEndpoint(
            kind: EndpointKind.ENDPOINT_KIND_LAN,
            url: PairedHost.normalizeWsUrl(effectiveOverride),
            priority: 1,
          ),
        );
      }
      for (final ep in result.hostInfo.endpoints) {
        addEp(ep);
      }
      for (final ep in host.endpoints) {
        addEp(ep);
      }
      final updatedHost = host.copyWith(
        displayName: result.hostInfo.displayName.isNotEmpty
            ? result.hostInfo.displayName
            : host.displayName,
        endpoints: uniqueEndpoints,
        preferredUrl: (effectiveOverride != null &&
                effectiveOverride.trim().isNotEmpty)
            ? PairedHost.normalizeWsUrl(effectiveOverride)
            : (host.preferredUrl?.isNotEmpty == true
                ? host.preferredUrl
                : result.connectedUrl),
        os: result.hostInfo.os,
        arch: result.hostInfo.arch,
        gatewayVersion: result.hostInfo.gatewayVersion,
      );
      await store.savePairedHost(updatedHost);
      _pairedHosts = await store.loadPairedHosts();
      _activeHost = updatedHost;
      _finishConnection(conn, result);
    } catch (e) {
      await conn.dispose();
      if (epoch == _connectEpoch && !_disposed) {
        _status = ConnectionStatus.error;
        _error = _friendlyError(e);
        _notify();
        _scheduleReconnect();
      }
    }
  }

  void _finishConnection(ConduitConnection conn, HandshakeResult result) {
    _connection = conn;
    _hostInfo = result.hostInfo;
    _connectedUrl = result.connectedUrl;
    if (result.serverNowMs > 0) updateServerTime(result.serverNowMs);
    if (result.currentHostSeq > 0) {
      updateLastHostSeq(Int64(result.currentHostSeq));
    }
    _status = ConnectionStatus.connected;
    _error = null;
    _reconnectAttempt = 0;

    _serverTimeSub = conn.serverTimeUpdates.listen(updateServerTime);
    _protoErrSub = conn.protocolErrors.listen((err) {
      _error = err.message;
      _notify();
    });
    _disconnectSub = conn.disconnections.listen((reason) {
      if (_manualDisconnect || _disposed) return;
      _status = ConnectionStatus.reconnecting;
      _error = reason;
      _notify();
      _scheduleReconnect();
    });

    unawaited(syncKeepAlive(_keepAliveDesired));
    _notify();
    onConnectedCallback?.call(conn, result);
  }

  Future<String?> _discoverHealedUrl(
    PairedHost host, {
    required bool allowImmediateTier3,
  }) async {
    final existingUrls = host.candidateUrls();
    final beacons = await _lanDiscoverer(
      timeout: const Duration(milliseconds: 500),
    );
    for (final b in beacons) {
      if (b.hostId == host.hostId &&
          b.lanIp.isNotEmpty &&
          b.wsPort > 0 &&
          !existingUrls.contains(b.wsUrl)) {
        return b.wsUrl;
      }
    }
    final lastPrivateIp = extractLastPrivateIp(host);
    final lastScan = _lastTier3ScanAt[host.hostId];
    final cooldownElapsed = lastScan == null ||
        DateTime.now().difference(lastScan) >= _tier3Cooldown;
    if (lastPrivateIp != null && (allowImmediateTier3 || cooldownElapsed)) {
      _lastTier3ScanAt[host.hostId] = DateTime.now();
      final fp = host.hostId.length >= 16 ? host.hostId.substring(0, 16) : '';
      final found = await _subnet24Discoverer(
        lastKnownIp: lastPrivateIp,
        targetHostId: host.hostId,
        expectedFingerprint: fp,
        port: LanDiscoveryClient.defaultPort,
      );
      if (found != null &&
          found.lanIp.isNotEmpty &&
          found.wsPort > 0 &&
          !existingUrls.contains(found.wsUrl)) {
        return found.wsUrl;
      }
    }
    return null;
  }

  static String? extractLastPrivateIp(PairedHost host) {
    for (final rawUrl in host.candidateUrls()) {
      final uri = Uri.tryParse(rawUrl);
      final h = uri?.host ?? '';
      if (isPrivateOrCgnatIpv4(h)) return h;
    }
    return null;
  }

  Future<void> updateHostPreferredUrl(String hostId, String url) async {
    final idx = _pairedHosts.indexWhere((h) => h.hostId == hostId);
    if (idx < 0) return;
    final updated = _pairedHosts[idx].copyWith(
      preferredUrl: PairedHost.normalizeWsUrl(url),
    );
    await store.savePairedHost(updated);
    _pairedHosts = await store.loadPairedHosts();
    if (_activeHost?.hostId == hostId) _activeHost = updated;
    _notify();
  }

  Future<void> removeHost(String hostId) async {
    if (_activeHost?.hostId == hostId) {
      await disconnect();
      _activeHost = null;
      _hostInfo = null;
      _lastHostSeq = Int64.ZERO;
      onHostClearedCallback?.call();
      unawaited(syncKeepAlive(false));
    }
    await store.removePairedHost(hostId);
    _pairedHosts = await store.loadPairedHosts();
    _notify();
  }

  Future<void> disconnect() async {
    _connectEpoch++;
    _manualDisconnect = true;
    _cancelReconnect();
    await _disposeConnection();
    _status = ConnectionStatus.disconnected;
    _error = null;
    _notify();
  }

  void _scheduleReconnect() {
    if (_manualDisconnect || _activeHost == null || _disposed) return;
    _reconnectTimer?.cancel();
    final delaySec = min(30, 1 << min(_reconnectAttempt, 5));
    _reconnectAttempt++;
    _reconnectTimer = Timer(Duration(seconds: delaySec), () {
      final host = _activeHost;
      if (host != null && !_manualDisconnect && !_disposed) {
        unawaited(connectToHost(host, allowImmediateTier3: false));
      }
    });
  }

  void _cancelReconnect() {
    _reconnectTimer?.cancel();
    _reconnectTimer = null;
  }

  Future<void> _disposeConnection() async {
    await _disconnectSub?.cancel();
    await _protoErrSub?.cancel();
    await _serverTimeSub?.cancel();
    _disconnectSub = null;
    _protoErrSub = null;
    _serverTimeSub = null;
    final conn = _connection;
    _connection = null;
    if (conn != null) await conn.dispose();
  }

  static String _friendlyError(Object e) =>
      e.toString().replaceFirst('Bad state: ', '').trim();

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
}
