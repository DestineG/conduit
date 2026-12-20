package codex

import (
	"context"
	"encoding/json"
	"io"
	"runtime"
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

// Suspend either registry publication after callback installation or a
// successful real SendTurn immediately before the kernel handles its reply.
type s4r23Barrier struct {
	startup       bool
	here, release chan struct{}
}
type s4r23Adapter struct {
	s4r17Driver
	b s4r23Barrier
}
type s4r23Runtime struct {
	s4r17Runtime
	b s4r23Barrier
}

func (d s4r23Adapter) OpenRuntime(_ context.Context, env driver.RuntimeEnv) (driver.Runtime, error) {
	d.rt.env = env
	return s4r23Runtime{s4r17Runtime{d.rt}, d.b}, nil
}

func (r s4r23Runtime) Start(ctx context.Context, sink driver.FactSink) error {
	e := r.s4r17Runtime.Start(ctx, sink)
	if r.b.startup {
		close(r.b.here)
		<-r.b.release
	}
	return e
}

func (r s4r23Runtime) SendTurn(ctx context.Context, req driver.SendTurnReq) (string, error) {
	id, e := r.Runtime.SendTurn(ctx, req)
	if e == nil && id == "mine" && !r.b.startup {
		close(r.b.here)
		<-r.b.release
	}
	return id, e
}

func s4r23Peer(t *testing.T, startup bool) (*s4r18Peer, s4r23Barrier) {
	b := s4r23Barrier{startup, make(chan struct{}), make(chan struct{})}
	req, stdin := io.Pipe()
	stdout, reply := io.Pipe()
	t.Cleanup(func() { req.Close(); reply.Close() })
	d := &Driver{home: t.TempDir()}
	d.cfg.ApprovalTimeout = 5 * time.Minute
	r := &Runtime{driver: d, homeDir: d.home, threadToSession: map[string]string{}, threadModels: map[string]string{}, rolloutOffsets: map[string]int64{}}
	r.rpc = NewRPCClientFromStreams(stdin, stdout, r.handleNotification, nil)
	p := &s4r18Peer{t: t, r: r, dec: json.NewDecoder(req), enc: json.NewEncoder(reply)}
	db, e := store.Open(":memory:")
	p.check(e)
	p.db = db
	t.Cleanup(func() { db.Close() })
	proj, e := projection.NewEngine(db, 10*time.Millisecond)
	p.check(e)
	reg := agent.New(t.TempDir(), func(f model.Fact) { p.k.IngestFact(f) })
	reg.RegisterDriver(s4r23Adapter{s4r17Driver{d, r}, b})
	p.k = kernel.New(db, nil, nil, reg, proj, nil, nil)
	d.cfg.SessionsEnabled = func() bool { return p.k.StandardEnabled(AgentID) }
	t.Cleanup(p.k.Close)
	t.Cleanup(func() {
		select {
		case <-b.release:
		default:
			close(b.release)
		}
	})
	p.check(p.k.LoadSources(t.Context()))
	p.src = reg.Standard(AgentID)
	caps := d.Capabilities()
	p.k.IngestFact(model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: "s", AgentID: AgentID, SourceID: p.src, NativeID: "n"}, Kind: model.SessionKindUser, Capabilities: &caps})
	return p, b
}

