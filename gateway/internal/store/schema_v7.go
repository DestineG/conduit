package store

// queue_meta is shared with v6. Apply these columns to fresh, migrated and
// pre-release v7 databases without changing the historical v6 schema.
var v7Columns = []struct{ table, name, definition string }{
	{"drafts", "last_pull_rev", "INTEGER NOT NULL DEFAULT 0"},
	{"queue_items", "edit_rev", "INTEGER NOT NULL DEFAULT 0"},
	{"queue_items", "steer_rev", "INTEGER"},
	{"queue_items", "cancel_rev", "INTEGER"},
	{"queue_items", "accepted_send_json", "TEXT NOT NULL DEFAULT ''"},
	{"queue_meta", "blocked_model", "TEXT NOT NULL DEFAULT ''"},
	{"queue_meta", "quota_blocked", "INTEGER NOT NULL DEFAULT 0"},
	{"queue_meta", "needs_review", "INTEGER NOT NULL DEFAULT 0"},
	{"usage_scan_cursors", "active_parser_state_json", "TEXT NOT NULL DEFAULT '{}'"},
	{"usage_scan_cursors", "active_line_no", "INTEGER NOT NULL DEFAULT 0"},
	{"usage_ledger", "legacy_copy_key", "TEXT NOT NULL DEFAULT ''"},
	{"usage_ledger", "counter_flags", "INTEGER NOT NULL DEFAULT 0"},
}

// The primary key supports lookups from a ledger row during publication.
// Retiring a generation retires its staged or published aliases with it.
const stepAliasSchema = `
CREATE TABLE IF NOT EXISTS usage_delta_aliases (
 source_id TEXT NOT NULL, file_key TEXT NOT NULL, generation INTEGER NOT NULL,
 event_id TEXT NOT NULL, alias TEXT NOT NULL, equiv_key TEXT NOT NULL,
 PRIMARY KEY(source_id,file_key,generation,event_id,alias),
 FOREIGN KEY(source_id,file_key,generation,event_id)
 REFERENCES usage_ledger(source_id,file_key,generation,event_id) ON DELETE CASCADE
) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS usage_delta_groups (
 source_id TEXT NOT NULL, file_key TEXT NOT NULL, generation INTEGER NOT NULL,
 event_id TEXT NOT NULL, equiv_key TEXT NOT NULL,
 PRIMARY KEY(source_id,file_key,generation,event_id),
 FOREIGN KEY(source_id,file_key,generation,event_id)
 REFERENCES usage_ledger(source_id,file_key,generation,event_id) ON DELETE CASCADE
) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS usage_step_aliases (
 source_id TEXT NOT NULL, file_key TEXT NOT NULL, generation INTEGER NOT NULL,
 event_id TEXT NOT NULL, alias TEXT NOT NULL,
 PRIMARY KEY(source_id,file_key,generation,event_id,alias),
 FOREIGN KEY(source_id,file_key,generation,event_id)
 REFERENCES usage_ledger(source_id,file_key,generation,event_id) ON DELETE CASCADE
) WITHOUT ROWID;
`

const freshQueueAndNotifications = `
CREATE TABLE IF NOT EXISTS queue_items (
	item_id TEXT PRIMARY KEY,
	session_id TEXT NOT NULL,
	position INTEGER NOT NULL,
	text TEXT NOT NULL DEFAULT '',
	attachments_json TEXT NOT NULL DEFAULT '[]',
	config_mode INTEGER NOT NULL DEFAULT 1,
	config_snapshot_json TEXT NOT NULL DEFAULT '',
	state INTEGER NOT NULL DEFAULT 1,
	turn_id TEXT NOT NULL DEFAULT '',
	client_turn_token TEXT NOT NULL DEFAULT '',
	created_by_device TEXT NOT NULL DEFAULT '',
	created_at_ms INTEGER NOT NULL,
	updated_at_ms INTEGER NOT NULL,
	flush_on_idle INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_queue_items_session_pos ON queue_items(session_id, position);
CREATE TABLE IF NOT EXISTS notifications (
	notif_id TEXT PRIMARY KEY,
	kind INTEGER NOT NULL,
	session_id TEXT NOT NULL DEFAULT '',
	title TEXT NOT NULL DEFAULT '',
	body TEXT NOT NULL DEFAULT '',
	collapse_key TEXT NOT NULL DEFAULT '',
	high_priority INTEGER NOT NULL DEFAULT 0,
	created_at_ms INTEGER NOT NULL,
	acked INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_notifications_acked ON notifications(acked, created_at_ms DESC);
`

