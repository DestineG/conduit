package store

import (
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R6PublishRetainedSteps(t *testing.T) {
	for _, mode := range []string{"rescan", "retimed", "new full", "distinct counters", "legacy only"} {
		t.Run(mode, func(t *testing.T) {
			s, a := usageStore(t)
			b := testSource(t, "external")
			mustOK(t, s.UpsertDiscoveredSources("agent", []model.DataSource{b}))
			updateFlags(t, s, b.SourceID, false, true)
			step := func(d model.DataSource, file, key string, ts int64) UsageBatch {
				batch := testBatch(d.SourceID, file, "step/"+key, ts)
				if d.SourceID == b.SourceID {
					batch.Cursor.SourceGen = 2
				}
				batch.Cursor.ParserVersion = 2
				batch.Cursor.RelPath = file
				e := &batch.Observations[0]
				e.EventID = d.SourceID + "-21"
				e.InputTokens, e.CacheReadTokens, e.OutputTokens = 100, 0, 40
				if file == "compact" {
					e.OutputTokens, e.CounterFlags = 0, model.MissingOutput
				}
				return batch
			}
			// A full -> A compact -> B compact -> B full. Only the
			// compact files share a timestamp across the two sources.
			prior := step(a, "full", "a", 1001)
			if mode != "legacy only" {
				commitBatch(t, s, step(a, "compact", "shared", 1000), 1)
				if mode != "new full" {
					commitBatch(t, s, prior, 1)
				}
			}
			commitBatch(t, s, step(b, "compact", "shared", 1000), 1)
			other := step(b, "full", "b", 1002)
			want, calls := int64(140), int64(1)
			if mode == "distinct counters" {
				other.Observations[0].OutputTokens++
				want, calls = 281, 2
			}
			commitBatch(t, s, other, 1)
			before := stats(t, s, "")
			fresh := step(a, "full", "stable", 1001)
			fresh.Cursor.ParserVersion = 3
			fresh.Cursor.ScanGeneration = 2
			fresh.Previous = &prior.Cursor
			fresh.Observations[0].LegacyCopyKey = "step/a"
			switch mode {
			case "new full", "legacy only":
				fresh.Previous = nil
				fresh.Cursor.ActiveGeneration = 0
				if mode == "legacy only" {
					fresh.Observations[0].TsMs = 1002
					fresh.Observations[0].LegacyCopyKey = "step/b"
				}
			case "retimed":
				fresh.Observations[0].TsMs = 1003
				fresh.Observations[0].LegacyCopyKey = "step/retimed"
			}
			commitBatch(t, s, fresh, 1)
			checkStaged := func() {
				t.Helper()
				var rewritten int
				mustOK(t, s.readDB.QueryRow("SELECT count(*) FROM usage_ledger l"+activeFile+"WHERE l.copy_key='step/stable'").Scan(&rewritten))
				r := stats(t, s, "")
				if rewritten != 0 || r.Revision != before.Revision || r.Calls != before.Calls || r.TotalTokens != before.TotalTokens {
					t.Fatal("staged rows changed active usage", rewritten, before, r)
				}
			}
			checkStaged()
			publish := UsageBatch{Previous: &fresh.Cursor, Cursor: fresh.Cursor}
			publish.Cursor.ActiveGeneration = publish.Cursor.ScanGeneration
			execute(t, s.writeDB, "CREATE TRIGGER fail_publish BEFORE INSERT ON usage_scan_cursors BEGIN SELECT RAISE(ABORT,'fail'); END")
			if _, err := s.CommitUsageBatch(publish); err == nil {
				t.Fatal("publication should fail")
			}
			checkStaged()
			execute(t, s.writeDB, "DROP TRIGGER fail_publish")
			commitBatch(t, s, publish, 0)
			var remaining int
			mustOK(t, s.readDB.QueryRow("SELECT count(*) FROM usage_ledger WHERE copy_key<>'step/stable'").Scan(&remaining))
			r := stats(t, s, "")
			if remaining != 0 || r.Revision != before.Revision+1 || r.TotalTokens != want || r.Calls != calls {
				t.Fatal("incomplete publication", remaining, before, r)
			}
		})
	}
}
