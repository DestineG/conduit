package store

import (
	"database/sql"
	"fmt"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"strings"
	"time"
)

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
