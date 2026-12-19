import 'dart:async';

import 'package:fixnum/fixnum.dart';
import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/wire/v1/wire.pb.dart';
import '../crypto/conduit_crypto.dart';
import '../crypto/pairing_uri.dart';
import '../crypto/short_code.dart';
import '../storage/device_store.dart';
import 'conduit_connection.dart';
import 'lan_discovery.dart';
import 'endpoint_racer.dart';
import 'relay_connector.dart';
import 'rpc_exception.dart';
import 'pin_pairing.dart';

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

export 'pin_pairing.dart' show PinTicketFetcher;

export '../storage/device_store.dart' show AccessMode;
part 'link_pairing.dart';
part 'link_transport.dart';

/// L1 Link store owning device identity, paired hosts, single-flight
/// `connectEpoch` WebSocket lifecycle, LAN discovery, 3-tier DHCP `/24`
/// self-healing, `server_now_ms` clock skew tracking, persisted
/// `(host_epoch, last_host_rev)` resume cursors.
class LinkStore extends ChangeNotifier {
  LinkStore({
    required this.store,
    this.connector,
    this.hasWifi,
    this.connectionFactory,
    this.probeInterval = const Duration(seconds: 45),
    LanDiscoverer? lanDiscoverer,
    HostProber? hostProber,
    Subnet24Discoverer? subnet24Discoverer,
    PinTicketFetcher? pinTicketFetcher,
  }) : _lanDiscoverer = lanDiscoverer ?? LanDiscoveryClient.discover,
       _hostProber = hostProber ?? LanDiscoveryClient.probeHost,
       _subnet24Discoverer =
           subnet24Discoverer ?? LanDiscoveryClient.discoverInSubnet24,
       _pinTicketFetcher = pinTicketFetcher ?? defaultFetchPinTicket;

  final DeviceStore store;
  final WebSocketConnector? connector;
  final ConnectionFactory? connectionFactory;
  final bool? Function()? hasWifi;
  final Duration probeInterval;
  bool Function()? isAppIdle;
  bool _fatalDirectoryTooLarge = false;
  bool get directoryTooLarge => _fatalDirectoryTooLarge;
  VoidCallback? onConnectionDisposed;
  Timer? _probeTimer;
  EndpointRacer? _race, _probe;
  AccessMode _mode = AccessMode.auto;
  AccessMode get accessMode => _mode;
  EndpointKind get activeEndpointKind =>
      _conn?.activeEndpointKind ?? EndpointKind.ENDPOINT_KIND_UNSPECIFIED;

  Future<void> setAccessMode(AccessMode mode) async {
    if (_mode == mode) return;
    _mode = mode;
    final host = _activeHost;
    final save = store.saveAccessMode(mode);
    if (host != null) {
      unawaited(connectToHost(host));
    }
    _notify();
    await save;
  }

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

  /// Invoked by [ConduitAppScope] whenever a fresh E2EE handshake succeeds.
  void Function(ConduitConnection conn, HandshakeResult result)?
  onConnectedCallback;

  /// Invoked by [ConduitAppScope] whenever the active host is removed/cleared.
  VoidCallback? onHostClearedCallback;
  Future<void> Function(String hostId)? onHostRemoved;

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

  Future<void> _cursorWrites = Future.value();

  /// Advances the durable `(host_epoch, rev)` cursor and persists it.
  void updateHostCursor(String epoch, Int64 rev) {
    if (epoch.isEmpty) return;
    final epochChanged = epoch != _hostEpoch;
    if (epochChanged || rev > _lastHostRev) {
      _hostEpoch = epoch;
      _lastHostRev = rev;
      final hostId = _activeHost?.hostId;
      if (hostId != null && hostId.isNotEmpty) {
        _cursorWrites = _cursorWrites
            .then((_) => store.saveHostCursor(hostId, epoch, rev))
            .catchError((Object e) {
              debugPrint('保存主机进度失败: $e');
            });
      }
    }
  }

