package store

import (
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

var ErrInvalidSource = errors.New("store: invalid source")

type DataSourceUpdate struct {
	AgentID           string
	ExpectedConfigRev uint64
	Selections        []model.SourceSelection
	// Add contains validated, canonical custom roots, never raw client input.
	Add             []model.DataSource
	ForgetCustomIDs []string
	// BarrierRev is the pre-change projection revision held by the coordinator.
	BarrierRev uint64
	// Snapshots by source include items and cursors ahead of buffered commits.
	WithdrawalHeads     map[string]uint64
	WithdrawalSnapshots map[string][]model.SessionSnapshot
}
type DataSourceResult struct {
	State              model.AgentSources
	RetractedUsageRows int64
}

func availability(d model.DataSource) string {
	if d.Available {
		return "available"
	}
	return "unavailable"
}

func insertSource(tx *sql.Tx, d model.DataSource) error {
	if (d.AgentID == "" && d.Kind != model.SourceKindHistory) || d.SourceID == "" {
		return ErrInvalidSource
	}
	if _, err := tx.Exec("INSERT INTO agent_data_state(agent_id) VALUES(?) ON CONFLICT DO NOTHING", d.AgentID); err != nil {
		return err
	}
	if d.ScanState == "" {
		d.ScanState = model.ScanStateIdle
		if d.UsageEnabled {
			d.ScanState = model.ScanStatePending
		}
		if !d.Available {
			d.ScanState = model.ScanStateUnavailable
		}
	}
	_, err := tx.Exec(`INSERT INTO data_sources(source_id,agent_id,kind,root_path,path_key,label,sessions_enabled,
usage_enabled,availability,scan_status,updated_at_ms)
VALUES(?,?,?,nullif(?,''),nullif(?,''),?,?,?,?,?,?)`, d.SourceID, d.AgentID, d.Kind, d.RootPath, d.PathKey, d.Label, d.SessionsEnabled, d.UsageEnabled, availability(d), d.ScanState, time.Now().UnixMilli())
	return err
}

func (s *Store) SourceBarrierRev() (uint64, error) { return s.counter("source_barrier_rev") }
func (s *Store) UsageRevision() (uint64, error)    { return s.counter("usage_revision") }
func (s *Store) counter(key string) (uint64, error) {
	var v uint64
	err := s.readDB.QueryRow("SELECT value FROM meta WHERE key=?", key).Scan(&v)
	return v, err
}

func bumpUsage(tx *sql.Tx, agent string) error {
	if _, err := tx.Exec("UPDATE meta SET value=value+1 WHERE key='usage_revision'"); err != nil {
		return err
	}
	_, err := tx.Exec("UPDATE agent_data_state SET usage_rev=(SELECT value FROM meta WHERE key='usage_revision') WHERE agent_id=?", agent)
	return err
}

func bumpConfig(tx *sql.Tx, agent string) error {
	_, err := tx.Exec("UPDATE agent_data_state SET config_rev=config_rev+1,catalog_rev=catalog_rev+1 WHERE agent_id=?", agent)
	return err
}

type queryer interface {
	QueryRow(string, ...any) *sql.Row
	Query(string, ...any) (*sql.Rows, error)
}

func state(q queryer, agent string) (model.AgentDataState, error) {
	a := model.AgentDataState{AgentID: agent}
	err := q.QueryRow("SELECT config_rev,usage_rev,catalog_rev FROM agent_data_state WHERE agent_id=?", agent).Scan(&a.ConfigRev, &a.UsageRev, &a.CatalogRev)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return a, err
}
func (s *Store) AgentDataState(agent string) (model.AgentDataState, error) {
	return state(s.readDB, agent)
}

func (s *Store) ListDataSources(agent string) (model.AgentSources, error) {
	tx, err := s.readDB.Begin()
	if err != nil {
		return model.AgentSources{}, err
	}
	defer tx.Rollback()
	return s.listSources(tx, agent)
}

// Expose a bounded leaf only, independent of host path separator.
func pathHint(root string) string {
	parts := strings.FieldsFunc(root, func(r rune) bool { return r == '/' || r == '\\' })
	if len(parts) < 2 {
		return ""
	}
	leaf := []rune(parts[len(parts)-1])
	if len(leaf) > 24 {
		leaf = leaf[len(leaf)-24:]
	}
	return "…/" + strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("_.- ", r) {
			return r
		}
		return '_'
	}, string(leaf))
}

