package codex_test

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/adapter/codex"
	"github.com/conduit-dev/conduit/gateway/internal/core"
	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

type mockRPCServer struct {
	mu               sync.Mutex
	in               *bufio.Scanner
	out              io.Writer
	outMu            sync.Mutex
	calls            []string
	lastTurnStart    map[string]any
	lastInterrupt    map[string]any
	approvalResp     map[string]any
	approvalRespCh   chan map[string]any
	rateLimitsResult map[string]any
}

func newMockRPCServer(t *testing.T) (*codex.RPCClient, *mockRPCServer, func()) {
	t.Helper()
	clientToSrvR, clientToSrvW := io.Pipe()
	srvToClientR, srvToClientW := io.Pipe()

	srv := &mockRPCServer{
		in:             bufio.NewScanner(clientToSrvR),
		out:            srvToClientW,
		approvalRespCh: make(chan map[string]any, 4),
		rateLimitsResult: map[string]any{
			"rateLimits": map[string]any{
				"primary": map[string]any{
					"usedPercent":        42.0,
					"windowDurationMins": 300,
					"resetsAt":           time.Now().Add(2 * time.Hour).Unix(),
				},
				"secondary": map[string]any{
					"usedPercent":        18.0,
					"windowDurationMins": 10080,
					"resetsAt":           time.Now().Add(4 * 24 * time.Hour).Unix(),
				},
			},
		},
	}
	srv.in.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	go srv.loop()

	client := codex.NewRPCClientFromStreams(clientToSrvW, srvToClientR, nil, nil)
	cleanup := func() {
		_ = client.Close()
		_ = clientToSrvW.Close()
		_ = srvToClientW.Close()
	}
	return client, srv, cleanup
}

func (s *mockRPCServer) sendJSON(v any) {
	raw, _ := json.Marshal(v)
	s.outMu.Lock()
	defer s.outMu.Unlock()
	_, _ = s.out.Write(append(raw, '\n'))
}

