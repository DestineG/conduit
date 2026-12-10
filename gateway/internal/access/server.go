package access

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"log"
	"math"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	conduitwirev1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/proto"
)

const maxConcurrentAppFramesPerConn = 32

// AppHandler bridges authenticated wire connections to the business API layer.
// access NEVER imports conduit.v3 or business packages.
type AppHandler interface {
	HostInfo() *conduitwirev1.HostInfo
	HostEpoch() string
	CurrentHostRev() uint64
	OnAuthenticated(conn *Conn, clientEpoch string, afterHostRev uint64)
	HandleAppPayload(ctx context.Context, conn *Conn, payload []byte)
	OnDisconnect(conn *Conn)
}

type ServerConfig struct {
	Addr                  string
	AllowInsecureLoopback bool
	HeartbeatInterval     time.Duration
	Logger                *log.Logger
}

type Server struct {
	cfg     ServerConfig
	store   *store.Store
	hostID  *store.HostIdentity
	handler AppHandler
	logger  *log.Logger

	upgrader websocket.Upgrader
	mux      *http.ServeMux
	httpSrv  *http.Server

	connsMu sync.RWMutex
	conns   map[string]*Conn
}

func NewServer(cfg ServerConfig, st *store.Store, hostIdentity *store.HostIdentity, handler AppHandler) *Server {
	if cfg.Addr == "" {
		cfg.Addr = "127.0.0.1:18420"
	}
	if cfg.HeartbeatInterval <= 0 {
		cfg.HeartbeatInterval = time.Duration(DefaultHeartbeatMs) * time.Millisecond
	}
	logger := cfg.Logger
	if logger == nil {
		logger = log.Default()
	}
	s := &Server{
		cfg:     cfg,
		store:   st,
		hostID:  hostIdentity,
		handler: handler,
		logger:  logger,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  64 * 1024,
			WriteBufferSize: 64 * 1024,
			CheckOrigin:     func(r *http.Request) bool { return true },
		},
		conns: make(map[string]*Conn),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", s.handleWS)
	mux.HandleFunc("/", s.handleRoot)
	mux.HandleFunc("/healthz", s.handleHealthz)
	s.mux = mux
	s.httpSrv = &http.Server{
		Addr:              cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return s
}

func (s *Server) HandleHTTP(pattern string, h http.Handler) {
	s.mux.Handle(pattern, h)
}

func IsLoopbackAddr(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (s *Server) Start(ctx context.Context) (string, error) {
	ln, err := net.Listen("tcp", s.cfg.Addr)
	if err != nil {
		return "", err
	}
	actualAddr := ln.Addr().String()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = s.httpSrv.Shutdown(shutdownCtx)
		s.closeAllConns()
	}()
	go func() {
		if err := s.httpSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.logger.Printf("access http serve error: %v", err)
		}
	}()
	return actualAddr, nil
}

func (s *Server) closeAllConns() {
	s.connsMu.Lock()
	defer s.connsMu.Unlock()
	for _, c := range s.conns {
		_ = c.Close()
	}
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":               true,
		"host_id":          s.hostID.HostID,
		"protocol_version": ProtocolVersion,
	})
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if websocket.IsWebSocketUpgrade(r) {
		s.handleWS(w, r)
		return
	}
	s.handleHealthz(w, r)
}

type Conn struct {
	id         string
	deviceID   string
	deviceName string
	ws         *websocket.Conn
	cipher     *CipherSession

	writeMu sync.Mutex
	closed  atomic.Bool

	lastActivity atomic.Int64
	pingNonce    atomic.Uint64
}

func (c *Conn) ID() string         { return c.id }
func (c *Conn) DeviceID() string   { return c.deviceID }
func (c *Conn) DeviceName() string { return c.deviceName }

func (c *Conn) Close() error {
	if c.closed.Swap(true) {
		return nil
	}
	return c.ws.Close()
}