func (s *Store) listSources(q queryer, agent string) (model.AgentSources, error) {
	a, err := state(q, agent)
	out := model.AgentSources{AgentID: agent, ConfigRev: a.ConfigRev, UsageRev: a.UsageRev}
	if err != nil {
		return out, err
	}
	rows, err := q.Query(`SELECT source_id,kind,label,coalesce(root_path,''),coalesce(path_key,''),sessions_enabled,usage_enabled,
 session_gen,usage_gen,availability='available',scan_status,error_code,last_scan_ms,updated_at_ms,
 CASE WHEN sessions_enabled THEN (SELECT count(*) FROM sessions s WHERE s.source_id=d.source_id AND deleted_at_ms=0 AND detached_at_ms=0) ELSE 0 END,
 CASE WHEN sessions_enabled THEN coalesce((SELECT max(updated_at_ms) FROM sessions s WHERE s.source_id=d.source_id AND deleted_at_ms=0 AND detached_at_ms=0),0) ELSE 0 END
 FROM data_sources d WHERE agent_id=? AND availability!='forgotten' ORDER BY kind='standard' DESC,label,source_id`, agent)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		d := model.DataSource{AgentID: agent, SupportsSessions: true}
		if err := rows.Scan(&d.SourceID, &d.Kind, &d.Label, &d.RootPath, &d.PathKey, &d.SessionsEnabled, &d.UsageEnabled, &d.SessionGen, &d.UsageGen, &d.Available, &d.ScanState, &d.ErrorCode, &d.LastScanMs, &d.UpdatedAtMs, &d.RecentSessionCount, &d.LastActivityMs); err != nil {
			return out, err
		}
		if d.ScanState == model.ScanStateScanning {
			if gen, ok := s.scanning.Load(d.SourceID); !ok || gen != d.UsageGen {
				d.ScanState = model.ScanStatePending
			}
		}
		d.PathHint = pathHint(d.RootPath)
		d.ReadOnly = d.Kind != model.SourceKindStandard
		d.SupportsUsage = d.Kind != model.SourceKindHistory
		out.Sources = append(out.Sources, d)
	}
	return out, rows.Err()
}

// The discovery layer resolves and guards paths before entering the writer.
// Only initial registration chooses defaults. Re-observation never reselects.
func (s *Store) EnsureStandardSource(d model.DataSource) error {
	d.Kind = model.SourceKindStandard
	d.SessionsEnabled, d.UsageEnabled = true, true
	return s.write(func(tx *sql.Tx) error {
		_, priorErr := state(tx, d.AgentID)
		if priorErr != nil && !errors.Is(priorErr, ErrNotFound) {
			return priorErr
		}
		added, err := mergeSource(tx, d)
		if err != nil || !added {
			return err
		}
		if priorErr == nil {
			if err := bumpConfig(tx, d.AgentID); err != nil {
				return err
			}
		}
		return bumpUsage(tx, d.AgentID)
	})
}
func (s *Store) UpsertDiscoveredSources(agent string, ds []model.DataSource) error {
	return s.write(func(tx *sql.Tx) error {
		changed := false
		for _, d := range ds {
			if d.AgentID != "" && d.AgentID != agent {
				return ErrInvalidSource
			}
			d.AgentID, d.Kind = agent, model.SourceKindDiscovered
			d.SessionsEnabled, d.UsageEnabled = false, false
			added, err := mergeSource(tx, d)
			if err != nil {
				return err
			}
			changed = changed || added
		}
		if changed {
			return bumpConfig(tx, agent)
		}
		return nil
	})
}

