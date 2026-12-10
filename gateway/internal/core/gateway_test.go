package core_test

import (
	"bytes"
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/adapter/mock"
	"github.com/conduit-dev/conduit/gateway/internal/core"
	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/conduit-dev/conduit/gateway/internal/transport"
	"github.com/google/uuid"
)

type testEnv struct {
	store   *store.Store
	gw      *core.Gateway
	mock    *mock.Adapter
	addr    string
	pairURI string
	cancel  context.CancelFunc
}

func startTestGateway(t *testing.T) *testEnv {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	hostID, err := st.GetOrCreateHostIdentity("test-host")
	if err != nil {
		t.Fatalf("host identity: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())

	gw := core.NewGateway(st, hostID, 35*time.Millisecond)
	ma := mock.New()
	ma.StepDelay = 5 * time.Millisecond
	if err := gw.RegisterAdapter(ctx, ma); err != nil {
		t.Fatalf("register mock adapter: %v", err)
	}

	srv := transport.NewServer(transport.ServerConfig{
		Addr:              "127.0.0.1:0",
		HeartbeatInterval: 15 * time.Second,
	}, st, hostID, gw)
	actualAddr, err := srv.Start(ctx)
	if err != nil {
		t.Fatalf("start server: %v", err)
	}
	gw.SetEndpoints([]*conduitv2.HostEndpoint{{
		Kind:     conduitv2.EndpointKind_ENDPOINT_KIND_LOOPBACK,
		Url:      fmt.Sprintf("ws://%s/ws", actualAddr),
		Priority: 10,
	}})
	uri, _, err := gw.CreatePairingTicket(2 * time.Minute)
	if err != nil {
		t.Fatalf("create pairing ticket: %v", err)
	}

	t.Cleanup(func() {
		cancel()
		_ = st.Close()
	})

	return &testEnv{
		store:   st,
		gw:      gw,
		mock:    ma,
		addr:    actualAddr,
		pairURI: uri,
		cancel:  cancel,
	}
}

func TestE2EReconnectZeroGapZeroDup(t *testing.T) {
	env := startTestGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	id, err := transport.NewClientIdentity("pixel-9", "android")
	if err != nil {
		t.Fatalf("client identity: %v", err)
	}
	cl, ticket, err := transport.Pair(ctx, id, env.pairURI)
	if err != nil {
		t.Fatalf("pair: %v", err)
	}

	// Reusing the same one-time pairing URI must fail!
	id2, _ := transport.NewClientIdentity("attacker", "android")
	if _, _, err := transport.Pair(ctx, id2, env.pairURI); err == nil {
		t.Fatalf("expected second pair with consumed ticket to fail")
	}

	createRes, err := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_CreateSession{
			CreateSession: &conduitv2.CreateSessionRequest{AgentId: "mock", Title: "reconnect-test"},
		},
	})
	if err != nil || !createRes.Ok {
		t.Fatalf("create session: %v %v", err, createRes.GetError())
	}
	sid := createRes.GetCreateSession().GetSession().GetSessionId()

	if res, err := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_AttachSession{AttachSession: &conduitv2.AttachSessionRequest{SessionId: sid}},
	}); err != nil || !res.Ok {
		t.Fatalf("attach: %v %v", err, res.GetError())
	}

	if res, err := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_SendTurn{SendTurn: &conduitv2.SendTurnRequest{SessionId: sid, Prompt: "hello normal stream"}},
	}); err != nil || !res.Ok {
		t.Fatalf("send turn: %v %v", err, res.GetError())
	}

	// Collect events until TurnCompleted.
	var received []*conduitv2.SessionEvent
	for {
		select {
		case <-ctx.Done():
			t.Fatalf("timeout waiting for turn completion")
		case msg := <-cl.Events():
			if ev := msg.GetSessionEvent(); ev != nil {
				received = append(received, ev)
				if ev.GetTurnCompleted() != nil {
					goto DONE_LIVE
				}
			}
		}
	}
