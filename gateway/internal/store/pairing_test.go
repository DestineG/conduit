package store

import (
	"crypto/ed25519"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPairingDeviceLimit(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	newDevice := func() *Device {
		pub, _, _ := ed25519.GenerateKey(nil)
		return &Device{DeviceID: DeriveID(pub), Ed25519Pub: pub}
	}
	var existing *Device
	for range 64 {
		existing = newDevice()
		if err := st.UpsertDevice(existing); err != nil {
			t.Fatal(err)
		}
	}
	pair := func(ticket *PairingTicketRecord, d *Device, want error) {
		t.Helper()
		ok, err := st.ConsumePairingTicketAndUpsertDeviceWithLimit(t.Context(), ticket.TicketID, d, 64)
		if ok != (want == nil) || !errors.Is(err, want) {
			t.Fatalf("ok=%v err=%v want=%v", ok, err, want)
		}
	}
	ticket, err := st.CreatePairingTicket(time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	pair(ticket, existing, nil)
	ticket, err = st.CreatePairingTicket(time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	next := newDevice()
	pair(ticket, next, ErrDeviceLimitReached)
	if ok, err := st.RevokeDevice(existing.DeviceID, time.Now().UnixMilli()); err != nil || !ok {
		t.Fatal(err)
	}
	pair(ticket, next, nil)
}

func TestAtomicTicketRollbackAndRace(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ticket, err := st.CreatePairingTicket(time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.writeDB.Exec("CREATE TRIGGER fail_pair BEFORE INSERT ON devices BEGIN SELECT RAISE(ABORT, 'rejected'); END"); err != nil {
		t.Fatal(err)
	}
	pub, _, _ := ed25519.GenerateKey(nil)
	d := &Device{DeviceID: DeriveID(pub), Ed25519Pub: pub}
	if ok, err := st.ConsumePairingTicketAndUpsertDevice(t.Context(), ticket.TicketID, d); ok || err == nil {
		t.Fatal("missing rollback")
	}
	if _, err := st.writeDB.Exec("DROP TRIGGER fail_pair"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var won atomic.Int32
	for range 12 {
		wg.Go(func() {
			ok, err := st.ConsumePairingTicketAndUpsertDevice(t.Context(), ticket.TicketID, d)
			if err != nil {
				t.Error(err)
			} else if ok {
				won.Add(1)
			}
		})
	}
	wg.Wait()
	if won.Load() != 1 {
		t.Fatal(won.Load())
	}
	if _, err := st.GetDevice(d.DeviceID); err != nil {
		t.Fatal(err)
	}
}