func validSource(d *model.DataSource) bool {
	if d.AgentID == "" || d.PathKey == "" || d.RootPath == "" || !localAbsolute(d.RootPath) || pathKey(d.RootPath) != d.PathKey {
		return false
	}
	id := SourceID(d.AgentID, d.PathKey)
	if d.SourceID == "" {
		d.SourceID = id
	}
	return d.SourceID == id
}

func mergeSource(tx *sql.Tx, d model.DataSource) (bool, error) {
	if !validSource(&d) {
		return false, ErrInvalidSource
	}
	var kind model.SourceKind
	var avail, agent, key, label string
	err := tx.QueryRow("SELECT agent_id,kind,availability,path_key,label FROM data_sources WHERE source_id=?", d.SourceID).Scan(&agent, &kind, &avail, &key, &label)
	if errors.Is(err, sql.ErrNoRows) {
		return true, insertSource(tx, d)
	}
	if err != nil {
		return false, err
	}
	if agent != d.AgentID || key != d.PathKey {
		return false, ErrConflict
	}
	if d.Kind == model.SourceKindDiscovered && (kind != d.Kind || avail == "forgotten") {
		return false, nil
	}
	if kind != d.Kind {
		return false, ErrConflict
	}
	if d.Kind == model.SourceKindCustom {
		if avail != "forgotten" {
			return false, ErrConflict
		}
		_, err = tx.Exec(`UPDATE data_sources SET availability=?,root_path=?,label=?,updated_at_ms=? WHERE source_id=?`,
			availability(d), d.RootPath, d.Label, time.Now().UnixMilli(), d.SourceID)
		return true, err
	}
	renamed := d.Kind == model.SourceKindDiscovered && d.Label != "" && d.Label != label
	if renamed {
		if _, err = tx.Exec("UPDATE data_sources SET label=?,updated_at_ms=? WHERE source_id=?", d.Label, time.Now().UnixMilli(), d.SourceID); err != nil {
			return false, err
		}
	}
	if availability(d) != avail {
		_, err = tx.Exec(`UPDATE data_sources SET availability=?,scan_status=CASE WHEN ?=0 THEN 'unavailable'
WHEN usage_enabled THEN 'pending' ELSE 'idle' END,updated_at_ms=? WHERE source_id=?`, availability(d), d.Available, time.Now().UnixMilli(), d.SourceID)
		if err == nil {
			err = bumpUsage(tx, agent)
		}
	}
	return renamed, err
}

