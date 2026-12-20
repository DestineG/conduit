package usage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/agent"
	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func s4Sources(t *testing.T, l driver.SourceLayout) (*Collector, model.DataSource, model.DataSource) {
	return s4SourcesAt(t, l, ":memory:")
}

func s4SourcesAt(t *testing.T, l driver.SourceLayout, path string) (*Collector, model.DataSource, model.DataSource) {
	t.Helper()
	db, e := store.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close() })
	reg := agent.New(t.TempDir(), nil)
	t.Cleanup(reg.Close)
	mk := func(kind model.SourceKind) model.DataSource {
		root := t.TempDir()
		if e := os.Mkdir(filepath.Join(root, l.Tree), 0700); e != nil {
			t.Fatal(e)
		}
		d, e := sources.Resolve("test", l, sources.Candidate{Path: root}, kind, reg.DataDir)
		if e != nil {
			t.Fatal(e)
		}
		return d
	}
	a, b := mk(model.SourceKindStandard), mk(model.SourceKindDiscovered)
	if e := db.EnsureStandardSource(a); e != nil {
		t.Fatal(e)
	}
	if e := db.UpsertDiscoveredSources("test", []model.DataSource{b}); e != nil {
		t.Fatal(e)
	}
	current, _ := db.ListDataSources("test")
	v, e := db.ApplyDataSourceUpdate(store.DataSourceUpdate{AgentID: "test", ExpectedConfigRev: current.ConfigRev, Selections: []model.SourceSelection{{SourceID: b.SourceID, UsageEnabled: true}}})
	if e != nil {
		t.Fatal(e)
	}
	return New(db, reg, func(string) {}), v.State.Sources[0], v.State.Sources[1]
}

func s4Write(t *testing.T, d model.DataSource, p, x string) {
	path := filepath.Join(d.RootPath, p)
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, []byte(x+"\n"), 0600); e != nil {
		t.Fatal(e)
	}
}

func s4Check(t *testing.T, c *Collector, expected int64) {
	t.Helper()
	r, e := c.DB.QueryUsageStats("all", "", "", time.Now())
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("total=%d calls=%d incomplete=%t expected=%d", r.TotalTokens, r.Calls, r.Incomplete, expected)
	if r.TotalTokens != expected || r.Calls != 1 {
		t.Errorf("wanted %d, got %d", expected, r.TotalTokens)
	}
}

const s4Stem = "brain/conv1/.system_generated/logs/"
const s4Compact = `{"type":"PLANNER_RESPONSE","step_index":21,"created_at":"2026-01-14T00:00:00Z","input_tokens":100}`
const s4Full = `{"type":"PLANNER_RESPONSE","step_index":21,"created_at":"2026-01-14T00:00:00Z","input_tokens":100,"output_tokens":40}`

func TestS4FullGrowth(t *testing.T) {
	l := driver.SourceLayout{Tree: "brain", Transcript: true}
	c, a, b := s4Sources(t, l)
	s4Write(t, a, s4Stem+"transcript.jsonl", s4Compact)
	c.Scan(t.Context(), a, l, true)
	s4Check(t, c, 100)
	s4Write(t, a, s4Stem+"transcript_full.jsonl", s4Full)
	c.Scan(t.Context(), a, l, true)
	s4Check(t, c, 140)
	s4Write(t, b, s4Stem+"transcript_full.jsonl", s4Full)
	c.Scan(t.Context(), b, l, true)
	s4Check(t, c, 140)
}

func TestS4WakeAndLateFullAppend(t *testing.T) {
	l := driver.SourceLayout{Tree: "brain", Transcript: true}
	c, a, b := s4Sources(t, l)
	c.Scan(t.Context(), a, l, true)
	c.Scan(t.Context(), b, l, true)
	s4Write(t, b, s4Stem+"transcript.jsonl", s4Compact)
	s4Write(t, b, s4Stem+"transcript_full.jsonl", "{}")
	c.Wake()
	c.Scan(t.Context(), a, l, false)
	c.Scan(t.Context(), b, l, false)
	s4Check(t, c, 100)
	f, err := os.OpenFile(filepath.Join(b.RootPath, s4Stem+"transcript_full.jsonl"), os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.WriteString(s4Full + "\n")
	if closeErr := f.Close(); err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	c.Scan(t.Context(), b, l, false)
	s4Check(t, c, 140)
	s4Write(t, b, s4Stem+"transcript.jsonl", s4Compact[:len(s4Compact)-1]+`,"output_tokens":0}`)
	c.Scan(t.Context(), b, l, false)
	s4Check(t, c, 100)
}

func TestS4NestedPromptIncludesLateCache(t *testing.T) {
	l := driver.SourceLayout{Tree: "brain", Transcript: true}
	c, a, b := s4Sources(t, l)
	compact := `{"type":"PLANNER_RESPONSE","step_index":21,"created_at":"2026-01-14T00:00:00Z","usageMetadata":{"promptTokenCount":100}}`
	full := `{"type":"PLANNER_RESPONSE","step_index":21,"created_at":"2026-01-14T00:00:00Z","usageMetadata":{"promptTokenCount":100,"cachedContentTokenCount":20,"candidatesTokenCount":40}}`
	s4Write(t, a, s4Stem+"transcript.jsonl", compact)
	s4Write(t, a, s4Stem+"transcript_full.jsonl", full)
	s4Write(t, b, s4Stem+"transcript_full.jsonl", full)
	c.Scan(t.Context(), a, l, true)
	c.Scan(t.Context(), b, l, true)
	s4Check(t, c, 140)
}
