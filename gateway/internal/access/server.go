package access

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/gorilla/websocket"
)

type ServerConfig struct {
	Addr                  string
	AllowInsecureLoopback bool
	HeartbeatInterval     time.Duration
	Logger                *log.Logger
}

type Server struct {
	*SessionEngine
	upgrader websocket.Upgrader
	mux      *http.ServeMux
	httpSrv  *http.Server
}

func allowOrigin(r *http.Request) bool {
	origins := r.Header.Values("Origin")
	if len(origins) == 0 || len(origins) == 1 && origins[0] == "" {
		return true
	}
	if len(origins) != 1 {
		return false
	}
	u, err := url.Parse(origins[0])
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.User == nil && u.Host != "" && u.Path == "" && u.RawQuery == "" && u.Fragment == "" && (u.Hostname() == "localhost" || IsLoopbackAddr(u.Hostname()))
}

func NewServer(cfg ServerConfig, st *store.Store, hostIdentity *store.HostIdentity, handler AppHandler) *Server {
	if cfg.Addr == "" {
		cfg.Addr = net.JoinHostPort("127.0.0.1", strconv.Itoa(DefaultWSPort))
	}
	s := &Server{SessionEngine: NewSessionEngine(cfg, st, hostIdentity, handler),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  64 * 1024,
			WriteBufferSize: 64 * 1024,
			CheckOrigin:     allowOrigin,
			Subprotocols:    []string{SubprotocolConfirmV1},
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", s.handleWS)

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
		_ = s.Shutdown(shutdownCtx)
	}()
	go func() {
		if err := s.httpSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.logger.Printf("access http serve error: %v", err)
		}
	}()
	return actualAddr, nil
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":               true,
		"host_id":          s.hostID.HostID,
		"protocol_version": ProtocolVersion,
	})
}

func (s *Server) Shutdown(ctx context.Context) error {
	done := make(chan error, 1)
	go func() { done <- s.httpSrv.Shutdown(ctx) }()
	return errors.Join(s.SessionEngine.Shutdown(ctx), <-done)
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	if r.URL.EscapedPath() != "/ws" {
		http.NotFound(w, r)
		return
	}
	ws, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	src := SourceLAN
	if IsLoopbackAddr(r.RemoteAddr) {
		src = SourceLoopback
	}
	s.Serve(r.Context(), &wsFrameConn{ws, src})
}
