package store

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/workspace"
)

// v2SessionDecoded holds fields extracted from v2 Session proto_bytes
// matching 2ea72ce:proto/conduit/v2/session.proto without importing conduit.v2.
type v2SessionDecoded struct {
	title           string
	workspaceRoot   string
	parentSessionID string
	rootSessionID   string
	parentTitle     string
	starred         bool
}

// decodeV2SessionSummary parses wire-format tags from v2 Session (#375 P0-A):
// - tag 6 = title (string)
// - tag 7 = project (nested message: tag 3 = workspace_root)
// - tag 18 = collaboration (nested message: tag 3 = parent_session_id, tag 4 = root_session_id, tag 5 = parent_title)
// - tag 21 = starred (varint bool)
func decodeV2SessionSummary(b []byte) v2SessionDecoded {
	var out v2SessionDecoded
	if len(b) == 0 {
		return out
	}
	if b[0] == '{' {
		var m map[string]any
		if json.Unmarshal(b, &m) == nil {
			if v, ok := m["title"].(string); ok {
				out.title = v
			}
			if v, ok := m["workspace_root"].(string); ok {
				out.workspaceRoot = v
			}
			if v, ok := m["parent_session_id"].(string); ok {
				out.parentSessionID = v
			}
			if v, ok := m["root_session_id"].(string); ok {
				out.rootSessionID = v
			}
			if v, ok := m["parent_title"].(string); ok {
				out.parentTitle = v
			}
			if v, ok := m["starred"].(bool); ok {
				out.starred = v
			}
			return out
		}
	}
	walkWireFields(b, func(fieldNum uint64, wireType uint64, varintVal uint64, bytesVal []byte) {
		switch {
		case fieldNum == 6 && wireType == 2:
			out.title = string(bytesVal)
		case fieldNum == 7 && wireType == 2:
			walkWireFields(bytesVal, func(sf, sw, _ uint64, sb []byte) {
				if sf == 3 && sw == 2 {
					out.workspaceRoot = string(sb)
				}
			})
		case fieldNum == 18 && wireType == 2:
			walkWireFields(bytesVal, func(sf, sw, _ uint64, sb []byte) {
				if sw != 2 {
					return
				}
				switch sf {
				case 3:
					out.parentSessionID = string(sb)
				case 4:
					out.rootSessionID = string(sb)
				case 5:
					out.parentTitle = string(sb)
				}
			})
		case fieldNum == 21 && wireType == 0:
			out.starred = varintVal != 0
		}
	})
	return out
}

func walkWireFields(b []byte, fn func(fieldNum, wireType, varintVal uint64, bytesVal []byte)) {
	i := 0
	for i < len(b) {
		key, n := readVarint(b[i:])
		if n <= 0 {
			return
		}
		i += n
		fieldNum := key >> 3
		wireType := key & 0x7
		switch wireType {
		case 0:
			val, vn := readVarint(b[i:])
			if vn <= 0 {
				return
			}
			i += vn
			fn(fieldNum, wireType, val, nil)
		case 1:
			if i+8 > len(b) {
				return
			}
			i += 8
		case 2:
			l, ln := readVarint(b[i:])
			if ln <= 0 || i+ln+int(l) > len(b) {
				return
			}
			i += ln
			seg := b[i : i+int(l)]
			i += int(l)
			fn(fieldNum, wireType, 0, seg)
		case 5:
			if i+4 > len(b) {
				return
			}
			i += 4
		default:
			return
		}
	}
}

func readVarint(b []byte) (uint64, int) {
	var x uint64
	var s uint
	for i, c := range b {
		if i >= 10 {
			return 0, 0
		}
		if c < 0x80 {
			return x | uint64(c)<<s, i + 1
		}
		x |= uint64(c&0x7f) << s
		s += 7
	}
	return 0, 0
}

