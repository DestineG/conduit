package store

import (
	"database/sql"
	"encoding/json"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (s *Store) UpsertQuotaSample(q model.QuotaSample) error {
	return s.write(func(tx *sql.Tx) error { return upsertQuota(tx, q) })
}

// UpsertDesktopQuota rechecks ownership after waiting for the writer.
// A selection transaction may have committed before its callbacks ran.
func (s *Store) UpsertDesktopQuota(q model.QuotaSample, selection uint64, lifetimes ...model.Retirement) error {
	return s.write(func(tx *sql.Tx) error {
		if selection != 0 {
			var rev uint64
			if err := tx.QueryRow("SELECT config_rev FROM agent_data_state JOIN data_sources USING(agent_id) WHERE source_id=? AND kind='standard'", q.SourceID).Scan(&rev); err != nil {
				return err
			}
			if rev != selection {
				return ErrInvalidSource
			}
		}
		if err := upsertQuota(tx, q); err != nil {
			return err
		}
		for _, done := range lifetimes {
			if done.Retired() {
				return ErrInvalidSource
			}
		}
		return nil
	})
}

func upsertQuota(tx *sql.Tx, q model.QuotaSample) error {
	if (q.Origin == "rollout") != (q.FileKey != "") || len(q.Windows) == 0 {
		return ErrInvalidSource
	}
	data, err := json.Marshal(q.Windows)
	if err != nil {
		return err
	}

	res, err := tx.Exec(`INSERT INTO quota_samples(source_id,origin,file_key,observed_ms,activity_ms,windows_json)
SELECT source_id,?,?,?,?,? FROM data_sources WHERE source_id=? AND (sessions_enabled OR usage_enabled)
AND (kind='standard' OR ?='rollout')
ON CONFLICT(source_id,origin,file_key) DO UPDATE SET observed_ms=excluded.observed_ms,
activity_ms=max(activity_ms,excluded.activity_ms),windows_json=excluded.windows_json
WHERE excluded.observed_ms>=observed_ms`, q.Origin, q.FileKey, q.ObservedMs, q.ActivityMs, string(data), q.SourceID, q.Origin)
	if err != nil {
		return err
	}
	if err := requireChanged(res); err != nil {
		return err
	}
	_, err = tx.Exec(`DELETE FROM quota_samples WHERE source_id=? AND origin='rollout' AND file_key IN (
SELECT file_key FROM quota_samples WHERE source_id=? AND origin='rollout'
ORDER BY activity_ms DESC,observed_ms DESC,file_key LIMIT -1 OFFSET 128)`, q.SourceID, q.SourceID)
	return err
}

func (s *Store) ListEligibleQuotaSamples(agent string) ([]model.QuotaSample, error) {
	rows, err := s.readDB.Query(`SELECT source_id,origin,file_key,observed_ms,activity_ms,windows_json
FROM quota_samples JOIN data_sources USING(source_id) WHERE agent_id=? AND (sessions_enabled OR usage_enabled)
ORDER BY activity_ms DESC,observed_ms DESC,source_id,file_key`, agent)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.QuotaSample
	for rows.Next() {
		var q model.QuotaSample
		var data []byte
		if err := rows.Scan(&q.SourceID, &q.Origin, &q.FileKey, &q.ObservedMs, &q.ActivityMs, &data); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(data, &q.Windows); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

func (s *Store) ClearStandardQuotaSamples(agent string) error {
	return s.write(func(tx *sql.Tx) error {
		if _, e := tx.Exec("UPDATE agent_data_state SET catalog_rev=catalog_rev+1 WHERE agent_id=?", agent); e != nil {
			return e
		}
		_, err := tx.Exec("DELETE FROM quota_samples WHERE source_id IN (SELECT source_id FROM data_sources WHERE agent_id=? AND kind='standard')", agent)
		return err
	})
}

// StandardQuotaEnabled checks both selections at the point of sampling.
func (s *Store) StandardQuotaEnabled(agent string) bool {
	var enabled bool
	err := s.readDB.QueryRow("SELECT sessions_enabled OR usage_enabled FROM data_sources WHERE agent_id=? AND kind='standard'", agent).Scan(&enabled)
	return err == nil && enabled
}
