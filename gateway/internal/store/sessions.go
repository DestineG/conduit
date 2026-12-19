package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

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

func (s *Store) GetWorkspace(id string) (*model.Workspace, error) {
	var w model.Workspace
	err := s.readDB.QueryRow("SELECT workspace_id, canonical_path, display_name, kind, hidden FROM workspaces WHERE workspace_id = ?", id).Scan(&w.WorkspaceID, &w.CanonicalPath, &w.DisplayName, &w.Kind, &w.Hidden)
	if err != nil {
		return nil, err
	}
	return &w, nil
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
	return upsertSession(s.writeDB, rec)
}

func upsertSession(db interface {
	Exec(string, ...any) (sql.Result, error)
}, rec *model.SessionRecord) error {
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

	_, err := db.Exec(`
		INSERT INTO sessions (
			session_id, agent_id, account_id, native_id, workspace_id, workspace_root,
			authorized_roots_json, title, origin, kind, head_seq, config_json, capabilities_json,
			readonly_hint, tags_json, created_at_ms, updated_at_ms, deleted_at_ms, remote_archived, detached_at_ms
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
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
			remote_archived = excluded.remote_archived, detached_at_ms = excluded.detached_at_ms,
			deleted_at_ms = MAX(sessions.deleted_at_ms, excluded.deleted_at_ms)`,
		rec.SessionID, rec.AgentID, rec.AccountID, rec.NativeID, wsID, wsRoot,
		string(authRoots), rec.Title, int32(rec.Origin), int32(rec.Kind), rec.HeadSeq,
		string(cfgJSON), string(capsJSON), rec.ReadonlyHint, string(tagsJSON),
		rec.CreatedAtMs, rec.UpdatedAtMs, rec.DeletedAtMs, rec.RemoteArchived, rec.DetachedAtMs,
	)
	return err
}

const selectSessions = `SELECT session_id, agent_id, account_id, native_id, workspace_id, workspace_root,
		       authorized_roots_json, title, origin, kind, head_seq, config_json, capabilities_json,
		       readonly_hint, tags_json, created_at_ms, updated_at_ms, deleted_at_ms, remote_archived, detached_at_ms
		FROM sessions`

func (s *Store) GetSession(sessionID string) (*model.SessionRecord, error) {
	row := s.readDB.QueryRow(selectSessions+` WHERE session_id = ?`, sessionID)
	rec, err := scanSessionRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return rec, err
}

func (s *Store) ListSessions(includeDeleted bool) ([]model.SessionRecord, error) {
	q := selectSessions
	if !includeDeleted {
		q += ` WHERE deleted_at_ms = 0 AND detached_at_ms = 0`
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
		&rec.ReadonlyHint, &tagsJSON, &rec.CreatedAtMs, &rec.UpdatedAtMs, &rec.DeletedAtMs, &rec.RemoteArchived, &rec.DetachedAtMs,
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

	defer tx.Rollback()
	if err := insertBinding(tx, b); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) IsNativeSessionDeleted(agentID, accountID, nativeID string) (bool, error) {
	var deleted bool
	err := s.readDB.QueryRow("SELECT EXISTS(SELECT 1 FROM sessions WHERE agent_id=? AND account_id=? AND native_id=? AND deleted_at_ms>0)", agentID, accountID, nativeID).Scan(&deleted)
	return deleted, err
}

// CommitSessionAccountSwitch retires the racing discovery and transfers ownership atomically.
func (s *Store) CommitSessionAccountSwitch(rec *model.SessionRecord, b *model.SessionBinding, conflictSessionID string, expired ...model.Approval) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.writeDB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var target model.Account
	var disabled int
	if err := tx.QueryRow("SELECT state, kind, disabled FROM accounts WHERE account_id = ?", rec.AccountID).Scan(&target.State, &target.Kind, &disabled); err != nil {
		return err
	}
	target.Disabled = disabled != 0
	if !target.EligibleSwitchTarget() {
		return model.NewError(model.ErrorCodeAccountAuthRequired, "target account unavailable")
	}
	if conflictSessionID != "" && conflictSessionID != rec.SessionID {
		if b.SwitchMode != model.AccountSwitchModeRebind {
			return ErrNotFound
		}
		if err := retireStub(tx, rec, conflictSessionID); err != nil {
			return err
		}
	}
	if err := insertBinding(tx, b); err != nil {
		return err
	}
	for i := range expired {
		if err := upsertApproval(tx, &expired[i]); err != nil {
			return err
		}
	}
	res, err := tx.Exec("UPDATE sessions SET account_id=?,native_id=?,updated_at_ms=? WHERE session_id=? AND deleted_at_ms=0 AND detached_at_ms=0", rec.AccountID, rec.NativeID, rec.UpdatedAtMs, rec.SessionID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return ErrNotFound
	}
	return tx.Commit()
}

