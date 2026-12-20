package access

import (
	"crypto/ed25519"
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	conduitwirev1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/relay/protocol"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

// Publish the ID before database access so revocation also finds handshakes.
func (s *SessionEngine) bindHandshake(conn *Conn, id string) {
	s.mu.Lock()
	conn.deviceID = id
	s.mu.Unlock()
}

func (s *SessionEngine) handlePair(conn *Conn, req *conduitwirev1.PairRequest) error {
	nowMs := time.Now().UnixMilli()
	fail := func(code conduitwirev1.ErrorCode, msg string) error {
		_ = conn.sendPlain(&conduitwirev1.WireEnvelope{
			V: ProtocolVersion,
			Message: &conduitwirev1.WireEnvelope_PairResponse{
				PairResponse: &conduitwirev1.PairResponse{
					Accepted: false,
					Error:    &conduitwirev1.ProtocolError{Code: code, Message: msg},
				},
			},
		})
		return errors.New(msg)
	}

	if conn.Source() == SourceRelay {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_FORBIDDEN, "pairing unavailable on relay")
	}
	if len(req.DeviceEd25519Pub) != ed25519.PublicKeySize || len(req.ClientX25519EphemeralPub) != 32 {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "invalid key length")
	}
	expectedDevID := store.DeriveID(req.DeviceEd25519Pub)
	if req.DeviceId != expectedDevID {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_UNAUTHORIZED, "device_id mismatch")
	}
	clientTranscript := BuildPairClientTranscript(s.hostID.HostID, req.DeviceId, req.DeviceEd25519Pub, req.ClientX25519EphemeralPub)
	if !ed25519.Verify(ed25519.PublicKey(req.DeviceEd25519Pub), clientTranscript, req.ClientSignature) {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_UNAUTHORIZED, "invalid client signature")
	}

	tickets, err := s.store.ListActivePairingTickets(nowMs)
	if err != nil {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_INTERNAL, "ticket lookup failed")
	}
	var matched *store.PairingTicketRecord
	for _, t := range tickets {
		if VerifyPairingProofHMAC(t.PairingSecret, clientTranscript, req.PairingProofHmac) {
			matched = t
			break
		}
	}
	if matched == nil {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_UNAUTHORIZED, "invalid or expired pairing ticket")
	}
	srvXPriv, err := GenerateX25519Key()
	if err != nil {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_INTERNAL, "x25519 keygen failed")
	}
	srvXPub := srvXPriv.PublicKey().Bytes()
	shared, err := ComputeX25519Shared(srvXPriv, req.ClientX25519EphemeralPub)
	if err != nil {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "invalid client x25519 key")
	}
	srvTranscript := BuildPairServerTranscript(clientTranscript, srvXPub)
	srvSig := ed25519.Sign(s.hostID.Ed25519Priv, srvTranscript)
	c2sKey, s2cKey, err := DeriveSessionKeys(shared, srvTranscript)
	if err != nil {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_INTERNAL, "key derivation failed")
	}
	cs, err := NewCipherSession(s.hostID.HostID, req.DeviceId, s2cKey, c2sKey)
	if err != nil {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_INTERNAL, "aead init failed")
	}

	s.bindHandshake(conn, req.DeviceId)
	if ok, err := s.store.ConsumePairingTicketAndUpsertDeviceWithLimit(conn.ctx, matched.TicketID, &store.Device{
		DeviceID:     req.DeviceId,
		DeviceName:   req.DeviceName,
		Platform:     req.Platform,
		Ed25519Pub:   ed25519.PublicKey(req.DeviceEd25519Pub),
		PairedAtMs:   nowMs,
		LastSeenAtMs: nowMs,
	}, protocol.MaxDevicesPerHost); errors.Is(err, store.ErrDeviceLimitReached) {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_FORBIDDEN, "已达到配对设备数量上限，请先运行 conduit devices -revoke <设备ID> 撤销一台不再使用的设备，然后重试。")
	} else if err != nil {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_INTERNAL, "save device failed")
	} else if !ok {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_CONFLICT, "ticket unavailable")
	}

	if relay := s.relay.Load(); relay != nil {
		relay.NotifyDevicesChanged()
	}
	conn.deviceName = req.DeviceName
	conn.cipher = cs

	resp := &conduitwirev1.PairResponse{Accepted: true, ServerX25519EphemeralPub: srvXPub, ServerSignature: srvSig}
	if !conn.confirm() {
		h := s.hostHello()
		resp.HostInfo = h.HostInfo
		resp.HostEpoch = h.HostEpoch
		resp.CurrentHostRev = h.CurrentHostRev
		resp.ServerNowMs = nowMs
		resp.SessionKeyId = ids.NewPrefixed("sk")
	}
	return conn.sendPlain(&conduitwirev1.WireEnvelope{V: ProtocolVersion, Message: &conduitwirev1.WireEnvelope_PairResponse{PairResponse: resp}})
}

