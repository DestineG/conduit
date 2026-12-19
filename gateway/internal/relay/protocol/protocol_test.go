package protocol

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestFrozenVector(t *testing.T) {
	raw, err := os.ReadFile("../../../../docs/relay-test-vector.json")
	if err != nil {
		t.Fatal(err)
	}
	var vector struct{ Inputs, Expected map[string]any }
	if err := json.Unmarshal(raw, &vector); err != nil {
		t.Fatal(err)
	}
	in, want := vector.Inputs, vector.Expected
	get := func(k string) string { return in[k].(string) }
	key := func(name string) ed25519.PrivateKey {
		seed, err := hex.DecodeString(get(name + "_ed25519_seed_hex"))
		if err != nil {
			t.Fatal(err)
		}
		return ed25519.NewKeyFromSeed(seed)
	}
	host, device := key("host"), key("device")
	domain, h := get("domain"), get("host_id")
	d := NewDevice(domain, h, device.Public().(ed25519.PublicKey))
	if ID(host.Public().(ed25519.PublicKey)) != h || d.DeviceID != get("device_id") || d.RouteID != want["route_id"] {
		t.Fatal(d)
	}
	ch := Frame{Nonce: get("nonce_b64url"), TS: int64(in["ts_ms"].(float64)), Exp: int64(in["exp_ms"].(float64))}
	auth := Frame{V: 1, Type: "client_auth", RouteID: d.RouteID, DeviceID: d.DeviceID}
	data := auth.Transcript(domain, h, ch)
	sum := sha256.Sum256(data)
	auth.Sign(device, domain, h, ch)
	if len(data) != 290 || float64(len(data)) != want["client_auth_transcript_len"] || hex.EncodeToString(sum[:]) != want["client_auth_transcript_sha256_hex"] || auth.Signature != want["client_auth_signature_b64url"] {
		t.Fatalf("vector mismatch %d %x %s", len(data), sum, auth.Signature)
	}
	open := Frame{V: 1, Type: "open_data", Generation: ch.Nonce, Nonce: Random(32), TS: ch.TS, Exp: ch.Exp, Rev: 2, ConnID: Random(16), DeviceID: d.DeviceID, RouteID: d.RouteID}
	for _, tc := range []struct {
		m, ch Frame
		key   ed25519.PrivateKey
	}{
		{auth, ch, device},
		{Frame{V: 1, Type: "host_auth", Rev: 1, HostID: h, Devices: []Device{d}}, ch, host},
		{Frame{V: 1, Type: "data_auth", Generation: ch.Nonce, HostID: h, ConnID: open.ConnID}, open, host},
		{Frame{V: 1, Type: "sync_devices", Generation: ch.Nonce, Rev: 2, Devices: []Device{d}}, Frame{}, host},
		{Frame{V: 1, Type: "kick_device", Generation: ch.Nonce, Rev: 3, DeviceID: d.DeviceID}, Frame{}, host},
	} {
		tc.m.Sign(tc.key, domain, h, tc.ch)
		raw, _ := json.Marshal(tc.m)
		got, err := Parse(raw)
		pub := tc.key.Public().(ed25519.PublicKey)
		if err != nil || !got.Verify(pub, domain, h, tc.ch) || got.Verify(pub, "other.example", h, tc.ch) {
			t.Fatal(tc.m.Type, err)
		}
	}
}

func TestStrictFrames(t *testing.T) {
	valid := `{"v":1,"type":"ready","conn_id":"` + Random(16) + `"}`
	if _, err := Parse([]byte(valid)); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		valid + "{}", valid + "!", strings.Replace(valid, `"}`, `="}`, 1),
		strings.Replace(valid, `"v":1`, `"v":"1"`, 1),
		strings.Replace(valid, `"v":1`, `"V":1`, 1),
		strings.Replace(valid, `"v":1`, `"v":null`, 1),
		strings.Replace(valid, `"v":1`, `"v":1,"v":1`, 1),
		strings.Replace(valid, `"v":1`, `"v":1,"unknown":1`, 1),
		`{"v":1,"type":"error","code":"offline"}`,
		`{"v":1,"type":"devices_ack","generation":"` + Random(32) + `","rev":9007199254740992}`,
	} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Error("accepted", bad)
		}
	}
	d := NewDevice("relay.example", "host", make([]byte, 32))
	for _, list := range [][]Device{nil, {}, {d}, {d, d}} {
		raw, _ := json.Marshal(Frame{V: 1, Type: "sync_devices", Generation: Random(32), Rev: 2, Devices: list, Signature: Random(64)})
		_, err := Parse(raw)
		if (err == nil) != (list != nil && len(list) <= 1) {
			t.Error(string(raw), err)
		}
		if len(list) == 1 {
			dup := strings.Replace(string(raw), `"device_id":`, `"device_id":"","device_id":`, 1)
			if _, err := Parse([]byte(dup)); err == nil {
				t.Error("duplicate nested key")
			}
		}
	}
}
