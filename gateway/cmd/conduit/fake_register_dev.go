//go:build devfake

package main

import (
	"log"

	"github.com/conduit-dev/conduit/gateway/internal/account"
	"github.com/conduit-dev/conduit/gateway/internal/driver/fake"
)

func registerFakeDriverIfEnabled(pool *account.RuntimePool, enabled map[string]bool, logger *log.Logger) {
	if enabled["mock"] || enabled["fake"] {
		pool.RegisterDriver(fake.New())
		logger.Printf("registered devfake driver")
	}
}
