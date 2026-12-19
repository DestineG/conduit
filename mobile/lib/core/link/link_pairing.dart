part of 'link_store.dart';

extension LinkPairing on LinkStore {
  Future<List<DiscoveredHost>> discoverLanHosts({
    Duration timeout = const Duration(milliseconds: 1200),
  }) => scanLanHosts(timeout: timeout);

  Future<void> updateRelayUrl(String hostId, String raw) async {
    final host = _pairedHosts.where((h) => h.hostId == hostId).firstOrNull;
    if (host == null) return;
    final value = raw.trim();
    final updated = host.copyWith(
      relayOverride: value.isEmpty
          ? null
          : RelayConnector.validateUrl(value).toString(),
      clearRelayOverride: value.isEmpty,
      clearPreferredUrl:
          Uri.tryParse(host.preferredUrl ?? '')?.path == '/relay/client',
    );
    await store.savePairedHost(updated);
    _pairedHosts = await store.loadPairedHosts();
    if (_activeHost?.hostId == hostId) {
      _activeHost = updated;
      if (_mode == AccessMode.relayOnly ||
          activeEndpointKind == EndpointKind.ENDPOINT_KIND_RELAY ||
          _race != null) {
        unawaited(connectToHost(updated));
      }
    }
    _notify();
  }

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

  Future<PairedHost> pairWithUri(String rawUri, {String? overrideUrl}) async {
    final ticket = await PairingUriCodec.parse(rawUri);
    return _pairWithTicket(ticket, overrideUrl: overrideUrl);
  }

  Future<PairedHost> pairWithPin({
    required DiscoveredHost target,
    required String pin,
  }) async {
    final ticket = await resolvePinTicket(target, pin, _pinTicketFetcher);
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
  }) async => pairWithPin(
    target: await probePairingTarget(ip, port, _hostProber),
    pin: pin,
  );
  Future<PairedHost> _pairWithTicket(
    PairingTicket ticket, {
    String? overrideUrl,
  }) async {
    final epoch = ++_connectEpoch;
    _cancelRaces();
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
        preferredUrl: result.preferredUrl,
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
      if (_activeHost?.hostId != host.hostId) onHostClearedCallback?.call();
      _activeHost = host;
      _hostEpoch = '';
      _lastHostRev = Int64.ZERO;
      if (accessMode == AccessMode.relayOnly) {
        await conn.dispose();
        await connectToHost(host);
      } else {
        _finishConnection(conn, result);
      }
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

  ({String ip, int port})? _extractLastKnownLanIp(PairedHost host) {
    for (final ep in candidatesFor(host, AccessMode.lanOnly)) {
      final raw = ep.url;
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
}
