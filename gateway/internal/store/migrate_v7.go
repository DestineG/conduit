package store

import (
	"database/sql"
	"fmt"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
)

func (s *Store) write(fn func(*sql.Tx) error) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.writeDB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func ensureV7Columns(tx *sql.Tx) error {
	var groupsExist bool
	if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_schema WHERE type='table' AND name='usage_delta_groups')").Scan(&groupsExist); err != nil {
		return err
	}
	var aliasesExist bool
	if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_schema WHERE type='table' AND name='usage_step_aliases')").Scan(&aliasesExist); err != nil {
		return err
	}
	for _, col := range v7Columns {
		var present bool
		if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM pragma_table_info(?) WHERE name=?)", col.table, col.name).Scan(&present); err != nil {
			return err
		}
		if !present {
			if _, err := tx.Exec("ALTER TABLE " + col.table + " ADD COLUMN " + col.name + " " + col.definition); err != nil {
				return err
			}
			// Earlier v7 cursors only describe the published ledger when
			// they are not in the middle of scanning its replacement.
			if col.table == "usage_scan_cursors" {
				src := "parser_state_json"
				if col.name == "active_line_no" {
					src = "line_no"
				}
				if _, err := tx.Exec("UPDATE usage_scan_cursors SET " + col.name + "=" + src + " WHERE active_generation=scan_generation"); err != nil {
					return err
				}
			}
			if col.name == "legacy_copy_key" {
				aliasesExist = false
			}
			if col.name == "quota_blocked" {
				if _, err := tx.Exec(`UPDATE queue_meta SET quota_blocked=1 WHERE paused_for_quota=1 OR blocked_model<>''`); err != nil {
					return err
				}
			}
			if col.name == "needs_review" {
				// Pre-release v7 represented these review pauses by reason alone.
				if _, err := tx.Exec(`UPDATE queue_meta SET needs_review=1 WHERE paused AND
                paused_reason IN ('Review queue before resuming','桌面登录状态已变化，请确认后继续');
                UPDATE queue_items SET flush_on_idle=0 WHERE session_id IN (SELECT session_id FROM queue_meta WHERE needs_review);`); err != nil {
					return err
				}
			}
		}
	}
	// Invalidate only pre-alias transcript cursors. Keep the active ledger
	// readable until a replacement generation is published, even if the
	// original file is no longer available.
	if !aliasesExist {
		if _, err := tx.Exec(`UPDATE usage_scan_cursors SET parser_version=0
 WHERE purpose='usage' AND parser_version=3`); err != nil {
			return err
		}
	}
	// Older cumulative keys encode a file-local epoch and subtraction.
	// Rebuild only affected rollout cursors. Keep the active generation
	// available until its complete replacement is published.
	if _, err := tx.Exec(`UPDATE usage_scan_cursors AS c SET parser_version=0
 WHERE purpose='usage' AND parser_version=2 AND EXISTS (
 SELECT 1 FROM usage_ledger l WHERE (l.source_id,l.file_key,l.generation)=(c.source_id,c.file_key,c.scan_generation)
 AND l.counter_flags & ? AND l.copy_key NOT GLOB 'total/*')`, model.CumulativeUsage); err != nil {
		return err
	}
	// Keep the shared queue_meta layout compatible with legacy v7 writers.
	_, err := tx.Exec(stepAliasSchema + `CREATE TABLE IF NOT EXISTS queue_quota_blocks (
 session_id TEXT PRIMARY KEY REFERENCES queue_meta(session_id) ON DELETE CASCADE,
 blocked_at_ms INTEGER NOT NULL
)`)
	// Backfill only published generations on databases from earlier v7 builds.
	if err == nil && !groupsExist {
		_, err = tx.Exec(publishDeltaGroups)
	}
	return err
}

func (s *Store) migrateV7(fresh bool) error {
	standards, owners, err := s.preflight(fresh)
	if err != nil {
		return err
	}
	return s.write(func(tx *sql.Tx) error {
		setup := commonSchema + freshQueueAndNotifications
		if !fresh {
			setup = `
ALTER TABLE sessions RENAME TO sessions_v6;
DROP INDEX IF EXISTS idx_sessions_agent;
ALTER TABLE usage_ledger RENAME TO ledger_v6;
CREATE TEMP TABLE owner_map (
 agent_id TEXT,account_id TEXT,source_id TEXT,leaf TEXT,identity TEXT,
 PRIMARY KEY(agent_id,account_id)
);`
		}
		if _, err := tx.Exec(setup + schemaV7); err != nil {
			return fmt.Errorf("create v7 schema: %w", err)
		}
		if err := ensureV7Columns(tx); err != nil {
			return err
		}
		for _, d := range standards {
			if err := insertSource(tx, d); err != nil {
				return err
			}
		}
		if !fresh {
			if err := copyLegacy(tx, standards, owners); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`INSERT OR REPLACE INTO meta(key,value) VALUES
('usage_revision','0'),('source_barrier_rev','0'),('host_epoch',?)`, ids.NewEpoch()); err != nil {
			return err
		}
		if _, err := tx.Exec("PRAGMA user_version=7"); err != nil {
			return err
		}
		var bad bool
		if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM pragma_foreign_key_check)").Scan(&bad); err != nil {
			return err
		}
		if bad {
			return fmt.Errorf("v7 foreign key check failed")
		}
		var result string
		if err := tx.QueryRow("PRAGMA integrity_check").Scan(&result); err != nil {
			return err
		}
		if result != "ok" {
			return fmt.Errorf("v7 integrity check failed")
		}
		return nil
	})
}

