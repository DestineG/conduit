package kernel

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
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
// 1. Conduit trace: swarm/members.json has coordinator.wake_mode="working" + worker has historical GENERIC(RUNNING),
//    while LS returns RUN_STATE_IDLE -> root MUST be IDLE within 2 polls and queued message MUST dequeue!
// 2. 课题 trace: cloud-ops worker has GENERIC(RUNNING) "Timer: 2h 30m" + swarm_wait, while LS returns RUN_STATE_IDLE ->
//    root MUST be IDLE (never stuck in "后台运行中")!
// 3. Recursive grandchild propagation + LS 2x failure UNKNOWN freeze & recovery!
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

	var lsDown atomic.Bool
	var cloudOpsBusy atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if lsDown.Load() {
			http.Error(w, "LS down", http.StatusServiceUnavailable)
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		if _, hasParent := body["parentConversationId"]; hasParent {
			_, _ = w.Write([]byte(`{"conversations":[]}`))
			return
		}
		coState := "RUN_STATE_IDLE"
		if cloudOpsBusy.Load() {
			coState = "RUN_STATE_RUNNING"
		}
		_, _ = w.Write([]byte(`{"conversations":[
			{"id":"` + conduitID + `","state":{"runState":"RUN_STATE_IDLE"},"annotations":{"title":"Conduit"}},
			{"id":"` + workerID + `","metadata":{"parentConversationId":"swarm"},"state":{"runState":"RUN_STATE_IDLE"},"annotations":{"title":"gateway-dev"}},
			{"id":"` + ketiiID + `","state":{"runState":"RUN_STATE_IDLE"},"annotations":{"title":"课题"}},
			{"id":"` + cloudOpsID + `","metadata":{"parentConversationId":"swarm"},"state":{"runState":"` + coState + `"},"annotations":{"title":"cloud-ops"}}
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
	pool := account.NewRuntimePool(3, time.Minute, func(f model.Fact) {
		if k != nil {
			k.IngestFact(f)
		}
	})
	agyDrv := antigravity.New(antigravity.Config{
		DataDir:   tmpData,
		ConfigDir: t.TempDir(),
		LSAddress: strings.TrimPrefix(srv.URL, "http://"),
		CSRFToken: "tok",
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

	// Wait for initial runtime warm-up + pollOnce to discover all 4 conversations AND bind T3 Swarm lineage
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if _, ok := k.getActor("agy:" + conduitID); ok {
			if _, ok2 := k.getActor("agy:" + ketiiID); ok2 {
				if coAct, ok3 := k.getActor("agy:" + cloudOpsID); ok3 {
					coAct.mu.Lock()
					linked := coAct.state.Lineage.ParentSessionID == ketiiID
					coAct.mu.Unlock()
					if linked {
						break
					}
				}
			}
		}
		time.Sleep(30 * time.Millisecond)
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
	cloudOpsBusy.Store(true)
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
	cloudOpsBusy.Store(false)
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
	cloudOpsBusy.Store(true)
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
	cloudOpsBusy.Store(false)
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
}
