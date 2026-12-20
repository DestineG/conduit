package codex

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/kernel"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// The subprocess waiter can deliver loss while the read loop is inside the
// fact callback. Use the real kernel sink on either side of that boundary.
func TestS4R21StartAfterLoss(t *testing.T) {
	for _, mode := range []string{"loss-in-callback", "loss-after-control", "no-loss-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			p.r.mu.Lock()
			sink := p.r.sink
			rpc := p.r.rpc
			reached, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
			p.r.sink = func(f model.Fact) {
				if _, ok := f.(model.FactTurnStarted); ok {
					close(reached)
					<-release
				}
				sink(f)
			}
			p.r.mu.Unlock()
			go func() { defer close(done); p.note("started", "mine") }()
			<-reached
			if mode == "loss-in-callback" {
				p.r.disconnect(rpc, true)
			}
			close(release)
			<-done
			if mode == "loss-after-control" {
				p.r.disconnect(rpc, true)
			}
			if mode == "no-loss-control" {
				p.note("completed", "mine")
			}
			write(s4r20Start + s4r20End)
			p.r.rolloutPollOnce()
			p.r.rolloutPollOnce()
			ids := p.r.LiveTurnIDs("n")
			row := p.inspect().Detail.Row
			err := p.selectStandard19(false)
			t.Logf("live=%v phase=%v actions=%d withdrawal=%v", ids, row.Phase, row.ActionMask, err)
			if len(ids) > 0 || err != nil || row.Phase != model.SessionPhaseIdle {
				t.Error("lost generation regained ownership despite file completion")
			}
		})
	}
}

func TestS4R21PollIntervention(t *testing.T) {
	for _, mode := range []string{"intervening-turn", "disconnect", "early-control", "late-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			p.note("started", "mine")
			p.note("completed", "mine")
			write(s4r20Start + s4r20Text + s4r20End)
			turn := func() { p.note("started", "next"); p.note("completed", "next") }
			if mode == "early-control" {
				turn()
			}
			p.r.mu.Lock()
			sink := p.r.sink
			rpc := p.r.rpc
			reached, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
			p.r.sink = func(f model.Fact) {
				sink(f)
				if _, ok := f.(model.FactUsageObserved); ok {
					close(reached)
					<-release
				}
			}
			p.r.mu.Unlock()
			go func() { defer close(done); p.r.rolloutPollOnce() }()
			<-reached
			if mode == "intervening-turn" {
				turn()
			}
			if mode == "disconnect" {
				p.r.disconnect(rpc, true)
			}
			close(release)
			<-done
			p.r.mu.Lock()
			p.r.sink = sink
			p.r.mu.Unlock()
			if mode == "late-control" {
				turn()
			}
			s4r20Count(p)
		})
	}
}

func TestS4R21UnknownSendLoss(t *testing.T) {
	for _, mode := range []string{"loss-before-id", "call-returns-first", "known-control", "cursor-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			w := p.hydrate("{}", nil)
			write := s4r20File(p)
			if mode == "cursor-control" {
				write("")
				p.r.rolloutPollOnce()
			}
			p.ok(p.begin(), "{}")
			p.next("turn/start")
			write(s4r20Start + s4r20Text + s4r20End)
			if mode == "known-control" {
				p.note("started", "mine")
			}
			p.r.rolloutPollOnce()
			p.r.mu.Lock()
			rpc := p.r.rpc
			p.r.mu.Unlock()
			if mode == "call-returns-first" {
				p.check(rpc.Close())
				p.waitEnd(w.Sub)
				p.r.disconnect(rpc, true)
			} else {
				p.r.disconnect(rpc, true)
				p.check(rpc.Close())
				p.waitEnd(w.Sub)
			}
			s4r20Count(p)
		})
	}
}

