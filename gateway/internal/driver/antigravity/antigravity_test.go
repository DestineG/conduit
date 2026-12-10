package antigravity

import (
	"os"
	"path/filepath"
	"testing"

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
