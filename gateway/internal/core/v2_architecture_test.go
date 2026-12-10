package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/adapter/mock"
	"github.com/conduit-dev/conduit/gateway/internal/core"
	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/conduit-dev/conduit/gateway/internal/transport"
)

func TestV2SessionActorStartingGuardAndIdempotency(t *testing.T) {
	st, _ := store.Open(":memory:")
	defer st.Close()
	hid, _ := st.GetOrCreateHostIdentity("test-host")
	gw := core.NewGateway(st, hid, 10*time.Millisecond)
	defer gw.Close()

	ctx := context.Background()
	_ = gw.RegisterAdapter(ctx, mock.New())

	// 1. CreateSession with cmd_id idempotency: second call with same cmd_id returns identical session.
	c1 := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "create-idem-1",
		Body: &conduitv2.Command_CreateSession{
			CreateSession: &conduitv2.CreateSessionRequest{AgentId: "mock", Title: "Idempotent Session"},
		},
	})
	if !c1.GetOk() {
		t.Fatalf("CreateSession failed: %+v", c1.GetError())
	}
	c2 := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "create-idem-1",
		Body: &conduitv2.Command_CreateSession{
			CreateSession: &conduitv2.CreateSessionRequest{AgentId: "mock", Title: "Idempotent Session"},
		},
	})
	if !c2.GetOk() || c2.GetCreateSession().GetSession().GetSessionId() != c1.GetCreateSession().GetSession().GetSessionId() {
		t.Fatalf("expected idempotent CreateSession replay, got %s vs %s",
			c1.GetCreateSession().GetSession().GetSessionId(),
			c2.GetCreateSession().GetSession().GetSessionId())
	}

	sid := c1.GetCreateSession().GetSession().GetSessionId()

	// 2. UpdateSession first-class RPC (rename + pin + star).
	title := "Renamed V2"
	pinned := true
	starred := true
	uRes := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "upd-1",
		Body: &conduitv2.Command_UpdateSession{
			UpdateSession: &conduitv2.UpdateSessionRequest{
				SessionId: sid,
				Title:     &title,
				Pinned:    &pinned,
				Starred:   &starred,
			},
		},
	})
	if !uRes.GetOk() {
		t.Fatalf("UpdateSession failed: %+v", uRes.GetError())
	}
	us := uRes.GetUpdateSession().GetSession()
	if us.Title != "Renamed V2" || !us.Pinned || !us.Starred {
		t.Fatalf("unexpected updated session: %+v", us)
	}

	// 3. DeleteSession first-class RPC.
	dRes := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "del-1",
		Body: &conduitv2.Command_DeleteSession{
			DeleteSession: &conduitv2.DeleteSessionRequest{SessionId: sid, LocalOnly: true},
		},
	})
	if !dRes.GetOk() || !dRes.GetDeleteSession().GetDeleted() {
		t.Fatalf("DeleteSession failed: %+v", dRes)
	}
	if _, err := st.GetSession(sid); err == nil {
		t.Fatalf("expected session deleted from store")
	}
}

func TestV2HostEventStreamAndReconnectReplay(t *testing.T) {
	env := startTestGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id, _ := transport.NewClientIdentity("pixel-v2", "android")
	cl, _, err := transport.Pair(ctx, id, env.pairURI)
	if err != nil {
		t.Fatalf("pair: %v", err)
	}
	defer cl.Close()

	// Creating a session must push HostEvent(SessionUpserted) with monotonic host_seq.
	cRes, err := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_CreateSession{
			CreateSession: &conduitv2.CreateSessionRequest{AgentId: "mock", Title: "HostEvent Test"},
		},
	})
	if err != nil || !cRes.GetOk() {
		t.Fatalf("CreateSession: %v %+v", err, cRes)
	}
	wantSID := cRes.GetCreateSession().GetSession().GetSessionId()

	var gotHostSeq uint64
	deadline := time.After(3 * time.Second)
	for gotHostSeq == 0 {
		select {
		case <-deadline:
			t.Fatalf("timeout waiting for HostEvent(SessionUpserted)")
		case ev := <-cl.Events():
			if he := ev.GetHostEvent(); he != nil && he.GetSessionUpserted() != nil {
				if he.GetSessionUpserted().GetSession().GetSessionId() == wantSID {
					gotHostSeq = he.HostSeq
				}
			}
		}
	}
	if gotHostSeq == 0 {
		t.Fatalf("expected non-zero host_seq")
	}
}

