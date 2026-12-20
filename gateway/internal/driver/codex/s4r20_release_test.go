package codex

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R20PromptReplay(t *testing.T) {
	for _, mode := range []string{"unkeyed", "before-start", "keyed-control", "no-replay-control", "start-first-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			p.note("started", "old")
			p.note("completed", "old")
			// The following question did not exist during "old".
			if mode == "start-first-control" {
				p.note("started", "next")
			}
			if mode == "keyed-control" {
				p.ask("next")
			} else {
				p.ask("")
			}
			if mode == "before-start" {
				p.note("completed", "old")
			}
			if mode != "start-first-control" {
				p.note("started", "next")
			}
			id := p.inspect().Detail.PendingInputs[0].RequestID
			if mode != "no-replay-control" {
				p.note("completed", "old")
			}
			p.r.mu.Lock()
			live := p.r.activeRPCTurns["n"]
			count := len(p.r.pendingInputs)
			p.r.mu.Unlock()
			got := len(p.inspect().Detail.PendingInputs)
			t.Logf("next active=%t driver requests=%d kernel requests=%d", live, count, got)
			if !live || count != 1 || got != 1 {
				if count == 0 && got == 0 {
					_, _, err := p.k.RespondInput(t.Context(), "s", id, "yes")
					t.Logf("answer=%v", err)
				}
				t.Error("a repeated end of the previous turn discarded the next question")
			}
			p.note("completed", "next")
			if len(p.inspect().Detail.PendingInputs) > 0 {
				t.Fatal("question survived actual ending")
			}
		})
	}
}

// Test real Codex turn/start acceptance through the production lease reaper.
// A delayed turn/started is not evidence of failure.
func TestS4R20AcceptedLease(t *testing.T) {
	p := s4r18New(t)
	p.check(p.k.Bootstrap(t.Context()))
	p.hydrate("{}", nil)
	p.ok(p.begin(), "{}")
	p.ok(p.next("turn/start"), `{"turn":{"id":"mine","status":"inProgress"}}`)
	// The lifecycle lease lasts 15s and the reaper runs every 2s.
	// The driver must still exclude this native turn after the local timeout.
	time.Sleep(18 * time.Second)
	p.r.mu.Lock()
	active := p.r.activeRPCTurns["n"] && p.r.turnOwners["n"].native["mine"]
	p.r.mu.Unlock()
	if !active {
		t.Fatal("missing accepted native owner")
	}
	ar := p.inspect()
	e := p.selectStandard19(false)
	t.Logf("driver active=%t phase=%v mask=%d queue=%d withdrawal=%v", active, ar.Detail.Row.Phase, ar.Detail.Row.ActionMask, len(ar.Snapshot.Queue.Items), e)
	if e == nil || ar.Detail.Row.ActionMask&uint32(model.ActionDispatchNow) != 0 {
		t.Error("local lease released a still-active Codex turn")
	}
	p.note("completed", "mine")
	if e != nil {
		p.check(p.selectStandard19(false))
	}
}

const s4r20Header = `{"type":"session_meta","payload":{"id":"n","source":"cli"}}
`
const s4r20Start = `{"type":"event_msg","payload":{"type":"task_started","turn_id":"mine"}}
`
const s4r20Text = `{"type":"response_item","payload":{"type":"message","role":"assistant","content":[{"type":"output_text","text":"the answer"}]}}
`
const s4r20End = `{"type":"event_msg","payload":{"type":"task_complete","turn_id":"mine"}}
`

