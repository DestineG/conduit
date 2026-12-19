package server

import (
	"math"
	"testing"
	"time"

	p "github.com/conduit-dev/conduit/gateway/internal/relay/protocol"
	"github.com/gorilla/websocket"
)

func TestInvalidLimits(t *testing.T) {
	entry := newDesktop(t).entry()
	zero := DefaultConfig()
	zero.MaxActive = 0
	for _, c := range []Config{
		zero,
		{MaxUnauth: -1}, {IPMaxUnauth: 65}, {IPBurst: -1}, {GlobalBurst: 1}, {IPRate: math.NaN()}, {GlobalRate: math.Inf(1)},
		{MaxHostActive: 65}, {MaxDeviceActive: 9}, {MaxDevicePending: 5}, {MaxHostPending: 33},
		{AuthTimeout: 61 * time.Second}, {OpenTimeout: time.Minute + time.Millisecond}, {OpenTimeout: time.Nanosecond},
		{PingInterval: 45 * time.Second}, {WriteTimeout: -1}, {PumpMsgRate: -1}, {PumpByteBurst: -1},
		{TrustProxy: "bad-cidr"},
	} {
		c.Domain = domain
		c.Hosts = entry
		if _, err := New(c); err == nil {
			t.Errorf("accepted %+v", c)
		}
	}
}

func TestCustomLimits(t *testing.T) {
	f := newDesktop(t)
	f.start(Config{Domain: domain, Hosts: f.entry(), AuthTimeout: 12 * time.Second, OpenTimeout: 13 * time.Second, MaxDevicePending: 1})
	f.register()
	f.client()
	open := f.read(f.ctrl, "open_data")
	if open.Exp-open.TS != 13000 {
		t.Fatal(open)
	}
	f.fail(f.client(), "busy")
}

func TestPumpPacingExceedsDeadline(t *testing.T) {
	f := newDesktop(t)
	f.start(Config{Domain: domain, Hosts: f.entry(), PumpByteBurst: 4, PumpByteRate: 1, WriteTimeout: time.Second})
	f.register()
	c, d, _ := f.bridge()
	if err := c.WriteMessage(websocket.BinaryMessage, []byte("exceeds burst")); err != nil {
		t.Fatal(err)
	}
	f.closed(d)
}

func TestCustomAdmission(t *testing.T) {
	f := newDesktop(t)
	f.start(Config{Domain: domain, Hosts: f.entry(), AuthTimeout: 12 * time.Second, IPMaxUnauth: 1})
	ch := f.read(f.dial(p.PathClient), "challenge")
	if ch.Exp-ch.TS != 12000 {
		t.Fatal(ch)
	}
	ws, resp, err := websocket.DefaultDialer.Dial(f.base+p.PathClient, nil)
	if ws != nil {
		ws.Close()
	}
	if resp != nil {
		defer resp.Body.Close()
	}
	if err == nil || resp == nil || resp.StatusCode != 429 {
		t.Fatal("ignored IPMaxUnauth", err)
	}
}
