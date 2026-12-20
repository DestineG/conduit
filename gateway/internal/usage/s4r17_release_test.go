package usage

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestS4R17RetainedOrdinal(t *testing.T) {
	const path = "sessions/a.jsonl"
	const header = "2026-01-01T00:00:00Z"
	const meta = `{"type":"session_meta","timestamp":"2026-01-01T00:00:00Z","payload":{"id":"same","source":"cli"}}
{"type":"turn_context","payload":{"turn_id":"t","model":"m"}}
`
	const delta = `{"type":"event_msg","timestamp":"2026-01-01T00:00:30Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":90,"cached_input_tokens":30,"output_tokens":10}}}}`
	const zero = `{"type":"event_msg","timestamp":"2026-01-01T00:00:20Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":0,"output_tokens":0}}}}
`
	ts := time.Date(2026, 1, 1, 0, 0, 30, 0, time.UTC).UnixMilli()
	for _, route := range []string{"extra-prefix", "reverse-prefix", "distinct-header", "distinct-counters", "two-generations", "identical-control", "repeat-control"} {
		t.Run(route, func(t *testing.T) {
			layout := driver.SourceLayout{Tree: "sessions"}
			c, a, b := s4Sources(t, layout)
			repeats := 1
			if route == "two-generations" || route == "repeat-control" {
				repeats = 2
			}
			// Exact v1 rows for B, which remains selected but unavailable.
			cur := model.UsageScanCursor{SourceID: b.SourceID, SourceGen: b.UsageGen, FileKey: sources.Hash("file", path), RelPath: path, FileIdentity: "prior", NativeID: "same", Purpose: "usage", ParserVersion: 1, ScanGeneration: 1, ActiveGeneration: 1}
			var rows []model.UsageObservation
			start := 1
			if route == "reverse-prefix" {
				start++
			}
			for i := start; i < start+repeats; i++ {
				disc := sources.Hash("cdx-delta", fmt.Sprint(ts), "t", "90/30/10/0/0", fmt.Sprint(i))
				rows = append(rows, model.UsageObservation{AgentID: b.AgentID, SourceID: b.SourceID, NativeID: "same", TurnID: "t", TsMs: ts, InputTokens: 60, CacheReadTokens: 30, OutputTokens: 10, Calls: 1,
					EventID: sources.Hash("event-v1", b.AgentID, b.SourceID, "same", disc),
					CopyKey: sources.Hash("copy-v1", b.AgentID, "same", header, fmt.Sprint(ts), disc, "60/30/10/0/0")})
			}
			if _, err := c.DB.CommitUsageBatch(store.UsageBatch{Cursor: cur, Observations: rows}); err != nil {
				t.Fatal(err)
			}
			check := func(stage string) {
				r, err := c.DB.QueryUsageStats("all", "test", "", time.Now())
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("%s tokens=%d calls=%d", stage, r.TotalTokens, r.Calls)
				calls, tokens := int64(repeats), 100*int64(repeats)
				if stage == "A + B" {
					switch route {
					case "distinct-header":
						calls++
						tokens += 100
					case "distinct-counters":
						calls++
						tokens += 101
					}
				}
				if r.Calls != calls || r.TotalTokens != tokens {
					t.Errorf("want %d calls, %d tokens", calls, tokens)
				}
			}
			check("B alone before")
			c.Scan(t.Context(), b, layout, true)
			scan := func(data string) {
				content := meta + data
				switch route {
				case "distinct-header":
					content = strings.Replace(content, header, "2026-01-01T00:00:01Z", 1)
				case "distinct-counters":
					content = strings.Replace(content, ":90", ":91", 1)
				}
				s4Write(t, a, path, content)
				c.Scan(t.Context(), a, layout, true)
				check("A + B")
			}
			if route != "extra-prefix" {
				scan(delta)
			}
			if route == "extra-prefix" || route == "two-generations" {
				scan(zero + delta)
				scan(delta)
				scan(strings.Repeat(zero, 5) + delta)
			}
			state, e := c.DB.ListDataSources("test")
			if e != nil {
				t.Fatal(e)
			}
			if _, e = c.DB.ApplyDataSourceUpdate(store.DataSourceUpdate{AgentID: "test", ExpectedConfigRev: state.ConfigRev, Selections: []model.SourceSelection{{SourceID: a.SourceID, SessionsEnabled: true}}}); e != nil {
				t.Fatal(e)
			}
			check("B alone after")
		})
	}
}
