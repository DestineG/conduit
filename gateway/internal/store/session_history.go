package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// AppendEvents persists a batch of SessionEvents in a single SQLite transaction (group commit).
func (s *Store) AppendEvents(events []model.SessionEvent) error {
	if len(events) == 0 {
		return nil
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.writeDB.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`
		INSERT OR REPLACE INTO events (session_id, seq, ts_ms, turn_id, item_id, kind, payload_json)
		VALUES (?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()

	maxSeqBySession := make(map[string]uint64)
	for _, ev := range events {
		raw, mErr := json.Marshal(ev)
		if mErr != nil {
			_ = tx.Rollback()
			return mErr
		}
		if _, err := stmt.Exec(ev.SessionID, ev.Seq, ev.TsMs, ev.TurnID, ev.ItemID, string(ev.Kind), raw); err != nil {
			_ = tx.Rollback()
			return err
		}
		if ev.Seq > maxSeqBySession[ev.SessionID] {
			maxSeqBySession[ev.SessionID] = ev.Seq
		}
	}
	for sid, maxSeq := range maxSeqBySession {
		_, _ = tx.Exec(`UPDATE sessions SET head_seq = MAX(head_seq, ?) WHERE session_id = ?`, maxSeq, sid)
	}
	return tx.Commit()
}

func (s *Store) ListEventsAfter(sessionID string, afterSeq uint64, limit int) ([]model.SessionEvent, error) {
	if limit <= 0 {
		limit = 500
	}
	rows, err := s.readDB.Query(`
		SELECT payload_json FROM events WHERE session_id = ? AND seq > ? ORDER BY seq ASC LIMIT ?`,
		sessionID, afterSeq, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.SessionEvent
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var ev model.SessionEvent
		if err := json.Unmarshal(raw, &ev); err != nil {
			continue
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

func (s *Store) SaveSessionSnapshot(snap *model.SessionSnapshot) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	return saveSessionSnapshot(s.writeDB, snap)
}

func saveSessionSnapshot(db interface {
	Exec(string, ...any) (sql.Result, error)
}, snap *model.SessionSnapshot) error {
	raw, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	now := snap.GeneratedAtMs
	if now == 0 {
		now = time.Now().UnixMilli()
	}
	_, err = db.Exec(`
		INSERT INTO session_snapshots (session_id, snapshot_seq, updated_at_ms, snapshot_json)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(session_id) DO UPDATE SET
			snapshot_seq = excluded.snapshot_seq,
			updated_at_ms = excluded.updated_at_ms,
			snapshot_json = excluded.snapshot_json`,
		snap.Detail.Row.SessionID, snap.SnapshotSeq, now, raw,
	)
	return err
}

func (s *Store) GetSessionSnapshot(sessionID string) (*model.SessionSnapshot, error) {
	var raw []byte
	err := s.readDB.QueryRow(`SELECT snapshot_json FROM session_snapshots WHERE session_id = ?`, sessionID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var snap model.SessionSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return nil, err
	}
	return &snap, nil
}

// --- Approvals (CAS versioned) ---

func (s *Store) UpsertApproval(a *model.Approval) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	return upsertApproval(s.writeDB, a)
}

func upsertApproval(db interface {
	Exec(string, ...any) (sql.Result, error)
}, a *model.Approval) error {
	raw, err := json.Marshal(a)
	if err != nil {
		return err
	}
	_, err = db.Exec(`
		INSERT INTO approvals (approval_id, session_id, state, version, created_at_ms, expires_at_ms, resolved_at_ms, resolved_by, payload_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(approval_id) DO UPDATE SET
			state = excluded.state,
			version = excluded.version,
			resolved_at_ms = excluded.resolved_at_ms,
			resolved_by = excluded.resolved_by,
			payload_json = excluded.payload_json`,
		a.ApprovalID, a.SessionID, int32(a.State), a.Version, a.CreatedAtMs, a.ExpiresAtMs, a.ResolvedAtMs, a.ResolvedBy, raw,
	)
	return err
}

func (s *Store) GetApproval(approvalID string) (*model.Approval, error) {
	var raw []byte
	err := s.readDB.QueryRow(`SELECT payload_json FROM approvals WHERE approval_id = ?`, approvalID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var a model.Approval
	if err := json.Unmarshal(raw, &a); err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) ListPendingApprovals(sessionID string) ([]model.Approval, error) {
	var rows *sql.Rows
	var err error
	if sessionID != "" {
		rows, err = s.readDB.Query(`SELECT payload_json FROM approvals WHERE session_id = ? AND state = ? ORDER BY created_at_ms ASC`, sessionID, int32(model.ApprovalStatePending))
	} else {
		rows, err = s.readDB.Query(`SELECT payload_json FROM approvals WHERE state = ? ORDER BY created_at_ms ASC`, int32(model.ApprovalStatePending))
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Approval
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var a model.Approval
		if json.Unmarshal(raw, &a) == nil {
			out = append(out, a)
		}
	}
	return out, rows.Err()
}

// --- Drafts ---

func (s *Store) GetDraft(sessionID string) (*model.SessionDraft, error) {
	var d model.SessionDraft
	var attJSON string
	err := s.readDB.QueryRow(`
		SELECT session_id, text, attachments_json, rev, last_pull_rev, updated_by_device, updated_at_ms
		FROM drafts WHERE session_id = ?`, sessionID,
	).Scan(&d.SessionID, &d.Text, &attJSON, &d.Rev, &d.LastPullRev, &d.UpdatedByDevice, &d.UpdatedAtMs)
	if errors.Is(err, sql.ErrNoRows) {
		return &model.SessionDraft{SessionID: sessionID, Attachments: []model.AttachmentRef{}}, nil
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(attJSON), &d.Attachments)
	if d.Attachments == nil {
		d.Attachments = []model.AttachmentRef{}
	}
	return &d, nil
}

func (s *Store) SaveDraft(d *model.SessionDraft) error {
	return s.write(func(tx *sql.Tx) error { return saveDraft(tx, d) })
}

func saveDraft(tx *sql.Tx, d *model.SessionDraft) error {
	atts := d.Attachments
	if atts == nil {
		atts = []model.AttachmentRef{}
	}
	attJSON, _ := json.Marshal(atts)
	if d.UpdatedAtMs == 0 {
		d.UpdatedAtMs = time.Now().UnixMilli()
	}
	_, err := tx.Exec(`
		INSERT INTO drafts (session_id, text, attachments_json, rev, last_pull_rev, updated_by_device, updated_at_ms)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(session_id) DO UPDATE SET
			last_pull_rev = excluded.last_pull_rev,
			text = excluded.text,
			attachments_json = excluded.attachments_json,
			rev = excluded.rev,
			updated_by_device = excluded.updated_by_device,
			updated_at_ms = excluded.updated_at_ms`,
		d.SessionID, d.Text, string(attJSON), d.Rev, d.LastPullRev, d.UpdatedByDevice, d.UpdatedAtMs,
	)
	return err
}

func (s *Store) ListNonEmptyDraftSessions() (map[string]bool, error) {
	rows, err := s.readDB.Query(`SELECT session_id FROM drafts WHERE text != '' OR attachments_json NOT IN ('[]','null')`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]bool)
	for rows.Next() {
		var sid string
		if rows.Scan(&sid) == nil {
			out[sid] = true
		}
	}
	return out, rows.Err()
}

// --- Queue Items & Queue Meta ---

// RecoverPendingFlushes requires confirmation for interrupted sends left
// by a previous process. Preserve manual, quota and desktop review pauses.
func (s *Store) RecoverPendingFlushes(reason string) error {
	return s.write(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO queue_meta(session_id,paused,paused_by_system,paused_reason,version)
 SELECT DISTINCT session_id,1,1,?,1 FROM queue_items WHERE flush_on_idle<>0 OR cancel_rev=edit_rev
 ON CONFLICT(session_id) DO UPDATE SET
 paused=1, version=version+1,
 paused_by_system=CASE WHEN paused THEN paused_by_system ELSE 1 END,
 paused_reason=CASE WHEN paused THEN paused_reason ELSE excluded.paused_reason END`, reason); err != nil {
			return err
		}
		_, err := tx.Exec("UPDATE queue_items SET state=?,flush_on_idle=0,cancel_rev=NULL WHERE flush_on_idle<>0 OR cancel_rev=edit_rev", model.QueueItemStateNeedsConfirm)
		return err
	})
}

