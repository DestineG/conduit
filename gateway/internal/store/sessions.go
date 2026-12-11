package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// --- Workspaces ---

func (s *Store) UpsertWorkspace(w *model.Workspace) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	now := time.Now().UnixMilli()
	if w.CreatedAtMs == 0 {
		w.CreatedAtMs = now
	}
	if w.UpdatedAtMs == 0 {
		w.UpdatedAtMs = now
	}
	hidden := 0
	if w.Hidden {
		hidden = 1
	}
	_, err := s.writeDB.Exec(`
		INSERT INTO workspaces (workspace_id, canonical_path, display_name, root_display, kind, git_branch, sort_key, hidden, created_at_ms, updated_at_ms)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(workspace_id) DO UPDATE SET
			canonical_path = excluded.canonical_path,
			display_name = excluded.display_name,
			root_display = excluded.root_display,
			kind = excluded.kind,
			git_branch = excluded.git_branch,
			sort_key = excluded.sort_key,
			hidden = excluded.hidden,
			updated_at_ms = excluded.updated_at_ms`,
		w.WorkspaceID, w.CanonicalPath, w.DisplayName, w.RootDisplay, int32(w.Kind), w.GitBranch, w.SortKey, hidden, w.CreatedAtMs, w.UpdatedAtMs,
	)
	return err
}

func (s *Store) ListWorkspaces(includeHidden bool) ([]model.Workspace, error) {
	q := `SELECT workspace_id, canonical_path, display_name, root_display, kind, git_branch, sort_key, hidden, created_at_ms, updated_at_ms FROM workspaces`
	if !includeHidden {
		q += ` WHERE hidden = 0`
	}
	q += ` ORDER BY sort_key ASC`
	rows, err := s.readDB.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Workspace
	for rows.Next() {
		var w model.Workspace
		var kind, hidden int
		if err := rows.Scan(&w.WorkspaceID, &w.CanonicalPath, &w.DisplayName, &w.RootDisplay, &kind, &w.GitBranch, &w.SortKey, &hidden, &w.CreatedAtMs, &w.UpdatedAtMs); err != nil {
			return nil, err
		}
		w.Kind = model.WorkspaceKind(kind)
		w.Hidden = hidden != 0
		out = append(out, w)
	}
	return out, rows.Err()
}

// --- Sessions ---

func (s *Store) UpsertSession(rec *model.SessionRecord) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	now := time.Now().UnixMilli()
	if rec.CreatedAtMs == 0 {
		rec.CreatedAtMs = now
	}
	if rec.UpdatedAtMs == 0 {
		rec.UpdatedAtMs = now
	}
	authRoots, _ := json.Marshal(rec.AuthorizedRoots)
	cfgJSON, _ := json.Marshal(rec.ActiveConfig)
	capsJSON, _ := json.Marshal(rec.Capabilities)
	tagsJSON, _ := json.Marshal(rec.Tags)

	var wsID, wsRoot sql.NullString
	if rec.WorkspaceID != "" {
		wsID = sql.NullString{String: rec.WorkspaceID, Valid: true}
	}
	if rec.WorkspaceRoot != "" {
		wsRoot = sql.NullString{String: rec.WorkspaceRoot, Valid: true}
	}

	_, err := s.writeDB.Exec(`
		INSERT INTO sessions (
			session_id, agent_id, account_id, native_id, workspace_id, workspace_root,
			authorized_roots_json, title, origin, kind, head_seq, config_json, capabilities_json,
			readonly_hint, tags_json, created_at_ms, updated_at_ms, deleted_at_ms
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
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
			head_seq = MAX(sessions.head_seq, excluded.head_seq),
			config_json = excluded.config_json,
			capabilities_json = excluded.capabilities_json,
			readonly_hint = excluded.readonly_hint,
			tags_json = excluded.tags_json,
			updated_at_ms = excluded.updated_at_ms,
			deleted_at_ms = excluded.deleted_at_ms`,
		rec.SessionID, rec.AgentID, rec.AccountID, rec.NativeID, wsID, wsRoot,
		string(authRoots), rec.Title, int32(rec.Origin), int32(rec.Kind), rec.HeadSeq,
		string(cfgJSON), string(capsJSON), rec.ReadonlyHint, string(tagsJSON),
		rec.CreatedAtMs, rec.UpdatedAtMs, rec.DeletedAtMs,
	)
	return err
}

