package usage

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

const s4r22Head = `{"type":"session_meta","timestamp":"2026-01-01T00:00:00Z","payload":{"id":"same","source":"cli"}}
{"type":"turn_context","payload":{"turn_id":"t","model":"m"}}
`
const s4r22Prev = `{"type":"event_msg","timestamp":"2026-01-01T00:00:10Z","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":200,"total_tokens":200},"last_token_usage":{"input_tokens":200}}}}
`
const s4r22Row = `{"type":"event_msg","timestamp":"2026-01-01T00:00:30Z","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":90,"output_tokens":10,"total_tokens":100},"last_token_usage":{"input_tokens":90,"output_tokens":10}}}}`
const s4r22Delta = `{"type":"event_msg","timestamp":"2026-01-01T00:00:30Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":90,"output_tokens":10}}}}`
const s4r22Path = "sessions/rollout.jsonl"

func TestS4R22CumulativeCopies(t *testing.T) {
	for _, mode := range []string{"shorter-first", "longer-first", "same-prefix-control", "different-time-control", "no-reset-control"} {
		t.Run(mode, func(t *testing.T) {
			check := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			path := filepath.Join(t.TempDir(), "copy.db")
			l := driver.SourceLayout{Tree: "sessions"}
			c, a, b := s4SourcesAt(t, l, path)
			prefix := s4r22Prev
			var expected int64 = 300
			var calls int64 = 2
			row := s4r22Row
			if mode == "no-reset-control" {
				row = strings.Replace(strings.Replace(row, `"input_tokens":90`, `"input_tokens":290`, 1), `"total_tokens":100`, `"total_tokens":300`, 1)
			}
			short := s4r22Head + row
			if mode == "same-prefix-control" {
				short = s4r22Head + prefix + s4r22Row
			}
			if mode == "different-time-control" {
				short = strings.Replace(short, "00:00:30", "00:00:31", 1)
				expected += 100
				calls++
			}
			s4Write(t, a, s4r22Path, short)
			s4Write(t, b, s4r22Path, s4r22Head+prefix+row)
			if mode == "longer-first" {
				c.Scan(t.Context(), b, l, true)
			}
			c.Scan(t.Context(), a, l, true)
			c.Scan(t.Context(), b, l, true)
			check(c.DB.Close())
			var err error
			c.DB, err = store.Open(path)
			check(err)
			defer c.DB.Close()
			c.Scan(t.Context(), a, l, true)
			c.Scan(t.Context(), b, l, true)
			r, e := c.DB.QueryUsageStats("all", "test", "", time.Now())
			check(e)
			t.Logf("selected=%d/%d want=%d/%d incomplete=%v", r.TotalTokens, r.Calls, expected, calls, r.Incomplete)
			if r.TotalTokens != expected || r.Calls != calls || r.Incomplete {
				t.Error("same post-reset event counted twice")
			}
			state, e := c.DB.ListDataSources("test")
			check(e)
			_, e = c.DB.ApplyDataSourceUpdate(store.DataSourceUpdate{AgentID: "test", ExpectedConfigRev: state.ConfigRev, Selections: []model.SourceSelection{{SourceID: a.SourceID, SessionsEnabled: true}}})
			check(e)
			r, e = c.DB.QueryUsageStats("all", "test", "", time.Now())
			check(e)
			t.Logf("retained long file only=%d/%d", r.TotalTokens, r.Calls)
			if mode != "different-time-control" && (r.TotalTokens != expected || r.Calls != calls) {
				t.Fatal("long file alone must be exact")
			}
		})
	}
}

