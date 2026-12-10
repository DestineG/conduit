package transport

import (
	"net"
	"strings"
)

type NetInterfaceInfo struct {
	Name  string
	Flags net.Flags
	IPs   []net.IP
}

var virtualIfaceKeywords = []string{
	"vethernet",
	"wsl",
	"hyper-v",
	"docker",
	"vmware",
	"vmnet",
	"virtualbox",
	"vbox",
	"tailscale",
	"zerotier",
	"loopback",
	"pseudo",
	"teredo",
	"isatap",
	"bluetooth",
	"utun",
	"wg0",
	"wireguard",
	"npcap",
	"meta",
	"mihomo",
	"clash",
	"tun",
}

func isVirtualInterfaceName(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	for _, kw := range virtualIfaceKeywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func isRFC1918PrivateIPv4(ip net.IP) bool {
	ip4 := ip.To4()
	if ip4 == nil {
		return false
	}
	if ip4[0] == 10 {
		return true
	}
	if ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31 {
		return true
	}
	if ip4[0] == 192 && ip4[1] == 168 {
		return true
	}
	return false
}

// SelectPhysicalLANIPv4 picks the best physical LAN IPv4 address from a list of network interfaces,
// skipping loopback, 169.254.* link-local, and virtual adapters (vEthernet/WSL/Hyper-V/Docker/VMware/VPN).
func SelectPhysicalLANIPv4(ifaces []NetInterfaceInfo) string {
	var bestPrivate string
	var bestPrivateScore int
	var fallbackPublic string

	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if isVirtualInterfaceName(iface.Name) {
			continue
		}
		lowerName := strings.ToLower(iface.Name)
		score := 1
		if strings.Contains(lowerName, "wi-fi") || strings.Contains(lowerName, "wifi") || strings.Contains(lowerName, "wlan") {
			score = 3
		} else if strings.Contains(lowerName, "ethernet") || strings.Contains(lowerName, "以太网") || strings.HasPrefix(lowerName, "en") || strings.HasPrefix(lowerName, "eth") {
			score = 2
		}

		for _, ip := range iface.IPs {
			ip4 := ip.To4()
			if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() || ip4.IsLinkLocalMulticast() || ip4.IsUnspecified() {
				continue
			}
			if isRFC1918PrivateIPv4(ip4) {
				if bestPrivate == "" || score > bestPrivateScore {
					bestPrivate = ip4.String()
					bestPrivateScore = score
				}
			} else if fallbackPublic == "" {
				fallbackPublic = ip4.String()
			}
		}
	}
	if bestPrivate != "" {
		return bestPrivate
	}
	return fallbackPublic
}

// DetectPhysicalLANIPv4 inspects the host's active network interfaces and returns the best physical LAN IPv4.
func DetectPhysicalLANIPv4() string {
	sysIfaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	infos := make([]NetInterfaceInfo, 0, len(sysIfaces))
	for _, iface := range sysIfaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		var ips []net.IP
		for _, a := range addrs {
			switch v := a.(type) {
			case *net.IPNet:
				ips = append(ips, v.IP)
			case *net.IPAddr:
				ips = append(ips, v.IP)
			}
		}
		infos = append(infos, NetInterfaceInfo{
			Name:  iface.Name,
			Flags: iface.Flags,
			IPs:   ips,
		})
	}
	return SelectPhysicalLANIPv4(infos)
}
