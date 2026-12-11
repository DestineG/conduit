package antigravity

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

func TestScanLiveBackgroundTasksAllDeterministicRules(t *testing.T) {
	baseTime := time.Date(2026, 12, 11, 7, 23, 4, 0, time.Local)
	baseISO := baseTime.Format(time.RFC3339)
	baseMs := baseTime.UnixMilli()
	taskID := "33580430-aaaa-4bbb-8ccc-111111111111/task-1061"

	// Fixture 1: cloud-ops Timer: 1h 15m (DurationSeconds: 4500) + swarm_wait
	t.Run("CloudOpsTimerAndSenderTermination", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "transcript.jsonl")
		lines := []string{
			`{"type":"PLANNER_RESPONSE","created_at":"` + baseISO + `","tool_calls":[{"name":"schedule","arguments":{"DurationSeconds":4500,"Prompt":"check colab"}}]}`,
			`{"type":"GENERIC","status":"RUNNING","created_at":"` + baseISO + `","content":"Tool is running as a background task with task id: ` + taskID + `\nTask Description: Timer: 1h 15m"}`,
		}
		_ = os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o600)

		lsStart := baseMs - 60_000 // LS started 1m before task
		got := ScanLiveBackgroundTasks(p, "cloud-ops", lsStart, baseMs+10_000)
		if len(got) != 1 {
			t.Fatalf("expected 1 live timer task, got %+v", got)
		}
		if got[0].TaskID != taskID || got[0].Kind != model.TaskKindTimer || got[0].OwnerTitle != "cloud-ops" {
			t.Fatalf("unexpected task metadata: %+v", got[0])
		}
		wantTrigger := baseMs + 4500*1000
		wantDeadline := wantTrigger + 30_000
		if got[0].TriggerAtMs != wantTrigger || got[0].DeadlineAtMs != wantDeadline {
			t.Fatalf("expected trigger=%d deadline=%d, got trigger=%d deadline=%d", wantTrigger, wantDeadline, got[0].TriggerAtMs, got[0].DeadlineAtMs)
		}

		// Exceeding DeadlineAtMs deterministically expires the timer.
		if expired := ScanLiveBackgroundTasks(p, "cloud-ops", lsStart, wantDeadline+1); len(expired) != 0 {
			t.Fatalf("expected 0 tasks past deadline, got %+v", expired)
		}

		// Appending SYSTEM_MESSAGE with sender=<taskID> terminates Timer on first fire.
		f, _ := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o600)
		_, _ = f.WriteString(`{"type":"USER_INPUT","created_at":"` + baseTime.Add(75*time.Minute).Format(time.RFC3339) + `","content":"<SYSTEM_MESSAGE>\n[Message] sender=` + taskID + ` check colab\n</SYSTEM_MESSAGE>"}` + "\n")
		_ = f.Close()
		if afterFire := ScanLiveBackgroundTasks(p, "cloud-ops", lsStart, baseMs+10_000); len(afterFire) != 0 {
			t.Fatalf("expected 0 tasks after sender=%s fired, got %+v", taskID, afterFire)
		}
	})

	// Fixture 2: swarm_monitor IsDaemon=true excluded, and manage_task(kill) clears non-daemon Cron
	t.Run("IsDaemonExcludedAndManageTaskKillClears", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "transcript.jsonl")
		cronID := "monitor-conv/task-99"
		daemonID := "monitor-conv/task-daemon"
		lines := []string{
			`{"type":"PLANNER_RESPONSE","created_at":"` + baseISO + `","tool_calls":[{"name":"schedule","arguments":{"CronExpression":"*/3 * * * *","IsDaemon":true}}]}`,
			`{"type":"GENERIC","status":"RUNNING","created_at":"` + baseISO + `","content":"Tool is running as a background task with task id: ` + daemonID + `\nTask Description: Cron: */3 * * * *"}`,
			`{"type":"PLANNER_RESPONSE","created_at":"` + baseISO + `","tool_calls":[{"name":"schedule","arguments":{"CronExpression":"*/5 * * * *","IsDaemon":false}}]}`,
			`{"type":"GENERIC","status":"RUNNING","created_at":"` + baseISO + `","content":"Tool is running as a background task with task id: ` + cronID + `\nTask Description: Cron: */5 * * * *"}`,
		}
		_ = os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o600)

		got := ScanLiveBackgroundTasks(p, "monitor", baseMs-10_000, baseMs+1000)
		if len(got) != 1 || got[0].TaskID != cronID || got[0].Kind != model.TaskKindCron {
			t.Fatalf("expected ONLY non-daemon cron %s (IsDaemon excluded), got %+v", cronID, got)
		}

		// manage_task(kill) emits GENERIC(DONE) mentioning cronID + killed
		f, _ := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o600)
		_, _ = f.WriteString(`{"type":"GENERIC","status":"DONE","created_at":"` + baseTime.Add(2*time.Minute).Format(time.RFC3339) + `","content":"Task ` + cronID + ` has been killed."}` + "\n")
		_ = f.Close()
		if afterKill := ScanLiveBackgroundTasks(p, "monitor", baseMs-10_000, baseMs+200_000); len(afterKill) != 0 {
			t.Fatalf("expected 0 tasks after manage_task(kill), got %+v", afterKill)
		}
	})

	// Fixture 3: Server restart notice & LS process epoch boundary clear old tasks
	t.Run("ServerRestartNoticeAndLSEpochClearOldTasks", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "transcript.jsonl")
		lines := []string{
			`{"type":"PLANNER_RESPONSE","created_at":"` + baseISO + `","tool_calls":[{"name":"schedule","arguments":{"DurationSeconds":4500}}]}`,
			`{"type":"GENERIC","status":"RUNNING","created_at":"` + baseISO + `","content":"Tool is running as a background task with task id: ` + taskID + `\nTask Description: Timer: 1h 15m"}`,
		}
		_ = os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o600)

		// LS restarted 10s AFTER task creation -> cleared by LS epoch guard!
		if got := ScanLiveBackgroundTasks(p, "cloud-ops", baseMs+10_000, baseMs+20_000); len(got) != 0 {
			t.Fatalf("expected 0 tasks when createdAt < lsStartTimeMs, got %+v", got)
		}

		// Append server restart notice -> cleared even if lsStartTimeMs==0!
		f, _ := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o600)
		_, _ = f.WriteString(`{"type":"USER_INPUT","created_at":"` + baseTime.Add(1*time.Minute).Format(time.RFC3339) + `","content":"[Notice] All your subagents and background tasks have been stopped due to server restart."}` + "\n")
		_ = f.Close()
		if got := ScanLiveBackgroundTasks(p, "cloud-ops", 0, baseMs+120_000); len(got) != 0 {
			t.Fatalf("expected 0 tasks after server restart notice, got %+v", got)
		}
	})
}

