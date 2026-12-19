package main

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	w "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
)

func TestBoundEndpoints(t *testing.T) {
	const lan = w.EndpointKind_ENDPOINT_KIND_LAN
	const loop = w.EndpointKind_ENDPOINT_KIND_LOOPBACK
	for _, host := range []string{"0.0.0.0", "::", "192.168.1.50", "127.0.0.1", "::1"} {
		addr := net.JoinHostPort(host, "43210")
		bound, discover := discoveryHost(addr)
		if bound != host || discover == net.ParseIP(host).IsLoopback() {
			t.Fatal(addr, bound, discover)
		}
		local, confirmed := gatewayEndpoints(addr, "", true, nil)
		want := map[string]w.EndpointKind{}
		switch {
		case net.ParseIP(host).IsUnspecified():
			for _, ip := range access.DetectLANIPs() {
				want["ws://"+ip+":43210/ws"] = lan
			}
			want["ws://127.0.0.1:43210/ws"] = loop
		case net.ParseIP(host).IsLoopback():
			want["ws://"+addr+"/ws"] = loop
		default:
			want["ws://"+addr+"/ws"] = lan
		}
		if len(local) != len(want) {
			t.Fatal(addr, local, want)
		}
		for _, ep := range local {
			if want[ep.Url] != ep.Kind {
				t.Fatal(addr, ep)
			}
			if ep.Kind == loop && len(local) > 1 {
				delete(want, ep.Url)
			}
		}
		for _, ep := range confirmed {
			if want[ep.Url] != ep.Kind {
				t.Fatal(ep)
			}
			delete(want, ep.Url)
		}
		if len(want) != 0 {
			t.Fatal(want)
		}
	}
	if _, ok := discoveryHost(""); ok {
		t.Fatal("relay discovery")
	}
}

func TestServeValidation(t *testing.T) {
	t.Setenv("CONDUIT_ADMIN_ADDR", "0.0.0.0:0")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	dir := t.TempDir()
	if err := serve(ctx, []string{"-data-dir", dir}); err == nil {
		t.Fatal("non-loopback admin")
	}
	if entries, _ := os.ReadDir(dir); len(entries) > 0 {
		t.Fatal("opened profile before validation")
	}
	for _, raw := range []string{"http://host/ws", "ws://user@host/ws", "ws://0.0.0.0/ws", "ws://host:65536/ws", "ws://host/ws?secret", "ws://host/notws"} {
		if validateAdvertisement(raw) == nil {
			t.Fatal(raw)
		}
	}
}

