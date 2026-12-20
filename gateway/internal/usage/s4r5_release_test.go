package usage

import (
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestS4R5NormalizeRetainedStepSiblings(t *testing.T) {
	for _, mode := range []string{"new file", "backfill", "distinct counters"} {
		t.Run(mode, func(t *testing.T) {
			layout := driver.SourceLayout{Tree: "brain", Transcript: true}
			c, a, b := s4Sources(t, layout)
			full := s4Stem + "transcript_full.jsonl"
			seed := func(d model.DataSource, path, content string) {
				t.Helper()
				p := parser{Native: "conv1"}
				row := p.transcript(d, obj([]byte(content)))
				row.CopyKey, row.LegacyCopyKey = row.LegacyCopyKey, ""
				cur := model.UsageScanCursor{
					SourceID: d.SourceID, FileKey: sources.Hash("file", path), FileIdentity: "v2", Purpose: "usage",
					RelPath: path, ParserVersion: 2, SourceGen: d.UsageGen, ScanGeneration: 1, ActiveGeneration: 1, NativeID: p.Native,
				}
				if _, err := c.DB.CommitUsageBatch(store.UsageBatch{Cursor: cur, Observations: []model.UsageObservation{*row}}); err != nil {
					t.Fatal(err)
				}
			}
			seed(b, s4Stem+"transcript.jsonl", strings.Replace(s4Compact, "00:00:00Z", "00:00:00.001Z", 1))
			seed(b, full, s4Full)
			c.Scan(t.Context(), b, layout, true)
			s4Check(t, c, 140)
			content := s4Full
			want, calls := int64(140), int64(1)
			switch mode {
			case "backfill":
				// Only the prior generation matches the missing full file.
				seed(a, full, s4Full)
				content = strings.Replace(content, "00:00:00Z", "00:00:01Z", 1)
			case "distinct counters":
				content = strings.Replace(content, ":40}", ":41}", 1)
				want, calls = 281, 2
			}
			s4Write(t, a, full, content)
			for scan := range 2 {
				if n := c.Scan(t.Context(), a, layout, true); scan == 0 && n != 1 {
					t.Fatalf("committed %d rows, want 1", n)
				}
				r, err := c.DB.QueryUsageStats("all", "", "", time.Now())
				if err != nil || !r.Incomplete || r.TotalTokens != want || r.Calls != calls {
					t.Fatal(err, r)
				}
			}
		})
	}
}
