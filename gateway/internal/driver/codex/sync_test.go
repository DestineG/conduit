package codex

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

type syncCall struct{ method, params, result string }

func scriptedRuntime(t *testing.T, script ...syncCall) (*Runtime, *[]model.Fact) {
	t.Helper()
	in, stdin := io.Pipe()
	stdout, out := io.Pipe()
	var facts []model.Fact
	r := &Runtime{
		driver: New(Config{}), env: driver.AccountEnv{AccountID: "codex/work"},
		syncTriggerCh: make(chan struct{}, 1), stopCh: make(chan struct{}),
		threadToSession: map[string]string{"fork": "ported"},
		sink:            func(f model.Fact) { facts = append(facts, f) },
	}
	r.rpc = NewRPCClientFromStreams(stdin, stdout, r.handleNotification, nil)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer out.Close()
		dec, enc := json.NewDecoder(in), json.NewEncoder(out)
		for i := 0; ; i++ {
			var req rpcEnvelope
			if dec.Decode(&req) != nil {
				if i < len(script) {
					t.Errorf("missing request %d: %s", i, script[i].method)
				}
				return
			}
			if i >= len(script) {
				t.Errorf("unexpected %s", req.Method)
				return
			}
			want := script[i]
			var gotParams, wantParams any
			if json.Unmarshal(req.Params, &gotParams) != nil || json.Unmarshal([]byte(want.params), &wantParams) != nil || !reflect.DeepEqual(gotParams, wantParams) || req.Method != want.method {
				t.Errorf("request %d: got %s %s, want %s %s", i, req.Method, req.Params, want.method, want.params)
			}
			reply := rpcEnvelope{ID: req.ID}
			switch want.result[0] {
			case '!':
				reply.Error = &RPCError{Code: -1, Message: want.result[1:]}
			case '@':
				if err := enc.Encode(map[string]any{"method": "account/updated", "params": map[string]any{}}); err != nil {
					t.Error(err)
					return
				}
				reply.Result = json.RawMessage(want.result[1:])
			default:
				reply.Result = json.RawMessage(want.result)
			}
			if err := enc.Encode(reply); err != nil {
				t.Error(err)
				return
			}
		}
	}()
	t.Cleanup(func() { r.Stop(); in.Close(); <-done })
	return r, &facts
}

var chat = syncCall{"account/read", "{}", `{"account":{"type":"chatgpt","planType":"plus","email":"a@b"}}`}

const active = `{"currentAccountOnly":true,"archived":false,"modelProviders":[],"sortKey":"updated_at","limit":100}`
const next = `{"currentAccountOnly":true,"archived":false,"modelProviders":[],"sortKey":"updated_at","limit":100,"cursor":" opaque "}`

func TestAccountSyncPages(t *testing.T) {
	a := syncCall{"thread/list", active, `{"data":[{"id":"fork","forkedFromId":"orig","name":" Named ","preview":"ignored","createdAt":10,"updatedAt":12,"recencyAt":15},{"id":"temp","ephemeral":true}],"nextCursor":" opaque "}`}
	b := syncCall{"thread/list", next, `{"data":[{"id":"two","preview":"Hello\n world","updatedAt":22},{"id":"three"},{"id":"child","parentThreadId":"two"},{"id":"job","source":"exec"}],"nextCursor":null}`}
	r, f := scriptedRuntime(t, chat, a, b, chat, a, b, chat, a, b)
	for i := 0; i < 2; i++ {
		r.syncOnce(t.Context())
		if len(*f) != 7 {
			t.Fatal(*f)
		}
		status := (*f)[0].(model.FactAccountStatusChanged)
		if status.IdentityHint != "a@b" || status.Plan != "plus" || status.State != model.AccountStateReady {
			t.Fatal(status)
		}
		fork := (*f)[1].(model.FactSessionDiscovered)
		if fork.SID != "ported" || fork.Kind != model.SessionKindUser || fork.ForkedFromID != "orig" || fork.Title != "Named" || !fork.TitleAuthoritative || fork.CreatedAtMs != 10000 || fork.UpdatedAtMs != 15000 {
			t.Fatal(fork)
		}
		two := (*f)[2].(model.FactSessionDiscovered)
		if two.SID != "codex:codex/work:two" || two.Title != "Hello world" || two.UpdatedAtMs != 22000 || (*f)[3].(model.FactSessionDiscovered).Title != "three" {
			t.Fatal(*f)
		}
		snap := (*f)[6].(model.FactTopLevelSnapshot)
		if snap.IncludeArchived != (i == 0) || !reflect.DeepEqual(snap.TopLevelNativeIDs, []string{"fork", "two", "three"}) {
			t.Fatal(snap)
		}
		*f = nil
	}
	got, err := r.Discover(t.Context())
	if err != nil || len(got) != 5 || got[0].SID != "ported" {
		t.Fatal(got, err)
	}
}