DONE_LIVE:
	if len(received) < 5 {
		t.Fatalf("expected >=5 events, got %d", len(received))
	}
	for i, ev := range received {
		want := uint64(i + 1)
		if ev.Seq != want {
			t.Fatalf("live seq mismatch at index %d: got %d want %d", i, ev.Seq, want)
		}
	}

	// Disconnect and reconnect with ClientHello/ServerHello, requesting after_seq = mid.
	midSeq := received[len(received)/2].Seq
	_ = cl.Close()

	cl2, err := transport.Reconnect(ctx, id, ticket.Endpoints[0].Url, ticket.HostId, ticket.HostEd25519Pub)
	if err != nil {
		t.Fatalf("reconnect: %v", err)
	}
	defer cl2.Close()

	reAttach, err := cl2.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_AttachSession{
			AttachSession: &conduitv2.AttachSessionRequest{
				SessionId:       sid,
				AfterSeq:        midSeq,
				MaxReplayEvents: 500,
			},
		},
	})
	if err != nil || !reAttach.Ok {
		t.Fatalf("re-attach: %v %v", err, reAttach.GetError())
	}
	if reAttach.GetAttachSession().GetWillSendSnapshot() {
		t.Fatalf("expected delta replay, got snapshot")
	}

	seen := make(map[uint64]bool)
	expectedSeq := midSeq + 1
	for {
		select {
		case <-ctx.Done():
			t.Fatalf("timeout waiting for replay complete")
		case msg := <-cl2.Events():
			if ev := msg.GetSessionEvent(); ev != nil {
				if seen[ev.Seq] {
					t.Fatalf("duplicate seq %d", ev.Seq)
				}
				if ev.Seq != expectedSeq {
					t.Fatalf("gap/order error: got %d want %d", ev.Seq, expectedSeq)
				}
				seen[ev.Seq] = true
				expectedSeq++
			}
			if rc := msg.GetReplayComplete(); rc != nil {
				if expectedSeq-1 != rc.ReplayToSeq {
					t.Fatalf("replay ended at %d, expected %d", expectedSeq-1, rc.ReplayToSeq)
				}
				return
			}
		}
	}
}

func TestBurst500AndSnapshotCompaction(t *testing.T) {
	env := startTestGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	id, _ := transport.NewClientIdentity("burst-client", "ios")
	cl, _, err := transport.Pair(ctx, id, env.pairURI)
	if err != nil {
		t.Fatalf("pair: %v", err)
	}
	defer cl.Close()

	createRes, err := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_CreateSession{
			CreateSession: &conduitv2.CreateSessionRequest{AgentId: "mock", Title: "burst-500"},
		},
	})
	if err != nil || !createRes.Ok {
		t.Fatalf("create session: %v", err)
	}
	sid := createRes.GetCreateSession().GetSession().GetSessionId()

	if res, err := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_AttachSession{AttachSession: &conduitv2.AttachSessionRequest{SessionId: sid}},
	}); err != nil || !res.Ok {
		t.Fatalf("attach: %v", err)
	}

	if res, err := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_SendTurn{SendTurn: &conduitv2.SendTurnRequest{SessionId: sid, Prompt: "/burst 500"}},
	}); err != nil || !res.Ok {
		t.Fatalf("send burst: %v", err)
	}

	var lastSeq uint64
	for {
		select {
		case <-ctx.Done():
			t.Fatalf("timeout waiting for 500-event burst; lastSeq=%d", lastSeq)
		case msg := <-cl.Events():
			if ev := msg.GetSessionEvent(); ev != nil {
				if ev.Seq != lastSeq+1 {
					t.Fatalf("burst seq gap: got %d want %d", ev.Seq, lastSeq+1)
				}
				lastSeq = ev.Seq
				if ev.GetTurnCompleted() != nil {
					goto VERIFY_SNAPSHOT
				}
			}
		}
	}

