package codex

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/agent"
	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/kernel"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/projection"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

// Use production SendTurn, notifications, rollout poll and kernel. Only the
// RPC peer, startup, polling schedule and background quota refresh are fake.
type s4r17Driver struct {
	*Driver
	rt *Runtime
}
type s4r17Runtime struct{ *Runtime }

func (d s4r17Driver) OpenRuntime(_ context.Context, env driver.RuntimeEnv) (driver.Runtime, error) {
	d.rt.env = env
	return s4r17Runtime{d.rt}, nil
}
func (d s4r17Driver) Info() model.AgentInfo {
	return model.AgentInfo{AgentID: AgentID, Available: true, DefaultCapabilities: d.Capabilities()}
}
func (r s4r17Runtime) Start(_ context.Context, sink driver.FactSink) error       { r.sink = sink; return nil }
func (r s4r17Runtime) RefreshQuota(context.Context) ([]model.QuotaWindow, error) { return nil, nil }

func TestS4R17NativeRollout(t *testing.T) {
	for _, route := range []string{"tail", "completion-only-control", "poll-only-control"} {
		t.Run(route, func(t *testing.T) {
			check := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			home := t.TempDir()
			check(os.Mkdir(filepath.Join(home, "sessions"), 0700))
			path := filepath.Join(home, "sessions", "rollout-n.jsonl")
			const start = `{"type":"session_meta","payload":{"id":"n","source":"cli"}}
`
			check(os.WriteFile(path, []byte(start), 0600))
			requests, stdin := io.Pipe()
			stdout, replies := io.Pipe()
			defer requests.Close()
			defer replies.Close()
			d := &Driver{home: home}
			r := &Runtime{driver: d, homeDir: home, threadToSession: map[string]string{}, threadModels: map[string]string{}, activeRPCTurns: map[string]bool{}, rolloutOffsets: map[string]int64{}}
			r.rpc = NewRPCClientFromStreams(stdin, stdout, r.handleNotification, nil)
			db, e := store.Open(":memory:")
			check(e)
			defer db.Close()
			proj, e := projection.NewEngine(db, 10*time.Millisecond)
			check(e)
			var k *kernel.Kernel
			reg := agent.New(t.TempDir(), func(f model.Fact) { k.IngestFact(f) })
			reg.RegisterDriver(s4r17Driver{d, r})
			k = kernel.New(db, nil, nil, reg, proj, nil, nil)
			defer k.Close()
			check(k.LoadSources(t.Context()))
			id := reg.Standard(AgentID)
			_, e = reg.AcquireRuntime(t.Context(), id)
			check(e)
			k.IngestFact(model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: "s", AgentID: AgentID, SourceID: id, NativeID: "n"}, Kind: model.SessionKindUser})
			r.rolloutPollOnce()
			if r.rolloutOffsets["n"] != int64(len(start)) {
				t.Fatal("missing baseline")
			}
			_, _, e = k.SetQueuePaused("s", true, "manual")
			check(e)
			out, e := k.SubmitInput(t.Context(), kernel.SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeEnqueue, Text: "send me"})
			check(e)
			_, _, _, _, e = k.FlushQueueItem(t.Context(), "s", out.QueueItemID, model.SubmitInputModeDispatchNow)
			check(e)
			dec, enc := json.NewDecoder(requests), json.NewEncoder(replies)
			var resume, send rpcEnvelope
			check(dec.Decode(&resume))
			if resume.Method != "thread/resume" {
				t.Fatal(resume.Method)
			}
			// turn/start has not even been issued. None of this can be its output.
			time.Sleep(4 * time.Millisecond)
			stamp := time.Now().UTC().Format(time.RFC3339Nano)
			extra := fmt.Sprintf(`{"type":"response_item","timestamp":%q,"payload":{"type":"message","id":"other-reply","role":"assistant","content":[{"type":"output_text","text":"unrelated answer"}]}}
{"type":"event_msg","timestamp":%q,"payload":{"type":"task_complete","turn_id":"unrelated"}}
`, stamp, stamp)
			check(os.WriteFile(path, []byte(start+extra), 0600))
			if route != "poll-only-control" {
				r.handleNotification("turn/completed", json.RawMessage(`{"threadId":"n","turn":{"id":"unrelated","status":"completed"}}`))
			}
			if route != "completion-only-control" {
				r.rolloutPollOnce()
			}
			before, e := db.LoadQueueState("s")
			check(e)
			check(enc.Encode(rpcEnvelope{ID: resume.ID, Result: json.RawMessage(`{}`)}))
			check(dec.Decode(&send))
			if send.Method != "turn/start" {
				t.Fatal(send.Method)
			}
			check(enc.Encode(rpcEnvelope{ID: send.ID, Error: &RPCError{Code: 429, Message: "quota exceeded"}}))
			// Withdrawal cannot complete until the dispatch settles.
			state, e := db.ListDataSources(AgentID)
			check(e)
			until := time.Now().Add(3 * time.Second)
			for {
				_, e = k.SetDataSources(t.Context(), AgentID, state.ConfigRev, []model.SourceSelection{{SourceID: id, UsageEnabled: true}}, nil, nil)
				if e == nil {
					break
				}
				if time.Now().After(until) {
					t.Fatal(e)
				}
				time.Sleep(time.Millisecond)
			}
			after, e := db.LoadQueueState("s")
			check(e)
			t.Logf("queued before turn/start=%d, after definite rejection=%d, blocked=%t", len(before.Items), len(after.Items), after.QuotaBlocked)
			if len(before.Items) != 1 || len(after.Items) != 1 || !after.QuotaBlocked {
				t.Error("unrelated rollout settled the queued send")
			}
		})
	}
}

