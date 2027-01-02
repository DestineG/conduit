package antigravity

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func writeSwarmFixture(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestSwarmWorkerExcludedFromSnapshotAndBoundByTopology(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var in struct{ ParentConversationID string }
		if err := json.NewDecoder(req.Body).Decode(&in); err != nil {
			t.Error(err)
		}
		if in.ParentConversationID != "" {
			_, _ = w.Write([]byte(`{"conversations":[]}`))
			return
		}
		_, _ = w.Write([]byte(`{"conversations":[{"id":"worker","metadata":{"parentConversationId":" SwArM "}},{"id":"parent"}]}`))
	}))
	defer server.Close()
	dir := t.TempDir()
	writeSwarmFixture(t, filepath.Join(swarmDirForConv(filepath.Join(dir, "brain"), "parent"), "members.json"),
		`{"members":{"reviewer":{"conversation_id":"worker","role":"worker"}}}`)
	d := New(Config{DataDir: dir, LSAddress: server.URL, CSRFToken: "test"})
	rt, err := d.OpenRuntime(t.Context(), driver.RuntimeEnv{StandardSourceID: "test"})
	if err != nil {
		t.Fatal(err)
	}
	r := rt.(*Runtime)
	r.lsStartTimeFn = func(string) int64 { return 1 }
	var workers []model.FactSessionDiscovered
	var top []string
	r.sink = func(f model.Fact) {
		switch v := f.(type) {
		case model.FactSessionDiscovered:
			if v.NativeID == "worker" {
				workers = append(workers, v)
			}
		case model.FactTopLevelSnapshot:
			top = v.TopLevelNativeIDs
		}
	}
	r.pollOnce(t.Context())
	if len(top) != 1 || top[0] != "parent" {
		t.Fatalf("unexpected top-level IDs: %v", top)
	}
	if len(workers) != 2 || workers[0].Kind != model.SessionKindSwarmWorker || workers[0].ParentNativeID != "" ||
		workers[1].Kind != model.SessionKindSubagent || workers[1].ParentNativeID != "parent" || workers[1].Title != "reviewer" {
		t.Fatalf("expected LS worker followed by T3 binding, got %+v", workers)
	}
}

func TestBrainFallbackClassifiesWorkersAndUserInput(t *testing.T) {
	const (
		worker  = "11111111-2222-4333-8444-555555555555"
		monitor = "22222222-2222-4333-8444-555555555555"
		late    = "33333333-2222-4333-8444-555555555555"
		parent  = "44444444-2222-4333-8444-555555555555"
	)
	dir := t.TempDir()
	client := NewSidecarClient(dir)
	brain := client.BrainDir()
	writeSwarmFixture(t, filepath.Join(swarmDirForConv(brain, parent), "members.json"),
		`{"members":{"lead":{"conversation_id":"`+parent+`","role":"coordinator"},"reviewer":{"conversation_id":"`+worker+`","role":"worker"}}}`)
	writeSwarmFixture(t, TranscriptPath(brain, worker), `{"type":"USER_INPUT","content":"<USER_REQUEST>Assigned work</USER_REQUEST>"}`)
	writeSwarmFixture(t, TranscriptPath(brain, monitor), `{"type":"SYSTEM_MESSAGE","content":"swarm_monitor"}
{"type":"PLANNER_RESPONSE","content":"USER_INPUT"}`)
	writeSwarmFixture(t, filepath.Join(dir, "annotations", monitor+".pbtxt"), "present")
	writeSwarmFixture(t, TranscriptPath(brain, parent), `{"type":"USER_INPUT","content":"<USER_REQUEST>Review changes</USER_REQUEST>"}`)
	writeSwarmFixture(t, TranscriptPath(brain, late), strings.Repeat(`{"type":"SYSTEM_MESSAGE"}`+"\n", 8)+
		`{"type":"USER_INPUT","content":"After preamble"}`)

	convs := client.scanBrainDirFallback()
	facts := New(Config{DataDir: dir}).convsToFacts("test", convs, false)
	want := map[string]struct {
		kind  model.SessionKind
		title string
	}{
		worker:  {model.SessionKindSwarmWorker, "reviewer"},
		monitor: {model.SessionKindSubagent, monitor},
		parent:  {model.SessionKindUser, "Review changes"},
		late:    {model.SessionKindUser, "After preamble"},
	}
	for i, f := range facts {
		w, ok := want[f.NativeID]
		if !ok || convs[i].FallbackKind != w.kind || f.Kind != w.kind || f.Title != w.title {
			t.Errorf("unexpected fallback for %s: kind=%v fact=%+v", f.NativeID, convs[i].FallbackKind, f)
		}
		delete(want, f.NativeID)
	}
	if len(want) != 0 {
		t.Fatalf("missing conversations: %v", want)
	}
}
