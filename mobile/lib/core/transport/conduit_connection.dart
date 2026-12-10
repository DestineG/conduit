import 'dart:async';
import 'dart:typed_data';

import 'package:fixnum/fixnum.dart';
import 'package:uuid/uuid.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

import '../../gen/proto/conduit/v2/command.pb.dart';
import '../../gen/proto/conduit/v2/envelope.pb.dart';
import '../../gen/proto/conduit/v2/event.pb.dart';
import '../../gen/proto/conduit/v2/session.pb.dart';
import '../crypto/conduit_crypto.dart';
import '../storage/device_store.dart';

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

/// Result returned when pairing or reconnecting completes.
class HandshakeResult {
  const HandshakeResult({
    required this.hostInfo,
    required this.connectedUrl,
    required this.heartbeatIntervalMs,
    this.serverNowMs = 0,
    this.currentHostSeq = 0,
  });

  final HostInfo hostInfo;
  final String connectedUrl;
  final int heartbeatIntervalMs;
  final int serverNowMs;
  final int currentHostSeq;
}

/// Manages a single E2EE WebSocket connection to a Conduit Gateway (v2).
class ConduitConnection {
  ConduitConnection({
    WebSocketConnector? connector,
    this.clientVersion = 'conduit-mobile/2.0.0',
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

  final StreamController<SessionEvent> _eventController =
      StreamController<SessionEvent>.broadcast();
  final StreamController<SessionSnapshot> _snapshotController =
      StreamController<SessionSnapshot>.broadcast();
  final StreamController<HostEvent> _hostEventController =
      StreamController<HostEvent>.broadcast();
  final StreamController<int> _serverTimeController =
      StreamController<int>.broadcast();
  final StreamController<ReplayComplete> _replayCompleteController =
      StreamController<ReplayComplete>.broadcast();
  final StreamController<ProtocolError> _protocolErrorController =
      StreamController<ProtocolError>.broadcast();
  final StreamController<String> _disconnectController =
      StreamController<String>.broadcast();

  Stream<SessionEvent> get sessionEvents => _eventController.stream;
  Stream<SessionSnapshot> get sessionSnapshots => _snapshotController.stream;
  Stream<HostEvent> get hostEvents => _hostEventController.stream;
  Stream<int> get serverTimeUpdates => _serverTimeController.stream;
  Stream<ReplayComplete> get replayCompletes =>
      _replayCompleteController.stream;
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
      throw StateError('配对票据中没有可连接的端点地址');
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
      onTimeout: () => throw TimeoutException('配对握手超时'),
    );

    if (respEnv.whichMessage() == WireEnvelope_Message.protocolError) {
      throw StateError(
        '配对被拒绝: ${respEnv.protocolError.message}',
      );
    }
    if (respEnv.whichMessage() != WireEnvelope_Message.pairResponse) {
      throw StateError(
        '期望 PairResponse，实际收到 ${respEnv.whichMessage()}',
      );
    }

    final resp = respEnv.pairResponse;
    if (!resp.accepted) {
      final reason = resp.hasError() && resp.error.message.isNotEmpty
          ? resp.error.message
          : '配对未通过验证';
      throw StateError(reason);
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
      await close(notifyDisconnect: false);
      throw StateError('主机 Ed25519 签名校验失败，已中止连接');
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
      keyEpoch: 1,
    );
    _handshakeCompleted = true;
    _heartbeatIntervalMs = 15000;
    _startHeartbeat();

    return HandshakeResult(
      hostInfo: resp.hostInfo,
      connectedUrl: connectedUrl,
      heartbeatIntervalMs: _heartbeatIntervalMs,
      serverNowMs: resp.serverNowMs.toInt(),
      currentHostSeq: resp.currentHostSeq.toInt(),
    );
  }

