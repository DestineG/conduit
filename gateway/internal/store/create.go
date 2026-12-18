package store

import "database/sql"

// ClaimCreate atomically reserves the command before any native side effect.
func (s *Store) ClaimCreate(key string, data []byte, now int64) (bool, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.writeDB.Exec(`INSERT INTO idempotency_keys(cmd_id,session_id,kind,response_bytes,created_at_ms)
VALUES (?, '', 'create', ?, ?) ON CONFLICT(cmd_id) DO NOTHING`, key, data, now)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func (s *Store) UpdateCreate(key, sid string, data []byte, now int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.writeDB.Exec(`UPDATE idempotency_keys SET session_id=?, response_bytes=?, created_at_ms=? WHERE cmd_id=? AND kind='create'`, sid, data, now, key)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}

func (s *Store) DeleteCreateClaim(key string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.writeDB.Exec(`DELETE FROM idempotency_keys WHERE cmd_id=? AND kind='create' AND session_id=''`, key)
	return err
}
