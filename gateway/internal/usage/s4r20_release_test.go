package usage

import (
	"database/sql"
	"fmt"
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

// As in TestS4R19StagedPeer, B retained one v1 positive delta after
// zero-valued records. The restart can be the first open by W22.
func TestS4R20UpgradeStaged(t *testing.T) {
	for _, mode := range []string{"upgrade", "resume", "rewritten", "current-control", "stable-upgrade-control", "ordinal256-control"} {
		t.Run(mode, func(t *testing.T) {
			test := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			l := driver.SourceLayout{Tree: "sessions"}
			path := filepath.Join(t.TempDir(), "v7.db")
			c, a, b := s4SourcesAt(t, l, path)
			const rel = "sessions/rollout.jsonl"
			const h = "2026-01-01T00:00:00Z"
			const log = `{"type":"session_meta","timestamp":"2026-01-01T00:00:00Z","payload":{"id":"same","source":"cli"}}
{"type":"turn_context","payload":{"turn_id":"t","model":"m"}}
{"type":"event_msg","timestamp":"2026-01-01T00:00:30Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":90,"cached_input_tokens":30,"output_tokens":10}}}}`
			ts := time.Date(2026, 1, 1, 0, 0, 30, 0, time.UTC).UnixMilli()
			n := 257
			if mode == "resume" || mode == "rewritten" {
				n = deltaSearchBatch + 17
			}
			if mode == "ordinal256-control" {
				n = 256
			}
			cur := model.UsageScanCursor{SourceID: b.SourceID, SourceGen: b.UsageGen, FileKey: sources.Hash("file", rel), RelPath: rel, FileIdentity: "old", NativeID: "same", Purpose: "usage", ParserVersion: 1, ScanGeneration: 1, ActiveGeneration: 1, LineNo: int64(2 + n), ParserStateJSON: fmt.Sprintf(`{"Header":%q,"Native":"same","Turn":"t","Ordinal":%d}`, h, n)}
			disc := sources.Hash("cdx-delta", fmt.Sprint(ts), "t", "90/30/10/0/0", fmt.Sprint(n))
			row := model.UsageObservation{AgentID: b.AgentID, SourceID: b.SourceID, NativeID: "same", TurnID: "t", TsMs: ts, InputTokens: 60, CacheReadTokens: 30, OutputTokens: 10, Calls: 1, ModelID: "m", EventID: sources.Hash("event-v1", b.AgentID, b.SourceID, "same", disc), CopyKey: sources.Hash("copy-v1", b.AgentID, "same", h, fmt.Sprint(ts), disc, "60/30/10/0/0")}
			_, e := c.DB.CommitUsageBatch(store.UsageBatch{Cursor: cur, Observations: []model.UsageObservation{row}})
			test(e)
			if mode != "stable-upgrade-control" {
				// Stop the production scanner at publication of a real 257-line replacement.
				db, e := sql.Open("sqlite", path)
				test(e)
				_, e = db.Exec(`CREATE TRIGGER stop_swap BEFORE INSERT ON usage_scan_cursors WHEN NEW.active_generation=2 BEGIN SELECT RAISE(ABORT,'stop'); END`)
				test(e)
				last := strings.LastIndex(log, "\n") + 1
				s4Write(t, b, rel, log[:last]+strings.Repeat("{}\n", 254)+log[last:])
				c.Scan(t.Context(), b, l, true)
				_, e = db.Exec("DROP TRIGGER stop_swap")
				test(e)
				test(db.Close())
				stage, e := c.DB.GetUsageScanCursor(b.SourceID, cur.FileKey, "usage")
				test(e)
				if stage.ScanGeneration != 2 || stage.ActiveGeneration != 1 || stage.LineNo != 256 {
					t.Fatal("missing staged generation")
				}
				test(os.Rename(filepath.Join(b.RootPath, rel), filepath.Join(b.RootPath, "offline")))
			}
			test(c.DB.Close())
			if mode != "current-control" {
				db, e := sql.Open("sqlite", path)
				test(e)
				_, e = db.Exec("ALTER TABLE usage_scan_cursors DROP COLUMN active_parser_state_json; ALTER TABLE usage_scan_cursors DROP COLUMN active_line_no")
				test(e)
				test(db.Close())
			}
			c.DB, e = store.Open(path)
			test(e)
			defer c.DB.Close()
			peers, e := c.DB.RetainedDeltas("test", "same", a.SourceID, "other")
			test(e)
			if len(peers[ts]) != 1 {
				t.Fatal("missing active delta")
			}
			r := peers[ts][0]
			t.Logf("stored ordinal=%d retained limit=%d header=%q", n, r.Ordinal, r.Header)
			c.Scan(t.Context(), b, l, true)
			s4Check(t, c, 100)
			s4Write(t, a, rel, log)
			if mode == "resume" || mode == "rewritten" {
				if c.Scan(t.Context(), a, l, true) != 0 {
					t.Fatal("published unverified delta")
				}
				s4Check(t, c, 100)
				if mode == "rewritten" {
					s4Write(t, a, rel, log[:strings.LastIndex(log, "\n")+1]+"{}")
					c.Scan(t.Context(), a, l, true)
					now, e := c.DB.GetUsageScanCursor(a.SourceID, cur.FileKey, "usage")
					test(e)
					if now.LineNo != 3 || strings.Contains(now.ParserStateJSON, "DeltaSearch") {
						t.Fatal("stale verification checkpoint")
					}
					s4Check(t, c, 100)
					return
				}
				test(c.DB.Close())
				c.DB, e = store.Open(path)
				test(e)
				defer c.DB.Close()
			}
			if c.Scan(t.Context(), a, l, true) != 1 {
				t.Fatal("new file not scanned")
			}
			c.Scan(t.Context(), a, l, true)
			report, e := c.DB.QueryUsageStats("all", "test", "", time.Now())
			test(e)
			t.Logf("tokens=%d calls=%d incomplete=%t", report.TotalTokens, report.Calls, report.Incomplete)
			if report.TotalTokens != 100 || report.Calls != 1 {
				t.Error("single distinct delta counted twice across upgrade")
			}
		})
	}
}
