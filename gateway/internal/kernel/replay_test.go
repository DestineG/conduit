package kernel

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/account"
	"github.com/conduit-dev/conduit/gateway/internal/driver/antigravity"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/clock"
	"github.com/conduit-dev/conduit/gateway/internal/platform/secrets"
	"github.com/conduit-dev/conduit/gateway/internal/projection"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/conduit-dev/conduit/gateway/internal/vfs"
	"github.com/conduit-dev/conduit/gateway/internal/workspace"
)

// TestRealTraceReplayConduitAndKetii verifies the two real field failure traces from #454/#459:
//  1. Conduit trace: swarm/members.json has coordinator.wake_mode="working" + worker has historical GENERIC(RUNNING),
//     while LS returns RUN_STATE_IDLE -> root MUST be IDLE within 2 polls and queued message MUST dequeue!
//  2. 课题 trace: cloud-ops worker has GENERIC(RUNNING) "Timer: 2h 30m" + swarm_wait, while LS returns RUN_STATE_IDLE ->
//     root MUST be IDLE (never stuck in "后台运行中")!
//  3. Recursive grandchild propagation + LS 2x failure UNKNOWN freeze & recovery!
func TestRealTraceReplayConduitAndKetii(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	tmpData := t.TempDir()
	conduitID := "f7c59567-7310-437a-82d7-c42df7297c8c"
	workerID := "8742e10f-a70b-430b-8404-99380449ddab"
	ketiiID := "d3711376-1111-4222-8333-444444444444"
	cloudOpsID := "33580430-1111-4222-8333-444444444444"

	// Seed anonymized Conduit fixture on disk: coordinator wake_mode="working" + worker GENERIC(RUNNING)
	_ = os.MkdirAll(filepath.Join(tmpData, "brain", conduitID, ".system_generated", "swarm"), 0o700)
	_ = os.MkdirAll(filepath.Join(tmpData, "brain", conduitID, ".system_generated", "logs"), 0o700)
	_ = os.MkdirAll(filepath.Join(tmpData, "brain", workerID, ".system_generated", "logs"), 0o700)
	_ = os.WriteFile(filepath.Join(tmpData, "brain", conduitID, ".system_generated", "swarm", "members.json"), []byte(`{
		"members": {
			"coordinator": {"conversation_id":"`+conduitID+`","role":"coordinator","wake_mode":"working","killed":false},
			"gateway-dev": {"conversation_id":"`+workerID+`","role":"worker","wake_mode":"mentions","killed":false}
		}
	}`), 0o600)
	_ = os.WriteFile(filepath.Join(tmpData, "brain", workerID, ".system_generated", "logs", "transcript.jsonl"), []byte(
		`{"step_index":100,"type":"GENERIC","status":"RUNNING","content":"flutter build apk"}`+"\n",
	), 0o600)

	// Seed anonymized 课题 fixture on disk: cloud-ops Timer: 2h 30m GENERIC(RUNNING) + swarm_wait
	_ = os.MkdirAll(filepath.Join(tmpData, "brain", ketiiID, ".system_generated", "swarm"), 0o700)
	_ = os.MkdirAll(filepath.Join(tmpData, "brain", ketiiID, ".system_generated", "logs"), 0o700)
	_ = os.MkdirAll(filepath.Join(tmpData, "brain", cloudOpsID, ".system_generated", "logs"), 0o700)
	_ = os.WriteFile(filepath.Join(tmpData, "brain", ketiiID, ".system_generated", "swarm", "members.json"), []byte(`{
		"members": {
			"coordinator": {"conversation_id":"`+ketiiID+`","role":"coordinator","wake_mode":"working","killed":false},
			"cloud-ops": {"conversation_id":"`+cloudOpsID+`","role":"worker","wake_mode":"mentions","killed":false}
		}
	}`), 0o600)
	_ = os.WriteFile(filepath.Join(tmpData, "brain", cloudOpsID, ".system_generated", "logs", "transcript.jsonl"), []byte(
		`{"step_index":1047,"type":"GENERIC","status":"RUNNING","content":"Task Description: Timer: 2h 30m"}`+"\n"+
			`{"step_index":1048,"type":"PLANNER_RESPONSE","tool_calls":[{"name":"swarm_wait"}]}`+"\n"+
			`{"step_index":1049,"type":"GENERIC","status":"DONE","content":"Waiting for a message"}`+"\n",
	), 0o600)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		if _, hasParent := body["parentConversationId"]; hasParent {
			_, _ = w.Write([]byte(`{"conversations":[]}`))
			return
		}
		_, _ = w.Write([]byte(`{"conversations":[
			{"id":"` + conduitID + `","state":{"runState":"RUN_STATE_IDLE"},"annotations":{"title":"Conduit"}},
			{"id":"` + workerID + `","metadata":{"parentConversationId":"swarm"},"state":{"runState":"RUN_STATE_IDLE"},"annotations":{"title":"gateway-dev"}},
			{"id":"` + ketiiID + `","state":{"runState":"RUN_STATE_IDLE"},"annotations":{"title":"课题"}},
			{"id":"` + cloudOpsID + `","metadata":{"parentConversationId":"swarm"},"state":{"runState":"RUN_STATE_IDLE"},"annotations":{"title":"cloud-ops"}}
		]}`))
	}))
	defer srv.Close()

	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	clk := clock.NewFake(time.Unix(1700000000, 0))
	var k *Kernel
	// pollOnce emits idle observations after discovery, lineage and task scans.
	// Finish ingesting those facts before handing control to the fake clock.
	// Ignore subsequent wall-clock polls throughout the manual replay.
	var sinkMu sync.Mutex
	ready := make(chan struct{})
	awaitingIdle := map[string]bool{
		"agy:" + conduitID: true, "agy:" + workerID: true,
		"agy:" + ketiiID: true, "agy:" + cloudOpsID: true,
	}
	pool := account.NewRuntimePool(3, time.Minute, func(f model.Fact) {
		sinkMu.Lock()
		defer sinkMu.Unlock()
		if len(awaitingIdle) == 0 {
			return
		}
		k.IngestFact(f)
		if a, ok := f.(model.FactActivityObserved); ok && a.State == model.ActivityIdle {
			delete(awaitingIdle, a.SID)
			if len(awaitingIdle) == 0 {
				close(ready)
			}
		}
	})
	agyDrv := antigravity.New(antigravity.Config{
		AgentAPIBinary: fakeAgentAPI(t),
		DataDir:        tmpData,
		ConfigDir:      t.TempDir(),
		LSAddress:      strings.TrimPrefix(srv.URL, "http://"),
		CSRFToken:      "tok",
	})
	pool.RegisterDriver(agyDrv)
	box, _ := secrets.NewEphemeralBox()
	accSvc := account.NewService(st, pool, account.NewQuotaLedger(st), box, t.TempDir())
	proj, _ := projection.NewEngine(st, 10*time.Millisecond, nil)
	vfsSvc := vfs.NewService(st, t.TempDir())
	k = New(st, clk, workspace.NewResolver(), accSvc, proj, vfsSvc, nil)
	if err := k.Bootstrap(ctx); err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}
	defer k.Close()

	select {
	case <-ready:
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for initial idle observations for all four conversations")
	}
	coAct, ok := k.getActor("agy:" + cloudOpsID)
	if !ok {
		t.Fatal("cloud-ops actor not discovered")
	}
	coAct.mu.Lock()
	parent := coAct.state.Lineage.ParentSessionID
	coAct.mu.Unlock()
	if parent != ketiiID {
		t.Fatalf("unexpected cloud-ops parent %q, want %q", parent, ketiiID)
	}

	conduitAct, ok := k.getActor("agy:" + conduitID)
	if !ok {
		t.Fatalf("Conduit actor not discovered")
	}
	ketiiAct, ok := k.getActor("agy:" + ketiiID)
	if !ok {
		t.Fatalf("课题 actor not discovered")
	}

	// 1. Both Conduit (coordinator wake_mode="working") and 课题 (Timer GENERIC(RUNNING)) MUST be IDLE!
	conduitAct.mu.Lock()
	cPhase, cChildren := conduitAct.state.Phase, len(conduitAct.state.ChildrenBusy)
	conduitAct.mu.Unlock()
	if cPhase != model.SessionPhaseIdle || cChildren != 0 {
		t.Fatalf("Conduit MUST be IDLE with 0 ChildrenBusy (coordinator skipped!), got phase=%v children=%d", cPhase, cChildren)
	}

	ketiiAct.mu.Lock()
	kPhase, kChildren := ketiiAct.state.Phase, len(ketiiAct.state.ChildrenBusy)
	ketiiAct.mu.Unlock()
	if kPhase != model.SessionPhaseIdle || kChildren != 0 {
		t.Fatalf("课题 MUST be IDLE with 0 ChildrenBusy (Timer GENERIC ignored!), got phase=%v children=%d", kPhase, kChildren)
	}

	// 2. When cloud-ops genuinely becomes RUN_STATE_RUNNING in LS -> 课题 becomes RUNNING ("子代理运行中 (1)")
	//    and blocks dequeue; when cloud-ops returns IDLE (2 polls) -> 课题 returns IDLE and ShouldScheduleDequeue==true!
	k.IngestFact(model.FactActivityObserved{
		FactMeta: model.FactMeta{SID: "agy:" + cloudOpsID, TsMs: clk.NowMs()},
		AgentID:  antigravity.AgentID, AccountID: "antigravity/default",
		SourceQuality: model.ActivityQualitySnapshot, State: model.ActivityBusy, Reason: "桌面端运行中",
	})
	ketiiAct.mu.Lock()
	kRowBusy := BuildSessionRow(ketiiAct.state)
	ketiiAct.mu.Unlock()
	if kRowBusy.Phase != model.SessionPhaseRunning || kRowBusy.ActiveChildren != 1 || kRowBusy.PhaseLabel != "子代理运行中 (1)" {
		t.Fatalf("expected 课题 RUNNING with 子代理运行中 (1), got %+v", kRowBusy)
	}

	// Queue an item on 课题 while cloud-ops is running -> must NOT dequeue yet
	ketiiAct.mu.Lock()
	ketiiAct.state.Queue.Items = []model.QueueItem{{ItemID: "q_k1", State: model.QueueItemStateQueued, Text: "after cloud-ops"}}
	canDeqWhileBusy := ShouldScheduleDequeue(ketiiAct.state)
	ketiiAct.mu.Unlock()
	if canDeqWhileBusy {
		t.Fatalf("课题 MUST NOT dequeue while cloud-ops subagent is busy")
	}

	// Now cloud-ops returns IDLE x2 -> 课题 returns IDLE and becomes eligible to dequeue!
	clk.Advance(2 * time.Second)
	k.IngestFact(model.FactActivityObserved{
		FactMeta: model.FactMeta{SID: "agy:" + cloudOpsID, TsMs: clk.NowMs()},
		AgentID:  antigravity.AgentID, AccountID: "antigravity/default",
		SourceQuality: model.ActivityQualitySnapshot, State: model.ActivityIdle,
	})
	clk.Advance(2 * time.Second)
	k.IngestFact(model.FactActivityObserved{
		FactMeta: model.FactMeta{SID: "agy:" + cloudOpsID, TsMs: clk.NowMs()},
		AgentID:  antigravity.AgentID, AccountID: "antigravity/default",
		SourceQuality: model.ActivityQualitySnapshot, State: model.ActivityIdle,
	})
	ketiiAct.mu.Lock()
	kPhaseAfter := ketiiAct.state.Phase
	canDeqAfter := ShouldScheduleDequeue(ketiiAct.state)
	ketiiAct.mu.Unlock()
	if kPhaseAfter != model.SessionPhaseIdle || !canDeqAfter {
		t.Fatalf("expected 课题 IDLE + ShouldScheduleDequeue==true after cloud-ops finishes, got phase=%v deq=%v", kPhaseAfter, canDeqAfter)
	}

	// 3. #466 P0: Subagent busy -> LS down (ActivityUnknown) -> LS recovers (ActivityHealthy) ->
	//    child observed Idle x2 -> parent must NOT drop ChildrenBusy or dequeue early!
	clk.Advance(2 * time.Second)
	k.IngestFact(model.FactActivityObserved{
		FactMeta: model.FactMeta{SID: "agy:" + cloudOpsID, TsMs: clk.NowMs()},
		AgentID:  antigravity.AgentID, AccountID: "antigravity/default",
		SourceQuality: model.ActivityQualitySnapshot, State: model.ActivityBusy, Reason: "桌面端运行中",
	})
	// LS down (account-level ActivityUnknown)
	clk.Advance(2 * time.Second)
	k.IngestFact(model.FactActivityObserved{
		FactMeta: model.FactMeta{SID: "", TsMs: clk.NowMs()},
		AgentID:  antigravity.AgentID, AccountID: "antigravity/default",
		SourceQuality: model.ActivityQualitySnapshot, State: model.ActivityUnknown, Reason: "LS 不可达",
	})
	ketiiAct.mu.Lock()
	if len(ketiiAct.state.ChildrenBusy) != 1 || ShouldScheduleDequeue(ketiiAct.state) {
		ketiiAct.mu.Unlock()
		t.Fatalf("P0 VIOLATION: LS down must keep child in parent ChildrenBusy and block dequeue!")
	}
	ketiiAct.mu.Unlock()

	// LS recovers (account-level ActivityHealthy): clears DriverUnhealthy, and even after parent itself is
	// observed Idle, child is still FGUnknown -> parent STILL keeps ChildrenBusy and MUST NOT dequeue!
	clk.Advance(2 * time.Second)
	k.IngestFact(model.FactActivityObserved{
		FactMeta: model.FactMeta{SID: "", TsMs: clk.NowMs()},
		AgentID:  antigravity.AgentID, AccountID: "antigravity/default",
		SourceQuality: model.ActivityQualitySnapshot, State: model.ActivityHealthy,
	})
	k.IngestFact(model.FactActivityObserved{
		FactMeta: model.FactMeta{SID: "agy:" + ketiiID, TsMs: clk.NowMs()},
		AgentID:  antigravity.AgentID, AccountID: "antigravity/default",
		SourceQuality: model.ActivityQualitySnapshot, State: model.ActivityIdle,
	})
	ketiiAct.mu.Lock()
	if ketiiAct.state.DriverUnhealthy || len(ketiiAct.state.ChildrenBusy) != 1 || ShouldScheduleDequeue(ketiiAct.state) {
		ketiiAct.mu.Unlock()
		t.Fatalf("P0 VIOLATION: ActivityHealthy + parent Idle must NOT prematurely unblock parent while child is still FGUnknown!")
	}
	ketiiAct.mu.Unlock()

	// Child observed Idle x2 -> exits FGUnknown -> FGNone -> parent unblocks and can dequeue!
	clk.Advance(2 * time.Second)
	k.IngestFact(model.FactActivityObserved{
		FactMeta: model.FactMeta{SID: "agy:" + cloudOpsID, TsMs: clk.NowMs()},
		AgentID:  antigravity.AgentID, AccountID: "antigravity/default",
		SourceQuality: model.ActivityQualitySnapshot, State: model.ActivityIdle,
	})
	clk.Advance(2 * time.Second)
	k.IngestFact(model.FactActivityObserved{
		FactMeta: model.FactMeta{SID: "agy:" + cloudOpsID, TsMs: clk.NowMs()},
		AgentID:  antigravity.AgentID, AccountID: "antigravity/default",
		SourceQuality: model.ActivityQualitySnapshot, State: model.ActivityIdle,
	})
	ketiiAct.mu.Lock()
	if ketiiAct.state.Phase != model.SessionPhaseIdle || len(ketiiAct.state.ChildrenBusy) != 0 || !ShouldScheduleDequeue(ketiiAct.state) {
		ketiiAct.mu.Unlock()
		t.Fatalf("expected parent IDLE + empty ChildrenBusy + ShouldScheduleDequeue==true after child Idle x2")
	}
	ketiiAct.mu.Unlock()

	// 4. #465 P2-G1: CancelTurn failure immediately rolls back FGCancelling -> Saved!
	k.IngestFact(model.FactSessionDiscovered{
		FactMeta:  model.FactMeta{SID: "ghost:s1", TsMs: clk.NowMs()},
		AgentID:   "nonexistent",
		AccountID: "nonexistent/default",
		NativeID:  "s1",
		Title:     "Ghost",
		Capabilities: &model.Capabilities{
			Interrupt: model.InterruptCapabilityGracefulRPC,
		},
	})
	ghostAct, ok := k.getActor("ghost:s1")
	if !ok {
		t.Fatalf("ghost actor missing")
	}
	ghostAct.mu.Lock()
	ghostAct.state.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceOurs, TurnID: "t_ghost", Dispatched: true}
	var ghostRes ReduceResult
	updatePhase(ghostAct.state, clk.NowMs(), &ghostRes)
	ghostAct.mu.Unlock()

	if _, _, err := k.CancelTurn(ctx, "ghost:s1", ""); err == nil {
		t.Fatalf("expected CancelTurn error for nonexistent driver")
	}
	ghostAct.mu.Lock()
	rolledBack := ghostAct.state.Foreground.Kind == FGActive && ghostAct.state.Foreground.TurnID == "t_ghost" && ghostAct.state.Phase == model.SessionPhaseRunning
	ghostAct.mu.Unlock()
	if !rolledBack {
		t.Fatalf("P2-G1 VIOLATION: CancelTurn error did not roll back FGCancelling to Saved FGActive(t_ghost)")
	}

	// 5. #476/#478 v3.1.1: cloud-ops Timer task-1061 (1h 15m) rolls up to 课题:
	//    - Display layer: RUNNING + "定时任务待触发" + "cloud-ops · HH:MM 触发", Attention section
	//    - Control plane: ActionSendNow ON, ActionInterrupt OFF, ShouldScheduleDequeue==true, DequeuePredicate==true!
	//    - Expiration past DeadlineAtMs returns to IDLE with 0 TurnCompleted / 0 Notification!
	triggerAt := clk.NowMs() + 4500*1000
	deadlineAt := triggerAt + 30_000
	k.IngestFact(model.FactTasksObserved{
		FactMeta:  model.FactMeta{SID: "agy:" + cloudOpsID, TsMs: clk.NowMs()},
		AgentID:   antigravity.AgentID,
		AccountID: "antigravity/default",
		Tasks: []model.LiveTask{{
			TaskID:       cloudOpsID + "/task-1061",
			Kind:         model.TaskKindTimer,
			Label:        "Timer: 1h 15m",
			OwnerTitle:   "cloud-ops",
			CreatedAtMs:  clk.NowMs(),
			TriggerAtMs:  triggerAt,
			DeadlineAtMs: deadlineAt,
		}},
	})
	ketiiAct.mu.Lock()
	ketiiAct.state.SettleUntilMs = 0
	ketiiAct.state.Queue.Items = []model.QueueItem{{ItemID: "q_timer_ok", State: model.QueueItemStateQueued, Text: "进度到哪儿了"}}
	ketiiAct.state.Queue.Paused = false
	taskRow := BuildSessionRow(ketiiAct.state)
	canDeqWithTask := ShouldScheduleDequeue(ketiiAct.state)
	deqPredWithTask := DequeuePredicate(ketiiAct.state, clk.NowMs())
	ketiiAct.mu.Unlock()

	wantReason := "cloud-ops · " + time.UnixMilli(triggerAt).Local().Format("15:04") + " 触发"
	if taskRow.Phase != model.SessionPhaseRunning || taskRow.PhaseLabel != "定时任务待触发" || taskRow.PhaseReason != wantReason {
		t.Fatalf("v3.1.1 display mismatch: got phase=%v label=%q reason=%q (want %q)", taskRow.Phase, taskRow.PhaseLabel, taskRow.PhaseReason, wantReason)
	}
	// With a queued item present, ActionSendNow (AUTO) is 0 (will enqueue behind head) while ActionDispatchNow is ON!
	if taskRow.ActionMask&uint32(model.ActionDispatchNow) == 0 || taskRow.ActionMask&uint32(model.ActionInterrupt) != 0 {
		t.Fatalf("v3.1.3 CONTROL-PLANE VIOLATION: timer task MUST keep ActionDispatchNow ON and ActionInterrupt OFF, got mask=%d", taskRow.ActionMask)
	}
	if !canDeqWithTask || !deqPredWithTask {
		t.Fatalf("v3.1.1 CONTROL-PLANE VIOLATION: timer task MUST NOT block dequeue! canDeq=%v deqPred=%v", canDeqWithTask, deqPredWithTask)
	}

	// Verify DirectorySectionAttention sub-tier sorting: 等你处理 (0) < 前台运行 (1) < 定时任务待触发 (2)
	rowWait := model.SessionRow{SessionID: "s_wait", Phase: model.SessionPhaseWaitingApproval, PendingApprovalCount: 1, UpdatedAtMs: 1000}
	rowActive := model.SessionRow{SessionID: "s_active", Phase: model.SessionPhaseRunning, ActiveRuns: 1, ActionMask: uint32(model.ActionInterrupt), UpdatedAtMs: 1000}
	rowTimer := taskRow
	rowTimer.UpdatedAtMs = 9999999999 // even with newer timestamp, timer tier (2) MUST rank below waiting (0) and active (1)!
	projection.ComputeSection(&rowWait, true)
	projection.ComputeSection(&rowActive, true)
	projection.ComputeSection(&rowTimer, true)
	if !(rowWait.SortKey < rowActive.SortKey && rowActive.SortKey < rowTimer.SortKey) {
		t.Fatalf("attTier sort violation: wait=%q active=%q timer=%q", rowWait.SortKey, rowActive.SortKey, rowTimer.SortKey)
	}

	// #484 P1-GW-1: SubmitInput(AUTO) on 课题 while ONLY cloud-ops Timer is active MUST dispatch directly
	// (SubmitDispositionDispatching), NOT enqueue!
	ketiiAct.mu.Lock()
	ketiiAct.state.Queue.Items = nil
	ketiiAct.state.Queue.Paused = false
	ketiiAct.mu.Unlock()
	subRes, subErr := k.SubmitInput(ctx, SubmitInputParams{
		SessionID: "agy:" + ketiiID,
		Text:      "进度到哪儿了",
		Mode:      model.SubmitInputModeAuto,
	})
	if subErr != nil || subRes.Disposition != model.SubmitDispositionDispatching {
		t.Fatalf("P1-GW-1 VIOLATION: expected SubmitDispositionDispatching when only timer task active, got res=%+v err=%v", subRes, subErr)
	}
	// Reset foreground to FGNone for subsequent expiration & deletion checks
	ketiiAct.mu.Lock()
	ketiiAct.state.Foreground = ForegroundSlot{Kind: FGNone}
	var resetRes ReduceResult
	updatePhase(ketiiAct.state, clk.NowMs(), &resetRes)
	ketiiAct.mu.Unlock()

	// Expire past DeadlineAtMs -> returns to IDLE with 0 TurnCompleted events and 0 Notification!
	cloudAct, _ := k.getActor("agy:" + cloudOpsID)
	cloudAct.mu.Lock()
	expRes := CheckExpiredTasks(cloudAct.state, deadlineAt+1)
	cloudAct.mu.Unlock()
	if !expRes.DirectoryDirty || len(expRes.Events) != 0 || expRes.Notification != nil {
		t.Fatalf("task expiration must be dirty with 0 events and 0 notifications, got %+v", expRes)
	}
	k.propagateChildTasks("agy:" + cloudOpsID)
	ketiiAct.mu.Lock()
	phaseAfterExp := ketiiAct.state.Phase
	ketiiAct.mu.Unlock()
	if phaseAfterExp != model.SessionPhaseIdle {
		t.Fatalf("expected 课题 IDLE after child timer expired, got %v", phaseAfterExp)
	}

	// #484 P1-GW-2: handleSessionDeleted on child holding unbounded non-daemon Cron clears parent ChildrenTasks!
	k.IngestFact(model.FactTasksObserved{
		FactMeta:  model.FactMeta{SID: "agy:" + cloudOpsID, TsMs: clk.NowMs()},
		AgentID:   antigravity.AgentID,
		AccountID: "antigravity/default",
		Tasks: []model.LiveTask{{
			TaskID:      cloudOpsID + "/cron-1",
			Kind:        model.TaskKindCron,
			Label:       "Cron: */5 * * * *",
			OwnerTitle:  "cloud-ops",
			CreatedAtMs: clk.NowMs(),
		}},
	})
	k.handleSessionDeleted("agy:"+cloudOpsID, clk.NowMs())
	ketiiAct.mu.Lock()
	phaseAfterDel := ketiiAct.state.Phase
	childrenTasksAfterDel := len(ketiiAct.state.ChildrenTasks)
	ketiiAct.mu.Unlock()
	if phaseAfterDel != model.SessionPhaseIdle || childrenTasksAfterDel != 0 {
		t.Fatalf("P1-GW-2 VIOLATION: handleSessionDeleted did not clear parent ChildrenTasks! phase=%v tasks=%d", phaseAfterDel, childrenTasksAfterDel)
	}

	// 6. #476 #4: Old FactItemUpsert MUST NOT clobber newer Record.UpdatedAtMs!
	ketiiAct.mu.Lock()
	ketiiAct.state.Record.UpdatedAtMs = 5_000_000
	Reduce(ketiiAct.state, model.FactItemUpsert{
		FactMeta: model.FactMeta{SID: "agy:" + ketiiID, TsMs: 1_000_000},
		Item: model.Item{
			ItemID:      "art:old_blog",
			Kind:        model.ItemKindArtifact,
			Status:      model.ItemStatusCompleted,
			Text:        "Old Artifact",
			StartedAtMs: 1_000_000,
			UpdatedAtMs: 1_000_000,
		},
	}, 9_999_999)
	gotUpd := ketiiAct.state.Record.UpdatedAtMs
	ketiiAct.mu.Unlock()
	if gotUpd != 5_000_000 {
		t.Fatalf("old artifact clobbered UpdatedAtMs! expected 5000000, got %d", gotUpd)
	}
}
