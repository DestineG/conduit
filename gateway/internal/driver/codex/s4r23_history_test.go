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

func s4r23AwaitReceipt(p *s4r18Peer) {
	until := time.Now().Add(3 * time.Second)
	for time.Now().Before(until) {
		xs := p.inspect().Snapshot.Items
		if len(xs) == 1 && xs[0].TurnID == "mine" {
			return
		}
		time.Sleep(time.Millisecond)
	}
	p.t.Fatal("turn/start did not bind")
}

func s4r23Fetch(p *s4r18Peer, h, c string) driver.HistoryPageResult {
	var page driver.HistoryPageResult
	var e error
	done := make(chan struct{})
	go func() { defer close(done); page, e = p.k.FetchHistoryPage(p.t.Context(), "s", c, 40) }()
	p.ok(p.next("thread/read"), h)
	<-done
	p.check(e)
	return page
}

func s4r23Page(n int) string {
	tail := ""
	for i := 0; i < n; i++ {
		tail += fmt.Sprintf(`,{"id":"m%d","type":"agentMessage","text":"item %d"}`, i, i)
	}
	return strings.Replace(s4r22History, "]}", tail+"]}", 1)
}

func TestS4R23OlderConfirmation(t *testing.T) {
	for _, mode := range []string{"older", "latest-control", "foreign-control", "ongoing-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			p.ok(p.begin(), "{}")
			p.ok(p.next("turn/start"), `{"turn":{"id":"mine","status":"queued"}}`)
			s4r23AwaitReceipt(p)
			old := p.r.rpc
			p.r.disconnect(old, true)
			p.check(old.Close())
			q, e := p.db.LoadQueueState("s")
			p.check(e)
			if len(q.Items) != 1 || q.Items[0].Accepted == nil || q.Items[0].State != model.QueueItemStateNeedsConfirm {
				t.Fatal("missing delivery receipt")
			}
			s4r23Replace(p)
			s4r22Reselect(p)
			hist := s4r23Page(40)
			if mode == "latest-control" {
				hist = s4r23Page(39)
			}
			if mode == "foreign-control" {
				hist = strings.Replace(hist, "mine", "other", 1)
			}
			if mode == "ongoing-control" {
				hist = strings.Replace(hist, "completed", "inProgress", 1)
			}
			ar := p.hydrate(hist, nil)
			c := ar.Detail.History.OldestCursor
			if mode != "latest-control" {
				if c != "1" {
					t.Fatalf("cursor=%s", c)
				}
				page := s4r23Fetch(p, hist, c)
				if len(page.Items) != 1 || page.Items[0].Text != "send" {
					t.Fatal("wrong older page")
				}
				it := page.Items[0]
				t.Logf("page prompt display=%s provider=%s turn=%s terminal=%t", it.ItemID, it.ProviderItemID, it.TurnID, page.TerminalTurns[it.TurnID])
				if mode == "older" && (it.ItemID != q.Items[0].Accepted.DisplayID || it.ProviderItemID != "p" || !page.TerminalTurns[it.TurnID]) {
					t.Fatal("not linked")
				}
			}
			q, e = p.db.LoadQueueState("s")
			p.check(e)
			t.Logf("cursor=%q queue=%d paused=%t review=%t", c, len(q.Items), q.Paused, q.NeedsReview)
			keep := mode == "foreign-control" || mode == "ongoing-control"
			if (len(q.Items) > 0) != keep {
				t.Error("wrong confirmation count after reading exact prompt")
			}
		})
	}
}

