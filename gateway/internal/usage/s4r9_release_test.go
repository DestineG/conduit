package usage

import (
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestS4R9MissingLegacySource(t *testing.T) {
	l := driver.SourceLayout{Tree: "brain", Transcript: true}
	file := s4Stem + "transcript_full.jsonl"
	later := strings.Replace(s4Full, "00:00:00Z", "00:00:01Z", 1)
	for _, tc := range []struct {
		name, line    string
		tokens, calls int64
	}{
		{"retimed", later, 140, 1},
		{"rotated", later, 140, 1},
		{"different counters", strings.Replace(later, ":40}", ":41}", 1), 281, 2},
		{"different step", strings.Replace(later, ":21,", ":22,", 1), 280, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, a, b := s4Sources(t, l)
			seedR7Step(t, c, b, file, s4Full, false)
			if tc.name == "rotated" {
				seedR7Step(t, c, a, file, s4Full, false)
				s4Write(t, a, file, "{}")
				c.Scan(t.Context(), a, l, true)
			}
			c.Scan(t.Context(), b, l, true)
			s4Write(t, a, file, tc.line)
			for pass := range 3 {
				src, want := a, int64(1)
				if pass == 1 {
					want = 0
				}
				if pass == 2 {
					// Restoring the missing file must not change the totals.
					s4Write(t, b, file, s4Full)
					src = b
				}
				n := c.Scan(t.Context(), src, l, true)
				r, err := c.DB.QueryUsageStats("all", "", "", time.Now())
				if err != nil || n != want || r.TotalTokens != tc.tokens || r.Calls != tc.calls || pass < 2 && !r.Incomplete {
					t.Fatal(pass, n, err, r)
				}
			}
		})
	}
}

func TestS4R9RebuildUnchangedTranscriptOnce(t *testing.T) {
	l := driver.SourceLayout{Tree: "brain", Transcript: true}
	file := s4Stem + "transcript_full.jsonl"
	c, a, b := s4Sources(t, l)
	s4Write(t, a, file, strings.Replace(s4Full, "00:00:00Z", "00:00:01Z", 1))
	c.Scan(t.Context(), a, l, true)
	// Simulate the previous reader's cursor and its unlinked legacy sibling.
	prev, err := c.DB.GetUsageScanCursor(a.SourceID, sources.Hash("file", file), "usage")
	if err != nil {
		t.Fatal(err)
	}
	cur := *prev
	cur.ParserStateJSON = `{"CrossSourceSteps":true,"Native":"conv1"}`
	if _, err := c.DB.CommitUsageBatch(store.UsageBatch{Previous: prev, Cursor: cur}); err != nil {
		t.Fatal(err)
	}
	seedR7Step(t, c, b, file, s4Full, false)
	for pass := range 2 {
		if n := c.Scan(t.Context(), a, l, true); n != int64(1-pass) {
			t.Fatal(pass, n)
		}
		s4Check(t, c, 140)
	}
}
