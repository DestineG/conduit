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
	"github.com/conduit-dev/conduit/gateway/internal/agent"
	"github.com/conduit-dev/conduit/gateway/internal/driver"
	v3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	w "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	"github.com/conduit-dev/conduit/gateway/internal/kernel"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/secrets"
	"github.com/conduit-dev/conduit/gateway/internal/projection"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/conduit-dev/conduit/gateway/internal/vfs"
	"google.golang.org/protobuf/proto"
)

func commandFixture(t *testing.T, path string) (*Bridge, *store.Store) {
	t.Helper()
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	proj, _ := projection.NewEngine(st, time.Second)
	box, _ := secrets.NewEphemeralBox()
	svc := agent.New(t.TempDir(), nil)
	k := kernel.New(st, nil, nil, svc, proj, vfs.NewService(st, t.TempDir()), nil)
	t.Cleanup(k.Close)
	seedAPI(t, k, "inv")
	return NewBridge(k, nil, nil, "", box), st
}

func TestCommandFailureAndInterruption(t *testing.T) {
	path := filepath.Join(t.TempDir(), "commands.db")
	cmd := &v3.Command{CmdId: "retry", Body: &v3.Command_SubmitInput{SubmitInput: &v3.SubmitInputRequest{Text: "hello"}}}
	ctx := t.Context()
	t.Run("interrupt", func(t *testing.T) {
		b, st := commandFixture(t, path)
		run := func(*commandAttempt) *v3.CommandResult { return &v3.CommandResult{CmdId: cmd.CmdId, Ok: true} }
		if r := b.once(ctx, "A", cmd, func(*commandAttempt) *v3.CommandResult {
			return &v3.CommandResult{CmdId: cmd.CmdId, Error: &w.ProtocolError{Code: w.ErrorCode_ERROR_CODE_INVALID_ARGUMENT}}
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
		if r := b.once(canceled, "A", cmd, func(a *commandAttempt) *v3.CommandResult {
			if _, pending, err := st.CommandReceipt(key); err != nil || !pending {
				t.Fatal("mutation started before reservation", err)
			}
			cancel()
			return a.errResult(cmd.CmdId, &model.DomainError{Code: model.ErrorCodeConflict, PreEffect: true})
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
		r := restarted.once(ctx, "A", cmd, func(*commandAttempt) *v3.CommandResult { t.Fatal("repeated uncertain mutation"); return nil })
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
	run := func(*commandAttempt) *v3.CommandResult {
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
	b = NewBridge(b.kernel, nil, nil, "", b.receipts.box)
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
	if count != 21 {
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
	success := func() *v3.CommandResult {
		return &v3.CommandResult{CmdId: cmd.CmdId, Ok: true, AppliedRev: 42}
	}
	never := func(*commandAttempt) *v3.CommandResult { t.Fatal("repeated mutation"); return nil }
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if r := b.once(ctx, "A", cmd, func(*commandAttempt) *v3.CommandResult { cancel(); return success() }); !r.Ok {
		t.Fatal(r)
	}
	b = NewBridge(b.kernel, nil, nil, "", b.receipts.box)
	if r := b.once(t.Context(), "A", cmd, never); !r.Ok || r.AppliedRev != 42 {
		t.Fatal(r)
	}
	for _, code := range []w.ErrorCode{w.ErrorCode_ERROR_CODE_TIMEOUT, w.ErrorCode_ERROR_CODE_INTERNAL, w.ErrorCode_ERROR_CODE_UNSPECIFIED, w.ErrorCode_ERROR_CODE_CONFLICT, w.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE} {
		cmd.CmdId = code.String()
		if r := b.once(t.Context(), "A", cmd, func(*commandAttempt) *v3.CommandResult { return &v3.CommandResult{Error: &w.ProtocolError{Code: code}} }); r.Ok {
			t.Fatal(r)
		}
		if _, pending, err := st.CommandReceipt(commandKey("A", cmd.CmdId)); err != nil || !pending {
			t.Fatalf("%v: expected pending receipt, got %v, %v", code, pending, err)
		}
		if r := b.once(t.Context(), "A", cmd, never); r.GetError().GetCode() != w.ErrorCode_ERROR_CODE_CONFLICT || r.Error.DetailJson != "" {
			t.Fatal(r)
		}
	}
}

func TestCommandEffectProof(t *testing.T) {
	b, st := commandFixture(t, ":memory:")
	for _, code := range []model.ErrorCode{model.ErrorCodeConflict, model.ErrorCodeAgentUnavailable, model.ErrorCodeInternal, model.ErrorCodeTimeout} {
		for _, pre := range []bool{false, true} {
			id := w.ErrorCode(code).String()
			if pre {
				id += "-pre"
			}
			cmd := &v3.Command{CmdId: id, Body: &v3.Command_UploadBlobChunk{UploadBlobChunk: &v3.UploadBlobChunkRequest{}}}
			de := model.NewError(code, "rejected")
			de.PreEffect = pre
			if pre && code == model.ErrorCodeConflict {
				de.DetailJSON = `{"reason":"upload_staging_lost"}`
			}
			writes := 0
			first := b.once(t.Context(), "A", cmd, func(a *commandAttempt) *v3.CommandResult {
				if !pre {
					writes++
				}
				return a.errResult(id, de)
			})
			if first.GetError().GetCode() != w.ErrorCode(code) || first.Error.DetailJson != de.DetailJSON {
				t.Fatal(id, first)
			}
			if _, found, err := st.GetIdempotency(commandKey("A", id)); err != nil || found == pre {
				t.Fatal(id, found, err)
			}
			retry := b.once(t.Context(), "A", cmd, func(*commandAttempt) *v3.CommandResult {
				writes++
				return &v3.CommandResult{CmdId: id, Ok: true}
			})
			if writes != 1 || retry.Ok != pre || !pre && (retry.GetError().GetCode() != w.ErrorCode_ERROR_CODE_CONFLICT || retry.Error.DetailJson != "") {
				t.Fatal(id, writes, retry)
			}
		}
	}
}

type disconnectDriver struct {
	driver.Driver
	rt *disconnectRuntime
}

func (d disconnectDriver) ID() string { return "codex" }
func (d disconnectDriver) Capabilities() model.Capabilities {
	return model.Capabilities{CreateSession: true, SendMessage: true}
}

func (d disconnectDriver) OpenRuntime(context.Context, driver.RuntimeEnv) (driver.Runtime, error) {
	if d.rt.failAt == "open" {
		return nil, d.rt.disconnect
	}
	return d.rt, nil
}

type disconnectRuntime struct {
	driver.Runtime
	failAt     string
	disconnect *model.DomainError
	writes     int
}

func (r *disconnectRuntime) Start(context.Context, driver.FactSink) error { return nil }
func (r *disconnectRuntime) Stop() error                                  { return nil }
func (r *disconnectRuntime) GetControlCatalog(context.Context, string, string) (*model.ControlCatalog, error) {
	if r.failAt == "catalog" {
		return nil, r.disconnect
	}
	return &model.ControlCatalog{}, nil
}

func (r *disconnectRuntime) CreateSession(context.Context, driver.CreateSessionReq) (driver.CreateSessionResult, error) {
	r.writes++
	if r.failAt == "write" {
		return driver.CreateSessionResult{}, r.disconnect
	}
	return driver.CreateSessionResult{NativeID: "one", InitialPromptDispatched: true, Capabilities: model.Capabilities{SendMessage: true}}, nil
}

func TestCreateDisconnectRetry(t *testing.T) {
	for _, stage := range []string{"open", "catalog", "write"} {
		t.Run(stage, func(t *testing.T) {
			b, st := commandFixture(t, ":memory:")
			rt := &disconnectRuntime{failAt: stage, disconnect: model.NewRetryableError(model.ErrorCodeAgentUnavailable, "disconnected")}
			b.kernel.Agents().RegisterDriver(disconnectDriver{rt: rt})
			if err := b.kernel.LoadSources(t.Context()); err != nil {
				t.Fatal(err)
			}
			target := &v3.NewSessionTarget{AgentId: "codex", InitialConfig: &v3.SessionConfig{Model: &v3.ModelSelection{ModelId: "test"}}}
			cmd := &v3.Command{CmdId: "new", Body: &v3.Command_SubmitInput{SubmitInput: &v3.SubmitInputRequest{
				Text: "hello", Target: &v3.SubmitInputRequest_NewSession{NewSession: target},
			}}}
			submit := func() *v3.CommandResult {
				return b.once(t.Context(), "A", cmd, func(a *commandAttempt) *v3.CommandResult {
					return a.submitCommand(t.Context(), "A", cmd, false)
				})
			}
			if r := submit(); r.GetError().GetCode() != w.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE || !r.Error.Retryable || rt.disconnect.PreEffect {
				t.Fatal("expected unchanged adapter error", r, rt.disconnect.PreEffect)
			}
			key := commandKey("A", cmd.CmdId)
			for _, id := range []string{key, "create:" + strings.TrimPrefix(key, "cmd:")} {
				if _, found, err := st.GetIdempotency(id); err != nil || found != (stage == "write") {
					t.Fatalf("%s found=%v err=%v", id, found, err)
				}
			}
			rt.failAt = ""
			r := submit()
			if stage == "write" {
				if _, pending, err := st.CommandReceipt(key); err != nil || !pending || r.GetError().GetCode() != w.ErrorCode_ERROR_CODE_CONFLICT {
					t.Fatal("lost pending command after ambiguous write", pending, err, r)
				}
			} else if !r.Ok || r.GetSubmitInput().GetSessionId() != "codex:one" {
				t.Fatal("unchanged retry failed", r)
			}
			if rt.writes != 1 {
				t.Fatal("native creates", rt.writes)
			}
		})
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
		r := b.once(t.Context(), "A", cmd, func(*commandAttempt) *v3.CommandResult { t.Fatal("created again"); return nil })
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
	never := func(*commandAttempt) *v3.CommandResult { t.Fatal("repeated creation"); return nil }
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

func TestRetryUploadAfterStagingLoss(t *testing.T) {
	b, st := commandFixture(t, ":memory:")
	b.kernel.IngestFact(model.FactSessionDiscovered{
		FactMeta: model.FactMeta{SID: "inv:user", AgentID: "inv", NativeID: "user", SourceID: b.kernel.Agents().Standard("inv")}, Kind: model.SessionKindUser,
	})
	upload := func(id string, offset int64) *v3.CommandResult {
		cmd := &v3.Command{CmdId: id, Body: &v3.Command_UploadBlobChunk{UploadBlobChunk: &v3.UploadBlobChunkRequest{
			SessionId: "inv:user", UploadId: "upload", Filename: "note.txt", TotalSizeBytes: 2, Offset: offset, Data: []byte("a"), IsLast: offset == 1,
		}}}
		return b.once(t.Context(), "A", cmd, func(a *commandAttempt) *v3.CommandResult { return a.execute(t.Context(), nil, cmd) })
	}
	if r := upload("last", 1); r.GetError().GetCode() != w.ErrorCode_ERROR_CODE_CONFLICT || r.Error.DetailJson != `{"reason":"upload_staging_lost"}` {
		t.Fatal(r)
	}
	if _, found, err := st.GetIdempotency(commandKey("A", "last")); err != nil || found {
		t.Fatal("staging loss retained claim", err)
	}
	if r := upload("first", 0); !r.Ok {
		t.Fatal(r)
	}
	if r := upload("last", 1); !r.Ok || !r.GetUploadBlobChunk().GetCompleted() {
		t.Fatal(r)
	}
}

func (d disconnectDriver) Info() model.AgentInfo {
	return model.AgentInfo{AgentID: d.ID(), Available: true, DefaultCapabilities: d.Capabilities()}
}

type fixtureDriver struct {
	disconnectDriver
	id string
}

func (d fixtureDriver) ID() string            { return d.id }
func (d fixtureDriver) Info() model.AgentInfo { return model.AgentInfo{AgentID: d.id, Available: true} }
func seedAPI(t *testing.T, k *kernel.Kernel, id string) {
	k.Agents().RegisterDriver(fixtureDriver{id: id})
	if err := k.LoadSources(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func (fixtureDriver) OpenRuntime(context.Context, driver.RuntimeEnv) (driver.Runtime, error) {
	return nil, model.NewError(model.ErrorCodeAgentUnavailable, "fixture offline")
}