  /// Connects to an already-paired [host] and executes `ClientHello` / `ServerHello`.
  Future<HandshakeResult> connectPaired({
    required PairedHost host,
    required DeviceIdentity identity,
    String? overrideUrl,
    Int64? afterHostSeq,
    Duration timeout = const Duration(seconds: 10),
  }) async {
    final urls = <String>[];
    if (overrideUrl != null && overrideUrl.trim().isNotEmpty) {
      urls.add(PairedHost.normalizeWsUrl(overrideUrl));
    }
    for (final url in host.candidateUrls()) {
      if (!urls.contains(url)) urls.add(url);
    }
    if (urls.isEmpty) {
      throw StateError('该主机没有可用的端点地址');
    }

    final connectedUrl = await _openFirstReachable(urls, timeout: timeout);

    final clientX25519 = await ConduitCrypto.generateX25519KeyPair();
    final clientX25519Pub =
        await ConduitCrypto.extractPublicKeyBytes(clientX25519);
    final clientNonce = ConduitCrypto.randomBytes(24);
    final tsMs = Int64(DateTime.now().millisecondsSinceEpoch);
    const cipherSuite = CipherSuite.CIPHER_SUITE_X25519_CHACHA20_POLY1305;

    final helloClientTranscript = ConduitCrypto.buildHelloClientTranscript(
      hostId: host.hostId,
      deviceId: identity.deviceId,
      protocolVersion: ConduitCrypto.protocolVersion,
      cipherSuite: cipherSuite.value,
      clientX25519Pub: clientX25519Pub,
      clientNonce: clientNonce,
      tsMs: tsMs,
    );
    final clientSig = await ConduitCrypto.ed25519Sign(
      keyPair: identity.keyPair,
      message: helloClientTranscript,
    );

    final reqEnv = WireEnvelope(
      v: ConduitCrypto.protocolVersion,
      traceId: _uuid.v4(),
      clientHello: ClientHello(
        protocolVersion: ConduitCrypto.protocolVersion,
        deviceId: identity.deviceId,
        clientVersion: clientVersion,
        preferredEncoding: WireEncoding.WIRE_ENCODING_PROTO_BINARY,
        cipherSuite: cipherSuite,
        clientX25519EphemeralPub: clientX25519Pub,
        clientNonce: clientNonce,
        tsMs: tsMs,
        clientSignature: clientSig,
        afterHostSeq: afterHostSeq ?? Int64.ZERO,
      ),
    );

    _handshakeCompleter = Completer<WireEnvelope>();
    _sendRawEnvelope(reqEnv);

    final respEnv = await _handshakeCompleter!.future.timeout(
      timeout,
      onTimeout: () => throw TimeoutException('认证握手超时'),
    );

    if (respEnv.whichMessage() == WireEnvelope_Message.protocolError) {
      throw StateError(
        '认证被拒绝: ${respEnv.protocolError.message}',
      );
    }
    if (respEnv.whichMessage() != WireEnvelope_Message.serverHello) {
      throw StateError(
        '期望 ServerHello，实际收到 ${respEnv.whichMessage()}',
      );
    }

    final resp = respEnv.serverHello;
    if (!resp.accepted) {
      final reason = resp.hasError() && resp.error.message.isNotEmpty
          ? resp.error.message
          : '设备认证失败，请重新配对';
      throw StateError(reason);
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
      await close(notifyDisconnect: false);
      throw StateError('主机签名校验失败，已中止连接');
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
      keyEpoch: 1,
    );
    _handshakeCompleted = true;
    _heartbeatIntervalMs =
        resp.heartbeatIntervalMs > 0 ? resp.heartbeatIntervalMs : 15000;
    _startHeartbeat();

    return HandshakeResult(
      hostInfo: resp.hostInfo,
      connectedUrl: connectedUrl,
      heartbeatIntervalMs: _heartbeatIntervalMs,
      serverNowMs: resp.serverNowMs.toInt(),
      currentHostSeq: resp.currentHostSeq.toInt(),
    );
  }

  /// Sends an encrypted [Command] and awaits its correlated [CommandResult].
  Future<CommandResult> sendCommand(
    Command command, {
    Duration timeout = const Duration(seconds: 20),
  }) async {
    if (!isConnected) {
      throw StateError('尚未连接到网关');
    }
    if (command.cmdId.isEmpty) {
      command.cmdId = _uuid.v4();
    }
    if (command.sentAtMs == Int64.ZERO) {
      command.sentAtMs = Int64(DateTime.now().millisecondsSinceEpoch);
    }

    final completer = Completer<CommandResult>();
    _pendingCommands[command.cmdId] = completer;

    final inner = WireEnvelope(
      v: ConduitCrypto.protocolVersion,
      traceId: command.cmdId,
      command: command,
    );

    try {
      await sendEncryptedEnvelope(inner);
      return await completer.future.timeout(
        timeout,
        onTimeout: () {
          _pendingCommands.remove(command.cmdId);
          throw TimeoutException('命令响应超时 (${command.whichBody()})');
        },
      );
    } catch (e) {
      _pendingCommands.remove(command.cmdId);
      rethrow;
    }
  }

