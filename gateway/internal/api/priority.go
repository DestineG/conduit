package api

import (
	"github.com/conduit-dev/conduit/gateway/internal/access"
	v3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"google.golang.org/protobuf/proto"
)

// Keep all knowledge of the opaque application frame on the API side.
func (b *Bridge) ClassifyPayload(payload []byte) access.Priority {
	p, _ := b.PayloadSchedule(payload)
	return p
}

// PayloadSchedule returns priority and an optional per-connection ordering key.
func (b *Bridge) PayloadSchedule(payload []byte) (access.Priority, string) {
	var env v3.AppEnvelope
	if proto.Unmarshal(payload, &env) != nil {
		return access.PriorityNormal, ""
	}
	switch env.GetCommand().GetBody().(type) {
	case *v3.Command_SetSessionConfig, *v3.Command_AckAttention, *v3.Command_AckNotification, *v3.Command_DecideApproval, *v3.Command_CancelTurn, *v3.Command_RespondInput, *v3.Command_ResolveDispatchConfirmation, *v3.Command_SetQueuePaused, *v3.Command_CancelAccountLogin:
		return access.PriorityHigh, ""
	case *v3.Command_AttachSession:
		return access.PriorityNormal, env.GetCommand().GetAttachSession().GetSessionId()
	case *v3.Command_DetachSession:
		return access.PriorityNormal, env.GetCommand().GetDetachSession().GetSessionId()
	case *v3.Command_GetDirectorySnapshot, *v3.Command_FetchHistoryPage, *v3.Command_UploadBlobChunk, *v3.Command_FetchBlob, *v3.Command_ReadFileChunk, *v3.Command_GetImageThumbnail, *v3.Command_PrepareFileAccess:
		return access.PriorityBulk, ""
	}
	return access.PriorityNormal, ""
}

func (b *Bridge) RejectBusy(c *access.Conn, p []byte) {
	var env v3.AppEnvelope
	if proto.Unmarshal(p, &env) != nil || env.GetCommand() == nil {
		_ = c.Close()
		return
	}
	res := errResult(env.GetCommand().CmdId, model.NewError(model.ErrorCodeRateLimited, "too many outstanding commands"))
	res.Error.Retryable = true
	_ = b.sendApp(c, &v3.AppEnvelope{Body: &v3.AppEnvelope_CommandResult{CommandResult: res}})
}

func sendOrdered(c *access.Conn, p access.Priority, env *v3.AppEnvelope) error {
	raw, err := proto.Marshal(env)
	if err != nil {
		return err
	}
	return c.SendOrdered(raw, p)
}
