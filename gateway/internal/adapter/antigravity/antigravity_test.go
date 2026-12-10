package antigravity_test

import (
	"bytes"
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
	"unicode/utf8"

	"github.com/conduit-dev/conduit/gateway/internal/adapter/antigravity"
	"github.com/conduit-dev/conduit/gateway/internal/core"
	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestCapabilitiesMatrix(t *testing.T) {
	att := antigravity.AttachedCapabilities()
	if att.InteractiveApproval != conduitv2.ApprovalCapability_APPROVAL_CAPABILITY_HOOK ||
		!att.ApprovalArgOverwrite ||
		att.StreamingGranularity != conduitv2.StreamingGranularity_STREAMING_GRANULARITY_STEP ||
		att.Interrupt != conduitv2.InterruptCapability_INTERRUPT_CAPABILITY_NONE ||
		att.SendMessage ||
		!att.Artifacts ||
		att.ModelScope != conduitv2.ControlScope_CONTROL_SCOPE_READ_ONLY {
		t.Fatalf("unexpected attached capabilities: %+v", att)
	}

	mgd := antigravity.ManagedCapabilities()
	if mgd.InteractiveApproval != conduitv2.ApprovalCapability_APPROVAL_CAPABILITY_HOOK ||
		!mgd.ApprovalArgOverwrite ||
		mgd.StreamingGranularity != conduitv2.StreamingGranularity_STREAMING_GRANULARITY_TOKEN ||
		mgd.Interrupt != conduitv2.InterruptCapability_INTERRUPT_CAPABILITY_SIGINT ||
		!mgd.SendMessage ||
		!mgd.CreateSession ||
		mgd.ModelScope != conduitv2.ControlScope_CONTROL_SCOPE_CREATE_ONLY {
		t.Fatalf("unexpected managed capabilities: %+v", mgd)
	}
}

func TestTranscriptIncrementalTailAndParse(t *testing.T) {
	dir := t.TempDir()
	tp := filepath.Join(dir, "transcript.jsonl")

	// Write 2 complete lines + 1 partial line (no trailing newline yet).
	initial := `{"type":"user_message","id":"u1","text":"Fix the bug"}` + "\n" +
		`{"type":"thinking","id":"t1","text":"Reading logs..."}` + "\n" +
		`{"type":"tool_use","id":"tc1","tool_name":"run_command"`
	if err := os.WriteFile(tp, []byte(initial), 0o600); err != nil {
		t.Fatalf("write transcript: %v", err)
	}

	tailer := antigravity.NewTranscriptTailer(tp)
	lines1, err := tailer.ReadNewLines()
	if err != nil {
		t.Fatalf("read1: %v", err)
	}
	if len(lines1) != 2 {
		t.Fatalf("expected 2 complete lines on first read, got %d", len(lines1))
	}

	// Reading again with no new data returns 0 lines.
	linesEmpty, err := tailer.ReadNewLines()
	if err != nil || len(linesEmpty) != 0 {
		t.Fatalf("expected 0 lines on idle read, got %d err=%v", len(linesEmpty), err)
	}

	// Finish partial line + append tool_result, assistant markdown, and vendor extension.
	f, err := os.OpenFile(tp, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatalf("open append: %v", err)
	}
	more := `,"args":{"cmd":"go test"}}` + "\n" +
		`{"type":"tool_result","id":"tc1","tool_name":"run_command","text":"PASS"}` + "\n" +
		`{"role":"assistant","id":"m1","text":"All tests pass!"}` + "\n" +
		`{"type":"custom_telemetry","foo":"bar"}` + "\n"
	_, _ = f.WriteString(more)
	_ = f.Close()

	lines2, err := tailer.ReadNewLines()
	if err != nil {
		t.Fatalf("read2: %v", err)
	}
	if len(lines2) != 4 {
		t.Fatalf("expected 4 new lines on second read, got %d", len(lines2))
	}

	allLines := append(lines1, lines2...)
	var allEvents []*conduitv2.SessionEvent
	for _, l := range allLines {
		evs, err := antigravity.ParseTranscriptLine("agy-conv-1", l)
		if err != nil {
			t.Fatalf("parse line %s: %v", string(l), err)
		}
		allEvents = append(allEvents, evs...)
	}

	if len(allEvents) != 6 {
		t.Fatalf("expected 6 L1 events, got %d", len(allEvents))
	}
	if allEvents[0].GetItemCompleted().GetItem().GetKind() != conduitv2.ItemKind_ITEM_KIND_USER_MESSAGE {
		t.Fatalf("event 0 expected USER_MESSAGE")
	}
	if allEvents[1].GetItemCompleted().GetItem().GetKind() != conduitv2.ItemKind_ITEM_KIND_THINKING {
		t.Fatalf("event 1 expected THINKING")
	}
	if allEvents[2].GetItemStarted().GetItem().GetKind() != conduitv2.ItemKind_ITEM_KIND_TOOL_CALL {
		t.Fatalf("event 2 expected TOOL_CALL started")
	}
	if allEvents[3].GetItemCompleted().GetItem().GetKind() != conduitv2.ItemKind_ITEM_KIND_TOOL_CALL {
		t.Fatalf("event 3 expected TOOL_CALL completed")
	}
	if allEvents[4].GetItemCompleted().GetItem().GetKind() != conduitv2.ItemKind_ITEM_KIND_MARKDOWN {
		t.Fatalf("event 4 expected MARKDOWN")
	}
	if allEvents[5].GetExtension() == nil || allEvents[5].GetExtension().GetNamespace() != "ext.antigravity.transcript" {
		t.Fatalf("event 5 expected ExtensionEvent fallback")
	}
}

func TestPreToolUseAllowDenyOverwriteAndTimeoutAsk(t *testing.T) {
	t.Setenv("ANTIGRAVITY_LS_ADDRESS", "")
	t.Setenv("ANTIGRAVITY_CSRF_TOKEN", "")
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	hostID, err := st.GetOrCreateHostIdentity("test-host")
	if err != nil {
		t.Fatalf("host id: %v", err)
	}
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	dataDir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dataDir, "annotations"), 0o700)
	_ = os.WriteFile(filepath.Join(dataDir, "annotations", "c1.pbtxt"), []byte(`title:"Desktop Test"`), 0o600)
	agy := antigravity.New(antigravity.Config{
		HookToken:       "secret-test-token",
		ApprovalTimeout: 150 * time.Millisecond,
		DataDir:         dataDir,
		EnableGitDiff:   false,
	})
	if err := gw.RegisterAdapter(context.Background(), agy); err != nil {
		t.Fatalf("register adapter: %v", err)
	}

	srv := httptest.NewServer(agy.HookHandler())
	defer srv.Close()

	postHook := func(event, token string, body any) (*http.Response, antigravity.HookDecisionResponse) {
		raw, _ := json.Marshal(body)
		req, _ := http.NewRequest(http.MethodPost, srv.URL+"?event="+event, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set(antigravity.HookTokenHeader, token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("post hook %s: %v", event, err)
		}
		defer resp.Body.Close()
		var dec antigravity.HookDecisionResponse
		_ = json.NewDecoder(resp.Body).Decode(&dec)
		return resp, dec
	}

	// 1. Unauthorized token must fail with 401.
	unauthResp, _ := postHook("SessionStart", "wrong-token", map[string]any{"conversationId": "c1"})
	if unauthResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong token, got %d", unauthResp.StatusCode)
	}

	// 2. SessionStart registers attached desktop session.
	startResp, _ := postHook("SessionStart", "secret-test-token", map[string]any{
		"conversationId": "c1",
		"workspacePaths": []string{`D:\Projects\tools\conduit`},
	})
	if startResp.StatusCode != http.StatusOK {
		t.Fatalf("SessionStart status %d", startResp.StatusCode)
	}
	sess, err := st.GetSession("agy:c1")
	if err != nil {
		t.Fatalf("expected session agy:c1 in store: %v", err)
	}
	if sess.Origin != conduitv2.SessionOrigin_SESSION_ORIGIN_ATTACHED ||
		sess.Capabilities.Interrupt != conduitv2.InterruptCapability_INTERRUPT_CAPABILITY_NONE {
		t.Fatalf("unexpected attached session metadata: %+v", sess)
	}

	resolveLatestPending := func(action conduitv2.ApprovalAction, overwriteJSON, reason string) {
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			pending, _ := st.ListPendingApprovals("agy:c1")
			if len(pending) > 0 {
				a := pending[0]
				res, transitioned, err := st.ResolveApprovalCAS(
					"cmd-"+a.ApprovalId,
					&conduitv2.ApprovalDecision{
						ApprovalId:        a.ApprovalId,
						SessionId:         a.SessionId,
						Action:            action,
						ExpectedVersion:   a.Version,
						Reason:            reason,
						OverwriteArgsJson: overwriteJSON,
					},
					"mobile-tester",
					time.Now().UnixMilli(),
				)
				if err != nil || !transitioned {
					t.Errorf("resolve approval failed: transitioned=%v err=%v", transitioned, err)
					return
				}
				_ = agy.OnApprovalResolved(context.Background(), res.Approval)
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Errorf("timed out waiting for pending approval")
	}

	preToolPayload := map[string]any{
		"conversationId": "c1",
		"toolCall": map[string]any{
			"id":   "tc-1",
			"name": "run_command",
			"args": map[string]any{"CommandLine": "go test ./..."},
		},
	}

	// 3. PreToolUse -> allow
	go resolveLatestPending(conduitv2.ApprovalAction_APPROVAL_ACTION_APPROVE_ONCE, "", "ok")
	_, decAllow := postHook("PreToolUse", "secret-test-token", preToolPayload)
	if decAllow.Decision != "allow" {
		t.Fatalf("expected allow, got %+v", decAllow)
	}

	// 4. PreToolUse -> deny
	go resolveLatestPending(conduitv2.ApprovalAction_APPROVAL_ACTION_REJECT, "", "too risky")
	_, decDeny := postHook("PreToolUse", "secret-test-token", preToolPayload)
	if decDeny.Decision != "deny" || decDeny.Reason != "too risky" {
		t.Fatalf("expected deny/too risky, got %+v", decDeny)
	}

	// 5. PreToolUse -> overwrite (MODIFIED)
	go resolveLatestPending(conduitv2.ApprovalAction_APPROVAL_ACTION_EDIT_AND_APPROVE, `{"CommandLine":"go test -short ./..."}`, "scoped down")
	_, decOverwrite := postHook("PreToolUse", "secret-test-token", preToolPayload)
	if decOverwrite.Decision != "allow" || string(decOverwrite.Overwrite) != `{"CommandLine":"go test -short ./..."}` {
		t.Fatalf("expected allow+overwrite, got %+v", decOverwrite)
	}

	// 6. PreToolUse -> safe timeout fallback to "ask" (NEVER silently allow!)
	_, decTimeout := postHook("PreToolUse", "secret-test-token", preToolPayload)
	if decTimeout.Decision != "ask" {
		t.Fatalf("expected safe timeout fallback decision=ask, got %+v", decTimeout)
	}
	pendingAfterTimeout, _ := st.ListPendingApprovals("agy:c1")
	if len(pendingAfterTimeout) != 0 {
		t.Fatalf("expected 0 pending approvals after timeout expiry, got %d", len(pendingAfterTimeout))
	}
}

func TestAgyStreamJSONParser(t *testing.T) {
	st := &antigravity.StreamParserState{
		SessionID: "agy-managed-1",
		TurnID:    "turn-1",
	}
	lines := []string{
		`{"type":"thinking_delta","text":"Planning..."}`,
		`{"type":"text_delta","text":"Hello "}`,
		`{"type":"text_delta","text":"world!"}`,
		`{"type":"tool_use","id":"t1","name":"read_file","input":{"path":"README.md"}}`,
		`{"type":"tool_result","tool_use_id":"t1","name":"read_file","output":"# Conduit"}`,
		`{"type":"result","subtype":"success"}`,
	}

	var events []*conduitv2.SessionEvent
	for _, l := range lines {
		evs, err := antigravity.ParseStreamJSONLine(st, []byte(l))
		if err != nil {
			t.Fatalf("parse %s: %v", l, err)
		}
		events = append(events, evs...)
	}

	var gotThinkingStart, gotMDStart, gotMDDelta, gotToolStart, gotToolDone, gotTurnDone bool
	for _, ev := range events {
		if s := ev.GetItemStarted(); s != nil {
			switch s.Item.Kind {
			case conduitv2.ItemKind_ITEM_KIND_THINKING:
				gotThinkingStart = true
			case conduitv2.ItemKind_ITEM_KIND_MARKDOWN:
				gotMDStart = true
			case conduitv2.ItemKind_ITEM_KIND_TOOL_CALL:
				gotToolStart = true
			}
		}
		if d := ev.GetItemDelta(); d != nil && d.Kind == conduitv2.ItemKind_ITEM_KIND_MARKDOWN {
			gotMDDelta = true
		}
		if c := ev.GetItemCompleted(); c != nil && c.Item.Kind == conduitv2.ItemKind_ITEM_KIND_TOOL_CALL {
			gotToolDone = true
		}
		if ev.GetTurnCompleted() != nil {
			gotTurnDone = true
		}
	}
	if !gotThinkingStart || !gotMDStart || !gotMDDelta || !gotToolStart || !gotToolDone || !gotTurnDone {
		t.Fatalf("missing expected stream-json events: think=%v mdStart=%v mdDelta=%v toolStart=%v toolDone=%v turnDone=%v",
			gotThinkingStart, gotMDStart, gotMDDelta, gotToolStart, gotToolDone, gotTurnDone)
	}
}

