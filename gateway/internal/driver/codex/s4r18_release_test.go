package codex

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/agent"
	"github.com/conduit-dev/conduit/gateway/internal/kernel"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/projection"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

// Real runtime send, notification and request handlers, thread/read, poll,
// kernel and SQLite. Use the permanent fixture for startup and quota.
type s4r18Peer struct {
	t   *testing.T
	r   *Runtime
	k   *kernel.Kernel
	db  *store.Store
	src string
	dec *json.Decoder
	enc *json.Encoder
}

func (p *s4r18Peer) check(e error) {
	p.t.Helper()
	if e != nil {
		p.t.Fatal(e)
	}
}
func s4r18New(t *testing.T) *s4r18Peer {
	requests, stdin := io.Pipe()
	stdout, replies := io.Pipe()
	t.Cleanup(func() { requests.Close(); replies.Close() })
	d := &Driver{home: t.TempDir()}
	r := &Runtime{driver: d, homeDir: d.home, threadToSession: map[string]string{}, threadModels: map[string]string{}, rolloutOffsets: map[string]int64{}}
	r.rpc = NewRPCClientFromStreams(stdin, stdout, r.handleNotification, nil)
	p := &s4r18Peer{t: t, r: r, dec: json.NewDecoder(requests), enc: json.NewEncoder(replies)}
	db, e := store.Open(":memory:")
	p.check(e)
	p.db = db
	t.Cleanup(func() { db.Close() })
	proj, e := projection.NewEngine(db, 10*time.Millisecond)
	p.check(e)
	reg := agent.New(t.TempDir(), func(f model.Fact) { p.k.IngestFact(f) })
	reg.RegisterDriver(s4r17Driver{d, r})
	k := kernel.New(db, nil, nil, reg, proj, nil, nil)
	t.Cleanup(k.Close)
	p.k = k
	p.check(k.LoadSources(t.Context()))
	p.src = reg.Standard(AgentID)
	_, e = reg.AcquireRuntime(t.Context(), p.src)
	p.check(e)
	caps := d.Capabilities()
	k.IngestFact(model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: "s", AgentID: AgentID, SourceID: p.src, NativeID: "n"}, Kind: model.SessionKindUser, Capabilities: &caps})
	return p
}
func (p *s4r18Peer) next(method string) rpcEnvelope {
	p.t.Helper()
	var env rpcEnvelope
	p.check(p.dec.Decode(&env))
	if env.Method != method {
		p.t.Fatalf("got %q want %q", env.Method, method)
	}
	return env
}
func (p *s4r18Peer) ok(req rpcEnvelope, data string) {
	p.check(p.enc.Encode(rpcEnvelope{ID: req.ID, Result: json.RawMessage(data)}))
}
func (p *s4r18Peer) hydrate(result string, concurrent func()) *kernel.AttachResult {
	done := make(chan struct{})
	var ar *kernel.AttachResult
	var e error
	go func() { defer close(done); ar, e = p.k.AttachSession("watch", "s", 0, true, 0) }()
	req := p.next("thread/read")
	if concurrent != nil {
		concurrent()
	}
	p.ok(req, result)
	<-done
	p.check(e)
	return ar
}
func (p *s4r18Peer) inspect() *kernel.AttachResult {
	ar, e := p.k.AttachSession("view", "s", 0, true, 0)
	p.check(e)
	return ar
}
func (p *s4r18Peer) note(kind, tid string) {
	status := "completed"
	if kind == "started" {
		status = "inProgress"
	}
	p.r.handleNotification("turn/"+kind, json.RawMessage(`{"threadId":"n","turn":{"id":"`+tid+`","status":"`+status+`"}}`))
}
func (p *s4r18Peer) ask(tid string) {
	p.r.handleServerRequest(0, json.RawMessage("75"), "item/tool/requestUserInput", json.RawMessage(`{"threadId":"n","turnId":"`+tid+`","itemId":"i","questions":[{"id":"q","question":"Go?"}]}`))
	if len(p.inspect().Detail.PendingInputs) != 1 {
		p.t.Fatal("missing initial request")
	}
}
func (p *s4r18Peer) begin() rpcEnvelope {
	_, e := p.k.SubmitInput(p.t.Context(), kernel.SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeDispatchNow, Text: "send"})
	p.check(e)
	return p.next("thread/resume")
}
func (p *s4r18Peer) waitEnd(sub *kernel.SessionSubscriber) {
	timeout := time.After(3 * time.Second)
	for {
		select {
		case ev := <-sub.Ch:
			if ev.Kind == model.EventTurnCompleted {
				return
			}
		case <-timeout:
			p.t.Fatal("missing completion")
		}
	}
}

