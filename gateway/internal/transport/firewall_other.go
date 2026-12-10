//go:build !windows

package transport

import "errors"

const (
	FirewallRuleTCPName   = "Conduit Gateway TCP 18420"
	FirewallRuleUDPName   = "Conduit Gateway UDP 18421"
	FirewallAllowedSubnet = "LocalSubnet,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,100.64.0.0/10"
)

type FirewallRuleStatus struct {
	Name        string `json:"name"`
	Exists      bool   `json:"exists"`
	Enabled     bool   `json:"enabled"`
	Program     string `json:"program,omitempty"`
	PathMatches bool   `json:"path_matches"`
}

type FirewallStatus struct {
	Supported bool               `json:"supported"`
	State     string             `json:"state"`
	ExePath   string             `json:"exe_path"`
	TCP       FirewallRuleStatus `json:"tcp"`
	UDP       FirewallRuleStatus `json:"udp"`
}

func CheckFirewallStatus(exePath string) FirewallStatus {
	return FirewallStatus{Supported: false, State: "unsupported", ExePath: exePath}
}

func EnableFirewallRules(exePath string) error {
	return EnableFirewallRulesForPorts(exePath, DefaultWSPort, DefaultDiscoveryPort)
}

func EnableFirewallRulesForPorts(exePath string, tcpPort, udpPort int) error {
	return errors.New("automatic firewall configuration is only supported on Windows")
}

func DisableFirewallRules() error {
	return errors.New("automatic firewall configuration is only supported on Windows")
}

func IsProcessElevated() bool { return false }

func LaunchElevatedFirewallCommand(exePath, action string) error {
	return errors.New("UAC elevation is only supported on Windows")
}
