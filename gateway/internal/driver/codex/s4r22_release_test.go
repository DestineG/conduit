package codex

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/agent"
	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/kernel"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/projection"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestS4R22LiveApproval(t *testing.T) {
	for _, mode := range []string{"before-enable", "after-enable-control", "ended-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.r.driver.cfg.ApprovalTimeout = 5 * time.Minute
			p.check(p.selectStandard19(false))
			p.note("started", "mine")
			if mode == "after-enable-control" {
				p.check(p.selectStandard19(true))
			}
			p.r.handleServerRequest(0, json.RawMessage("78"), "item/fileChange/requestApproval", json.RawMessage(`{"threadId":"n","turnId":"mine","itemId":"i","reason":"Apply change?"}`))
			if mode == "ended-control" {
				p.note("completed", "mine")
			}
			if mode != "after-enable-control" {
				p.check(p.selectStandard19(true))
			}
			ar := p.hydrate("{}", nil)
			p.r.mu.Lock()
			live := len(p.r.pendingApprovals)
			var id string
			for k := range p.r.pendingApprovals {
				id = k
			}
			p.r.mu.Unlock()
			n := len(ar.Snapshot.PendingApprovals)
			t.Logf("live=%d visible=%d phase=%v", live, n, ar.Detail.Row.Phase)
			if mode == "ended-control" {
				if live+n != 0 {
					t.Error("ended approval restored")
				}
				return
			}
			if live != 1 {
				t.Fatal("expected a pending provider approval")
			}
			dec := model.ApprovalDecision{SessionID: "s", ApprovalID: id, ExpectedVersion: 1, Action: model.ApprovalActionReject}
			if n != 1 || ar.Snapshot.PendingApprovals[0].ApprovalID != id || ar.Detail.Row.Phase != model.SessionPhaseWaitingApproval {
				_, _, _, e := p.k.DecideApproval(t.Context(), dec, "phone")
				t.Errorf("live approval unreachable after re-enable, decision: %v", e)
			} else {
				done := make(chan error, 1)
				go func() { _, _, _, e := p.k.DecideApproval(t.Context(), dec, "phone"); done <- e }()
				reply := p.next("")
				p.check(<-done)
				if string(reply.ID) != "78" {
					t.Error("wrong request")
				}
			}
			p.note("completed", "mine")
		})
	}
}

// Disconnect can emit its loss after releasing Runtime.mu. The replacement
// turn/started path uses that mutex, without taking inputMu.
func TestS4R22LossAfterReconnect(t *testing.T) {
	for _, mode := range []string{"delayed-loss", "loss-first-control", "new-ended-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			p.note("started", "old")
			arrived, resume, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
			p.r.mu.Lock()
			old, sink := p.r.rpc, p.r.sink
			p.r.sink = func(f model.Fact) {
				if _, ok := f.(model.FactRuntimeLost); ok {
					close(arrived)
					<-resume
				}
				sink(f)
			}
			p.r.mu.Unlock()
			go func() { defer close(done); p.r.disconnect(old, true) }()
			<-arrived
			if mode == "loss-first-control" {
				close(resume)
				<-done
			}
			p.check(old.Close())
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
			p.note("started", "new")
			if mode != "loss-first-control" {
				close(resume)
				<-done
			}
			if mode == "new-ended-control" {
				p.note("completed", "new")
			}
			ids := p.r.LiveTurnIDs("n")
			row := p.inspect().Detail.Row
			e := p.selectStandard19(false)
			t.Logf("provider live=%v phase=%v mask=%d withdrawal=%v", ids, row.Phase, row.ActionMask, e)
			if mode == "new-ended-control" {
				if len(ids) != 0 || e != nil || row.Phase != model.SessionPhaseIdle {
					t.Error("expected idle")
				}
				return
			}
			if len(ids) != 1 || ids[0] != "new" {
				t.Fatal("replacement not active")
			}
			if e == nil || row.Phase != model.SessionPhaseRunning {
				t.Error("previous loss cleared current live work")
			}
			p.note("completed", "new")
		})
	}
}

