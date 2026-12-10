package core_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/adapter"
	"github.com/conduit-dev/conduit/gateway/internal/core"
	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

type stubUsageQueueAdapter struct {
	id            string
	records       []adapter.UsageRecord
	mu            sync.Mutex
	sentTurns     []string
	sentSettings  [][]*conduitv2.SettingValue
	failSend      bool
	sink          adapter.EventSink
}

func (a *stubUsageQueueAdapter) Info() *conduitv2.AgentInfo {
	return &conduitv2.AgentInfo{
		AgentId:     a.id,
		DisplayName: a.id,
		Available:   true,
	}
}
func (a *stubUsageQueueAdapter) Init(ctx context.Context, sink adapter.EventSink) error {
	a.sink = sink
	return nil
}
func (a *stubUsageQueueAdapter) ListSessions(ctx context.Context) ([]*conduitv2.Session, error) {
	return nil, nil
}
func (a *stubUsageQueueAdapter) CreateSession(ctx context.Context, req *conduitv2.CreateSessionRequest) (*conduitv2.Session, error) {
	return nil, nil
}
func (a *stubUsageQueueAdapter) SendTurn(ctx context.Context, sessionID string, req *conduitv2.SendTurnRequest) (string, error) {
	a.mu.Lock()
	if a.failSend {
		a.mu.Unlock()
		return "", errors.New("simulated send failure")
	}
	a.sentTurns = append(a.sentTurns, req.Prompt)
	a.sentSettings = append(a.sentSettings, req.SettingOverrides)
	a.mu.Unlock()
	if a.sink != nil {
		_ = a.sink.UpdateSessionStatus(sessionID, conduitv2.SessionStatus_SESSION_STATUS_RUNNING, "stub turn")
	}
	return "turn-1", nil
}
func (a *stubUsageQueueAdapter) CancelTurn(ctx context.Context, sessionID, turnID, reason string) (bool, string, error) {
	return true, "", nil
}
func (a *stubUsageQueueAdapter) OnApprovalResolved(ctx context.Context, approval *conduitv2.Approval) error {
	return nil
}
func (a *stubUsageQueueAdapter) InvokeExtension(ctx context.Context, sessionID, namespace, method, payloadJSON string) (string, error) {
	return "{}", nil
}
func (a *stubUsageQueueAdapter) CollectUsageRecords(ctx context.Context, sinceMs int64) ([]adapter.UsageRecord, error) {
	var out []adapter.UsageRecord
	for _, r := range a.records {
		if sinceMs == 0 || r.TimestampMs >= sinceMs {
			out = append(out, r)
		}
	}
	return out, nil
}

func TestGetUsageStatsCrossAdapterAggregation(t *testing.T) {
	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)

	nowMs := time.Now().UnixMilli()
	a1 := &stubUsageQueueAdapter{
		id: "antigravity",
		records: []adapter.UsageRecord{
			{TimestampMs: nowMs, AgentID: "antigravity", SessionID: "agy:1", SessionTitle: "Conduit", ModelID: "gemini-4-neon", ModelLabel: "Gemini 4 Neon", InputTokens: 2000, CacheReadTokens: 8000, OutputTokens: 500},
		},
	}
	a2 := &stubUsageQueueAdapter{
		id: "codex",
		records: []adapter.UsageRecord{
			{TimestampMs: nowMs, AgentID: "codex", SessionID: "codex:1", SessionTitle: "sglang", ModelID: "gpt-5.4", ModelLabel: "GPT-5.4", InputTokens: 1000, CacheReadTokens: 9000, OutputTokens: 400},
		},
	}
	ctx := context.Background()
	_ = gw.RegisterAdapter(ctx, a1)
	_ = gw.RegisterAdapter(ctx, a2)

	res := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "us-1",
		Body: &conduitv2.Command_GetUsageStats{
			GetUsageStats: &conduitv2.GetUsageStatsRequest{Range: "today"},
		},
	})
	if !res.GetOk() {
		t.Fatalf("GetUsageStats failed: %+v", res.GetError())
	}
	rep := res.GetGetUsageStats().GetReport()
	if rep.Calls != 2 || rep.InputTokens != 3000 || rep.CacheReadTokens != 17000 || rep.OutputTokens != 900 {
		t.Fatalf("unexpected aggregated totals: %+v", rep)
	}
	if len(rep.AvailableAgents) != 2 || len(rep.Buckets) != 12 || len(rep.ByModel) != 2 || len(rep.TopSessions) != 2 {
		t.Fatalf("unexpected breakdown shapes: agents=%v buckets=%d models=%d sessions=%d",
			rep.AvailableAgents, len(rep.Buckets), len(rep.ByModel), len(rep.TopSessions))
	}

	// Filter by agent_id = codex
	res2 := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "us-2",
		Body: &conduitv2.Command_GetUsageStats{
			GetUsageStats: &conduitv2.GetUsageStatsRequest{Range: "7d", AgentIdFilter: "codex"},
		},
	})
	rep2 := res2.GetGetUsageStats().GetReport()
	if rep2.Calls != 1 || rep2.ByModel[0].AgentId != "codex" || len(rep2.Buckets) != 7 {
		t.Fatalf("unexpected filtered codex report: %+v", rep2)
	}
}

