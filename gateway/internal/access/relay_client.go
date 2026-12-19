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
	URL, Domain string
	// A custom dialer permits local ws:// loopback integration tests.
	Dialer *websocket.Dialer
}

type RelayClient struct {
	engine       *SessionEngine
	domain, base string
	dialer       websocket.Dialer
	changed      chan struct{}
	kicks        chan string
}

func NewRelayClient(cfg RelayConfig, e *SessionEngine) (*RelayClient, error) {
	u, err := url.Parse(cfg.URL)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" && u.Path != "/" ||
		strings.ContainsAny(cfg.URL, "?#") ||
		u.Scheme != "wss" && !(cfg.Dialer != nil && u.Scheme == "ws" && IsLoopbackAddr(u.Hostname())) {
		return nil, errors.New("relay URL must be a wss:// origin")
	}
	if cfg.Domain == "" {
		cfg.Domain = strings.ToLower(u.Hostname())
	}
	if !p.ValidDomain(cfg.Domain) {
		return nil, errors.New("invalid relay domain")
	}
	if cfg.Dialer == nil {
		cfg.Dialer = websocket.DefaultDialer
	}
	r := &RelayClient{engine: e, domain: cfg.Domain, base: u.Scheme + "://" + u.Host, dialer: *cfg.Dialer, changed: make(chan struct{}, 1), kicks: make(chan string, 64)}
	r.dialer.EnableCompression = false
	r.dialer.HandshakeTimeout = 6 * time.Second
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
	dial, cancel := context.WithTimeout(ctx, 6*time.Second)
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
	ws.SetReadLimit(16384)
	ws.SetReadDeadline(time.Now().Add(5 * time.Second))
	ch, err := p.Read(ws)
	if err != nil || ch.Type != "challenge" || ch.Domain != r.domain || ch.Path != p.PathHost || ch.Exp-ch.TS > 5000 || ch.Exp <= time.Now().UnixMilli() {
		return false
	}
	s.generation = ch.Nonce
	s.devices, err = r.devices(ctx)
	if err != nil {
		return false
	}
	auth := p.Frame{V: 1, Type: "host_auth", HostID: r.engine.hostID.HostID, Rev: 1, Devices: s.devices}
	r.sign(&auth, ch)
	if p.Write(ws, auth) != nil {
		return false
	}
	ok, err := p.Read(ws)
	if err != nil || ok.Type != "host_auth_ok" || ok.Generation != ch.Nonce || ok.Rev != 1 {
		return false
	}
	start := time.Now()
	s.loop(ctx)
	return time.Since(start) >= 30*time.Second
}

func (s *controlSession) loop(ctx context.Context) {
	p.Liveness(s.ws)
	incoming := make(chan p.Frame)
	s.wg.Go(func() {
		defer close(incoming)
		for {
			m, err := p.Read(s.ws)
			if err != nil {
				return
			}
			select {
			case incoming <- m:
			case <-ctx.Done():
				return
			}
		}
	})
	ping := time.NewTicker(15 * time.Second)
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
					s.open(ctx, m)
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
		ack = time.After(5 * time.Second)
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
