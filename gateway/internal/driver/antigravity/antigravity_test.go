package antigravity

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestParseRealTranscriptAndArtifactFiltering(t *testing.T) {
	// 1. USER_INPUT strips <USER_REQUEST> and <ADDITIONAL_METADATA>
	p1 := ParseTranscriptLine("antigravity:c1", "antigravity/default", "c1", 1,
		`{"type":"USER_INPUT","text":"<ADDITIONAL_METADATA>noise</ADDITIONAL_METADATA><USER_REQUEST>Fix bug</USER_REQUEST>"}`)
	if len(p1.Items) != 1 || p1.Items[0].Kind != model.ItemKindUserMessage || p1.Items[0].Text != "Fix bug" {
		t.Fatalf("unexpected USER_INPUT parse: %+v", p1)
	}

	// 2. PLANNER_RESPONSE extracts thought, response, toolCalls, and usageMetadata
	p2 := ParseTranscriptLine("antigravity:c1", "antigravity/default", "c1", 2,
		`{"type":"PLANNER_RESPONSE","model":"gemini-2.5-pro","plannerResponse":{"thought":"analyzing","response":"Done!","toolCalls":[{"id":"tc1","name":"read_file","argumentsJson":"{}"}]},"usageMetadata":{"promptTokenCount":100,"cachedContentTokenCount":50,"candidatesTokenCount":25}}`)
	if len(p2.Items) != 3 || p2.UsageFact == nil || p2.ContextFact == nil {
		t.Fatalf("unexpected PLANNER_RESPONSE parse: items=%d usage=%v ctx=%v", len(p2.Items), p2.UsageFact, p2.ContextFact)
	}

	// 3. ERROR_MESSAGE with "API error (attempt 1/3)" -> FactAttemptFailed (not error banner)
	p3 := ParseTranscriptLine("antigravity:c1", "antigravity/default", "c1", 3,
		`{"type":"ERROR_MESSAGE","message":"API error (attempt 1/3): 503 unavailable"}`)
	if p3.RetryFact == nil || p3.RetryFact.Attempt != 1 || p3.RetryFact.MaxAttempts != 3 || len(p3.Items) != 0 {
		t.Fatalf("expected FactAttemptFailed, got %+v", p3)
	}

	// 4. Artifact filtering: *.metadata.json and .resolved* MUST be excluded!
	brainDir := t.TempDir()
	convDir := filepath.Join(brainDir, "c1")
	_ = os.MkdirAll(convDir, 0o700)
	_ = os.WriteFile(filepath.Join(convDir, "plan.md"), []byte("# Plan"), 0o600)
	_ = os.WriteFile(filepath.Join(convDir, "plan.md.metadata.json"), []byte("{}"), 0o600)
	_ = os.WriteFile(filepath.Join(convDir, "plan.md.resolved.0"), []byte("old"), 0o600)

	arts := DiscoverUserArtifacts(brainDir, "c1")
	if len(arts) != 1 || arts[0].Title != "plan.md" {
		t.Fatalf("expected only plan.md artifact, got %+v", arts)
	}

	// 5. #383 P0-1 & P0-2: scanBrainDirFallback MUST skip tempmediaStorage / non-UUID dirs,
	// extract real title from transcript.jsonl, and parse snake_case PLANNER_RESPONSE!
	dataDir := t.TempDir()
	bDir := filepath.Join(dataDir, "brain")
	validUUID := "7858519b-344c-4a12-8fee-21cbb571be93"
	_ = os.MkdirAll(filepath.Join(bDir, "tempmediaStorage"), 0o700)
	_ = os.MkdirAll(filepath.Join(bDir, validUUID, ".system_generated", "logs"), 0o700)
	realLines := `{"step_index":0,"type":"USER_INPUT","created_at":"2026-12-10T10:00:00Z","content":"<USER_REQUEST>Explore SGLang GDN</USER_REQUEST>"}` + "\n" +
		`{"step_index":1,"type":"PLANNER_RESPONSE","created_at":"2026-12-10T10:00:02Z","model":"gemini-4-neon","input_tokens":1500,"cache_read_tokens":200,"output_tokens":300,"thinking":"checking code","content":"Here is the analysis","tool_calls":[{"name":"read_file","args":{"Path":"a.go"}}]}` + "\n"
	_ = os.WriteFile(TranscriptPath(bDir, validUUID), []byte(realLines), 0o600)

	client := NewSidecarClient(dataDir)
	convs := client.scanBrainDirFallback()
	if len(convs) != 1 || convs[0].ID != validUUID || convs[0].Annotations.Title != "Explore SGLang GDN" {
		t.Fatalf("expected only validUUID with extracted title, got %+v", convs)
	}
	items, _, _ := ReadTranscriptPage(bDir, validUUID, "", 40)
	if len(items) < 3 {
		t.Fatalf("expected >=3 parsed items from real snake_case transcript.jsonl, got %d: %+v", len(items), items)
	}

	// 6. #388 #2: Internal <SYSTEM_MESSAGE> wakeups without <USER_REQUEST> MUST be silently skipped!
	sysLine := `{"step_index":0,"type":"USER_INPUT","content":"The following is a <SYSTEM_MESSAGE> not actually sent by the user.\n<SYSTEM_MESSAGE>wake</SYSTEM_MESSAGE>"}`
	pSys := ParseTranscriptLine("antigravity:c1", "antigravity/default", "c1", 1, sysLine)
	if len(pSys.Items) != 0 {
		t.Fatalf("expected SYSTEM_MESSAGE wakeup to be silently skipped, got %+v", pSys.Items)
	}

	// 7. #388 1(c): ParseProjectJSON maps virtual desktop projects (e.g. 长期维护项目)
	proj, ok := ParseProjectJSON("proj1", []byte(`{"id":"proj1","name":"长期维护项目","projectResources":{"resources":[]}}`))
	if !ok || proj.Name != "长期维护项目" || proj.IsBackground || proj.WorkspacePath != "" {
		t.Fatalf("unexpected ParseProjectJSON: %+v, ok=%v", proj, ok)
	}
}

