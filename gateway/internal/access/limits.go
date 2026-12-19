package access

import (
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/relay/protocol"
)

const (
	LANFrameLimit        = 16 << 20
	RelayFrameLimit      = protocol.MaxFrameBytes
	WireOverheadReserve  = 256
	LANChunkLimit        = 256 << 10
	RelayChunkLimit      = 64 << 10
	UploadIdleTTL        = 30 * time.Minute
	MaxHookPayloadBytes  = 2 << 20
	DefaultWSPort        = 18420
	DefaultDiscoveryPort = 18421

	DefaultRelayDialTimeout        = 10 * time.Second
	DefaultRelayChallengeTimeout   = 10 * time.Second
	DefaultRelayOpenDataTimeout    = 15 * time.Second
	DefaultRelayControlAckTimeout  = 10 * time.Second
	DefaultSessionWriteTimeout     = 15 * time.Second
	DefaultSessionHandshakeTimeout = 15 * time.Second
)

// Treat these arrays as read-only. Copy them for per-session adjustments.
var (
	PriorityQueueSlots   = [3]int{32, 64, 16}
	PriorityQueueWeights = [3]int{8, 4, 1}
)
