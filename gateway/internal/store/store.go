package store

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	conduitv1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v1"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
	_ "modernc.org/sqlite"
)

var (
	ErrNotFound = errors.New("store: not found")
)

type HostIdentity struct {
	HostID      string
	DisplayName string
	Ed25519Priv ed25519.PrivateKey
	Ed25519Pub  ed25519.PublicKey
	CreatedAtMs int64
}

type Device struct {
	DeviceID     string
	DeviceName   string
	Platform     string
	Ed25519Pub   ed25519.PublicKey
	PairedAtMs   int64
	LastSeenAtMs int64
	RevokedAtMs  int64
}

type PairingTicketRecord struct {
	TicketID           string
	PairingSecret      []byte
	CreatedAtMs        int64
	ExpiresAtMs        int64
	ConsumedAtMs       int64
	ConsumedByDeviceID string
}

type Blob struct {
	BlobID      string
	SessionID   string
	MimeType    string
	SizeBytes   uint64
	Data        []byte
	CreatedAtMs int64
}

type TranscriptCursor struct {
	SessionID     string
	Path          string
	ForwardOffset int64
	OldestOffset  int64
	UpdatedAtMs   int64
}

type Store struct {
	db      *sql.DB
	writeMu sync.Mutex
}

// DeriveID computes lowercase_hex(SHA256(pub)[0:16]) (32 ASCII chars).
func DeriveID(pub []byte) string {
	sum := sha256.Sum256(pub)
	return hex.EncodeToString(sum[:16])
}

func Open(dbPath string) (*Store, error) {
	isMemory := dbPath == ":memory:" || dbPath == ""
	var dsn string
	if isMemory {
		dsn = ":memory:"
	} else {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
		dsn = dbPath
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// SQLite works best with a single connection for in-memory DBs and avoids
	// SQLITE_BUSY contention under concurrent goroutines on Windows.
	db.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA synchronous=NORMAL;",
		"PRAGMA foreign_keys=ON;",
		"PRAGMA busy_timeout=5000;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("exec pragma %q: %w", p, err)
		}
	}

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) migrate() error {
	const schema = `
CREATE TABLE IF NOT EXISTS host_identity (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	host_id TEXT NOT NULL,
	display_name TEXT NOT NULL,
	ed25519_priv BLOB NOT NULL,
	ed25519_pub BLOB NOT NULL,
	created_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS devices (
	device_id TEXT PRIMARY KEY,
	device_name TEXT NOT NULL,
	platform TEXT NOT NULL,
	ed25519_pub BLOB NOT NULL,
	paired_at_ms INTEGER NOT NULL,
	last_seen_at_ms INTEGER NOT NULL,
	revoked_at_ms INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS pairing_tickets (
	ticket_id TEXT PRIMARY KEY,
	pairing_secret BLOB NOT NULL,
	created_at_ms INTEGER NOT NULL,
	expires_at_ms INTEGER NOT NULL,
	consumed_at_ms INTEGER NOT NULL DEFAULT 0,
	consumed_by_device_id TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS sessions (
	session_id TEXT PRIMARY KEY,
	agent_id TEXT NOT NULL,
	native_id TEXT NOT NULL,
	status INTEGER NOT NULL,
	head_seq INTEGER NOT NULL DEFAULT 0,
	pending_approval_count INTEGER NOT NULL DEFAULT 0,
	archived INTEGER NOT NULL DEFAULT 0,
	created_at_ms INTEGER NOT NULL,
	updated_at_ms INTEGER NOT NULL,
	proto_bytes BLOB NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_sessions_updated ON sessions(updated_at_ms DESC);

CREATE TABLE IF NOT EXISTS events (
	session_id TEXT NOT NULL,
	seq INTEGER NOT NULL,
	ts_ms INTEGER NOT NULL,
	turn_id TEXT NOT NULL,
	item_id TEXT NOT NULL,
	payload_type TEXT NOT NULL,
	proto_bytes BLOB NOT NULL,
	PRIMARY KEY (session_id, seq)
);

CREATE TABLE IF NOT EXISTS approvals (
	approval_id TEXT PRIMARY KEY,
	session_id TEXT NOT NULL,
	state INTEGER NOT NULL,
	version INTEGER NOT NULL,
	created_at_ms INTEGER NOT NULL,
	expires_at_ms INTEGER NOT NULL,
	resolved_at_ms INTEGER NOT NULL DEFAULT 0,
	resolved_by TEXT NOT NULL DEFAULT '',
	proto_bytes BLOB NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_approvals_session_state ON approvals(session_id, state);

CREATE TABLE IF NOT EXISTS idempotency_keys (
	cmd_id TEXT PRIMARY KEY,
	session_id TEXT NOT NULL,
	kind TEXT NOT NULL,
	response_bytes BLOB NOT NULL,
	created_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS blobs (
	blob_id TEXT PRIMARY KEY,
	session_id TEXT NOT NULL,
	mime_type TEXT NOT NULL,
	size_bytes INTEGER NOT NULL,
	data BLOB NOT NULL,
	created_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS transcript_cursors (
	session_id TEXT PRIMARY KEY,
	path TEXT NOT NULL,
	forward_offset INTEGER NOT NULL,
	oldest_offset INTEGER NOT NULL,
	updated_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS dismissed_sessions (
	session_id TEXT PRIMARY KEY,
	dismissed_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS blob_files (
	blob_id TEXT PRIMARY KEY,
	session_id TEXT NOT NULL,
	filename TEXT NOT NULL,
	mime_type TEXT NOT NULL,
	file_path TEXT NOT NULL,
	size_bytes INTEGER NOT NULL,
	sha256_hex TEXT NOT NULL,
	created_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS queued_messages (
	queue_id TEXT PRIMARY KEY,
	session_id TEXT NOT NULL,
	prompt TEXT NOT NULL,
	attachment_blob_ids_json TEXT NOT NULL DEFAULT '[]',
	model_override_bytes BLOB,
	setting_overrides_bytes BLOB,
	position INTEGER NOT NULL,
	created_at_ms INTEGER NOT NULL,
	state TEXT NOT NULL DEFAULT 'queued'
);
CREATE INDEX IF NOT EXISTS idx_queued_messages_session_pos ON queued_messages(session_id, position);

CREATE TABLE IF NOT EXISTS queue_session_state (
	session_id TEXT PRIMARY KEY,
	paused INTEGER NOT NULL DEFAULT 0,
	paused_reason TEXT NOT NULL DEFAULT ''
);
`
	_, err := s.db.Exec(schema)
	return err
}

