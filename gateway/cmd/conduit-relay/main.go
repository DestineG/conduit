package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/relay/server"
)

func parseConfig(args []string, getenv func(string) string) (string, server.Config, error) {
	cfg := server.DefaultConfig()
	addr := "127.0.0.1:18430"
	fs := flag.NewFlagSet("conduit-relay", flag.ContinueOnError)
	fs.StringVar(&addr, "addr", addr, "listen address")
	fs.StringVar(&cfg.Domain, "domain", "", "lowercase relay domain")
	fs.StringVar(&cfg.Hosts, "hosts", "", "comma-separated host_id:public_key list")
	fs.StringVar(&cfg.HostsFile, "hosts-file", "", "hot-reloaded host allowlist file")
	fs.StringVar(&cfg.TrustProxy, "trust-proxy", "", "trusted proxy CIDR or loopback")
	fs.IntVar(&cfg.MaxUnauth, "max-unauth", cfg.MaxUnauth, "unauthenticated connections")
	fs.IntVar(&cfg.IPMaxUnauth, "max-unauth-ip", cfg.IPMaxUnauth, "unauthenticated connections per IP")
	fs.Float64Var(&cfg.IPRate, "ip-rate", cfg.IPRate, "admissions per second per IP")
	fs.IntVar(&cfg.IPBurst, "ip-burst", cfg.IPBurst, "admission burst per IP")
	fs.Float64Var(&cfg.GlobalRate, "global-rate", cfg.GlobalRate, "total admissions per second")
	fs.IntVar(&cfg.GlobalBurst, "global-burst", cfg.GlobalBurst, "total admission burst")
	fs.IntVar(&cfg.MaxActive, "max-active", cfg.MaxActive, "active streams")
	fs.IntVar(&cfg.MaxHostActive, "max-host-active", cfg.MaxHostActive, "active streams per host")
	fs.IntVar(&cfg.MaxDeviceActive, "max-device-active", cfg.MaxDeviceActive, "active streams per device")
	fs.IntVar(&cfg.MaxPending, "max-pending", cfg.MaxPending, "pending streams")
	fs.IntVar(&cfg.MaxHostPending, "max-host-pending", cfg.MaxHostPending, "pending streams per host")
	fs.IntVar(&cfg.MaxDevicePending, "max-device-pending", cfg.MaxDevicePending, "pending streams per device")
	fs.DurationVar(&cfg.AuthTimeout, "auth-timeout", cfg.AuthTimeout, "authentication timeout")
	fs.DurationVar(&cfg.OpenTimeout, "open-timeout", cfg.OpenTimeout, "reverse dial timeout")
	fs.DurationVar(&cfg.WriteTimeout, "write-timeout", cfg.WriteTimeout, "WebSocket write timeout")
	fs.DurationVar(&cfg.PingInterval, "ping-interval", cfg.PingInterval, "WebSocket ping interval")
	fs.DurationVar(&cfg.PongTimeout, "pong-timeout", cfg.PongTimeout, "WebSocket pong timeout")
	fs.Float64Var(&cfg.PumpMsgRate, "msg-rate", cfg.PumpMsgRate, "messages per second per direction")
	fs.IntVar(&cfg.PumpMsgBurst, "msg-burst", cfg.PumpMsgBurst, "message burst per direction")
	fs.Float64Var(&cfg.PumpByteRate, "byte-rate", cfg.PumpByteRate, "bytes per second per direction")
	fs.IntVar(&cfg.PumpByteBurst, "byte-burst", cfg.PumpByteBurst, "byte burst per direction")
	if err := fs.Parse(args); err != nil {
		return "", cfg, err
	}
	if fs.NArg() != 0 {
		return "", cfg, errors.New("unexpected positional arguments")
	}
	// Apply environment values only to flags the caller did not supply.
	explicit := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { explicit[f.Name] = true })
	var parseErr error
	fs.VisitAll(func(f *flag.Flag) {
		if explicit[f.Name] || parseErr != nil {
			return
		}
		name := strings.ToUpper(strings.ReplaceAll(f.Name, "-", "_"))
		switch f.Name {
		case "max-unauth-ip":
			name = "IP_MAX_UNAUTH"
		case "msg-rate", "msg-burst", "byte-rate", "byte-burst":
			name = "PUMP_" + name
		}
		key := "CONDUIT_RELAY_" + name
		if v := getenv(key); v != "" {
			if err := fs.Set(f.Name, v); err != nil {
				parseErr = fmt.Errorf("%s: %w", key, err)
			}
		}
	})
	if parseErr != nil {
		return "", cfg, parseErr
	}
	return addr, cfg, cfg.ValidateLimits()
}

func main() {
	addr, cfg, err := parseConfig(os.Args[1:], os.Getenv)
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	relay, err := server.New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{Addr: addr, Handler: relay, ReadHeaderTimeout: cfg.AuthTimeout, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if cfg.HostsFile != "" {
		hup, unsubscribe := reloadSignals()
		defer unsubscribe()
		go watchHosts(ctx, relay, hup)
	}
	exited := make(chan error, 1)
	go func() { exited <- srv.ListenAndServe() }()
	select {
	case err := <-exited:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	httpDone := make(chan error, 1)
	go func() { httpDone <- srv.Shutdown(shutdown) }()
	if err := relay.Shutdown(shutdown); err != nil {
		log.Print(err)
	}
	if err := <-httpDone; err != nil {
		log.Print(err)
	}
}

func watchHosts(ctx context.Context, relay *server.Server, hup <-chan os.Signal) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	var lastError string
	for {
		var changed bool
		var err error
		select {
		case <-ctx.Done():
			return
		case <-hup:
			changed, err = true, relay.ReloadHostsFile()
		case <-ticker.C:
			changed, err = relay.PollHostsFile()
		}
		if err != nil {
			if err.Error() != lastError {
				log.Printf("hosts reload skipped (kept previous allowlist): %v", err)
				lastError = err.Error()
			}
			continue
		}
		lastError = ""
		if changed {
			log.Printf("reloaded hosts allowlist: count=%d", relay.HostCount())
		}
	}
}
