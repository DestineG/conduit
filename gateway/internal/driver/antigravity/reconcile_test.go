package antigravity

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestMissingArchiveAndEmptyFullPoll(t *testing.T) {
	var c Conversation
	c.Annotations.Archived = true
	if res := classifyMissing(&c, nil); res.Action != driver.ReconcileArchive || !res.Archived {
		t.Fatal(res)
	}
	if classifyMissing(nil, context.DeadlineExceeded).Action != driver.ReconcileKeep {
		t.Fatal("transient error")
	}
	var r Runtime
	for i, tc := range []struct {
		full, complete bool
		n              int
		want           bool
	}{
		{true, true, 0, false}, {false, false, 0, false}, {true, true, 0, true}, {true, false, 0, false}, {true, true, 0, false}, {true, true, 1, true}, {true, true, 0, false},
	} {
		if got := r.observeListLocked(tc.full, tc.complete, tc.n); got != tc.want {
			t.Fatalf("poll %d: %v", i, got)
		}
	}
}

func TestReconcileRPCLimitAndEmptySnapshot(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/GetConversation") {
			calls.Add(1)
			_, _ = w.Write([]byte(`{"conversation":{"annotations":{"archived":true}}}`))
			return
		}
		_, _ = w.Write([]byte(`{"conversations":[]}`))
	}))
	defer server.Close()
	d := New(Config{DataDir: t.TempDir(), LSAddress: server.URL, CSRFToken: "test"})
	runtime, err := d.OpenRuntime(t.Context(), driver.RuntimeEnv{StandardSourceID: "test"})
	if err != nil {
		t.Fatal(err)
	}
	r := runtime.(*Runtime)
	r.lsStartTimeFn = func(string) int64 { return 1 }
	var ids []string
	for i := 0; i < 60; i++ {
		ids = append(ids, strconv.Itoa(i))
	}
	out, err := r.ReconcileMissingSessions(t.Context(), driver.ReconcileRequest{NativeIDs: ids})
	if err != nil || calls.Load() != 50 || len(out.Results) != 50 || out.Results["0"].Action != driver.ReconcileArchive {
		t.Fatal(err, calls.Load(), out)
	}
	var snapshots []model.FactTopLevelSnapshot
	r.sink = func(f model.Fact) {
		if s, ok := f.(model.FactTopLevelSnapshot); ok {
			snapshots = append(snapshots, s)
		}
	}
	r.pollOnce(t.Context())
	if len(snapshots) != 0 {
		t.Fatal("premature empty snapshot")
	}
	r.lastFullList = time.Time{}
	r.pollOnce(t.Context())
	if len(snapshots) != 1 || !snapshots[0].IncludeArchived || snapshots[0].TopLevelNativeIDs != nil {
		t.Fatal(snapshots)
	}
}

func TestHotMissingSchedulesFullList(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if strings.HasSuffix(req.URL.Path, "/GetConversation") {
			http.NotFound(w, req)
			return
		}
		_, _ = w.Write([]byte(`{"conversations":[]}`))
	}))
	defer server.Close()
	d := New(Config{DataDir: t.TempDir(), LSAddress: server.URL, CSRFToken: "test"})
	rt, err := d.OpenRuntime(t.Context(), driver.RuntimeEnv{StandardSourceID: "test"})
	if err != nil {
		t.Fatal(err)
	}
	r := rt.(*Runtime)
	r.lsStartTimeFn = func(string) int64 { return 1 }
	r.SetHotSessions([]string{"missing"})
	r.lastFullList = time.Now()
	var idle atomic.Bool
	r.sink = func(f model.Fact) {
		switch v := f.(type) {
		case model.FactSessionDeleted:
			t.Error("direct deletion")
		case model.FactActivityObserved:
			if v.SID == CanonicalSessionID("missing") {
				idle.Store(true)
			}
		}
	}
	r.pollOnce(t.Context())
	if !r.lastFullList.IsZero() || !idle.Load() {
		t.Fatal("missing hot session did not force full poll")
	}
	for _, ls := range []bool{false, true} {
		f := d.convsToFacts("test", []Conversation{{ID: "x"}}, ls)[0]
		if f.AllowRevive != ls || f.HasRemoteAnnotations != ls {
			t.Fatal(f)
		}
	}
}