func TestRealTranscriptSchemaAndBackfill(t *testing.T) {
	tailer := antigravity.NewTranscriptTailer("dummy.jsonl")
	var storedBlobs int
	putBlob := func(sessionID, mimeType string, data []byte) (string, error) {
		storedBlobs++
		return "blob-123", nil
	}

	hugeOutput := string(bytes.Repeat([]byte("A"), 70*1024))
	hugeJSON, _ := json.Marshal(hugeOutput)

	lines := []string{
		`{"step_index":0,"source":"SYSTEM","type":"SYSTEM_MESSAGE","status":"DONE","created_at":"2026-12-09T09:00:00Z","content":"internal system msg"}`,
		`{"step_index":1,"source":"USER_EXPLICIT","type":"USER_INPUT","status":"DONE","created_at":"2026-12-09T09:00:01Z","content":"Inspect gateway"}`,
		`{"step_index":2,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-09T09:00:02Z","model":"gemini-4-neon","input_tokens":1000,"cache_read_tokens":200,"output_tokens":300,"thinking":"Let me check files","tool_calls":[{"name":"read_file","args":{"Path":"main.go"}}],"content":"Checking main.go"}`,
		`{"step_index":3,"source":"MODEL","type":"GENERIC","status":"DONE","created_at":"2026-12-09T09:00:03Z","content":` + string(hugeJSON) + `}`,
		`{"step_index":4,"source":"SYSTEM","type":"CHECKPOINT","status":"DONE","created_at":"2026-12-09T09:00:04Z","content":"cp"}`,
		`{"step_index":5,"source":"SYSTEM","type":"ERROR_MESSAGE","status":"DONE","created_at":"2026-12-09T09:00:05Z","content":"rate limit hit"}`,
	}

	var out []*conduitv2.SessionEvent
	for _, l := range lines {
		evs, err := antigravity.ParseTranscriptLineWithState("agy:real-1", []byte(l), tailer, putBlob)
		if err != nil {
			t.Fatalf("parse real line: %v", err)
		}
		out = append(out, evs...)
	}

	// Expected: step-1-user, step-2-thinking, step-2-tool-0, step-2-markdown, step-2-tool-0 (backfilled), step-5-error = 6 events (SYSTEM_MESSAGE and CHECKPOINT filtered)
	if len(out) != 6 {
		t.Fatalf("expected 6 events, got %d", len(out))
	}
	if out[0].ItemId != "step-1-user" || out[0].GetItemCompleted().GetItem().GetText() != "Inspect gateway" {
		t.Fatalf("unexpected user event: %+v", out[0])
	}
	if out[1].ItemId != "step-2-thinking" || out[2].ItemId != "step-2-tool-0" || out[3].ItemId != "step-2-markdown" {
		t.Fatalf("unexpected planner split ids: %s %s %s", out[1].ItemId, out[2].ItemId, out[3].ItemId)
	}
	backfilled := out[4].GetItemCompleted().GetItem().GetToolCall()
	if out[4].ItemId != "step-2-tool-0" || backfilled == nil || !backfilled.Truncated || backfilled.ResultBlobId != "blob-123" || storedBlobs != 1 {
		t.Fatalf("expected backfilled truncated tool result with blob, got %+v blobs=%d", backfilled, storedBlobs)
	}
	if out[5].ItemId != "step-5-error" || out[5].GetItemCompleted().GetItem().GetKind() != conduitv2.ItemKind_ITEM_KIND_SYSTEM_NOTICE {
		t.Fatalf("expected error notice at index 5, got %+v", out[5])
	}
	usage, model := tailer.UsageAndModel()
	if model != "gemini-4-neon" || usage.InputTokens != 1000 || usage.CachedInputTokens != 200 || usage.OutputTokens != 300 {
		t.Fatalf("unexpected usage/model: model=%s usage=%+v", model, usage)
	}
}

func TestLazyHydrationTailWindowAndDedupe(t *testing.T) {
	t.Setenv("ANTIGRAVITY_LS_ADDRESS", "")
	t.Setenv("ANTIGRAVITY_CSRF_TOKEN", "")
	t.Setenv("ANTIGRAVITY_CONVERSATION_ID", "")
	dataDir := t.TempDir()
	convID := "11111111-2222-3333-4444-555555555555"
	logDir := filepath.Join(dataDir, "brain", convID, ".system_generated", "logs")
	annDir := filepath.Join(dataDir, "annotations")
	if err := os.MkdirAll(logDir, 0o700); err != nil {
		t.Fatalf("mkdir logDir: %v", err)
	}
	if err := os.MkdirAll(annDir, 0o700); err != nil {
		t.Fatalf("mkdir annDir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(annDir, convID+".pbtxt"), []byte(`title:"Custom Annotation Title"  last_user_view_time:{seconds:1796284615}`), 0o600); err != nil {
		t.Fatalf("write pbtxt: %v", err)
	}

	// Write > 600 KiB transcript.jsonl so 512 KiB tail window triggers omission notice.
	tp := filepath.Join(logDir, "transcript.jsonl")
	var buf bytes.Buffer
	pad := string(bytes.Repeat([]byte("x"), 2000))
	for i := 0; i < 320; i++ {
		line, _ := json.Marshal(map[string]any{
			"step_index": i,
			"source":     "USER_EXPLICIT",
			"type":       "USER_INPUT",
			"status":     "DONE",
			"created_at": "2026-12-09T09:00:00Z",
			"content":    pad,
		})
		buf.Write(line)
		buf.WriteByte('\n')
	}
	if err := os.WriteFile(tp, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("write big transcript: %v", err)
	}

	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("test-host")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	agy := antigravity.New(antigravity.Config{
		DataDir:   dataDir,
		HookToken: "tok",
	})
	if err := gw.RegisterAdapter(context.Background(), agy); err != nil {
		t.Fatalf("register: %v", err)
	}

	// Startup MUST NOT parse the full transcript: head_seq must still be 0, title from pbtxt.
	sess, err := st.GetSession("agy:" + convID)
	if err != nil {
		t.Fatalf("expected discovered session agy:%s: %v", convID, err)
	}
	if sess.Title != "Custom Annotation Title" {
		t.Fatalf("expected annotation title, got %q", sess.Title)
	}
	if sess.HeadSeq != 0 {
		t.Fatalf("expected lazy startup head_seq=0, got %d", sess.HeadSeq)
	}

	// Trigger lazy hydration (simulating first AttachSession).
	if err := agy.HydrateSession(context.Background(), sess.SessionId); err != nil {
		t.Fatalf("hydrate: %v", err)
	}
	events, err := st.ListEventsAfter(sess.SessionId, 0, 500)
	if err != nil {
		t.Fatalf("list events: %v", err)
	}
	if len(events) == 0 || len(events) > 50 {
		t.Fatalf("expected ~40 hot-window events without static notice, got len=%d", len(events))
	}
	sessAfterHydrate, _ := st.GetSession(sess.SessionId)
	if !sessAfterHydrate.GetHistory().GetHasOlder() ||
		!strings.HasPrefix(sessAfterHydrate.GetHistory().GetOldestCursor(), "off:") {
		t.Fatalf("expected has_older=true and oldest_cursor in HistoryWindow, got %+v", sessAfterHydrate.GetHistory())
	}

	// Re-hydrating or receiving a Hook for the same conversation_id must dedupe cleanly and preserve head_seq & higher-priority title.
	srv := httptest.NewServer(agy.HookHandler())
	defer srv.Close()
	raw, _ := json.Marshal(map[string]any{"conversationId": convID, "workspacePaths": []string{`D:\Work`}})
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"?event=SessionStart", bytes.NewReader(raw))
	req.Header.Set(antigravity.HookTokenHeader, "tok")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("hook: %v", err)
	}
	_ = resp.Body.Close()

	sessions, _ := st.ListSessions(true, antigravity.AgentID, 50, 0)
	if len(sessions) != 1 {
		t.Fatalf("expected 1 deduplicated session, got %d", len(sessions))
	}
	if sessions[0].Title != "Custom Annotation Title" {
		t.Fatalf("hook should not overwrite higher-priority annotation title, got %q", sessions[0].Title)
	}
	if sessions[0].HeadSeq < uint64(len(events)) {
		t.Fatalf("hook upsert must not clobber head_seq: got %d want >= %d", sessions[0].HeadSeq, len(events))
	}
	if sessions[0].ReadonlyHint == "" {
		t.Fatalf("expected readonly_hint for standalone read-only session")
	}
	if !sessions[0].GetHistory().GetHasOlder() {
		t.Fatalf("hook upsert must preserve HistoryWindow (has_older), got %+v", sessions[0].GetHistory())
	}
}

func TestResolveDataDirPriority(t *testing.T) {
	t.Setenv("ANTIGRAVITY_EXECUTABLE_DATA_DIR", `C:\wrong\sidecar_data\conduit\data`)
	t.Setenv("ANTIGRAVITY_APP_DATA_DIR", `C:/Users/test/.gemini/antigravity`)
	t.Setenv("ANTIGRAVITY_GEMINI_DIR", `C:\Users\test\.gemini`)

	if got := antigravity.ResolveDataDir(`D:\explicit\dir`); got != filepath.Clean(`D:\explicit\dir`) {
		t.Fatalf("explicit priority failed: got %q", got)
	}
	if got := antigravity.ResolveDataDir(""); got != filepath.Clean(`C:/Users/test/.gemini/antigravity`) {
		t.Fatalf("APP_DATA_DIR priority failed: got %q", got)
	}
	t.Setenv("ANTIGRAVITY_APP_DATA_DIR", "")
	if got := antigravity.ResolveDataDir(""); got != filepath.Clean(`C:\Users\test\.gemini\antigravity`) {
		t.Fatalf("GEMINI_DIR fallback failed: got %q", got)
	}
}

func TestUserRequestExtractionErrorFIFOAndUTF8(t *testing.T) {
	rawPrompt := "<ADDITIONAL_METADATA>meta</ADDITIONAL_METADATA>\n<USER_SETTINGS_CHANGE>model=flash</USER_SETTINGS_CHANGE>\n<USER_REQUEST>\n  修复断线重连问题\n</USER_REQUEST>"
	if got := antigravity.ExtractUserRequestText(rawPrompt); got != "修复断线重连问题" {
		t.Fatalf("ExtractUserRequestText got %q", got)
	}

	tailer := antigravity.NewTranscriptTailer("fifo.jsonl")
	chineseBig := strings.Repeat("中文测试字符", 12000) // > 64 KiB multi-byte UTF-8
	chineseBigJSON, _ := json.Marshal(chineseBig)

	lines := []string{
		`{"step_index":1,"source":"USER_EXPLICIT","type":"USER_INPUT","status":"DONE","created_at":"2026-12-09T09:00:01Z","content":"<ADDITIONAL_METADATA>x</ADDITIONAL_METADATA><USER_REQUEST>Check two tools</USER_REQUEST>"}`,
		`{"step_index":2,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-09T09:00:02Z","tool_calls":[{"name":"tool_a","args":{"k":1}},{"name":"tool_b","args":{"k":2}}]}`,
		`{"step_index":3,"source":"MODEL","type":"GENERIC","status":"DONE","created_at":"2026-12-09T09:00:03Z","content":` + string(chineseBigJSON) + `}`,
		`{"step_index":4,"source":"MODEL","type":"GENERIC","status":"DONE","created_at":"2026-12-09T09:00:04Z","content":"result_b"}`,
		`{"step_index":5,"source":"SYSTEM","type":"ERROR_MESSAGE","status":"DONE","created_at":"2026-12-09T09:00:05Z","error":"upstream 503"}`,
	}

	var all []*conduitv2.SessionEvent
	for _, l := range lines {
		evs, err := antigravity.ParseTranscriptLineWithState("agy:fifo", []byte(l), tailer, func(sid, mime string, data []byte) (string, error) {
			return "blob-utf8", nil
		})
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		all = append(all, evs...)
	}

	// user + tool_a + tool_b + backfill(tool_a) + backfill(tool_b) + error = 6 events
	if len(all) != 6 {
		t.Fatalf("expected 6 events, got %d", len(all))
	}
	if all[0].GetItemCompleted().GetItem().GetText() != "Check two tools" {
		t.Fatalf("expected stripped USER_REQUEST, got %q", all[0].GetItemCompleted().GetItem().GetText())
	}
	tcA := all[3].GetItemCompleted().GetItem().GetToolCall()
	if all[3].ItemId != "step-2-tool-0" || tcA.ToolName != "tool_a" || !tcA.Truncated || !utf8.ValidString(tcA.ResultPreview) {
		t.Fatalf("FIFO tool_a backfill or UTF-8 truncation failed: id=%s tc=%+v validUTF8=%v", all[3].ItemId, tcA, utf8.ValidString(tcA.ResultPreview))
	}
	tcB := all[4].GetItemCompleted().GetItem().GetToolCall()
	if all[4].ItemId != "step-2-tool-1" || tcB.ToolName != "tool_b" || tcB.ResultPreview != "result_b" {
		t.Fatalf("FIFO tool_b backfill failed: id=%s tc=%+v", all[4].ItemId, tcB)
	}
	if all[5].GetItemCompleted().GetItem().GetText() != "upstream 503" {
		t.Fatalf("ERROR_MESSAGE error field fallback failed: got %q", all[5].GetItemCompleted().GetItem().GetText())
	}
}