VERIFY_SNAPSHOT:
	if lastSeq < 500 {
		t.Fatalf("expected >= 500 events, got %d", lastSeq)
	}

	// Request attach with after_seq=1 and max_replay_events=50 -> MUST trigger SessionSnapshot compaction.
	snapAttach, err := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_AttachSession{
			AttachSession: &conduitv2.AttachSessionRequest{
				SessionId:       sid,
				AfterSeq:        1,
				MaxReplayEvents: 50,
			},
		},
	})
	if err != nil || !snapAttach.Ok {
		t.Fatalf("snapshot attach: %v %v", err, snapAttach.GetError())
	}
	if !snapAttach.GetAttachSession().GetWillSendSnapshot() {
		t.Fatalf("expected will_send_snapshot=true when head_seq-after_seq > max_replay_events")
	}

	var gotSnapshot *conduitv2.SessionSnapshot
	for {
		select {
		case <-ctx.Done():
			t.Fatalf("timeout waiting for snapshot + replay complete")
		case msg := <-cl.Events():
			if snap := msg.GetSessionSnapshot(); snap != nil {
				gotSnapshot = snap
			}
			if rc := msg.GetReplayComplete(); rc != nil {
				if gotSnapshot == nil {
					t.Fatalf("received ReplayComplete without SessionSnapshot")
				}
				if len(gotSnapshot.Items) < 500 {
					t.Fatalf("expected >= 500 folded items in snapshot, got %d", len(gotSnapshot.Items))
				}
				if gotSnapshot.SnapshotSeq != rc.ReplayToSeq {
					t.Fatalf("snapshot_seq %d != replay_to_seq %d", gotSnapshot.SnapshotSeq, rc.ReplayToSeq)
				}
				return
			}
		}
	}
}

func TestSnapshotDeltaFolding(t *testing.T) {
	sess := &conduitv2.Session{SessionId: "s1", HeadSeq: 4}
	events := []*conduitv2.SessionEvent{
		{
			Seq: 1, TsMs: 1000,
			Payload: &conduitv2.SessionEvent_ItemStarted{
				ItemStarted: &conduitv2.ItemStartedEvent{
					Item: &conduitv2.Item{
						ItemId: "md-1", Kind: conduitv2.ItemKind_ITEM_KIND_MARKDOWN,
						Status: conduitv2.ItemStatus_ITEM_STATUS_IN_PROGRESS,
					},
				},
			},
		},
		{
			Seq: 2, TsMs: 1040,
			Payload: &conduitv2.SessionEvent_ItemDelta{
				ItemDelta: &conduitv2.ItemDeltaEvent{ItemId: "md-1", Kind: conduitv2.ItemKind_ITEM_KIND_MARKDOWN, TextDelta: "Hello, ", IsBatched: true},
			},
		},
		{
			Seq: 3, TsMs: 1080,
			Payload: &conduitv2.SessionEvent_ItemDelta{
				ItemDelta: &conduitv2.ItemDeltaEvent{ItemId: "md-1", Kind: conduitv2.ItemKind_ITEM_KIND_MARKDOWN, TextDelta: "Conduit!", IsBatched: true},
			},
		},
	}
	snap := core.FoldEventsToSnapshot(nil, sess, events, nil, nil)
	if snap.SnapshotSeq != 3 || len(snap.Items) != 1 || snap.Items[0].Text != "Hello, Conduit!" {
		t.Fatalf("unexpected folded snapshot: seq=%d items=%+v", snap.SnapshotSeq, snap.Items)
	}
}