func TestUploadBlobChunkMultiChunkAndPathSanitization(t *testing.T) {
	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	inbox := filepath.Join(t.TempDir(), "inbox")
	gw.SetInboxDir(inbox)

	ctx := context.Background()
	r1 := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "up-1",
		Body: &conduitv2.Command_UploadBlobChunk{
			UploadBlobChunk: &conduitv2.UploadBlobChunkRequest{
				UploadId:       "u-1",
				SessionId:      "s-1",
				Filename:       `..\..\evil:name.png`,
				MimeType:       "image/png",
				TotalSizeBytes: 10,
				Offset:         0,
				Data:           []byte("12345"),
				IsLast:         false,
			},
		},
	})
	if !r1.GetOk() || r1.GetUploadBlobChunk().GetCompleted() || r1.GetUploadBlobChunk().GetReceivedBytes() != 5 {
		t.Fatalf("chunk 1 unexpected: %+v", r1)
	}

	r2 := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "up-2",
		Body: &conduitv2.Command_UploadBlobChunk{
			UploadBlobChunk: &conduitv2.UploadBlobChunkRequest{
				UploadId:       "u-1",
				SessionId:      "s-1",
				Filename:       `..\..\evil:name.png`,
				MimeType:       "image/png",
				TotalSizeBytes: 10,
				Offset:         5,
				Data:           []byte("67890"),
				IsLast:         true,
			},
		},
	})
	if !r2.GetOk() || !r2.GetUploadBlobChunk().GetCompleted() || r2.GetUploadBlobChunk().GetBlobId() == "" {
		t.Fatalf("chunk 2 unexpected: %+v", r2)
	}
	att, err := gw.ResolveAttachmentRef(r2.GetUploadBlobChunk().GetBlobId())
	if err != nil {
		t.Fatalf("ResolveAttachmentRef: %v", err)
	}
	if att.Filename != "evil_name.png" || att.MimeType != "image/png" || !strings.HasPrefix(att.FilePath, inbox) {
		t.Fatalf("unexpected sanitized file: %+v", att)
	}
	if r2.GetUploadBlobChunk().GetAttachment() == nil || r2.GetUploadBlobChunk().GetAttachment().GetBlobId() != r2.GetUploadBlobChunk().GetBlobId() {
		t.Fatalf("expected AttachmentRef in UploadBlobChunkResponse, got %+v", r2.GetUploadBlobChunk())
	}
	raw, err := os.ReadFile(att.FilePath)
	if err != nil || string(raw) != "1234567890" {
		t.Fatalf("unexpected disk content: %q err=%v", string(raw), err)
	}
}

