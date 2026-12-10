package core

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/conduit-dev/conduit/gateway/internal/transport"
	qrcode "github.com/skip2/go-qrcode"
)

const (
	AdminTokenHeader  = "X-Conduit-Admin-Token"
	AdminPairPath     = "/internal/admin/pair-ticket"
	AdminPairPINPath  = "/internal/admin/pair-pin"
	AdminStatusPath   = "/internal/admin/status"
	OneTimePairUIPath = "/internal/pair-ui"
	PublicPairPINPath = "/api/v1/pair/pin"
	maxPINAttempts    = 3
)

type StatusProvider func() map[string]any

type webPairEntry struct {
	URI       string
	ExpiresAt time.Time
	Consumed  bool
}

type pinEntry struct {
	Code           string
	ExpiresAt      time.Time
	FailedAttempts int
}

// AdminServer exposes loopback-only, admin-token-authenticated management endpoints,
// one-time-token browser QR rendering, and the 6-digit PIN pairing endpoint.
type AdminServer struct {
	gw             *Gateway
	adminToken     string
	statusProvider StatusProvider

	mu        sync.Mutex
	webTokens map[string]*webPairEntry
	activePIN *pinEntry
}

func NewAdminServer(gw *Gateway, adminToken string, statusProvider StatusProvider) *AdminServer {
	if adminToken == "" {
		b := make([]byte, 32)
		_, _ = rand.Read(b)
		adminToken = hex.EncodeToString(b)
	}
	return &AdminServer{
		gw:             gw,
		adminToken:     adminToken,
		statusProvider: statusProvider,
		webTokens:      make(map[string]*webPairEntry),
	}
}

func (a *AdminServer) AdminToken() string {
	return a.adminToken
}

func (a *AdminServer) Register(srv *transport.Server) {
	srv.HandleHTTP(AdminPairPath, http.HandlerFunc(a.HandlePairTicket))
	srv.HandleHTTP(AdminPairPINPath, http.HandlerFunc(a.HandleIssuePairPIN))
	srv.HandleHTTP(AdminStatusPath, http.HandlerFunc(a.HandleStatus))
	srv.HandleHTTP(OneTimePairUIPath, http.HandlerFunc(a.HandlePairUI))
	srv.HandleHTTP(PublicPairPINPath, http.HandlerFunc(a.HandleRedeemPairPIN))
}

func (a *AdminServer) HasActivePairing() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.activePIN != nil && time.Now().Before(a.activePIN.ExpiresAt) {
		return true
	}
	return false
}

func (a *AdminServer) authorize(w http.ResponseWriter, r *http.Request) bool {
	if !transport.IsLoopbackAddr(r.RemoteAddr) {
		http.Error(w, "loopback only", http.StatusForbidden)
		return false
	}
	got := r.Header.Get(AdminTokenHeader)
	if subtle.ConstantTimeCompare([]byte(got), []byte(a.adminToken)) != 1 {
		http.Error(w, "unauthorized admin token", http.StatusUnauthorized)
		return false
	}
	return true
}

type AdminPairTicketResponse struct {
	HostID      string `json:"host_id"`
	PairingURI  string `json:"pairing_uri"`
	ExpiresAtMs int64  `json:"expires_at_ms"`
	WebToken    string `json:"web_token,omitempty"`
}