func insertBinding(tx *sql.Tx, b *model.SessionBinding) error {
	if b.Active {
		if _, err := tx.Exec("UPDATE session_bindings SET active = 0 WHERE session_id = ?", b.SessionID); err != nil {
			return err
		}
	}

	portAtt, active := 0, 0
	if b.PortAttempt {
		portAtt = 1
	}
	if b.Active {
		active = 1
	}
	_, err := tx.Exec(`
INSERT OR REPLACE INTO session_bindings (session_id, ordinal, account_id, native_id, switch_mode, port_attempted, port_result, active, created_at_ms)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		b.SessionID, b.Ordinal, b.AccountID, b.NativeID, int32(b.SwitchMode), portAtt, b.PortResult, active, b.CreatedAtMs,
	)
	return err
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

func (s *Store) SaveNotification(n *model.HostNotification) error {
	_, err := s.TryInsertNotification(n)
	return err
}

func (s *Store) TryInsertNotification(n *model.HostNotification) (bool, error) {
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
	result, err := s.writeDB.Exec(`
 INSERT OR IGNORE INTO notifications (notif_id, kind, session_id, title, body, collapse_key, high_priority, suggestion_json, created_at_ms, acked)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		n.NotifID, int32(n.Kind), n.SessionID, n.Title, n.Body, n.CollapseKey, hp, sugJSON, n.CreatedAtMs, acked,
	)
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	return rows > 0, err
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
		limit = 200
	} else if limit > 500 {
		limit = 500
	}
	rows, err := s.readDB.Query(`
		SELECT notif_id, kind, session_id, title, body, collapse_key, high_priority, suggestion_json, created_at_ms, acked
		FROM notifications WHERE acked = 0 ORDER BY high_priority DESC, created_at_ms DESC, notif_id DESC LIMIT ?`, limit)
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

// UnreadInputNotifications loads IDs and titles beyond the first page of the feed.
func (s *Store) UnreadInputNotifications() (map[string][]model.HostNotification, error) {
	rows, err := s.readDB.Query("SELECT session_id,notif_id,title FROM notifications WHERE acked=0 AND kind=?", model.NotificationKindNeedsInput)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[string][]model.HostNotification)
	for rows.Next() {
		var n model.HostNotification
		if err := rows.Scan(&n.SessionID, &n.NotifID, &n.Title); err != nil {
			return nil, err
		}
		result[n.SessionID] = append(result[n.SessionID], n)
	}
	return result, rows.Err()
}

func (s *Store) FindSessionByNative(agentID, accountID, nativeID string) (*model.SessionRecord, error) {
	rec, err := scanSessionRow(s.readDB.QueryRow(selectSessions+` WHERE agent_id=? AND account_id=? AND native_id=? AND native_id!='' AND deleted_at_ms=0`, agentID, accountID, nativeID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return rec, err
}

func (s *Store) SetSessionDetached(sessionID string, detachedAtMs int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.writeDB.Exec("UPDATE sessions SET detached_at_ms=? WHERE session_id=? AND deleted_at_ms=0", detachedAtMs, sessionID)
	return err
}

func (s *Store) ClearSessionDetached(sessionID string) error {
	return s.SetSessionDetached(sessionID, 0)
}

func (s *Store) ClearAnnotationArchived(sessionID string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.writeDB.Exec("UPDATE session_annotations SET archived=NULL WHERE session_id=?", sessionID)
	return err
}

func (s *Store) DeleteWorkspace(workspaceID string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.writeDB.Exec("DELETE FROM workspaces WHERE workspace_id=?", workspaceID)
	return err
}

func retireStub(tx *sql.Tx, rec *model.SessionRecord, conflictSessionID string) error {
	retired, err := tx.Exec(`UPDATE sessions SET deleted_at_ms=?
WHERE session_id=? AND agent_id=? AND account_id=? AND native_id=?
AND deleted_at_ms=0 AND detached_at_ms=0 AND head_seq=0 AND origin<>?
AND NOT EXISTS(SELECT 1 FROM session_annotations WHERE session_id=?)`,
		time.Now().UnixMilli(), conflictSessionID, rec.AgentID, rec.AccountID, rec.NativeID, model.SessionOriginManaged, conflictSessionID)
	if err != nil {
		return err
	}
	if n, err := retired.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return ErrNotFound
	}
	if _, err = tx.Exec("UPDATE session_bindings SET active=0 WHERE session_id=?", conflictSessionID); err != nil {
		return err
	}
	return nil
}

// RegisterManagedSession replaces any temporary discovery binding atomically.
func (s *Store) RegisterManagedSession(rec *model.SessionRecord, stubID string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.writeDB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if stubID != "" {
		if err := retireStub(tx, rec, stubID); err != nil {
			return err
		}
	}
	if err := upsertSession(tx, rec); err != nil {
		return err
	}
	if err := insertBinding(tx, &model.SessionBinding{SessionID: rec.SessionID, AccountID: rec.AccountID, NativeID: rec.NativeID, Active: true, CreatedAtMs: rec.CreatedAtMs}); err != nil {
		return err
	}
	return tx.Commit()
}