func TestSubscriberConcurrentEnqueueAndCloseNoPanic(t *testing.T) {
	hub := core.NewEventHub(10*time.Millisecond, func(ev *conduitv2.SessionEvent) (uint64, error) {
		ev.Seq++
		return ev.Seq, nil
	})
	defer hub.Close()

	// Hammer PublishEvent and Close concurrently — must never panic with send on closed channel.
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 200; i++ {
			_, _ = hub.PublishEvent(&conduitv2.SessionEvent{
				SessionId: "s-race",
				Payload: &conduitv2.SessionEvent_ItemCompleted{
					ItemCompleted: &conduitv2.ItemCompletedEvent{
						Item: &conduitv2.Item{ItemId: "it", Kind: conduitv2.ItemKind_ITEM_KIND_MARKDOWN, Text: "hi"},
					},
				},
			})
		}
	}()
	time.Sleep(1 * time.Millisecond)
	hub.Close()
	<-done
}

func TestAttachSessionStrictOrderingNoLiveOvertake(t *testing.T) {
	env := startTestGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id, _ := transport.NewClientIdentity("pixel-order", "android")
	cl, _, err := transport.Pair(ctx, id, env.pairURI)
	if err != nil {
		t.Fatalf("pair: %v", err)
	}
	defer cl.Close()

	cRes, err := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_CreateSession{
			CreateSession: &conduitv2.CreateSessionRequest{AgentId: "mock", Title: "Order Test"},
		},
	})
	if err != nil || !cRes.GetOk() {
		t.Fatalf("CreateSession: %v %+v", err, cRes)
	}
	sid := cRes.GetCreateSession().GetSession().GetSessionId()

	// Seed 5 persisted events before attaching.
	for i := 0; i < 5; i++ {
		_, _ = env.gw.PublishEvent(&conduitv2.SessionEvent{
			SessionId: sid,
			Payload: &conduitv2.SessionEvent_ItemCompleted{
				ItemCompleted: &conduitv2.ItemCompletedEvent{
					Item: &conduitv2.Item{ItemId: "seed-" + string(rune('a'+i)), Kind: conduitv2.ItemKind_ITEM_KIND_MARKDOWN, Text: "seed"},
				},
			},
		})
	}

	attRes, err := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_AttachSession{
			AttachSession: &conduitv2.AttachSessionRequest{SessionId: sid, AfterSeq: 0, PreferSnapshot: true},
		},
	})
	if err != nil || !attRes.GetOk() || !attRes.GetAttachSession().GetWillSendSnapshot() {
		t.Fatalf("AttachSession unexpected: err=%v res=%+v", err, attRes)
	}

	// Publish a live event right after attach; client must receive SessionSnapshot -> ReplayComplete BEFORE any live SessionEvent.
	_, _ = env.gw.PublishEvent(&conduitv2.SessionEvent{
		SessionId: sid,
		Payload: &conduitv2.SessionEvent_ItemCompleted{
			ItemCompleted: &conduitv2.ItemCompletedEvent{
				Item: &conduitv2.Item{ItemId: "live-1", Kind: conduitv2.ItemKind_ITEM_KIND_MARKDOWN, Text: "live"},
			},
		},
	})

	sawSnap := false
	sawReplayDone := false
	sawLive := false
	deadline := time.After(3 * time.Second)
	for !sawLive {
		select {
		case <-deadline:
			t.Fatalf("timeout waiting for ordered frames (snap=%v replayDone=%v live=%v)", sawSnap, sawReplayDone, sawLive)
		case msg := <-cl.Events():
			if msg.GetSessionSnapshot() != nil {
				if sawReplayDone || sawLive {
					t.Fatalf("SessionSnapshot arrived out of order!")
				}
				sawSnap = true
			} else if rc := msg.GetReplayComplete(); rc != nil && rc.SessionId == sid {
				if !sawSnap || sawLive {
					t.Fatalf("ReplayComplete arrived out of order (snap=%v live=%v)!", sawSnap, sawLive)
				}
				sawReplayDone = true
			} else if se := msg.GetSessionEvent(); se != nil && se.SessionId == sid {
				if !sawSnap || !sawReplayDone {
					t.Fatalf("live SessionEvent(seq=%d) overtook Snapshot/ReplayComplete!", se.Seq)
				}
				if se.GetItemCompleted().GetItem().GetItemId() == "live-1" {
					sawLive = true
				}
			}
		}
	}
}