func TestS4R23FileQuota(t *testing.T) {
	for _, mode := range []string{"file-first", "rpc-first-control", "success-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			p.ok(p.begin(), "{}")
			p.ok(p.next("turn/start"), `{"turn":{"id":"mine","status":"queued"}}`)
			s4r23AwaitReceipt(p)
			write(s4r20Start)
			p.r.rolloutPollOnce()
			if p.inspect().Detail.Row.Phase != model.SessionPhaseRunning {
				t.Fatal("missing matching file start")
			}
			end := func() {
				if mode == "success-control" {
					p.note("completed", "mine")
					return
				}
				p.r.handleNotification("turn/completed", json.RawMessage(`{"threadId":"n","turn":{"id":"mine","status":"failed","error":{"message":"quota exceeded"}}}`))
			}
			if mode == "rpc-first-control" {
				end()
			}
			write(s4r20Start + s4r20End)
			p.r.rolloutPollOnce()
			if mode != "rpc-first-control" {
				end()
			}
			p.r.rolloutPollOnce()
			q, e := p.db.LoadQueueState("s")
			p.check(e)
			row := p.inspect().Detail.Row
			t.Logf("quota block=%t pause=%t phase=%v mask=%d", q.QuotaBlocked, q.Paused, row.Phase, row.ActionMask)
			want := mode != "success-control"
			if q.QuotaBlocked != want || q.Paused != want {
				t.Error("wrong quota state after explicit terminal result")
			}
		})
	}
}

func TestS4R23PromptStart(t *testing.T) {
	for _, mode := range []string{"blank-start", "full-start-control", "completion-control", "identified-control", "blank-first-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			w := p.hydrate("{}", nil)
			p.ok(p.begin(), "{}")
			p.ok(p.next("turn/start"), `{"turn":{"id":"mine","status":"inProgress"}}`)
			p.note("started", "mine")
			p.note("completed", "mine")
			p.waitEnd(w.Sub)
			prompt := s4r22Prompt
			if mode == "identified-control" {
				prompt = strings.Replace(prompt, `"role"`, `"id":"p","role"`, 1)
			}
			write(s4r20Start + prompt + s4r20End)
			blank := strings.Replace(s4r22Echo, `"send"`, `""`, 1)
			if mode == "full-start-control" {
				blank = s4r22Echo
			}
			if mode != "blank-first-control" {
				p.r.rolloutPollOnce()
			}
			if mode != "completion-control" {
				p.r.handleNotification("item/started", json.RawMessage(blank))
			}
			if mode == "blank-first-control" {
				p.r.rolloutPollOnce()
			}
			p.r.handleNotification("item/completed", json.RawMessage(s4r22Echo))
			p.r.rolloutPollOnce()
			s4r22Reselect(p)
			ar := p.hydrate(s4r22History, nil)
			n := 0
			for _, it := range ar.Snapshot.Items {
				if it.Text == "send" {
					n++
					t.Logf("turn=%s display=%s provider=%s occurrence=%d", it.TurnID, it.ItemID, it.ProviderItemID, it.MessageOccurrence)
				}
			}
			if n != 1 {
				t.Error("one prompt became multiple rows despite terminal hydration")
			}
		})
	}
}

const s4r23Start = `{"threadId":"n","turnId":"mine","item":{"id":"a","type":"agentMessage","text":""}}`
const s4r23Delta = `{"threadId":"n","turnId":"mine","itemId":"a","delta":"the"}`
const s4r23Final = `{"threadId":"n","turnId":"mine","item":{"id":"a","type":"agentMessage","text":"the answer"}}`
const s4r23Hist = `{"thread":{"turns":[{"id":"mine","status":"inProgress","items":[{"id":"a","type":"agentMessage","text":"the answer"}]}]}}`

func s4r23Transcript(p *s4r18Peer, mode string) func(string) {
	write := s4r20File(p)
	write("")
	p.r.rolloutPollOnce()
	body := s4r20Text
	if strings.HasPrefix(mode, "identified") {
		body = strings.Replace(body, `"role"`, `"id":"a","role"`, 1)
	}
	write(s4r20Start + body)
	p.r.rolloutPollOnce()
	return func(end string) { write(s4r20Start + body + end); p.r.rolloutPollOnce() }
}

