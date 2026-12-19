package driver_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
)

func TestHookPayloadLimit(t *testing.T) {
	b, err := os.ReadFile("../../../docs/transport-limits.json")
	if err != nil {
		t.Fatal(err)
	}
	var limits map[string]json.RawMessage
	if err = json.Unmarshal(b, &limits); err != nil {
		t.Fatal(err)
	}
	var limit int
	if err = json.Unmarshal(limits["max_hook_payload_bytes"], &limit); err != nil || limit != driver.MaxHookPayloadBytes {
		t.Fatal(limit, err)
	}
}