func (s *Store) ApplyDataSourceUpdate(u DataSourceUpdate) (DataSourceResult, error) {
	var result DataSourceResult
	err := s.write(func(tx *sql.Tx) error {
		current, err := s.listSources(tx, u.AgentID)
		if err != nil {
			return err
		}
		if current.ConfigRev != u.ExpectedConfigRev {
			return ErrConflict
		}
		sources := map[string]model.DataSource{}
		for _, d := range current.Sources {
			sources[d.SourceID] = d
		}
		patch := append([]model.SourceSelection(nil), u.Selections...)
		for _, d := range u.Add {
			if d.AgentID != "" && d.AgentID != u.AgentID {
				return ErrInvalidSource
			}
			d.AgentID, d.Kind = u.AgentID, model.SourceKindCustom
			if !validSource(&d) {
				return ErrInvalidSource
			}
			patch = append(patch, model.SourceSelection{SourceID: d.SourceID, SessionsEnabled: d.SessionsEnabled, UsageEnabled: d.UsageEnabled})
			d.SessionsEnabled, d.UsageEnabled = false, false
			if _, err := mergeSource(tx, d); err != nil {
				return err
			}
			sources[d.SourceID] = d
		}
		forgetStart := len(patch)
		for _, id := range u.ForgetCustomIDs {
			patch = append(patch, model.SourceSelection{SourceID: id})
		}
		changed, visibility, barrier := len(u.Add) > 0, false, false
		seen := map[string]bool{}
		for i, p := range patch {
			id := p.SourceID
			d, ok := sources[id]
			if !ok {
				return ErrNotFound
			}
			forget := i >= forgetStart
			if seen[id] || forget && d.Kind != model.SourceKindCustom || p.UsageEnabled && d.Kind == model.SourceKindHistory {
				return ErrInvalidSource
			}
			seen[id] = true
			ds, du := d.SessionsEnabled != p.SessionsEnabled, d.UsageEnabled != p.UsageEnabled
			if !ds && !du && !forget {
				continue
			}
			changed = true
			visibility = visibility || ds || du
			if ds && !p.SessionsEnabled {
				barrier = true
				if err := pauseSourceQueues(tx, id, u.WithdrawalSnapshots[id], u.WithdrawalHeads); err != nil {
					return err
				}
			}
			if du && !p.UsageEnabled {
				res, err := tx.Exec("DELETE FROM usage_ledger WHERE source_id=?", id)
				if err != nil {
					return err
				}
				n, err := res.RowsAffected()
				if err != nil {
					return err
				}
				result.RetractedUsageRows += n
				if _, err = tx.Exec("DELETE FROM usage_scan_cursors WHERE source_id=? AND purpose='usage'", id); err != nil {
					return err
				}
			}
			if !p.SessionsEnabled && !p.UsageEnabled {
				if _, err := tx.Exec("DELETE FROM quota_samples WHERE source_id=?", id); err != nil {
					return err
				}
				if _, err := tx.Exec("DELETE FROM usage_scan_cursors WHERE source_id=?", id); err != nil {
					return err
				}
			}
			_, err = tx.Exec(`UPDATE data_sources SET sessions_enabled=?,usage_enabled=?,session_gen=session_gen+?,usage_gen=usage_gen+?,
availability=CASE WHEN ? THEN 'forgotten' ELSE availability END,
error_code=CASE WHEN ? THEN '' ELSE error_code END,
scan_status=CASE WHEN availability='unavailable' THEN 'unavailable' WHEN ? THEN CASE WHEN ? THEN 'pending' ELSE 'idle' END ELSE scan_status END,
updated_at_ms=? WHERE source_id=?`, p.SessionsEnabled, p.UsageEnabled, ds, du, forget, du, du, p.UsageEnabled, time.Now().UnixMilli(), id)
			if err != nil {
				return err
			}
		}
		if barrier {
			_, err = tx.Exec(`UPDATE meta SET value=max(CAST(value AS INTEGER),?,coalesce((SELECT max(rev) FROM projection_log
WHERE host_epoch=(SELECT value FROM meta WHERE key='host_epoch')),0)) WHERE key='source_barrier_rev'`, u.BarrierRev)
			if err != nil {
				return err
			}
		}
		if changed {
			if err := bumpConfig(tx, u.AgentID); err != nil {
				return err
			}
		}
		if visibility {
			if err := bumpUsage(tx, u.AgentID); err != nil {
				return err
			}
		}
		result.State, err = s.listSources(tx, u.AgentID)
		return err
	})
	if err != nil {
		return DataSourceResult{}, err
	}
	return result, nil
}

