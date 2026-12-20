package store

import "testing"

func TestS4R4QuotaBlockTimeAcrossUpgrade(t *testing.T) {
	path := t.TempDir() + "/queue.db"
	db, err := Open(path)
	mustOK(t, err)
	execute(t, db.writeDB, `DROP TABLE queue_quota_blocks;
 INSERT INTO queue_meta(session_id, quota_blocked) VALUES ('s',1);`)
	mustOK(t, db.Close())

	// A legacy block has no recorded time. Subsequent exhaustions replace
	// the timestamp, and recovery clears it even after reopening the store.
	var previous int64
	blocked := true
	for _, next := range []int64{100, 200, 0, 0} {
		db, err = Open(path)
		mustOK(t, err)
		q, err := db.LoadQueueState("s")
		mustOK(t, err)
		if q.BlockedAtMs != previous || q.QuotaBlocked != blocked {
			t.Fatal(previous, q)
		}
		q.QuotaBlocked = next > 0
		q.BlockedAtMs = next
		mustOK(t, db.SaveQueueState(q))
		mustOK(t, db.Close())
		previous, blocked = next, q.QuotaBlocked
	}
}