// GetOrCreateHostIdentity loads the persistent Ed25519 host identity or creates a new one.
func (s *Store) GetOrCreateHostIdentity(defaultDisplayName string) (*HostIdentity, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	var id HostIdentity
	var privBytes, pubBytes []byte
	err := s.db.QueryRow(
		`SELECT host_id, display_name, ed25519_priv, ed25519_pub, created_at_ms FROM host_identity WHERE id = 1`,
	).Scan(&id.HostID, &id.DisplayName, &privBytes, &pubBytes, &id.CreatedAtMs)
	if err == nil {
		id.Ed25519Priv = ed25519.PrivateKey(privBytes)
		id.Ed25519Pub = ed25519.PublicKey(pubBytes)
		return &id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate host ed25519: %w", err)
	}
	if defaultDisplayName == "" {
		if hn, err := os.Hostname(); err == nil && hn != "" {
			defaultDisplayName = hn
		} else {
			defaultDisplayName = "conduit-host"
		}
	}
	nowMs := time.Now().UnixMilli()
	hostID := DeriveID(pub)

	_, err = s.db.Exec(
		`INSERT INTO host_identity (id, host_id, display_name, ed25519_priv, ed25519_pub, created_at_ms) VALUES (1, ?, ?, ?, ?, ?)`,
		hostID, defaultDisplayName, []byte(priv), []byte(pub), nowMs,
	)
	if err != nil {
		return nil, err
	}
	return &HostIdentity{
		HostID:      hostID,
		DisplayName: defaultDisplayName,
		Ed25519Priv: priv,
		Ed25519Pub:  pub,
		CreatedAtMs: nowMs,
	}, nil
}

// --- Pairing Tickets ---

func (s *Store) CreatePairingTicket(secret []byte, expiresAtMs int64) (*PairingTicketRecord, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	rec := &PairingTicketRecord{
		TicketID:      uuid.NewString(),
		PairingSecret: append([]byte(nil), secret...),
		CreatedAtMs:   time.Now().UnixMilli(),
		ExpiresAtMs:   expiresAtMs,
	}
	_, err := s.db.Exec(
		`INSERT INTO pairing_tickets (ticket_id, pairing_secret, created_at_ms, expires_at_ms) VALUES (?, ?, ?, ?)`,
		rec.TicketID, rec.PairingSecret, rec.CreatedAtMs, rec.ExpiresAtMs,
	)
	if err != nil {
		return nil, err
	}
	return rec, nil
}