func (s *Store) GetSession(sessionID string) (*model.SessionRecord, error) {
	row := s.readDB.QueryRow(`
		SELECT session_id, agent_id, account_id, native_id, workspace_id, workspace_root,
		       authorized_roots_json, title, origin, kind, head_seq, config_json, capabilities_json,
		       readonly_hint, tags_json, created_at_ms, updated_at_ms, deleted_at_ms
		FROM sessions WHERE session_id = ?`, sessionID)
	rec, err := scanSessionRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return rec, err
}

func (s *Store) ListSessions(includeDeleted bool) ([]model.SessionRecord, error) {
	q := `SELECT session_id, agent_id, account_id, native_id, workspace_id, workspace_root,
	             authorized_roots_json, title, origin, kind, head_seq, config_json, capabilities_json,
	             readonly_hint, tags_json, created_at_ms, updated_at_ms, deleted_at_ms
	      FROM sessions`
	if !includeDeleted {
		q += ` WHERE deleted_at_ms = 0`
	}
	q += ` ORDER BY updated_at_ms DESC`
	rows, err := s.readDB.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.SessionRecord
	for rows.Next() {
		rec, err := scanSessionRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *rec)
	}
	return out, rows.Err()
}

func (s *Store) MarkSessionDeleted(sessionID string, deletedAtMs int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if deletedAtMs == 0 {
		deletedAtMs = time.Now().UnixMilli()
	}
	_, err := s.writeDB.Exec(`UPDATE sessions SET deleted_at_ms = ?, updated_at_ms = ? WHERE session_id = ?`, deletedAtMs, deletedAtMs, sessionID)
	return err
}

func (s *Store) IsSessionDeleted(sessionID string) (bool, error) {
	var ts int64
	err := s.readDB.QueryRow(`SELECT deleted_at_ms FROM sessions WHERE session_id = ?`, sessionID).Scan(&ts)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return ts > 0, nil
}

type scannable interface {
	Scan(dest ...any) error
}

func scanSessionRow(sc scannable) (*model.SessionRecord, error) {
	var rec model.SessionRecord
	var wsID, wsRoot sql.NullString
	var authJSON, cfgJSON, capsJSON, tagsJSON string
	var origin, kind int
	err := sc.Scan(
		&rec.SessionID, &rec.AgentID, &rec.AccountID, &rec.NativeID, &wsID, &wsRoot,
		&authJSON, &rec.Title, &origin, &kind, &rec.HeadSeq, &cfgJSON, &capsJSON,
		&rec.ReadonlyHint, &tagsJSON, &rec.CreatedAtMs, &rec.UpdatedAtMs, &rec.DeletedAtMs,
	)
	if err != nil {
		return nil, err
	}
	rec.WorkspaceID = wsID.String
	rec.WorkspaceRoot = wsRoot.String
	rec.Origin = model.SessionOrigin(origin)
	rec.Kind = model.SessionKind(kind)
	_ = json.Unmarshal([]byte(authJSON), &rec.AuthorizedRoots)
	_ = json.Unmarshal([]byte(cfgJSON), &rec.ActiveConfig)
	_ = json.Unmarshal([]byte(capsJSON), &rec.Capabilities)
	_ = json.Unmarshal([]byte(tagsJSON), &rec.Tags)
	return &rec, nil
}

// --- Session Annotations (User-owned, never overwritten by driver sync) ---

func (s *Store) UpsertAnnotation(ann *model.SessionAnnotation) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if ann.UpdatedAtMs == 0 {
		ann.UpdatedAtMs = time.Now().UnixMilli()
	}
	var title any
	if ann.Title != nil {
		title = *ann.Title
	}
	var pinned, starred, archived any
	if ann.Pinned != nil {
		if *ann.Pinned {
			pinned = 1
		} else {
			pinned = 0
		}
	}
	if ann.Starred != nil {
		if *ann.Starred {
			starred = 1
		} else {
			starred = 0
		}
	}
	if ann.Archived != nil {
		if *ann.Archived {
			archived = 1
		} else {
			archived = 0
		}
	}
	_, err := s.writeDB.Exec(`
		INSERT INTO session_annotations (session_id, source, title, pinned, starred, archived, updated_at_ms)
		VALUES (?, 'USER', ?, ?, ?, ?, ?)
		ON CONFLICT(session_id) DO UPDATE SET
			title = COALESCE(excluded.title, session_annotations.title),
			pinned = COALESCE(excluded.pinned, session_annotations.pinned),
			starred = COALESCE(excluded.starred, session_annotations.starred),
			archived = COALESCE(excluded.archived, session_annotations.archived),
			updated_at_ms = excluded.updated_at_ms`,
		ann.SessionID, title, pinned, starred, archived, ann.UpdatedAtMs,
	)
	return err
}

