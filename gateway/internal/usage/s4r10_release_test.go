package usage

import (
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

func TestS4R10MixedTranscriptUpgrade(t *testing.T) {
	layout := driver.SourceLayout{Tree: "brain", Transcript: true}
	path := s4Stem + "transcript_full.jsonl"
	later := strings.Replace(s4Full, "00:00:00Z", "00:00:05Z", 1)
	for _, tc := range []struct {
		name, line    string
		tokens, calls int64
	}{
		{"retimed", later, 140, 1},
		{"staged", later + strings.Repeat("\n{}", 256), 140, 1},
		{"output", strings.Replace(later, ":40}", ":41}", 1), 281, 2},
		{"reasoning", strings.Replace(later, "}", `,"reasoning_tokens":1}`, 1), 280, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, a, b := s4Sources(t, layout)
			seedR7Step(t, c, b, path, s4Full, false)
			c.Scan(t.Context(), b, layout, true)
			old := model.UsageScanCursor{SourceID: a.SourceID, SourceGen: a.UsageGen, FileKey: sources.Hash("file", path),
				RelPath: path, NativeID: "conv1", FileIdentity: "old", Purpose: "usage",
				ParserVersion: 1, ScanGeneration: 1, ActiveGeneration: 1}
			if _, err := c.DB.CommitUsageBatch(store.UsageBatch{Cursor: old}); err != nil {
				t.Fatal(err)
			}
			s4Write(t, a, path, tc.line)
			for pass := range 2 {
				if pass == 1 {
					// The next scan cannot repair a missed link once A disappears.
					if err := os.Remove(filepath.Join(a.RootPath, path)); err != nil {
						t.Fatal(err)
					}
				}
				n := c.Scan(t.Context(), a, layout, true)
				cur, err := c.DB.GetUsageScanCursor(a.SourceID, old.FileKey, "usage")
				if err != nil || cur.ParserVersion != 2 || cur.ActiveGeneration != 2 || pass == 0 && n != 1 {
					t.Fatal(pass, n, cur, err)
				}
				r, err := c.DB.QueryUsageStats("all", "", "", time.Now())
				if err != nil || !r.Incomplete || r.TotalTokens != tc.tokens || r.Calls != tc.calls {
					t.Fatal(pass, r, err)
				}
			}
		})
	}
}
