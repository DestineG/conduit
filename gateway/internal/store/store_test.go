package store

import (
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/workspace"
	_ "modernc.org/sqlite"
)

func TestStoreV3FreshAndCRUD(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer s.Close()

	ver, err := s.SchemaVersion()
	if err != nil || ver != CurrentSchemaVersion {
		t.Fatalf("SchemaVersion = %d, %v; want %d", ver, err, CurrentSchemaVersion)
	}

	ep, err := s.HostEpoch()
	if err != nil || ep == "" {
		t.Fatalf("HostEpoch = %q, %v", ep, err)
	}

	// Host identity + device
	hid, err := s.GetOrCreateHostIdentity("test-host")
	if err != nil || hid.HostID == "" {
		t.Fatalf("GetOrCreateHostIdentity: %v", err)
	}
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	devID := DeriveID(pub)
	if err := s.UpsertDevice(&Device{
		DeviceID:     devID,
		DeviceName:   "Pixel",
		Platform:     "android",
		Ed25519Pub:   pub,
		PairedAtMs:   1000,
		LastSeenAtMs: 1000,
	}); err != nil {
		t.Fatalf("UpsertDevice: %v", err)
	}
	gotDev, err := s.GetDevice(devID)
	if err != nil || gotDev.DeviceName != "Pixel" {
		t.Fatalf("GetDevice: %+v, %v", gotDev, err)
	}

	// Projection log
	if err := s.AppendProjectionDelta(&model.HostDelta{
		HostEpoch: ep,
		Rev:       1,
		TsMs:      time.Now().UnixMilli(),
		Kind:      model.HostDeltaSummary,
		Summary:   &model.HostSummary{RunningCount: 2},
	}); err != nil {
		t.Fatalf("AppendProjectionDelta: %v", err)
	}
	rev, err := s.LatestProjectionRev(ep)
	if err != nil || rev != 1 {
		t.Fatalf("LatestProjectionRev = %d, %v", rev, err)
	}
}

func TestStoreDowngradeRefused(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "future.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	if _, err := db.Exec(`PRAGMA user_version = 99;`); err != nil {
		t.Fatalf("set user_version: %v", err)
	}
	_ = db.Close()

	_, err = Open(dbPath)
	if err == nil || !strings.Contains(err.Error(), "refusing downgrade") {
		t.Fatalf("expected downgrade refusal error, got: %v", err)
	}
}