func TestOldArtifactsDoNotEmitUpsertOnInitialTailSeed(t *testing.T) {
	dataDir := t.TempDir()
	convID := "blog-conv-1"
	convDir := filepath.Join(dataDir, "brain", convID)
	_ = os.MkdirAll(convDir, 0o700)
	artPath := filepath.Join(convDir, "walkthrough.md")
	_ = os.WriteFile(artPath, []byte("# Old Blog Walkthrough\n"), 0o600)
	oldTime := time.Now().Add(-2 * time.Hour)
	_ = os.Chtimes(artPath, oldTime, oldTime)

	drv := New(Config{DataDir: dataDir, ConfigDir: t.TempDir()})
	rtIface, err := drv.OpenRuntime(context.Background(), driver.AccountEnv{AccountID: "antigravity/default"})
	if err != nil {
		t.Fatalf("OpenRuntime: %v", err)
	}
	rt := rtIface.(*Runtime)

	var upserts []model.FactItemUpsert
	sink := func(f model.Fact) {
		if u, ok := f.(model.FactItemUpsert); ok {
			upserts = append(upserts, u)
		}
	}

	// First call (!initialized) MUST NOT emit FactItemUpsert for pre-existing disk artifacts!
	rt.tailConvTranscriptAndArtifacts(sink, convID, CanonicalSessionID(convID), time.Now().UnixMilli())
	if len(upserts) != 0 {
		t.Fatalf("expected 0 artifact upserts on initial seed, got %+v", upserts)
	}

	// After init, a newly written artifact emits with its real file mtime (not clobbering with now).
	newArtPath := filepath.Join(convDir, "implementation_plan.md")
	_ = os.WriteFile(newArtPath, []byte("# New Plan\n"), 0o600)
	realTs := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	_ = os.Chtimes(newArtPath, realTs, realTs)

	rt.tailConvTranscriptAndArtifacts(sink, convID, CanonicalSessionID(convID), time.Now().UnixMilli())
	if len(upserts) != 1 {
		t.Fatalf("expected 1 upsert for newly added artifact, got %d", len(upserts))
	}
	if upserts[0].Item.UpdatedAtMs != realTs.UnixMilli() || upserts[0].TsMs != realTs.UnixMilli() {
		t.Fatalf("expected artifact timestamp=%d (file mtime), got item=%d fact=%d", realTs.UnixMilli(), upserts[0].Item.UpdatedAtMs, upserts[0].TsMs)
	}
}
