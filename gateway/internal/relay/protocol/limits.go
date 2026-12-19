package protocol

import "time"

const (
	MaxFrameBytes        = 4 << 20
	MaxControlBytes      = 64 << 10
	MaxDevicesPerHost    = 64
	MaxChallengeWindowMs = 60_000
	MaxOpenDataWindowMs  = 60_000

	DefaultAuthTimeout  = 5 * time.Second
	DefaultOpenTimeout  = 10 * time.Second
	DefaultWriteTimeout = 15 * time.Second
	DefaultPingInterval = 15 * time.Second
	DefaultPongTimeout  = 45 * time.Second
)
