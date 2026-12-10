import 'dart:async';
import 'dart:typed_data';

import 'package:fixnum/fixnum.dart';
import 'package:uuid/uuid.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

import '../../gen/proto/conduit/v3/app.pb.dart';
import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/event.pb.dart';
import '../../gen/proto/conduit/wire/v1/wire.pb.dart';
import '../crypto/conduit_crypto.dart';
import '../storage/device_store.dart';
import 'rpc_exception.dart';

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
  });

  final HostInfo hostInfo;
  final String connectedUrl;
  final int heartbeatIntervalMs;
  final int serverNowMs;
  final String hostEpoch;
  final int currentHostRev;
}

/// Manages a single E2EE WebSocket connection to a Conduit v3 Gateway over
/// `conduit.wire.v1`, exchanging `conduit.v3.AppEnvelope` inside
/// `WireEnvelope.appPayload` (tag 30) wrapped in `EncryptedFrame`.
class ConduitConnection {
  ConduitConnection({
    WebSocketConnector? connector,
    this.clientVersion = 'conduit-mobile/3.0.0',
  }) : _connector = connector ?? _defaultConnector;

  static Future<WebSocketChannel> _defaultConnector(Uri uri) async {
    final channel = WebSocketChannel.connect(uri);
    await channel.ready;
    return channel;
  }

  static const _uuid = Uuid();

  final WebSocketConnector _connector;
  final String clientVersion;

  WebSocketChannel? _channel;
  StreamSubscription<dynamic>? _socketSub;
  FrameCipher? _cipher;
  bool _isClosed = false;
  bool _handshakeCompleted = false;

  Completer<WireEnvelope>? _handshakeCompleter;
  final Map<String, Completer<CommandResult>> _pendingCommands = {};
  final Map<Int64, Completer<void>> _pendingPongs = {};

  Future<void> _sendQueue = Future.value();
  Future<void> _recvQueue = Future.value();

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

  bool get isConnected => !_isClosed && _handshakeCompleted && _cipher != null;

