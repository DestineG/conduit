package clock

import (
	"sync"
	"time"
)

// Clock abstracts wall time for deterministic kernel and reducer testing.
type Clock interface {
	Now() time.Time
	NowMs() int64
}

// SystemClock uses the OS wall clock.
type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now() }
func (SystemClock) NowMs() int64   { return time.Now().UnixMilli() }

// Real returns the default system clock.
func Real() Clock { return SystemClock{} }

// FakeClock is a thread-safe manually controlled clock for unit tests.
type FakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func NewFake(start time.Time) *FakeClock {
	return &FakeClock{now: start}
}

func (f *FakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

func (f *FakeClock) NowMs() int64 {
	return f.Now().UnixMilli()
}

func (f *FakeClock) Advance(d time.Duration) time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
	return f.now
}

func (f *FakeClock) Set(t time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = t
}
