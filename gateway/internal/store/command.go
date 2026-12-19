package store

import "database/sql"

// ReserveCommand commits the digest before the caller can start a mutation.
func (s *Store) ReserveCommand(key string, digest []byte, now int64) (bool, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	result, err := s.writeDB.Exec(`INSERT INTO idempotency_keys(cmd_id,session_id,kind,response_bytes,created_at_ms)
 VALUES (?, '', 'cmd_pending', ?, ?) ON CONFLICT(cmd_id) DO NOTHING`, key, digest, now)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

func (s *Store) CommandReceipt(key string) (raw []byte, pending bool, err error) {
	err = s.readDB.QueryRow(`SELECT response_bytes,kind='cmd_pending' FROM idempotency_keys WHERE cmd_id=?`, key).Scan(&raw, &pending)
	return
}

// FinishCommand releases clean failures or replaces the claim with a sealed receipt.
func (s *Store) FinishCommand(key string, digest, receipt []byte, now int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	var result sql.Result
	var err error
	if receipt == nil {
		result, err = s.writeDB.Exec(`DELETE FROM idempotency_keys WHERE cmd_id=? AND kind='cmd_pending' AND response_bytes=?`, key, digest)
	} else {
		result, err = s.writeDB.Exec(`UPDATE idempotency_keys SET kind='cmd',response_bytes=?,created_at_ms=? WHERE cmd_id=? AND kind='cmd_pending' AND response_bytes=?`, receipt, now, key, digest)
	}
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n != 1 {
		return sql.ErrNoRows
	}
	return err
}
