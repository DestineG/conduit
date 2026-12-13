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

func makeStructuredTranscriptPaths(t *testing.T, convID, taskLeaf string) (brainDir, tPath, logPath string) {
	t.Helper()
	brainDir = t.TempDir()
	tPath = TranscriptPath(brainDir, convID)
	if err := os.MkdirAll(filepath.Dir(tPath), 0o700); err != nil {
		t.Fatalf("mkdir logs: %v", err)
	}
	logPath = filepath.Join(brainDir, convID, ".system_generated", "tasks", taskLeaf+".log")
	if err := os.MkdirAll(filepath.Dir(logPath), 0o700); err != nil {
		t.Fatalf("mkdir tasks: %v", err)
	}
	return brainDir, tPath, logPath
}

func TestV316CommandSlidingTTLHardCapAndLogRenewal(t *testing.T) {
	// Align baseTime to exact 15m boundary for deterministic quantization assertions.
	baseTime := time.Date(2026, 12, 13, 16, 30, 0, 0, time.UTC)
	baseISO := baseTime.Format(time.RFC3339)
	baseMs := baseTime.UnixMilli()
	convID := "33580430-3aec-4291-8037-4698ce029808"
	taskID := convID + "/task-3222"

	// Group 1: Long command (task-3222 model) with LS epoch (12h idle / 72h hardCap)
	t.Run("LongCommandWithLSAndLogRenewalAnd72hHardCap", func(t *testing.T) {
		_, tPath, logPath := makeStructuredTranscriptPaths(t, convID, "task-3222")
		lines := []string{
			`{"type":"PLANNER_RESPONSE","created_at":"` + baseISO + `","tool_calls":[{"name":"run_command","arguments":{"CommandLine":"python train.py","toolSummary":"\"Colab A100 training\""}}]}`,
			`{"type":"GENERIC","status":"RUNNING","created_at":"` + baseISO + `","content":"Tool is running as a background task with task id: ` + taskID + `"}`,
		}
		_ = os.WriteFile(tPath, []byte(strings.Join(lines, "\n")+"\n"), 0o600)

		lsStart := baseMs - 60_000
		// 1a. Silent at T0 + 6h10m (past old 6h cutoff) -> still alive (12h idle TTL), label unquoted!
		got6h10 := ScanLiveBackgroundTasks(tPath, "cloud-ops", lsStart, baseMs+(6*3600+600)*1000)
		if len(got6h10) != 1 || got6h10[0].TaskID != taskID || got6h10[0].Label != "Colab A100 training" {
			t.Fatalf("expected task-3222 alive at 6h10m with unquoted label, got %+v", got6h10)
		}

		// 1b. At T0 + 13h with no log writes -> expired (> 12h idle TTL)
		if got13hNoLog := ScanLiveBackgroundTasks(tPath, "cloud-ops", lsStart, baseMs+13*3600*1000); len(got13hNoLog) != 0 {
			t.Fatalf("expected expired at 13h with no log writes, got %+v", got13hNoLog)
		}

		// 1c. Write tasks/task-3222.log at T0 + 12h30m -> alive at T0 + 13h!
		_ = os.WriteFile(logPath, []byte("epoch 50 loss=0.12\n"), 0o600)
		logT := baseTime.Add(12*time.Hour + 30*time.Minute)
		_ = os.Chtimes(logPath, logT, logT)
		got13hWithLog := ScanLiveBackgroundTasks(tPath, "cloud-ops", lsStart, baseMs+13*3600*1000)
		if len(got13hWithLog) != 1 {
			t.Fatalf("expected task-3222 alive at 13h with recent .log mtime, got %+v", got13hWithLog)
		}

		// 1d. Past 72h hardCap -> MUST expire even if .log keeps updating!
		logT72 := baseTime.Add(72*time.Hour + 5*time.Minute)
		_ = os.Chtimes(logPath, logT72, logT72)
		if got72h := ScanLiveBackgroundTasks(tPath, "cloud-ops", lsStart, baseMs+72*3600*1000+1); len(got72h) != 0 {
			t.Fatalf("expected task-3222 cleared past 72h hardCap, got %+v", got72h)
		}
	})

	// Group 2: Non-Windows / no-LS fallback (lsStartMs == 0: 2h idle / 24h hardCap)
	t.Run("NoLSFallbackSliding2hIdleAnd24hHardCap", func(t *testing.T) {
		_, tPath, logPath := makeStructuredTranscriptPaths(t, convID, "task-nols")
		tid := convID + "/task-nols"
		lines := []string{
			`{"type":"GENERIC","status":"RUNNING","created_at":"` + baseISO + `","content":"Tool is running as a background task with task id: ` + tid + `"}`,
		}
		_ = os.WriteFile(tPath, []byte(strings.Join(lines, "\n")+"\n"), 0o600)

		// Without log writes -> expires at T0 + 2h01m
		if got := ScanLiveBackgroundTasks(tPath, "w", 0, baseMs+(2*3600+60)*1000); len(got) != 0 {
			t.Fatalf("expected no-LS command expired at 2h01m without log writes, got %+v", got)
		}

		// With log updated at T0 + 5h30m -> alive at T0 + 6h!
		_ = os.WriteFile(logPath, []byte("progress\n"), 0o600)
		logT := baseTime.Add(5*time.Hour + 30*time.Minute)
		_ = os.Chtimes(logPath, logT, logT)
		if got := ScanLiveBackgroundTasks(tPath, "w", 0, baseMs+6*3600*1000); len(got) != 1 {
			t.Fatalf("expected no-LS command alive at 6h with recent .log write, got %+v", got)
		}

		// Stop writing for > 2h15m (T0 + 5h30m quantized to 5h45m + 2h = 7h45m) -> expires at T0 + 7h46m
		if got := ScanLiveBackgroundTasks(tPath, "w", 0, baseMs+(7*3600+46*60)*1000); len(got) != 0 {
			t.Fatalf("expected no-LS command expired after stopping writes >2h15m, got %+v", got)
		}

		// Past 24h hardCap -> MUST expire even with fresh log!
		logT24 := baseTime.Add(24*time.Hour + 1*time.Minute)
		_ = os.Chtimes(logPath, logT24, logT24)
		if got := ScanLiveBackgroundTasks(tPath, "w", 0, baseMs+24*3600*1000+1); len(got) != 0 {
			t.Fatalf("expected no-LS command cleared past 24h hardCap, got %+v", got)
		}
	})

	// Group 3: 15m quantization debounce + 60s stat throttle + deadline bypass
	t.Run("Quantization15mDebounceAndStatThrottleBypass", func(t *testing.T) {
		_, tPath, logPath := makeStructuredTranscriptPaths(t, convID, "task-quant")
		tid := convID + "/task-quant"
		lines := []string{
			`{"type":"GENERIC","status":"RUNNING","created_at":"` + baseISO + `","content":"Tool is running as a background task with task id: ` + tid + `"}`,
		}
		_ = os.WriteFile(tPath, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
		_ = os.WriteFile(logPath, []byte("start\n"), 0o600)

		lsStart := baseMs - 60_000
		// Advance log mtime every 2s across 10 minutes inside the same 15m bucket [16:31..16:41] -> identical DeadlineAtMs!
		var firstDeadline int64
		for sec := 60; sec <= 660; sec += 2 {
			mt := baseTime.Add(time.Duration(sec) * time.Second)
			d := computeCommandDeadlineMs(baseMs, mt.UnixMilli(), lsStart, mt.UnixMilli())
			if firstDeadline == 0 {
				firstDeadline = d
			} else if d != firstDeadline {
				t.Fatalf("15m quantization jitter at +%ds: got %d, want %d", sec, d, firstDeadline)
			}
		}

		// Cached stat throttle & deadline-crossing bypass:
		drv := New(Config{DataDir: t.TempDir(), ConfigDir: t.TempDir()})
		rtIface, _ := drv.OpenRuntime(context.Background(), driver.AccountEnv{AccountID: "antigravity/default"})
		rt := rtIface.(*Runtime)

		// Initial stat at T0 + 11h59m30s (log still at T0 -> deadline = T0 + 12h)
		_ = os.Chtimes(logPath, baseTime, baseTime)
		now1 := baseMs + (11*3600+59*60+30)*1000
		got1 := rt.scanLiveTasksCached(tPath, "w", lsStart, now1)
		if len(got1) != 1 || got1[0].DeadlineAtMs != baseMs+12*3600*1000 {
			t.Fatalf("unexpected initial cached deadline: %+v", got1)
		}

		// 35s later (still < 60s throttle!) we cross T0 + 12h + 5s, while .log was written at T0 + 11h59m50s:
		// MUST bypass 60s throttle immediately and renew instead of falsely expiring!
		freshLogT := baseTime.Add(11*time.Hour + 59*time.Minute + 50*time.Second)
		_ = os.Chtimes(logPath, freshLogT, freshLogT)
		now2 := baseMs + (12*3600+5)*1000
		got2 := rt.scanLiveTasksCached(tPath, "w", lsStart, now2)
		if len(got2) != 1 || got2[0].DeadlineAtMs <= baseMs+12*3600*1000 {
			t.Fatalf("expected deadline-crossing bypass to renew task, got %+v", got2)
		}
	})
}

func TestV316Rule3AndRule4StructuredParsingAntiFalseKill(t *testing.T) {
	baseTime := time.Date(2026, 12, 13, 16, 30, 0, 0, time.UTC)
	baseISO := baseTime.Format(time.RFC3339)
	baseMs := baseTime.UnixMilli()
	lsStart := baseMs - 60_000
	tidA := "conv1/task-A"
	tidB := "conv1/task-B"

	// Group 4: Rule 3 heartbeat protection, multi-[Message] isolation, and American single-l "was canceled with result:"
	t.Run("Rule3HeartbeatNoFalseKillMultiBlockAndCanceled", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "transcript.jsonl")
		lines := []string{
			`{"type":"GENERIC","status":"RUNNING","created_at":"` + baseISO + `","content":"Tool is running as a background task with task id: ` + tidA + `"}`,
			`{"type":"GENERIC","status":"RUNNING","created_at":"` + baseISO + `","content":"Tool is running as a background task with task id: ` + tidB + `"}`,
			// Heartbeat containing scary command words ("failed completed exited") MUST NOT kill task-B, and MUST advance heartbeat!
			`{"type":"SYSTEM_MESSAGE","created_at":"` + baseTime.Add(2*time.Hour).Format(time.RFC3339) + `","content":"[Message] timestamp=... sender=` + tidB + ` priority=MESSAGE_PRIORITY_HIGH content=Background command is still running after 3600s: bash -c 'echo failed completed exited'"}`,
			// Same step with two [Message] blocks: task-A finishes, task-B still running -> delete ONLY task-A!
			`{"type":"USER_INPUT","created_at":"` + baseTime.Add(3*time.Hour).Format(time.RFC3339) + `","content":"<SYSTEM_MESSAGE>\n[Message] sender=` + tidA + ` content=Background command finished with result: ok\n[Message] sender=` + tidB + ` content=Background command is still running after 7200s: python train.py\n</SYSTEM_MESSAGE>"}`,
		}
		_ = os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o600)

		got := ScanLiveBackgroundTasks(p, "worker", lsStart, baseMs+13*3600*1000)
		if len(got) != 1 || got[0].TaskID != tidB {
			t.Fatalf("expected ONLY %s alive (extended by 3h heartbeat past 12h), got %+v", tidB, got)
		}

		// American single-l "was canceled with result:" accurately deletes task-B!
		f, _ := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o600)
		_, _ = f.WriteString(`{"type":"SYSTEM_MESSAGE","created_at":"` + baseTime.Add(4*time.Hour).Format(time.RFC3339) + `","content":"[Message] sender=` + tidB + ` content=Task id \"` + tidB + `\" was canceled with result: user canceled"}` + "\n")
		_ = f.Close()
		if after := ScanLiveBackgroundTasks(p, "worker", lsStart, baseMs+5*3600*1000); len(after) != 0 {
			t.Fatalf("expected 0 tasks after single-l 'was canceled with result:', got %+v", after)
		}
	})

	// Group 5: Rule 4 structured status blocks & read_board anti-false-kill
	t.Run("Rule4StatusBlocksAndReadBoardAntiFalseKill", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "transcript.jsonl")
		lines := []string{
			`{"type":"GENERIC","status":"RUNNING","created_at":"` + baseISO + `","content":"Tool is running as a background task with task id: ` + tidA + `"}`,
			`{"type":"GENERIC","status":"RUNNING","created_at":"` + baseISO + `","content":"Tool is running as a background task with task id: ` + tidB + `"}`,
			// manage_task(status) showing RUNNING + log text containing "stopped killed cancelled" -> MUST NOT kill, records heartbeat!
			`{"type":"GENERIC","status":"DONE","created_at":"` + baseTime.Add(2*time.Hour).Format(time.RFC3339) + `","content":"Task: ` + tidA + `\nStatus: RUNNING\nRecent output: old worker stopped killed cancelled"}`,
			// read_board output mentioning tidA + "killed" -> MUST NOT kill!
			`{"type":"GENERIC","status":"DONE","created_at":"` + baseTime.Add(2*time.Hour+time.Minute).Format(time.RFC3339) + `","content":"Board #42: helper was killed while ` + tidA + ` continues training"}`,
			// GENERIC(DONE) tool output (e.g. Select-String / read_file) containing sender=<tidA> + Command exited with code 0. -> MUST NOT trigger Rule 3! (#566 P1-1)
			`{"type":"GENERIC","status":"DONE","created_at":"` + baseTime.Add(2*time.Hour+90*time.Second).Format(time.RFC3339) + `","content":"Command exited with code 0.\nsender=` + tidA + ` content=failed"}`,
			// Non-adjacent Task: <tidA> followed by unrelated line then Status: DONE -> MUST NOT pair (#566 P2)
			`{"type":"GENERIC","status":"DONE","created_at":"` + baseTime.Add(2*time.Hour+100*time.Second).Format(time.RFC3339) + `","content":"Task: ` + tidA + `\nNote: unrelated output line\nStatus: DONE"}`,
			// manage_task(status) showing DONE for tidB -> accurately deletes tidB!
			`{"type":"GENERIC","status":"DONE","created_at":"` + baseTime.Add(2*time.Hour+2*time.Minute).Format(time.RFC3339) + `","content":"Task: ` + tidB + `\nStatus: DONE\nExit code: 0"}`,
		}
		_ = os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o600)

		got := ScanLiveBackgroundTasks(p, "worker", lsStart, baseMs+13*3600*1000)
		if len(got) != 1 || got[0].TaskID != tidA {
			t.Fatalf("expected ONLY %s alive (extended by Status: RUNNING heartbeat), got %+v", tidA, got)
		}

		// Explicit cancellation line accurately deletes tidA!
		f, _ := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o600)
		_, _ = f.WriteString(`{"type":"GENERIC","status":"DONE","created_at":"` + baseTime.Add(3*time.Hour).Format(time.RFC3339) + `","content":"Task \"` + tidA + `\" cancelled."}` + "\n")
		_ = f.Close()
		if after := ScanLiveBackgroundTasks(p, "worker", lsStart, baseMs+4*3600*1000); len(after) != 0 {
			t.Fatalf("expected 0 tasks after explicit Task cancelled line, got %+v", after)
		}
	})
}

