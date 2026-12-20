package codex

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// A second send should not seed past a completed RPC turn whose only
// answer is on disk. Wait for the second RPC response via its end event.
func TestS4R22SendBetweenPolls(t *testing.T) {
	for _, mode := range []string{"before-first-poll", "accepted", "poll-first-control", "seeded-control", "file-later-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			write := s4r20File(p)
			if mode == "seeded-control" {
				write("")
				p.r.rolloutPollOnce()
			}
			p.note("started", "mine")
			p.note("completed", "mine")
			if mode != "file-later-control" {
				write(s4r20Start + s4r20Text + s4r20End)
			}
			if mode == "poll-first-control" {
				p.r.rolloutPollOnce()
			}
			w := p.inspect()
			p.ok(p.begin(), "{}")
			req := p.next("turn/start")
			if mode == "file-later-control" {
				write(s4r20Start + s4r20Text + s4r20End)
			}
			if mode == "accepted" {
				p.note("started", "second")
				p.note("completed", "second")
				p.ok(req, `{"turn":{"id":"second"}}`)
			} else {
				p.rejectStart19(req)
			}
			p.waitEnd(w.Sub)
			s4r20Count(p)
		})
	}
}

func TestS4R22SupersededBusy(t *testing.T) {
	for _, mode := range []string{"after-validation", "before-poll-control", "after-publication-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			write(s4r20Start)
			turn := func() { p.note("started", "mine"); p.note("completed", "mine") }
			if mode == "before-poll-control" {
				turn()
			}
			reached, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
			p.r.mu.Lock()
			sink := p.r.sink
			p.r.sink = func(f model.Fact) {
				if act, ok := f.(model.FactActivityObserved); ok && act.State == model.ActivityBusy {
					close(reached)
					<-release
				}
				sink(f)
			}
			p.r.mu.Unlock()
			go func() { defer close(done); p.r.rolloutPollOnce() }()
			if mode == "after-validation" {
				<-reached
				turn()
			}
			close(release)
			<-done
			p.r.mu.Lock()
			p.r.sink = sink
			p.r.mu.Unlock()
			if mode == "after-publication-control" {
				turn()
			}
			write(s4r20Start + s4r20Text + s4r20End)
			s4r20Count(p)
			row := p.inspect().Detail.Row
			e := p.selectStandard19(false)
			t.Logf("live=%v phase=%v mask=%d withdraw=%v", p.r.LiveTurnIDs("n"), row.Phase, row.ActionMask, e)
			if e != nil || row.Phase != model.SessionPhaseIdle {
				t.Error("stale file start outlived both ends")
			}
		})
	}
}

func TestS4R22PromptPage(t *testing.T) {
	for _, mode := range []string{"forty-one", "forty-control", "echo-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			w := p.hydrate("{}", nil)
			p.ok(p.begin(), "{}")
			p.ok(p.next("turn/start"), `{"turn":{"id":"mine","status":"inProgress"}}`)
			p.note("started", "mine")
			if mode == "echo-control" {
				p.r.handleNotification("item/completed", json.RawMessage(s4r22Echo))
			}
			p.note("completed", "mine")
			p.waitEnd(w.Sub)
			s4r22Reselect(p)
			text := ""
			count := 40
			if mode == "forty-control" {
				count--
			}
			for i := 0; i < count; i++ {
				text += fmt.Sprintf(`,{"id":"a%d","type":"agentMessage","text":"item %d"}`, i, i)
			}
			hist := strings.Replace(s4r22History, "]}", text+"]}", 1)
			ar := p.hydrate(hist, nil)
			ids := map[string]bool{}
			for _, it := range ar.Snapshot.Items {
				if it.Text == "send" {
					ids[it.ItemID] = true
				}
			}
			cursor := ar.Detail.History.OldestCursor
			if count == 40 {
				if cursor != "1" {
					t.Fatal("wrong cursor")
				}
				var page driver.HistoryPageResult
				var e error
				done := make(chan struct{})
				go func() { defer close(done); page, e = p.k.FetchHistoryPage(t.Context(), "s", cursor, 40) }()
				p.ok(p.next("thread/read"), hist)
				<-done
				p.check(e)
				if len(page.Items) != 1 || page.Items[0].Text != "send" {
					t.Fatal("wrong page")
				}
				ids[page.Items[0].ItemID] = true
			}
			t.Logf("cursor=%q display ids=%v", cursor, ids)
			if len(ids) != 1 {
				t.Error("one accepted prompt has two display IDs")
			}
		})
	}
}

