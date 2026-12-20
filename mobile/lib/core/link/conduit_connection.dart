import '../../gen/proto/conduit/v3/command.pb.dart';

import 'dart:async';
import 'dart:io' show CompressionOptions, WebSocket;
import 'dart:typed_data';

import 'package:fixnum/fixnum.dart';
import 'package:uuid/uuid.dart';
import 'package:web_socket_channel/io.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

import '../../gen/proto/conduit/v3/app.pb.dart';
import '../../gen/proto/conduit/v3/event.pb.dart';
import '../../gen/proto/conduit/wire/v1/wire.pb.dart';
import '../app_version.dart';
import '../crypto/conduit_crypto.dart';
import '../storage/device_store.dart';
import 'outbound_priority_queue.dart';
import 'rpc_exception.dart';
import 'relay_connector.dart';
import 'connection_commands.dart';
import 'transport_limits.dart';

part 'handshake_session.dart';

/// Factory signature for creating a WebSocketChannel (injectable for tests).
typedef WebSocketConnector = Future<WebSocketChannel> Function(Uri uri);

/// Connection lifecycle state exposed to the UI.
enum ConnectionStatus {
  disconnected,
  connecting,
  handshaking,
  connected,
  reconnecting,
  error,
}

/// Result returned when pairing or reconnecting completes on `conduit.wire.v1`.
class HandshakeResult {
  const HandshakeResult({
    required this.hostInfo,
    required this.connectedUrl,
    required this.heartbeatIntervalMs,
    this.serverNowMs = 0,
    this.hostEpoch = '',
    this.currentHostRev = 0,
    this.bootId = '',
    this.activeEndpointKind = EndpointKind.ENDPOINT_KIND_LAN,
  });

  final HostInfo hostInfo;
  final String connectedUrl;
  final int heartbeatIntervalMs;
  final int serverNowMs;
  final String hostEpoch;
  final int currentHostRev;
  final String bootId;
  final EndpointKind activeEndpointKind;

  // Never retain an untyped preferred relay URL if the authenticated
  // endpoint list has removed it. Otherwise it could be retried as LAN.
  String? get preferredUrl {
    if (activeEndpointKind == EndpointKind.ENDPOINT_KIND_RELAY &&
        hostInfo.endpoints.isNotEmpty &&
        !hostInfo.endpoints.any(
          (ep) =>
              ep.kind == EndpointKind.ENDPOINT_KIND_RELAY &&
              PairedHost.normalizeWsUrl(ep.url) == connectedUrl,
        )) {
      return null;
    }
    return connectedUrl;
  }
}

/// Manages a single E2EE WebSocket connection to a Conduit v3 Gateway over
/// `conduit.wire.v1`, exchanging `conduit.v3.AppEnvelope` inside
/// `WireEnvelope.appPayload` (tag 30) wrapped in `EncryptedFrame`.
class ConduitConnection with ConnectionCommands {
  ConduitConnection({
    this.connector,
    this.allowLocalRelay = false,
    this.localRelayDomain,
    this.offerConfirmation = true,
    this.requireEncryptedConfirmation = false,
    this.clientVersion = 'conduit-mobile/$kAppVersion',
  });

  final bool allowLocalRelay;

  /// Pinned signing domain for debug loopback ws tests. WSS always uses its host.
  final String? localRelayDomain;
  RelayConnector? _relay;
  Completer<WebSocketChannel>? _dialing;
  static const _uuid = Uuid();

  final WebSocketConnector? connector;
  final bool offerConfirmation;
  final bool requireEncryptedConfirmation;
  bool _needsConfirmation = false;
  EndpointKind _kind = EndpointKind.ENDPOINT_KIND_LAN;
  EndpointKind get activeEndpointKind => _kind;
  Completer<WireEnvelope>? _confirmCompleter;
  final String clientVersion;

  WebSocketChannel? _channel;
  StreamSubscription<dynamic>? _socketSub;
  FrameCipher? _cipher;
  bool _isClosed = false;
  bool _handshakeCompleted = false;

  Completer<WireEnvelope>? _handshakeCompleter;
  final Map<Int64, Completer<void>> _pendingPongs = {};

  late final _outbound = OutboundPriorityQueue(_writeEncrypted);

