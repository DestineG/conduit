package codex

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver/drivertest"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

type testOutput struct {
	bytes.Buffer
	fail       bool
	afterWrite func()
}

func (w *testOutput) Close() error { return nil }
func (w *testOutput) Write(b []byte) (int, error) {
	if w.fail {
		return 0, errors.New("failed write")
	}
	n, err := w.Buffer.Write(b)
	if w.afterWrite != nil {
		w.afterWrite()
	}
	return n, err
}

func TestRespondInputReusedItem(t *testing.T) {
	for _, timing := range []string{"before admission", "after write"} {
		t.Run(timing, func(t *testing.T) {
			w := &testOutput{}
			rpc := &RPCClient{writeSem: make(chan struct{}, 1), stdin: w, done: make(chan struct{})}
			var prompts []model.FactInputRequested
			r := &Runtime{driver: New(Config{}), rpc: rpc, rpcGen: 1, sink: func(f model.Fact) {
				if p, ok := f.(model.FactInputRequested); ok {
					prompts = append(prompts, p)
				}
			}}
			request := func(id, turn string) {
				r.requestInput(1, []byte(id), []byte(`{"threadId":"a","turnId":"`+turn+`","itemId":"i","questions":[{"id":"q","question":"Name?"}]}`), 1)
			}
			request("1", "t")
			request("1", "t")
			request("3", "t")
			if len(prompts) != 1 || strings.Count(w.String(), "\n") != 1 || !strings.Contains(w.String(), `"code":-32602`) || !strings.Contains(w.String(), `"id":3`) {
				t.Fatal(prompts, w.String())
			}
			w.Reset()
			first := prompts[0].RequestID
			replace := func() {
				r.handleNotification("turn/completed", []byte(`{"threadId":"a","turn":{"id":"t"}}`))
				request("2", "next")
			}
			if timing == "before admission" {
				replace()
				if err := r.RespondInput(t.Context(), "a", first, "old"); err == nil || w.Len() != 0 {
					t.Fatal("stale answer admitted", err, w.String())
				}
			} else {
				w.afterWrite = replace
				if err := r.RespondInput(t.Context(), "a", first, "old"); err != nil || !strings.Contains(w.String(), `"id":1`) || !strings.Contains(w.String(), `"answers":["old"]`) {
					t.Fatal(err, w.String())
				}
				w.afterWrite = nil
				w.Reset()
			}
			if len(prompts) != 2 || prompts[1].RequestID == first || prompts[1].TurnID != "next" {
				t.Fatal(prompts)
			}
			if err := r.RespondInput(t.Context(), "a", prompts[1].RequestID, "fresh"); err != nil || !strings.Contains(w.String(), `"id":2`) || !strings.Contains(w.String(), `"answers":["fresh"]`) {
				t.Fatal(err, w.String())
			}
		})
	}
}

func TestDriverCompliance(t *testing.T) {
	requests, stdin := io.Pipe()
	stdout, replies := io.Pipe()
	defer requests.Close()
	defer replies.Close()
	go func() {
		var request rpcEnvelope
		decoder := json.NewDecoder(requests)
		for decoder.Decode(&request) == nil {
			_ = json.NewEncoder(replies).Encode(map[string]any{"id": request.ID, "result": map[string]any{"data": []any{}}})
		}
	}()
	drv := New(Config{})
	rt := &Runtime{driver: drv, rpc: NewRPCClientFromStreams(stdin, stdout, nil, nil), homeDir: t.TempDir(), stopCh: make(chan struct{})}
	drivertest.RunDriverComplianceSuite(t, drv, rt)
}