func (a *AdminServer) HandlePairTicket(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.authorize(w, r) {
		return
	}

	var req struct {
		TTLSeconds int  `json:"ttl_seconds"`
		WithWeb    bool `json:"with_web"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	ttl := 120 * time.Second
	if req.TTLSeconds > 0 && req.TTLSeconds <= 600 {
		ttl = time.Duration(req.TTLSeconds) * time.Second
	}

	uri, ticket, err := a.gw.CreatePairingTicket(ttl)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := AdminPairTicketResponse{
		HostID:      ticket.HostId,
		PairingURI:  uri,
		ExpiresAtMs: ticket.ExpiresAtMs,
	}

	if req.WithWeb {
		b := make([]byte, 24)
		_, _ = rand.Read(b)
		webTok := hex.EncodeToString(b)
		a.mu.Lock()
		// Prune expired tokens.
		now := time.Now()
		for k, v := range a.webTokens {
			if v.Consumed || now.After(v.ExpiresAt) {
				delete(a.webTokens, k)
			}
		}
		a.webTokens[webTok] = &webPairEntry{
			URI:       uri,
			ExpiresAt: time.UnixMilli(ticket.ExpiresAtMs),
		}
		a.mu.Unlock()
		resp.WebToken = webTok
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

type AdminPairPINResponse struct {
	PIN          string `json:"pin"`
	FormattedPIN string `json:"formatted_pin"`
	ShortCode    string `json:"short_code,omitempty"`
	LANIP        string `json:"lan_ip,omitempty"`
	Fingerprint  string `json:"fingerprint,omitempty"`
	ExpiresAtMs  int64  `json:"expires_at_ms"`
	TTLSeconds   int    `json:"ttl_seconds"`
}

// HandleIssuePairPIN generates a single-use 6-digit numeric PIN (default 60s TTL, burns after 3 wrong tries).
func (a *AdminServer) HandleIssuePairPIN(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.authorize(w, r) {
		return
	}

	var req struct {
		TTLSeconds int `json:"ttl_seconds"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	ttlSec := 60
	if req.TTLSeconds > 0 && req.TTLSeconds <= 300 {
		ttlSec = req.TTLSeconds
	}

	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		http.Error(w, "pin generation failed", http.StatusInternalServerError)
		return
	}
	code := fmt.Sprintf("%06d", n.Int64())
	expiresAt := time.Now().Add(time.Duration(ttlSec) * time.Second)

	a.mu.Lock()
	a.activePIN = &pinEntry{
		Code:      code,
		ExpiresAt: expiresAt,
	}
	a.mu.Unlock()

	lanIP := transport.DetectPhysicalLANIPv4()
	wsPort := transport.DefaultWSPort
	if hi := a.gw.HostInfo(); hi != nil {
		for _, ep := range hi.Endpoints {
			if u, err := url.Parse(ep.Url); err == nil {
				if p, err := strconv.Atoi(u.Port()); err == nil && p > 0 {
					wsPort = p
				}
				h := u.Hostname()
				if ip := net.ParseIP(h); ip != nil && !ip.IsLoopback() && transport.IsAllowedPrivateOrLoopbackIP(ip) {
					if lanIP == "" {
						lanIP = h
					}
				}
			}
		}
	}
	shortCode := ""
	if lanIP != "" {
		if sc, err := transport.EncodeShortCode(lanIP, wsPort, code); err == nil {
			shortCode = sc
		}
	}
	fp := transport.FormatShortFingerprint(a.gw.HostIdentity().Ed25519Pub)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(AdminPairPINResponse{
		PIN:          code,
		FormattedPIN: code[:3] + "-" + code[3:],
		ShortCode:    shortCode,
		LANIP:        lanIP,
		Fingerprint:  fp,
		ExpiresAtMs:  expiresAt.UnixMilli(),
		TTLSeconds:   ttlSec,
	})
}