func (s *Store) GetAnnotation(sessionID string) (*model.SessionAnnotation, error) {
	var ann model.SessionAnnotation
	var title sql.NullString
	var pinned, starred, archived sql.NullInt64
	err := s.readDB.QueryRow(`
		SELECT session_id, title, pinned, starred, archived, updated_at_ms
		FROM session_annotations WHERE session_id = ?`, sessionID,
	).Scan(&ann.SessionID, &title, &pinned, &starred, &archived, &ann.UpdatedAtMs)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if title.Valid {
		v := title.String
		ann.Title = &v
	}
	if pinned.Valid {
		v := pinned.Int64 != 0
		ann.Pinned = &v
	}
	if starred.Valid {
		v := starred.Int64 != 0
		ann.Starred = &v
	}
	if archived.Valid {
		v := archived.Int64 != 0
		ann.Archived = &v
	}
	return &ann, nil
}

func (s *Store) ListAnnotations() (map[string]model.SessionAnnotation, error) {
	rows, err := s.readDB.Query(`SELECT session_id, title, pinned, starred, archived, updated_at_ms FROM session_annotations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]model.SessionAnnotation)
	for rows.Next() {
		var ann model.SessionAnnotation
		var title sql.NullString
		var pinned, starred, archived sql.NullInt64
		if err := rows.Scan(&ann.SessionID, &title, &pinned, &starred, &archived, &ann.UpdatedAtMs); err != nil {
			return nil, err
		}
		if title.Valid {
			v := title.String
			ann.Title = &v
		}
		if pinned.Valid {
			v := pinned.Int64 != 0
			ann.Pinned = &v
		}
		if starred.Valid {
			v := starred.Int64 != 0
			ann.Starred = &v
		}
		if archived.Valid {
			v := archived.Int64 != 0
			ann.Archived = &v
		}
		out[ann.SessionID] = ann
	}
	return out, rows.Err()
}

// --- Session Bindings & Lineage ---

func (s *Store) AddSessionBinding(b *model.SessionBinding) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if b.CreatedAtMs == 0 {
		b.CreatedAtMs = time.Now().UnixMilli()
	}
	tx, err := s.writeDB.Begin()
	if err != nil {
		return err
	}
	if b.Active {
		_, _ = tx.Exec(`UPDATE session_bindings SET active = 0 WHERE session_id = ?`, b.SessionID)
	}
	portAtt, active := 0, 0
	if b.PortAttempt {
		portAtt = 1
	}
	if b.Active {
		active = 1
	}
	_, err = tx.Exec(`
		INSERT OR REPLACE INTO session_bindings (session_id, ordinal, account_id, native_id, switch_mode, port_attempted, port_result, active, created_at_ms)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		b.SessionID, b.Ordinal, b.AccountID, b.NativeID, int32(b.SwitchMode), portAtt, b.PortResult, active, b.CreatedAtMs,
	)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (s *Store) ListSessionBindings(sessionID string) ([]model.SessionBinding, error) {
	rows, err := s.readDB.Query(`
		SELECT session_id, ordinal, account_id, native_id, switch_mode, port_attempted, port_result, active, created_at_ms
		FROM session_bindings WHERE session_id = ? ORDER BY ordinal ASC`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.SessionBinding
	for rows.Next() {
		var b model.SessionBinding
		var mode, portAtt, active int
		if err := rows.Scan(&b.SessionID, &b.Ordinal, &b.AccountID, &b.NativeID, &mode, &portAtt, &b.PortResult, &active, &b.CreatedAtMs); err != nil {
			return nil, err
		}
		b.SwitchMode = model.AccountSwitchMode(mode)
		b.PortAttempt = portAtt != 0
		b.Active = active != 0
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *Store) UpsertSessionLineage(l *model.SessionLineage) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.writeDB.Exec(`
		INSERT INTO session_lineage (session_id, parent_session_id, root_session_id, forked_from_id, kind, parent_title)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(session_id) DO UPDATE SET
			parent_session_id = CASE WHEN excluded.parent_session_id != '' THEN excluded.parent_session_id ELSE session_lineage.parent_session_id END,
			root_session_id = CASE WHEN excluded.root_session_id != '' THEN excluded.root_session_id ELSE session_lineage.root_session_id END,
			forked_from_id = CASE WHEN excluded.forked_from_id != '' THEN excluded.forked_from_id ELSE session_lineage.forked_from_id END,
			kind = excluded.kind,
			parent_title = CASE WHEN excluded.parent_title != '' THEN excluded.parent_title ELSE session_lineage.parent_title END`,
		l.SessionID, l.ParentSessionID, l.RootSessionID, l.ForkedFromID, int32(l.Kind), l.ParentTitle,
	)
	return err
}

func (s *Store) GetSessionLineage(sessionID string) (*model.SessionLineage, error) {
	var l model.SessionLineage
	var kind int
	err := s.readDB.QueryRow(`
		SELECT session_id, parent_session_id, root_session_id, forked_from_id, kind, parent_title
		FROM session_lineage WHERE session_id = ?`, sessionID,
	).Scan(&l.SessionID, &l.ParentSessionID, &l.RootSessionID, &l.ForkedFromID, &kind, &l.ParentTitle)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	l.Kind = model.SessionKind(kind)
	return &l, nil
}

// ListAllLineage returns all session_lineage rows keyed by session_id for usage root-session roll-up (#432 P1-5).
func (s *Store) ListAllLineage() (map[string]model.SessionLineage, error) {
	rows, err := s.readDB.Query(`
		SELECT session_id, parent_session_id, root_session_id, forked_from_id, kind, parent_title
		FROM session_lineage`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]model.SessionLineage)
	for rows.Next() {
		var l model.SessionLineage
		var kind int
		if err := rows.Scan(&l.SessionID, &l.ParentSessionID, &l.RootSessionID, &l.ForkedFromID, &kind, &l.ParentTitle); err != nil {
			return nil, err
		}
		l.Kind = model.SessionKind(kind)
		out[l.SessionID] = l
	}
	return out, rows.Err()
}

// --- Events & Snapshots ---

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
	raw, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	now := snap.GeneratedAtMs
	if now == 0 {
		now = time.Now().UnixMilli()
	}
	_, err = s.writeDB.Exec(`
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
	raw, err := json.Marshal(a)
	if err != nil {
		return err
	}
	_, err = s.writeDB.Exec(`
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
		SELECT session_id, text, attachments_json, rev, updated_by_device, updated_at_ms
		FROM drafts WHERE session_id = ?`, sessionID,
	).Scan(&d.SessionID, &d.Text, &attJSON, &d.Rev, &d.UpdatedByDevice, &d.UpdatedAtMs)
	if errors.Is(err, sql.ErrNoRows) {
		return &model.SessionDraft{SessionID: sessionID}, nil
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(attJSON), &d.Attachments)
	return &d, nil
}

func (s *Store) SaveDraft(d *model.SessionDraft) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	attJSON, _ := json.Marshal(d.Attachments)
	if d.UpdatedAtMs == 0 {
		d.UpdatedAtMs = time.Now().UnixMilli()
	}
	_, err := s.writeDB.Exec(`
		INSERT INTO drafts (session_id, text, attachments_json, rev, updated_by_device, updated_at_ms)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(session_id) DO UPDATE SET
			text = excluded.text,
			attachments_json = excluded.attachments_json,
			rev = excluded.rev,
			updated_by_device = excluded.updated_by_device,
			updated_at_ms = excluded.updated_at_ms`,
		d.SessionID, d.Text, string(attJSON), d.Rev, d.UpdatedByDevice, d.UpdatedAtMs,
	)
	return err
}

func (s *Store) ListNonEmptyDraftSessions() (map[string]bool, error) {
	rows, err := s.readDB.Query(`SELECT session_id FROM drafts WHERE text != '' OR attachments_json != '[]'`)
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

func (s *Store) LoadQueueState(sessionID string) (model.QueueState, error) {
	qs := model.QueueState{SessionID: sessionID}
	var paused int
	err := s.readDB.QueryRow(`SELECT paused, paused_reason, version FROM queue_meta WHERE session_id = ?`, sessionID).
		Scan(&paused, &qs.PausedReason, &qs.Version)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return qs, err
	}
	qs.Paused = paused != 0

	rows, err := s.readDB.Query(`
		SELECT item_id, session_id, position, text, attachments_json, config_mode, config_snapshot_json,
		       pinned_account_id, state, turn_id, client_turn_token, created_by_device, created_at_ms, updated_at_ms, flush_on_idle
		FROM queue_items WHERE session_id = ? ORDER BY position ASC, created_at_ms ASC`, sessionID)
	if err != nil {
		return qs, err
	}
	defer rows.Close()
	for rows.Next() {
		var it model.QueueItem
		var attJSON, cfgJSON string
		var cfgMode, st, flushOnIdle int
		if err := rows.Scan(
			&it.ItemID, &it.SessionID, &it.Position, &it.Text, &attJSON, &cfgMode, &cfgJSON,
			&it.PinnedAccountID, &st, &it.TurnID, &it.ClientTurnToken, &it.CreatedByDevice, &it.CreatedAtMs, &it.UpdatedAtMs, &flushOnIdle,
		); err != nil {
			return qs, err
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
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.writeDB.Begin()
	if err != nil {
		return err
	}
	paused := 0
	if qs.Paused {
		paused = 1
	}
	if _, err := tx.Exec(`
		INSERT INTO queue_meta (session_id, paused, paused_reason, version)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(session_id) DO UPDATE SET
			paused = excluded.paused,
			paused_reason = excluded.paused_reason,
			version = excluded.version`,
		qs.SessionID, paused, qs.PausedReason, qs.Version,
	); err != nil {
		_ = tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`DELETE FROM queue_items WHERE session_id = ?`, qs.SessionID); err != nil {
		_ = tx.Rollback()
		return err
	}
	for i, it := range qs.Items {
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
				pinned_account_id, state, turn_id, client_turn_token, created_by_device, created_at_ms, updated_at_ms, flush_on_idle
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			it.ItemID, qs.SessionID, int64(i), it.Text, string(attJSON), int32(it.ConfigMode), cfgJSON,
			it.PinnedAccountID, int32(it.State), it.TurnID, it.ClientTurnToken, it.CreatedByDevice, it.CreatedAtMs, it.UpdatedAtMs, flushInt,
		); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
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

// --- Notifications ---

func (s *Store) SaveNotification(n *model.HostNotification) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	hp, acked := 0, 0
	if n.HighPriority {
		hp = 1
	}
	if n.Acked {
		acked = 1
	}
	sugJSON := ""
	if n.SwitchAccountSuggestion != nil {
		b, _ := json.Marshal(n.SwitchAccountSuggestion)
		sugJSON = string(b)
	}
	_, err := s.writeDB.Exec(`
		INSERT OR REPLACE INTO notifications (notif_id, kind, session_id, title, body, collapse_key, high_priority, suggestion_json, created_at_ms, acked)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		n.NotifID, int32(n.Kind), n.SessionID, n.Title, n.Body, n.CollapseKey, hp, sugJSON, n.CreatedAtMs, acked,
	)
	return err
}