func s4r20File(p *s4r18Peer) func(string) {
	dir := filepath.Join(p.r.homeDir, "sessions")
	p.check(os.Mkdir(dir, 0700))
	return func(data string) {
		p.check(os.WriteFile(filepath.Join(dir, "rollout-n.jsonl"), []byte(s4r20Header+data), 0600))
	}
}
func s4r20Count(p *s4r18Peer) {
	p.r.rolloutPollOnce()
	p.r.rolloutPollOnce()
	n := 0
	for _, x := range p.inspect().Snapshot.Items {
		if x.Text == "the answer" {
			n++
			p.t.Logf("id=%s turn=%s status=%v", x.ItemID, x.TurnID, x.Status)
		}
	}
	p.t.Logf("offset=%d file size=%d answers=%d", p.r.rolloutOffsets["n"], len(s4r20Header+s4r20Start+s4r20Text+s4r20End), n)
	if n != 1 {
		p.t.Errorf("one provider answer yielded %d rows", n)
	}
}
func TestS4R20FirstPoll(t *testing.T) {
	for _, mode := range []string{"send-unidentified", "disconnect-before-discovery", "known-control", "disconnect-after-poll-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			write := s4r20File(p)
			w := p.hydrate("{}", nil)
			if mode == "disconnect-before-discovery" || mode == "disconnect-after-poll-control" {
				p.note("started", "mine")
				write(s4r20Start + s4r20Text + s4r20End)
				if mode == "disconnect-after-poll-control" {
					p.r.rolloutPollOnce()
				}
				p.r.disconnect(p.r.rpc, true)
			} else {
				p.ok(p.begin(), "{}")
				send := p.next("turn/start")
				if mode == "known-control" {
					p.note("started", "mine")
				}
				write(s4r20Start + s4r20Text)
				p.r.rolloutPollOnce()
				if mode == "send-unidentified" {
					p.note("started", "mine")
				}
				write(s4r20Start + s4r20Text + s4r20End)
				p.note("completed", "mine")
				p.ok(send, `{"turn":{"id":"mine"}}`)
				p.waitEnd(w.Sub)
			}
			s4r20Count(p)
		})
	}
}

func TestS4R20ReadAndRollout(t *testing.T) {
	for _, mode := range []string{"read-then-poll", "poll-then-read", "notification-control", "read-empty-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			p.note("started", "mine")
			if mode == "notification-control" {
				p.r.handleNotification("item/completed", json.RawMessage(`{"threadId":"n","turnId":"mine","item":{"id":"a","type":"agentMessage","text":"the answer"}}`))
			}
			write(s4r20Start + s4r20Text + s4r20End)
			p.note("completed", "mine")
			if mode == "poll-then-read" {
				p.r.rolloutPollOnce()
			}
			history := `{"thread":{"turns":[{"id":"mine","items":[{"id":"a","type":"agentMessage","text":"the answer"}]}]}}`
			if mode == "read-empty-control" {
				history = "{}"
			}
			p.hydrate(history, nil)
			s4r20Count(p)
		})
	}
}

func TestS4R20RolloutBeforeStart(t *testing.T) {
	for _, mode := range []string{"poll-first", "rpc-first-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			write := s4r20File(p)
			write(s4r20Start)
			if mode == "poll-first" {
				p.r.rolloutPollOnce()
			}
			p.note("started", "mine")
			if mode == "rpc-first-control" {
				p.r.rolloutPollOnce()
			}
			write(s4r20Start + s4r20End)
			p.note("completed", "mine")
			p.r.rolloutPollOnce()
			p.r.mu.Lock()
			active := p.r.activeRPCTurns["n"]
			p.r.mu.Unlock()
			row := p.inspect().Detail.Row
			err := p.selectStandard19(false)
			t.Logf("driver busy=%v phase=%v mask=%d withdrawal=%v", active, row.Phase, row.ActionMask, err)
			if active || row.Phase != model.SessionPhaseIdle || err != nil {
				t.Error("closed turn still blocks session")
			}
		})
	}
}