func (s *SessionEngine) handleHello(conn *Conn, req *conduitwirev1.ClientHello) (string, uint64, error) {
	nowMs := time.Now().UnixMilli()
	fail := func(code conduitwirev1.ErrorCode, msg string) (string, uint64, error) {
		_ = conn.sendPlain(&conduitwirev1.WireEnvelope{
			V: ProtocolVersion,
			Message: &conduitwirev1.WireEnvelope_ServerHello{
				ServerHello: &conduitwirev1.ServerHello{
					Accepted:         false,
					ProtocolVersion:  ProtocolVersion,
					MinClientVersion: MinClientVersion,
					Error:            &conduitwirev1.ProtocolError{Code: code, Message: msg},
					ServerNowMs:      nowMs,
				},
			},
		})
		return "", 0, errors.New(msg)
	}

	// #363 #4: Reject protocol_version < 3 BEFORE key derivation with readable Chinese guidance!
	if req.ProtocolVersion < ProtocolVersion || !supportedClient(req.ClientVersion) {
		return fail(
			conduitwirev1.ErrorCode_ERROR_CODE_UPGRADE_REQUIRED,
			"网关已升级 v3，请更新 Conduit App（无需重新配对）",
		)
	}

	if f, ok := conn.frame.(*relayFrame); ok && conn.Source() == SourceRelay && f.ExpectedDeviceID != "" && req.DeviceId != f.ExpectedDeviceID {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_UNAUTHORIZED, "relay device mismatch")
	}
	s.bindHandshake(conn, req.DeviceId)
	dev, err := s.store.GetDevice(req.DeviceId)
	if err != nil || dev.RevokedAtMs > 0 {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_UNAUTHORIZED, "unknown or revoked device")
	}
	if math.Abs(float64(nowMs-req.TsMs)) > float64(MaxClockSkewMs) {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_UNAUTHORIZED, "clock skew too large")
	}

	usePlain := req.CipherSuite == conduitwirev1.CipherSuite_CIPHER_SUITE_NONE_LOOPBACK_DEV
	if !usePlain && req.CipherSuite != conduitwirev1.CipherSuite_CIPHER_SUITE_X25519_CHACHA20_POLY1305 {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "unsupported cipher suite")
	}
	if usePlain && !(conn.Source() == SourceLoopback && s.cfg.AllowInsecureLoopback) {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_FORBIDDEN, "insecure loopback dev mode not permitted")
	}

	clientTranscript := BuildHelloClientTranscript(
		s.hostID.HostID, req.DeviceId, req.ProtocolVersion, req.CipherSuite,
		req.ClientX25519EphemeralPub, req.ClientNonce, req.TsMs,
	)
	if !ed25519.Verify(dev.Ed25519Pub, clientTranscript, req.ClientSignature) {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_UNAUTHORIZED, "invalid client hello signature")
	}

	srvNonce, err := ids.RandomBytes(24)
	if err != nil {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_INTERNAL, "nonce gen failed")
	}

	var srvXPub []byte
	var cs *CipherSession
	if !usePlain {
		srvXPriv, err := GenerateX25519Key()
		if err != nil {
			return fail(conduitwirev1.ErrorCode_ERROR_CODE_INTERNAL, "x25519 gen failed")
		}
		srvXPub = srvXPriv.PublicKey().Bytes()
		shared, err := ComputeX25519Shared(srvXPriv, req.ClientX25519EphemeralPub)
		if err != nil {
			return fail(conduitwirev1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "invalid x25519 pubkey")
		}
		srvTranscript := BuildHelloServerTranscript(clientTranscript, srvXPub, srvNonce)
		c2sKey, s2cKey, err := DeriveSessionKeys(shared, srvTranscript)
		if err != nil {
			return fail(conduitwirev1.ErrorCode_ERROR_CODE_INTERNAL, "hkdf failed")
		}
		cs, err = NewCipherSession(s.hostID.HostID, req.DeviceId, s2cKey, c2sKey)
		if err != nil {
			return fail(conduitwirev1.ErrorCode_ERROR_CODE_INTERNAL, "aead init failed")
		}
	}

	srvTranscript := BuildHelloServerTranscript(clientTranscript, srvXPub, srvNonce)
	srvSig := ed25519.Sign(s.hostID.Ed25519Priv, srvTranscript)
	_ = s.store.TouchDevice(req.DeviceId, nowMs)

	conn.deviceName = dev.DeviceName
	conn.cipher = cs

	resp := s.baseHello()
	if !conn.confirm() {
		resp = s.hostHello()
		resp.MinClientVersion = MinClientVersion
	}
	resp.SelectedCipherSuite = req.CipherSuite
	resp.ServerX25519EphemeralPub = srvXPub
	resp.ServerNonce = srvNonce
	resp.ServerSignature = srvSig
	if err := conn.sendPlain(&conduitwirev1.WireEnvelope{V: ProtocolVersion, Message: &conduitwirev1.WireEnvelope_ServerHello{ServerHello: resp}}); err != nil {
		return "", 0, err
	}
	return req.HostEpoch, req.AfterHostRev, nil
}

