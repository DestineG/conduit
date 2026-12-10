package transport

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"time"
)

const (
	DefaultDiscoveryPort  = 18421
	DiscoveryProbeMagic   = "CONDUIT_DISCOVER_V1"
	DiscoveryBroadcastInt = 5 * time.Second
)

// DiscoveryBeacon is the public, secret-free LAN discovery payload broadcast over UDP 18421.
type DiscoveryBeacon struct {
	V                  int    `json:"v"`
	HostID             string `json:"host_id"`
	DisplayName        string `json:"display_name"`
	WSPort             int    `json:"ws_port"`
	LANIP              string `json:"lan_ip"`
	Ed25519Fingerprint string `json:"ed25519_fingerprint"`
	PairingActive      bool   `json:"pairing_active"`
}

type DiscoveryConfig struct {
	Port             int
	HostID           string
	DisplayName      string
	WSPort           int
	LANIP            string
	DynamicLANIP     func() string
	HostEd25519Pub   []byte
	IsPairingActive  func() bool
	DisableBroadcast bool
}

type DiscoveryServer struct {
	cfg  DiscoveryConfig
	conn *net.UDPConn
}

func ComputeFingerprint(pub []byte) string {
	sum := sha256.Sum256(pub)
	return hex.EncodeToString(sum[:8])
}

func NewDiscoveryServer(cfg DiscoveryConfig) *DiscoveryServer {
	if cfg.Port <= 0 {
		cfg.Port = DefaultDiscoveryPort
	}
	return &DiscoveryServer{cfg: cfg}
}

func (d *DiscoveryServer) beaconBytes() []byte {
	active := false
	if d.cfg.IsPairingActive != nil {
		active = d.cfg.IsPairingActive()
	}
	lanIP := d.cfg.LANIP
	if d.cfg.DynamicLANIP != nil {
		if fresh := d.cfg.DynamicLANIP(); fresh != "" {
			lanIP = fresh
		}
	} else if !d.cfg.DisableBroadcast {
		if fresh := DetectPhysicalLANIPv4(); fresh != "" {
			lanIP = fresh
		}
	}
	b := DiscoveryBeacon{
		V:                  1,
		HostID:             d.cfg.HostID,
		DisplayName:        d.cfg.DisplayName,
		WSPort:             d.cfg.WSPort,
		LANIP:              lanIP,
		Ed25519Fingerprint: ComputeFingerprint(d.cfg.HostEd25519Pub),
		PairingActive:      active,
	}
	raw, _ := json.Marshal(b)
	return raw
}

// Start binds UDP and responds to CONDUIT_DISCOVER_V1 probes (and broadcasts periodically on LAN).
// Returns the actual bound UDP address.
func (d *DiscoveryServer) Start(ctx context.Context) (string, error) {
	addr := &net.UDPAddr{IP: net.IPv4zero, Port: d.cfg.Port}
	conn, err := net.ListenUDP("udp4", addr)
	if err != nil {
		return "", fmt.Errorf("listen udp :%d: %w", d.cfg.Port, err)
	}
	d.conn = conn

	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()

	go d.readLoop(ctx, conn)
	if !d.cfg.DisableBroadcast {
		go d.broadcastLoop(ctx, conn)
	}
	return conn.LocalAddr().String(), nil
}

func (d *DiscoveryServer) readLoop(ctx context.Context, conn *net.UDPConn) {
	buf := make([]byte, 2048)
	for {
		n, remote, err := conn.ReadFromUDP(buf)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			continue
		}
		if bytes.HasPrefix(bytes.TrimSpace(buf[:n]), []byte(DiscoveryProbeMagic)) {
			_, _ = conn.WriteToUDP(d.beaconBytes(), remote)
		}
	}
}

func (d *DiscoveryServer) broadcastLoop(ctx context.Context, conn *net.UDPConn) {
	bcastAddr := &net.UDPAddr{IP: net.IPv4bcast, Port: d.cfg.Port}
	ticker := time.NewTicker(DiscoveryBroadcastInt)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, _ = conn.WriteToUDP(d.beaconBytes(), bcastAddr)
		}
	}
}
