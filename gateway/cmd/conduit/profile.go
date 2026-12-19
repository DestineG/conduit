package main

import (
	"encoding/json"
	"errors"
	"flag"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	"github.com/conduit-dev/conduit/gateway/internal/platform/fsx"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

var adminClient = http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func profileFlags(fs *flag.FlagSet) (*string, *string) {
	return fs.String("data-dir", "", "Conduit data directory"), fs.String("db", "", "SQLite database path (defaults to <data-dir>/gateway.db)")
}

func profilePaths(dataDir, resolvedDB string) (string, string) {
	dataDir = strings.TrimSpace(dataDir)
	resolvedDB = strings.TrimSpace(resolvedDB)
	if dataDir == "" {
		if resolvedDB != "" && resolvedDB != ":memory:" {
			dataDir = filepath.Dir(resolvedDB)
		} else {
			dataDir = fsx.DefaultConduitDir()
		}
	}
	if resolvedDB == "" {
		resolvedDB = filepath.Join(dataDir, "gateway.db")
	}

	return dataDir, resolvedDB
}

func canonicalDBPath(path string) (string, error) {
	if path == ":memory:" {
		return path, nil
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if os.IsNotExist(err) {
		return abs, nil
	}
	return resolved, err
}

func adminRuntime(fs *flag.FlagSet, args []string) (runtimeConfig, error) {
	dir, db := profileFlags(fs)
	if err := fs.Parse(args); err != nil {
		return runtimeConfig{}, err
	}
	dataDir, path := profilePaths(*dir, *db)
	return readRuntime(filepath.Join(dataDir, "runtime.json"), path)
}

func readRuntime(path, db string) (runtimeConfig, error) {
	var cfg runtimeConfig
	raw, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err = json.Unmarshal(raw, &cfg); err != nil {
		return cfg, err
	}
	canonical, err := canonicalDBPath(db)
	if err != nil {
		return cfg, err
	}
	if cfg.DBPath != canonical {
		return cfg, errors.New("runtime.json database mismatch")
	}
	if !access.IsLoopbackAddr(cfg.Addr) || cfg.AdminToken == "" {
		return cfg, errors.New("invalid local gateway address or token")
	}
	if canonical != ":memory:" {
		id, err := store.ReadHostID(canonical)
		if err != nil || id == "" || id != cfg.HostID {
			return cfg, errors.New("cannot verify runtime.json host identity")
		}
	}
	return cfg, nil
}