func (s *mockRPCServer) loop() {
	for s.in.Scan() {
		line := strings.TrimSpace(s.in.Text())
		if line == "" {
			continue
		}
		var env struct {
			ID     json.RawMessage `json:"id,omitempty"`
			Method string          `json:"method,omitempty"`
			Params json.RawMessage `json:"params,omitempty"`
			Result json.RawMessage `json:"result,omitempty"`
		}
		if err := json.Unmarshal([]byte(line), &env); err != nil {
			continue
		}
		if env.Method == "" {
			// Response to a server-initiated request (e.g. approval).
			var res map[string]any
			_ = json.Unmarshal(env.Result, &res)
			s.mu.Lock()
			s.approvalResp = res
			s.mu.Unlock()
			select {
			case s.approvalRespCh <- res:
			default:
			}
			continue
		}

		s.mu.Lock()
		s.calls = append(s.calls, env.Method)
		s.mu.Unlock()

		var params map[string]any
		_ = json.Unmarshal(env.Params, &params)

		switch env.Method {
		case "initialize":
			s.sendJSON(map[string]any{
				"jsonrpc": "2.0",
				"id":      env.ID,
				"result": map[string]any{
					"userAgent": "codex-mock/1.0",
				},
			})
		case "thread/list":
			s.sendJSON(map[string]any{
				"jsonrpc": "2.0",
				"id":      env.ID,
				"result": map[string]any{
					"data": []map[string]any{
						{
							"id":        "thr-100",
							"name":      "Codex Test Thread",
							"cwd":       "D:/Projects/demo",
							"createdAt": time.Now().Add(-10 * time.Minute).Unix(),
							"updatedAt": time.Now().Unix(),
							"status":    map[string]any{"type": "idle"},
						},
					},
				},
			})
		case "thread/read":
			s.sendJSON(map[string]any{
				"jsonrpc": "2.0",
				"id":      env.ID,
				"result": map[string]any{
					"thread": map[string]any{
						"id":    "thr-100",
						"name":  "Codex Test Thread",
						"cwd":   "D:/Projects/demo",
						"turns": []any{},
					},
				},
			})
		case "thread/resume":
			s.sendJSON(map[string]any{
				"jsonrpc": "2.0",
				"id":      env.ID,
				"result":  map[string]any{"thread": map[string]any{"id": params["threadId"]}},
			})
		case "turn/start":
			s.mu.Lock()
			s.lastTurnStart = params
			s.mu.Unlock()
			s.sendJSON(map[string]any{
				"jsonrpc": "2.0",
				"id":      env.ID,
				"result": map[string]any{
					"turn": map[string]any{"id": "turn-42"},
				},
			})
			// Emit streaming notification sequence asynchronously.
			go func() {
				s.sendJSON(map[string]any{
					"jsonrpc": "2.0",
					"method":  "turn/started",
					"params": map[string]any{
						"threadId": "thr-100",
						"turn":     map[string]any{"id": "turn-42"},
					},
				})
				s.sendJSON(map[string]any{
					"jsonrpc": "2.0",
					"method":  "item/agentMessage/delta",
					"params": map[string]any{
						"threadId": "thr-100",
						"turnId":   "turn-42",
						"itemId":   "msg-1",
						"delta":    "Hello from Codex mock!",
					},
				})
			}()
		case "turn/interrupt":
			s.mu.Lock()
			s.lastInterrupt = params
			s.mu.Unlock()
			s.sendJSON(map[string]any{
				"jsonrpc": "2.0",
				"id":      env.ID,
				"result":  map[string]any{},
			})
			go func() {
				s.sendJSON(map[string]any{
					"jsonrpc": "2.0",
					"method":  "turn/completed",
					"params": map[string]any{
						"threadId": "thr-100",
						"turn":     map[string]any{"id": "turn-42", "status": "interrupted"},
					},
				})
			}()
		case "thread/fork":
			s.sendJSON(map[string]any{
				"jsonrpc": "2.0",
				"id":      env.ID,
				"result": map[string]any{
					"thread": map[string]any{
						"id":        "thr-100-fork",
						"name":      "Forked Codex Branch",
						"cwd":       "D:/Projects/demo",
						"createdAt": time.Now().Unix(),
						"updatedAt": time.Now().Unix(),
					},
				},
			})
		case "model/list":
			s.sendJSON(map[string]any{
				"jsonrpc": "2.0",
				"id":      env.ID,
				"result": map[string]any{
					"data": []map[string]any{
						{
							"id":                        "gpt-5.4",
							"displayName":               "GPT-5.4",
							"isDefault":                 true,
							"defaultReasoningEffort":    "high",
							"supportedReasoningEfforts": []map[string]any{{"reasoningEffort": "medium"}, {"reasoningEffort": "high"}},
						},
					},
				},
			})
		case "skills/list":
			s.sendJSON(map[string]any{
				"jsonrpc": "2.0",
				"id":      env.ID,
				"result": map[string]any{
					"data": []map[string]any{
						{
							"cwd": "D:/Projects/demo",
							"skills": []map[string]any{
								{"name": "review-pr", "description": "Review pull request", "enabled": true},
							},
						},
					},
				},
			})
		case "account/rateLimits/read":
			s.mu.Lock()
			res := s.rateLimitsResult
			s.mu.Unlock()
			s.sendJSON(map[string]any{
				"jsonrpc": "2.0",
				"id":      env.ID,
				"result":  res,
			})
		default:
			if len(env.ID) > 0 {
				s.sendJSON(map[string]any{
					"jsonrpc": "2.0",
					"id":      env.ID,
					"result":  map[string]any{},
				})
			}
		}
	}
}

