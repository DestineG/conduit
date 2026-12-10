//go:build windows

package transport

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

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
	State     string             `json:"state"` // "allowed" | "missing" | "stale_path"
	ExePath   string             `json:"exe_path"`
	TCP       FirewallRuleStatus `json:"tcp"`
	UDP       FirewallRuleStatus `json:"udp"`
}

func normalizeWindowsPath(p string) string {
	p = strings.TrimSpace(strings.Trim(p, `"`))
	if p == "" {
		return ""
	}
	return strings.ToLower(filepath.Clean(p))
}

// ParseNetshFirewallRuleOutput parses localized (English or zh-CN) `netsh advfirewall firewall show rule verbose` output.
func ParseNetshFirewallRuleOutput(name, output, expectedExe string) FirewallRuleStatus {
	st := FirewallRuleStatus{Name: name}
	lines := strings.Split(output, "\n")
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		colon := strings.IndexAny(line, ":：")
		if colon <= 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:colon]))
		val := strings.TrimSpace(line[colon+1:])
		switch {
		case key == "rule name" || key == "规则名称":
			if strings.EqualFold(val, name) {
				st.Exists = true
			}
		case key == "enabled" || key == "已启用":
			lv := strings.ToLower(val)
			if lv == "yes" || lv == "是" || lv == "true" {
				st.Enabled = true
			}
		case key == "program" || key == "程序":
			st.Program = val
		}
	}
	if st.Exists && expectedExe != "" {
		st.PathMatches = normalizeWindowsPath(st.Program) == normalizeWindowsPath(expectedExe)
	}
	return st
}

