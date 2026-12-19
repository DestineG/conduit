package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"syscall"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

const revokePath = "/internal/admin/devices/revoke"

func revokeHandler(srv *access.Server, st *store.Store, auth func(*http.Request) bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !auth(r) {
			w.WriteHeader(403)
			return
		}
		if r.Method != http.MethodPost {
			w.WriteHeader(405)
			return
		}
		var req struct {
			ID string `json:"device_id"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req) != nil || req.ID == "" {
			w.WriteHeader(400)
			return
		}
		revoked, err := st.RevokeDevice(req.ID, time.Now().UnixMilli())
		if err != nil {
			w.WriteHeader(500)
			return
		}
		srv.DisconnectDevice(req.ID)
		srv.KickDevice(req.ID)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]bool{"revoked": revoked})
	})
}

// Only missing runtime metadata or a refused connection means offline.
// In particular, auth failures and timeouts must not bypass a live server.
func revokeLive(path, id string) (revoked, offline bool, err error) {
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return false, true, nil
	}
	if err != nil {
		return false, false, err
	}
	var cfg runtimeConfig
	if err = json.Unmarshal(raw, &cfg); err != nil {
		return false, false, err
	}
	if !access.IsLoopbackAddr(cfg.Addr) || cfg.AdminToken == "" {
		return false, false, errors.New("invalid local gateway address or token")
	}
	body, _ := json.Marshal(map[string]string{"device_id": id})
	req, err := http.NewRequest(http.MethodPost, "http://"+cfg.Addr+revokePath, bytes.NewReader(body))
	if err != nil {
		return false, false, err
	}
	req.Header.Set("X-Conduit-Admin-Token", cfg.AdminToken)
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	// Windows reports the Winsock WSAECONNREFUSED value.
	if errors.Is(err, syscall.ECONNREFUSED) || (runtime.GOOS == "windows" && errors.Is(err, syscall.Errno(10061))) {
		return false, true, nil
	}
	if err != nil {
		return false, false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return false, false, fmt.Errorf("admin revoke HTTP %d", resp.StatusCode)
	}
	var out struct {
		Revoked bool `json:"revoked"`
	}
	err = json.NewDecoder(resp.Body).Decode(&out)
	return out.Revoked, false, err
}
