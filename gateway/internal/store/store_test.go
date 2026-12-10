package store

import (
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	_ "modernc.org/sqlite"
)

func TestV1ToV2MigrationPreservesIdentityAndDevices(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "conduit.db")

	// 1. Seed a legacy v1 database (user_version = 0) with host_identity, devices, dismissed_sessions, and v1 sessions.
	rawDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open raw db: %v", err)
	}
	v1Seed := `
CREATE TABLE host_identity (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	host_id TEXT NOT NULL,
	display_name TEXT NOT NULL,
	ed25519_priv BLOB NOT NULL,
	ed25519_pub BLOB NOT NULL,
	created_at_ms INTEGER NOT NULL
);
CREATE TABLE devices (
	device_id TEXT PRIMARY KEY,
	device_name TEXT NOT NULL,
	platform TEXT NOT NULL,
	ed25519_pub BLOB NOT NULL,
	paired_at_ms INTEGER NOT NULL,
	last_seen_at_ms INTEGER NOT NULL,
	revoked_at_ms INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE dismissed_sessions (
	session_id TEXT PRIMARY KEY,
	dismissed_at_ms INTEGER NOT NULL
);
CREATE TABLE sessions (
	session_id TEXT PRIMARY KEY,
	agent_id TEXT NOT NULL,
	native_id TEXT NOT NULL,
	status INTEGER NOT NULL,
	head_seq INTEGER NOT NULL DEFAULT 0,
	pending_approval_count INTEGER NOT NULL DEFAULT 0,
	archived INTEGER NOT NULL DEFAULT 0,
	created_at_ms INTEGER NOT NULL,
	updated_at_ms INTEGER NOT NULL,
	proto_bytes BLOB NOT NULL
);
`
	if _, err := rawDB.Exec(v1Seed); err != nil {
		t.Fatalf("seed v1 schema: %v", err)
	}

	hostPub, hostPriv, _ := ed25519.GenerateKey(rand.Reader)
	hostID := DeriveID(hostPub)
	devPub, _, _ := ed25519.GenerateKey(rand.Reader)
	devID := DeriveID(devPub)

	if _, err := rawDB.Exec(
		`INSERT INTO host_identity (id, host_id, display_name, ed25519_priv, ed25519_pub, created_at_ms) VALUES (1, ?, ?, ?, ?, ?)`,
		hostID, "MyDesktop", []byte(hostPriv), []byte(hostPub), 1700000000000,
	); err != nil {
		t.Fatalf("insert host_identity: %v", err)
	}
	if _, err := rawDB.Exec(
		`INSERT INTO devices (device_id, device_name, platform, ed25519_pub, paired_at_ms, last_seen_at_ms, revoked_at_ms) VALUES (?, ?, ?, ?, ?, ?, 0)`,
		devID, "Pixel 9", "android", []byte(devPub), 1700000001000, 1700000002000,
	); err != nil {
		t.Fatalf("insert device: %v", err)
	}
	if _, err := rawDB.Exec(
		`INSERT INTO dismissed_sessions (session_id, dismissed_at_ms) VALUES (?, ?)`,
		"antigravity:old-dismissed", 1700000003000,
	); err != nil {
		t.Fatalf("insert dismissed: %v", err)
	}
	if _, err := rawDB.Exec(
		`INSERT INTO sessions (session_id, agent_id, native_id, status, head_seq, pending_approval_count, archived, created_at_ms, updated_at_ms, proto_bytes) VALUES ('old:1', 'mock', '1', 1, 5, 0, 0, 1, 2, X'00')`,
	); err != nil {
		t.Fatalf("insert v1 session: %v", err)
	}
	_ = rawDB.Close()

	// 2. Open with v2 Store.
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open v2 store: %v", err)
	}
	defer st.Close()

	ver, err := st.SchemaVersion()
	if err != nil || ver != CurrentSchemaVersion {
		t.Fatalf("expected user_version=%d, got %d (err=%v)", CurrentSchemaVersion, ver, err)
	}

	// Verify host_identity preserved byte-for-byte.
	gotHost, err := st.GetOrCreateHostIdentity("Ignored")
	if err != nil {
		t.Fatalf("GetOrCreateHostIdentity: %v", err)
	}
	if gotHost.HostID != hostID || gotHost.DisplayName != "MyDesktop" {
		t.Fatalf("host identity mismatch: got %+v", gotHost)
	}
	if string(gotHost.Ed25519Pub) != string(hostPub) || string(gotHost.Ed25519Priv) != string(hostPriv) {
		t.Fatalf("host keys altered during migration")
	}

	// Verify paired device preserved.
	gotDev, err := st.GetDevice(devID)
	if err != nil {
		t.Fatalf("GetDevice: %v", err)
	}
	if gotDev.DeviceName != "Pixel 9" || string(gotDev.Ed25519Pub) != string(devPub) {
		t.Fatalf("paired device mismatch: got %+v", gotDev)
	}

	// Verify dismissed_sessions preserved.
	if !st.IsSessionDismissed("antigravity:old-dismissed") {
		t.Fatalf("dismissed_sessions lost during migration")
	}

	// Verify legacy v1 sessions table was cleaned and sessions_v2 is empty.
	sessions, err := st.ListSessions(true, "", 100, 0)
	if err != nil || len(sessions) != 0 {
		t.Fatalf("expected 0 sessions in sessions_v2, got %d (err=%v)", len(sessions), err)
	}
}