func TestProjectsJSONParsing(t *testing.T) {
	p1, ok := antigravity.ParseProjectJSON("tools", []byte(`{"id":"tools","name":"tools","projectResources":{"resources":[{"folderUri":"file:///d%3A/Projects/tools"}]}}`))
	if !ok || p1.Name != "tools" || p1.IsBackground || !strings.Contains(strings.ToLower(p1.WorkspacePath), "projects") {
		t.Fatalf("workspace project parse failed: %+v ok=%v", p1, ok)
	}
	p2, ok := antigravity.ParseProjectJSON("virtual", []byte(`{"id":"virtual","name":"近期维护项目","projectResources":{}}`))
	if !ok || p2.Name != "近期维护项目" || p2.WorkspacePath != "" || p2.IsBackground {
		t.Fatalf("virtual project parse failed: %+v ok=%v", p2, ok)
	}
	p3, ok := antigravity.ParseProjectJSON("conduit", []byte(`{"id":"conduit","name":"Conduit","sidecar":{"sidecarId":"conduit"}}`))
	if !ok || !p3.IsBackground {
		t.Fatalf("background sidecar project parse failed: %+v ok=%v", p3, ok)
	}
}

func TestOutsideOfProjectFilteredFromMetadata(t *testing.T) {
	lsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"conversations": []map[string]any{
				{
					"id": "conv-outside",
					"metadata": map[string]any{
						"projectId":  "outside-of-project",
						"createTime": "2026-12-09T09:00:00Z",
					},
					"annotations": map[string]any{
						"title":  "Standalone Pinned Chat",
						"pinned": true,
					},
					"state": map[string]any{
						"runState":   "RUN_STATE_IDLE",
						"updateTime": "2026-12-09T09:05:00Z",
					},
				},
			},
		})
	}))
	defer lsSrv.Close()

	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("test-host")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	agy := antigravity.New(antigravity.Config{
		LSAddress: lsSrv.URL,
		CSRFToken: "test-csrf",
		DataDir:   t.TempDir(),
		ConfigDir: t.TempDir(),
	})
	if err := gw.RegisterAdapter(context.Background(), agy); err != nil {
		t.Fatalf("register: %v", err)
	}

	sess, err := st.GetSession("agy:conv-outside")
	if err != nil {
		t.Fatalf("get session: %v", err)
	}
	if !sess.Pinned {
		t.Fatalf("expected pinned=true")
	}
	if sess.GetProject().GetProjectId() != "" || sess.GetProject().GetProjectName() != "" {
		t.Fatalf("outside-of-project must be stripped from ProjectRef, got %+v", sess.GetProject())
	}
}

func TestConcurrentHydrateRestartCursorAndReversePagination(t *testing.T) {
	t.Setenv("ANTIGRAVITY_LS_ADDRESS", "")
	t.Setenv("ANTIGRAVITY_CSRF_TOKEN", "")
	t.Setenv("ANTIGRAVITY_CONVERSATION_ID", "")

	dataDir := t.TempDir()
	convID := "22222222-3333-4444-5555-666666666666"
	logDir := filepath.Join(dataDir, "brain", convID, ".system_generated", "logs")
	if err := os.MkdirAll(logDir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	// Build 30 turns (each: USER_INPUT + PLANNER_RESPONSE with tool_call + GENERIC) = 90 JSONL lines > 40 hot window.
	tp := filepath.Join(logDir, "transcript.jsonl")
	var buf bytes.Buffer
	step := 0
	for turn := 0; turn < 30; turn++ {
		u, _ := json.Marshal(map[string]any{
			"step_index": step, "source": "USER_EXPLICIT", "type": "USER_INPUT", "status": "DONE",
			"created_at": "2026-12-09T09:00:00Z", "content": "<USER_REQUEST>Turn " + strings.Repeat("u", 200) + "</USER_REQUEST>",
		})
		step++
		buf.Write(u)
		buf.WriteByte('\n')

		p, _ := json.Marshal(map[string]any{
			"step_index": step, "source": "MODEL", "type": "PLANNER_RESPONSE", "status": "DONE",
			"created_at": "2026-12-09T09:00:01Z",
			"tool_calls": []map[string]any{{"name": "run_cmd", "args": map[string]any{"turn": turn}}},
			"content":    "Reply " + strings.Repeat("r", 200),
		})
		step++
		buf.Write(p)
		buf.WriteByte('\n')

		g, _ := json.Marshal(map[string]any{
			"step_index": step, "source": "MODEL", "type": "GENERIC", "status": "DONE",
			"created_at": "2026-12-09T09:00:02Z", "content": "Output " + strings.Repeat("o", 200),
		})
		step++
		buf.Write(g)
		buf.WriteByte('\n')
	}
	if err := os.WriteFile(tp, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("write transcript: %v", err)
	}

	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("test-host")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	agy := antigravity.New(antigravity.Config{DataDir: dataDir, HookToken: "tok"})
	if err := gw.RegisterAdapter(context.Background(), agy); err != nil {
		t.Fatalf("register: %v", err)
	}

	sid := "agy:" + convID
	// Simulate legacy polluted head_seq=1 (SessionStateChanged only, 0 items).
	_ = gw.UpdateSessionStatus(sid, conduitv2.SessionStatus_SESSION_STATUS_RUNNING, "legacy")

	// 5 concurrent HydrateSession calls MUST serialize cleanly with 0 duplicates.
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = agy.HydrateSession(context.Background(), sid)
		}()
	}
	wg.Wait()

	evs1, _ := st.ListEventsAfter(sid, 0, 500)
	if len(evs1) < 20 {
		t.Fatalf("expected hydrated hot window events, got %d", len(evs1))
	}

	// Simulate gateway restart with a brand-new Adapter sharing the same SQLite store -> MUST NOT duplicate events.
	agy2 := antigravity.New(antigravity.Config{DataDir: dataDir, HookToken: "tok"})
	_ = gw.RegisterAdapter(context.Background(), agy2)
	_ = agy2.HydrateSession(context.Background(), sid)
	evs2, _ := st.ListEventsAfter(sid, 0, 500)
	if len(evs2) != len(evs1) {
		t.Fatalf("restart hydration duplicated events: before=%d after=%d", len(evs1), len(evs2))
	}

	// Walk backwards using first-class FetchHistoryPage RPC via core.Gateway.HandleCommand!
	sess, _ := st.GetSession(sid)
	cursor := sess.GetHistory().GetOldestCursor()
	if cursor == "" || cursor == "off:0" {
		t.Fatalf("expected non-zero oldest_cursor, got %q", cursor)
	}

	totalColdItems := 0
	for pages := 0; pages < 10; pages++ {
		res := gw.HandleCommand(context.Background(), nil, &conduitv2.Command{
			CmdId: "hist-page",
			Body: &conduitv2.Command_FetchHistoryPage{
				FetchHistoryPage: &conduitv2.FetchHistoryPageRequest{
					SessionId:    sid,
					BeforeCursor: cursor,
					Limit:        15,
				},
			},
		})
		if res == nil || !res.Ok {
			t.Fatalf("FetchHistoryPage failed: %+v", res)
		}
		pageResp := res.GetFetchHistoryPage()
		for _, item := range pageResp.Items {
			if item.LastSeq != 0 {
				t.Fatalf("cold history item must have last_seq=0, got %d", item.LastSeq)
			}
			totalColdItems++
		}
		if pageResp.NextCursor == cursor {
			t.Fatalf("cursor did not strictly decrease: %s", cursor)
		}
		cursor = pageResp.NextCursor
		if !pageResp.HasMore {
			break
		}
	}
	if totalColdItems < 30 || cursor != "off:0" {
		t.Fatalf("expected full reverse pagination to off:0, got items=%d finalCursor=%s", totalColdItems, cursor)
	}
}

func TestHydrateReentryImmediateCatchup(t *testing.T) {
	t.Setenv("ANTIGRAVITY_LS_ADDRESS", "")
	t.Setenv("ANTIGRAVITY_CSRF_TOKEN", "")
	t.Setenv("ANTIGRAVITY_CONVERSATION_ID", "")

	dataDir := t.TempDir()
	convID := "33333333-4444-5555-6666-777777777777"
	logDir := filepath.Join(dataDir, "brain", convID, ".system_generated", "logs")
	_ = os.MkdirAll(logDir, 0o700)
	tp := filepath.Join(logDir, "transcript.jsonl")

	line1 := `{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","status":"DONE","created_at":"2026-12-09T09:00:00Z","content":"<USER_REQUEST>First</USER_REQUEST>"}` + "\n"
	_ = os.WriteFile(tp, []byte(line1), 0o600)

	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("test-host")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	agy := antigravity.New(antigravity.Config{DataDir: dataDir})
	_ = gw.RegisterAdapter(context.Background(), agy)

	sid := "agy:" + convID
	_ = agy.HydrateSession(context.Background(), sid)
	s1, _ := st.GetSession(sid)
	if s1.HeadSeq != 1 {
		t.Fatalf("expected initial head_seq=1, got %d", s1.HeadSeq)
	}

	// Append a new reply while user is detached from detail page.
	f, _ := os.OpenFile(tp, os.O_APPEND|os.O_WRONLY, 0o600)
	_, _ = f.WriteString(`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-09T09:00:05Z","content":"Latest reply!"}` + "\n")
	_ = f.Close()

	// Second HydrateSession MUST immediately catch up without waiting for watcher tick.
	_ = agy.HydrateSession(context.Background(), sid)
	s2, _ := st.GetSession(sid)
	if s2.HeadSeq != 2 {
		t.Fatalf("expected immediate re-entry catchup head_seq=2, got %d", s2.HeadSeq)
	}
}

