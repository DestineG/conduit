package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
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
	if err := store.ValidateDBPath(path); err != nil {
		return "", err
	}
	resolved, err := resolveDBPath(path)
	if err != nil {
		return "", err
	}
	// A directory or file symlink can introduce DSN syntax.
	return resolved, store.ValidateDBPath(resolved)
}

func resolveDBPath(path string) (string, error) {
	if path == ":memory:" {
		return path, nil
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if os.IsNotExist(err) {
		// Resolve directory aliases even before SQLite creates the database.
		if _, statErr := os.Lstat(abs); !os.IsNotExist(statErr) {
			return "", fmt.Errorf("cannot resolve database path %q: %w", abs, err)
		}
		dir, dirErr := filepath.EvalSymlinks(filepath.Dir(abs))
		if dirErr == nil {
			return filepath.Join(dir, filepath.Base(abs)), nil
		}
		if !os.IsNotExist(dirErr) {
			return "", dirErr
		}
		return abs, nil
	}
	return resolved, err
}

// lockDB returns the exact path to open and publish. Keep the lock file in
// place after closing it so competing opens always refer to the same inode.
func lockDB(path string) (string, func(), error) {
	if path == ":memory:" {
		return path, func() {}, nil
	}
	if err := store.ValidateDBPath(path); err != nil {
		return "", nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return "", nil, err
	}
	canonical, err := canonicalDBPath(path)
	if err != nil {
		return "", nil, err
	}
	f, err := os.OpenFile(canonical+".serve.lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return "", nil, err
	}
	if err := tryLock(f); err != nil {
		f.Close()
		return "", nil, fmt.Errorf("cannot lock database %q (another gateway may be running): %w", canonical, err)
	}
	return canonical, func() { unlock(f); f.Close() }, nil
}

func adminRuntime(fs *flag.FlagSet, args []string) (runtimeConfig, error) {
	dir, db := profileFlags(fs)
	if err := fs.Parse(args); err != nil {
		return runtimeConfig{}, err
	}
	dataDir, path := profilePaths(*dir, *db)
	return readRuntime(filepath.Join(dataDir, "runtime.json"), path)
}

func runtimePaths(legacy, canonical string) []string {
	if canonical == ":memory:" {
		return []string{legacy}
	}
	return []string{canonical + ".runtime.json", legacy}
}

// Don't remove metadata belonging to a successor daemon.
func removeRuntime(path string, cfg runtimeConfig) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var current runtimeConfig
	if json.Unmarshal(raw, &current) != nil || current.AdminToken != cfg.AdminToken || current.PID != cfg.PID || current.DBPath != cfg.DBPath || current.Addr != cfg.Addr {
		return errors.New("runtime metadata changed")
	}
	return os.Remove(path)
}

func publishRuntime(dataDir string, cfg runtimeConfig) (func(), error) {
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return nil, err
	}
	var written []string
	cleanup := func() {
		for _, path := range written {
			_ = removeRuntime(path, cfg)
		}
	}
	for _, path := range runtimePaths(filepath.Join(dataDir, "runtime.json"), cfg.DBPath) {
		if err := fsx.WriteFileAtomic(path, raw, 0600); err != nil {
			cleanup()
			return nil, err
		}
		written = append(written, path)
	}
	return cleanup, nil
}

// An inaccessible process might still be serving. Only a known absent PID
// (or a legacy locator without a PID) allows testing for a refused endpoint.
func processAbsent(pid int) bool {
	if pid == 0 {
		return true
	}
	if pid < 0 {
		return false
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return runtime.GOOS == "windows" && errors.Is(err, syscall.Errno(87))
	}
	defer p.Release()
	return runtime.GOOS != "windows" && errors.Is(p.Signal(syscall.Signal(0)), os.ErrProcessDone)
}

func readRuntime(legacy, db string) (runtimeConfig, error) {
	canonical, err := canonicalDBPath(db)
	if err != nil {
		return runtimeConfig{}, err
	}
	for _, path := range runtimePaths(legacy, canonical) {
		raw, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return runtimeConfig{}, err
		}
		var cfg runtimeConfig
		if err = json.Unmarshal(raw, &cfg); err != nil {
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
		if processAbsent(cfg.PID) {
			conn, dialErr := net.DialTimeout("tcp", cfg.Addr, adminClient.Timeout)
			if isConnRefused(dialErr) {
				// Serialize stale locator removal with publication.
				_, release, err := lockDB(canonical)
				if err != nil {
					return cfg, err
				}
				err = removeRuntime(path, cfg)
				release()
				if err != nil {
					return cfg, errors.New("could not safely clear stale runtime metadata")
				}
				continue
			}
			if dialErr != nil {
				return cfg, dialErr
			}
			conn.Close()
			if cfg.PID > 0 {
				return cfg, errors.New("gateway PID is gone but its endpoint is still in use")
			}
		}
		return cfg, nil
	}
	return runtimeConfig{}, os.ErrNotExist
}

func isConnRefused(err error) bool {
	return errors.Is(err, syscall.ECONNREFUSED) || (runtime.GOOS == "windows" && errors.Is(err, syscall.Errno(10061)))
}
