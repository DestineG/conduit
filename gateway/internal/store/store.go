package store

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/workspace"
	_ "modernc.org/sqlite"
)

var (
	ErrNotFound = errors.New("store: not found")
	ErrConflict = errors.New("store: conflict")
)

const CurrentSchemaVersion = 7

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

type TranscriptCursor struct {
	SessionID     string
	Path          string
	ForwardOffset int64
	OldestOffset  int64
	UpdatedAtMs   int64
}

type Store struct {
	// Process-local leases distinguish interrupted scans without modifying v7 on open.
	scanning      sync.Map
	standardRoots map[string]string
	dataDir       string
	dbPath        string
	isMemory      bool
	writeDB       *sql.DB
	readDB        *sql.DB
	writeMu       sync.Mutex
	resolver      *workspace.Resolver
}

// DeriveID computes lowercase_hex(SHA256(pub)[0:16]) (32 ASCII chars).
func DeriveID(pub []byte) string {
	return ids.DeriveKeyID(pub)
}

// ValidateDBPath keeps filesystem paths distinct from SQLite URI and DSN syntax.
// In particular the driver strips query parameters even from ordinary filenames.
func ValidateDBPath(path string) error {
	scheme, _, hasScheme := strings.Cut(path, ":")
	if strings.ContainsAny(path, "?#\x00") || (hasScheme && strings.EqualFold(scheme, "file")) {
		return fmt.Errorf("expected a SQLite filesystem path without URI syntax, got %q", path)
	}
	return nil
}

// Open opens (or creates) the SQLite WAL database at dbPath, running migrations if needed.
// File-backed callers hold the gateway's canonical database lock through Close.
func Open(dbPath string, opts ...Option) (*Store, error) {
	return OpenWithResolver(dbPath, workspace.NewResolver(), opts...)
}

// OpenWithResolver opens the database using an explicit workspace.Resolver (useful for tests).
func OpenWithResolver(dbPath string, res *workspace.Resolver, opts ...Option) (*Store, error) {
	if err := ValidateDBPath(dbPath); err != nil {
		return nil, err
	}
	if res == nil {
		res = workspace.NewResolver()
	}
	isMemory := dbPath == ":memory:" || dbPath == ""
	dsn := ":memory:"
	if !isMemory {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
		dsn = dbPath
	}

	writeDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite write: %w", err)
	}
	writeDB.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA synchronous=NORMAL;",
		"PRAGMA foreign_keys=ON;",
		"PRAGMA busy_timeout=5000;",
	}
	for _, p := range pragmas {
		if _, err := writeDB.Exec(p); err != nil {
			_ = writeDB.Close()
			return nil, fmt.Errorf("exec pragma %q: %w", p, err)
		}
	}

	s := &Store{
		dbPath:   dbPath,
		isMemory: isMemory,
		writeDB:  writeDB,
		readDB:   writeDB,
		resolver: res,
	}
	if !isMemory {
		s.dataDir = filepath.Dir(dbPath)
	}
	for _, opt := range opts {
		opt(s)
	}
	if err := s.migrate(); err != nil {
		_ = s.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	if !isMemory {
		readDB, err := sql.Open("sqlite", dsn)
		if err != nil {
			_ = s.Close()
			return nil, fmt.Errorf("open sqlite read: %w", err)
		}
		readDB.SetMaxOpenConns(4)
		for _, p := range []string{
			"PRAGMA query_only=ON;",
			"PRAGMA busy_timeout=5000;",
		} {
			if _, err := readDB.Exec(p); err != nil {
				_ = readDB.Close()
				_ = s.Close()
				return nil, fmt.Errorf("exec read pragma %q: %w", p, err)
			}
		}
		s.readDB = readDB
	}
	return s, nil
}

func (s *Store) Close() error {
	var err1, err2 error
	if s.readDB != nil && s.readDB != s.writeDB {
		err1 = s.readDB.Close()
	}
	if s.writeDB != nil {
		err2 = s.writeDB.Close()
	}
	if err2 != nil {
		return err2
	}
	return err1
}

func (s *Store) SchemaVersion() (int, error) {
	var v int
	if err := s.writeDB.QueryRow(`PRAGMA user_version;`).Scan(&v); err != nil {
		return 0, err
	}
	return v, nil
}

