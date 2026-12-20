package antigravity

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

type hookHandler struct{ http.Handler }

func (h *hookHandler) HandleHTTP(_ string, v http.Handler) { h.Handler = v }
func TestHookBudget(t *testing.T) {
	for _, mode := range []string{"large", "deadline", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			d := New(Config{ApprovalTimeout: 3 * time.Second})
			var h hookHandler
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var facts []model.Fact
			d.RegisterHooks(&h, func(f model.Fact) {
				facts = append(facts, f)
				if mode == "cancel" {
					cancel()
				}
			})
			body := `{"event":"PreToolUse","conversationId":"c"}`
			if mode == "large" {
				body += strings.Repeat(" ", (2<<20)+1-len(body))
			}
			r := httptest.NewRequestWithContext(ctx, "POST", "/", strings.NewReader(body))
			if mode == "deadline" {
				r.Header.Set(driver.HookDeadlineHeader, strconv.FormatInt(time.Now().Add(time.Second).UnixMilli(), 10))
			}
			w := httptest.NewRecorder()
			start := time.Now()
			h.ServeHTTP(w, r)
			if len(d.pendingHookWaits) != 0 {
				t.Fatal("pending approval leaked")
			}
			if mode == "large" {
				if w.Code != 413 || len(facts) != 0 {
					t.Fatal(w.Code, facts)
				}
				return
			}
			if len(facts) != 2 || time.Since(start) > time.Second || !strings.Contains(w.Body.String(), "ask") {
				t.Fatal(facts, w.Body)
			}
			a := facts[0].(model.FactApprovalRequested).Approval
			b := facts[1].(model.FactApprovalResolved).Approval
			if a.ApprovalID != b.ApprovalID || b.State != model.ApprovalStateExpired || mode == "deadline" && a.ExpiresAtMs-a.CreatedAtMs != 100 {
				t.Fatal(a, b)
			}
		})
	}
}

func TestOnlyTrailingAttachments(t *testing.T) {
	for _, s := range []string{"Explain Attached local files:\n- /foo", "Attached local files:\n", "note\nAttached local files:\n- /foo\nmore prose"} {
		if got, a := ExtractUserAttachments(s); got != s || len(a) != 0 {
			t.Fatal(got, a)
		}
	}
	text := "Attached local files:\nquoted"
	if got, a := ExtractUserAttachments(text + "\nAttached local files:\n- /foo"); got != text || len(a) != 1 {
		t.Fatal(got, a)
	}
}

func TestProjectRoots(t *testing.T) {
	p, ok := ParseProjectJSON("p", []byte(`{"projectResources":{"resources":[{},{"folderUri":"file:///one"},{"folderUri":"file:///two"}]}}`))
	if !ok || len(p.WorkspacePaths) != 2 || p.WorkspacePath != p.WorkspacePaths[0] {
		t.Fatal(p)
	}
	cache := newProjectCache("")
	cache.projectsByID = map[string]ProjectInfo{"p": p}
	if id, ok := cache.FindByWorkspacePath(p.WorkspacePaths[1]); !ok || id != "p" {
		t.Fatal(id, ok)
	}
	cache.projectsByID["other"] = ProjectInfo{WorkspacePath: p.WorkspacePaths[1]}
	if _, ok := cache.FindByWorkspacePath(p.WorkspacePaths[1]); ok {
		t.Fatal("ambiguous secondary root")
	}
}

