package usage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestS4R23TotalCopies(t *testing.T) {
	for _, mode := range []string{"short-standard", "short-other", "both-long-control", "explicit-last-control", "reset-control", "previous-index", "previous-offline", "fresh-index-control", "previous-rebuild-control"} {
		t.Run(mode, func(t *testing.T) {
			check := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			l := driver.SourceLayout{Tree: "sessions"}
			path := filepath.Join(t.TempDir(), "copy.db")
			c, a, b := s4SourcesAt(t, l, path)
			if mode == "short-other" {
				a, b = b, a
			}
			row := strings.Replace(strings.Replace(s4r22Row, `"input_tokens":90`, `"input_tokens":290`, 1), `"total_tokens":100`, `"total_tokens":300`, 1)
			if mode != "explicit-last-control" {
				row = strings.Replace(row, `,"last_token_usage":{"input_tokens":90,"output_tokens":10}`, "", 1)
			}
			old := strings.HasPrefix(mode, "previous")
			if old || mode == "fresh-index-control" || mode == "reset-control" {
				row = s4r22Row
			}
			small, full := s4r22Head+row, s4r22Head+s4r22Prev+row
			if mode == "both-long-control" {
				small = full
			}
			s4Write(t, b, s4r22Path, full)
			c.Scan(t.Context(), b, l, true)
			query := func() *model.UsageStatsReport {
				v, e := c.DB.QueryUsageStats("all", "test", "", time.Now())
				check(e)
				return v
			}
			base := query()
			if base.TotalTokens != 300 || base.Calls != 2 {
				t.Fatal("bad long-file baseline")
			}
			check(c.DB.Close())
			// Reconstruct exactly the previous v7 reset key from the parser's pre-normalization event.
			// No counter, metadata or generation edit. The real file stays online.
			if old {
				var p parser
				for _, line := range strings.Split(full, "\n") {
					p.rollout(b, obj([]byte(line)), nil)
				}
				if p.Epoch != 1 {
					t.Fatal("expected one reset")
				}
				prior := p.event(b, obj([]byte(row)).ts(), "cdx-total/1/"+p.Total.id(), counters{Input: 90, Output: 10})
				db, e := sql.Open("sqlite", path)
				check(e)
				result, e := db.Exec("UPDATE usage_ledger SET copy_key=? WHERE source_id=? AND event_id=?", prior.CopyKey, b.SourceID, prior.EventID)
				check(e)
				n, e := result.RowsAffected()
				check(e)
				if n != 1 {
					t.Fatal("expected one reset row")
				}
				check(db.Close())
				if mode == "previous-offline" {
					check(os.Rename(filepath.Join(b.RootPath, s4r22Path), filepath.Join(b.RootPath, "offline")))
				}
				if mode == "previous-rebuild-control" {
					s4Write(t, b, s4r22Path, s4r22Head+"{}\n"+s4r22Prev+row)
				}
			}
			s4Write(t, a, s4r22Path, small)
			var e error
			for range 2 {
				c.DB, e = store.Open(path)
				check(e)
				c.Scan(t.Context(), b, l, true)
				c.Scan(t.Context(), a, l, true)
				v := query()
				t.Logf("baseline=%d/%d selected=%d/%d incomplete=%t", base.TotalTokens, base.Calls, v.TotalTokens, v.Calls, v.Incomplete)
				if v.TotalTokens != 300 || v.Calls != 2 {
					t.Error("same cumulative observation counted more than once")
				}
				check(c.DB.Close())
			}
		})
	}
}

