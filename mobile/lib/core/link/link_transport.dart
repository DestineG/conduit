part of 'link_store.dart';

extension _LinkTransport on LinkStore {
  bool _deterministic(Object error) =>
      error is ConduitRpcException &&
      (error.isUnauthorized || error.isForbidden || error.isUpgradeRequired);

  EndpointRacer _newRace() => EndpointRacer(
    hasWifi: hasWifi,
    createConnection:
        connectionFactory ??
        () => ConduitConnection(
          connector: connector,
          requireEncryptedConfirmation: true,
        ),
  );

  void _cancelRaces() {
    _probeTimer?.cancel();
    _probeTimer = null;
    _race?.cancel();
    _probe?.cancel();
    _race = _probe = null;
  }

  Future<EndpointWinner> _runRace(PairedHost host, String? overrideUrl) async {
    final race = _race = _newRace();
    try {
      return await race.race(
        host: host,
        identity: _identity!,
        mode: _mode,
        hostEpoch: _hostEpoch,
        afterHostRev: _lastHostRev,
        overrideUrl: overrideUrl,
      );
    } finally {
      if (identical(race, _race)) _race = null;
    }
  }

  PairedHost _updatedHost(PairedHost host, HandshakeResult result) {
    final info = result.hostInfo;
    return host.copyWith(
      displayName: info.displayName.isNotEmpty
          ? info.displayName
          : host.displayName,
      endpoints: info.endpoints.isNotEmpty
          ? List.of(info.endpoints)
          : host.endpoints,
      preferredUrl: result.preferredUrl,
      clearPreferredUrl: result.preferredUrl == null,
      os: info.os,
      arch: info.arch,
      gatewayVersion: info.gatewayVersion,
    );
  }

  // Adopt the verified transport synchronously, before any storage I/O.
  // Otherwise a second connect could leave a live, unowned socket.
  Future<void> _installWinner(PairedHost host, EndpointWinner winner) async {
    final updated = _updatedHost(host, winner.result);
    _activeHost = updated;
    _pairedHosts = [
      if (!_pairedHosts.any((h) => h.hostId == host.hostId)) updated,
      for (final h in _pairedHosts) h.hostId == host.hostId ? updated : h,
    ];
    _finishConnection(winner.connection, winner.result);
    try {
      await store.savePairedHost(updated);
    } catch (e) {
      debugPrint('保存主机端点失败: $e');
    }
  }

  bool get _canUpgrade =>
      !_disposed &&
      !_manualDisconnect &&
      isConnected &&
      _mode == AccessMode.auto &&
      activeEndpointKind == EndpointKind.ENDPOINT_KIND_RELAY &&
      _conn!.pendingCommands.isEmpty &&
      (isAppIdle?.call() ?? true);

  Future<void> _probeLan() async {
    final host = _activeHost;
    if (_probe != null ||
        host == null ||
        !_canUpgrade ||
        candidatesFor(host, AccessMode.lanOnly).isEmpty) {
      return;
    }
    final epoch = _connectEpoch;
    final probe = _probe = _newRace();
    try {
      final winner = await probe.race(
        host: host,
        identity: _identity!,
        mode: AccessMode.lanOnly,
        hostEpoch: _hostEpoch,
        afterHostRev: _lastHostRev,
      );
      if (epoch != _connectEpoch ||
          !identical(_probe, probe) ||
          !_canUpgrade ||
          !winner.connection.isConnected) {
        unawaited(winner.connection.dispose());
        return;
      }
      // No await between the second idle check and installing the new
      // generation. The scope computes HostResume from the latest cursor.
      _connectEpoch++;
      unawaited(_disposeConnection());
      await _installWinner(host, winner);
    } catch (e) {
      debugPrint('局域网探测未完成: $e');
    } finally {
      if (identical(_probe, probe)) _probe = null;
    }
  }
}
