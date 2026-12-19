package vfs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

type uploadKey struct{ device, session, id string }
type uploadState struct {
	mu                          sync.Mutex
	generation                  string
	updated                     time.Time
	filename, mimeType, tmpPath string
	totalBytes, received        int64
}

const reclaimIdle = 2 * time.Minute

// UploadIdleTTL is the inactivity period before staged uploads expire.
const UploadIdleTTL = 30 * time.Minute
const stagingLimit = 1 << 30

func stagingLost(message string) *model.DomainError {
	return &model.DomainError{
		Code: model.ErrorCodeConflict, Message: message, PreEffect: true,
		DetailJSON: `{"reason":"upload_staging_lost"}`,
	}
}

// Reserve declared bytes under a short registry lock. Never wait for a
// chunk's disk operations while holding the registry lock.
func (s *Service) acquire(key uploadKey, generation string, offset, total int64) (*uploadState, error) {
	s.uploadMu.Lock()
	st := s.uploads[key]
	if st == nil {
		var reclaimed *uploadState
		defer func() {
			s.uploadMu.Unlock()
			if reclaimed != nil {
				s.removePart(reclaimed)
				reclaimed.mu.Unlock()
			}
		}()
		if offset != 0 {
			return nil, stagingLost("upload not started")
		}
		if s.incomplete[key.device] >= 2 {
			if oldKey, old := s.oldestIdleLocked(key.device, time.Now()); old != nil {
				if s.reserved-old.totalBytes+total <= stagingLimit {
					s.unreserveLocked(oldKey, old)
					reclaimed = old
				} else {
					old.mu.Unlock()
				}
			}
		}
		if s.incomplete[key.device] >= 2 || s.reserved+total > stagingLimit {
			return nil, model.NewError(model.ErrorCodeRateLimited, "staging capacity reached")
		}
		st = &uploadState{generation: generation, totalBytes: total, updated: time.Now()}
		st.mu.Lock()
		s.reserved += total
		s.incomplete[key.device]++
		s.uploads[key] = st
		return st, nil
	}
	s.uploadMu.Unlock()
	st.mu.Lock()
	s.uploadMu.Lock()
	current := s.uploads[key] == st
	s.uploadMu.Unlock()
	if !current {
		st.mu.Unlock()
		return nil, stagingLost("upload expired")
	}
	return st, nil
}

// Caller holds uploadMu. Keep the selected state locked until removal.
func (s *Service) oldestIdleLocked(device string, now time.Time) (uploadKey, *uploadState) {
	var selected uploadKey
	var oldest *uploadState
	for key, st := range s.uploads {
		if key.device != device || !st.mu.TryLock() {
			continue
		}
		if now.Sub(st.updated) < reclaimIdle || (oldest != nil && !st.updated.Before(oldest.updated)) {
			st.mu.Unlock()
			continue
		}
		if oldest != nil {
			oldest.mu.Unlock()
		}
		selected, oldest = key, st
	}
	return selected, oldest
}

func (s *Service) removePart(st *uploadState) {
	if st.tmpPath != "" && s.controlledDirectory(filepath.Dir(st.tmpPath)) {
		_ = os.Remove(st.tmpPath)
	}
}

func (s *Service) release(key uploadKey, st *uploadState) {
	s.removePart(st)
	s.uploadMu.Lock()
	defer s.uploadMu.Unlock()
	s.unreserveLocked(key, st)
}

func (s *Service) unreserveLocked(key uploadKey, st *uploadState) {
	delete(s.uploads, key)
	s.reserved -= st.totalBytes
	s.incomplete[key.device]--
	if s.incomplete[key.device] == 0 {
		delete(s.incomplete, key.device)
	}
}