func TestSessionManagementUpdateDeleteOrphanAndDismissed(t *testing.T) {
	var updateCalls, deleteCalls int
	lsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/ListConversations"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"conversations": []map[string]any{
					{
						"id":          "conv-remote",
						"annotations": map[string]any{"title": "Old Title", "pinned": false},
						"state":       map[string]any{"runState": "RUN_STATE_IDLE"},
					},
					{
						"id":          "conv-local-dismiss",
						"annotations": map[string]any{"title": "Dismiss Me"},
						"state":       map[string]any{"runState": "RUN_STATE_IDLE"},
					},
				},
			})
		case strings.HasSuffix(r.URL.Path, "/UpdateConversation"):
			updateCalls++
			_ = json.NewEncoder(w).Encode(map[string]any{"conversation": map[string]any{"id": "conv-remote"}})
		case strings.HasSuffix(r.URL.Path, "/DeleteConversation"):
			deleteCalls++
			_ = json.NewEncoder(w).Encode(map[string]any{})
		}
	}))
	defer lsSrv.Close()

	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("test-host")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	agy := antigravity.New(antigravity.Config{
		LSAddress: lsSrv.URL,
		CSRFToken: "csrf",
		DataDir:   t.TempDir(),
		ConfigDir: t.TempDir(),
	})
	_ = gw.RegisterAdapter(context.Background(), agy)

	// 1. UpdateSession (rename + pin + archive)
	newTitle := "Renamed Chat"
	newPinned := true
	newArchived := true
	res := gw.HandleCommand(context.Background(), nil, &conduitv2.Command{
		CmdId: "upd-1",
		Body: &conduitv2.Command_UpdateSession{
			UpdateSession: &conduitv2.UpdateSessionRequest{
				SessionId: "agy:conv-remote",
				Title:     &newTitle,
				Pinned:    &newPinned,
				Archived:  &newArchived,
			},
		},
	})
	if res == nil || !res.Ok || updateCalls != 1 {
		t.Fatalf("update failed: res=%+v updateCalls=%d", res, updateCalls)
	}
	updated := res.GetUpdateSession().GetSession()
	if updated.Title != "Renamed Chat" || !updated.Pinned || !updated.Archived {
		t.Fatalf("unexpected updated session: %+v", updated)
	}

	// 2. Remote delete
	delRes := gw.HandleCommand(context.Background(), nil, &conduitv2.Command{
		CmdId: "del-1",
		Body: &conduitv2.Command_DeleteSession{
			DeleteSession: &conduitv2.DeleteSessionRequest{
				SessionId: "agy:conv-remote",
				LocalOnly: false,
			},
		},
	})
	if delRes == nil || !delRes.Ok || deleteCalls != 1 {
		t.Fatalf("remote delete failed: res=%+v deleteCalls=%d", delRes, deleteCalls)
	}
	if _, err := st.GetSession("agy:conv-remote"); err != store.ErrNotFound {
		t.Fatalf("expected cascade delete of agy:conv-remote, got err=%v", err)
	}

	// 3. Local-only delete writes tombstone so re-discovery NEVER resurrects it!
	locDel := gw.HandleCommand(context.Background(), nil, &conduitv2.Command{
		CmdId: "del-2",
		Body: &conduitv2.Command_DeleteSession{
			DeleteSession: &conduitv2.DeleteSessionRequest{
				SessionId: "agy:conv-local-dismiss",
				LocalOnly: true,
			},
		},
	})
	if locDel == nil || !locDel.Ok || !st.IsSessionDismissed("agy:conv-local-dismiss") {
		t.Fatalf("local delete should mark dismissed: res=%+v", locDel)
	}
	// Re-discover on simulated restart -> must remain absent.
	agyRestart := antigravity.New(antigravity.Config{
		LSAddress: lsSrv.URL,
		CSRFToken: "csrf",
		DataDir:   t.TempDir(),
		ConfigDir: t.TempDir(),
	})
	_ = gw.RegisterAdapter(context.Background(), agyRestart)
	if _, err := st.GetSession("agy:conv-local-dismiss"); err != store.ErrNotFound {
		t.Fatalf("dismissed session resurrected after restart!")
	}

	// 4. Orphan fallback delete (session whose adapter is not registered)
	_ = st.UpsertSession(&conduitv2.Session{
		SessionId: "agy-managed-orphan",
		AgentId:   "non-existent-adapter",
		Title:     "Zombie Error Session",
		Activity:  &conduitv2.ActivityState{Status: conduitv2.SessionStatus_SESSION_STATUS_ERROR},
	})
	orphDel := gw.HandleCommand(context.Background(), nil, &conduitv2.Command{
		CmdId: "del-3",
		Body: &conduitv2.Command_DeleteSession{
			DeleteSession: &conduitv2.DeleteSessionRequest{
				SessionId: "agy-managed-orphan",
			},
		},
	})
	if orphDel == nil || !orphDel.Ok {
		t.Fatalf("orphan delete failed: %+v", orphDel)
	}
	if _, err := st.GetSession("agy-managed-orphan"); err != store.ErrNotFound {
		t.Fatalf("orphan session still in DB after cascade delete")
	}
}

func TestRemoteDeleteFailurePreservesInMemoryState(t *testing.T) {
	failFirst := true
	deleteAttempts := 0
	lsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/ListConversations"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"conversations": []map[string]any{{
					"id":          "conv-flaky",
					"annotations": map[string]any{"title": "Flaky Delete"},
					"state":       map[string]any{"runState": "RUN_STATE_IDLE"},
				}},
			})
		case strings.HasSuffix(r.URL.Path, "/DeleteConversation"):
			deleteAttempts++
			if failFirst {
				failFirst = false
				http.Error(w, "temporary 503", http.StatusServiceUnavailable)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{})
		}
	}))
	defer lsSrv.Close()

	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("test-host")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	agy := antigravity.New(antigravity.Config{
		LSAddress: lsSrv.URL,
		CSRFToken: "csrf",
		DataDir:   t.TempDir(),
		ConfigDir: t.TempDir(),
	})
	_ = gw.RegisterAdapter(context.Background(), agy)

	// First delete fails remotely -> must fail AND keep session intact in DB + adapter memory.
	res1 := gw.HandleCommand(context.Background(), nil, &conduitv2.Command{
		CmdId: "del-fail-1",
		Body: &conduitv2.Command_DeleteSession{
			DeleteSession: &conduitv2.DeleteSessionRequest{
				SessionId: "agy:conv-flaky",
			},
		},
	})
	if res1 == nil || res1.Ok {
		t.Fatalf("expected first delete to fail on 503, got %+v", res1)
	}
	if _, err := st.GetSession("agy:conv-flaky"); err != nil {
		t.Fatalf("session should still exist in DB after failed remote delete: %v", err)
	}

	// Second delete retry MUST still call remote DeleteConversation (not orphan branch) and succeed.
	res2 := gw.HandleCommand(context.Background(), nil, &conduitv2.Command{
		CmdId: "del-retry-2",
		Body: &conduitv2.Command_DeleteSession{
			DeleteSession: &conduitv2.DeleteSessionRequest{
				SessionId: "agy:conv-flaky",
			},
		},
	})
	if res2 == nil || !res2.Ok || deleteAttempts != 2 {
		t.Fatalf("retry delete should hit remote DeleteConversation again and succeed: res=%+v attempts=%d", res2, deleteAttempts)
	}
}

func TestPreferFullTranscriptAndPathSwitchMigration(t *testing.T) {
	t.Setenv("ANTIGRAVITY_LS_ADDRESS", "")
	t.Setenv("ANTIGRAVITY_CSRF_TOKEN", "")
	t.Setenv("ANTIGRAVITY_CONVERSATION_ID", "")

	dataDir := t.TempDir()
	convID := "44444444-5555-6666-7777-888888888888"
	logDir := filepath.Join(dataDir, "brain", convID, ".system_generated", "logs")
	_ = os.MkdirAll(logDir, 0o700)
	_ = os.MkdirAll(filepath.Join(dataDir, "annotations"), 0o700)
	_ = os.WriteFile(filepath.Join(dataDir, "annotations", convID+".pbtxt"), []byte(`title:"Migration Test"`), 0o600)
	compactPath := filepath.Join(logDir, "transcript.jsonl")
	fullPath := filepath.Join(logDir, "transcript_full.jsonl")

	_ = os.WriteFile(compactPath, []byte(`{"step_index":0,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-09T09:00:00Z","content":"<truncated 500 bytes>"}`+"\n"), 0o600)

	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("test-host")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	agy := antigravity.New(antigravity.Config{DataDir: dataDir})
	_ = gw.RegisterAdapter(context.Background(), agy)

	sid := "agy:" + convID
	_ = agy.HydrateSession(context.Background(), sid)
	savedPath, _, _, ok := gw.GetTranscriptCursor(sid)
	if !ok || !strings.EqualFold(filepath.Base(savedPath), "transcript.jsonl") {
		t.Fatalf("expected initial cursor on transcript.jsonl, got %q ok=%v", savedPath, ok)
	}

	// Now transcript_full.jsonl appears in the same directory.
	_ = os.WriteFile(fullPath, []byte(`{"step_index":0,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-09T09:00:00Z","content":"Complete untruncated content"}`+"\n"), 0o600)
	if got := antigravity.PreferFullTranscriptPath(compactPath); !strings.EqualFold(filepath.Base(got), "transcript_full.jsonl") {
		t.Fatalf("PreferFullTranscriptPath failed: got %q", got)
	}

	// Next HydrateSession MUST detect path switch, reset events, and re-hydrate from transcript_full.jsonl.
	_ = agy.HydrateSession(context.Background(), sid)
	newPath, _, _, ok := gw.GetTranscriptCursor(sid)
	if !ok || !strings.EqualFold(filepath.Base(newPath), "transcript_full.jsonl") {
		t.Fatalf("expected migrated cursor on transcript_full.jsonl, got %q", newPath)
	}
	evs, _ := st.ListEventsAfter(sid, 0, 10)
	if len(evs) != 1 || evs[0].GetItemCompleted().GetItem().GetText() != "Complete untruncated content" {
		t.Fatalf("expected migrated full content, got %+v", evs)
	}
}

func TestSubagentAggregationAndUpdateFocusActivity(t *testing.T) {
	nowStr := time.Now().UTC().Format(time.RFC3339)
	lsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if parentID, _ := body["parentConversationId"].(string); parentID == "conv-parent" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"conversations": []map[string]any{
					{"id": "child-1", "state": map[string]any{"runState": "RUN_STATE_RUNNING"}},
					{"id": "child-2", "state": map[string]any{"runState": "RUN_STATE_RUNNING"}},
					{"id": "child-3", "state": map[string]any{"runState": "RUN_STATE_IDLE"}},
				},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"conversations": []map[string]any{
				{
					"id":          "conv-parent",
					"annotations": map[string]any{"title": "Swarm Coordinator"},
					"state":       map[string]any{"runState": "RUN_STATE_IDLE", "updateTime": nowStr},
				},
			},
		})
	}))
	defer lsSrv.Close()

	dataDir := t.TempDir()
	logDir := filepath.Join(dataDir, "brain", "conv-parent", ".system_generated", "logs")
	_ = os.MkdirAll(logDir, 0o700)
	tp := filepath.Join(logDir, "transcript_full.jsonl")
	_ = os.WriteFile(tp, []byte(`{"step_index":0,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-09T09:00:00Z","tool_calls":[{"name":"update_focus","args":{"focus":"正在审阅架构设计"}}]}`+"\n"), 0o600)

	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("test-host")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	agy := antigravity.New(antigravity.Config{
		LSAddress: lsSrv.URL,
		CSRFToken: "csrf",
		DataDir:   dataDir,
		ConfigDir: t.TempDir(),
	})
	_ = gw.RegisterAdapter(context.Background(), agy)

	sess, err := st.GetSession("agy:conv-parent")
	if err != nil {
		t.Fatalf("get session: %v", err)
	}
	if sess.GetActivity().GetStatus() != conduitv2.SessionStatus_SESSION_STATUS_RUNNING {
		t.Fatalf("expected RUNNING due to 2 running subagents, got %v", sess.GetActivity().GetStatus())
	}
	if sess.GetActivity().GetLabel() != "等待子代理执行 (2)" || sess.GetActivity().GetActiveSubagents() != 2 {
		t.Fatalf("expected subagent activity metadata, got %+v", sess.GetActivity())
	}

	// Hydrating transcript with update_focus updates activity_label in SQLite.
	_ = agy.HydrateSession(context.Background(), "agy:conv-parent")
	sess2, _ := st.GetSession("agy:conv-parent")
	if sess2.GetActivity().GetLabel() != "正在审阅架构设计" {
		t.Fatalf("expected update_focus activity_label, got %+v", sess2.GetActivity())
	}
}