func TestStoreV2ToV3MigrationLossless(t *testing.T) {
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "gateway.db")
	home := filepath.Join(tmp, "home")
	repoDir := filepath.Join(tmp, "projects", "myapp")
	_ = os.MkdirAll(home, 0o700)
	_ = os.MkdirAll(filepath.Join(repoDir, ".git"), 0o700)
	_ = os.WriteFile(filepath.Join(repoDir, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0o600)

	// Build a realistic v2 SQLite fixture.
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	hostID := DeriveID(pub)
	devPub, _, _ := ed25519.GenerateKey(rand.Reader)
	devID := DeriveID(devPub)

	v2DDL := `
CREATE TABLE host_identity (id INTEGER PRIMARY KEY, host_id TEXT, display_name TEXT, ed25519_priv BLOB, ed25519_pub BLOB, created_at_ms INTEGER);
CREATE TABLE devices (device_id TEXT PRIMARY KEY, device_name TEXT, platform TEXT, ed25519_pub BLOB, paired_at_ms INTEGER, last_seen_at_ms INTEGER, revoked_at_ms INTEGER DEFAULT 0);
CREATE TABLE pairing_tickets (ticket_id TEXT PRIMARY KEY, pairing_secret BLOB, created_at_ms INTEGER, expires_at_ms INTEGER, consumed_at_ms INTEGER DEFAULT 0, consumed_by_device_id TEXT DEFAULT '');
CREATE TABLE dismissed_sessions (session_id TEXT PRIMARY KEY, dismissed_at_ms INTEGER);
CREATE TABLE sessions_v2 (session_id TEXT PRIMARY KEY, agent_id TEXT, native_id TEXT, kind INTEGER, activity_status INTEGER, head_seq INTEGER, pending_approval_count INTEGER, archived INTEGER, pinned INTEGER, created_at_ms INTEGER, updated_at_ms INTEGER, proto_bytes BLOB);
CREATE TABLE queued_turns_v2 (queue_id TEXT PRIMARY KEY, session_id TEXT, prompt TEXT, attachments_bytes BLOB, model_override_bytes BLOB, setting_overrides_bytes BLOB, position INTEGER, created_at_ms INTEGER, state TEXT);
CREATE TABLE queue_state_v2 (session_id TEXT PRIMARY KEY, paused INTEGER, paused_reason TEXT, queue_version INTEGER);
CREATE TABLE approvals_v2 (approval_id TEXT PRIMARY KEY, session_id TEXT, state INTEGER, version INTEGER, created_at_ms INTEGER, expires_at_ms INTEGER, resolved_at_ms INTEGER, resolved_by TEXT, proto_bytes BLOB);
CREATE TABLE blobs_v2 (blob_id TEXT PRIMARY KEY, session_id TEXT, mime_type TEXT, size_bytes INTEGER, data BLOB, created_at_ms INTEGER);
PRAGMA user_version = 2;
`
	if _, err := db.Exec(v2DDL); err != nil {
		t.Fatalf("create v2 fixture: %v", err)
	}
	_, _ = db.Exec(`INSERT INTO host_identity VALUES (1, ?, 'MyPC', ?, ?, 1000)`, hostID, []byte(priv), []byte(pub))
	_, _ = db.Exec(`INSERT INTO devices VALUES (?, 'Phone', 'android', ?, 1000, 2000, 0)`, devID, []byte(devPub))
	_, _ = db.Exec(`INSERT INTO dismissed_sessions VALUES ('codex:dismissed1', 5000)`)

	// Encode real v2 protobuf binary wire bytes for codex:real1 (#375 P0-A):
	// tag 6 (title), tag 7 -> tag 3 (workspace_root), tag 18 -> tag 3/4/5 (parent/root/parentTitle), tag 21 (starred=true)
	realProto := buildV2SessionWireBytes("Fix Auth", repoDir, "codex:parent0", "codex:root0", "Parent Task", true)
	deniedProto := buildV2SessionWireBytes("Sidecar Noise", filepath.Join(home, ".gemini", "antigravity", "sidecars"), "", "", "", false)
	mockProto := buildV2SessionWireBytes("Mock Session", repoDir, "", "", "", false)

	_, _ = db.Exec(`INSERT INTO sessions_v2 VALUES ('codex:real1', 'codex', 'thr_1', 3, 1, 42, 0, 0, 1, 1000, 2000, ?)`, realProto)
	_, _ = db.Exec(`INSERT INTO sessions_v2 VALUES ('antigravity:s2', 'antigravity', 'conv_2', 4, 1, 10, 0, 1, 0, 1000, 1500, ?)`, deniedProto)
	_, _ = db.Exec(`INSERT INTO sessions_v2 VALUES ('codex:dismissed1', 'codex', 'thr_d', 2, 1, 5, 0, 0, 0, 1000, 1200, ?)`, realProto)
	_, _ = db.Exec(`INSERT INTO sessions_v2 VALUES ('mock:m1', 'mock', 'mock_1', 1, 1, 3, 0, 0, 0, 1000, 1200, ?)`, mockProto)

	_, _ = db.Exec(`INSERT INTO queued_turns_v2 VALUES ('q1', 'codex:real1', 'next prompt', NULL, NULL, NULL, 0, 3000, 'dispatching')`)
	_, _ = db.Exec(`INSERT INTO queued_turns_v2 VALUES ('q2', 'codex:real1', 'second prompt', NULL, NULL, NULL, 1, 3100, 'queued')`)
	_, _ = db.Exec(`INSERT INTO queue_state_v2 VALUES ('codex:real1', 1, 'paused by user', 5)`)
	_, _ = db.Exec(`INSERT INTO approvals_v2 VALUES ('ap1', 'codex:real1', 1, 1, 1000, 999999, 0, '', X'')`)
	_, _ = db.Exec(`INSERT INTO blobs_v2 VALUES ('blob1', 'codex:real1', 'text/plain', 5, X'68656c6c6f', 1000)`)
	_ = db.Close()

	// Open with v3 Store -> triggers VACUUM INTO backup + migration.
	res := workspace.NewResolverWithPaths(home, nil)
	st, err := OpenWithResolver(dbPath, res)
	if err != nil {
		t.Fatalf("OpenWithResolver v2->v3: %v", err)
	}
	defer st.Close()

	// Verify backup file created.
	entries, _ := os.ReadDir(tmp)
	foundBak := false
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "gateway.db.v2-") && strings.HasSuffix(e.Name(), ".bak") {
			foundBak = true
		}
	}
	if !foundBak {
		t.Fatalf("expected VACUUM INTO .v2-*.bak backup file")
	}

	// Verify schema version == 3.
	if ver, _ := st.SchemaVersion(); ver != 3 {
		t.Fatalf("expected user_version=3, got %d", ver)
	}

	// Verify identity & device preserved byte-for-byte.
	gotHost, err := st.GetOrCreateHostIdentity("ignored")
	if err != nil || gotHost.HostID != hostID {
		t.Fatalf("host identity not preserved: got %+v want %s", gotHost, hostID)
	}
	gotDev, err := st.GetDevice(devID)
	if err != nil || gotDev.DeviceName != "Phone" {
		t.Fatalf("device not preserved: %+v, %v", gotDev, err)
	}

	// Verify mock session dropped.
	if _, err := st.GetSession("mock:m1"); err != ErrNotFound {
		t.Fatalf("expected mock:m1 to be dropped, got err=%v", err)
	}

	// Verify real session preserved with cleaned workspace, binding, lineage, and SessionKind=BRANCH(3)!
	s1, err := st.GetSession("codex:real1")
	if err != nil {
		t.Fatalf("GetSession(codex:real1): %v", err)
	}
	if s1.WorkspaceID == "" || s1.Title != "Fix Auth" || s1.AccountID != "codex/default" || s1.Kind != model.SessionKindBranch {
		t.Fatalf("unexpected migrated s1: %+v", s1)
	}
	lin1, err := st.GetSessionLineage("codex:real1")
	if err != nil || lin1.ParentSessionID != "codex:parent0" || lin1.RootSessionID != "codex:root0" || lin1.ParentTitle != "Parent Task" {
		t.Fatalf("unexpected migrated lineage: %+v, %v", lin1, err)
	}
	ann1, err := st.GetAnnotation("codex:real1")
	if err != nil || ann1.Pinned == nil || !*ann1.Pinned || ann1.Starred == nil || !*ann1.Starred {
		t.Fatalf("expected pinned+starred annotation on s1, got %+v, %v", ann1, err)
	}
	bindings, _ := st.ListSessionBindings("codex:real1")
	if len(bindings) != 1 || bindings[0].Ordinal != 0 || bindings[0].AccountID != "codex/default" {
		t.Fatalf("unexpected bindings: %+v", bindings)
	}

	// Verify denied workspace_root was cleaned to empty (Unscoped) and SessionKind=SUBAGENT(4) preserved!
	s2, err := st.GetSession("antigravity:s2")
	if err != nil {
		t.Fatalf("GetSession(antigravity:s2): %v", err)
	}
	if s2.WorkspaceID != "" || s2.WorkspaceRoot != "" || s2.Kind != model.SessionKindSubagent {
		t.Fatalf("expected denied workspace_root cleaned to NULL & kind=SUBAGENT, got wsID=%q root=%q kind=%v", s2.WorkspaceID, s2.WorkspaceRoot, s2.Kind)
	}

	// Verify dismissed session converted to deleted_at_ms tombstone.
	deleted, err := st.IsSessionDeleted("codex:dismissed1")
	if err != nil || !deleted {
		t.Fatalf("expected codex:dismissed1 to have deleted_at_ms tombstone, got %v, %v", deleted, err)
	}

	// Verify queue migrated with dispatching -> NEEDS_CONFIRM.
	qs, err := st.LoadQueueState("codex:real1")
	if err != nil || len(qs.Items) != 2 {
		t.Fatalf("LoadQueueState: %+v, %v", qs, err)
	}
	if qs.Items[0].State != model.QueueItemStateNeedsConfirm {
		t.Fatalf("expected dispatching item to migrate to NEEDS_CONFIRM, got %v", qs.Items[0].State)
	}
	if qs.Items[1].State != model.QueueItemStateQueued {
		t.Fatalf("expected queued item to stay QUEUED, got %v", qs.Items[1].State)
	}
	if !qs.Paused || qs.Version != 5 {
		t.Fatalf("expected queue meta preserved, got %+v", qs)
	}

	// Verify blob preserved.
	blob, err := st.GetBlob("blob1")
	if err != nil || string(blob.Data) != "hello" {
		t.Fatalf("expected blob1 preserved, got %+v, %v", blob, err)
	}

	// Verify legacy_v2_sessions_v2 exists.
	if !st.tableExists("legacy_v2_sessions_v2") {
		t.Fatalf("expected sessions_v2 renamed to legacy_v2_sessions_v2")
	}
}