func (s *Store) FindActivePairingTickets(nowMs int64) ([]*PairingTicketRecord, error) {
	rows, err := s.db.Query(
		`SELECT ticket_id, pairing_secret, created_at_ms, expires_at_ms FROM pairing_tickets WHERE consumed_at_ms = 0 AND expires_at_ms >= ? ORDER BY created_at_ms DESC`,
		nowMs,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*PairingTicketRecord
	for rows.Next() {
		var r PairingTicketRecord
		if err := rows.Scan(&r.TicketID, &r.PairingSecret, &r.CreatedAtMs, &r.ExpiresAtMs); err != nil {
			return nil, err
		}
		out = append(out, &r)
	}
	return out, rows.Err()
}

func (s *Store) ConsumePairingTicket(ticketID, deviceID string, nowMs int64) (bool, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	res, err := s.db.Exec(
		`UPDATE pairing_tickets SET consumed_at_ms = ?, consumed_by_device_id = ? WHERE ticket_id = ? AND consumed_at_ms = 0 AND expires_at_ms >= ?`,
		nowMs, deviceID, ticketID, nowMs,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// --- Devices ---

func (s *Store) UpsertDevice(d *Device) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	_, err := s.db.Exec(`
INSERT INTO devices (device_id, device_name, platform, ed25519_pub, paired_at_ms, last_seen_at_ms, revoked_at_ms)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(device_id) DO UPDATE SET
	device_name = excluded.device_name,
	platform = excluded.platform,
	ed25519_pub = excluded.ed25519_pub,
	last_seen_at_ms = excluded.last_seen_at_ms,
	revoked_at_ms = 0`,
		d.DeviceID, d.DeviceName, d.Platform, []byte(d.Ed25519Pub), d.PairedAtMs, d.LastSeenAtMs, d.RevokedAtMs,
	)
	return err
}

func (s *Store) GetDevice(deviceID string) (*Device, error) {
	var d Device
	var pub []byte
	err := s.db.QueryRow(
		`SELECT device_id, device_name, platform, ed25519_pub, paired_at_ms, last_seen_at_ms, revoked_at_ms FROM devices WHERE device_id = ?`,
		deviceID,
	).Scan(&d.DeviceID, &d.DeviceName, &d.Platform, &pub, &d.PairedAtMs, &d.LastSeenAtMs, &d.RevokedAtMs)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	d.Ed25519Pub = ed25519.PublicKey(pub)
	return &d, nil
}

func (s *Store) ListDevices() ([]*Device, error) {
	rows, err := s.db.Query(
		`SELECT device_id, device_name, platform, ed25519_pub, paired_at_ms, last_seen_at_ms, revoked_at_ms FROM devices ORDER BY paired_at_ms DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*Device
	for rows.Next() {
		var d Device
		var pub []byte
		if err := rows.Scan(&d.DeviceID, &d.DeviceName, &d.Platform, &pub, &d.PairedAtMs, &d.LastSeenAtMs, &d.RevokedAtMs); err != nil {
			return nil, err
		}
		d.Ed25519Pub = ed25519.PublicKey(pub)
		out = append(out, &d)
	}
	return out, rows.Err()
}

func (s *Store) TouchDevice(deviceID string, nowMs int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.db.Exec(`UPDATE devices SET last_seen_at_ms = ? WHERE device_id = ?`, nowMs, deviceID)
	return err
}

func (s *Store) RevokeDevice(deviceID string, nowMs int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.db.Exec(`UPDATE devices SET revoked_at_ms = ? WHERE device_id = ?`, nowMs, deviceID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Sessions ---

func (s *Store) UpsertSession(sess *conduitv1.Session) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	raw, err := proto.Marshal(sess)
	if err != nil {
		return err
	}
	archived := 0
	if sess.Archived {
		archived = 1
	}
	_, err = s.db.Exec(`
INSERT INTO sessions (session_id, agent_id, native_id, status, head_seq, pending_approval_count, archived, created_at_ms, updated_at_ms, proto_bytes)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(session_id) DO UPDATE SET
	agent_id = excluded.agent_id,
	native_id = excluded.native_id,
	status = excluded.status,
	head_seq = MAX(sessions.head_seq, excluded.head_seq),
	pending_approval_count = sessions.pending_approval_count,
	archived = excluded.archived,
	updated_at_ms = MAX(sessions.updated_at_ms, excluded.updated_at_ms),
	proto_bytes = excluded.proto_bytes`,
		sess.SessionId, sess.AgentId, sess.NativeId, int32(sess.Status), sess.HeadSeq, sess.PendingApprovalCount, archived, sess.CreatedAtMs, sess.UpdatedAtMs, raw,
	)
	return err
}

func (s *Store) GetSession(sessionID string) (*conduitv1.Session, error) {
	var raw []byte
	var headSeq uint64
	var pendingCount int32
	var status int32
	var updatedAt int64
	err := s.db.QueryRow(
		`SELECT proto_bytes, head_seq, pending_approval_count, status, updated_at_ms FROM sessions WHERE session_id = ?`,
		sessionID,
	).Scan(&raw, &headSeq, &pendingCount, &status, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var sess conduitv1.Session
	if err := proto.Unmarshal(raw, &sess); err != nil {
		return nil, err
	}
	sess.HeadSeq = headSeq
	sess.PendingApprovalCount = pendingCount
	sess.Status = conduitv1.SessionStatus(status)
	sess.UpdatedAtMs = updatedAt
	return &sess, nil
}

func (s *Store) ListSessions(includeArchived bool, agentIDFilter string, pageSize int, offset int) ([]*conduitv1.Session, error) {
	query := `SELECT proto_bytes, head_seq, pending_approval_count, status, updated_at_ms FROM sessions WHERE 1=1`
	var args []any
	if !includeArchived {
		query += ` AND archived = 0`
	}
	if agentIDFilter != "" {
		query += ` AND agent_id = ?`
		args = append(args, agentIDFilter)
	}
	query += ` ORDER BY updated_at_ms DESC`
	if pageSize > 0 {
		query += ` LIMIT ? OFFSET ?`
		args = append(args, pageSize, offset)
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*conduitv1.Session
	for rows.Next() {
		var raw []byte
		var headSeq uint64
		var pendingCount int32
		var status int32
		var updatedAt int64
		if err := rows.Scan(&raw, &headSeq, &pendingCount, &status, &updatedAt); err != nil {
			return nil, err
		}
		var sess conduitv1.Session
		if err := proto.Unmarshal(raw, &sess); err != nil {
			return nil, err
		}
		sess.HeadSeq = headSeq
		sess.PendingApprovalCount = pendingCount
		sess.Status = conduitv1.SessionStatus(status)
		sess.UpdatedAtMs = updatedAt
		out = append(out, &sess)
	}
	return out, rows.Err()
}

func (s *Store) UpdateSessionStatus(sessionID string, status conduitv1.SessionStatus, updatedAtMs int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var raw []byte
	var headSeq uint64
	var pendingCount int32
	if err := tx.QueryRow(`SELECT proto_bytes, head_seq, pending_approval_count FROM sessions WHERE session_id = ?`, sessionID).Scan(&raw, &headSeq, &pendingCount); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	var sess conduitv1.Session
	if err := proto.Unmarshal(raw, &sess); err != nil {
		return err
	}
	sess.Status = status
	sess.HeadSeq = headSeq
	sess.PendingApprovalCount = pendingCount
	sess.UpdatedAtMs = updatedAtMs
	updatedRaw, err := proto.Marshal(&sess)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE sessions SET status = ?, updated_at_ms = ?, proto_bytes = ? WHERE session_id = ?`,
		int32(status), updatedAtMs, updatedRaw, sessionID); err != nil {
		return err
	}
	return tx.Commit()
}

// --- Events ---

func payloadTypeName(ev *conduitv1.SessionEvent) string {
	switch ev.Payload.(type) {
	case *conduitv1.SessionEvent_SessionStateChanged:
		return "session_state_changed"
	case *conduitv1.SessionEvent_TurnStarted:
		return "turn_started"
	case *conduitv1.SessionEvent_TurnCompleted:
		return "turn_completed"
	case *conduitv1.SessionEvent_ItemStarted:
		return "item_started"
	case *conduitv1.SessionEvent_ItemDelta:
		return "item_delta"
	case *conduitv1.SessionEvent_ItemCompleted:
		return "item_completed"
	case *conduitv1.SessionEvent_ApprovalRequested:
		return "approval_requested"
	case *conduitv1.SessionEvent_ApprovalResolved:
		return "approval_resolved"
	case *conduitv1.SessionEvent_Extension:
		return "extension"
	default:
		return "unknown"
	}
}

// AppendEvent atomically allocates the next monotonic seq for ev.SessionId,
// persists the event, and updates sessions.head_seq.
func (s *Store) AppendEvent(ev *conduitv1.SessionEvent) (uint64, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var headSeq uint64
	if err := tx.QueryRow(`SELECT head_seq FROM sessions WHERE session_id = ?`, ev.SessionId).Scan(&headSeq); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrNotFound
		}
		return 0, err
	}

	nextSeq := headSeq + 1
	ev.Seq = nextSeq
	if ev.SchemaVersion == 0 {
		ev.SchemaVersion = 1
	}
	if ev.TsMs == 0 {
		ev.TsMs = time.Now().UnixMilli()
	}

	// If this event carries an item, stamp its last_seq as well.
	switch p := ev.Payload.(type) {
	case *conduitv1.SessionEvent_ItemStarted:
		if p.ItemStarted != nil && p.ItemStarted.Item != nil {
			p.ItemStarted.Item.LastSeq = nextSeq
		}
	case *conduitv1.SessionEvent_ItemCompleted:
		if p.ItemCompleted != nil && p.ItemCompleted.Item != nil {
			p.ItemCompleted.Item.LastSeq = nextSeq
		}
	case *conduitv1.SessionEvent_ApprovalRequested:
		if p.ApprovalRequested != nil && p.ApprovalRequested.Approval != nil && p.ApprovalRequested.Approval.RequestSeq == 0 {
			p.ApprovalRequested.Approval.RequestSeq = nextSeq
		}
	}

	raw, err := proto.Marshal(ev)
	if err != nil {
		return 0, err
	}

	_, err = tx.Exec(
		`INSERT INTO events (session_id, seq, ts_ms, turn_id, item_id, payload_type, proto_bytes) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		ev.SessionId, nextSeq, ev.TsMs, ev.TurnId, ev.ItemId, payloadTypeName(ev), raw,
	)
	if err != nil {
		return 0, err
	}

	_, err = tx.Exec(
		`UPDATE sessions SET head_seq = ?, updated_at_ms = ? WHERE session_id = ?`,
		nextSeq, ev.TsMs, ev.SessionId,
	)
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return nextSeq, nil
}

func (s *Store) ListEventsAfter(sessionID string, afterSeq uint64, limit int) ([]*conduitv1.SessionEvent, error) {
	query := `SELECT proto_bytes FROM events WHERE session_id = ? AND seq > ? ORDER BY seq ASC`
	var args []any
	args = append(args, sessionID, afterSeq)
	if limit > 0 {
		query += ` LIMIT ?`
		args = append(args, limit)
	}
	return s.queryEvents(query, args...)
}

func (s *Store) ListEventsRange(sessionID string, fromSeq, toSeq uint64) ([]*conduitv1.SessionEvent, error) {
	return s.queryEvents(
		`SELECT proto_bytes FROM events WHERE session_id = ? AND seq >= ? AND seq <= ? ORDER BY seq ASC`,
		sessionID, fromSeq, toSeq,
	)
}

func (s *Store) queryEvents(query string, args ...any) ([]*conduitv1.SessionEvent, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*conduitv1.SessionEvent
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var ev conduitv1.SessionEvent
		if err := proto.Unmarshal(raw, &ev); err != nil {
			return nil, err
		}
		out = append(out, &ev)
	}
	return out, rows.Err()
}

// --- Approvals (CAS + Idempotency) ---

func (s *Store) CreateApproval(a *conduitv1.Approval) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	if a.Version == 0 {
		a.Version = 1
	}
	if a.State == conduitv1.ApprovalState_APPROVAL_STATE_UNSPECIFIED {
		a.State = conduitv1.ApprovalState_APPROVAL_STATE_PENDING
	}
	if a.CreatedAtMs == 0 {
		a.CreatedAtMs = time.Now().UnixMilli()
	}

	raw, err := proto.Marshal(a)
	if err != nil {
		return err
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		`INSERT INTO approvals (approval_id, session_id, state, version, created_at_ms, expires_at_ms, resolved_at_ms, resolved_by, proto_bytes)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ApprovalId, a.SessionId, int32(a.State), a.Version, a.CreatedAtMs, a.ExpiresAtMs, a.ResolvedAtMs, a.ResolvedBy, raw,
	)
	if err != nil {
		return err
	}

	if err := recomputePendingApprovalCountTx(tx, a.SessionId); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) GetApproval(approvalID string) (*conduitv1.Approval, error) {
	var raw []byte
	err := s.db.QueryRow(`SELECT proto_bytes FROM approvals WHERE approval_id = ?`, approvalID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var a conduitv1.Approval
	if err := proto.Unmarshal(raw, &a); err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) ListPendingApprovals(sessionID string) ([]*conduitv1.Approval, error) {
	rows, err := s.db.Query(
		`SELECT proto_bytes FROM approvals WHERE session_id = ? AND state = ? ORDER BY created_at_ms ASC`,
		sessionID, int32(conduitv1.ApprovalState_APPROVAL_STATE_PENDING),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*conduitv1.Approval
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var a conduitv1.Approval
		if err := proto.Unmarshal(raw, &a); err != nil {
			return nil, err
		}
		out = append(out, &a)
	}
	return out, rows.Err()
}

func mapActionToState(action conduitv1.ApprovalAction) (conduitv1.ApprovalState, error) {
	switch action {
	case conduitv1.ApprovalAction_APPROVAL_ACTION_APPROVE_ONCE,
		conduitv1.ApprovalAction_APPROVAL_ACTION_APPROVE_SESSION:
		return conduitv1.ApprovalState_APPROVAL_STATE_APPROVED, nil
	case conduitv1.ApprovalAction_APPROVAL_ACTION_REJECT:
		return conduitv1.ApprovalState_APPROVAL_STATE_REJECTED, nil
	case conduitv1.ApprovalAction_APPROVAL_ACTION_EDIT_AND_APPROVE:
		return conduitv1.ApprovalState_APPROVAL_STATE_MODIFIED, nil
	case conduitv1.ApprovalAction_APPROVAL_ACTION_DEFER_TO_DESKTOP:
		return conduitv1.ApprovalState_APPROVAL_STATE_DEFERRED_TO_DESKTOP, nil
	default:
		return conduitv1.ApprovalState_APPROVAL_STATE_UNSPECIFIED, fmt.Errorf("unsupported approval action: %v", action)
	}
}

// ResolveApprovalCAS atomically resolves a pending approval with CAS version checking
// and cmd_id idempotency deduplication.
// Returns (response, transitioned, err). transitioned is true only when this call
// performed the actual PENDING -> terminal transition.
func (s *Store) ResolveApprovalCAS(cmdID string, decision *conduitv1.ApprovalDecision, resolvedBy string, nowMs int64) (*conduitv1.DecideApprovalResponse, bool, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	if decision == nil || decision.ApprovalId == "" {
		return nil, false, fmt.Errorf("missing approval decision")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()

	// 1. Check idempotency_keys for cmd_id.
	if cmdID != "" {
		var cached []byte
		err := tx.QueryRow(`SELECT response_bytes FROM idempotency_keys WHERE cmd_id = ?`, cmdID).Scan(&cached)
		if err == nil {
			var resp conduitv1.DecideApprovalResponse
			if err := proto.Unmarshal(cached, &resp); err != nil {
				return nil, false, err
			}
			resp.IdempotentReplay = true
			resp.Conflict = false
			return &resp, false, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, false, err
		}
	}

	// 2. Load current approval.
	var raw []byte
	err = tx.QueryRow(`SELECT proto_bytes FROM approvals WHERE approval_id = ?`, decision.ApprovalId).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, ErrNotFound
	}
	if err != nil {
		return nil, false, err
	}
	var current conduitv1.Approval
	if err := proto.Unmarshal(raw, &current); err != nil {
		return nil, false, err
	}

	// 3. Single-transition & CAS version check.
	if current.State != conduitv1.ApprovalState_APPROVAL_STATE_PENDING ||
		(decision.ExpectedVersion != 0 && current.Version != decision.ExpectedVersion) {
		return &conduitv1.DecideApprovalResponse{
			Approval:         &current,
			IdempotentReplay: false,
			Conflict:         true,
		}, false, nil
	}

	nextState, err := mapActionToState(decision.Action)
	if err != nil {
		return nil, false, err
	}

	prevVersion := current.Version
	current.State = nextState
	current.Version = prevVersion + 1
	current.ResolvedAtMs = nowMs
	current.ResolvedBy = resolvedBy
	current.ResolutionReason = decision.Reason
	if nextState == conduitv1.ApprovalState_APPROVAL_STATE_MODIFIED {
		current.OverwriteArgsJson = decision.OverwriteArgsJson
	}

	updatedRaw, err := proto.Marshal(&current)
	if err != nil {
		return nil, false, err
	}

	res, err := tx.Exec(
		`UPDATE approvals SET state = ?, version = ?, resolved_at_ms = ?, resolved_by = ?, proto_bytes = ?
		 WHERE approval_id = ? AND state = ? AND version = ?`,
		int32(current.State), current.Version, current.ResolvedAtMs, current.ResolvedBy, updatedRaw,
		current.ApprovalId, int32(conduitv1.ApprovalState_APPROVAL_STATE_PENDING), prevVersion,
	)
	if err != nil {
		return nil, false, err
	}
	affected, _ := res.RowsAffected()
	if affected != 1 {
		return &conduitv1.DecideApprovalResponse{
			Approval: &current,
			Conflict: true,
		}, false, nil
	}

	if err := recomputePendingApprovalCountTx(tx, current.SessionId); err != nil {
		return nil, false, err
	}

	resp := &conduitv1.DecideApprovalResponse{
		Approval:         &current,
		IdempotentReplay: false,
		Conflict:         false,
	}

	if cmdID != "" {
		respBytes, err := proto.Marshal(resp)
		if err != nil {
			return nil, false, err
		}
		_, err = tx.Exec(
			`INSERT INTO idempotency_keys (cmd_id, session_id, kind, response_bytes, created_at_ms) VALUES (?, ?, ?, ?, ?)`,
			cmdID, current.SessionId, "decide_approval", respBytes, nowMs,
		)
		if err != nil {
			return nil, false, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, false, err
	}
	return resp, true, nil
}

// ExpireApproval transitions a pending approval to TIMED_OUT or DEFERRED_TO_DESKTOP if still pending.
func (s *Store) ExpireApproval(approvalID string, targetState conduitv1.ApprovalState, reason string, nowMs int64) (*conduitv1.Approval, bool, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()

	var raw []byte
	err = tx.QueryRow(`SELECT proto_bytes FROM approvals WHERE approval_id = ?`, approvalID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, ErrNotFound
	}
	if err != nil {
		return nil, false, err
	}
	var current conduitv1.Approval
	if err := proto.Unmarshal(raw, &current); err != nil {
		return nil, false, err
	}
	if current.State != conduitv1.ApprovalState_APPROVAL_STATE_PENDING {
		return &current, false, nil
	}

	prevVersion := current.Version
	current.State = targetState
	current.Version = prevVersion + 1
	current.ResolvedAtMs = nowMs
	current.ResolvedBy = "gateway:timeout"
	current.ResolutionReason = reason

	updatedRaw, err := proto.Marshal(&current)
	if err != nil {
		return nil, false, err
	}
	res, err := tx.Exec(
		`UPDATE approvals SET state = ?, version = ?, resolved_at_ms = ?, resolved_by = ?, proto_bytes = ?
		 WHERE approval_id = ? AND state = ? AND version = ?`,
		int32(current.State), current.Version, current.ResolvedAtMs, current.ResolvedBy, updatedRaw,
		current.ApprovalId, int32(conduitv1.ApprovalState_APPROVAL_STATE_PENDING), prevVersion,
	)
	if err != nil {
		return nil, false, err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return &current, false, nil
	}
	if err := recomputePendingApprovalCountTx(tx, current.SessionId); err != nil {
		return nil, false, err
	}
	if err := tx.Commit(); err != nil {
		return nil, false, err
	}
	return &current, true, nil
}

func recomputePendingApprovalCountTx(tx *sql.Tx, sessionID string) error {
	var count int32
	if err := tx.QueryRow(
		`SELECT COUNT(*) FROM approvals WHERE session_id = ? AND state = ?`,
		sessionID, int32(conduitv1.ApprovalState_APPROVAL_STATE_PENDING),
	).Scan(&count); err != nil {
		return err
	}
	_, err := tx.Exec(`UPDATE sessions SET pending_approval_count = ? WHERE session_id = ?`, count, sessionID)
	return err
}

// --- Blobs ---

func (s *Store) PutBlob(sessionID, mimeType string, data []byte) (string, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	blobID := uuid.NewString()
	nowMs := time.Now().UnixMilli()
	_, err := s.db.Exec(
		`INSERT INTO blobs (blob_id, session_id, mime_type, size_bytes, data, created_at_ms) VALUES (?, ?, ?, ?, ?, ?)`,
		blobID, sessionID, mimeType, len(data), data, nowMs,
	)
	if err != nil {
		return "", err
	}
	return blobID, nil
}

func (s *Store) GetBlob(blobID string) (*Blob, error) {
	var b Blob
	err := s.db.QueryRow(
		`SELECT blob_id, session_id, mime_type, size_bytes, data, created_at_ms FROM blobs WHERE blob_id = ?`,
		blobID,
	).Scan(&b.BlobID, &b.SessionID, &b.MimeType, &b.SizeBytes, &b.Data, &b.CreatedAtMs)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

// --- Transcript Cursors & Reset ---

func (s *Store) GetTranscriptCursor(sessionID string) (*TranscriptCursor, error) {
	var c TranscriptCursor
	err := s.db.QueryRow(
		`SELECT session_id, path, forward_offset, oldest_offset, updated_at_ms FROM transcript_cursors WHERE session_id = ?`,
		sessionID,
	).Scan(&c.SessionID, &c.Path, &c.ForwardOffset, &c.OldestOffset, &c.UpdatedAtMs)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) UpsertTranscriptCursor(c *TranscriptCursor) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	if c.UpdatedAtMs == 0 {
		c.UpdatedAtMs = time.Now().UnixMilli()
	}
	_, err := s.db.Exec(`
INSERT INTO transcript_cursors (session_id, path, forward_offset, oldest_offset, updated_at_ms)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(session_id) DO UPDATE SET
	path = excluded.path,
	forward_offset = excluded.forward_offset,
	oldest_offset = excluded.oldest_offset,
	updated_at_ms = excluded.updated_at_ms`,
		c.SessionID, c.Path, c.ForwardOffset, c.OldestOffset, c.UpdatedAtMs,
	)
	return err
}

// CountSessionItemEvents returns how many item-producing events exist for a session.
func (s *Store) CountSessionItemEvents(sessionID string) (int, error) {
	var count int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM events WHERE session_id = ? AND payload_type IN ('item_started', 'item_delta', 'item_completed', 'extension')`,
		sessionID,
	).Scan(&count)
	return count, err
}

// ResetSessionEvents atomically deletes all persisted events and resets head_seq to 0 for a session.
// Used when rebuilding a session's hot window after file rotation or legacy cursor-less migration.
func (s *Store) ResetSessionEvents(sessionID string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM events WHERE session_id = ?`, sessionID); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE sessions SET head_seq = 0 WHERE session_id = ?`, sessionID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM transcript_cursors WHERE session_id = ?`, sessionID); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteSessionCascade atomically deletes a session and all associated records in one transaction.
func (s *Store) DeleteSessionCascade(sessionID string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, q := range []string{
		`DELETE FROM events WHERE session_id = ?`,
		`DELETE FROM approvals WHERE session_id = ?`,
		`DELETE FROM blobs WHERE session_id = ?`,
		`DELETE FROM transcript_cursors WHERE session_id = ?`,
		`DELETE FROM idempotency_keys WHERE session_id = ?`,
		`DELETE FROM sessions WHERE session_id = ?`,
	} {
		if _, err := tx.Exec(q, sessionID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) MarkSessionDismissed(sessionID string, nowMs int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	if nowMs == 0 {
		nowMs = time.Now().UnixMilli()
	}
	_, err := s.db.Exec(`
INSERT INTO dismissed_sessions (session_id, dismissed_at_ms)
VALUES (?, ?)
ON CONFLICT(session_id) DO UPDATE SET dismissed_at_ms = excluded.dismissed_at_ms`,
		sessionID, nowMs,
	)
	return err
}

func (s *Store) IsSessionDismissed(sessionID string) bool {
	var dummy int64
	err := s.db.QueryRow(`SELECT dismissed_at_ms FROM dismissed_sessions WHERE session_id = ?`, sessionID).Scan(&dummy)
	return err == nil
}

func (s *Store) ClearSessionDismissed(sessionID string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.db.Exec(`DELETE FROM dismissed_sessions WHERE session_id = ?`, sessionID)
	return err
}

// --- Disk-backed Uploaded Blob File Index ---

type BlobFileRecord struct {
	BlobID      string
	SessionID   string
	Filename    string
	MimeType    string
	FilePath    string
	SizeBytes   int64
	SHA256Hex   string
	CreatedAtMs int64
}

func (s *Store) PutBlobFile(rec *BlobFileRecord) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if rec.CreatedAtMs == 0 {
		rec.CreatedAtMs = time.Now().UnixMilli()
	}
	_, err := s.db.Exec(`
INSERT INTO blob_files (blob_id, session_id, filename, mime_type, file_path, size_bytes, sha256_hex, created_at_ms)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(blob_id) DO UPDATE SET
	file_path = excluded.file_path,
	size_bytes = excluded.size_bytes,
	sha256_hex = excluded.sha256_hex`,
		rec.BlobID, rec.SessionID, rec.Filename, rec.MimeType, rec.FilePath, rec.SizeBytes, rec.SHA256Hex, rec.CreatedAtMs,
	)
	return err
}

func (s *Store) GetBlobFile(blobID string) (*BlobFileRecord, error) {
	var rec BlobFileRecord
	err := s.db.QueryRow(`
SELECT blob_id, session_id, filename, mime_type, file_path, size_bytes, sha256_hex, created_at_ms
FROM blob_files WHERE blob_id = ?`, blobID,
	).Scan(&rec.BlobID, &rec.SessionID, &rec.Filename, &rec.MimeType, &rec.FilePath, &rec.SizeBytes, &rec.SHA256Hex, &rec.CreatedAtMs)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// --- Persistent Message Queue (conduit.queue.v1) ---

type QueuedMessage struct {
	QueueID               string
	SessionID             string
	Prompt                string
	AttachmentBlobIDsJSON string
	ModelOverrideBytes    []byte
	SettingOverridesBytes []byte
	Position              int64
	CreatedAtMs           int64
	State                 string
}

func (s *Store) EnqueueMessage(msg *QueuedMessage) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if msg.CreatedAtMs == 0 {
		msg.CreatedAtMs = time.Now().UnixMilli()
	}
	if msg.AttachmentBlobIDsJSON == "" {
		msg.AttachmentBlobIDsJSON = "[]"
	}
	if msg.State == "" {
		msg.State = "queued"
	}
	var maxPos sql.NullInt64
	_ = s.db.QueryRow(`SELECT MAX(position) FROM queued_messages WHERE session_id = ?`, msg.SessionID).Scan(&maxPos)
	msg.Position = maxPos.Int64 + 1

	_, err := s.db.Exec(`
INSERT INTO queued_messages (queue_id, session_id, prompt, attachment_blob_ids_json, model_override_bytes, setting_overrides_bytes, position, created_at_ms, state)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		msg.QueueID, msg.SessionID, msg.Prompt, msg.AttachmentBlobIDsJSON, msg.ModelOverrideBytes, msg.SettingOverridesBytes, msg.Position, msg.CreatedAtMs, msg.State,
	)
	return err
}

func (s *Store) ListQueuedMessages(sessionID string) ([]*QueuedMessage, error) {
	rows, err := s.db.Query(`
SELECT queue_id, session_id, prompt, attachment_blob_ids_json, model_override_bytes, setting_overrides_bytes, position, created_at_ms, state
FROM queued_messages WHERE session_id = ? AND state = 'queued' ORDER BY position ASC, created_at_ms ASC`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*QueuedMessage
	for rows.Next() {
		var m QueuedMessage
		if err := rows.Scan(&m.QueueID, &m.SessionID, &m.Prompt, &m.AttachmentBlobIDsJSON, &m.ModelOverrideBytes, &m.SettingOverridesBytes, &m.Position, &m.CreatedAtMs, &m.State); err != nil {
			return nil, err
		}
		out = append(out, &m)
	}
	return out, rows.Err()
}

func (s *Store) GetQueuedMessage(sessionID, queueID string) (*QueuedMessage, error) {
	var m QueuedMessage
	err := s.db.QueryRow(`
SELECT queue_id, session_id, prompt, attachment_blob_ids_json, model_override_bytes, setting_overrides_bytes, position, created_at_ms, state
FROM queued_messages WHERE session_id = ? AND queue_id = ?`, sessionID, queueID,
	).Scan(&m.QueueID, &m.SessionID, &m.Prompt, &m.AttachmentBlobIDsJSON, &m.ModelOverrideBytes, &m.SettingOverridesBytes, &m.Position, &m.CreatedAtMs, &m.State)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *Store) DeleteQueuedMessage(sessionID, queueID string) (bool, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.db.Exec(`DELETE FROM queued_messages WHERE session_id = ? AND queue_id = ?`, sessionID, queueID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (s *Store) PeekNextQueuedMessage(sessionID string) (*QueuedMessage, error) {
	var m QueuedMessage
	err := s.db.QueryRow(`
SELECT queue_id, session_id, prompt, attachment_blob_ids_json, model_override_bytes, setting_overrides_bytes, position, created_at_ms, state
FROM queued_messages WHERE session_id = ? AND state = 'queued' ORDER BY position ASC, created_at_ms ASC LIMIT 1`, sessionID,
	).Scan(&m.QueueID, &m.SessionID, &m.Prompt, &m.AttachmentBlobIDsJSON, &m.ModelOverrideBytes, &m.SettingOverridesBytes, &m.Position, &m.CreatedAtMs, &m.State)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *Store) PopNextQueuedMessage(sessionID string) (*QueuedMessage, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	var m QueuedMessage
	err := s.db.QueryRow(`
SELECT queue_id, session_id, prompt, attachment_blob_ids_json, model_override_bytes, setting_overrides_bytes, position, created_at_ms, state
FROM queued_messages WHERE session_id = ? AND state = 'queued' ORDER BY position ASC, created_at_ms ASC LIMIT 1`, sessionID,
	).Scan(&m.QueueID, &m.SessionID, &m.Prompt, &m.AttachmentBlobIDsJSON, &m.ModelOverrideBytes, &m.SettingOverridesBytes, &m.Position, &m.CreatedAtMs, &m.State)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if _, err := s.db.Exec(`DELETE FROM queued_messages WHERE queue_id = ?`, m.QueueID); err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *Store) CountQueuedMessages(sessionID string) (int, error) {
	var cnt int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM queued_messages WHERE session_id = ? AND state = 'queued'`, sessionID).Scan(&cnt)
	return cnt, err
}

func (s *Store) ListAllQueuedAttachmentPaths() map[string]bool {
	out := make(map[string]bool)
	rows, err := s.db.Query(`SELECT attachment_blob_ids_json FROM queued_messages WHERE state = 'queued'`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var raw string
		if rows.Scan(&raw) != nil || raw == "" || raw == "[]" {
			continue
		}
		var ids []string
		if json.Unmarshal([]byte(raw), &ids) != nil {
			continue
		}
		for _, id := range ids {
			if rec, err := s.GetBlobFile(id); err == nil && rec != nil && rec.FilePath != "" {
				out[filepath.Clean(rec.FilePath)] = true
			}
		}
	}
	return out
}

func (s *Store) GetQueuePaused(sessionID string) (bool, string) {
	var paused int
	var reason string
	err := s.db.QueryRow(`SELECT paused, paused_reason FROM queue_session_state WHERE session_id = ?`, sessionID).Scan(&paused, &reason)
	if err != nil {
		return false, ""
	}
	return paused != 0, reason
}

func (s *Store) SetQueuePaused(sessionID string, paused bool, reason string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	p := 0
	if paused {
		p = 1
	}
	_, err := s.db.Exec(`
INSERT INTO queue_session_state (session_id, paused, paused_reason)
VALUES (?, ?, ?)
ON CONFLICT(session_id) DO UPDATE SET paused = excluded.paused, paused_reason = excluded.paused_reason`,
		sessionID, p, reason,
	)
	return err
}