func (s *Store) AckNotification(notifID, sessionID string, allForSession bool) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if allForSession && sessionID != "" {
		_, err := s.writeDB.Exec(`UPDATE notifications SET acked = 1 WHERE session_id = ? AND acked = 0`, sessionID)
		return err
	}
	_, err := s.writeDB.Exec(`UPDATE notifications SET acked = 1 WHERE notif_id = ?`, notifID)
	return err
}

func (s *Store) ListUnreadNotifications(limit int) ([]model.HostNotification, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.readDB.Query(`
		SELECT notif_id, kind, session_id, title, body, collapse_key, high_priority, suggestion_json, created_at_ms, acked
		FROM notifications WHERE acked = 0 ORDER BY created_at_ms DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.HostNotification
	for rows.Next() {
		var n model.HostNotification
		var kind, hp, acked int
		var sugJSON string
		if err := rows.Scan(&n.NotifID, &kind, &n.SessionID, &n.Title, &n.Body, &n.CollapseKey, &hp, &sugJSON, &n.CreatedAtMs, &acked); err != nil {
			return nil, err
		}
		n.Kind = model.NotificationKind(kind)
		n.HighPriority = hp != 0
		n.Acked = acked != 0
		if sugJSON != "" {
			var sug model.AccountSwitchSuggestion
			if json.Unmarshal([]byte(sugJSON), &sug) == nil {
				n.SwitchAccountSuggestion = &sug
			}
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
