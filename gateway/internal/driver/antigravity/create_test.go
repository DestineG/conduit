package antigravity

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestCreateSessionLS(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "projects"), 0700); err != nil {
		t.Fatal(err)
	}
	project := []byte(`{"projectResources":{"resources":[{"folderUri":"file:///C:/Work/Repo"}]}}`)
	if err := os.WriteFile(filepath.Join(dir, "projects", "physical.json"), project, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "projects", "nested.json"), []byte(strings.Replace(string(project), "Repo", "Repo/Sub", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, id, root, project, reply, wantErr string }{
		{"standalone", "", "", "", `{"conversationId":"c"}`, ""},
		{"virtual", "agy-project:live", "", "live", `{"conversation":{"id":"c"}}`, ""},
		{"physical", "ws", `c:\WORK\repo\`, "physical", `{"conversationId":"c"}`, ""},
		{"nested", "ws", "c:/WORK/repo/./sub/", "nested", `{"conversationId":"c"}`, ""},
		{"error", "", "", "", "denied", "denied"},
		{"missing ID", "", "", "", `{}`, "empty conversation ID"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/product.v1.ConversationService/CreateConversation" || r.Method != "POST" {
					t.Error(r.URL)
				}
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				if project, ok := body["projectId"]; ok != (tc.project != "") || ok && project != tc.project || body["prompt"] != nil {
					t.Error(body)
				}
				if tc.reply == "denied" {
					w.WriteHeader(403)
				}
				fmt.Fprint(w, tc.reply)
			}))
			defer srv.Close()
			cfg := Config{ConfigDir: dir, DataDir: t.TempDir(), LSAddress: srv.URL, CSRFToken: "test", AgentAPIBinary: os.Args[0]}
			rt := &Runtime{driver: New(cfg), client: NewSidecarClientWithConfig(cfg)}
			out, err := rt.CreateSession(t.Context(), driver.CreateSessionReq{WorkspaceID: tc.id, WorkspaceRoot: tc.root, InitialPrompt: "actual"})
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatal(err)
				}
				return
			}
			if !rt.driver.Capabilities().CreateSession || err != nil || out.NativeID != "c" || out.InitialPromptDispatched {
				t.Fatal(out, err)
			}
		})
	}
	if err := os.WriteFile(filepath.Join(dir, "projects", "other.json"), project, 0600); err != nil {
		t.Fatal(err)
	}
	if _, ok := newProjectCache(filepath.Join(dir, "projects")).FindByWorkspacePath("C:/work/repo"); ok {
		t.Fatal("ambiguous project")
	}
}

func TestCreateNeedsLSAndAgentAPI(t *testing.T) {
	t.Setenv("ANTIGRAVITY_LS_ADDRESS", "")
	t.Setenv("ANTIGRAVITY_LS_ADDR", "")
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("unexpected LS call") }))
	defer srv.Close()
	for _, lsOnly := range []bool{true, false} {
		cfg := Config{ConfigDir: t.TempDir(), DataDir: t.TempDir(), AgentAPIBinary: os.Args[0]}
		if lsOnly {
			cfg.LSAddress = srv.URL
			cfg.CSRFToken = "test"
			cfg.AgentAPIBinary = filepath.Join(t.TempDir(), "missing")
		}
		rt := &Runtime{driver: New(cfg), client: NewSidecarClientWithConfig(cfg)}
		caps := rt.driver.Capabilities()
		if caps.CreateSession || caps.SendMessage == lsOnly || rt.client.CanSend() == lsOnly {
			t.Fatal(caps)
		}
		for _, id := range []string{"", "agy-project:live"} {
			_, err := rt.CreateSession(t.Context(), driver.CreateSessionReq{WorkspaceID: id, InitialPrompt: "actual"})
			if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeUnsupported {
				t.Fatal(err)
			}
		}
	}
}

func TestConversationPageCycles(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p struct{ PageToken string }
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Error(err)
		}
		id := "one"
		if p.PageToken == "next" {
			id = "two"
		}
		fmt.Fprintf(w, `{"conversations":[{"id":%q}],"nextPageToken":"next"}`, id)
	}))
	defer srv.Close()
	c := NewSidecarClientWithConfig(Config{LSAddress: srv.URL, CSRFToken: "test"})
	all, complete, fromLS, err := c.ListConversationsWithStatus(t.Context())
	if err != nil || !fromLS || complete || len(all) != 2 || all[1].ID != "two" {
		t.Fatal(all, complete, fromLS, err)
	}
	children, complete, err := c.ListChildConversations(t.Context(), "parent")
	if err != nil || complete || len(children) != 2 || children[1].ID != "two" {
		t.Fatal(children, err)
	}
}

func TestAgyDiscoveryOverrides(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ANTIGRAVITY_AGY_EXE", os.Args[0])
	t.Setenv("ANTIGRAVITY_AGENTAPI_EXE", "")
	if got := resolveAgyBinary(""); got != filepath.Clean(os.Args[0]) {
		t.Fatal(got)
	}
	if err := os.Mkdir(filepath.Join(dir, "bin"), 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "bin", "agentapi")
	if err := os.WriteFile(path, nil, 0700); err != nil {
		t.Fatal(err)
	}
	if got, _ := resolveAgentAPIBinary("", dir); got != path {
		t.Fatal(got)
	}
}
