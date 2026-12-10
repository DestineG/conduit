package core_test

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/core"
	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestAdminAuthAndOneTimeWebPairUI(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("admin-test-host")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	gw.SetEndpoints([]*conduitv2.HostEndpoint{{
		Kind:     conduitv2.EndpointKind_ENDPOINT_KIND_LOOPBACK,
		Url:      "ws://127.0.0.1:18420/ws",
		Priority: 10,
	}})

	admin := core.NewAdminServer(gw, "super-secret-admin-token", func() map[string]any {
		return map[string]any{"mode": "sidecar_full", "has_ls_addr": true}
	})

	mux := http.NewServeMux()
	mux.HandleFunc(core.AdminPairPath, admin.HandlePairTicket)
	mux.HandleFunc(core.AdminStatusPath, admin.HandleStatus)
	mux.HandleFunc(core.OneTimePairUIPath, admin.HandlePairUI)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	// 1. Unauthorized status -> 401
	resp, err := http.Get(srv.URL + core.AdminStatusPath)
	if err != nil {
		t.Fatalf("get status: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without admin token, got %d", resp.StatusCode)
	}

	// 2. Authorized status -> 200 JSON
	req, _ := http.NewRequest(http.MethodGet, srv.URL+core.AdminStatusPath, nil)
	req.Header.Set(core.AdminTokenHeader, "super-secret-admin-token")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("auth status: %v", err)
	}
	var statusBody map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&statusBody)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || statusBody["mode"] != "sidecar_full" {
		t.Fatalf("unexpected status response: code=%d body=%+v", resp.StatusCode, statusBody)
	}

	// 3. Issue pair ticket with_web=true
	pairReq, _ := http.NewRequest(http.MethodPost, srv.URL+core.AdminPairPath, bytes.NewBufferString(`{"ttl_seconds":120,"with_web":true}`))
	pairReq.Header.Set(core.AdminTokenHeader, "super-secret-admin-token")
	resp, err = http.DefaultClient.Do(pairReq)
	if err != nil {
		t.Fatalf("post pair-ticket: %v", err)
	}
	var pairResp core.AdminPairTicketResponse
	_ = json.NewDecoder(resp.Body).Decode(&pairResp)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || pairResp.PairingURI == "" || pairResp.WebToken == "" {
		t.Fatalf("unexpected pair ticket response: code=%d body=%+v", resp.StatusCode, pairResp)
	}

	// 4. First GET /internal/pair-ui?t=... -> 200 HTML with SVG QR
	uiURL := srv.URL + core.OneTimePairUIPath + "?t=" + pairResp.WebToken
	resp, err = http.Get(uiURL)
	if err != nil {
		t.Fatalf("get pair-ui 1: %v", err)
	}
	htmlBytes, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(htmlBytes), "<svg") {
		t.Fatalf("expected 200 + SVG on first view, got %d", resp.StatusCode)
	}

	// 5. Second GET with same one-time token -> 410 Gone
	resp, err = http.Get(uiURL)
	if err != nil {
		t.Fatalf("get pair-ui 2: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusGone {
		t.Fatalf("expected 410 Gone on second view of one-time token, got %d", resp.StatusCode)
	}
}

