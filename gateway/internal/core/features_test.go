package core_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/adapter"
	"github.com/conduit-dev/conduit/gateway/internal/core"
	conduitv1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v1"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"google.golang.org/protobuf/proto"
)

type stubUsageQueueAdapter struct {
	id            string
	records       []adapter.UsageRecord
	mu            sync.Mutex
	sentTurns     []string
	sentSettings  [][]*conduitv1.SettingValue
	failSend      bool
	sink          adapter.EventSink
}

func (a *stubUsageQueueAdapter) Info() *conduitv1.AgentInfo {
	return &conduitv1.AgentInfo{
		AgentId:     a.id,
		DisplayName: a.id,
		Available:   true,
	}
}
func (a *stubUsageQueueAdapter) Init(ctx context.Context, sink adapter.EventSink) error {
	a.sink = sink
	return nil
}
func (a *stubUsageQueueAdapter) ListSessions(ctx context.Context) ([]*conduitv1.Session, error) {
	return nil, nil
}
func (a *stubUsageQueueAdapter) CreateSession(ctx context.Context, req *conduitv1.CreateSessionRequest) (*conduitv1.Session, error) {
	return nil, nil
}
func (a *stubUsageQueueAdapter) SendTurn(ctx context.Context, sessionID string, req *conduitv1.SendTurnRequest) (string, error) {
	a.mu.Lock()
	if a.failSend {
		a.mu.Unlock()
		return "", errors.New("simulated send failure")
	}
	a.sentTurns = append(a.sentTurns, req.Prompt)
	a.sentSettings = append(a.sentSettings, req.SettingOverrides)
	a.mu.Unlock()
	if a.sink != nil {
		_ = a.sink.UpdateSessionStatus(sessionID, conduitv1.SessionStatus_SESSION_STATUS_RUNNING, "stub turn")
	}
	return "turn-1", nil
}
func (a *stubUsageQueueAdapter) CancelTurn(ctx context.Context, sessionID, turnID, reason string) (bool, string, error) {
	return true, "", nil
}
func (a *stubUsageQueueAdapter) OnApprovalResolved(ctx context.Context, approval *conduitv1.Approval) error {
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

	res := gw.HandleCommand(ctx, nil, &conduitv1.Command{
		CmdId: "us-1",
		Body: &conduitv1.Command_GetUsageStats{
			GetUsageStats: &conduitv1.GetUsageStatsRequest{Range: "today"},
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
	res2 := gw.HandleCommand(ctx, nil, &conduitv1.Command{
		CmdId: "us-2",
		Body: &conduitv1.Command_GetUsageStats{
			GetUsageStats: &conduitv1.GetUsageStatsRequest{Range: "7d", AgentIdFilter: "codex"},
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
	r1 := gw.HandleCommand(ctx, nil, &conduitv1.Command{
		CmdId: "up-1",
		Body: &conduitv1.Command_UploadBlobChunk{
			UploadBlobChunk: &conduitv1.UploadBlobChunkRequest{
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

	r2 := gw.HandleCommand(ctx, nil, &conduitv1.Command{
		CmdId: "up-2",
		Body: &conduitv1.Command_UploadBlobChunk{
			UploadBlobChunk: &conduitv1.UploadBlobChunkRequest{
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
	fp, fname, mime, err := gw.ResolveBlobFile(r2.GetUploadBlobChunk().GetBlobId())
	if err != nil {
		t.Fatalf("ResolveBlobFile: %v", err)
	}
	if fname != "evil_name.png" || mime != "image/png" || !strings.HasPrefix(fp, inbox) {
		t.Fatalf("unexpected sanitized file: fp=%q fname=%q mime=%q", fp, fname, mime)
	}
	raw, err := os.ReadFile(fp)
	if err != nil || string(raw) != "1234567890" {
		t.Fatalf("unexpected disk content: %q err=%v", string(raw), err)
	}
}

func TestMessageQueueEnqueueAutoDequeueAndErrorPause(t *testing.T) {
	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	gw.SetQueueDebounce(40 * time.Millisecond)

	adp := &stubUsageQueueAdapter{id: "stub"}
	ctx := context.Background()
	_ = gw.RegisterAdapter(ctx, adp)
	_ = gw.UpsertSession(&conduitv1.Session{
		SessionId:    "stub:s1",
		AgentId:      "stub",
		Title:        "Queue Test",
		Status:       conduitv1.SessionStatus_SESSION_STATUS_RUNNING,
		Capabilities: &conduitv1.Capabilities{SendMessage: true},
	})

	// Enqueue 2 messages while RUNNING (first with attachment + model/setting overrides) and verify DTO symmetry + strictly increasing queue_version.
	_ = st.PutBlobFile(&store.BlobFileRecord{
		BlobID:    "blob_q1",
		SessionID: "stub:s1",
		Filename:  "shot.png",
		MimeType:  "image/png",
		FilePath:  filepath.Join(t.TempDir(), "shot.png"),
		SizeBytes: 1234,
		SHA256Hex: "deadbeef",
	})
	msRaw, _ := proto.Marshal(&conduitv1.ModelSelection{ModelId: "gemini-4-neon", ReasoningEffort: "high"})
	msB64 := base64.StdEncoding.EncodeToString(msRaw)
	svRaw, _ := proto.Marshal(&conduitv1.SettingValue{Key: "permission.sandbox", Value: "workspace-write"})
	svB64 := base64.StdEncoding.EncodeToString(svRaw)
	var prevVer uint64
	for i, msg := range []string{"first queued", "second queued"} {
		bodyMap := map[string]any{"prompt": msg}
		if i == 0 {
			bodyMap["attachment_blob_ids"] = []string{"blob_q1"}
			bodyMap["model_override_pb_b64"] = msB64
			bodyMap["setting_overrides_pb_b64"] = []string{svB64}
		}
		payload, _ := json.Marshal(bodyMap)
		res := gw.HandleCommand(ctx, nil, &conduitv1.Command{
			CmdId: "enq-" + msg,
			Body: &conduitv1.Command_InvokeExtension{
				InvokeExtension: &conduitv1.InvokeExtensionRequest{
					SessionId:   "stub:s1",
					Namespace:   adapter.QueueExtensionNamespace,
					Method:      "enqueue",
					PayloadJson: string(payload),
				},
			},
		})
		if !res.GetOk() {
			t.Fatalf("enqueue %q failed: %+v", msg, res.GetError())
		}
		var body struct {
			QueueVersion uint64 `json:"queue_version"`
			Items        []struct {
				Attachments []struct {
					BlobID   string `json:"blob_id"`
					Filename string `json:"filename"`
					MimeType string `json:"mime_type"`
				} `json:"attachments"`
				ModelOverridePbB64    string   `json:"model_override_pb_b64"`
				SettingOverridesPbB64 []string `json:"setting_overrides_pb_b64"`
			} `json:"items"`
		}
		_ = json.Unmarshal([]byte(res.GetInvokeExtension().GetPayloadJson()), &body)
		if body.QueueVersion <= prevVer {
			t.Fatalf("expected strictly increasing queue_version, got %d <= %d", body.QueueVersion, prevVer)
		}
		if i == 0 {
			if len(body.Items) != 1 || len(body.Items[0].Attachments) != 1 ||
				body.Items[0].Attachments[0].Filename != "shot.png" ||
				body.Items[0].ModelOverridePbB64 != msB64 ||
				len(body.Items[0].SettingOverridesPbB64) != 1 ||
				body.Items[0].SettingOverridesPbB64[0] != svB64 {
				t.Fatalf("expected symmetric attachment & override metadata in queue DTO, got %+v", body.Items)
			}
		}
		prevVer = body.QueueVersion
	}

	// Verify adapter UpsertSession without queue_count does NOT wipe gateway-owned queue metadata!
	_ = gw.UpsertSession(&conduitv1.Session{
		SessionId:    "stub:s1",
		AgentId:      "stub",
		Title:        "Queue Test",
		Status:       conduitv1.SessionStatus_SESSION_STATUS_RUNNING,
		Capabilities: &conduitv1.Capabilities{SendMessage: true},
		MetadataJson: `{"activity_label":"thinking"}`,
	})
	freshSess, err := st.GetSession("stub:s1")
	if err != nil || !strings.Contains(freshSess.MetadataJson, `"queue_count":2`) {
		t.Fatalf("expected UpsertSession to preserve queue_count=2, got %q err=%v", freshSess.MetadataJson, err)
	}

	// Transition RUNNING -> IDLE -> debounced auto-dequeue should send "first queued".
	_ = gw.UpdateSessionStatus("stub:s1", conduitv1.SessionStatus_SESSION_STATUS_IDLE, "done")
	time.Sleep(120 * time.Millisecond)

	adp.mu.Lock()
	sent := append([]string(nil), adp.sentTurns...)
	firstSettings := append([][]*conduitv1.SettingValue(nil), adp.sentSettings...)
	adp.mu.Unlock()
	if len(sent) != 1 || sent[0] != "first queued" {
		t.Fatalf("expected auto-dequeue of 'first queued', got %+v", sent)
	}
	if len(firstSettings) != 1 || len(firstSettings[0]) != 1 || firstSettings[0][0].Key != "permission.sandbox" || firstSettings[0][0].Value != "workspace-write" {
		t.Fatalf("expected decoded SettingOverrides on dequeued turn, got %+v", firstSettings)
	}

	// Transition to ERROR -> queue MUST auto-pause and preserve "second queued".
	_ = gw.UpdateSessionStatus("stub:s1", conduitv1.SessionStatus_SESSION_STATUS_ERROR, "tool failed")
	paused, _ := st.GetQueuePaused("stub:s1")
	if !paused {
		t.Fatalf("expected queue to auto-pause on ERROR")
	}

	// Even if session returns to IDLE, paused queue MUST NOT auto-dequeue.
	_ = gw.UpdateSessionStatus("stub:s1", conduitv1.SessionStatus_SESSION_STATUS_IDLE, "recovered")
	time.Sleep(100 * time.Millisecond)
	adp.mu.Lock()
	sentAfterPause := len(adp.sentTurns)
	adp.mu.Unlock()
	if sentAfterPause != 1 {
		t.Fatalf("paused queue should not auto-dequeue, sent=%d", sentAfterPause)
	}

	// Resume -> debounced auto-dequeue sends "second queued"!
	res := gw.HandleCommand(ctx, nil, &conduitv1.Command{
		CmdId: "q-resume",
		Body: &conduitv1.Command_InvokeExtension{
			InvokeExtension: &conduitv1.InvokeExtensionRequest{
				SessionId: "stub:s1",
				Namespace: adapter.QueueExtensionNamespace,
				Method:    "resume",
			},
		},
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

	// P1-G1 regression: if SendTurn fails on dequeue/flush, message MUST remain in SQLite and queue MUST pause.
	adp.mu.Lock()
	adp.failSend = true
	adp.mu.Unlock()
	p3, _ := json.Marshal(map[string]any{"prompt": "preserve me on error"})
	enq3 := gw.HandleCommand(ctx, nil, &conduitv1.Command{
		CmdId: "enq-3",
		Body: &conduitv1.Command_InvokeExtension{
			InvokeExtension: &conduitv1.InvokeExtensionRequest{
				SessionId:   "stub:s1",
				Namespace:   adapter.QueueExtensionNamespace,
				Method:      "enqueue",
				PayloadJson: string(p3),
			},
		},
	})
	if !enq3.GetOk() {
		t.Fatalf("enqueue 3 failed: %+v", enq3.GetError())
	}
	_ = gw.UpdateSessionStatus("stub:s1", conduitv1.SessionStatus_SESSION_STATUS_IDLE, "idle before failing send")
	time.Sleep(120 * time.Millisecond)

	pausedAfterErr, _ := st.GetQueuePaused("stub:s1")
	if !pausedAfterErr {
		t.Fatalf("expected queue paused=true after SendTurn failure")
	}
	remaining, err := st.ListQueuedMessages("stub:s1")
	if err != nil || len(remaining) != 1 || remaining[0].Prompt != "preserve me on error" {
		t.Fatalf("expected failed message preserved at head of SQLite queue, got %+v err=%v", remaining, err)
	}
}

func TestActivityStartedAtMsPreservationAndClear(t *testing.T) {
	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)

	startAnchor := time.Now().Add(-2 * time.Minute).UnixMilli()
	_ = gw.UpsertSession(&conduitv1.Session{
		SessionId:    "s-act",
		AgentId:      "antigravity",
		Status:       conduitv1.SessionStatus_SESSION_STATUS_RUNNING,
		MetadataJson: `{"activity_started_at_ms":` + jsonNumber(startAnchor) + `}`,
	})

	// UpsertSession while RUNNING without activity_started_at_ms MUST preserve startAnchor!
	_ = gw.UpsertSession(&conduitv1.Session{
		SessionId:    "s-act",
		AgentId:      "antigravity",
		Status:       conduitv1.SessionStatus_SESSION_STATUS_RUNNING,
		MetadataJson: `{"activity_label":"thinking"}`,
	})
	s1, _ := st.GetSession("s-act")
	if !strings.Contains(s1.MetadataJson, jsonNumber(startAnchor)) {
		t.Fatalf("expected activity_started_at_ms=%d preserved on RUNNING UpsertSession, got %s", startAnchor, s1.MetadataJson)
	}

	// WAITING_APPROVAL -> RUNNING MUST preserve startAnchor!
	_ = gw.UpdateSessionStatus("s-act", conduitv1.SessionStatus_SESSION_STATUS_WAITING_APPROVAL, "approval")
	_ = gw.UpdateSessionStatus("s-act", conduitv1.SessionStatus_SESSION_STATUS_RUNNING, "resumed")
	s2, _ := st.GetSession("s-act")
	if !strings.Contains(s2.MetadataJson, jsonNumber(startAnchor)) {
		t.Fatalf("expected activity_started_at_ms preserved across WAITING_APPROVAL -> RUNNING, got %s", s2.MetadataJson)
	}

	// Transition to IDLE MUST clear activity_started_at_ms!
	_ = gw.UpdateSessionStatus("s-act", conduitv1.SessionStatus_SESSION_STATUS_IDLE, "done")
	s3, _ := st.GetSession("s-act")
	if strings.Contains(s3.MetadataJson, "activity_started_at_ms") {
		t.Fatalf("expected activity_started_at_ms cleared on IDLE, got %s", s3.MetadataJson)
	}
}

func jsonNumber(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
