package main

import (
	"encoding/base64"
	"flag"
	"fmt"
	"path/filepath"

	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func runRelayInfo(args []string) error {
	fs := flag.NewFlagSet("relay-info", flag.ContinueOnError)
	dir := fs.String("data-dir", "", "Conduit data directory")
	db := fs.String("db", "", "SQLite database path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *db == "" {
		*db = defaultDBPath()
		if *dir != "" {
			*db = filepath.Join(*dir, "gateway.db")
		}
	}
	st, err := store.Open(*db)
	if err != nil {
		return err
	}
	defer st.Close()
	h, err := st.GetOrCreateHostIdentity("")
	if err != nil {
		return err
	}
	fmt.Printf("%s:%s\n", h.HostID, base64.RawURLEncoding.EncodeToString(h.Ed25519Pub))
	return nil
}
