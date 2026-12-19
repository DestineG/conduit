package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// --- Accounts ---

func (s *Store) UpsertAccount(acc *model.Account) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	now := time.Now().UnixMilli()
	if acc.CreatedAtMs == 0 {
		acc.CreatedAtMs = now
	}
	if acc.UpdatedAtMs == 0 {
		acc.UpdatedAtMs = now
	}
	quotaJSON, _ := json.Marshal(acc.QuotaWindows)
	isDef, stale, disabled := 0, 0, 0
	if acc.IsDefault {
		isDef = 1
	}
	if acc.Stale {
		stale = 1
	}
	if acc.Disabled {
		disabled = 1
	}
	_, err := s.writeDB.Exec(`
		INSERT INTO accounts (
			account_id, agent_id, label, kind, state, state_reason, home_dir, secret_ref,
			base_url, plan, identity_hint, is_default, switch_mode, badge_color, quota_json,
			as_of_ms, stale, disabled, created_at_ms, updated_at_ms
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(account_id) DO UPDATE SET
			label = excluded.label,
			kind = excluded.kind,
			state = excluded.state,
			state_reason = excluded.state_reason,
			home_dir = excluded.home_dir,
			secret_ref = excluded.secret_ref,
			base_url = excluded.base_url,
			plan = excluded.plan,
			identity_hint = excluded.identity_hint,
			is_default = excluded.is_default,
			switch_mode = excluded.switch_mode,
			badge_color = excluded.badge_color,
			quota_json = excluded.quota_json,
			as_of_ms = excluded.as_of_ms,
			stale = excluded.stale,
			disabled = excluded.disabled,
			updated_at_ms = excluded.updated_at_ms`,
		acc.AccountID, acc.AgentID, acc.Label, int32(acc.Kind), int32(acc.State), acc.StateReason,
		acc.HomeDir, acc.SecretRef, acc.BaseURL, acc.Plan, acc.IdentityHint, isDef,
		int32(acc.SwitchMode), acc.BadgeColor, string(quotaJSON), acc.AsOfMs, stale, disabled,
		acc.CreatedAtMs, acc.UpdatedAtMs,
	)
	return err
}