func (c *Conn) confirm() bool {
	return c.cipher != nil && (c.Source() == SourceRelay || c.frame.Subprotocol() == SubprotocolConfirmV1)
}

func (s *SessionEngine) baseHello() *conduitwirev1.ServerHello {
	return &conduitwirev1.ServerHello{Accepted: true, ProtocolVersion: ProtocolVersion, SelectedCipherSuite: 1, SelectedEncoding: 1, HeartbeatIntervalMs: uint32(s.cfg.HeartbeatInterval.Milliseconds())}
}

func (s *SessionEngine) hostHello() *conduitwirev1.ServerHello {
	h := s.baseHello()
	h.MinClientVersion = MinClientVersion
	h.ServerNowMs = time.Now().UnixMilli()
	if s.handler != nil {
		h.HostInfo = s.handler.HostInfo()
		h.HostEpoch = s.handler.HostEpoch()
		h.CurrentHostRev = s.handler.CurrentHostRev()
	}
	return h
}

var mobileVersion = regexp.MustCompile("^conduit-mobile/(0|[1-9][0-9]*)[.](0|[1-9][0-9]*)[.](0|[1-9][0-9]*)(-[0-9A-Za-z-]+(?:[.][0-9A-Za-z-]+)*)?([+][0-9A-Za-z-]+(?:[.][0-9A-Za-z-]+)*)?$")

func supportedClient(value string) bool {
	m := mobileVersion.FindStringSubmatch(value)
	if m == nil {
		return false
	}
	if m[4] != "" {
		for _, part := range strings.Split(m[4][1:], ".") {
			if len(part) > 1 && part[0] == '0' && strings.Trim(part, "0123456789") == "" {
				return false
			}
		}
	}
	for i, component := range strings.Split(MinClientVersion, ".") {
		min, _ := strconv.Atoi(component)
		n, e := strconv.Atoi(m[i+1])
		if e != nil {
			return false
		}
		if n != min {
			return n > min
		}
	}
	return m[4] == ""
}