func TestS4R21FinishedHistory(t *testing.T) {
	for _, mode := range []string{"live", "reselect", "racing-control", "full-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			finish := func() {
				p.r.handleNotification("item/completed", json.RawMessage(`{"threadId":"n","turnId":"mine","item":{"id":"a","type":"agentMessage","text":"prefix retained"}}`))
				p.note("completed", "mine")
				time.Sleep(4 * time.Millisecond)
			}
			p.note("started", "mine")
			var during func()
			if mode == "racing-control" {
				during = finish
			} else {
				finish()
			}
			if mode == "reselect" {
				p.check(p.selectStandard19(false))
				p.check(p.selectStandard19(true))
			}
			status, body := "inProgress", "prefix"
			if mode == "full-control" {
				status, body = "completed", "prefix retained"
			}
			hist := fmt.Sprintf(`{"thread":{"turns":[{"id":"mine","status":%q,"items":[{"id":"a","type":"agentMessage","text":%q}]}]}}`, status, body)
			ar := p.hydrate(hist, during)
			if len(ar.Snapshot.Items) != 1 {
				t.Fatal("wrong window")
			}
			x := ar.Snapshot.Items[0]
			t.Logf("head=%d text=%q status=%v", ar.HeadSeq, x.Text, x.Status)
			if x.Text != "prefix retained" || x.Status != model.ItemStatusCompleted {
				db, e := p.db.GetSessionSnapshot("s")
				p.check(e)
				t.Errorf("completed output regressed, persisted text=%q status=%v", db.Items[0].Text, db.Items[0].Status)
			}
		})
	}
}

func TestS4R21AliasPage(t *testing.T) {
	for _, mode := range []string{"poll-first", "page-first", "cursor-before-poll", "forty-control", "identified-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			p.note("started", "mine")
			body := s4r20Text
			if mode == "identified-control" {
				body = strings.Replace(body, `"role"`, `"id":"a","role"`, 1)
			}
			write(s4r20Start + body + s4r20End)
			p.note("completed", "mine")
			if mode != "page-first" && mode != "cursor-before-poll" {
				p.r.rolloutPollOnce()
			}
			items := `{"id":"a","type":"agentMessage","text":"the answer"}`
			count := 40
			if mode == "forty-control" {
				count--
			}
			for i := 0; i < count; i++ {
				items += fmt.Sprintf(`,{"id":"m%d","type":"agentMessage","text":"follow-up %d"}`, i, i)
			}
			hist := `{"thread":{"turns":[{"id":"mine","status":"completed","items":[` + items + `]}]}}`
			ar := p.hydrate(hist, nil)
			if mode != "cursor-before-poll" {
				p.r.rolloutPollOnce()
			}
			cursor := ar.Detail.History.OldestCursor
			ids := map[string]bool{}
			for _, x := range p.inspect().Snapshot.Items {
				if x.Text == "the answer" {
					ids[x.ItemID] = true
				}
			}
			t.Logf("cursor=%q initial=%v", cursor, ids)
			if count == 40 {
				if cursor != "1" {
					t.Fatalf("wrong pagination: %q", cursor)
				}
				var page driver.HistoryPageResult
				var e error
				done := make(chan struct{})
				go func() { defer close(done); page, e = p.k.FetchHistoryPage(t.Context(), "s", cursor, 40) }()
				p.ok(p.next("thread/read"), hist)
				<-done
				p.check(e)
				if len(page.Items) != 1 || page.Items[0].Text != "the answer" {
					t.Fatal("page missing answer")
				}
				ids[page.Items[0].ItemID] = true
				if mode == "cursor-before-poll" {
					p.r.rolloutPollOnce()
					for _, x := range p.inspect().Snapshot.Items {
						if x.Text == "the answer" {
							ids[x.ItemID] = true
						}
					}
				}
			}
			t.Logf("display IDs after page=%v", ids)
			if len(ids) != 1 {
				t.Error("live window and older history expose different IDs for the same occurrence")
			}
		})
	}
}

