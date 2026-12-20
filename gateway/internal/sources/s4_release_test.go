package sources

import (
	"os"
	"strings"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/driver/codex"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4BigHistoryRecord(t *testing.T) {
	l := new(codex.Driver).SourceLayout()
	rec := model.SessionRecord{SessionID: "s", AgentID: "codex", NativeID: "n", SourceID: "src", SourceReadOnly: true}
	p := t.TempDir() + "/rollout-fixture.jsonl"
	head := `{"type":"session_meta","payload":{"id":"n","source":"cli"}}
{"type":"response_item","timestamp":"2026-01-14T00:00:00Z","payload":{"type":"message","role":"user","content":[{"text":"before"}]}}
`
	if native, ok := l.Header([]byte(strings.Split(head, "\n")[0])); !ok || native != "n" {
		t.Fatal("header rejected")
	}
	tail := `{"type":"response_item","timestamp":"2026-01-14T00:01:00Z","payload":{"type":"message","role":"assistant","content":[{"text":"after"}]}}
`
	for _, n := range []int{100, (2 << 20) + 50} {
		for _, suffix := range []string{"\n" + tail, "\n", ""} {
			body := head + `{"type":"response_item","payload":{"type":"function_call_output","output":"` + strings.Repeat("a", n) + `"}}` + suffix
			if e := os.WriteFile(p, []byte(body), 0600); e != nil {
				t.Fatal(e)
			}
			f, e := os.Open(p)
			if e != nil {
				t.Fatal(e)
			}
			seen := map[string]int{}
			cursor := ""
			for i := 0; i < 5; i++ {
				pg, e := readPage(t.Context(), f, "id", l, rec, driver.HistoryPageReq{BeforeCursor: cursor, Limit: 40})
				if e != nil {
					t.Fatal(e)
				}
				for _, it := range pg.Items {
					seen[it.Text]++
				}
				t.Logf("output size=%d page=%d items=%d more=%t", n, i+1, len(pg.Items), pg.HasMore)
				if !pg.HasMore {
					break
				}
				if pg.NextCursor == "" || pg.NextCursor == cursor {
					t.Fatal("cursor stalled")
				}
				cursor = pg.NextCursor
			}
			f.Close()
			if seen["before"] != 1 || (len(suffix) > 1 && seen["after"] != 1) {
				t.Errorf("size %d, messages %v", n, seen)
			}
		}
	}
}
