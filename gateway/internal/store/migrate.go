package store

import (
	"database/sql"
	"fmt"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"strings"
	"time"
)

func (s *Store) migrate() error {
	var userVersion int
	if err := s.writeDB.QueryRow(`PRAGMA user_version;`).Scan(&userVersion); err != nil {
		return fmt.Errorf("read user_version: %w", err)
	}

	// Refuse to open a database created by a newer schema version.
	if userVersion > CurrentSchemaVersion {
		return fmt.Errorf("database schema version %d is newer than supported version %d; refusing downgrade", userVersion, CurrentSchemaVersion)
	}

	// 1. Always ensure identity tables exist (preserved across all upgrades).
	const identitySchema = `
CREATE TABLE IF NOT EXISTS host_identity (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	host_id TEXT NOT NULL,
	display_name TEXT NOT NULL,
	ed25519_priv BLOB NOT NULL,
	ed25519_pub BLOB NOT NULL,
	created_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS devices (
	device_id TEXT PRIMARY KEY,
	device_name TEXT NOT NULL,
	platform TEXT NOT NULL,
	ed25519_pub BLOB NOT NULL,
	paired_at_ms INTEGER NOT NULL,
	last_seen_at_ms INTEGER NOT NULL,
	revoked_at_ms INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS pairing_tickets (
	ticket_id TEXT PRIMARY KEY,
	pairing_secret BLOB NOT NULL,
	created_at_ms INTEGER NOT NULL,
	expires_at_ms INTEGER NOT NULL,
	consumed_at_ms INTEGER NOT NULL DEFAULT 0,
	consumed_by_device_id TEXT NOT NULL DEFAULT ''
);
`
	if _, err := s.writeDB.Exec(identitySchema); err != nil {
		return fmt.Errorf("ensure identity schema: %w", err)
	}

	// 2. If upgrading from v2 or v3 on a file-backed DB, create an automatic VACUUM INTO backup first (#422 P1).
	if (userVersion == 2 || userVersion == 3) && !s.isMemory && s.dbPath != "" {
		ts := time.Now().Format("20060102-150405")
		bakPath := fmt.Sprintf("%s.v%d-%s.bak", s.dbPath, userVersion, ts)
		escaped := strings.ReplaceAll(bakPath, "'", "''")
		if _, err := s.writeDB.Exec(fmt.Sprintf("VACUUM INTO '%s';", escaped)); err != nil {
			return fmt.Errorf("backup v%d db via VACUUM INTO %q: %w", userVersion, bakPath, err)
		}
	}

	// 3. Create normalized v3 schema.
	const v3Schema = `
CREATE TABLE IF NOT EXISTS meta (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS workspaces (
	workspace_id TEXT PRIMARY KEY,
	canonical_path TEXT NOT NULL UNIQUE,
	display_name TEXT NOT NULL,
	root_display TEXT NOT NULL,
	kind INTEGER NOT NULL DEFAULT 2,
	git_branch TEXT NOT NULL DEFAULT '',
	sort_key TEXT NOT NULL DEFAULT '',
	hidden INTEGER NOT NULL DEFAULT 0,
	created_at_ms INTEGER NOT NULL,
	updated_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS accounts (
	account_id TEXT PRIMARY KEY,
	agent_id TEXT NOT NULL,
	label TEXT NOT NULL,
	kind INTEGER NOT NULL,
	state INTEGER NOT NULL DEFAULT 1,
	state_reason TEXT NOT NULL DEFAULT '',
	home_dir TEXT NOT NULL DEFAULT '',
	secret_ref TEXT NOT NULL DEFAULT '',
	base_url TEXT NOT NULL DEFAULT '',
	plan TEXT NOT NULL DEFAULT '',
	identity_hint TEXT NOT NULL DEFAULT '',
	is_default INTEGER NOT NULL DEFAULT 0,
	switch_mode INTEGER NOT NULL DEFAULT 0,
	badge_color TEXT NOT NULL DEFAULT '',
	quota_json TEXT NOT NULL DEFAULT '[]',
	as_of_ms INTEGER NOT NULL DEFAULT 0,
	stale INTEGER NOT NULL DEFAULT 0,
	disabled INTEGER NOT NULL DEFAULT 0,
	created_at_ms INTEGER NOT NULL,
	updated_at_ms INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_accounts_agent ON accounts(agent_id);

CREATE TABLE IF NOT EXISTS sessions (
	session_id TEXT PRIMARY KEY,
	agent_id TEXT NOT NULL,
	account_id TEXT NOT NULL,
	native_id TEXT NOT NULL,
	workspace_id TEXT,
	workspace_root TEXT,
	authorized_roots_json TEXT NOT NULL DEFAULT '[]',
	title TEXT NOT NULL DEFAULT '',
	origin INTEGER NOT NULL DEFAULT 1,
	kind INTEGER NOT NULL DEFAULT 1,
	head_seq INTEGER NOT NULL DEFAULT 0,
	config_json TEXT NOT NULL DEFAULT '{}',
	capabilities_json TEXT NOT NULL DEFAULT '{}',
	readonly_hint TEXT NOT NULL DEFAULT '',
	tags_json TEXT NOT NULL DEFAULT '[]',
	created_at_ms INTEGER NOT NULL,
	updated_at_ms INTEGER NOT NULL,
	remote_archived INTEGER NOT NULL DEFAULT 0,
	detached_at_ms INTEGER NOT NULL DEFAULT 0,
	deleted_at_ms INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_sessions_agent ON sessions(agent_id, deleted_at_ms);
CREATE INDEX IF NOT EXISTS idx_sessions_native ON sessions(agent_id, native_id);

CREATE TABLE IF NOT EXISTS session_annotations (
	session_id TEXT PRIMARY KEY,
	source TEXT NOT NULL DEFAULT 'USER',
	title TEXT,
	pinned INTEGER,
	starred INTEGER,
	archived INTEGER,
	updated_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS session_bindings (
	session_id TEXT NOT NULL,
	ordinal INTEGER NOT NULL,
	account_id TEXT NOT NULL,
	native_id TEXT NOT NULL,
	switch_mode INTEGER NOT NULL DEFAULT 0,
	port_attempted INTEGER NOT NULL DEFAULT 0,
	port_result TEXT NOT NULL DEFAULT '',
	active INTEGER NOT NULL DEFAULT 1,
	created_at_ms INTEGER NOT NULL,
	PRIMARY KEY (session_id, ordinal)
);
CREATE INDEX IF NOT EXISTS idx_session_bindings_native ON session_bindings(account_id, native_id);

CREATE TABLE IF NOT EXISTS session_lineage (
	session_id TEXT PRIMARY KEY,
	parent_session_id TEXT NOT NULL DEFAULT '',
	root_session_id TEXT NOT NULL DEFAULT '',
	forked_from_id TEXT NOT NULL DEFAULT '',
	kind INTEGER NOT NULL DEFAULT 1,
	parent_title TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS events (
	session_id TEXT NOT NULL,
	seq INTEGER NOT NULL,
	ts_ms INTEGER NOT NULL,
	turn_id TEXT NOT NULL DEFAULT '',
	item_id TEXT NOT NULL DEFAULT '',
	kind TEXT NOT NULL,
	payload_json BLOB NOT NULL,
	PRIMARY KEY (session_id, seq)
);

CREATE TABLE IF NOT EXISTS session_snapshots (
	session_id TEXT PRIMARY KEY,
	snapshot_seq INTEGER NOT NULL,
	updated_at_ms INTEGER NOT NULL,
	snapshot_json BLOB NOT NULL
);

CREATE TABLE IF NOT EXISTS approvals (
	approval_id TEXT PRIMARY KEY,
	session_id TEXT NOT NULL,
	state INTEGER NOT NULL,
	version INTEGER NOT NULL,
	created_at_ms INTEGER NOT NULL,
	expires_at_ms INTEGER NOT NULL,
	resolved_at_ms INTEGER NOT NULL DEFAULT 0,
	resolved_by TEXT NOT NULL DEFAULT '',
	payload_json BLOB NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_approvals_session_state ON approvals(session_id, state);

CREATE TABLE IF NOT EXISTS drafts (
	session_id TEXT PRIMARY KEY,
	text TEXT NOT NULL DEFAULT '',
	attachments_json TEXT NOT NULL DEFAULT '[]',
	rev INTEGER NOT NULL DEFAULT 0,
	updated_by_device TEXT NOT NULL DEFAULT '',
	updated_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS queue_items (
	item_id TEXT PRIMARY KEY,
	session_id TEXT NOT NULL,
	position INTEGER NOT NULL,
	text TEXT NOT NULL DEFAULT '',
	attachments_json TEXT NOT NULL DEFAULT '[]',
	config_mode INTEGER NOT NULL DEFAULT 1,
	config_snapshot_json TEXT NOT NULL DEFAULT '',
	pinned_account_id TEXT NOT NULL DEFAULT '',
	state INTEGER NOT NULL DEFAULT 1,
	turn_id TEXT NOT NULL DEFAULT '',
	client_turn_token TEXT NOT NULL DEFAULT '',
	created_by_device TEXT NOT NULL DEFAULT '',
	created_at_ms INTEGER NOT NULL,
	updated_at_ms INTEGER NOT NULL,
	flush_on_idle INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_queue_items_session_pos ON queue_items(session_id, position);

CREATE TABLE IF NOT EXISTS queue_meta (
	session_id TEXT PRIMARY KEY,
	paused INTEGER NOT NULL DEFAULT 0,
	paused_reason TEXT NOT NULL DEFAULT '',
	paused_by_system INTEGER NOT NULL DEFAULT 0,
	paused_for_quota INTEGER NOT NULL DEFAULT 0,
	version INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS runs (
	run_id TEXT PRIMARY KEY,
	session_id TEXT NOT NULL,
	kind INTEGER NOT NULL,
	state INTEGER NOT NULL,
	source TEXT NOT NULL DEFAULT 'PUSH',
	label TEXT NOT NULL DEFAULT '',
	child_session_id TEXT NOT NULL DEFAULT '',
	opened_at_ms INTEGER NOT NULL,
	last_seen_at_ms INTEGER NOT NULL,
	lease_expires_at_ms INTEGER NOT NULL DEFAULT 0,
	closed_at_ms INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_runs_session_state ON runs(session_id, state);

CREATE TABLE IF NOT EXISTS notifications (
	notif_id TEXT PRIMARY KEY,
	kind INTEGER NOT NULL,
	session_id TEXT NOT NULL DEFAULT '',
	title TEXT NOT NULL DEFAULT '',
	body TEXT NOT NULL DEFAULT '',
	collapse_key TEXT NOT NULL DEFAULT '',
	high_priority INTEGER NOT NULL DEFAULT 0,
	suggestion_json TEXT NOT NULL DEFAULT '',
	created_at_ms INTEGER NOT NULL,
	acked INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_notifications_acked ON notifications(acked, created_at_ms DESC);

CREATE TABLE IF NOT EXISTS projection_log (
	host_epoch TEXT NOT NULL,
	rev INTEGER NOT NULL,
	ts_ms INTEGER NOT NULL,
	kind TEXT NOT NULL,
	payload_json BLOB NOT NULL,
	PRIMARY KEY (host_epoch, rev)
);

CREATE TABLE IF NOT EXISTS idempotency_keys (
	cmd_id TEXT PRIMARY KEY,
	session_id TEXT NOT NULL DEFAULT '',
	kind TEXT NOT NULL DEFAULT '',
	response_bytes BLOB NOT NULL,
	created_at_ms INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_idempotency_created ON idempotency_keys(created_at_ms);

CREATE TABLE IF NOT EXISTS blobs (
	blob_id TEXT PRIMARY KEY,
	session_id TEXT NOT NULL,
	mime_type TEXT NOT NULL,
	size_bytes INTEGER NOT NULL,
	data BLOB NOT NULL,
	created_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS blob_files (
	blob_id TEXT PRIMARY KEY,
	session_id TEXT NOT NULL,
	filename TEXT NOT NULL,
	mime_type TEXT NOT NULL,
	file_path TEXT NOT NULL,
	size_bytes INTEGER NOT NULL,
	sha256_hex TEXT NOT NULL,
	created_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS transcript_cursors (
	session_id TEXT PRIMARY KEY,
	path TEXT NOT NULL,
	forward_offset INTEGER NOT NULL,
	oldest_offset INTEGER NOT NULL,
	updated_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS usage_ledger (
	id TEXT PRIMARY KEY,
	ts_ms INTEGER NOT NULL,
	agent_id TEXT NOT NULL,
	account_id TEXT NOT NULL,
	session_id TEXT NOT NULL DEFAULT '',
	turn_id TEXT NOT NULL DEFAULT '',
	model_id TEXT NOT NULL DEFAULT '',
	model_label TEXT NOT NULL DEFAULT '',
	model_group TEXT NOT NULL DEFAULT '',
	input_tokens INTEGER NOT NULL DEFAULT 0,
	cache_read_tokens INTEGER NOT NULL DEFAULT 0,
	output_tokens INTEGER NOT NULL DEFAULT 0,
	reasoning_tokens INTEGER NOT NULL DEFAULT 0,
	calls INTEGER NOT NULL DEFAULT 1
);
CREATE INDEX IF NOT EXISTS idx_usage_ledger_ts ON usage_ledger(ts_ms DESC);
CREATE INDEX IF NOT EXISTS idx_usage_ledger_agent_acc ON usage_ledger(agent_id, account_id, ts_ms DESC);

CREATE TABLE IF NOT EXISTS usage_daily (
	day_key TEXT NOT NULL,
	agent_id TEXT NOT NULL,
	account_id TEXT NOT NULL,
	model_id TEXT NOT NULL,
	model_label TEXT NOT NULL DEFAULT '',
	model_group TEXT NOT NULL DEFAULT '',
	input_tokens INTEGER NOT NULL DEFAULT 0,
	cache_read_tokens INTEGER NOT NULL DEFAULT 0,
	output_tokens INTEGER NOT NULL DEFAULT 0,
	reasoning_tokens INTEGER NOT NULL DEFAULT 0,
	calls INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (day_key, agent_id, account_id, model_id)
);
`
	if _, err := s.writeDB.Exec(v3Schema); err != nil {
		return fmt.Errorf("create v3 schema: %w", err)
	}

	// 4. Perform lossless v2 -> v3 migration when userVersion == 2.
	if userVersion == 2 {
		if err := s.migrateFromV2(); err != nil {
			return fmt.Errorf("migrate v2 -> v3: %w", err)
		}
	}

	// 4b. Perform v3 -> v4 self-healing dedup & workspace cleanup migration (#419).
	if userVersion > 0 && userVersion < 4 {
		if err := s.migrateV3ToV4(); err != nil {
			return fmt.Errorf("migrate v3 -> v4: %w", err)
		}
	}

	// 4c. Perform v4 -> v5 idempotent column add for queue_items.flush_on_idle (#520).
	if userVersion > 0 && userVersion < 5 {
		if _, err := s.writeDB.Exec(`ALTER TABLE queue_items ADD COLUMN flush_on_idle INTEGER NOT NULL DEFAULT 0;`); err != nil {
			if !strings.Contains(strings.ToLower(err.Error()), "duplicate column") {
				return fmt.Errorf("migrate v4 -> v5 (flush_on_idle): %w", err)
			}
		}
	}

	// Older rows have no reliable pause ownership. Default to manual.
	for _, column := range []string{"paused_by_system", "paused_for_quota"} {
		var present bool
		if err := s.writeDB.QueryRow("SELECT EXISTS(SELECT 1 FROM pragma_table_info('queue_meta') WHERE name=?)", column).Scan(&present); err != nil {
			return err
		}
		if !present {
			if _, err := s.writeDB.Exec("ALTER TABLE queue_meta ADD COLUMN " + column + " INTEGER NOT NULL DEFAULT 0"); err != nil {
				return fmt.Errorf("add queue_meta.%s: %w", column, err)
			}
		}
	}
	// v6 keeps detached sessions available for rediscovery within their owning account.
	for _, column := range []string{"remote_archived", "detached_at_ms"} {
		var present bool
		if err := s.writeDB.QueryRow("SELECT EXISTS(SELECT 1 FROM pragma_table_info('sessions') WHERE name=?)", column).Scan(&present); err != nil {
			return err
		}
		if !present {
			if _, err := s.writeDB.Exec("ALTER TABLE sessions ADD COLUMN " + column + " INTEGER NOT NULL DEFAULT 0"); err != nil {
				return err
			}
		}
	}
	if _, err := s.writeDB.Exec(`
CREATE UNIQUE INDEX IF NOT EXISTS idx_sessions_agent_account_native
  ON sessions(agent_id,account_id,native_id)
  WHERE native_id != '' AND deleted_at_ms = 0;
CREATE UNIQUE INDEX IF NOT EXISTS idx_sessions_noncodex_native
  ON sessions(agent_id,native_id)
  WHERE agent_id != 'codex' AND native_id != '' AND deleted_at_ms = 0;
DROP INDEX IF EXISTS idx_sessions_agent_native;`); err != nil {
		return fmt.Errorf("scope native sessions by account: %w", err)
	}

	// 5. Ensure host_epoch exists (regenerated on upgrade to force clean client ResyncRequired)
	// and set user_version = CurrentSchemaVersion.
	if userVersion < CurrentSchemaVersion {
		ep := ids.NewEpoch()
		if _, err := s.writeDB.Exec(
			`INSERT INTO meta (key, value) VALUES ('host_epoch', ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
			ep,
		); err != nil {
			return fmt.Errorf("init host_epoch: %w", err)
		}
		if _, err := s.writeDB.Exec(fmt.Sprintf("PRAGMA user_version = %d;", CurrentSchemaVersion)); err != nil {
			return fmt.Errorf("set user_version=%d: %w", CurrentSchemaVersion, err)
		}
	}
	return nil
}

func (s *Store) tableExists(name string) bool {
	return tableExistsOn(s.writeDB, name)
}

func tableExistsOn(q interface {
	QueryRow(string, ...any) *sql.Row
}, name string) bool {
	var found string
	err := q.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, name).Scan(&found)
	return err == nil && found == name
}