func TestS4R22InterruptedEnd(t *testing.T) {
	for _, mode := range []string{"other-rpc", "disconnect", "early-control", "late-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			write := s4r20File(p)
			write(s4r20Start)
			p.r.rolloutPollOnce()
			if p.inspect().Detail.Row.Phase != model.SessionPhaseRunning {
				t.Fatal("no start")
			}
			write(s4r20Start + s4r20Text + s4r20End)
			turn := func() { p.note("started", "next"); p.note("completed", "next") }
			if mode == "early-control" {
				turn()
			}
			arrived, resume, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
			p.r.mu.Lock()
			old, sink := p.r.rpc, p.r.sink
			p.r.sink = func(f model.Fact) {
				sink(f)
				if _, ok := f.(model.FactUsageObserved); ok {
					close(arrived)
					<-resume
				}
			}
			p.r.mu.Unlock()
			go func() { defer close(done); p.r.rolloutPollOnce() }()
			<-arrived
			if mode == "other-rpc" {
				turn()
			}
			if mode == "disconnect" {
				p.r.disconnect(old, true)
			}
			close(resume)
			<-done
			p.r.mu.Lock()
			p.r.sink = sink
			p.r.mu.Unlock()
			if mode == "late-control" {
				turn()
			}
			s4r20Count(p)
			row := p.inspect().Detail.Row
			e := p.selectStandard19(false)
			t.Logf("live=%v phase=%v mask=%d withdrawal=%v", p.r.LiveTurnIDs("n"), row.Phase, row.ActionMask, e)
			if e != nil || row.Phase != model.SessionPhaseIdle {
				t.Error("the cursor consumed the only end, still busy")
			}
		})
	}
}

func TestS4R22FileEndThenQuestion(t *testing.T) {
	for _, mode := range []string{"delayed-rpc-end", "known-end-control", "keyed-control", "no-replay-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			write(s4r20Start + s4r20End)
			p.r.rolloutPollOnce()
			if p.inspect().Detail.Row.Phase != model.SessionPhaseIdle {
				t.Fatal("older turn not ended")
			}
			if mode == "known-end-control" {
				p.note("completed", "mine")
			}
			// The file already names the new active turn when the unkeyed question arrives.
			write(s4r20Start + s4r20End + strings.ReplaceAll(s4r20Start, "mine", "next"))
			p.r.rolloutPollOnce()
			if p.inspect().Detail.Row.Phase != model.SessionPhaseRunning {
				t.Fatal("next not observed")
			}
			if mode == "keyed-control" {
				p.ask("next")
			} else {
				p.ask("")
			}
			id := p.inspect().Detail.PendingInputs[0].RequestID
			if mode != "no-replay-control" {
				p.note("completed", "mine")
			}
			p.note("started", "next")
			p.r.mu.Lock()
			n := len(p.r.pendingInputs)
			p.r.mu.Unlock()
			visible := len(p.inspect().Detail.PendingInputs)
			t.Logf("live=%d visible=%d", n, visible)
			if n != 1 || visible != 1 {
				_, _, e := p.k.RespondInput(t.Context(), "s", id, "yes")
				t.Errorf("late completion after file end retired a newer input, answer: %v", e)
			}
			p.note("completed", "next")
		})
	}
}

// The same unkeyed desktop shape as TestTailRolloutFromOffsetEventsItemsAndPartialLine.
// Its prompt and start predate the queued instruction. Only the reply is newer.
func TestS4R22QueuedOldAnswer(t *testing.T) {
	for _, mode := range []string{"answer", "answer-and-end", "other-key-control", "no-answer-control", "matching-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			old := time.Now().Add(-time.Minute).UTC().Format(time.RFC3339Nano)
			stamp := func(s, at string) string {
				return strings.Replace(s, `{"type":`, fmt.Sprintf(`{"timestamp":%q,"type":`, at), 1)
			}
			start := strings.Replace(s4r20Start, `,"turn_id":"mine"`, "", 1)
			end := strings.Replace(s4r20End, `,"turn_id":"mine"`, "", 1)
			if mode == "other-key-control" {
				start = strings.ReplaceAll(s4r20Start, "mine", "other")
			}
			prev := stamp(start, old) + stamp(strings.Replace(s4r22Prompt, "send", "different desktop task", 1), old)
			write(prev)
			_, _, e := p.k.SetQueuePaused("s", true, "manual")
			p.check(e)
			out, e := p.k.SubmitInput(t.Context(), kernel.SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeEnqueue, Text: "new instruction"})
			p.check(e)
			_, _, _, _, e = p.k.FlushQueueItem(t.Context(), "s", out.QueueItemID, model.SubmitInputModeDispatchNow)
			p.check(e)
			p.ok(p.next("thread/resume"), "{}")
			p.ok(p.next("turn/start"), `{"turn":{"id":"mine","status":"queued"}}`)
			until := time.Now().Add(2 * time.Second)
			for {
				xs := p.inspect().Snapshot.Items
				if len(xs) == 1 && xs[0].TurnID == "mine" {
					break
				}
				if time.Now().After(until) {
					t.Fatal("queued reply not installed")
				}
				time.Sleep(time.Millisecond)
			}
			time.Sleep(3 * time.Millisecond)
			now := time.Now().UTC().Format(time.RFC3339Nano)
			switch mode {
			case "matching-control":
				write(prev + stamp(end, old) + stamp(s4r20Start, now))
			case "answer-and-end":
				write(prev + stamp(s4r20Text, now) + stamp(end, now))
			case "no-answer-control":
				write(prev + stamp(end, now))
			default:
				write(prev + stamp(s4r20Text, now))
			}
			q, e := p.db.LoadQueueState("s")
			p.check(e)
			if len(q.Items) != 1 {
				t.Fatal("missing original item")
			}
			p.r.rolloutPollOnce()
			q, e = p.db.LoadQueueState("s")
			p.check(e)
			p.r.disconnect(p.r.rpc, true)
			final, e := p.db.LoadQueueState("s")
			p.check(e)
			t.Logf("after old output=%d after loss=%d", len(q.Items), len(final.Items))
			if mode == "matching-control" {
				if len(q.Items) != 0 {
					t.Error("no settlement")
				}
				return
			}
			if len(q.Items) != 1 || len(final.Items) != 1 || final.Items[0].State != model.QueueItemStateNeedsConfirm {
				t.Error("old desktop reply acknowledged an unrelated queued input")
			}
		})
	}
}

