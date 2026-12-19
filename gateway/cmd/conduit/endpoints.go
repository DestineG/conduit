package main

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	conduitwirev1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
)

func gatewayAddress(addr string, lan bool, relayURL string) (string, error) {
	if lan {
		return addr, nil
	}
	if relayURL == "" {
		return "", fmt.Errorf("--lan=false requires a relay URL")
	}
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", err
	}
	return net.JoinHostPort("127.0.0.1", port), nil
}

func gatewayEndpoints(addr, extra string, lan bool, relay *access.RelayClient) (local, confirmed []*conduitwirev1.HostEndpoint) {
	if lan {
		local = buildEndpoints(addr, extra)
	}
	if relay != nil {
		local = append(local, &conduitwirev1.HostEndpoint{Kind: conduitwirev1.EndpointKind_ENDPOINT_KIND_RELAY, Url: relay.Endpoint(), Priority: 30})
	}
	for _, ep := range local {
		if ep.Kind != conduitwirev1.EndpointKind_ENDPOINT_KIND_LOOPBACK {
			confirmed = append(confirmed, ep)
		}
	}
	// Preserve the only usable endpoint for a loopback-only gateway.
	if len(confirmed) == 0 {
		confirmed = local
	}
	return local, confirmed
}

func hasDirectEndpoint(eps []*conduitwirev1.HostEndpoint) bool {
	for _, ep := range eps {
		switch ep.GetKind() {
		case conduitwirev1.EndpointKind_ENDPOINT_KIND_LAN, conduitwirev1.EndpointKind_ENDPOINT_KIND_LOOPBACK:
			if ep.GetUrl() != "" {
				return true
			}
		}
	}
	return false
}

func envDefault(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func envInt(name string, fallback int) int {
	n, err := strconv.Atoi(envDefault(name, strconv.Itoa(fallback)))
	if err != nil {
		return -1
	}
	return n
}

func validateAdvertisement(raw string) error {
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "ws" || u.Hostname() == "" || u.User != nil ||
		u.EscapedPath() != "/ws" || strings.ContainsAny(raw, "?#") ||
		net.ParseIP(u.Hostname()).IsUnspecified() || strings.HasSuffix(u.Host, ":") {
		return fmt.Errorf("-advertise-url must be ws://host[:port]/ws")
	}
	if p := u.Port(); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return fmt.Errorf("invalid -advertise-url port")
		}
	}
	return nil
}

func discoveryHost(addr string) (string, bool) {
	host, _, err := net.SplitHostPort(addr)
	return host, err == nil && !access.IsLoopbackAddr(addr)
}

func buildEndpoints(addr, extra string) []*conduitwirev1.HostEndpoint {
	host, port, _ := net.SplitHostPort(addr)
	var eps []*conduitwirev1.HostEndpoint
	add := func(raw string, kind conduitwirev1.EndpointKind, priority int32) {
		if len(eps) > 0 && eps[0].Url == raw {
			return
		}
		eps = append(eps, &conduitwirev1.HostEndpoint{Kind: kind, Url: raw, Priority: priority})
	}
	const lan = conduitwirev1.EndpointKind_ENDPOINT_KIND_LAN
	const local = conduitwirev1.EndpointKind_ENDPOINT_KIND_LOOPBACK
	if access.IsLoopbackAddr(addr) {
		add("ws://"+addr+"/ws", local, 50)
		return eps
	}
	if extra != "" {
		add(extra, lan, 5)
	}
	if host == "" || net.ParseIP(host).IsUnspecified() {
		for i, ip := range access.DetectLANIPs() {
			add("ws://"+net.JoinHostPort(ip, port)+"/ws", lan, int32(10+i))
		}
		add("ws://"+net.JoinHostPort("127.0.0.1", port)+"/ws", local, 50)
	} else {
		add("ws://"+addr+"/ws", lan, 10)
	}
	return eps
}