func TestRequestUserInputLifecycle(t *testing.T) {
	w := &testOutput{fail: true}
	var facts []model.Fact
	rpc := &RPCClient{writeSem: make(chan struct{}, 1), stdin: w, done: make(chan struct{})}
	r := &Runtime{rpc: rpc, rpcGen: 2, sink: func(f model.Fact) { facts = append(facts, f) }}
	ctx := context.Background()
	const text = `{"threadId":"a","itemId":"item","questions":[{"id":"q","question":"Name?"}]}`
	r.requestInput(1, []byte("2"), []byte(text), 1)
	if len(facts) != 0 {
		t.Fatal("accepted stale generation")
	}
	r.requestInput(2, []byte(`"001"`), []byte(text), 2)
	w.fail = false
	r.requestInput(2, []byte("3"), []byte(`{"threadId":"b","itemId":"item","questions":[{"id":"q","question":"Choose","options":[{"label":"A"}]}]}`), 3)
	if len(facts) != 2 || facts[0].(model.FactInputRequested).Input.ReplyMode != model.InputReplyModeText || facts[1].(model.FactItemUpsert).Item.Kind != model.ItemKindSystemNotice {
		t.Fatal(facts)
	}
	if !strings.Contains(w.String(), `"code":-32601`) {
		t.Fatal(w.String())
	}
	w.Reset()
	w.fail = true
	requestID := facts[0].(model.FactInputRequested).RequestID
	if r.RespondInput(ctx, "b", requestID, "no") == nil {
		t.Fatal("accepted choice")
	}
	if r.RespondInput(ctx, "a", requestID, "hello") == nil || len(r.pendingInputs) != 1 {
		t.Fatal("lost request on write failure")
	}
	w.fail = false
	if err := r.RespondInput(ctx, "a", requestID, "hello"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(w.String(), `"id":"001"`) || !strings.Contains(w.String(), `"answers":{"q":{"answers":["hello"]}}`) || len(facts) != 2 {
		t.Fatal(w.String(), facts)
	}
	if r.RespondInput(ctx, "a", requestID, "twice") == nil {
		t.Fatal("sent duplicate")
	}
	r.disconnect(rpc, true)
	if r.RespondInput(ctx, "a", requestID, "stale") == nil {
		t.Fatal("accepted stale reply")
	}
	if len(r.pendingInputs) != 0 || r.rpc != nil || r.rpcGen == 2 {
		t.Fatal("stale handles")
	}
}

func TestBuildCodexInputAttachments(t *testing.T) {
	items, err := buildCodexInput("read", []model.AttachmentRef{{Filename: "demo.txt", FilePath: "inbox/demo.txt"}, {Filename: "a.png", FilePath: "inbox/a.png", IsImage: true}})
	if err != nil || len(items) != 2 || items[1]["type"] != "localImage" || items[1]["path"] != "inbox/a.png" {
		t.Fatal(items)
	}
	text := items[0]["text"].(string)
	for _, want := range []string{"read", "<attachments>", `"filename":"demo.txt"`, `"path":"inbox/demo.txt"`} {
		if !strings.Contains(text, want) {
			t.Fatal(text)
		}
	}
}

func TestInputReservation(t *testing.T) {
	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()
	rpc := &RPCClient{writeSem: make(chan struct{}, 1), stdin: writer, done: make(chan struct{})}
	r := &Runtime{rpc: rpc, rpcGen: 1}
	r.requestInput(1, []byte("77"), []byte(`{"threadId":"thread","itemId":"item","questions":[{"id":"q","question":"Name?"}]}`), 1)
	requestID := r.pendingInputs[inputKey{"thread", "item"}].input.RequestID
	result := make(chan error, 1)
	go func() { result <- r.RespondInput(context.Background(), "thread", requestID, "answer") }()
	first := make([]byte, 1)
	if _, err := io.ReadFull(reader, first); err != nil {
		t.Fatal(err)
	}
	// The first transport write is still blocked. A second answer must
	// acquire the runtime mutex and fail before writing to the same pipe.
	if err := r.RespondInput(context.Background(), "thread", requestID, "duplicate"); err == nil {
		t.Fatal("duplicate reply accepted")
	}
	if _, err := reader.Read(make([]byte, 1024)); err != nil {
		t.Fatal(err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}

func TestUnsupportedAndMalformedInputReplies(t *testing.T) {
	for _, tc := range []struct {
		params string
		code   int
	}{
		{`{"threadId":"t","itemId":"i","questions":[{"id":"q","question":"Which?","isMultiSelect":true}]}`, -32601},
		{`{"threadId":"t","itemId":"i","questions":[{"id":"q","question":"Which?","options":[{"label":"a"}]}]}`, -32601},
		{`{"threadId":"t","itemId":"i","questions":[{},{}]}`, -32601},
		{`{"threadId":"t","questions":"invalid"}`, -32602},
		{`{`, -32602},
	} {
		w := &testOutput{}
		rt := &Runtime{rpc: &RPCClient{writeSem: make(chan struct{}, 1), stdin: w, done: make(chan struct{})}, rpcGen: 1}
		rt.handleServerRequest(1, []byte(`"request-7"`), "item/tool/requestUserInput", []byte(tc.params))
		var reply rpcEnvelope
		if err := json.Unmarshal(w.Bytes(), &reply); err != nil || reply.Error == nil || reply.Error.Code != tc.code || string(reply.ID) != `"request-7"` || len(rt.pendingInputs) != 0 {
			t.Fatal(tc, w.String(), err)
		}
	}
}
func TestDisconnectDuringRPC(t *testing.T) {
	for i := 0; i < 8; i++ {
		requests, stdin := io.Pipe()
		stdout, replies := io.Pipe()
		rpc := NewRPCClientFromStreams(stdin, stdout, nil, nil)
		rt := &Runtime{rpc: rpc, rpcGen: 3}
		result := make(chan error, 1)
		go func() { result <- rt.CancelTurn(context.Background(), "thread", "turn") }()
		var req rpcEnvelope
		if err := json.NewDecoder(requests).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if err := rt.ReleaseIdle(); err != nil {
			t.Fatal(err)
		}
		var de *model.DomainError
		if err := <-result; !errors.As(err, &de) || de.Code != model.ErrorCodeAgentUnavailable {
			t.Fatalf("disconnect: %v", err)
		}
		if _, err := rt.snapshotRPC(); !errors.As(err, &de) || de.Code != model.ErrorCodeAgentUnavailable {
			t.Fatal(err)
		}
		_ = replies.Close()
		_ = requests.Close()
	}
}
func TestInvalidAttachmentRejectsWholePrompt(t *testing.T) {
	items, err := buildCodexInput("hello", []model.AttachmentRef{{FilePath: "inbox/f"}, {Filename: "missing.txt"}})
	if err == nil || len(items) > 0 {
		t.Fatal("partial prompt", items, err)
	}
}

func TestCallDeadlineBehindStalledWrite(t *testing.T) {
	reader, writer := io.Pipe()
	defer reader.Close()
	stdout, replies := io.Pipe()
	defer replies.Close()
	rpc := NewRPCClientFromStreams(writer, stdout, nil, nil)
	defer rpc.Close()
	sent := make(chan error, 1)
	go func() { sent <- rpc.Notify("initialized", nil) }()
	if _, err := reader.Read(make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- rpc.Call(ctx, "turn/start", nil, nil) }()
	select {
	case err := <-result:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("blocked waiting for write ownership")
	}
	if _, err := reader.Read(make([]byte, 1024)); err != nil {
		t.Fatal(err)
	}
	if err := <-sent; err != nil {
		t.Fatal(err)
	}
	rpc.Close()
	if extra, err := io.ReadAll(reader); err != nil || len(extra) != 0 {
		t.Fatal(string(extra), err)
	}
}

func TestApprovalRetryAndGenerationRetirement(t *testing.T) {
	w := &testOutput{fail: true}
	rpc := &RPCClient{writeSem: make(chan struct{}, 1), stdin: w, done: make(chan struct{})}
	var facts []model.Fact
	r := &Runtime{driver: New(Config{}), rpc: rpc, rpcGen: 2, sink: func(f model.Fact) { facts = append(facts, f) }}
	request := func() string {
		r.handleServerRequest(2, []byte("17"), "item/commandExecution/requestApproval", []byte(`{"threadId":"thread","itemId":"i"}`))
		return facts[len(facts)-1].(model.FactApprovalRequested).Approval.ApprovalID
	}
	id := request()
	decide := func() error {
		return r.DecideApproval(t.Context(), id, model.ApprovalDecision{Action: model.ApprovalActionApproveOnce})
	}
	if decide() == nil || len(r.pendingApprovals) != 1 {
		t.Fatal("failed reply lost approval")
	}
	w.fail = false
	if err := decide(); err != nil || len(r.pendingApprovals) != 0 || !strings.Contains(w.String(), `"decision":"accept"`) {
		t.Fatal(err, w)
	}
	id = request()
	r.disconnect(rpc, true)
	r.disconnect(rpc, true)
	if len(facts) != 4 || len(r.pendingApprovals) != 0 || decide() == nil {
		t.Fatal(facts)
	}
	expired := facts[3].(model.FactApprovalResolved)
	if expired.Approval.ApprovalID != id || expired.Approval.State != model.ApprovalStateExpired || expired.Approval.Version != 2 || expired.OwnerNativeID != "thread" {
		t.Fatal(expired)
	}
}

func TestRespondDeadlineRetiresBlockedPipe(t *testing.T) {
	reader, writer := io.Pipe()
	defer reader.Close()
	rpc := &RPCClient{writeSem: make(chan struct{}, 1), stdin: writer, done: make(chan struct{})}
	ctx, cancel := context.WithTimeout(t.Context(), 80*time.Millisecond)
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- rpc.Respond(ctx, []byte("1"), "decision", nil, nil) }()
	select {
	case err := <-result:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("write stalled past deadline")
	}
	select {
	case <-rpc.Done():
	default:
		t.Fatal("pipe still active")
	}
	if data, err := io.ReadAll(reader); err != nil || len(data) != 0 {
		t.Fatal(string(data), err)
	}
}

func TestRespondDeadlineWaitingForWriter(t *testing.T) {
	w := &testOutput{}
	rpc := &RPCClient{writeSem: make(chan struct{}, 1), stdin: w, done: make(chan struct{})}
	rpc.writeSem <- struct{}{}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
	defer cancel()
	if err := rpc.Respond(ctx, []byte("1"), "late", nil, nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	<-rpc.writeSem
	if err := rpc.Respond(t.Context(), []byte("2"), "fresh", nil, nil); err != nil || strings.Contains(w.String(), "late") {
		t.Fatal(err, w)
	}
}

func TestServerReplyDeadlines(t *testing.T) {
	for _, mode := range []string{"input", "approval", "expired", "expires while waiting"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w := &testOutput{}
				rpc := &RPCClient{writeSem: make(chan struct{}, 1), stdin: w, done: make(chan struct{})}
				var facts []model.Fact
				r := &Runtime{driver: New(Config{}), rpc: rpc, rpcGen: 1, sink: func(f model.Fact) { facts = append(facts, f) }}
				// Hold the writer so even a live connection cannot send a late reply.
				if mode == "expires while waiting" {
					r.driver = New(Config{ApprovalTimeout: time.Second})
				}
				if mode != "expired" {
					rpc.writeSem <- struct{}{}
				}
				start := time.Now()
				var err error
				ctx := context.Background()
				if mode == "input" {
					r.requestInput(1, []byte("1"), []byte(`{"threadId":"a","itemId":"i","questions":[{"id":"q","question":"Name?"}]}`), start.UnixMilli())
					err = r.RespondInput(ctx, "a", facts[0].(model.FactInputRequested).RequestID, "answer")
					if r.pendingInputs[inputKey{"a", "i"}].inFlight {
						t.Fatal("input stuck")
					}
				} else {
					r.handleServerRequest(1, []byte("1"), "item/commandExecution/requestApproval", []byte(`{"threadId":"a","turnId":"t"}`))
					r.mu.Lock()
					id := facts[0].(model.FactApprovalRequested).Approval.ApprovalID
					if mode == "expired" {
						r.pendingApprovals[id].fact.Approval.ExpiresAtMs = start.UnixMilli() - 1
					}
					r.mu.Unlock()
					err = r.DecideApproval(ctx, id, model.ApprovalDecision{Action: model.ApprovalActionApproveOnce})
					synctest.Wait()
					if len(r.pendingApprovals) != 0 || len(facts) != 2 || facts[1].(model.FactApprovalResolved).Approval.State != model.ApprovalStateExpired {
						t.Fatal(err, facts)
					}
					if mode != "approval" {
						de, ok := err.(*model.DomainError)
						if !ok || de.Code != model.ErrorCodeConflict || time.Since(start) > time.Second {
							t.Fatal(err, facts)
						}
					}
				}
				if mode == "approval" || mode == "input" {
					if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) != 15*time.Second {
						t.Fatal(err, time.Since(start))
					}
				}
				if mode != "expired" {
					<-rpc.writeSem
				}
				synctest.Wait()
				if mode == "input" && w.Len() != 0 || mode != "input" && (!strings.Contains(w.String(), "Approval expired") || strings.Contains(w.String(), "accept")) {
					t.Fatal("unexpected reply", w)
				}
			})
		})
	}
}

