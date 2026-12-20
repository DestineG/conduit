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

// A has one real delta. B's active v1 generation also counted an initial
// zero in its ordinal. A partial rebuild of B has not published any data.
func TestS4R19StagedPeer(t *testing.T) {
	const path = "sessions/rollout.jsonl"
	const header = "2026-01-01T00:00:00Z"
	const log = `{"type":"session_meta","timestamp":"2026-01-01T00:00:00Z","payload":{"id":"same","source":"cli"}}
{"type":"turn_context","payload":{"turn_id":"t","model":"m"}}
{"type":"event_msg","timestamp":"2026-01-01T00:00:30Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":90,"cached_input_tokens":30,"output_tokens":10}}}}`
	ts := time.Date(2026, 1, 1, 0, 0, 30, 0, time.UTC).UnixMilli()
	for _, mode := range []string{"replacing-header", "shorter-prefix", "stable-control", "distinct-control"} {
		t.Run(mode, func(t *testing.T) {
			l := driver.SourceLayout{Tree: "sessions"}
			dbPath := filepath.Join(t.TempDir(), "stage.db")
			c, a, b := s4SourcesAt(t, l, dbPath)
			h := header
			if mode == "distinct-control" {
				h = "2026-02-01T00:00:00Z"
			}
			cur := model.UsageScanCursor{SourceID: b.SourceID, SourceGen: b.UsageGen, FileKey: sources.Hash("file", path), RelPath: path, FileIdentity: "old", NativeID: "same", Purpose: "usage", ParserVersion: 1, ScanGeneration: 1, ActiveGeneration: 1, LineNo: 257, ParserStateJSON: fmt.Sprintf(`{"Header":%q,"Native":"same","Turn":"t","Ordinal":2}`, h)}
			disc := sources.Hash("cdx-delta", fmt.Sprint(ts), "t", "90/30/10/0/0", "2")
			row := model.UsageObservation{AgentID: b.AgentID, SourceID: b.SourceID, NativeID: "same", TurnID: "t", TsMs: ts, InputTokens: 60, CacheReadTokens: 30, OutputTokens: 10, Calls: 1, ModelID: "m",
				EventID: sources.Hash("event-v1", b.AgentID, b.SourceID, "same", disc), CopyKey: sources.Hash("copy-v1", b.AgentID, "same", h, fmt.Sprint(ts), disc, "60/30/10/0/0")}
			if _, e := c.DB.CommitUsageBatch(store.UsageBatch{Cursor: cur, Observations: []model.UsageObservation{row}}); e != nil {
				t.Fatal(e)
			}
			if mode == "replacing-header" || mode == "shorter-prefix" {
				// Stop only generation 2's final publication after a real 256-line batch.
				ck := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				tail := strings.LastIndex(log, "\n") + 1
				zero := `{"type":"event_msg","timestamp":"2026-01-01T00:00:10Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":0}}}}
`
				payload := log[:tail] + zero + strings.Repeat("{}\n", 253) + log[tail:]
				if mode == "replacing-header" {
					payload = strings.Replace(payload, header, "2026-02-01T00:00:00Z", 1)
				}
				s4Write(t, b, path, payload)
				sqlDB, e := sql.Open("sqlite", dbPath)
				ck(e)
				_, e = sqlDB.Exec(`CREATE TRIGGER stop_swap BEFORE INSERT ON usage_scan_cursors WHEN NEW.active_generation=2 BEGIN SELECT RAISE(ABORT,'test interrupt'); END`)
				ck(e)
				c.Scan(t.Context(), b, l, true)
				_, e = sqlDB.Exec("DROP TRIGGER stop_swap")
				ck(e)
				ck(sqlDB.Close())
				stage, e := c.DB.GetUsageScanCursor(b.SourceID, cur.FileKey, "usage")
				ck(e)
				t.Logf("active=%d scan=%d prefix=%d", stage.ActiveGeneration, stage.ScanGeneration, stage.LineNo)
				if stage.ActiveGeneration != 1 || stage.ScanGeneration != 2 || stage.LineNo != 256 {
					t.Fatal("interruption precondition")
				}
				ck(c.DB.Close())
				c.DB, e = store.Open(dbPath)
				ck(e)
				t.Cleanup(func() { c.DB.Close() })
				ck(os.Rename(filepath.Join(b.RootPath, path), filepath.Join(b.RootPath, path+".offline")))
			}
			c.Scan(t.Context(), b, l, true)
			s4Check(t, c, 100)
			s4Write(t, a, path, log)
			if n := c.Scan(t.Context(), a, l, true); n != 1 {
				t.Fatal(n)
			}
			c.Scan(t.Context(), a, l, true)
			report, e := c.DB.QueryUsageStats("all", "test", "", time.Now())
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("tokens=%d calls=%d incomplete=%t", report.TotalTokens, report.Calls, report.Incomplete)
			want := int64(100)
			if mode == "distinct-control" {
				want = 200
			}
			if report.TotalTokens != want || report.Calls != want/100 {
				t.Error("unpublished generation changed deduplication of the active copy")
			}
		})
	}
}