func TestS4R21AliasLateItem(t *testing.T) {
	for _, mode := range []string{"file-first", "notification-first-control", "read-link-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			write(s4r20Start + s4r20Text)
			if mode != "notification-first-control" {
				p.r.rolloutPollOnce()
			}
			if mode == "read-link-control" {
				p.hydrate(`{"thread":{"turns":[{"id":"mine","status":"inProgress","items":[{"id":"a","type":"agentMessage","text":"the answer"}]}]}}`, nil)
			} else {
				p.hydrate("{}", nil)
			}
			p.note("started", "mine")
			p.r.handleNotification("item/completed", json.RawMessage(`{"threadId":"n","turnId":"mine","item":{"id":"a","type":"agentMessage","text":"the answer"}}`))
			p.note("completed", "mine")
			write(s4r20Start + s4r20Text + s4r20End)
			s4r20Count(p)
		})
	}
}

func TestS4R21LeaseAndEcho(t *testing.T) {
	for _, mode := range []string{"late", "before-expiry-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.check(p.k.Bootstrap(t.Context()))
			w := p.hydrate("{}", nil)
			p.ok(p.begin(), "{}")
			p.ok(p.next("turn/start"), `{"turn":{"id":"mine","status":"inProgress"}}`)
			if mode == "late" {
				// Same 15s lease plus 2s reaper tick as TestS4R20AcceptedLease.
				time.Sleep(18 * time.Second)
				row := p.inspect().Detail.Row
				if len(p.r.LiveTurnIDs("n")) != 1 || row.ActionMask&uint32(model.ActionDispatchNow) != 0 || p.selectStandard19(false) == nil {
					t.Fatal("missing live lease exclusion")
				}
			}
			p.note("started", "mine")
			p.r.handleNotification("item/completed", json.RawMessage(`{"threadId":"n","turnId":"mine","item":{"id":"p","type":"userMessage","text":"send"}}`))
			p.note("completed", "mine")
			p.waitEnd(w.Sub)
			ar := p.inspect()
			q, e := p.db.LoadQueueState("s")
			p.check(e)
			for _, it := range ar.Snapshot.Items {
				t.Logf("id=%s provider=%s text=%q turn=%s", it.ItemID, it.ProviderItemID, it.Text, it.TurnID)
			}
			t.Logf("paused=%v queue=%d confirm=%v", q.Paused, len(q.Items), len(q.Items) > 0 && q.Items[0].State == model.QueueItemStateNeedsConfirm)
			if len(ar.Snapshot.Items) != 1 || ar.Snapshot.Items[0].ProviderItemID != "p" || q.Paused || len(q.Items) > 0 {
				t.Error("exact late start, input and completion still leave an uncertain send")
			}
		})
	}
}

func TestS4R21QueuedOtherBusy(t *testing.T) {
	for _, mode := range []string{"unrelated", "matching-control", "quiet-control", "rpc-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			_, _, e := p.k.SetQueuePaused("s", true, "manual")
			p.check(e)
			out, e := p.k.SubmitInput(t.Context(), kernel.SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeEnqueue, Text: "send me"})
			p.check(e)
			_, _, _, _, e = p.k.FlushQueueItem(t.Context(), "s", out.QueueItemID, model.SubmitInputModeDispatchNow)
			p.check(e)
			p.ok(p.next("thread/resume"), "{}")
			p.ok(p.next("turn/start"), `{"turn":{"id":"mine","status":"queued"}}`)
			until := time.Now().Add(2 * time.Second)
			for {
				p.r.mu.Lock()
				done := len(p.r.turnOwners["n"].sends) == 0
				p.r.mu.Unlock()
				if done {
					break
				}
				if time.Now().After(until) {
					t.Fatal("no start response")
				}
				time.Sleep(time.Millisecond)
			}
			time.Sleep(4 * time.Millisecond)
			before, e := p.db.LoadQueueState("s")
			p.check(e)
			if len(before.Items) != 1 {
				t.Fatal("missing dispatch")
			}
			switch mode {
			case "unrelated":
				write(strings.ReplaceAll(s4r20Start, "mine", "other"))
			case "matching-control":
				write(s4r20Start)
			case "rpc-control":
				p.note("started", "other")
			}
			p.r.rolloutPollOnce()
			after, e := p.db.LoadQueueState("s")
			p.check(e)
			p.r.disconnect(p.r.rpc, true)
			final, e := p.db.LoadQueueState("s")
			p.check(e)
			t.Logf("durable rows before=%d after=%d after loss=%d", len(before.Items), len(after.Items), len(final.Items))
			if mode == "matching-control" {
				if len(after.Items) != 0 {
					t.Fatal("matching start did not settle send")
				}
				return
			}
			if len(after.Items) != 1 || len(final.Items) != 1 || final.Items[0].State != model.QueueItemStateNeedsConfirm {
				t.Error("a foreign turn acknowledged an unconfirmed queued message")
			}
		})
	}
}