func TestV2SnapshotsQueueAcksAndRetentionGC(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	nowMs := time.Now().UnixMilli()
	sess := &conduitv2.Session{
		SessionId:   "mock:s1",
		AgentId:     "mock",
		NativeId:    "s1",
		Title:       "Test Session",
		Kind:        conduitv2.SessionKind_SESSION_KIND_USER,
		Activity:    &conduitv2.ActivityState{Status: conduitv2.SessionStatus_SESSION_STATUS_IDLE},
		CreatedAtMs: nowMs,
		UpdatedAtMs: nowMs,
	}
	if err := st.UpsertSession(sess); err != nil {
		t.Fatalf("UpsertSession: %v", err)
	}

	// Append 10 events.
	for i := 0; i < 10; i++ {
		_, err := st.AppendEvent(&conduitv2.SessionEvent{
			SessionId: sess.SessionId,
			TsMs:      nowMs + int64(i),
			Payload: &conduitv2.SessionEvent_ItemCompleted{
				ItemCompleted: &conduitv2.ItemCompletedEvent{
					Item: &conduitv2.Item{
						ItemId: "item-" + string(rune('a'+i)),
						Kind:   conduitv2.ItemKind_ITEM_KIND_MARKDOWN,
						Text:   "hello",
					},
				},
			},
		})
		if err != nil {
			t.Fatalf("AppendEvent %d: %v", i, err)
		}
	}

	// Save & load snapshot at seq 8.
	if err := st.SaveSessionSnapshot(&conduitv2.SessionSnapshot{
		Session:     sess,
		SnapshotSeq: 8,
	}); err != nil {
		t.Fatalf("SaveSessionSnapshot: %v", err)
	}
	snap, err := st.GetSessionSnapshot(sess.SessionId)
	if err != nil || snap.SnapshotSeq != 8 {
		t.Fatalf("GetSessionSnapshot: got %+v err=%v", snap, err)
	}

	// Device ack monotonicity.
	_ = st.UpsertDeviceAck("dev1", sess.SessionId, 5, nowMs)
	_ = st.UpsertDeviceAck("dev1", sess.SessionId, 3, nowMs+1) // should not regress
	acked, err := st.GetDeviceAck("dev1", sess.SessionId)
	if err != nil || acked != 5 {
		t.Fatalf("expected monotonic acked=5, got %d (err=%v)", acked, err)
	}

	// Queue with monotonic queue_version & AttachmentRef.
	v1, err := st.EnqueueTurn(&QueuedTurnRecord{
		QueueID:   "q1",
		SessionID: sess.SessionId,
		Prompt:    "follow up",
		Attachments: []*conduitv2.AttachmentRef{
			{BlobId: "b1", Filename: "pic.png", MimeType: "image/png", IsImage: true},
		},
	})
	if err != nil || v1 != 1 {
		t.Fatalf("EnqueueTurn v1=%d err=%v", v1, err)
	}
	v2, err := st.SetQueuePaused(sess.SessionId, true, "turn failed")
	if err != nil || v2 != 2 {
		t.Fatalf("SetQueuePaused v2=%d err=%v", v2, err)
	}
	meta := st.GetQueueMeta(sess.SessionId)
	if !meta.Paused || meta.QueueVersion != 2 {
		t.Fatalf("unexpected queue meta: %+v", meta)
	}
	items, err := st.ListQueuedTurns(sess.SessionId)
	if err != nil || len(items) != 1 || len(items[0].Attachments) != 1 || items[0].Attachments[0].BlobId != "b1" {
		t.Fatalf("unexpected queued turns: %+v err=%v", items, err)
	}

	// Idempotency + RetentionGC.
	_ = st.PutIdempotencyResult("old-cmd", sess.SessionId, "send_turn", []byte("ok"), nowMs-10_000)
	_ = st.PutIdempotencyResult("new-cmd", sess.SessionId, "send_turn", []byte("ok"), nowMs)
	deleted, err := st.RunRetentionGC(nowMs, 5_000, 4)
	if err != nil {
		t.Fatalf("RunRetentionGC: %v", err)
	}
	if deleted < 6 { // 1 expired idempotency key + events 1..5 pruned (head=10, keep=4 => limit=6, snap=8 => prune < 6)
		t.Fatalf("expected >= 6 deleted rows, got %d", deleted)
	}
	if _, ok, _ := st.GetIdempotencyResult("old-cmd"); ok {
		t.Fatalf("expected old-cmd to be pruned")
	}
	if _, ok, _ := st.GetIdempotencyResult("new-cmd"); !ok {
		t.Fatalf("expected new-cmd to be retained")
	}
}
