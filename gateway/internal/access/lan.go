package access

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"strings"
	"time"
)

const DiscoveryUDPPort = DefaultDiscoveryPort

// IsFilteredInterface identifies interfaces unsuitable for LAN discovery.
func IsFilteredInterface(name string, flags net.Flags) bool {
	if flags&net.FlagUp == 0 || flags&(net.FlagLoopback|net.FlagPointToPoint) != 0 {
		return true
	}
	name = strings.ToLower(name)
	for _, part := range []string{
		"virtual", "vethernet", "vmware", "vbox", "docker", "br-", "veth", "wsl",
		"hyper-v", "tailscale", "utun", "tun", "tap", "wg", "wireguard", "clash", "mihomo",
		"sing-box", "flclash", "zerotier", "虚拟", "蓝牙",
	} {
		if strings.Contains(name, part) {
			return true
		}
	}
	return false
}

func matchesLAN(ip net.IP, bindHost string) bool {
	ip = ip.To4()
	if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() || (ip[0] == 198 && ip[1]&0xfe == 18) || !ip.IsPrivate() {
		return false
	}
	return bindHost == "" || bindHost == "0.0.0.0" || bindHost == "::" || ip.Equal(net.ParseIP(bindHost))
}

// Pairing and announcements must use the same interfaces and IPv4 addresses.
func lanNetworks(bindHost string) []*net.IPNet {
	ifaces, _ := net.Interfaces()
	var out []*net.IPNet
	for _, iface := range ifaces {
		if IsFilteredInterface(iface.Name, iface.Flags) {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && matchesLAN(n.IP, bindHost) {
				out = append(out, n)
			}
		}
	}
	return out
}

func DetectLANIPs() []string { return DetectLANIPsForBind("") }

// DetectLANIPsForBind restricts private IPv4 addresses to the listener host.
func DetectLANIPsForBind(bindHost string) []string {
	var out []string
	seen := map[string]bool{}
	for _, n := range lanNetworks(bindHost) {
		ip := n.IP.String()
		if !seen[ip] {
			seen[ip] = true
			out = append(out, ip)
		}
	}
	return out
}

type DiscoveryInfo struct {
	Port          int
	BindHost      string
	HostID        string
	DisplayName   string
	WSPort        int
	HostPublicKey []byte
	PairingActive func() bool
}

func (info DiscoveryInfo) packet() []byte {
	active := info.PairingActive != nil && info.PairingActive()
	data, _ := json.Marshal(map[string]any{
		"v": 1, "host_id": info.HostID, "display_name": info.DisplayName, "ws_port": info.WSPort, "pairing_active": active,
		"ed25519_fingerprint": fmt.Sprintf("%.8x", info.HostPublicKey),
	})
	return data
}

func (info DiscoveryInfo) discoveryPort() int {
	if info.Port <= 0 {
		return DefaultDiscoveryPort
	}
	return info.Port
}

// Announce only on private IPv4 networks, never on a public interface.
func (info DiscoveryInfo) broadcast(conn *net.UDPConn) {
	for _, network := range lanNetworks(info.BindHost) {
		ip := network.IP.To4()
		if len(network.Mask) != net.IPv4len {
			continue
		}
		dst := make(net.IP, net.IPv4len)
		for i := range ip {
			dst[i] = ip[i] | ^network.Mask[i]
		}
		if dst.IsPrivate() {
			_, _ = conn.WriteToUDP(info.packet(), &net.UDPAddr{IP: dst, Port: info.discoveryPort()})
		}
	}
}

func discoverySourceAllowed(ip net.IP, selected []*net.IPNet) bool {
	for _, network := range selected {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

func StartDiscoveryResponder(ctx context.Context, info DiscoveryInfo, logger *log.Logger) {
	addr := &net.UDPAddr{IP: net.IPv4zero, Port: info.discoveryPort()}
	// Broadcast destinations do not match a socket bound to a unicast IP.
	conn, err := net.ListenUDP("udp4", addr)
	if err != nil {
		if logger != nil {
			logger.Printf("lan discovery bind :%d skipped: %v", addr.Port, err)
		}
		return
	}
	// Clients infer the WebSocket host from the UDP source. Pin egress to
	// the selected address even when multiple NICs share a subnet.
	sender := conn
	restricted := info.BindHost != "" && info.BindHost != "0.0.0.0" && info.BindHost != "::"
	if restricted {
		ip := net.ParseIP(info.BindHost).To4()
		if !matchesLAN(ip, info.BindHost) {
			conn.Close()
			return
		}
		sender, err = net.ListenUDP("udp4", &net.UDPAddr{IP: ip})
		if err != nil {
			conn.Close()
			if logger != nil {
				logger.Printf("lan discovery sender %s skipped: %v", info.BindHost, err)
			}
			return
		}
	}
	go func() {
		defer conn.Close()
		if restricted {
			defer sender.Close()
		}
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			info.broadcast(sender)
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}

	}()
	go func() {
		buf := make([]byte, 1024)

		for {
			_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
			n, remote, err := conn.ReadFromUDP(buf)
			if err != nil {
				select {
				case <-ctx.Done():
					return
				default:
					continue
				}
			}
			if !remote.IP.IsPrivate() && !remote.IP.IsLoopback() {
				continue
			}
			msg := strings.TrimSpace(string(buf[:n]))
			if strings.Contains(msg, "CONDUIT_DISCOVER") {
				if restricted && !discoverySourceAllowed(remote.IP, lanNetworks(info.BindHost)) {
					continue
				}
				_, _ = sender.WriteToUDP(info.packet(), remote)
			}
		}
	}()
}

// ParseListenPort extracts the TCP port from an addr like "0.0.0.0:18420".
func ParseListenPort(addr string) int {
	_, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return DefaultWSPort
	}
	var p int
	_, _ = fmt.Sscanf(portStr, "%d", &p)
	if p <= 0 {
		return DefaultWSPort
	}
	return p
}
