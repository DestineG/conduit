import 'dart:async';

import 'package:flutter/foundation.dart';

import '../storage/device_store.dart';
import 'relay_protocol.dart';
import 'transport_limits.dart';

class RelayAdmissionException implements Exception {
  const RelayAdmissionException(this.code);
  final String code;

  @override
  String toString() =>
      code == 'denied' ? '等待桌面端在线，正在重试（$code）' : '中继暂不可达，正在重试（$code）';
}

/// Owns only the text phase. The connection keeps the same subscription
/// (paused at ready) for the subsequent binary handshake.
class RelayConnector {
  static Uri validateUrl(String raw, {bool allowLocalDebug = false}) {
    final uri = Uri.tryParse(raw);
    if (uri == null ||
        !RegExp(r'^wss?://[a-zA-Z0-9.-]+(:[0-9]+)?/relay/client$')
            .hasMatch(raw) ||
        !validRelayDomain(uri.host) ||
        uri.port > 65535 ||
        (uri.hasPort && uri.port == 0) ||
        (uri.scheme != 'wss' &&
            !(kDebugMode &&
                allowLocalDebug &&
                (uri.host == 'localhost' || uri.host == '127.0.0.1')))) {
      throw const FormatException('请输入 wss://域名/relay/client');
    }
    return uri;
  }

  Completer<RelayControl>? _waiting;
  bool _closed = false;

  void close() {
    _closed = true;
    final waiting = _waiting;
    if (waiting != null && !waiting.isCompleted) {
      waiting.completeError(StateError('中继连接已关闭'));
    }
  }

  void receive(Object? frame) {
    if (_closed) return;
    final waiting = _waiting!;
    try {
      if (frame is! String) throw const FormatException('中继控制帧必须是文本');
      waiting.complete(RelayControl.decode(frame));
    } catch (e) {
      waiting.completeError(e);
    }
  }

  Future<RelayControl> _read(
    RelayType type,
    Duration timeout,
    VoidCallback resume,
  ) async {
    if (_closed) throw StateError('中继连接已关闭');
    final waiting = _waiting = Completer<RelayControl>();
    resume();
    final control = await waiting.future.timeout(timeout);
    if (control.type == RelayType.error) {
      throw RelayAdmissionException(control.fields['code'] as String);
    }
    if (control.type != type) throw const FormatException('中继握手顺序错误');
    return control;
  }

  Future<void> authenticate({
    required String domain,
    required String hostId,
    required DeviceIdentity identity,
    required void Function(String) send,
    required VoidCallback resume,
  }) async {
    final challenge = (await _read(
      RelayType.challenge,
      kRelayChallengeTimeout,
      resume,
    )).fields;
    // RelayControl has already checked the exact path and timestamp ordering.
    if (challenge['domain'] != domain) {
      throw const FormatException('公网中继域名不匹配');
    }
    final route = await deriveRelayRouteId(domain, hostId, identity.deviceId);
    final signature = await signClientAuth(
      keyPair: identity.keyPair,
      domain: domain,
      hostId: hostId,
      routeId: route,
      deviceId: identity.deviceId,
      nonce: challenge['nonce'] as String,
      tsMs: challenge['ts_ms'] as int,
      expMs: challenge['exp_ms'] as int,
    );
    if (_closed) throw StateError('中继连接已关闭');
    send(
      RelayControl.fromJson({
        'v': 1,
        'type': 'client_auth',
        'route_id': route,
        'device_id': identity.deviceId,
        'signature': signature,
      }).encode(),
    );
    await _read(RelayType.ready, kRelayReadyTimeout, resume);
  }
}