func TestS4R23StartingRuntime(t *testing.T) {
	for _, mode := range []string{"enable-during-start", "registered-control", "ended-control", "request-after-control"} {
		t.Run(mode, func(t *testing.T) {
			p, b := s4r23Peer(t, true)
			p.check(p.selectStandard19(false))
			done := make(chan error, 1)
			go func() { _, _, e := p.k.RefreshAgentQuota(t.Context(), AgentID); done <- e }()
			<-b.here
			publish := func() { close(b.release); p.check(<-done) }
			ask := func() {
				p.note("started", "mine")
				p.r.handleServerRequest(0, json.RawMessage("78"), "item/fileChange/requestApproval", json.RawMessage(`{"threadId":"n","turnId":"mine","itemId":"i","reason":"Apply change?"}`))
			}
			if mode != "request-after-control" {
				ask()
			}
			if mode == "ended-control" {
				p.note("completed", "mine")
			}
			if mode == "registered-control" {
				publish()
			}
			p.check(p.selectStandard19(true))
			if mode != "registered-control" {
				publish()
			}
			if mode == "request-after-control" {
				ask()
			}
			if p.k.Agents().ListActiveRuntimes()[p.src] == nil {
				t.Fatal("startup not complete")
			}
			ar := p.hydrate("{}", nil)
			live := p.r.LiveApprovals("n")
			e := p.selectStandard19(false)
			t.Logf("live turns=%v approvals=%d visible=%d phase=%d mask=%d withdraw=%v", p.r.LiveTurnIDs("n"), len(live), len(ar.Snapshot.PendingApprovals), ar.Detail.Row.Phase, ar.Detail.Row.ActionMask, e)
			if mode == "ended-control" {
				if e != nil || len(live) > 0 {
					t.Error("stale ownership")
				}
				return
			}
			if len(live) != 1 {
				t.Fatal("expected a live approval")
			}
			if e == nil || len(ar.Snapshot.PendingApprovals) != 1 || ar.Detail.Row.Phase != model.SessionPhaseWaitingApproval {
				t.Error("missed live runtime during re-enable")
			}
			p.note("completed", "mine")
		})
	}
}

func TestS4R23ReplyBeforeLoss(t *testing.T) {
	for _, mode := range []string{"queued", "active", "settled-control", "foreign-control"} {
		t.Run(mode, func(t *testing.T) {
			p, b := s4r23Peer(t, false)
			p.hydrate("{}", nil)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			p.ok(p.begin(), "{}")
			response := `{"turn":{"id":"mine","status":"queued"}}`
			if mode == "active" {
				response = strings.Replace(response, "queued", "inProgress", 1)
			}
			p.ok(p.next("turn/start"), response)
			<-b.here
			if mode == "settled-control" {
				close(b.release)
				s4r23AwaitReceipt(p)
			}
			old := p.r.rpc
			p.r.disconnect(old, true)
			p.check(old.Close())
			if mode != "settled-control" {
				close(b.release)
			}
			s4r22Reselect(p) // Cannot succeed until the write has settled.
			s4r23Replace(p)
			file := s4r20Start + strings.Replace(s4r22Prompt, `"role"`, `"id":"p","role"`, 1) + s4r20Text + s4r20End
			hist := s4r22History
			if mode == "foreign-control" {
				file = strings.ReplaceAll(file, "mine", "other")
				hist = strings.ReplaceAll(hist, "mine", "other")
			}
			write(file)
			p.r.rolloutPollOnce()
			p.r.rolloutPollOnce()
			ar := p.hydrate(hist, nil)
			q, e := p.db.LoadQueueState("s")
			p.check(e)
			prompts, answers := 0, 0
			for _, it := range ar.Snapshot.Items {
				if it.Text == "send" {
					prompts++
				}
				if it.Text == "the answer" {
					answers++
				}
			}
			if answers != 1 {
				t.Fatal("missing file reply")
			}
			t.Logf("prompts=%d answers=%d queue=%d receipt=%t", prompts, answers, len(q.Items), len(q.Items) > 0 && q.Items[0].Accepted != nil)
			if mode == "foreign-control" {
				if len(q.Items) != 1 {
					t.Error("settled unrelated send")
				}
				return
			}
			if len(q.Items) != 0 || prompts != 1 {
				t.Error("driver returned exact ID, matching rollout and history still offer resend")
			}
		})
	}
}