func TestTurnCompletionExpiresItsApprovals(t *testing.T) {
	var facts []model.Fact
	r := &Runtime{driver: New(Config{}), rpc: &RPCClient{}, sink: func(f model.Fact) { facts = append(facts, f) }}
	r.rpc.onServerRequest = func(id json.RawMessage, method string, params json.RawMessage) {
		r.handleServerRequest(0, id, method, params)
	}
	r.rpc.onNotification = r.handleNotification
	for _, params := range []string{`{"threadId":"a","turnId":"t"}`, `{"threadId":"b","turnId":"t"}`, `{"threadId":"a","turnId":"other"}`} {
		r.rpc.dispatch(rpcEnvelope{ID: []byte("1"), Method: "item/commandExecution/requestApproval", Params: []byte(params)})
	}
	r.rpc.dispatch(rpcEnvelope{Method: "turn/completed", Params: []byte(`{"threadId":"a","turn":{"id":"t","status":"interrupted"}}`)})
	if len(r.pendingApprovals) != 2 || len(facts) != 5 || facts[3].(model.FactApprovalResolved).Approval.ApprovalID != facts[0].(model.FactApprovalRequested).Approval.ApprovalID {
		t.Fatal(facts)
	}
}

func TestTurnRetiresWaitingReplies(t *testing.T) {
	for _, retire := range []string{"complete", "disconnect"} {
		t.Run(retire, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w := &testOutput{}
				rpc := &RPCClient{writeSem: make(chan struct{}, 1), stdin: w, done: make(chan struct{})}
				var facts []model.Fact
				r := &Runtime{driver: New(Config{}), rpc: rpc, rpcGen: 1, sink: func(f model.Fact) { facts = append(facts, f) }}
				r.handleServerRequest(1, []byte("1"), "item/commandExecution/requestApproval", []byte(`{"threadId":"a","turnId":"t"}`))
				id := facts[0].(model.FactApprovalRequested).Approval.ApprovalID
				r.handleServerRequest(1, []byte("2"), "item/tool/requestUserInput", []byte(`{"threadId":"a","turnId":"t","itemId":"i","questions":[{"id":"q","question":"Name?"}]}`))
				rpc.writeSem <- struct{}{}
				replies := make(chan error, 2)
				go func() {
					replies <- r.DecideApproval(t.Context(), id, model.ApprovalDecision{Action: model.ApprovalActionApproveOnce})
				}()
				requestID := facts[1].(model.FactInputRequested).RequestID
				go func() { replies <- r.RespondInput(t.Context(), "a", requestID, "answer") }()
				synctest.Wait()
				if !r.pendingApprovals[id].inFlight || !r.pendingInputs[inputKey{"a", "i"}].inFlight {
					t.Fatal("missing waiters")
				}
				if retire == "complete" {
					r.handleNotification("turn/completed", []byte(`{"threadId":"a","turn":{"id":"t"}}`))
				} else {
					r.disconnect(rpc, true)
				}
				synctest.Wait()
				count := len(replies)
				<-rpc.writeSem
				synctest.Wait()
				if count != 2 || <-replies == nil || <-replies == nil || len(r.pendingApprovals)+len(r.pendingInputs)+w.Len() != 0 {
					t.Fatal(count, w.String())
				}
				expired := 0
				for _, fact := range facts {
					if f, ok := fact.(model.FactApprovalResolved); ok && f.Approval.State == model.ApprovalStateExpired {
						expired++
					}
				}
				if expired != 1 {
					t.Fatal(facts)
				}
			})
		})
	}
}

