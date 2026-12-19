package codex

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/procx"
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
		if !snap.IncludeArchived || !reflect.DeepEqual(snap.TopLevelNativeIDs, []string{"fork", "two", "three"}) {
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
	resp := `{"account":{"type":"apiKey"}}`
	r, f := scriptedRuntime(t, syncCall{"account/read", "{}", resp}, syncCall{"thread/list", `{"currentAccountOnly":false,"archived":false,"modelProviders":[],"sortKey":"updated_at","limit":100}`, `{"data":[]}`})
	r.env.Kind = model.AccountKindAPIKey
	r.env.APIKey = "fake"
	r.syncOnce(t.Context())
	if len(*f) != 2 || (*f)[0].(model.FactAccountStatusChanged).Plan != "api_key" || !(*f)[1].(model.FactTopLevelSnapshot).IncludeArchived {
		t.Fatal(*f)
	}
}

func TestReconcileBatch(t *testing.T) {
	const prefix = "00000000-0000-0000-0000-00000000000"
	ids := []string{prefix + "a", prefix + "b", prefix + "c", prefix + "d", prefix + "e", prefix + "f", prefix + "7"}
	list := func(offset int, scoped, archived bool, match string) syncCall {
		params, _ := json.Marshal(map[string]any{"currentAccountOnly": scoped, "archived": archived, "modelProviders": []string{}, "includedThreadIds": ids[offset:], "limit": len(ids) - offset, "useStateDbOnly": true})
		return syncCall{"thread/list", string(params), fmt.Sprintf(`{"data":[{"id":%q}]}`, match)}
	}
	round := []syncCall{chat,
		list(0, true, true, ids[0]), list(1, false, false, ids[1]), list(2, false, true, ids[6]),
		{"thread/read", `{"threadId":"00000000-0000-0000-0000-00000000000c","includeTurns":false}`, `{"thread":{"source":{"subagent":"review"}}}`},
		{"thread/read", `{"threadId":"00000000-0000-0000-0000-00000000000d","includeTurns":false}`, `{"thread":{"source":"exec"}}`},
		{"thread/read", `{"threadId":"00000000-0000-0000-0000-00000000000e","includeTurns":false}`, "!no rollout found"},
		{"thread/read", `{"threadId":"00000000-0000-0000-0000-00000000000f","includeTurns":false}`, "!timeout"},
	}
	r, _ := scriptedRuntime(t, append(round, round...)...)
	for _, action := range []driver.ReconcileAction{driver.ReconcileKeep, driver.ReconcileDelete} {
		got, err := r.ReconcileMissingSessions(t.Context(), driver.ReconcileRequest{NativeIDs: append(ids, "", ids[4])})
		want := map[string]driver.ReconcileResult{
			ids[0]: {Action: driver.ReconcileArchive, Archived: true}, ids[1]: {Action: driver.ReconcileDetach}, ids[6]: {Action: driver.ReconcileDetach},
			ids[2]: {Action: driver.ReconcileReclassify, NewKind: model.SessionKindSubagent}, ids[3]: {Action: driver.ReconcileReclassify, NewKind: model.SessionKindBackground},
			ids[4]: {Action: action}, ids[5]: {Action: driver.ReconcileKeep},
		}
		if err != nil || !reflect.DeepEqual(got.Results, want) || r.notFoundStreaks[ids[5]] != 0 {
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
		if got.SID != "ported" || got.Title != want || got.PartialUpdate != (i != 0) || got.HasRemoteAnnotations != (i == 0) || got.AllowRevive || got.OwnerNativeID != "fork" || (got.ArchivedOverride != nil) != (i >= 2) || i >= 2 && *got.ArchivedOverride != (i == 2) || got.TitleAuthoritative != (i < 2) {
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
	if _, err := r.ReconcileMissingSessions(t.Context(), driver.ReconcileRequest{NativeIDs: []string{"id"}}); err == nil {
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
			if f.AllowRevive || f.HasRemoteAnnotations || f.SID != prefix+f.NativeID {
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
		ids = append(ids, fmt.Sprintf("00000000-0000-0000-0000-%012x", i))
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
	got, err := r.ReconcileMissingSessions(t.Context(), driver.ReconcileRequest{NativeIDs: ids})
	if err != nil || len(got.Results) != 50 {
		t.Fatal(got, err)
	}
	for _, id := range ids[:50] {
		if v, ok := got.Results[id]; !ok || v.Action != driver.ReconcileKeep {
			t.Fatal(id, v)
		}
	}
}

func TestStaleReconciliation(t *testing.T) {
	r, _ := scriptedRuntime(t, chat, syncCall{"thread/list", `{"currentAccountOnly":true,"archived":true,"modelProviders":[],"includedThreadIds":["00000000-0000-0000-0000-00000000000a"],"limit":1,"useStateDbOnly":true}`, `@{"data":[{"id":"00000000-0000-0000-0000-00000000000a"}]}`})
	r.notFoundStreaks = map[string]int{"00000000-0000-0000-0000-00000000000a": 1}
	got, err := r.ReconcileMissingSessions(t.Context(), driver.ReconcileRequest{NativeIDs: []string{"00000000-0000-0000-0000-00000000000a"}})
	if err != nil || got.Results != nil || len(r.notFoundStreaks) != 0 {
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

func TestNullAccountAndGenerationGuards(t *testing.T) {
	null := syncCall{"account/read", "{}", `{"account":null}`}
	r, f := scriptedRuntime(t, null, null)
	r.env.Kind = model.AccountKindAPIKey
	r.env.APIKey = "configured"
	r.syncOnce(t.Context())
	for _, req := range []driver.ReconcileRequest{{NativeIDs: []string{"legacy"}}, {ExpectedAuthGen: 1}, {ExpectedRuntimeGen: 1}} {
		if got, err := r.ReconcileMissingSessions(t.Context(), req); err != nil || got.Results != nil || len(*f) != 0 {
			t.Fatal(got, err, *f)
		}
	}
}

func TestLookupPagesAndLegacyID(t *testing.T) {
	const id = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	const params = `{"currentAccountOnly":true,"archived":true,"modelProviders":[],"includedThreadIds":["` + id + `"],"limit":1,"useStateDbOnly":true`
	r, _ := scriptedRuntime(t, chat, syncCall{"thread/list", params + "}", `{"data":[],"nextCursor":"more"}`}, syncCall{"thread/list", params + `,"cursor":"more"}`, `{"data":[{"id":"` + id + `"}]}`}, syncCall{"thread/read", `{"threadId":"dirty","includeTurns":false}`, `{"thread":{"source":{"subagent":{"thread_spawn":{"parent_thread_id":"parent"}}}}}`})
	r.authGen = 3
	res, err := r.ReconcileMissingSessions(t.Context(), driver.ReconcileRequest{NativeIDs: []string{id, "dirty"}, ExpectedAuthGen: 3})
	if res.OnApplied == nil || r.hasReconciled {
		t.Fatal("premature completion")
	}
	res.OnApplied()
	if err != nil || res.Results[id].Action != driver.ReconcileArchive || res.Results["dirty"].ParentNativeID != "parent" || r.reconciledAuthGen != 3 {
		t.Fatal(res, err)
	}
}

func TestMissMustBeConsecutive(t *testing.T) {
	var script []syncCall
	for _, msg := range []string{"parent thread not found", "parent thread not found", "thread not found", "timeout", "no rollout found", "file not found", "conversation not found", "thread does not exist"} {
		script = append(script, chat, syncCall{"thread/read", `{"threadId":"dirty","includeTurns":false}`, "!" + msg})
	}
	r, _ := scriptedRuntime(t, script...)
	req := driver.ReconcileRequest{NativeIDs: []string{"dirty", "dirty"}}
	for i := range 8 {
		got, err := r.ReconcileMissingSessions(t.Context(), req)
		if err != nil || (got.Results["dirty"].Action == driver.ReconcileDelete) != (i == 7) {
			t.Fatal(i, got, err)
		}
	}
	if isDefiniteThreadNotFound(&RPCError{Code: -32602, Message: "thread not found"}) {
		t.Fatal("invalid params counted")
	}
	r.notFoundStreaks["dirty"] = 1
	r.handleNotification("thread/started", json.RawMessage(`{"thread":{"id":"dirty"}}`))
	if r.notFoundStreaks["dirty"] != 0 {
		t.Fatal("start retained miss")
	}
	r.notFoundStreaks["dirty"] = 1
	r.handleNotification("thread/unarchived", json.RawMessage(`{"threadId":"dirty"}`))
	if r.notFoundStreaks["dirty"] != 0 {
		t.Fatal("unarchive retained miss")
	}
}

func TestImmediateEOFWithProcess(t *testing.T) {
	for range 20 {
		p := &procx.Process{}
		client := newRPCClient(nil, strings.NewReader(""), p, nil, nil)
		<-client.Done()
		if client.proc != p {
			t.Fatal("missing process")
		}
		client.Close()
	}
}

func TestRetryArchivedUntilSuccessfulLookup(t *testing.T) {
	const id = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	const params = `{"currentAccountOnly":true,"archived":true,"modelProviders":[],"includedThreadIds":["` + id + `"],"limit":1,"useStateDbOnly":true}`
	page := syncCall{"thread/list", active, `{"data":[]}`}
	r, f := scriptedRuntime(t, chat, page, chat, syncCall{"thread/list", params, "!offline"}, chat, page, chat, syncCall{"thread/list", params, `{"data":[{"id":"` + id + `"}]}`}, chat, page)
	r.authGen = 2
	r.rpcGen = 4
	for i := range 3 {
		r.syncOnce(t.Context())
		s := (*f)[len(*f)-1].(model.FactTopLevelSnapshot)
		if s.IncludeArchived != (i < 2) || s.AuthGen != 2 || s.RuntimeGen != 4 {
			t.Fatal(i, s)
		}
		if i < 2 {
			resp, err := r.ReconcileMissingSessions(t.Context(), driver.ReconcileRequest{NativeIDs: []string{id}, ExpectedAuthGen: s.AuthGen, ExpectedRuntimeGen: s.RuntimeGen})
			if resp.OnApplied != nil {
				resp.OnApplied()
			}
			if (err != nil) != (i == 0) {
				t.Fatal(err)
			}
		}
	}
}

func TestOverlappingLookupCannotAdvanceMiss(t *testing.T) {
	r, _ := scriptedRuntime(t)
	r.notFoundStreaks = map[string]int{"x": 1}
	r.reconcileMu.Lock()
	defer r.reconcileMu.Unlock()
	got, err := r.ReconcileMissingSessions(t.Context(), driver.ReconcileRequest{NativeIDs: []string{"x"}})
	if err == nil || got.Results != nil || r.notFoundStreaks["x"] != 1 {
		t.Fatal(got, err, r.notFoundStreaks)
	}
}

func TestEventsInvalidateReturnedDelete(t *testing.T) {
	for _, event := range []string{"thread/unarchived", "thread/archived", "thread/started", "account/updated", "account/login/completed"} {
		r, _ := scriptedRuntime(t, chat, syncCall{"thread/read", `{"threadId":"dirty","includeTurns":false}`, "!thread not found"})
		r.notFoundStreaks = map[string]int{"dirty": 1}
		req := driver.ReconcileRequest{NativeIDs: []string{"dirty"}}
		resp, err := r.ReconcileMissingSessions(t.Context(), req)
		if err != nil || resp.Results["dirty"].Action != driver.ReconcileDelete || !r.IsReconcileFresh(req, resp.Token) {
			t.Fatal(event, resp, err)
		}
		r.handleNotification(event, json.RawMessage(`{"thread":{"id":"dirty"},"threadId":"dirty","success":true}`))
		if r.IsReconcileFresh(req, resp.Token) {
			t.Fatal(event)
		}
	}
}

func TestPartialSyncRetainsDiscoveries(t *testing.T) {
	r, f := scriptedRuntime(t, chat, syncCall{"thread/list", active, `{"data":[{"id":"keep"}],"nextCursor":" opaque "}`}, syncCall{"thread/list", next, `{"data":[],"nextCursor":" opaque "}`})
	r.syncOnce(t.Context())
	if len(*f) != 2 || (*f)[1].(model.FactSessionDiscovered).NativeID != "keep" {
		t.Fatal(*f)
	}
}

func TestCatalogInheritAndAllGroups(t *testing.T) {
	r, _ := scriptedRuntime(t, syncCall{"model/list", "{}", "!unavailable"}, syncCall{"account/rateLimits/read", "{}", `{"rateLimitsByLimitId":{"z":{"primary":{"windowDurationMins":45}},"a":{"secondary":{"windowDurationMins":1440}}}}`})
	r.homeDir = t.TempDir()
	if err := os.WriteFile(filepath.Join(r.homeDir, "config.toml"), []byte("approval_policy='never'\nsandbox_mode='read-only'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cat, err := r.GetControlCatalog(t.Context(), "thread", "")
	if err != nil || len(cat.Models) != 0 || cat.ModelReadOnlyReason == "" || len(cat.QuotaWindows) != 2 || cat.QuotaWindows[0].GroupLabel != "a" || cat.QuotaWindows[1].WindowID != "45m" {
		t.Fatal(cat, err)
	}
	for i, val := range []string{"never", "read-only"} {
		s := cat.Settings[i]
		o := s.Options[0]
		if s.DefaultValue != "" || o.Value != "" || o.Label != "继承桌面默认" || !strings.Contains(o.Description, val) {
			t.Fatal(s)
		}
	}
}

func TestPolicyGenerationAndMissingFields(t *testing.T) {
	rpc := &RPCClient{}
	r := &Runtime{rpc: rpc, rpcGen: 1}
	p := sessionPolicy{ApprovalPolicy: "never", Sandbox: "workspaceWrite"}
	r.recordPolicy("s", 1, p)
	r.recordPolicy("s", 1, sessionPolicy{})
	if r.policies["s"] != [2]string{} {
		t.Fatal(r.policies)
	}
	r.recordPolicy("s", 1, p)
	r.disconnect(rpc, false)
	r.recordPolicy("s", 1, p)
	if len(r.policies) != 0 {
		t.Fatal(r.policies)
	}
}

func TestActiveScanContinuesAcrossTicks(t *testing.T) {
	script := []syncCall{chat}
	for i := 0; i < 17; i++ {
		params := active
		if i > 0 {
			params = fmt.Sprintf("%s,\"cursor\":\"%d\"}", active[:len(active)-1], i)
		}
		if i == 16 {
			script = append(script, chat)
		}
		cursor := fmt.Sprint(i + 1)
		if i == 16 {
			cursor = ""
		}
		script = append(script, syncCall{"thread/list", params, fmt.Sprintf(`{"data":[{"id":"t%d"}],"nextCursor":%q}`, i, cursor)})
	}
	r, facts := scriptedRuntime(t, script...)
	r.syncOnce(t.Context())
	for _, f := range *facts {
		if _, ok := f.(model.FactTopLevelSnapshot); ok {
			t.Fatal("partial snapshot")
		}
	}
	r.syncOnce(t.Context())
	snap, ok := (*facts)[len(*facts)-1].(model.FactTopLevelSnapshot)
	if !ok || len(snap.TopLevelNativeIDs) != 17 || snap.TopLevelNativeIDs[16] != "t16" {
		t.Fatal(snap)
	}
}

func TestUsageIncludesRollout201(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "sessions")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for i := range 201 {
		data := fmt.Sprintf(`{"type":"session_meta","payload":{"id":"t%d","cwd":"repo"}}
{"timestamp":"2026-12-11T05:00:00Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":100,"output_tokens":20}}}}
`, i)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("rollout-t%d.jsonl", i)), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if got := len(ScanRolloutUsage(home, "account", 1)); got != 201 {
		t.Fatal(got)
	}
}

func TestRestartRejectedCodexContinuation(t *testing.T) {
	r, facts := scriptedRuntime(t, chat, syncCall{"thread/list", next, "!invalid cursor"}, chat, syncCall{"thread/list", active, `{"data":[{"id":"fresh"}]}`})
	r.activeScan = activeScan{only: true, cursor: " opaque ", ids: []string{"old"}, seen: map[string]bool{" opaque ": true}}
	r.syncOnce(t.Context())
	if r.activeScan.cursor != "" || len(r.activeScan.ids) > 0 || len(r.activeScan.seen) > 0 {
		t.Fatal(r.activeScan, *facts)
	}
	for _, f := range *facts {
		if _, ok := f.(model.FactTopLevelSnapshot); ok {
			t.Fatal("reconciled partial scan")
		}
	}
	r.syncOnce(t.Context())
	snap := (*facts)[len(*facts)-1].(model.FactTopLevelSnapshot)
	if !reflect.DeepEqual(snap.TopLevelNativeIDs, []string{"fresh"}) {
		t.Fatal(snap)
	}
}
