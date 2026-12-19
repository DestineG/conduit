package access

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestFilteredInterfaces(t *testing.T) {
	for _, name := range []string{"VirtualBox", "vEthernet", "VMWARE", "VBox", "docker0", "br-123", "veth1", "WSL", "Hyper-V", "Tailscale", "utun0", "tun1", "tap2", "wg0", "WireGuard", "Clash", "Mihomo", "sing-box", "FlClash", "ZeroTier", "虚拟网卡", "蓝牙网络"} {
		if !IsFilteredInterface(name, net.FlagUp) {
			t.Error(name)
		}
	}
	for _, flags := range []net.Flags{0, net.FlagUp | net.FlagLoopback, net.FlagUp | net.FlagPointToPoint} {
		if !IsFilteredInterface("eth0", flags) {
			t.Error(flags)
		}
	}
	if IsFilteredInterface("Wi-Fi", net.FlagUp|net.FlagBroadcast) {
		t.Fatal("physical NIC filtered")
	}
}

func TestDiscoveryCustomUDPPort(t *testing.T) {
	local := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)}
	probe, err := net.ListenUDP("udp4", local)
	if err != nil {
		t.Fatal(err)
	}
	addr := probe.LocalAddr().(*net.UDPAddr)
	probe.Close()
	StartDiscoveryResponder(t.Context(), DiscoveryInfo{Port: addr.Port, HostID: "custom-port"}, nil)
	client, err := net.DialUDP("udp4", nil, addr)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := client.Write([]byte("CONDUIT_DISCOVER")); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 1024)
	n, err := client.Read(buf)
	if err != nil || !strings.Contains(string(buf[:n]), "custom-port") {
		t.Fatal("discovery failed", err)
	}
}

func TestDiscoverySelectedReply(t *testing.T) {
	ips := DetectLANIPs()
	if len(ips) == 0 {
		t.Skip("no private LAN interface")
	}
	ip := net.ParseIP(ips[0])
	client, err := net.ListenUDP("udp4", &net.UDPAddr{IP: ip})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	probe, err := net.ListenUDP("udp4", &net.UDPAddr{})
	if err != nil {
		t.Fatal(err)
	}
	port := probe.LocalAddr().(*net.UDPAddr).Port
	probe.Close()
	StartDiscoveryResponder(t.Context(), DiscoveryInfo{BindHost: ips[0], Port: port, WSPort: 43210}, nil)
	client.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := client.WriteToUDP([]byte("CONDUIT_DISCOVER"), &net.UDPAddr{IP: ip, Port: port}); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 1024)
	n, from, err := client.ReadFromUDP(buf)
	if err != nil || !from.IP.Equal(ip) || !strings.Contains(string(buf[:n]), `"ws_port":43210`) {
		t.Fatalf("reply from %v: %s (%v)", from, buf[:n], err)
	}
}

func TestDiscoverySourceAllowed(t *testing.T) {
	selected := []*net.IPNet{{IP: net.ParseIP("192.168.1.50"), Mask: net.CIDRMask(25, 32)}}
	for ip, want := range map[string]bool{"192.168.1.1": true, "192.168.1.126": true, "192.168.1.129": false, "192.168.2.1": false, "127.0.0.1": false} {
		if discoverySourceAllowed(net.ParseIP(ip), selected) != want {
			t.Error(ip)
		}
	}
	if discoverySourceAllowed(net.ParseIP("192.168.1.1"), nil) {
		t.Fatal("no selected interface")
	}
}

