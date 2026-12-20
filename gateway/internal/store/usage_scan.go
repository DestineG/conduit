package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// UsageBatch is a compare-and-swap from Previous (nil for a new file)
// to Cursor. Rows belong to ScanGeneration. Publish a rebuilt file by
// advancing ActiveGeneration to ScanGeneration in its final batch.
type UsageBatch struct {
	ReplaceLimits bool
	Sample        *model.QuotaSample
	Previous      *model.UsageScanCursor
	Cursor        model.UsageScanCursor
	Observations  []model.UsageObservation
}

const cursorColumns = `source_id,file_key,purpose,rel_path,file_identity,size_bytes,mtime_ns,prefix_hash,
boundary_hash,committed_offset,line_no,native_id,parser_version,parser_state_json,active_generation,
scan_generation,source_gen,last_scan_ms`

func readCursor(q queryer, source, file, purpose string) (*model.UsageScanCursor, error) {
	var c model.UsageScanCursor
	err := q.QueryRow("SELECT "+cursorColumns+" FROM usage_scan_cursors WHERE source_id=? AND file_key=? AND purpose=?", source, file, purpose).Scan(
		&c.SourceID, &c.FileKey, &c.Purpose, &c.RelPath, &c.FileIdentity, &c.SizeBytes, &c.MtimeNs, &c.PrefixHash,
		&c.BoundaryHash, &c.CommittedOffset, &c.LineNo, &c.NativeID, &c.ParserVersion, &c.ParserStateJSON, &c.ActiveGeneration, &c.ScanGeneration, &c.SourceGen, &c.LastScanMs)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) GetUsageScanCursor(source, file, purpose string) (*model.UsageScanCursor, error) {
	return readCursor(s.readDB, source, file, purpose)
}

func saveCursor(tx *sql.Tx, c model.UsageScanCursor) error {
	// The scan cursor may commit many batches before replacing the
	// active ledger. Carry its verification data through every such batch.
	state, line := c.ParserStateJSON, c.LineNo
	if c.ScanGeneration != c.ActiveGeneration {
		state, line = "{}", 0
		if c.ActiveGeneration != 0 {
			if err := tx.QueryRow("SELECT active_parser_state_json,active_line_no FROM usage_scan_cursors WHERE source_id=? AND file_key=? AND purpose=? AND active_generation=?", c.SourceID, c.FileKey, c.Purpose, c.ActiveGeneration).Scan(&state, &line); err != nil {
				return err
			}
		}
	}
	_, err := tx.Exec("INSERT OR REPLACE INTO usage_scan_cursors("+cursorColumns+",active_parser_state_json,active_line_no) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)",
		c.SourceID, c.FileKey, c.Purpose, c.RelPath, c.FileIdentity, c.SizeBytes, c.MtimeNs, c.PrefixHash, c.BoundaryHash,
		c.CommittedOffset, c.LineNo, c.NativeID, c.ParserVersion, c.ParserStateJSON, c.ActiveGeneration, c.ScanGeneration, c.SourceGen, c.LastScanMs, state, line)
	return err
}

func verifyCursor(tx *sql.Tx, b UsageBatch) error {
	c := b.Cursor
	if c.FileKey == "" || c.FileIdentity == "" || c.CommittedOffset < 0 || c.ScanGeneration == 0 || c.ActiveGeneration > c.ScanGeneration ||
		!json.Valid([]byte(c.ParserStateJSON)) {
		return ErrConflict
	}
	prev, err := readCursor(tx, c.SourceID, c.FileKey, c.Purpose)
	if errors.Is(err, ErrNotFound) {
		if b.Previous != nil || c.ActiveGeneration != 0 && c.ActiveGeneration != c.ScanGeneration {
			return ErrConflict
		}
		return nil
	}
	if err != nil {
		return err
	}
	if b.Previous == nil {
		return ErrConflict
	}
	expected := *b.Previous
	if expected.ParserStateJSON == "" {
		expected.ParserStateJSON = "{}"
	}
	if expected != *prev || c.ScanGeneration < prev.ScanGeneration ||
		c.ActiveGeneration != prev.ActiveGeneration && c.ActiveGeneration != c.ScanGeneration {
		return ErrConflict
	}
	if c.ScanGeneration == prev.ScanGeneration && (c.FileIdentity != prev.FileIdentity ||
		c.CommittedOffset < prev.CommittedOffset || c.ParserVersion != prev.ParserVersion) {
		return ErrConflict
	}
	return nil
}

const activeFile = ` JOIN usage_scan_cursors c ON c.source_id=l.source_id AND c.file_key=l.file_key
AND c.purpose='usage' AND c.active_generation=l.generation `

