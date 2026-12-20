package antigravity

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/driver/drivertest"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestDriverCompliance(t *testing.T) {
	drv := New(Config{DataDir: t.TempDir(), ConfigDir: t.TempDir()})
	rt, err := drv.OpenRuntime(context.Background(), driver.RuntimeEnv{StandardSourceID: "test"})
	if err != nil {
		t.Fatal(err)
	}
	drivertest.RunDriverComplianceSuite(t, drv, rt)
}

const askLine = `{"type":"PLANNER_RESPONSE","step_index":8,"created_at":1700000000000,"tool_calls":[{"name":"ask_question","args":{"questions":[{"question":"First","options":["A",{"label":"B","description":"second","id":"b"}]},{"question":"Second","is_multi_select":true,"options":["X","Y"]}]}}]}`

func TestQuestionReconciliation(t *testing.T) {
	const now int64 = 1700000000000
	brain := t.TempDir()
	path := TranscriptPath(brain, "demo")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	put := func(p, line string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(line+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	put(path, askLine+"\n"+`{"type":"GENERIC","step_index":9,"status":"RUNNING"}`)
	rt := &Runtime{taskCache: map[string]taskCacheEntry{}, activeTaskConvs: map[string]bool{}}
	var obs []model.FactInputsObserved
	sink := func(f model.Fact) {
		if x, ok := f.(model.FactInputsObserved); ok {
			obs = append(obs, x)
		}
	}
	rt.scanAndEmitTasks(sink, brain, "demo", "", now, now, true)
	if len(obs) != 1 || len(obs[0].Inputs) != 1 || !obs[0].Replay {
		t.Fatal(obs)
	}
	in := obs[0].Inputs[0]
	if in.RequestID != "askq:demo:8" || in.ReplyMode != model.InputReplyModeDesktopOnly || in.Incomplete || len(in.Questions) != 2 || !in.Questions[1].MultiSelect || in.Questions[0].Options[1].ID != "b" || in.Questions[0].Options[1].Description != "second" {
		t.Fatal(in)
	}
	for _, tc := range []struct {
		ls, at int64
		open   bool
	}{{now + 2000, now, true}, {now + 2001, now, false}, {0, now + int64(2*time.Hour/time.Millisecond), false}, {now, now + int64(24*time.Hour/time.Millisecond), false}, {now, now + int64(3*time.Hour/time.Millisecond), true}} {
		_, q, _ := rt.scanTranscriptCached(path, "", tc.ls, tc.at)
		if (q != nil) != tc.open {
			t.Fatalf("unexpected epoch or TTL: %+v", tc)
		}
	}
	rt.emitQuestion(sink, "demo", nil, now, false)
	if len(obs) != 2 || len(obs[1].Inputs) != 0 {
		t.Fatal("killed worker did not clear")
	}
	for _, closing := range []string{`{"type":"PLANNER_RESPONSE","step_index":10}`, `{"type":"NOTICE","content":"background tasks have been stopped due to server restart"}`, `{"type":"GENERIC","step_index":9,"status":"DONE"}`, `{"type":"GENERIC","step_index":9,"status":"CANCELLED"}`, `{"type":"GENERIC","step_index":9,"status":"FAILED"}`} {
		var scan questionScan
		scan.observe([]byte(askLine))
		scan.observe([]byte(closing))
		if scan.input(path, now) != nil {
			t.Error(closing)
		}
	}
	compact := `{"step_index":8,"type":"PLANNER_RESPONSE","truncated_fields":["tool_calls"],"tool_calls":[{"name":"ask_question"}]}`
	var scan questionScan
	scan.observe([]byte(compact))
	if q := scan.input(path, now); q == nil || !q.Incomplete {
		t.Fatal(q)
	}
	put(FullTranscriptPath(path), askLine)
	if q := scan.input(path, now); q == nil || q.Incomplete || len(q.Questions) != 2 {
		t.Fatal(q)
	}
	put(FullTranscriptPath(path), askLine+"\n"+strings.Repeat(" ", int(fullTranscriptTailWindowBytes)+1))
	if !scan.input(path, now).Incomplete {
		t.Fatal("read beyond bounded tail")
	}
	q, _ := parseQuestionStep([]byte(`{"tool_calls":[{"name":"ask_question","args":{"questions":"[{\"question\":\"Choose\"}]"}}]}`))
	if len(q) != 1 || q[0].input.Incomplete || q[0].input.Questions[0].Prompt != "Choose" {
		t.Fatal(q)
	}
}

func TestPollWaitingQuestion(t *testing.T) {
	var idle atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "ListConversations") {
			state := "WAITING_FOR_USER"
			if idle.Load() {
				state = "IDLE"
			}
			fmt.Fprintf(w, `{"conversations":[{"id":"demo","state":{"runState":"%s"}}]}`, state)
		} else {
			fmt.Fprint(w, `{}`)
		}
	}))
	defer srv.Close()
	drv := New(Config{DataDir: t.TempDir(), ConfigDir: t.TempDir(), LSAddress: strings.TrimPrefix(srv.URL, "http://"), CSRFToken: "test"})
	iface, err := drv.OpenRuntime(context.Background(), driver.RuntimeEnv{StandardSourceID: "test"})
	if err != nil {
		t.Fatal(err)
	}
	rt := iface.(*Runtime)
	rt.lsStartTimeFn = func(string) int64 { return 0 }
	path := TranscriptPath(rt.client.BrainDir(), "demo")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	line := strings.Replace(askLine, "1700000000000", fmt.Sprint(time.Now().UnixMilli()), 1)
	if err := os.WriteFile(path, []byte(line+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var seen []model.FactInputsObserved
	rt.sink = func(f model.Fact) {
		switch v := f.(type) {
		case model.FactActivityObserved:
			if v.SID == "agy:demo" && v.State == model.ActivityIdle {
				if !idle.Load() || len(seen) < 2 {
					t.Error("idle before question reconciliation")
				}
			}
		case model.FactInputsObserved:
			seen = append(seen, v)
		}
	}
	rt.pollOnce(context.Background())
	idle.Store(true)
	rt.pollOnce(context.Background())
	if len(seen) != 2 || !seen[0].Replay || seen[1].Replay || len(seen[1].Inputs) != 1 {
		t.Fatal(seen)
	}
	if err := os.WriteFile(path, []byte(line+"\n"+`{"type":"GENERIC","step_index":9,"status":"DONE"}`+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	rt.pollOnce(context.Background())
	if len(seen) != 3 || len(seen[2].Inputs) != 0 {
		t.Fatal("missing clear", seen)
	}
}

func (q questionScan) input(path string, now int64) *model.PendingInput {
	inputs, _, _, _ := q.inputs(path, now)
	if len(inputs) == 0 {
		return nil
	}
	return &inputs[0]
}

func TestParallelQuestionClosure(t *testing.T) {
	const focus = `{"name":"update_focus","id":"focus"}`
	const ask = `{"name":"ask_question","id":"q","args":{"questions":[{"question":"first"}]}}`
	second := strings.Replace(strings.Replace(ask, "first", "second", 1), `"q"`, `"other"`, 1)
	for _, tc := range []struct {
		calls        string
		closed, open int
	}{
		{focus + "," + ask, 11, 12}, {ask + "," + focus, 12, 11},
	} {
		var q questionScan
		q.observe([]byte(fmt.Sprintf(`{"type":"PLANNER_RESPONSE","step_index":10,"tool_calls":[%s]}`, tc.calls)))
		for status, step := range map[string]int{"DONE": tc.closed, "RUNNING": tc.open} {
			q.observe([]byte(fmt.Sprintf(`{"type":"GENERIC","status":"%s","step_index":%d}`, status, step)))
		}
		if q.input("", 1) == nil {
			t.Fatal("sibling tool closed question", tc)
		}
		q.observe([]byte(fmt.Sprintf(`{"type":"GENERIC","status":"DONE","step_index":%d}`, tc.open)))
		if q.input("", 1) != nil {
			t.Fatal("question stayed open", tc)
		}
	}
	var q questionScan
	q.observe([]byte(fmt.Sprintf(`{"type":"PLANNER_RESPONSE","step_index":10,"tool_calls":[%s,%s]}`, ask, second)))
	before, _, _, _ := q.inputs("", 1)
	if len(before) != 2 || before[0].RequestID == before[1].RequestID {
		t.Fatal(before)
	}
	q.observe([]byte(`{"type":"GENERIC","status":"DONE","step_index":12,"tool_call_id":"q"}`))
	after, _, _, _ := q.inputs("", 1)
	if len(after) != 1 || after[0].Summary != "second" || after[0].RequestID != before[1].RequestID {
		t.Fatal(after)
	}
}

func TestQuestionReadFailureAndLateHydration(t *testing.T) {
	brain := t.TempDir()
	path := TranscriptPath(brain, "demo")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	put := func(p, s string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(s+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	compact := `{"step_index":8,"type":"PLANNER_RESPONSE","created_at":1700000000000,"truncated_fields":["tool_calls"],"tool_calls":[{"name":"ask_question"}]}`
	put(path, compact)
	r := &Runtime{taskCache: map[string]taskCacheEntry{}, activeTaskConvs: map[string]bool{}}
	var facts []model.Fact
	poll := func() {
		r.scanAndEmitTasks(func(f model.Fact) { facts = append(facts, f) }, brain, "demo", "", 0, 1700000000001, false)
	}
	poll()
	if len(facts) != 1 || !facts[0].(model.FactInputsObserved).Inputs[0].Incomplete {
		t.Fatal(facts)
	}
	r.activeTaskConvs["demo"] = true
	if err := os.Rename(path, path+".hold"); err != nil {
		t.Fatal(err)
	}
	poll()
	if len(facts) != 1 || !r.activeQuestions["demo"] || !r.activeTaskConvs["demo"] {
		t.Fatal("lost observations on read error")
	}
	if err := os.Rename(path+".hold", path); err != nil {
		t.Fatal(err)
	}
	put(FullTranscriptPath(path), askLine)
	poll()
	in := facts[1].(model.FactInputsObserved).Inputs[0]
	if in.Incomplete || len(in.Questions) != 2 {
		t.Fatal(in)
	}
}
