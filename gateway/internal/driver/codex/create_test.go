package codex

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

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
	if _, err := (&Runtime{stopped: true}).CreateSession(t.Context(), driver.CreateSessionReq{WorkspaceID: "virtual:x", WorkspaceKind: model.WorkspaceKindVirtual}); err == nil || !strings.Contains(err.Error(), "虚拟项目") {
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
				result["approvalPolicy"] = "on-request"
				result["sandbox"] = map[string]any{"type": "workspaceWrite"}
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
	if p := <-calls; p["cwd"] != nil || p["approvalPolicy"] != nil || p["sandbox"] != nil {
		t.Fatal(p)
	}

	if rt.policies["thread"] != [2]string{"on-request", "workspaceWrite"} {
		t.Fatal(rt.policies)
	}
	cfg.Settings[0].Value = ""
	cfg.Settings[1].Value = ""
	if _, err := rt.SendTurn(t.Context(), driver.SendTurnReq{NativeID: "thread", Text: "test", Config: cfg}); err != nil {
		t.Fatal(err)
	}
	if p := <-calls; p["sandboxPolicy"] != nil || p["approvalPolicy"] != nil {
		t.Fatal(p)
	}
}

func TestExpiredResumeDoesNotStart(t *testing.T) {
	requests, stdin := io.Pipe()
	stdout, replies := io.Pipe()
	rpc := NewRPCClientFromStreams(stdin, stdout, nil, nil)
	defer rpc.Close()
	defer requests.Close()
	defer replies.Close()
	rt := &Runtime{driver: New(Config{}), rpc: rpc, threadModels: map[string]string{}, threadToSession: map[string]string{}, activeRPCTurns: map[string]bool{}}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := rt.SendTurn(ctx, driver.SendTurnReq{NativeID: "id", Text: "test"}); done <- err }()
	var req rpcEnvelope
	if err := json.NewDecoder(requests).Decode(&req); err != nil || req.Method != "thread/resume" {
		t.Fatal(err, req.Method)
	}
	select {
	case err := <-done:
		if de, ok := err.(*model.DomainError); !ok || !errors.Is(err, context.DeadlineExceeded) || !de.PreEffect || de.AmbiguousDelivery || rpc.nextID.Load() != 1 || rt.activeRPCTurns["id"] {
			t.Fatal(err, rpc.nextID.Load())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("turn/start blocked on unexpected write")
	}
}

func TestDynamicWindowsAndPackageVersions(t *testing.T) {
	if slices.Compare(packageVersion("OpenAI.Codex_1.10.0_x"), packageVersion("OpenAI.Codex_1.9.0_x")) <= 0 {
		t.Fatal("numeric order")
	}
	for mins, id := range map[int64]string{45: "45m", 300: "5h", 1440: "1d", 10080: "7d"} {
		w := convertRateLimitPayload(&rateLimitPayload{Primary: &rateLimitWindowRaw{WindowMinutes: mins, UsedPercent: new(float64)}}, 1)
		if len(w) != 1 || w[0].WindowID != id || w[0].Label != id {
			t.Fatal(w)
		}
	}
}

func TestLargeJSONLContinuation(t *testing.T) {
	s := newJSONLines(strings.NewReader(strings.Repeat("x", 4<<20+1) + "\nlast"))
	if !s.Scan() || s.Text() != "" || !s.Scan() || s.Text() != "last" || s.Scan() || s.err != nil {
		t.Fatal("lost continuation")
	}
}

func TestTurnStartTransportLoss(t *testing.T) {
	for _, mode := range []string{"before write", "after write", "rejected"} {
		t.Run(mode, func(t *testing.T) {
			requests, stdin := io.Pipe()
			stdout, replies := io.Pipe()
			rpc := NewRPCClientFromStreams(stdin, stdout, nil, nil)
			defer rpc.Close()
			defer requests.Close()
			defer replies.Close()
			rt := &Runtime{driver: New(Config{}), rpc: rpc, threadToSession: map[string]string{}, activeRPCTurns: map[string]bool{}}
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() { _, err := rt.SendTurn(ctx, driver.SendTurnReq{NativeID: "a", Text: "preserve"}); done <- err }()
			var req rpcEnvelope
			decoder := json.NewDecoder(requests)
			if err := decoder.Decode(&req); err != nil || req.Method != "thread/resume" {
				t.Fatal(req, err)
			}
			if mode == "before write" {
				requests.Close()
			}
			if err := json.NewEncoder(replies).Encode(rpcEnvelope{ID: req.ID, Result: json.RawMessage("{}")}); err != nil {
				t.Fatal(err)
			}
			if mode != "before write" {
				if err := decoder.Decode(&req); err != nil || req.Method != "turn/start" {
					t.Fatal(req, err)
				}
				if mode == "rejected" {
					if err := json.NewEncoder(replies).Encode(rpcEnvelope{ID: req.ID, Error: &RPCError{Code: -32602, Message: "invalid"}}); err != nil {
						t.Fatal(err)
					}
				} else {
					replies.Close()
				}
			}
			err := <-done
			if mode == "rejected" {
				if _, ok := err.(*RPCError); !ok {
					t.Fatal(err)
				}
				return
			}
			de, ok := err.(*model.DomainError)
			if !ok || de.Code != model.ErrorCodeAgentUnavailable || de.AmbiguousDelivery != (mode == "after write") || de.PreEffect != (mode == "before write") || ctx.Err() != nil {
				t.Fatal(err)
			}
		})
	}
}