func TestDiscoverCodexBinaryAndConfigToml(t *testing.T) {
	tmp := t.TempDir()
	fakeBin := filepath.Join(tmp, "codex.exe")
	if err := os.WriteFile(fakeBin, []byte("stub"), 0o755); err != nil {
		t.Fatal(err)
	}
	tomlContent := `
model = "gpt-5.4"
model_reasoning_effort = "xhigh"
approval_policy = "on-request"
sandbox_mode = "workspace-write"

[env]
CODEX_CLI_PATH = "` + strings.ReplaceAll(fakeBin, `\`, `\\`) + `"
`
	if err := os.WriteFile(filepath.Join(tmp, "config.toml"), []byte(tomlContent), 0o600); err != nil {
		t.Fatal(err)
	}

	parsed := codex.ParseCodexConfigToml(tmp)
	if parsed.Model != "gpt-5.4" || parsed.Effort != "xhigh" {
		t.Fatalf("unexpected model/effort: %+v", parsed)
	}
	if parsed.ApprovalPolicy != "on-request" || parsed.SandboxMode != "workspace-write" {
		t.Fatalf("unexpected approval/sandbox: %+v", parsed)
	}
	if parsed.CodexCLIPath != fakeBin {
		t.Fatalf("expected CODEX_CLI_PATH %q, got %q", fakeBin, parsed.CodexCLIPath)
	}

	// Explicit CONDUIT_CODEX_BIN takes precedence.
	overrideBin := filepath.Join(tmp, "override-codex.exe")
	if err := os.WriteFile(overrideBin, []byte("stub"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CONDUIT_CODEX_BIN", overrideBin)
	got := codex.DiscoverCodexBinary("", tmp)
	if got != overrideBin {
		t.Fatalf("expected CONDUIT_CODEX_BIN %q, got %q", overrideBin, got)
	}
}

func TestCodexAppServerLifecycleTurnInterruptAndApprovals(t *testing.T) {
	tmp := t.TempDir()
	st, err := store.Open(filepath.Join(tmp, "gw.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	hostID, err := st.GetOrCreateHostIdentity("test-host")
	if err != nil {
		t.Fatal(err)
	}
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)

	rpcClient, srv, cleanup := newMockRPCServer(t)
	defer cleanup()

	adp := codex.New(codex.Config{
		CodexHome:       tmp,
		RPCClient:       rpcClient,
		ApprovalTimeout: 5 * time.Second,
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := gw.RegisterAdapter(ctx, adp); err != nil {
		t.Fatalf("RegisterAdapter: %v", err)
	}

	// 1. Verify initialize + initialized handshake and thread/list discovered codex:thr-100.
	srv.mu.Lock()
	var sawInitialized bool
	for _, c := range srv.calls {
		if c == "initialized" {
			sawInitialized = true
			break
		}
	}
	srv.mu.Unlock()
	if !sawInitialized {
		t.Fatalf("expected JSON-RPC initialized notification after initialize")
	}
	sess, err := st.GetSession("codex:thr-100")
	if err != nil || sess == nil {
		t.Fatalf("expected codex:thr-100 session, err=%v", err)
	}
	if sess.GetCapabilities().GetInterrupt() != conduitv2.InterruptCapability_INTERRUPT_CAPABILITY_GRACEFUL_RPC {
		t.Fatalf("expected GRACEFUL_RPC interrupt capability, got %v", sess.GetCapabilities().GetInterrupt())
	}

	// 2. Verify dual-axis permission.approval + permission.sandbox update (and confirmation enforcement).
	unconfirmedRes := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "cmd-cfg-1",
		Body: &conduitv2.Command_UpdateSessionConfig{
			UpdateSessionConfig: &conduitv2.UpdateSessionConfigRequest{
				SessionId: "codex:thr-100",
				Settings: []*conduitv2.SettingValue{
					{Key: "permission.sandbox", Value: "danger-full-access"},
				},
				Confirmed: false,
			},
		},
	})
	if unconfirmedRes.GetOk() || unconfirmedRes.GetError().GetCode() != conduitv2.ErrorCode_ERROR_CODE_FORBIDDEN {
		t.Fatalf("expected high-risk permission.sandbox=danger-full-access without Confirmed=true to be FORBIDDEN, got ok=%v err=%v", unconfirmedRes.GetOk(), unconfirmedRes.GetError())
	}

	confirmedRes := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "cmd-cfg-2",
		Body: &conduitv2.Command_UpdateSessionConfig{
			UpdateSessionConfig: &conduitv2.UpdateSessionConfigRequest{
				SessionId: "codex:thr-100",
				Settings: []*conduitv2.SettingValue{
					{Key: "permission.sandbox", Value: "danger-full-access"},
				},
				Confirmed: true,
			},
		},
	})
	if !confirmedRes.GetOk() {
		t.Fatalf("confirmed permission.sandbox update failed: %v", confirmedRes.GetError())
	}
	var appliedSandbox string
	for _, sv := range confirmedRes.GetUpdateSessionConfig().GetActiveSettings() {
		if sv.Key == "permission.sandbox" {
			appliedSandbox = sv.Value
		}
	}
	if appliedSandbox != "danger-full-access" {
		t.Fatalf("expected sandbox danger-full-access, got %+v", confirmedRes.GetUpdateSessionConfig().GetActiveSettings())
	}

	// 3. SendTurn -> verify thread/resume + turn/start with sandbox & model overrides.
	sendRes := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "cmd-send-1",
		Body: &conduitv2.Command_SendTurn{
			SendTurn: &conduitv2.SendTurnRequest{
				SessionId: "codex:thr-100",
				Prompt:    "hello codex",
			},
		},
	})
	if !sendRes.GetOk() {
		t.Fatalf("SendTurn failed: %v", sendRes.GetError())
	}
	time.Sleep(80 * time.Millisecond)

	srv.mu.Lock()
	turnParams := srv.lastTurnStart
	srv.mu.Unlock()
	if turnParams == nil || turnParams["threadId"] != "thr-100" {
		t.Fatalf("expected turn/start for thr-100, got %+v", turnParams)
	}
	if turnParams["sandbox"] != "danger-full-access" {
		t.Fatalf("expected turn/start sandbox=danger-full-access, got %v", turnParams["sandbox"])
	}

	// 4. CancelTurn -> verify turn/interrupt RPC sent with active turnId.
	cancelRes := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "cmd-cancel-1",
		Body: &conduitv2.Command_CancelTurn{
			CancelTurn: &conduitv2.CancelTurnRequest{
				SessionId: "codex:thr-100",
			},
		},
	})
	if !cancelRes.GetOk() {
		t.Fatalf("CancelTurn failed: %v", cancelRes.GetError())
	}
	srv.mu.Lock()
	intParams := srv.lastInterrupt
	srv.mu.Unlock()
	if intParams == nil || intParams["threadId"] != "thr-100" || intParams["turnId"] != "turn-42" {
		t.Fatalf("expected turn/interrupt for thr-100/turn-42, got %+v", intParams)
	}

	// 5. Server-initiated native approval -> resolve via store CAS + adapter callback -> verify {"decision":"accept"} sent back.
	srv.sendJSON(map[string]any{
		"jsonrpc": "2.0",
		"id":      9001,
		"method":  "item/commandExecution/requestApproval",
		"params": map[string]any{
			"threadId": "thr-100",
			"turnId":   "turn-42",
			"itemId":   "cmd-1",
			"command":  "go test ./...",
			"cwd":      "D:/Projects/demo",
			"reason":   "Run test suite",
		},
	})

	var pendingAppr *conduitv2.Approval
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		list, _ := st.ListPendingApprovals("codex:thr-100")
		if len(list) > 0 {
			pendingAppr = list[0]
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if pendingAppr == nil {
		t.Fatalf("expected pending native approval for codex:thr-100")
	}

	decResp, transitioned, err := st.ResolveApprovalCAS("cmd-approve-1", &conduitv2.ApprovalDecision{
		ApprovalId:      pendingAppr.ApprovalId,
		ExpectedVersion: pendingAppr.Version,
		Action:          conduitv2.ApprovalAction_APPROVAL_ACTION_APPROVE_ONCE,
	}, "dev-1", time.Now().UnixMilli())
	if err != nil || !transitioned {
		t.Fatalf("ResolveApprovalCAS: transitioned=%v err=%v", transitioned, err)
	}
	if err := adp.OnApprovalResolved(ctx, decResp.Approval); err != nil {
		t.Fatalf("OnApprovalResolved: %v", err)
	}

	select {
	case resp := <-srv.approvalRespCh:
		if resp["decision"] != "accept" {
			t.Fatalf("expected decision=accept, got %+v", resp)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for JSON-RPC approval response")
	}

	// 6. Execute /fork slash command -> verify created_session with child_kind="branch".
	forkCmdRes := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "cmd-fork-1",
		Body: &conduitv2.Command_ExecuteSlashCommand{
			ExecuteSlashCommand: &conduitv2.ExecuteSlashCommandRequest{
				SessionId:   "codex:thr-100",
				CommandName: "/fork",
			},
		},
	})
	if !forkCmdRes.GetOk() {
		t.Fatalf("ExecuteSlashCommand /fork failed: %v", forkCmdRes.GetError())
	}
	forkResp := forkCmdRes.GetExecuteSlashCommand()
	if forkResp.GetCreatedSession() == nil || forkResp.GetCreatedSession().GetSessionId() != "codex:thr-100-fork" {
		t.Fatalf("expected forked session codex:thr-100-fork, got %+v", forkResp.GetCreatedSession())
	}
	if forkResp.GetCreatedSession().GetKind() != conduitv2.SessionKind_SESSION_KIND_BRANCH {
		t.Fatalf("expected SESSION_KIND_BRANCH, got %v", forkResp.GetCreatedSession().GetKind())
	}
}

func TestCodexRateLimitsOfficialAndLocalFallback(t *testing.T) {
	tmp := t.TempDir()

	// Create synthetic rollout JSONL under ~/.codex/sessions/2026/12/09/rollout.jsonl.
	rolloutDir := filepath.Join(tmp, "sessions", "2026", "12", "09")
	if err := os.MkdirAll(rolloutDir, 0o755); err != nil {
		t.Fatal(err)
	}
	nowISO := time.Now().UTC().Format(time.RFC3339)
	rolloutLines := strings.Join([]string{
		`{"timestamp":"` + nowISO + `","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":12000,"cached_input_tokens":3000,"output_tokens":1500,"reasoning_output_tokens":900,"total_tokens":13500},"last_token_usage":{"input_tokens":12000,"cached_input_tokens":3000,"output_tokens":1500,"reasoning_output_tokens":900,"total_tokens":13500},"model_context_window":272000}}}`,
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(rolloutDir, "rollout-2026-12-09.jsonl"), []byte(rolloutLines), 0o600); err != nil {
		t.Fatal(err)
	}

	rpcClient, srv, cleanup := newMockRPCServer(t)
	defer cleanup()

	adp := codex.New(codex.Config{
		CodexHome: tmp,
		RPCClient: rpcClient,
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := adp.Init(ctx, nil); err != nil {
		t.Fatalf("Init: %v", err)
	}

	// Case A: official rateLimits returned -> QUOTA_SOURCE_OFFICIAL_QUOTA.
	cat, err := adp.GetControlCatalog(ctx, &conduitv2.GetControlCatalogRequest{
		AgentId:   codex.AgentID,
		SessionId: "codex:thr-100",
	})
	if err != nil {
		t.Fatalf("GetControlCatalog official: %v", err)
	}
	if len(cat.GetQuotaWindows()) < 2 || cat.GetQuotaWindows()[0].GetSource() != conduitv2.QuotaSource_QUOTA_SOURCE_OFFICIAL_QUOTA || !cat.GetQuotaWindows()[0].GetHasOfficialQuota() {
		t.Fatalf("expected OFFICIAL_QUOTA windows with HasOfficialQuota=true, got %+v", cat.GetQuotaWindows())
	}

	// Case B: empty official rateLimits -> ControlCatalog.QuotaWindows MUST be empty (never fake official quota),
	// while local rollout telemetry is served via CollectUsageRecords for the dedicated GetUsageStats page.
	srv.mu.Lock()
	srv.rateLimitsResult = map[string]any{"rateLimits": map[string]any{}}
	srv.mu.Unlock()

	cat2, err := adp.GetControlCatalog(ctx, &conduitv2.GetControlCatalogRequest{
		AgentId:   codex.AgentID,
		SessionId: "codex:thr-100",
	})
	if err != nil {
		t.Fatalf("GetControlCatalog empty official: %v", err)
	}
	if len(cat2.GetQuotaWindows()) != 2 {
		t.Fatalf("expected 2 LOCAL_TELEMETRY QuotaWindows when official rateLimits empty, got %+v", cat2.GetQuotaWindows())
	}
	for _, qw := range cat2.GetQuotaWindows() {
		if qw.GetSource() != conduitv2.QuotaSource_QUOTA_SOURCE_LOCAL_TELEMETRY || qw.GetHasOfficialQuota() {
			t.Fatalf("expected LOCAL_TELEMETRY with HasOfficialQuota=false, got %+v", qw)
		}
	}
	recs, err := adp.CollectUsageRecords(ctx, 0)
	if err != nil || len(recs) != 1 {
		t.Fatalf("expected 1 local usage record via CollectUsageRecords, got %d err=%v", len(recs), err)
	}
	if recs[0].InputTokens != 9000 || recs[0].CacheReadTokens != 3000 || recs[0].OutputTokens != 1500 {
		t.Fatalf("expected local telemetry uncached=9000 cached=3000 output=1500, got %+v", recs[0])
	}
}

func TestCodexOpenAICachedTokenDeduplication(t *testing.T) {
	tmp := t.TempDir()
	rolloutDir := filepath.Join(tmp, "sessions", "2026", "12", "09")
	if err := os.MkdirAll(rolloutDir, 0o755); err != nil {
		t.Fatal(err)
	}
	nowISO := time.Now().UTC().Format(time.RFC3339)
	rolloutPath := filepath.Join(rolloutDir, "rollout-cached.jsonl")
	line := `{"timestamp":"` + nowISO + `","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":683209,"cached_input_tokens":614822,"output_tokens":176,"reasoning_output_tokens":42,"total_tokens":683385},"last_token_usage":{"input_tokens":683209,"cached_input_tokens":614822,"output_tokens":176,"reasoning_output_tokens":42,"total_tokens":683385},"model_context_window":828400}}}` + "\n"
	if err := os.WriteFile(rolloutPath, []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}

	cache := codex.NewRolloutUsageCache()
	snap := cache.ComputeContextUsage(rolloutPath)
	if snap == nil {
		t.Fatalf("expected ContextUsageSnapshot")
	}
	if snap.UsedTokens != 683209 {
		t.Fatalf("expected UsedTokens=683209 (not double-counted), got %d", snap.UsedTokens)
	}
	if snap.InputTokens != 68387 || snap.CacheReadTokens != 614822 {
		t.Fatalf("expected uncached InputTokens=68387 CacheReadTokens=614822, got in=%d cache=%d", snap.InputTokens, snap.CacheReadTokens)
	}
	if snap.UsedPercent < 82.4 || snap.UsedPercent > 82.6 {
		t.Fatalf("expected UsedPercent ~82.5%%, got %.2f%%", snap.UsedPercent)
	}

	windows := cache.ComputeQuotaWindows(tmp, nil, time.Now())
	if len(windows) == 0 {
		t.Fatalf("expected local quota windows")
	}
	w5h := windows[0]
	if w5h.InputTokens != 68387 || w5h.CacheReadTokens != 614822 {
		t.Fatalf("expected window uncached=68387 cached=614822, got in=%d cache=%d", w5h.InputTokens, w5h.CacheReadTokens)
	}
	if w5h.CacheHitRate < 0.899 || w5h.CacheHitRate > 0.901 {
		t.Fatalf("expected CacheHitRate ~90.0%% (0.900), got %.4f", w5h.CacheHitRate)
	}
}

func TestCodexProjectClassificationAndLocalImageAttachments(t *testing.T) {
	// 1. Project classification: real project vs filtered generic/temp/Codex chat dirs.
	pid, pname := codex.ClassifyCodexProject(`D:\Projects\dl\sglang`)
	if pid != "cwd:d:/projects/dl/sglang" || pname != "sglang" {
		t.Fatalf("expected cwd:d:/projects/dl/sglang / sglang, got %q / %q", pid, pname)
	}
	for _, skip := range []string{
		"",
		`C:\`,
		`C:\Users\six\Documents\Codex\2026-12-10\new-chat`,
		`D:\Temp`,
	} {
		if gotID, gotName := codex.ClassifyCodexProject(skip); gotID != "" || gotName != "" {
			t.Fatalf("expected %q to be classified as regular chat (empty project), got %q / %q", skip, gotID, gotName)
		}
	}

	// 2. Upload image + text file via UploadBlobChunk -> SendTurn sends native localImage + file ref block.
	tmp := t.TempDir()
	st, err := store.Open(filepath.Join(tmp, "gw.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("test-host")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	gw.SetInboxDir(filepath.Join(tmp, "inbox"))

	rpcClient, srv, cleanup := newMockRPCServer(t)
	defer cleanup()
	adp := codex.New(codex.Config{CodexHome: tmp, RPCClient: rpcClient, ApprovalTimeout: 5 * time.Second})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := gw.RegisterAdapter(ctx, adp); err != nil {
		t.Fatal(err)
	}

	// Upload PNG image
	imgRes := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "up-img",
		Body: &conduitv2.Command_UploadBlobChunk{
			UploadBlobChunk: &conduitv2.UploadBlobChunkRequest{
				UploadId:       "u-img-1",
				SessionId:      "codex:thr-100",
				Filename:       "screen.png",
				MimeType:       "image/png",
				TotalSizeBytes: 8,
				Offset:         0,
				Data:           []byte{0x89, 'P', 'N', 'G', 1, 2, 3, 4},
				IsLast:         true,
			},
		},
	})
	if !imgRes.GetOk() || !imgRes.GetUploadBlobChunk().GetCompleted() {
		t.Fatalf("upload png failed: %+v", imgRes)
	}
	imgBlobID := imgRes.GetUploadBlobChunk().GetBlobId()

	// Upload text file
	txtRes := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "up-txt",
		Body: &conduitv2.Command_UploadBlobChunk{
			UploadBlobChunk: &conduitv2.UploadBlobChunkRequest{
				UploadId:       "u-txt-1",
				SessionId:      "codex:thr-100",
				Filename:       "notes.txt",
				MimeType:       "text/plain",
				TotalSizeBytes: 5,
				Offset:         0,
				Data:           []byte("hello"),
				IsLast:         true,
			},
		},
	})
	if !txtRes.GetOk() || !txtRes.GetUploadBlobChunk().GetCompleted() {
		t.Fatalf("upload txt failed: %+v", txtRes)
	}
	txtBlobID := txtRes.GetUploadBlobChunk().GetBlobId()

	// Send attachment-only turn (empty prompt -> default Chinese prompt + localImage + file ref)
	sendRes := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "send-att",
		Body: &conduitv2.Command_SendTurn{
			SendTurn: &conduitv2.SendTurnRequest{
				SessionId:         "codex:thr-100",
				Prompt:            "",
				AttachmentBlobIds: []string{imgBlobID, txtBlobID},
			},
		},
	})
	if !sendRes.GetOk() {
		t.Fatalf("SendTurn with attachments failed: %+v", sendRes.GetError())
	}

	srv.mu.Lock()
	turnParams := srv.lastTurnStart
	srv.mu.Unlock()
	inputs, _ := turnParams["input"].([]any)
	if len(inputs) != 2 {
		t.Fatalf("expected 2 turn/start inputs (text + localImage), got %+v", turnParams["input"])
	}
	textIn, _ := inputs[0].(map[string]any)
	imgIn, _ := inputs[1].(map[string]any)
	if !strings.Contains(textIn["text"].(string), "notes.txt") {
		t.Fatalf("expected non-image attachment reference in text input, got %q", textIn["text"])
	}
	if imgIn["type"] != "localImage" || !strings.HasSuffix(imgIn["path"].(string), "screen.png") {
		t.Fatalf("expected native localImage input for screen.png, got %+v", imgIn)
	}
}

func TestCodexSupervisorCrashRecovery(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	hid, _ := st.GetOrCreateHostIdentity("test-host")
	gw := core.NewGateway(st, hid, 20*time.Millisecond)
	defer gw.Close()

	var starts atomic.Int32
	var firstClient *codex.RPCClient
	var firstMu sync.Mutex
	var cleanups []func()

	adp := codex.New(codex.Config{
		CodexHome:            t.TempDir(),
		SupervisorBackoffMin: 20 * time.Millisecond,
		StartRPCFn: func(onNotif codex.NotificationHandler, onReq codex.ServerRequestHandler) (*codex.RPCClient, error) {
			cli, _, cleanup := newMockRPCServer(t)
			firstMu.Lock()
			cleanups = append(cleanups, cleanup)
			if starts.Add(1) == 1 {
				firstClient = cli
			}
			firstMu.Unlock()
			return cli, nil
		},
	})
	defer func() {
		_ = adp.Close()
		firstMu.Lock()
		for _, fn := range cleanups {
			fn()
		}
		firstMu.Unlock()
	}()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := gw.RegisterAdapter(ctx, adp); err != nil {
		t.Fatalf("RegisterAdapter: %v", err)
	}
	if starts.Load() != 1 {
		t.Fatalf("expected 1 initial start, got %d", starts.Load())
	}

	// Simulate unexpected crash of app-server process.
	firstMu.Lock()
	fc := firstClient
	firstMu.Unlock()
	_ = fc.Close()

	// Wait for supervisor to restart with backoff.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if starts.Load() >= 2 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if starts.Load() < 2 {
		t.Fatalf("expected supervisor to restart crashed codex app-server, starts=%d", starts.Load())
	}
}

func TestCodexRateLimitsSnakeCaseAndRolloutFallback(t *testing.T) {
	// 1. Verify OfficialRateWindow UnmarshalJSON handles both snake_case and camelCase.
	var wSnake codex.OfficialRateWindow
	if err := json.Unmarshal([]byte(`{"used_percent":42.5,"window_minutes":300,"resets_at":1790000000}`), &wSnake); err != nil {
		t.Fatalf("unmarshal snake_case: %v", err)
	}
	if wSnake.UsedPercent != 42.5 || wSnake.WindowMinutes != 300 || wSnake.ResetsAt != 1790000000 {
		t.Fatalf("unexpected snake_case window: %+v", wSnake)
	}

	// 2. Verify LatestRateLimitsFromRollouts extracts token_count.rate_limits when RPC returns empty.
	tmp := t.TempDir()
	rolloutDir := filepath.Join(tmp, "sessions", "2026", "12", "10")
	_ = os.MkdirAll(rolloutDir, 0o755)
	nowISO := time.Now().UTC().Format(time.RFC3339)
	rolloutLine := `{"timestamp":"` + nowISO + `","type":"event_msg","payload":{"type":"token_count","rate_limits":{"primary":{"used_percent":35.0,"window_minutes":300,"resets_at":1799999999},"secondary":{"used_percent":12.0,"window_minutes":10080,"resets_at":1800000000}},"info":{"last_token_usage":{"input_tokens":5000,"cached_input_tokens":1000,"output_tokens":500},"model_context_window":272000}}}` + "\n"
	_ = os.WriteFile(filepath.Join(rolloutDir, "rollout-rl.jsonl"), []byte(rolloutLine), 0o600)

	cache := codex.NewRolloutUsageCache()
	rl := cache.LatestRateLimitsFromRollouts(tmp)
	if rl == nil || rl.Primary == nil || rl.Primary.UsedPercent != 35.0 || rl.Secondary == nil || rl.Secondary.UsedPercent != 12.0 {
		t.Fatalf("expected rollout rate_limits fallback, got %+v", rl)
	}
	windows := cache.ComputeQuotaWindows(tmp, rl, time.Now())
	if len(windows) != 2 || !windows[0].HasOfficialQuota || windows[0].RemainingPercent != 65.0 {
		t.Fatalf("unexpected official windows from rollout fallback: %+v", windows)
	}
}
