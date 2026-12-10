package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/adapter/mock"
	"github.com/conduit-dev/conduit/gateway/internal/core"
	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/conduit-dev/conduit/gateway/internal/transport"
	"github.com/google/uuid"
)

func main() {
	pairURI := flag.String("pair-uri", "", "conduit://pair?v=1&data=... URI of a running gateway (if empty, spins up an embedded gateway for self-test)")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	uri := *pairURI
	if uri == "" {
		st, err := store.Open(":memory:")
		if err != nil {
			log.Fatalf("open memory store: %v", err)
		}
		defer st.Close()
		hostID, err := st.GetOrCreateHostIdentity("mockcli-embedded-host")
		if err != nil {
			log.Fatalf("host identity: %v", err)
		}
		gw := core.NewGateway(st, hostID, 35*time.Millisecond)
		ma := mock.New()
		ma.StepDelay = 10 * time.Millisecond
		if err := gw.RegisterAdapter(ctx, ma); err != nil {
			log.Fatalf("register mock adapter: %v", err)
		}
		srv := transport.NewServer(transport.ServerConfig{
			Addr:              "127.0.0.1:0",
			HeartbeatInterval: 15 * time.Second,
		}, st, hostID, gw)
		actualAddr, err := srv.Start(ctx)
		if err != nil {
			log.Fatalf("start server: %v", err)
		}
		gw.SetEndpoints([]*conduitv2.HostEndpoint{{
			Kind:     conduitv2.EndpointKind_ENDPOINT_KIND_LOOPBACK,
			Url:      fmt.Sprintf("ws://%s/ws", actualAddr),
			Priority: 10,
		}})
		uri, _, err = gw.CreatePairingTicket(2 * time.Minute)
		if err != nil {
			log.Fatalf("create pairing ticket: %v", err)
		}
		fmt.Printf("[mockcli] Embedded gateway started at ws://%s/ws\n", actualAddr)
	}

	if err := runE2E(ctx, uri); err != nil {
		fmt.Fprintf(os.Stderr, "[mockcli] FAIL: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("[mockcli] ALL E2E CHECKS PASSED")
}

func runE2E(ctx context.Context, pairURI string) error {
	// 1. Pair with E2EE handshake.
	id, err := transport.NewClientIdentity("mockcli-tester", "windows")
	if err != nil {
		return err
	}
	client, ticket, err := transport.Pair(ctx, id, pairURI)
	if err != nil {
		return fmt.Errorf("pair failed: %w", err)
	}
	defer client.Close()
	fmt.Printf("[mockcli] Paired OK: host=%s device=%s\n", ticket.HostId, id.DeviceID)

	// 2. List sessions & create a new session.
	listRes, err := client.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_ListSessions{ListSessions: &conduitv2.ListSessionsRequest{}},
	})
	if err != nil || !listRes.Ok {
		return fmt.Errorf("list sessions failed: %v %v", err, listRes.GetError())
	}
	fmt.Printf("[mockcli] ListSessions OK: count=%d\n", len(listRes.GetListSessions().GetSessions()))

	createRes, err := client.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_CreateSession{
			CreateSession: &conduitv2.CreateSessionRequest{
				AgentId: "mock",
				Title:   "mockcli E2E session",
			},
		},
	})
	if err != nil || !createRes.Ok {
		return fmt.Errorf("create session failed: %v %v", err, createRes.GetError())
	}
	sessionID := createRes.GetCreateSession().GetSession().GetSessionId()
	fmt.Printf("[mockcli] CreateSession OK: session_id=%s\n", sessionID)

	// 3. Attach session & trigger streaming + approval turn.
	attachRes, err := client.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_AttachSession{
			AttachSession: &conduitv2.AttachSessionRequest{SessionId: sessionID},
		},
	})
	if err != nil || !attachRes.Ok {
		return fmt.Errorf("attach session failed: %v %v", err, attachRes.GetError())
	}

	sendRes, err := client.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_SendTurn{
			SendTurn: &conduitv2.SendTurnRequest{
				SessionId: sessionID,
				Prompt:    "/demo approve please",
			},
		},
	})
	if err != nil || !sendRes.Ok {
		return fmt.Errorf("send turn failed: %v %v", err, sendRes.GetError())
	}

	// Read events until ApprovalRequested arrives.
	var approval *conduitv2.Approval
	var lastSeq uint64
	for approval == nil {
		select {
		case <-ctx.Done():
			return fmt.Errorf("timeout waiting for approval event")
		case env, ok := <-client.Events():
			if !ok {
				return fmt.Errorf("event stream closed unexpectedly")
			}
			if ev := env.GetSessionEvent(); ev != nil {
				if ev.Seq <= lastSeq {
					return fmt.Errorf("non-monotonic seq: got %d after %d", ev.Seq, lastSeq)
				}
				lastSeq = ev.Seq
				if ar := ev.GetApprovalRequested(); ar != nil {
					approval = ar.Approval
				}
			}
		}
	}
	fmt.Printf("[mockcli] Received ApprovalRequested: id=%s seq=%d version=%d\n", approval.ApprovalId, lastSeq, approval.Version)

	// 4. Concurrent duplicate approval idempotency + competing 409 conflict test.
	sameCmdID := "cmd-approve-" + uuid.NewString()
	var wg sync.WaitGroup
	results := make([]*conduitv2.CommandResult, 2)
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx], errs[idx] = client.SendCommand(ctx, &conduitv2.Command{
				CmdId: sameCmdID,
				Body: &conduitv2.Command_DecideApproval{
					DecideApproval: &conduitv2.DecideApprovalRequest{
						Decision: &conduitv2.ApprovalDecision{
							ApprovalId:      approval.ApprovalId,
							SessionId:       sessionID,
							Action:          conduitv2.ApprovalAction_APPROVAL_ACTION_APPROVE_ONCE,
							ExpectedVersion: approval.Version,
							Reason:          "approved by mockcli",
						},
					},
				},
			})
		}(i)
	}
	wg.Wait()
	for i := 0; i < 2; i++ {
		if errs[i] != nil || !results[i].Ok {
			return fmt.Errorf("idempotent approve #%d failed: err=%v protoErr=%v", i, errs[i], results[i].GetError())
		}
	}
	// Competing different cmd_id must get CONFLICT.
	conflictRes, err := client.SendCommand(ctx, &conduitv2.Command{
		CmdId: "cmd-competing-" + uuid.NewString(),
		Body: &conduitv2.Command_DecideApproval{
			DecideApproval: &conduitv2.DecideApprovalRequest{
				Decision: &conduitv2.ApprovalDecision{
					ApprovalId:      approval.ApprovalId,
					SessionId:       sessionID,
					Action:          conduitv2.ApprovalAction_APPROVAL_ACTION_REJECT,
					ExpectedVersion: approval.Version,
				},
			},
		},
	})
	if err != nil {
		return fmt.Errorf("competing decide error: %w", err)
	}
	if conflictRes.Ok || conflictRes.GetError().GetCode() != conduitv2.ErrorCode_ERROR_CODE_CONFLICT || !conflictRes.GetDecideApproval().GetConflict() {
		return fmt.Errorf("expected 409 conflict, got ok=%v code=%v conflict=%v",
			conflictRes.Ok, conflictRes.GetError().GetCode(), conflictRes.GetDecideApproval().GetConflict())
	}
	fmt.Printf("[mockcli] Approval idempotency + 409 Conflict OK (resolved_by=%s)\n",
		conflictRes.GetDecideApproval().GetApproval().GetResolvedBy())

	// Wait for TurnCompleted.
	midSeq := lastSeq
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("timeout waiting for turn completed")
		case env, ok := <-client.Events():
			if !ok {
				return fmt.Errorf("event stream closed before turn completed")
			}
			if ev := env.GetSessionEvent(); ev != nil {
				if ev.Seq <= lastSeq {
					return fmt.Errorf("non-monotonic seq: got %d after %d", ev.Seq, lastSeq)
				}
				lastSeq = ev.Seq
				if ev.GetTurnCompleted() != nil {
					goto RECONNECT
				}
			}
		}
	}

