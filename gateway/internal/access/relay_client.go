package access

import (
	"context"
	"errors"
	"math/rand/v2"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	p "github.com/conduit-dev/conduit/gateway/internal/relay/protocol"
	"github.com/gorilla/websocket"
)

type RelayConfig struct {
	URL, Domain   string
	MaxStreams    int // zero defaults to 12 concurrent data tunnels
	AllowInsecure bool
	// A custom dialer permits local ws:// loopback integration tests.
	Dialer *websocket.Dialer
}

type RelayClient struct {
	engine                            *SessionEngine
	domain, base                      string
	dialer                            websocket.Dialer
	changed                           chan struct{}
	kicks                             chan string
	maxStreams                        int
	challengeTimeout, openDataTimeout time.Duration
}

func NewRelayClient(cfg RelayConfig, e *SessionEngine) (*RelayClient, error) {
	u, err := url.Parse(cfg.URL)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" && u.Path != "/" ||
		strings.ContainsAny(cfg.URL, "?#") ||
		u.Scheme != "wss" && !((cfg.AllowInsecure || cfg.Dialer != nil) && u.Scheme == "ws" && IsLoopbackAddr(u.Hostname())) {
		return nil, errors.New("relay URL must be a wss:// origin")
	}
	urlHost := strings.ToLower(u.Hostname())
	if cfg.Domain == "" {
		cfg.Domain = urlHost
	}
	cfg.Domain = strings.ToLower(strings.TrimSpace(cfg.Domain))
	if !p.ValidDomain(cfg.Domain) {
		return nil, errors.New("invalid relay domain")
	}
	if u.Scheme == "wss" && cfg.Domain != urlHost {
		return nil, errors.New("relay-domain must match relay-url hostname")
	}
	if cfg.MaxStreams < 0 {
		return nil, errors.New("invalid relay max streams")
	}
	if cfg.MaxStreams == 0 {
		cfg.MaxStreams = 12
	}
	if cfg.Dialer == nil {
		cfg.Dialer = websocket.DefaultDialer
	}
	r := &RelayClient{
		maxStreams:       cfg.MaxStreams,
		challengeTimeout: DefaultRelayChallengeTimeout,
		openDataTimeout:  DefaultRelayOpenDataTimeout,
		engine:           e,
		domain:           cfg.Domain,
		base:             u.Scheme + "://" + u.Host,
		dialer:           *cfg.Dialer,
		changed:          make(chan struct{}, 1),
		kicks:            make(chan string, p.MaxDevicesPerHost),
	}
	r.dialer.EnableCompression = false
	r.dialer.HandshakeTimeout = DefaultRelayDialTimeout
	e.relay.Store(r)
	return r, nil
}

func (r *RelayClient) Endpoint() string { return r.base + p.PathClient }
func (r *RelayClient) NotifyDevicesChanged() {
	select {
	case r.changed <- struct{}{}:
	default:
	}
}

func (r *RelayClient) KickDevice(id string) {
	select {
	case r.kicks <- id:
	default:
		r.NotifyDevicesChanged()
	}
}

func (e *SessionEngine) KickDevice(id string) {
	if r := e.relay.Load(); r != nil {
		r.KickDevice(id)
	}
}

func (r *RelayClient) Run(ctx context.Context) {
	backoff := 500 * time.Millisecond
	for ctx.Err() == nil {
		stable := r.connect(ctx)
		if ctx.Err() != nil {
			return
		}
		if stable {
			backoff = 500 * time.Millisecond
		}
		delay := rand.N(backoff)
		r.engine.logger.Printf("relay disconnected, retrying in %v", delay)
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
		backoff = min(backoff*2, 30*time.Second)
	}
}

func (r *RelayClient) dial(ctx context.Context, path string) (*websocket.Conn, error) {
	dial, cancel := context.WithTimeout(ctx, DefaultRelayDialTimeout)
	defer cancel()
	ws, resp, err := r.dialer.DialContext(dial, r.base+path, nil)
	if resp != nil {
		resp.Body.Close()
	}
	return ws, err
}

func (r *RelayClient) devices(ctx context.Context) ([]p.Device, error) {
	list, err := r.engine.store.ListActiveDevices(ctx)
	if err != nil {
		return nil, err
	}
	ds := make([]p.Device, 0, len(list))
	for _, d := range list {
		entry := p.NewDevice(r.domain, r.engine.hostID.HostID, d.Ed25519Pub)
		if entry.DeviceID != d.DeviceID {
			return nil, p.ErrInvalid
		}
		ds = append(ds, entry)
	}
	slices.SortFunc(ds, func(a, b p.Device) int { return strings.Compare(a.DeviceID, b.DeviceID) })
	if !p.ValidDevices(r.domain, r.engine.hostID.HostID, ds) {
		return nil, p.ErrInvalid
	}
	return ds, nil
}

func (r *RelayClient) sign(m *p.Frame, ch p.Frame) {
	h := r.engine.hostID
	m.Sign(h.Ed25519Priv, r.domain, h.HostID, ch)
}

