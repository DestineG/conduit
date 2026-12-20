package usage

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

// Same first nonzero delta. v1 counted a preceding zero in its ordinal.
func TestS4R18RetainedPromotion(t *testing.T) {
	const header = "2026-01-01T00:00:00Z"
	const log = `{"type":"session_meta","timestamp":"2026-01-01T00:00:00Z","payload":{"id":"same","source":"cli"}}
{"type":"turn_context","payload":{"turn_id":"t","model":"m"}}
{"type":"event_msg","timestamp":"2026-01-01T00:00:30Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":90,"cached_input_tokens":30,"output_tokens":10}}}}`
	ts := time.Date(2026, 1, 1, 0, 0, 30, 0, time.UTC).UnixMilli()
	for _, mode := range []string{"shifted", "mixed", "aligned-control", "distinct-control", "repeat-control"} {
		t.Run(mode, func(t *testing.T) {
			l := driver.SourceLayout{Tree: "sessions"}
			c, a, b := s4Sources(t, l)
			check := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			root := t.TempDir()
			check(os.Mkdir(filepath.Join(root, "sessions"), 0700))
			extra, e := sources.Resolve("test", l, sources.Candidate{Path: root}, model.SourceKindDiscovered, t.TempDir())
			check(e)
			check(c.DB.UpsertDiscoveredSources("test", []model.DataSource{extra}))
			state, e := c.DB.ListDataSources("test")
			check(e)
			v, e := c.DB.ApplyDataSourceUpdate(store.DataSourceUpdate{AgentID: "test", ExpectedConfigRev: state.ConfigRev, Selections: []model.SourceSelection{{SourceID: extra.SourceID, UsageEnabled: true}}})
			check(e)
			for _, d := range v.State.Sources {
				if d.SourceID == extra.SourceID {
					extra = d
				}
			}
			if !extra.UsageEnabled {
				t.Fatal("need three selected sources")
			}
			const path = "sessions/a.jsonl"
			for j, d := range []model.DataSource{b, extra} {
				ord := 1 + j
				if mode == "aligned-control" {
					ord = 1
				}
				h := header
				if j == 1 && mode == "distinct-control" {
					h = "2026-01-01T00:00:01Z"
				}
				cur := model.UsageScanCursor{SourceID: d.SourceID, SourceGen: d.UsageGen, FileKey: sources.Hash("file", path),
					RelPath: path, FileIdentity: "old", NativeID: "same", Purpose: "usage", ParserVersion: 1, ScanGeneration: 1, ActiveGeneration: 1,
					LineNo: int64(ord + 2), ParserStateJSON: fmt.Sprintf(`{"Header":%q,"Native":"same","Turn":"t","Ordinal":%d}`, h, ord)}
				disc := sources.Hash("cdx-delta", fmt.Sprint(ts), "t", "90/30/10/0/0", fmt.Sprint(ord))
				row := model.UsageObservation{AgentID: d.AgentID, SourceID: d.SourceID, NativeID: "same", TurnID: "t", TsMs: ts,
					InputTokens: 60, CacheReadTokens: 30, OutputTokens: 10, Calls: 1, ModelID: "m"}
				if j == 0 && mode == "mixed" {
					cur.ParserVersion = 2
					key := sources.Hash("cdx-delta", "same", h, fmt.Sprint(ts), "t", "60/30/10/0/0")
					disc = sources.Hash(key, "1")
				}
				row.EventID = sources.Hash("event-v1", d.AgentID, d.SourceID, "same", disc)
				row.CopyKey = sources.Hash("copy-v1", d.AgentID, "same", h, fmt.Sprint(ts), disc, "60/30/10/0/0")
				rows := []model.UsageObservation{row}
				if mode == "repeat-control" && j == 0 {
					// A second real occurrence on B must survive promotion, even
					// when its ordinal matches the first occurrence on C.
					extraDisc := sources.Hash("cdx-delta", fmt.Sprint(ts), "t", "90/30/10/0/0", "2")
					repeat := row
					repeat.EventID = sources.Hash("event-v1", d.AgentID, d.SourceID, "same", extraDisc)
					repeat.CopyKey = sources.Hash("copy-v1", d.AgentID, "same", h, fmt.Sprint(ts), extraDisc, "60/30/10/0/0")
					rows = append(rows, repeat)
					cur.LineNo++
					cur.ParserStateJSON = fmt.Sprintf(`{"Header":%q,"Native":"same","Turn":"t","Ordinal":2}`, h)
				}
				_, e := c.DB.CommitUsageBatch(store.UsageBatch{Cursor: cur, Observations: rows})
				check(e)
				c.Scan(t.Context(), d, l, true)
			}
			s4Write(t, a, path, log)
			if n := c.Scan(t.Context(), a, l, true); n != 1 {
				t.Fatal(n)
			}
			stats := func(phase string) *model.UsageStatsReport {
				r, e := c.DB.QueryUsageStats("all", "test", "", time.Now())
				check(e)
				t.Logf("%s tokens=%d calls=%d incomplete=%v", phase, r.TotalTokens, r.Calls, r.Incomplete)
				return r
			}
			before := stats("all three")
			want := int64(100)
			if mode == "distinct-control" || mode == "repeat-control" {
				want = 200
			}
			if before.TotalTokens != want {
				t.Fatal("baseline")
			}
			state, e = c.DB.ListDataSources("test")
			check(e)
			v, e = c.DB.ApplyDataSourceUpdate(store.DataSourceUpdate{AgentID: "test", ExpectedConfigRev: state.ConfigRev, Selections: []model.SourceSelection{{SourceID: a.SourceID, SessionsEnabled: true}}})
			check(e)
			if v.RetractedUsageRows != 1 {
				t.Fatal(v.RetractedUsageRows)
			}
			c.Scan(t.Context(), b, l, true)
			c.Scan(t.Context(), extra, l, true)
			after := stats("two retained")
			if after.TotalTokens != want || before.Calls != after.Calls {
				t.Error("withdrawing a copy increased the total")
			}
		})
	}
}