func TestSidecarConnectRPCProtocolAndPagination(t *testing.T) {
	var seenPaths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenPaths = append(seenPaths, r.URL.Path)
		if r.Header.Get("Connect-Protocol-Version") != "1" {
			t.Errorf("missing Connect-Protocol-Version: 1")
		}
		if r.Header.Get("x-antigravity-csrf-token") != "tok-secret" {
			t.Errorf("missing x-antigravity-csrf-token header, got %q", r.Header.Get("x-antigravity-csrf-token"))
		}
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		if req["pageToken"] == nil || req["pageToken"] == "" {
			_, _ = w.Write([]byte(`{"conversations":[{"id":"c1","annotations":{"title":"Page 1"}}],"nextPageToken":"p2"}`))
		} else {
			_, _ = w.Write([]byte(`{"conversations":[{"id":"c2","annotations":{"title":"Page 2"}}],"nextPageToken":""}`))
		}
	}))
	defer srv.Close()

	// Strip http:// to verify auto-prepend!
	rawHostPort := strings.TrimPrefix(srv.URL, "http://")
	client := NewSidecarClientWithConfig(Config{
		LSAddress: rawHostPort,
		CSRFToken: "tok-secret",
	})
	convs, err := client.ListConversations(context.Background())
	if err != nil || len(convs) != 2 || convs[0].ID != "c1" || convs[1].ID != "c2" {
		t.Fatalf("ListConversations = %+v, %v", convs, err)
	}
	if len(seenPaths) != 2 || seenPaths[0] != "/product.v1.ConversationService/ListConversations" {
		t.Fatalf("unexpected ConnectRPC path: %+v", seenPaths)
	}
}