  Future<void> loadStoredState() async {
    _mode = await store.loadAccessMode();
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

  /// Single-flight `connectEpoch` reconnect with 3-tier DHCP `/24` self-healing.
  Future<void> connectToHost(
    PairedHost host, {
    String? overrideUrl,
    bool allowImmediateTier3 = true,
  }) async {
    final epoch = ++_connectEpoch;
    _fatalDirectoryTooLarge = false;
    _cancelRaces();
    _identity ??= await store.loadOrCreateIdentity();
    if (epoch != _connectEpoch || _disposed) return;
    _cancelReconnect();
    unawaited(_disposeConnection());

    _manualDisconnect = false;
    final switchedHost = _activeHost?.hostId != host.hostId;
    _activeHost = host;
    if (switchedHost) {
      _reconnectAttempt = 0;
      onHostClearedCallback?.call();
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
    if (epoch != _connectEpoch || _disposed) return;

    EndpointWinner? winner;
    try {
      try {
        winner = await _runRace(host, overrideUrl);
      } catch (directErr) {
        if (epoch != _connectEpoch || _disposed) return;
        if (_mode == AccessMode.relayOnly ||
            isTerminalHandshakeError(directErr)) {
          rethrow;
        }
        final healedUrl = await _attemptLanSelfHeal(
          host,
          allowTier3: allowImmediateTier3,
        );
        if (epoch != _connectEpoch || _disposed) return;
        if (healedUrl == null) rethrow;
        winner = await _runRace(
          host.copyWith(
            endpoints: [],
            clearPreferredUrl: true,
            clearRelayOverride: true,
          ),
          healedUrl,
        );
      }
      if (epoch != _connectEpoch || _disposed) {
        unawaited(winner.connection.dispose());
        return;
      }
      await _installWinner(host, winner);
    } catch (e) {
      if (winner != null) unawaited(winner.connection.dispose());
      if (epoch == _connectEpoch && !_disposed) {
        _status = e is RelayAdmissionException
            ? ConnectionStatus.reconnecting
            : ConnectionStatus.error;
        _setError(e);
        _notify();
        // Do not auto-retry on deterministic upgrade/auth rejection.
        if (!_manualDisconnect &&
            !isTerminalHandshakeError(e) &&
            !(e is ConduitRpcException &&
                e.isNotFound &&
                _mode == AccessMode.relayOnly)) {
          _scheduleReconnect(epoch);
        }
      }
    }
  }

  static Uri? extractLastPrivateEndpoint(PairedHost host) {
    for (final ep in candidatesFor(host, AccessMode.lanOnly)) {
      final uri = Uri.tryParse(ep.url);
      if (uri != null && isPrivateOrCgnatIpv4(uri.host)) return uri;
    }
    return null;
  }

  void _finishConnection(ConduitConnection conn, HandshakeResult result) {
    if (!conn.isConnected) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_INTERNAL,
        message: '连接已关闭，请重试',
        retryable: true,
      );
    }
    _fatalDirectoryTooLarge = false;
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

    final epoch = _connectEpoch;
    bool current() => epoch == _connectEpoch && _conn == conn && !_disposed;
    if (_mode == AccessMode.auto &&
        result.activeEndpointKind == EndpointKind.ENDPOINT_KIND_RELAY) {
      _probeTimer = Timer.periodic(
        probeInterval,
        (_) => unawaited(_probeLan()),
      );
    }
    _serverTimeSub = conn.serverTimeUpdates.listen((ms) {
      if (current()) updateServerClock(ms);
    });
    _protoErrSub = conn.protocolErrors.listen((err) {
      if (!current()) return;
      _errorCode = err.code;
      if (isDirectoryTooLarge(err.detailJson)) {
        _fatalDirectoryTooLarge = true;
        _error = directoryTooLargeMessage;
      } else {
        _error = err.message;
      }
      _notify();
    });
    _disconnectSub = conn.disconnections.listen((reason) {
      if (!current()) return;
      unawaited(_disposeConnection());
      if (_fatalDirectoryTooLarge) {
        _manualDisconnect = true;
        _error = directoryTooLargeMessage;
        _status = ConnectionStatus.disconnected;
        _notify();
      } else if (_manualDisconnect) {
        _status = ConnectionStatus.disconnected;
        _notify();
      } else {
        _status = ConnectionStatus.reconnecting;
        _error = reason;
        _notify();
        _scheduleReconnect(epoch);
      }
    });

    onConnectedCallback?.call(conn, result);
    _notify();
  }

  void _scheduleReconnect(int epoch) {
    if (epoch != _connectEpoch ||
        _manualDisconnect ||
        _activeHost == null ||
        _disposed) {
      return;
    }
    _cancelReconnect();
    const delays = [1, 2, 4, 8, 15, 30];
    final delaySec = delays[_reconnectAttempt];
    if (_reconnectAttempt < delays.length - 1) _reconnectAttempt++;
    _reconnectTimer = Timer(Duration(seconds: delaySec), () {
      final host = _activeHost;
      if (epoch == _connectEpoch &&
          host != null &&
          !_manualDisconnect &&
          !_disposed) {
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
    final epoch = ++_connectEpoch;
    _cancelReconnect();
    await _disposeConnection();
    if (epoch != _connectEpoch || _disposed) return;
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
    await onHostRemoved?.call(hostId);
    _notify();
  }

  Future<void> reconnectNow() async {
    final host = _activeHost;
    if (_disposed || host == null) return;
    _reconnectAttempt = 0;
    await connectToHost(host);
  }

  Future<void> onAppResumed() async {
    if (_disposed || _manualDisconnect) return;
    if (!isConnected) await reconnectNow();
  }

  Future<void> _disposeConnection() {
    _cancelRaces();
    unawaited(_disconnectSub?.cancel());
    unawaited(_serverTimeSub?.cancel());
    unawaited(_protoErrSub?.cancel());
    _disconnectSub = null;
    _serverTimeSub = null;
    _protoErrSub = null;
    final old = _conn;
    _conn = null;
    if (old != null) onConnectionDisposed?.call();
    _connectedUrl = null;
    return old?.dispose() ?? Future.value();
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
}