// Only fill absent counters (bits 1/2/4/8). NestedPrompt (16) follows
// the input provider. Restore its gross prompt before deducting a cache
// value supplied by a different row. SQLite evaluates all RHSs on the old row.
const fillStepCounters = `
ON CONFLICT(source_id,file_key,generation,event_id) DO UPDATE SET
 input_tokens=CASE
   WHEN counter_flags & 1 THEN
     CASE WHEN excluded.counter_flags & 16 AND NOT (counter_flags & 2)
          THEN max(0,excluded.input_tokens+excluded.cache_read_tokens-cache_read_tokens)
          ELSE excluded.input_tokens END
   WHEN counter_flags & 16 AND counter_flags & 2 THEN max(0,input_tokens-excluded.cache_read_tokens)
   ELSE input_tokens END,
 cache_read_tokens=CASE WHEN counter_flags & 2 THEN excluded.cache_read_tokens ELSE cache_read_tokens END,
 output_tokens=CASE WHEN counter_flags & 4 THEN excluded.output_tokens ELSE output_tokens END,
 reasoning_tokens=CASE WHEN counter_flags & 8 THEN excluded.reasoning_tokens ELSE reasoning_tokens END,
 counter_flags=(counter_flags & excluded.counter_flags & 15) |
               (CASE WHEN counter_flags & 1 THEN excluded.counter_flags ELSE counter_flags END & 16)
WHERE copy_key GLOB 'step/*' AND (counter_flags & ~excluded.counter_flags & 15) != 0`