func TestS4R22FirstSendDuringPoll(t *testing.T) {
	for _, mode := range []string{"first-send", "prior-send-control", "after-poll-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			turn := 0
			send := func() {
				turn++
				id := fmt.Sprintf("second%d", turn)
				w := p.inspect()
				p.ok(p.begin(), "{}")
				req := p.next("turn/start")
				p.note("started", id)
				p.note("completed", id)
				p.ok(req, fmt.Sprintf(`{"turn":{"id":%q}}`, id))
				p.waitEnd(w.Sub)
			}
			if mode == "prior-send-control" {
				send()
			}
			p.note("started", "mine")
			p.note("completed", "mine")
			write(s4r20Start + s4r20Text + s4r20End)
			reached, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
			p.r.mu.Lock()
			sink := p.r.sink
			before := p.r.threadToSession["n"]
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
			if mode != "after-poll-control" {
				send()
			}
			close(release)
			<-done
			p.r.mu.Lock()
			p.r.sink = sink
			p.r.mu.Unlock()
			if mode == "after-poll-control" {
				send()
			}
			p.r.mu.Lock()
			after := p.r.threadToSession["n"]
			p.r.mu.Unlock()
			t.Logf("thread mapping %q to %q", before, after)
			s4r20Count(p)
		})
	}
}

func TestS4R22KnownSendLoss(t *testing.T) {
	for _, mode := range []string{"accepted", "queued", "start-before-loss-control", "unrelated-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			p.ok(p.begin(), "{}")
			status := "inProgress"
			if mode == "queued" {
				status = "queued"
			}
			p.ok(p.next("turn/start"), fmt.Sprintf(`{"turn":{"id":"mine","status":%q}}`, status))
			until := time.Now().Add(2 * time.Second)
			for {
				xs := p.inspect().Snapshot.Items
				if len(xs) == 1 && xs[0].TurnID == "mine" {
					break
				}
				if time.Now().After(until) {
					t.Fatal("start reply not installed")
				}
				time.Sleep(time.Millisecond)
			}
			if mode == "start-before-loss-control" {
				p.note("started", "mine")
			}
			p.r.disconnect(p.r.rpc, true)
			prompt := strings.Replace(s4r22Prompt, `"role"`, `"id":"p","role"`, 1)
			data := s4r20Start + prompt + s4r20Text + s4r20End
			if mode == "unrelated-control" {
				data = strings.ReplaceAll(data, "mine", "different")
			}
			write(data)
			p.r.rolloutPollOnce()
			p.r.rolloutPollOnce()
			snap := p.inspect().Snapshot
			linked, answers := 0, 0
			for _, it := range snap.Items {
				if it.TurnID == "mine" && it.ProviderItemID == "p" && it.Text == "send" {
					linked++
				}
				if it.Text == "the answer" {
					answers++
				}
			}
			q, e := p.db.LoadQueueState("s")
			p.check(e)
			t.Logf("linked=%d answers=%d phase=%v queue=%d paused=%v needs-confirm=%v", linked, answers, snap.Detail.Row.Phase, len(q.Items), q.Paused, len(q.Items) > 0 && q.Items[0].State == model.QueueItemStateNeedsConfirm)
			if answers != 1 {
				t.Fatal("rollout not recovered")
			}
			if mode == "unrelated-control" {
				if len(q.Items) != 1 || linked > 0 {
					t.Error("foreign confirmation")
				}
				return
			}
			if linked != 1 {
				t.Fatal("missing prompt identity")
			}
			if len(q.Items) != 0 {
				t.Error("recovered exact prompt and answer still offer resend")
			}
		})
	}
}