func (s *Store) LoadQueueState(sessionID string) (model.QueueState, error) {
	qs := model.QueueState{SessionID: sessionID}
	var paused int
	err := s.readDB.QueryRow(`SELECT paused, paused_reason, paused_by_system, paused_for_quota, quota_blocked,
		coalesce(blocked_at_ms,0), blocked_model, needs_review, version
		FROM queue_meta LEFT JOIN queue_quota_blocks USING(session_id) WHERE session_id = ?`, sessionID).
		Scan(&paused, &qs.PausedReason, &qs.PausedBySystem, &qs.PausedForQuota, &qs.QuotaBlocked, &qs.BlockedAtMs, &qs.BlockedModel, &qs.NeedsReview, &qs.Version)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return qs, err
	}
	qs.Paused = paused != 0

	rows, err := s.readDB.Query(`
		SELECT item_id, session_id, position, text, attachments_json, config_mode, config_snapshot_json,
		       state, turn_id, client_turn_token, created_by_device, created_at_ms, updated_at_ms, flush_on_idle,
		       edit_rev, steer_rev, cancel_rev, accepted_send_json
		FROM queue_items WHERE session_id = ? ORDER BY position ASC, created_at_ms ASC`, sessionID)
	if err != nil {
		return qs, err
	}
	defer rows.Close()
	for rows.Next() {
		var it model.QueueItem
		var attJSON, cfgJSON, accepted string
		var cfgMode, st, flushOnIdle int
		if err := rows.Scan(
			&it.ItemID, &it.SessionID, &it.Position, &it.Text, &attJSON, &cfgMode, &cfgJSON,
			&st, &it.TurnID, &it.ClientTurnToken, &it.CreatedByDevice, &it.CreatedAtMs, &it.UpdatedAtMs, &flushOnIdle,
			&it.EditRev, &it.SteerRev, &it.CancelRev, &accepted,
		); err != nil {
			return qs, err
		}
		if accepted != "" {
			if err := json.Unmarshal([]byte(accepted), &it.Accepted); err != nil {
				return qs, err
			}
		}
		it.ConfigMode = model.QueueConfigMode(cfgMode)
		it.State = model.QueueItemState(st)
		it.FlushOnIdle = flushOnIdle != 0
		_ = json.Unmarshal([]byte(attJSON), &it.Attachments)
		if cfgJSON != "" {
			var snap model.SessionConfig
			if json.Unmarshal([]byte(cfgJSON), &snap) == nil {
				it.ConfigSnapshot = &snap
			}
		}
		qs.Items = append(qs.Items, it)
	}
	return qs, rows.Err()
}

