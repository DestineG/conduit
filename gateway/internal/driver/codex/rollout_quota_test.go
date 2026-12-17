package codex

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStaleRolloutUsesObservationTime(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "sessions")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	data := `{"type":"session_meta","payload":{"id":"example"}}
{"timestamp":"2026-01-01T00:00:00Z","payload":{"rate_limits":{"primary":{"used_percent":20}}}}
{"payload":{"rate_limits":{"primary":{"used_percent":99}}}}
`
	if err := os.WriteFile(filepath.Join(dir, "rollout-example.jsonl"), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	w := ReadLatestRolloutQuota(home)
	if len(w) != 1 || !w[0].Stale || w[0].AsOfMs != 1767225600000 {
		t.Fatal(w)
	}
}
