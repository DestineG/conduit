package antigravity

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestAgyUsage(t *testing.T) {
	data := []byte(`{"groups":[{"name":"Gemini Models","buckets":[
 {"window_id":"gemini-weekly","remaining_fraction":1,"reset_time":"2026-01-01T00:00:00Z"},
 {"id":"gemini-5h","remaining_fraction":0.93,"reset_time":1767225600000}]},
 {"name":"Claude and GPT models","buckets":[
 {"id":"3p-weekly","remaining_fraction":0},
 {"id":"3p-5h","remaining_fraction":1,"disabled":true}]}]}`)
	w, err := parseAgyUsage(data, 42)
	if err != nil || len(w) != 4 {
		t.Fatal(w, err)
	}
	if w[0].RemainingPercent != 93 || w[0].UsedPercent != 7 || w[0].GroupLabel != "Gemini" || w[0].ResetAtMs != 1767225600000 || w[1].ResetAtMs != w[0].ResetAtMs {
		t.Fatal(w)
	}
	if !w[2].Disabled || w[2].Note != "暂不适用" || w[2].GroupLabel != "Claude & GPT" || w[2].RemainingPercent != 0 || w[2].UsedPercent != 0 || w[3].UsedPercent != 100 || w[3].ResetAtMs != 0 {
		t.Fatal(w)
	}
	for _, v := range w {
		if v.AsOfMs != 42 || v.Stale || !v.HasOfficialQuota || v.Source != model.QuotaSourceOfficialQuota {
			t.Fatal(v)
		}
	}
	for _, bad := range []string{"", "{}", "[]", `{"id":"bad"}`, `{"buckets":[{"id":"a","remaining_fraction":"?"}]}`} {
		if _, err := parseAgyUsage([]byte(bad), 1); err == nil {
			t.Fatal(bad)
		}
	}
}

func TestAgyModels(t *testing.T) {
	var lines strings.Builder
	lines.WriteString("Fetching available models...\r\n")
	ids := []string{"gemini-4-neon", "gemini-4-carbon", "gemini-4-hydrogen", "claude-opus-5-5", "claude-sonnet-5-5"}
	for i, id := range ids {
		for _, e := range effortSuffixes {
			if e.id == "xhigh" && i != 0 && i != 2 {
				continue
			}
			lines.WriteString(strings.Repeat(id+"-"+e.id+"\tName ("+e.label+")\r\n", 2))
		}
	}
	lines.WriteString("gemini-pro-orchestrator-neon\tOrchestrator (Neon)\ngemini-pro-orchestrator\tOrchestrator (Carbon)")
	models, err := parseAgyModels([]byte(lines.String()))
	if err != nil || len(models) != 7 {
		t.Fatal(models, err)
	}
	for i, m := range models {
		if i >= 5 {
			if m.ReasoningEfforts != nil || m.DefaultReasoningEffort != "" || !strings.HasPrefix(m.DisplayName, "Orchestrator (") || UnfoldModelName(m.ModelID).ModelID != m.ModelID {
				t.Fatal(m)
			}
			continue
		}
		want := standardEfforts(i == 0 || i == 2)
		if m.ModelID != ids[i] || m.DisplayName != "Name" || len(m.ReasoningEfforts) != len(want) || m.DefaultReasoningEffort != "medium" {
			t.Fatal(m)
		}
		for j, opt := range m.ReasoningEfforts {
			flat := m.ModelID + "-" + opt.ID
			if opt.ID != want[j].ID || FoldModelSelection(UnfoldModelName(flat)) != flat {
				t.Fatal(flat)
			}
		}
	}
	r := &Runtime{client: &SidecarClient{}}
	ctx := context.Background()
	if len(r.models(ctx)) != 7 {
		t.Fatal("cold fallback")
	}
	if r.validateSelection(ctx, &model.ModelSelection{ModelID: ids[1], ReasoningEffort: "xhigh"}) == nil {
		t.Fatal("carbon xhigh accepted")
	}
	if FoldModelSelection(&model.ModelSelection{ModelID: ids[2] + "-low", ReasoningEffort: "high"}) != ids[2]+"-high" {
		t.Fatal("double fold")
	}
	r.catalog.good = models[:1]
	r.catalog.next = time.Time{}
	if len(r.models(ctx)) != 1 || !r.catalog.next.After(time.Now()) {
		t.Fatal("warm fallback")
	}
	if _, err := r.client.runAgy(ctx, "invalid"); err == nil {
		t.Fatal("unguarded command")
	}
}

func TestAgyTranscriptSystemRows(t *testing.T) {
	parse := func(s string) ParsedTranscriptLine { return ParseTranscriptLine("sid", "acc", "conv", 1, s) }
	var ignored string
	for _, typ := range []string{" checkpoint ", "COMPACTION", "CONTEXT_SUMMARY", "SYSTEM", "SYSTEM_MESSAGE", "GENERIC", "UNKNOWN"} {
		src := "agent"
		if typ == "UNKNOWN" {
			src = " system "
		}
		row := `{"type":"` + typ + `","source":"` + src + `","content":"secret"}`
		if len(parse(row).Items) > 0 {
			t.Fatal(row)
		}
		ignored += row + "\n"
	}
	path := filepath.Join(t.TempDir(), "transcript.jsonl")
	if err := os.WriteFile(path, []byte(ignored), 0600); err != nil {
		t.Fatal(err)
	}
	if rows, off := TailTranscriptFromOffset(path, "sid", "acc", "conv", 0); len(rows) != 0 || off != int64(len(ignored)) {
		t.Fatal(rows, off)
	}
	if parse(`{"source":"SYSTEM","type":"ERROR_MESSAGE","message":"API error (attempt 1): 503"}`).RetryFact == nil {
		t.Fatal("missing retry")
	}
	for _, row := range []string{`{"source":"SYSTEM","type":"TOOL_CALL","name":"read"}`, `{"source":"SYSTEM","type":"TOOL_RESULT","result":"ok"}`, `{"type":"USER_INPUT","source":"SYSTEM","media":[{"mime_type":"image/jpeg","uri":"pic.jpg"}]}`} {
		if len(parse(row).Items) != 1 {
			t.Fatal(row)
		}
	}
}
