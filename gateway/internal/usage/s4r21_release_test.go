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
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

// Build both active and staged generations with the real scanner. The active
// row is a cumulative observation. The incoming copy contains only a delta.
// Even if attribution of that one row were uncertain, a later call must scan.
func TestS4R21StalledLedger(t *testing.T) {
	const prefix = `{"type":"session_meta","timestamp":"2026-01-01T00:00:00Z","payload":{"id":"same","source":"cli"}}
{"type":"turn_context","payload":{"turn_id":"t","model":"m"}}
`
	const delta = `{"type":"event_msg","timestamp":"2026-01-01T00:00:30Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":90,"cached_input_tokens":30,"output_tokens":10}}}}`
	const next = `
{"type":"turn_context","payload":{"turn_id":"other","model":"m"}}
{"type":"event_msg","timestamp":"2026-01-01T00:01:15Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":37}}}}`
	const rel = "sessions/rollout.jsonl"
	for _, mode := range []string{"interrupted-upgrade", "unclassified-upgrade", "unknown-total", "metadata-control", "timestamp-control", "stable-control"} {
		t.Run(mode, func(t *testing.T) {
			check := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			l := driver.SourceLayout{Tree: "sessions"}
			path := filepath.Join(t.TempDir(), "v7.db")
			c, a, b := s4SourcesAt(t, l, path)
			total := strings.Replace(delta, `"last_token_usage"`, `"total_token_usage":{"input_tokens":90,"cached_input_tokens":30,"output_tokens":10,"total_tokens":100},"last_token_usage"`, 1)
			if mode == "unknown-total" {
				// An unrecorded cumulative prefix cannot be inferred from last_token_usage.
				total = strings.Replace(total, `"input_tokens":90`, `"input_tokens":290`, 1)
				total = strings.Replace(total, `"total_tokens":100`, `"total_tokens":300`, 1)
			}
			s4Write(t, b, rel, prefix+total)
			if c.Scan(t.Context(), b, l, true) != 1 {
				t.Fatal("initial scan")
			}
			s4Check(t, c, 100)
			key := sources.Hash("file", rel)
			exec := func(query string) {
				d, e := sql.Open("sqlite", path)
				check(e)
				_, e = d.Exec(query)
				check(e)
				check(d.Close())
			}
			if mode != "stable-control" {
				exec(`CREATE TRIGGER stop_swap BEFORE INSERT ON usage_scan_cursors WHEN NEW.active_generation=2 BEGIN SELECT RAISE(ABORT,'stop'); END`)
				s4Write(t, b, rel, prefix+strings.Repeat("{}\n", 254)+total)
				c.Scan(t.Context(), b, l, true)
				exec("DROP TRIGGER stop_swap")
				old, e := c.DB.GetUsageScanCursor(b.SourceID, key, "usage")
				check(e)
				if old.LineNo != 256 || old.ActiveGeneration != 1 || old.ScanGeneration != 2 {
					t.Fatal("staged checkpoint missing")
				}
			}
			check(os.Rename(filepath.Join(b.RootPath, rel), filepath.Join(b.RootPath, "offline")))
			check(c.DB.Close())
			if mode == "unclassified-upgrade" || mode == "unknown-total" {
				// A genuinely old ledger may have lost both class and active metadata.
				exec("UPDATE usage_ledger SET counter_flags=0")
			}
			if mode != "metadata-control" {
				exec("ALTER TABLE usage_scan_cursors DROP COLUMN active_parser_state_json; ALTER TABLE usage_scan_cursors DROP COLUMN active_line_no")
			}
			var e error
			c.DB, e = store.Open(path)
			check(e)
			defer func() { check(c.DB.Close()) }()
			c.Scan(t.Context(), b, l, true)
			incoming := delta
			if mode == "timestamp-control" {
				incoming = strings.Replace(delta, "00:00:30", "00:00:31", 1)
			}
			s4Write(t, a, rel, prefix+incoming+next)
			for i := 0; i < 6; i++ {
				c.Scan(t.Context(), a, l, true)
				if i == 2 {
					check(c.DB.Close())
					c.DB, e = store.Open(path)
					check(e)
				}
			}
			cur, e := c.DB.GetUsageScanCursor(a.SourceID, key, "usage")
			check(e)
			report, e := c.DB.QueryUsageStats("all", "test", "", time.Now())
			check(e)
			var state parser
			check(json.Unmarshal([]byte(cur.ParserStateJSON), &state))
			var through int64
			if state.DeltaSearch != nil {
				for _, n := range state.DeltaSearch.Through {
					through = max(n, through)
				}
			}
			t.Logf("line=%d total=%d calls=%d incomplete=%v searched=%d", cur.LineNo, report.TotalTokens, report.Calls, report.Incomplete, through)
			if mode == "unknown-total" && (len(state.PendingDeltas) != 1 || report.TotalTokens != 137 || report.Calls != 2) {
				t.Fatal("unresolved usage did not remain isolated")
			}
			if mode != "unknown-total" && (report.TotalTokens != 237 || report.Calls != 3) {
				t.Errorf("lost a known distinct event: %+v", report)
			}
			if cur.LineNo != 5 || report.TotalTokens < 137 {
				t.Error("a cumulative peer trapped the scanner before the later independent turn")
			}
		})
	}
}