// Use the permanent RPC fixture with a barrier between the production
// quota parser returning a healthy read and its acceptance in the service.
// Other refreshes still supply no windows, as in the permanent fixture.
type s4r22Read struct{ sampled, release chan struct{} }
type s4r22Key struct{}
type s4r22Driver struct{ s4r17Driver }
type s4r22Runtime struct{ s4r17Runtime }

func (d s4r22Driver) OpenRuntime(_ context.Context, env driver.RuntimeEnv) (driver.Runtime, error) {
	d.rt.env = env
	return s4r22Runtime{s4r17Runtime{d.rt}}, nil
}
func (r s4r22Runtime) RefreshQuota(ctx context.Context) ([]model.QuotaWindow, error) {
	b, ok := ctx.Value(s4r22Key{}).(s4r22Read)
	if !ok {
		return nil, nil
	}
	w, e := r.Runtime.RefreshQuota(ctx)
	close(b.sampled)
	<-b.release
	return w, e
}
func s4r22Peer(t *testing.T) *s4r18Peer {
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
	reg.RegisterDriver(s4r22Driver{s4r17Driver{d, r}})
	p.k = kernel.New(db, nil, nil, reg, proj, nil, nil)
	t.Cleanup(p.k.Close)
	p.check(p.k.LoadSources(t.Context()))
	p.src = reg.Standard(AgentID)
	_, e = reg.AcquireRuntime(t.Context(), p.src)
	p.check(e)
	caps := d.Capabilities()
	p.k.IngestFact(model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: "s", AgentID: AgentID, SourceID: p.src, NativeID: "n"}, Kind: model.SessionKindUser, Capabilities: &caps})
	return p
}

func TestS4R22ReadGeneration(t *testing.T) {
	for _, mode := range []string{"retired-read", "login-callback", "login-delivered-control", "same-connection-control", "no-windows-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r22Peer(t)
			_, _, e := p.k.RefreshAgentQuota(t.Context(), AgentID)
			p.check(e) // throttle automatic post-turn refresh
			p.note("started", "blocked")
			p.r.handleNotification("turn/completed", json.RawMessage(`{"threadId":"n","turn":{"id":"blocked","status":"failed","error":{"message":"quota exceeded"}}}`))
			q, e := p.db.LoadQueueState("s")
			p.check(e)
			if !q.QuotaBlocked || !q.PausedForQuota {
				t.Fatal("missing quota block")
			}
			time.Sleep(4 * time.Millisecond)
			b := s4r22Read{make(chan struct{}), make(chan struct{})}
			done := make(chan error, 1)
			go func() {
				_, _, e := p.k.RefreshAgentQuota(context.WithValue(t.Context(), s4r22Key{}, b), AgentID)
				done <- e
			}()
			req := p.next("account/rateLimits/read")
			resp := `{"rateLimits":{"primary":{"usedPercent":18,"windowDurationMins":300}}}`
			if mode == "no-windows-control" {
				resp = "{}"
			}
			p.ok(req, resp)
			<-b.sampled
			prior := p.r.currentAuthGen()
			reached, release, retired := make(chan struct{}), make(chan struct{}), make(chan struct{})
			login := func() { p.r.handleNotification("account/updated", json.RawMessage("{}")) }
			switch mode {
			case "retired-read":
				old := p.r.rpc
				p.r.disconnect(old, true)
				p.check(old.Close())
			case "login-callback":
				p.r.mu.Lock()
				sink := p.r.sink
				p.r.sink = func(f model.Fact) {
					if _, ok := f.(model.FactAgentHealthChanged); ok {
						close(reached)
						<-release
					}
					sink(f)
				}
				p.r.mu.Unlock()
				go func() { defer close(retired); login() }()
				<-reached
			case "login-delivered-control":
				login()
			}
			close(b.release)
			p.check(<-done)
			if mode == "login-callback" {
				close(release)
				<-retired
			}
			_, _, e = p.k.RefreshAgentQuota(t.Context(), AgentID)
			p.check(e)
			after := p.r.currentAuthGen()
			q, e = p.db.LoadQueueState("s")
			p.check(e)
			samples, e := p.db.ListEligibleQuotaSamples(AgentID)
			p.check(e)
			t.Logf("generation=%d to %d samples=%d blocked=%v paused=%v", prior, after, len(samples), q.QuotaBlocked, q.Paused)
			want := mode != "same-connection-control"
			if q.QuotaBlocked != want || q.Paused != want {
				t.Error("wrong recovery after quota read")
			}
		})
	}
}
