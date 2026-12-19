package antigravity

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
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
