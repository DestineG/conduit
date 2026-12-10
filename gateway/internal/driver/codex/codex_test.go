package codex

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
)

func TestEnsureAPIKeyHomeTOMLTopLevelModelProvider(t *testing.T) {
	dir := t.TempDir()
	if err := EnsureAPIKeyHome(dir, "https://relay.example.com/v1"); err != nil {
		t.Fatalf("EnsureAPIKeyHome: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "config.toml"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	content := string(raw)
	idxTop := strings.Index(content, `model_provider = "custom"`)
	idxTbl := strings.Index(content, `[model_providers.custom]`)
	if idxTop < 0 || idxTbl < 0 {
		t.Fatalf("missing expected TOML entries:\n%s", content)
	}
	if idxTop > idxTbl {
		t.Fatalf("TOML BUG (#375 P1-3): model_provider MUST appear BEFORE [model_providers.custom]:\n%s", content)
	}
}

func TestPortHistorySkipsAccountScopedRollout(t *testing.T) {
	fromHome := t.TempDir()
	toHome := t.TempDir()
	sessDir := filepath.Join(fromHome, "sessions", "2026", "12", "10")
	_ = os.MkdirAll(sessDir, 0o700)

	// 1. account_scoped: true -> MUST skip PORT and return account_scoped_rebind
	scopedLine := `{"type":"session_meta","payload":{"id":"thr_scoped","cwd":"D:\\repo","account_scoped":true}}` + "\n"
	_ = os.WriteFile(filepath.Join(sessDir, "rollout-thr_scoped.jsonl"), []byte(scopedLine), 0o600)

	d := New(Config{})
	res, err := d.PortHistory(context.Background(), driver.PortHistoryReq{
		FromAccount: driver.AccountEnv{HomeDir: fromHome},
		ToAccount:   driver.AccountEnv{HomeDir: toHome},
		NativeID:    "thr_scoped",
	})
	if err != nil || res.Attempted || res.PortedNativeID != "" || res.Result != "account_scoped_rebind" {
		t.Fatalf("expected account_scoped_rebind skip, got %+v, %v", res, err)
	}

	// 2. account_scoped: false -> copies rollout atomically and returns PortedNativeID
	portableLine := `{"type":"session_meta","payload":{"id":"thr_port","cwd":"D:\\repo","account_scoped":false}}` + "\n"
	_ = os.WriteFile(filepath.Join(sessDir, "rollout-thr_port.jsonl"), []byte(portableLine), 0o600)

	res2, err := d.PortHistory(context.Background(), driver.PortHistoryReq{
		FromAccount: driver.AccountEnv{HomeDir: fromHome},
		ToAccount:   driver.AccountEnv{HomeDir: toHome},
		NativeID:    "thr_port",
	})
	if err != nil || !res2.Attempted || res2.PortedNativeID != "thr_port" || res2.Result != "copied" {
		t.Fatalf("expected successful PORT copy, got %+v, %v", res2, err)
	}
}

func TestScanRolloutUsageExtractsTurnContextAndConfigModel(t *testing.T) {
	home := t.TempDir()
	_ = os.WriteFile(filepath.Join(home, "config.toml"), []byte("model = \"gpt-5.3-codex\"\n"), 0o600)
	sessDir := filepath.Join(home, "sessions", "2026", "12", "11")
	_ = os.MkdirAll(sessDir, 0o700)
	rollout := strings.Join([]string{
		`{"type":"session_meta","payload":{"id":"thr_m1","cwd":"D:\\repo"}}`,
		`{"timestamp":"2026-12-11T05:00:00Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":100,"cached_input_tokens":50,"output_tokens":20}}}}`,
		`{"type":"turn_context","payload":{"model":"o4-mini"}}`,
		`{"timestamp":"2026-12-11T05:01:00Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":200,"cached_input_tokens":0,"output_tokens":40}}}}`,
	}, "\n") + "\n"
	_ = os.WriteFile(filepath.Join(sessDir, "rollout-thr_m1.jsonl"), []byte(rollout), 0o600)

	entries := ScanRolloutUsage(home, "codex/default", 0)
	if len(entries) != 2 {
		t.Fatalf("expected 2 usage entries, got %d", len(entries))
	}
	if entries[0].ModelID != "gpt-5.3-codex" || entries[1].ModelID != "o4-mini" {
		t.Fatalf("unexpected extracted models: [0]=%q [1]=%q", entries[0].ModelID, entries[1].ModelID)
	}
}
