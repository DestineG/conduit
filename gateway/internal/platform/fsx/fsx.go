package fsx

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// WriteFileAtomic writes data to a temporary file in the same directory, syncs it,
// and atomically renames it over dst (with Windows-safe replace handling).
func WriteFileAtomic(dst string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("fsx mkdir %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, ".conduit-tmp-*")
	if err != nil {
		return fmt.Errorf("fsx create temp in %s: %w", dir, err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("fsx write temp: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("fsx sync temp: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("fsx close temp: %w", err)
	}
	if runtime.GOOS != "windows" {
		_ = os.Chmod(tmpPath, perm)
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		if runtime.GOOS == "windows" {
			// On Windows os.Rename may fail if dst exists; remove and retry.
			_ = os.Remove(dst)
			if err2 := os.Rename(tmpPath, dst); err2 != nil {
				return fmt.Errorf("fsx rename %s -> %s: %w", tmpPath, dst, err2)
			}
		} else {
			return fmt.Errorf("fsx rename %s -> %s: %w", tmpPath, dst, err)
		}
	}
	cleanup = false
	return nil
}

// CopyFileAtomic copies src to dst atomically using a temporary file + rename.
func CopyFileAtomic(src, dst string, perm os.FileMode) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("fsx read %s: %w", src, err)
	}
	return WriteFileAtomic(dst, data, perm)
}

// DefaultConduitDir returns ~/.conduit (or .conduit fallback).
func DefaultConduitDir() string {
	if env := strings.TrimSpace(os.Getenv("CONDUIT_HOME")); env != "" {
		return env
	}
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		return ".conduit"
	}
	return filepath.Join(home, ".conduit")
}

// NeutralRunDir returns a neutral working directory ~/.conduit/run/<agent>
// so spawned helper/sidecar processes never pollute workspace resolution with gateway cwd.
func NeutralRunDir(agentID string) (string, error) {
	safe := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, strings.TrimSpace(agentID))
	if safe == "" {
		safe = "default"
	}
	dir := filepath.Join(DefaultConduitDir(), "run", safe)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}
