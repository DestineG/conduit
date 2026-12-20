package main

import (
	"encoding/base64"
	"flag"
	"fmt"

	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func runRelayInfo(args []string) error {
	fs := flag.NewFlagSet("relay-info", flag.ContinueOnError)
	dir, db := profileFlags(fs)
	initialize := fs.Bool("init", false, "initialize a missing host identity")
	if err := fs.Parse(args); err != nil {
		return err
	}
	dataDir, path := profilePaths(*dir, *db)
	canonical, err := canonicalDBPath(path)
	if err != nil {
		return err
	}
	if *initialize {
		locked, release, err := lockDB(canonical)
		if err != nil {
			return err
		}
		defer release()
		canonical = locked
	}
	h, err := store.ReadHostIdentity(canonical)
	if err != nil {
		if !*initialize {
			return fmt.Errorf("cannot read host identity (use -init or start conduit serve first): %w", err)
		}
		st, err := store.Open(canonical, storeOptions(dataDir)...)
		if err != nil {
			return err
		}
		defer st.Close()
		h, err = st.GetOrCreateHostIdentity("")
		if err != nil {
			return err
		}
	}
	fmt.Printf("%s:%s\n", h.HostID, base64.RawURLEncoding.EncodeToString(h.Ed25519Pub))
	return nil
}
