package store

import (
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/workspace"
	_ "modernc.org/sqlite"
)

func TestRejectSQLiteDSNPaths(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, path := range []string{"foo.db?mode=ro", "foo.db?b.db", "foo.db#fragment", "file:foo.db", "FILE:foo.db"} {
		if st, err := Open(path); err == nil {
			st.Close()
			t.Fatalf("opened %q", path)
		}
		if _, err := ReadHostID(path); err == nil {
			t.Fatalf("read host from %q", path)
		}
		if _, err := ReadDevices(path); err == nil {
			t.Fatalf("accepted devices path %q", path)
		}
	}
	if _, err := os.Stat("foo.db"); !os.IsNotExist(err) {
		t.Fatalf("unexpected truncated database, stat returned %v", err)
	}
}

func TestReadRelativeDBPath(t *testing.T) {
	t.Chdir(t.TempDir())
	const path = "profile %3F.db"
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	host, err := st.GetOrCreateHostIdentity("test")
	if err != nil {
		t.Fatal(err)
	}
	if id, err := ReadHostID(path); err != nil || id != host.HostID {
		t.Fatal(id, err)
	}
	if _, err := ReadDevices(path); err != nil {
		t.Fatal(err)
	}
}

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

	// Verify schema version == CurrentSchemaVersion (4).
	if ver, _ := st.SchemaVersion(); ver != CurrentSchemaVersion {
		t.Fatalf("expected user_version=%d, got %d", CurrentSchemaVersion, ver)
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

	// Verify denied workspace_root was cleaned to empty (Unscoped), SessionKind=SUBAGENT(4) preserved,
	// and antigravity:s2 (native_id=conv_2) canonicalized to agy:conv_2 by v4 migration!
	s2, err := st.GetSession("agy:conv_2")
	if err != nil {
		t.Fatalf("GetSession(agy:conv_2): %v", err)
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

func TestStoreV3ToV4DedupAndWorkspaceCleanup(t *testing.T) {
	// #419: Real dirty v3 DB with agy:* + antigravity:* duplicates, @[Quote] side questions,
	// and Documents/Codex ephemeral workspaces must self-heal cleanly to 0 duplicates on Open!
	home := t.TempDir()
	codexDir := filepath.Join(home, "Documents", "Codex", "session", "new-chat")
	if err := os.MkdirAll(codexDir, 0700); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(t.TempDir(), "dirty_v3.db")
	// First open as fresh DB, then downgrade user_version to 3 and inject dirty v3 rows.
	s0, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open initial: %v", err)
	}
	oldEpoch, _ := s0.HostEpoch()
	_ = s0.Close()

	rawDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("sql.Open raw: %v", err)
	}
	// Drop unique index temporarily to simulate pre-v4 dirty state.
	_, _ = rawDB.Exec(`DROP INDEX IF EXISTS idx_sessions_agent_account_native; DROP INDEX IF EXISTS idx_sessions_noncodex_native;`)
	_, _ = rawDB.Exec(`PRAGMA user_version = 3;`)

	// Insert virtual valid workspace + denied Documents/Codex workspace
	_, _ = rawDB.Exec(`INSERT INTO workspaces (workspace_id, canonical_path, display_name, root_display, kind, sort_key, created_at_ms, updated_at_ms) VALUES ('ws_longterm', 'agy-project:longterm', '长期维护项目', '长期维护项目', 3, 'a', 1000, 1000)`)
	_, _ = rawDB.Exec(`INSERT INTO workspaces (workspace_id, canonical_path, display_name, root_display, kind, sort_key, created_at_ms, updated_at_ms) VALUES ('ws_codex_tmp', ?, 'new-chat', 'new-chat', 2, 'b', 1000, 1000)`, codexDir)

	u1 := "f7c59567-7310-437a-82d7-c42df7297c8c"
	u2 := "11111111-2222-4333-8444-555555555555"
	u3 := "22222222-3333-4444-8555-666666666666"

	// Pair 1: agy:<u1> (good title "Conduit", empty ws, pinned=1) + antigravity:<u1> (ws_longterm, auth_roots, usage_ledger)
	_, _ = rawDB.Exec(`INSERT INTO sessions (session_id, agent_id, account_id, native_id, workspace_id, workspace_root, authorized_roots_json, title, origin, kind, head_seq, config_json, capabilities_json, readonly_hint, tags_json, created_at_ms, updated_at_ms, deleted_at_ms) VALUES (?, 'antigravity', 'antigravity/default', ?, '', '', '[]', 'Conduit', 2, 1, 5, '{}', '{}', '', '[]', 1000, 2000, 0)`, "agy:"+u1, u1)
	_, _ = rawDB.Exec(`INSERT INTO sessions (session_id, agent_id, account_id, native_id, workspace_id, workspace_root, authorized_roots_json, title, origin, kind, head_seq, config_json, capabilities_json, readonly_hint, tags_json, created_at_ms, updated_at_ms, deleted_at_ms) VALUES (?, 'antigravity', 'antigravity/default', ?, 'ws_longterm', 'agy-project:longterm', '["/brain/u1"]', ?, 2, 1, 2, '{}', '{"SendMessage":true}', '', '[]', 1500, 3000, 0)`, "antigravity:"+u1, u1, u1)
	_, _ = rawDB.Exec(`INSERT INTO session_annotations (session_id, pinned, updated_at_ms) VALUES (?, 1, 2000)`, "agy:"+u1)
	_, _ = rawDB.Exec(`INSERT INTO usage_ledger (id, ts_ms, agent_id, account_id, session_id, input_tokens, calls) VALUES ('u_row_1', 3000, 'antigravity', 'antigravity/default', ?, 500, 1)`, "antigravity:"+u1)

	// Pair 2: agy:<u2> (kind=3 BRANCH, @[Quote]) + antigravity:<u2> (kind=1 USER) -> must keep kind=3 BRANCH!
	_, _ = rawDB.Exec(`INSERT INTO sessions (session_id, agent_id, account_id, native_id, workspace_id, workspace_root, authorized_roots_json, title, origin, kind, head_seq, config_json, capabilities_json, readonly_hint, tags_json, created_at_ms, updated_at_ms, deleted_at_ms) VALUES (?, 'antigravity', 'antigravity/default', ?, '', '', '[]', '@[Quote] side q', 2, 3, 1, '{}', '{}', '', '[]', 1000, 1000, 0)`, "agy:"+u2, u2)
	_, _ = rawDB.Exec(`INSERT INTO sessions (session_id, agent_id, account_id, native_id, workspace_id, workspace_root, authorized_roots_json, title, origin, kind, head_seq, config_json, capabilities_json, readonly_hint, tags_json, created_at_ms, updated_at_ms, deleted_at_ms) VALUES (?, 'antigravity', 'antigravity/default', ?, '', '', '[]', '@[Quote] side q', 2, 1, 0, '{}', '{}', '', '[]', 1200, 1200, 0)`, "antigravity:"+u2, u2)

	// Row 3: Standalone @[Quote] with kind=1 -> reclassified to kind=3 BRANCH!
	_, _ = rawDB.Exec(`INSERT INTO sessions (session_id, agent_id, account_id, native_id, workspace_id, workspace_root, authorized_roots_json, title, origin, kind, head_seq, config_json, capabilities_json, readonly_hint, tags_json, created_at_ms, updated_at_ms, deleted_at_ms) VALUES (?, 'antigravity', 'antigravity/default', ?, '', '', '[]', '@[Quote] solo', 2, 1, 0, '{}', '{}', '', '[]', 1000, 1000, 0)`, "antigravity:"+u3, u3)

	// Row 4: Codex session bound to denied Documents/Codex/2026-11-15/new-chat
	_, _ = rawDB.Exec(`INSERT INTO sessions (session_id, agent_id, account_id, native_id, workspace_id, workspace_root, authorized_roots_json, title, origin, kind, head_seq, config_json, capabilities_json, readonly_hint, tags_json, created_at_ms, updated_at_ms, deleted_at_ms) VALUES ('codex:th1', 'codex', 'codex/default', 'th1', 'ws_codex_tmp', ?, '[]', 'Codex Chat', 2, 1, 0, '{}', '{}', '', '[]', 1000, 1000, 0)`, codexDir)
	_ = rawDB.Close()

	// Re-open -> triggers v3 -> v4 self-healing migration!
	s4, err := OpenWithResolver(dbPath, workspace.NewResolverWithPaths(home, nil))
	if err != nil {
		t.Fatalf("Open v3->v4: %v", err)
	}
	defer s4.Close()

	ver, _ := s4.SchemaVersion()
	if ver != CurrentSchemaVersion {
		t.Fatalf("expected user_version=%d, got %d", CurrentSchemaVersion, ver)
	}
	newEpoch, _ := s4.HostEpoch()
	if newEpoch == "" || newEpoch == oldEpoch {
		t.Fatalf("expected regenerated host_epoch on v4 upgrade (old=%q new=%q)", oldEpoch, newEpoch)
	}

	sessList, err := s4.ListSessions(false)
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if len(sessList) != 4 {
		t.Fatalf("expected exactly 4 deduplicated sessions (0 duplicates), got %d: %+v", len(sessList), sessList)
	}
	byID := make(map[string]model.SessionRecord)
	for _, r := range sessList {
		if strings.HasPrefix(r.SessionID, "antigravity:") {
			t.Fatalf("found leftover antigravity: prefix row after v4 migration: %+v", r)
		}
		byID[r.SessionID] = r
	}

	r1 := byID["agy:"+u1]
	if r1.Title != "Conduit" || r1.WorkspaceID != "ws_longterm" || len(r1.AuthorizedRoots) != 1 || !r1.Capabilities.SendMessage {
		t.Fatalf("unexpected merged agy:%s: %+v", u1, r1)
	}
	r2 := byID["agy:"+u2]
	if r2.Kind != model.SessionKindBranch {
		t.Fatalf("expected agy:%s to preserve kind=BRANCH(3), got %v", u2, r2.Kind)
	}
	r3 := byID["agy:"+u3]
	if r3.Kind != model.SessionKindBranch {
		t.Fatalf("expected solo @[Quote] agy:%s to be reclassified to BRANCH(3), got %v", u3, r3.Kind)
	}
	r4 := byID["codex:th1"]
	if r4.WorkspaceID != "" || r4.WorkspaceRoot != "" {
		t.Fatalf("expected denied Documents/Codex workspace cleared on codex:th1, got %+v", r4)
	}
	wsList, _ := s4.ListWorkspaces(true)
	for _, w := range wsList {
		if w.WorkspaceID == "ws_codex_tmp" {
			t.Fatalf("expected denied ws_codex_tmp deleted from workspaces table")
		}
	}
}