func TestS4R18Resume(t *testing.T) {
	for _, mode := range []string{"retired", "unkeyed", "matched-control", "live", "idle-control", "echo", "echo-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			watch := p.hydrate("{}", nil)
			if mode == "unkeyed" || mode == "matched-control" {
				p.note("started", "pre")
				if mode == "unkeyed" {
					p.ask("")
				} else {
					p.ask("pre")
				}
				p.note("completed", "pre")
			} else {
				resume := p.begin()
				if mode != "idle-control" {
					p.note("started", "pre")
				}
				switch mode {
				case "retired":
					p.ask("pre")
					p.note("completed", "pre")
				case "echo", "echo-control":
					text := "send elsewhere"
					if mode == "echo-control" {
						text = "different"
					}
					for _, method := range []string{"item/started", "item/completed"} {
						p.r.handleNotification(method, json.RawMessage(`{"threadId":"n","turnId":"pre","item":{"id":"external","type":"userMessage","text":"`+text+`"}}`))
					}
					p.note("completed", "pre")
				}
				p.ok(resume, "{}")
				send := p.next("turn/start")
				if mode == "retired" {
					p.note("started", "mine")
					p.note("completed", "mine")
					p.ok(send, `{"turn":{"id":"mine"}}`)
				} else {
					p.check(p.enc.Encode(rpcEnvelope{ID: send.ID, Error: &RPCError{Code: 409, Message: "turn rejected"}}))
				}
			}
			p.waitEnd(watch.Sub)
			ar := p.inspect()
			if mode == "echo" || mode == "echo-control" {
				var local, foreign bool
				for _, it := range ar.Snapshot.Items {
					if it.Kind != model.ItemKindUserMessage {
						continue
					}
					t.Logf("turn=%s text=%q status=%v", it.TurnID, it.Text, it.Status)
					if it.Text == "send" && it.Status == model.ItemStatusFailed {
						local = true
					}
					if it.TurnID == "pre" && it.Status == model.ItemStatusCompleted {
						foreign = true
					}
				}
				if !local || !foreign {
					t.Error("unrelated user echo displaced the failed send")
				}
				return
			}
			p.r.mu.Lock()
			busy, pending := p.r.activeRPCTurns["n"], len(p.r.pendingInputs)
			p.r.mu.Unlock()
			if pending != 0 || busy != (mode == "live") {
				t.Fatal("driver precondition")
			}
			var reply error
			if len(ar.Detail.PendingInputs) > 0 {
				_, _, reply = p.k.RespondInput(t.Context(), "s", ar.Detail.PendingInputs[0].RequestID, "yes")
			}
			state, e := p.db.ListDataSources(AgentID)
			p.check(e)
			var off error
			until := time.Now().Add(400 * time.Millisecond)
			for {
				_, off = p.k.SetDataSources(t.Context(), AgentID, state.ConfigRev, []model.SourceSelection{{SourceID: p.src, UsageEnabled: true}}, nil, nil)
				if off == nil || time.Now().After(until) {
					break
				}
				time.Sleep(5 * time.Millisecond)
			}
			t.Logf("driver busy=%t requests=%d, kernel requests=%d, reply=%v, withdraw=%v", busy, pending, len(ar.Detail.PendingInputs), reply, off)
			if busy && off == nil {
				t.Error("withdrew a source while an observed native turn was still live")
			}
			if !busy && (off != nil || len(ar.Detail.PendingInputs) != 0) {
				t.Error("retired request still blocks the idle source")
			}
		})
	}
}

func TestS4R18HistoryRead(t *testing.T) {
	for _, route := range []string{"delta-during-read", "upsert-during-read", "delta-after-control"} {
		t.Run(route, func(t *testing.T) {
			p := s4r18New(t)
			p.note("started", "mine")
			p.r.handleNotification("item/started", json.RawMessage(`{"threadId":"n","turnId":"mine","item":{"id":"r","type":"agentMessage","text":"base"}}`))
			delta := func() {
				p.r.handleNotification("item/agentMessage/delta", json.RawMessage(`{"threadId":"n","turnId":"mine","itemId":"r","delta":" tail"}`))
			}
			const read = `{"thread":{"turns":[{"id":"mine","items":[{"id":"r","type":"agentMessage","text":"base"}]}]}}`
			p.hydrate(read, func() {
				if route == "upsert-during-read" {
					p.r.handleNotification("item/completed", json.RawMessage(`{"threadId":"n","turnId":"mine","item":{"id":"r","type":"agentMessage","text":"base tail"}}`))
				}
				if route == "delta-during-read" {
					delta()
				}
				time.Sleep(5 * time.Millisecond)
			})
			if route == "delta-after-control" {
				delta()
			}
			ar := p.inspect()
			if len(ar.Snapshot.Items) != 1 {
				t.Fatal(ar.Snapshot.Items)
			}
			got := ar.Snapshot.Items[0]
			t.Logf("seq=%d text=%q status=%v", ar.HeadSeq, got.Text, got.Status)
			if got.Text != "base tail" || route != "upsert-during-read" && got.Status != model.ItemStatusInProgress {
				t.Error("first attach undid a newer live delta")
			}
		})
	}
}

