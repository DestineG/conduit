package usage

import (
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestS4R15DeltaIdentity(t *testing.T) {
	const header = `{"type":"session_meta","timestamp":"2026-01-01T00:00:00Z","payload":{"id":"same","source":"cli"}}` + "\n" + `{"type":"turn_context","payload":{"turn_id":"t","model":"m"}}` + "\n"
	const delta = `{"type":"event_msg","timestamp":"2026-01-01T00:00:30Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":90,"cached_input_tokens":30,"output_tokens":10}}}}`
	const empty = `{"type":"event_msg","timestamp":"2026-01-01T00:00:10Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":0,"output_tokens":0}}}}` + "\n"
	const prior = `{"type":"event_msg","timestamp":"2026-01-01T00:00:05Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":20}}}}` + "\n"
	for _, tc := range []struct {
		route, extra  string
		tokens, calls int64
	}{
		{"incremental", prior, 220, 3},
		{"upgrade", prior, 120, 2},
		{"zero", empty, 100, 1},
		{"distinct", prior, 120, 2},
		{"exact-control", "", 100, 1},
		{"repeat-control", delta + "\n", 200, 2},
	} {
		t.Run(tc.route, func(t *testing.T) {
			l := driver.SourceLayout{Tree: "sessions"}
			c, a, b := s4Sources(t, l)
			s4Write(t, a, "sessions/a.jsonl", header+delta)
			const path = "sessions/b.jsonl"
			key := sources.Hash("file", path)
			if tc.route == "upgrade" {
				old := model.UsageScanCursor{SourceID: b.SourceID, SourceGen: b.UsageGen, FileKey: key, RelPath: path, FileIdentity: "legacy", Purpose: "usage", ParserVersion: 1, ScanGeneration: 1, ActiveGeneration: 1}
				stale := model.UsageObservation{AgentID: b.AgentID, SourceID: b.SourceID, NativeID: "same", EventID: "legacy", CopyKey: "legacy", TsMs: time.Now().UnixMilli(), Calls: 1, InputTokens: 100}
				if _, err := c.DB.CommitUsageBatch(store.UsageBatch{Cursor: old, Observations: []model.UsageObservation{stale}}); err != nil {
					t.Fatal(err)
				}
			}
			s4Write(t, b, path, header+tc.extra+delta)
			c.Scan(t.Context(), a, l, true)
			c.Scan(t.Context(), b, l, true)
			if tc.route == "incremental" {
				s4Write(t, b, path, header+tc.extra+delta+"\n"+empty+delta)
				if n := c.Scan(t.Context(), b, l, true); n != 1 {
					t.Fatal("new observations", n)
				}
			}
			if n := c.Scan(t.Context(), b, l, true); n != 0 {
				t.Fatal("unchanged rescan", n)
			}
			wantGen := uint64(1)
			if tc.route == "upgrade" {
				wantGen = 2
			}
			cursor, err := c.DB.GetUsageScanCursor(b.SourceID, key, "usage")
			if err != nil || cursor.ParserVersion != 2 || cursor.ActiveGeneration != wantGen {
				t.Fatal(cursor, err)
			}
			r, e := c.DB.QueryUsageStats("all", "test", "", time.Now())
			if e != nil {
				t.Fatal(e)
			}
			if r.TotalTokens != tc.tokens || r.Calls != tc.calls || r.Incomplete {
				t.Errorf("same header, turn, timestamp and delta: total=%d calls=%d incomplete=%t, want %d/%d", r.TotalTokens, r.Calls, r.Incomplete, tc.tokens, tc.calls)
			}
			cur, e := c.DB.ListDataSources("test")
			if e != nil {
				t.Fatal(e)
			}
			_, e = c.DB.ApplyDataSourceUpdate(store.DataSourceUpdate{AgentID: "test", ExpectedConfigRev: cur.ConfigRev, Selections: []model.SourceSelection{{SourceID: a.SourceID, SessionsEnabled: true}}})
			if e != nil {
				t.Fatal(e)
			}
			r, e = c.DB.QueryUsageStats("all", "test", "", time.Now())
			if e != nil || r.TotalTokens != tc.tokens || r.Calls != tc.calls {
				t.Fatal(e, r)
			}
		})
	}
}
