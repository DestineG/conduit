package codex

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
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
	if data, err := os.ReadFile(res2.PortedPath); err != nil || string(data) != portableLine {
		t.Fatal(res2.PortedPath, err)
	}
	req := driver.PortHistoryReq{FromAccount: driver.AccountEnv{AccountID: "named", HomeDir: fromHome}, ToAccount: driver.AccountEnv{HomeDir: toHome}, NativeID: "thr_port"}
	for _, want := range []string{"target_rollout_exists", "missing_source_home"} {
		if got, err := d.PortHistory(t.Context(), req); err != nil || got.Attempted || got.Result != want || got.PortedNativeID != "" {
			t.Fatal(got, err)
		}
		req.FromAccount.HomeDir = ""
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

func TestTailRolloutFromOffsetEventsItemsAndPartialLine(t *testing.T) {
	// #459 M5: Verify real Codex rollout tailing (task_started/task_complete/response_item),
	// system block filtering, stable ItemID, and partial trailing line offset preservation!
	p := filepath.Join(t.TempDir(), "rollout-thr1.jsonl")
	chunk1 := strings.Join([]string{
		`{"timestamp":"2026-12-11T06:00:00Z","ordinal":1,"type":"event_msg","payload":{"type":"task_started"}}`,
		`{"timestamp":"2026-12-11T06:00:01Z","ordinal":2,"type":"response_item","payload":{"type":"message","id":"msg_u1","role":"user","content":[{"type":"input_text","text":"<environment_context>noise</environment_context>"},{"type":"input_text","text":"Run tests"}]}}`,
		`{"timestamp":"2026-12-11T06:00:02Z","ordinal":3,"type":"response_item","payload":{"type":"message","role":"assistant","content":[{"type":"output_text","text":"All 41 passed!"}]}}`,
	}, "\n") + "\n" + `{"timestamp":"2026-12-11T06:00:03Z","type":"event_msg","payload":{"type":"task_com` // incomplete line!
	_ = os.WriteFile(p, []byte(chunk1), 0o600)

	act1, items1, off1 := TailRolloutFromOffset(p, "codex:thr1", "thr1", 0)
	if act1 == nil || act1.State != model.ActivityBusy {
		t.Fatalf("expected ActivityBusy from task_started, got %+v", act1)
	}
	if len(items1) != 2 || items1[0].ItemID != "msg_u1" || items1[0].Text != "Run tests" || items1[1].ItemID != "rollout:thr1:3" || items1[1].Text != "All 41 passed!" {
		t.Fatalf("unexpected items1: %+v", items1)
	}
	// Complete the partial trailing line and re-tail from off1
	f, _ := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o600)
	_, _ = f.WriteString(`plete"}}` + "\n")
	_ = f.Close()

	act2, items2, off2 := TailRolloutFromOffset(p, "codex:thr1", "thr1", off1)
	if act2 == nil || act2.State != model.ActivityIdle || len(items2) != 0 || off2 <= off1 {
		t.Fatalf("expected ActivityIdle after completing partial line, got act=%+v items=%d off1=%d off2=%d", act2, len(items2), off1, off2)
	}
}

func TestScanRolloutTailActivityFirstEncounterAndStaleMtime(t *testing.T) {
	// #466 P1-2: First-encounter scan returns Busy if last event_msg is task_started && mtime <= 10m,
	// Idle if mtime > 10m or last event_msg is task_complete.
	now := time.Now()
	p := filepath.Join(t.TempDir(), "rollout-busy.jsonl")
	_ = os.WriteFile(p, []byte(`{"type":"event_msg","payload":{"type":"task_started"}}`+"\n"), 0o600)

	if st := ScanRolloutTailActivity(p, now); st != model.ActivityBusy {
		t.Fatalf("expected ActivityBusy for fresh task_started rollout, got %v", st)
	}
	staleTime := now.Add(-15 * time.Minute)
	_ = os.Chtimes(p, staleTime, staleTime)
	if st := ScanRolloutTailActivity(p, now); st != model.ActivityIdle {
		t.Fatalf("expected ActivityIdle for stale >10m rollout, got %v", st)
	}

	pDone := filepath.Join(t.TempDir(), "rollout-done.jsonl")
	_ = os.WriteFile(pDone, []byte(
		`{"type":"event_msg","payload":{"type":"task_started"}}`+"\n"+
			`{"type":"event_msg","payload":{"type":"task_complete"}}`+"\n",
	), 0o600)
	if st := ScanRolloutTailActivity(pDone, now); st != model.ActivityIdle {
		t.Fatalf("expected ActivityIdle when last event_msg is task_complete, got %v", st)
	}
}
