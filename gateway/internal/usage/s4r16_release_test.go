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

func TestS4R16RetainedDelta(t *testing.T) {
	const path = "sessions/a.jsonl"
	const header = "2026-01-01T00:00:00Z"
	const meta = `{"type":"session_meta","timestamp":"2026-01-01T00:00:00Z","payload":{"id":"same","source":"cli"}}
{"type":"turn_context","payload":{"turn_id":"t","model":"m"}}
`
	const delta = `{"type":"event_msg","timestamp":"2026-01-01T00:00:30Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":90,"cached_input_tokens":30,"output_tokens":10}}}}`
	ts := time.Date(2026, 1, 1, 0, 0, 30, 0, time.UTC).UnixMilli()
	for _, route := range []string{"retained", "repeat", "staged", "both-online-control", "different-control"} {
		t.Run(route, func(t *testing.T) {
			l := driver.SourceLayout{Tree: "sessions"}
			c, a, b := s4Sources(t, l)
			for _, d := range []model.DataSource{a, b} {
				cur := model.UsageScanCursor{SourceID: d.SourceID, SourceGen: d.UsageGen, FileKey: sources.Hash("file", path), RelPath: path, FileIdentity: "prior", NativeID: "same", Purpose: "usage", ParserVersion: 1, ScanGeneration: 1, ActiveGeneration: 1}
				input := int64(90)
				if d.SourceID == b.SourceID && route == "different-control" {
					input++
				}
				// 075569b hashed the gross counters plus file ordinal before cache subtraction.
				disc := sources.Hash("cdx-delta", fmt.Sprint(ts), "t", fmt.Sprintf("%d/30/10/0/0", input), "1")
				row := model.UsageObservation{AgentID: d.AgentID, SourceID: d.SourceID, NativeID: "same", TurnID: "t", ModelID: "m", ModelLabel: "m", TsMs: ts, InputTokens: input - 30, CacheReadTokens: 30, OutputTokens: 10, Calls: 1,
					EventID: sources.Hash("event-v1", d.AgentID, d.SourceID, "same", disc),
					CopyKey: sources.Hash("copy-v1", d.AgentID, "same", header, fmt.Sprint(ts), disc, fmt.Sprintf("%d/30/10/0/0", input-30))}
				if _, e := c.DB.CommitUsageBatch(store.UsageBatch{Cursor: cur, Observations: []model.UsageObservation{row}}); e != nil {
					t.Fatal(e)
				}
			}
			check := func(stage string, total, calls int64) {
				r, e := c.DB.QueryUsageStats("all", "test", "", time.Now())
				if e != nil {
					t.Fatal(e)
				}
				if r.Incomplete != (stage != "v1" && route != "both-online-control") {
					t.Errorf("%s: incomplete=%v", stage, r.Incomplete)
				}
				if r.TotalTokens != total || r.Calls != calls {
					t.Errorf("expected %d tokens, %d calls", total, calls)
				}
			}
			total, calls, bTokens := int64(100), int64(1), int64(100)
			if route == "different-control" {
				total, calls, bTokens = 201, 2, 101
			}
			check("v1", total, calls)
			data := meta + delta
			if route == "repeat" {
				data += "\n" + delta
				total, calls = 200, 2
			}
			if route == "staged" {
				// Publish aliases from earlier batches even when the final batch has no observations.
				data += strings.Repeat("\n{}", 260)
			}
			s4Write(t, a, path, data)
			if route == "both-online-control" {
				s4Write(t, b, path, meta+delta)
			}
			for range 2 {
				c.Scan(t.Context(), a, l, true)
				c.Scan(t.Context(), b, l, true)
			}
			check("after two scans", total, calls)
			state, e := c.DB.ListDataSources("test")
			if e != nil {
				t.Fatal(e)
			}
			if _, e = c.DB.ApplyDataSourceUpdate(store.DataSourceUpdate{AgentID: "test", ExpectedConfigRev: state.ConfigRev, Selections: []model.SourceSelection{{SourceID: a.SourceID, SessionsEnabled: true}}}); e != nil {
				t.Fatal(e)
			}
			check("only B", bTokens, 1)
		})
	}
}
