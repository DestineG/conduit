package store

// Older rollout ledgers retain only an opaque copy key. Return candidate
// keys with the file ordinal bound so the parser can verify exact aliases.
type RetainedDelta struct {
	Key, Turn, Header               string
	Ordinal, Position               int64
	Input, Cache, Output, Reasoning int64
}

func (s *Store) RetainedDeltas(agent, native, source, file string) (map[int64][]RetainedDelta, error) {
	rows, err := s.readDB.Query(`SELECT l.ts_ms,l.copy_key,l.turn_id,
 coalesce(json_extract(c.parser_state_json,'$.Header'),''),
 coalesce(nullif(json_extract(c.parser_state_json,'$.Ordinal'),0),nullif(c.line_no,0),256),
 row_number() OVER (PARTITION BY l.source_id,l.file_key ORDER BY l.rowid),
 l.input_tokens,l.cache_read_tokens,l.output_tokens,l.reasoning_tokens
 FROM usage_ledger l `+activeFile+`
 WHERE l.agent_id=? AND l.native_id=? AND (l.source_id<>? OR l.file_key<>?)
 AND l.copy_key NOT GLOB 'step/*' AND l.file_key NOT GLOB '@rpc/*'
 AND NOT EXISTS (SELECT 1 FROM usage_delta_aliases a WHERE
 (a.source_id,a.file_key,a.generation,a.event_id)=(l.source_id,l.file_key,l.generation,l.event_id))`, agent, native, source, file)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int64][]RetainedDelta)
	for rows.Next() {
		var ts int64
		var r RetainedDelta
		if err := rows.Scan(&ts, &r.Key, &r.Turn, &r.Header, &r.Ordinal, &r.Position, &r.Input, &r.Cache, &r.Output, &r.Reasoning); err != nil {
			return nil, err
		}
		out[ts] = append(out[ts], r)
	}
	return out, rows.Err()
}
