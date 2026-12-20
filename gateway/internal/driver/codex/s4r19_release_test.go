package codex

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/kernel"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R19Retry(t *testing.T) {
	for _, mode := range []string{"unavailable", "immediate-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.r.handleNotification("item/completed", json.RawMessage(`{"threadId":"n","turnId":"old","item":{"id":"a","type":"agentMessage","text":"before"}}`))
			old := p.hydrate("{}", nil)
			if old.HeadSeq == 0 || len(old.Snapshot.Items) != 1 {
				t.Fatal("baseline")
			}
			p.k.DetachSession("watch", "s")
			p.check(p.selectStandard19(false))
			p.check(p.selectStandard19(true))
			attach := func(seq uint64, unavailable bool) *kernel.AttachResult {
				var ar *kernel.AttachResult
				var e error
				done := make(chan struct{})
				go func() { defer close(done); ar, e = p.k.AttachSession("phone", "s", seq, false, 500) }()
				read := p.next("thread/read")
				if unavailable {
					p.check(p.enc.Encode(rpcEnvelope{ID: read.ID, Error: &RPCError{Code: 503, Message: "try later"}}))
				} else {
					p.ok(read, `{"thread":{"turns":[{"id":"old","items":[{"id":"a","type":"agentMessage","text":"before"}]},{"id":"hidden","items":[{"id":"b","type":"agentMessage","text":"while off"}]}]}}`)
				}
				<-done
				if e != nil && unavailable {
					return nil
				}
				p.check(e)
				p.k.DetachSession("phone", "s")
				return ar
			}
			seq := old.HeadSeq
			if mode == "unavailable" {
				miss := attach(seq, true)
				if miss != nil {
					if miss.Snapshot == nil || len(miss.Snapshot.Items) != 1 {
						t.Fatal("failed-read precondition")
					}
					t.Logf("stale snapshot seq=%d prior=%d", miss.HeadSeq, seq)
					seq = miss.HeadSeq
				}
			}
			ok := attach(seq, false)
			second, err := p.k.AttachSession("second", "s", seq, false, 500)
			p.check(err)
			if second.Snapshot == nil || len(second.Snapshot.Items) != 2 || second.HeadSeq != ok.HeadSeq {
				t.Fatal("second phone did not recover")
			}
			full := p.inspect()
			t.Logf("after=%d head=%d full=%d incremental snapshot=%v replay=%d", seq, ok.HeadSeq, len(full.Snapshot.Items), ok.Snapshot != nil, len(ok.ReplayEvents))
			if len(full.Snapshot.Items) != 2 {
				t.Fatal("successful provider read missing")
			}
			if ok.Snapshot != nil && len(ok.Snapshot.Items) == 2 {
				return
			}
			for _, ev := range ok.ReplayEvents {
				if ev.ItemID == "b" {
					return
				}
			}
			t.Error("recovered history missing on incremental reattach")
		})
	}
}

func (p *s4r18Peer) selectStandard19(on bool) error {
	state, err := p.db.ListDataSources(AgentID)
	p.check(err)
	_, err = p.k.SetDataSources(p.t.Context(), AgentID, state.ConfigRev, []model.SourceSelection{{SourceID: p.src, SessionsEnabled: on, UsageEnabled: true}}, nil, nil)
	return err
}

func (p *s4r18Peer) rejectStart19(req rpcEnvelope) {
	p.check(p.enc.Encode(rpcEnvelope{ID: req.ID, Error: &RPCError{Code: 409, Message: "rejected"}}))
}

// Compare two native starts on the same side of a rejection to the same
// starts straddling that reply, including both possible completion orders.
func TestS4R19Overlap(t *testing.T) {
	for _, mode := range []string{"after", "ordinary", "reverse", "accepted", "before-control", "idle-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			w := p.hydrate("{}", nil)
			switch mode {
			case "ordinary", "idle-control", "reverse":
				p.note("started", "old")
				p.note("started", "new")
			case "accepted":
				p.ok(p.begin(), "{}")
				send := p.next("turn/start")
				p.note("started", "old")
				p.note("started", "new")
				p.note("completed", "old")
				p.ok(send, `{"turn":{"id":"old"}}`)
				p.waitEnd(w.Sub)
			default:
				resume := p.begin()
				p.note("started", "old")
				if mode == "before-control" {
					p.note("started", "new")
				}
				p.ok(resume, "{}")
				p.rejectStart19(p.next("turn/start"))
				p.waitEnd(w.Sub)
				if mode == "after" {
					p.note("started", "new")
				}
			}
			if mode == "reverse" {
				p.note("completed", "new")
			} else if mode != "accepted" {
				p.note("completed", "old")
			}
			if mode == "idle-control" {
				p.note("completed", "new")
			}
			p.r.mu.Lock()
			busy := p.r.activeRPCTurns["n"]
			p.r.mu.Unlock()
			if busy != (mode != "idle-control") {
				t.Fatal("driver precondition")
			}
			row := p.inspect().Detail.Row
			until := time.Now().Add(150 * time.Millisecond)
			var err error
			for {
				err = p.selectStandard19(false)
				if err == nil || time.Now().After(until) {
					break
				}
				time.Sleep(5 * time.Millisecond)
			}
			t.Logf("busy=%t phase=%v mask=%d withdrawal=%v", busy, row.Phase, row.ActionMask, err)
			if busy && err == nil {
				t.Fatal("withdrew standard source during live native turn")
			}
			if !busy {
				p.check(err)
				return
			}
			if mode == "reverse" {
				p.note("completed", "old")
			} else {
				p.note("completed", "new")
			}
			p.check(p.selectStandard19(false))
		})
	}
}

