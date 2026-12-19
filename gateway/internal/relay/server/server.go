// Package server routes authenticated, opaque WebSocket messages in memory.
package server

import (
	"context"
	"crypto/ed25519"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	p "github.com/conduit-dev/conduit/gateway/internal/relay/protocol"
	"github.com/gorilla/websocket"
)

type Server struct {
	cfg           Config
	domain        string
	allowlist     allowlist
	proxy         *net.IPNet
	trustLoopback bool

	mu      sync.Mutex // serializes admission, generations, route updates and claims
	keys    map[string]ed25519.PublicKey
	stopped bool
	wg      sync.WaitGroup
	seq     uint64
	latest  map[string]uint64
	sockets map[*websocket.Conn]bool
	global  bucket
	ips     map[string]*admission
	unauth  int
	hosts   map[string]*host
	routes  map[string]*host
	links   map[string]*link
}

type admission struct {
	rate  bucket
	count int
}

type bucket struct {
	at     time.Time
	tokens float64
}

func (b *bucket) take(now time.Time, n, rate, burst float64) bool {
	if b.at.IsZero() {
		b.tokens = burst
	} else {
		b.tokens = min(burst, b.tokens+now.Sub(b.at).Seconds()*rate)
	}
	b.at = now
	if b.tokens < n {
		return false
	}
	b.tokens -= n
	return true
}

func New(cfg Config) (*Server, error) {
	if !p.ValidDomain(cfg.Domain) {
		return nil, errors.New("invalid relay domain")
	}
	cfg.applyDefaults()
	if err := cfg.ValidateLimits(); err != nil {
		return nil, err
	}
	s := &Server{
		cfg:    cfg,
		domain: cfg.Domain, allowlist: allowlist{static: cfg.Hosts, path: cfg.HostsFile},
		ips: map[string]*admission{}, latest: map[string]uint64{},
		sockets: map[*websocket.Conn]bool{}, hosts: map[string]*host{},
		routes: map[string]*host{}, links: map[string]*link{},
	}
	if cfg.HostsFile != "" {
		if err := s.ReloadHostsFile(); err != nil {
			return nil, err
		}
	} else if err := s.ReloadHosts(cfg.Hosts); err != nil {
		return nil, err
	} else if len(s.keys) == 0 {
		return nil, errors.New("relay hosts or hosts file required")
	}
	if cfg.TrustProxy == "loopback" {
		s.trustLoopback = true
	} else if cfg.TrustProxy != "" {
		_, network, err := net.ParseCIDR(cfg.TrustProxy)
		if err != nil {
			return nil, errors.New("invalid trusted proxy CIDR")
		}
		s.proxy = network
	}
	return s, nil
}

func (s *Server) clientIP(r *http.Request) string {
	trusted := func(ip net.IP) bool {
		return s.trustLoopback && ip.IsLoopback() || s.proxy != nil && s.proxy.Contains(ip)
	}
	addr, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(addr)
	if trusted(ip) {
		chain := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		for i := len(chain) - 1; i >= 0 && trusted(ip); i-- {
			next := net.ParseIP(strings.TrimSpace(chain[i]))
			if next == nil {
				break
			}
			ip = next
		}
	}
	return ip.String()
}

type peer struct {
	*websocket.Conn
	admission *admission
	seq       uint64
	deadline  time.Time
}

func (s *Server) admit(ip string) *peer {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if s.stopped || s.unauth >= s.cfg.MaxUnauth {
		return nil
	}
	a := s.ips[ip]
	if a == nil {
		a = &admission{}
	}
	if a.count >= s.cfg.IPMaxUnauth || !a.rate.take(now, 1, s.cfg.IPRate, float64(s.cfg.IPBurst)) || !s.global.take(now, 1, s.cfg.GlobalRate, float64(s.cfg.GlobalBurst)) {
		return nil
	}
	s.ips[ip] = a
	s.seq++
	if s.seq%128 == 0 {
		for k, v := range s.ips {
			if v.count == 0 && now.Sub(v.rate.at) > time.Minute {
				delete(s.ips, k)
			}
		}
	}
	s.wg.Add(1)
	a.count++
	s.unauth++
	return &peer{admission: a, seq: s.seq}
}

