package codex

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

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