func TestS4R20QuotaPushAcrossSelection(t *testing.T) {
	for _, mode := range []string{"disabled-capture", "pre-withdrawal-capture", "off-control", "fresh-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			set := func(on bool) {
				state, e := p.db.ListDataSources(AgentID)
				p.check(e)
				_, e = p.k.SetDataSources(t.Context(), AgentID, state.ConfigRev, []model.SourceSelection{{SourceID: p.src, SessionsEnabled: on}}, nil, nil)
				p.check(e)
			}
			p.note("started", "blocked")
			p.r.handleNotification("turn/completed", json.RawMessage(`{"threadId":"n","turn":{"id":"blocked","status":"failed","error":{"message":"quota exceeded"}}}`))
			before, e := p.db.LoadQueueState("s")
			p.check(e)
			if !before.QuotaBlocked || !before.PausedForQuota {
				t.Fatal("missing quota block")
			}
			if mode != "pre-withdrawal-capture" {
				set(false)
			}
			time.Sleep(5 * time.Millisecond)
			if mode == "fresh-control" {
				set(true)
			}
			// Pause at the callback boundary after the driver has sampled.
			p.r.mu.Lock()
			sink := p.r.sink
			reached, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
			p.r.sink = func(f model.Fact) {
				if _, ok := f.(model.FactQuotaUpdated); ok {
					close(reached)
					<-release
				}
				sink(f)
			}
			p.r.mu.Unlock()
			go func() {
				defer close(done)
				p.r.handleNotification("account/rateLimits/updated", json.RawMessage(`{"rateLimits":{"primary":{"usedPercent":18,"windowDurationMins":300}}}`))
			}()
			select {
			case <-reached:
			case <-done:
				if mode != "disabled-capture" && mode != "off-control" {
					t.Fatal("missing push")
				}
				if mode == "disabled-capture" {
					set(true)
				}
				after, e := p.db.LoadQueueState("s")
				p.check(e)
				samples, e := p.db.ListEligibleQuotaSamples(AgentID)
				p.check(e)
				if !after.QuotaBlocked || !after.PausedForQuota || len(samples) != 0 {
					t.Fatal("disabled observation admitted")
				}
				return
			case <-time.After(2 * time.Second):
				t.Fatal("missing callback")
			}
			if mode == "pre-withdrawal-capture" {
				set(false)
			}
			if mode == "disabled-capture" || mode == "pre-withdrawal-capture" {
				time.Sleep(3 * time.Millisecond)
				set(true)
			}
			close(release)
			<-done
			samples, e := p.db.ListEligibleQuotaSamples(AgentID)
			p.check(e)
			after, e := p.db.LoadQueueState("s")
			p.check(e)
			t.Logf("desktop samples persisted=%d quota-blocked=%v paused=%v", len(samples), after.QuotaBlocked, after.Paused)
			if after.QuotaBlocked == (mode == "fresh-control") {
				t.Error("wrong recovery across selection")
			}
			if (len(samples) > 0) != (mode == "fresh-control") {
				t.Error("push crossed the deselection boundary")
			}
		})
	}
}

func TestS4R20ReselectLive(t *testing.T) {
	for _, mode := range []string{"start-while-usage-only", "start-after-enable-control", "completed-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.check(p.selectStandard19(false))
			if mode != "start-after-enable-control" {
				p.note("started", "desktop")
			}
			p.check(p.selectStandard19(true))
			if mode == "start-after-enable-control" {
				p.note("started", "desktop")
			}
			if mode == "completed-control" {
				p.note("completed", "desktop")
			}
			row := p.hydrate("{}", nil).Detail.Row
			p.r.mu.Lock()
			busy := p.r.activeRPCTurns["n"]
			p.r.mu.Unlock()
			e := p.selectStandard19(false)
			t.Logf("driver active=%v phase=%v mask=%d withdrawal=%v", busy, row.Phase, row.ActionMask, e)
			if busy && (e == nil || row.ActionMask&uint32(model.ActionDispatchNow) != 0) {
				t.Errorf("actor disregards still-live native work")
			}
			if !busy && e != nil {
				t.Fatal(e)
			}
		})
	}
}

