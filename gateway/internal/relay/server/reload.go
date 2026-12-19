package server

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	p "github.com/conduit-dev/conduit/gateway/internal/relay/protocol"
)

type allowlist struct {
	mu           sync.Mutex // serialize reloads without blocking routing on file I/O or parsing
	static, path string
	applied      *[sha256.Size]byte
}

type hostKeys map[string]ed25519.PublicKey

func (keys hostKeys) parse(raw string) error {
	n := 0
	for line := range strings.Lines(raw) {
		n++
		line, _, _ = strings.Cut(line, "#")
		if strings.TrimSpace(line) == "" {
			continue
		}
		for entry := range strings.SplitSeq(line, ",") {
			id, key, _ := strings.Cut(strings.TrimSpace(entry), ":")
			pub := p.Decode(key, ed25519.PublicKeySize)
			if pub == nil || p.ID(pub) != id {
				return fmt.Errorf("invalid relay host on line %d", n)
			}
			if keys[id] != nil {
				return fmt.Errorf("duplicate relay host on line %d", n)
			}
			keys[id] = pub
		}
	}
	return nil
}

// ReloadHosts replaces the entire allowlist. Empty input revokes all hosts.
func (s *Server) ReloadHosts(raw string) error {
	a := &s.allowlist
	a.mu.Lock()
	defer a.mu.Unlock()
	keys := hostKeys{}
	if err := keys.parse(raw); err != nil {
		return err
	}
	s.swapHosts(keys)
	a.applied = nil
	return nil
}

// ReloadHostsFile restores the union of Config.Hosts and the current file.
func (s *Server) ReloadHostsFile() error {
	_, err := s.reloadFile(true)
	return err
}

// PollHostsFile skips an already applied file and reports whether it reloaded.
func (s *Server) PollHostsFile() (bool, error) {
	return s.reloadFile(false)
}

func (s *Server) reloadFile(force bool) (bool, error) {
	a := &s.allowlist
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.path == "" {
		return false, errors.New("no relay hosts file configured")
	}
	raw, err := os.ReadFile(a.path)
	if err != nil {
		return false, err
	}
	sum := sha256.Sum256(raw)
	if !force && a.applied != nil && *a.applied == sum {
		return false, nil
	}
	keys := hostKeys{}
	if err := keys.parse(a.static); err != nil {
		return false, fmt.Errorf("static hosts: %w", err)
	}
	if err := keys.parse(string(raw)); err != nil {
		return false, fmt.Errorf("hosts file: %w", err)
	}
	s.swapHosts(keys)
	a.applied = &sum
	return true, nil
}

func (s *Server) swapHosts(keys hostKeys) {
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.keys
	s.keys = keys
	for id := range s.latest {
		if !bytes.Equal(old[id], keys[id]) {
			if h := s.hosts[id]; h != nil {
				s.drop(h)
			}
			delete(s.latest, id)
		}
	}
}

// HostCount returns the number of allowed hosts, including offline hosts.
func (s *Server) HostCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.keys)
}
