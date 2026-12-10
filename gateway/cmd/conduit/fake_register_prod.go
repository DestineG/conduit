//go:build !devfake

package main

import (
	"log"

	"github.com/conduit-dev/conduit/gateway/internal/account"
)

func registerFakeDriverIfEnabled(pool *account.RuntimePool, enabled map[string]bool, logger *log.Logger) {
	if enabled["mock"] || enabled["fake"] {
		logger.Printf("WARN: mock/fake adapter requested in -adapters, safely ignored in production build (rebuild with -tags devfake to enable)")
	}
}