func TestTryInsertNotificationDoesNotReviveAck(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	n := model.HostNotification{NotifID: "input:demo:1", SessionID: "demo", Kind: model.NotificationKindNeedsInput, HighPriority: true}
	if inserted, err := st.TryInsertNotification(&n); !inserted || err != nil {
		t.Fatal(inserted, err)
	}
	if err := st.AckNotification(n.NotifID, n.SessionID, false); err != nil {
		t.Fatal(err)
	}
	if inserted, err := st.TryInsertNotification(&n); inserted || err != nil {
		t.Fatal(inserted, err)
	}
	if got, err := st.ListUnreadNotifications(5); len(got) != 0 || err != nil {
		t.Fatal(got, err)
	}
}

func TestLegacyQueuePauseMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "queue.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("CREATE TABLE queue_meta(session_id TEXT PRIMARY KEY, paused INTEGER, paused_reason TEXT, version INTEGER); INSERT INTO queue_meta VALUES ('s',1,'额度',7); PRAGMA user_version=5")
	if closeErr := db.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		st, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		q, err := st.LoadQueueState("s")
		if closeErr := st.Close(); closeErr != nil {
			t.Fatal(closeErr)
		}
		if err != nil || !q.Paused || q.PausedReason != "额度" || q.Version != 7 || q.PausedBySystem || q.PausedForQuota {
			t.Fatal(q, err)
		}
	}
}

func TestLegacyHostManagedPlan(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	a := model.Account{AccountID: "antigravity/default", AgentID: "antigravity", Kind: model.AccountKindHostManaged, Plan: "host_managed"}
	if err := st.UpsertAccount(&a); err != nil {
		t.Fatal(err)
	}
	if got, err := st.GetAccount(a.AccountID); err != nil || got.Plan != "" || got.Kind != a.Kind {
		t.Fatal(got, err)
	}
}

func TestUnreadPriorityAndLimits(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	for i := 0; i < 510; i++ {
		n := model.HostNotification{NotifID: fmt.Sprintf("n%03d", i), HighPriority: i < 2, CreatedAtMs: int64(100 + i/2)}
		if err := st.SaveNotification(&n); err != nil {
			t.Fatal(err)
		}
	}
	for limit, want := range map[int]int{0: 200, -1: 200, 50: 50, 700: 500} {
		got, err := st.ListUnreadNotifications(limit)
		if err != nil || len(got) != want {
			t.Fatalf("limit %d: got %d, %v", limit, len(got), err)
		}
		if got[0].NotifID != "n001" || got[1].NotifID != "n000" || got[2].NotifID != "n509" {
			t.Fatalf("order: %v", got[:3])
		}
	}
}