  /// Connects to the first reachable endpoint in [ticket] (or [overrideUrl])
  /// and executes the `PairRequest` / `PairResponse` E2EE handshake.
  Future<HandshakeResult> connectAndPair({
    required PairingTicket ticket,
    required DeviceIdentity identity,
    String? overrideUrl,
    Duration timeout = const Duration(seconds: 12),
  }) async {
    final urls = <String>[];
    if (overrideUrl != null && overrideUrl.trim().isNotEmpty) {
      urls.add(PairedHost.normalizeWsUrl(overrideUrl));
    }
    final sorted = List<HostEndpoint>.from(ticket.endpoints)
      ..sort((a, b) => a.priority.compareTo(b.priority));
    for (final ep in sorted) {
      final url = PairedHost.normalizeWsUrl(ep.url);
      if (url.isNotEmpty && !urls.contains(url)) {
        urls.add(url);
      }
    }
    if (urls.isEmpty) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_INVALID_ARGUMENT,
        message: '配对票据中没有可连接的端点地址',
      );
    }

    final connectedUrl = await _openFirstReachable(urls, timeout: timeout);

    final clientX25519 = await ConduitCrypto.generateX25519KeyPair();
    final clientX25519Pub =
        await ConduitCrypto.extractPublicKeyBytes(clientX25519);

    final pairClientTranscript = ConduitCrypto.buildPairClientTranscript(
      hostId: ticket.hostId,
      deviceId: identity.deviceId,
      deviceEd25519Pub: identity.publicKeyBytes,
      clientX25519Pub: clientX25519Pub,
    );
    final proofHmac = await ConduitCrypto.computePairingProofHmac(
      pairingSecret: ticket.pairingSecret,
      pairClientTranscript: pairClientTranscript,
    );
    final clientSig = await ConduitCrypto.ed25519Sign(
      keyPair: identity.keyPair,
      message: pairClientTranscript,
    );

    final reqEnv = WireEnvelope(
      v: ConduitCrypto.protocolVersion,
      traceId: _uuid.v4(),
      pairRequest: PairRequest(
        deviceId: identity.deviceId,
        deviceName: identity.deviceName,
        platform: identity.platform,
        deviceEd25519Pub: identity.publicKeyBytes,
        clientX25519EphemeralPub: clientX25519Pub,
        pairingProofHmac: proofHmac,
        clientSignature: clientSig,
      ),
    );

    _handshakeCompleter = Completer<WireEnvelope>();
    _sendRawEnvelope(reqEnv);

    final respEnv = await _handshakeCompleter!.future.timeout(
      timeout,
      onTimeout: () => throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_TIMEOUT,
        message: '配对握手超时',
        retryable: true,
      ),
    );

    if (respEnv.whichMessage() == WireEnvelope_Message.protocolError) {
      throw ConduitRpcException.fromProtocolError(
        respEnv.protocolError,
        fallbackMessage: '配对被拒绝',
      );
    }
    if (respEnv.whichMessage() != WireEnvelope_Message.pairResponse) {
      throw ConduitRpcException(
        code: ErrorCode.ERROR_CODE_INTERNAL,
        message: '期望 PairResponse，实际收到 ${respEnv.whichMessage()}',
      );
    }

    final resp = respEnv.pairResponse;
    if (!resp.accepted) {
      throw ConduitRpcException.fromProtocolError(
        resp.hasError() ? resp.error : null,
        fallbackMessage: '配对未通过验证',
      );
    }

    final pairServerTranscript = ConduitCrypto.buildPairServerTranscript(
      pairClientTranscript: pairClientTranscript,
      serverX25519Pub: resp.serverX25519EphemeralPub,
    );
    final validSig = await ConduitCrypto.ed25519Verify(
      publicKeyBytes: ticket.hostEd25519Pub,
      message: pairServerTranscript,
      signatureBytes: resp.serverSignature,
    );
    if (!validSig) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_UNAUTHORIZED,
        message: '主机 PairResponse 签名校验失败，已中止连接',
      );
    }

    final keys = await ConduitCrypto.deriveSessionKeys(
      myEphemeralKeyPair: clientX25519,
      peerEphemeralPublicKey: resp.serverX25519EphemeralPub,
      serverTranscript: pairServerTranscript,
    );
    _cipher = FrameCipher(
      keys: keys,
      hostId: ticket.hostId,
      deviceId: identity.deviceId,
    );
    _handshakeCompleted = true;
    _startHeartbeat();

    final hostEpoch = resp.hostEpoch.isNotEmpty
        ? resp.hostEpoch
        : resp.hostInfo.hostEpoch;
    return HandshakeResult(
      hostInfo: resp.hostInfo,
      connectedUrl: connectedUrl,
      heartbeatIntervalMs: _heartbeatIntervalMs,
      serverNowMs: resp.serverNowMs.toInt(),
      hostEpoch: hostEpoch,
      currentHostRev: resp.currentHostRev.toInt(),
    );
  }

  /// Connects to an already-paired [host] using `ClientHello` / `ServerHello`.
  Future<HandshakeResult> connectPaired({
    required PairedHost host,
    required DeviceIdentity identity,
    String? overrideUrl,
    String hostEpoch = '',
    Int64? afterHostRev,
    Duration timeout = const Duration(seconds: 12),
  }) async {
    final urls = <String>[];
    if (overrideUrl != null && overrideUrl.trim().isNotEmpty) {
      urls.add(PairedHost.normalizeWsUrl(overrideUrl));
    }
    for (final u in host.candidateUrls()) {
      if (!urls.contains(u)) urls.add(u);
    }
    if (urls.isEmpty) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_INVALID_ARGUMENT,
        message: '没有可用的主机连接地址',
      );
    }

    final connectedUrl = await _openFirstReachable(urls, timeout: timeout);

    final clientX25519 = await ConduitCrypto.generateX25519KeyPair();
    final clientX25519Pub =
        await ConduitCrypto.extractPublicKeyBytes(clientX25519);
    final clientNonce = ConduitCrypto.randomBytes(24);
    final tsMs = Int64(DateTime.now().millisecondsSinceEpoch);

    final helloClientTranscript = ConduitCrypto.buildHelloClientTranscript(
      hostId: host.hostId,
      deviceId: identity.deviceId,
      protocolVersion: ConduitCrypto.protocolVersion,
      cipherSuite: CipherSuite.CIPHER_SUITE_X25519_CHACHA20_POLY1305.value,
      clientX25519Pub: clientX25519Pub,
      clientNonce: clientNonce,
      tsMs: tsMs,
    );
    final clientSig = await ConduitCrypto.ed25519Sign(
      keyPair: identity.keyPair,
      message: helloClientTranscript,
    );

    final helloEnv = WireEnvelope(
      v: ConduitCrypto.protocolVersion,
      traceId: _uuid.v4(),
      clientHello: ClientHello(
        protocolVersion: ConduitCrypto.protocolVersion,
        deviceId: identity.deviceId,
        clientVersion: clientVersion,
        preferredEncoding: WireEncoding.WIRE_ENCODING_PROTO_BINARY,
        cipherSuite: CipherSuite.CIPHER_SUITE_X25519_CHACHA20_POLY1305,
        clientX25519EphemeralPub: clientX25519Pub,
        clientNonce: clientNonce,
        tsMs: tsMs,
        clientSignature: clientSig,
        afterHostRev: afterHostRev ?? Int64.ZERO,
        hostEpoch: hostEpoch,
      ),
    );

    _handshakeCompleter = Completer<WireEnvelope>();
    _sendRawEnvelope(helloEnv);

    final respEnv = await _handshakeCompleter!.future.timeout(
      timeout,
      onTimeout: () => throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_TIMEOUT,
        message: '主机认证握手超时',
        retryable: true,
      ),
    );

    if (respEnv.whichMessage() == WireEnvelope_Message.protocolError) {
      throw ConduitRpcException.fromProtocolError(
        respEnv.protocolError,
        fallbackMessage: '认证被拒绝',
      );
    }
    if (respEnv.whichMessage() != WireEnvelope_Message.serverHello) {
      throw ConduitRpcException(
        code: ErrorCode.ERROR_CODE_INTERNAL,
        message: '期望 ServerHello，实际收到 ${respEnv.whichMessage()}',
      );
    }

    final resp = respEnv.serverHello;
    if (!resp.accepted) {
      throw ConduitRpcException.fromProtocolError(
        resp.hasError() ? resp.error : null,
        fallbackMessage: '主机拒绝认证',
      );
    }

    final helloServerTranscript = ConduitCrypto.buildHelloServerTranscript(
      helloClientTranscript: helloClientTranscript,
      serverX25519Pub: resp.serverX25519EphemeralPub,
      serverNonce: resp.serverNonce,
    );
    final validSig = await ConduitCrypto.ed25519Verify(
      publicKeyBytes: host.hostEd25519Pub,
      message: helloServerTranscript,
      signatureBytes: resp.serverSignature,
    );
    if (!validSig) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_UNAUTHORIZED,
        message: '主机 ServerHello 签名校验失败，已中止连接',
      );
    }

    final keys = await ConduitCrypto.deriveSessionKeys(
      myEphemeralKeyPair: clientX25519,
      peerEphemeralPublicKey: resp.serverX25519EphemeralPub,
      serverTranscript: helloServerTranscript,
    );
    _cipher = FrameCipher(
      keys: keys,
      hostId: host.hostId,
      deviceId: identity.deviceId,
    );
    if (resp.heartbeatIntervalMs > 0) {
      _heartbeatIntervalMs = resp.heartbeatIntervalMs;
    }
    _handshakeCompleted = true;
    _startHeartbeat();

    final resolvedEpoch = resp.hostEpoch.isNotEmpty
        ? resp.hostEpoch
        : resp.hostInfo.hostEpoch;
    return HandshakeResult(
      hostInfo: resp.hostInfo,
      connectedUrl: connectedUrl,
      heartbeatIntervalMs: _heartbeatIntervalMs,
      serverNowMs: resp.serverNowMs.toInt(),
      hostEpoch: resolvedEpoch,
      currentHostRev: resp.currentHostRev.toInt(),
    );
  }

  /// Sends a `HostResume` frame to start or resume the durable `(host_epoch, after_rev)`
  /// host projection delta stream.
  Future<void> sendHostResume({
    required String hostEpoch,
    required Int64 afterRev,
    bool includeArchived = true,
  }) async {
    if (!isConnected) return;
    await _sendAppEnvelope(
      AppEnvelope(
        hostResume: HostResume(
          hostEpoch: hostEpoch,
          afterRev: afterRev,
          includeArchived: includeArchived,
        ),
      ),
    );
  }

  /// Sends an encrypted `Command` inside `AppEnvelope` and awaits its correlated `CommandResult`.
  Future<CommandResult> sendCommand(
    Command command, {
    Duration timeout = const Duration(seconds: 25),
  }) async {
    if (!isConnected) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_INTERNAL,
        message: '尚未连接到主机',
        retryable: true,
      );
    }
    if (command.cmdId.isEmpty) {
      command.cmdId = _uuid.v4();
    }
    if (command.sentAtMs == Int64.ZERO) {
      command.sentAtMs = Int64(DateTime.now().millisecondsSinceEpoch);
    }

    final completer = Completer<CommandResult>();
    _pendingCommands[command.cmdId] = completer;

    try {
      await _sendAppEnvelope(AppEnvelope(command: command));
      return await completer.future.timeout(
        timeout,
        onTimeout: () {
          _pendingCommands.remove(command.cmdId);
          throw const ConduitRpcException(
            code: ErrorCode.ERROR_CODE_TIMEOUT,
            message: '指令响应超时',
            retryable: true,
          );
        },
      );
    } catch (_) {
      _pendingCommands.remove(command.cmdId);
      rethrow;
    }
  }

  /// Sends [command] and throws a typed [ConduitRpcException] if `!res.ok`.
  Future<CommandResult> sendCommandOrThrow(
    Command command, {
    Duration timeout = const Duration(seconds: 25),
    String fallbackError = '操作失败',
  }) async {
    final res = await sendCommand(command, timeout: timeout);
    if (!res.ok) {
      throw ConduitRpcException.fromProtocolError(
        res.hasError() ? res.error : null,
        fallbackMessage: fallbackError,
      );
    }
    return res;
  }

  /// Sends an encrypted `EventAck` for session seq and/or host projection rev.
  Future<void> sendEventAck({
    String sessionId = '',
    Int64? ackedSeq,
    String hostEpoch = '',
    Int64? hostAckedRev,
  }) async {
    if (!isConnected) return;
    await _sendAppEnvelope(
      AppEnvelope(
        eventAck: EventAck(
          sessionId: sessionId,
          ackedSeq: ackedSeq ?? Int64.ZERO,
          hostEpoch: hostEpoch,
          hostAckedRev: hostAckedRev ?? Int64.ZERO,
        ),
      ),
    );
  }

  Future<String> _openFirstReachable(
    List<String> urls, {
    required Duration timeout,
  }) async {
    Object? lastError;
    final perAttempt = Duration(
      milliseconds: (timeout.inMilliseconds / urls.length).clamp(2500, 6000).toInt(),
    );
    for (final rawUrl in urls) {
      try {
        final uri = Uri.parse(rawUrl);
        final channel = await _connector(uri).timeout(perAttempt);
        _channel = channel;
        _socketSub = channel.stream.listen(
          (dynamic raw) {
            _recvQueue = _recvQueue
                .then((_) => _handleIncomingFrame(raw))
                .catchError((Object err) {
              _handleDisconnect('帧处理失败: $err');
            });
          },
          onError: (Object err) => _handleDisconnect('连接异常: $err'),
          onDone: () => _handleDisconnect('连接已关闭'),
          cancelOnError: false,
        );
        return rawUrl;
      } catch (e) {
        lastError = e;
      }
    }
    throw ConduitRpcException(
      code: ErrorCode.ERROR_CODE_TIMEOUT,
      message: '无法连接到主机: ${lastError ?? "所有端点均不可达"}',
      retryable: true,
    );
  }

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

  Future<void> _sendAppEnvelope(AppEnvelope appEnv) {
    final inner = WireEnvelope(
      v: ConduitCrypto.protocolVersion,
      traceId: _uuid.v4(),
      appPayload: appEnv.writeToBuffer(),
    );
    return _sendEncryptedWireEnvelope(inner);
  }

  Future<void> _sendEncryptedWireEnvelope(WireEnvelope inner) {
    final op = _sendQueue.then((_) async {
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
    });
    _sendQueue = op.catchError((_) {});
    return op;
  }

  Future<void> _handleIncomingFrame(dynamic raw) async {
    if (_isClosed) return;
    final Uint8List bytes;
    if (raw is Uint8List) {
      bytes = raw;
    } else if (raw is List<int>) {
      bytes = Uint8List.fromList(raw);
    } else {
      return;
    }

    final outer = WireEnvelope.fromBuffer(bytes);
    if (!_handshakeCompleted) {
      final hc = _handshakeCompleter;
      if (hc != null && !hc.isCompleted) {
        hc.complete(outer);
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
        final c = _pendingCommands.remove(res.cmdId);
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
      await completer.future.timeout(const Duration(seconds: 6));
    } catch (_) {
      _pendingPongs.remove(nonce);
      _missedHeartbeats++;
      if (_missedHeartbeats >= 2) {
        _handleDisconnect('心跳超时，正在重连');
      }
    }
  }

  void _handleDisconnect(String reason) {
    if (_isClosed) return;
    _isClosed = true;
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
    for (final c in _pendingCommands.values) {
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
    _pendingCommands.clear();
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
    await _socketSub?.cancel();
    _socketSub = null;
    try {
      await _channel?.sink.close();
    } catch (_) {}
    _channel = null;

    await _hostDeltaController.close();
    await _eventController.close();
    await _snapshotController.close();
    await _replayCompleteController.close();
    await _serverTimeController.close();
    await _protocolErrorController.close();
    await _disconnectController.close();
  }
}