func (s *Store) GetMeta(key string) (string, error) {
	var val string
	err := s.readDB.QueryRow(`SELECT value FROM meta WHERE key = ?`, key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return val, err
}

func (s *Store) SetMeta(key, val string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.writeDB.Exec(
		`INSERT INTO meta (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		key, val,
	)
	return err
}

func (s *Store) HostEpoch() (string, error) {
	ep, err := s.GetMeta("host_epoch")
	if err == nil && ep != "" {
		return ep, nil
	}
	ep = ids.NewEpoch()
	if err := s.SetMeta("host_epoch", ep); err != nil {
		return "", err
	}
	return ep, nil
}

// --- Host Identity ---

func (s *Store) GetOrCreateHostIdentity(defaultDisplayName string) (*HostIdentity, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	var id HostIdentity
	var privBytes, pubBytes []byte
	err := s.writeDB.QueryRow(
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

	_, err = s.writeDB.Exec(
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

// --- Pairing Tickets & Devices ---

func (s *Store) CreatePairingTicket(ttl time.Duration) (*PairingTicketRecord, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	secret, err := ids.RandomBytes(32)
	if err != nil {
		return nil, err
	}
	nowMs := time.Now().UnixMilli()
	rec := &PairingTicketRecord{
		TicketID:      ids.NewUUID(),
		PairingSecret: secret,
		CreatedAtMs:   nowMs,
		ExpiresAtMs:   nowMs + ttl.Milliseconds(),
	}
	_, err = s.writeDB.Exec(
		`INSERT INTO pairing_tickets (ticket_id, pairing_secret, created_at_ms, expires_at_ms) VALUES (?, ?, ?, ?)`,
		rec.TicketID, rec.PairingSecret, rec.CreatedAtMs, rec.ExpiresAtMs,
	)
	if err != nil {
		return nil, err
	}
	return rec, nil
}

func (s *Store) ListActivePairingTickets(nowMs int64) ([]*PairingTicketRecord, error) {
	rows, err := s.readDB.Query(
		`SELECT ticket_id, pairing_secret, created_at_ms, expires_at_ms, consumed_at_ms, consumed_by_device_id
		 FROM pairing_tickets WHERE consumed_at_ms = 0 AND expires_at_ms > ? ORDER BY created_at_ms DESC`,
		nowMs,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*PairingTicketRecord
	for rows.Next() {
		var r PairingTicketRecord
		if err := rows.Scan(&r.TicketID, &r.PairingSecret, &r.CreatedAtMs, &r.ExpiresAtMs, &r.ConsumedAtMs, &r.ConsumedByDeviceID); err != nil {
			return nil, err
		}
		out = append(out, &r)
	}
	return out, rows.Err()
}

func (s *Store) ConsumePairingTicket(ticketID, deviceID string, nowMs int64) (bool, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	res, err := s.writeDB.Exec(
		`UPDATE pairing_tickets SET consumed_at_ms = ?, consumed_by_device_id = ?
		 WHERE ticket_id = ? AND consumed_at_ms = 0 AND expires_at_ms > ?`,
		nowMs, deviceID, ticketID, nowMs,
	)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

const upsertDeviceSQL = `
		INSERT INTO devices (device_id, device_name, platform, ed25519_pub, paired_at_ms, last_seen_at_ms, revoked_at_ms)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(device_id) DO UPDATE SET
			device_name = excluded.device_name,
			platform = excluded.platform,
			ed25519_pub = excluded.ed25519_pub,
			last_seen_at_ms = excluded.last_seen_at_ms,
			revoked_at_ms = 0`

func deviceArgs(d *Device) []any {
	return []any{d.DeviceID, d.DeviceName, d.Platform, []byte(d.Ed25519Pub), d.PairedAtMs, d.LastSeenAtMs, d.RevokedAtMs}
}

func (s *Store) UpsertDevice(d *Device) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	_, err := s.writeDB.Exec(upsertDeviceSQL, deviceArgs(d)...)
	return err
}

func (s *Store) GetDevice(deviceID string) (*Device, error) {
	var d Device
	var pub []byte
	err := s.readDB.QueryRow(
		`SELECT device_id, device_name, platform, ed25519_pub, paired_at_ms, last_seen_at_ms, revoked_at_ms
		 FROM devices WHERE device_id = ?`,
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

func (s *Store) TouchDevice(deviceID string, nowMs int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.writeDB.Exec(`UPDATE devices SET last_seen_at_ms = ? WHERE device_id = ?`, nowMs, deviceID)
	return err
}

func (s *Store) ListDevices() ([]*Device, error) {
	return s.listDevices(context.Background(), false)
}

func (s *Store) ListActiveDevices(ctx context.Context) ([]*Device, error) {
	return s.listDevices(ctx, true)
}

func (s *Store) listDevices(ctx context.Context, active bool) ([]*Device, error) {
	rows, err := s.readDB.QueryContext(ctx,
		`SELECT device_id, device_name, platform, ed25519_pub, paired_at_ms, last_seen_at_ms, revoked_at_ms
		 FROM devices WHERE NOT ? OR revoked_at_ms=0 ORDER BY paired_at_ms DESC`, active,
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

func (s *Store) RevokeDevice(deviceID string, nowMs int64) (bool, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.writeDB.Exec(`UPDATE devices SET revoked_at_ms = ? WHERE device_id = ? AND revoked_at_ms = 0`, nowMs, deviceID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// --- Idempotency Keys ---

func (s *Store) GetIdempotency(cmdID string) ([]byte, bool, error) {
	var raw []byte
	err := s.readDB.QueryRow(`SELECT response_bytes FROM idempotency_keys WHERE cmd_id = ?`, cmdID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return raw, true, nil
}

func (s *Store) SaveIdempotency(cmdID, sessionID, kind string, responseBytes []byte, nowMs int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.writeDB.Exec(`
		INSERT INTO idempotency_keys (cmd_id, session_id, kind, response_bytes, created_at_ms)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(cmd_id) DO NOTHING`,
		cmdID, sessionID, kind, responseBytes, nowMs,
	)
	return err
}

// PruneIdempotency retains unresolved create stages and completed recovery
// records while their cmd:<digest> parent still needs them.
func (s *Store) PruneIdempotency(olderThanMs int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.writeDB.Exec(`DELETE FROM idempotency_keys WHERE kind != 'cmd_pending' AND created_at_ms < ?
 AND NOT (kind='create' AND (
   CASE WHEN json_valid(CAST(response_bytes AS TEXT))
     THEN coalesce(json_extract(CAST(response_bytes AS TEXT), '$.status'), '') IN ('pending', 'created')
     ELSE 1 END
   OR EXISTS (
   SELECT 1 FROM idempotency_keys parent
   WHERE parent.cmd_id='cmd:' || substr(idempotency_keys.cmd_id, 8) AND parent.kind='cmd_pending'
 )))`, olderThanMs)
	return err
}

// --- Blobs & Blob Files ---

func (s *Store) PutBlob(b *Blob) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if b.CreatedAtMs == 0 {
		b.CreatedAtMs = time.Now().UnixMilli()
	}
	_, err := s.writeDB.Exec(`
		INSERT INTO blobs (blob_id, session_id, mime_type, size_bytes, data, created_at_ms)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(blob_id) DO UPDATE SET
			mime_type = excluded.mime_type,
			size_bytes = excluded.size_bytes,
			data = excluded.data`,
		b.BlobID, b.SessionID, b.MimeType, b.SizeBytes, b.Data, b.CreatedAtMs,
	)
	return err
}

func (s *Store) GetBlob(blobID string) (*Blob, error) {
	var b Blob
	err := s.readDB.QueryRow(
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

func (s *Store) PutBlobFile(rec *BlobFileRecord) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if rec.CreatedAtMs == 0 {
		rec.CreatedAtMs = time.Now().UnixMilli()
	}
	_, err := s.writeDB.Exec(`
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
	err := s.readDB.QueryRow(
		`SELECT blob_id, session_id, filename, mime_type, file_path, size_bytes, sha256_hex, created_at_ms
		 FROM blob_files WHERE blob_id = ?`,
		blobID,
	).Scan(&rec.BlobID, &rec.SessionID, &rec.Filename, &rec.MimeType, &rec.FilePath, &rec.SizeBytes, &rec.SHA256Hex, &rec.CreatedAtMs)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// --- Transcript Cursors ---

func (s *Store) GetTranscriptCursor(sessionID string) (*TranscriptCursor, error) {
	var c TranscriptCursor
	err := s.readDB.QueryRow(
		`SELECT session_id, path, forward_offset, oldest_offset, updated_at_ms
		 FROM transcript_cursors WHERE session_id = ?`,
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
	_, err := s.writeDB.Exec(`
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

func (s *Store) RemoveBlobFile(blobID string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.writeDB.Exec("DELETE FROM blob_files WHERE blob_id=?", blobID)
	return err
}
