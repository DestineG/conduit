package transport

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	conduitv1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v1"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// Handler receives authenticated post-handshake protocol messages from transport connections.
type Handler interface {
	HostInfo() *conduitv1.HostInfo
	HandleCommand(ctx context.Context, conn *Conn, cmd *conduitv1.Command) *conduitv1.CommandResult
	HandleEventAck(conn *Conn, ack *conduitv1.EventAck)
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
	handler Handler
	logger  *log.Logger

	upgrader websocket.Upgrader
	mux      *http.ServeMux
	httpSrv  *http.Server

	connsMu sync.RWMutex
	conns   map[string]*Conn
}

func NewServer(cfg ServerConfig, st *store.Store, hostIdentity *store.HostIdentity, handler Handler) *Server {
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

// HandleHTTP registers an additional HTTP handler (e.g., loopback-only adapter hook endpoints).
func (s *Server) HandleHTTP(pattern string, h http.Handler) {
	s.mux.Handle(pattern, h)
}

// IsLoopbackAddr reports whether remoteAddr belongs to 127.0.0.1 or ::1.
func IsLoopbackAddr(remoteAddr string) bool {
	return isLoopbackRemote(remoteAddr)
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
			s.logger.Printf("transport http serve error: %v", err)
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
		"ok":      true,
		"host_id": s.hostID.HostID,
	})
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if websocket.IsWebSocketUpgrade(r) {
		s.handleWS(w, r)
		return
	}
	s.handleHealthz(w, r)
}

