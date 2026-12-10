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
			if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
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
	HostID          string `json:"host_id"`
	DisplayName     string `json:"display_name"`
	Port            int    `json:"port"`
	ProtocolVersion uint32 `json:"protocol_version"`
	WSPath          string `json:"ws_path"`
}

// StartDiscoveryResponder answers UDP LAN discovery probes on port 18421.
func StartDiscoveryResponder(ctx context.Context, info DiscoveryInfo, logger *log.Logger) {
	if info.WSPath == "" {
		info.WSPath = "/ws"
	}
	if info.ProtocolVersion == 0 {
		info.ProtocolVersion = ProtocolVersion
	}
	addr := &net.UDPAddr{IP: net.IPv4zero, Port: DiscoveryUDPPort}
	conn, err := net.ListenUDP("udp4", addr)
	if err != nil {
		if logger != nil {
			logger.Printf("lan discovery bind :%d skipped: %v", DiscoveryUDPPort, err)
		}
		return
	}
	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()
	go func() {
		buf := make([]byte, 1024)
		respBytes, _ := json.Marshal(info)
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
			msg := strings.TrimSpace(string(buf[:n]))
			if strings.Contains(msg, "CONDUIT_DISCOVER") {
				_, _ = conn.WriteToUDP(respBytes, remote)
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
