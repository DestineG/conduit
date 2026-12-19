//go:build devfake

package main

import (
	"log"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	"github.com/conduit-dev/conduit/gateway/internal/account"
	"github.com/conduit-dev/conduit/gateway/internal/driver/fake"
	"github.com/gorilla/websocket"
)

// Only devfake binaries opt into NewRelayClient's loopback ws test transport.
func configureDevRelay(cfg *access.RelayConfig) {
	cfg.Dialer = websocket.DefaultDialer
}

func registerFakeDriverIfEnabled(pool *account.RuntimePool, enabled map[string]bool, logger *log.Logger) {
	if enabled["mock"] || enabled["fake"] {
		pool.RegisterDriver(fake.New())
		logger.Printf("registered devfake driver")
	}
}