func TestIncompleteSync(t *testing.T) {
	first := syncCall{"thread/list", active, `{"data":[],"nextCursor":" opaque "}`}
	for name, script := range map[string][]syncCall{
		"error":      {chat, first, {"thread/list", next, "!unavailable"}},
		"cycle":      {chat, first, {"thread/list", next, first.result}},
		"nil":        {{"account/read", "{}", `{"account":null,"requiresOpenaiAuth":true}`}},
		"auth error": {{"account/read", "{}", "!offline"}},
		"stale":      {chat, first, {"thread/list", next, `@{"data":[{"id":"old"}]}`}},
		"malformed":  {chat, {"thread/list", active, "{}"}},
	} {
		t.Run(name, func(t *testing.T) {
			r, f := scriptedRuntime(t, script...)
			r.syncOnce(t.Context())
			for _, fact := range *f {
				if _, ok := fact.(model.FactAccountStatusChanged); !ok {
					t.Fatal(fact)
				}
			}
			if name == "nil" && (*f)[0].(model.FactAccountStatusChanged).State != model.AccountStateLoggedOut {
				t.Fatal(*f)
			}
			if name == "stale" && (r.currentAuthGen() != 1 || len(r.syncTriggerCh) != 1) {
				t.Fatal("missing resync")
			}
		})
	}
}

func TestAPIKeySync(t *testing.T) {
	for _, resp := range []string{`{"account":{"type":"apiKey"}}`, `{"account":null}`} {
		r, f := scriptedRuntime(t, syncCall{"account/read", "{}", resp}, syncCall{"thread/list", `{"currentAccountOnly":false,"archived":false,"modelProviders":[],"sortKey":"updated_at","limit":100}`, `{"data":[]}`})
		r.env.Kind = model.AccountKindAPIKey
		r.env.APIKey = "fake"
		r.syncOnce(t.Context())
		if len(*f) != 2 || (*f)[0].(model.FactAccountStatusChanged).Plan != "api_key" || !(*f)[1].(model.FactTopLevelSnapshot).IncludeArchived {
			t.Fatal(*f)
		}
	}
}

func TestReconcileBatch(t *testing.T) {
	round := []syncCall{chat,
		{"thread/list", `{"currentAccountOnly":true,"archived":true,"modelProviders":[],"includedThreadIds":["a","b","c","d","e","f","g"],"limit":7,"useStateDbOnly":true}`, `{"data":[{"id":"a"}]}`},
		{"thread/list", `{"currentAccountOnly":false,"archived":false,"modelProviders":[],"includedThreadIds":["b","c","d","e","f","g"],"limit":6,"useStateDbOnly":true}`, `{"data":[{"id":"b"}]}`},
		{"thread/list", `{"currentAccountOnly":false,"archived":true,"modelProviders":[],"includedThreadIds":["c","d","e","f","g"],"limit":5,"useStateDbOnly":true}`, `{"data":[{"id":"g"}]}`},
		{"thread/read", `{"threadId":"c","includeTurns":false}`, `{"thread":{"source":{"subagent":"review"}}}`},
		{"thread/read", `{"threadId":"d","includeTurns":false}`, `{"thread":{"source":"exec"}}`},
		{"thread/read", `{"threadId":"e","includeTurns":false}`, "!no rollout found"},
		{"thread/read", `{"threadId":"f","includeTurns":false}`, "!timeout"},
	}
	r, _ := scriptedRuntime(t, append(round, round...)...)
	for _, action := range []driver.ReconcileAction{driver.ReconcileKeep, driver.ReconcileDelete} {
		got, err := r.ReconcileMissingSessions(t.Context(), []string{"a", "b", "", "c", "d", "e", "f", "g", "e"})
		want := map[string]driver.ReconcileResult{
			"a": {Action: driver.ReconcileArchive, Archived: true}, "b": {Action: driver.ReconcileDetach}, "g": {Action: driver.ReconcileDetach},
			"c": {Action: driver.ReconcileReclassify, NewKind: model.SessionKindSubagent}, "d": {Action: driver.ReconcileReclassify, NewKind: model.SessionKindBackground},
			"e": {Action: action}, "f": {Action: driver.ReconcileKeep},
		}
		if err != nil || !reflect.DeepEqual(got, want) || r.notFoundStreaks["f"] != 0 {
			t.Fatal(got, err)
		}
	}
}