func TestConcurrentApprovalIdempotencyAndConflict(t *testing.T) {
	env := startTestGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	id, _ := transport.NewClientIdentity("iphone-16", "ios")
	cl, _, err := transport.Pair(ctx, id, env.pairURI)
	if err != nil {
		t.Fatalf("pair: %v", err)
	}
	defer cl.Close()

	createRes, err := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_CreateSession{
			CreateSession: &conduitv2.CreateSessionRequest{AgentId: "mock", Title: "approval-race"},
		},
	})
	if err != nil || !createRes.Ok {
		t.Fatalf("create session: %v", err)
	}
	sid := createRes.GetCreateSession().GetSession().GetSessionId()

	_, _ = cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_AttachSession{AttachSession: &conduitv2.AttachSessionRequest{SessionId: sid}},
	})
	_, _ = cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_SendTurn{SendTurn: &conduitv2.SendTurnRequest{SessionId: sid, Prompt: "/demo approve"}},
	})

	var appr *conduitv2.Approval
	for appr == nil {
		select {
		case <-ctx.Done():
			t.Fatalf("timeout waiting for approval")
		case msg := <-cl.Events():
			if ev := msg.GetSessionEvent(); ev != nil && ev.GetApprovalRequested() != nil {
				appr = ev.GetApprovalRequested().Approval
			}
		}
	}

	// First fire 5 concurrent retries with the SAME cmd_id.
	sameCmdID := "cmd-idempotent-" + uuid.NewString()
	var wg sync.WaitGroup
	sameResults := make([]*conduitv2.CommandResult, 5)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			res, err := cl.SendCommand(ctx, &conduitv2.Command{
				CmdId: sameCmdID,
				Body: &conduitv2.Command_DecideApproval{
					DecideApproval: &conduitv2.DecideApprovalRequest{
						Decision: &conduitv2.ApprovalDecision{
							ApprovalId:      appr.ApprovalId,
							SessionId:       sid,
							Action:          conduitv2.ApprovalAction_APPROVAL_ACTION_APPROVE_ONCE,
							ExpectedVersion: 1,
						},
					},
				},
			})
			if err != nil {
				t.Errorf("same cmd #%d err: %v", idx, err)
				return
			}
			sameResults[idx] = res
		}(i)
	}
	wg.Wait()

	freshCount := 0
	replayCount := 0
	for i, res := range sameResults {
		if res == nil || !res.Ok {
			t.Fatalf("same cmd #%d failed: %+v", i, res)
		}
		da := res.GetDecideApproval()
		if da.Conflict {
			t.Fatalf("same cmd #%d unexpectedly conflicted", i)
		}
		if da.Approval.State != conduitv2.ApprovalState_APPROVAL_STATE_APPROVED || da.Approval.Version != 2 {
			t.Fatalf("unexpected approval state/version: %+v", da.Approval)
		}
		if da.IdempotentReplay {
			replayCount++
		} else {
			freshCount++
		}
	}
	if freshCount != 1 || replayCount != 4 {
		t.Fatalf("expected 1 fresh + 4 idempotent replays, got fresh=%d replay=%d", freshCount, replayCount)
	}

	// Now fire 5 concurrent competing requests with DIFFERENT cmd_ids -> ALL must get 409 Conflict + resolved_by.
	compResults := make([]*conduitv2.CommandResult, 5)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			res, err := cl.SendCommand(ctx, &conduitv2.Command{
				CmdId: "cmd-conflict-" + uuid.NewString(),
				Body: &conduitv2.Command_DecideApproval{
					DecideApproval: &conduitv2.DecideApprovalRequest{
						Decision: &conduitv2.ApprovalDecision{
							ApprovalId:      appr.ApprovalId,
							SessionId:       sid,
							Action:          conduitv2.ApprovalAction_APPROVAL_ACTION_REJECT,
							ExpectedVersion: 1,
						},
					},
				},
			})
			if err != nil {
				t.Errorf("competing cmd #%d err: %v", idx, err)
				return
			}
			compResults[idx] = res
		}(i)
	}
	wg.Wait()

	for i, res := range compResults {
		if res == nil || res.Ok {
			t.Fatalf("competing cmd #%d unexpectedly succeeded", i)
		}
		if res.GetError().GetCode() != conduitv2.ErrorCode_ERROR_CODE_CONFLICT {
			t.Fatalf("competing cmd #%d want ERROR_CODE_CONFLICT, got %v", i, res.GetError().GetCode())
		}
		da := res.GetDecideApproval()
		if da == nil || !da.Conflict || da.Approval.GetResolvedBy() == "" {
			t.Fatalf("competing cmd #%d missing conflict/resolved_by: %+v", i, da)
		}
	}
}