func (c *Conn) sendPlain(env *conduitwirev1.WireEnvelope) error {
	if env.V == 0 {
		env.V = ProtocolVersion
	}
	raw, err := proto.Marshal(env)
	if err != nil {
		return err
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.closed.Load() {
		return net.ErrClosed
	}
	_ = c.ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return c.ws.WriteMessage(websocket.BinaryMessage, raw)
}

func (c *Conn) SendWire(env *conduitwirev1.WireEnvelope) error {
	if env.V == 0 {
		env.V = ProtocolVersion
	}
	if c.cipher == nil {
		return c.sendPlain(env)
	}
	plainBytes, err := proto.Marshal(env)
	if err != nil {
		return err
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.closed.Load() {
		return net.ErrClosed
	}
	frame, err := c.cipher.Seal(plainBytes)
	if err != nil {
		return err
	}
	outer := &conduitwirev1.WireEnvelope{
		V: ProtocolVersion,
		Message: &conduitwirev1.WireEnvelope_EncryptedFrame{
			EncryptedFrame: frame,
		},
	}
	raw, err := proto.Marshal(outer)
	if err != nil {
		return err
	}
	_ = c.ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return c.ws.WriteMessage(websocket.BinaryMessage, raw)
}

// SendAppPayload sends an opaque serialized business envelope (e.g. conduit.v3.AppEnvelope)
// inside WireEnvelope.app_payload (tag 30), encrypted via AEAD.
func (c *Conn) SendAppPayload(payload []byte) error {
	return c.SendWire(&conduitwirev1.WireEnvelope{
		V: ProtocolVersion,
		Message: &conduitwirev1.WireEnvelope_AppPayload{
			AppPayload: payload,
		},
	})
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	ws, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		s.logger.Printf("ws upgrade failed: %v", err)
		return
	}
	ws.SetReadLimit(16 * 1024 * 1024)
	conn := &Conn{
		id: ids.NewUUID(),
		ws: ws,
	}
	conn.lastActivity.Store(time.Now().UnixMilli())
	defer conn.Close()

	_ = ws.SetReadDeadline(time.Now().Add(15 * time.Second))
	_, raw, err := ws.ReadMessage()
	if err != nil {
		return
	}
	var env conduitwirev1.WireEnvelope
	if err := proto.Unmarshal(raw, &env); err != nil {
		return
	}

	var clientEpoch string
	var afterHostRev uint64
	switch msg := env.Message.(type) {
	case *conduitwirev1.WireEnvelope_PairRequest:
		if err := s.handlePair(conn, msg.PairRequest); err != nil {
			s.logger.Printf("pair failed from %s: %v", r.RemoteAddr, err)
			return
		}
	case *conduitwirev1.WireEnvelope_ClientHello:
		var err error
		clientEpoch, afterHostRev, err = s.handleHello(conn, msg.ClientHello, IsLoopbackAddr(r.RemoteAddr))
		if err != nil {
			s.logger.Printf("hello failed from %s: %v", r.RemoteAddr, err)
			return
		}
	default:
		_ = conn.sendPlain(&conduitwirev1.WireEnvelope{
			V: ProtocolVersion,
			Message: &conduitwirev1.WireEnvelope_ProtocolError{
				ProtocolError: &conduitwirev1.ProtocolError{
					Code:    conduitwirev1.ErrorCode_ERROR_CODE_UNAUTHORIZED,
					Message: "expected pair_request or client_hello",
				},
			},
		})
		return
	}

	s.connsMu.Lock()
	s.conns[conn.id] = conn
	s.connsMu.Unlock()
	defer func() {
		s.connsMu.Lock()
		delete(s.conns, conn.id)
		s.connsMu.Unlock()
		if s.handler != nil {
			s.handler.OnDisconnect(conn)
		}
	}()

	if s.handler != nil {
		s.handler.OnAuthenticated(conn, clientEpoch, afterHostRev)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go s.heartbeatLoop(ctx, conn)

	sem := make(chan struct{}, maxConcurrentAppFramesPerConn)
	for {
		_ = ws.SetReadDeadline(time.Now().Add(s.cfg.HeartbeatInterval * 3))
		_, raw, err := ws.ReadMessage()
		if err != nil {
			return
		}
		conn.lastActivity.Store(time.Now().UnixMilli())
		var outer conduitwirev1.WireEnvelope
		if err := proto.Unmarshal(raw, &outer); err != nil {
			continue
		}
		var inner *conduitwirev1.WireEnvelope
		if conn.cipher != nil {
			ef := outer.GetEncryptedFrame()
			if ef == nil {
				return
			}
			pt, err := conn.cipher.Open(ef)
			if err != nil {
				return
			}
			var dec conduitwirev1.WireEnvelope
			if err := proto.Unmarshal(pt, &dec); err != nil {
				return
			}
			inner = &dec
		} else {
			inner = &outer
		}

		switch m := inner.Message.(type) {
		case *conduitwirev1.WireEnvelope_Ping:
			_ = conn.SendWire(&conduitwirev1.WireEnvelope{
				V: ProtocolVersion,
				Message: &conduitwirev1.WireEnvelope_Pong{
					Pong: &conduitwirev1.Pong{
						Nonce:       m.Ping.Nonce,
						TsMs:        m.Ping.TsMs,
						ServerNowMs: time.Now().UnixMilli(),
					},
				},
			})
		case *conduitwirev1.WireEnvelope_Pong:
			// heartbeat acknowledged
		case *conduitwirev1.WireEnvelope_AppPayload:
			if s.handler != nil {
				payload := append([]byte(nil), m.AppPayload...)
				select {
				case sem <- struct{}{}:
					go func() {
						defer func() { <-sem }()
						s.handler.HandleAppPayload(ctx, conn, payload)
					}()
				default:
					s.handler.HandleAppPayload(ctx, conn, payload)
				}
			}
		}
	}
}

func (s *Server) heartbeatLoop(ctx context.Context, conn *Conn) {
	ticker := time.NewTicker(s.cfg.HeartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if time.Now().UnixMilli()-conn.lastActivity.Load() > (s.cfg.HeartbeatInterval * 3).Milliseconds() {
				_ = conn.Close()
				return
			}
			nonce := conn.pingNonce.Add(1)
			if err := conn.SendWire(&conduitwirev1.WireEnvelope{
				V: ProtocolVersion,
				Message: &conduitwirev1.WireEnvelope_Ping{
					Ping: &conduitwirev1.Ping{Nonce: nonce, TsMs: time.Now().UnixMilli()},
				},
			}); err != nil {
				return
			}
		}
	}
}

func (s *Server) handlePair(conn *Conn, req *conduitwirev1.PairRequest) error {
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
	ok, err := s.store.ConsumePairingTicket(matched.TicketID, req.DeviceId, nowMs)
	if err != nil || !ok {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_CONFLICT, "pairing ticket already consumed")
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

	if err := s.store.UpsertDevice(&store.Device{
		DeviceID:     req.DeviceId,
		DeviceName:   req.DeviceName,
		Platform:     req.Platform,
		Ed25519Pub:   ed25519.PublicKey(req.DeviceEd25519Pub),
		PairedAtMs:   nowMs,
		LastSeenAtMs: nowMs,
	}); err != nil {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_INTERNAL, "save device failed")
	}

	conn.deviceID = req.DeviceId
	conn.deviceName = req.DeviceName
	conn.cipher = cs

	var hostInfo *conduitwirev1.HostInfo
	var hostEpoch string
	var hostRev uint64
	if s.handler != nil {
		hostInfo = s.handler.HostInfo()
		hostEpoch = s.handler.HostEpoch()
		hostRev = s.handler.CurrentHostRev()
	}

	return conn.sendPlain(&conduitwirev1.WireEnvelope{
		V: ProtocolVersion,
		Message: &conduitwirev1.WireEnvelope_PairResponse{
			PairResponse: &conduitwirev1.PairResponse{
				Accepted:                 true,
				HostInfo:                 hostInfo,
				ServerX25519EphemeralPub: srvXPub,
				ServerSignature:          srvSig,
				SessionKeyId:             ids.NewPrefixed("sk"),
				ServerNowMs:              nowMs,
				HostEpoch:                hostEpoch,
				CurrentHostRev:           hostRev,
			},
		},
	})
}

