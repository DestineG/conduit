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
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	"github.com/conduit-dev/conduit/gateway/internal/account"
	"github.com/conduit-dev/conduit/gateway/internal/api"
	"github.com/conduit-dev/conduit/gateway/internal/driver/antigravity"
	"github.com/conduit-dev/conduit/gateway/internal/driver/codex"
	conduitwirev1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	"github.com/conduit-dev/conduit/gateway/internal/kernel"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/clock"
	"github.com/conduit-dev/conduit/gateway/internal/platform/fsx"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/platform/secrets"
	"github.com/conduit-dev/conduit/gateway/internal/projection"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/conduit-dev/conduit/gateway/internal/vfs"
	"github.com/conduit-dev/conduit/gateway/internal/workspace"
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
	HookURL    string                        `json:"hook_url,omitempty"`
	HookToken  string                        `json:"hook_token,omitempty"`
}

func defaultDBPath() string {
	return filepath.Join(fsx.DefaultConduitDir(), "gateway.db")
}

func defaultRuntimePath() string {
	return filepath.Join(fsx.DefaultConduitDir(), "runtime.json")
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
	fmt.Println(`Conduit Gateway v3 CLI

Usage:
  conduit serve      Start local Conduit v3 WebSocket gateway
  conduit pair       Issue a one-time pairing URI + QR
  conduit status     Show running gateway status
  conduit devices    List or revoke paired client devices
  conduit hook-shim  Forward hook stdin JSON to local gateway`)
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

func buildEndpoints(actualAddr, extraURL string) []*conduitwirev1.HostEndpoint {
	port := access.ParseListenPort(actualAddr)
	var eps []*conduitwirev1.HostEndpoint
	if extra := strings.TrimSpace(extraURL); extra != "" {
		eps = append(eps, &conduitwirev1.HostEndpoint{
			Kind:     conduitwirev1.EndpointKind_ENDPOINT_KIND_LAN,
			Url:      extra,
			Priority: 5,
		})
	}
	for i, ip := range access.DetectLANIPs() {
		eps = append(eps, &conduitwirev1.HostEndpoint{
			Kind:     conduitwirev1.EndpointKind_ENDPOINT_KIND_LAN,
			Url:      fmt.Sprintf("ws://%s:%d/ws", ip, port),
			Priority: int32(10 + i),
		})
	}
	eps = append(eps, &conduitwirev1.HostEndpoint{
		Kind:     conduitwirev1.EndpointKind_ENDPOINT_KIND_LOOPBACK,
		Url:      fmt.Sprintf("ws://%s/ws", normalizeLoopbackAddr(actualAddr)),
		Priority: 50,
	})
	return eps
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

func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", "0.0.0.0:18420", "listen address")
	dataDirFlag := fs.String("data-dir", "", "Conduit data directory (defaults to dirname(-db) if non-default, else ~/.conduit)")
	dbPath := fs.String("db", "", "SQLite database path (defaults to <data-dir>/gateway.db)")
	displayName := fs.String("name", "", "host display name")
	adaptersFlag := fs.String("adapters", "antigravity,codex", "comma-separated adapters (antigravity,codex)")
	allowInsecure := fs.Bool("allow-insecure-loopback", false, "allow unencrypted loopback dev mode")
	pairTTL := fs.Duration("pair-ttl", 10*time.Minute, "pairing ticket TTL")
	approvalTimeout := fs.Duration("approval-timeout", antigravity.DefaultApprovalTimeout, "approval wait timeout")
	extraURL := fs.String("advertise-url", "", "optional additional ws:// endpoint URL")
	extraRootsFlag := fs.String("extra-roots", "", "optional extra authorized VFS root directories separated by OS path list separator (or CONDUIT_EXTRA_ROOTS)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	// #375 P1-2: Anchor master.key, accounts/, inbox/, runtime.json to dataDir so -db <tmp> never pollutes ~/.conduit!
	dataDir := strings.TrimSpace(*dataDirFlag)
	resolvedDB := strings.TrimSpace(*dbPath)
	if dataDir == "" {
		if resolvedDB != "" && resolvedDB != ":memory:" {
			dataDir = filepath.Dir(resolvedDB)
		} else {
			dataDir = fsx.DefaultConduitDir()
		}
	}
	if resolvedDB == "" {
		resolvedDB = filepath.Join(dataDir, "gateway.db")
	}

	logger := log.Default()
	res := workspace.NewResolver()
	st, err := store.OpenWithResolver(resolvedDB, res)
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

	ledger := account.NewQuotaLedger(st)
	proj, err := projection.NewEngine(st, projection.DefaultCoalesceWindow, ledger.BuildAccountBriefs)
	if err != nil {
		return fmt.Errorf("init projection: %w", err)
	}

	var k *kernel.Kernel
	pool := account.NewRuntimePool(account.DefaultMaxSlots, account.DefaultIdleTTL, func(f model.Fact) {
		if k != nil {
			k.IngestFact(f)
		}
	})

	enabled := parseAdapterSet(*adaptersFlag)
	hookToken := ids.NewPrefixed("hk")
	var agyDrv *antigravity.Driver
	if enabled["antigravity"] {
		agyDrv = antigravity.New(antigravity.Config{
			ApprovalTimeout: *approvalTimeout,
			HookToken:       hookToken,
		})
		pool.RegisterDriver(agyDrv)
	}
	if enabled["codex"] {
		pool.RegisterDriver(codex.New(codex.Config{ApprovalTimeout: *approvalTimeout}))
	}
	registerFakeDriverIfEnabled(pool, enabled, logger)

	box := secrets.NewBox(filepath.Join(dataDir, "master.key"))
	accSvc := account.NewService(st, pool, ledger, box, dataDir)
	vfsSvc := vfs.NewService(st, dataDir)
	var extraRoots []string
	for _, rawList := range []string{os.Getenv("CONDUIT_EXTRA_ROOTS"), *extraRootsFlag} {
		if strings.TrimSpace(rawList) == "" {
			continue
		}
		for _, p := range filepath.SplitList(rawList) {
			if p = strings.TrimSpace(p); p != "" {
				extraRoots = append(extraRoots, p)
			}
		}
	}
	if len(extraRoots) > 0 {
		vfsSvc.SetExtraRoots(extraRoots)
	}
	k = kernel.New(st, clock.Real(), res, accSvc, proj, vfsSvc, logger)
	defer k.Close()

	if err := k.Bootstrap(ctx); err != nil {
		return fmt.Errorf("kernel bootstrap: %w", err)
	}

	bridge := api.NewBridge(k, hostID, nil, api.GatewayVersion)
	srv := access.NewServer(access.ServerConfig{
		Addr:                  *addr,
		AllowInsecureLoopback: *allowInsecure,
		HeartbeatInterval:     15 * time.Second,
		Logger:                logger,
	}, st, hostID, bridge)

	if agyDrv != nil {
		agyDrv.RegisterHooks(srv, k.IngestFact)
	}

	shortCodes := access.NewShortCodeRegistry()
	srv.HandleHTTP("/api/v1/pair/pin", shortCodes.HTTPHandler())

	actualAddr, err := srv.Start(ctx)
	if err != nil {
		return fmt.Errorf("start server: %w", err)
	}
	localEndpoints := buildEndpoints(actualAddr, *extraURL)
	var confirmedEndpoints []*conduitwirev1.HostEndpoint
	for _, ep := range localEndpoints {
		if ep.Kind != conduitwirev1.EndpointKind_ENDPOINT_KIND_LOOPBACK {
			confirmedEndpoints = append(confirmedEndpoints, ep)
		}
	}
	bridge.SetEndpoints(confirmedEndpoints)

	adminToken := ids.NewPrefixed("adm")
	registerAdminHTTP(srv, st, hostID, localEndpoints, shortCodes, adminToken, agyDrv, *pairTTL)

	loopbackAddr := normalizeLoopbackAddr(actualAddr)
	rtCfg := runtimeConfig{
		Addr:       loopbackAddr,
		AdminToken: adminToken,
		PID:        os.Getpid(),
		HookURL:    fmt.Sprintf("http://%s/internal/hooks/antigravity", loopbackAddr),
		HookToken:  hookToken,
		Hooks: map[string]hookEndpointConfig{
			"antigravity": {
				URL:   fmt.Sprintf("http://%s/internal/hooks/antigravity", loopbackAddr),
				Token: hookToken,
			},
		},
	}
	if raw, err := json.MarshalIndent(rtCfg, "", "  "); err == nil {
		_ = fsx.WriteFileAtomic(filepath.Join(dataDir, "runtime.json"), raw, 0o600)
	}

	access.StartDiscoveryResponder(ctx, access.DiscoveryInfo{
		HostID:      hostID.HostID,
		DisplayName: hostID.DisplayName,
		WSPort:      access.ParseListenPort(actualAddr), HostPublicKey: hostID.Ed25519Pub,
		PairingActive: func() bool {
			tickets, err := st.ListActivePairingTickets(time.Now().UnixMilli())
			return err == nil && len(tickets) > 0
		},
	}, logger)
	logger.Printf("Conduit Gateway v%s listening on %s (host_id=%s)", api.GatewayVersion, actualAddr, hostID.HostID)
	<-ctx.Done()
	logger.Printf("Conduit Gateway shutting down...")
	return srv.Shutdown(context.Background())
}

func registerAdminHTTP(srv *access.Server, st *store.Store, hostID *store.HostIdentity, eps []*conduitwirev1.HostEndpoint, codes *access.ShortCodeRegistry, adminToken string, agyDrv *antigravity.Driver, ttl time.Duration) {
	auth := func(r *http.Request) bool {
		return adminToken != "" && access.IsLoopbackAddr(r.RemoteAddr) && r.Header.Get("X-Conduit-Admin-Token") == adminToken
	}
	srv.HandleHTTP(revokePath, revokeHandler(srv, st, auth))
	srv.HandleHTTP("/internal/admin/status", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !auth(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		devs, _ := st.ListActiveDevices(r.Context())
		payload := map[string]any{
			"ok":               true,
			"host_id":          hostID.HostID,
			"display_name":     hostID.DisplayName,
			"protocol_version": access.ProtocolVersion,
			"paired_devices":   len(devs),
		}
		if agyDrv != nil {
			payload["antigravity"] = agyDrv.Probe()
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	}))
	srv.HandleHTTP("/internal/admin/pair", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !auth(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodPost {
			w.WriteHeader(405)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		rec, err := st.CreatePairingTicket(ttl)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		uri, err := access.EncodePairingURI(&conduitwirev1.PairingTicket{
			Version:         2,
			HostId:          hostID.HostID,
			HostDisplayName: hostID.DisplayName,
			HostEd25519Pub:  hostID.Ed25519Pub,
			PairingSecret:   rec.PairingSecret,
			ExpiresAtMs:     rec.ExpiresAtMs,
			Endpoints:       eps,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		pin := codes.Issue(uri, ttl)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":          true,
			"pairing_uri": uri,
			"pin":         pin,
			"expires_at":  rec.ExpiresAtMs,
		})
	}))
}

func runPair(args []string) error {
	fs := flag.NewFlagSet("pair", flag.ExitOnError)
	showQR := fs.Bool("qr", true, "print ASCII QR code")
	if err := fs.Parse(args); err != nil {
		return err
	}
	raw, err := os.ReadFile(defaultRuntimePath())
	if err != nil {
		return fmt.Errorf("gateway not running (read runtime.json): %w", err)
	}
	var cfg runtimeConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return err
	}
	req, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("http://%s/internal/admin/pair", cfg.Addr), nil)
	req.Header.Set("X-Conduit-Admin-Token", cfg.AdminToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var out struct {
		OK         bool   `json:"ok"`
		PairingURI string `json:"pairing_uri"`
		PIN        string `json:"pin"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || !out.OK {
		return fmt.Errorf("pair failed (HTTP %d)", resp.StatusCode)
	}
	fmt.Printf("Pairing PIN: %s\nPairing URI: %s\n", out.PIN, out.PairingURI)
	if *showQR {
		if qr, err := qrcode.New(out.PairingURI, qrcode.Low); err == nil {
			fmt.Println(qr.ToSmallString(false))
		}
	}
	return nil
}

func runStatus(args []string) error {
	raw, err := os.ReadFile(defaultRuntimePath())
	if err != nil {
		return fmt.Errorf("gateway not running: %w", err)
	}
	var cfg runtimeConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return err
	}
	req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("http://%s/internal/admin/status", cfg.Addr), nil)
	req.Header.Set("X-Conduit-Admin-Token", cfg.AdminToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(os.Stdout, resp.Body)
	return nil
}

func runDevices(args []string) error {
	fs := flag.NewFlagSet("devices", flag.ExitOnError)
	dbPath := fs.String("db", defaultDBPath(), "SQLite database path")
	revokeID := fs.String("revoke", "", "revoke device_id")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *revokeID != "" {
		ok, offline, err := revokeLive(filepath.Join(filepath.Dir(*dbPath), "runtime.json"), *revokeID)
		if err != nil {
			return err
		}
		if !offline {
			fmt.Printf("revoked=%v device_id=%s\n", ok, *revokeID)
			return nil
		}
	}
	st, err := store.Open(*dbPath)
	if err != nil {
		return err
	}
	defer st.Close()
	if *revokeID != "" {
		ok, err := st.RevokeDevice(*revokeID, time.Now().UnixMilli())
		if err != nil {
			return err
		}
		fmt.Printf("revoked=%v device_id=%s\n", ok, *revokeID)
		return nil
	}
	devs, err := st.ListDevices()
	if err != nil {
		return err
	}
	for _, d := range devs {
		fmt.Printf("%s  %-16s  %-8s  revoked=%v\n", d.DeviceID, d.DeviceName, d.Platform, d.RevokedAtMs > 0)
	}
	return nil
}

func runHookShim(args []string) error {
	raw, err := os.ReadFile(defaultRuntimePath())
	if err != nil {
		return nil
	}
	var cfg runtimeConfig
	if json.Unmarshal(raw, &cfg) != nil || cfg.HookURL == "" {
		return nil
	}
	stdinBytes, _ := io.ReadAll(io.LimitReader(os.Stdin, 2*1024*1024))
	req, err := http.NewRequest(http.MethodPost, cfg.HookURL, bytes.NewReader(stdinBytes))
	if err != nil {
		return nil
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Conduit-Hook-Token", cfg.HookToken)
	resp, err := (&http.Client{Timeout: 6 * time.Minute}).Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	// #375 P0-D: Forward hook decision JSON response back to stdout for Antigravity hook protocol.
	_, _ = io.Copy(os.Stdout, io.LimitReader(resp.Body, 1024*1024))
	return nil
}