func TestBlobPaginatedFetch(t *testing.T) {
	env := startTestGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	payload := bytes.Repeat([]byte("CONDUIT-BLOB-DATA-"), 8000) // ~144 KiB
	blobID, err := env.gw.PutBlob("mock-demo-session", "text/plain", payload)
	if err != nil {
		t.Fatalf("put blob: %v", err)
	}

	id, _ := transport.NewClientIdentity("blob-tester", "windows")
	cl, _, err := transport.Pair(ctx, id, env.pairURI)
	if err != nil {
		t.Fatalf("pair: %v", err)
	}
	defer cl.Close()

	var reassembled []byte
	var offset uint64
	for {
		res, err := cl.SendCommand(ctx, &conduitv2.Command{
			Body: &conduitv2.Command_FetchBlob{
				FetchBlob: &conduitv2.FetchBlobRequest{
					SessionId: "mock-demo-session",
					BlobId:    blobID,
					Offset:    offset,
					MaxBytes:  64 * 1024,
				},
			},
		})
		if err != nil || !res.Ok {
			t.Fatalf("fetch blob: %v %v", err, res.GetError())
		}
		fb := res.GetFetchBlob()
		reassembled = append(reassembled, fb.Data...)
		offset = fb.NextOffset
		if fb.Eof {
			break
		}
	}
	if !bytes.Equal(reassembled, payload) {
		t.Fatalf("reassembled blob mismatch: got %d bytes want %d bytes", len(reassembled), len(payload))
	}
}