func TestHooksJSONSchemaAndNonPreToolUseEmptyResponse(t *testing.T) {
	// 1. Validate integrations/antigravity-plugin/hooks.json conforms to hooks.md schema.
	hooksPath := filepath.Join("..", "..", "..", "..", "integrations", "antigravity-plugin", "hooks.json")
	raw, err := os.ReadFile(hooksPath)
	if err != nil {
		t.Fatalf("read hooks.json: %v", err)
	}
	var parsed map[string]map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("parse hooks.json: %v", err)
	}
	bridge, ok := parsed["conduit-bridge"]
	if !ok || bridge["enabled"] != true {
		t.Fatalf("expected enabled conduit-bridge block, got %+v", parsed)
	}
	gate, ok := parsed["conduit-approval-gate"]
	if !ok || gate["enabled"] != false {
		t.Fatalf("expected disabled conduit-approval-gate block, got %+v", parsed)
	}

	// 2. Verify non-PreToolUse hook responses are strictly "{}" and update activity_label/status properly.
	t.Setenv("ANTIGRAVITY_LS_ADDRESS", "")
	t.Setenv("ANTIGRAVITY_CSRF_TOKEN", "")
	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("test-host")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	dataDir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dataDir, "annotations"), 0o700)
	_ = os.WriteFile(filepath.Join(dataDir, "annotations", "hk1.pbtxt"), []byte(`title:"Hook Test"`), 0o600)
	agy := antigravity.New(antigravity.Config{HookToken: "htok", DataDir: dataDir})
	_ = gw.RegisterAdapter(context.Background(), agy)

	srv := httptest.NewServer(agy.HookHandler())
	defer srv.Close()

	callHook := func(event string, body map[string]any) string {
		b, _ := json.Marshal(body)
		req, _ := http.NewRequest(http.MethodPost, srv.URL+"?event="+event, bytes.NewReader(b))
		req.Header.Set(antigravity.HookTokenHeader, "htok")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("callHook %s: %v", event, err)
		}
		defer resp.Body.Close()
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(resp.Body)
		return strings.TrimSpace(buf.String())
	}

	if out := callHook("PreInvocation", map[string]any{"conversationId": "hk1"}); out != "{}" {
		t.Fatalf("PreInvocation must return {}, got %q", out)
	}
	s1, _ := st.GetSession("agy:hk1")
	if s1.GetActivity().GetStatus() != conduitv2.SessionStatus_SESSION_STATUS_RUNNING || s1.GetActivity().GetLabel() != "正在思考..." {
		t.Fatalf("PreInvocation state mismatch: %+v", s1.GetActivity())
	}

	if out := callHook("Stop", map[string]any{"conversationId": "hk1", "fullyIdle": false}); out != "{}" {
		t.Fatalf("Stop(false) must return {}, got %q", out)
	}
	s2, _ := st.GetSession("agy:hk1")
	if s2.GetActivity().GetStatus() != conduitv2.SessionStatus_SESSION_STATUS_RUNNING || s2.GetActivity().GetLabel() != "等待后台任务/子代理..." {
		t.Fatalf("Stop(fullyIdle=false) must stay RUNNING, got %+v", s2.GetActivity())
	}

	if out := callHook("Stop", map[string]any{"conversationId": "hk1", "fullyIdle": true}); out != "{}" {
		t.Fatalf("Stop(true) must return {}, got %q", out)
	}
	s3, _ := st.GetSession("agy:hk1")
	if s3.GetActivity().GetStatus() != conduitv2.SessionStatus_SESSION_STATUS_IDLE || s3.GetActivity().GetLabel() != "" {
		t.Fatalf("Stop(fullyIdle=true) must be IDLE without activity_label, got %+v", s3.GetActivity())
	}
}

func TestPruneStaleSessionsSafeGuards(t *testing.T) {
	// Case A: incomplete pagination (complete == false after 10 pages) STILL verifies up to 50 non-whitelisted rows:
	// preserves valid top-level conversations beyond 1,000, prunes confirmed subagent & 404, and caps calls at 50.
	var getConvCount int
	incompleteSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/ListConversations"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"conversations": []map[string]any{{"id": "top-1", "state": map[string]any{"runState": "RUN_STATE_IDLE"}}},
				"nextPageToken": "more-pages",
			})
		case strings.HasSuffix(r.URL.Path, "/GetConversation"):
			getConvCount++
			var req struct {
				ConversationID string `json:"conversationId"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			switch req.ConversationID {
			case "sub-beyond-cap":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"id":       req.ConversationID,
					"metadata": map[string]any{"parentConversationId": "top-1"},
				})
			case "ghost-beyond-cap":
				http.Error(w, `{"code":"not_found"}`, http.StatusNotFound)
			default:
				_ = json.NewEncoder(w).Encode(map[string]any{
					"id":          req.ConversationID,
					"annotations": map[string]any{"title": "Valid Old Top"},
				})
			}
		}
	}))
	defer incompleteSrv.Close()

	stA, _ := store.Open(":memory:")
	defer stA.Close()
	// Insert 3 targeted rows with newer timestamps so they are checked first, plus 55 extra rows to test the 50-row cap.
	baseTs := time.Now().UnixMilli()
	_ = stA.UpsertSession(&conduitv2.Session{SessionId: "agy:keep-valid-top", AgentId: antigravity.AgentID, NativeId: "keep-valid-top", Title: "Valid", UpdatedAtMs: baseTs + 300})
	_ = stA.UpsertSession(&conduitv2.Session{SessionId: "agy:sub-beyond-cap", AgentId: antigravity.AgentID, NativeId: "sub-beyond-cap", HeadSeq: 0, UpdatedAtMs: baseTs + 200})
	_ = stA.UpsertSession(&conduitv2.Session{SessionId: "agy:ghost-beyond-cap", AgentId: antigravity.AgentID, NativeId: "ghost-beyond-cap", UpdatedAtMs: baseTs + 100})
	for i := 0; i < 55; i++ {
		id := "extra-" + string(rune('a'+(i%26))) + "-" + time.Duration(i).String()
		_ = stA.UpsertSession(&conduitv2.Session{SessionId: "agy:" + id, AgentId: antigravity.AgentID, NativeId: id, UpdatedAtMs: baseTs - int64(i)})
	}
	hostA, _ := stA.GetOrCreateHostIdentity("h")
	gwA := core.NewGateway(stA, hostA, 10*time.Millisecond)
	agyA := antigravity.New(antigravity.Config{LSAddress: incompleteSrv.URL, CSRFToken: "c", DataDir: t.TempDir(), ConfigDir: t.TempDir()})
	_ = gwA.RegisterAdapter(context.Background(), agyA)

	if _, err := stA.GetSession("agy:keep-valid-top"); err != nil {
		t.Fatalf("valid top-level session beyond 1,000 cap must be preserved: %v", err)
	}
	if _, err := stA.GetSession("agy:sub-beyond-cap"); err != store.ErrNotFound {
		t.Fatalf("confirmed empty subagent must be pruned even when complete==false, err=%v", err)
	}
	if _, err := stA.GetSession("agy:ghost-beyond-cap"); err != store.ErrNotFound {
		t.Fatalf("confirmed 404 ghost must be pruned even when complete==false, err=%v", err)
	}
	if getConvCount != 50 {
		t.Fatalf("expected GetConversation capped at 50 per pass, got %d", getConvCount)
	}

	// Case B: complete pagination -> verify empty subagent deleted, subagent with history backfilled, 404 deleted, 500 preserved.
	fullSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/ListConversations"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"conversations": []map[string]any{{"id": "top-1", "annotations": map[string]any{"title": "Top 1"}, "state": map[string]any{"runState": "RUN_STATE_IDLE"}}},
			})
		case strings.HasSuffix(r.URL.Path, "/GetConversation"):
			var req struct {
				ConversationID string `json:"conversationId"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			switch req.ConversationID {
			case "sub-empty", "sub-with-history":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"id":       req.ConversationID,
					"metadata": map[string]any{"parentConversationId": "top-1", "rootConversationId": "top-1"},
				})
			case "ghost-404":
				http.Error(w, `{"code":"not_found"}`, http.StatusNotFound)
			case "flaky-500":
				http.Error(w, "internal error", http.StatusInternalServerError)
			}
		}
	}))
	defer fullSrv.Close()

	stB, _ := store.Open(":memory:")
	defer stB.Close()
	_ = stB.UpsertSession(&conduitv2.Session{SessionId: "agy:sub-empty", AgentId: antigravity.AgentID, NativeId: "sub-empty", HeadSeq: 0})
	_ = stB.UpsertSession(&conduitv2.Session{SessionId: "agy:sub-with-history", AgentId: antigravity.AgentID, NativeId: "sub-with-history", HeadSeq: 5})
	_ = stB.UpsertSession(&conduitv2.Session{SessionId: "agy:ghost-404", AgentId: antigravity.AgentID, NativeId: "ghost-404"})
	_ = stB.UpsertSession(&conduitv2.Session{SessionId: "agy:flaky-500", AgentId: antigravity.AgentID, NativeId: "flaky-500"})

	hostB, _ := stB.GetOrCreateHostIdentity("h")
	gwB := core.NewGateway(stB, hostB, 10*time.Millisecond)
	agyB := antigravity.New(antigravity.Config{LSAddress: fullSrv.URL, CSRFToken: "c", DataDir: t.TempDir(), ConfigDir: t.TempDir()})
	_ = gwB.RegisterAdapter(context.Background(), agyB)

	if _, err := stB.GetSession("agy:sub-empty"); err != store.ErrNotFound {
		t.Fatalf("empty subagent should be pruned, err=%v", err)
	}
	if stB.IsSessionDismissed("agy:sub-empty") {
		t.Fatalf("pruned subagent must not write dismissed tombstone")
	}
	subHist, err := stB.GetSession("agy:sub-with-history")
	if err != nil || subHist.GetCollaboration().GetParentSessionId() != "agy:top-1" {
		t.Fatalf("subagent with history should be kept with backfilled parent_session_id, got sess=%+v err=%v", subHist, err)
	}
	if _, err := stB.GetSession("agy:ghost-404"); err != store.ErrNotFound {
		t.Fatalf("404 ghost should be pruned, err=%v", err)
	}
	if _, err := stB.GetSession("agy:flaky-500"); err != nil {
		t.Fatalf("500 transient error session MUST be preserved: %v", err)
	}
}