func TestLongListAndTokenCycle(t *testing.T) {
	for _, cycle := range []bool{false, true} {
		var pages atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			i := int(pages.Add(1))
			token := strconv.Itoa(i)
			if cycle {
				token = "repeat"
			} else if i == 11 {
				token = ""
			}
			_, _ = w.Write([]byte(`{"conversations":[{"id":"` + strconv.Itoa(i) + `"}],"nextPageToken":"` + token + `"}`))
		}))
		client := NewSidecarClientWithConfig(Config{DataDir: t.TempDir(), LSAddress: server.URL, CSRFToken: "test"})
		rows, complete, ls, err := client.ListConversationsWithStatus(t.Context())
		server.Close()
		if err != nil || !ls || complete == cycle || cycle && len(rows) != 2 || !cycle && len(rows) != 11 {
			t.Fatal(len(rows), complete, ls, err)
		}
	}
}

func TestPollHotDuringBlockedList(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "GetConversation") {
			_, _ = w.Write([]byte(`{"conversation":{"id":"hot","state":{"runState":"RUN_STATE_RUNNING"}}}`))
			return
		}
		close(entered)
		<-release
		_, _ = w.Write([]byte(`{"conversations":[]}`))
	}))
	defer server.Close()
	d := New(Config{DataDir: t.TempDir(), LSAddress: server.URL, CSRFToken: "test"})
	runtime, err := d.OpenRuntime(t.Context(), driver.RuntimeEnv{StandardSourceID: "test"})
	if err != nil {
		t.Fatal(err)
	}
	r := runtime.(*Runtime)
	r.SetHotSessions([]string{"hot"})
	r.lsStartTimeFn = func(string) int64 { return 1 }
	var busy atomic.Bool
	r.sink = func(f model.Fact) {
		if obs, ok := f.(model.FactActivityObserved); ok && obs.State == model.ActivityBusy {
			busy.Store(true)
		}
	}
	done := make(chan struct{})
	go func() { defer close(done); r.pollOnce(t.Context()) }()
	defer func() { close(release); <-done }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("no list")
	}
	r.pollOnce(t.Context())
	if !busy.Load() {
		t.Fatal("hot poll starved")
	}
}

func TestPagedRoundsKeepContinuation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ PageToken string }
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			t.Error(err)
		}
		page, _ := strconv.Atoi(in.PageToken)
		next := strconv.Itoa(page + 1)
		if page == 21 {
			next = ""
		}
		fmt.Fprintf(w, `{"conversations":[{"id":"c%d"}],"nextPageToken":%q}`, page, next)
	}))
	defer server.Close()
	d := New(Config{DataDir: t.TempDir(), LSAddress: server.URL, CSRFToken: "test"})
	runtime, err := d.OpenRuntime(t.Context(), driver.RuntimeEnv{StandardSourceID: "test"})
	if err != nil {
		t.Fatal(err)
	}
	r := runtime.(*Runtime)
	r.lsStartTimeFn = func(string) int64 { return 1 }
	var ids []string
	r.sink = func(f model.Fact) {
		if snap, ok := f.(model.FactTopLevelSnapshot); ok {
			ids = snap.TopLevelNativeIDs
		}
	}
	r.pollOnce(t.Context())
	if len(ids) != 0 || r.scan.token != "16" {
		t.Fatal(ids, r.scan.token)
	}
	r.pollOnce(t.Context())
	if len(ids) != 22 || ids[21] != "c21" {
		t.Fatal(ids)
	}
	children, complete, err := r.client.ListChildConversations(t.Context(), "parent")
	if err != nil || complete || len(children) != 20 {
		t.Fatal(len(children), complete, err)
	}
	children, complete, err = r.client.ListChildConversations(t.Context(), "parent")
	if err != nil || !complete || len(children) != 2 || children[0].ID != "c20" {
		t.Fatal(children, complete, err)
	}
}