func TestS4R23PartialHistoryAlias(t *testing.T) {
	for _, mode := range []string{"progress", "legacy", "identified-control", "full-control", "no-history-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			write := s4r23Transcript(p, mode)
			h := strings.Replace(s4r23Hist, "the answer", "the", 1)
			if mode == "legacy" {
				h = strings.Replace(h, `"status":"inProgress",`, "", 1)
			}
			if mode == "full-control" {
				h = s4r23Hist
			}
			if mode == "no-history-control" {
				h = "{}"
			}
			ar := p.hydrate(h, nil)
			if len(ar.Snapshot.Items) < 1 {
				t.Fatal("initial copy absent")
			}
			p.note("started", "mine")
			p.r.handleNotification("item/completed", json.RawMessage(s4r23Final))
			p.note("completed", "mine")
			write(s4r20End)
			s4r22Reselect(p)
			ar = p.hydrate(strings.Replace(s4r23Hist, "inProgress", "completed", 1), nil)
			for _, it := range ar.Snapshot.Items {
				t.Logf("display=%s text=%q status=%v", it.ItemID, it.Text, it.Status)
			}
			if len(ar.Snapshot.Items) != 1 || ar.Snapshot.Items[0].Text != "the answer" {
				t.Error("one corrected message should have one row")
			}
		})
	}
}

func TestS4R23InterruptedReplay(t *testing.T) {
	for _, mode := range []string{"linked", "identified", "unlinked-control", "completed-control", "quiet-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			write := s4r23Transcript(p, mode)
			h := s4r23Hist
			if mode == "unlinked-control" || mode == "identified" {
				h = "{}"
			}
			ar := p.hydrate(h, nil)
			if len(ar.Snapshot.Items) != 1 || ar.Snapshot.Items[0].Text != "the answer" || ar.Snapshot.Items[0].Status != model.ItemStatusCompleted {
				t.Fatal("no complete baseline")
			}
			p.note("started", "mine")
			if mode != "quiet-control" {
				p.r.handleNotification("item/started", json.RawMessage(s4r23Start))
				p.r.handleNotification("item/agentMessage/delta", json.RawMessage(s4r23Delta))
			}
			if mode == "completed-control" {
				p.r.handleNotification("item/completed", json.RawMessage(s4r23Final))
			}
			rpc := p.r.rpc
			p.r.disconnect(rpc, true)
			p.check(rpc.Close())
			write(s4r20End)
			p.r.rolloutPollOnce()
			ar = p.inspect()
			for _, it := range ar.Snapshot.Items {
				t.Logf("display=%s text=%q status=%v", it.ItemID, it.Text, it.Status)
			}
			s4r22Reselect(p)
			snap, e := p.db.GetSessionSnapshot("s")
			p.check(e)
			if snap == nil || len(snap.Items) != 1 {
				t.Fatal("missing persisted row")
			}
			it := snap.Items[0]
			t.Logf("stored text=%q status=%v", it.Text, it.Status)
			if it.Text != "the answer" || it.Status != model.ItemStatusCompleted {
				t.Error("interrupted replay truncated completed answer")
			}
		})
	}
}