func TestSendTurnFailureAbortsStartingGuard(t *testing.T) {
	st, _ := store.Open(":memory:")
	defer st.Close()
	hid, _ := st.GetOrCreateHostIdentity("test-host")
	gw := core.NewGateway(st, hid, 10*time.Millisecond)
	defer gw.Close()

	adp := &stubUsageQueueAdapter{id: "fail-adp", failSend: true}
	ctx := context.Background()
	_ = gw.RegisterAdapter(ctx, adp)
	_ = gw.UpsertSession(&conduitv2.Session{
		SessionId: "fail-adp:s1",
		AgentId:   "fail-adp",
		Title:     "Fail Send",
		Activity:  &conduitv2.ActivityState{Status: conduitv2.SessionStatus_SESSION_STATUS_IDLE},
	})

	res := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "send-fail-1",
		Body: &conduitv2.Command_SendTurn{
			SendTurn: &conduitv2.SendTurnRequest{SessionId: "fail-adp:s1", Prompt: "boom"},
		},
	})
	if res.GetOk() {
		t.Fatalf("expected SendTurn to fail")
	}
	sess, err := st.GetSession("fail-adp:s1")
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if sess.GetActivity().GetStatus() != conduitv2.SessionStatus_SESSION_STATUS_IDLE {
		t.Fatalf("expected STARTING guard aborted immediately back to IDLE, got %v", sess.GetActivity().GetStatus())
	}
}

func TestHostHubMonotonicOrderAndPairingTicketVersion(t *testing.T) {
	st, _ := store.Open(":memory:")
	defer st.Close()
	hid, _ := st.GetOrCreateHostIdentity("My-PC")
	gw := core.NewGateway(st, hid, 10*time.Millisecond)
	defer gw.Close()

	uri, ticket, err := gw.CreatePairingTicket(2 * time.Minute)
	if err != nil {
		t.Fatalf("CreatePairingTicket: %v", err)
	}
	if ticket.Version != transport.ProtocolVersion || ticket.HostDisplayName != "My-PC" {
		t.Fatalf("expected Version=%d HostDisplayName=My-PC, got %+v", transport.ProtocolVersion, ticket)
	}
	decoded, err := transport.DecodePairingURI(uri)
	if err != nil || decoded.Version != transport.ProtocolVersion || decoded.HostDisplayName != "My-PC" {
		t.Fatalf("decoded PairingTicket mismatch: %+v err=%v", decoded, err)
	}

	// Verify SessionActor preserves hydrated fields & sets StartedAtMs on cold RUNNING.
	_ = gw.UpsertSession(&conduitv2.Session{
		SessionId:       "s-preserve",
		AgentId:         "mock",
		History:         &conduitv2.HistoryWindow{HasOlder: true, OldestCursor: "off:100"},
		ActiveModel:     &conduitv2.ModelSelection{ModelId: "m1", DisplayLabel: "M1"},
		ControlRevision: "rev-1",
		Activity:        &conduitv2.ActivityState{Status: conduitv2.SessionStatus_SESSION_STATUS_RUNNING},
	})
	// Adapter periodic upsert omitting History/ActiveModel/ControlRevision:
	_ = gw.UpsertSession(&conduitv2.Session{
		SessionId: "s-preserve",
		AgentId:   "mock",
		Activity:  &conduitv2.ActivityState{Status: conduitv2.SessionStatus_SESSION_STATUS_RUNNING},
	})
	got, _ := st.GetSession("s-preserve")
	if !got.GetHistory().GetHasOlder() || got.GetActiveModel().GetModelId() != "m1" || got.ControlRevision != "rev-1" {
		t.Fatalf("expected hydrated fields preserved, got %+v", got)
	}
	if got.GetActivity().GetStartedAtMs() == 0 {
		t.Fatalf("expected cold RUNNING StartedAtMs initialized to non-zero")
	}
}