const schemaV7 = `
CREATE TABLE agent_data_state (
 agent_id TEXT PRIMARY KEY NOT NULL,
 config_rev INTEGER NOT NULL DEFAULT 1,
 usage_rev INTEGER NOT NULL DEFAULT 0,
 catalog_rev INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE data_sources (
 source_id TEXT PRIMARY KEY NOT NULL,
 agent_id TEXT NOT NULL REFERENCES agent_data_state(agent_id),
 kind TEXT NOT NULL CHECK(kind IN ('standard','custom','discovered','history')),
 root_path TEXT, path_key TEXT, label TEXT NOT NULL,
 sessions_enabled INTEGER NOT NULL CHECK(sessions_enabled IN (0,1)),
 usage_enabled INTEGER NOT NULL CHECK(usage_enabled IN (0,1) AND (kind!='history' OR usage_enabled=0)),
 session_gen INTEGER NOT NULL DEFAULT 1, usage_gen INTEGER NOT NULL DEFAULT 1,
 availability TEXT NOT NULL, scan_status TEXT NOT NULL, error_code TEXT NOT NULL DEFAULT '',
 last_scan_ms INTEGER NOT NULL DEFAULT 0, updated_at_ms INTEGER NOT NULL,
 UNIQUE(agent_id,source_id)
);
CREATE UNIQUE INDEX idx_sources_path ON data_sources(agent_id,path_key) WHERE path_key IS NOT NULL;
CREATE UNIQUE INDEX idx_sources_standard ON data_sources(agent_id) WHERE kind='standard';
CREATE INDEX idx_sources_sessions ON data_sources(agent_id,sessions_enabled);
CREATE INDEX idx_sources_usage ON data_sources(agent_id,usage_enabled);

CREATE TABLE sessions (
	session_id TEXT PRIMARY KEY,
	agent_id TEXT NOT NULL,
	source_id TEXT NOT NULL REFERENCES data_sources(source_id),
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
	deleted_at_ms INTEGER NOT NULL DEFAULT 0,
 FOREIGN KEY(agent_id,source_id) REFERENCES data_sources(agent_id,source_id)
);
CREATE INDEX IF NOT EXISTS idx_sessions_agent ON sessions(agent_id, deleted_at_ms);
CREATE UNIQUE INDEX idx_sessions_owner_native ON sessions(agent_id,source_id,native_id)
 WHERE native_id<>'' AND deleted_at_ms=0;
CREATE INDEX idx_sessions_source ON sessions(source_id,deleted_at_ms,detached_at_ms);

CREATE TABLE history_locators (
 session_id TEXT PRIMARY KEY NOT NULL REFERENCES sessions(session_id),
 home_leaf TEXT NOT NULL, native_id TEXT NOT NULL, root_identity TEXT NOT NULL
);

CREATE TABLE usage_scan_cursors (
 source_id TEXT NOT NULL REFERENCES data_sources(source_id), file_key TEXT NOT NULL,
 purpose TEXT NOT NULL CHECK(purpose IN ('usage','limits')),
 rel_path TEXT NOT NULL, file_identity TEXT NOT NULL,
 size_bytes INTEGER NOT NULL, mtime_ns INTEGER NOT NULL, prefix_hash TEXT NOT NULL, boundary_hash TEXT NOT NULL,
 committed_offset INTEGER NOT NULL, line_no INTEGER NOT NULL, native_id TEXT NOT NULL,
 parser_version INTEGER NOT NULL, parser_state_json TEXT NOT NULL DEFAULT '{}',
 active_parser_state_json TEXT NOT NULL DEFAULT '{}', active_line_no INTEGER NOT NULL DEFAULT 0,
 active_generation INTEGER NOT NULL, scan_generation INTEGER NOT NULL, source_gen INTEGER NOT NULL,
 last_scan_ms INTEGER NOT NULL, PRIMARY KEY(source_id,file_key,purpose)
);

CREATE TABLE usage_ledger (
 source_id TEXT NOT NULL REFERENCES data_sources(source_id), file_key TEXT NOT NULL,
 generation INTEGER NOT NULL, event_id TEXT NOT NULL, copy_key TEXT NOT NULL,
 agent_id TEXT NOT NULL, native_id TEXT NOT NULL, parent_native_id TEXT NOT NULL,
 session_id TEXT NOT NULL, turn_id TEXT NOT NULL, ts_ms INTEGER NOT NULL,
 model_id TEXT NOT NULL, model_label TEXT NOT NULL, model_group TEXT NOT NULL,
 input_tokens INTEGER NOT NULL, cache_read_tokens INTEGER NOT NULL, output_tokens INTEGER NOT NULL,
 reasoning_tokens INTEGER NOT NULL, calls INTEGER NOT NULL,
 PRIMARY KEY(source_id,file_key,generation,event_id),
 FOREIGN KEY(agent_id,source_id) REFERENCES data_sources(agent_id,source_id)
);
CREATE INDEX idx_usage_agent_source_ts ON usage_ledger(agent_id,source_id,ts_ms);
CREATE INDEX idx_usage_ts ON usage_ledger(ts_ms);
CREATE INDEX idx_usage_copy ON usage_ledger(copy_key,source_id);
CREATE INDEX idx_usage_native ON usage_ledger(agent_id,source_id,native_id,event_id);
CREATE INDEX idx_usage_stream ON usage_ledger(agent_id,native_id);

CREATE TABLE quota_samples (
 source_id TEXT NOT NULL REFERENCES data_sources(source_id),
 origin TEXT NOT NULL CHECK(origin IN ('rpc','cli','rollout')),
 file_key TEXT NOT NULL, observed_ms INTEGER NOT NULL, activity_ms INTEGER NOT NULL,
 windows_json TEXT NOT NULL DEFAULT '[]', PRIMARY KEY(source_id,origin,file_key)
);

CREATE INDEX idx_quota_observed ON quota_samples(source_id,observed_ms DESC);
CREATE TABLE usage_legacy_archive (
 legacy_id TEXT PRIMARY KEY NOT NULL, source_id TEXT NOT NULL REFERENCES data_sources(source_id),
 session_id TEXT NOT NULL, ts_ms INTEGER NOT NULL, turn_id TEXT NOT NULL,
 model_id TEXT NOT NULL, model_label TEXT NOT NULL, model_group TEXT NOT NULL,
 input_tokens INTEGER NOT NULL, cache_read_tokens INTEGER NOT NULL, output_tokens INTEGER NOT NULL,
 reasoning_tokens INTEGER NOT NULL, calls INTEGER NOT NULL
);
`
