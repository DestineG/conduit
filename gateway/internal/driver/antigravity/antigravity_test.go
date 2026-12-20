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
	// Exercise the built-in labels independently of earlier live catalog lookups.
	defer flatModels.Store(flatModels.Load())
	publishModels(nil)
	if len(antigravityModelDescriptors()) != 7 {
		t.Fatalf("expected 7 antigravity models")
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
	imgLine := `{"type":"USER_INPUT","content":"","media":[{"mime_type":"image/jpeg","uri":"C:/Users/tester/pic.jpg"}]}`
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

	// 3. #459: GENERIC(RUNNING) steps (timers, async commands) NEVER emit running facts!
	genLine := `{"step_index":1047,"type":"GENERIC","status":"RUNNING","content":"Timer: 2h 30m"}`
	pGen := ParseTranscriptLine("agy:c1", "antigravity/default", "c1", 1047, genLine)
	if len(pGen.Items) != 0 {
		t.Fatalf("expected GENERIC(RUNNING) to emit zero items/facts, got %+v", pGen)
	}

	// 4. Hot-set filter skips conversations whose transcript mtime > 15 minutes unless hinted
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
}

func TestPollOnceQueriesListChildConversationsAndEmitsLevelActivity(t *testing.T) {
	// #459: Stateless T1 LS polling emits FactActivityObserved(Busy/Idle) for main & child convs,
	// and binds child -> parent topology via FactSessionDiscovered!
	childCalled := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		if parentID, ok := body["parentConversationId"].(string); ok && parentID == "parent-1" {
			childCalled++
			_, _ = w.Write([]byte(`{"conversations":[{"id":"child-1","metadata":{"parentConversationId":"parent-1"},"state":{"runState":"RUN_STATE_RUNNING"},"annotations":{"title":"Worker"}}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"conversations":[{"id":"parent-1","state":{"runState":"RUN_STATE_RUNNING"},"annotations":{"title":"Main","archived":false}},{"id":"arch-1","state":{"runState":"RUN_STATE_IDLE"},"annotations":{"title":"Archived","archived":true}}]}`))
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
	foundChildBusy := false
	for _, f := range facts {
		if act, ok := f.(model.FactActivityObserved); ok && act.SID == "agy:child-1" && act.State == model.ActivityBusy {
			foundChildBusy = true
		}
	}
	if !foundChildBusy {
		t.Fatalf("expected FactActivityObserved(Busy) for agy:child-1, got %+v", facts)
	}
}

func TestLSConsecutiveFailuresEmitAccountUnknownAndSwarmMembersHotCheck(t *testing.T) {
	// 1. #459: 2 consecutive LS failures emit account-level FactActivityObserved(ActivityUnknown)!
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "ls down", http.StatusServiceUnavailable)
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
	var setter driver.HotSessionHintSetter = rt
	setter.SetHotSessions([]string{"fast-1"})

	var unknowns int
	rt.mu.Lock()
	rt.sink = func(f model.Fact) {
		if act, ok := f.(model.FactActivityObserved); ok && act.SID == "" && act.State == model.ActivityUnknown {
			unknowns++
		}
	}
	rt.mu.Unlock()

	rt.pollOnce(context.Background()) // 1st failure -> no Unknown yet
	if unknowns != 0 {
		t.Fatalf("expected 0 Unknown on 1st failure, got %d", unknowns)
	}
	rt.pollOnce(context.Background()) // 2nd consecutive failure -> emits Unknown!
	if unknowns != 1 {
		t.Fatalf("expected 1 Unknown on 2nd consecutive failure, got %d", unknowns)
	}

	// 2. Parent transcript.jsonl mtime > 15m, NOT running, NOT in hotSessions,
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

func TestHotSessionCoverageInvariantAndHealthyRecovery(t *testing.T) {
	// #466 P0(b) + P0(c):
	// 1. After 2 LS failures, next successful poll emits account-level ActivityHealthy.
	// 2. A hot session NOT returned by ListConversations MUST be queried via GetConversation
	//    and receive a per-session FactActivityObserved!
	failLS := true
	getConvCalls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failLS {
			http.Error(w, "ls down", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "ListConversations"):
			_, _ = w.Write([]byte(`{"conversations":[]}`))
		case strings.HasSuffix(r.URL.Path, "GetConversation"):
			getConvCalls++
			_, _ = w.Write([]byte(`{"conversation":{"conversationId":"hot-orphan-1","state":{"runState":"RUN_STATE_IDLE"}}}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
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
	rt.SetHotSessions([]string{"hot-orphan-1"})

	var facts []model.Fact
	rt.mu.Lock()
	rt.sink = func(f model.Fact) { facts = append(facts, f) }
	rt.mu.Unlock()

	// 2 consecutive failures -> ActivityUnknown
	rt.pollOnce(context.Background())
	rt.pollOnce(context.Background())

	// LS recovers -> must emit account-level ActivityHealthy AND query GetConversation for hot-orphan-1!
	facts = nil
	failLS = false
	rt.pollOnce(context.Background())

	if getConvCalls != 1 {
		t.Fatalf("P0(b) VIOLATION: expected GetConversation called once for unobserved hot session, got %d", getConvCalls)
	}
	var gotHealthy, gotOrphanIdle bool
	for _, f := range facts {
		if act, ok := f.(model.FactActivityObserved); ok {
			if act.SID == "" && act.State == model.ActivityHealthy {
				gotHealthy = true
			}
			if act.SID == "agy:hot-orphan-1" && act.State == model.ActivityIdle {
				gotOrphanIdle = true
			}
		}
	}
	if !gotHealthy || !gotOrphanIdle {
		t.Fatalf("expected ActivityHealthy=%v and hot-orphan-1 ActivityIdle=%v, got facts=%+v", gotHealthy, gotOrphanIdle, facts)
	}
}

func TestUnverifiedConversationServiceMethodRejected(t *testing.T) {
	// #534/#535: Unverified ConversationService RPC methods (like fabricated CancelConversation)
	// MUST be rejected locally with ErrorCodeUnsupported BEFORE making any HTTP request!
	httpCalls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpCalls++
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewSidecarClientWithConfig(Config{
		DataDir:   t.TempDir(),
		ConfigDir: t.TempDir(),
		LSAddress: strings.TrimPrefix(srv.URL, "http://"),
		CSRFToken: "tok",
	})
	err := c.callConversationService(context.Background(), "CancelConversation", map[string]any{"conversationId": "c1"}, nil)
	if err == nil {
		t.Fatalf("expected ErrorCodeUnsupported for unverified method CancelConversation")
	}
	if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeUnsupported {
		t.Fatalf("expected ErrorCodeUnsupported, got %v", err)
	}
	if httpCalls != 0 {
		t.Fatalf("expected 0 HTTP requests for unverified method, got %d", httpCalls)
	}
}

func TestV315ParseRetryAttemptOptionalMax(t *testing.T) {
	if a, m, ok := ParseRetryAttempt("API error (attempt 2): 503 Service Unavailable"); !ok || a != 2 || m != 0 {
		t.Fatalf("expected (2, 0, true), got (%d, %d, %v)", a, m, ok)
	}
	if a, m, ok := ParseRetryAttempt("API error (attempt 3/5): timeout"); !ok || a != 3 || m != 5 {
		t.Fatalf("expected (3, 5, true), got (%d, %d, %v)", a, m, ok)
	}
	if _, _, ok := ParseRetryAttempt("unrelated error message"); ok {
		t.Fatalf("expected false for unrelated message")
	}
}

func TestV315OnDemandFullTranscriptHydration(t *testing.T) {
	brainDir := t.TempDir()
	convID := "conv-full-1"
	compactPath := TranscriptPath(brainDir, convID)
	fullPath := FullTranscriptPath(compactPath)
	if err := os.MkdirAll(filepath.Dir(compactPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	compactLines := strings.Join([]string{
		`{"type":"USER_INPUT","step_index":0,"truncated_fields":["content"],"content":"short user <truncated 500 chars>"}`,
		`{"type":"PLANNER_RESPONSE","step_index":1,"truncated_fields":["thinking","response"],"thinking":"short think <truncated>","response":"short reply <truncated>"}`,
		`{"type":"TOOL_RESULT","step_index":2,"toolCallId":"tc-2","toolName":"run","truncated_fields":["output"],"output":"compact tool out <truncated>"}`,
		`{"type":"PLANNER_RESPONSE","step_index":3,"response":"plain non-truncated reply"}`,
	}, "\n") + "\n"
	fullLines := strings.Join([]string{
		`{"type":"USER_INPUT","step_index":0,"content":"FULL USER PROMPT CONTENT WITHOUT TRUNCATION"}`,
		`{"type":"PLANNER_RESPONSE","step_index":1,"thinking":"FULL THINKING CHAIN","response":"FULL PLANNER RESPONSE MARKDOWN"}`,
		`{"type":"TOOL_RESULT","step_index":2,"toolCallId":"tc-2","toolName":"run","output":"HUGE FULL TOOL OUTPUT THAT MUST NOT BE HYDRATED"}`,
	}, "\n") + "\n"

	if err := os.WriteFile(compactPath, []byte(compactLines), 0o644); err != nil {
		t.Fatalf("write compact: %v", err)
	}
	if err := os.WriteFile(fullPath, []byte(fullLines), 0o644); err != nil {
		t.Fatalf("write full: %v", err)
	}

	// 1. TailTranscriptFromOffset hydrates step_index 0 & 1, preserves compact lineNum ItemIDs, skips TOOL_RESULT
	parsed, newOff := TailTranscriptFromOffset(compactPath, CanonicalSessionID(convID), "antigravity/default", convID, 0)
	if newOff <= 0 || len(parsed) != 4 {
		t.Fatalf("expected 4 parsed entries, got %d (off=%d)", len(parsed), newOff)
	}
	if parsed[0].Items[0].ItemID != convID+"-L1" || parsed[0].Items[0].Text != "FULL USER PROMPT CONTENT WITHOUT TRUNCATION" {
		t.Fatalf("step 0 USER_INPUT not hydrated or bad ID: %+v", parsed[0].Items[0])
	}
	if len(parsed[1].Items) != 2 ||
		parsed[1].Items[0].ItemID != convID+"-L2-think" || parsed[1].Items[0].Text != "FULL THINKING CHAIN" ||
		parsed[1].Items[1].ItemID != convID+"-L2" || parsed[1].Items[1].Text != "FULL PLANNER RESPONSE MARKDOWN" {
		t.Fatalf("step 1 PLANNER_RESPONSE not hydrated or bad IDs: %+v", parsed[1].Items)
	}
	if parsed[2].Items[0].ToolCall == nil || parsed[2].Items[0].ToolCall.ResultPreview != "compact tool out <truncated>" {
		t.Fatalf("TOOL_RESULT must NOT be hydrated from full transcript: %+v", parsed[2].Items[0])
	}
	if parsed[3].Items[0].Text != "plain non-truncated reply" {
		t.Fatalf("non-truncated line changed unexpectedly: %+v", parsed[3].Items[0])
	}

	// 2. ReadTranscriptPage slices first and hydrates only page items with preserved ItemIDs
	page1, hasMore, nextCur := ReadTranscriptPage(brainDir, convID, "", 2)
	if !hasMore || nextCur == "" || len(page1) != 2 {
		t.Fatalf("unexpected page1: len=%d hasMore=%v nextCur=%q", len(page1), hasMore, nextCur)
	}
	page2, _, _ := ReadTranscriptPage(brainDir, convID, nextCur, 3)
	foundFullResp := false
	foundFullUser := false
	for _, it := range page2 {
		if it.ItemID == convID+"-L2" && it.Text == "FULL PLANNER RESPONSE MARKDOWN" {
			foundFullResp = true
		}
		if it.ItemID == convID+"-L1" && it.Text == "FULL USER PROMPT CONTENT WITHOUT TRUNCATION" {
			foundFullUser = true
		}
	}
	if !foundFullResp || !foundFullUser {
		t.Fatalf("page2 did not hydrate step 0/1 with preserved compact IDs: %+v", page2)
	}

	// 3. Missing transcript_full.jsonl gracefully falls back to compact lines
	_ = os.Remove(fullPath)
	fallbackParsed, _ := TailTranscriptFromOffset(compactPath, CanonicalSessionID(convID), "antigravity/default", convID, 0)
	if len(fallbackParsed) != 4 || !strings.Contains(fallbackParsed[0].Items[0].Text, "short user") {
		t.Fatalf("expected smooth compact fallback when transcript_full.jsonl is absent, got %+v", fallbackParsed)
	}
}

func TestV315ColdPaginationRetryLifecycle(t *testing.T) {
	brainDir := t.TempDir()
	convID := "conv-retry-1"
	compactPath := TranscriptPath(brainDir, convID)
	if err := os.MkdirAll(filepath.Dir(compactPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	lines := strings.Join([]string{
		`{"type":"ERROR_MESSAGE","message":"API error (attempt 1): 503"}`,
		`{"type":"ERROR_MESSAGE","message":"API error (attempt 2): 503"}`,
		`{"type":"PLANNER_RESPONSE","response":"Recovered answer"}`,
		`{"type":"ERROR_MESSAGE","message":"API error (attempt 1): 500"}`,
		`{"type":"USER_INPUT","content":"new prompt"}`,
		`{"type":"ERROR_MESSAGE","message":"API error (attempt 1): 429"}`,
	}, "\n") + "\n"
	if err := os.WriteFile(compactPath, []byte(lines), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	items, _, _ := ReadTranscriptPage(brainDir, convID, "", 20)
	// Expected items:
	// 0: RetryNotice (Completed, RecoveredAttempts=2, IsRetrying=false)
	// 1: Markdown ("Recovered answer")
	// 2: RetryNotice (Failed, RetryingAttempt=1, IsRetrying=false)
	// 3: UserMessage ("new prompt")
	// 4: RetryNotice (InProgress, RetryingAttempt=1, IsRetrying=true)
	if len(items) != 5 {
		t.Fatalf("expected 5 items, got %d: %+v", len(items), items)
	}
	if items[0].Kind != model.ItemKindRetryNotice || items[0].Status != model.ItemStatusCompleted ||
		items[0].RetryInfo == nil || items[0].RetryInfo.IsRetrying || items[0].RetryInfo.RecoveredAttempts != 2 {
		t.Fatalf("item[0] expected recovered RetryNotice(2), got %+v (ri=%+v)", items[0], items[0].RetryInfo)
	}
	if items[2].Kind != model.ItemKindRetryNotice || items[2].Status != model.ItemStatusFailed ||
		items[2].RetryInfo == nil || items[2].RetryInfo.IsRetrying {
		t.Fatalf("item[2] expected failed RetryNotice, got %+v (ri=%+v)", items[2], items[2].RetryInfo)
	}
	if items[4].Kind != model.ItemKindRetryNotice || items[4].Status != model.ItemStatusInProgress ||
		items[4].RetryInfo == nil || !items[4].RetryInfo.IsRetrying {
		t.Fatalf("item[4] expected trailing InProgress RetryNotice, got %+v (ri=%+v)", items[4], items[4].RetryInfo)
	}
}

func TestV316ScanTranscriptReferencedFilesWithFullHydrationAndMtimeCache(t *testing.T) {
	brainDir := t.TempDir()
	convID := "conv-ref-1"
	compactPath := TranscriptPath(brainDir, convID)
	fullPath := FullTranscriptPath(compactPath)
	if err := os.MkdirAll(filepath.Dir(compactPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	compactLines := strings.Join([]string{
		`{"type":"PLANNER_RESPONSE","step_index":0,"truncated_fields":["response"],"response":"truncated <truncated 100 bytes>"}`,
		`{"type":"TOOL_RESULT","step_index":1,"toolCallId":"t1","output":"file:///C:/Users/tester/Desktop/tool_noise.yaml"}`,
		`{"type":"USER_INPUT","step_index":2,"content":"check file:///C:/Users/tester/Desktop/user_ref.yaml"}`,
	}, "\n") + "\n"
	fullLines := `{"type":"PLANNER_RESPONSE","step_index":0,"response":"Done! See [sample-config.yaml](file:///C:/Users/tester/Desktop/sample-config.yaml#L1-L10)"}` + "\n"

	if err := os.WriteFile(compactPath, []byte(compactLines), 0o644); err != nil {
		t.Fatalf("write compact: %v", err)
	}
	if err := os.WriteFile(fullPath, []byte(fullLines), 0o644); err != nil {
		t.Fatalf("write full: %v", err)
	}

	paths, mtime1, scanned := ScanTranscriptReferencedFiles(brainDir, convID, 0)
	if !scanned || mtime1 == 0 {
		t.Fatalf("expected scanned=true and non-zero mtime, got scanned=%v mtime=%d", scanned, mtime1)
	}
	joined := strings.Join(paths, "|")
	if !strings.Contains(joined, "sample-config.yaml") || !strings.Contains(joined, "user_ref.yaml") {
		t.Fatalf("expected hydrated sample-config.yaml and user_ref.yaml, got %+v", paths)
	}
	if strings.Contains(joined, "tool_noise.yaml") {
		t.Fatalf("TOOL_RESULT file:// URI must NOT be extracted, got %+v", paths)
	}

	// Second call with same mtime -> cache hit (scanned=false)
	paths2, mtime2, scanned2 := ScanTranscriptReferencedFiles(brainDir, convID, mtime1)
	if scanned2 || mtime2 != mtime1 || len(paths2) != 0 {
		t.Fatalf("expected mtime cache hit, got scanned=%v mtime=%d paths=%+v", scanned2, mtime2, paths2)
	}
}

func TestUserInputSourceTime(t *testing.T) {
	for field, want := range map[string]int64{`"created_at":1700000000000,`: 1700000000000, `"metadata":{"ts":1700000000},`: 1700000000000, "": 0} {
		line := `{` + field + `"type":"USER_INPUT","userInput":{"text":"repeat"}}`
		parsed := ParseTranscriptLine("s", "a", "c", 1, line)
		if len(parsed.Items) != 1 || parsed.Items[0].StartedAtMs != want || parsed.Items[0].UpdatedAtMs != want {
			t.Fatal(parsed.Items, want)
		}
	}
}

func TestPlannerResponseSourceTime(t *testing.T) {
	for field, want := range map[string]int64{`"created_at":1700000000000,`: 1700000000000, `"metadata":{"ts":1700000000},`: 1700000000000, "": 0} {
		line := `{` + field + `"type":"PLANNER_RESPONSE","plannerResponse":{"thought":"thinking","response":"late","toolCalls":[{"id":"tool","name":"read_file","argumentsJson":"{}"}]}}`
		parsed := ParseTranscriptLine("s", "a", "c", 1, line)
		if len(parsed.Items) != 3 {
			t.Fatal(parsed.Items)
		}
		for _, item := range parsed.Items {
			if item.StartedAtMs != want || item.UpdatedAtMs != want {
				t.Fatal(item, want)
			}
		}
	}
}
