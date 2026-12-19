package protocol

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRelayLimits(t *testing.T) {
	raw, err := os.ReadFile("../../../../docs/transport-limits.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Frame     int `json:"relay_frame_limit_bytes"`
		Devices   int `json:"max_devices_per_host"`
		Challenge int `json:"max_challenge_window_ms"`
		OpenData  int `json:"max_open_data_window_ms"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if MaxFrameBytes != fixture.Frame || MaxDevicesPerHost != fixture.Devices ||
		MaxChallengeWindowMs != fixture.Challenge || MaxOpenDataWindowMs != fixture.OpenData {
		t.Fatalf("relay limits (frame=%d devices=%d challenge=%d openData=%d) differ from fixture %+v",
			MaxFrameBytes, MaxDevicesPerHost, MaxChallengeWindowMs, MaxOpenDataWindowMs, fixture)
	}
}

func TestControlFrameLimit(t *testing.T) {
	const msg = `{"v":1,"type":"error","code":"busy"}`
	raw := []byte(msg + strings.Repeat(" ", (64<<10)-len(msg)))
	if _, err := Parse(raw); err != nil {
		t.Fatalf("64 KiB control frame: %v", err)
	}
	if _, err := Parse(append(raw, ' ')); err != ErrInvalid {
		t.Fatalf("oversized control frame: got %v, want ErrInvalid", err)
	}
}

func TestRelayTimeDefaults(t *testing.T) {
	for _, tc := range []struct {
		name      string
		got, want time.Duration
	}{
		{"auth timeout", DefaultAuthTimeout, 5 * time.Second},
		{"open timeout", DefaultOpenTimeout, 10 * time.Second},
		{"write timeout", DefaultWriteTimeout, 15 * time.Second},
		{"ping interval", DefaultPingInterval, 15 * time.Second},
		{"pong timeout", DefaultPongTimeout, 45 * time.Second},
	} {
		if tc.got != tc.want {
			t.Errorf("%s = %v, want %v", tc.name, tc.got, tc.want)
		}
	}
}