// Same singleton and replacement stream as TestS4R22LossAfterReconnect.
func s4r23Replace(p *s4r18Peer) {
	req, stdin := io.Pipe()
	stdout, reply := io.Pipe()
	p.t.Cleanup(func() { req.Close(); reply.Close() })
	p.r.mu.Lock()
	defer p.r.mu.Unlock()
	p.r.rpcGen++
	p.r.authGen++
	p.r.rpc = NewRPCClientFromStreams(stdin, stdout, p.r.handleNotification, nil)
	p.dec = json.NewDecoder(req)
	p.enc = json.NewEncoder(reply)
}

func s4r23DuringLoss(p *s4r18Peer, early bool, f func()) {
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
	if early {
		close(resume)
		<-done
	}
	p.check(old.Close())
	p.r.mu.Lock()
	p.r.sink = sink
	p.r.mu.Unlock()
	s4r23Replace(p)
	if !early {
		defer func() { close(resume); <-done }()
	}
	f()
}

func TestS4R23OldQuestion(t *testing.T) {
	for _, mode := range []string{"delayed-loss", "loss-first-control", "no-old-question-control", "announced-old-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			if mode == "announced-old-control" {
				p.note("started", "old")
			}
			if mode != "no-old-question-control" {
				p.ask("old")
			}
			s4r23DuringLoss(p, mode == "loss-first-control", func() { p.note("started", "new") })
			p.note("completed", "new")
			ar := p.inspect()
			live := len(p.r.LiveInputs("n"))
			var reply error
			if len(ar.Detail.PendingInputs) > 0 {
				_, _, reply = p.k.RespondInput(t.Context(), "s", ar.Detail.PendingInputs[0].RequestID, "yes")
			}
			e := p.selectStandard19(false)
			t.Logf("live=%d visible=%d reply=%v phase=%v mask=%d withdrawal=%v", live, len(ar.Detail.PendingInputs), reply, ar.Detail.Row.Phase, ar.Detail.Row.ActionMask, e)
			if len(ar.Detail.PendingInputs) != 0 || e != nil {
				t.Error("question from disconnected pipe blocks replacement")
			}
		})
	}
}

func TestS4R23NewDispatch(t *testing.T) {
	for _, mode := range []string{"queued", "before-reply", "loss-first-control", "started-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			var req rpcEnvelope
			ok := func() { p.ok(req, `{"turn":{"id":"mine","status":"queued"}}`) }
			s4r23DuringLoss(p, mode == "loss-first-control", func() {
				p.ok(p.begin(), "{}")
				req = p.next("turn/start")
				if mode == "before-reply" {
					return
				}
				ok()
				s4r23AwaitReceipt(p)
				if mode == "started-control" {
					p.note("started", "mine")
				}
			})
			if mode == "before-reply" {
				ok()
			}
			ar := p.inspect()
			q, e := p.db.LoadQueueState("s")
			p.check(e)
			t.Logf("before matching start: queue=%d paused=%v mask=%d phase=%v", len(q.Items), q.Paused, ar.Detail.Row.ActionMask, ar.Detail.Row.Phase)
			if mode != "started-control" {
				p.note("started", "mine")
			}
			p.note("completed", "mine")
			q, e = p.db.LoadQueueState("s")
			p.check(e)
			t.Logf("after matching end: queue=%d paused=%v", len(q.Items), q.Paused)
			if len(q.Items) > 0 || ar.Detail.Row.ActionMask&uint32(model.ActionDispatchNow) != 0 || len(ar.Snapshot.Queue.Items) > 0 {
				t.Error("old loss failed a replacement dispatch")
			}
		})
	}
}