func TestControlsModelFoldUnfoldAnd500KWindow(t *testing.T) {
	if len(antigravityModelDescriptors()) != 5 {
		t.Fatalf("expected 5 antigravity models")
	}
	folded := FoldModelSelection(&model.ModelSelection{ModelID: "gemini-4-carbon", ReasoningEffort: "high"})
	if folded != "gemini-4-carbon-high" {
		t.Fatalf("FoldModelSelection = %q", folded)
	}
	unfolded := UnfoldModelName("gemini-4-carbon-high")
	if unfolded == nil || unfolded.DisplayLabel != "Gemini 4 Carbon · High" {
		t.Fatalf("UnfoldModelName = %+v", unfolded)
	}
	if estimateContextWindow("gemini-4-carbon-high") != 500_000 {
		t.Fatalf("expected 500K window for gemini-4-carbon")
	}
	if estimateContextWindow("claude-opus-5-5-high") != 500_000 {
		t.Fatalf("expected 500K window for claude-opus-5-5")
	}
}

func TestTranscriptMediaAttachmentsAndGenericStepLifecycle(t *testing.T) {
	// 1. Desktop pure-image USER_INPUT.media (empty text!) MUST NOT be dropped
	imgLine := `{"type":"USER_INPUT","content":"","media":[{"mime_type":"image/jpeg","uri":"C:/Users/six/pic.jpg"}]}`
	p1 := ParseTranscriptLine("antigravity:c1", "antigravity/default", "c1", 1, imgLine)
	if len(p1.Items) != 1 || len(p1.Items[0].Attachments) != 1 || !p1.Items[0].Attachments[0].IsImage || p1.Items[0].Attachments[0].BlobID != "" {
		t.Fatalf("expected pure-image USER_INPUT with 1 image attachment and empty BlobID, got %+v", p1.Items)
	}

	// 2. Mobile "Attached local files:" round-trip
	formatted := FormatPromptWithAttachments("Check this", []model.AttachmentRef{
		{Filename: "shot.png", MimeType: "image/png", FilePath: `C:\inbox\shot.png`, IsImage: true},
	})
	clean, atts := ExtractUserAttachments(formatted)
	if clean != "Check this" || len(atts) != 1 || atts[0].Filename != "shot.png" || !atts[0].IsImage {
		t.Fatalf("ExtractUserAttachments = %q, %+v", clean, atts)
	}

	// 3. step_index GENERIC(RUNNING -> DONE) lifecycle
	tmpFile := filepath.Join(t.TempDir(), "transcript.jsonl")
	_ = os.WriteFile(tmpFile, []byte(
		`{"step_index":10,"type":"GENERIC","status":"RUNNING"}`+"\n"+
			`{"step_index":11,"type":"GENERIC","status":"RUNNING"}`+"\n"+
			`{"step_index":10,"type":"GENERIC","status":"DONE"}`+"\n",
	), 0o600)
	running, closed := ScanRunningGenericSteps(tmpFile)
	if len(running) != 1 || running[0] != 11 || len(closed) != 1 || closed[0] != 10 {
		t.Fatalf("ScanRunningGenericSteps = running:%v closed:%v", running, closed)
	}

	// 4. #404 P0-2: GENERIC(RUNNING) older than 30 minutes stops emitting heartbeat!
	oldTime := time.Now().Add(-45 * time.Minute)
	oldFile := filepath.Join(t.TempDir(), "old_transcript.jsonl")
	_ = os.WriteFile(oldFile, []byte(
		`{"step_index":5,"type":"GENERIC","status":"RUNNING","created_at":"`+oldTime.UTC().Format(time.RFC3339)+`"}`+"\n",
	), 0o600)
	_ = os.Chtimes(oldFile, oldTime, oldTime)
	oldRunning, _ := ScanRunningGenericStepsAt(oldFile, time.Now(), 30*time.Minute)
	if len(oldRunning) != 0 {
		t.Fatalf("expected stale >30m GENERIC(RUNNING) to emit NO heartbeat, got %v", oldRunning)
	}

	// 5. #404 P0-1: Hot-set filter skips conversations whose transcript mtime > 15 minutes
	hotDir := t.TempDir()
	bDir := filepath.Join(hotDir, "brain")
	coldID := "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
	_ = os.MkdirAll(filepath.Join(bDir, coldID, ".system_generated", "logs"), 0o700)
	coldTP := TranscriptPath(bDir, coldID)
	_ = os.WriteFile(coldTP, []byte(`{}`+"\n"), 0o600)
	twentyMinsAgo := time.Now().Add(-20 * time.Minute)
	_ = os.Chtimes(coldTP, twentyMinsAgo, twentyMinsAgo)
	rt := &Runtime{hotSessions: make(map[string]bool)}
	if rt.isHotConv(bDir, coldID, false, time.Now()) {
		t.Fatalf("expected mtime > 15m conversation to be filtered out of hot-set")
	}
	rt.SetHotSessions([]string{coldID})
	if !rt.isHotConv(bDir, coldID, false, time.Now()) {
		t.Fatalf("expected SetHotSessions-hinted conversation to be in hot-set")
	}

	// 6. #405 P0-5: Subsequent USER_INPUT or terminal PLANNER_RESPONSE (no tool_calls) closes earlier GENERIC(RUNNING) immediately!
	cancelFile := filepath.Join(t.TempDir(), "cancelled_transcript.jsonl")
	nowStr := time.Now().UTC().Format(time.RFC3339)
	_ = os.WriteFile(cancelFile, []byte(
		`{"step_index":3,"type":"GENERIC","status":"RUNNING","created_at":"`+nowStr+`"}`+"\n"+
			`{"step_index":4,"type":"PLANNER_RESPONSE","content":"Done!","created_at":"`+nowStr+`"}`+"\n",
	), 0o600)
	runAfterFinal, closedAfterFinal := ScanRunningGenericStepsAt(cancelFile, time.Now(), 30*time.Minute)
	if len(runAfterFinal) != 0 || len(closedAfterFinal) != 1 || closedAfterFinal[0] != 3 {
		t.Fatalf("expected terminal PLANNER_RESPONSE to close earlier GENERIC(RUNNING), got run=%v closed=%v", runAfterFinal, closedAfterFinal)
	}
}