func pauseSourceQueues(tx *sql.Tx, id string, snapshots []model.SessionSnapshot, heads map[string]uint64) error {
	var busy bool
	if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM queue_items JOIN sessions USING(session_id)
WHERE source_id=? AND sessions.deleted_at_ms=0 AND state=2) OR EXISTS(
 SELECT 1 FROM approvals JOIN sessions USING(session_id) JOIN data_sources USING(source_id)
 WHERE source_id=? AND sessions.deleted_at_ms=0 AND data_sources.kind='standard' AND approvals.state=?)`, id, id, model.ApprovalStatePending).Scan(&busy); err != nil {
		return err
	}
	if busy {
		return ErrConflict
	}
	// Reserve a sequence without an event for every withdrawn session.
	// Provider history can change while hidden, even with no queue.
	// AttachSession detects the gap and snapshots even if a buffered batch
	// up to the old live head is committed after this transaction.
	for sid, head := range heads {
		if _, err := tx.Exec("UPDATE sessions SET head_seq=MAX(head_seq,?) WHERE session_id=? AND source_id=?", head, sid, id); err != nil {
			return err
		}
	}
	for i := range snapshots {
		snap := &snapshots[i]
		if err := saveSessionSnapshot(tx, snap); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE sessions SET head_seq=MAX(head_seq,?) WHERE source_id=? AND session_id=?`, snap.SnapshotSeq, id, snap.Detail.Row.SessionID); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`UPDATE sessions SET head_seq=head_seq+1 WHERE source_id=?`, id); err != nil {
		return err
	}
	// Withdrawal retires the live cancel reservations. A reorder may have
	// already removed priority, but delivery of that revision is uncertain.
	// The review upsert below versions both changes in this transaction.
	if _, err := tx.Exec(`UPDATE queue_items SET state=?,cancel_rev=NULL,flush_on_idle=0
    WHERE state=? AND cancel_rev=edit_rev AND session_id IN (SELECT session_id FROM sessions WHERE source_id=?)`,
		model.QueueItemStateNeedsConfirm, model.QueueItemStateQueued, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE queue_items SET flush_on_idle=0
    WHERE flush_on_idle<>0 AND session_id IN (SELECT session_id FROM sessions WHERE source_id=?)`, id); err != nil {
		return err
	}
	_, err := tx.Exec(`INSERT INTO queue_meta(session_id,paused,paused_reason,needs_review,version)
SELECT DISTINCT session_id,1,'Review queue before resuming',1,1 FROM queue_items JOIN sessions USING(session_id)
WHERE source_id=?
 ON CONFLICT(session_id) DO UPDATE SET paused=1,needs_review=1,version=version+1,
 paused_reason=CASE WHEN paused AND (NOT paused_by_system OR paused_for_quota) AND paused_reason<>''
                    THEN paused_reason ELSE excluded.paused_reason END,
 paused_by_system=CASE WHEN paused_for_quota THEN paused_by_system ELSE 0 END`, id)
	return err
}

// Scan progress preserves selection CAS. Restored availability changes the catalog.
func (s *Store) SetUsageScanState(id string, gen uint64, status model.ScanState, code string, ms int64) error {
	switch status {
	case model.ScanStateReady, model.ScanStateScanning, model.ScanStatePending, model.ScanStateUnavailable, model.ScanStateError, model.ScanStateIdle:
	default:
		return ErrInvalidSource
	}
	if len(code) > 64 || strings.IndexFunc(code, func(r rune) bool { return !(r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_') }) >= 0 {
		return ErrInvalidSource
	}
	err := s.write(func(tx *sql.Tx) error {
		var agent string
		var changed, unavailable bool
		err := tx.QueryRow("SELECT agent_id,scan_status<>? OR error_code<>?,availability='unavailable' FROM data_sources WHERE source_id=? AND usage_gen=? AND usage_enabled", status, code, id, gen).Scan(&agent, &changed, &unavailable)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrConflict
		}
		if err != nil {
			return err
		}
		if unavailable && status == model.ScanStateReady {
			if _, err = tx.Exec("UPDATE data_sources SET availability='available',updated_at_ms=? WHERE source_id=?", ms, id); err != nil {
				return err
			}
			if err = bumpConfig(tx, agent); err != nil {
				return err
			}
			changed = true
		}
		if _, err = tx.Exec("UPDATE data_sources SET scan_status=?,error_code=?,last_scan_ms=? WHERE source_id=?", status, code, ms, id); err != nil {
			return err
		}
		if changed {
			return bumpUsage(tx, agent)
		}
		return nil
	})
	if err == nil && status == model.ScanStateScanning {
		s.scanning.Store(id, gen)
	}
	return err
}