// Replace the two stdio endpoints only. Keep the same singleton, source,
// registry and kernel. The fixture's automatic refresh supplies no windows.
func TestS4R21ReconnectPush(t *testing.T) {
	for _, mode := range []string{"old-reader", "changed-selection-control", "fresh-reader-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.note("started", "blocked")
			p.r.handleNotification("turn/completed", json.RawMessage(`{"threadId":"n","turn":{"id":"blocked","status":"failed","error":{"message":"quota exceeded"}}}`))
			before, e := p.db.LoadQueueState("s")
			p.check(e)
			if !before.QuotaBlocked || !before.PausedForQuota {
				t.Fatal("missing durable pause")
			}
			time.Sleep(4 * time.Millisecond)
			set := func(on bool) {
				state, e := p.db.ListDataSources(AgentID)
				p.check(e)
				_, e = p.k.SetDataSources(t.Context(), AgentID, state.ConfigRev, []model.SourceSelection{{SourceID: p.src, SessionsEnabled: on}}, nil, nil)
				p.check(e)
			}
			push := func() {
				p.r.handleNotification("account/rateLimits/updated", json.RawMessage(`{"rateLimits":{"primary":{"usedPercent":18,"windowDurationMins":300}}}`))
			}
			reached, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
			p.r.mu.Lock()
			old, sink, prior := p.r.rpc, p.r.sink, p.r.authGen
			p.r.sink = func(f model.Fact) {
				if _, ok := f.(model.FactQuotaUpdated); ok {
					close(reached)
					<-release
				}
				sink(f)
			}
			p.r.mu.Unlock()
			if mode != "fresh-reader-control" {
				go func() { defer close(done); push() }()
				<-reached
			}
			p.r.disconnect(old, true)
			p.check(old.Close())
			if mode == "changed-selection-control" {
				set(false)
				set(true)
			}
			requests, stdin := io.Pipe()
			stdout, replies := io.Pipe()
			defer requests.Close()
			defer replies.Close()
			p.r.mu.Lock()
			p.r.rpcGen++
			p.r.authGen++
			p.r.sink = sink
			p.r.rpc = NewRPCClientFromStreams(stdin, stdout, p.r.handleNotification, nil)
			p.r.mu.Unlock()
			time.Sleep(3 * time.Millisecond)
			p.r.handleNotification("account/updated", json.RawMessage("{}"))
			_, _, e = p.k.RefreshAgentQuota(t.Context(), AgentID)
			p.check(e)
			curr := p.r.currentAuthGen()
			if curr <= prior {
				t.Fatal("no generation advance")
			}
			if mode == "fresh-reader-control" {
				push()
			} else {
				close(release)
				<-done
			}
			rows, e := p.db.ListEligibleQuotaSamples(AgentID)
			p.check(e)
			q, e := p.db.LoadQueueState("s")
			p.check(e)
			t.Logf("login generations=%d->%d, samples=%d blocked=%v paused=%v", prior, curr, len(rows), q.QuotaBlocked, q.Paused)
			want := mode != "fresh-reader-control"
			if q.QuotaBlocked != want || q.Paused != want || (len(rows) == 0) != want {
				t.Error("previous connection supplied evidence after desktop change")
			}
		})
	}
}