func TestDiscoverySelection(t *testing.T) {
	for _, addr := range []string{"127.0.0.1", "169.254.1.1", "198.18.0.0", "198.19.255.255", "8.8.8.8", "fd00::1"} {
		if matchesLAN(net.ParseIP(addr), "") {
			t.Error(addr)
		}
	}
	ip := net.ParseIP("192.168.2.3")
	for _, bind := range []string{"", "0.0.0.0", "::", ip.String()} {
		if !matchesLAN(ip, bind) {
			t.Error(bind)
		}
	}
	if matchesLAN(ip, "192.168.2.4") || len(DetectLANIPsForBind("127.0.0.1")) != 0 {
		t.Fatal("wrong bound interface")
	}
	for port, want := range map[int]int{-1: DefaultDiscoveryPort, 0: DefaultDiscoveryPort, 19999: 19999} {
		if (DiscoveryInfo{Port: port}).discoveryPort() != want {
			t.Error(port)
		}
	}
}

func TestPINRateAndConsumption(t *testing.T) {
	registry := NewShortCodeRegistry()
	code := registry.Issue("conduit://pair?secret", time.Minute)
	request := func(ip, method, code string, want int) {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/pair/pin", strings.NewReader(fmt.Sprintf(`{"pin":%q}`, code)))
		req.RemoteAddr = ip + ":5000"
		req.Header.Set("X-Forwarded-For", "127.0.0.1")
		rec := httptest.NewRecorder()
		registry.HTTPHandler().ServeHTTP(rec, req)
		if rec.Code != want || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("status %d, expected %d", rec.Code, want)
		}
		if want == 200 && !strings.Contains(rec.Body.String(), `"pair_uri":"conduit://pair?secret"`) {
			t.Fatal(rec.Body)
		}
	}
	request("8.8.8.8", "POST", code, 403)
	request("192.168.1.1", "GET", code, 405)
	request("192.168.1.1", "POST", "1234ab", 400)
	request("192.168.1.1", "POST", code, 200)
	request("192.168.1.1", "POST", code, 404)
	for i := 0; i < 2; i++ {
		request("192.168.1.1", "POST", code, 404)
	}
	request("192.168.1.1", "POST", code, 429)
	for i := 0; i < 15; i++ {
		request(fmt.Sprintf("10.0.0.%d", i+1), "POST", code, 404)
	}
	request("127.0.0.1", "POST", code, 429)
}

func TestDynamicDiscoveryPacket(t *testing.T) {
	active := false
	d := DiscoveryInfo{HostID: "id", DisplayName: "Name", WSPort: 19001, PairingActive: func() bool { return active }, HostPublicKey: []byte("abcdefghij")}
	for i := range 2 {
		active = i == 1
		var m map[string]any
		if err := json.Unmarshal(d.packet(), &m); err != nil || len(m) != 6 || m["v"] != float64(1) || m["ws_port"] != float64(19001) || m["pairing_active"] != active || m["host_id"] != "id" || m["display_name"] != "Name" || m["ed25519_fingerprint"] != "6162636465666768" || DiscoveryUDPPort != 18421 {
			t.Fatal(m, err)
		}
	}
}

func TestWSRoutesAndPendingShutdown(t *testing.T) {
	s := NewServer(ServerConfig{Addr: "127.0.0.1:0"}, nil, nil, nil)
	addr, err := s.Start(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	d := websocket.Dialer{Subprotocols: []string{SubprotocolConfirmV1}}
	for _, path := range []string{"/", "/ws/other", "/pair-code", "/ws"} {
		_, res, err := d.Dial("ws://"+addr+path, http.Header{"Origin": {"https://outside.example"}})
		if err == nil || res == nil {
			t.Fatal(path, err)
		}
		res.Body.Close()
		if path == "/ws" && res.StatusCode != 403 || path != "/ws" && res.StatusCode != 404 {
			t.Fatal(path, res.StatusCode)
		}
	}
	ws, _, err := d.Dial("ws://"+addr+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	if ws.Subprotocol() != SubprotocolConfirmV1 {
		t.Fatal(ws.Subprotocol())
	}
	if err := s.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	ws.SetReadDeadline(time.Now().Add(time.Second))
	if _, _, err := ws.ReadMessage(); !websocket.IsCloseError(err, 1001) {
		t.Fatal(err)
	}
}