// HandleRedeemPairPIN binds a new device over LAN/loopback using the 6-digit one-time PIN.
// Burns the PIN immediately after 3 consecutive failed attempts or 1 successful pairing.
func (a *AdminServer) HandleRedeemPairPIN(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Reject non-private/non-loopback sources to prevent public internet PIN brute-force.
	if remoteHost, _, splitErr := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr)); splitErr == nil {
		if !transport.IsAllowedPrivateOrLoopbackIP(net.ParseIP(remoteHost)) {
			http.Error(w, "PIN pairing is only permitted from loopback or private LAN", http.StatusForbidden)
			return
		}
	} else if ip := net.ParseIP(strings.TrimSpace(r.RemoteAddr)); ip != nil && !transport.IsAllowedPrivateOrLoopbackIP(ip) {
		http.Error(w, "PIN pairing is only permitted from loopback or private LAN", http.StatusForbidden)
		return
	}

	var req struct {
		PIN               string `json:"pin"`
		DeviceID          string `json:"device_id"`
		DeviceName        string `json:"device_name"`
		Platform          string `json:"platform"`
		DeviceEd25519PubB64 string `json:"device_ed25519_pub_b64"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	cleanPIN := strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(req.PIN))
	if len(cleanPIN) != 6 {
		http.Error(w, "PIN must be 6 digits", http.StatusBadRequest)
		return
	}

	pubBytes, err := decodeBase64Flexible(req.DeviceEd25519PubB64)
	if err != nil || len(pubBytes) != ed25519.PublicKeySize {
		http.Error(w, "invalid device_ed25519_pub_b64", http.StatusBadRequest)
		return
	}
	derivedID := store.DeriveID(pubBytes)
	if req.DeviceID != "" && req.DeviceID != derivedID {
		http.Error(w, "device_id does not match ed25519 public key", http.StatusBadRequest)
		return
	}

	a.mu.Lock()
	if a.activePIN == nil || time.Now().After(a.activePIN.ExpiresAt) {
		a.activePIN = nil
		a.mu.Unlock()
		http.Error(w, "no active pairing PIN or PIN expired", http.StatusUnauthorized)
		return
	}
	if subtle.ConstantTimeCompare([]byte(cleanPIN), []byte(a.activePIN.Code)) != 1 {
		a.activePIN.FailedAttempts++
		burned := a.activePIN.FailedAttempts >= maxPINAttempts
		if burned {
			a.activePIN = nil
		}
		a.mu.Unlock()
		if burned {
			http.Error(w, "PIN invalidated after 3 failed attempts", http.StatusUnauthorized)
		} else {
			http.Error(w, "invalid PIN", http.StatusUnauthorized)
		}
		return
	}
	// Match: consume one-time PIN immediately.
	a.activePIN = nil
	a.mu.Unlock()

	nowMs := time.Now().UnixMilli()
	devName := strings.TrimSpace(req.DeviceName)
	if devName == "" {
		devName = "mobile-device"
	}
	if err := a.gw.Store().UpsertDevice(&store.Device{
		DeviceID:     derivedID,
		DeviceName:   devName,
		Platform:     req.Platform,
		Ed25519Pub:   ed25519.PublicKey(pubBytes),
		PairedAtMs:   nowMs,
		LastSeenAtMs: nowMs,
	}); err != nil {
		http.Error(w, "failed to persist device", http.StatusInternalServerError)
		return
	}

	hostInfo := a.gw.HostInfo()
	eps := make([]map[string]any, 0, len(hostInfo.Endpoints))
	for _, ep := range hostInfo.Endpoints {
		eps = append(eps, map[string]any{
			"kind":     int32(ep.Kind),
			"url":      ep.Url,
			"priority": ep.Priority,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"host_id":              a.gw.HostIdentity().HostID,
		"host_name":            a.gw.HostIdentity().DisplayName,
		"host_ed25519_pub_b64": base64.StdEncoding.EncodeToString(a.gw.HostIdentity().Ed25519Pub),
		"endpoints":            eps,
	})
}

func decodeBase64Flexible(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	if b, err := base64.StdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	if b, err := base64.RawStdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	if b, err := base64.RawURLEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return base64.URLEncoding.DecodeString(s)
}

func (a *AdminServer) HandleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.authorize(w, r) {
		return
	}
	data := map[string]any{
		"ok":      true,
		"host_id": a.gw.HostIdentity().HostID,
		"version": GatewayVersion,
	}
	if a.statusProvider != nil {
		for k, v := range a.statusProvider() {
			data[k] = v
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(data)
}

func (a *AdminServer) HandlePairUI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !transport.IsLoopbackAddr(r.RemoteAddr) {
		http.Error(w, "loopback only", http.StatusForbidden)
		return
	}
	tok := strings.TrimSpace(r.URL.Query().Get("t"))
	if tok == "" {
		http.Error(w, "missing one-time token", http.StatusUnauthorized)
		return
	}

	a.mu.Lock()
	entry, ok := a.webTokens[tok]
	if !ok || entry.Consumed || time.Now().After(entry.ExpiresAt) {
		delete(a.webTokens, tok)
		a.mu.Unlock()
		http.Error(w, "one-time pairing link expired or already consumed; run `conduit pair --web` again", http.StatusGone)
		return
	}
	entry.Consumed = true
	delete(a.webTokens, tok)
	uri := entry.URI
	expiresAt := entry.ExpiresAt
	a.mu.Unlock()

	svg, err := RenderQRCodeSVG(uri)
	if err != nil {
		http.Error(w, "failed to render qr", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprintf(w, `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8"/>
<title>Conduit Pairing QR</title>
<style>
  body { background:#0b0f14; color:#e6edf3; font-family:system-ui,-apple-system,sans-serif; display:flex; align-items:center; justify-content:center; min-height:100vh; margin:0; }
  .card { background:#161b22; border:1px solid #30363d; border-radius:16px; padding:28px; max-width:460px; width:90%%; text-align:center; box-shadow:0 12px 32px rgba(0,0,0,.45); }
  h1 { font-size:20px; margin:0 0 8px; }
  p { color:#8b949e; font-size:13px; margin:0 0 18px; }
  .qr { background:#ffffff; padding:16px; border-radius:12px; display:inline-block; margin-bottom:16px; }
  .uri { background:#0d1117; border:1px solid #30363d; border-radius:8px; padding:10px; font-family:ui-monospace,monospace; font-size:11px; word-break:break-all; color:#79c0ff; text-align:left; }
  .meta { margin-top:12px; font-size:12px; color:#8b949e; }
</style>
</head>
<body>
  <div class="card">
    <h1>Conduit Mobile Pairing</h1>
    <p>Scan with Conduit Mobile or copy the URI below. This page is single-use.</p>
    <div class="qr">%s</div>
    <div class="uri">%s</div>
    <div class="meta">Expires at %s</div>
  </div>
</body>
</html>`, svg, html.EscapeString(uri), html.EscapeString(expiresAt.Format(time.RFC3339)))
}

// RenderQRCodeSVG generates a crisp inline SVG for the given text payload.
func RenderQRCodeSVG(content string) (string, error) {
	q, err := qrcode.New(content, qrcode.Medium)
	if err != nil {
		return "", err
	}
	bitmap := q.Bitmap()
	size := len(bitmap)
	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="260" height="260" shape-rendering="crispEdges">`, size, size)
	sb.WriteString(`<rect width="100%" height="100%" fill="#ffffff"/>`)
	for y, row := range bitmap {
		for x, black := range row {
			if black {
				fmt.Fprintf(&sb, `<rect x="%d" y="%d" width="1" height="1" fill="#000000"/>`, x, y)
			}
		}
	}
	sb.WriteString(`</svg>`)
	return sb.String(), nil
}