  /// Sends a fire-and-forget `EventAck` for session and/or host_seq durability.
  Future<void> sendEventAck({
    String sessionId = '',
    Int64? ackedSeq,
    Int64? hostAckedSeq,
  }) async {
    if (!isConnected) return;
    final inner = WireEnvelope(
      v: ConduitCrypto.protocolVersion,
      eventAck: EventAck(
        sessionId: sessionId,
        ackedSeq: ackedSeq ?? Int64.ZERO,
        hostAckedSeq: hostAckedSeq ?? Int64.ZERO,
      ),
    );
    try {
      await sendEncryptedEnvelope(inner);
    } catch (_) {
      // Non-fatal observability ack.
    }
  }

  /// Probes connection health with a short-timeout `Ping` (used on foreground resume).
  Future<bool> probeLiveness({Duration timeout = const Duration(seconds: 2)}) async {
    if (!isConnected) return false;
    _pingNonce += Int64.ONE;
    final nonce = _pingNonce;
    final completer = Completer<void>();
    _pendingPongs[nonce] = completer;

    try {
      await sendEncryptedEnvelope(
        WireEnvelope(
          v: ConduitCrypto.protocolVersion,
          ping: Ping(
            nonce: nonce,
            tsMs: Int64(DateTime.now().millisecondsSinceEpoch),
          ),
        ),
      );
      await completer.future.timeout(timeout);
      _missedHeartbeats = 0;
      return true;
    } catch (_) {
      _pendingPongs.remove(nonce);
      return false;
    }
  }

  /// Serializes, encrypts, and sends an inner [WireEnvelope] in strict counter order.
  Future<void> sendEncryptedEnvelope(WireEnvelope inner) {
    final future = _sendQueue.then((_) async {
      if (!isConnected || _channel == null || _cipher == null) {
        throw StateError('连接已关闭');
      }
      final plaintext = inner.writeToBuffer();
      final sealed = await _cipher!.encryptClientToServer(plaintext);
      final outer = WireEnvelope(
        v: ConduitCrypto.protocolVersion,
        traceId: inner.traceId,
        encryptedFrame: EncryptedFrame(
          keyEpoch: sealed.keyEpoch,
          counter: sealed.counter,
          ciphertext: sealed.ciphertext,
        ),
      );
      _channel!.sink.add(outer.writeToBuffer());
    });
    _sendQueue = future.catchError((_) {});
    return future;
  }

  Future<String> _openFirstReachable(
    List<String> urls, {
    required Duration timeout,
  }) async {
    Object? lastError;
    for (final url in urls) {
      try {
        final uri = Uri.parse(url);
        final channel = await _connector(uri).timeout(timeout);
        _channel = channel;
        _listenSocket(channel);
        return url;
      } catch (e) {
        lastError = e;
      }
    }
    throw StateError('无法连接到网关 (${urls.join(', ')}): $lastError');
  }

  void _sendRawEnvelope(WireEnvelope env) {
    final ch = _channel;
    if (ch == null || _isClosed) {
      throw StateError('WebSocket 未连接');
    }
    ch.sink.add(env.writeToBuffer());
  }

  void _listenSocket(WebSocketChannel channel) {
    _socketSub = channel.stream.listen(
      (dynamic raw) {
        _recvQueue = _recvQueue.then((_) => _handleRawFrame(raw)).catchError(
          (Object err) {
            _handleFatalError('帧处理异常: $err');
          },
        );
      },
      onError: (Object err) {
        _handleFatalError('连接异常: $err');
      },
      onDone: () {
        _handleFatalError('连接已断开');
      },
      cancelOnError: true,
    );
  }

  Future<void> _handleRawFrame(dynamic raw) async {
    if (_isClosed) return;
    final Uint8List bytes;
    if (raw is Uint8List) {
      bytes = raw;
    } else if (raw is List<int>) {
      bytes = Uint8List.fromList(raw);
    } else {
      throw FormatException('收到非二进制 WebSocket 帧: ${raw.runtimeType}');
    }

    final outer = WireEnvelope.fromBuffer(bytes);
    _missedHeartbeats = 0;

    if (!_handshakeCompleted) {
      final completer = _handshakeCompleter;
      _handshakeCompleter = null;
      if (completer != null && !completer.isCompleted) {
        completer.complete(outer);
      }
      return;
    }

    if (outer.whichMessage() != WireEnvelope_Message.encryptedFrame) {
      if (outer.whichMessage() == WireEnvelope_Message.protocolError) {
        _protocolErrorController.add(outer.protocolError);
        return;
      }
      throw StateError(
        '握手完成后拒绝明文帧: ${outer.whichMessage()}',
      );
    }

    final frame = outer.encryptedFrame;
    final plaintext = await _cipher!.decryptServerToClient(
      frameKeyEpoch: frame.keyEpoch,
      counter: frame.counter,
      ciphertext: frame.ciphertext,
    );
    final inner = WireEnvelope.fromBuffer(plaintext);
    _dispatchInnerEnvelope(inner);
  }

