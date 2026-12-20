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

func TestS4R2LateStepCounters(t *testing.T) {
	layout := driver.SourceLayout{Tree: "brain", Transcript: true}
	for _, tc := range []struct {
		name, first, late    string
		input, cache, output int64
	}{
		{"full only", "", `"input_tokens":100,"output_tokens":40`, 100, 0, 40},
		{"explicit zero", `"input_tokens":0,"output_tokens":40`, `"input_tokens":100,"cache_read_tokens":5,"output_tokens":60`, 0, 5, 40},
		{"cache last", `"usageMetadata":{"promptTokenCount":100}`, `"cache_read_tokens":20,"output_tokens":40`, 80, 20, 40},
		{"cache first", `"cache_read_tokens":20`, `"usageMetadata":{"promptTokenCount":100,"cachedContentTokenCount":10,"candidatesTokenCount":40}`, 80, 20, 40},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, a, _ := s4Sources(t, layout)
			path := s4Stem + "transcript_full.jsonl"
			step := func(fields string) string {
				if fields != "" {
					fields = "," + fields
				}
				return strings.Replace(s4Compact, `,"input_tokens":100`, fields, 1)
			}
			s4Write(t, a, path, step(tc.first))
			c.Scan(t.Context(), a, layout, true)
			f, err := os.OpenFile(filepath.Join(a.RootPath, path), os.O_APPEND|os.O_WRONLY, 0600)
			if err != nil {
				t.Fatal(err)
			}
			_, err = f.WriteString(step(tc.late) + "\n" + step(tc.late) + "\n")
			if closeErr := f.Close(); err != nil || closeErr != nil {
				t.Fatal(err, closeErr)
			}
			c.Scan(t.Context(), a, layout, true)
			r, err := c.DB.QueryUsageStats("all", "", "", time.Now())
			if err != nil || r.Incomplete || r.Calls != 1 || r.InputTokens != tc.input || r.CacheReadTokens != tc.cache || r.OutputTokens != tc.output {
				t.Fatal(err, r)
			}
			cur, err := c.DB.GetUsageScanCursor(a.SourceID, sources.Hash("file", path), "usage")
			if err != nil || cur.ParserVersion != 3 || cur.ActiveGeneration != 1 {
				t.Fatal(err, cur)
			}
		})
	}
}

func TestS4R2RebuildV2StepWithLateCounters(t *testing.T) {
	layout := driver.SourceLayout{Tree: "brain", Transcript: true}
	c, a, b := s4Sources(t, layout)
	path := s4Stem + "transcript_full.jsonl"
	stub := strings.Replace(s4Compact, `,"input_tokens":100`, "", 1)
	s4Write(t, a, path, stub+"\n"+s4Full)
	s4Write(t, a, s4Stem+"transcript.jsonl", s4Compact)
	c.Scan(t.Context(), a, layout, true)
	key := sources.Hash("file", path)
	prev, err := c.DB.GetUsageScanCursor(a.SourceID, key, "usage")
	if err != nil {
		t.Fatal(err)
	}
	// Simulate the old parser's incomplete ledger without changing the
	// file identity, timestamps, length, hashes or committed offset.
	old := *prev
	old.ParserVersion = 2
	old.ScanGeneration++
	old.ActiveGeneration = old.ScanGeneration
	p := parser{Native: old.NativeID}
	if _, err := c.DB.CommitUsageBatch(store.UsageBatch{Previous: prev, Cursor: old,
		Observations: []model.UsageObservation{*p.transcript(a, obj([]byte(stub)))}}); err != nil {
		t.Fatal(err)
	}
	s4Check(t, c, 100)
	c.Scan(t.Context(), a, layout, true)
	cur, err := c.DB.GetUsageScanCursor(a.SourceID, key, "usage")
	if err != nil || cur.ParserVersion != 3 || cur.ActiveGeneration != old.ActiveGeneration+1 {
		t.Fatal(err, cur)
	}
	s4Check(t, c, 140)
	s4Write(t, b, path, s4Full)
	c.Scan(t.Context(), b, layout, true)
	s4Check(t, c, 140)
}

func TestS4R2CompactOwnsStepDate(t *testing.T) {
	layout := driver.SourceLayout{Tree: "brain", Transcript: true}
	c, a, b := s4Sources(t, layout)
	full := strings.Replace(s4Full, "2026-01-14T00:00:00Z", "2026-01-13T23:59:59.999Z", 1)
	s4Write(t, a, s4Stem+"transcript.jsonl", s4Compact)
	s4Write(t, a, s4Stem+"transcript_full.jsonl", full)
	s4Write(t, b, s4Stem+"transcript_full.jsonl", full)
	c.Scan(t.Context(), a, layout, true)
	c.Scan(t.Context(), b, layout, true)
	s4Check(t, c, 140)
	midnight := time.Date(2026, 1, 14, 0, 0, 0, 0, time.UTC)
	for now, want := range map[time.Time]int64{midnight.Add(-time.Millisecond): 0, midnight: 140} {
		r, err := c.DB.QueryUsageStats("today", "", "", now)
		if err != nil || r.TotalTokens != want {
			t.Fatal(now, err, r)
		}
	}
}