func isLoopbackRemote(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// Conn represents an authenticated WebSocket peer connection.
type Conn struct {
	id         string
	deviceID   string
	deviceName string
	ws         *websocket.Conn
	encoding   conduitv1.WireEncoding
	cipher     *CipherSession // nil only in explicit loopback dev mode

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

func (c *Conn) marshalEnvelope(env *conduitv1.WireEnvelope) (int, []byte, error) {
	if env.V == 0 {
		env.V = ProtocolVersion
	}
	if c.encoding == conduitv1.WireEncoding_WIRE_ENCODING_PROTO_JSON {
		b, err := protojson.Marshal(env)
		return websocket.TextMessage, b, err
	}
	b, err := proto.Marshal(env)
	return websocket.BinaryMessage, b, err
}

func (c *Conn) unmarshalEnvelope(msgType int, data []byte) (*conduitv1.WireEnvelope, error) {
	var env conduitv1.WireEnvelope
	if msgType == websocket.TextMessage || c.encoding == conduitv1.WireEncoding_WIRE_ENCODING_PROTO_JSON {
		if err := protojson.Unmarshal(data, &env); err != nil {
			return nil, err
		}
		return &env, nil
	}
	if err := proto.Unmarshal(data, &env); err != nil {
		return nil, err
	}
	return &env, nil
}

func (c *Conn) sendPlain(env *conduitv1.WireEnvelope) error {
	msgType, raw, err := c.marshalEnvelope(env)
	if err != nil {
		return err
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.closed.Load() {
		return net.ErrClosed
	}
	_ = c.ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return c.ws.WriteMessage(msgType, raw)
}

// Send writes a post-handshake WireEnvelope (encrypted unless loopback dev mode).
// writeMu serializes both AEAD counter allocation (Seal) and WebSocket write so
// frames are always transmitted in strictly monotonic counter order.
func (c *Conn) Send(env *conduitv1.WireEnvelope) error {
	if env.V == 0 {
		env.V = ProtocolVersion
	}
	if c.cipher == nil {
		return c.sendPlain(env)
	}
	_, plainBytes, err := c.marshalEnvelope(env)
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
	outer := &conduitv1.WireEnvelope{
		V: ProtocolVersion,
		Message: &conduitv1.WireEnvelope_EncryptedFrame{
			EncryptedFrame: frame,
		},
	}
	msgType, raw, err := c.marshalEnvelope(outer)
	if err != nil {
		return err
	}
	_ = c.ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return c.ws.WriteMessage(msgType, raw)
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	ws, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	// Cap inbound WebSocket frame size at 2 MiB (accommodates 256 KiB E2EE blob chunks + framing overhead).
	ws.SetReadLimit(2 << 20)
	conn := &Conn{
		id:       uuid.NewString(),
		ws:       ws,
		encoding: conduitv1.WireEncoding_WIRE_ENCODING_PROTO_BINARY,
	}
	conn.lastActivity.Store(time.Now().UnixMilli())
	defer func() {
		_ = conn.Close()
		s.connsMu.Lock()
		delete(s.conns, conn.id)
		s.connsMu.Unlock()
		if conn.deviceID != "" {
			s.handler.OnDisconnect(conn)
		}
	}()

	// Handshake must complete within 15 seconds.
	_ = ws.SetReadDeadline(time.Now().Add(15 * time.Second))
	msgType, data, err := ws.ReadMessage()
	if err != nil {
		return
	}
	if msgType == websocket.TextMessage {
		conn.encoding = conduitv1.WireEncoding_WIRE_ENCODING_PROTO_JSON
	}
	env, err := conn.unmarshalEnvelope(msgType, data)
	if err != nil {
		_ = conn.sendPlain(&conduitv1.WireEnvelope{
			V: ProtocolVersion,
			Message: &conduitv1.WireEnvelope_ProtocolError{
				ProtocolError: &conduitv1.ProtocolError{
					Code:    conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT,
					Message: "invalid handshake envelope",
				},
			},
		})
		return
	}

	switch m := env.Message.(type) {
	case *conduitv1.WireEnvelope_PairRequest:
		if !s.handlePairHandshake(conn, m.PairRequest) {
			return
		}
	case *conduitv1.WireEnvelope_ClientHello:
		if !s.handleHelloHandshake(conn, m.ClientHello, r.RemoteAddr) {
			return
		}
	default:
		_ = conn.sendPlain(&conduitv1.WireEnvelope{
			V: ProtocolVersion,
			Message: &conduitv1.WireEnvelope_ProtocolError{
				ProtocolError: &conduitv1.ProtocolError{
					Code:    conduitv1.ErrorCode_ERROR_CODE_UNAUTHORIZED,
					Message: "expected PairRequest or ClientHello",
				},
			},
		})
		return
	}

	// Register authenticated connection.
	s.connsMu.Lock()
	s.conns[conn.id] = conn
	s.connsMu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start heartbeat goroutine.
	go s.heartbeatLoop(ctx, conn)

	// Clear handshake deadline; read loop uses 2x heartbeat + buffer.
	readTimeout := s.cfg.HeartbeatInterval*2 + 2*time.Second
	for {
		_ = ws.SetReadDeadline(time.Now().Add(readTimeout))
		mType, raw, err := ws.ReadMessage()
		if err != nil {
			return
		}
		conn.lastActivity.Store(time.Now().UnixMilli())

		outer, err := conn.unmarshalEnvelope(mType, raw)
		if err != nil {
			s.logger.Printf("conn %s invalid envelope: %v", conn.id, err)
			return
		}

		var inner *conduitv1.WireEnvelope
		if conn.cipher != nil {
			ef := outer.GetEncryptedFrame()
			if ef == nil {
				_ = conn.Send(&conduitv1.WireEnvelope{
					V: ProtocolVersion,
					Message: &conduitv1.WireEnvelope_ProtocolError{
						ProtocolError: &conduitv1.ProtocolError{
							Code:    conduitv1.ErrorCode_ERROR_CODE_UNAUTHORIZED,
							Message: "unencrypted frame rejected after handshake",
						},
					},
				})
				return
			}
			plainBytes, err := conn.cipher.Open(ef)
			if err != nil {
				s.logger.Printf("conn %s aead open failed: %v", conn.id, err)
				return
			}
			inner, err = conn.unmarshalEnvelope(mType, plainBytes)
			if err != nil {
				s.logger.Printf("conn %s inner unmarshal failed: %v", conn.id, err)
				return
			}
		} else {
			inner = outer
		}

		switch msg := inner.Message.(type) {
		case *conduitv1.WireEnvelope_Ping:
			_ = conn.Send(&conduitv1.WireEnvelope{
				V: ProtocolVersion,
				Message: &conduitv1.WireEnvelope_Pong{
					Pong: &conduitv1.Pong{
						Nonce: msg.Ping.Nonce,
						TsMs:  time.Now().UnixMilli(),
					},
				},
			})
		case *conduitv1.WireEnvelope_Pong:
			// Activity timestamp already updated.
		case *conduitv1.WireEnvelope_EventAck:
			s.handler.HandleEventAck(conn, msg.EventAck)
		case *conduitv1.WireEnvelope_Command:
			cmd := msg.Command
			go func() {
				res := s.handler.HandleCommand(ctx, conn, cmd)
				if res != nil {
					_ = conn.Send(&conduitv1.WireEnvelope{
						V:       ProtocolVersion,
						TraceId: inner.TraceId,
						Message: &conduitv1.WireEnvelope_CommandResult{
							CommandResult: res,
						},
					})
				}
			}()
		default:
			_ = conn.Send(&conduitv1.WireEnvelope{
				V: ProtocolVersion,
				Message: &conduitv1.WireEnvelope_ProtocolError{
					ProtocolError: &conduitv1.ProtocolError{
						Code:    conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT,
						Message: "unsupported post-handshake message type",
					},
				},
			})
		}
	}
}

func (s *Server) heartbeatLoop(ctx context.Context, conn *Conn) {
	ticker := time.NewTicker(s.cfg.HeartbeatInterval)
	defer ticker.Stop()

	maxIdleMs := (s.cfg.HeartbeatInterval * 2).Milliseconds()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if conn.closed.Load() {
				return
			}
			nowMs := time.Now().UnixMilli()
			if nowMs-conn.lastActivity.Load() > maxIdleMs {
				_ = conn.Close()
				return
			}
			nonce := conn.pingNonce.Add(1)
			if err := conn.Send(&conduitv1.WireEnvelope{
				V: ProtocolVersion,
				Message: &conduitv1.WireEnvelope_Ping{
					Ping: &conduitv1.Ping{
						Nonce: nonce,
						TsMs:  nowMs,
					},
				},
			}); err != nil {
				_ = conn.Close()
				return
			}
		}
	}
}

func (s *Server) handlePairHandshake(conn *Conn, req *conduitv1.PairRequest) bool {
	reject := func(code conduitv1.ErrorCode, msg string) bool {
		_ = conn.sendPlain(&conduitv1.WireEnvelope{
			V: ProtocolVersion,
			Message: &conduitv1.WireEnvelope_PairResponse{
				PairResponse: &conduitv1.PairResponse{
					Accepted: false,
					Error: &conduitv1.ProtocolError{
						Code:    code,
						Message: msg,
					},
				},
			},
		})
		return false
	}

	if req == nil || len(req.DeviceEd25519Pub) != ed25519.PublicKeySize || len(req.ClientX25519EphemeralPub) != 32 {
		return reject(conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "invalid public key lengths")
	}
	expectedDeviceID := store.DeriveID(req.DeviceEd25519Pub)
	if req.DeviceId != expectedDeviceID {
		return reject(conduitv1.ErrorCode_ERROR_CODE_UNAUTHORIZED, "device_id does not match ed25519 public key")
	}

	clientTranscript := BuildPairClientTranscript(
		s.hostID.HostID,
		req.DeviceId,
		req.DeviceEd25519Pub,
		req.ClientX25519EphemeralPub,
	)

	if !VerifyEd25519(req.DeviceEd25519Pub, clientTranscript, req.ClientSignature) {
		return reject(conduitv1.ErrorCode_ERROR_CODE_UNAUTHORIZED, "invalid client ed25519 signature")
	}

	nowMs := time.Now().UnixMilli()
	tickets, err := s.store.FindActivePairingTickets(nowMs)
	if err != nil {
		return reject(conduitv1.ErrorCode_ERROR_CODE_INTERNAL, "failed to load pairing tickets")
	}

	var matchedTicket *store.PairingTicketRecord
	for _, t := range tickets {
		if VerifyPairingProofHMAC(t.PairingSecret, clientTranscript, req.PairingProofHmac) {
			matchedTicket = t
			break
		}
	}
	if matchedTicket == nil {
		return reject(conduitv1.ErrorCode_ERROR_CODE_UNAUTHORIZED, "invalid or expired pairing ticket")
	}

	consumed, err := s.store.ConsumePairingTicket(matchedTicket.TicketID, req.DeviceId, nowMs)
	if err != nil || !consumed {
		return reject(conduitv1.ErrorCode_ERROR_CODE_CONFLICT, "pairing ticket already consumed or expired")
	}

	serverX25519, err := GenerateX25519Key()
	if err != nil {
		return reject(conduitv1.ErrorCode_ERROR_CODE_INTERNAL, "keygen failed")
	}
	shared, err := ComputeX25519Shared(serverX25519, req.ClientX25519EphemeralPub)
	if err != nil {
		return reject(conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "invalid x25519 ephemeral key")
	}

	serverPubBytes := serverX25519.PublicKey().Bytes()
	serverTranscript := BuildPairServerTranscript(clientTranscript, serverPubBytes)
	serverSig := ed25519.Sign(s.hostID.Ed25519Priv, serverTranscript)

	c2sKey, s2cKey, err := DeriveSessionKeys(shared, serverTranscript)
	if err != nil {
		return reject(conduitv1.ErrorCode_ERROR_CODE_INTERNAL, "key derivation failed")
	}

	cs, err := NewCipherSession(s.hostID.HostID, req.DeviceId, s2cKey, c2sKey)
	if err != nil {
		return reject(conduitv1.ErrorCode_ERROR_CODE_INTERNAL, "cipher init failed")
	}

	devName := req.DeviceName
	if devName == "" {
		devName = "unknown-device"
	}
	if err := s.store.UpsertDevice(&store.Device{
		DeviceID:     req.DeviceId,
		DeviceName:   devName,
		Platform:     req.Platform,
		Ed25519Pub:   ed25519.PublicKey(req.DeviceEd25519Pub),
		PairedAtMs:   nowMs,
		LastSeenAtMs: nowMs,
	}); err != nil {
		return reject(conduitv1.ErrorCode_ERROR_CODE_INTERNAL, "failed to persist paired device")
	}

	if err := conn.sendPlain(&conduitv1.WireEnvelope{
		V: ProtocolVersion,
		Message: &conduitv1.WireEnvelope_PairResponse{
			PairResponse: &conduitv1.PairResponse{
				Accepted:                 true,
				HostInfo:                 s.handler.HostInfo(),
				ServerX25519EphemeralPub: serverPubBytes,
				ServerSignature:          serverSig,
				SessionKeyId:             uuid.NewString(),
			},
		},
	}); err != nil {
		return false
	}

	conn.deviceID = req.DeviceId
	conn.deviceName = devName
	conn.cipher = cs
	return true
}

func (s *Server) handleHelloHandshake(conn *Conn, req *conduitv1.ClientHello, remoteAddr string) bool {
	reject := func(code conduitv1.ErrorCode, msg string) bool {
		_ = conn.sendPlain(&conduitv1.WireEnvelope{
			V: ProtocolVersion,
			Message: &conduitv1.WireEnvelope_ServerHello{
				ServerHello: &conduitv1.ServerHello{
					Accepted: false,
					Error: &conduitv1.ProtocolError{
						Code:    code,
						Message: msg,
					},
					ProtocolVersion: ProtocolVersion,
				},
			},
		})
		return false
	}

	if req == nil || req.DeviceId == "" {
		return reject(conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing device_id")
	}
	if req.ProtocolVersion != ProtocolVersion {
		return reject(conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("unsupported protocol version %d", req.ProtocolVersion))
	}

	dev, err := s.store.GetDevice(req.DeviceId)
	if err != nil {
		return reject(conduitv1.ErrorCode_ERROR_CODE_UNAUTHORIZED, "device not paired")
	}
	if dev.RevokedAtMs != 0 {
		return reject(conduitv1.ErrorCode_ERROR_CODE_FORBIDDEN, "device revoked")
	}

	nowMs := time.Now().UnixMilli()
	if math.Abs(float64(nowMs-req.TsMs)) > float64(MaxClockSkewMs) {
		return reject(conduitv1.ErrorCode_ERROR_CODE_UNAUTHORIZED, "timestamp outside allowed clock skew")
	}

	selectedSuite := req.CipherSuite
	if selectedSuite == conduitv1.CipherSuite_CIPHER_SUITE_UNSPECIFIED {
		selectedSuite = conduitv1.CipherSuite_CIPHER_SUITE_X25519_CHACHA20_POLY1305
	}
	if selectedSuite == conduitv1.CipherSuite_CIPHER_SUITE_NONE_LOOPBACK_DEV {
		if !s.cfg.AllowInsecureLoopback || !isLoopbackRemote(remoteAddr) {
			return reject(conduitv1.ErrorCode_ERROR_CODE_FORBIDDEN, "unencrypted mode forbidden")
		}
	} else if selectedSuite != conduitv1.CipherSuite_CIPHER_SUITE_X25519_CHACHA20_POLY1305 {
		return reject(conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "unsupported cipher suite")
	}

	if len(req.ClientNonce) != 24 {
		return reject(conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "client_nonce must be 24 bytes")
	}
	if selectedSuite == conduitv1.CipherSuite_CIPHER_SUITE_X25519_CHACHA20_POLY1305 && len(req.ClientX25519EphemeralPub) != 32 {
		return reject(conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "client_x25519_ephemeral_pub must be 32 bytes")
	}

	clientTranscript := BuildHelloClientTranscript(
		s.hostID.HostID,
		req.DeviceId,
		req.ProtocolVersion,
		req.CipherSuite,
		req.ClientX25519EphemeralPub,
		req.ClientNonce,
		req.TsMs,
	)
	if !VerifyEd25519(dev.Ed25519Pub, clientTranscript, req.ClientSignature) {
		return reject(conduitv1.ErrorCode_ERROR_CODE_UNAUTHORIZED, "invalid client signature")
	}

	serverNonce, err := RandomBytes(24)
	if err != nil {
		return reject(conduitv1.ErrorCode_ERROR_CODE_INTERNAL, "nonce generation failed")
	}

	var serverPubBytes []byte
	var cs *CipherSession
	var serverTranscript []byte

	if selectedSuite == conduitv1.CipherSuite_CIPHER_SUITE_X25519_CHACHA20_POLY1305 {
		serverX25519, err := GenerateX25519Key()
		if err != nil {
			return reject(conduitv1.ErrorCode_ERROR_CODE_INTERNAL, "keygen failed")
		}
		shared, err := ComputeX25519Shared(serverX25519, req.ClientX25519EphemeralPub)
		if err != nil {
			return reject(conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "invalid x25519 key")
		}
		serverPubBytes = serverX25519.PublicKey().Bytes()
		serverTranscript = BuildHelloServerTranscript(clientTranscript, serverPubBytes, serverNonce)
		c2sKey, s2cKey, err := DeriveSessionKeys(shared, serverTranscript)
		if err != nil {
			return reject(conduitv1.ErrorCode_ERROR_CODE_INTERNAL, "key derivation failed")
		}
		cs, err = NewCipherSession(s.hostID.HostID, req.DeviceId, s2cKey, c2sKey)
		if err != nil {
			return reject(conduitv1.ErrorCode_ERROR_CODE_INTERNAL, "cipher init failed")
		}
	} else {
		serverPubBytes = make([]byte, 32)
		serverTranscript = BuildHelloServerTranscript(clientTranscript, serverPubBytes, serverNonce)
	}

	serverSig := ed25519.Sign(s.hostID.Ed25519Priv, serverTranscript)

	selectedEncoding := req.PreferredEncoding
	if selectedEncoding == conduitv1.WireEncoding_WIRE_ENCODING_UNSPECIFIED {
		selectedEncoding = conduitv1.WireEncoding_WIRE_ENCODING_PROTO_BINARY
	}

	if err := conn.sendPlain(&conduitv1.WireEnvelope{
		V: ProtocolVersion,
		Message: &conduitv1.WireEnvelope_ServerHello{
			ServerHello: &conduitv1.ServerHello{
				Accepted:                 true,
				ProtocolVersion:          ProtocolVersion,
				SelectedEncoding:         selectedEncoding,
				SelectedCipherSuite:      selectedSuite,
				ServerX25519EphemeralPub: serverPubBytes,
				ServerNonce:              serverNonce,
				ServerSignature:          serverSig,
				HostInfo:                 s.handler.HostInfo(),
				HeartbeatIntervalMs:      uint32(s.cfg.HeartbeatInterval.Milliseconds()),
			},
		},
	}); err != nil {
		return false
	}

	_ = s.store.TouchDevice(req.DeviceId, nowMs)
	conn.deviceID = req.DeviceId
	conn.deviceName = dev.DeviceName
	conn.encoding = selectedEncoding
	conn.cipher = cs
	return true
}