func TestMessageQueueEnqueueAutoDequeueAndErrorPause(t *testing.T) {
	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	defer gw.Close()
	gw.SetQueueDebounce(40 * time.Millisecond)

	adp := &stubUsageQueueAdapter{id: "stub"}
	ctx := context.Background()
	_ = gw.RegisterAdapter(ctx, adp)
	_ = gw.UpsertSession(&conduitv2.Session{
		SessionId:    "stub:s1",
		AgentId:      "stub",
		Title:        "Queue Test",
		Activity:     &conduitv2.ActivityState{Status: conduitv2.SessionStatus_SESSION_STATUS_RUNNING},
		Capabilities: &conduitv2.Capabilities{SendMessage: true, MessageQueue: true},
	})

	_ = st.PutBlobFile(&store.BlobFileRecord{
		BlobID:    "blob_q1",
		SessionID: "stub:s1",
		Filename:  "shot.png",
		MimeType:  "image/png",
		FilePath:  filepath.Join(t.TempDir(), "shot.png"),
		SizeBytes: 1234,
		SHA256Hex: "deadbeef",
	})
	var prevVer uint64
	for i, msg := range []string{"first queued", "second queued"} {
		enqReq := &conduitv2.EnqueueTurnRequest{
			SessionId: "stub:s1",
			Prompt:    msg,
		}
		if i == 0 {
			enqReq.AttachmentBlobIds = []string{"blob_q1"}
			enqReq.ModelOverride = &conduitv2.ModelSelection{ModelId: "gemini-4-neon", ReasoningEffort: "high"}
			enqReq.SettingOverrides = []*conduitv2.SettingValue{{Key: "permission.sandbox", Value: "workspace-write"}}
		}
		res := gw.HandleCommand(ctx, nil, &conduitv2.Command{
			CmdId: "enq-" + msg,
			Body:  &conduitv2.Command_EnqueueTurn{EnqueueTurn: enqReq},
		})
		if !res.GetOk() {
			t.Fatalf("enqueue %q failed: %+v", msg, res.GetError())
		}
		qs := res.GetEnqueueTurn().GetQueue()
		if qs.GetQueueVersion() <= prevVer {
			t.Fatalf("expected strictly increasing queue_version, got %d <= %d", qs.GetQueueVersion(), prevVer)
		}
		if i == 0 {
			if len(qs.Items) != 1 || len(qs.Items[0].Attachments) != 1 ||
				qs.Items[0].Attachments[0].Filename != "shot.png" ||
				qs.Items[0].ModelOverride.GetModelId() != "gemini-4-neon" ||
				len(qs.Items[0].SettingOverrides) != 1 ||
				qs.Items[0].SettingOverrides[0].Key != "permission.sandbox" {
				t.Fatalf("expected symmetric attachment & override metadata in QueueState, got %+v", qs.Items)
			}
		}
		prevVer = qs.GetQueueVersion()
	}

	// Verify adapter UpsertSession without Queue does NOT wipe gateway-owned QueueSummary!
	_ = gw.UpsertSession(&conduitv2.Session{
		SessionId:    "stub:s1",
		AgentId:      "stub",
		Title:        "Queue Test",
		Activity:     &conduitv2.ActivityState{Status: conduitv2.SessionStatus_SESSION_STATUS_RUNNING, Label: "thinking"},
		Capabilities: &conduitv2.Capabilities{SendMessage: true, MessageQueue: true},
	})
	freshSess, err := st.GetSession("stub:s1")
	if err != nil || freshSess.GetQueue().GetCount() != 2 {
		t.Fatalf("expected UpsertSession to preserve queue.count=2, got %+v err=%v", freshSess.GetQueue(), err)
	}

	// Transition RUNNING -> IDLE -> debounced auto-dequeue should send "first queued".
	_ = gw.UpdateSessionStatus("stub:s1", conduitv2.SessionStatus_SESSION_STATUS_IDLE, "done")
	time.Sleep(120 * time.Millisecond)

	adp.mu.Lock()
	sent := append([]string(nil), adp.sentTurns...)
	firstSettings := append([][]*conduitv2.SettingValue(nil), adp.sentSettings...)
	adp.mu.Unlock()
	if len(sent) != 1 || sent[0] != "first queued" {
		t.Fatalf("expected auto-dequeue of 'first queued', got %+v", sent)
	}
	if len(firstSettings) != 1 || len(firstSettings[0]) != 1 || firstSettings[0][0].Key != "permission.sandbox" || firstSettings[0][0].Value != "workspace-write" {
		t.Fatalf("expected decoded SettingOverrides on dequeued turn, got %+v", firstSettings)
	}

	// Transition to ERROR -> queue MUST auto-pause and preserve "second queued".
	_ = gw.UpdateSessionStatus("stub:s1", conduitv2.SessionStatus_SESSION_STATUS_ERROR, "tool failed")
	if !st.GetQueueMeta("stub:s1").Paused {
		t.Fatalf("expected queue to auto-pause on ERROR")
	}

	// Even if session returns to IDLE, paused queue MUST NOT auto-dequeue.
	_ = gw.UpdateSessionStatus("stub:s1", conduitv2.SessionStatus_SESSION_STATUS_IDLE, "recovered")
	time.Sleep(100 * time.Millisecond)
	adp.mu.Lock()
	sentAfterPause := len(adp.sentTurns)
	adp.mu.Unlock()
	if sentAfterPause != 1 {
		t.Fatalf("paused queue should not auto-dequeue, sent=%d", sentAfterPause)
	}

	// Resume -> debounced auto-dequeue sends "second queued"!
	res := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "q-resume",
		Body:  &conduitv2.Command_ResumeQueue{ResumeQueue: &conduitv2.ResumeQueueRequest{SessionId: "stub:s1"}},
	})
	if !res.GetOk() {
		t.Fatalf("resume failed: %+v", res.GetError())
	}
	time.Sleep(120 * time.Millisecond)

	adp.mu.Lock()
	sentFinal := append([]string(nil), adp.sentTurns...)
	adp.mu.Unlock()
	if len(sentFinal) != 2 || sentFinal[1] != "second queued" {
		t.Fatalf("expected 'second queued' after resume, got %+v", sentFinal)
	}

	// If SendTurn fails on dequeue/flush, message MUST remain in SQLite and queue MUST pause.
	adp.mu.Lock()
	adp.failSend = true
	adp.mu.Unlock()
	enq3 := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "enq-3",
		Body: &conduitv2.Command_EnqueueTurn{
			EnqueueTurn: &conduitv2.EnqueueTurnRequest{
				SessionId: "stub:s1",
				Prompt:    "preserve me on error",
			},
		},
	})
	if !enq3.GetOk() {
		t.Fatalf("enqueue 3 failed: %+v", enq3.GetError())
	}
	_ = gw.UpdateSessionStatus("stub:s1", conduitv2.SessionStatus_SESSION_STATUS_IDLE, "idle before failing send")
	time.Sleep(120 * time.Millisecond)

	if !st.GetQueueMeta("stub:s1").Paused {
		t.Fatalf("expected queue paused=true after SendTurn failure")
	}
	remaining, err := st.ListQueuedTurns("stub:s1")
	if err != nil || len(remaining) != 1 || remaining[0].Prompt != "preserve me on error" {
		t.Fatalf("expected failed message preserved at head of SQLite queue, got %+v err=%v", remaining, err)
	}
}