func TestPollOnceQueriesListChildConversationsForHotNonArchived(t *testing.T) {
	// #405 P0-4: ListConversations returns only top-level conv; pollOnce must query ListChildConversations
	// for hot non-archived top-level convs and emit RunKindSubagent heartbeat on parent rootSID!
	childCalled := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		if parentID, ok := body["parentConversationId"].(string); ok && parentID == "parent-1" {
			childCalled++
			_, _ = w.Write([]byte(`{"conversations":[{"id":"child-1","metadata":{"parentConversationId":"parent-1"},"state":{"runState":"RUNNING"},"annotations":{"title":"Worker"}}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"conversations":[{"id":"parent-1","state":{"runState":"RUNNING"},"annotations":{"title":"Main","archived":false}},{"id":"arch-1","state":{"runState":"IDLE"},"annotations":{"title":"Archived","archived":true}}]}`))
	}))
	defer srv.Close()

	drv := New(Config{
		DataDir:   t.TempDir(),
		ConfigDir: t.TempDir(),
		LSAddress: strings.TrimPrefix(srv.URL, "http://"),
		CSRFToken: "tok",
	})
	rtIface, err := drv.OpenRuntime(context.Background(), driver.AccountEnv{AccountID: "antigravity/default"})
	if err != nil {
		t.Fatalf("OpenRuntime: %v", err)
	}
	rt := rtIface.(*Runtime)
	var facts []model.Fact
	rt.mu.Lock()
	rt.sink = func(f model.Fact) { facts = append(facts, f) }
	rt.mu.Unlock()

	rt.pollOnce(context.Background())

	if childCalled != 1 {
		t.Fatalf("expected ListChildConversations to be called once for hot non-archived parent-1, got %d", childCalled)
	}
	foundSubagentHB := false
	for _, f := range facts {
		if hb, ok := f.(model.FactRunHeartbeat); ok && hb.SID == "agy:parent-1" && hb.Kind == model.RunKindSubagent && hb.ChildSessionID == "agy:child-1" {
			foundSubagentHB = true
		}
	}
	if !foundSubagentHB {
		t.Fatalf("expected FactRunHeartbeat(RunKindSubagent) on agy:parent-1 for child-1, got %+v", facts)
	}
}