// The file observed a real desktop turn. A keyed request arrived before its end.
// Both completion transports have now reported that exact owner.
func TestS4R23FileEndRequests(t *testing.T) {
	for _, mode := range []string{"input-file-first", "approval-file-first", "input-rpc-first-control", "approval-rpc-first-control", "newer-input-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			write := s4r20File(p)
			write(s4r20Start)
			p.r.rolloutPollOnce()
			if p.inspect().Detail.Row.Phase != model.SessionPhaseRunning {
				t.Fatal("initial owner missing")
			}
			ap := strings.HasPrefix(mode, "approval")
			newer := strings.HasPrefix(mode, "newer")
			if ap {
				p.r.driver.cfg.ApprovalTimeout = 5 * time.Minute
				p.r.handleServerRequest(0, json.RawMessage("77"), "item/fileChange/requestApproval", json.RawMessage(`{"threadId":"n","turnId":"mine","itemId":"i","reason":"Apply change?"}`))
				if len(p.inspect().Snapshot.PendingApprovals) != 1 {
					t.Fatal("approval missing")
				}
			} else if !newer {
				p.ask("mine")
			}
			first := strings.Contains(mode, "rpc-first")
			if first {
				p.note("completed", "mine")
			}
			write(s4r20Start + s4r20End)
			p.r.rolloutPollOnce()
			if newer {
				p.ask("next")
			}
			if !first {
				p.note("completed", "mine")
			}
			p.r.rolloutPollOnce()
			a := p.inspect()
			live := len(p.r.LiveInputs("n")) + len(p.r.LiveApprovals("n"))
			shown := len(a.Detail.PendingInputs) + len(a.Snapshot.PendingApprovals)
			e := p.selectStandard19(false)
			t.Logf("live=%d shown=%d phase=%d mask=%d withdraw=%v", live, shown, a.Detail.Row.Phase, a.Detail.Row.ActionMask, e)
			if newer {
				if live != 1 || shown != 1 || e == nil {
					t.Error("lost the new input")
				}
				p.note("completed", "next")
				return
			}
			if live+shown != 0 || e != nil {
				t.Error("both ends received, exact request still blocks session")
			}
		})
	}
}

// Interrupt admission of a new file-only owner, without ever ending it.
func TestS4R23UnrelatedEpoch(t *testing.T) {
	for _, mode := range []string{"disconnect", "rpc-other", "late-item", "before-control", "after-control", "matching-end-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r18New(t)
			p.hydrate("{}", nil)
			write := s4r20File(p)
			write("")
			p.r.rolloutPollOnce()
			write(s4r20Start)
			other := func() { p.note("started", "else"); p.note("completed", "else") }
			if mode == "before-control" {
				other()
			}
			reached, resume, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
			p.r.mu.Lock()
			sink, old := p.r.sink, p.r.rpc
			p.r.sink = func(f model.Fact) {
				if act, ok := f.(model.FactActivityObserved); ok && act.State == model.ActivityBusy {
					close(reached)
					<-resume
				}
				sink(f)
			}
			p.r.mu.Unlock()
			go func() { defer close(done); p.r.rolloutPollOnce() }()
			<-reached
			switch mode {
			case "disconnect":
				p.r.disconnect(old, true)
				p.check(old.Close())
			case "rpc-other":
				other()
			case "late-item":
				p.r.handleNotification("item/completed", json.RawMessage(`{"threadId":"n","turnId":"earlier","item":{"id":"a","type":"agentMessage","text":"earlier answer"}}`))
			case "matching-end-control":
				p.note("started", "mine")
				p.note("completed", "mine")
			}
			close(resume)
			<-done
			p.r.mu.Lock()
			p.r.sink = sink
			p.r.mu.Unlock()
			if mode == "after-control" {
				other()
			}
			p.r.rolloutPollOnce()
			p.r.rolloutPollOnce()
			row := p.inspect().Detail.Row
			e := p.selectStandard19(false)
			t.Logf("phase=%v mask=%d offset=%d/%d withdrawal=%v", row.Phase, row.ActionMask, p.r.rolloutOffsets["n"], len(s4r20Header+s4r20Start), e)
			if mode == "matching-end-control" {
				if e != nil || row.Phase != model.SessionPhaseIdle {
					t.Error("completed still busy")
				}
				return
			}
			if e == nil || row.Phase != model.SessionPhaseRunning {
				t.Error("lost file start although owner has no end")
			}
		})
	}
}