func TestActivityStartedAtMsPreservationAndClear(t *testing.T) {
	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	defer gw.Close()

	startAnchor := time.Now().Add(-2 * time.Minute).UnixMilli()
	_ = gw.UpsertSession(&conduitv2.Session{
		SessionId: "s-act",
		AgentId:   "antigravity",
		Activity: &conduitv2.ActivityState{
			Status:      conduitv2.SessionStatus_SESSION_STATUS_RUNNING,
			StartedAtMs: startAnchor,
		},
	})

	// UpsertSession while RUNNING without StartedAtMs MUST preserve startAnchor!
	_ = gw.UpsertSession(&conduitv2.Session{
		SessionId: "s-act",
		AgentId:   "antigravity",
		Activity: &conduitv2.ActivityState{
			Status: conduitv2.SessionStatus_SESSION_STATUS_RUNNING,
			Label:  "thinking",
		},
	})
	s1, _ := st.GetSession("s-act")
	if s1.GetActivity().GetStartedAtMs() != startAnchor {
		t.Fatalf("expected started_at_ms=%d preserved on RUNNING UpsertSession, got %d", startAnchor, s1.GetActivity().GetStartedAtMs())
	}

	// WAITING_APPROVAL -> RUNNING MUST preserve startAnchor!
	_ = gw.UpdateSessionStatus("s-act", conduitv2.SessionStatus_SESSION_STATUS_WAITING_APPROVAL, "approval")
	_ = gw.UpdateSessionStatus("s-act", conduitv2.SessionStatus_SESSION_STATUS_RUNNING, "resumed")
	s2, _ := st.GetSession("s-act")
	if s2.GetActivity().GetStartedAtMs() != startAnchor {
		t.Fatalf("expected started_at_ms preserved across WAITING_APPROVAL -> RUNNING, got %d", s2.GetActivity().GetStartedAtMs())
	}

	// Transition to IDLE MUST clear StartedAtMs!
	_ = gw.UpdateSessionStatus("s-act", conduitv2.SessionStatus_SESSION_STATUS_IDLE, "done")
	s3, _ := st.GetSession("s-act")
	if s3.GetActivity().GetStartedAtMs() != 0 {
		t.Fatalf("expected started_at_ms cleared on IDLE, got %d", s3.GetActivity().GetStartedAtMs())
	}
}