func TestHooksSubagentParentCacheAndTimeoutGuard(t *testing.T) {
	var getConvCalls int
	lsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/ListConversations"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"conversations": []map[string]any{{
					"id":          "top-parent",
					"annotations": map[string]any{"title": "Top Parent"},
					"state":       map[string]any{"runState": "RUN_STATE_IDLE"},
				}},
			})
		case strings.HasSuffix(r.URL.Path, "/GetConversation"):
			var req struct {
				ConversationID string `json:"conversationId"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			if req.ConversationID == "child-sub" {
				getConvCalls++
				_ = json.NewEncoder(w).Encode(map[string]any{
					"id":       "child-sub",
					"metadata": map[string]any{"parentConversationId": "top-parent"},
				})
				return
			}
			if req.ConversationID == "slow-unknown" {
				time.Sleep(550 * time.Millisecond)
				_ = json.NewEncoder(w).Encode(map[string]any{"id": "slow-unknown"})
				return
			}
		}
	}))
	defer lsSrv.Close()

	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	agy := antigravity.New(antigravity.Config{
		LSAddress: lsSrv.URL,
		CSRFToken: "c",
		HookToken: "htok",
		DataDir:   t.TempDir(),
		ConfigDir: t.TempDir(),
	})
	_ = gw.RegisterAdapter(context.Background(), agy)

	hookSrv := httptest.NewServer(agy.HookHandler())
	defer hookSrv.Close()

	postHook := func(event, convID string) {
		b, _ := json.Marshal(map[string]any{"conversationId": convID})
		req, _ := http.NewRequest(http.MethodPost, hookSrv.URL+"?event="+event, bytes.NewReader(b))
		req.Header.Set(antigravity.HookTokenHeader, "htok")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("postHook: %v", err)
		}
		_ = resp.Body.Close()
	}

	// Subagent hook twice -> 1st hits GetConversation, 2nd hits parentCache; NEVER creates agy:child-sub; updates parent to RUNNING!
	postHook("PreInvocation", "child-sub")
	postHook("PostToolUse", "child-sub")

	if getConvCalls != 1 {
		t.Fatalf("expected parentCache hit on second hook (1 GetConversation call), got %d", getConvCalls)
	}
	if _, err := st.GetSession("agy:child-sub"); err != store.ErrNotFound {
		t.Fatalf("subagent hook must NOT create top-level session agy:child-sub")
	}
	parent, _ := st.GetSession("agy:top-parent")
	if parent.GetActivity().GetStatus() != conduitv2.SessionStatus_SESSION_STATUS_RUNNING || parent.GetActivity().GetLabel() != "等待子代理执行..." {
		t.Fatalf("expected parent linked to RUNNING + 等待子代理执行..., got %+v", parent.GetActivity())
	}

	// Timed-out unknown conversation (>400ms) -> MUST NOT create a top-level shell!
	postHook("PreInvocation", "slow-unknown")
	if _, err := st.GetSession("agy:slow-unknown"); err != store.ErrNotFound {
		t.Fatalf("timed-out unknown hook must NOT blindly create top-level shell")
	}
}

func TestStandaloneScanFiltersSubagentDirs(t *testing.T) {
	dataDir := t.TempDir()
	brainDir := filepath.Join(dataDir, "brain")
	annDir := filepath.Join(dataDir, "annotations")
	_ = os.MkdirAll(annDir, 0o700)

	// 1. Real top-level conversation (has USER_INPUT in first 32 KiB)
	topLogs := filepath.Join(brainDir, "real-top", ".system_generated", "logs")
	_ = os.MkdirAll(topLogs, 0o700)
	_ = os.WriteFile(filepath.Join(topLogs, "transcript.jsonl"), []byte(`{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","content":"<USER_REQUEST>Hello</USER_REQUEST>"}`+"\n"), 0o600)

	// 2. Subagent conversation (no annotations/*.pbtxt AND no USER_INPUT)
	subLogs := filepath.Join(brainDir, "sub-worker", ".system_generated", "logs")
	_ = os.MkdirAll(subLogs, 0o700)
	_ = os.WriteFile(filepath.Join(subLogs, "transcript.jsonl"), []byte(`{"step_index":0,"source":"SYSTEM","type":"SYSTEM_MESSAGE","content":"brief"}`+"\n"+`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","content":"working"}`+"\n"), 0o600)

	found := antigravity.ScanLocalBrainSessions(brainDir, annDir, 50)
	if len(found) != 1 || found[0].ConvID != "real-top" {
		t.Fatalf("expected only real-top discovered, got %+v", found)
	}
}

func TestSideQuestionIndexBranchAttachGrandchildAndPruneWhitelist(t *testing.T) {
	nowStr := time.Now().UTC().Format(time.RFC3339)
	lsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/ListConversations"):
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if pid, _ := body["parentConversationId"].(string); pid == "branch-1" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"conversations": []map[string]any{
						{"id": "grandchild-1", "state": map[string]any{"runState": "RUN_STATE_RUNNING"}},
					},
				})
				return
			}
			if pid, _ := body["parentConversationId"].(string); pid != "" {
				_ = json.NewEncoder(w).Encode(map[string]any{"conversations": []any{}})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"conversations": []map[string]any{{
					"id":          "parent-1",
					"annotations": map[string]any{"title": "Main Research"},
					"state":       map[string]any{"runState": "RUN_STATE_IDLE", "updateTime": nowStr},
				}},
			})
		case strings.HasSuffix(r.URL.Path, "/GetConversation"):
			http.Error(w, `{"code":"not_found","message":"CORTEX_TRAJECTORY_TYPE_SIDE_QUESTION not allowed"}`, http.StatusNotFound)
		}
	}))
	defer lsSrv.Close()

	dataDir := t.TempDir()
	annDir := filepath.Join(dataDir, "annotations")
	_ = os.MkdirAll(annDir, 0o700)
	pbtxt := `title:"Main Research" side_question_cascade_ids:"branch-1" side_question_titles:{key:"branch-1" value:"Quant \"INT8\" Branch"}`
	_ = os.WriteFile(filepath.Join(annDir, "parent-1.pbtxt"), []byte(pbtxt), 0o600)

	branchLogDir := filepath.Join(dataDir, "brain", "branch-1", ".system_generated", "logs")
	_ = os.MkdirAll(branchLogDir, 0o700)
	_ = os.WriteFile(filepath.Join(branchLogDir, "transcript_full.jsonl"), []byte(`{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","content":"<USER_REQUEST>Branch Q</USER_REQUEST>"}`+"\n"), 0o600)

	st, _ := store.Open(":memory:")
	defer st.Close()
	// Also seed an unindexed side-question row to test ErrIsSideQuestion prune protection directly.
	_ = st.UpsertSession(&conduitv2.Session{SessionId: "agy:unindexed-side-q", AgentId: antigravity.AgentID, NativeId: "unindexed-side-q"})

	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	agy := antigravity.New(antigravity.Config{
		LSAddress: lsSrv.URL,
		CSRFToken: "c",
		DataDir:   dataDir,
		ConfigDir: t.TempDir(),
	})
	_ = gw.RegisterAdapter(context.Background(), agy)

	// 1. Unindexed side-question returning CORTEX_TRAJECTORY_TYPE_SIDE_QUESTION MUST NOT be pruned.
	if _, err := st.GetSession("agy:unindexed-side-q"); err != nil {
		t.Fatalf("ErrIsSideQuestion session must NEVER be pruned: %v", err)
	}

	// 2. Indexed branch attached under parent-1 with grandchild RUNNING aggregation and escaped title unquoted.
	branch, err := st.GetSession("agy:branch-1")
	if err != nil {
		t.Fatalf("expected branch session agy:branch-1: %v", err)
	}
	if branch.GetCollaboration().GetParentSessionId() != "agy:parent-1" || branch.Title != `Quant "INT8" Branch` {
		t.Fatalf("unexpected branch parent/title: parent=%q title=%q", branch.GetCollaboration().GetParentSessionId(), branch.Title)
	}
	if branch.GetActivity().GetStatus() != conduitv2.SessionStatus_SESSION_STATUS_RUNNING || branch.Kind != conduitv2.SessionKind_SESSION_KIND_BRANCH || branch.GetActivity().GetLabel() != "等待子代理执行 (1)" {
		t.Fatalf("expected branch grandchild RUNNING aggregation, got kind=%v act=%+v", branch.Kind, branch.GetActivity())
	}
	if branch.GetCapabilities().GetCanRenameSession() || branch.GetCapabilities().GetCanDeleteSession() {
		t.Fatalf("branch should not advertise remote session management capabilities: %+v", branch.GetCapabilities())
	}

	// 3. Parent metadata updated with branch_count=1 and active_branch_count=1.
	parent, _ := st.GetSession("agy:parent-1")
	if parent.GetCollaboration().GetBranchCount() != 1 || parent.GetActivity().GetActiveBranches() != 1 {
		t.Fatalf("expected parent branch counts=1, got collab=%+v act=%+v", parent.GetCollaboration(), parent.GetActivity())
	}
}

func TestAntigravityModelFoldUnfoldAndSkillsDiscovery(t *testing.T) {
	folded := antigravity.FoldModelSelection(&conduitv2.ModelSelection{ModelId: "gemini-4-neon", ReasoningEffort: "xhigh"})
	if folded != "gemini-4-neon-xhigh" {
		t.Fatalf("expected gemini-4-neon-xhigh, got %q", folded)
	}
	unfolded := antigravity.UnfoldModelName("gemini-4-neon-xhigh")
	if unfolded.ModelId != "gemini-4-neon" || unfolded.ReasoningEffort != "xhigh" || unfolded.DisplayLabel != "Gemini 4 Neon · XHigh" {
		t.Fatalf("unexpected unfold: %+v", unfolded)
	}
	unfoldedClaude := antigravity.UnfoldModelName("claude-opus-5-5-high")
	if unfoldedClaude.ModelId != "claude-opus-5-5" || unfoldedClaude.ReasoningEffort != "high" {
		t.Fatalf("unexpected claude unfold: %+v", unfoldedClaude)
	}

	wsDir := t.TempDir()
	cfgDir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(wsDir, ".agents", "skills", "deploy"), 0o700)
	_ = os.WriteFile(filepath.Join(wsDir, ".agents", "skills", "deploy", "SKILL.md"), []byte("---\nname: deploy\ndescription: Workspace deploy\n---\n"), 0o600)
	_ = os.MkdirAll(filepath.Join(cfgDir, "skills", "deploy"), 0o700)
	_ = os.WriteFile(filepath.Join(cfgDir, "skills", "deploy", "SKILL.md"), []byte("---\nname: deploy\ndescription: User deploy (overridden)\n---\n"), 0o600)
	_ = os.MkdirAll(filepath.Join(cfgDir, "skills", "my-skill"), 0o700)
	_ = os.WriteFile(filepath.Join(cfgDir, "skills", "my-skill", "SKILL.md"), []byte("---\nname: my-skill\ndescription: User skill\n---\n"), 0o600)

	cmds := antigravity.DiscoverSlashCommands(wsDir, cfgDir)
	var deployCmd, userCmd, builtinCmd *conduitv2.SlashCommand
	for _, c := range cmds {
		switch c.Name {
		case "deploy":
			deployCmd = c
		case "my-skill":
			userCmd = c
		case "plan":
			builtinCmd = c
		}
	}
	if deployCmd == nil || deployCmd.Source != conduitv2.SlashCommandSource_SLASH_COMMAND_SOURCE_WORKSPACE_SKILL || deployCmd.Description != "Workspace deploy" {
		t.Fatalf("WORKSPACE_SKILL must override USER_SKILL: %+v", deployCmd)
	}
	if userCmd == nil || userCmd.Source != conduitv2.SlashCommandSource_SLASH_COMMAND_SOURCE_USER_SKILL {
		t.Fatalf("expected USER_SKILL my-skill: %+v", userCmd)
	}
	if builtinCmd == nil || builtinCmd.Source != conduitv2.SlashCommandSource_SLASH_COMMAND_SOURCE_AGENT_BUILTIN {
		t.Fatalf("expected AGENT_BUILTIN /plan: %+v", builtinCmd)
	}
}

func TestBranchHookPreservesCapabilitiesAndRecoversIdle(t *testing.T) {
	nowStr := time.Now().UTC().Format(time.RFC3339)
	grandRunning := true
	lsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/ListConversations"):
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if pid, _ := body["parentConversationId"].(string); pid == "branch-new" {
				if grandRunning {
					_ = json.NewEncoder(w).Encode(map[string]any{
						"conversations": []map[string]any{{"id": "gc-1", "state": map[string]any{"runState": "RUN_STATE_RUNNING"}}},
					})
				} else {
					_ = json.NewEncoder(w).Encode(map[string]any{"conversations": []any{}})
				}
				return
			}
			if pid, _ := body["parentConversationId"].(string); pid != "" {
				_ = json.NewEncoder(w).Encode(map[string]any{"conversations": []any{}})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"conversations": []map[string]any{{
					"id":          "parent-x",
					"annotations": map[string]any{"title": "Parent X"},
					"state":       map[string]any{"runState": "RUN_STATE_IDLE", "updateTime": nowStr},
				}},
			})
		case strings.HasSuffix(r.URL.Path, "/GetConversation"):
			http.Error(w, `{"code":"not_found","message":"CORTEX_TRAJECTORY_TYPE_SIDE_QUESTION"}`, http.StatusNotFound)
		}
	}))
	defer lsSrv.Close()

	dataDir := t.TempDir()
	annDir := filepath.Join(dataDir, "annotations")
	_ = os.MkdirAll(annDir, 0o700)
	_ = os.WriteFile(filepath.Join(annDir, "parent-x.pbtxt"), []byte(`title:"Parent X"`), 0o600)

	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	agy := antigravity.New(antigravity.Config{
		LSAddress: lsSrv.URL,
		CSRFToken: "c",
		HookToken: "htok",
		DataDir:   dataDir,
		ConfigDir: t.TempDir(),
	})
	_ = gw.RegisterAdapter(context.Background(), agy)

	// Now write a brand-new branch into the existing .pbtxt (simulating NTFS update without dir mtime change).
	_ = os.WriteFile(filepath.Join(annDir, "parent-x.pbtxt"), []byte(`title:"Parent X" side_question_cascade_ids:"branch-new" side_question_titles:{key:"branch-new" value:"Fresh Branch"}`), 0o600)

	// Hook fires immediately before 15s cache TTL expires -> ErrIsSideQuestion invalidates cache, preserves BranchCapabilities!
	hookSrv := httptest.NewServer(agy.HookHandler())
	defer hookSrv.Close()
	b, _ := json.Marshal(map[string]any{"conversationId": "branch-new"})
	req, _ := http.NewRequest(http.MethodPost, hookSrv.URL+"?event=PreInvocation", bytes.NewReader(b))
	req.Header.Set(antigravity.HookTokenHeader, "htok")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("hook: %v", err)
	}
	_ = resp.Body.Close()

	br, err := st.GetSession("agy:branch-new")
	if err != nil {
		t.Fatalf("expected branch-new session: %v", err)
	}
	if br.GetCollaboration().GetParentSessionId() != "agy:parent-x" || br.Title != "Fresh Branch" || br.Kind != conduitv2.SessionKind_SESSION_KIND_BRANCH {
		t.Fatalf("branch hook failed to preserve branch metadata: parent=%q title=%q kind=%v", br.GetCollaboration().GetParentSessionId(), br.Title, br.Kind)
	}
	if br.GetCapabilities().GetCanRenameSession() || br.GetCapabilities().GetCanDeleteSession() {
		t.Fatalf("branch hook overwrote BranchCapabilities: %+v", br.GetCapabilities())
	}

	// Stop(fullyIdle=true) transitions branch cleanly back to IDLE and clears parent active_branch_count!
	grandRunning = false
	bStop, _ := json.Marshal(map[string]any{"conversationId": "branch-new", "fullyIdle": true})
	reqStop, _ := http.NewRequest(http.MethodPost, hookSrv.URL+"?event=Stop", bytes.NewReader(bStop))
	reqStop.Header.Set(antigravity.HookTokenHeader, "htok")
	respStop, _ := http.DefaultClient.Do(reqStop)
	_ = respStop.Body.Close()

	brAfter, _ := st.GetSession("agy:branch-new")
	if brAfter.GetActivity().GetStatus() != conduitv2.SessionStatus_SESSION_STATUS_IDLE {
		t.Fatalf("expected branch to recover to IDLE, got %v", brAfter.GetActivity().GetStatus())
	}
	parentAfter, _ := st.GetSession("agy:parent-x")
	if parentAfter.GetActivity().GetActiveBranches() != 0 {
		t.Fatalf("expected parent active_branches cleared after branch became IDLE, got %+v", parentAfter.GetActivity())
	}
}

