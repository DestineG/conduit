package store

import (
	"crypto/ed25519"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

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
