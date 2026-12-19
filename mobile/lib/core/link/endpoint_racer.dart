import 'dart:async';

import 'package:fixnum/fixnum.dart';

import '../../gen/proto/conduit/wire/v1/wire.pb.dart';
import '../storage/device_store.dart';
import 'conduit_connection.dart';
import 'rpc_exception.dart';

typedef EndpointWinner = ({
  ConduitConnection connection,
  HandshakeResult result,
});
typedef ConnectionFactory = ConduitConnection Function();

bool isTerminalHandshakeError(Object error) =>
    error is ConduitRpcException &&
    (error.isUnauthorized || error.isForbidden || error.isUpgradeRequired);

const missingRelay = '尚未同步公网中继地址，请先在局域网连接一次桌面端';

/// Never infer a direct transport for a relay, even if a preferred URL or
/// another endpoint duplicates its address.
List<HostEndpoint> candidatesFor(
  PairedHost host,
  AccessMode mode, {
  String? overrideUrl,
}) {
  const relay = EndpointKind.ENDPOINT_KIND_RELAY;
  const direct = {
    EndpointKind.ENDPOINT_KIND_LAN,
    EndpointKind.ENDPOINT_KIND_LOOPBACK,
    EndpointKind.ENDPOINT_KIND_TAILSCALE,
  };
  final sorted = [...host.endpoints]
    ..sort((a, b) => a.priority.compareTo(b.priority));
  final relays = <String, HostEndpoint>{};
  final lan = <String, HostEndpoint>{};
  String? normalize(String? raw) {
    if (raw == null || raw.trim().isEmpty) return null;
    try {
      final url = PairedHost.normalizeWsUrl(raw);
      final uri = Uri.tryParse(url);
      return uri == null || uri.host.isEmpty ? null : url;
    } on FormatException {
      return null;
    }
  }

  for (final ep in sorted) {
    final url = normalize(ep.url);
    if (url == null) continue;
    if (ep.kind == relay) {
      relays[url] = ep;
    } else if (direct.contains(ep.kind)) {
      lan[url] = ep;
    }
  }
  final urls = <String>{
    for (final raw in [overrideUrl, host.preferredUrl])
      if (normalize(raw) case final String url) url,
    ...lan.keys,
  };
  return [
    if (mode != AccessMode.relayOnly)
      for (final url in urls)
        if (!relays.containsKey(url) &&
            Uri.tryParse(url)?.path != '/relay/client')
          lan[url] ??
              HostEndpoint(url: url, kind: EndpointKind.ENDPOINT_KIND_LAN),
    if (mode != AccessMode.lanOnly)
      if (host.relayOverride != null)
        HostEndpoint(kind: relay, url: host.relayOverride)
      else
        ...relays.values,
  ];
}

/// Single-use race. Ownership of exactly one verified connection passes to
/// the caller. Every other socket remains owned by the race until disposal.
class EndpointRacer {
  EndpointRacer({required this.createConnection, this.hasWifi});
  final ConnectionFactory createConnection;
  final bool? Function()? hasWifi;
  final _active = <ConduitConnection>{};
  final _winner = Completer<EndpointWinner>();
  Timer? _headStart;

  void _closePending() {
    _headStart?.cancel();
    for (final connection in _active) {
      unawaited(connection.dispose());
    }
    _active.clear();
  }

  void cancel() {
    if (!_winner.isCompleted) _winner.completeError(StateError('连接已取消'));
    _closePending();
  }

  Future<EndpointWinner> race({
    required PairedHost host,
    required DeviceIdentity identity,
    required AccessMode mode,
    required String hostEpoch,
    required Int64 afterHostRev,
    String? overrideUrl,
  }) {
    final endpoints = candidatesFor(host, mode, overrideUrl: overrideUrl);
    if (endpoints.isEmpty) {
      _winner.completeError(
        ConduitRpcException(
          code: ErrorCode.ERROR_CODE_NOT_FOUND,
          message: mode == AccessMode.relayOnly ? missingRelay : '没有可用的局域网地址',
        ),
      );
      return _winner.future;
    }
    const relay = EndpointKind.ENDPOINT_KIND_RELAY;
    final relays = endpoints.where((e) => e.kind == relay);
    final local = endpoints.where((e) => e.kind != relay);
    (Object, StackTrace)? terminal;
    var remaining = endpoints.length;
    var startedRelay = false;
    late final void Function() startRelay;
    Future<void> attempt(HostEndpoint endpoint) async {
      if (_winner.isCompleted) return;
      final conn = createConnection();
      _active.add(conn);
      try {
        final result = await conn.connectPaired(
          host: host.copyWith(
            endpoints: [endpoint],
            clearPreferredUrl: true,
            clearRelayOverride: true,
          ),
          identity: identity,
          hostEpoch: hostEpoch,
          afterHostRev: afterHostRev,
        );
        if (_winner.isCompleted) return;
        if (!conn.isConnected || result.bootId.isEmpty) {
          throw const ConduitRpcException(
            code: ErrorCode.ERROR_CODE_UPGRADE_REQUIRED,
            message: '无法验证加密握手确认，请升级网关',
          );
        }
        _active.remove(conn);
        _winner.complete((connection: conn, result: result));
        _closePending();
      } catch (e, stack) {
        if (_active.remove(conn)) unawaited(conn.dispose());
        if (_winner.isCompleted) return;
        if (isTerminalHandshakeError(e)) terminal ??= (e, stack);
        remaining--;
        if (remaining == 0) {
          final (error, trace) = terminal ?? (e, stack);
          _winner.completeError(error, trace);
        } else if (endpoint.kind != relay) {
          startRelay();
        }
      }
    }

    startRelay = () {
      if (startedRelay || _winner.isCompleted) return;
      startedRelay = true;
      _headStart?.cancel();
      for (final ep in relays) {
        unawaited(attempt(ep));
      }
    };
    for (final ep in local) {
      unawaited(attempt(ep));
    }
    if (relays.isNotEmpty) {
      bool? wifi;
      try {
        wifi = hasWifi?.call();
      } catch (_) {
        // A missing platform hint is equivalent to unknown connectivity.
      }
      if (local.isEmpty || wifi == false) {
        startRelay();
      } else {
        _headStart = Timer(const Duration(milliseconds: 250), startRelay);
      }
    }
    return _winner.future;
  }
}
