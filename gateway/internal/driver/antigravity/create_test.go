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
	for _, tc := range []struct{ name, id, root, project, reply, wantErr string }{
		{"standalone", "", "", "", `{"conversationId":"c"}`, ""},
		{"virtual", "agy-project:live", "", "live", `{"conversation":{"id":"c"}}`, ""},
		{"physical", "ws", `c:\WORK\repo\`, "physical", `{"conversationId":"c"}`, ""},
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
			if err != nil || out.NativeID != "c" || out.InitialPromptDispatched {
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

// The test executable doubles as agentapi so this works without a shell on Windows.
func TestMain(m *testing.M) {
	if os.Getenv("CONDUIT_TEST_AGENTAPI") == "1" && len(os.Args) > 1 && os.Args[1] == "new-conversation" {
		if len(os.Args) != 3 || os.Args[2] != "actual prompt" {
			os.Exit(2)
		}
		fmt.Fprintln(os.Stderr, "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee")
		fmt.Println(os.Getenv("CONDUIT_TEST_AGENTAPI_OUTPUT"))
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestCreateSessionAgentAPI(t *testing.T) {
	t.Setenv("CONDUIT_TEST_AGENTAPI", "1")
	const id = "11111111-2222-3333-4444-555555555555"
	t.Setenv("CONDUIT_TEST_AGENTAPI_OUTPUT", "Created: "+id)
	rt := &Runtime{driver: New(Config{ConfigDir: t.TempDir(), AgentAPIBinary: os.Args[0]}), client: &SidecarClient{agentAPIBin: os.Args[0]}}
	req := driver.CreateSessionReq{InitialPrompt: "actual prompt"}
	out, err := rt.CreateSession(t.Context(), req)
	if err != nil || out.NativeID != id || !out.InitialPromptDispatched {
		t.Fatal(out, err)
	}
	t.Setenv("CONDUIT_TEST_AGENTAPI_OUTPUT", "missing")
	if _, err := rt.CreateSession(t.Context(), req); err == nil {
		t.Fatal("invalid UUID accepted")
	}
	req.InitialPrompt = " "
	if _, err := rt.CreateSession(t.Context(), req); err == nil {
		t.Fatal("blank prompt accepted")
	}
}