  void _dispatchInnerEnvelope(WireEnvelope env) {
    switch (env.whichMessage()) {
      case WireEnvelope_Message.ping:
        final ping = env.ping;
        unawaited(
          sendEncryptedEnvelope(
            WireEnvelope(
              v: ConduitCrypto.protocolVersion,
              pong: Pong(
                nonce: ping.nonce,
                tsMs: Int64(DateTime.now().millisecondsSinceEpoch),
              ),
            ),
          ).catchError((_) {}),
        );
      case WireEnvelope_Message.pong:
        final pong = env.pong;
        _missedHeartbeats = 0;
        if (pong.serverNowMs > Int64.ZERO && !_serverTimeController.isClosed) {
          _serverTimeController.add(pong.serverNowMs.toInt());
        }
        final c = _pendingPongs.remove(pong.nonce);
        if (c != null && !c.isCompleted) {
          c.complete();
        }
      case WireEnvelope_Message.commandResult:
        final res = env.commandResult;
        final c = _pendingCommands.remove(res.cmdId);
        if (c != null && !c.isCompleted) {
          c.complete(res);
        }
      case WireEnvelope_Message.sessionEvent:
        _eventController.add(env.sessionEvent);
      case WireEnvelope_Message.sessionSnapshot:
        _snapshotController.add(env.sessionSnapshot);
      case WireEnvelope_Message.hostEvent:
        _hostEventController.add(env.hostEvent);
      case WireEnvelope_Message.replayComplete:
        _replayCompleteController.add(env.replayComplete);
      case WireEnvelope_Message.protocolError:
        _protocolErrorController.add(env.protocolError);
      default:
        break;
    }
  }

  void _startHeartbeat() {
    _heartbeatTimer?.cancel();
    _missedHeartbeats = 0;
    _heartbeatTimer = Timer.periodic(
      Duration(milliseconds: _heartbeatIntervalMs),
      (_) async {
        if (!isConnected) return;
        _missedHeartbeats++;
        if (_missedHeartbeats > 2) {
          _handleFatalError('心跳超时（连续 2 次未收到响应）');
          return;
        }
        _pingNonce += Int64.ONE;
        final nonce = _pingNonce;
        try {
          await sendEncryptedEnvelope(
            WireEnvelope(
              v: ConduitCrypto.protocolVersion,
              ping: Ping(
                nonce: nonce,
                tsMs: Int64(DateTime.now().millisecondsSinceEpoch),
              ),
            ),
          );
        } catch (e) {
          _handleFatalError('心跳发送失败: $e');
        }
      },
    );
  }

  void _handleFatalError(String reason) {
    if (_isClosed) return;
    _isClosed = true;
    _handshakeCompleted = false;
    _heartbeatTimer?.cancel();
    _socketSub?.cancel();
    try {
      _channel?.sink.close();
    } catch (_) {}

    if (_handshakeCompleter != null && !_handshakeCompleter!.isCompleted) {
      _handshakeCompleter!.completeError(StateError(reason));
    }
    for (final c in _pendingCommands.values) {
      if (!c.isCompleted) {
        c.completeError(StateError(reason));
      }
    }
    _pendingCommands.clear();
    for (final c in _pendingPongs.values) {
      if (!c.isCompleted) {
        c.completeError(StateError(reason));
      }
    }
    _pendingPongs.clear();

    if (!_disconnectController.isClosed) {
      _disconnectController.add(reason);
    }
  }

  Future<void> close({bool notifyDisconnect = false}) async {
    if (_isClosed) return;
    _isClosed = true;
    _handshakeCompleted = false;
    _heartbeatTimer?.cancel();
    await _socketSub?.cancel();
    try {
      await _channel?.sink.close();
    } catch (_) {}

    for (final c in _pendingCommands.values) {
      if (!c.isCompleted) {
        c.completeError(StateError('连接已主动关闭'));
      }
    }
    _pendingCommands.clear();
    for (final c in _pendingPongs.values) {
      if (!c.isCompleted) {
        c.completeError(StateError('连接已主动关闭'));
      }
    }
    _pendingPongs.clear();

    if (notifyDisconnect && !_disconnectController.isClosed) {
      _disconnectController.add('已断开连接');
    }
  }

  Future<void> dispose() async {
    await close(notifyDisconnect: false);
    await _eventController.close();
    await _snapshotController.close();
    await _hostEventController.close();
    await _serverTimeController.close();
    await _replayCompleteController.close();
    await _protocolErrorController.close();
    await _disconnectController.close();
  }
}