func TestS4R21RolloutHandoff(t *testing.T) {
	for _, mode := range []string{"same-poll", "complete-both", "split-control", "rpc-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			write := s4r20File(p)
			write(s4r20Start)
			p.r.rolloutPollOnce()
			if p.inspect().Detail.Row.Phase != model.SessionPhaseRunning {
				t.Fatal("did not observe first start")
			}
			closed := s4r20Start + s4r20End
			if mode == "split-control" {
				write(closed)
				p.r.rolloutPollOnce()
			}
			next := closed + strings.ReplaceAll(s4r20Start, "mine", "second")
			if mode == "rpc-control" {
				p.note("started", "mine")
				p.note("completed", "mine")
			}
			if mode != "complete-both" {
				write(next)
				p.r.rolloutPollOnce()
			}
			write(next + strings.ReplaceAll(s4r20End, "mine", "second"))
			p.r.rolloutPollOnce()
			p.r.rolloutPollOnce()
			row := p.inspect().Detail.Row
			e := p.selectStandard19(false)
			t.Logf("phase=%v actions=%v withdraw=%v", row.Phase, row.ActionMask, e)
			if e != nil || row.Phase != model.SessionPhaseIdle {
				t.Error("both desktop turns ended, session remains busy")
			}
		})
	}
}

func TestS4R21ReselectQuestion(t *testing.T) {
	for _, mode := range []string{"question-before-enable", "after-enable-control", "end-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.check(p.selectStandard19(false))
			p.note("started", "next")
			if mode == "after-enable-control" {
				p.check(p.selectStandard19(true))
			}
			p.r.handleServerRequest(0, json.RawMessage("75"), "item/tool/requestUserInput", json.RawMessage(`{"threadId":"n","turnId":"next","itemId":"i","questions":[{"id":"q","question":"Go?"}]}`))
			if mode == "end-control" {
				p.note("completed", "next")
			}
			if mode != "after-enable-control" {
				p.check(p.selectStandard19(true))
			}
			ar := p.hydrate("{}", nil)
			p.r.mu.Lock()
			live := len(p.r.pendingInputs)
			var id string
			for _, v := range p.r.pendingInputs {
				id = v.input.RequestID
			}
			p.r.mu.Unlock()
			n := len(ar.Detail.PendingInputs)
			t.Logf("phase=%v live=%d visible=%d", ar.Detail.Row.Phase, live, n)
			if mode == "end-control" {
				if n+live != 0 {
					t.Fatal("expired input survived")
				}
				return
			}
			if live != 1 {
				t.Fatal("no live question")
			}
			if n != 1 || ar.Detail.PendingInputs[0].RequestID != id || ar.Detail.Row.Phase != model.SessionPhaseWaitingInput {
				t.Fatal("still-live input invisible after enable")
			}
			result := make(chan error, 1)
			go func() { _, _, err := p.k.RespondInput(t.Context(), "s", id, "yes"); result <- err }()
			reply := p.next("")
			p.check(<-result)
			if string(reply.ID) != "75" || !strings.Contains(string(reply.Result), `"yes"`) || len(p.inspect().Detail.PendingInputs) != 0 {
				t.Fatalf("unexpected reply %+v", reply)
			}
			p.note("completed", "next")
		})
	}
}

func TestS4R21ReplayOrphanEnd(t *testing.T) {
	for _, mode := range []string{"missing-start", "known-start-control", "keyed-control", "no-replay-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			if mode == "known-start-control" {
				p.note("started", "old")
			}
			p.note("completed", "old")
			if mode == "keyed-control" {
				p.ask("next")
			} else {
				p.ask("")
			}
			id := p.inspect().Detail.PendingInputs[0].RequestID
			if mode != "no-replay-control" {
				p.note("completed", "old")
			}
			p.note("started", "next")
			p.r.mu.Lock()
			live := len(p.r.pendingInputs)
			p.r.mu.Unlock()
			n := len(p.inspect().Detail.PendingInputs)
			t.Logf("driver=%d visible=%d", live, n)
			if n != 1 || live != 1 {
				_, _, e := p.k.RespondInput(t.Context(), "s", id, "yes")
				t.Errorf("duplicate earlier completion retired newer question: %v", e)
			}
			p.note("completed", "next")
		})
	}
}