func TestS4R22DeferredRepeats(t *testing.T) {
	for _, mode := range []string{"reset", "unknown-prefix", "classified-control", "metadata-control", "first-total-control", "other-time-control"} {
		t.Run(mode, func(t *testing.T) {
			check := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			path := filepath.Join(t.TempDir(), "upgrade.db")
			l := driver.SourceLayout{Tree: "sessions"}
			c, a, b := s4SourcesAt(t, l, path)
			prior, total := s4r22Prev, s4r22Row
			if mode == "first-total-control" {
				prior = ""
			}
			if mode == "unknown-prefix" {
				prior = ""
				total = strings.Replace(strings.Replace(total, `"input_tokens":90`, `"input_tokens":290`, 1), `"total_tokens":100`, `"total_tokens":300`, 1)
			}
			s4Write(t, b, s4r22Path, s4r22Head+prior+total)
			c.Scan(t.Context(), b, l, true)
			r, e := c.DB.QueryUsageStats("all", "test", "", time.Now())
			check(e)
			if r.TotalTokens != 300 && prior != "" || r.TotalTokens != 100 && prior == "" {
				t.Fatal("wrong baseline")
			}
			const repeat int64 = 3
			base, calls := r.TotalTokens, r.Calls
			exec := func(s string) {
				db, e := sql.Open("sqlite", path)
				check(e)
				_, e = db.Exec(s)
				check(e)
				check(db.Close())
			}
			exec(`CREATE TRIGGER stop_swap BEFORE INSERT ON usage_scan_cursors WHEN NEW.active_generation=2 BEGIN SELECT RAISE(ABORT,'stop'); END`)
			s4Write(t, b, s4r22Path, s4r22Head+strings.Repeat("{}\n", 254)+total)
			c.Scan(t.Context(), b, l, true)
			exec("DROP TRIGGER stop_swap")
			key := sources.Hash("file", s4r22Path)
			cur, e := c.DB.GetUsageScanCursor(b.SourceID, key, "usage")
			check(e)
			if cur.LineNo != 256 || cur.ActiveGeneration != 1 || cur.ScanGeneration != 2 {
				t.Fatal("wrong checkpoint")
			}
			check(os.Rename(filepath.Join(b.RootPath, s4r22Path), filepath.Join(b.RootPath, "offline")))
			check(c.DB.Close())
			if mode != "classified-control" {
				exec("UPDATE usage_ledger SET counter_flags=0")
			}
			if mode != "metadata-control" {
				exec("ALTER TABLE usage_scan_cursors DROP COLUMN active_parser_state_json; ALTER TABLE usage_scan_cursors DROP COLUMN active_line_no")
			}
			c.DB, e = store.Open(path)
			check(e)
			defer func() { check(c.DB.Close()) }()
			c.Scan(t.Context(), b, l, true)
			delta := s4r22Delta
			if mode == "other-time-control" {
				delta = strings.Replace(delta, "00:00:30", "00:00:31", 1)
			}
			s4Write(t, a, s4r22Path, s4r22Head+strings.TrimSpace(strings.Repeat(delta+"\n", int(repeat))))
			for i := 0; i < 6; i++ {
				c.Scan(t.Context(), a, l, true)
				if i == 2 {
					check(c.DB.Close())
					c.DB, e = store.Open(path)
					check(e)
				}
			}
			cur, e = c.DB.GetUsageScanCursor(a.SourceID, key, "usage")
			check(e)
			var state parser
			check(json.Unmarshal([]byte(cur.ParserStateJSON), &state))
			for _, v := range state.PendingDeltas {
				for _, n := range v.Search.Through {
					t.Logf("pending=%d through=%d", len(v.Rows), n)
				}
			}
			r, e = c.DB.QueryUsageStats("all", "test", "", time.Now())
			check(e)
			t.Logf("baseline=%d/%d current=%d/%d line=%d incomplete=%v", base, calls, r.TotalTokens, r.Calls, cur.LineNo, r.Incomplete)
			// One retained candidate could cover no more than one occurrence.
			if r.TotalTokens < base+(repeat-1)*100 || r.Calls < calls+repeat-1 {
				t.Error("one unresolved peer hid even the independent repeated calls")
			}
			src, e := c.DB.ListDataSources("test")
			check(e)
			_, e = c.DB.ApplyDataSourceUpdate(store.DataSourceUpdate{AgentID: "test", ExpectedConfigRev: src.ConfigRev, Selections: []model.SourceSelection{{SourceID: b.SourceID}}})
			check(e)
			c.Scan(t.Context(), a, l, true)
			r, e = c.DB.QueryUsageStats("all", "test", "", time.Now())
			check(e)
			t.Logf("after retracting offline peer=%d/%d", r.TotalTokens, r.Calls)
			if r.TotalTokens != repeat*100 || r.Calls != repeat {
				t.Fatal("incorrect independent count")
			}
		})
	}
}