// scanParts runs before admission. A restart loses in-memory bindings, so
// recent orphans remain charged against the budget until they expire.
func (s *Service) scanParts() {
	dirs, _ := os.ReadDir(s.inboxDir)
	for _, dir := range dirs {
		path := filepath.Join(s.inboxDir, dir.Name())
		if !dir.IsDir() || !s.controlledDirectory(path) {
			continue
		}
		files, _ := os.ReadDir(path)
		for _, f := range files {
			if !strings.HasSuffix(f.Name(), ".part") || !strings.HasPrefix(f.Name(), "upload-") {
				continue
			}
			if info, err := f.Info(); err == nil && info.Mode().IsRegular() {
				s.orphans[filepath.Join(path, f.Name())] = info
				s.reserved += info.Size()
			}
		}
	}
	s.CleanupUploads(time.Now())
}

func (s *Service) CleanupUploads(now time.Time) {
	s.uploadMu.Lock()
	expired := make(map[uploadKey]*uploadState)
	for key, st := range s.uploads {
		if st.mu.TryLock() {
			if now.Sub(st.updated) >= UploadIdleTTL {
				expired[key] = st
			} else {
				st.mu.Unlock()
			}
		}
	}
	for path, info := range s.orphans {
		if now.Sub(info.ModTime()) >= UploadIdleTTL && s.controlledDirectory(filepath.Dir(path)) {
			if err := os.Remove(path); err == nil || os.IsNotExist(err) {
				delete(s.orphans, path)
				s.reserved -= info.Size()
			}
		}
	}
	s.uploadMu.Unlock()
	for key, st := range expired {
		s.release(key, st)
		st.mu.Unlock()
	}
}

type UploadChunkResult struct {
	UploadID      string
	ReceivedBytes int64
	Completed     bool
	BlobID        string
	SHA256Hex     string
	MimeType      string
	SizeBytes     int64
	Attachment    *model.AttachmentRef
}

func (s *Service) UploadBlobChunk(uploadID, sessionID, filename, mimeType string, totalSize, offset int64, data []byte, isLast bool) (*UploadChunkResult, error) {
	return s.UploadForDevice("", "", uploadID, sessionID, filename, mimeType, totalSize, offset, data, isLast, nil)
}

