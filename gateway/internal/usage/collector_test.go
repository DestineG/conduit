package usage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/agent"
	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestIncrementalRebuild(t *testing.T) {
	root, data := t.TempDir(), t.TempDir()
	l := driver.SourceLayout{Tree: "sessions", Limits: func([]byte, int64) []model.QuotaWindow { return []model.QuotaWindow{{RemainingPercent: 15}} }}
	if err := os.Mkdir(filepath.Join(root, l.Tree), 0700); err != nil {
		t.Fatal(err)
	}
	src, e := sources.Resolve("test", l, sources.Candidate{Path: root, Label: "Standard"}, model.SourceKindStandard, data)
	if e != nil {
		t.Fatal(e)
	}
	s, e := store.Open(":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.EnsureStandardSource(src); e != nil {
		t.Fatal(e)
	}
	reg := agent.New(data, nil)
	defer reg.Close()
	c := New(s, reg, func(string) {})
	state, _ := s.ListDataSources("test")
	d := state.Sources[0]
	header := `{"type":"session_meta","payload":{"id":"thread","source":"exec"}}` + "\r\n"
	row := `{"timestamp":"2025-10-15T00:00:00Z","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":90,"cached_input_tokens":30,"output_tokens":10}}}}`
	key := sources.Hash("file", "sessions/x.jsonl")
	path := filepath.Join(root, "sessions", "x.jsonl")
	check := func(want int64) {
		t.Helper()
		r, e := s.QueryUsageStats("all", "", "", time.Now())
		if e != nil || r.TotalTokens != want {
			t.Fatalf("wanted %d: %v %+v", want, e, r)
		}
	}
	scan := func(lines string, appendData bool) *model.UsageScanCursor {
		t.Helper()
		mode := os.O_TRUNC
		if appendData {
			mode = os.O_APPEND
		}
		f, e := os.OpenFile(path, mode|os.O_WRONLY|os.O_CREATE, 0600)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.WriteString(lines); e != nil {
			t.Fatal(e)
		}
		f.Close()
		c.Scan(t.Context(), d, l, true)
		cur, e := s.GetUsageScanCursor(d.SourceID, key, "usage")
		if e != nil {
			t.Fatal(e)
		}
		return cur
	}
	if cur := scan(header+row, false); cur.CommittedOffset != int64(len(header)) || cur.LineNo != 1 {
		t.Fatal(cur)
	}
	check(0)
	rpc := model.FactUsageObserved{FactMeta: model.FactMeta{AgentID: "test", SourceID: d.SourceID, NativeID: "thread", TsMs: 10}, Observation: model.UsageObservation{EventID: "1/0/0/0/1", InputTokens: 1}}
	c.RPC(rpc)
	check(1)
	cur := scan("\r\n", true)
	check(100)
	c.RPC(rpc)
	check(100)
	c.Scan(t.Context(), d, l, true)
	again, _ := s.GetUsageScanCursor(d.SourceID, key, "usage")
	if *cur != *again || cur.LineNo != 2 {
		t.Fatal(cur, again)
	}
	cur = scan("bad\n"+strings.Repeat("z", chunk+2)+"\n"+strings.Replace(row, "90", "150", 1)+"\n", true)
	check(160)
	if cur.LineNo != 5 || !strings.Contains(cur.ParserStateJSON, `"Gap":true`) {
		t.Fatal(cur)
	}
	cur = scan(header+strings.Repeat("{}\n", 300)+strings.Replace(row, "90", "30", 1)+"\n", false)
	if cur.ActiveGeneration != 2 || cur.LineNo != 302 {
		t.Fatal(cur)
	}
	check(40)
	if e := os.Remove(path); e != nil {
		t.Fatal(e)
	}
	c.Scan(t.Context(), d, l, true)
	check(40)
	if r, e := s.QueryUsageStats("all", "", "", time.Now()); e != nil || !r.Incomplete {
		t.Fatal(e, r)
	}
}

func TestPlannerUsage(t *testing.T) {
	p := parser{Native: "thread"}
	d := model.DataSource{SourceID: "a", AgentID: "test"}
	line := obj([]byte(`{"type":"PLANNER_RESPONSE","timestamp":"2026-01-01T12:00:00Z","step_index":3,"usageMetadata":{"promptTokenCount":100,"cachedContentTokenCount":20,"candidatesTokenCount":40,"thoughtsTokenCount":6}}`))
	row := p.transcript(d, line)
	if row == nil || row.InputTokens != 80 || row.CacheReadTokens != 20 || row.OutputTokens != 40 || row.ReasoningTokens != 6 {
		t.Fatal(row)
	}
	d.SourceID = "b"
	b := p.transcript(d, line)
	if row.CopyKey != b.CopyKey || row.EventID == b.EventID {
		t.Fatal(row, b)
	}
}

func TestIndependentStreamAuthorityAndSelection(t *testing.T) {
	s, e := store.Open(":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	reg := agent.New(t.TempDir(), nil)
	defer reg.Close()
	c := New(s, reg, func(string) {})
	l := driver.SourceLayout{Tree: "sessions", Limits: func(raw []byte, ms int64) []model.QuotaWindow {
		return []model.QuotaWindow{{RemainingPercent: 50, AsOfMs: ms}}
	}}
	dir := func(kind model.SourceKind) model.DataSource {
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
	standard := dir(model.SourceKindStandard)
	other := dir(model.SourceKindDiscovered)
	if e := s.EnsureStandardSource(standard); e != nil {
		t.Fatal(e)
	}
	if e := s.UpsertDiscoveredSources("test", []model.DataSource{other}); e != nil {
		t.Fatal(e)
	}
	write := func(d model.DataSource, id, role string, n int) {
		header := fmt.Sprintf(`{"type":"session_meta","payload":{"id":%q,"source":%q}}`, id, role)
		row := fmt.Sprintf(`{"type":"event_msg","timestamp":"2025-01-01T00:00:00Z","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":%d}}}}`, n)
		if e := os.WriteFile(filepath.Join(d.RootPath, "sessions", id+".jsonl"), []byte(header+"\n"+row+"\n"+row+"\n"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write(standard, "desktop", "desktop", 100)
	write(other, "desktop", "desktop", 100)
	write(other, "other", "cli", 60)
	write(other, "child", "worker", 40)
	check := func(want int64) {
		t.Helper()
		r, e := s.QueryUsageStats("all", "", "", time.Now())
		if e != nil || r.TotalTokens != want {
			t.Fatal(e, r)
		}
	}
	toggle := func(sessions, enabled bool) {
		t.Helper()
		state, e := s.ListDataSources("test")
		if e != nil {
			t.Fatal(e)
		}
		res, e := s.ApplyDataSourceUpdate(store.DataSourceUpdate{AgentID: "test", ExpectedConfigRev: state.ConfigRev, Selections: []model.SourceSelection{{SourceID: other.SourceID, SessionsEnabled: sessions, UsageEnabled: enabled}}})
		if e != nil {
			t.Fatal(e)
		}
		for _, d := range res.State.Sources {
			if d.SessionsEnabled || d.UsageEnabled {
				c.Scan(t.Context(), d, l, true)
			}
		}
	}
	toggle(true, false)
	check(100)
	key := sources.Hash("file", "sessions/child.jsonl")
	if _, e := s.GetUsageScanCursor(other.SourceID, key, "limits"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.GetUsageScanCursor(other.SourceID, key, "usage"); e != store.ErrNotFound {
		t.Fatal(e)
	}
	toggle(false, true)
	check(200)
	toggle(true, true)
	check(200)
	toggle(false, false)
	check(100)
	toggle(false, true)
	check(200)
}
