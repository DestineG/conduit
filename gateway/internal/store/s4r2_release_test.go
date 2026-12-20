package store

import "testing"

func TestS4R2BackfillQuotaBlock(t *testing.T) {
	path := t.TempDir() + "/queue.db"
	db, err := Open(path)
	mustOK(t, err)
	execute(t, db.writeDB, `ALTER TABLE queue_meta DROP COLUMN quota_blocked;
 INSERT INTO queue_meta(session_id, paused, paused_by_system, paused_for_quota, blocked_model) VALUES
 ('quota',1,1,1,''),('model',0,0,0,'gemini'),('manual',1,0,0,'');`)
	mustOK(t, db.Close())
	for range 2 {
		db, err = Open(path)
		mustOK(t, err)
		for _, id := range []string{"quota", "model", "manual"} {
			q, e := db.LoadQueueState(id)
			mustOK(t, e)
			if q.QuotaBlocked != (id != "manual") {
				t.Fatal(q)
			}
			q.Paused, q.PausedBySystem, q.PausedForQuota = false, false, false
			mustOK(t, db.SaveQueueState(q))
		}
		mustOK(t, db.Close())
	}
}