// UpdateAccountHealthState leaves quota snapshots and profile settings untouched.
func (s *Store) UpdateAccountHealthState(a *model.Account) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	result, err := s.writeDB.Exec("UPDATE accounts SET state=?,state_reason=?,plan=?,identity_hint=?,updated_at_ms=? WHERE account_id=?", a.State, a.StateReason, a.Plan, a.IdentityHint, a.UpdatedAtMs, a.AccountID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

// UpdateAccountQuota changes only health and usage fields. Background refresh
// must not recreate a removed account or overwrite concurrent profile edits.
func (s *Store) UpdateAccountQuota(a *model.Account) error {
	raw, err := json.Marshal(a.QuotaWindows)
	if err != nil {
		return err
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	result, err := s.writeDB.Exec(`UPDATE accounts SET state=?,state_reason=?,plan=?,identity_hint=?,quota_json=?,as_of_ms=?,stale=?,updated_at_ms=? WHERE account_id=?`,
		a.State, a.StateReason, a.Plan, a.IdentityHint, string(raw), a.AsOfMs, a.Stale, a.UpdatedAtMs, a.AccountID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Store) GetAccount(accountID string) (*model.Account, error) {
	row := s.readDB.QueryRow(`
		SELECT account_id, agent_id, label, kind, state, state_reason, home_dir, secret_ref,
		       base_url, plan, identity_hint, is_default, switch_mode, badge_color, quota_json,
		       as_of_ms, stale, disabled, created_at_ms, updated_at_ms
		FROM accounts WHERE account_id = ?`, accountID)
	acc, err := scanAccountRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return acc, err
}

func (s *Store) ListAccounts(agentID string) ([]model.Account, error) {
	var rows *sql.Rows
	var err error
	if agentID != "" {
		rows, err = s.readDB.Query(`
			SELECT account_id, agent_id, label, kind, state, state_reason, home_dir, secret_ref,
			       base_url, plan, identity_hint, is_default, switch_mode, badge_color, quota_json,
			       as_of_ms, stale, disabled, created_at_ms, updated_at_ms
			FROM accounts WHERE agent_id = ? ORDER BY is_default DESC, created_at_ms ASC`, agentID)
	} else {
		rows, err = s.readDB.Query(`
			SELECT account_id, agent_id, label, kind, state, state_reason, home_dir, secret_ref,
			       base_url, plan, identity_hint, is_default, switch_mode, badge_color, quota_json,
			       as_of_ms, stale, disabled, created_at_ms, updated_at_ms
			FROM accounts ORDER BY agent_id ASC, is_default DESC, created_at_ms ASC`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Account
	for rows.Next() {
		acc, err := scanAccountRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *acc)
	}
	return out, rows.Err()
}

func (s *Store) DeleteAccount(accountID string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.writeDB.Exec(`DELETE FROM accounts WHERE account_id = ?`, accountID)
	return err
}

func (s *Store) SetDefaultAccount(agentID, accountID string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.writeDB.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE accounts SET is_default = 0 WHERE agent_id = ?`, agentID); err != nil {
		_ = tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`UPDATE accounts SET is_default = 1, updated_at_ms = ? WHERE account_id = ? AND agent_id = ?`, time.Now().UnixMilli(), accountID, agentID); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func scanAccountRow(sc scannable) (*model.Account, error) {
	var a model.Account
	var kind, state, isDef, switchMode, stale, disabled int
	var quotaJSON string
	err := sc.Scan(
		&a.AccountID, &a.AgentID, &a.Label, &kind, &state, &a.StateReason, &a.HomeDir, &a.SecretRef,
		&a.BaseURL, &a.Plan, &a.IdentityHint, &isDef, &switchMode, &a.BadgeColor, &quotaJSON,
		&a.AsOfMs, &stale, &disabled, &a.CreatedAtMs, &a.UpdatedAtMs,
	)
	if err != nil {
		return nil, err
	}
	a.Kind = model.AccountKind(kind)
	// Older health snapshots stored the account kind as a subscription plan.
	if a.Kind == model.AccountKindHostManaged && a.Plan == "host_managed" {
		a.Plan = ""
	}
	a.State = model.AccountState(state)
	a.IsDefault = isDef != 0
	a.SwitchMode = model.AccountSwitchMode(switchMode)
	a.Stale = stale != 0
	a.Disabled = disabled != 0
	_ = json.Unmarshal([]byte(quotaJSON), &a.QuotaWindows)
	return &a, nil
}

// --- Usage Ledger & Usage Daily ---

func (s *Store) RecordUsage(e model.UsageLedgerEntry) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if e.TsMs == 0 {
		e.TsMs = time.Now().UnixMilli()
	}
	if e.Calls <= 0 {
		e.Calls = 1
	}
	dayKey := time.UnixMilli(e.TsMs).UTC().Format("2006-01-02")

	tx, err := s.writeDB.Begin()
	if err != nil {
		return err
	}
	res, err := tx.Exec(`
		INSERT OR IGNORE INTO usage_ledger (
			id, ts_ms, agent_id, account_id, session_id, turn_id, model_id, model_label, model_group,
			input_tokens, cache_read_tokens, output_tokens, reasoning_tokens, calls
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.ID, e.TsMs, e.AgentID, e.AccountID, e.SessionID, e.TurnID, e.ModelID, e.ModelLabel, e.ModelGroup,
		e.InputTokens, e.CacheReadTokens, e.OutputTokens, e.ReasoningTokens, e.Calls,
	)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		// Already recorded (idempotent backfill dedupe): do NOT double-increment usage_daily!
		// #432 P1-5, #436 P1-GW-1: Idempotently roll up session_id and fill missing model fields on existing rows.
		if e.SessionID != "" || e.ModelID != "" || e.ModelLabel != "" {
			_, _ = tx.Exec(`
				UPDATE usage_ledger
				SET session_id = CASE WHEN ? != '' AND session_id != ? THEN ? ELSE session_id END,
				    model_id = CASE WHEN ? != '' AND model_id = '' THEN ? ELSE model_id END,
				    model_label = CASE WHEN ? != '' AND (model_label = '' OR model_label = model_id) THEN ? ELSE model_label END,
				    model_group = CASE WHEN ? != '' AND model_group = '' THEN ? ELSE model_group END
				WHERE id = ?`,
				e.SessionID, e.SessionID, e.SessionID,
				e.ModelID, e.ModelID,
				e.ModelLabel, e.ModelLabel,
				e.ModelGroup, e.ModelGroup,
				e.ID,
			)
		}
		return tx.Commit()
	}
	if _, err := tx.Exec(`
		INSERT INTO usage_daily (
			day_key, agent_id, account_id, model_id, model_label, model_group,
			input_tokens, cache_read_tokens, output_tokens, reasoning_tokens, calls
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(day_key, agent_id, account_id, model_id) DO UPDATE SET
			input_tokens = usage_daily.input_tokens + excluded.input_tokens,
			cache_read_tokens = usage_daily.cache_read_tokens + excluded.cache_read_tokens,
			output_tokens = usage_daily.output_tokens + excluded.output_tokens,
			reasoning_tokens = usage_daily.reasoning_tokens + excluded.reasoning_tokens,
			calls = usage_daily.calls + excluded.calls`,
		dayKey, e.AgentID, e.AccountID, e.ModelID, e.ModelLabel, e.ModelGroup,
		e.InputTokens, e.CacheReadTokens, e.OutputTokens, e.ReasoningTokens, e.Calls,
	); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (s *Store) QueryUsageLedger(sinceMs int64, agentID, accountID string) ([]model.UsageLedgerEntry, error) {
	q := `SELECT id, ts_ms, agent_id, account_id, session_id, turn_id, model_id, model_label, model_group,
	             input_tokens, cache_read_tokens, output_tokens, reasoning_tokens, calls
	      FROM usage_ledger WHERE ts_ms >= ?`
	args := []any{sinceMs}
	if agentID != "" {
		q += ` AND agent_id = ?`
		args = append(args, agentID)
	}
	if accountID != "" {
		q += ` AND account_id = ?`
		args = append(args, accountID)
	}
	q += ` ORDER BY ts_ms ASC`
	rows, err := s.readDB.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.UsageLedgerEntry
	for rows.Next() {
		var e model.UsageLedgerEntry
		if err := rows.Scan(
			&e.ID, &e.TsMs, &e.AgentID, &e.AccountID, &e.SessionID, &e.TurnID,
			&e.ModelID, &e.ModelLabel, &e.ModelGroup,
			&e.InputTokens, &e.CacheReadTokens, &e.OutputTokens, &e.ReasoningTokens, &e.Calls,
		); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// --- Projection Log (persisted (host_epoch, rev) log) ---

func (s *Store) AppendProjectionDelta(delta *model.HostDelta) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	raw, err := json.Marshal(delta)
	if err != nil {
		return err
	}
	_, err = s.writeDB.Exec(`
		INSERT OR REPLACE INTO projection_log (host_epoch, rev, ts_ms, kind, payload_json)
		VALUES (?, ?, ?, ?, ?)`,
		delta.HostEpoch, delta.Rev, delta.TsMs, string(delta.Kind), raw,
	)
	return err
}

func (s *Store) LatestProjectionRev(hostEpoch string) (uint64, error) {
	var rev sql.NullInt64
	err := s.readDB.QueryRow(`SELECT MAX(rev) FROM projection_log WHERE host_epoch = ?`, hostEpoch).Scan(&rev)
	if err != nil {
		return 0, err
	}
	if !rev.Valid {
		return 0, nil
	}
	return uint64(rev.Int64), nil
}

func (s *Store) MinProjectionRev(hostEpoch string) (uint64, error) {
	var rev sql.NullInt64
	err := s.readDB.QueryRow(`SELECT MIN(rev) FROM projection_log WHERE host_epoch = ?`, hostEpoch).Scan(&rev)
	if err != nil {
		return 0, err
	}
	if !rev.Valid {
		return 0, nil
	}
	return uint64(rev.Int64), nil
}

func (s *Store) ListProjectionDeltasAfter(hostEpoch string, afterRev uint64, limit int) ([]model.HostDelta, error) {
	if limit <= 0 {
		limit = 500
	}
	rows, err := s.readDB.Query(`
		SELECT payload_json FROM projection_log
		WHERE host_epoch = ? AND rev > ? ORDER BY rev ASC LIMIT ?`,
		hostEpoch, afterRev, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.HostDelta
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var d model.HostDelta
		if err := json.Unmarshal(raw, &d); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) PruneProjectionLog(hostEpoch string, keepRecent uint64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	var maxRev sql.NullInt64
	if err := s.writeDB.QueryRow(`SELECT MAX(rev) FROM projection_log WHERE host_epoch = ?`, hostEpoch).Scan(&maxRev); err != nil || !maxRev.Valid {
		return err
	}
	if uint64(maxRev.Int64) <= keepRecent {
		return nil
	}
	cutoff := uint64(maxRev.Int64) - keepRecent
	_, err := s.writeDB.Exec(`DELETE FROM projection_log WHERE host_epoch = ? AND rev < ?`, hostEpoch, cutoff)
	return err
}
