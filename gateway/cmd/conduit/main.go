package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/adapter"
	"github.com/conduit-dev/conduit/gateway/internal/adapter/antigravity"
	"github.com/conduit-dev/conduit/gateway/internal/adapter/codex"
	"github.com/conduit-dev/conduit/gateway/internal/adapter/mock"
	"github.com/conduit-dev/conduit/gateway/internal/core"
	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/conduit-dev/conduit/gateway/internal/transport"
	qrcode "github.com/skip2/go-qrcode"
)

type hookEndpointConfig struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

type runtimeConfig struct {
	Addr       string                        `json:"addr"`
	AdminToken string                        `json:"admin_token"`
	PID        int                           `json:"pid"`
	Hooks      map[string]hookEndpointConfig `json:"hooks,omitempty"`
	// Legacy single-hook fields kept for backward compatibility.
	HookURL   string `json:"hook_url,omitempty"`
	HookToken string `json:"hook_token,omitempty"`
}

func defaultConduitDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".conduit"
	}
	return filepath.Join(home, ".conduit")
}

func defaultDBPath() string {
	return filepath.Join(defaultConduitDir(), "gateway.db")
}

func defaultRuntimePath() string {
	return filepath.Join(defaultConduitDir(), "runtime.json")
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	subcmd := os.Args[1]
	args := os.Args[2:]

	var err error
	switch subcmd {
	case "serve":
		err = runServe(args)
	case "pair":
		err = runPair(args)
	case "status":
		err = runStatus(args)
	case "devices":
		err = runDevices(args)
	case "firewall":
		err = runFirewall(args)
	case "hook-shim":
		err = runHookShim(args)
	case "-h", "--help", "help":
		printUsage()
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", subcmd)
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`Conduit Gateway CLI

Usage:
  conduit serve      Start local Conduit WebSocket gateway and print pairing URI
  conduit pair       Issue a one-time pairing URI + QR (--adb for MuMu, --web for browser SVG QR)
  conduit status     Show running gateway status and per-adapter diagnostics
  conduit devices    List or revoke paired client devices
  conduit firewall   Manage Windows program-bound LAN firewall rules (status|enable|disable)
  conduit hook-shim  Generic adapter hook shim (reads stdin JSON, forwards to local gateway)`)
}

func normalizeLoopbackAddr(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		return net.JoinHostPort("127.0.0.1", port)
	}
	return addr
}

func buildEndpoints(actualAddr, extraURL string) []*conduitv2.HostEndpoint {
	loopbackURL := fmt.Sprintf("ws://%s/ws", normalizeLoopbackAddr(actualAddr))
	extraURL = strings.TrimSpace(extraURL)
	if extraURL != "" {
		return []*conduitv2.HostEndpoint{
			{
				Kind:     conduitv2.EndpointKind_ENDPOINT_KIND_LAN,
				Url:      extraURL,
				Priority: 10,
			},
			{
				Kind:     conduitv2.EndpointKind_ENDPOINT_KIND_LOOPBACK,
				Url:      loopbackURL,
				Priority: 20,
			},
		}
	}
	return []*conduitv2.HostEndpoint{
		{
			Kind:     conduitv2.EndpointKind_ENDPOINT_KIND_LOOPBACK,
			Url:      loopbackURL,
			Priority: 10,
		},
	}
}

func parseAdapterSet(raw string) map[string]bool {
	out := make(map[string]bool)
	for _, part := range strings.Split(raw, ",") {
		name := strings.ToLower(strings.TrimSpace(part))
		if name != "" {
			out[name] = true
		}
	}
	return out
}

func writeRuntimeConfig(path string, cfg runtimeConfig) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o600)
}

