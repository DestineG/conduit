package usage

import (
	"database/sql"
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

func TestS4R8UpgradeAcrossRetainedSource(t *testing.T) {
	for _, sc := range []string{"matching-time", "retimed", "prior-v3", "distinct-counters", "distinct-index"} {
		t.Run(sc, func(t *testing.T) {
			l := driver.SourceLayout{Tree: "brain", Transcript: true}
			path := filepath.Join(t.TempDir(), "old.db")
			c, a, b := s4SourcesAt(t, l, path)
			root := t.TempDir()
			if err := os.Mkdir(filepath.Join(root, l.Tree), 0700); err != nil {
				t.Fatal(err)
			}
			d, err := sources.Resolve("test", l, sources.Candidate{Path: root}, model.SourceKindDiscovered, c.Registry.DataDir)
			if err != nil {
				t.Fatal(err)
			}
			if err := c.DB.UpsertDiscoveredSources("test", []model.DataSource{d}); err != nil {
				t.Fatal(err)
			}
			prev, err := c.DB.ListDataSources("test")
			if err != nil {
				t.Fatal(err)
			}
			update, err := c.DB.ApplyDataSourceUpdate(store.DataSourceUpdate{AgentID: "test", ExpectedConfigRev: prev.ConfigRev, Selections: []model.SourceSelection{{SourceID: d.SourceID, UsageEnabled: true}}})
			if err != nil {
				t.Fatal(err)
			}
			for _, src := range update.State.Sources {
				if src.SourceID == d.SourceID {
					d = src
				}
			}
			full, compact := s4Stem+"transcript_full.jsonl", s4Stem+"transcript.jsonl"
			second := strings.Replace(s4Full, "00:00:00Z", "00:00:01Z", 1)
			if sc == "matching-time" {
				second = s4Full
			}
			copyOfSecond := second
			want, calls := int64(140), int64(1)
			if sc == "distinct-counters" {
				copyOfSecond = strings.Replace(second, ":40}", ":41}", 1)
				want, calls = 281, 2
			}
			if sc == "distinct-index" {
				copyOfSecond = strings.Replace(second, ":21,", ":22,", 1)
				want, calls = 280, 2
			}
			s4Write(t, a, full, s4Full)
			if n := c.Scan(t.Context(), a, l, true); n != 1 {
				t.Fatal(n)
			}
			// A at t0 matched B full. 36d28c1 rewrote both B rows
			// to the stable key. C matched only B compact at t1, so kept its v2 key.
			seedR7Step(t, c, b, compact, strings.Replace(second, `,"output_tokens":40`, "", 1), true)
			seedR7Step(t, c, b, full, s4Full, true)
			seedR7Step(t, c, d, full, copyOfSecond, false)
			if err := c.DB.Close(); err != nil {
				t.Fatal(err)
			}
			raw, err := sql.Open("sqlite", path)
			if err != nil {
				t.Fatal(err)
			}
			raw.SetMaxOpenConns(1)
			setup := `DROP TABLE usage_step_aliases;
 ALTER TABLE usage_ledger DROP COLUMN legacy_copy_key;`
			if sc == "prior-v3" {
				setup = `UPDATE usage_scan_cursors SET parser_state_json=json_remove(parser_state_json,'$.CrossSourceSteps')`
			}
			_, err = raw.Exec("PRAGMA busy_timeout = 5000; " + setup)
			if closeErr := raw.Close(); err != nil || closeErr != nil {
				t.Fatal(err, closeErr)
			}
			for pass := range 2 {
				db, err := store.Open(path)
				if err != nil {
					t.Fatal(err)
				}
				c = New(db, c.Registry, func(string) {})
				changed := c.Scan(t.Context(), a, l, true) + c.Scan(t.Context(), b, l, true) + c.Scan(t.Context(), d, l, true)
				r, err := db.QueryUsageStats("all", "", "", time.Now())
				if err != nil {
					t.Fatal(err)
				}
				if err := db.Close(); err != nil {
					t.Fatal(err)
				}
				if changed != int64(1-pass) || r.TotalTokens != want || r.Calls != calls {
					t.Errorf("pass %d, changed=%d, got %d tokens/%d calls, want %d/%d", pass+1, changed, r.TotalTokens, r.Calls, want, calls)
				}
			}
		})
	}
}
