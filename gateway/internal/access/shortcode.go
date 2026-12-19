package access

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"sync"
	"time"
)

type shortCodeEntry struct {
	URI       string
	ExpiresAt time.Time
}

// ShortCodeRegistry maps 6-digit one-time PINs to pairing URIs.
type ShortCodeRegistry struct {
	mu       sync.Mutex
	entries  map[string]shortCodeEntry
	attempts []pinAttempt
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

	ent, ok := r.entries[code]
	if !ok || time.Now().After(ent.ExpiresAt) {
		delete(r.entries, code)
		return "", false
	}
	delete(r.entries, code)
	return ent.URI, true
}

type pinAttempt struct {
	ip string
	at time.Time
}

// A sliding window also bounds the memory used by the per-IP limiter.
func (r *ShortCodeRegistry) admit(ip string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	count := 0
	active := r.attempts[:0]
	for _, a := range r.attempts {
		if now.Sub(a.at) < time.Minute {
			active = append(active, a)
			if a.ip == ip {
				count++
			}
		}
	}
	r.attempts = active
	if count >= 5 || len(active) >= 20 {
		return false
	}
	r.attempts = append(active, pinAttempt{ip, now})
	return true
}

func (r *ShortCodeRegistry) HTTPHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if req.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			w.WriteHeader(405)
			return
		}
		host, _, _ := net.SplitHostPort(req.RemoteAddr)
		ip := net.ParseIP(host)
		if !(ip.IsPrivate() || ip.IsLoopback()) || !allowOrigin(req) {
			w.WriteHeader(403)
			return
		}
		if !r.admit(ip.String()) {
			w.WriteHeader(429)
			return
		}
		var in struct {
			PIN string `json:"pin"`
		}
		d := json.NewDecoder(http.MaxBytesReader(w, req.Body, 512))
		d.DisallowUnknownFields()
		if d.Decode(&in) != nil || d.Decode(new(any)) != io.EOF || len(in.PIN) != 6 {
			w.WriteHeader(400)
			return
		}
		for _, ch := range in.PIN {
			if ch < '0' || ch > '9' {
				w.WriteHeader(400)
				return
			}
		}
		uri, ok := r.Resolve(in.PIN)
		if !ok {
			w.WriteHeader(404)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"pair_uri": uri})
	})
}