// A command's output and file contents are separate from Item.Text.
func TestS4R23CompletedDetails(t *testing.T) {
	for _, mode := range []string{"command", "file", "progress-control", "full-control", "correction-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.note("started", "mine")
			item := `{"id":"x","type":"commandExecution","command":"check","aggregatedOutput":"first line\nFAILED","exitCode":1}`
			if mode == "file" {
				item = `{"id":"x","type":"fileChange","changes":[{"path":"result.txt","diff":"first line\nFAILED"}]}`
			}
			p.r.handleNotification("item/completed", json.RawMessage(`{"threadId":"n","turnId":"mine","item":`+item+`}`))
			p.note("completed", "mine")
			s4r22Reselect(p)
			// Let the older server stamp the read later than the completed notification.
			time.Sleep(3 * time.Millisecond)
			shorter := strings.Replace(item, `\nFAILED`, "", 1)
			status := ""
			if mode == "progress-control" {
				status = `"status":"inProgress",`
			}
			if mode == "full-control" {
				shorter = item
			}
			if mode == "correction-control" {
				status = `"status":"completed",`
			}
			h := fmt.Sprintf(`{"thread":{"turns":[{"id":"mine",%s"items":[%s]}]}}`, status, shorter)
			ar := p.hydrate(h, nil)
			if len(ar.Snapshot.Items) != 1 {
				t.Fatal("missing item")
			}
			stored, e := p.db.GetSessionSnapshot("s")
			p.check(e)
			if stored == nil || len(stored.Items) != 1 {
				t.Fatal("missing stored item")
			}
			text := func(it model.Item) string {
				if it.Terminal != nil {
					return it.Terminal.ChunkText
				}
				if it.FileDiff != nil {
					return it.FileDiff.UnifiedDiff
				}
				return ""
			}
			want := "first line\nFAILED"
			if mode == "correction-control" {
				want = "first line"
			}
			t.Logf("display=%q stored=%q status=%v", text(ar.Snapshot.Items[0]), text(stored.Items[0]), stored.Items[0].Status)
			if text(ar.Snapshot.Items[0]) != want || text(stored.Items[0]) != want {
				t.Error("completed payload lost after stale read")
			}
		})
	}
}

// Actual attach, older cursor and ordered live traffic. The old file answer
// must remain above the next user prompt, even after a fresh snapshot.
func TestS4R23OldAnswer(t *testing.T) {
	for _, mode := range []string{"page-first", "file-first-control", "fits-control", "no-tail-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			for _, id := range []string{"mine", "next"} {
				p.note("started", id)
				p.note("completed", id)
			}
			write(s4r20Start + s4r20Text + s4r20End)
			if mode == "file-first-control" {
				p.r.rolloutPollOnce()
				time.Sleep(3 * time.Millisecond)
			}
			n := 38
			if mode == "fits-control" {
				n--
			}
			hist := `{"thread":{"turns":[{"id":"mine","status":"completed","items":[{"id":"p","type":"userMessage","text":"earlier question"},{"id":"a","type":"agentMessage","text":"the answer"}]},{"id":"next","status":"completed","items":[{"id":"q","type":"userMessage","text":"new question"}`
			for i := 0; i < n; i++ {
				hist += fmt.Sprintf(`,{"id":"m%d","type":"reasoning","text":"step %d"}`, i, i)
			}
			hist += `,{"id":"b","type":"agentMessage","text":"new answer"}]}]}}`
			ar := p.hydrate(hist, nil)
			c := ar.Detail.History.OldestCursor
			if c != "2" && !(mode == "fits-control" && c == "1") {
				t.Fatal("wrong cursor", c)
			}
			page := s4r23Fetch(p, hist, c)
			if len(page.Items) < 1 || page.Items[0].Text != "earlier question" {
				t.Fatal("bad history")
			}
			if mode != "no-tail-control" {
				p.r.rolloutPollOnce()
				p.r.rolloutPollOnce()
			}
			final := p.inspect()
			for seq := ar.HeadSeq + 1; seq <= final.HeadSeq; seq++ {
				select {
				case ev := <-ar.Sub.Ch:
					if ev.Seq != seq {
						t.Fatal("gap")
					}

				case <-time.After(3 * time.Second):
					t.Fatal("missing event")
				}
			}
			if mode == "page-first" && final.HeadSeq != ar.HeadSeq+1 {
				t.Fatal("expected a single live update")
			}
			s4r22Reselect(p)
			next := p.hydrate(hist, nil)

			for _, v := range []string{final.Snapshot.Items[len(final.Snapshot.Items)-1].Text, next.Snapshot.Items[len(next.Snapshot.Items)-1].Text} {
				t.Logf("cursor=%s head=%d..%d last=%q", c, ar.HeadSeq, final.HeadSeq, v)
				if v != "new answer" {
					t.Error("answer to preceding turn moved below newer turn")
				}
			}
		})
	}
}