func TestV316LSFastRestartTransientZeroAnd72hColdWindow(t *testing.T) {
	// Group 6: LS fast restart cache invalidation, transient 0 preservation, 72h window + board.jsonl, and IsDaemon reset
	baseTime := time.Date(2026, 12, 13, 16, 30, 0, 0, time.UTC)
	baseMs := baseTime.UnixMilli()

	// 6a. Transient 0 return from lsStartTimeFn MUST preserve existing valid lsStartTimeMs when addr is unchanged
	drv := New(Config{DataDir: t.TempDir(), ConfigDir: t.TempDir(), LSAddress: "127.0.0.1:54321"})
	rtIface, _ := drv.OpenRuntime(context.Background(), driver.AccountEnv{AccountID: "antigravity/default"})
	rt := rtIface.(*Runtime)
	lsRet := baseMs - 60_000
	rt.lsStartTimeFn = func(addr string) int64 { return lsRet }

	if got := rt.getLSStartTimeMs(true); got != baseMs-60_000 {
		t.Fatalf("expected initial lsStartMs=%d, got %d", baseMs-60_000, got)
	}
	lsRet = 0
	if got := rt.getLSStartTimeMs(true); got != baseMs-60_000 {
		t.Fatalf("transient 0 must preserve existing lsStartMs=%d, got %d", baseMs-60_000, got)
	}
	// Real LS restart (new non-zero epoch) updates lsStartTimeMs and invalidates taskCache!
	lsRet = baseMs + 10_000
	if got := rt.getLSStartTimeMs(true); got != baseMs+10_000 {
		t.Fatalf("expected updated lsStartMs=%d after LS restart, got %d", baseMs+10_000, got)
	}

	_, tPath, _ := makeStructuredTranscriptPaths(t, "conv-restart", "task-old")
	_ = os.WriteFile(tPath, []byte(`{"type":"GENERIC","status":"RUNNING","created_at":"`+baseTime.Format(time.RFC3339)+`","content":"Tool is running as a background task with task id: conv-restart/task-old"}`+"\n"), 0o600)
	if before := rt.scanLiveTasksCached(tPath, "w", baseMs-60_000, baseMs+1000); len(before) != 1 {
		t.Fatalf("expected 1 task before LS restart, got %+v", before)
	}
	if after := rt.scanLiveTasksCached(tPath, "w", baseMs+10_000, baseMs+20_000); len(after) != 0 {
		t.Fatalf("expected 0 tasks after LS restart invalidated taskCache, got %+v", after)
	}

	// 6b. isConvWithinWindow(72h) covers 36h-quiet session AND board.jsonl-active Swarm
	brainDir := t.TempDir()
	now := baseTime
	cQuiet := Conversation{ID: "conv-36h"}
	tQuiet := TranscriptPath(brainDir, cQuiet.ID)
	_ = os.MkdirAll(filepath.Dir(tQuiet), 0o700)
	_ = os.WriteFile(tQuiet, []byte("{}\n"), 0o600)
	t36 := now.Add(-36 * time.Hour)
	_ = os.Chtimes(tQuiet, t36, t36)
	if !isConvWithinWindow(cQuiet, brainDir, now, 72*time.Hour) {
		t.Fatalf("expected 36h-quiet conv covered by 72h window")
	}

	cSwarm := Conversation{ID: "conv-swarm-board"}
	boardPath := filepath.Join(swarmDirForConv(brainDir, cSwarm.ID), "board.jsonl")
	_ = os.MkdirAll(filepath.Dir(boardPath), 0o700)
	_ = os.WriteFile(boardPath, []byte("{}\n"), 0o600)
	t10 := now.Add(-10 * time.Hour)
	_ = os.Chtimes(boardPath, t10, t10)
	if !isConvWithinWindow(cSwarm, brainDir, now, 72*time.Hour) {
		t.Fatalf("expected board.jsonl-active swarm covered by 72h window")
	}

	// 6c. Empty PLANNER_RESPONSE resets pendingCalls so prior IsDaemon=true never leaks to next command!
	pLeak := filepath.Join(t.TempDir(), "transcript.jsonl")
	leakLines := []string{
		`{"type":"PLANNER_RESPONSE","created_at":"` + baseTime.Format(time.RFC3339) + `","tool_calls":[{"name":"run_command","arguments":{"IsDaemon":true}}]}`,
		`{"type":"PLANNER_RESPONSE","created_at":"` + baseTime.Add(time.Minute).Format(time.RFC3339) + `","response":"plain text turn with no tool calls"}`,
		`{"type":"GENERIC","status":"RUNNING","created_at":"` + baseTime.Add(2*time.Minute).Format(time.RFC3339) + `","content":"Tool is running as a background task with task id: conv-leak/task-ok"}`,
	}
	_ = os.WriteFile(pLeak, []byte(strings.Join(leakLines, "\n")+"\n"), 0o600)
	if got := ScanLiveBackgroundTasks(pLeak, "w", baseMs-60_000, baseMs+3*60*1000); len(got) != 1 || got[0].TaskID != "conv-leak/task-ok" {
		t.Fatalf("expected stale IsDaemon=true NOT to leak past subsequent PLANNER_RESPONSE, got %+v", got)
	}
}
