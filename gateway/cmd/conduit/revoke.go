package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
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

// Once a runtime is located, every admin failure must fail closed.
func revokeLive(path, db, id string) (revoked, offline bool, err error) {
	cfg, err := readRuntime(path, db)
	if os.IsNotExist(err) {
		return false, true, nil
	}
	if err != nil {
		return false, false, err
	}
	body, _ := json.Marshal(map[string]string{"device_id": id})
	req, err := http.NewRequest(http.MethodPost, "http://"+cfg.Addr+revokePath, bytes.NewReader(body))
	if err != nil {
		return false, false, err
	}
	req.Header.Set("X-Conduit-Admin-Token", cfg.AdminToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := adminClient.Do(req)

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

// A missing locator can mean the daemon is still starting. Only open SQLite
// for writes after taking ownership and checking both locators again.
func revokeDevice(path, db, id string) (bool, error) {
	if revoked, offline, err := revokeLive(path, db, id); err != nil || !offline {
		return revoked, err
	}
	return revokeOffline(path, db, id)
}

func revokeOffline(path, db, id string) (bool, error) {
	canonical, release, err := lockDB(db)
	if err != nil {
		return false, err
	}
	defer release()
	for _, locator := range runtimePaths(path, canonical) {
		if _, err := os.Lstat(locator); err == nil {
			return false, fmt.Errorf("gateway runtime appeared at %q, retry revoke", locator)
		} else if !os.IsNotExist(err) {
			return false, err
		}
	}
	st, err := store.Open(canonical, storeOptions(filepath.Dir(path))...)
	if err != nil {
		return false, err
	}
	defer st.Close()
	return st.RevokeDevice(id, time.Now().UnixMilli())
}
