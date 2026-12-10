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