func TestRejectedContinuationRestartsWithoutUnknown(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ PageToken string }
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			t.Error(err)
		}
		if in.PageToken != "" {
			http.Error(w, "invalid page token", 400)
			return
		}
		fmt.Fprint(w, `{"conversations":[{"id":"fresh"}]}`)
	}))
	defer server.Close()
	d := New(Config{DataDir: t.TempDir(), LSAddress: server.URL, CSRFToken: "test"})
	runtime, err := d.OpenRuntime(t.Context(), driver.RuntimeEnv{StandardSourceID: "test"})
	if err != nil {
		t.Fatal(err)
	}
	r := runtime.(*Runtime)
	r.lsStartTimeFn = func(string) int64 { return 1 }
	r.lastFullList = time.Now()
	r.lsFailStreak = 1
	r.scan = conversationScan{token: "bad", ids: map[string]bool{"old": true}, top: []string{"old"}}
	var ids []string
	r.sink = func(f model.Fact) {
		switch v := f.(type) {
		case model.FactTopLevelSnapshot:
			ids = v.TopLevelNativeIDs
		case model.FactActivityObserved:
			if v.State == model.ActivityUnknown {
				t.Error("false outage")
			}
		}
	}
	r.pollOnce(t.Context())
	if len(ids) != 0 || r.scan.token != "" || len(r.scan.ids) > 0 {
		t.Fatal(ids, r.scan)
	}
	r.pollOnce(t.Context())
	if len(ids) != 1 || ids[0] != "fresh" {
		t.Fatal(ids)
	}
	r.client.childTokens.Store("p", "bad")
	if _, complete, err := r.client.ListChildConversations(t.Context(), "p"); err == nil || complete {
		t.Fatal(complete, err)
	}
	if rows, complete, err := r.client.ListChildConversations(t.Context(), "p"); err != nil || !complete || len(rows) != 1 {
		t.Fatal(rows, complete, err)
	}
}

func TestOldListBusyAfterHotIdleAndDispatch(t *testing.T) {
	var children atomic.Int32
	entered, release := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "GetConversation") {
			fmt.Fprint(w, `{"conversation":{"id":"hot","state":{"runState":"RUN_STATE_IDLE"}}}`)
			return
		}
		var in struct{ ParentConversationID string }
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			t.Error(err)
		}
		if in.ParentConversationID != "" {
			children.Add(1)
			fmt.Fprint(w, "{}")
			return
		}
		close(entered)
		<-release
		fmt.Fprint(w, `{"conversations":[{"id":"hot","state":{"runState":"RUN_STATE_RUNNING"}},{"id":"other","state":{"runState":"RUN_STATE_RUNNING"}}]}`)
	}))
	defer server.Close()
	d := New(Config{DataDir: t.TempDir(), LSAddress: server.URL, CSRFToken: "test"})
	runtime, err := d.OpenRuntime(t.Context(), driver.RuntimeEnv{StandardSourceID: "test"})
	if err != nil {
		t.Fatal(err)
	}
	r := runtime.(*Runtime)
	r.lsStartTimeFn = func(string) int64 { return 1 }
	r.SetHotSessions([]string{"hot"})
	var busy, idle atomic.Int32
	r.sink = func(f model.Fact) {
		if v, ok := f.(model.FactActivityObserved); ok {
			switch v.State {
			case model.ActivityBusy:
				busy.Add(1)
			case model.ActivityIdle:
				idle.Add(1)
			}
		}
	}
	done := make(chan struct{})
	go func() { defer close(done); r.pollOnce(t.Context()) }()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		close(release)
		t.Fatal("no list")
	}
	r.pollOnce(t.Context())
	r.markDispatch("hot")
	r.markDispatch("other")
	close(release)
	<-done
	if children.Load() != 2 {
		t.Fatal("child listing did not outlive the page-one context", children.Load())
	}
	if busy.Load() != 0 || idle.Load() != 1 {
		t.Fatal(busy.Load(), idle.Load())
	}
}

func TestS4StopDrainsPollCallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"conversations":[{"id":"c","state":{"runState":"RUN_STATE_IDLE"}}]}`))
	}))
	defer server.Close()
	d := New(Config{DataDir: t.TempDir(), LSAddress: server.URL, CSRFToken: "test"})
	rt, err := d.OpenRuntime(t.Context(), driver.RuntimeEnv{StandardSourceID: "test"})
	if err != nil {
		t.Fatal(err)
	}
	r := rt.(*Runtime)
	r.lsStartTimeFn = func(string) int64 { return 1 }
	entered, release, done := make(chan struct{}, 1), make(chan struct{}), make(chan struct{})
	if err := r.Start(t.Context(), func(model.Fact) {
		select {
		case entered <- struct{}{}:
		default:
		}
		<-release
	}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		close(release)
		r.Stop()
		t.Fatal("no poll callback")
	}
	go func() { r.Stop(); close(done) }()
	<-r.stopCh
	select {
	case <-done:
		t.Error("Stop returned during callback")
	case <-time.After(25 * time.Millisecond):
	}
	close(release)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Stop did not drain")
	}
}