func (s *Server) handleHello(conn *Conn, req *conduitwirev1.ClientHello, isLoopback bool) (string, uint64, error) {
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
	if req.ProtocolVersion < ProtocolVersion {
		return fail(
			conduitwirev1.ErrorCode_ERROR_CODE_UPGRADE_REQUIRED,
			"网关已升级 v3，请更新 Conduit App（无需重新配对）",
		)
	}

	dev, err := s.store.GetDevice(req.DeviceId)
	if err != nil || dev.RevokedAtMs > 0 {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_UNAUTHORIZED, "unknown or revoked device")
	}
	if math.Abs(float64(nowMs-req.TsMs)) > float64(MaxClockSkewMs) {
		return fail(conduitwirev1.ErrorCode_ERROR_CODE_UNAUTHORIZED, "clock skew too large")
	}

	usePlain := req.CipherSuite == conduitwirev1.CipherSuite_CIPHER_SUITE_NONE_LOOPBACK_DEV
	if usePlain && !(isLoopback && s.cfg.AllowInsecureLoopback) {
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

	conn.deviceID = dev.DeviceID
	conn.deviceName = dev.DeviceName
	conn.cipher = cs

	var hostInfo *conduitwirev1.HostInfo
	var hostEpoch string
	var hostRev uint64
	if s.handler != nil {
		hostInfo = s.handler.HostInfo()
		hostEpoch = s.handler.HostEpoch()
		hostRev = s.handler.CurrentHostRev()
	}

	if err := conn.sendPlain(&conduitwirev1.WireEnvelope{
		V: ProtocolVersion,
		Message: &conduitwirev1.WireEnvelope_ServerHello{
			ServerHello: &conduitwirev1.ServerHello{
				Accepted:                 true,
				ProtocolVersion:          ProtocolVersion,
				SelectedEncoding:         conduitwirev1.WireEncoding_WIRE_ENCODING_PROTO_BINARY,
				SelectedCipherSuite:      req.CipherSuite,
				ServerX25519EphemeralPub: srvXPub,
				ServerNonce:              srvNonce,
				ServerSignature:          srvSig,
				HostInfo:                 hostInfo,
				HeartbeatIntervalMs:      uint32(s.cfg.HeartbeatInterval.Milliseconds()),
				ServerNowMs:              nowMs,
				CurrentHostRev:           hostRev,
				HostEpoch:                hostEpoch,
				MinClientVersion:         MinClientVersion,
			},
		},
	}); err != nil {
		return "", 0, err
	}
	return req.HostEpoch, req.AfterHostRev, nil
}
