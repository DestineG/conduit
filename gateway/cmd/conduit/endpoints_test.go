package main

import (
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	w "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
)

func TestGatewayModes(t *testing.T) {
	const origin = "wss://relay.example"
	const addr = "0.0.0.0:18420"
	const extra = "ws://192.168.1.1:18420/ws"
	relay, err := access.NewRelayClient(access.RelayConfig{URL: origin}, &access.SessionEngine{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := gatewayAddress(addr, false, ""); err == nil {
		t.Fatal("no transport")
	}
	for _, tc := range []struct {
		name  string
		lan   bool
		relay *access.RelayClient
	}{
		{"default", true, nil}, {"dual", true, relay}, {"relay only", false, relay},
	} {
		t.Run(tc.name, func(t *testing.T) {
			url := ""
			if tc.relay != nil {
				url = origin
			}
			listen, err := gatewayAddress(addr, tc.lan, url)
			if err != nil || tc.lan && listen != addr || !tc.lan && listen != "127.0.0.1:18420" {
				t.Fatal(listen, err)
			}
			local, confirmed := gatewayEndpoints(listen, extra, tc.lan, tc.relay)
			if !tc.lan && len(local) != 1 {
				t.Fatal("unexpected LAN advertisement")
			}
			var hasLAN, hasRelay bool
			for _, ep := range confirmed {
				switch ep.Kind {
				case w.EndpointKind_ENDPOINT_KIND_LAN:
					hasLAN = true
				case w.EndpointKind_ENDPOINT_KIND_RELAY:
					if ep.Priority != 30 || ep.Url != origin+"/relay/client" {
						t.Fatal(ep)
					}
					hasRelay = true
				default:
					t.Fatal("unexpected endpoint", ep)
				}
			}
			if hasLAN != tc.lan || hasRelay != (tc.relay != nil) {
				t.Fatal(confirmed)
			}
		})
	}
}
