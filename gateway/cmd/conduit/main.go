package main

import (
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
	"github.com/conduit-dev/conduit/gateway/internal/agent"
	"github.com/conduit-dev/conduit/gateway/internal/api"
	"github.com/conduit-dev/conduit/gateway/internal/buildinfo"
	"github.com/conduit-dev/conduit/gateway/internal/driver/antigravity"
	"github.com/conduit-dev/conduit/gateway/internal/driver/codex"
	conduitwirev1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	"github.com/conduit-dev/conduit/gateway/internal/kernel"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/clock"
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
	DBPath     string                        `json:"db_path"`
	HostID     string                        `json:"host_id"`
	Addr       string                        `json:"addr"`
	ListenAddr string                        `json:"listen_addr"`
	AdminToken string                        `json:"admin_token"`
	PID        int                           `json:"pid"`
	Hooks      map[string]hookEndpointConfig `json:"hooks,omitempty"`
	HookURL    string                        `json:"hook_url,omitempty"`
	HookToken  string                        `json:"hook_token,omitempty"`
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
	case "init-plugin":
		err = runInitPlugin(args)
	case "relay-info":
		err = runRelayInfo(args)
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
  conduit relay-info Print host_id:public_key for the relay allowlist
  conduit pair       Issue a one-time pairing URI + QR
  conduit status     Show running gateway status
  conduit devices    List or revoke paired client devices
  conduit init-plugin Generate Antigravity sidecar and hooks JSON
  conduit hook-shim  Forward hook stdin JSON to local gateway`)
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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return serve(ctx, args)
}

func shouldWatchSidecarParent() bool {
	return strings.TrimSpace(os.Getenv("ANTIGRAVITY_LS_ADDRESS")) != "" ||
		strings.TrimSpace(os.Getenv("ANTIGRAVITY_LS_ADDR")) != ""
}

func serve(parent context.Context, args []string) error {
	ctx, stop := context.WithCancel(parent)
	var watcherDone <-chan struct{}
	defer func() {
		stop()
		if watcherDone != nil {
			<-watcherDone
		}
	}()
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	adminAddr := fs.String("admin-addr", envDefault("CONDUIT_ADMIN_ADDR", "127.0.0.1:0"), "loopback admin and hook listener")
	discoveryPort := fs.Int("discovery-port", envInt("CONDUIT_DISCOVERY_PORT", access.DefaultDiscoveryPort), "UDP discovery port")
	maxStreams := fs.Int("relay-max-streams", envInt("CONDUIT_RELAY_MAX_STREAMS", 12), "maximum concurrent relay streams")
	addr := fs.String("addr", "0.0.0.0:18420", "listen address")
	lan := fs.Bool("lan", true, "enable LAN listener and UDP discovery")
	relayURL := fs.String("relay-url", os.Getenv("CONDUIT_RELAY_URL"), "outbound relay wss:// origin")
	domain := fs.String("relay-domain", os.Getenv("CONDUIT_RELAY_DOMAIN"), "relay signing domain (defaults to URL hostname)")
	dataDirFlag, dbPath := profileFlags(fs)
	displayName := fs.String("name", "", "host display name")
	adaptersFlag := fs.String("adapters", "antigravity,codex", "comma-separated adapters (antigravity,codex)")
	allowInsecure := fs.Bool("allow-insecure-loopback", false, "allow unencrypted loopback dev mode")
	pairTTL := fs.Duration("pair-ttl", 10*time.Minute, "pairing ticket TTL")
	approvalTimeout := fs.Duration("approval-timeout", antigravity.DefaultApprovalTimeout, "approval wait timeout")
	extraURL := fs.String("advertise-url", "", "optional additional ws:// endpoint URL")
	extraRootsFlag := fs.String("extra-roots", "", "optional extra authorized VFS root directories separated by OS path list separator (or CONDUIT_EXTRA_ROOTS)")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}

	if _, _, err := net.SplitHostPort(*adminAddr); err != nil || !access.IsLoopbackAddr(*adminAddr) {
		return fmt.Errorf("-admin-addr must be a loopback IP:port")
	}
	if *discoveryPort < 1 || *discoveryPort > 65535 {
		return fmt.Errorf("invalid discovery port")
	}
	if *maxStreams < 1 {
		return fmt.Errorf("invalid relay max streams")
	}
	if err := validateAdvertisement(*extraURL); err != nil {
		return err
	}
	listenAddr, err := gatewayAddress(*addr, *lan, *relayURL)
	if err != nil {
		return err
	}
	if shouldWatchSidecarParent() {
		watcherDone = watchSidecarParent(ctx, stop, os.Getppid)
		if ctx.Err() != nil {
			return nil
		}
	}
	// #375 P1-2: Anchor master.key, accounts/, inbox/, runtime.json to dataDir so -db <tmp> never pollutes ~/.conduit!
	dataDir, resolvedDB := profilePaths(*dataDirFlag, *dbPath)
	canonical, release, err := lockDB(resolvedDB)
	if err != nil {
		return err
	}
	defer release()
	logger := log.Default()
	res := workspace.NewResolver()
	st, err := store.OpenWithResolver(canonical, res, storeOptions(dataDir)...)
	if err != nil {
		return fmt.Errorf("open store: %w", err)
	}
	defer st.Close()

	hostID, err := st.GetOrCreateHostIdentity(*displayName)
	if err != nil {
		return fmt.Errorf("load host identity: %w", err)
	}

	proj, err := projection.NewEngine(st, projection.DefaultCoalesceWindow)
	if err != nil {
		return fmt.Errorf("init projection: %w", err)
	}

	var k *kernel.Kernel
	pool := agent.New(dataDir, func(f model.Fact) {
		if k != nil {
			k.IngestFact(f)
		}
	})

	enabled := parseAdapterSet(*adaptersFlag)
	hookToken := ids.NewPrefixed("hk")
	var agyDrv *antigravity.Driver
	if enabled["antigravity"] {
		agyDrv = antigravity.New(antigravity.Config{SessionPolicy: func() (string, bool) {
			return pool.Standard(antigravity.AgentID), k != nil && k.StandardEnabled(antigravity.AgentID)
		},
			ApprovalTimeout: *approvalTimeout,
			HookToken:       hookToken,
		})
		pool.RegisterDriver(agyDrv)
	}
	if enabled["codex"] {
		pool.RegisterDriver(codex.New(codex.Config{SessionsEnabled: func() bool { return k != nil && k.StandardEnabled(codex.AgentID) }, ApprovalTimeout: *approvalTimeout}))
	}
	registerFakeDriverIfEnabled(pool, enabled, logger)

	box := secrets.NewBox(filepath.Join(dataDir, "master.key"))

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
	k = kernel.New(st, clock.Real(), res, pool, proj, vfsSvc, logger)
	defer k.Close()

	if err := k.Bootstrap(ctx); err != nil {
		return fmt.Errorf("kernel bootstrap: %w", err)
	}

	bridge := api.NewBridge(k, hostID, nil, api.GatewayVersion, box)
	srv := access.NewServer(access.ServerConfig{
		Addr:                  listenAddr,
		AllowInsecureLoopback: *allowInsecure,
		HeartbeatInterval:     15 * time.Second,
		Logger:                logger,
	}, st, hostID, bridge)
	var relay *access.RelayClient
	if *relayURL != "" {
		cfg := access.RelayConfig{URL: *relayURL, Domain: *domain, MaxStreams: *maxStreams}
		configureDevRelay(&cfg)
		relay, err = access.NewRelayClient(cfg, srv.SessionEngine)
		if err != nil {
			return err
		}
	}

	adminMux := adminRegistrar{http.NewServeMux()}
	if agyDrv != nil {
		agyDrv.RegisterHooks(adminMux, k.IngestFact)
	}

	shortCodes := access.NewShortCodeRegistry()
	srv.HandleHTTP("/api/v1/pair/pin", shortCodes.HTTPHandler())

	var actualAddr string
	if *lan {
		actualAddr, err = srv.Start(ctx)
		if err != nil {
			return fmt.Errorf("start server: %w", err)
		}
	}
	defer func() {
		stop()
		_ = srv.Shutdown(context.Background())
	}()
	localEndpoints, confirmedEndpoints := gatewayEndpoints(actualAddr, *extraURL, *lan, relay)
	bridge.SetEndpoints(confirmedEndpoints)
	if relay != nil {
		done := make(chan struct{})
		go func() { defer close(done); relay.Run(ctx) }()
		defer func() { stop(); <-done }()
	}

	adminToken := ids.NewPrefixed("adm")
	registerAdminHTTP(adminMux.ServeMux, srv, actualAddr, st, hostID, localEndpoints, shortCodes, adminToken, agyDrv, *pairTTL)

	ln, err := net.Listen("tcp", *adminAddr)
	if err != nil {
		return fmt.Errorf("start admin: %w", err)
	}
	loopbackAddr := ln.Addr().String()
	adminSrv := &http.Server{Handler: adminMux, ReadHeaderTimeout: 10 * time.Second}
	defer func() {
		stop()
		shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := adminSrv.Shutdown(shutdown); err != nil {
			_ = adminSrv.Close()
		}
	}()
	go func() {
		if err := adminSrv.Serve(ln); err != nil && err != http.ErrServerClosed {
			logger.Printf("admin server: %v", err)
			stop()
		}
	}()
	rtCfg := runtimeConfig{
		DBPath:     canonical,
		HostID:     hostID.HostID,
		Addr:       loopbackAddr,
		ListenAddr: actualAddr,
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
	if host, ok := discoveryHost(actualAddr); ok {
		access.StartDiscoveryResponder(ctx, access.DiscoveryInfo{
			Port:          *discoveryPort,
			BindHost:      host,
			HostID:        hostID.HostID,
			DisplayName:   hostID.DisplayName,
			WSPort:        access.ParseListenPort(actualAddr),
			HostPublicKey: hostID.Ed25519Pub,
			PairingActive: func() bool {
				tickets, err := st.ListActivePairingTickets(time.Now().UnixMilli())
				return err == nil && len(tickets) > 0
			},
		}, logger)
	}
	cleanupRuntime, err := publishRuntime(dataDir, rtCfg)
	if err != nil {
		return err
	}
	defer cleanupRuntime()

	logger.Printf("Conduit Gateway v%s admin=%s data=%s (host_id=%s)", buildinfo.DisplayVersion(), loopbackAddr, actualAddr, hostID.HostID)
	<-ctx.Done()
	logger.Printf("Conduit Gateway shutting down...")
	return nil
}

// adminRegistrar adapts the private mux to driver.HTTPRegistrar.
type adminRegistrar struct{ *http.ServeMux }

func (a adminRegistrar) HandleHTTP(pattern string, h http.Handler) { a.Handle(pattern, h) }

func registerAdminHTTP(mux *http.ServeMux, srv *access.Server, listenAddr string, st *store.Store, hostID *store.HostIdentity, eps []*conduitwirev1.HostEndpoint, codes *access.ShortCodeRegistry, adminToken string, agyDrv *antigravity.Driver, ttl time.Duration) {
	auth := func(r *http.Request) bool {
		return adminToken != "" && access.IsLoopbackAddr(r.RemoteAddr) && r.Header.Get("X-Conduit-Admin-Token") == adminToken
	}
	revoke := revokeHandler(srv, st, auth)
	mux.Handle(revokePath, revoke)
	mux.Handle("/internal/admin/revoke-device", revoke)
	mux.Handle("/internal/admin/status", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !auth(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		devs, _ := st.ListActiveDevices(r.Context())
		payload := map[string]any{
			"ok":               true,
			"listen_addr":      listenAddr,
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
	mux.Handle("/internal/admin/pair", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !auth(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodPost {
			w.WriteHeader(405)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		if !hasDirectEndpoint(eps) {
			http.Error(w, pairingRequiresLAN, http.StatusConflict)
			return
		}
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

const pairingRequiresLAN = "initial device pairing requires a direct connection. Start the gateway with -lan=true, pair the device on the LAN, then restart with -lan=false for relay-only access"

func runPair(args []string) error {
	fs := flag.NewFlagSet("pair", flag.ExitOnError)
	showQR := fs.Bool("qr", true, "print ASCII QR code")
	cfg, err := adminRuntime(fs, args)
	if err != nil {
		return err
	}
	req, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("http://%s/internal/admin/pair", cfg.Addr), nil)
	req.Header.Set("X-Conduit-Admin-Token", cfg.AdminToken)
	resp, err := adminClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusConflict {
		return fmt.Errorf("pair failed: %s", pairingRequiresLAN)
	}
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
	cfg, err := adminRuntime(flag.NewFlagSet("status", flag.ExitOnError), args)
	if err != nil {
		return err
	}
	req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("http://%s/internal/admin/status", cfg.Addr), nil)
	req.Header.Set("X-Conduit-Admin-Token", cfg.AdminToken)
	resp, err := adminClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(os.Stdout, resp.Body)
	return nil
}

func runDevices(args []string) error {
	fs := flag.NewFlagSet("devices", flag.ExitOnError)
	dir, db := profileFlags(fs)
	revokeID := fs.String("revoke", "", "revoke device_id")
	if err := fs.Parse(args); err != nil {
		return err
	}
	dataDir, dbPath := profilePaths(*dir, *db)
	if *revokeID != "" {
		ok, err := revokeDevice(filepath.Join(dataDir, "runtime.json"), dbPath, *revokeID)
		if err != nil {
			return err
		}
		fmt.Printf("revoked=%v device_id=%s\n", ok, *revokeID)
		return nil
	}
	canonical, err := canonicalDBPath(dbPath)
	if err != nil {
		return err
	}
	devs, err := store.ReadDevices(canonical)
	if err != nil {
		return err
	}
	for _, d := range devs {
		fmt.Printf("%s  %-16s  %-8s  revoked=%v\n", d.DeviceID, d.DeviceName, d.Platform, d.RevokedAtMs > 0)
	}
	return nil
}

func storeOptions(dataDir string) []store.Option {
	return []store.Option{store.WithStandardRoots(map[string]string{codex.AgentID: codex.ResolveCodexHome(""), antigravity.AgentID: antigravity.ResolveDataDir("")}), store.WithDataDir(dataDir)}
}