func TestS4R18BetweenPolls(t *testing.T) {
	for _, mode := range []string{"short", "polled-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.check(os.Mkdir(filepath.Join(p.r.homeDir, "sessions"), 0700))
			path := filepath.Join(p.r.homeDir, "sessions", "rollout-n.jsonl")
			const header = `{"type":"session_meta","payload":{"id":"n","source":"cli"}}
`
			p.check(os.WriteFile(path, []byte(header), 0600))
			w := p.hydrate("{}", nil)
			p.r.rolloutPollOnce()
			if p.r.rolloutOffsets["n"] != int64(len(header)) {
				t.Fatal("missing initial offset")
			}
			req := p.begin()
			p.ok(req, "{}")
			start := p.next("turn/start")
			p.note("started", "mine")
			p.r.handleNotification("item/completed", json.RawMessage(`{"threadId":"n","turnId":"mine","item":{"id":"rpc-user","type":"userMessage","text":"send"}}`))
			p.r.handleNotification("item/completed", json.RawMessage(`{"threadId":"n","turnId":"mine","item":{"id":"rpc-answer","type":"agentMessage","text":"answer"}}`))
			stamp := time.Now().UTC().Format(time.RFC3339Nano)
			tail := fmt.Sprintf(`{"type":"event_msg","timestamp":%q,"payload":{"type":"task_started","turn_id":"mine"}}
{"type":"response_item","timestamp":%q,"payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"send"}]}}
{"type":"response_item","timestamp":%q,"payload":{"type":"message","role":"assistant","content":[{"type":"output_text","text":"answer"}]}}
{"type":"event_msg","timestamp":%q,"payload":{"type":"task_complete","turn_id":"mine"}}
`, stamp, stamp, stamp, stamp)
			p.check(os.WriteFile(path, []byte(header+tail), 0600))
			if mode == "polled-control" {
				p.r.rolloutPollOnce()
			}
			p.note("completed", "mine")
			p.ok(start, `{"turn":{"id":"mine"}}`)
			p.waitEnd(w.Sub)
			before := len(p.inspect().Snapshot.Items)
			p.r.rolloutPollOnce()
			got := p.inspect().Snapshot.Items
			t.Logf("RPC items=%d after poll=%d", before, len(got))
			for _, it := range got {
				t.Logf("%s %s %q", it.ItemID, it.TurnID, it.Text)
			}
			if before != 2 || len(got) != 2 {
				t.Error("RPC turn added twice by the next poll")
			}
		})
	}
}

func TestS4R18OlderTurnDoesNotRetireQuestion(t *testing.T) {
	for _, turn := range []string{"", "new"} {
		p := s4r18New(t)
		p.hydrate("{}", nil)
		p.note("started", "old")
		p.note("started", "new")
		p.ask(turn)
		p.note("completed", "old")
		if len(p.inspect().Detail.PendingInputs) != 1 {
			t.Fatal("old turn retired newer question")
		}
		p.note("completed", "new")
		if len(p.inspect().Detail.PendingInputs) != 0 {
			t.Fatal("question survived its turn")
		}
	}
}

func TestS4R18RolloutBoundaries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "turns.jsonl")
	start := func(id string) string {
		return fmt.Sprintf(`{"type":"event_msg","payload":{"type":"task_started","turn_id":%q}}`+"\n", id)
	}
	end := func(id string) string {
		return fmt.Sprintf(`{"type":"event_msg","payload":{"type":"task_complete","turn_id":%q}}`+"\n", id)
	}
	msg := `{"type":"response_item","payload":{"type":"message","role":"assistant","content":[{"type":"output_text","text":"repeat"}]}}` + "\n"
	cur := rolloutCursor{represented: map[string]bool{"mine": true}}
	data := start("mine") + msg
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	act, items, off := cur.tail(path, "s", "n", 0)
	if act != nil || len(items) != 0 {
		t.Fatal(act, items)
	}
	data += msg + end("mine") + start("desktop") + msg + msg + end("desktop") + start("mine") + msg + end("mine")
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	act, items, off = cur.tail(path, "s", "n", off)
	if act == nil || act.State != model.ActivityIdle || len(items) != 2 || items[0].ItemID == items[1].ItemID || items[0].TurnID != "desktop" || off != int64(len(data)) {
		t.Fatal(act, items, off)
	}
}
