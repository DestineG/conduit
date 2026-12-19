package access

import (
	"testing"
	"testing/synctest"
)

func TestDetachBeforeReattach(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var order payloadOrder
		attached := true
		release := make(chan struct{})
		detach := order.schedule("s", func() { <-release; attached = false })
		attach := order.schedule("s", func() {
			if attached {
				t.Error("attach overtook detach")
			}
			attached = true
		})
		go attach()
		go detach()
		other := false
		go order.schedule("other", func() { other = true })()
		synctest.Wait()
		if !other {
			t.Fatal("unrelated session blocked")
		}
		close(release)
		synctest.Wait()
		if !attached || len(order.tails) != 0 {
			t.Fatal("subscription lost or order state leaked")
		}
	})
}