  Timer? _heartbeatTimer;
  int _heartbeatIntervalMs = 15000;
  int _missedHeartbeats = 0;
  Int64 _pingNonce = Int64.ZERO;

  final StreamController<HostDelta> _hostDeltaController =
      StreamController<HostDelta>.broadcast();
  final StreamController<SessionEvent> _eventController =
      StreamController<SessionEvent>.broadcast();
  final StreamController<SessionSnapshot> _snapshotController =
      StreamController<SessionSnapshot>.broadcast();
  final StreamController<ReplayComplete> _replayCompleteController =
      StreamController<ReplayComplete>.broadcast();
  final StreamController<int> _serverTimeController =
      StreamController<int>.broadcast();
  final StreamController<ProtocolError> _protocolErrorController =
      StreamController<ProtocolError>.broadcast();
  final StreamController<String> _disconnectController =
      StreamController<String>.broadcast();

  Stream<HostDelta> get hostDeltas => _hostDeltaController.stream;
  Stream<SessionEvent> get sessionEvents => _eventController.stream;
  Stream<SessionSnapshot> get sessionSnapshots => _snapshotController.stream;
  Stream<ReplayComplete> get replayCompletes =>
      _replayCompleteController.stream;
  Stream<int> get serverTimeUpdates => _serverTimeController.stream;
  Stream<ProtocolError> get protocolErrors => _protocolErrorController.stream;
  Stream<String> get disconnections => _disconnectController.stream;

  @override
  bool get isConnected => !_isClosed && _handshakeCompleted && _cipher != null;

  Future<HandshakeResult> connectAndPair({
    required PairingTicket ticket,
    required DeviceIdentity identity,
    String? overrideUrl,
    Duration timeout = const Duration(seconds: 12),
  }) async {
    return _runHandshake(
      () => _connectAndPair(
        ticket: ticket,
        identity: identity,
        overrideUrl: overrideUrl,
        timeout: timeout,
      ),
    );
  }

  Future<HandshakeResult> connectPaired({
    required PairedHost host,
    required DeviceIdentity identity,
    String? overrideUrl,
    String hostEpoch = '',
    Int64? afterHostRev,
    Duration timeout = const Duration(seconds: 47),
  }) async {
    // Leave room for relay dial, challenge and ready before the wire handshake.
    final budget =
        (host.relayOverride ?? '').trim().isNotEmpty ||
            host.endpoints.any(
              (e) => e.kind == EndpointKind.ENDPOINT_KIND_RELAY,
            )
        ? kRelayDialTimeout +
              kRelayChallengeTimeout +
              kRelayReadyTimeout +
              const Duration(seconds: 12)
        : const Duration(seconds: 32);
    final deadline = timeout < budget ? timeout : budget;
    return _runHandshake(
      () => _connectPaired(
        host: host,
        identity: identity,
        overrideUrl: overrideUrl,
        hostEpoch: hostEpoch,
        afterHostRev: afterHostRev,
        timeout: deadline,
      ).timeout(deadline),
    );
  }

  Future<HandshakeResult> _runHandshake(
    Future<HandshakeResult> Function() run,
  ) async {
    try {
      return await run();
    } catch (e) {
      _handleDisconnect(e.toString());
      rethrow;
    }
  }

  bool get _viaRelay => _kind == EndpointKind.ENDPOINT_KIND_RELAY;
  int get _frameLimit =>
      _viaRelay ? kRelayFrameLimitBytes : kLanFrameLimitBytes;

