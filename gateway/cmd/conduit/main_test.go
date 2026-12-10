package main

import (
	"strings"
	"testing"

	conduitv1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v1"
)

func TestBuildEndpointsAndNormalizeLoopback(t *testing.T) {
	if got := normalizeLoopbackAddr("0.0.0.0:18420"); got != "127.0.0.1:18420" {
		t.Fatalf("expected 127.0.0.1:18420, got %q", got)
	}
	if got := normalizeLoopbackAddr("[::]:18420"); got != "127.0.0.1:18420" {
		t.Fatalf("expected 127.0.0.1:18420 for IPv6 wildcard, got %q", got)
	}

	eps := buildEndpoints("0.0.0.0:18420", "ws://172.27.0.80:18420/ws")
	if len(eps) != 2 {
		t.Fatalf("expected 2 endpoints, got %d", len(eps))
	}
	if eps[0].Kind != conduitv1.EndpointKind_ENDPOINT_KIND_LAN || eps[0].Url != "ws://172.27.0.80:18420/ws" || eps[0].Priority != 10 {
		t.Fatalf("expected advertised LAN endpoint as primary priority 10, got %+v", eps[0])
	}
	if eps[1].Kind != conduitv1.EndpointKind_ENDPOINT_KIND_LOOPBACK || eps[1].Url != "ws://127.0.0.1:18420/ws" {
		t.Fatalf("expected normalized loopback secondary endpoint, got %+v", eps[1])
	}
	for _, ep := range eps {
		if strings.Contains(ep.Url, "0.0.0.0") {
			t.Fatalf("0.0.0.0 must never leak into PairingTicket endpoints: %+v", ep)
		}
	}

	epsLoopOnly := buildEndpoints("0.0.0.0:18420", "")
	if len(epsLoopOnly) != 1 || epsLoopOnly[0].Url != "ws://127.0.0.1:18420/ws" {
		t.Fatalf("expected normalized single loopback endpoint, got %+v", epsLoopOnly)
	}
}