func (s *Service) UploadForDevice(device, generation, uploadID, sessionID, filename, mimeType string, totalSize, offset int64, data []byte, isLast bool, authorize func() error) (*UploadChunkResult, error) {
	if strings.TrimSpace(sessionID) == "" {
		return nil, model.NewError(model.ErrorCodeInvalidArgument, "upload requires a session")
	}
	if uploadID == "" {
		uploadID = ids.NewPrefixed("upl")
	}
	nbytes := int64(len(data))
	if offset < 0 || totalSize < 0 || totalSize > MaxUploadSizeBytes || offset > totalSize || nbytes > DefaultChunkBytes || nbytes > totalSize-offset || isLast != (offset+nbytes == totalSize) || nbytes == 0 && !isLast {
		return nil, model.NewError(model.ErrorCodeInvalidArgument, "invalid upload offset, size or final flag")
	}
	safeName := filepath.Base(strings.TrimSpace(filename))
	if safeName == "" || safeName == "." || safeName == ".." {
		safeName = "attachment.bin"
	}
	if strings.ContainsAny(safeName, "/\\:") || IsSensitivePath(safeName) {
		return nil, model.NewError(model.ErrorCodeForbidden, "invalid attachment name")
	}
	sessDir := s.uploadDir(sessionID)
	if err := os.MkdirAll(sessDir, 0o700); err != nil {
		return nil, err
	}

	if !s.controlledDirectory(sessDir) {
		return nil, model.NewError(model.ErrorCodeForbidden, "invalid inbox directory")
	}
	key := uploadKey{device, sessionID, uploadID}
	st, err := s.acquire(key, generation, offset, totalSize)
	if err != nil {
		return nil, err
	}
	defer st.mu.Unlock()
	if offset > st.received || (offset < st.received && offset+nbytes > st.received) || totalSize != st.totalBytes || st.generation != generation {
		return nil, stagingLost("inconsistent upload binding or offset")
	}
	// Validation errors above leave the previous position intact. I/O or
	// authorization failures below abort the entire staging reservation.
	keep := false
	defer func() {
		if !keep {
			s.release(key, st)
		}
	}()
	if st.tmpPath == "" {
		tmp, err := os.CreateTemp(sessDir, "upload-*.part")
		if err != nil {
			return nil, err
		}
		st.tmpPath = tmp.Name()
		st.filename = safeName
		st.mimeType = mimeType
		if err = tmp.Close(); err != nil {
			return nil, err
		}
	}
	info, err := os.Lstat(st.tmpPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() != st.received {
		return nil, model.NewError(model.ErrorCodeConflict, "staged file changed")
	}
	if offset < st.received {
		f, err := os.Open(st.tmpPath)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		prior := make([]byte, len(data))
		if _, err = f.ReadAt(prior, offset); err != nil {
			return nil, err
		}
		keep = true
		if !bytes.Equal(prior, data) {
			return nil, model.NewError(model.ErrorCodeConflict, "chunk differs from staged data")
		}
		st.updated = time.Now()
		return &UploadChunkResult{UploadID: uploadID, ReceivedBytes: st.received}, nil
	}
	f, err := os.OpenFile(st.tmpPath, os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		_ = f.Close()
		return nil, err
	}
	n, err := f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if n != len(data) {
		return nil, io.ErrShortWrite
	}
	st.received += int64(n)
	recv := st.received
	if !isLast {
		keep = true
		st.updated = time.Now()
		return &UploadChunkResult{
			UploadID:      uploadID,
			ReceivedBytes: recv,
			Completed:     false,
		}, nil
	}

	// #375 P0-B: Stream SHA256 without loading up to 100 MiB into RAM, then os.Rename atomically!
	rf, err := os.Open(st.tmpPath)
	if err != nil {
		return nil, err
	}
	hasher := sha256.New()
	writtenSize, copyErr := io.Copy(hasher, rf)
	_ = rf.Close()
	if copyErr != nil {
		return nil, copyErr
	}
	if writtenSize != totalSize || writtenSize != recv {
		return nil, model.NewError(model.ErrorCodeConflict, "staged size mismatch")
	}
	if authorize != nil {
		if err := authorize(); err != nil {
			return nil, err
		}
	}
	shaHex := hex.EncodeToString(hasher.Sum(nil))
	blobID := ids.NewPrefixed("att")
	finalPath := filepath.Join(sessDir, blobID+"_"+st.filename)
	if err := os.Rename(st.tmpPath, finalPath); err != nil {
		return nil, err
	}
	st.tmpPath = finalPath

	mt := st.mimeType
	if mt == "" {
		mt = detectMime(finalPath)
	}
	isImg := strings.HasPrefix(mt, "image/")
	if err := s.st.PutBlobFile(&store.BlobFileRecord{
		BlobID:      blobID,
		SessionID:   sessionID,
		Filename:    st.filename,
		MimeType:    mt,
		FilePath:    finalPath,
		SizeBytes:   writtenSize,
		SHA256Hex:   shaHex,
		CreatedAtMs: time.Now().UnixMilli(),
	}); err != nil {
		return nil, err
	}

	st.tmpPath = ""
	if authorize != nil {
		if err := authorize(); err != nil {
			_ = s.st.RemoveBlobFile(blobID)
			_ = os.Remove(finalPath)
			return nil, err
		}
	}
	att := &model.AttachmentRef{
		BlobID:    blobID,
		Filename:  st.filename,
		MimeType:  mt,
		SizeBytes: writtenSize,
		SHA256Hex: shaHex,
		FilePath:  finalPath,
		IsImage:   isImg,
	}
	return &UploadChunkResult{
		UploadID:      uploadID,
		ReceivedBytes: writtenSize,
		Completed:     true,
		BlobID:        blobID,
		SHA256Hex:     shaHex,
		MimeType:      mt,
		SizeBytes:     writtenSize,
		Attachment:    att,
	}, nil
}