// migrateV3ToV4 performs the single-transaction v3 -> v4 self-healing migration (#419):
//  1. Removes workspaces & session workspace links that match the updated deny-list (e.g. Documents/Codex/**).
//  2. Merges split (agent_id, native_id) duplicate rows (notably agy:<uuid> + antigravity:<uuid>) into
//     the single canonical session_id ("agy:<uuid>" for antigravity), merging annotations/queue/drafts/
//     bindings/lineage/usage_ledger and physically deleting duplicate rows + snapshots + events.
//  3. Reclassifies @[Quote] side questions to SessionKindBranch (3) and resets projection_log.
func (s *Store) migrateV3ToV4() error {
	tx, err := s.writeDB.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	wsRes := s.resolver
	if wsRes == nil {
		wsRes = workspace.NewResolver()
	}

	// 1. Clean denied workspaces (skip virtual agy-project: workspaces).
	type wsRow struct {
		id   string
		path string
		kind int
	}
	var allWS []wsRow
	if rows, err := tx.Query(`SELECT workspace_id, canonical_path, kind FROM workspaces`); err == nil {
		for rows.Next() {
			var w wsRow
			if rows.Scan(&w.id, &w.path, &w.kind) == nil {
				allWS = append(allWS, w)
			}
		}
		_ = rows.Close()
	}
	deniedWSIDs := make(map[string]bool)
	for _, w := range allWS {
		if w.kind == int(model.WorkspaceKindVirtual) || strings.HasPrefix(w.path, "agy-project:") {
			continue
		}
		if wsRes.IsDenied(w.path) {
			deniedWSIDs[w.id] = true
			_, _ = tx.Exec(`UPDATE sessions SET workspace_id = '', workspace_root = '' WHERE workspace_id = ?`, w.id)
			_, _ = tx.Exec(`DELETE FROM workspaces WHERE workspace_id = ?`, w.id)
		}
	}

	// 2. Load all active sessions and group by (agent_id, native_id).
	type sessRow struct {
		sessionID    string
		agentID      string
		accountID    string
		nativeID     string
		workspaceID  string
		workspaceRt  string
		authRoots    string
		title        string
		origin       int
		kind         int
		headSeq      int64
		configJSON   string
		capsJSON     string
		readonlyHint string
		tagsJSON     string
		createdAtMs  int64
		updatedAtMs  int64
	}
	var active []sessRow
	rows, err := tx.Query(`
		SELECT session_id, agent_id, account_id, native_id, COALESCE(workspace_id, ''), COALESCE(workspace_root, ''),
		       authorized_roots_json, title, origin, kind, head_seq, config_json, capabilities_json,
		       readonly_hint, tags_json, created_at_ms, updated_at_ms
		FROM sessions
		WHERE deleted_at_ms = 0
	`)
	if err != nil {
		return fmt.Errorf("v4 query sessions: %w", err)
	}
	for rows.Next() {
		var r sessRow
		if err := rows.Scan(
			&r.sessionID, &r.agentID, &r.accountID, &r.nativeID, &r.workspaceID, &r.workspaceRt,
			&r.authRoots, &r.title, &r.origin, &r.kind, &r.headSeq, &r.configJSON, &r.capsJSON,
			&r.readonlyHint, &r.tagsJSON, &r.createdAtMs, &r.updatedAtMs,
		); err != nil {
			_ = rows.Close()
			return fmt.Errorf("v4 scan session: %w", err)
		}
		// Clear denied workspace_root on individual sessions too.
		if r.workspaceRt != "" && !strings.HasPrefix(r.workspaceRt, "agy-project:") && wsRes.IsDenied(r.workspaceRt) {
			r.workspaceID = ""
			r.workspaceRt = ""
			_, _ = tx.Exec(`UPDATE sessions SET workspace_id = '', workspace_root = '' WHERE session_id = ?`, r.sessionID)
		}
		if deniedWSIDs[r.workspaceID] {
			r.workspaceID = ""
			r.workspaceRt = ""
		}
		active = append(active, r)
	}
	_ = rows.Close()

	type groupKey struct {
		agentID  string
		nativeID string
	}
	groups := make(map[groupKey][]sessRow)
	var groupOrder []groupKey
	for _, r := range active {
		if r.nativeID == "" {
			continue
		}
		nat := r.nativeID
		if r.agentID == "antigravity" {
			nat = stripAGYPrefixStore(nat)
		}
		gk := groupKey{agentID: r.agentID, nativeID: nat}
		if _, exists := groups[gk]; !exists {
			groupOrder = append(groupOrder, gk)
		}
		groups[gk] = append(groups[gk], r)
	}

	kindPriority := func(k int) int {
		switch model.SessionKind(k) {
		case model.SessionKindSubagent:
			return 4
		case model.SessionKindBranch:
			return 3
		case model.SessionKindBackground:
			return 2
		default:
			return 1
		}
	}
	isGoodTitle := func(t, nat string) bool {
		t = strings.TrimSpace(t)
		if t == "" || t == nat || strings.HasPrefix(t, "@[Quote]") || isUUIDLikeStore(t) {
			return false
		}
		return true
	}

	for _, gk := range groupOrder {
		grp := groups[gk]
		canonicalSID := grp[0].sessionID
		if gk.agentID == "antigravity" {
			canonicalSID = "agy:" + gk.nativeID
		} else if len(grp) > 1 {
			// Pick row with highest updated_at_ms / head_seq as canonical.
			best := grp[0]
			for _, r := range grp[1:] {
				if r.updatedAtMs > best.updatedAtMs || (r.updatedAtMs == best.updatedAtMs && r.headSeq > best.headSeq) {
					best = r
				}
			}
			canonicalSID = best.sessionID
		}

		needRewrite := len(grp) > 1
		if !needRewrite && (grp[0].sessionID != canonicalSID || grp[0].nativeID != gk.nativeID) {
			needRewrite = true
		}
		if !needRewrite {
			// Still enforce @[Quote] -> SessionKindBranch on single rows.
			if strings.HasPrefix(strings.TrimSpace(grp[0].title), "@[Quote]") && grp[0].kind == int(model.SessionKindUser) {
				_, _ = tx.Exec(`UPDATE sessions SET kind = ? WHERE session_id = ?`, int(model.SessionKindBranch), grp[0].sessionID)
			}
			continue
		}

		// Merge all rows in grp into one canonical sessRow.
		merged := grp[0]
		merged.sessionID = canonicalSID
		merged.nativeID = gk.nativeID
		merged.workspaceID = ""
		merged.workspaceRt = ""
		merged.title = ""
		merged.kind = int(model.SessionKindUser)
		merged.headSeq = 0
		merged.createdAtMs = 0
		merged.updatedAtMs = 0
		merged.configJSON = "{}"
		merged.capsJSON = "{}"
		merged.tagsJSON = "[]"

		rootSeen := make(map[string]bool)
		var authRootUnion []string
		hasQuote := false

		// Sort preference: pick canonical-prefix row's title first if good, and prefer non-empty workspace.
		for _, r := range grp {
			if strings.HasPrefix(strings.TrimSpace(r.title), "@[Quote]") {
				hasQuote = true
			}
			if kindPriority(r.kind) > kindPriority(merged.kind) {
				merged.kind = r.kind
			}
			if r.workspaceID != "" && (merged.workspaceID == "" || strings.HasPrefix(r.sessionID, "antigravity:")) {
				merged.workspaceID = r.workspaceID
				merged.workspaceRt = r.workspaceRt
			}
			if isGoodTitle(r.title, gk.nativeID) {
				if merged.title == "" || strings.HasPrefix(r.sessionID, "agy:") {
					merged.title = strings.TrimSpace(r.title)
				}
			}
			var roots []string
			if json.Unmarshal([]byte(r.authRoots), &roots) == nil {
				for _, rt := range roots {
					rt = strings.TrimSpace(rt)
					if rt == "" {
						continue
					}
					lk := strings.ToLower(rt)
					if !rootSeen[lk] {
						rootSeen[lk] = true
						authRootUnion = append(authRootUnion, rt)
					}
				}
			}
			if r.headSeq > merged.headSeq {
				merged.headSeq = r.headSeq
			}
			if r.createdAtMs > 0 && (merged.createdAtMs == 0 || r.createdAtMs < merged.createdAtMs) {
				merged.createdAtMs = r.createdAtMs
			}
			if r.updatedAtMs > merged.updatedAtMs {
				merged.updatedAtMs = r.updatedAtMs
			}
			if r.configJSON != "" && r.configJSON != "{}" && merged.configJSON == "{}" {
				merged.configJSON = r.configJSON
			}
			if r.capsJSON != "" && r.capsJSON != "{}" {
				if merged.capsJSON == "{}" || strings.HasPrefix(r.sessionID, "antigravity:") {
					merged.capsJSON = r.capsJSON
				}
			}
			if r.tagsJSON != "" && r.tagsJSON != "[]" && merged.tagsJSON == "[]" {
				merged.tagsJSON = r.tagsJSON
			}
			if r.readonlyHint != "" && merged.readonlyHint == "" {
				merged.readonlyHint = r.readonlyHint
			}
		}
		if hasQuote && kindPriority(int(model.SessionKindBranch)) >= kindPriority(merged.kind) {
			merged.kind = int(model.SessionKindBranch)
		}
		if merged.title == "" {
			for _, r := range grp {
				if strings.TrimSpace(r.title) != "" {
					merged.title = strings.TrimSpace(r.title)
					break
				}
			}
		}
		if merged.title == "" {
			merged.title = gk.nativeID
		}
		if authRootUnion == nil {
			authRootUnion = []string{}
		}
		authBytes, _ := json.Marshal(authRootUnion)
		merged.authRoots = string(authBytes)

		// Delete duplicate old session rows first? No: migrate child tables from every oldSID != canonicalSID,
		// then upsert canonicalSID, then delete oldSID rows!
		// First ensure canonicalSID exists in sessions so child FKs (if any) are satisfied.
		if _, err := tx.Exec(`
			INSERT INTO sessions (
				session_id, agent_id, account_id, native_id, workspace_id, workspace_root,
				authorized_roots_json, title, origin, kind, head_seq, config_json, capabilities_json,
				readonly_hint, tags_json, created_at_ms, updated_at_ms, deleted_at_ms
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0)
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
				head_seq = excluded.head_seq,
				config_json = excluded.config_json,
				capabilities_json = excluded.capabilities_json,
				readonly_hint = excluded.readonly_hint,
				tags_json = excluded.tags_json,
				created_at_ms = excluded.created_at_ms,
				updated_at_ms = excluded.updated_at_ms,
				deleted_at_ms = 0
		`,
			merged.sessionID, merged.agentID, merged.accountID, merged.nativeID, merged.workspaceID, merged.workspaceRt,
			merged.authRoots, merged.title, merged.origin, merged.kind, merged.headSeq, merged.configJSON, merged.capsJSON,
			merged.readonlyHint, merged.tagsJSON, merged.createdAtMs, merged.updatedAtMs,
		); err != nil {
			return fmt.Errorf("v4 upsert canonical session %s: %w", canonicalSID, err)
		}

		for _, r := range grp {
			if r.sessionID == canonicalSID {
				continue
			}
			oldSID := r.sessionID
			// Merge session_annotations (coalesce missing fields into canonicalSID)
			_, _ = tx.Exec(`
				INSERT INTO session_annotations (session_id, title, pinned, starred, archived, updated_at_ms)
				SELECT ?, title, pinned, starred, archived, updated_at_ms
				FROM session_annotations WHERE session_id = ?
				ON CONFLICT(session_id) DO UPDATE SET
					title = COALESCE(session_annotations.title, excluded.title),
					pinned = COALESCE(session_annotations.pinned, excluded.pinned),
					starred = COALESCE(session_annotations.starred, excluded.starred),
					archived = COALESCE(session_annotations.archived, excluded.archived),
					updated_at_ms = MAX(session_annotations.updated_at_ms, excluded.updated_at_ms)
			`, canonicalSID, oldSID)
			_, _ = tx.Exec(`DELETE FROM session_annotations WHERE session_id = ?`, oldSID)

			// Merge queue_items, drafts, session_bindings, session_lineage
			_, _ = tx.Exec(`UPDATE OR IGNORE queue_items SET session_id = ? WHERE session_id = ?`, canonicalSID, oldSID)
			_, _ = tx.Exec(`DELETE FROM queue_items WHERE session_id = ?`, oldSID)
			_, _ = tx.Exec(`DELETE FROM queue_meta WHERE session_id = ?`, oldSID)

			_, _ = tx.Exec(`
				INSERT OR IGNORE INTO drafts (session_id, text, attachments_json, rev, updated_by_device, updated_at_ms)
				SELECT ?, text, attachments_json, rev, updated_by_device, updated_at_ms
				FROM drafts WHERE session_id = ?
			`, canonicalSID, oldSID)
			_, _ = tx.Exec(`DELETE FROM drafts WHERE session_id = ?`, oldSID)

			_, _ = tx.Exec(`UPDATE OR IGNORE session_bindings SET session_id = ? WHERE session_id = ?`, canonicalSID, oldSID)
			_, _ = tx.Exec(`DELETE FROM session_bindings WHERE session_id = ?`, oldSID)

			_, _ = tx.Exec(`
				INSERT OR IGNORE INTO session_lineage (session_id, parent_session_id, root_session_id, forked_from_id, kind, parent_title)
				SELECT ?, parent_session_id, root_session_id, forked_from_id, kind, parent_title
				FROM session_lineage WHERE session_id = ?
			`, canonicalSID, oldSID)
			_, _ = tx.Exec(`DELETE FROM session_lineage WHERE session_id = ?`, oldSID)

			// Rewrite usage_ledger, approvals, blobs, blob_files, notifications
			_, _ = tx.Exec(`UPDATE usage_ledger SET session_id = ? WHERE session_id = ?`, canonicalSID, oldSID)
			_, _ = tx.Exec(`UPDATE approvals SET session_id = ? WHERE session_id = ?`, canonicalSID, oldSID)
			_, _ = tx.Exec(`UPDATE blobs SET session_id = ? WHERE session_id = ?`, canonicalSID, oldSID)
			_, _ = tx.Exec(`UPDATE blob_files SET session_id = ? WHERE session_id = ?`, canonicalSID, oldSID)
			_, _ = tx.Exec(`UPDATE notifications SET session_id = ? WHERE session_id = ?`, canonicalSID, oldSID)

			// Purge duplicate snapshots, events, runs, transcript_cursors, and the duplicate session row
			_, _ = tx.Exec(`DELETE FROM session_snapshots WHERE session_id = ?`, oldSID)
			_, _ = tx.Exec(`DELETE FROM events WHERE session_id = ?`, oldSID)
			_, _ = tx.Exec(`DELETE FROM runs WHERE session_id = ?`, oldSID)
			_, _ = tx.Exec(`DELETE FROM transcript_cursors WHERE session_id = ?`, oldSID)
			_, _ = tx.Exec(`DELETE FROM sessions WHERE session_id = ?`, oldSID)
		}
	}

	// 3. Enforce @[Quote] -> Branch on any remaining rows and clean projection_log for fresh epoch.
	_, _ = tx.Exec(`UPDATE sessions SET kind = ? WHERE title LIKE '@[Quote]%' AND kind = ?`, int(model.SessionKindBranch), int(model.SessionKindUser))
	_, _ = tx.Exec(`DELETE FROM projection_log`)

	return tx.Commit()
}

func stripAGYPrefixStore(id string) string {
	id = strings.TrimSpace(id)
	id = strings.TrimPrefix(id, "antigravity:")
	id = strings.TrimPrefix(id, "agy:")
	return id
}

func isUUIDLikeStore(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if r != '-' {
				return false
			}
			continue
		}
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}