func (s *Store) SaveQueueState(qs model.QueueState) error {
	return s.write(func(tx *sql.Tx) error { return saveQueueState(tx, qs) })
}

// SaveQueueAndDraft saves the queue and draft in a single transaction.
func (s *Store) SaveQueueAndDraft(qs model.QueueState, d *model.SessionDraft) error {
	return s.write(func(tx *sql.Tx) error {
		if err := saveQueueState(tx, qs); err != nil {
			return err
		}
		return saveDraft(tx, d)
	})
}

func saveQueueState(tx *sql.Tx, qs model.QueueState) error {
	var err error
	paused := 0
	if qs.Paused {
		paused = 1
	}
	if _, err := tx.Exec(`
		INSERT INTO queue_meta (session_id, paused, paused_reason, paused_by_system, paused_for_quota, quota_blocked, blocked_model, needs_review, version)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(session_id) DO UPDATE SET
			paused = excluded.paused,
			paused_reason = excluded.paused_reason,
			paused_by_system = excluded.paused_by_system,
			paused_for_quota = excluded.paused_for_quota,
			quota_blocked = excluded.quota_blocked,
			blocked_model = excluded.blocked_model,
			needs_review = excluded.needs_review,
			version = excluded.version`,
		qs.SessionID, paused, qs.PausedReason, qs.PausedBySystem, qs.PausedForQuota,
		qs.QuotaBlocked || qs.PausedForQuota || qs.BlockedModel != "", qs.BlockedModel, qs.NeedsReview, qs.Version,
	); err != nil {
		return err
	}
	if qs.QuotaBlocked && qs.BlockedAtMs > 0 {
		_, err = tx.Exec(`INSERT OR REPLACE INTO queue_quota_blocks(session_id, blocked_at_ms) VALUES(?,?)`, qs.SessionID, qs.BlockedAtMs)
	} else {
		_, err = tx.Exec(`DELETE FROM queue_quota_blocks WHERE session_id=?`, qs.SessionID)
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM queue_items WHERE session_id = ?`, qs.SessionID); err != nil {
		return err
	}
	for i, it := range qs.Items {
		accepted := ""
		if it.Accepted != nil {
			b, err := json.Marshal(it.Accepted)
			if err != nil {
				return err
			}
			accepted = string(b)
		}
		attJSON, _ := json.Marshal(it.Attachments)
		cfgJSON := ""
		if it.ConfigSnapshot != nil {
			b, _ := json.Marshal(it.ConfigSnapshot)
			cfgJSON = string(b)
		}
		flushInt := 0
		if it.FlushOnIdle {
			flushInt = 1
		}
		if _, err := tx.Exec(`
			INSERT INTO queue_items (
				item_id, session_id, position, text, attachments_json, config_mode, config_snapshot_json,
				state, turn_id, client_turn_token, created_by_device, created_at_ms, updated_at_ms, flush_on_idle,
				edit_rev, steer_rev, cancel_rev, accepted_send_json
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			it.ItemID, qs.SessionID, int64(i), it.Text, string(attJSON), int32(it.ConfigMode), cfgJSON,
			int32(it.State), it.TurnID, it.ClientTurnToken, it.CreatedByDevice, it.CreatedAtMs, it.UpdatedAtMs, flushInt,
			it.EditRev, it.SteerRev, it.CancelRev, accepted,
		); err != nil {
			return err
		}
	}
	return nil
}