// Keep the old cursor live while finding the entire component of each
// incoming step. A retained copy can link to another timestamp through its
// local compact/full sibling, and from there to yet another source. UNION
// terminates cycles. Materialize before replacing any of those links.
// Only published rows participate in the walk. Staged rows retain their
// legacy keys so even an empty final batch can publish all steps together.
func normalizeSteps(tx *sql.Tx, c model.UsageScanCursor, swapped bool, events []string) (bool, error) {
	seed := ""
	args := []any{c.SourceID, c.FileKey, c.ScanGeneration}
	if !swapped {
		if len(events) == 0 {
			return false, nil
		}
		ids, err := json.Marshal(events)
		if err != nil {
			return false, err
		}
		seed = " AND event_id IN (SELECT value FROM json_each(?))"
		args = append(args, string(ids))
	}
	res, err := tx.Exec(`WITH RECURSIVE linked(id,canonical) AS MATERIALIZED (
 SELECT rowid,copy_key FROM usage_ledger
 WHERE source_id=? AND file_key=? AND generation=? AND copy_key GLOB 'step/*'`+seed+`
 UNION
 SELECT l.rowid,x.canonical FROM linked x JOIN usage_ledger m ON m.rowid=x.id
 JOIN usage_ledger l INDEXED BY idx_usage_copy ON l.copy_key IN (m.copy_key,m.legacy_copy_key)
 AND l.agent_id=m.agent_id AND l.native_id=m.native_id`+activeFile+`
 UNION
 SELECT l.rowid,x.canonical FROM linked x JOIN usage_ledger m ON m.rowid=x.id
 JOIN usage_step_aliases a ON a.source_id=m.source_id AND a.file_key=m.file_key
 AND a.generation=m.generation AND a.event_id=m.event_id
 JOIN usage_ledger l INDEXED BY idx_usage_copy ON l.copy_key=a.alias
 AND l.agent_id=m.agent_id AND l.native_id=m.native_id`+activeFile+`
 UNION
 SELECT l.rowid,x.canonical FROM linked x JOIN usage_ledger m ON m.rowid=x.id
 JOIN usage_ledger l ON l.agent_id=m.agent_id AND l.source_id=m.source_id
 AND l.native_id=m.native_id AND l.event_id=m.event_id`+activeFile+`
 WHERE l.copy_key GLOB 'step/*'
)
UPDATE usage_ledger SET copy_key=linked.canonical FROM linked
WHERE usage_ledger.rowid=linked.id AND usage_ledger.copy_key<>linked.canonical`, args...)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

type StepTimes struct {
	ByCopy   map[string][]int64
	BySource map[string]map[string][]int64 // source -> event ID -> timestamps
}

// UnaliasedStepTimes includes both early v3 rows with rewritten keys and
// v2 rows whose only stable identity is their source-specific event ID.
func (s *Store) UnaliasedStepTimes(agent, native string) (StepTimes, error) {
	rows, err := s.readDB.Query(`SELECT l.source_id,l.event_id,l.copy_key,l.ts_ms FROM usage_ledger l`+activeFile+`
 WHERE l.agent_id=? AND l.native_id=? AND l.legacy_copy_key='' AND l.copy_key GLOB 'step/*'`, agent, native)
	if err != nil {
		return StepTimes{}, err
	}
	defer rows.Close()
	times := StepTimes{ByCopy: make(map[string][]int64), BySource: make(map[string]map[string][]int64)}
	for rows.Next() {
		var src, id, key string
		var ts int64
		if err := rows.Scan(&src, &id, &key, &ts); err != nil {
			return StepTimes{}, err
		}
		times.ByCopy[key] = append(times.ByCopy[key], ts)
		if times.BySource[src] == nil {
			times.BySource[src] = make(map[string][]int64)
		}
		times.BySource[src][id] = append(times.BySource[src][id], ts)
	}
	return times, rows.Err()
}

// CommitUsageBatch returns the number of inserted or enriched observations. A late
// provisional sample is a successful no-op when disk already owns its stream.
func (s *Store) CommitUsageBatch(b UsageBatch) (int64, error) {
	var count int64
	if b.Cursor.ParserStateJSON == "" {
		b.Cursor.ParserStateJSON = "{}"
	}
	c := b.Cursor
	err := s.write(func(tx *sql.Tx) error {
		var agent string
		var sg, ug uint64
		var sessions, usage bool
		err := tx.QueryRow("SELECT agent_id,session_gen,usage_gen,sessions_enabled,usage_enabled FROM data_sources WHERE source_id=?", c.SourceID).Scan(&agent, &sg, &ug, &sessions, &usage)
		if err != nil {
			return err
		}
		if b.ReplaceLimits {
			if c.ActiveGeneration != c.ScanGeneration {
				return ErrConflict
			}
			if _, err := tx.Exec("DELETE FROM quota_samples WHERE source_id=? AND origin='rollout' AND file_key=?", c.SourceID, c.FileKey); err != nil {
				return err
			}
			if q := b.Sample; q != nil {
				if q.SourceID != c.SourceID || q.FileKey != c.FileKey || q.Origin != "rollout" {
					return ErrConflict
				}
				if err := upsertQuota(tx, *q); err != nil {
					return err
				}
			}
		}
		if c.Purpose == "limits" {
			// S-only readers fence against session_gen. Usage readers use usage_gen.
			gen := sg
			if usage {
				gen = ug
			}
			if len(b.Observations) > 0 || !sessions && !usage || c.SourceGen != gen {
				return ErrConflict
			}
			if err := verifyCursor(tx, b); err != nil {
				return err
			}
			return saveCursor(tx, c)
		}
		if c.Purpose != "usage" || !usage || c.SourceGen != ug {
			return ErrConflict
		}
		rpc := strings.HasPrefix(c.FileKey, "@rpc/")
		if rpc {
			if c.NativeID == "" || c.ScanGeneration != c.ActiveGeneration {
				return ErrConflict
			}
			var disk bool
			if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM usage_ledger l`+activeFile+`
WHERE l.agent_id=? AND l.native_id=? AND l.file_key NOT GLOB '@rpc/*')`, agent, c.NativeID).Scan(&disk); err != nil {
				return err
			}
			if disk {
				return nil
			}
		}
		if err := verifyCursor(tx, b); err != nil {
			return err
		}
		var steps []string
		var deltas bool
		for _, e := range b.Observations {
			if e.AgentID != agent || e.SourceID != c.SourceID || e.EventID == "" || e.CopyKey == "" || e.NativeID == "" ||
				rpc && c.NativeID != e.NativeID || min(e.InputTokens, e.CacheReadTokens, e.OutputTokens, e.ReasoningTokens, e.Calls) < 0 {
				return ErrConflict
			}
			res, err := tx.Exec(`INSERT INTO usage_ledger(source_id,file_key,generation,event_id,copy_key,legacy_copy_key,agent_id,native_id,
parent_native_id,session_id,turn_id,ts_ms,model_id,model_label,model_group,input_tokens,cache_read_tokens,
output_tokens,reasoning_tokens,calls,counter_flags) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`+fillStepCounters,
				c.SourceID, c.FileKey, c.ScanGeneration, e.EventID, e.CopyKey, e.LegacyCopyKey, agent, e.NativeID, e.ParentNativeID, e.SessionID, e.TurnID,
				e.TsMs, e.ModelID, e.ModelLabel, e.ModelGroup, e.InputTokens, e.CacheReadTokens, e.OutputTokens, e.ReasoningTokens, e.Calls, e.CounterFlags)
			if err != nil {
				return err
			}
			n, err := res.RowsAffected()
			if err != nil {
				return err
			}
			count += n
			if !strings.HasPrefix(e.CopyKey, "step/") {
				for _, old := range e.RecoveredTotalKeys {
					if _, err := tx.Exec(`UPDATE usage_ledger SET copy_key=?
 WHERE agent_id=? AND native_id=? AND ts_ms=? AND copy_key=? AND counter_flags & ?`, e.CopyKey, agent, e.NativeID, e.TsMs, old, model.CumulativeUsage); err != nil {
						return err
					}
				}
				if e.DeltaGroup != "" {
					deltas = true
					for _, key := range append(e.DeltaAliases, e.CopyKey, e.LegacyCopyKey) {
						_, err := tx.Exec("INSERT OR IGNORE INTO usage_delta_aliases VALUES(?,?,?,?,?,?)", c.SourceID, c.FileKey, c.ScanGeneration, e.EventID, key, e.DeltaGroup)
						if err != nil {
							return err
						}
					}
				}
				continue
			}
			// A no-op counter fill may still supply a new timestamp link.
			// Keep the first key on the ledger and any others beside it.
			changed := n > 0
			for _, key := range append([]string{e.LegacyCopyKey}, e.RecoveredStepKeys...) {
				if key == "" {
					continue
				}
				res, err := tx.Exec(`INSERT INTO usage_step_aliases
 SELECT source_id,file_key,generation,event_id,? FROM usage_ledger
 WHERE source_id=? AND file_key=? AND generation=? AND event_id=? AND legacy_copy_key<>?
 ON CONFLICT DO NOTHING`, key, c.SourceID, c.FileKey, c.ScanGeneration, e.EventID, key)
				if err != nil {
					return err
				}
				added, err := res.RowsAffected()
				if err != nil {
					return err
				}
				changed = changed || added > 0
			}
			if changed {
				steps = append(steps, e.EventID)
			}
		}
		swapped := b.Previous != nil && b.Previous.ActiveGeneration != c.ActiveGeneration
		var normalized bool
		// The v1 compatibility rebuild publishes a v2 cursor but already
		// emits canonical steps and recovered aliases. Normalize the whole
		// generation at the swap, even if its last batch contains no steps.
		if (c.ParserVersion >= 3 || c.ParserVersion == 2 && swapped) && c.ScanGeneration == c.ActiveGeneration {
			normalized, err = normalizeSteps(tx, c, swapped, steps)
			if err != nil {
				return err
			}
		}
		if err := saveCursor(tx, c); err != nil {
			return err
		}
		if c.ScanGeneration == c.ActiveGeneration && (deltas || swapped) {
			if _, err := tx.Exec(publishDeltaGroups+` AND a.source_id=? AND a.file_key=? AND a.generation=?`, c.SourceID, c.FileKey, c.ActiveGeneration); err != nil {
				return err
			}
		}
		if b.Previous != nil && (swapped || b.Previous.ScanGeneration != c.ScanGeneration) {
			if _, err := tx.Exec("DELETE FROM usage_ledger WHERE source_id=? AND file_key=? AND generation NOT IN (?,?)", c.SourceID, c.FileKey, c.ActiveGeneration, c.ScanGeneration); err != nil {
				return err
			}
		}
		if c.ScanGeneration != c.ActiveGeneration || count == 0 && !swapped && !normalized {
			return nil
		}
		if !rpc {
			// Include streams from earlier staged batches when publishing the file.
			if _, err := tx.Exec(`DELETE FROM usage_ledger WHERE agent_id=? AND file_key GLOB '@rpc/*'
 AND native_id IN (SELECT native_id FROM usage_ledger WHERE source_id=? AND file_key=? AND generation=?)`,
				agent, c.SourceID, c.FileKey, c.ActiveGeneration); err != nil {
				return err
			}
		}
		return bumpUsage(tx, agent)
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}

// UsageFiles returns the known disk partition keys without reading parser
// state. Disappearance is a coverage gap, never an instruction to erase rows.
func (s *Store) UsageFiles(source string) (map[string]bool, error) {
	rows, e := s.readDB.Query("SELECT file_key FROM usage_scan_cursors WHERE source_id=? AND purpose='usage' AND file_key NOT GLOB '@rpc/*'", source)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	keys := map[string]bool{}
	for rows.Next() {
		var key string
		if e := rows.Scan(&key); e != nil {
			return nil, e
		}
		keys[key] = true
	}
	return keys, rows.Err()
}
