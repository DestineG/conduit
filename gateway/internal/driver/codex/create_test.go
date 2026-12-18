package codex

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestCreateSessionAndTurnPolicy(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{file, filepath.Join(dir, "missing")} {
		if _, err := (&Runtime{stopped: true}).CreateSession(t.Context(), driver.CreateSessionReq{WorkspaceRoot: path}); err == nil || !strings.Contains(err.Error(), "指定的工作目录不存在") {
			t.Fatal(err)
		}
	}
	if _, err := (&Runtime{stopped: true}).CreateSession(t.Context(), driver.CreateSessionReq{WorkspaceID: "agy-project:x"}); err == nil || !strings.Contains(err.Error(), "Antigravity") {
		t.Fatal(err)
	}
	requests, stdin := io.Pipe()
	stdout, replies := io.Pipe()
	rpc := NewRPCClientFromStreams(stdin, stdout, nil, nil)
	defer rpc.Close()
	defer requests.Close()
	defer replies.Close()
	rt := &Runtime{driver: New(Config{}), rpc: rpc, threadModels: map[string]string{}, threadToSession: map[string]string{}, activeRPCTurns: map[string]bool{}}
	calls := make(chan map[string]any, 10)
	go func() {
		dec := json.NewDecoder(requests)
		enc := json.NewEncoder(replies)
		for {
			var req rpcEnvelope
			if dec.Decode(&req) != nil {
				return
			}
			var params map[string]any
			if json.Unmarshal(req.Params, &params) != nil {
				replies.Close()
				return
			}
			result := map[string]any{}
			if req.Method != "thread/resume" {
				params["method"] = req.Method
				calls <- params
			}
			if req.Method == "thread/start" {
				thread := map[string]any{"id": "thread", "model": "resolved"}
				if params["cwd"] != nil {
					thread["cwd"] = dir
				}
				result["thread"] = thread
				result["cwd"] = "default"
			}
			if enc.Encode(map[string]any{"id": req.ID, "result": result}) != nil {
				return
			}
		}
	}()
	cfg := model.SessionConfig{Model: &model.ModelSelection{ModelID: "requested", ReasoningEffort: "high"}, Settings: []model.SettingValue{{Key: "approval_policy", Value: "on-request"}, {Key: "sandbox_mode", Value: "workspace-write"}}}
	out, err := rt.CreateSession(t.Context(), driver.CreateSessionReq{WorkspaceRoot: dir, InitialConfig: cfg})
	if err != nil || out.WorkspaceRoot != dir || out.Model == nil || out.Model.ReasoningEffort != "high" || out.Model.ModelID != "resolved" {
		t.Fatal(out, err)
	}
	if p := <-calls; p["method"] != "thread/start" || p["cwd"] != dir || p["model"] != "requested" || p["approvalPolicy"] != "on-request" || p["sandbox"] != "workspace-write" {
		t.Fatal(p)
	}
	cfg.Model = out.Model
	for mode, want := range map[string]string{"workspace-write": "workspaceWrite", "read-only": "readOnly", "danger-full-access": "dangerFullAccess"} {
		cfg.Settings[1].Value = mode
		if _, err := rt.SendTurn(t.Context(), driver.SendTurnReq{NativeID: "thread", Text: "test", Config: cfg}); err != nil {
			t.Fatal(err)
		}
		p := <-calls
		policy, _ := p["sandboxPolicy"].(map[string]any)
		if p["method"] != "turn/start" || policy["type"] != want || p["effort"] != "high" || p["model"] != "resolved" {
			t.Fatal(p)
		}
	}
	out, err = rt.CreateSession(t.Context(), driver.CreateSessionReq{})
	if err != nil || out.WorkspaceRoot != "default" {
		t.Fatal(out, err)
	}
	if p := <-calls; p["cwd"] != nil {
		t.Fatal(p)
	}
}
