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

func seedR7Step(t *testing.T, c *Collector, d model.DataSource, path, line string, rewritten bool) {
	t.Helper()
	p := parser{Native: "conv1"}
	row := p.transcript(d, obj([]byte(line)))
	if !rewritten {
		row.CopyKey = row.LegacyCopyKey
	}
	row.LegacyCopyKey = ""
	cur := model.UsageScanCursor{SourceID: d.SourceID, FileKey: sources.Hash("file", path), RelPath: path, FileIdentity: "legacy", NativeID: p.Native,
		Purpose: "usage", ParserVersion: 2, SourceGen: d.UsageGen, ScanGeneration: 1, ActiveGeneration: 1}
	if _, err := c.DB.CommitUsageBatch(store.UsageBatch{Cursor: cur, Observations: []model.UsageObservation{*row}}); err != nil {
		t.Fatal(err)
	}
}

func TestS4R7RetainEveryStepTimestamp(t *testing.T) {
	for _, mode := range []string{"batch", "append", "staged", "unchanged counters", "distinct counters"} {
		t.Run(mode, func(t *testing.T) {
			l := driver.SourceLayout{Tree: "brain", Transcript: true}
			c, a, b := s4Sources(t, l)
			path := s4Stem + "transcript_full.jsonl"
			late := strings.Replace(s4Full, "00:00:00Z", "00:00:01Z", 1)
			retained := late
			want, calls := int64(140), int64(1)
			if mode == "distinct counters" {
				retained = strings.Replace(late, ":40}", ":41}", 1)
				want, calls = 281, 2
			}
			seedR7Step(t, c, b, path, retained, false)
			first := s4Compact
			if mode == "unchanged counters" {
				first = s4Full
			}
			switch mode {
			case "append", "unchanged counters":
				s4Write(t, a, path, first)
				c.Scan(t.Context(), a, l, true)
				f, err := os.OpenFile(filepath.Join(a.RootPath, path), os.O_APPEND|os.O_WRONLY, 0600)
				if err != nil {
					t.Fatal(err)
				}
				_, err = f.WriteString(late + "\n")
				if closeErr := f.Close(); err != nil || closeErr != nil {
					t.Fatal(err, closeErr)
				}
			case "staged":
				seedR7Step(t, c, a, path, strings.Replace(s4Full, ":21,", ":22,", 1), false)
				padding := strings.Repeat("{}\n", 255)
				s4Write(t, a, path, first+"\n"+padding+late+"\n"+padding+"{}")
			default:
				s4Write(t, a, path, first+"\n"+late)
			}
			for scan := range 2 {
				n := c.Scan(t.Context(), a, l, true)
				report, err := c.DB.QueryUsageStats("all", "", "", time.Now())
				if err != nil || report.TotalTokens != want || report.Calls != calls || scan == 1 && n != 0 {
					t.Fatal(scan, err, n, report)
				}
			}
		})
	}
}

func TestS4R7UpgradeUnchangedTranscript(t *testing.T) {
	l := driver.SourceLayout{Tree: "brain", Transcript: true}
	path := filepath.Join(t.TempDir(), "v7.db")
	c, a, b := s4SourcesAt(t, l, path)
	full, compact := s4Stem+"transcript_full.jsonl", s4Stem+"transcript.jsonl"
	s4Write(t, a, full, strings.Replace(s4Full, "00:00:00Z", "00:00:01Z", 1))
	if n := c.Scan(t.Context(), a, l, true); n != 1 {
		t.Fatal(n)
	}
	// The old parser rewrote A's compact key. Its timestamp is the only
	// remaining link to B, and only A's full file is still on disk.
	seedR7Step(t, c, a, compact, s4Compact, true)
	seedR7Step(t, c, b, compact, s4Compact, false)
	seedR7Step(t, c, b, full, strings.Replace(s4Full, "00:00:00Z", "00:00:02Z", 1), false)
	if err := c.DB.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	raw.SetMaxOpenConns(1)
	_, err = raw.Exec(`PRAGMA busy_timeout = 5000;
 DROP TABLE usage_step_aliases;
 ALTER TABLE usage_ledger DROP COLUMN legacy_copy_key;`)
	if closeErr := raw.Close(); err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	for scan := range 2 {
		db, err := store.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		c = New(db, c.Registry, func(string) {})
		n := c.Scan(t.Context(), a, l, true)
		s4Check(t, c, 140)
		if err := db.Close(); err != nil || n != int64(1-scan) {
			t.Fatal("expected exactly one rebuild", scan, err, n)
		}
	}
}