func TestApprovalExpiryRace(t *testing.T) {
	for _, mode := range []string{"unanswered", "success across deadline", "wedged", "completed during terminal wait"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w := &testOutput{}
				rpc := &RPCClient{writeSem: make(chan struct{}, 1), stdin: w, done: make(chan struct{})}
				var id string
				resolved := make(chan model.Approval, 4)
				r := &Runtime{driver: New(Config{ApprovalTimeout: 80 * time.Millisecond}), rpc: rpc, rpcGen: 1, sink: func(f model.Fact) {
					if req, ok := f.(model.FactApprovalRequested); ok {
						id = req.Approval.ApprovalID
					}
					if result, ok := f.(model.FactApprovalResolved); ok {
						resolved <- result.Approval
					}
				}}
				r.handleServerRequest(1, []byte("7"), "item/commandExecution/requestApproval", []byte(`{"threadId":"a","turnId":"t"}`))

				decide := func() error {
					return r.DecideApproval(t.Context(), id, model.ApprovalDecision{Action: model.ApprovalActionApproveOnce})
				}
				if mode == "success across deadline" {
					reader, writer := io.Pipe()
					defer reader.Close()
					rpc.stdin = writer
					result := make(chan error, 1)
					go func() { result <- decide() }()
					synctest.Wait()
					time.Sleep(81 * time.Millisecond)
					synctest.Wait()
					buf := make([]byte, 1024)
					n, err := reader.Read(buf)
					if err != nil || !strings.Contains(string(buf[:n]), `"decision":"accept"`) || <-result != nil || len(resolved) != 0 || len(r.pendingApprovals) != 0 {
						t.Fatal(err, string(buf[:n]), len(resolved))
					}
					return
				}
				if mode != "unanswered" {
					rpc.writeSem <- struct{}{}
				}
				time.Sleep(81 * time.Millisecond)
				synctest.Wait()
				if decide() == nil || len(r.pendingApprovals) != 0 || len(resolved) != 1 || (<-resolved).State != model.ApprovalStateExpired {
					t.Fatal("missing expiry or accepted late decision")
				}
				switch mode {
				case "unanswered":
					var reply rpcEnvelope
					if json.Unmarshal(w.Bytes(), &reply) != nil || reply.Error == nil || string(reply.ID) != "7" {
						t.Fatal(w)
					}
				case "wedged":
					time.Sleep(2 * time.Second)
					synctest.Wait()
					if r.rpc != nil {
						t.Fatal("wedged peer still connected")
					}
				case "completed during terminal wait":
					r.handleNotification("turn/completed", []byte(`{"threadId":"a","turn":{"id":"t"}}`))
					<-rpc.writeSem
					synctest.Wait()
					if w.Len() != 0 || r.rpc == nil {
						t.Fatal("stale terminal reply", w)
					}
				}
				r.disconnect(rpc, true)
				if len(resolved) != 0 {
					t.Fatal("duplicate expiry")
				}
			})
		})
	}
}