// Reuse the v1 ordinal contract from TestS4R18RetainedPromotion and
// the interrupted old v7 cumulative peer from TestS4R22DeferredRepeats.
func TestS4R23ResolvedPeers(t *testing.T) {
	for _, mode := range []string{"shifted", "aligned-control", "classified-control", "metadata-control", "one-copy-control"} {
		t.Run(mode, func(t *testing.T) {
			check := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			l := driver.SourceLayout{Tree: "sessions"}
			db := filepath.Join(t.TempDir(), "legacy.db")
			c, a, b := s4SourcesAt(t, l, db)
			const legacy = "sessions/other.jsonl"
			const h = "2026-01-01T00:00:00Z"
			ts := obj([]byte(s4r22Delta)).ts()
			offset := 4 // zero-token observations affect v1 file ordinals
			if mode == "aligned-control" {
				offset = 0
			}
			cur := model.UsageScanCursor{SourceID: b.SourceID, SourceGen: b.UsageGen, FileKey: sources.Hash("file", legacy), RelPath: legacy, FileIdentity: "old", NativeID: "same", Purpose: "usage", ParserVersion: 1, ScanGeneration: 1, ActiveGeneration: 1, LineNo: int64(offset + 4), ParserStateJSON: fmt.Sprintf(`{"Header":%q,"Native":"same","Turn":"t","Ordinal":%d}`, h, offset+2)}
			var old []model.UsageObservation
			for i := 1; i <= 2; i++ {
				disc := sources.Hash("cdx-delta", fmt.Sprint(ts), "t", "90/0/10/0/0", fmt.Sprint(i+offset))
				v := parser{Header: h, Native: "same", Turn: "t", Model: "m"}
				old = append(old, *v.event(b, ts, disc, counters{Input: 90, Output: 10}))
			}
			_, e := c.DB.CommitUsageBatch(store.UsageBatch{Cursor: cur, Observations: old})
			check(e)
			s4Write(t, b, s4r22Path, s4r22Head+s4r22Prev+s4r22Row)
			c.Scan(t.Context(), b, l, true)
			exec := func(sqlText string) {
				d, e := sql.Open("sqlite", db)
				check(e)
				_, e = d.Exec(sqlText)
				check(e)
				check(d.Close())
			}
			exec(`CREATE TRIGGER stop_swap BEFORE INSERT ON usage_scan_cursors WHEN NEW.active_generation=2 BEGIN SELECT RAISE(ABORT,'stop'); END`)
			s4Write(t, b, s4r22Path, s4r22Head+strings.Repeat("{}\n", 254)+s4r22Row)
			c.Scan(t.Context(), b, l, true)
			exec("DROP TRIGGER stop_swap")
			key := sources.Hash("file", s4r22Path)
			ck, e := c.DB.GetUsageScanCursor(b.SourceID, key, "usage")
			check(e)
			if ck.LineNo != 256 || ck.ActiveGeneration != 1 || ck.ScanGeneration != 2 {
				t.Fatal("not staged")
			}
			check(os.Rename(filepath.Join(b.RootPath, s4r22Path), filepath.Join(b.RootPath, "offline")))
			check(c.DB.Close())
			if mode != "classified-control" {
				exec("UPDATE usage_ledger SET counter_flags=0")
			}
			if mode != "metadata-control" {
				exec("ALTER TABLE usage_scan_cursors DROP COLUMN active_parser_state_json; ALTER TABLE usage_scan_cursors DROP COLUMN active_line_no")
			}
			c.DB, e = store.Open(db)
			check(e)
			defer func() { check(c.DB.Close()) }()
			before, e := c.DB.QueryUsageStats("all", "test", "", time.Now())
			check(e)
			if before.TotalTokens != 500 || before.Calls != 4 {
				t.Fatal("bad baseline")
			}
			incoming := s4r22Delta + "\n" + s4r22Delta
			if mode == "one-copy-control" {
				incoming = s4r22Delta
			}
			s4Write(t, a, s4r22Path, s4r22Head+incoming)
			for round := 0; round < 4; round++ {
				c.Scan(t.Context(), a, l, true)
				if round == 1 {
					check(c.DB.Close())
					c.DB, e = store.Open(db)
					check(e)
				}
			}
			ck, e = c.DB.GetUsageScanCursor(a.SourceID, key, "usage")
			check(e)
			var state parser
			check(json.Unmarshal([]byte(ck.ParserStateJSON), &state))
			for _, g := range state.PendingDeltas {
				if len(g.Rows) != 1 || len(g.Rows[0].DeltaAliases) != 2 || g.Search.Unresolved != 1 {
					t.Fatal("expected both matches and one unknown")
				}
				t.Logf("verified=%d unresolved=%d withheld=%d", len(g.Rows[0].DeltaAliases), g.Search.Unresolved, len(g.Rows))
			}
			v, e := c.DB.QueryUsageStats("all", "test", "", time.Now())
			check(e)
			t.Logf("before=%d/%d selected=%d/%d incomplete=%v", before.TotalTokens, before.Calls, v.TotalTokens, v.Calls, v.Incomplete)
			if v.TotalTokens > before.TotalTokens || v.Calls > before.Calls {
				t.Error("scanner verified both legacy delta peers yet published another call")
			}
		})
	}
}

// Only the first distant peer resolves in round two. Its alias must
// travel with the released surplus before the other peer is classified.
func TestS4R23DistantPeers(t *testing.T) {
	d := model.DataSource{AgentID: "test", SourceID: "current"}
	p := parser{Native: "same", Turn: "t", Header: "header"}
	line := obj([]byte(s4r22Delta))
	ts := line.ts()
	net := counters{Input: 90, Output: 10}
	peers := map[int64][]store.RetainedDelta{}
	for _, n := range []string{"1500", "5000"} {
		disc := sources.Hash("cdx-delta", fmt.Sprint(ts), "t", net.id(), n)
		peers[ts] = append(peers[ts], store.RetainedDelta{Source: "legacy", Turn: "t", Key: p.rolloutCopyKey(d.AgentID, ts, disc, net), Input: 90, Output: 10})
	}
	p.retainedDeltas = peers
	if p.rollout(d, line, nil) != nil || p.rollout(d, line, nil) != nil {
		t.Fatal("unresolved peers must reserve two rows")
	}
	for round := 2; round <= 5; round++ {
		data, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		p = parser{retainedDeltas: peers}
		if err := json.Unmarshal(data, &p); err != nil {
			t.Fatal(err)
		}
		rows := p.resumeDeltas(d.AgentID)
		if round == 2 || round == 5 {
			if len(rows) != 1 || !slices.Contains(rows[0].DeltaAliases, peers[ts][0].Key) {
				t.Fatalf("round %d lost proven alias: %+v", round, rows)
			}
			if round == 5 && !slices.Contains(rows[0].DeltaAliases, peers[ts][1].Key) {
				t.Fatal("second alias absent")
			}
		} else if len(rows) > 0 {
			t.Fatal("premature release")
		}
	}
}