func queryFirewallRulesPowerShell(exePath string) (FirewallRuleStatus, FirewallRuleStatus, bool) {
	ps := fmt.Sprintf(`$names = @('%s','%s'); $res = @(); foreach ($n in $names) { $r = Get-NetFirewallRule -DisplayName $n -ErrorAction SilentlyContinue | Select-Object -First 1; if ($r) { $af = $r | Get-NetFirewallApplicationFilter -ErrorAction SilentlyContinue | Select-Object -First 1; $res += [pscustomobject]@{ Name=$n; Exists=$true; Enabled=($r.Enabled.ToString() -eq 'True'); Program=[string]$af.Program } } else { $res += [pscustomobject]@{ Name=$n; Exists=$false; Enabled=$false; Program='' } } }; $res | ConvertTo-Json -Compress`,
		FirewallRuleTCPName, FirewallRuleUDPName)
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", ps)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return FirewallRuleStatus{}, FirewallRuleStatus{}, false
	}
	var items []struct {
		Name    string `json:"Name"`
		Exists  bool   `json:"Exists"`
		Enabled bool   `json:"Enabled"`
		Program string `json:"Program"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(out.Bytes()), &items); err != nil || len(items) < 2 {
		return FirewallRuleStatus{}, FirewallRuleStatus{}, false
	}
	toStatus := func(it struct {
		Name    string `json:"Name"`
		Exists  bool   `json:"Exists"`
		Enabled bool   `json:"Enabled"`
		Program string `json:"Program"`
	}) FirewallRuleStatus {
		st := FirewallRuleStatus{
			Name:    it.Name,
			Exists:  it.Exists,
			Enabled: it.Enabled,
			Program: it.Program,
		}
		if st.Exists && exePath != "" {
			st.PathMatches = normalizeWindowsPath(st.Program) == normalizeWindowsPath(exePath)
		}
		return st
	}
	return toStatus(items[0]), toStatus(items[1]), true
}

func queryFirewallRuleNetsh(name, exePath string) FirewallRuleStatus {
	out, err := exec.Command("netsh", "advfirewall", "firewall", "show", "rule", "name="+name, "verbose").CombinedOutput()
	if err != nil {
		return FirewallRuleStatus{Name: name}
	}
	return ParseNetshFirewallRuleOutput(name, string(out), exePath)
}

func CheckFirewallStatus(exePath string) FirewallStatus {
	if exePath == "" {
		if p, err := os.Executable(); err == nil {
			exePath = p
		}
	}
	tcp, udp, ok := queryFirewallRulesPowerShell(exePath)
	if !ok {
		tcp = queryFirewallRuleNetsh(FirewallRuleTCPName, exePath)
		udp = queryFirewallRuleNetsh(FirewallRuleUDPName, exePath)
	}
	state := "missing"
	if tcp.Exists && tcp.Enabled && udp.Exists && udp.Enabled {
		if tcp.PathMatches && udp.PathMatches {
			state = "allowed"
		} else {
			state = "stale_path"
		}
	}
	return FirewallStatus{
		Supported: true,
		State:     state,
		ExePath:   exePath,
		TCP:       tcp,
		UDP:       udp,
	}
}

func EnableFirewallRules(exePath string) error {
	return EnableFirewallRulesForPorts(exePath, DefaultWSPort, DefaultDiscoveryPort)
}

func EnableFirewallRulesForPorts(exePath string, tcpPort, udpPort int) error {
	if tcpPort <= 0 {
		tcpPort = DefaultWSPort
	}
	if udpPort <= 0 {
		udpPort = DefaultDiscoveryPort
	}
	if exePath == "" {
		var err error
		exePath, err = os.Executable()
		if err != nil {
			return fmt.Errorf("resolve executable path: %w", err)
		}
	}
	exePath = filepath.Clean(exePath)
	_ = DisableFirewallRules()

	rules := [][]string{
		{
			"advfirewall", "firewall", "add", "rule",
			"name=" + FirewallRuleTCPName,
			"dir=in", "action=allow", "protocol=TCP", fmt.Sprintf("localport=%d", tcpPort),
			"program=" + exePath,
			"profile=any",
			"remoteip=" + FirewallAllowedSubnet,
		},
		{
			"advfirewall", "firewall", "add", "rule",
			"name=" + FirewallRuleUDPName,
			"dir=in", "action=allow", "protocol=UDP", fmt.Sprintf("localport=%d", udpPort),
			"program=" + exePath,
			"profile=any",
			"remoteip=" + FirewallAllowedSubnet,
		},
	}
	for _, args := range rules {
		if out, err := exec.Command("netsh", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("netsh %s failed: %w (%s)", args[3], err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}

func DisableFirewallRules() error {
	var firstErr error
	for _, name := range []string{FirewallRuleTCPName, FirewallRuleUDPName} {
		out, err := exec.Command("netsh", "advfirewall", "firewall", "delete", "rule", "name="+name).CombinedOutput()
		if err != nil {
			// Ignore "No rules match" errors for idempotency.
			low := strings.ToLower(string(out))
			if !strings.Contains(low, "no rules") && !strings.Contains(string(out), "没有与指定标准相匹配的规则") && firstErr == nil {
				firstErr = fmt.Errorf("delete rule %q: %w (%s)", name, err, strings.TrimSpace(string(out)))
			}
		}
	}
	return firstErr
}

// IsProcessElevated returns true if the current Windows process holds an elevated Administrator token.
func IsProcessElevated() bool {
	var token syscall.Token
	hProc, err := syscall.GetCurrentProcess()
	if err != nil {
		return false
	}
	const tokenQuery = 0x0008
	if err := syscall.OpenProcessToken(hProc, tokenQuery, &token); err != nil {
		return false
	}
	defer token.Close()

	const tokenElevationClass = 20
	var elevation uint32
	var outLen uint32
	if err := syscall.GetTokenInformation(token, tokenElevationClass, (*byte)(unsafe.Pointer(&elevation)), uint32(unsafe.Sizeof(elevation)), &outLen); err != nil {
		return false
	}
	return elevation != 0
}

// LaunchElevatedFirewallCommand invokes Windows native UAC ("runas") to re-run conduit.exe
// with `firewall <action> --elevated`.
func LaunchElevatedFirewallCommand(exePath, action string) error {
	if exePath == "" {
		var err error
		exePath, err = os.Executable()
		if err != nil {
			return err
		}
	}
	shell32 := syscall.NewLazyDLL("shell32.dll")
	shellExecuteW := shell32.NewProc("ShellExecuteW")

	verb, _ := syscall.UTF16PtrFromString("runas")
	file, _ := syscall.UTF16PtrFromString(exePath)
	params, _ := syscall.UTF16PtrFromString(fmt.Sprintf("firewall %s --elevated", action))
	cwd, _ := syscall.UTF16PtrFromString(filepath.Dir(exePath))

	const swHide = 0
	ret, _, callErr := shellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(file)),
		uintptr(unsafe.Pointer(params)),
		uintptr(unsafe.Pointer(cwd)),
		uintptr(swHide),
	)
	// ShellExecuteW returns > 32 on success.
	if ret <= 32 {
		if callErr != nil && callErr != syscall.Errno(0) {
			return fmt.Errorf("UAC elevation cancelled or failed (code=%d): %w", ret, callErr)
		}
		return fmt.Errorf("UAC elevation cancelled or failed (code=%d)", ret)
	}
	return nil
}