func TestLiveThreadNotifications(t *testing.T) {
	r, f := scriptedRuntime(t)
	r.handleNotification("thread/started", json.RawMessage(`{"thread":{"id":"x","ephemeral":true}}`))
	r.handleNotification("thread/started", json.RawMessage(`{"thread":{"id":"fork","name":"Original"}}`))
	r.handleNotification("thread/name/updated", json.RawMessage(`{"threadId":"fork","threadName":"Changed"}`))
	for _, method := range []string{"thread/archived", "thread/unarchived", "thread/deleted"} {
		r.handleNotification(method, json.RawMessage(`{"threadId":"fork"}`))
	}
	if len(*f) != 5 || len(r.syncTriggerCh) != 1 {
		t.Fatal(*f)
	}
	for i, want := range []string{"Original", "Changed", "", ""} {
		got := (*f)[i].(model.FactSessionDiscovered)
		if got.SID != "ported" || got.Title != want || got.Archived != (i == 2) || got.TitleAuthoritative != (i < 2) {
			t.Fatal(got)
		}
	}
	if (*f)[4].(model.FactSessionDeleted).SID != "ported" {
		t.Fatal(*f)
	}
	r.notFoundStreaks = map[string]int{"x": 1}
	r.handleNotification("account/updated", json.RawMessage("{}"))
	r.handleNotification("account/login/completed", json.RawMessage(`{"success":true}`))
	if r.currentAuthGen() != 2 || len(r.notFoundStreaks) != 0 || !r.syncIncludeArchived || len(r.syncTriggerCh) != 1 {
		t.Fatal("auth invalidation")
	}
}

func TestSyncAnnotationsAndIdle(t *testing.T) {
	r, _ := scriptedRuntime(t,
		syncCall{"thread/name/set", `{"threadId":"id","name":"title"}`, "{}"},
		syncCall{"thread/archive", `{"threadId":"id"}`, "{}"},
		syncCall{"thread/unarchive", `{"threadId":"id"}`, "{}"})
	title := " title "
	yes, no := true, false
	if err := r.UpdateSessionAnnotations(t.Context(), "id", &title, &yes, &yes, &yes); err != nil {
		t.Fatal(err)
	}
	if err := r.UpdateSessionAnnotations(t.Context(), "id", nil, nil, nil, &no); err != nil {
		t.Fatal(err)
	}
	if err := r.ReleaseIdle(); err != nil {
		t.Fatal(err)
	}
	gen := r.rpcGen
	r.syncOnce(t.Context())
	if _, err := r.ReconcileMissingSessions(t.Context(), []string{"id"}); err == nil {
		t.Fatal("expected disconnect")
	}
	if r.rpc != nil || r.rpcGen != gen {
		t.Fatal("attempted idle respawn")
	}
}

