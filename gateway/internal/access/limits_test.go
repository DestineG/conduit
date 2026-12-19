package access

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/relay/protocol"
)

func TestTransportLimits(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/transport-limits.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	values := map[string]any{
		"lan_frame_limit_bytes":       LANFrameLimit,
		"relay_frame_limit_bytes":     RelayFrameLimit,
		"wire_overhead_reserve_bytes": WireOverheadReserve,
		"lan_chunk_limit_bytes":       LANChunkLimit,
		"relay_chunk_limit_bytes":     RelayChunkLimit,
		"upload_idle_ttl_ms":          UploadIdleTTL.Milliseconds(),
		"max_hook_payload_bytes":      MaxHookPayloadBytes,
		"max_devices_per_host":        protocol.MaxDevicesPerHost,
		"max_challenge_window_ms":     protocol.MaxChallengeWindowMs,
		"max_open_data_window_ms":     protocol.MaxOpenDataWindowMs,
		"priority_queue_slots":        PriorityQueueSlots,
		"priority_queue_weights":      PriorityQueueWeights,
		"default_ws_port":             DefaultWSPort,
		"default_discovery_port":      DefaultDiscoveryPort,
	}
	for key, value := range values {
		got, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		// Compare exact numbers and array lengths, ignoring JSON whitespace.
		var want bytes.Buffer
		if err := json.Compact(&want, fixture[key]); err != nil {
			t.Errorf("missing or invalid fixture value %s: %v", key, err)
		} else if !bytes.Equal(got, want.Bytes()) {
			t.Errorf("%s = %s, want %s", key, got, want.Bytes())
		}
		delete(fixture, key)
	}
	for key := range fixture {
		t.Errorf("unchecked transport limit %s", key)
	}
}

func TestAccessTimeoutDefaults(t *testing.T) {
	for _, tc := range []struct {
		name      string
		got, want time.Duration
	}{
		{"dial", DefaultRelayDialTimeout, 10 * time.Second},
		{"challenge", DefaultRelayChallengeTimeout, 10 * time.Second},
		{"open data", DefaultRelayOpenDataTimeout, 15 * time.Second},
		{"control ack", DefaultRelayControlAckTimeout, 10 * time.Second},
		{"session write", DefaultSessionWriteTimeout, 15 * time.Second},
	} {
		if tc.got != tc.want {
			t.Errorf("%s timeout = %v, want %v", tc.name, tc.got, tc.want)
		}
	}
}
