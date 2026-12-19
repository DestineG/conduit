package access

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"sync"
	"sync/atomic"
	"time"

	conduitwirev1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"google.golang.org/protobuf/proto"
)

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

var engineBootIDHex = func() string {
	var b [16]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}()

type SessionEngine struct {
	relay   atomic.Pointer[RelayClient]
	cfg     ServerConfig
	store   *store.Store
	hostID  *store.HostIdentity
	handler AppHandler
	logger  *log.Logger

	mu       sync.Mutex
	all      map[*Conn]bool // false until handshake and optional key confirmation complete
	stopping bool
	wg       sync.WaitGroup
}

func NewSessionEngine(cfg ServerConfig, st *store.Store, hostIdentity *store.HostIdentity, handler AppHandler) *SessionEngine {
	if cfg.HeartbeatInterval <= 0 {
		cfg.HeartbeatInterval = time.Duration(DefaultHeartbeatMs) * time.Millisecond
	}
	logger := cfg.Logger
	if logger == nil {
		logger = log.Default()
	}

	return &SessionEngine{cfg: cfg, store: st, hostID: hostIdentity, handler: handler, logger: logger, all: make(map[*Conn]bool)}
}

type Conn struct {
	ctx        context.Context
	cancel     context.CancelFunc
	frame      FrameConn
	source     ConnSource
	queue      *priorityQueue
	closed     atomic.Bool
	id         string
	deviceID   string
	deviceName string

	cipher       *CipherSession
	lastActivity atomic.Int64
	pingNonce    atomic.Uint64
}

func (c *Conn) ID() string         { return c.id }
func (c *Conn) DeviceID() string   { return c.deviceID }
func (c *Conn) DeviceName() string { return c.deviceName }

func (c *Conn) Source() ConnSource { return c.source }
func (c *Conn) Close() error       { return c.close(1001, "going away") }
func (c *Conn) close(code int, reason string) error {
	if c.closed.Swap(true) {
		return nil
	}
	c.cancel()
	return c.frame.Close(code, reason)
}

func (s *SessionEngine) ActiveConnections() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for c, active := range s.all {
		if active && !c.closed.Load() {
			n++
		}
	}
	return n
}

func (s *SessionEngine) DisconnectDevice(id string) {
	s.mu.Lock()
	var targets []*Conn
	for c := range s.all {
		if id != "" && c.deviceID == id {
			targets = append(targets, c)
		}
	}
	s.mu.Unlock()
	for _, c := range targets {
		_ = c.close(1008, "device revoked")
	}
}

func (s *SessionEngine) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	s.stopping = true
	for c := range s.all {
		go c.Close()
	}
	s.mu.Unlock()
	done := make(chan struct{})
	go func() { s.wg.Wait(); close(done) }()
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	select {
	case <-done:
		return nil
	case <-timer.C:
	case <-ctx.Done():
	}
	s.mu.Lock()
	var pending []FrameConn
	for c := range s.all {
		pending = append(pending, c.frame)
	}
	s.mu.Unlock()
	for _, frame := range pending {
		if f, ok := frame.(interface{ ForceClose() error }); ok {
			_ = f.ForceClose()
		}
	}
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *SessionEngine) Serve(parent context.Context, f FrameConn) {
	source := f.Source()
	if source < SourceLoopback || source > SourceRelay {
		_ = f.Close(1008, "invalid source")
		return
	}
	ctx, cancel := context.WithCancel(parent)
	conn := &Conn{id: ids.NewUUID(), frame: f, source: source, ctx: ctx, cancel: cancel, queue: newPriorityQueue(source)}
	s.mu.Lock()
	if s.stopping {
		s.mu.Unlock()
		_ = conn.Close()
		return
	}
	s.all[conn] = false
	s.wg.Add(1)
	s.mu.Unlock()
	defer func() { s.mu.Lock(); delete(s.all, conn); s.mu.Unlock(); s.wg.Done() }()
	stop := context.AfterFunc(parent, func() { _ = conn.Close() })
	defer stop()
	defer conn.Close()
	f.SetReadLimit(int64(conn.queue.limit))
	read := func(d time.Duration) ([]byte, error) {
		rctx, end := context.WithTimeout(ctx, d)
		defer end()
		return f.ReadFrame(rctx)
	}
	raw, err := read(DefaultSessionHandshakeTimeout)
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
			s.logger.Printf("pair failed from %s: %v", f.PeerAddr(), err)
			return
		}
	case *conduitwirev1.WireEnvelope_ClientHello:
		var err error
		clientEpoch, afterHostRev, err = s.handleHello(conn, msg.ClientHello)
		if err != nil {
			s.logger.Printf("hello failed from %s: %v", f.PeerAddr(), err)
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

	var confirmation []byte
	if conn.confirm() {
		env := &conduitwirev1.WireEnvelope{V: ProtocolVersion, TraceId: "boot." + engineBootIDHex, Message: &conduitwirev1.WireEnvelope_ServerHello{ServerHello: s.hostHello()}}
		confirmation, err = proto.Marshal(env)
		if err != nil {
			return
		}
	}
	// The device is visible to DisconnectDevice throughout confirmation.
	// Recheck after assembling host info, immediately before the first encrypted write.
	if d, err := s.store.GetDevice(conn.deviceID); err != nil || d.RevokedAtMs != 0 || ctx.Err() != nil {
		return
	}
	if confirmation != nil && conn.write(confirmation, true) != nil {
		return
	}
	s.mu.Lock()
	if s.stopping || ctx.Err() != nil {
		s.mu.Unlock()
		return
	}
	s.all[conn] = true
	s.mu.Unlock()
	var workers sync.WaitGroup
	workers.Go(conn.writer)
	if s.handler != nil {
		defer s.handler.OnDisconnect(conn)
		s.handler.OnAuthenticated(conn, clientEpoch, afterHostRev)
	}
	defer func() { _ = conn.Close(); workers.Wait() }()
	conn.lastActivity.Store(time.Now().UnixMilli())
	workers.Go(func() { s.heartbeatLoop(ctx, conn) })
	var ordered payloadOrder
	pools := [3]chan struct{}{make(chan struct{}, 4), make(chan struct{}, 26), make(chan struct{}, 2)}
	for {
		raw, err := read(s.cfg.HeartbeatInterval * 3)
		if err != nil {
			return
		}
		conn.lastActivity.Store(time.Now().UnixMilli())
		var outer conduitwirev1.WireEnvelope
		if err := proto.Unmarshal(raw, &outer); err != nil {
			return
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
				payload := m.AppPayload
				p, key := PriorityNormal, ""
				if classifier, ok := s.handler.(interface {
					PayloadSchedule([]byte) (Priority, string)
				}); ok {
					p, key = classifier.PayloadSchedule(payload)
				} else if classifier, ok := s.handler.(interface{ ClassifyPayload([]byte) Priority }); ok {
					p = classifier.ClassifyPayload(payload)
				}
				sem := pools[p]
				select {
				case sem <- struct{}{}:
					run := ordered.schedule(key, func() { s.handler.HandleAppPayload(ctx, conn, payload) })
					workers.Go(func() { defer func() { <-sem }(); run() })
				default:
					if busy, ok := s.handler.(interface{ RejectBusy(*Conn, []byte) }); ok {
						busy.RejectBusy(conn, payload)
					} else {
						return
					}
				}
			}
		}
	}
}

func (s *SessionEngine) heartbeatLoop(ctx context.Context, conn *Conn) {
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