  void _sendRawEnvelope(WireEnvelope env) {
    if (_isClosed || _channel == null) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_INTERNAL,
        message: '传输通道已关闭',
        retryable: true,
      );
    }
    _channel!.sink.add(env.writeToBuffer());
  }

  @override
  Future<void> sendAppEnvelope(AppEnvelope appEnv) {
    if (!isConnected) return Future.error(StateError('加密通道尚未就绪'));
    final payload = appEnv.writeToBuffer();
    if (payload.length > _frameLimit - kWireOverheadReserveBytes) {
      return Future.error(StateError('消息过大，请缩小内容后重试'));
    }
    final inner = WireEnvelope(
      v: ConduitCrypto.protocolVersion,
      traceId: _uuid.v4(),
      appPayload: payload,
    );
    return _sendEncryptedWireEnvelope(inner, priorityFor(appEnv));
  }

  Future<void> _sendEncryptedWireEnvelope(
    WireEnvelope inner, [
    OutboundPriority priority = OutboundPriority.high,
  ]) => _outbound.enqueue(inner, priority);

  Future<void> _writeEncrypted(WireEnvelope inner) async {
    try {
      if (_isClosed || _cipher == null || _channel == null) {
        throw const ConduitRpcException(
          code: ErrorCode.ERROR_CODE_INTERNAL,
          message: '加密通道尚未就绪',
          retryable: true,
        );
      }
      final plaintext = inner.writeToBuffer();
      final encrypted = await _cipher!.encryptClientToServer(plaintext);
      final outer = WireEnvelope(
        v: ConduitCrypto.protocolVersion,
        traceId: inner.traceId,
        encryptedFrame: EncryptedFrame(
          keyEpoch: encrypted.keyEpoch,
          counter: encrypted.counter,
          ciphertext: encrypted.ciphertext,
        ),
      );
      _sendRawEnvelope(outer);
    } catch (e) {
      _handleDisconnect('发送失败: $e');
      rethrow;
    }
  }

  // Pause at delivery, before any async work. The handshake owns resumption
  // across key derivation and validation of the first encrypted frame.
  Future<void> _receive(dynamic raw) async {
    if (_isClosed) return;
    final established = _handshakeCompleted;
    _socketSub!.pause();
    try {
      if (_relay != null) {
        _relay!.receive(raw);
        return;
      }
      await _handleIncomingFrame(raw);
      if (established && !_isClosed) _socketSub!.resume();
    } catch (e) {
      _handleDisconnect('帧处理失败: $e');
    }
  }

  Future<void> _handleIncomingFrame(dynamic raw) async {
    if (_isClosed) return;
    if (raw is List<int> && raw.length > _frameLimit) {
      throw const FormatException('接收帧过大');
    }
    final Uint8List bytes;
    if (raw is Uint8List) {
      bytes = raw;
    } else if (raw is List<int>) {
      bytes = Uint8List.fromList(raw);
    } else {
      throw const FormatException('Expected binary frame');
    }

    final outer = WireEnvelope.fromBuffer(bytes);
    if (!_handshakeCompleted && _cipher == null) {
      final hc = _handshakeCompleter;
      if (hc != null && !hc.isCompleted) {
        hc.complete(outer);
      } else {
        throw _upgrade;
      }
      return;
    }

    if (_cipher != null &&
        outer.whichMessage() != WireEnvelope_Message.encryptedFrame) {
      _handleDisconnect('收到未加密帧，已断开连接');
      return;
    }

    WireEnvelope inner = outer;
    if (outer.whichMessage() == WireEnvelope_Message.encryptedFrame) {
      final ef = outer.encryptedFrame;
      final plaintext = await _cipher!.decryptServerToClient(
        frameKeyEpoch: ef.keyEpoch,
        counter: ef.counter,
        ciphertext: ef.ciphertext,
      );
      inner = WireEnvelope.fromBuffer(plaintext);
    }

    if (!_handshakeCompleted) {
      _confirmCompleter!.complete(inner);
      return;
    }
    switch (inner.whichMessage()) {
      case WireEnvelope_Message.ping:
        await _sendEncryptedWireEnvelope(
          WireEnvelope(
            v: ConduitCrypto.protocolVersion,
            pong: Pong(
              nonce: inner.ping.nonce,
              tsMs: Int64(DateTime.now().millisecondsSinceEpoch),
            ),
          ),
        );
      case WireEnvelope_Message.pong:
        _missedHeartbeats = 0;
        final pong = inner.pong;
        final c = _pendingPongs.remove(pong.nonce);
        if (c != null && !c.isCompleted) c.complete();
        if (pong.serverNowMs > Int64.ZERO && !_serverTimeController.isClosed) {
          _serverTimeController.add(pong.serverNowMs.toInt());
        }
      case WireEnvelope_Message.protocolError:
        if (!_protocolErrorController.isClosed) {
          _protocolErrorController.add(inner.protocolError);
        }
      case WireEnvelope_Message.appPayload:
        final appEnv = AppEnvelope.fromBuffer(inner.appPayload);
        _dispatchAppEnvelope(appEnv);
      default:
        break;
    }
  }

  void _dispatchAppEnvelope(AppEnvelope appEnv) {
    switch (appEnv.whichBody()) {
      case AppEnvelope_Body.commandResult:
        final res = appEnv.commandResult;
        final c = pendingCommands.remove(res.cmdId);
        if (c != null && !c.isCompleted) {
          c.complete(res);
        }
      case AppEnvelope_Body.hostDelta:
        if (!_hostDeltaController.isClosed) {
          _hostDeltaController.add(appEnv.hostDelta);
        }
      case AppEnvelope_Body.sessionEvent:
        if (!_eventController.isClosed) {
          _eventController.add(appEnv.sessionEvent);
        }
      case AppEnvelope_Body.sessionSnapshot:
        if (!_snapshotController.isClosed) {
          _snapshotController.add(appEnv.sessionSnapshot);
        }
      case AppEnvelope_Body.replayComplete:
        if (!_replayCompleteController.isClosed) {
          _replayCompleteController.add(appEnv.replayComplete);
        }
      default:
        break;
    }
  }

  void _startHeartbeat() {
    _heartbeatTimer?.cancel();
    _missedHeartbeats = 0;
    final interval = Duration(
      milliseconds: _heartbeatIntervalMs.clamp(5000, 60000),
    );
    _heartbeatTimer = Timer.periodic(interval, (_) {
      unawaited(_sendPing());
    });
  }

  Future<void> _sendPing() async {
    if (!isConnected) return;
    _pingNonce += Int64.ONE;
    final nonce = _pingNonce;
    final completer = Completer<void>();
    completer.future.ignore();
    _pendingPongs[nonce] = completer;

    try {
      await _sendEncryptedWireEnvelope(
        WireEnvelope(
          v: ConduitCrypto.protocolVersion,
          ping: Ping(
            nonce: nonce,
            tsMs: Int64(DateTime.now().millisecondsSinceEpoch),
          ),
        ),
      );
      await completer.future.timeout(
        _viaRelay ? kRelayPongTimeout : kLanPongTimeout,
      );
    } catch (_) {
      _pendingPongs.remove(nonce);
      _missedHeartbeats++;
      if (_missedHeartbeats >= 2) {
        _handleDisconnect('心跳超时，正在重连');
      }
    }
  }

  int? _closeCode;
  int? get closeCode => _closeCode;
  Future<void>? _closing;
  Future<void> _closeTransport() async {
    final sub = _socketSub;
    final channel = _channel;
    _socketSub = null;
    _channel = null;
    final cancel = sub?.cancel().catchError((Object _) {});
    try {
      await channel?.sink.close();
    } catch (_) {}
    await cancel;
  }

  void _handleDisconnect(String reason) {
    if (_isClosed) return;
    _isClosed = true;
    _relay?.close();
    final dial = _dialing;
    if (dial != null && !dial.isCompleted) {
      dial.completeError(StateError(reason));
    }
    _closing = _closeTransport();
    _outbound.close();
    final confirm = _confirmCompleter;
    if (confirm != null && !confirm.isCompleted) {
      confirm.completeError(_upgrade);
    }
    _heartbeatTimer?.cancel();
    _heartbeatTimer = null;

    if (_handshakeCompleter != null && !_handshakeCompleter!.isCompleted) {
      _handshakeCompleter!.completeError(
        ConduitRpcException(
          code: ErrorCode.ERROR_CODE_INTERNAL,
          message: reason,
          retryable: true,
        ),
      );
    }
    for (final c in pendingCommands.values) {
      if (!c.isCompleted) {
        c.completeError(
          ConduitRpcException(
            code: ErrorCode.ERROR_CODE_INTERNAL,
            message: reason,
            retryable: true,
          ),
        );
      }
    }
    pendingCommands.clear();
    for (final c in _pendingPongs.values) {
      if (!c.isCompleted) c.completeError(StateError(reason));
    }
    _pendingPongs.clear();

    if (!_disconnectController.isClosed) {
      _disconnectController.add(reason);
    }
  }

  Future<void> dispose() async {
    _handleDisconnect('主动断开连接');
    await _closing;

    await _hostDeltaController.close();
    await _eventController.close();
    await _snapshotController.close();
    await _replayCompleteController.close();
    await _serverTimeController.close();
    await _protocolErrorController.close();
    await _disconnectController.close();
  }
}