func TestS4R17OverlappingSends(t *testing.T) {
	r := &Runtime{}
	a, b := r.beginSendLocked("n"), r.beginSendLocked("n")
	r.nativeTurnLocked("n", "early", false)
	r.finishSend("n", a, "early")
	if !r.activeRPCTurns["n"] {
		t.Fatal("second send lost exclusion")
	}
	r.finishSend("n", b, "later")
	r.nativeTurnLocked("n", "other", false)
	if !r.activeRPCTurns["n"] {
		t.Fatal("unrelated completion retired later turn")
	}
	r.nativeTurnLocked("n", "later", false)
	if r.activeRPCTurns["n"] {
		t.Fatal("early completion was resurrected")
	}
}

func TestS4R17SampleOwnership(t *testing.T) {
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, "sessions"), 0700); err != nil {
		t.Fatal(err)
	}
	const header = `{"type":"session_meta","payload":{"id":"n","source":"cli"}}
`
	const tail = `{"type":"response_item","payload":{"type":"message","id":"reply","role":"assistant","content":[{"type":"output_text","text":"old"}]}}
{"type":"event_msg","payload":{"type":"task_complete"}}
`
	if err := os.WriteFile(filepath.Join(home, "sessions", "rollout-n.jsonl"), []byte(header+tail), 0600); err != nil {
		t.Fatal(err)
	}
	for _, intervene := range []bool{false, true} {
		r := &Runtime{homeDir: home, rolloutOffsets: map[string]int64{"n": int64(len(header))}}
		var usage, items, idles int
		r.sink = func(f model.Fact) {
			switch f.(type) {
			case model.FactUsageObserved:
				usage++
				if intervene {
					// Even a complete send between sampling and publication
					// invalidates the remaining item and lifecycle fact.
					r.mu.Lock()
					token := r.beginSendLocked("n")
					r.mu.Unlock()
					r.finishSend("n", token, "")
				}
			case model.FactItemUpsert:
				items++
			case model.FactActivityObserved:
				idles++
			}
		}
		r.rolloutPollOnce()
		want := 1
		if intervene {
			want = 0
		}
		if usage != 1 || items != want || idles != want {
			t.Fatalf("intervene=%v usage=%d items=%d idles=%d", intervene, usage, items, idles)
		}
	}
}
