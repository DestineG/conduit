package store

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
	_ "modernc.org/sqlite"
)

var (
	ErrNotFound = errors.New("store: not found")
)

const CurrentSchemaVersion = 2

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

type QueuedTurnRecord struct {
	QueueID               string
	SessionID             string
	Prompt                string
	Attachments           []*conduitv2.AttachmentRef
	ModelOverride         *conduitv2.ModelSelection
	SettingOverrides      []*conduitv2.SettingValue
	Position              int64
	CreatedAtMs           int64
	State                 string
}

type QueueMeta struct {
	Paused       bool
	PausedReason string
	QueueVersion uint64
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
	// Single connection avoids SQLITE_BUSY contention under concurrent goroutines on Windows.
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

func (s *Store) SchemaVersion() (int, error) {
	var v int
	if err := s.db.QueryRow(`PRAGMA user_version;`).Scan(&v); err != nil {
		return 0, err
	}
	return v, nil
}

func (s *Store) migrate() error {
	var userVersion int
	if err := s.db.QueryRow(`PRAGMA user_version;`).Scan(&userVersion); err != nil {
		return fmt.Errorf("read user_version: %w", err)
	}

	// 1. Identity, paired devices, pairing tickets, and dismissed sessions are ALWAYS preserved
	// across v1 -> v2 upgrades so paired phones reconnect with zero re-scanning.
	const identitySchema = `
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

CREATE TABLE IF NOT EXISTS dismissed_sessions (
	session_id TEXT PRIMARY KEY,
	dismissed_at_ms INTEGER NOT NULL
);
`
	if _, err := s.db.Exec(identitySchema); err != nil {
		return fmt.Errorf("migrate identity tables: %w", err)
	}

	// 2. If upgrading from v1 (user_version < 2), drop legacy v1 cache tables whose proto_bytes
	// are incompatible with conduit.v2. Identity tables above are untouched.
	if userVersion < CurrentSchemaVersion {
		legacyTables := []string{
			"sessions",
			"events",
			"approvals",
			"idempotency_keys",
			"blobs",
			"blob_files",
			"transcript_cursors",
			"queued_messages",
			"queue_session_state",
		}
		for _, tbl := range legacyTables {
			if _, err := s.db.Exec("DROP TABLE IF EXISTS " + tbl + ";"); err != nil {
				return fmt.Errorf("drop legacy table %s: %w", tbl, err)
			}
		}
	}

	// 3. Create normalized v2 tables.
	const v2Schema = `
CREATE TABLE IF NOT EXISTS sessions_v2 (
	session_id TEXT PRIMARY KEY,
	agent_id TEXT NOT NULL,
	native_id TEXT NOT NULL,
	kind INTEGER NOT NULL DEFAULT 0,
	activity_status INTEGER NOT NULL DEFAULT 0,
	head_seq INTEGER NOT NULL DEFAULT 0,
	pending_approval_count INTEGER NOT NULL DEFAULT 0,
	archived INTEGER NOT NULL DEFAULT 0,
	pinned INTEGER NOT NULL DEFAULT 0,
	created_at_ms INTEGER NOT NULL,
	updated_at_ms INTEGER NOT NULL,
	proto_bytes BLOB NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_sessions_v2_updated ON sessions_v2(updated_at_ms DESC);
CREATE INDEX IF NOT EXISTS idx_sessions_v2_agent ON sessions_v2(agent_id, archived);

CREATE TABLE IF NOT EXISTS events_v2 (
	session_id TEXT NOT NULL,
	seq INTEGER NOT NULL,
	ts_ms INTEGER NOT NULL,
	turn_id TEXT NOT NULL,
	item_id TEXT NOT NULL,
	payload_type TEXT NOT NULL,
	proto_bytes BLOB NOT NULL,
	PRIMARY KEY (session_id, seq)
);

CREATE TABLE IF NOT EXISTS session_snapshots_v2 (
	session_id TEXT PRIMARY KEY,
	snapshot_seq INTEGER NOT NULL,
	updated_at_ms INTEGER NOT NULL,
	proto_bytes BLOB NOT NULL
);

CREATE TABLE IF NOT EXISTS approvals_v2 (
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
CREATE INDEX IF NOT EXISTS idx_approvals_v2_session_state ON approvals_v2(session_id, state);

CREATE TABLE IF NOT EXISTS idempotency_keys_v2 (
	cmd_id TEXT PRIMARY KEY,
	session_id TEXT NOT NULL,
	kind TEXT NOT NULL,
	response_bytes BLOB NOT NULL,
	created_at_ms INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_idempotency_v2_created ON idempotency_keys_v2(created_at_ms);

CREATE TABLE IF NOT EXISTS blobs_v2 (
	blob_id TEXT PRIMARY KEY,
	session_id TEXT NOT NULL,
	mime_type TEXT NOT NULL,
	size_bytes INTEGER NOT NULL,
	data BLOB NOT NULL,
	created_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS blob_files_v2 (
	blob_id TEXT PRIMARY KEY,
	session_id TEXT NOT NULL,
	filename TEXT NOT NULL,
	mime_type TEXT NOT NULL,
	file_path TEXT NOT NULL,
	size_bytes INTEGER NOT NULL,
	sha256_hex TEXT NOT NULL,
	created_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS transcript_cursors_v2 (
	session_id TEXT PRIMARY KEY,
	path TEXT NOT NULL,
	forward_offset INTEGER NOT NULL,
	oldest_offset INTEGER NOT NULL,
	updated_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS queued_turns_v2 (
	queue_id TEXT PRIMARY KEY,
	session_id TEXT NOT NULL,
	prompt TEXT NOT NULL,
	attachments_bytes BLOB,
	model_override_bytes BLOB,
	setting_overrides_bytes BLOB,
	position INTEGER NOT NULL,
	created_at_ms INTEGER NOT NULL,
	state TEXT NOT NULL DEFAULT 'queued'
);
CREATE INDEX IF NOT EXISTS idx_queued_turns_v2_session_pos ON queued_turns_v2(session_id, position);

CREATE TABLE IF NOT EXISTS queue_state_v2 (
	session_id TEXT PRIMARY KEY,
	paused INTEGER NOT NULL DEFAULT 0,
	paused_reason TEXT NOT NULL DEFAULT '',
	queue_version INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS device_acks_v2 (
	device_id TEXT NOT NULL,
	session_id TEXT NOT NULL,
	acked_seq INTEGER NOT NULL,
	updated_at_ms INTEGER NOT NULL,
	PRIMARY KEY (device_id, session_id)
);
CREATE INDEX IF NOT EXISTS idx_device_acks_v2_session ON device_acks_v2(session_id);
`
	if _, err := s.db.Exec(v2Schema); err != nil {
		return fmt.Errorf("migrate v2 tables: %w", err)
	}

	if userVersion < CurrentSchemaVersion {
		if _, err := s.db.Exec(fmt.Sprintf("PRAGMA user_version = %d;", CurrentSchemaVersion)); err != nil {
			return fmt.Errorf("set user_version: %w", err)
		}
	}
	return nil
}

// --- Host Identity ---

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

// --- Sessions (v2) ---

func sessionActivityStatus(sess *conduitv2.Session) int32 {
	if sess == nil || sess.Activity == nil {
		return int32(conduitv2.SessionStatus_SESSION_STATUS_IDLE)
	}
	return int32(sess.Activity.Status)
}

func (s *Store) UpsertSession(sess *conduitv2.Session) error {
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
	pinned := 0
	if sess.Pinned {
		pinned = 1
	}
	actStatus := sessionActivityStatus(sess)

	_, err = s.db.Exec(`
INSERT INTO sessions_v2 (
	session_id, agent_id, native_id, kind, activity_status, head_seq,
	pending_approval_count, archived, pinned, created_at_ms, updated_at_ms, proto_bytes
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(session_id) DO UPDATE SET
	agent_id = excluded.agent_id,
	native_id = excluded.native_id,
	kind = excluded.kind,
	activity_status = excluded.activity_status,
	head_seq = MAX(sessions_v2.head_seq, excluded.head_seq),
	pending_approval_count = sessions_v2.pending_approval_count,
	archived = excluded.archived,
	pinned = excluded.pinned,
	updated_at_ms = MAX(sessions_v2.updated_at_ms, excluded.updated_at_ms),
	proto_bytes = excluded.proto_bytes`,
		sess.SessionId, sess.AgentId, sess.NativeId, int32(sess.Kind), actStatus,
		sess.HeadSeq, sess.PendingApprovalCount, archived, pinned,
		sess.CreatedAtMs, sess.UpdatedAtMs, raw,
	)
	return err
}

func (s *Store) GetSession(sessionID string) (*conduitv2.Session, error) {
	var raw []byte
	var headSeq uint64
	var pendingCount int32
	var actStatus int32
	var updatedAt int64
	err := s.db.QueryRow(
		`SELECT proto_bytes, head_seq, pending_approval_count, activity_status, updated_at_ms FROM sessions_v2 WHERE session_id = ?`,
		sessionID,
	).Scan(&raw, &headSeq, &pendingCount, &actStatus, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var sess conduitv2.Session
	if err := proto.Unmarshal(raw, &sess); err != nil {
		return nil, err
	}
	sess.HeadSeq = headSeq
	sess.PendingApprovalCount = pendingCount
	if sess.Activity == nil {
		sess.Activity = &conduitv2.ActivityState{}
	}
	sess.Activity.Status = conduitv2.SessionStatus(actStatus)
	sess.UpdatedAtMs = updatedAt
	return &sess, nil
}

func (s *Store) ListSessions(includeArchived bool, agentIDFilter string, pageSize int, offset int) ([]*conduitv2.Session, error) {
	query := `SELECT proto_bytes, head_seq, pending_approval_count, activity_status, updated_at_ms FROM sessions_v2 WHERE 1=1`
	var args []any
	if !includeArchived {
		query += ` AND archived = 0`
	}
	if agentIDFilter != "" {
		query += ` AND agent_id = ?`
		args = append(args, agentIDFilter)
	}
	query += ` ORDER BY pinned DESC, updated_at_ms DESC`
	if pageSize > 0 {
		query += ` LIMIT ? OFFSET ?`
		args = append(args, pageSize, offset)
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*conduitv2.Session
	for rows.Next() {
		var raw []byte
		var headSeq uint64
		var pendingCount int32
		var actStatus int32
		var updatedAt int64
		if err := rows.Scan(&raw, &headSeq, &pendingCount, &actStatus, &updatedAt); err != nil {
			return nil, err
		}
		var sess conduitv2.Session
		if err := proto.Unmarshal(raw, &sess); err != nil {
			return nil, err
		}
		sess.HeadSeq = headSeq
		sess.PendingApprovalCount = pendingCount
		if sess.Activity == nil {
			sess.Activity = &conduitv2.ActivityState{}
		}
		sess.Activity.Status = conduitv2.SessionStatus(actStatus)
		sess.UpdatedAtMs = updatedAt
		out = append(out, &sess)
	}
	return out, rows.Err()
}

func (s *Store) UpdateSessionStatus(sessionID string, status conduitv2.SessionStatus, updatedAtMs int64) error {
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
	if err := tx.QueryRow(`SELECT proto_bytes, head_seq, pending_approval_count FROM sessions_v2 WHERE session_id = ?`, sessionID).Scan(&raw, &headSeq, &pendingCount); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	var sess conduitv2.Session
	if err := proto.Unmarshal(raw, &sess); err != nil {
		return err
	}
	if sess.Activity == nil {
		sess.Activity = &conduitv2.ActivityState{}
	}
	sess.Activity.Status = status
	sess.HeadSeq = headSeq
	sess.PendingApprovalCount = pendingCount
	if updatedAtMs > sess.UpdatedAtMs {
		sess.UpdatedAtMs = updatedAtMs
	}
	updatedRaw, err := proto.Marshal(&sess)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE sessions_v2 SET activity_status = ?, updated_at_ms = ?, proto_bytes = ? WHERE session_id = ?`,
		int32(status), sess.UpdatedAtMs, updatedRaw, sessionID); err != nil {
		return err
	}
	return tx.Commit()
}

// --- Events (v2) ---

func payloadTypeName(ev *conduitv2.SessionEvent) string {
	switch ev.Payload.(type) {
	case *conduitv2.SessionEvent_SessionStateChanged:
		return "session_state_changed"
	case *conduitv2.SessionEvent_TurnStarted:
		return "turn_started"
	case *conduitv2.SessionEvent_TurnCompleted:
		return "turn_completed"
	case *conduitv2.SessionEvent_ItemStarted:
		return "item_started"
	case *conduitv2.SessionEvent_ItemDelta:
		return "item_delta"
	case *conduitv2.SessionEvent_ItemCompleted:
		return "item_completed"
	case *conduitv2.SessionEvent_ApprovalRequested:
		return "approval_requested"
	case *conduitv2.SessionEvent_ApprovalResolved:
		return "approval_resolved"
	case *conduitv2.SessionEvent_Extension:
		return "extension"
	case *conduitv2.SessionEvent_SessionControlsChanged:
		return "session_controls_changed"
	default:
		return "unknown"
	}
}

// AppendEvent atomically allocates the next monotonic seq for ev.SessionId,
// persists the event, and updates sessions_v2.head_seq.
func (s *Store) AppendEvent(ev *conduitv2.SessionEvent) (uint64, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var headSeq uint64
	if err := tx.QueryRow(`SELECT head_seq FROM sessions_v2 WHERE session_id = ?`, ev.SessionId).Scan(&headSeq); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrNotFound
		}
		return 0, err
	}

	nextSeq := headSeq + 1
	ev.Seq = nextSeq
	if ev.SchemaVersion == 0 {
		ev.SchemaVersion = CurrentSchemaVersion
	}
	if ev.TsMs == 0 {
		ev.TsMs = time.Now().UnixMilli()
	}

	switch p := ev.Payload.(type) {
	case *conduitv2.SessionEvent_ItemStarted:
		if p.ItemStarted != nil && p.ItemStarted.Item != nil {
			p.ItemStarted.Item.LastSeq = nextSeq
		}
	case *conduitv2.SessionEvent_ItemCompleted:
		if p.ItemCompleted != nil && p.ItemCompleted.Item != nil {
			p.ItemCompleted.Item.LastSeq = nextSeq
		}
	case *conduitv2.SessionEvent_ApprovalRequested:
		if p.ApprovalRequested != nil && p.ApprovalRequested.Approval != nil && p.ApprovalRequested.Approval.RequestSeq == 0 {
			p.ApprovalRequested.Approval.RequestSeq = nextSeq
		}
	}

	raw, err := proto.Marshal(ev)
	if err != nil {
		return 0, err
	}

	_, err = tx.Exec(
		`INSERT INTO events_v2 (session_id, seq, ts_ms, turn_id, item_id, payload_type, proto_bytes) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		ev.SessionId, nextSeq, ev.TsMs, ev.TurnId, ev.ItemId, payloadTypeName(ev), raw,
	)
	if err != nil {
		return 0, err
	}

	_, err = tx.Exec(
		`UPDATE sessions_v2 SET head_seq = ?, updated_at_ms = MAX(updated_at_ms, ?) WHERE session_id = ?`,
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

func (s *Store) ListEventsAfter(sessionID string, afterSeq uint64, limit int) ([]*conduitv2.SessionEvent, error) {
	query := `SELECT proto_bytes FROM events_v2 WHERE session_id = ? AND seq > ? ORDER BY seq ASC`
	var args []any
	args = append(args, sessionID, afterSeq)
	if limit > 0 {
		query += ` LIMIT ?`
		args = append(args, limit)
	}
	return s.queryEvents(query, args...)
}

func (s *Store) ListEventsRange(sessionID string, fromSeq, toSeq uint64) ([]*conduitv2.SessionEvent, error) {
	return s.queryEvents(
		`SELECT proto_bytes FROM events_v2 WHERE session_id = ? AND seq >= ? AND seq <= ? ORDER BY seq ASC`,
		sessionID, fromSeq, toSeq,
	)
}

func (s *Store) queryEvents(query string, args ...any) ([]*conduitv2.SessionEvent, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*conduitv2.SessionEvent
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var ev conduitv2.SessionEvent
		if err := proto.Unmarshal(raw, &ev); err != nil {
			return nil, err
		}
		out = append(out, &ev)
	}
	return out, rows.Err()
}

// --- Materialized Session Snapshots (v2) ---

func (s *Store) SaveSessionSnapshot(snap *conduitv2.SessionSnapshot) error {
	if snap == nil || snap.Session == nil || snap.Session.SessionId == "" {
		return fmt.Errorf("invalid session snapshot")
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	raw, err := proto.Marshal(snap)
	if err != nil {
		return err
	}
	nowMs := time.Now().UnixMilli()
	_, err = s.db.Exec(`
INSERT INTO session_snapshots_v2 (session_id, snapshot_seq, updated_at_ms, proto_bytes)
VALUES (?, ?, ?, ?)
ON CONFLICT(session_id) DO UPDATE SET
	snapshot_seq = excluded.snapshot_seq,
	updated_at_ms = excluded.updated_at_ms,
	proto_bytes = excluded.proto_bytes`,
		snap.Session.SessionId, snap.SnapshotSeq, nowMs, raw,
	)
	return err
}

func (s *Store) GetSessionSnapshot(sessionID string) (*conduitv2.SessionSnapshot, error) {
	var raw []byte
	err := s.db.QueryRow(`SELECT proto_bytes FROM session_snapshots_v2 WHERE session_id = ?`, sessionID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var snap conduitv2.SessionSnapshot
	if err := proto.Unmarshal(raw, &snap); err != nil {
		return nil, err
	}
	return &snap, nil
}

// --- Global Idempotency Keys (v2) ---

func (s *Store) GetIdempotencyResult(cmdID string) ([]byte, bool, error) {
	if cmdID == "" {
		return nil, false, nil
	}
	var raw []byte
	err := s.db.QueryRow(`SELECT response_bytes FROM idempotency_keys_v2 WHERE cmd_id = ?`, cmdID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return raw, true, nil
}

func (s *Store) PutIdempotencyResult(cmdID, sessionID, kind string, responseBytes []byte, nowMs int64) error {
	if cmdID == "" {
		return nil
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if nowMs == 0 {
		nowMs = time.Now().UnixMilli()
	}
	_, err := s.db.Exec(`
INSERT INTO idempotency_keys_v2 (cmd_id, session_id, kind, response_bytes, created_at_ms)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(cmd_id) DO NOTHING`,
		cmdID, sessionID, kind, responseBytes, nowMs,
	)
	return err
}

// --- Device Event Acks (v2) ---

func (s *Store) UpsertDeviceAck(deviceID, sessionID string, ackedSeq uint64, nowMs int64) error {
	if deviceID == "" || sessionID == "" {
		return nil
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if nowMs == 0 {
		nowMs = time.Now().UnixMilli()
	}
	_, err := s.db.Exec(`
INSERT INTO device_acks_v2 (device_id, session_id, acked_seq, updated_at_ms)
VALUES (?, ?, ?, ?)
ON CONFLICT(device_id, session_id) DO UPDATE SET
	acked_seq = MAX(device_acks_v2.acked_seq, excluded.acked_seq),
	updated_at_ms = excluded.updated_at_ms`,
		deviceID, sessionID, ackedSeq, nowMs,
	)
	return err
}

func (s *Store) GetDeviceAck(deviceID, sessionID string) (uint64, error) {
	var acked uint64
	err := s.db.QueryRow(
		`SELECT acked_seq FROM device_acks_v2 WHERE device_id = ? AND session_id = ?`,
		deviceID, sessionID,
	).Scan(&acked)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	return acked, err
}

// --- Approvals (CAS + Idempotency) ---

func (s *Store) CreateApproval(a *conduitv2.Approval) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	if a.Version == 0 {
		a.Version = 1
	}
	if a.State == conduitv2.ApprovalState_APPROVAL_STATE_UNSPECIFIED {
		a.State = conduitv2.ApprovalState_APPROVAL_STATE_PENDING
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
		`INSERT INTO approvals_v2 (approval_id, session_id, state, version, created_at_ms, expires_at_ms, resolved_at_ms, resolved_by, proto_bytes)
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

func (s *Store) GetApproval(approvalID string) (*conduitv2.Approval, error) {
	var raw []byte
	err := s.db.QueryRow(`SELECT proto_bytes FROM approvals_v2 WHERE approval_id = ?`, approvalID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var a conduitv2.Approval
	if err := proto.Unmarshal(raw, &a); err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) ListPendingApprovals(sessionID string) ([]*conduitv2.Approval, error) {
	rows, err := s.db.Query(
		`SELECT proto_bytes FROM approvals_v2 WHERE session_id = ? AND state = ? ORDER BY created_at_ms ASC`,
		sessionID, int32(conduitv2.ApprovalState_APPROVAL_STATE_PENDING),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*conduitv2.Approval
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var a conduitv2.Approval
		if err := proto.Unmarshal(raw, &a); err != nil {
			return nil, err
		}
		out = append(out, &a)
	}
	return out, rows.Err()
}

func mapActionToState(action conduitv2.ApprovalAction) (conduitv2.ApprovalState, error) {
	switch action {
	case conduitv2.ApprovalAction_APPROVAL_ACTION_APPROVE_ONCE,
		conduitv2.ApprovalAction_APPROVAL_ACTION_APPROVE_SESSION:
		return conduitv2.ApprovalState_APPROVAL_STATE_APPROVED, nil
	case conduitv2.ApprovalAction_APPROVAL_ACTION_REJECT:
		return conduitv2.ApprovalState_APPROVAL_STATE_REJECTED, nil
	case conduitv2.ApprovalAction_APPROVAL_ACTION_EDIT_AND_APPROVE:
		return conduitv2.ApprovalState_APPROVAL_STATE_MODIFIED, nil
	case conduitv2.ApprovalAction_APPROVAL_ACTION_DEFER_TO_DESKTOP:
		return conduitv2.ApprovalState_APPROVAL_STATE_DEFERRED_TO_DESKTOP, nil
	default:
		return conduitv2.ApprovalState_APPROVAL_STATE_UNSPECIFIED, fmt.Errorf("unsupported approval action: %v", action)
	}
}

// ResolveApprovalCAS atomically resolves a pending approval with CAS version checking
// and cmd_id idempotency deduplication.
func (s *Store) ResolveApprovalCAS(cmdID string, decision *conduitv2.ApprovalDecision, resolvedBy string, nowMs int64) (*conduitv2.DecideApprovalResponse, bool, error) {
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

	if cmdID != "" {
		var cached []byte
		err := tx.QueryRow(`SELECT response_bytes FROM idempotency_keys_v2 WHERE cmd_id = ?`, cmdID).Scan(&cached)
		if err == nil {
			var resp conduitv2.DecideApprovalResponse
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

	var raw []byte
	err = tx.QueryRow(`SELECT proto_bytes FROM approvals_v2 WHERE approval_id = ?`, decision.ApprovalId).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, ErrNotFound
	}
	if err != nil {
		return nil, false, err
	}
	var current conduitv2.Approval
	if err := proto.Unmarshal(raw, &current); err != nil {
		return nil, false, err
	}

	if current.State != conduitv2.ApprovalState_APPROVAL_STATE_PENDING ||
		(decision.ExpectedVersion != 0 && current.Version != decision.ExpectedVersion) {
		return &conduitv2.DecideApprovalResponse{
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
	if nextState == conduitv2.ApprovalState_APPROVAL_STATE_MODIFIED {
		current.OverwriteArgsJson = decision.OverwriteArgsJson
	}

	updatedRaw, err := proto.Marshal(&current)
	if err != nil {
		return nil, false, err
	}

	res, err := tx.Exec(
		`UPDATE approvals_v2 SET state = ?, version = ?, resolved_at_ms = ?, resolved_by = ?, proto_bytes = ?
		 WHERE approval_id = ? AND state = ? AND version = ?`,
		int32(current.State), current.Version, current.ResolvedAtMs, current.ResolvedBy, updatedRaw,
		current.ApprovalId, int32(conduitv2.ApprovalState_APPROVAL_STATE_PENDING), prevVersion,
	)
	if err != nil {
		return nil, false, err
	}
	affected, _ := res.RowsAffected()
	if affected != 1 {
		return &conduitv2.DecideApprovalResponse{
			Approval: &current,
			Conflict: true,
		}, false, nil
	}

	if err := recomputePendingApprovalCountTx(tx, current.SessionId); err != nil {
		return nil, false, err
	}

	resp := &conduitv2.DecideApprovalResponse{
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
			`INSERT INTO idempotency_keys_v2 (cmd_id, session_id, kind, response_bytes, created_at_ms) VALUES (?, ?, ?, ?, ?)`,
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

func (s *Store) ExpireApproval(approvalID string, targetState conduitv2.ApprovalState, reason string, nowMs int64) (*conduitv2.Approval, bool, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()

	var raw []byte
	err = tx.QueryRow(`SELECT proto_bytes FROM approvals_v2 WHERE approval_id = ?`, approvalID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, ErrNotFound
	}
	if err != nil {
		return nil, false, err
	}
	var current conduitv2.Approval
	if err := proto.Unmarshal(raw, &current); err != nil {
		return nil, false, err
	}
	if current.State != conduitv2.ApprovalState_APPROVAL_STATE_PENDING {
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
		`UPDATE approvals_v2 SET state = ?, version = ?, resolved_at_ms = ?, resolved_by = ?, proto_bytes = ?
		 WHERE approval_id = ? AND state = ? AND version = ?`,
		int32(current.State), current.Version, current.ResolvedAtMs, current.ResolvedBy, updatedRaw,
		current.ApprovalId, int32(conduitv2.ApprovalState_APPROVAL_STATE_PENDING), prevVersion,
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
		`SELECT COUNT(*) FROM approvals_v2 WHERE session_id = ? AND state = ?`,
		sessionID, int32(conduitv2.ApprovalState_APPROVAL_STATE_PENDING),
	).Scan(&count); err != nil {
		return err
	}
	_, err := tx.Exec(`UPDATE sessions_v2 SET pending_approval_count = ? WHERE session_id = ?`, count, sessionID)
	return err
}

// --- Blobs (v2) ---

func (s *Store) PutBlob(sessionID, mimeType string, data []byte) (string, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	blobID := uuid.NewString()
	nowMs := time.Now().UnixMilli()
	_, err := s.db.Exec(
		`INSERT INTO blobs_v2 (blob_id, session_id, mime_type, size_bytes, data, created_at_ms) VALUES (?, ?, ?, ?, ?, ?)`,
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
		`SELECT blob_id, session_id, mime_type, size_bytes, data, created_at_ms FROM blobs_v2 WHERE blob_id = ?`,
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

// --- Transcript Cursors & Reset (v2) ---

func (s *Store) GetTranscriptCursor(sessionID string) (*TranscriptCursor, error) {
	var c TranscriptCursor
	err := s.db.QueryRow(
		`SELECT session_id, path, forward_offset, oldest_offset, updated_at_ms FROM transcript_cursors_v2 WHERE session_id = ?`,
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
INSERT INTO transcript_cursors_v2 (session_id, path, forward_offset, oldest_offset, updated_at_ms)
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

func (s *Store) CountSessionItemEvents(sessionID string) (int, error) {
	var count int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM events_v2 WHERE session_id = ? AND payload_type IN ('item_started', 'item_delta', 'item_completed', 'extension')`,
		sessionID,
	).Scan(&count)
	return count, err
}

func (s *Store) ResetSessionEvents(sessionID string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, q := range []string{
		`DELETE FROM events_v2 WHERE session_id = ?`,
		`DELETE FROM session_snapshots_v2 WHERE session_id = ?`,
		`DELETE FROM transcript_cursors_v2 WHERE session_id = ?`,
		`UPDATE sessions_v2 SET head_seq = 0 WHERE session_id = ?`,
	} {
		if _, err := tx.Exec(q, sessionID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeleteSessionCascade atomically deletes a session and all associated v2 records in one transaction.
func (s *Store) DeleteSessionCascade(sessionID string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, q := range []string{
		`DELETE FROM events_v2 WHERE session_id = ?`,
		`DELETE FROM session_snapshots_v2 WHERE session_id = ?`,
		`DELETE FROM approvals_v2 WHERE session_id = ?`,
		`DELETE FROM blobs_v2 WHERE session_id = ?`,
		`DELETE FROM blob_files_v2 WHERE session_id = ?`,
		`DELETE FROM transcript_cursors_v2 WHERE session_id = ?`,
		`DELETE FROM idempotency_keys_v2 WHERE session_id = ?`,
		`DELETE FROM queued_turns_v2 WHERE session_id = ?`,
		`DELETE FROM queue_state_v2 WHERE session_id = ?`,
		`DELETE FROM device_acks_v2 WHERE session_id = ?`,
		`DELETE FROM sessions_v2 WHERE session_id = ?`,
	} {
		if _, err := tx.Exec(q, sessionID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// --- Dismissed Sessions (preserved across v1->v2) ---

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

// --- Disk-backed Uploaded Blob File Index (v2) ---

func (s *Store) PutBlobFile(rec *BlobFileRecord) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if rec.CreatedAtMs == 0 {
		rec.CreatedAtMs = time.Now().UnixMilli()
	}
	_, err := s.db.Exec(`
INSERT INTO blob_files_v2 (blob_id, session_id, filename, mime_type, file_path, size_bytes, sha256_hex, created_at_ms)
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
FROM blob_files_v2 WHERE blob_id = ?`, blobID,
	).Scan(&rec.BlobID, &rec.SessionID, &rec.Filename, &rec.MimeType, &rec.FilePath, &rec.SizeBytes, &rec.SHA256Hex, &rec.CreatedAtMs)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// --- Persistent Message Queue (v2 with monotonic queue_version) ---

func marshalAttachments(atts []*conduitv2.AttachmentRef) ([]byte, error) {
	if len(atts) == 0 {
		return nil, nil
	}
	// Wrap in a QueuedTurn message purely for canonical protobuf encoding of repeated AttachmentRef.
	return proto.Marshal(&conduitv2.QueuedTurn{Attachments: atts})
}

func unmarshalAttachments(raw []byte) []*conduitv2.AttachmentRef {
	if len(raw) == 0 {
		return nil
	}
	var qt conduitv2.QueuedTurn
	if err := proto.Unmarshal(raw, &qt); err != nil {
		return nil
	}
	return qt.Attachments
}

func marshalSettingOverrides(m []*conduitv2.SettingValue) ([]byte, error) {
	if len(m) == 0 {
		return nil, nil
	}
	return proto.Marshal(&conduitv2.SendTurnRequest{SettingOverrides: m})
}

func unmarshalSettingOverrides(raw []byte) []*conduitv2.SettingValue {
	if len(raw) == 0 {
		return nil
	}
	var req conduitv2.SendTurnRequest
	if err := proto.Unmarshal(raw, &req); err != nil {
		return nil
	}
	return req.SettingOverrides
}

func bumpQueueVersionTx(tx *sql.Tx, sessionID string) (uint64, error) {
	_, err := tx.Exec(`
INSERT INTO queue_state_v2 (session_id, paused, paused_reason, queue_version)
VALUES (?, 0, '', 1)
ON CONFLICT(session_id) DO UPDATE SET queue_version = queue_state_v2.queue_version + 1`,
		sessionID,
	)
	if err != nil {
		return 0, err
	}
	var ver uint64
	if err := tx.QueryRow(`SELECT queue_version FROM queue_state_v2 WHERE session_id = ?`, sessionID).Scan(&ver); err != nil {
		return 0, err
	}
	return ver, nil
}

func (s *Store) EnqueueTurn(rec *QueuedTurnRecord) (uint64, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	if rec.CreatedAtMs == 0 {
		rec.CreatedAtMs = time.Now().UnixMilli()
	}
	if rec.State == "" {
		rec.State = "queued"
	}
	attBytes, err := marshalAttachments(rec.Attachments)
	if err != nil {
		return 0, err
	}
	var modelBytes []byte
	if rec.ModelOverride != nil {
		modelBytes, err = proto.Marshal(rec.ModelOverride)
		if err != nil {
			return 0, err
		}
	}
	settingBytes, err := marshalSettingOverrides(rec.SettingOverrides)
	if err != nil {
		return 0, err
	}

	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var maxPos sql.NullInt64
	_ = tx.QueryRow(`SELECT MAX(position) FROM queued_turns_v2 WHERE session_id = ?`, rec.SessionID).Scan(&maxPos)
	rec.Position = maxPos.Int64 + 1

	_, err = tx.Exec(`
INSERT INTO queued_turns_v2 (queue_id, session_id, prompt, attachments_bytes, model_override_bytes, setting_overrides_bytes, position, created_at_ms, state)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.QueueID, rec.SessionID, rec.Prompt, attBytes, modelBytes, settingBytes, rec.Position, rec.CreatedAtMs, rec.State,
	)
	if err != nil {
		return 0, err
	}
	ver, err := bumpQueueVersionTx(tx, rec.SessionID)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return ver, nil
}

func scanQueuedTurn(scan func(dest ...any) error) (*QueuedTurnRecord, error) {
	var rec QueuedTurnRecord
	var attBytes, modelBytes, settingBytes []byte
	if err := scan(&rec.QueueID, &rec.SessionID, &rec.Prompt, &attBytes, &modelBytes, &settingBytes, &rec.Position, &rec.CreatedAtMs, &rec.State); err != nil {
		return nil, err
	}
	rec.Attachments = unmarshalAttachments(attBytes)
	if len(modelBytes) > 0 {
		var m conduitv2.ModelSelection
		if proto.Unmarshal(modelBytes, &m) == nil {
			rec.ModelOverride = &m
		}
	}
	rec.SettingOverrides = unmarshalSettingOverrides(settingBytes)
	return &rec, nil
}

func (s *Store) ListQueuedTurns(sessionID string) ([]*QueuedTurnRecord, error) {
	rows, err := s.db.Query(`
SELECT queue_id, session_id, prompt, attachments_bytes, model_override_bytes, setting_overrides_bytes, position, created_at_ms, state
FROM queued_turns_v2 WHERE session_id = ? AND state = 'queued' ORDER BY position ASC, created_at_ms ASC`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*QueuedTurnRecord
	for rows.Next() {
		rec, err := scanQueuedTurn(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (s *Store) GetQueuedTurn(sessionID, queueID string) (*QueuedTurnRecord, error) {
	row := s.db.QueryRow(`
SELECT queue_id, session_id, prompt, attachments_bytes, model_override_bytes, setting_overrides_bytes, position, created_at_ms, state
FROM queued_turns_v2 WHERE session_id = ? AND queue_id = ?`, sessionID, queueID)
	rec, err := scanQueuedTurn(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return rec, err
}

func (s *Store) DeleteQueuedTurn(sessionID, queueID string) (bool, uint64, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return false, 0, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`DELETE FROM queued_turns_v2 WHERE session_id = ? AND queue_id = ?`, sessionID, queueID)
	if err != nil {
		return false, 0, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return false, 0, nil
	}
	ver, err := bumpQueueVersionTx(tx, sessionID)
	if err != nil {
		return false, 0, err
	}
	if err := tx.Commit(); err != nil {
		return false, 0, err
	}
	return true, ver, nil
}

func (s *Store) PeekNextQueuedTurn(sessionID string) (*QueuedTurnRecord, error) {
	row := s.db.QueryRow(`
SELECT queue_id, session_id, prompt, attachments_bytes, model_override_bytes, setting_overrides_bytes, position, created_at_ms, state
FROM queued_turns_v2 WHERE session_id = ? AND state = 'queued' ORDER BY position ASC, created_at_ms ASC LIMIT 1`, sessionID)
	rec, err := scanQueuedTurn(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return rec, err
}

func (s *Store) PopNextQueuedTurn(sessionID string) (*QueuedTurnRecord, uint64, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback()

	row := tx.QueryRow(`
SELECT queue_id, session_id, prompt, attachments_bytes, model_override_bytes, setting_overrides_bytes, position, created_at_ms, state
FROM queued_turns_v2 WHERE session_id = ? AND state = 'queued' ORDER BY position ASC, created_at_ms ASC LIMIT 1`, sessionID)
	rec, err := scanQueuedTurn(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, 0, ErrNotFound
	}
	if err != nil {
		return nil, 0, err
	}
	if _, err := tx.Exec(`DELETE FROM queued_turns_v2 WHERE queue_id = ?`, rec.QueueID); err != nil {
		return nil, 0, err
	}
	ver, err := bumpQueueVersionTx(tx, sessionID)
	if err != nil {
		return nil, 0, err
	}
	if err := tx.Commit(); err != nil {
		return nil, 0, err
	}
	return rec, ver, nil
}

func (s *Store) CountQueuedTurns(sessionID string) (int, error) {
	var cnt int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM queued_turns_v2 WHERE session_id = ? AND state = 'queued'`, sessionID).Scan(&cnt)
	return cnt, err
}

func (s *Store) ListAllQueuedAttachmentPaths() map[string]bool {
	out := make(map[string]bool)
	rows, err := s.db.Query(`SELECT attachments_bytes FROM queued_turns_v2 WHERE state = 'queued'`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		if rows.Scan(&raw) != nil || len(raw) == 0 {
			continue
		}
		for _, att := range unmarshalAttachments(raw) {
			if att.GetBlobId() != "" {
				if rec, err := s.GetBlobFile(att.GetBlobId()); err == nil && rec != nil && rec.FilePath != "" {
					out[filepath.Clean(rec.FilePath)] = true
				}
			}
			if att.GetFilePath() != "" {
				out[filepath.Clean(att.GetFilePath())] = true
			}
		}
	}
	return out
}

func (s *Store) GetQueueMeta(sessionID string) QueueMeta {
	var paused int
	var reason string
	var ver uint64
	err := s.db.QueryRow(
		`SELECT paused, paused_reason, queue_version FROM queue_state_v2 WHERE session_id = ?`,
		sessionID,
	).Scan(&paused, &reason, &ver)
	if err != nil {
		return QueueMeta{}
	}
	return QueueMeta{
		Paused:       paused != 0,
		PausedReason: reason,
		QueueVersion: ver,
	}
}

func (s *Store) SetQueuePaused(sessionID string, paused bool, reason string) (uint64, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	p := 0
	if paused {
		p = 1
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
INSERT INTO queue_state_v2 (session_id, paused, paused_reason, queue_version)
VALUES (?, ?, ?, 1)
ON CONFLICT(session_id) DO UPDATE SET
	paused = excluded.paused,
	paused_reason = excluded.paused_reason,
	queue_version = queue_state_v2.queue_version + 1`,
		sessionID, p, reason,
	)
	if err != nil {
		return 0, err
	}
	var ver uint64
	if err := tx.QueryRow(`SELECT queue_version FROM queue_state_v2 WHERE session_id = ?`, sessionID).Scan(&ver); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return ver, nil
}

// --- Retention GC ---

// RunRetentionGC prunes expired idempotency keys and old events that are safely covered
// by materialized snapshots (while retaining at least keepRecentEvents per session).
func (s *Store) RunRetentionGC(nowMs int64, idempotencyTTLMs int64, keepRecentEvents uint64) (int64, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	var deleted int64
	if idempotencyTTLMs > 0 {
		cutoff := nowMs - idempotencyTTLMs
		if res, err := s.db.Exec(`DELETE FROM idempotency_keys_v2 WHERE created_at_ms < ?`, cutoff); err == nil {
			n, _ := res.RowsAffected()
			deleted += n
		}
	}

	if keepRecentEvents > 0 {
		// Prune events strictly older than both (head_seq - keepRecentEvents) and snapshot_seq.
		rows, err := s.db.Query(`
SELECT s.session_id, s.head_seq, snap.snapshot_seq
FROM sessions_v2 s
JOIN session_snapshots_v2 snap ON s.session_id = snap.session_id
WHERE s.head_seq > ?`, keepRecentEvents)
		if err == nil {
			type candidate struct {
				sessionID string
				pruneSeq  uint64
			}
			var candidates []candidate
			for rows.Next() {
				var sid string
				var headSeq, snapSeq uint64
				if rows.Scan(&sid, &headSeq, &snapSeq) == nil && headSeq > keepRecentEvents {
					limit := headSeq - keepRecentEvents
					if snapSeq < limit {
						limit = snapSeq
					}
					if limit > 0 {
						candidates = append(candidates, candidate{sessionID: sid, pruneSeq: limit})
					}
				}
			}
			rows.Close()

			for _, c := range candidates {
				if res, err := s.db.Exec(`DELETE FROM events_v2 WHERE session_id = ? AND seq < ?`, c.sessionID, c.pruneSeq); err == nil {
					n, _ := res.RowsAffected()
					deleted += n
				}
			}
		}
	}
	return deleted, nil
}
