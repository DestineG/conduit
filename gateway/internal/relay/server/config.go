package server

import (
	"errors"
	"math"
	"time"

	p "github.com/conduit-dev/conduit/gateway/internal/relay/protocol"
)

// Config literals may omit limits. With DefaultConfig all limits are explicit,
// so setting one to zero fails validation instead of resetting the limit.
type Config struct {
	explicitLimits                       bool
	Domain, Hosts, HostsFile, TrustProxy string
	MaxUnauth                            int
	IPMaxUnauth                          int
	IPRate                               float64
	IPBurst                              int
	GlobalRate                           float64
	GlobalBurst                          int
	MaxActive                            int
	MaxHostActive                        int
	MaxDeviceActive                      int
	MaxPending                           int
	MaxHostPending                       int
	MaxDevicePending                     int
	AuthTimeout                          time.Duration
	OpenTimeout                          time.Duration
	WriteTimeout                         time.Duration // includes pacing for a complete relay frame
	PingInterval                         time.Duration
	PongTimeout                          time.Duration
	PumpMsgRate                          float64
	PumpMsgBurst                         int
	PumpByteRate                         float64
	PumpByteBurst                        int
}

func DefaultConfig() Config {
	return Config{
		explicitLimits:   true,
		MaxUnauth:        64,
		IPMaxUnauth:      4,
		IPRate:           0.5,
		IPBurst:          6,
		GlobalRate:       10,
		GlobalBurst:      32,
		MaxActive:        64,
		MaxHostActive:    8,
		MaxDeviceActive:  2,
		MaxPending:       32,
		MaxHostPending:   4,
		MaxDevicePending: 2,
		AuthTimeout:      p.DefaultAuthTimeout,
		OpenTimeout:      p.DefaultOpenTimeout,
		WriteTimeout:     p.DefaultWriteTimeout,
		PingInterval:     p.DefaultPingInterval,
		PongTimeout:      p.DefaultPongTimeout,
		PumpMsgRate:      256,
		PumpMsgBurst:     512,
		PumpByteRate:     16 << 20,
		PumpByteBurst:    4 << 20,
	}
}

func defaultIfZero[T comparable](v *T, fallback T) {
	var zero T
	if *v == zero {
		*v = fallback
	}
}

func (c *Config) applyDefaults() {
	if c.explicitLimits {
		return
	}
	d := DefaultConfig()
	defaultIfZero(&c.MaxUnauth, d.MaxUnauth)
	defaultIfZero(&c.IPMaxUnauth, d.IPMaxUnauth)
	defaultIfZero(&c.IPRate, d.IPRate)
	defaultIfZero(&c.IPBurst, d.IPBurst)
	defaultIfZero(&c.GlobalRate, d.GlobalRate)
	defaultIfZero(&c.GlobalBurst, d.GlobalBurst)
	defaultIfZero(&c.MaxActive, d.MaxActive)
	defaultIfZero(&c.MaxHostActive, d.MaxHostActive)
	defaultIfZero(&c.MaxDeviceActive, d.MaxDeviceActive)
	defaultIfZero(&c.MaxPending, d.MaxPending)
	defaultIfZero(&c.MaxHostPending, d.MaxHostPending)
	defaultIfZero(&c.MaxDevicePending, d.MaxDevicePending)
	defaultIfZero(&c.AuthTimeout, d.AuthTimeout)
	defaultIfZero(&c.OpenTimeout, d.OpenTimeout)
	defaultIfZero(&c.WriteTimeout, d.WriteTimeout)
	defaultIfZero(&c.PingInterval, d.PingInterval)
	defaultIfZero(&c.PongTimeout, d.PongTimeout)
	defaultIfZero(&c.PumpMsgRate, d.PumpMsgRate)
	defaultIfZero(&c.PumpMsgBurst, d.PumpMsgBurst)
	defaultIfZero(&c.PumpByteRate, d.PumpByteRate)
	defaultIfZero(&c.PumpByteBurst, d.PumpByteBurst)
}

func (c Config) ValidateLimits() error {
	if c.IPMaxUnauth <= 0 || c.IPMaxUnauth > c.MaxUnauth {
		return errors.New("require 0 < max-unauth-ip <= max-unauth")
	}
	if c.MaxDeviceActive <= 0 || c.MaxDeviceActive > c.MaxHostActive || c.MaxHostActive > c.MaxActive {
		return errors.New("require 0 < max-device-active <= max-host-active <= max-active")
	}
	if c.MaxDevicePending <= 0 || c.MaxDevicePending > c.MaxHostPending || c.MaxHostPending > c.MaxPending {
		return errors.New("require 0 < max-device-pending <= max-host-pending <= max-pending")
	}
	for _, rate := range []float64{c.IPRate, c.GlobalRate, c.PumpMsgRate, c.PumpByteRate} {
		if !(rate > 0) || math.IsInf(rate, 0) {
			return errors.New("rates must be finite and positive")
		}
	}
	if c.IPBurst <= 0 || c.GlobalBurst <= 0 || c.PumpMsgBurst <= 0 || c.PumpByteBurst <= 0 {
		return errors.New("bursts must be positive")
	}
	if c.IPRate > c.GlobalRate || c.IPBurst > c.GlobalBurst {
		return errors.New("per-IP rate and burst cannot exceed global limits")
	}
	if c.AuthTimeout < time.Millisecond || c.AuthTimeout > p.MaxChallengeWindowMs*time.Millisecond || c.OpenTimeout < time.Millisecond || c.OpenTimeout > p.MaxOpenDataWindowMs*time.Millisecond {
		return errors.New("auth-timeout and open-timeout must be between 1ms and 60s")
	}
	if c.WriteTimeout <= 0 || c.PingInterval <= 0 || c.PongTimeout <= c.PingInterval {
		return errors.New("require positive write-timeout and 0 < ping-interval < pong-timeout")
	}
	return nil
}