// Caller holds mu. Also called on failed upgrade or authentication.
func (s *Server) release(c *peer) {
	if c.admission != nil {
		c.admission.count--
		s.unauth--
		c.admission = nil
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.EscapedPath()
	if path != p.PathHost && path != p.PathClient && path != p.PathData {
		http.NotFound(w, r)
		return
	}
	origins := r.Header.Values("Origin")
	if r.Method != http.MethodGet || r.URL.RawQuery != "" || r.URL.ForceQuery ||
		len(origins) > 1 || r.Header.Get("Origin") != "" ||
		len(r.Header.Values("Sec-WebSocket-Extensions")) > 0 || !websocket.IsWebSocketUpgrade(r) {
		http.Error(w, "invalid upgrade", 400)
		return
	}
	c := s.admit(s.clientIP(r))
	if c == nil {
		http.Error(w, "busy", 429)
		return
	}
	defer func() {
		if c.Conn != nil {
			c.Close()
		}
		s.mu.Lock()
		s.release(c)
		delete(s.sockets, c.Conn)
		s.mu.Unlock()
		s.wg.Done()
	}()
	up := websocket.Upgrader{HandshakeTimeout: s.cfg.AuthTimeout, CheckOrigin: func(*http.Request) bool { return true }}
	ws, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	c.Conn = ws
	now := time.Now()
	c.deadline = now.Add(s.cfg.AuthTimeout)
	s.mu.Lock()
	stopped := s.stopped
	s.sockets[ws] = true
	s.mu.Unlock()
	if stopped {
		goingAway(ws)
		return
	}
	ws.SetReadLimit(4096)
	if path == p.PathHost {
		ws.SetReadLimit(p.MaxControlBytes)
	}
	ws.SetReadDeadline(c.deadline)
	var challenge p.Frame
	// /data answers the one-time challenge already delivered via open_data.
	if path != p.PathData {
		challenge = p.Frame{V: 1, Type: "challenge", Domain: s.domain, Path: path, Nonce: p.Random(32), TS: now.UnixMilli(), Exp: c.deadline.UnixMilli()}
		if s.write(ws, challenge) != nil {
			return
		}
	}
	m, err := p.Read(ws)
	if time.Now().After(c.deadline) {
		s.reject(ws, "timeout")
		return
	}
	if err != nil {
		s.reject(ws, "protocol")
		return
	}
	switch {
	case path == p.PathHost && m.Type == "host_auth":
		s.control(c, m, challenge)
	case path == p.PathClient && m.Type == "client_auth":
		s.client(c, m, challenge)
	case path == p.PathData && m.Type == "data_auth":
		s.data(c, m)
	default:
		s.reject(ws, "protocol")
	}
}

func (s *Server) write(c *websocket.Conn, m p.Frame) error {
	c.SetWriteDeadline(time.Now().Add(s.cfg.WriteTimeout))
	return c.WriteJSON(m)
}

func (s *Server) ping(c *websocket.Conn) error {
	return c.WriteControl(websocket.PingMessage, nil, time.Now().Add(s.cfg.WriteTimeout))
}

func (s *Server) liveness(c *websocket.Conn) {
	refresh := func(string) error { return c.SetReadDeadline(time.Now().Add(s.cfg.PongTimeout)) }
	_ = refresh("")
	c.SetPongHandler(refresh)
}

func (s *Server) reject(c *websocket.Conn, code string) {
	_ = s.write(c, p.Frame{V: 1, Type: "error", Code: code})
}
func goingAway(c *websocket.Conn) {
	_ = c.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(1001, ""), time.Now().Add(time.Second))
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	s.stopped = true
	for _, l := range s.links {
		l.cancel()
	}
	var writers sync.WaitGroup
	for c := range s.sockets {
		writers.Go(func() { goingAway(c) })
	}
	s.mu.Unlock()
	done := make(chan struct{})
	go func() { writers.Wait(); s.wg.Wait(); close(done) }()
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
	case <-timer.C:
	}
	s.mu.Lock()
	for c := range s.sockets {
		c.Close()
	}
	s.mu.Unlock()
	<-done
	return ctx.Err()
}
