package antigravity

import (
	"context"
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
	runtime, err := d.OpenRuntime(t.Context(), driver.AccountEnv{AccountID: "test"})
	if err != nil {
		t.Fatal(err)
	}
	r := runtime.(*Runtime)
	r.lsStartTimeFn = func(string) int64 { return 1 }
	var ids []string
	for i := 0; i < 60; i++ {
		ids = append(ids, strconv.Itoa(i))
	}
	out, err := r.ReconcileMissingSessions(t.Context(), ids)
	if err != nil || calls.Load() != 50 || len(out) != 50 || out["0"].Action != driver.ReconcileArchive {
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
	if len(snapshots) != 1 || snapshots[0].TopLevelNativeIDs != nil {
		t.Fatal(snapshots)
	}
}