func TestS4R22StreamAfterFile(t *testing.T) {
	for _, mode := range []string{"blank-start", "delta", "completed-only-control", "identified-control", "live-first-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			body := s4r20Text
			if mode == "identified-control" {
				body = strings.Replace(body, `"role"`, `"id":"a","role"`, 1)
			}
			write(s4r20Start + body)
			if mode != "live-first-control" {
				p.r.rolloutPollOnce()
			}
			p.hydrate("{}", nil)
			p.note("started", "mine")
			if mode != "completed-only-control" {
				if mode != "delta" {
					p.r.handleNotification("item/started", json.RawMessage(`{"threadId":"n","turnId":"mine","item":{"id":"a","type":"agentMessage","text":""}}`))
				}
				p.r.handleNotification("item/agentMessage/delta", json.RawMessage(`{"threadId":"n","turnId":"mine","itemId":"a","delta":"the answer"}`))
			}
			p.r.handleNotification("item/completed", json.RawMessage(`{"threadId":"n","turnId":"mine","item":{"id":"a","type":"agentMessage","text":"the answer"}}`))
			p.note("completed", "mine")
			write(s4r20Start + body + s4r20End)
			s4r20Count(p)
		})
	}
}

const s4r22Prompt = `{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"send"}]}}
`
const s4r22History = `{"thread":{"turns":[{"id":"mine","status":"completed","items":[{"id":"p","type":"userMessage","text":"send"}]}]}}`
const s4r22Echo = `{"threadId":"n","turnId":"mine","item":{"id":"p","type":"userMessage","text":"send"}}`

// The subscriber can receive the terminal event immediately before the
// dispatch goroutine releases its write reservation.
func s4r22Reselect(p *s4r18Peer) {
	until := time.Now().Add(2 * time.Second)
	for {
		e := p.selectStandard19(false)
		if e == nil {
			break
		}
		if time.Now().After(until) {
			p.t.Fatal(e)
		}
		time.Sleep(time.Millisecond)
	}
	p.check(p.selectStandard19(true))
}
func TestS4R22PromptAliases(t *testing.T) {
	for _, mode := range []string{"file-then-live", "file-then-read", "identified-control", "rpc-first-control", "read-first-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			w := p.hydrate("{}", nil)
			p.ok(p.begin(), "{}")
			p.ok(p.next("turn/start"), `{"turn":{"id":"mine","status":"inProgress"}}`)
			p.note("started", "mine")
			live := func() { p.r.handleNotification("item/completed", json.RawMessage(s4r22Echo)) }
			if mode == "rpc-first-control" {
				live()
			}
			p.note("completed", "mine")
			p.waitEnd(w.Sub)
			read := func() { s4r22Reselect(p); p.hydrate(s4r22History, nil) }
			if mode == "read-first-control" {
				read()
			}
			text := s4r22Prompt
			if mode == "identified-control" {
				text = strings.Replace(text, `"role"`, `"id":"p","role"`, 1)
			}
			write(s4r20Start + text + s4r20End)
			p.r.rolloutPollOnce()
			switch mode {
			case "file-then-live":
				live()
			case "file-then-read", "identified-control":
				read()
			}
			var count int
			for _, it := range p.inspect().Snapshot.Items {
				t.Logf("display=%s provider=%s turn=%s text=%q", it.ItemID, it.ProviderItemID, it.TurnID, it.Text)
				if it.Text == "send" {
					count++
				}
			}
			if count != 1 {
				t.Errorf("one prompt yielded %d rows", count)
			}
		})
	}
}