// Keep every SID intact. If two verified desktop mappings would collide,
// retain the seeded owner and move each extra row into private history.
func copyLegacy(tx *sql.Tx, standards map[string]model.DataSource, owners []legacyOwner) error {
	for _, o := range owners {
		d := standards[o.agent]
		if !o.standard {
			d = o.history("")
			if err := insertSource(tx, d); err != nil {
				return err
			}
		}
		if _, err := tx.Exec("INSERT INTO owner_map VALUES(?,?,?,?,?)", o.agent, o.id, d.SourceID, o.leaf, o.identity); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`
CREATE TEMP TABLE session_map AS
 SELECT s.session_id,s.agent_id,s.account_id,m.source_id,
 CASE WHEN s.deleted_at_ms=0 AND s.native_id<>'' THEN
 row_number() OVER(PARTITION BY s.agent_id,m.source_id,s.native_id,s.deleted_at_ms
 ORDER BY s.account_id=s.agent_id||'/default' DESC,s.session_id) ELSE 1 END AS rank
 FROM sessions_v6 s JOIN owner_map m USING(agent_id,account_id);
CREATE UNIQUE INDEX session_map_id ON session_map(session_id);`); err != nil {
		return err
	}
	rows, err := tx.Query("SELECT agent_id,account_id,session_id FROM session_map WHERE rank>1")
	if err != nil {
		return err
	}
	var duplicates []model.DataSource
	var ids []string
	for rows.Next() {
		var o legacyOwner
		var sid string
		if err := rows.Scan(&o.agent, &o.id, &sid); err != nil {
			rows.Close()
			return err
		}
		duplicates = append(duplicates, o.history(sid))
		ids = append(ids, sid)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for i, d := range duplicates {
		if err := insertSource(tx, d); err != nil {
			return err
		}
		if _, err := tx.Exec("UPDATE session_map SET source_id=? WHERE session_id=?", d.SourceID, ids[i]); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(copyV6Rows); err != nil {
		return fmt.Errorf("copy v6 records: %w", err)
	}
	var ok bool
	if err := tx.QueryRow(`SELECT (SELECT count(*) FROM sessions_v6)=(SELECT count(*) FROM sessions)
 AND (SELECT count(*) FROM ledger_v6)=(SELECT count(*) FROM usage_legacy_archive)`).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("missing legacy owner")
	}
	_, err = tx.Exec(retireV6)
	return err
}

const copyV6Rows = `
INSERT INTO sessions(session_id,agent_id,source_id,native_id,workspace_id,workspace_root,authorized_roots_json,
 title,origin,kind,head_seq,config_json,capabilities_json,readonly_hint,tags_json,
 created_at_ms,updated_at_ms,remote_archived,detached_at_ms,deleted_at_ms)
SELECT s.session_id,s.agent_id,m.source_id,s.native_id,s.workspace_id,s.workspace_root,s.authorized_roots_json,
 s.title,s.origin,s.kind,s.head_seq,s.config_json,s.capabilities_json,s.readonly_hint,s.tags_json,
 s.created_at_ms,s.updated_at_ms,s.remote_archived,s.detached_at_ms,s.deleted_at_ms
 FROM sessions_v6 s JOIN session_map m USING(session_id);

INSERT INTO history_locators
 SELECT s.session_id,m.leaf,s.native_id,m.identity FROM sessions_v6 s JOIN owner_map m USING(agent_id,account_id)
 WHERE m.leaf<>'' AND s.native_id<>'';

INSERT INTO usage_legacy_archive
 SELECT l.id,coalesce(s.source_id,m.source_id),l.session_id,l.ts_ms,l.turn_id,l.model_id,l.model_label,l.model_group,
 l.input_tokens,l.cache_read_tokens,l.output_tokens,l.reasoning_tokens,l.calls
 FROM ledger_v6 l JOIN owner_map m USING(agent_id,account_id)
 LEFT JOIN session_map s USING(session_id,agent_id,account_id);
`

const pauseQueueConflict = `
 ON CONFLICT(session_id) DO UPDATE SET paused=1,
 paused_reason=CASE WHEN paused=1 AND paused_by_system=0 AND paused_reason<>'' THEN paused_reason ELSE excluded.paused_reason END,
 paused_by_system=0,paused_for_quota=0,needs_review=1,version=version+1;`

const retireV6 = `
INSERT INTO queue_meta(session_id,paused,paused_reason,needs_review,version)
 SELECT session_id,1,'Review queue before resuming',1,1 FROM (
  SELECT session_id FROM queue_items WHERE state=2 OR pinned_account_id<>''
  UNION SELECT session_id FROM sessions JOIN data_sources USING(source_id) WHERE data_sources.kind='history'
  AND (session_id IN (SELECT session_id FROM queue_items) OR session_id IN (SELECT session_id FROM queue_meta))
 ) WHERE 1 ` + pauseQueueConflict + `
UPDATE queue_items SET flush_on_idle=0 WHERE session_id IN (SELECT session_id FROM queue_meta WHERE needs_review);
UPDATE queue_items SET state=3 WHERE state=2 OR pinned_account_id<>'';
ALTER TABLE queue_items DROP COLUMN pinned_account_id;
UPDATE notifications SET title='Check desktop sign-in',body='',collapse_key=''
 WHERE kind=7 OR suggestion_json<>'';
ALTER TABLE notifications DROP COLUMN suggestion_json;
DROP TABLE session_map;
DROP TABLE owner_map;
DROP TABLE sessions_v6;
DROP TABLE ledger_v6;
DROP TABLE usage_daily;
DROP TABLE session_bindings;
DROP TABLE accounts;
DELETE FROM projection_log;
`
