package store

import (
	"database/sql"
	"encoding/json"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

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
