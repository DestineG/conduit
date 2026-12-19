package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	"github.com/conduit-dev/conduit/gateway/internal/account"
	v3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	w "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	"github.com/conduit-dev/conduit/gateway/internal/kernel"
	"github.com/conduit-dev/conduit/gateway/internal/platform/secrets"
	"github.com/conduit-dev/conduit/gateway/internal/projection"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"google.golang.org/protobuf/proto"
)

func commandFixture(t *testing.T, path string) (*Bridge, *store.Store) {
	t.Helper()
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	proj, _ := projection.NewEngine(st, time.Second, nil)
	box, _ := secrets.NewEphemeralBox()
	svc := account.NewService(st, account.NewRuntimePool(1, time.Minute, nil), account.NewQuotaLedger(st), box, t.TempDir())
	k := kernel.New(st, nil, nil, svc, proj, nil, nil)
	t.Cleanup(func() { k.Close() })
	return NewBridge(k, nil, nil, ""), st
}

func TestCommandFailureAndInterruption(t *testing.T) {
	path := filepath.Join(t.TempDir(), "commands.db")
	cmd := &v3.Command{CmdId: "retry", Body: &v3.Command_SubmitInput{SubmitInput: &v3.SubmitInputRequest{Text: "hello"}}}
	ctx := t.Context()
	t.Run("interrupt", func(t *testing.T) {
		b, st := commandFixture(t, path)
		run := func() *v3.CommandResult { return &v3.CommandResult{CmdId: cmd.CmdId, Ok: true} }
		if r := b.once(ctx, "A", cmd, func() *v3.CommandResult {
			return &v3.CommandResult{CmdId: cmd.CmdId, Error: &w.ProtocolError{Code: w.ErrorCode_ERROR_CODE_CONFLICT}}
		}); r.Ok {
			t.Fatal(r)
		}
		if r := b.once(ctx, "A", cmd, run); !r.Ok {
			t.Fatal(r)
		}
		cmd.CmdId = "interrupted"
		key := commandKey("A", cmd.CmdId)
		canceled, cancel := context.WithCancel(ctx)
		defer cancel()
		if r := b.once(canceled, "A", cmd, func() *v3.CommandResult {
			if _, pending, err := st.CommandReceipt(key); err != nil || !pending {
				t.Fatal("mutation started before reservation", err)
			}
			cancel()
			return &v3.CommandResult{Error: &w.ProtocolError{Code: w.ErrorCode_ERROR_CODE_CONFLICT}}
		}); r.Ok {
			t.Fatal("cancelled failure returned success")
		}
		if err := st.PruneIdempotency(time.Now().Add(time.Hour).UnixMilli()); err != nil {
			t.Fatal(err)
		}
	})
	restarted, _ := commandFixture(t, path)
	for _, text := range []string{"hello", "changed"} {
		cmd.GetSubmitInput().Text = text
		r := restarted.once(ctx, "A", cmd, func() *v3.CommandResult { t.Fatal("repeated uncertain mutation"); return nil })
		if r.GetError().GetCode() != w.ErrorCode_ERROR_CODE_CONFLICT {
			t.Fatal(r)
		}
	}
}

func TestCommandFlightAndReceipt(t *testing.T) {
	b, st := commandFixture(t, ":memory:")
	cmd := &v3.Command{CmdId: "unique", Body: &v3.Command_DecideApproval{DecideApproval: &v3.DecideApprovalRequest{Decision: &v3.ApprovalDecision{ApprovalId: "ap"}}}}
	first := make(chan *v3.CommandResult, 1)
	started, release := make(chan struct{}), make(chan struct{})
	var count atomic.Int32
	run := func() *v3.CommandResult {
		if count.Add(1) == 1 {
			close(started)
			<-release
		}
		return &v3.CommandResult{CmdId: cmd.CmdId, Ok: true, Body: &v3.CommandResult_DecideApproval{DecideApproval: &v3.DecideApprovalResponse{Approval: &v3.Approval{ApprovalId: "sensitive-token"}}}}
	}
	ctx := t.Context()
	go func() { first <- b.once(ctx, "A", cmd, run) }()
	<-started
	different := proto.Clone(cmd).(*v3.Command)
	different.GetDecideApproval().Decision.ApprovalId = "other"
	if r := b.once(ctx, "A", different, run); r.GetError().GetCode() != w.ErrorCode_ERROR_CODE_CONFLICT {
		t.Fatal(r)
	}
	same := proto.Clone(cmd).(*v3.Command)
	same.SentAtMs = 987
	followers := make(chan *v3.CommandResult, 20)
	for range 20 {
		go func() { followers <- b.once(ctx, "A", same, run) }()
	}
	select {
	case res := <-followers:
		t.Fatal("duplicate did not wait", res)
	case <-time.After(20 * time.Millisecond):
	}
	close(release)
	if r := <-first; !r.Ok || r.GetDecideApproval().IdempotentReplay {
		t.Fatal(r)
	}
	for range 20 {
		if r := <-followers; !r.GetDecideApproval().GetIdempotentReplay() {
			t.Fatal(r)
		}
	}
	b = NewBridge(b.kernel, nil, nil, "")
	if r := b.once(ctx, "A", same, run); !r.GetDecideApproval().GetIdempotentReplay() {
		t.Fatal(r)
	}
	if r := b.once(ctx, "A", different, run); r.GetError().GetCode() != w.ErrorCode_ERROR_CODE_CONFLICT {
		t.Fatal(r)
	}
	if r := b.once(ctx, "B", cmd, run); !r.Ok || r.GetDecideApproval().IdempotentReplay || count.Load() != 2 {
		t.Fatal(r, count.Load())
	}
	raw, found, err := st.GetIdempotency(commandKey("A", cmd.CmdId))
	if err != nil || !found || bytes.Contains(raw, []byte("sensitive-token")) || !bytes.HasPrefix(raw, []byte("enc:v1:")) {
		t.Fatal("receipt not protected")
	}
	for _, id := range []string{"", strings.Repeat("x", 129)} {
		bad := proto.Clone(cmd).(*v3.Command)
		bad.CmdId = id
		if r := b.once(ctx, "A", bad, run); r.GetError().GetCode() != w.ErrorCode_ERROR_CODE_INVALID_ARGUMENT {
			t.Fatal(r)
		}
	}
}

