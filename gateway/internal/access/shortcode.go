package access

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"
)

type shortCodeEntry struct {
	URI       string
	ExpiresAt time.Time
}

// ShortCodeRegistry maps 6-digit one-time PINs to pairing URIs (e.g. GET /pair-code?code=123456).
type ShortCodeRegistry struct {
	mu      sync.Mutex
	entries map[string]shortCodeEntry
}

func NewShortCodeRegistry() *ShortCodeRegistry {
	return &ShortCodeRegistry{entries: make(map[string]shortCodeEntry)}
}

func (r *ShortCodeRegistry) Issue(uri string, ttl time.Duration) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	for k, v := range r.entries {
		if now.After(v.ExpiresAt) {
			delete(r.entries, k)
		}
	}
	for i := 0; i < 10; i++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(900000))
		code := fmt.Sprintf("%06d", n.Int64()+100000)
		if _, exists := r.entries[code]; !exists {
			r.entries[code] = shortCodeEntry{URI: uri, ExpiresAt: now.Add(ttl)}
			return code
		}
	}
	return ""
}

func (r *ShortCodeRegistry) Resolve(code string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	code = strings.TrimSpace(code)
	ent, ok := r.entries[code]
	if !ok || time.Now().After(ent.ExpiresAt) {
		delete(r.entries, code)
		return "", false
	}
	return ent.URI, true
}

func (r *ShortCodeRegistry) HTTPHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		code := req.URL.Query().Get("code")
		uri, ok := r.Resolve(code)
		w.Header().Set("Content-Type", "application/json")
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "invalid or expired code"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "pairing_uri": uri})
	})
}
