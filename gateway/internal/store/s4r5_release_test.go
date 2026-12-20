package store

import "testing"

func TestS4R5UpgradeSteerRevisions(t *testing.T) {
	for _, version := range []string{"v6", "v7"} {
		t.Run(version, func(t *testing.T) {
			path := t.TempDir() + "/queue.db"
			if version == "v6" {
				mustOK(t, legacyDB(t, path).Close())
			} else {
				s, err := Open(path)
				mustOK(t, err)
				execute(t, s.writeDB, `ALTER TABLE queue_items DROP COLUMN edit_rev;
 ALTER TABLE queue_items DROP COLUMN steer_rev;
 INSERT INTO queue_items(item_id,session_id,position,created_at_ms,updated_at_ms)
 VALUES('ordinary','sid',0,4,5)`)
				mustOK(t, s.Close())
			}
			s, err := Open(path)
			mustOK(t, err)
			q, err := s.LoadQueueState("sid")
			mustOK(t, err)
			if len(q.Items) != 1 || q.Items[0].ItemID != "ordinary" || q.Items[0].SteerRev != nil || q.Items[0].EditRev != 0 {
				t.Fatal(q)
			}
			q.Items[0].EditRev = 3
			q.Items[0].SteerRev = new(uint64(2))
			mustOK(t, s.SaveQueueState(q))
			mustOK(t, s.Close())
			s, err = Open(path)
			mustOK(t, err)
			defer s.Close()
			q, err = s.LoadQueueState("sid")
			mustOK(t, err)
			if len(q.Items) != 1 || q.Items[0].EditRev != 3 || q.Items[0].SteerRev == nil || *q.Items[0].SteerRev != 2 ||
				scalar[int](t, s.readDB, "PRAGMA user_version") != 7 {
				t.Fatal(q)
			}
		})
	}
}
