part of 'conduit_connection.dart';

const _confirmProtocol = 'conduit.confirm.v1';
const _upgrade = ConduitRpcException(
  code: ErrorCode.ERROR_CODE_UPGRADE_REQUIRED,
  message: '无法验证加密握手确认，请升级网关以支持 conduit.confirm.v1',
);

extension _HandshakeSession on ConduitConnection {
  Future<String> _openFirstReachable(
    List<String> urls,
    List<HostEndpoint> endpoints, {
    required Duration timeout,
  }) async {
    Object? lastError;
    final perAttempt = Duration(
      milliseconds: (timeout.inMilliseconds / urls.length)
          .clamp(2500, 6000)
          .toInt(),
    );
    for (final rawUrl in urls) {
      final matches = endpoints.where(
        (ep) => PairedHost.normalizeWsUrl(ep.url) == rawUrl,
      );
      _kind = matches.any((ep) => ep.kind == EndpointKind.ENDPOINT_KIND_RELAY)
          ? EndpointKind.ENDPOINT_KIND_RELAY
          : matches.firstOrNull?.kind ?? EndpointKind.ENDPOINT_KIND_LAN;
      final mandatory =
          requireEncryptedConfirmation ||
          _kind == EndpointKind.ENDPOINT_KIND_RELAY;
      try {
        final uri = Uri.parse(rawUrl);
        final channel =
            await (connector?.call(uri) ??
                    ConduitConnection._defaultConnector(
                      uri,
                      mandatory || offerConfirmation,
                    ))
                .timeout(perAttempt);
        _channel = channel;
        _needsConfirmation = channel.protocol == _confirmProtocol;
        if (mandatory && !_needsConfirmation) throw _upgrade;
        _socketSub = channel.stream.listen(
          _receive,
          onError: (Object err) => _handleDisconnect('连接异常: $err'),
          onDone: () => _handleDisconnect('连接已关闭'),
        );
        return rawUrl;
      } catch (e) {
        if (mandatory) throw _upgrade;
        lastError = e;
      }
    }
    throw ConduitRpcException(
      code: ErrorCode.ERROR_CODE_TIMEOUT,
      message: '无法连接到主机: ${lastError ?? "所有端点均不可达"}',
      retryable: true,
    );
  }

  /// Connects to the first reachable endpoint in [ticket] (or [overrideUrl])
  /// and executes the `PairRequest` / `PairResponse` E2EE handshake.
  Future<HandshakeResult> _connectAndPair({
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

    final connectedUrl = await _openFirstReachable(
      urls,
      ticket.endpoints,
      timeout: timeout,
    );

    final clientX25519 = await ConduitCrypto.generateX25519KeyPair();
    final clientX25519Pub = await ConduitCrypto.extractPublicKeyBytes(
      clientX25519,
    );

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
      traceId: ConduitConnection._uuid.v4(),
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
    _handshakeCompleter!.future.ignore();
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
    return _finishHandshake(
      connectedUrl,
      timeout,
      resp.hostInfo,
      resp.hostEpoch,
      resp.serverNowMs,
      resp.currentHostRev,
    );
  }

  /// Connects to an already-paired [host] using `ClientHello` / `ServerHello`.
  Future<HandshakeResult> _connectPaired({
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

    final connectedUrl = await _openFirstReachable(
      urls,
      host.endpoints,
      timeout: timeout,
    );

    final clientX25519 = await ConduitCrypto.generateX25519KeyPair();
    final clientX25519Pub = await ConduitCrypto.extractPublicKeyBytes(
      clientX25519,
    );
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
      traceId: ConduitConnection._uuid.v4(),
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
    _handshakeCompleter!.future.ignore();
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
    return _finishHandshake(
      connectedUrl,
      timeout,
      resp.hostInfo,
      resp.hostEpoch,
      resp.serverNowMs,
      resp.currentHostRev,
      resp.heartbeatIntervalMs,
    );
  }

  Future<HandshakeResult> _finishHandshake(
    String url,
    Duration timeout,
    HostInfo info,
    String epoch,
    Int64 now,
    Int64 rev, [
    int heartbeat = 0,
  ]) async {
    var bootId = '';
    if (_isClosed) throw _upgrade;
    if (_needsConfirmation) {
      final confirmation = _confirmCompleter = Completer<WireEnvelope>();
      _socketSub!.resume();
      final inner = await confirmation.future.timeout(
        timeout,
        onTimeout: () => throw _upgrade,
      );
      final hello = inner.serverHello;
      final match = RegExp(r'^boot\.([a-fA-F0-9]+)$').firstMatch(inner.traceId);
      if (!inner.hasServerHello() ||
          !hello.accepted ||
          hello.protocolVersion != ConduitCrypto.protocolVersion ||
          hello.selectedEncoding.value != 1 ||
          hello.selectedCipherSuite.value != 1 ||
          hello.hostInfo.hostId != _cipher!.hostId ||
          hello.hostEpoch.trim().isEmpty ||
          hello.hostEpoch != hello.hostInfo.hostEpoch ||
          match == null ||
          _isClosed) {
        throw _upgrade;
      }
      bootId = match[1]!;
      info = hello.hostInfo;
      epoch = hello.hostEpoch;
      now = hello.serverNowMs;
      rev = hello.currentHostRev;
      heartbeat = hello.heartbeatIntervalMs;
    } else {
      // The legacy signature authenticates the key exchange only.
      info = info.deepCopy()..endpoints.clear();
    }
    if (heartbeat > 0) _heartbeatIntervalMs = heartbeat;
    _handshakeCompleted = true;
    _startHeartbeat();
    _socketSub!.resume();
    return HandshakeResult(
      hostInfo: info,
      connectedUrl: url,
      heartbeatIntervalMs: _heartbeatIntervalMs,
      hostEpoch: epoch.isEmpty ? info.hostEpoch : epoch,
      serverNowMs: now.toInt(),
      currentHostRev: rev.toInt(),
      bootId: bootId,
      activeEndpointKind: activeEndpointKind,
    );
  }
}