func TestColdAccountDiscovery(t *testing.T) {
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, "sessions"), 0700); err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string]string{
		"session_index.jsonl": `{"id":"fork","thread_name":"old"}
{"id":"fork","thread_name":"latest"}`,
		"sessions/fork.jsonl": `{"type":"session_meta","payload":{"id":"fork","forked_from_id":"base"}}
{"type":"event_msg","payload":{"type":"user_message","message":"ignore"}}`,
		"sessions/sub.jsonl": `{"type":"session_meta","payload":{"id":"sub","source":{"subagent":{"thread_spawn":{"parent_thread_id":"base"}}}}}
{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"<environment_context>"}]}}
{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"real\n question"}]}}`,
		"sessions/job.jsonl": `{"type":"session_meta","payload":{"id":"job","source":"exec"}}
{"type":"event_msg","payload":{"type":"user_message","message":"job title"}}`,
	} {
		if err := os.WriteFile(filepath.Join(home, path), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, account := range []string{"", "codex/default", "work"} {
		facts, err := New(Config{}).ColdDiscover(t.Context(), driver.AccountEnv{HomeDir: home, AccountID: account})
		if err != nil || len(facts) != 3 {
			t.Fatal(facts, err)
		}
		for _, f := range facts {
			prefix := "codex:"
			if account == "work" {
				prefix += "work:"
			}
			if f.SID != prefix+f.NativeID {
				t.Fatal(f)
			}
			switch f.NativeID {
			case "fork":
				if f.Title != "latest" || f.Kind != model.SessionKindUser || f.ForkedFromID != "base" {
					t.Fatal(f)
				}
			case "sub":
				if f.Title != "real question" || f.Kind != model.SessionKindSubagent || f.ParentNativeID != "base" {
					t.Fatal(f)
				}
			case "job":
				if f.Title != "job title" || f.Kind != model.SessionKindBackground {
					t.Fatal(f)
				}
			default:
				t.Fatal(f)
			}
		}
	}
}

func TestReconcileChunksAndReadLimit(t *testing.T) {
	var ids []string
	for i := 0; i < 101; i++ {
		ids = append(ids, fmt.Sprint(i))
	}
	script := []syncCall{{"account/read", "{}", `{"account":{"type":"apiKey"}}`}}
	for _, chunk := range [][]string{ids[:100], ids[100:]} {
		params, _ := json.Marshal(map[string]any{
			"archived": true, "currentAccountOnly": false, "modelProviders": []string{},
			"useStateDbOnly": true, "includedThreadIds": chunk, "limit": len(chunk),
		})
		script = append(script, syncCall{"thread/list", string(params), `{"data":[]}`})
	}
	for _, id := range ids[:50] {
		script = append(script, syncCall{"thread/read", fmt.Sprintf(`{"threadId":%q,"includeTurns":false}`, id), `{"thread":{"source":"cli"}}`})
	}
	r, _ := scriptedRuntime(t, script...)
	got, err := r.ReconcileMissingSessions(t.Context(), ids)
	if err != nil || len(got) != 50 {
		t.Fatal(got, err)
	}
	for _, id := range ids[:50] {
		if v, ok := got[id]; !ok || v.Action != driver.ReconcileKeep {
			t.Fatal(id, v)
		}
	}
}

func TestStaleReconciliation(t *testing.T) {
	r, _ := scriptedRuntime(t, chat, syncCall{"thread/list", `{"currentAccountOnly":true,"archived":true,"modelProviders":[],"includedThreadIds":["a"],"limit":1,"useStateDbOnly":true}`, `@{"data":[{"id":"a"}]}`})
	r.notFoundStreaks = map[string]int{"a": 1}
	got, err := r.ReconcileMissingSessions(t.Context(), []string{"a"})
	if err != nil || got != nil || len(r.notFoundStreaks) != 0 {
		t.Fatal(got, err)
	}
}

func TestSyncLoopCoalescesTriggers(t *testing.T) {
	page := syncCall{"thread/list", active, `{"data":[]}`}
	r, _ := scriptedRuntime(t, chat, page, chat, page)
	snapshots := make(chan bool, 3)
	if err := r.Start(t.Context(), func(f model.Fact) {
		if snap, ok := f.(model.FactTopLevelSnapshot); ok {
			snapshots <- snap.IncludeArchived
		}
	}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		select {
		case include := <-snapshots:
			if !include {
				t.Fatal("lost archived trigger")
			}
		case <-time.After(3 * time.Second):
			t.Fatal("sync timed out")
		}
		if i == 0 {
			for j := 0; j < 10; j++ {
				r.triggerSync(j == 4)
			}
		}
	}
}
