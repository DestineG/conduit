package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/relay/server"
)

func main() {
	var cfg server.Config
	addr := os.Getenv("CONDUIT_RELAY_ADDR")
	if addr == "" {
		addr = "127.0.0.1:18430"
	}
	flag.StringVar(&addr, "addr", addr, "listen address")
	flag.StringVar(&cfg.Domain, "domain", os.Getenv("CONDUIT_RELAY_DOMAIN"), "lowercase relay domain")
	flag.StringVar(&cfg.Hosts, "hosts", os.Getenv("CONDUIT_RELAY_HOSTS"), "comma-separated host_id:public_key list")
	flag.StringVar(&cfg.HostsFile, "hosts-file", os.Getenv("CONDUIT_RELAY_HOSTS_FILE"), "hot-reloaded host allowlist file")
	flag.StringVar(&cfg.TrustProxy, "trust-proxy", "", "trusted proxy CIDR or loopback")
	flag.Parse()
	relay, err := server.New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{Addr: addr, Handler: relay, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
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
