package store

import "github.com/conduit-dev/conduit/gateway/internal/model"

// Older rollout ledgers retain only an opaque copy key. Return candidate
// keys with the file ordinal bound so the parser can verify exact aliases.
type RetainedDelta struct {
	Cumulative                       bool
	Epoch                            int64
	Key, Turn, Header, Source, Event string
	Ordinal, Position                int64
	Input, Cache, Output, Reasoning  int64
}

func (s *Store) RetainedDeltas(agent, native, source, file string) (map[int64][]RetainedDelta, error) {
	rows, err := s.readDB.Query(`SELECT l.ts_ms,l.copy_key,l.turn_id,
 (l.counter_flags & ?)<>0,coalesce(json_extract(c.active_parser_state_json,'$.Epoch'),0),
 coalesce(json_extract(c.active_parser_state_json,'$.Header'),''),
 coalesce(nullif(json_extract(c.active_parser_state_json,'$.Ordinal'),0),nullif(c.active_line_no,0),0),l.source_id,l.event_id,
 row_number() OVER (PARTITION BY l.source_id,l.file_key ORDER BY l.rowid),
 l.input_tokens,l.cache_read_tokens,l.output_tokens,l.reasoning_tokens
 FROM usage_ledger l `+activeFile+`
 WHERE l.agent_id=? AND l.native_id=? AND (l.source_id<>? OR l.file_key<>?)
 AND ((l.counter_flags & ?) = 0 OR l.copy_key NOT GLOB 'total/*') AND l.copy_key NOT GLOB 'step/*' AND l.file_key NOT GLOB '@rpc/*'
 AND NOT EXISTS (SELECT 1 FROM usage_delta_aliases a WHERE
 (a.source_id,a.file_key,a.generation,a.event_id)=(l.source_id,l.file_key,l.generation,l.event_id))`, model.CumulativeUsage, agent, native, source, file, model.CumulativeUsage)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int64][]RetainedDelta)
	for rows.Next() {
		var ts int64
		var r RetainedDelta
		if err := rows.Scan(&ts, &r.Key, &r.Turn, &r.Cumulative, &r.Epoch, &r.Header, &r.Ordinal, &r.Source, &r.Event, &r.Position, &r.Input, &r.Cache, &r.Output, &r.Reasoning); err != nil {
			return nil, err
		}
		out[ts] = append(out[ts], r)
	}
	return out, rows.Err()
}

// A scanner can verify older copy keys whose ordinal differs from its own.
// Publish membership on each matching active ledger occurrence, so replacing
// the scanner retires its usage without splitting surviving peers. The
// occurrence rank within a file is still computed by selectedUsage.
const publishDeltaGroups = `INSERT OR IGNORE INTO usage_delta_groups
 SELECT l.source_id,l.file_key,l.generation,l.event_id,a.equiv_key
 FROM usage_delta_aliases a
 JOIN usage_scan_cursors scanner ON scanner.source_id=a.source_id AND scanner.file_key=a.file_key
  AND scanner.purpose='usage' AND scanner.active_generation=a.generation
 JOIN usage_ledger origin USING(source_id,file_key,generation,event_id)
 JOIN usage_ledger l ON l.copy_key=a.alias AND l.agent_id=origin.agent_id AND l.native_id=origin.native_id
  AND l.ts_ms=origin.ts_ms AND l.turn_id=origin.turn_id
  AND l.input_tokens=origin.input_tokens AND l.output_tokens=origin.output_tokens
  AND l.cache_read_tokens=origin.cache_read_tokens AND l.reasoning_tokens=origin.reasoning_tokens
 ` + activeFile + ` WHERE a.alias<>'' `