func TestS4R20StreamHistoryStatus(t *testing.T) {
	for _, mode := range []string{"running-reselect", "running-lost", "running-control", "completed-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.r.handleNotification("item/started", json.RawMessage(`{"threadId":"n","turnId":"t","item":{"id":"a","type":"agentMessage","text":"prefix"}}`))
			p.r.handleNotification("item/agentMessage/delta", json.RawMessage(`{"threadId":"n","turnId":"t","itemId":"a","delta":" retained"}`))
			if mode == "running-reselect" || mode == "completed-control" {
				p.check(p.selectStandard19(false))
				p.check(p.selectStandard19(true))
			}
			if mode == "running-lost" {
				p.k.IngestFact(model.FactRuntimeLost{FactMeta: model.FactMeta{AgentID: AgentID, SourceID: p.src, TsMs: time.Now().UnixMilli()}})
			}
			// Explicitly older provider payload. Nothing besides fetch time is newer.
			time.Sleep(3 * time.Millisecond)
			resp := `{"thread":{"turns":[{"id":"t","status":"inProgress","items":[{"id":"a","type":"agentMessage","text":"prefix"}]}]}}`
			want, status := "prefix retained", model.ItemStatusInProgress
			if mode == "completed-control" {
				resp = `{"thread":{"turns":[{"id":"t","status":"completed","items":[{"id":"a","type":"agentMessage","text":"prefix retained final"}]}]}}`
				want, status = "prefix retained final", model.ItemStatusCompleted
			}
			ar := p.hydrate(resp, nil)
			rows := ar.Snapshot.Items
			if len(rows) != 1 {
				t.Fatal(len(rows))
			}
			t.Logf("head=%d text=%q status=%d", ar.HeadSeq, rows[0].Text, rows[0].Status)
			if rows[0].Text != want || rows[0].Status != status {
				disk, e := p.db.GetSessionSnapshot("s")
				p.check(e)
				t.Errorf("nonterminal history truncated journal and persisted result=%q status=%v", disk.Items[0].Text, disk.Items[0].Status)
			}
		})
	}
}

func TestS4R20AcceptanceControls(t *testing.T) {
	for _, mode := range []string{"queued", "early-end", "active", "lost"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			done := make(chan error, 1)
			go func() {
				_, err := p.r.SendTurn(t.Context(), driver.SendTurnReq{NativeID: "n", SessionID: "s", TurnID: "local", Text: "hello"})
				done <- err
			}()
			p.ok(p.next("thread/resume"), "{}")
			call := p.next("turn/start")
			if mode == "early-end" {
				p.note("completed", "mine")
			}
			status := "inProgress"
			if mode == "queued" {
				status = "queued"
			}
			p.ok(call, `{"turn":{"id":"mine","status":"`+status+`"}}`)
			p.check(<-done)
			if mode == "lost" {
				p.r.disconnect(p.r.rpc, true)
			}
			ids := p.r.LiveTurnIDs("n")
			if mode == "active" {
				if len(ids) != 1 || ids[0] != "mine" {
					t.Fatal(ids)
				}
				p.note("completed", "mine")
			} else if len(ids) > 0 {
				t.Fatal(ids)
			}
		})
	}
}

func TestS4R20RepeatedAnswers(t *testing.T) {
	for _, mode := range []string{"poll-first", "read-first"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			p.note("started", "mine")
			write(s4r20Start + s4r20Text + s4r20Text + s4r20End)
			p.note("completed", "mine")
			if mode == "poll-first" {
				p.r.rolloutPollOnce()
			}
			p.hydrate(`{"thread":{"turns":[{"id":"mine","items":[{"id":"a","type":"agentMessage","text":"the answer"},{"id":"b","type":"agentMessage","text":"the answer"}]}]}}`, nil)
			p.r.rolloutPollOnce()
			rows := p.inspect().Snapshot.Items
			if len(rows) != 2 || rows[0].ItemID == rows[1].ItemID {
				t.Fatalf("lost or duplicated occurrence: %+v", rows)
			}
		})
	}
}