func readRuntimeConfig(path string) (*runtimeConfig, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg runtimeConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", "127.0.0.1:18420", "listen address (default loopback only)")
	dbPath := fs.String("db", defaultDBPath(), "SQLite database path")
	displayName := fs.String("name", "", "host display name")
	adaptersFlag := fs.String("adapters", "mock,antigravity,codex", "comma-separated adapters to enable (mock,antigravity,codex)")
	allowInsecure := fs.Bool("allow-insecure-loopback", false, "allow unencrypted loopback dev mode")
	pairTTL := fs.Duration("pair-ttl", 10*time.Minute, "initial pairing ticket TTL")
	approvalTimeout := fs.Duration("approval-timeout", antigravity.DefaultApprovalTimeout, "blocking approval wait timeout before safe fallback")
	extraURL := fs.String("advertise-url", "", "optional additional ws:// endpoint URL for emulator/LAN")
	if err := fs.Parse(args); err != nil {
		return err
	}

	st, err := store.Open(*dbPath)
	if err != nil {
		return fmt.Errorf("open store: %w", err)
	}
	defer st.Close()

	hostID, err := st.GetOrCreateHostIdentity(*displayName)
	if err != nil {
		return fmt.Errorf("load host identity: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	gw := core.NewGateway(st, hostID, core.DefaultDeltaBatchWindow)
	defer gw.Close()
	cleanupLeftoverBinaries()
	enabled := parseAdapterSet(*adaptersFlag)

	var enabledNames []string
	if enabled["mock"] {
		if err := gw.RegisterAdapter(ctx, mock.New()); err != nil {
			return fmt.Errorf("register mock adapter: %w", err)
		}
		enabledNames = append(enabledNames, "mock")
	}
	if enabled["antigravity"] {
		agyAdapter := antigravity.New(antigravity.Config{
			ApprovalTimeout: *approvalTimeout,
			EnableGitDiff:   true,
		})
		if err := gw.RegisterAdapter(ctx, agyAdapter); err != nil {
			return fmt.Errorf("register antigravity adapter: %w", err)
		}
		enabledNames = append(enabledNames, "antigravity")
	}
	if enabled["codex"] {
		codexAdapter := codex.New(codex.Config{
			ApprovalTimeout: *approvalTimeout,
		})
		if err := gw.RegisterAdapter(ctx, codexAdapter); err != nil {
			return fmt.Errorf("register codex adapter: %w", err)
		}
		enabledNames = append(enabledNames, "codex")
	}

	srv := transport.NewServer(transport.ServerConfig{
		Addr:                  *addr,
		AllowInsecureLoopback: *allowInsecure,
		HeartbeatInterval:     15 * time.Second,
		Logger:                log.New(os.Stderr, "[conduit] ", log.LstdFlags),
	}, st, hostID, gw)

	adminSrv := core.NewAdminServer(gw, "", func() map[string]any {
		return map[string]any{
			"running":  true,
			"pid":      os.Getpid(),
			"firewall": transport.CheckFirewallStatus(""),
			"adapters": gw.AdapterDiagnostics(),
		}
	})
	adminSrv.Register(srv)

	// Register HTTP hook endpoints generically for any adapter implementing HTTPHookProvider.
	type hookEntry struct {
		path  string
		token string
	}
	hookMeta := make(map[string]hookEntry)
	for id, a := range gw.RegisteredAdapters() {
		if hp, ok := a.(adapter.HTTPHookProvider); ok {
			p, tok, h := hp.HookSpec()
			if p != "" && h != nil {
				srv.HandleHTTP(p, h)
				hookMeta[id] = hookEntry{path: p, token: tok}
			}
		}
	}

	actualAddr, err := srv.Start(ctx)
	if err != nil {
		return fmt.Errorf("start server: %w", err)
	}

	host, port, _ := net.SplitHostPort(actualAddr)
	effectiveAdvertiseURL := strings.TrimSpace(*extraURL)
	lanIP := ""
	if effectiveAdvertiseURL == "" && (host == "0.0.0.0" || host == "::" || host == "") {
		if detected := transport.DetectPhysicalLANIPv4(); detected != "" {
			lanIP = detected
			effectiveAdvertiseURL = fmt.Sprintf("ws://%s:%s/ws", detected, port)
		}
	} else if effectiveAdvertiseURL != "" {
		if u, err := url.Parse(effectiveAdvertiseURL); err == nil {
			lanIP = u.Hostname()
		}
	}
	if lanIP == "" {
		lanIP = transport.DetectPhysicalLANIPv4()
	}

	wsPortNum, _ := strconv.Atoi(port)
	discSrv := transport.NewDiscoveryServer(transport.DiscoveryConfig{
		Port:            transport.DefaultDiscoveryPort,
		HostID:          hostID.HostID,
		DisplayName:     hostID.DisplayName,
		WSPort:          wsPortNum,
		LANIP:           lanIP,
		HostEd25519Pub:  hostID.Ed25519Pub,
		IsPairingActive: adminSrv.HasActivePairing,
	})
	if discAddr, err := discSrv.Start(ctx); err != nil {
		log.Printf("warning: LAN discovery UDP %d unavailable: %v", transport.DefaultDiscoveryPort, err)
	} else {
		log.Printf("LAN discovery active on udp://%s (lan_ip=%s)", discAddr, lanIP)
	}

	loopbackAddr := fmt.Sprintf("127.0.0.1:%s", port)
	rtCfg := runtimeConfig{
		Addr:       loopbackAddr,
		AdminToken: adminSrv.AdminToken(),
		PID:        os.Getpid(),
		Hooks:      make(map[string]hookEndpointConfig, len(hookMeta)),
	}
	for id, hm := range hookMeta {
		rtCfg.Hooks[id] = hookEndpointConfig{
			URL:   fmt.Sprintf("http://%s%s", loopbackAddr, hm.path),
			Token: hm.token,
		}
	}
	if err := writeRuntimeConfig(defaultRuntimePath(), rtCfg); err != nil {
		log.Printf("warning: failed to write runtime.json: %v", err)
	}
	defer os.Remove(defaultRuntimePath())

	gw.SetEndpoints(buildEndpoints(actualAddr, effectiveAdvertiseURL))
	uri, ticket, err := gw.CreatePairingTicket(*pairTTL)
	if err != nil {
		return fmt.Errorf("create pairing ticket: %w", err)
	}

	if host == "0.0.0.0" || host == "::" || host == "" {
		if fw := transport.CheckFirewallStatus(""); fw.Supported && fw.State != "allowed" {
			log.Printf("tip: Windows firewall rule not active (state=%s); run 'conduit firewall enable' once for LAN/campus access", fw.State)
		}
	}

	fmt.Printf("Conduit Gateway %s listening on ws://%s/ws\n", core.GatewayVersion, actualAddr)
	fmt.Printf("Host ID:     %s (%s)\n", hostID.HostID, hostID.DisplayName)
	fmt.Printf("Adapters:    %s\n", strings.Join(enabledNames, ", "))
	fmt.Printf("Database:    %s\n", *dbPath)
	fmt.Printf("ADB Tip:     adb reverse tcp:%s tcp:%s\n", port, port)
	fmt.Printf("Expires At:  %s\n", time.UnixMilli(ticket.ExpiresAtMs).Format(time.RFC3339))
	fmt.Printf("Pairing URI:\n%s\n", uri)

	<-ctx.Done()
	fmt.Println("\nShutting down Conduit Gateway...")
	_ = gw.Close()
	return nil
}

// cleanupLeftoverBinaries removes any stale conduit.old*.exe files next to the running binary.
func cleanupLeftoverBinaries() {
	exe, err := os.Executable()
	if err != nil || exe == "" {
		return
	}
	dir := filepath.Dir(exe)
	matches, err := filepath.Glob(filepath.Join(dir, "conduit.old*.exe"))
	if err != nil {
		return
	}
	for _, m := range matches {
		_ = os.Remove(m)
	}
}

func runPair(args []string) error {
	fs := flag.NewFlagSet("pair", flag.ExitOnError)
	addr := fs.String("addr", "127.0.0.1:18420", "gateway listen address (fallback when gateway offline)")
	dbPath := fs.String("db", defaultDBPath(), "SQLite database path (fallback when gateway offline)")
	runtimePath := fs.String("runtime", defaultRuntimePath(), "path to runtime.json")
	ttl := fs.Duration("ttl", 120*time.Second, "pairing ticket TTL")
	useADB := fs.Bool("adb", false, "automatically run adb connect + reverse + push pairing URI to MuMu/Android")
	adbSerial := fs.String("adb-serial", "127.0.0.1:16448", "ADB device serial for --adb")
	useWeb := fs.Bool("web", false, "open a one-time high-res SVG QR page in the local browser")
	usePIN := fs.Bool("pin", false, "issue a 6-digit one-time LAN pairing PIN (60s TTL)")
	noQR := fs.Bool("no-qr", false, "skip printing ASCII QR code in terminal")
	extraURL := fs.String("advertise-url", "", "optional additional ws:// endpoint URL (offline fallback)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	var hostID, uri, webURL, listenAddr string
	var expiresAtMs int64
	var pinResp *core.AdminPairPINResponse

	if rt, err := readRuntimeConfig(*runtimePath); err == nil && rt.Addr != "" && rt.AdminToken != "" {
		rtAddr := normalizeLoopbackAddr(rt.Addr)
		client := &http.Client{Timeout: 5 * time.Second}

		// Issue 6-digit PIN if --pin requested or alongside normal pair.
		pinReqBody, _ := json.Marshal(map[string]any{"ttl_seconds": 60})
		pReq, _ := http.NewRequest(http.MethodPost, "http://"+rtAddr+core.AdminPairPINPath, bytes.NewReader(pinReqBody))
		pReq.Header.Set("Content-Type", "application/json")
		pReq.Header.Set(core.AdminTokenHeader, rt.AdminToken)
		if pResp, err := client.Do(pReq); err == nil {
			defer pResp.Body.Close()
			if pResp.StatusCode == http.StatusOK {
				var out core.AdminPairPINResponse
				if json.NewDecoder(pResp.Body).Decode(&out) == nil && out.FormattedPIN != "" {
					pinResp = &out
				}
			}
		}

		if *usePIN {
			if pinResp == nil {
				return fmt.Errorf("failed to issue 6-digit PIN from running gateway")
			}
			if pinResp.ShortCode != "" {
				fmt.Printf("Short Code:  %s\n", pinResp.ShortCode)
			}
			fmt.Printf("Pairing PIN: %s\n", pinResp.FormattedPIN)
			if pinResp.Fingerprint != "" {
				fmt.Printf("Fingerprint: %s\n", pinResp.Fingerprint)
			}
			fmt.Printf("Expires At:  %s (%ds TTL, burns after 3 failed attempts)\n",
				time.UnixMilli(pinResp.ExpiresAtMs).Format(time.RFC3339), pinResp.TTLSeconds)
			if fw := transport.CheckFirewallStatus(""); fw.Supported && fw.State != "allowed" {
				fmt.Printf("Tip: Windows firewall not configured (state=%s). Run once: conduit firewall enable\n", fw.State)
			}
			return nil
		}

		reqBody, _ := json.Marshal(map[string]any{
			"ttl_seconds": int(ttl.Seconds()),
			"with_web":    *useWeb,
		})
		req, _ := http.NewRequest(http.MethodPost, "http://"+rtAddr+core.AdminPairPath, bytes.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(core.AdminTokenHeader, rt.AdminToken)
		resp, err := client.Do(req)
		if err == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				var out core.AdminPairTicketResponse
				if err := json.NewDecoder(resp.Body).Decode(&out); err == nil && out.PairingURI != "" {
					hostID = out.HostID
					uri = out.PairingURI
					expiresAtMs = out.ExpiresAtMs
					listenAddr = rtAddr
					if out.WebToken != "" {
						webURL = fmt.Sprintf("http://%s%s?t=%s", rtAddr, core.OneTimePairUIPath, out.WebToken)
					}
				}
			}
		}
	} else if *usePIN {
		return fmt.Errorf("--pin requires a running conduit gateway (runtime.json not reachable)")
	}

	if uri == "" {
		if *useWeb {
			return fmt.Errorf("--web requires a running conduit gateway (runtime.json not reachable)")
		}
		st, err := store.Open(*dbPath)
		if err != nil {
			return err
		}
		defer st.Close()

		hid, err := st.GetOrCreateHostIdentity("")
		if err != nil {
			return err
		}
		gw := core.NewGateway(st, hid, core.DefaultDeltaBatchWindow)
		gw.SetEndpoints(buildEndpoints(*addr, *extraURL))
		var ticket *conduitv2.PairingTicket
		uri, ticket, err = gw.CreatePairingTicket(*ttl)
		if err != nil {
			return err
		}
		hostID = hid.HostID
		expiresAtMs = ticket.ExpiresAtMs
		listenAddr = *addr
	}

	fmt.Printf("Host ID:    %s\n", hostID)
	fmt.Printf("Expires At: %s\n", time.UnixMilli(expiresAtMs).Format(time.RFC3339))
	if pinResp != nil {
		if pinResp.ShortCode != "" {
			fmt.Printf("Short Code:  %s\n", pinResp.ShortCode)
		}
		fmt.Printf("Pairing PIN: %s (expires %s)\n", pinResp.FormattedPIN, time.UnixMilli(pinResp.ExpiresAtMs).Format(time.RFC3339))
		if pinResp.Fingerprint != "" {
			fmt.Printf("Fingerprint: %s\n", pinResp.Fingerprint)
		}
	}
	if fw := transport.CheckFirewallStatus(""); fw.Supported && fw.State != "allowed" {
		fmt.Printf("Tip: Windows firewall not configured (state=%s). Run once: conduit firewall enable\n", fw.State)
	}
	fmt.Printf("Pairing URI:\n%s\n", uri)

	if !*noQR {
		if q, err := qrcode.New(uri, qrcode.Low); err == nil {
			fmt.Println("\n" + q.ToSmallString(false))
		}
	}

	if webURL != "" {
		fmt.Printf("One-Time Web QR URL (single-use, expires in %ds):\n%s\n", int(ttl.Seconds()), webURL)
		openBrowser(webURL)
	}

	if *useADB {
		_, port, err := net.SplitHostPort(listenAddr)
		if err != nil || port == "" {
			port = "18420"
		}
		if err := pushPairingViaADB(*adbSerial, port, uri); err != nil {
			return fmt.Errorf("adb push failed: %w", err)
		}
		fmt.Printf("Pushed pairing URI to ADB device %s (reverse tcp:%s)\n", *adbSerial, port)
	}
	return nil
}

func openBrowser(targetURL string) {
	switch runtime.GOOS {
	case "windows":
		_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", targetURL).Start()
	case "darwin":
		_ = exec.Command("open", targetURL).Start()
	default:
		_ = exec.Command("xdg-open", targetURL).Start()
	}
}

func pushPairingViaADB(serial, port, uri string) error {
	_ = exec.Command("adb", "connect", serial).Run()
	if out, err := exec.Command("adb", "-s", serial, "reverse", "tcp:"+port, "tcp:"+port).CombinedOutput(); err != nil {
		return fmt.Errorf("adb reverse: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	shellCmd := fmt.Sprintf("am start -a android.intent.action.VIEW -d '%s'", uri)
	if out, err := exec.Command("adb", "-s", serial, "shell", shellCmd).CombinedOutput(); err != nil {
		return fmt.Errorf("adb am start: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func runStatus(args []string) error {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	runtimePath := fs.String("runtime", defaultRuntimePath(), "path to runtime.json")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if rt, err := readRuntimeConfig(*runtimePath); err == nil && rt.Addr != "" && rt.AdminToken != "" {
		rtAddr := normalizeLoopbackAddr(rt.Addr)
		req, _ := http.NewRequest(http.MethodGet, "http://"+rtAddr+core.AdminStatusPath, nil)
		req.Header.Set(core.AdminTokenHeader, rt.AdminToken)
		client := &http.Client{Timeout: 3 * time.Second}
		resp, err := client.Do(req)
		if err == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
				var pretty bytes.Buffer
				if json.Indent(&pretty, body, "", "  ") == nil {
					fmt.Println(pretty.String())
					return nil
				}
				fmt.Println(string(body))
				return nil
			}
		}
	}

	// Gateway offline: report generic per-adapter diagnostics.
	agy := antigravity.New(antigravity.Config{})
	agyMode, agyDiag := agy.Diagnostics()
	cdx := codex.New(codex.Config{})
	cdxMode, cdxDiag := cdx.Diagnostics()
	out, _ := json.MarshalIndent(map[string]any{
		"running":  false,
		"firewall": transport.CheckFirewallStatus(""),
		"adapters": map[string]any{
			"mock": map[string]any{
				"available": true,
				"mode":      "active",
			},
			"antigravity": map[string]any{
				"available":   true,
				"mode":        agyMode,
				"diagnostics": agyDiag,
			},
			"codex": map[string]any{
				"available":   true,
				"mode":        cdxMode,
				"diagnostics": cdxDiag,
			},
		},
	}, "", "  ")
	fmt.Println(string(out))
	return nil
}

func runFirewall(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: conduit firewall <status|enable|disable>")
	}
	action := strings.ToLower(strings.TrimSpace(args[0]))
	fs := flag.NewFlagSet("firewall "+action, flag.ExitOnError)
	elevated := fs.Bool("elevated", false, "internal flag indicating process is already elevated via UAC")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}

	switch action {
	case "status":
		st := transport.CheckFirewallStatus("")
		raw, _ := json.MarshalIndent(st, "", "  ")
		fmt.Println(string(raw))
		return nil
	case "enable":
		if *elevated || transport.IsProcessElevated() {
			if err := transport.EnableFirewallRules(""); err != nil {
				return err
			}
			fmt.Println("Windows firewall rules enabled (program-bound TCP 18420 & UDP 18421, private/CGNAT only).")
			return nil
		}
		if err := transport.LaunchElevatedFirewallCommand("", "enable"); err != nil {
			return err
		}
		deadline := time.Now().Add(6 * time.Second)
		for time.Now().Before(deadline) {
			if st := transport.CheckFirewallStatus(""); st.State == "allowed" {
				fmt.Println("Windows firewall rules enabled (program-bound TCP 18420 & UDP 18421, private/CGNAT only).")
				return nil
			}
			time.Sleep(300 * time.Millisecond)
		}
		fmt.Println("UAC elevation launched. Run 'conduit firewall status' to verify.")
		return nil
	case "disable":
		if *elevated || transport.IsProcessElevated() {
			if err := transport.DisableFirewallRules(); err != nil {
				return err
			}
			fmt.Println("Windows firewall rules removed.")
			return nil
		}
		if err := transport.LaunchElevatedFirewallCommand("", "disable"); err != nil {
			return err
		}
		fmt.Println("UAC elevation launched to remove firewall rules.")
		return nil
	default:
		return fmt.Errorf("unknown firewall action %q (expected status, enable, or disable)", action)
	}
}

func runDevices(args []string) error {
	fs := flag.NewFlagSet("devices", flag.ExitOnError)
	dbPath := fs.String("db", defaultDBPath(), "SQLite database path")
	revokeID := fs.String("revoke", "", "revoke a paired device by device_id")
	if err := fs.Parse(args); err != nil {
		return err
	}

	st, err := store.Open(*dbPath)
	if err != nil {
		return err
	}
	defer st.Close()

	if *revokeID != "" {
		if err := st.RevokeDevice(*revokeID, time.Now().UnixMilli()); err != nil {
			return err
		}
		fmt.Printf("Revoked device %s\n", *revokeID)
		return nil
	}

	devices, err := st.ListDevices()
	if err != nil {
		return err
	}
	if len(devices) == 0 {
		fmt.Println("No paired devices.")
		return nil
	}
	for _, d := range devices {
		status := "active"
		if d.RevokedAtMs != 0 {
			status = "revoked"
		}
		fmt.Printf("%s  %-20s  %-10s  %-8s  paired=%s  last_seen=%s\n",
			d.DeviceID, d.DeviceName, d.Platform, status,
			time.UnixMilli(d.PairedAtMs).Format(time.RFC3339),
			time.UnixMilli(d.LastSeenAtMs).Format(time.RFC3339),
		)
	}
	return nil
}

func isPreToolUseEventName(eventName string) bool {
	switch strings.ToLower(strings.TrimSpace(eventName)) {
	case "pretooluse", "pre_tool_use":
		return true
	default:
		return false
	}
}

func emitHookFallback(adapterID, eventName, reason string) {
	if !isPreToolUseEventName(eventName) {
		fmt.Println("{}")
		return
	}
	switch strings.ToLower(adapterID) {
	case antigravity.AgentID, "":
		fmt.Println(string(antigravity.OfflineHookFallback(reason)))
	default:
		out, _ := json.Marshal(map[string]string{
			"decision": "ask",
			"reason":   reason,
		})
		fmt.Println(string(out))
	}
}

func runHookShim(args []string) error {
	fs := flag.NewFlagSet("hook-shim", flag.ExitOnError)
	adapterID := fs.String("adapter", antigravity.AgentID, "target adapter id (default: antigravity)")
	eventName := fs.String("event", "", "hook event name")
	runtimePath := fs.String("runtime", defaultRuntimePath(), "path to runtime.json")
	timeout := fs.Duration("timeout", 0, "HTTP timeout (default: 85s for PreToolUse, 1500ms for all other events)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	effectiveTimeout := *timeout
	if effectiveTimeout <= 0 {
		if isPreToolUseEventName(*eventName) {
			effectiveTimeout = 85 * time.Second
		} else {
			effectiveTimeout = 1500 * time.Millisecond
		}
	}

	stdinBytes, err := io.ReadAll(io.LimitReader(os.Stdin, 4<<20))
	if err != nil {
		emitHookFallback(*adapterID, *eventName, "failed to read hook stdin")
		return nil
	}

	hookURL := os.Getenv("CONDUIT_HOOK_URL")
	hookToken := os.Getenv("CONDUIT_HOOK_TOKEN")
	if hookURL == "" || hookToken == "" {
		rt, err := readRuntimeConfig(*runtimePath)
		if err != nil {
			emitHookFallback(*adapterID, *eventName, "Conduit gateway not running; falling back to desktop")
			return nil
		}
		if hc, ok := rt.Hooks[*adapterID]; ok {
			hookURL = hc.URL
			hookToken = hc.Token
		} else if rt.HookURL != "" && rt.HookToken != "" {
			hookURL = rt.HookURL
			hookToken = rt.HookToken
		}
	}
	if hookURL == "" || hookToken == "" {
		emitHookFallback(*adapterID, *eventName, "Conduit hook runtime config incomplete")
		return nil
	}

	targetURL := hookURL
	if *eventName != "" {
		if u, err := url.Parse(targetURL); err == nil {
			q := u.Query()
			q.Set("event", *eventName)
			u.RawQuery = q.Encode()
			targetURL = u.String()
		}
	}

	client := &http.Client{Timeout: effectiveTimeout}
	req, err := http.NewRequest(http.MethodPost, targetURL, bytes.NewReader(stdinBytes))
	if err != nil {
		emitHookFallback(*adapterID, *eventName, "invalid hook request")
		return nil
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(adapter.HookTokenHeader, hookToken)

	resp, err := client.Do(req)
	if err != nil {
		emitHookFallback(*adapterID, *eventName, "Conduit gateway unreachable; falling back to desktop")
		return nil
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil || resp.StatusCode != http.StatusOK || !json.Valid(respBody) {
		emitHookFallback(*adapterID, *eventName, fmt.Sprintf("Conduit gateway returned status %d; falling back to desktop", resp.StatusCode))
		return nil
	}

	fmt.Println(strings.TrimSpace(string(respBody)))
	return nil
}