func TestContextUsageAndQuotaWindows5h7d(t *testing.T) {
	dataDir := t.TempDir()
	brainDir := filepath.Join(dataDir, "brain")
	now := time.Now().UTC()
	recentTs := now.Add(-1 * time.Hour).Format(time.RFC3339)
	oldTs := now.Add(-48 * time.Hour).Format(time.RFC3339)

	// Conversation 1 (recent, within 5h): Gemini 4 Neon (1M window)
	logDir1 := filepath.Join(brainDir, "conv-recent", ".system_generated", "logs")
	_ = os.MkdirAll(logDir1, 0o700)
	tp1 := filepath.Join(logDir1, "transcript_full.jsonl")
	_ = os.WriteFile(tp1, []byte(
		`{"step_index":0,"type":"PLANNER_RESPONSE","status":"DONE","created_at":"`+recentTs+`","model":"gemini-4-neon-medium","input_tokens":10000,"cache_read_tokens":40000,"output_tokens":2000}`+"\n"+
			`{"step_index":1,"type":"PLANNER_RESPONSE","status":"DONE","created_at":"`+recentTs+`","model":"gemini-4-neon-medium","input_tokens":20000,"cache_read_tokens":80000,"output_tokens":3000}`+"\n",
	), 0o600)

	// Conversation 2 (2 days ago, within 7d but outside 5h): Claude Opus 5.5 (200K window)
	logDir2 := filepath.Join(brainDir, "conv-2d", ".system_generated", "logs")
	_ = os.MkdirAll(logDir2, 0o700)
	tp2 := filepath.Join(logDir2, "transcript_full.jsonl")
	_ = os.WriteFile(tp2, []byte(
		`{"step_index":0,"type":"PLANNER_RESPONSE","status":"DONE","created_at":"`+oldTs+`","model":"claude-opus-5-5-high","input_tokens":15000,"cache_read_tokens":35000,"output_tokens":4000}`+"\n",
	), 0o600)

	uc := antigravity.NewUsageCache()
	ctxSnap1 := uc.ComputeSessionContextUsage(tp1)
	if ctxSnap1 == nil || ctxSnap1.ContextWindowTokens != 500000 || ctxSnap1.UsedTokens != 103000 ||
		ctxSnap1.SessionTotalInputTokens != 30000 || ctxSnap1.SessionTotalCacheReadTokens != 120000 ||
		ctxSnap1.SessionTotalOutputTokens != 5000 || !ctxSnap1.IsWindowEstimated {
		t.Fatalf("unexpected gemini-4 context usage (expected 500K window, used=103000 incl output): %+v", ctxSnap1)
	}
	ctxSnap2 := uc.ComputeSessionContextUsage(tp2)
	if ctxSnap2 == nil || ctxSnap2.ContextWindowTokens != 500000 || ctxSnap2.UsedTokens != 54000 {
		t.Fatalf("unexpected claude-opus-5-5 context usage (expected 500K window, used=54000 incl output): %+v", ctxSnap2)
	}

	// Verify same-second CHECKPOINT after last PLANNER_RESPONSE resets current UsedTokens to 0 (line-order based)
	// while preserving cumulative session totals.
	tp3Dir := filepath.Join(brainDir, "conv-compact", ".system_generated", "logs")
	_ = os.MkdirAll(tp3Dir, 0o700)
	tp3 := filepath.Join(tp3Dir, "transcript_full.jsonl")
	_ = os.WriteFile(tp3, []byte(
		`{"step_index":0,"type":"PLANNER_RESPONSE","status":"DONE","created_at":"`+recentTs+`","model":"gemini-4-neon-medium","input_tokens":50000,"cache_read_tokens":400000,"output_tokens":5000}`+"\n"+
			`{"step_index":1,"type":"CHECKPOINT","created_at":"`+recentTs+`"}`+"\n",
	), 0o600)
	ctxSnap3 := uc.ComputeSessionContextUsage(tp3)
	if ctxSnap3 == nil || ctxSnap3.UsedTokens != 0 || ctxSnap3.SessionTotalInputTokens != 50000 || ctxSnap3.SessionTotalCacheReadTokens != 400000 {
		t.Fatalf("expected CHECKPOINT to reset current UsedTokens=0 while keeping cumulative totals, got %+v", ctxSnap3)
	}

	// Verify ControlCatalog returns honest 5h/7d QUOTA_SOURCE_LOCAL_TELEMETRY windows (HasOfficialQuota=false).
	agy := antigravity.New(antigravity.Config{DataDir: dataDir, ConfigDir: t.TempDir()})
	cat, err := agy.GetControlCatalog(context.Background(), &conduitv2.GetControlCatalogRequest{AgentId: antigravity.AgentID})
	if err != nil {
		t.Fatalf("GetControlCatalog: %v", err)
	}
	if len(cat.GetQuotaWindows()) != 2 {
		t.Fatalf("expected 2 LOCAL_TELEMETRY QuotaWindows (5h, 7d), got %+v", cat.GetQuotaWindows())
	}
	for _, qw := range cat.GetQuotaWindows() {
		if qw.GetSource() != conduitv2.QuotaSource_QUOTA_SOURCE_LOCAL_TELEMETRY || qw.GetHasOfficialQuota() {
			t.Fatalf("expected LOCAL_TELEMETRY with HasOfficialQuota=false, got %+v", qw)
		}
	}
	recs, err := agy.CollectUsageRecords(context.Background(), now.Add(-7*24*time.Hour).UnixMilli())
	if err != nil || len(recs) != 4 {
		t.Fatalf("expected 4 local usage records via CollectUsageRecords, got %d err=%v", len(recs), err)
	}
}

func TestSwarmFilesParseAndGetSubagentGraph(t *testing.T) {
	t.Setenv("ANTIGRAVITY_LS_ADDRESS", "")
	t.Setenv("ANTIGRAVITY_CSRF_TOKEN", "")
	t.Setenv("ANTIGRAVITY_CONVERSATION_ID", "")

	dataDir := t.TempDir()
	convID := "swarm-parent-1"
	logDir := filepath.Join(dataDir, "brain", convID, ".system_generated", "logs")
	swarmDir := filepath.Join(dataDir, "brain", convID, ".system_generated", "swarm")
	_ = os.MkdirAll(logDir, 0o700)
	_ = os.MkdirAll(swarmDir, 0o700)
	_ = os.MkdirAll(filepath.Join(dataDir, "annotations"), 0o700)
	_ = os.WriteFile(filepath.Join(dataDir, "annotations", convID+".pbtxt"), []byte(`title:"Swarm Project"`), 0o600)
	_ = os.WriteFile(filepath.Join(logDir, "transcript.jsonl"), []byte(`{"step_index":0,"type":"USER_INPUT","content":"<USER_REQUEST>Build Conduit</USER_REQUEST>"}`+"\n"), 0o600)

	// Create worker gw-1 transcript to verify lazy worker registration + HydrateSession drill-down (P0-G2).
	workerLogDir := filepath.Join(dataDir, "brain", "gw-1", ".system_generated", "logs")
	_ = os.MkdirAll(workerLogDir, 0o700)
	_ = os.WriteFile(filepath.Join(workerLogDir, "transcript.jsonl"), []byte(
		`{"step_index":0,"type":"USER_INPUT","content":"<USER_REQUEST>Implement Go RPCs</USER_REQUEST>"}`+"\n"+
			`{"step_index":1,"type":"PLANNER_RESPONSE","content":"Implemented GetSubagentGraph RPC."}`+"\n",
	), 0o600)

	_ = os.WriteFile(filepath.Join(swarmDir, "members.json"), []byte(`{
		"title": "Conduit Delivery Swarm",
		"members": {
			"coordinator": {"conversation_id":"swarm-parent-1","role":"coordinator","phase":"RUNNING","wake_mode":"working","applied_model":"claude-opus-5-5-high","wait_since":0},
			"gateway-dev": {"conversation_id":"gw-1","role":"worker","phase":"RUNNING","wake_mode":"working","applied_model":"gemini-4-neon-medium","wait_since":136},
			"mobile-dev": {"conversation_id":"mob-1","role":"worker","phase":"RUNNING","wake_mode":"mentions","applied_model":"gemini-4-neon-medium","wait_since":140},
			"old-helper": {"conversation_id":"old-1","role":"worker","phase":"KILLED","killed":true,"wait_since":50}
		}
	}`), 0o600)
	_ = os.WriteFile(filepath.Join(swarmDir, "plan.json"), []byte(`{
		"goal": {"title": "Ship Wave 3", "line": "Complete telemetry and swarm view"},
		"tasks": {"gateway-dev": "Implement Go RPCs", "mobile-dev": "Implement Flutter UI"},
		"threads": [{"id":"th-1","title":"Wave 3","goal":"Telemetry + Swarm","tasks":["gateway-dev","mobile-dev"]}]
	}`), 0o600)
	_ = os.WriteFile(filepath.Join(swarmDir, "board.jsonl"), []byte(
		`{"seq":1,"agent":"coordinator","text":"@gateway-dev start","time":"2026-12-09 23:00:00","kind":"brief"}`+"\n"+
			`{"seq":2,"agent":"gateway-dev","text":"@coordinator [done] ready","time":"2026-12-09 23:05:00"}`+"\n",
	), 0o600)

	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	agy := antigravity.New(antigravity.Config{DataDir: dataDir, ConfigDir: t.TempDir()})
	_ = gw.RegisterAdapter(context.Background(), agy)

	sess, err := st.GetSession("agy:" + convID)
	if err != nil || !sess.GetCollaboration().GetHasSubagentGraph() {
		t.Fatalf("expected has_subagent_graph=true in CollaborationSummary, got sess=%+v err=%v", sess, err)
	}

	res := gw.HandleCommand(context.Background(), nil, &conduitv2.Command{
		CmdId: "sg-1",
		Body: &conduitv2.Command_GetSubagentGraph{
			GetSubagentGraph: &conduitv2.GetSubagentGraphRequest{SessionId: "agy:" + convID, BoardLimit: 20},
		},
	})
	if res == nil || !res.Ok {
		t.Fatalf("GetSubagentGraph failed: %+v", res)
	}
	g := res.GetGetSubagentGraph().GetGraph()
	if g.Title != "Conduit Delivery Swarm" || g.GoalTitle != "Ship Wave 3" || len(g.Nodes) != 4 || len(g.Threads) != 1 || len(g.BoardMessages) != 2 {
		t.Fatalf("unexpected subagent graph: %+v", g)
	}
	if !g.Nodes[0].IsCoordinator || g.BoardMessages[0].TimestampMs == 0 {
		t.Fatalf("expected coordinator first and parsed local board timestamp: node0=%+v msg0=%+v", g.Nodes[0], g.BoardMessages[0])
	}
	if g.Nodes[1].UpdatedAtMs == 0 {
		t.Fatalf("expected fallback mtime UpdatedAtMs on node with integer wait_since, got 0")
	}

	// Verify worker session agy:gw-1 was lazily registered as a read-only subagent child and can be hydrated.
	workerSess, err := st.GetSession("agy:gw-1")
	if err != nil || workerSess == nil {
		t.Fatalf("expected lazily registered worker session agy:gw-1, err=%v", err)
	}
	if workerSess.GetCollaboration().GetParentSessionId() != "agy:"+convID || workerSess.GetCollaboration().GetRootSessionId() != "agy:"+convID {
		t.Fatalf("expected worker parent/root=agy:%s, got %+v", convID, workerSess.GetCollaboration())
	}
	if workerSess.Kind != conduitv2.SessionKind_SESSION_KIND_SUBAGENT {
		t.Fatalf("expected SESSION_KIND_SUBAGENT for worker, got %v", workerSess.Kind)
	}
	if workerSess.GetCapabilities().GetSendMessage() {
		t.Fatalf("expected read-only capabilities for worker session")
	}
	if err := agy.HydrateSession(context.Background(), "agy:gw-1"); err != nil {
		t.Fatalf("HydrateSession on worker agy:gw-1 failed: %v", err)
	}
	evCount, err := st.CountSessionItemEvents("agy:gw-1")
	if err != nil || evCount < 2 {
		t.Fatalf("expected hydrated transcript events for worker agy:gw-1, got count=%d err=%v", evCount, err)
	}
}

