package main

import (
	"fmt"
	"net"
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
	return local, confirmed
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