func TestControlPlaneCatalogUpdateConfigAndSlashCommands(t *testing.T) {
	env := startTestGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id, _ := transport.NewClientIdentity("ctrl-tester", "android")
	cl, _, err := transport.Pair(ctx, id, env.pairURI)
	if err != nil {
		t.Fatalf("pair: %v", err)
	}
	defer cl.Close()

	sid := "mock-demo-session"
	if res, err := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_AttachSession{AttachSession: &conduitv2.AttachSessionRequest{SessionId: sid}},
	}); err != nil || !res.Ok {
		t.Fatalf("attach: %v %v", err, res.GetError())
	}

	// 1. GetControlCatalog returns models, settings, slash commands + synthesized GATEWAY_BUILTIN /cancel.
	catRes, err := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_GetControlCatalog{
			GetControlCatalog: &conduitv2.GetControlCatalogRequest{AgentId: "mock", SessionId: sid},
		},
	})
	if err != nil || !catRes.Ok {
		t.Fatalf("get catalog: %v %v", err, catRes.GetError())
	}
	cat := catRes.GetGetControlCatalog().GetCatalog()
	if len(cat.Models) < 2 || len(cat.Settings) < 2 || cat.Revision == "" {
		t.Fatalf("unexpected catalog: %+v", cat)
	}
	hasCancel := false
	for _, sc := range cat.SlashCommands {
		if sc.Name == "cancel" && sc.Source == conduitv2.SlashCommandSource_SLASH_COMMAND_SOURCE_GATEWAY_BUILTIN {
			hasCancel = true
		}
	}
	if !hasCancel {
		t.Fatalf("expected synthesized GATEWAY_BUILTIN /cancel in catalog")
	}

	// 2. known_revision match returns not_modified=true.
	catCached, err := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_GetControlCatalog{
			GetControlCatalog: &conduitv2.GetControlCatalogRequest{
				AgentId:       "mock",
				SessionId:     sid,
				KnownRevision: cat.Revision,
			},
		},
	})
	if err != nil || !catCached.Ok || !catCached.GetGetControlCatalog().GetCatalog().GetNotModified() {
		t.Fatalf("expected not_modified=true for matching revision, got %+v", catCached)
	}

	// 3. Whitelist rejection for unknown model & confirmation rejection for CRITICAL setting.
	badModel, _ := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_UpdateSessionConfig{
			UpdateSessionConfig: &conduitv2.UpdateSessionConfigRequest{
				SessionId: sid,
				Model:     &conduitv2.ModelSelection{ModelId: "nonexistent-model"},
			},
		},
	})
	if badModel.Ok || badModel.GetError().GetCode() != conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT {
		t.Fatalf("expected invalid argument for unknown model, got %+v", badModel)
	}

	unconfirmedRisk, _ := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_UpdateSessionConfig{
			UpdateSessionConfig: &conduitv2.UpdateSessionConfigRequest{
				SessionId: sid,
				Settings:  []*conduitv2.SettingValue{{Key: "approval_mode", Value: "full_auto"}},
				Confirmed: false,
			},
		},
	})
	if unconfirmedRisk.Ok || unconfirmedRisk.GetError().GetCode() != conduitv2.ErrorCode_ERROR_CODE_FORBIDDEN {
		t.Fatalf("expected FORBIDDEN for unconfirmed high-risk setting, got %+v", unconfirmedRisk)
	}

	// 4. Confirmed UpdateSessionConfig succeeds (backfilling authoritative DisplayLabel/RiskLevel) and broadcasts SessionControlsChangedEvent!
	updRes, err := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_UpdateSessionConfig{
			UpdateSessionConfig: &conduitv2.UpdateSessionConfigRequest{
				SessionId: sid,
				Model:     &conduitv2.ModelSelection{ModelId: "mock-pro", ReasoningEffort: "xhigh"},
				Settings:  []*conduitv2.SettingValue{{Key: "approval_mode", Value: "full_auto"}},
				Confirmed: true,
			},
		},
	})
	if err != nil || !updRes.Ok {
		t.Fatalf("confirmed update config failed: %v %v", err, updRes.GetError())
	}
	var gotApprovalSetting *conduitv2.SettingValue
	for _, sv := range updRes.GetUpdateSessionConfig().GetActiveSettings() {
		if sv.Key == "approval_mode" {
			gotApprovalSetting = sv
		}
	}
	if gotApprovalSetting == nil || gotApprovalSetting.DisplayLabel != "完全自动放行" || gotApprovalSetting.RiskLevel != conduitv2.RiskLevel_RISK_LEVEL_CRITICAL {
		t.Fatalf("expected server-hydrated DisplayLabel and RiskLevel, got %+v", gotApprovalSetting)
	}

	gotControlsChanged := false
	deadline := time.After(2 * time.Second)
	for !gotControlsChanged {
		select {
		case <-deadline:
			t.Fatalf("timeout waiting for SessionControlsChangedEvent")
		case envMsg := <-cl.Events():
			if ev := envMsg.GetSessionEvent(); ev != nil && ev.GetSessionControlsChanged() != nil {
				cc := ev.GetSessionControlsChanged()
				if cc.ActiveModel.GetReasoningEffort() == "xhigh" {
					gotControlsChanged = true
				}
			}
		}
	}

	// 5. ExecuteSlashCommand: /reset requires confirmation; /status and /cancel succeed.
	unconfirmedSlash, _ := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_ExecuteSlashCommand{
			ExecuteSlashCommand: &conduitv2.ExecuteSlashCommandRequest{
				SessionId:   sid,
				CommandName: "reset",
				Confirmed:   false,
			},
		},
	})
	if unconfirmedSlash.Ok || unconfirmedSlash.GetError().GetCode() != conduitv2.ErrorCode_ERROR_CODE_FORBIDDEN {
		t.Fatalf("expected FORBIDDEN for unconfirmed /reset, got %+v", unconfirmedSlash)
	}

	statusSlash, err := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_ExecuteSlashCommand{
			ExecuteSlashCommand: &conduitv2.ExecuteSlashCommandRequest{
				SessionId:   sid,
				CommandName: "/status",
			},
		},
	})
	if err != nil || !statusSlash.Ok || !statusSlash.GetExecuteSlashCommand().GetAccepted() {
		t.Fatalf("/status slash command failed: %v %+v", err, statusSlash)
	}

	cancelSlash, err := cl.SendCommand(ctx, &conduitv2.Command{
		Body: &conduitv2.Command_ExecuteSlashCommand{
			ExecuteSlashCommand: &conduitv2.ExecuteSlashCommandRequest{
				SessionId:   sid,
				CommandName: "/cancel",
			},
		},
	})
	if err != nil || !cancelSlash.Ok {
		t.Fatalf("/cancel slash command failed: %v %+v", err, cancelSlash)
	}
}
