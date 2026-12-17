package antigravity

import (
	"context"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/procx"
)

var VerifiedAgyCommands = map[string]bool{
	"usage":  true,
	"models": true,
}

func (c *SidecarClient) runAgy(ctx context.Context, method string, extra ...string) ([]byte, error) {
	if !VerifiedAgyCommands[method] {
		return nil, model.NewError(model.ErrorCodeUnsupported, "unsupported agy CLI command: "+method)
	}
	if !c.HasAgy() {
		return nil, model.NewError(model.ErrorCodeUnsupported, "agy CLI unavailable")
	}
	return procx.Run(ctx, procx.Spec{Path: c.agyBin, Args: append([]string{method}, extra...), AgentID: AgentID})
}
