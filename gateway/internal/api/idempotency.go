package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	v3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	w "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"google.golang.org/protobuf/proto"
)

func isIdempotentWrite(cmd *v3.Command) bool {
	switch cmd.Body.(type) {
	case *v3.Command_SubmitInput,
		*v3.Command_PutDraft,
		*v3.Command_EditQueueItem,
		*v3.Command_MoveQueueItem,
		*v3.Command_RemoveQueueItem,
		*v3.Command_PullQueueItemToDraft,
		*v3.Command_FlushQueueItem,
		*v3.Command_SetQueuePaused,
		*v3.Command_ResolveDispatchConfirmation,
		*v3.Command_CancelTurn,
		*v3.Command_DecideApproval,
		*v3.Command_AckAttention,
		*v3.Command_AckNotification,
		*v3.Command_SetSessionConfig,
		*v3.Command_ExecuteSlashCommand,
		*v3.Command_AnnotateSession,
		*v3.Command_DeleteSession,
		*v3.Command_AddAccount,
		*v3.Command_UpdateAccount,
		*v3.Command_RemoveAccount,
		*v3.Command_StartAccountLogin,
		*v3.Command_CancelAccountLogin,
		*v3.Command_SetAgentDefaultAccount,
		*v3.Command_SwitchSessionAccount,
		*v3.Command_RefreshAccountQuota,
		*v3.Command_TriggerAutomation,
		*v3.Command_UploadBlobChunk,
		*v3.Command_RespondInput:
		return true
	}
	return false
}

// A commandAttempt keeps proof of rejection local to this execution. Only
// the exact error returned by the handler can release the reservation.
type commandAttempt struct {
	*Bridge
	preEffect *w.ProtocolError
}

func (a *commandAttempt) errResult(id string, err error) *v3.CommandResult {
	res := errResult(id, err)
	if de, ok := err.(*model.DomainError); ok && de.PreEffect {
		a.preEffect = res.Error
	}
	return res
}

type commandFlight struct {
	digest [32]byte
	done   chan struct{}
	result *v3.CommandResult
}

type receipt struct {
	Key    string
	Digest [32]byte
	Result []byte
}

func commandKey(device, id string) string {
	raw, _ := json.Marshal([2]string{device, id})
	return fmt.Sprintf("cmd:%x", sha256.Sum256(raw))
}

func digestCommand(cmd *v3.Command) ([32]byte, error) {
	normalized := proto.Clone(cmd).(*v3.Command)
	normalized.CmdId = ""
	normalized.SentAtMs = 0
	raw, err := proto.MarshalOptions{Deterministic: true}.MarshalAppend([]byte("conduit-cmd-v1"), normalized)
	return sha256.Sum256(raw), err
}

func replay(res *v3.CommandResult) *v3.CommandResult {
	copy := proto.Clone(res).(*v3.CommandResult)
	// This is the only replay field in the frozen v3 schema.
	if approval := copy.GetDecideApproval(); approval != nil {
		approval.IdempotentReplay = true
	}
	return copy
}