func TestGatewayListeners(t *testing.T) {
	for _, key := range []string{"ADMIN_ADDR", "DISCOVERY_PORT", "RELAY_DOMAIN", "RELAY_MAX_STREAMS", "RELAY_URL"} {
		t.Setenv("CONDUIT_"+key, "")
	}
	for _, mode := range []string{"loopback", "wildcard", "specific", "relay"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			host := "127.0.0.1"
			args := []string{"-data-dir", dir, "-adapters", "antigravity"}
			switch mode {
			case "specific":
				ips := access.DetectLANIPs()
				if len(ips) == 0 {
					t.Skip("no private LAN interface")
				}
				host = ips[0]
			case "wildcard":
				host = "0.0.0.0"
			case "relay":
				// An occupied data port proves no TCP listener is attempted.
				busy, err := net.Listen("tcp", "127.0.0.1:0")
				if err != nil {
					t.Fatal(err)
				}
				defer busy.Close()
				args = append(args, "-lan=false", "-relay-url", "wss://127.0.0.1:1", "-addr", busy.Addr().String())
			}
			if mode != "relay" {
				args = append(args, "-addr", net.JoinHostPort(host, "0"))
			}
			udp, err := net.ListenUDP("udp4", &net.UDPAddr{})
			if err != nil {
				t.Fatal(err)
			}
			udpAddr := udp.LocalAddr().(*net.UDPAddr)
			udp.Close()
			t.Setenv("CONDUIT_DISCOVERY_PORT", strconv.Itoa(udpAddr.Port))
			ctx, cancel := context.WithCancel(t.Context())
			done := make(chan struct{})
			var serveErr error
			go func() { defer close(done); serveErr = serve(ctx, args) }()
			defer func() {
				cancel()
				<-done
				if serveErr != nil {
					t.Error(serveErr)
				}
			}()
			path := filepath.Join(dir, "runtime.json")
			deadline := time.After(10 * time.Second)
			for {
				if _, err := os.Stat(path); err == nil {
					break
				}
				select {
				case <-done:
					t.Fatal("exited before runtime publication", serveErr)
				case <-deadline:
					t.Fatal("runtime timeout")
				case <-time.After(10 * time.Millisecond):
				}
			}
			cfg, err := readRuntime(path, filepath.Join(dir, "gateway.db"))
			if err != nil {
				t.Fatal(err)
			}
			if !access.IsLoopbackAddr(cfg.Addr) || cfg.Addr == cfg.ListenAddr || cfg.HookURL != "http://"+cfg.Addr+"/internal/hooks/antigravity" || cfg.Hooks["antigravity"].URL != cfg.HookURL {
				t.Fatal("invalid admin or hook locator")
			}
			client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 3 * time.Second}
			check := func(addr, path string, want int) {
				resp, err := client.Get("http://" + addr + path)
				if err != nil {
					t.Fatal(err)
				}
				defer resp.Body.Close()
				if resp.StatusCode != want {
					t.Fatal(addr, path, resp.StatusCode)
				}
			}
			// runtime.json is published after discovery has bound its UDP port.
			if mode == "specific" {
				udpAddr.IP = net.ParseIP(host)
			}
			probe, err := net.ListenUDP("udp4", udpAddr)
			if probe != nil {
				probe.Close()
			}
			if (err != nil) != (mode == "wildcard" || mode == "specific") {
				t.Fatalf("unexpected discovery bind: %v", err)
			}
			if mode == "specific" {
				local, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: udpAddr.Port})
				if err != nil {
					t.Fatal("specific discovery bound all interfaces", err)
				}
				local.Close()
			}
			check(cfg.Addr, "/ws", 404)
			check(cfg.Addr, "/healthz", 404)
			check(cfg.Addr, "/internal/admin/status", 403)
			check(cfg.Addr, "/internal/admin/revoke-device", 403)
			check(cfg.Addr, "/internal/hooks/antigravity", 405)
			if mode == "relay" {
				if cfg.ListenAddr != "" {
					t.Fatal(cfg.ListenAddr)
				}
			} else {
				if mode == "wildcard" {
					host = "127.0.0.1"
				}
				data := net.JoinHostPort(host, strconv.Itoa(access.ParseListenPort(cfg.ListenAddr)))
				check(data, "/healthz", 200)
				for _, path := range []string{"/internal/admin/status", "/internal/admin/pair", revokePath, "/internal/admin/revoke-device", "/internal/hooks/antigravity"} {
					check(data, path, 404)
				}
			}
			req, _ := http.NewRequest("POST", "http://"+cfg.Addr+"/internal/admin/pair", nil)
			req.Header.Set("X-Conduit-Admin-Token", cfg.AdminToken)
			resp, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			var result struct {
				URI string `json:"pairing_uri"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
				t.Fatal(err)
			}
			ticket, err := access.DecodePairingURI(result.URI)
			if err != nil {
				t.Fatal(err)
			}
			if mode == "relay" {
				if len(ticket.Endpoints) != 1 || ticket.Endpoints[0].Kind != w.EndpointKind_ENDPOINT_KIND_RELAY || ticket.Endpoints[0].Url != "wss://127.0.0.1:1/relay/client" {
					t.Fatal(ticket.Endpoints)
				}
			} else {
				want := buildEndpoints(cfg.ListenAddr, "")
				if len(want) != len(ticket.Endpoints) {
					t.Fatal(ticket.Endpoints)
				}
				for i, ep := range want {
					if ep.Kind != ticket.Endpoints[i].Kind || ep.Url != ticket.Endpoints[i].Url {
						t.Fatal(ticket.Endpoints)
					}
				}
			}
		})
	}
}
