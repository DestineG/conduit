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

const DiscoveryUDPPort = 18421

// DetectLANIPs returns non-loopback private IPv4 addresses suitable for LAN pairing.
func DetectLANIPs() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []string
	seen := make(map[string]bool)
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		low := strings.ToLower(iface.Name)
		if strings.Contains(low, "virtual") || strings.Contains(low, "vethernet") || strings.Contains(low, "vmware") || strings.Contains(low, "vbox") {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipNet.IP.To4()
			if ip == nil || ip.IsLoopback() || !ip.IsPrivate() {
				continue
			}
			s := ip.String()
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	return out
}

type DiscoveryInfo struct {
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

// Announce only on private IPv4 networks, never on a public interface.
func (info DiscoveryInfo) broadcast(conn *net.UDPConn) {
	addrs, _ := net.InterfaceAddrs()
	for _, addr := range addrs {
		network, ok := addr.(*net.IPNet)
		if !ok || !network.IP.IsPrivate() {
			continue
		}
		ip := network.IP.To4()
		if ip == nil || len(network.Mask) != 4 {
			continue
		}
		dst := make(net.IP, 4)
		for i := range ip {
			dst[i] = ip[i] | ^network.Mask[i]
		}
		if dst.IsPrivate() {
			_, _ = conn.WriteToUDP(info.packet(), &net.UDPAddr{IP: dst, Port: DiscoveryUDPPort})
		}
	}
}

func StartDiscoveryResponder(ctx context.Context, info DiscoveryInfo, logger *log.Logger) {
	addr := &net.UDPAddr{IP: net.IPv4zero, Port: DiscoveryUDPPort}
	conn, err := net.ListenUDP("udp4", addr)
	if err != nil {
		if logger != nil {
			logger.Printf("lan discovery bind :%d skipped: %v", DiscoveryUDPPort, err)
		}
		return
	}
	go func() {
		defer conn.Close()
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			info.broadcast(conn)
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
				_, _ = conn.WriteToUDP(info.packet(), remote)
			}
		}
	}()
}

// ParseListenPort extracts the TCP port from an addr like "0.0.0.0:18420".
func ParseListenPort(addr string) int {
	_, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return 18420
	}
	var p int
	_, _ = fmt.Sscanf(portStr, "%d", &p)
	if p <= 0 {
		return 18420
	}
	return p
}
