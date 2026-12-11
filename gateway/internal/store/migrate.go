package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/workspace"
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

	// Ensure physical uniqueness on (agent_id, native_id) for active sessions (#419).
	if _, err := s.writeDB.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_sessions_agent_native ON sessions(agent_id, native_id) WHERE native_id != '' AND deleted_at_ms = 0;`); err != nil {
		return fmt.Errorf("create idx_sessions_agent_native: %w", err)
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

func (s *Store) migrateFromV2() error {
	nowMs := time.Now().UnixMilli()
	tx, err := s.writeDB.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	// Load dismissed_sessions map first.
	dismissed := make(map[string]int64)
	if tableExistsOn(tx, "dismissed_sessions") {
		rows, qErr := tx.Query(`SELECT session_id, dismissed_at_ms FROM dismissed_sessions`)
		if qErr == nil {
			for rows.Next() {
				var sid string
				var ts int64
				if rows.Scan(&sid, &ts) == nil {
					dismissed[sid] = ts
				}
			}
			_ = rows.Close()
		}
	}

	// Migrate sessions_v2 -> sessions, workspaces, session_annotations, session_bindings, session_lineage.
	migratedSessions := make(map[string]bool)
	if tableExistsOn(tx, "sessions_v2") {
		rows, qErr := tx.Query(`SELECT session_id, agent_id, native_id, kind, head_seq, archived, pinned, created_at_ms, updated_at_ms, proto_bytes FROM sessions_v2`)
		if qErr != nil {
			err = qErr
			return err
		}
		type v2Row struct {
			sessionID   string
			agentID     string
			nativeID    string
			kind        int32
			headSeq     uint64
			archived    bool
			pinned      bool
			createdAtMs int64
			updatedAtMs int64
			protoBytes  []byte
		}
		var list []v2Row
		for rows.Next() {
			var r v2Row
			var arch, pin int
			if scanErr := rows.Scan(&r.sessionID, &r.agentID, &r.nativeID, &r.kind, &r.headSeq, &arch, &pin, &r.createdAtMs, &r.updatedAtMs, &r.protoBytes); scanErr != nil {
				_ = rows.Close()
				err = scanErr
				return err
			}
			r.archived = arch != 0
			r.pinned = pin != 0
			list = append(list, r)
		}
		_ = rows.Close()

		for _, r := range list {
			// Explicitly drop mock sessions on v2 -> v3 upgrade.
			if strings.EqualFold(strings.TrimSpace(r.agentID), "mock") {
				continue
			}
			decoded := decodeV2SessionSummary(r.protoBytes)
			accountID := r.agentID + "/default"
			var wsID sql.NullString
			var wsRoot sql.NullString
			if decoded.workspaceRoot != "" {
				if ws := s.resolver.Resolve(decoded.workspaceRoot); ws != nil {
					wsID = sql.NullString{String: ws.WorkspaceID, Valid: true}
					wsRoot = sql.NullString{String: ws.CanonicalPath, Valid: true}
					_, _ = tx.Exec(`
						INSERT OR IGNORE INTO workspaces (workspace_id, canonical_path, display_name, root_display, kind, git_branch, sort_key, hidden, created_at_ms, updated_at_ms)
						VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, ?)`,
						ws.WorkspaceID, ws.CanonicalPath, ws.DisplayName, ws.RootDisplay, int32(ws.Kind), ws.GitBranch, ws.SortKey, nowMs, nowMs,
					)
				}
			}
			deletedAt := dismissed[r.sessionID]
			title := decoded.title
			if title == "" {
				title = r.nativeID
			}
			// 1:1 mapping of v2 SessionKind (1=USER, 2=BACKGROUND, 3=BRANCH, 4=SUBAGENT).
			kind := model.SessionKindUser
			switch r.kind {
			case 2:
				kind = model.SessionKindBackground
			case 3:
				kind = model.SessionKindBranch
			case 4:
				kind = model.SessionKindSubagent
			}
			_, err = tx.Exec(`
				INSERT OR REPLACE INTO sessions (
					session_id, agent_id, account_id, native_id, workspace_id, workspace_root,
					authorized_roots_json, title, origin, kind, head_seq, config_json, capabilities_json,
					readonly_hint, tags_json, created_at_ms, updated_at_ms, deleted_at_ms
				) VALUES (?, ?, ?, ?, ?, ?, '[]', ?, 1, ?, ?, '{}', '{}', '', '[]', ?, ?, ?)`,
				r.sessionID, r.agentID, accountID, r.nativeID, wsID, wsRoot,
				title, int32(kind), r.headSeq, r.createdAtMs, r.updatedAtMs, deletedAt,
			)
			if err != nil {
				return err
			}
			migratedSessions[r.sessionID] = true

			// Annotations (USER source) for pinned/starred/archived.
			if r.pinned || r.archived || decoded.starred {
				var pinVal, starVal, archVal any
				if r.pinned {
					pinVal = 1
				}
				if decoded.starred {
					starVal = 1
				}
				if r.archived {
					archVal = 1
				}
				_, err = tx.Exec(`
					INSERT OR REPLACE INTO session_annotations (session_id, source, title, pinned, starred, archived, updated_at_ms)
					VALUES (?, 'USER', NULL, ?, ?, ?, ?)`,
					r.sessionID, pinVal, starVal, archVal, nowMs,
				)
				if err != nil {
					return err
				}
			}

			// Binding ordinal=0.
			_, err = tx.Exec(`
				INSERT OR REPLACE INTO session_bindings (session_id, ordinal, account_id, native_id, switch_mode, port_attempted, port_result, active, created_at_ms)
				VALUES (?, 0, ?, ?, 0, 0, '', 1, ?)`,
				r.sessionID, accountID, r.nativeID, r.createdAtMs,
			)
			if err != nil {
				return err
			}

			// Lineage.
			_, err = tx.Exec(`
				INSERT OR REPLACE INTO session_lineage (session_id, parent_session_id, root_session_id, forked_from_id, kind, parent_title)
				VALUES (?, ?, ?, '', ?, ?)`,
				r.sessionID, decoded.parentSessionID, decoded.rootSessionID, int32(kind), decoded.parentTitle,
			)
			if err != nil {
				return err
			}
		}
	}

	// Ensure any dismissed session IDs not in sessions_v2 still have a tombstone row so they stay dismissed.
	for sid, ts := range dismissed {
		if migratedSessions[sid] {
			continue
		}
		_, _ = tx.Exec(`
			INSERT OR IGNORE INTO sessions (
				session_id, agent_id, account_id, native_id, title, origin, kind, head_seq,
				created_at_ms, updated_at_ms, deleted_at_ms
			) VALUES (?, '', '', '', '', 1, 1, 0, ?, ?, ?)`,
			sid, ts, ts, ts,
		)
	}

	// Migrate queued_turns_v2 -> queue_items (dispatching -> NEEDS_CONFIRM).
	if tableExistsOn(tx, "queued_turns_v2") {
		rows, qErr := tx.Query(`SELECT queue_id, session_id, prompt, position, created_at_ms, state FROM queued_turns_v2`)
		if qErr == nil {
			type qRow struct {
				id, sid, prompt, state string
				pos, created           int64
			}
			var qList []qRow
			for rows.Next() {
				var qr qRow
				if rows.Scan(&qr.id, &qr.sid, &qr.prompt, &qr.pos, &qr.created, &qr.state) == nil {
					qList = append(qList, qr)
				}
			}
			_ = rows.Close()
			for _, qr := range qList {
				if !migratedSessions[qr.sid] {
					continue
				}
				st := model.QueueItemStateQueued
				if strings.EqualFold(qr.state, "dispatching") {
					st = model.QueueItemStateNeedsConfirm
				}
				_, _ = tx.Exec(`
					INSERT OR IGNORE INTO queue_items (
						item_id, session_id, position, text, attachments_json, config_mode,
						config_snapshot_json, pinned_account_id, state, turn_id, client_turn_token,
						created_by_device, created_at_ms, updated_at_ms
					) VALUES (?, ?, ?, ?, '[]', 1, '', '', ?, '', '', '', ?, ?)`,
					qr.id, qr.sid, qr.pos, qr.prompt, int32(st), qr.created, nowMs,
				)
			}
		}
	}

	if tableExistsOn(tx, "queue_state_v2") {
		_, _ = tx.Exec(`
			INSERT OR IGNORE INTO queue_meta (session_id, paused, paused_reason, version)
			SELECT session_id, paused, paused_reason, queue_version FROM queue_state_v2
		`)
	}

	// Expire any pending v2 approvals (we don't replay stale pre-v3 approval prompts).
	if tableExistsOn(tx, "approvals_v2") {
		_, _ = tx.Exec(`UPDATE approvals_v2 SET state = ? WHERE state = 1`, int32(model.ApprovalStateExpired))
	}

	// Copy blobs_v2 -> blobs and blob_files_v2 -> blob_files.
	if tableExistsOn(tx, "blobs_v2") {
		_, _ = tx.Exec(`
			INSERT OR IGNORE INTO blobs (blob_id, session_id, mime_type, size_bytes, data, created_at_ms)
			SELECT blob_id, session_id, mime_type, size_bytes, data, created_at_ms FROM blobs_v2
		`)
	}
	if tableExistsOn(tx, "blob_files_v2") {
		_, _ = tx.Exec(`
			INSERT OR IGNORE INTO blob_files (blob_id, session_id, filename, mime_type, file_path, size_bytes, sha256_hex, created_at_ms)
			SELECT blob_id, session_id, filename, mime_type, file_path, size_bytes, sha256_hex, created_at_ms FROM blob_files_v2
		`)
	}
	if tableExistsOn(tx, "transcript_cursors_v2") {
		_, _ = tx.Exec(`
			INSERT OR IGNORE INTO transcript_cursors (session_id, path, forward_offset, oldest_offset, updated_at_ms)
			SELECT session_id, path, forward_offset, oldest_offset, updated_at_ms FROM transcript_cursors_v2
		`)
	}

	// Rename all old v2 tables to legacy_v2_* (never delete user history abruptly).
	legacyRenames := []string{
		"sessions_v2",
		"events_v2",
		"session_snapshots_v2",
		"approvals_v2",
		"idempotency_keys_v2",
		"blobs_v2",
		"blob_files_v2",
		"transcript_cursors_v2",
		"queued_turns_v2",
		"queue_state_v2",
		"device_acks_v2",
		"dismissed_sessions",
	}
	for _, tbl := range legacyRenames {
		if tableExistsOn(tx, tbl) && !tableExistsOn(tx, "legacy_v2_"+tbl) {
			if _, rErr := tx.Exec(fmt.Sprintf("ALTER TABLE %s RENAME TO legacy_v2_%s;", tbl, tbl)); rErr != nil {
				err = rErr
				return err
			}
		}
	}

	return tx.Commit()
}

// v2SessionDecoded holds fields extracted from v2 Session proto_bytes
// matching 2ea72ce:proto/conduit/v2/session.proto without importing conduit.v2.
type v2SessionDecoded struct {
	title           string
	workspaceRoot   string
	parentSessionID string
	rootSessionID   string
	parentTitle     string
	starred         bool
}

// decodeV2SessionSummary parses wire-format tags from v2 Session (#375 P0-A):
// - tag 6 = title (string)
// - tag 7 = project (nested message: tag 3 = workspace_root)
// - tag 18 = collaboration (nested message: tag 3 = parent_session_id, tag 4 = root_session_id, tag 5 = parent_title)
// - tag 21 = starred (varint bool)
func decodeV2SessionSummary(b []byte) v2SessionDecoded {
	var out v2SessionDecoded
	if len(b) == 0 {
		return out
	}
	if b[0] == '{' {
		var m map[string]any
		if json.Unmarshal(b, &m) == nil {
			if v, ok := m["title"].(string); ok {
				out.title = v
			}
			if v, ok := m["workspace_root"].(string); ok {
				out.workspaceRoot = v
			}
			if v, ok := m["parent_session_id"].(string); ok {
				out.parentSessionID = v
			}
			if v, ok := m["root_session_id"].(string); ok {
				out.rootSessionID = v
			}
			if v, ok := m["parent_title"].(string); ok {
				out.parentTitle = v
			}
			if v, ok := m["starred"].(bool); ok {
				out.starred = v
			}
			return out
		}
	}
	walkWireFields(b, func(fieldNum uint64, wireType uint64, varintVal uint64, bytesVal []byte) {
		switch {
		case fieldNum == 6 && wireType == 2:
			out.title = string(bytesVal)
		case fieldNum == 7 && wireType == 2:
			walkWireFields(bytesVal, func(sf, sw, _ uint64, sb []byte) {
				if sf == 3 && sw == 2 {
					out.workspaceRoot = string(sb)
				}
			})
		case fieldNum == 18 && wireType == 2:
			walkWireFields(bytesVal, func(sf, sw, _ uint64, sb []byte) {
				if sw != 2 {
					return
				}
				switch sf {
				case 3:
					out.parentSessionID = string(sb)
				case 4:
					out.rootSessionID = string(sb)
				case 5:
					out.parentTitle = string(sb)
				}
			})
		case fieldNum == 21 && wireType == 0:
			out.starred = varintVal != 0
		}
	})
	return out
}

func walkWireFields(b []byte, fn func(fieldNum, wireType, varintVal uint64, bytesVal []byte)) {
	i := 0
	for i < len(b) {
		key, n := readVarint(b[i:])
		if n <= 0 {
			return
		}
		i += n
		fieldNum := key >> 3
		wireType := key & 0x7
		switch wireType {
		case 0:
			val, vn := readVarint(b[i:])
			if vn <= 0 {
				return
			}
			i += vn
			fn(fieldNum, wireType, val, nil)
		case 1:
			if i+8 > len(b) {
				return
			}
			i += 8
		case 2:
			l, ln := readVarint(b[i:])
			if ln <= 0 || i+ln+int(l) > len(b) {
				return
			}
			i += ln
			seg := b[i : i+int(l)]
			i += int(l)
			fn(fieldNum, wireType, 0, seg)
		case 5:
			if i+4 > len(b) {
				return
			}
			i += 4
		default:
			return
		}
	}
}

func readVarint(b []byte) (uint64, int) {
	var x uint64
	var s uint
	for i, c := range b {
		if i >= 10 {
			return 0, 0
		}
		if c < 0x80 {
			return x | uint64(c)<<s, i + 1
		}
		x |= uint64(c&0x7f) << s
		s += 7
	}
	return 0, 0
}

// migrateV3ToV4 performs the single-transaction v3 -> v4 self-healing migration (#419):
// 1. Removes workspaces & session workspace links that match the updated deny-list (e.g. Documents/Codex/**).
// 2. Merges split (agent_id, native_id) duplicate rows (notably agy:<uuid> + antigravity:<uuid>) into
//    the single canonical session_id ("agy:<uuid>" for antigravity), merging annotations/queue/drafts/
//    bindings/lineage/usage_ledger and physically deleting duplicate rows + snapshots + events.
// 3. Reclassifies @[Quote] side questions to SessionKindBranch (3) and resets projection_log.
func (s *Store) migrateV3ToV4() error {
	tx, err := s.writeDB.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	wsRes := s.resolver
	if wsRes == nil {
		wsRes = workspace.NewResolver()
	}

	// 1. Clean denied workspaces (skip virtual agy-project: workspaces).
	type wsRow struct {
		id   string
		path string
		kind int
	}
	var allWS []wsRow
	if rows, err := tx.Query(`SELECT workspace_id, canonical_path, kind FROM workspaces`); err == nil {
		for rows.Next() {
			var w wsRow
			if rows.Scan(&w.id, &w.path, &w.kind) == nil {
				allWS = append(allWS, w)
			}
		}
		_ = rows.Close()
	}
	deniedWSIDs := make(map[string]bool)
	for _, w := range allWS {
		if w.kind == int(model.WorkspaceKindVirtual) || strings.HasPrefix(w.path, "agy-project:") {
			continue
		}
		if wsRes.IsDenied(w.path) {
			deniedWSIDs[w.id] = true
			_, _ = tx.Exec(`UPDATE sessions SET workspace_id = '', workspace_root = '' WHERE workspace_id = ?`, w.id)
			_, _ = tx.Exec(`DELETE FROM workspaces WHERE workspace_id = ?`, w.id)
		}
	}

	// 2. Load all active sessions and group by (agent_id, native_id).
	type sessRow struct {
		sessionID    string
		agentID      string
		accountID    string
		nativeID     string
		workspaceID  string
		workspaceRt  string
		authRoots    string
		title        string
		origin       int
		kind         int
		headSeq      int64
		configJSON   string
		capsJSON     string
		readonlyHint string
		tagsJSON     string
		createdAtMs  int64
		updatedAtMs  int64
	}
	var active []sessRow
	rows, err := tx.Query(`
		SELECT session_id, agent_id, account_id, native_id, COALESCE(workspace_id, ''), COALESCE(workspace_root, ''),
		       authorized_roots_json, title, origin, kind, head_seq, config_json, capabilities_json,
		       readonly_hint, tags_json, created_at_ms, updated_at_ms
		FROM sessions
		WHERE deleted_at_ms = 0
	`)
	if err != nil {
		return fmt.Errorf("v4 query sessions: %w", err)
	}
	for rows.Next() {
		var r sessRow
		if err := rows.Scan(
			&r.sessionID, &r.agentID, &r.accountID, &r.nativeID, &r.workspaceID, &r.workspaceRt,
			&r.authRoots, &r.title, &r.origin, &r.kind, &r.headSeq, &r.configJSON, &r.capsJSON,
			&r.readonlyHint, &r.tagsJSON, &r.createdAtMs, &r.updatedAtMs,
		); err != nil {
			_ = rows.Close()
			return fmt.Errorf("v4 scan session: %w", err)
		}
		// Clear denied workspace_root on individual sessions too.
		if r.workspaceRt != "" && !strings.HasPrefix(r.workspaceRt, "agy-project:") && wsRes.IsDenied(r.workspaceRt) {
			r.workspaceID = ""
			r.workspaceRt = ""
			_, _ = tx.Exec(`UPDATE sessions SET workspace_id = '', workspace_root = '' WHERE session_id = ?`, r.sessionID)
		}
		if deniedWSIDs[r.workspaceID] {
			r.workspaceID = ""
			r.workspaceRt = ""
		}
		active = append(active, r)
	}
	_ = rows.Close()

	type groupKey struct {
		agentID  string
		nativeID string
	}
	groups := make(map[groupKey][]sessRow)
	var groupOrder []groupKey
	for _, r := range active {
		if r.nativeID == "" {
			continue
		}
		nat := r.nativeID
		if r.agentID == "antigravity" {
			nat = stripAGYPrefixStore(nat)
		}
		gk := groupKey{agentID: r.agentID, nativeID: nat}
		if _, exists := groups[gk]; !exists {
			groupOrder = append(groupOrder, gk)
		}
		groups[gk] = append(groups[gk], r)
	}

	kindPriority := func(k int) int {
		switch model.SessionKind(k) {
		case model.SessionKindSubagent:
			return 4
		case model.SessionKindBranch:
			return 3
		case model.SessionKindBackground:
			return 2
		default:
			return 1
		}
	}
	isGoodTitle := func(t, nat string) bool {
		t = strings.TrimSpace(t)
		if t == "" || t == nat || strings.HasPrefix(t, "@[Quote]") || isUUIDLikeStore(t) {
			return false
		}
		return true
	}

	for _, gk := range groupOrder {
		grp := groups[gk]
		canonicalSID := grp[0].sessionID
		if gk.agentID == "antigravity" {
			canonicalSID = "agy:" + gk.nativeID
		} else if len(grp) > 1 {
			// Pick row with highest updated_at_ms / head_seq as canonical.
			best := grp[0]
			for _, r := range grp[1:] {
				if r.updatedAtMs > best.updatedAtMs || (r.updatedAtMs == best.updatedAtMs && r.headSeq > best.headSeq) {
					best = r
				}
			}
			canonicalSID = best.sessionID
		}

		needRewrite := len(grp) > 1
		if !needRewrite && (grp[0].sessionID != canonicalSID || grp[0].nativeID != gk.nativeID) {
			needRewrite = true
		}
		if !needRewrite {
			// Still enforce @[Quote] -> SessionKindBranch on single rows.
			if strings.HasPrefix(strings.TrimSpace(grp[0].title), "@[Quote]") && grp[0].kind == int(model.SessionKindUser) {
				_, _ = tx.Exec(`UPDATE sessions SET kind = ? WHERE session_id = ?`, int(model.SessionKindBranch), grp[0].sessionID)
			}
			continue
		}

		// Merge all rows in grp into one canonical sessRow.
		merged := grp[0]
		merged.sessionID = canonicalSID
		merged.nativeID = gk.nativeID
		merged.workspaceID = ""
		merged.workspaceRt = ""
		merged.title = ""
		merged.kind = int(model.SessionKindUser)
		merged.headSeq = 0
		merged.createdAtMs = 0
		merged.updatedAtMs = 0
		merged.configJSON = "{}"
		merged.capsJSON = "{}"
		merged.tagsJSON = "[]"

		rootSeen := make(map[string]bool)
		var authRootUnion []string
		hasQuote := false

		// Sort preference: pick canonical-prefix row's title first if good, and prefer non-empty workspace.
		for _, r := range grp {
			if strings.HasPrefix(strings.TrimSpace(r.title), "@[Quote]") {
				hasQuote = true
			}
			if kindPriority(r.kind) > kindPriority(merged.kind) {
				merged.kind = r.kind
			}
			if r.workspaceID != "" && (merged.workspaceID == "" || strings.HasPrefix(r.sessionID, "antigravity:")) {
				merged.workspaceID = r.workspaceID
				merged.workspaceRt = r.workspaceRt
			}
			if isGoodTitle(r.title, gk.nativeID) {
				if merged.title == "" || strings.HasPrefix(r.sessionID, "agy:") {
					merged.title = strings.TrimSpace(r.title)
				}
			}
			var roots []string
			if json.Unmarshal([]byte(r.authRoots), &roots) == nil {
				for _, rt := range roots {
					rt = strings.TrimSpace(rt)
					if rt == "" {
						continue
					}
					lk := strings.ToLower(rt)
					if !rootSeen[lk] {
						rootSeen[lk] = true
						authRootUnion = append(authRootUnion, rt)
					}
				}
			}
			if r.headSeq > merged.headSeq {
				merged.headSeq = r.headSeq
			}
			if r.createdAtMs > 0 && (merged.createdAtMs == 0 || r.createdAtMs < merged.createdAtMs) {
				merged.createdAtMs = r.createdAtMs
			}
			if r.updatedAtMs > merged.updatedAtMs {
				merged.updatedAtMs = r.updatedAtMs
			}
			if r.configJSON != "" && r.configJSON != "{}" && merged.configJSON == "{}" {
				merged.configJSON = r.configJSON
			}
			if r.capsJSON != "" && r.capsJSON != "{}" {
				if merged.capsJSON == "{}" || strings.HasPrefix(r.sessionID, "antigravity:") {
					merged.capsJSON = r.capsJSON
				}
			}
			if r.tagsJSON != "" && r.tagsJSON != "[]" && merged.tagsJSON == "[]" {
				merged.tagsJSON = r.tagsJSON
			}
			if r.readonlyHint != "" && merged.readonlyHint == "" {
				merged.readonlyHint = r.readonlyHint
			}
		}
		if hasQuote && kindPriority(int(model.SessionKindBranch)) >= kindPriority(merged.kind) {
			merged.kind = int(model.SessionKindBranch)
		}
		if merged.title == "" {
			for _, r := range grp {
				if strings.TrimSpace(r.title) != "" {
					merged.title = strings.TrimSpace(r.title)
					break
				}
			}
		}
		if merged.title == "" {
			merged.title = gk.nativeID
		}
		if authRootUnion == nil {
			authRootUnion = []string{}
		}
		authBytes, _ := json.Marshal(authRootUnion)
		merged.authRoots = string(authBytes)

		// Delete duplicate old session rows first? No: migrate child tables from every oldSID != canonicalSID,
		// then upsert canonicalSID, then delete oldSID rows!
		// First ensure canonicalSID exists in sessions so child FKs (if any) are satisfied.
		if _, err := tx.Exec(`
			INSERT INTO sessions (
				session_id, agent_id, account_id, native_id, workspace_id, workspace_root,
				authorized_roots_json, title, origin, kind, head_seq, config_json, capabilities_json,
				readonly_hint, tags_json, created_at_ms, updated_at_ms, deleted_at_ms
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0)
			ON CONFLICT(session_id) DO UPDATE SET
				agent_id = excluded.agent_id,
				account_id = excluded.account_id,
				native_id = excluded.native_id,
				workspace_id = excluded.workspace_id,
				workspace_root = excluded.workspace_root,
				authorized_roots_json = excluded.authorized_roots_json,
				title = excluded.title,
				origin = excluded.origin,
				kind = excluded.kind,
				head_seq = excluded.head_seq,
				config_json = excluded.config_json,
				capabilities_json = excluded.capabilities_json,
				readonly_hint = excluded.readonly_hint,
				tags_json = excluded.tags_json,
				created_at_ms = excluded.created_at_ms,
				updated_at_ms = excluded.updated_at_ms,
				deleted_at_ms = 0
		`,
			merged.sessionID, merged.agentID, merged.accountID, merged.nativeID, merged.workspaceID, merged.workspaceRt,
			merged.authRoots, merged.title, merged.origin, merged.kind, merged.headSeq, merged.configJSON, merged.capsJSON,
			merged.readonlyHint, merged.tagsJSON, merged.createdAtMs, merged.updatedAtMs,
		); err != nil {
			return fmt.Errorf("v4 upsert canonical session %s: %w", canonicalSID, err)
		}

		for _, r := range grp {
			if r.sessionID == canonicalSID {
				continue
			}
			oldSID := r.sessionID
			// Merge session_annotations (coalesce missing fields into canonicalSID)
			_, _ = tx.Exec(`
				INSERT INTO session_annotations (session_id, title, pinned, starred, archived, updated_at_ms)
				SELECT ?, title, pinned, starred, archived, updated_at_ms
				FROM session_annotations WHERE session_id = ?
				ON CONFLICT(session_id) DO UPDATE SET
					title = COALESCE(session_annotations.title, excluded.title),
					pinned = COALESCE(session_annotations.pinned, excluded.pinned),
					starred = COALESCE(session_annotations.starred, excluded.starred),
					archived = COALESCE(session_annotations.archived, excluded.archived),
					updated_at_ms = MAX(session_annotations.updated_at_ms, excluded.updated_at_ms)
			`, canonicalSID, oldSID)
			_, _ = tx.Exec(`DELETE FROM session_annotations WHERE session_id = ?`, oldSID)

			// Merge queue_items, drafts, session_bindings, session_lineage
			_, _ = tx.Exec(`UPDATE OR IGNORE queue_items SET session_id = ? WHERE session_id = ?`, canonicalSID, oldSID)
			_, _ = tx.Exec(`DELETE FROM queue_items WHERE session_id = ?`, oldSID)
			_, _ = tx.Exec(`DELETE FROM queue_meta WHERE session_id = ?`, oldSID)

			_, _ = tx.Exec(`
				INSERT OR IGNORE INTO drafts (session_id, text, attachments_json, rev, updated_by_device, updated_at_ms)
				SELECT ?, text, attachments_json, rev, updated_by_device, updated_at_ms
				FROM drafts WHERE session_id = ?
			`, canonicalSID, oldSID)
			_, _ = tx.Exec(`DELETE FROM drafts WHERE session_id = ?`, oldSID)

			_, _ = tx.Exec(`UPDATE OR IGNORE session_bindings SET session_id = ? WHERE session_id = ?`, canonicalSID, oldSID)
			_, _ = tx.Exec(`DELETE FROM session_bindings WHERE session_id = ?`, oldSID)

			_, _ = tx.Exec(`
				INSERT OR IGNORE INTO session_lineage (session_id, parent_session_id, root_session_id, forked_from_id, kind, parent_title)
				SELECT ?, parent_session_id, root_session_id, forked_from_id, kind, parent_title
				FROM session_lineage WHERE session_id = ?
			`, canonicalSID, oldSID)
			_, _ = tx.Exec(`DELETE FROM session_lineage WHERE session_id = ?`, oldSID)

			// Rewrite usage_ledger, approvals, blobs, blob_files, notifications
			_, _ = tx.Exec(`UPDATE usage_ledger SET session_id = ? WHERE session_id = ?`, canonicalSID, oldSID)
			_, _ = tx.Exec(`UPDATE approvals SET session_id = ? WHERE session_id = ?`, canonicalSID, oldSID)
			_, _ = tx.Exec(`UPDATE blobs SET session_id = ? WHERE session_id = ?`, canonicalSID, oldSID)
			_, _ = tx.Exec(`UPDATE blob_files SET session_id = ? WHERE session_id = ?`, canonicalSID, oldSID)
			_, _ = tx.Exec(`UPDATE notifications SET session_id = ? WHERE session_id = ?`, canonicalSID, oldSID)

			// Purge duplicate snapshots, events, runs, transcript_cursors, and the duplicate session row
			_, _ = tx.Exec(`DELETE FROM session_snapshots WHERE session_id = ?`, oldSID)
			_, _ = tx.Exec(`DELETE FROM events WHERE session_id = ?`, oldSID)
			_, _ = tx.Exec(`DELETE FROM runs WHERE session_id = ?`, oldSID)
			_, _ = tx.Exec(`DELETE FROM transcript_cursors WHERE session_id = ?`, oldSID)
			_, _ = tx.Exec(`DELETE FROM sessions WHERE session_id = ?`, oldSID)
		}
	}

	// 3. Enforce @[Quote] -> Branch on any remaining rows and clean projection_log for fresh epoch.
	_, _ = tx.Exec(`UPDATE sessions SET kind = ? WHERE title LIKE '@[Quote]%' AND kind = ?`, int(model.SessionKindBranch), int(model.SessionKindUser))
	_, _ = tx.Exec(`DELETE FROM projection_log`)

	return tx.Commit()
}

func stripAGYPrefixStore(id string) string {
	id = strings.TrimSpace(id)
	id = strings.TrimPrefix(id, "antigravity:")
	id = strings.TrimPrefix(id, "agy:")
	return id
}

func isUUIDLikeStore(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if r != '-' {
				return false
			}
			continue
		}
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}