// Only the relay can check expiry against its clock. Keep the signed values intact.
func validRelayWindow(m p.Frame, maxMs int64) bool {
	return m.TS > 0 && m.Exp > m.TS && m.Exp < 1<<53 && m.Exp-m.TS <= maxMs
}

type controlSession struct {
	*RelayClient
	ws         *websocket.Conn
	generation string
	rev        int64
	devices    []p.Device
	wg         sync.WaitGroup
	mu         sync.Mutex
	streams    map[string]stream
}

type stream struct {
	device string
	cancel context.CancelFunc
}

func (r *RelayClient) connect(parent context.Context) bool {
	ws, err := r.dial(parent, p.PathHost)
	if err != nil {
		return false
	}
	ctx, cancel := context.WithCancel(parent)
	s := &controlSession{RelayClient: r, ws: ws, rev: 1, streams: map[string]stream{}}
	stop := context.AfterFunc(ctx, func() { ws.Close() })
	defer func() { cancel(); stop(); ws.Close(); s.wg.Wait() }()
	ws.SetReadLimit(p.MaxControlBytes)
	ws.SetReadDeadline(time.Now().Add(r.challengeTimeout))
	ch, err := p.Read(ws)
	if err != nil || ch.Type != "challenge" || ch.Domain != r.domain || ch.Path != p.PathHost || !validRelayWindow(ch, p.MaxChallengeWindowMs) {
		return false
	}
	register, finish := context.WithTimeout(ctx, r.challengeTimeout)
	defer finish()
	deadline, _ := register.Deadline()
	ws.SetReadDeadline(deadline)
	s.generation = ch.Nonce
	s.devices, err = r.devices(register)
	if err != nil {
		return false
	}
	auth := p.Frame{V: 1, Type: "host_auth", HostID: r.engine.hostID.HostID, Rev: 1, Devices: s.devices}
	r.sign(&auth, ch)
	ws.SetWriteDeadline(deadline)
	if ws.WriteJSON(auth) != nil {
		return false
	}
	ok, err := p.Read(ws)
	if err != nil || ok.Type != "host_auth_ok" || ok.Generation != ch.Nonce || ok.Rev != 1 {
		return false
	}
	finish()
	start := time.Now()
	s.loop(ctx)
	return time.Since(start) >= 30*time.Second
}

func (s *controlSession) loop(ctx context.Context) {
	p.Liveness(s.ws)
	type receivedFrame struct {
		p.Frame
		at time.Time
	}
	incoming := make(chan receivedFrame)
	s.wg.Go(func() {
		defer close(incoming)
		for {
			m, err := p.Read(s.ws)
			if err != nil {
				return
			}
			select {
			case incoming <- receivedFrame{m, time.Now()}:
			case <-ctx.Done():
				return
			}
		}
	})
	ping := time.NewTicker(p.DefaultPingInterval)
	reconcile := time.NewTicker(2 * time.Second)
	defer ping.Stop()
	defer reconcile.Stop()
	var ack <-chan time.Time
	for {
		// Keep reading control traffic while waiting for the sole outstanding
		// acknowledgment. Device events remain queued until it arrives.
		kicks, changed, tick := s.kicks, s.changed, reconcile.C
		if ack != nil {
			kicks = nil
			changed = nil
			tick = nil
		}
		var kick string
		select {
		case <-ctx.Done():
			return
		case <-ack:
			return
		case <-ping.C:
			if p.Ping(s.ws) != nil {
				return
			}
			continue
		case m, ok := <-incoming:
			if !ok || m.Generation != s.generation {
				return
			}
			switch m.Type {
			case "devices_ack":
				if ack == nil || m.Rev != s.rev {
					return
				}
				ack = nil
			case "open_data":
				if m.Rev == s.rev && ack == nil {
					s.open(ctx, m.Frame, m.at)
				}
			default:
				return
			}
			continue
		case kick = <-kicks:
		case <-changed:
		case <-tick:
		}
		update := p.Frame{V: 1, Generation: s.generation, Rev: s.rev + 1}
		if kick != "" {
			idx := s.index(kick)
			if idx < 0 {
				continue
			}
			update.Type = "kick_device"
			update.DeviceID = kick
			s.devices = slices.Delete(s.devices, idx, idx+1)
		} else {
			list, err := s.RelayClient.devices(ctx)
			if err != nil {
				return
			}
			if slices.Equal(list, s.devices) {
				continue
			}
			update.Type = "sync_devices"
			update.Devices = list
			s.devices = list
		}
		s.cancelRemoved()
		s.rev++
		s.sign(&update, p.Frame{})
		if p.Write(s.ws, update) != nil {
			return
		}
		ack = time.After(DefaultRelayControlAckTimeout)
	}
}

func (s *controlSession) index(id string) int {
	return slices.IndexFunc(s.devices, func(d p.Device) bool { return d.DeviceID == id })
}

func (s *controlSession) cancelRemoved() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, stream := range s.streams {
		if s.index(stream.device) < 0 {
			stream.cancel()
		}
	}
}