func TestPairPINBurnAfterThreeFailuresAndSuccess(t *testing.T) {
	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("pin-host")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	gw.SetEndpoints([]*conduitv2.HostEndpoint{{
		Kind:     conduitv2.EndpointKind_ENDPOINT_KIND_LAN,
		Url:      "ws://172.27.0.80:18420/ws",
		Priority: 10,
	}})

	admin := core.NewAdminServer(gw, "admin-tok", nil)
	mux := http.NewServeMux()
	mux.HandleFunc(core.AdminPairPINPath, admin.HandleIssuePairPIN)
	mux.HandleFunc(core.PublicPairPINPath, admin.HandleRedeemPairPIN)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	issuePIN := func() core.AdminPairPINResponse {
		req, _ := http.NewRequest(http.MethodPost, srv.URL+core.AdminPairPINPath, bytes.NewBufferString(`{"ttl_seconds":60}`))
		req.Header.Set(core.AdminTokenHeader, "admin-tok")
		resp, err := http.DefaultClient.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("issue pin failed: err=%v status=%v", err, resp)
		}
		defer resp.Body.Close()
		var out core.AdminPairPINResponse
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return out
	}

	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	devID := store.DeriveID(pub)
	pubB64 := base64.StdEncoding.EncodeToString(pub)

	redeem := func(pin string) (*http.Response, map[string]any) {
		body, _ := json.Marshal(map[string]any{
			"pin":                   pin,
			"device_id":             devID,
			"device_name":           "Pixel-9",
			"platform":              "android",
			"device_ed25519_pub_b64": pubB64,
		})
		resp, err := http.Post(srv.URL+core.PublicPairPINPath, "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("redeem pin: %v", err)
		}
		defer resp.Body.Close()
		var m map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&m)
		return resp, m
	}

	// 1. 3 consecutive wrong PIN attempts MUST burn the PIN!
	pin1 := issuePIN()
	wrong := "000000"
	if pin1.PIN == wrong {
		wrong = "999999"
	}
	for i := 0; i < 3; i++ {
		r, _ := redeem(wrong)
		if r.StatusCode != http.StatusUnauthorized {
			t.Fatalf("wrong attempt %d expected 401, got %d", i+1, r.StatusCode)
		}
	}
	// Even the real PIN must now be burned!
	if r, _ := redeem(pin1.PIN); r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected burned PIN to return 401, got %d", r.StatusCode)
	}

	// 2. Fresh PIN succeeds with formatted "XXX-XXX", persists device, and cannot be replayed.
	pin2 := issuePIN()
	rOK, respBody := redeem(pin2.FormattedPIN)
	if rOK.StatusCode != http.StatusOK || respBody["host_id"] != hostID.HostID {
		t.Fatalf("expected valid PIN 200 OK, got status=%d body=%+v", rOK.StatusCode, respBody)
	}
	if _, err := st.GetDevice(devID); err != nil {
		t.Fatalf("expected paired device persisted in SQLite: %v", err)
	}
	if rReplay, _ := redeem(pin2.PIN); rReplay.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected replayed PIN to fail with 401, got %d", rReplay.StatusCode)
	}
	if pin2.Fingerprint == "" {
		t.Fatalf("expected Fingerprint populated in AdminPairPINResponse")
	}
}

func TestPairPINRejectsPublicRemoteIP(t *testing.T) {
	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("pin-host")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	admin := core.NewAdminServer(gw, "admin-tok", nil)

	// Issue a valid PIN via httptest.ResponseRecorder from loopback.
	issueReq := httptest.NewRequest(http.MethodPost, core.AdminPairPINPath, bytes.NewBufferString(`{"ttl_seconds":60}`))
	issueReq.RemoteAddr = "127.0.0.1:50000"
	issueReq.Header.Set(core.AdminTokenHeader, "admin-tok")
	issueRec := httptest.NewRecorder()
	admin.HandleIssuePairPIN(issueRec, issueReq)
	if issueRec.Code != http.StatusOK {
		t.Fatalf("issue pin: %d %s", issueRec.Code, issueRec.Body.String())
	}
	var pinResp core.AdminPairPINResponse
	_ = json.NewDecoder(issueRec.Body).Decode(&pinResp)

	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	payload, _ := json.Marshal(map[string]any{
		"pin":                   pinResp.PIN,
		"device_id":             store.DeriveID(pub),
		"device_name":           "PublicAttacker",
		"platform":              "android",
		"device_ed25519_pub_b64": base64.StdEncoding.EncodeToString(pub),
	})

	// 1. Public IP MUST be rejected with 403 Forbidden (without burning the PIN).
	pubReq := httptest.NewRequest(http.MethodPost, core.PublicPairPINPath, bytes.NewReader(payload))
	pubReq.RemoteAddr = "8.8.8.8:54321"
	pubRec := httptest.NewRecorder()
	admin.HandleRedeemPairPIN(pubRec, pubReq)
	if pubRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for public RemoteAddr 8.8.8.8, got %d", pubRec.Code)
	}

	// 2. Private campus LAN IP (172.27.95.19) MUST succeed.
	lanReq := httptest.NewRequest(http.MethodPost, core.PublicPairPINPath, bytes.NewReader(payload))
	lanReq.RemoteAddr = "172.27.95.19:54321"
	lanRec := httptest.NewRecorder()
	admin.HandleRedeemPairPIN(lanRec, lanReq)
	if lanRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for private LAN RemoteAddr 172.27.95.19, got %d: %s", lanRec.Code, lanRec.Body.String())
	}
}
