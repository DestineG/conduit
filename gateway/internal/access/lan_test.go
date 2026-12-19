package access

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestPINRateAndConsumption(t *testing.T) {
	registry := NewShortCodeRegistry()
	code := registry.Issue("conduit://pair?secret", time.Minute)
	request := func(ip, method, code string, want int) {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/pair/pin", strings.NewReader(fmt.Sprintf(`{"pin":%q}`, code)))
		req.RemoteAddr = ip + ":5000"
		req.Header.Set("X-Forwarded-For", "127.0.0.1")
		rec := httptest.NewRecorder()
		registry.HTTPHandler().ServeHTTP(rec, req)
		if rec.Code != want || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("status %d, expected %d", rec.Code, want)
		}
		if want == 200 && !strings.Contains(rec.Body.String(), `"pair_uri":"conduit://pair?secret"`) {
			t.Fatal(rec.Body)
		}
	}
	request("8.8.8.8", "POST", code, 403)
	request("192.168.1.1", "GET", code, 405)
	request("192.168.1.1", "POST", "1234ab", 400)
	request("192.168.1.1", "POST", code, 200)
	request("192.168.1.1", "POST", code, 404)
	for i := 0; i < 2; i++ {
		request("192.168.1.1", "POST", code, 404)
	}
	request("192.168.1.1", "POST", code, 429)
	for i := 0; i < 15; i++ {
		request(fmt.Sprintf("10.0.0.%d", i+1), "POST", code, 404)
	}
	request("127.0.0.1", "POST", code, 429)
}

func TestDynamicDiscoveryPacket(t *testing.T) {
	active := false
	d := DiscoveryInfo{HostID: "id", DisplayName: "Name", WSPort: 19001, PairingActive: func() bool { return active }, HostPublicKey: []byte("abcdefghij")}
	for i := range 2 {
		active = i == 1
		var m map[string]any
		if err := json.Unmarshal(d.packet(), &m); err != nil || len(m) != 6 || m["v"] != float64(1) || m["ws_port"] != float64(19001) || m["pairing_active"] != active || m["host_id"] != "id" || m["display_name"] != "Name" || m["ed25519_fingerprint"] != "6162636465666768" || DiscoveryUDPPort != 18421 {
			t.Fatal(m, err)
		}
	}
}

func TestWSRoutesAndPendingShutdown(t *testing.T) {
	s := NewServer(ServerConfig{Addr: "127.0.0.1:0"}, nil, nil, nil)
	addr, err := s.Start(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	d := websocket.Dialer{Subprotocols: []string{SubprotocolConfirmV1}}
	for _, path := range []string{"/", "/ws/other", "/pair-code", "/ws"} {
		_, res, err := d.Dial("ws://"+addr+path, http.Header{"Origin": {"https://outside.example"}})
		if err == nil || res == nil {
			t.Fatal(path, err)
		}
		res.Body.Close()
		if path == "/ws" && res.StatusCode != 403 || path != "/ws" && res.StatusCode != 404 {
			t.Fatal(path, res.StatusCode)
		}
	}
	ws, _, err := d.Dial("ws://"+addr+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	if ws.Subprotocol() != SubprotocolConfirmV1 {
		t.Fatal(ws.Subprotocol())
	}
	if err := s.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	ws.SetReadDeadline(time.Now().Add(time.Second))
	if _, _, err := ws.ReadMessage(); !websocket.IsCloseError(err, 1001) {
		t.Fatal(err)
	}
}
