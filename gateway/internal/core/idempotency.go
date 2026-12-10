package core

import (
	"time"

	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"google.golang.org/protobuf/proto"
)

// withIdempotency deduplicates write commands keyed by cmd.CmdId using SQLite
// idempotency_keys_v2. Successful CommandResults are cached so retries after
// mobile network drops return the exact same result without double-executing.
func (g *Gateway) withIdempotency(cmd *conduitv2.Command, sessionID, kind string, fn func() *conduitv2.CommandResult) *conduitv2.CommandResult {
	if cmd == nil || cmd.CmdId == "" {
		return fn()
	}

	if raw, hit, err := g.store.GetIdempotencyResult(cmd.CmdId); err == nil && hit {
		var cached conduitv2.CommandResult
		if err := proto.Unmarshal(raw, &cached); err == nil {
			cached.CmdId = cmd.CmdId
			return &cached
		}
	}

	res := fn()
	if res != nil && res.Ok {
		if raw, err := proto.Marshal(res); err == nil {
			_ = g.store.PutIdempotencyResult(cmd.CmdId, sessionID, kind, raw, time.Now().UnixMilli())
		}
	}
	return res
}