func TestHotSessionEmitsIdleCloseWithoutPriorRunningAndSwarmMembersHotCheck(t *testing.T) {
	// 1. #408 P0: Fast reply where driver NEVER saw RUNNING (only IDLE), but session is in SetHotSessions ->
	// pollOnce MUST emit FactRunClosed(ext-turn) on each IDLE poll so kernel 2x hysteresis completes & dequeues!
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"conversations":[{"id":"fast-1","state":{"runState":"IDLE"},"annotations":{"title":"Fast"}}]}`))
	}))
	defer srv.Close()

	dataDir := t.TempDir()
	drv := New(Config{
		DataDir:   dataDir,
		ConfigDir: t.TempDir(),
		LSAddress: strings.TrimPrefix(srv.URL, "http://"),
		CSRFToken: "tok",
	})
	rtIface, err := drv.OpenRuntime(context.Background(), driver.AccountEnv{AccountID: "antigravity/default"})
	if err != nil {
		t.Fatalf("OpenRuntime: %v", err)
	}
	rt := rtIface.(*Runtime)
	// Verify Runtime satisfies driver.HotSessionHintSetter
	var setter driver.HotSessionHintSetter = rt
	setter.SetHotSessions([]string{"fast-1"})

	var closes int
	rt.mu.Lock()
	rt.sink = func(f model.Fact) {
		if rc, ok := f.(model.FactRunClosed); ok && rc.RunID == "agy:fast-1:ext-turn" {
			closes++
		}
	}
	rt.mu.Unlock()

	rt.pollOnce(context.Background())
	rt.pollOnce(context.Background())
	if closes != 2 {
		t.Fatalf("expected 2 ext-turn RunClosed facts for hot IDLE session without prior RUNNING, got %d", closes)
	}

	// 2. #409 P1: Parent transcript.jsonl mtime > 15m, NOT running, NOT in hotSessions,
	// BUT swarm/members.json is active (mtime <= 2h) -> isHotConv MUST return true!
	bDir := filepath.Join(dataDir, "brain")
	swarmConvID := "11111111-2222-4333-8444-555555555555"
	_ = os.MkdirAll(filepath.Join(bDir, swarmConvID, ".system_generated", "logs"), 0o700)
	_ = os.MkdirAll(filepath.Join(bDir, swarmConvID, ".system_generated", "swarm"), 0o700)
	tp := TranscriptPath(bDir, swarmConvID)
	_ = os.WriteFile(tp, []byte(`{}`+"\n"), 0o600)
	oldMtime := time.Now().Add(-30 * time.Minute)
	_ = os.Chtimes(tp, oldMtime, oldMtime)
	_ = os.WriteFile(filepath.Join(swarmDirForConv(bDir, swarmConvID), "members.json"), []byte(`{"members":{}}`), 0o600)

	rt.SetHotSessions(nil)
	if !rt.isHotConv(bDir, swarmConvID, false, time.Now()) {
		t.Fatalf("expected conversation with active swarm/members.json to be hot even when parent transcript mtime > 15m")
	}
}