func appendWireVarint(dst []byte, v uint64) []byte {
	for v >= 0x80 {
		dst = append(dst, byte(v)|0x80)
		v >>= 7
	}
	return append(dst, byte(v))
}

func appendWireBytes(dst []byte, fieldNum uint64, b []byte) []byte {
	if len(b) == 0 {
		return dst
	}
	dst = appendWireVarint(dst, (fieldNum<<3)|2)
	dst = appendWireVarint(dst, uint64(len(b)))
	return append(dst, b...)
}

func buildV2SessionWireBytes(title, wsRoot, parentID, rootID, parentTitle string, starred bool) []byte {
	var out []byte
	out = appendWireBytes(out, 6, []byte(title))
	if wsRoot != "" {
		var proj []byte
		proj = appendWireBytes(proj, 3, []byte(wsRoot))
		out = appendWireBytes(out, 7, proj)
	}
	if parentID != "" || rootID != "" || parentTitle != "" {
		var collab []byte
		collab = appendWireBytes(collab, 3, []byte(parentID))
		collab = appendWireBytes(collab, 4, []byte(rootID))
		collab = appendWireBytes(collab, 5, []byte(parentTitle))
		out = appendWireBytes(out, 18, collab)
	}
	if starred {
		out = appendWireVarint(out, (21<<3)|0)
		out = appendWireVarint(out, 1)
	}
	return out
}