func TestHookHeaderAndSingleDelivery(t *testing.T) {
	d := New(Config{ApprovalTimeout: time.Second})
	rt := &Runtime{driver: d}
	var h hookHandler
	var delivered atomic.Int32
	d.RegisterHooks(&h, func(f model.Fact) {
		req, ok := f.(model.FactApprovalRequested)
		if !ok {
			t.Errorf("unexpected expiry %T", f)
			return
		}
		done := make(chan struct{}, 2)
		for range 2 {
			go func() {
				if err := rt.DecideApproval(t.Context(), req.Approval.ApprovalID, model.ApprovalDecision{Action: model.ApprovalActionApproveOnce}); err == nil {
					delivered.Add(1)
				}
				done <- struct{}{}
			}()
		}
		<-done
		<-done
	})
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"conversationId":"c"}`))
	req.Header.Set(driver.HookEventHeader, "PreToolUse")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if delivered.Load() != 1 || !strings.Contains(w.Body.String(), "allow") {
		t.Fatal(delivered.Load(), w.Body)
	}
}

func TestSessionStartHeaderPolls(t *testing.T) {
	calls := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls <- struct{}{}
		_, _ = w.Write([]byte(`{"conversations":[]}`))
	}))
	defer server.Close()
	d := New(Config{DataDir: t.TempDir(), LSAddress: server.URL, CSRFToken: "test"})
	runtime, err := d.OpenRuntime(t.Context(), driver.RuntimeEnv{StandardSourceID: "test"})
	if err != nil {
		t.Fatal(err)
	}
	rt := runtime.(*Runtime)
	rt.sink = func(model.Fact) {}
	rt.lsStartTimeFn = func(string) int64 { return 1 }
	var h hookHandler
	d.RegisterHooks(&h, rt.sink)
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"conversationId":"c"}`))
	req.Header.Set(driver.HookEventHeader, "SessionStart")
	h.ServeHTTP(httptest.NewRecorder(), req)
	select {
	case <-calls:
	case <-time.After(time.Second):
		t.Fatal("missing poll")
	}
	rt.listMu.Lock()
	rt.listMu.Unlock()
}

func TestSendMessageContextErrors(t *testing.T) {
	c := &SidecarClient{}
	expired, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()
	stopped, stop := context.WithCancel(t.Context())
	stop()
	for _, ctx := range []context.Context{expired, stopped} {
		if err := c.SendMessageAsUser(ctx, "c", "text", ""); !errors.Is(err, ctx.Err()) {
			t.Fatal(err)
		}
	}
}

func TestSecondaryProjectRootAuthorized(t *testing.T) {
	d := New(Config{ConfigDir: t.TempDir(), DataDir: t.TempDir()})
	d.projects.projectsByID["p"] = ProjectInfo{WorkspacePath: "first", WorkspacePaths: []string{"first", "second"}}
	c := Conversation{ID: "c"}
	c.Metadata.ProjectID = "p"
	f := d.convsToFacts("account", []Conversation{c}, true)[0]
	if !slices.Contains(f.AuthorizedRoots, "second") {
		t.Fatal(f.AuthorizedRoots)
	}
}

func TestStaleCatalogMissOnSend(t *testing.T) {
	r := &Runtime{client: &SidecarClient{dataDir: t.TempDir(), configDir: t.TempDir()}, env: driver.RuntimeEnv{CacheDir: t.TempDir(), AgentID: AgentID}}
	defer r.catalog.stop()
	r.cachedModels([]model.ModelDescriptor{{ModelID: "old", Available: true}})
	cat, err := r.GetControlCatalog(t.Context(), "", "")
	if err != nil || len(cat.Models) != 1 || cat.ModelReadOnlyReason == "" {
		t.Fatal(cat, err)
	}
	r.catalog.mu.Lock()
	loading := r.catalog.loading
	r.catalog.mu.Unlock()
	if loading != nil {
		<-loading
	}
	r.catalog.mu.Lock()
	r.catalog.next = time.Now().Add(time.Hour)
	r.catalog.mu.Unlock()
	_, err = r.SendTurn(t.Context(), driver.SendTurnReq{Config: model.SessionConfig{Model: &model.ModelSelection{ModelID: "newer"}}})
	if err == nil || !strings.Contains(err.Error(), "agentapi executable not found") {
		t.Fatal(err)
	}
	r.catalog.mu.Lock()
	retried := r.catalog.loading != nil || time.Until(r.catalog.next) < time.Minute
	r.catalog.mu.Unlock()
	if !retried {
		t.Fatal("model miss did not trigger refresh")
	}
}