func TestMutationCoverageAndChunkLimits(t *testing.T) {
	var cmd v3.Command
	m := cmd.ProtoReflect()
	fields := m.Descriptor().Oneofs().ByName("body").Fields()
	count := 0
	for i := 0; i < fields.Len(); i++ {
		f := fields.Get(i)
		m.Mutable(f)
		if isIdempotentWrite(&cmd) {
			count++
		}
	}
	if count != 28 {
		t.Fatal(count)
	}
	for src, want := range map[access.ConnSource]uint32{access.SourceRelay: 64 << 10, access.SourceLAN: 256 << 10, access.SourceLoopback: 256 << 10} {
		if chunkLimit(src, 0) != want || chunkLimit(src, 1<<30) != want || chunkLimit(src, 2048) != 2048 {
			t.Fatal(src)
		}
	}
}

func TestReceiptFinalization(t *testing.T) {
	b, st := commandFixture(t, ":memory:")
	cmd := &v3.Command{CmdId: "chunk", Body: &v3.Command_UploadBlobChunk{UploadBlobChunk: &v3.UploadBlobChunkRequest{Data: []byte("chunk")}}}
	success := func() *v3.CommandResult { return &v3.CommandResult{CmdId: cmd.CmdId, Ok: true, AppliedRev: 42} }
	never := func() *v3.CommandResult { t.Fatal("repeated mutation"); return nil }
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if r := b.once(ctx, "A", cmd, func() *v3.CommandResult { cancel(); return success() }); !r.Ok {
		t.Fatal(r)
	}
	b = NewBridge(b.kernel, nil, nil, "")
	if r := b.once(t.Context(), "A", cmd, never); !r.Ok || r.AppliedRev != 42 {
		t.Fatal(r)
	}
	for _, code := range []w.ErrorCode{w.ErrorCode_ERROR_CODE_TIMEOUT, w.ErrorCode_ERROR_CODE_INTERNAL, w.ErrorCode_ERROR_CODE_UNSPECIFIED, w.ErrorCode_ERROR_CODE_CONFLICT, w.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE} {
		cmd.CmdId = code.String()
		if r := b.once(t.Context(), "A", cmd, func() *v3.CommandResult { return &v3.CommandResult{Error: &w.ProtocolError{Code: code}} }); r.Ok {
			t.Fatal(r)
		}
		if code == w.ErrorCode_ERROR_CODE_CONFLICT || code == w.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE {
			if r := b.once(t.Context(), "A", cmd, success); !r.Ok {
				t.Fatal(r)
			}
		} else {
			if _, pending, err := st.CommandReceipt(commandKey("A", cmd.CmdId)); err != nil || !pending {
				t.Fatal(err)
			}
			if r := b.once(t.Context(), "A", cmd, never); r.GetError().GetCode() != w.ErrorCode_ERROR_CODE_CONFLICT {
				t.Fatal(r)
			}
		}
	}
}

func TestPendingCreateRecovery(t *testing.T) {
	b, st := commandFixture(t, ":memory:")
	cmd := &v3.Command{CmdId: "new", Body: &v3.Command_SubmitInput{SubmitInput: &v3.SubmitInputRequest{Target: &v3.SubmitInputRequest_NewSession{NewSession: &v3.NewSessionTarget{AgentId: "fake"}}}}}
	key := commandKey("A", cmd.CmdId)
	digest, _ := digestCommand(cmd)
	if ok, err := st.ReserveCommand(key, digest[:], 1); !ok || err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := st.PruneIdempotency(100); err != nil {
			t.Fatal(err)
		}
		r := b.once(t.Context(), "A", cmd, func() *v3.CommandResult { t.Fatal("created again"); return nil })
		if r.GetError().GetCode() != w.ErrorCode_ERROR_CODE_CONFLICT {
			t.Fatal(r)
		}
	}
	create := "create:" + strings.TrimPrefix(key, "cmd:")
	payload, err := json.Marshal(kernel.SubmitInputParams{DeviceID: "A", NewSession: &kernel.NewSessionParams{AgentID: "fake"}})
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(map[string]any{"status": "done", "payload": sha256.Sum256(payload), "result": kernel.SubmitInputResult{SessionID: "fake:existing"}})
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := st.ClaimCreate(create, data, 1); err != nil || !ok {
		t.Fatal(err)
	}
	if err := st.PruneIdempotency(100); err != nil {
		t.Fatal(err)
	}
	if _, found, err := st.GetIdempotency(create); err != nil || !found {
		t.Fatal("lost recovery record", err)
	}
	never := func() *v3.CommandResult { t.Fatal("repeated creation"); return nil }
	for range 2 {
		r := b.once(t.Context(), "A", cmd, never)
		if !r.Ok || r.GetSubmitInput().GetSessionId() != "fake:existing" {
			t.Fatal(r)
		}
		if err := st.PruneIdempotency(100); err != nil {
			t.Fatal(err)
		}
		if _, found, err := st.GetIdempotency(create); err != nil || found {
			t.Fatal("completed recovery record retained", err)
		}
	}
}