func TestAntigravityAutomationsListAndProtectedGuard(t *testing.T) {
	t.Setenv("ANTIGRAVITY_LS_ADDRESS", "")
	t.Setenv("ANTIGRAVITY_CSRF_TOKEN", "")
	t.Setenv("ANTIGRAVITY_CONVERSATION_ID", "")

	cfgDir := t.TempDir()
	conduitDir := filepath.Join(cfgDir, "sidecars", "conduit")
	schedDir := filepath.Join(cfgDir, "sidecars", "daily-digest")
	_ = os.MkdirAll(conduitDir, 0o755)
	_ = os.MkdirAll(schedDir, 0o755)

	_ = os.WriteFile(filepath.Join(conduitDir, "sidecar.json"), []byte(`{
		"display_name": "Conduit Mobile Gateway",
		"description": "Local E2EE gateway",
		"command": "conduit.exe",
		"restart_policy": "always"
	}`), 0o600)
	_ = os.WriteFile(filepath.Join(schedDir, "sidecar.json"), []byte(`{
		"display_name": "Daily Digest",
		"description": "Morning summary",
		"builtin": "schedule",
		"args": ["CRON_TZ=Asia/Shanghai 0 9 * * *", "--reuse-conversation", "agentapi", "new-conversation", "--model=gemini-4-neon-high", "--", "Summarize today's commits"]
	}`), 0o600)

	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	agy := antigravity.New(antigravity.Config{DataDir: t.TempDir(), ConfigDir: cfgDir})
	_ = gw.RegisterAdapter(context.Background(), agy)

	ctx := context.Background()
	listRes := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "auto-list",
		Body:  &conduitv2.Command_ListAutomations{ListAutomations: &conduitv2.ListAutomationsRequest{}},
	})
	if !listRes.GetOk() {
		t.Fatalf("ListAutomations failed: %+v", listRes.GetError())
	}
	jobs := listRes.GetListAutomations().GetJobs()
	if len(jobs) != 2 {
		t.Fatalf("expected 2 automation jobs, got %+v", jobs)
	}
	var sawProtected, sawSchedule bool
	for _, it := range jobs {
		if it.Id == "agy:conduit" && it.Protected && !it.CanRunNow && it.Kind == conduitv2.AutomationKind_AUTOMATION_KIND_DAEMON {
			sawProtected = true
		}
		if it.Id == "agy:daily-digest" && !it.Protected && it.Kind == conduitv2.AutomationKind_AUTOMATION_KIND_SCHEDULE &&
			it.ScheduleText == "CRON_TZ=Asia/Shanghai 0 9 * * *" &&
			it.Model == "gemini-4-neon-high" &&
			it.Prompt == "Summarize today's commits" {
			sawSchedule = true
		}
	}
	if !sawProtected || !sawSchedule {
		t.Fatalf("unexpected automation jobs: %+v", jobs)
	}

	// Protected conduit sidecar MUST be rejected with FORBIDDEN on TriggerAutomation.
	runProtected := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "auto-run-protected",
		Body: &conduitv2.Command_TriggerAutomation{
			TriggerAutomation: &conduitv2.TriggerAutomationRequest{
				AutomationId: "agy:conduit",
			},
		},
	})
	if runProtected.GetOk() || runProtected.GetError().GetCode() != conduitv2.ErrorCode_ERROR_CODE_FORBIDDEN {
		t.Fatalf("expected FORBIDDEN on protected conduit run_now, got ok=%v err=%+v", runProtected.GetOk(), runProtected.GetError())
	}
}

func TestInferActiveRunStartedAtMs(t *testing.T) {
	tmp := t.TempDir()
	now := time.Now().UTC().Truncate(time.Second)
	t1 := now.Add(-10 * time.Minute)
	t2 := now.Add(-8 * time.Minute)
	t3 := now.Add(-3 * time.Minute)
	t4 := now.Add(-1 * time.Minute)

	// 1. User session: USER_INPUT after last final reply -> returns lastUserInputMs (t3).
	pUser := filepath.Join(tmp, "user_turn.jsonl")
	_ = os.WriteFile(pUser, []byte(
		`{"type":"USER_INPUT","created_at":"`+t1.Format(time.RFC3339)+`","content":"old"}`+"\n"+
			`{"type":"PLANNER_RESPONSE","created_at":"`+t2.Format(time.RFC3339)+`","content":"done"}`+"\n"+
			`{"type":"USER_INPUT","created_at":"`+t3.Format(time.RFC3339)+`","content":"new task"}`+"\n"+
			`{"type":"SYSTEM_MESSAGE","created_at":"`+t4.Format(time.RFC3339)+`","content":"swarm wake"}`+"\n",
	), 0o600)
	if got := antigravity.InferActiveRunStartedAtMs(pUser, false); got != t3.UnixMilli() {
		t.Fatalf("user session: expected %d (t3), got %d", t3.UnixMilli(), got)
	}

	// 2. Background wake after final reply (no new USER_INPUT) -> returns firstStepAfterFinalMs (t4).
	pBg := filepath.Join(tmp, "bg_wake.jsonl")
	_ = os.WriteFile(pBg, []byte(
		`{"type":"USER_INPUT","created_at":"`+t1.Format(time.RFC3339)+`","content":"yesterday"}`+"\n"+
			`{"type":"PLANNER_RESPONSE","created_at":"`+t2.Format(time.RFC3339)+`","content":"finished"}`+"\n"+
			`{"type":"SYSTEM_MESSAGE","created_at":"`+t4.Format(time.RFC3339)+`","content":"timer wake"}`+"\n",
	), 0o600)
	if got := antigravity.InferActiveRunStartedAtMs(pBg, false); got != t4.UnixMilli() {
		t.Fatalf("background wake: expected %d (t4), got %d", t4.UnixMilli(), got)
	}

	// 3. Subagent worker (isChild=true) -> returns max(lastUserInputMs, lastSystemWakeMs) = t4.
	if got := antigravity.InferActiveRunStartedAtMs(pUser, true); got != t4.UnixMilli() {
		t.Fatalf("child worker: expected %d (t4), got %d", t4.UnixMilli(), got)
	}

	// 4. Regression (#298): old SYSTEM_MESSAGE -> final PLANNER_RESPONSE -> no new step yet MUST return 0
	// (so caller falls back to nowMs instead of locking onto the stale pre-reply SYSTEM_MESSAGE).
	pEnded := filepath.Join(tmp, "ended_turn.jsonl")
	_ = os.WriteFile(pEnded, []byte(
		`{"type":"USER_INPUT","created_at":"`+t1.Format(time.RFC3339)+`","content":"old task"}`+"\n"+
			`{"type":"SYSTEM_MESSAGE","created_at":"`+t2.Format(time.RFC3339)+`","content":"old swarm wake"}`+"\n"+
			`{"type":"PLANNER_RESPONSE","created_at":"`+t3.Format(time.RFC3339)+`","content":"final answer"}`+"\n",
	), 0o600)
	if got := antigravity.InferActiveRunStartedAtMs(pEnded, false); got != 0 {
		t.Fatalf("ended turn with stale SYSTEM_MESSAGE: expected 0, got %d", got)
	}

	// 5. Regression (#298): PLANNER_RESPONSE with "content": null MUST NOT be misclassified as final reply.
	pNull := filepath.Join(tmp, "null_content.jsonl")
	_ = os.WriteFile(pNull, []byte(
		`{"type":"USER_INPUT","created_at":"`+t3.Format(time.RFC3339)+`","content":"active task"}`+"\n"+
			`{"type":"PLANNER_RESPONSE","created_at":"`+t4.Format(time.RFC3339)+`","content":null}`+"\n",
	), 0o600)
	if got := antigravity.InferActiveRunStartedAtMs(pNull, false); got != t3.UnixMilli() {
		t.Fatalf("null content PLANNER_RESPONSE: expected %d (t3), got %d", t3.UnixMilli(), got)
	}
}

func TestExtractUserAttachmentsFromTranscript(t *testing.T) {
	tmp := t.TempDir()
	imgPath := filepath.Join(tmp, "shot.png")
	_ = os.WriteFile(imgPath, []byte("PNGDATA"), 0o600)

	raw := "Please review this screenshot\n\nAttached local files:\n- shot.png (image/png): " + imgPath + "\n- notes.txt (text/plain): " + filepath.Join(tmp, "notes.txt")
	clean, atts := antigravity.ExtractUserAttachments(raw)
	if clean != "Please review this screenshot" {
		t.Fatalf("unexpected clean text: %q", clean)
	}
	if len(atts) != 2 {
		t.Fatalf("expected 2 structured attachments, got %+v", atts)
	}
	if atts[0].Filename != "shot.png" || !atts[0].IsImage || atts[0].SizeBytes != 7 || atts[0].FilePath != imgPath {
		t.Fatalf("unexpected image attachment: %+v", atts[0])
	}
	if atts[1].Filename != "notes.txt" || atts[1].IsImage || atts[1].MimeType != "text/plain" {
		t.Fatalf("unexpected text attachment: %+v", atts[1])
	}
}

func TestSyncArtifactsFiltersSidecarsAndStoresFullPath(t *testing.T) {
	t.Setenv("ANTIGRAVITY_LS_ADDRESS", "")
	t.Setenv("ANTIGRAVITY_CSRF_TOKEN", "")
	t.Setenv("ANTIGRAVITY_CONVERSATION_ID", "")

	dataDir := t.TempDir()
	convID := "art-conv-1"
	brainConvDir := filepath.Join(dataDir, "brain", convID)
	logDir := filepath.Join(brainConvDir, ".system_generated", "logs")
	_ = os.MkdirAll(logDir, 0o700)
	_ = os.MkdirAll(filepath.Join(dataDir, "annotations"), 0o700)
	_ = os.WriteFile(filepath.Join(dataDir, "annotations", convID+".pbtxt"), []byte(`title:"Artifact Test"`), 0o600)
	_ = os.WriteFile(filepath.Join(logDir, "transcript.jsonl"), []byte(`{"step_index":0,"type":"USER_INPUT","content":"<USER_REQUEST>Make plan</USER_REQUEST>"}`+"\n"), 0o600)

	// Create 1 real artifact + 3 internal sidecar files that must be filtered out.
	realArtifact := filepath.Join(brainConvDir, "walkthrough.md")
	_ = os.WriteFile(realArtifact, []byte("# Walkthrough\n"), 0o600)
	_ = os.WriteFile(filepath.Join(brainConvDir, "walkthrough.md.metadata.json"), []byte(`{"v":1}`), 0o600)
	_ = os.WriteFile(filepath.Join(brainConvDir, "walkthrough.md.resolved"), []byte("old"), 0o600)
	_ = os.WriteFile(filepath.Join(brainConvDir, "walkthrough.md.resolved.0"), []byte("old0"), 0o600)

	st, _ := store.Open(":memory:")
	defer st.Close()
	hid, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hid, 10*time.Millisecond)
	defer gw.Close()

	agy := antigravity.New(antigravity.Config{DataDir: dataDir, ConfigDir: t.TempDir(), HookToken: "htok"})
	_ = gw.RegisterAdapter(context.Background(), agy)

	hookSrv := httptest.NewServer(agy.HookHandler())
	defer hookSrv.Close()
	body, _ := json.Marshal(map[string]any{
		"conversationId":        convID,
		"artifactDirectoryPath": brainConvDir,
	})
	req, _ := http.NewRequest(http.MethodPost, hookSrv.URL+"?event=PostToolUse", bytes.NewReader(body))
	req.Header.Set(antigravity.HookTokenHeader, "htok")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post hook: %v", err)
	}
	_ = resp.Body.Close()

	evs, _ := st.ListEventsAfter("agy:"+convID, 0, 100)
	var artItems []*conduitv2.ArtifactData
	for _, ev := range evs {
		if ic := ev.GetItemCompleted(); ic != nil && ic.GetItem().GetKind() == conduitv2.ItemKind_ITEM_KIND_ARTIFACT {
			artItems = append(artItems, ic.GetItem().GetArtifact())
		}
	}
	if len(artItems) != 1 {
		t.Fatalf("expected exactly 1 real artifact (sidecars filtered), got %+v", artItems)
	}
	if artItems[0].Title != "walkthrough.md" || artItems[0].RelativePath != realArtifact {
		t.Fatalf("expected Title=walkthrough.md and RelativePath=%q, got %+v", realArtifact, artItems[0])
	}
}