// --- Runs ---

func (s *Store) UpsertRun(r *model.RunInfo) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.writeDB.Exec(`
		INSERT INTO runs (run_id, session_id, kind, state, source, label, child_session_id, opened_at_ms, last_seen_at_ms, lease_expires_at_ms, closed_at_ms)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(run_id) DO UPDATE SET
			state = excluded.state,
			source = excluded.source,
			label = excluded.label,
			child_session_id = excluded.child_session_id,
			last_seen_at_ms = excluded.last_seen_at_ms,
			lease_expires_at_ms = excluded.lease_expires_at_ms,
			closed_at_ms = excluded.closed_at_ms`,
		r.RunID, r.SessionID, int32(r.Kind), int32(r.State), string(r.Source), r.Label, r.ChildSessionID,
		r.OpenedAtMs, r.LastSeenAtMs, r.LeaseExpiresAtMs, r.ClosedAtMs,
	)
	return err
}

func (s *Store) ListOpenRuns(sessionID string) ([]model.RunInfo, error) {
	rows, err := s.readDB.Query(`
		SELECT run_id, session_id, kind, state, source, label, child_session_id, opened_at_ms, last_seen_at_ms, lease_expires_at_ms, closed_at_ms
		FROM runs WHERE session_id = ? AND state = ? ORDER BY opened_at_ms ASC`,
		sessionID, int32(model.RunStateOpen),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.RunInfo
	for rows.Next() {
		var r model.RunInfo
		var kind, st int
		var src string
		if err := rows.Scan(&r.RunID, &r.SessionID, &kind, &st, &src, &r.Label, &r.ChildSessionID, &r.OpenedAtMs, &r.LastSeenAtMs, &r.LeaseExpiresAtMs, &r.ClosedAtMs); err != nil {
			return nil, err
		}
		r.Kind = model.RunKind(kind)
		r.State = model.RunState(st)
		r.Source = model.RunSource(src)
		out = append(out, r)
	}
	return out, rows.Err()
}

// PublishHistoryWindow publishes a snapshot at a reserved non-event sequence.
func (s *Store) PublishHistoryWindow(snap *model.SessionSnapshot) error {
	return s.write(func(tx *sql.Tx) error {
		res, err := tx.Exec("UPDATE sessions SET head_seq=? WHERE session_id=? AND head_seq<?", snap.SnapshotSeq, snap.Detail.Row.SessionID, snap.SnapshotSeq)
		if err != nil {
			return err
		}
		if err = requireChanged(res); err != nil {
			return err
		}
		return saveSessionSnapshot(tx, snap)
	})
}