RECONNECT:
	// 5. Simulate disconnect & E2EE ClientHello/ServerHello reconnect with after_seq = midSeq.
	_ = client.Close()
	reconn, err := transport.Reconnect(ctx, id, ticket.Endpoints[0].Url, ticket.HostId, ticket.HostEd25519Pub)
	if err != nil {
		return fmt.Errorf("reconnect failed: %w", err)
	}
	defer reconn.Close()

	reAttach, err := reconn.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_AttachSession{
			AttachSession: &conduitv2.AttachSessionRequest{
				SessionId:       sessionID,
				AfterSeq:        midSeq,
				MaxReplayEvents: 500,
			},
		},
	})
	if err != nil || !reAttach.Ok {
		return fmt.Errorf("re-attach failed: %v %v", err, reAttach.GetError())
	}
	if reAttach.GetAttachSession().GetWillSendSnapshot() {
		return fmt.Errorf("expected delta replay, got snapshot")
	}

	expectedSeq := midSeq + 1
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("timeout waiting for replay complete")
		case env, ok := <-reconn.Events():
			if !ok {
				return fmt.Errorf("reconnected stream closed")
			}
			if ev := env.GetSessionEvent(); ev != nil {
				if ev.Seq != expectedSeq {
					return fmt.Errorf("replay gap/dup: got seq %d want %d", ev.Seq, expectedSeq)
				}
				expectedSeq++
			}
			if rc := env.GetReplayComplete(); rc != nil {
				if expectedSeq-1 != rc.ReplayToSeq {
					return fmt.Errorf("replay incomplete: ended at %d want %d", expectedSeq-1, rc.ReplayToSeq)
				}
				fmt.Printf("[mockcli] Reconnect delta replay OK: seq %d..%d (0 gaps, 0 duplicates)\n", midSeq+1, rc.ReplayToSeq)
				return nil
			}
		}
	}
}