func TestS4R22FinishedEvidence(t *testing.T) {
	for _, mode := range []string{"legacy-read", "legacy-after-select", "in-progress-control", "terminal-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.note("started", "mine")
			p.r.handleNotification("item/completed", json.RawMessage(`{"threadId":"n","turnId":"mine","item":{"id":"a","type":"agentMessage","text":"the answer"}}`))
			p.note("completed", "mine")
			time.Sleep(4 * time.Millisecond)
			if mode == "legacy-after-select" {
				s4r22Reselect(p)
			}
			hist := `{"thread":{"turns":[{"id":"mine","items":[{"id":"a","type":"agentMessage","text":"the"}]}]}}`
			if mode == "in-progress-control" {
				hist = strings.Replace(hist, `"items"`, `"status":"inProgress","items"`, 1)
			}
			if mode == "terminal-control" {
				hist = strings.Replace(strings.Replace(hist, `"items"`, `"status":"completed","items"`, 1), `"the"`, `"the answer"`, 1)
			}
			ar := p.hydrate(hist, nil)
			if len(ar.Snapshot.Items) != 1 {
				t.Fatal("wrong window")
			}
			x := ar.Snapshot.Items[0]
			t.Logf("head=%d text=%q status=%v", ar.HeadSeq, x.Text, x.Status)
			if x.Text != "the answer" || x.Status != model.ItemStatusCompleted {
				stored, e := p.db.GetSessionSnapshot("s")
				p.check(e)
				if stored == nil || len(stored.Items) != 1 {
					t.Fatal("expected committed history")
				}
				t.Errorf("completed output regressed, persisted %q", stored.Items[0].Text)
			}
		})
	}
}

func TestS4R22AliasDelta(t *testing.T) {
	for _, mode := range []string{"linked-stream", "identified-control", "upsert-only-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			body := s4r20Text
			if mode == "identified-control" {
				body = strings.Replace(body, `"role"`, `"id":"a","role"`, 1)
			}
			write(s4r20Start + body)
			p.r.rolloutPollOnce()
			ar := p.hydrate(`{"thread":{"turns":[{"id":"mine","status":"inProgress","items":[{"id":"a","type":"agentMessage","text":"the answer"}]}]}}`, nil)
			if len(ar.Snapshot.Items) != 1 {
				t.Fatal("expected baseline")
			}
			id := ar.Snapshot.Items[0].ItemID
			p.note("started", "mine")
			p.r.handleNotification("item/started", json.RawMessage(`{"threadId":"n","turnId":"mine","item":{"id":"a","type":"agentMessage","text":""}}`))
			if mode != "upsert-only-control" {
				p.r.handleNotification("item/agentMessage/delta", json.RawMessage(`{"threadId":"n","turnId":"mine","itemId":"a","delta":"the answer"}`))
			}
			p.r.handleNotification("item/completed", json.RawMessage(`{"threadId":"n","turnId":"mine","item":{"id":"a","type":"agentMessage","text":"the answer"}}`))
			p.note("completed", "mine")
			final := p.inspect()
			if len(final.Snapshot.Items) != 1 || final.Snapshot.Items[0].Text != "the answer" {
				t.Fatal("wrong final snapshot")
			}
			ids := map[string]bool{id: true}
			for seq := ar.HeadSeq + 1; seq <= final.HeadSeq; seq++ {
				select {
				case ev := <-ar.Sub.Ch:
					if ev.Seq != seq {
						t.Fatal("gap")
					}
					if ev.ItemUpsert != nil {
						ids[ev.ItemUpsert.ItemID] = true
					}
					if ev.ItemDelta != nil {
						ids[ev.ItemDelta.ItemID] = true
					}
				case <-time.After(2 * time.Second):
					t.Fatal("event missing")
				}
			}
			t.Logf("snapshot id=%s heads=%d..%d live ids=%v", id, ar.HeadSeq, final.HeadSeq, ids)
			if len(ids) != 1 {
				t.Error("delta points at a second row absent from the snapshot")
			}
		})
	}
}