// Let the real RPC reader close Done and call its registered exit handler.
// That callback can be waiting on inputMu before disconnect retires desktopDone.
func TestS4R23ClosedPipe(t *testing.T) {
	for _, mode := range []string{"closed", "retired-control", "alive-control", "empty-control", "changed-selection-control"} {
		t.Run(mode, func(t *testing.T) {
			p := s4r22Peer(t)
			_, _, e := p.k.RefreshAgentQuota(t.Context(), AgentID)
			p.check(e)
			p.note("started", "blocked")
			p.r.handleNotification("turn/completed", json.RawMessage(`{"threadId":"n","turn":{"id":"blocked","status":"failed","error":{"message":"quota exceeded"}}}`))
			q, e := p.db.LoadQueueState("s")
			p.check(e)
			if !q.QuotaBlocked || !q.PausedForQuota {
				t.Fatal("missing block")
			}
			for time.Now().UnixMilli() <= q.BlockedAtMs {
				time.Sleep(time.Millisecond)
			}
			rpc := p.r.rpc
			started, retired := make(chan struct{}), make(chan struct{})
			rpc.SetOnUnexpectedExit(func(error) { close(started); p.r.disconnect(rpc, true); close(retired) })
			b := s4r22Read{make(chan struct{}), make(chan struct{})}
			done := make(chan error, 1)
			go func() {
				_, _, e := p.k.RefreshAgentQuota(context.WithValue(t.Context(), s4r22Key{}, b), AgentID)
				done <- e
			}()
			req := p.next("account/rateLimits/read")
			response := `{"rateLimits":{"primary":{"usedPercent":18,"windowDurationMins":300}}}`
			if mode == "empty-control" {
				response = "{}"
			}
			p.ok(req, response)
			<-b.sampled
			closed := mode != "alive-control" && mode != "changed-selection-control"
			waiting := closed && mode != "retired-control"
			if waiting {
				p.r.inputMu.Lock()
			}
			if closed {
				p.check(rpc.stdout.(*io.PipeReader).Close())
				<-started
				select {
				case <-rpc.Done():
				default:
					t.Fatal("RPC still open")
				}
				if !waiting {
					<-retired
				}
			}
			if mode == "changed-selection-control" {
				p.check(p.selectStandard19(false))
				p.check(p.selectStandard19(true))
			}
			close(b.release)
			e = <-done
			if waiting {
				p.r.inputMu.Unlock()
				<-retired
			}
			p.check(e)
			q, e = p.db.LoadQueueState("s")
			p.check(e)
			samples, e := p.db.ListEligibleQuotaSamples(AgentID)
			p.check(e)
			t.Logf("transport closed at acceptance=%v samples=%d blocked=%t paused=%t", closed, len(samples), q.QuotaBlocked, q.Paused)
			want := mode != "alive-control"
			if closed && len(samples) != 0 {
				t.Fatal("closed transport persisted a sample")
			}
			if q.QuotaBlocked != want || q.Paused != want {
				t.Error("incorrect recovery after transport closure")
			}
		})
	}
}

// A retired pointer is already nil while disconnect is delivering loss.
// Stop prevents this test from ever starting an external process.
func TestS4R23ReconnectBarrier(t *testing.T) {
	r := &Runtime{stopped: true}
	r.inputMu.Lock()
	done := make(chan error, 1)
	go func() { done <- r.ensureRPC(t.Context()) }()
	deadline := time.Now().Add(3 * time.Second)
	for r.connectMu.TryLock() {
		r.connectMu.Unlock()
		select {
		case <-done:
			r.inputMu.Unlock()
			t.Fatal("crossed loss barrier")
		default:
		}
		if time.Now().After(deadline) {
			r.inputMu.Unlock()
			t.Fatal("ensureRPC did not start")
		}
		runtime.Gosched()
	}
	select {
	case <-done:
		r.inputMu.Unlock()
		t.Fatal("crossed loss barrier")
	case <-time.After(10 * time.Millisecond):
	}
	r.inputMu.Unlock()
	if err := <-done; err == nil {
		t.Fatal("stopped runtime reconnected")
	}
}