// The driver has not retired this request. No turn/completed notification
// occurs between the question and inspection.
func TestS4R19LaterUnkeyed(t *testing.T) {
	for _, mode := range []string{"rejected", "delayed", "keyed-control", "reply-first-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			w := p.hydrate("{}", nil)
			resume := p.begin()
			if mode == "rejected" {
				p.ask("")
				p.ok(resume, "{}")
				p.rejectStart19(p.next("turn/start"))
				p.waitEnd(w.Sub)
			} else {
				p.ok(resume, "{}")
				send := p.next("turn/start")
				p.note("started", "mine")
				p.note("completed", "mine")
				reply := func() { p.ok(send, `{"turn":{"id":"mine"}}`); p.waitEnd(w.Sub) }
				if mode == "reply-first-control" {
					reply()
				}
				if mode == "keyed-control" {
					p.ask("next")
				} else {
					p.ask("")
				}
				p.note("started", "next")
				if mode != "reply-first-control" {
					reply()
				}
			}
			p.r.mu.Lock()
			n := len(p.r.pendingInputs)
			var id string
			for _, in := range p.r.pendingInputs {
				id = in.input.RequestID
			}
			p.r.mu.Unlock()
			ar := p.inspect()
			t.Logf("requests driver=%d kernel=%d", n, len(ar.Detail.PendingInputs))
			if n != 1 {
				t.Fatal("driver precondition")
			}
			if len(ar.Detail.PendingInputs) != 1 {
				_, _, err := p.k.RespondInput(t.Context(), "s", id, "yes")
				t.Errorf("live prompt lost, answer error=%v", err)
			}
			p.note("completed", "next")
		})
	}
}

func TestS4R19EchoHydration(t *testing.T) {
	for _, mode := range []string{"early", "empty-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.ok(p.begin(), "{}")
			send := p.next("turn/start")
			p.note("started", "mine")
			p.r.handleNotification("item/completed", json.RawMessage(`{"threadId":"n","turnId":"mine","item":{"id":"rpc-user","type":"userMessage","text":"send"}}`))
			result := `{"thread":{"turns":[{"id":"mine","items":[{"id":"rpc-user","type":"userMessage","text":"send"}]}]}}`
			if mode == "empty-control" {
				result = "{}"
			}
			w := p.hydrate(result, nil)
			p.note("completed", "mine")
			p.ok(send, `{"turn":{"id":"mine"}}`)
			p.waitEnd(w.Sub)
			items := p.inspect().Snapshot.Items
			for _, it := range items {
				t.Logf("id=%s provider=%s turn=%s text=%q", it.ItemID, it.ProviderItemID, it.TurnID, it.Text)
			}
			if len(items) != 1 || items[0].ProviderItemID != "rpc-user" {
				t.Error("one send should have one stable display identity")
			}
		})
	}
}

func TestS4R19Rollout(t *testing.T) {
	const header = `{"type":"session_meta","payload":{"id":"n","source":"cli"}}
`
	const started = `{"type":"event_msg","payload":{"type":"task_started","turn_id":"mine"}}
`
	const body = `{"type":"response_item","payload":{"type":"message","role":"assistant","content":[{"type":"output_text","text":"only answer"}]}}
{"type":"event_msg","payload":{"type":"task_complete","turn_id":"mine"}}
`
	for _, mode := range []string{"known-control", "fresh", "disconnect", "lifecycle-only"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			dir := filepath.Join(p.r.homeDir, "sessions")
			p.check(os.Mkdir(dir, 0700))
			path := filepath.Join(dir, "rollout-n.jsonl")
			write := func(data string) { p.check(os.WriteFile(path, []byte(data), 0600)) }
			w := p.hydrate("{}", nil)
			if mode != "fresh" {
				write(header)
				p.r.rolloutPollOnce()
			}
			p.ok(p.begin(), "{}")
			start := p.next("turn/start")
			p.note("started", "mine")
			write(header + started)
			p.r.rolloutPollOnce()
			if mode != "lifecycle-only" {
				p.r.handleNotification("item/completed", json.RawMessage(`{"threadId":"n","turnId":"mine","item":{"id":"rpc-answer","type":"agentMessage","text":"only answer"}}`))
			}
			write(header + started + body)
			p.note("completed", "mine")
			p.ok(start, `{"turn":{"id":"mine"}}`)
			p.waitEnd(w.Sub)
			if mode == "disconnect" {
				p.r.disconnect(p.r.rpc, true)
			}
			p.r.rolloutPollOnce()
			n := 0
			for _, it := range p.inspect().Snapshot.Items {
				if it.Text == "only answer" {
					n++
					t.Logf("id=%s turn=%q", it.ItemID, it.TurnID)
				}
			}
			if n != 1 {
				t.Fatalf("expected one answer, got %d", n)
			}
		})
	}
}

func TestS4R19RolloutOccurrences(t *testing.T) {
	o := turnOwnership{}
	it := model.Item{TurnID: "mine", ItemID: "one", Kind: model.ItemKindMarkdown, Text: "same"}
	o.observeMessage(it, false)
	o.observeMessage(it, false)
	c := rolloutCursor{messages: o.messages}
	if c.consume("other", "", it.Kind, it.Text) || c.consume("mine", "two", it.Kind, it.Text) || c.consume("mine", "", model.ItemKindUserMessage, it.Text) {
		t.Fatal("suppressed independent content")
	}
	if !c.consume("mine", "", it.Kind, it.Text) || c.consume("mine", "", it.Kind, it.Text) {
		t.Fatal("represented one item more than once")
	}
}
