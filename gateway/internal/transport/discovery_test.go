package transport

import (
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"
)

func TestSelectPhysicalLANIPv4(t *testing.T) {
	ifaces := []NetInterfaceInfo{
		{Name: "Loopback Pseudo-Interface 1", Flags: net.FlagUp | net.FlagLoopback, IPs: []net.IP{net.ParseIP("127.0.0.1")}},
		{Name: "vEthernet (WSL (Hyper-V firewall))", Flags: net.FlagUp, IPs: []net.IP{net.ParseIP("172.20.16.1")}},
		{Name: "DockerNAT", Flags: net.FlagUp, IPs: []net.IP{net.ParseIP("10.0.75.1")}},
		{Name: "Ethernet 2", Flags: net.FlagUp, IPs: []net.IP{net.ParseIP("169.254.12.34")}},
		{Name: "Ethernet", Flags: net.FlagUp, IPs: []net.IP{net.ParseIP("192.168.1.50")}},
		{Name: "Wi-Fi", Flags: net.FlagUp, IPs: []net.IP{net.ParseIP("172.27.0.80")}},
	}
	got := SelectPhysicalLANIPv4(ifaces)
	if got != "172.27.0.80" {
		t.Fatalf("expected physical Wi-Fi 172.27.0.80, got %q", got)
	}
}

func TestDiscoveryServerProbeResponse(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := NewDiscoveryServer(DiscoveryConfig{
		Port:             0,
		HostID:           "host-abc123",
		DisplayName:      "DEV-PC",
		WSPort:           18420,
		LANIP:            "172.27.0.80",
		HostEd25519Pub:   repeatByte(0x55, 32),
		IsPairingActive:  func() bool { return true },
		DisableBroadcast: true,
	})
	// Use explicit port 0 by overriding after NewDiscoveryServer (since NewDiscoveryServer defaults 0->18421).
	srv.cfg.Port = 0
	boundAddr, err := srv.Start(ctx)
	if err != nil {
		t.Fatalf("start discovery: %v", err)
	}

	udpAddr, err := net.ResolveUDPAddr("udp4", boundAddr)
	if err != nil {
		t.Fatalf("resolve addr: %v", err)
	}
	udpAddr.IP = net.ParseIP("127.0.0.1")

	cli, err := net.DialUDP("udp4", nil, udpAddr)
	if err != nil {
		t.Fatalf("dial udp: %v", err)
	}
	defer cli.Close()

	if _, err := cli.Write([]byte(DiscoveryProbeMagic)); err != nil {
		t.Fatalf("write probe: %v", err)
	}
	_ = cli.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 2048)
	n, err := cli.Read(buf)
	if err != nil {
		t.Fatalf("read beacon: %v", err)
	}
	var beacon DiscoveryBeacon
	if err := json.Unmarshal(buf[:n], &beacon); err != nil {
		t.Fatalf("unmarshal beacon: %v", err)
	}
	if beacon.V != 1 || beacon.HostID != "host-abc123" || beacon.WSPort != 18420 || beacon.LANIP != "172.27.0.80" || !beacon.PairingActive || beacon.Ed25519Fingerprint == "" {
		t.Fatalf("unexpected beacon: %+v", beacon)
	}
}