func (b *Bridge) once(ctx context.Context, device string, cmd *v3.Command, execute func(*commandAttempt) *v3.CommandResult) *v3.CommandResult {
	fail := func(code model.ErrorCode, msg string) *v3.CommandResult {
		return errResult(cmd.CmdId, model.NewError(code, msg))
	}
	conflict := func() *v3.CommandResult {
		return fail(model.ErrorCodeConflict, "command id already used with a different request")
	}
	internal := func() *v3.CommandResult { return fail(model.ErrorCodeInternal, "command receipt unavailable") }
	if len(cmd.CmdId) < 1 || len(cmd.CmdId) > 128 || device == "" {
		return fail(model.ErrorCodeInvalidArgument, "invalid device or command id")
	}
	key := commandKey(device, cmd.CmdId)
	digest, err := digestCommand(cmd)
	if err != nil {
		return fail(model.ErrorCodeInvalidArgument, "invalid command")
	}
	flight := &commandFlight{digest: digest, done: make(chan struct{})}
	if value, loaded := b.flights.LoadOrStore(key, flight); loaded {
		other := value.(*commandFlight)
		if digest != other.digest {
			return conflict()
		}
		select {
		case <-ctx.Done():
			return errResult(cmd.CmdId, ctx.Err())
		case <-other.done:
			return replay(other.result)
		}
	}
	defer b.flights.Delete(key)
	defer close(flight.done)
	flight.result = internal()
	st := b.kernel.Store()
	claimed, err := st.ReserveCommand(key, digest[:], time.Now().UnixMilli())
	if err != nil {
		return flight.result
	}
	if !claimed {
		raw, pending, err := st.CommandReceipt(key)
		if err != nil {
			return flight.result
		}
		if pending {
			if !bytes.Equal(raw, digest[:]) {
				flight.result = conflict()
				return flight.result
			}
			// Only creation has its own durable staged recovery protocol.
			if cmd.GetSubmitInput().GetNewSession() == nil {
				flight.result = fail(model.ErrorCodeConflict, "该指令上次中断状态未明，请刷新确认后再决定是否重发")
				return flight.result
			}
		} else {
			data, err := b.kernel.Accounts().OpenReceipt(string(raw))
			var rec receipt
			if err != nil || json.Unmarshal(data, &rec) != nil || rec.Key != key {
				return flight.result
			}
			if rec.Digest != digest {
				flight.result = conflict()
				return flight.result
			}
			var res v3.CommandResult
			if proto.Unmarshal(rec.Result, &res) != nil || res.CmdId != cmd.CmdId {
				return flight.result
			}
			flight.result = replay(&res)
			return flight.result
		}
	}
	attempt := &commandAttempt{Bridge: b}
	var res *v3.CommandResult
	if claimed {
		res = execute(attempt)
	} else {
		res = attempt.submitCommand(ctx, device, cmd, true)
	}
	if !res.Ok {
		// A failed recovery says nothing about the original mutation.
		if claimed && ctx.Err() == nil && attempt.noEffect(res.Error) {
			if err := st.FinishCommand(key, digest[:], nil, time.Now().UnixMilli()); err != nil {
				return flight.result
			}
		}
		flight.result = res
		return res
	}
	// A committed mutation needs a durable ACK even after disconnect.
	result, err := proto.Marshal(res)
	if err != nil {
		return flight.result
	}
	data, err := json.Marshal(receipt{key, digest, result})
	if err != nil {
		return flight.result
	}
	sealed, err := b.kernel.Accounts().SealReceipt(data)
	if err != nil {
		return flight.result
	}
	if err := st.FinishCommand(key, digest[:], []byte(sealed), time.Now().UnixMilli()); err != nil {
		return flight.result
	}
	flight.result = res
	return res
}

func (a *commandAttempt) noEffect(e *w.ProtocolError) bool {
	switch e.GetCode() {
	case w.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, w.ErrorCode_ERROR_CODE_UNAUTHORIZED,
		w.ErrorCode_ERROR_CODE_FORBIDDEN, w.ErrorCode_ERROR_CODE_NOT_FOUND,
		w.ErrorCode_ERROR_CODE_UNSUPPORTED_CAPABILITY,
		w.ErrorCode_ERROR_CODE_RATE_LIMITED,
		w.ErrorCode_ERROR_CODE_QUOTA_EXHAUSTED, w.ErrorCode_ERROR_CODE_ACCOUNT_AUTH_REQUIRED:
		return true
	case w.ErrorCode_ERROR_CODE_CONFLICT, w.ErrorCode_ERROR_CODE_AGENT_UNAVAILABLE,
		w.ErrorCode_ERROR_CODE_TIMEOUT, w.ErrorCode_ERROR_CODE_INTERNAL:
		return a.preEffect == e
	}
	return false
}
