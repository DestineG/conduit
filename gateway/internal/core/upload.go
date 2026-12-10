package core

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"

	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/google/uuid"
)

const (
	MaxUploadChunkBytes    = 256 * 1024 // 256 KiB per chunk (streamed straight to disk)
	MaxAttachmentsPerTurn  = 9
	InboxRetentionDuration = 7 * 24 * time.Hour
)

type activeUpload struct {
	mu           sync.Mutex
	uploadID     string
	sessionID    string
	filename     string
	mimeType     string
	totalSize    int64
	received     int64
	tempPath     string
	file         *os.File
	hasher       hash.Hash
	lastActiveAt time.Time
}

func defaultInboxDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(".conduit", "inbox")
	}
	return filepath.Join(home, ".conduit", "inbox")
}

// sanitizeAttachmentFilename strips any directory components and replaces unsafe characters.
func sanitizeAttachmentFilename(raw string) string {
	norm := strings.ReplaceAll(strings.TrimSpace(raw), `\`, "/")
	base := filepath.Base(norm)
	if base == "" || base == "." || base == "/" || base == ".." {
		return "attachment.bin"
	}
	var b strings.Builder
	b.Grow(len(base))
	for _, r := range base {
		switch {
		case r == '/' || r == '\\' || r == ':' || r == '*' || r == '?' || r == '"' || r == '<' || r == '>' || r == '|' || unicode.IsControl(r):
			b.WriteByte('_')
		default:
			b.WriteRune(r)
		}
	}
	out := strings.TrimSpace(b.String())
	if out == "" || out == "." || out == ".." {
		return "attachment.bin"
	}
	if len(out) > 120 {
		ext := filepath.Ext(out)
		stem := strings.TrimSuffix(out, ext)
		if len(stem) > 100 {
			stem = stem[:100]
		}
		out = stem + ext
	}
	return out
}

// CleanupOldInboxFiles removes uploaded attachments older than maxAge from inboxDir.
func CleanupOldInboxFiles(inboxDir string, maxAge time.Duration) {
	CleanupOldInboxFilesWithSkip(inboxDir, maxAge, nil)
}

func CleanupOldInboxFilesWithSkip(inboxDir string, maxAge time.Duration, skipPaths map[string]bool) {
	if inboxDir == "" {
		return
	}
	cutoff := time.Now().Add(-maxAge)
	var subDirs []string
	_ = filepath.WalkDir(inboxDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || path == inboxDir {
			return nil
		}
		if d.IsDir() {
			subDirs = append(subDirs, path)
			return nil
		}
		if skipPaths != nil && skipPaths[filepath.Clean(path)] {
			return nil
		}
		if info, sErr := d.Info(); sErr == nil && info.ModTime().Before(cutoff) {
			_ = os.Remove(path)
		}
		return nil
	})
	for i := len(subDirs) - 1; i >= 0; i-- {
		entries, err := os.ReadDir(subDirs[i])
		if err == nil && len(entries) == 0 {
			_ = os.Remove(subDirs[i])
		}
	}
}

// ensureGitInfoExclude idempotently adds ".conduit/" to <gitdir>/info/exclude
// without touching tracked .gitignore files.
func ensureGitInfoExclude(workspaceRoot string) {
	if strings.TrimSpace(workspaceRoot) == "" {
		return
	}
	cur := filepath.Clean(workspaceRoot)
	var gitDir string
	for {
		cand := filepath.Join(cur, ".git")
		info, err := os.Stat(cand)
		if err == nil {
			if info.IsDir() {
				gitDir = cand
			} else {
				if raw, rErr := os.ReadFile(cand); rErr == nil {
					line := strings.TrimSpace(string(raw))
					if strings.HasPrefix(strings.ToLower(line), "gitdir:") {
						target := strings.TrimSpace(line[len("gitdir:"):])
						if !filepath.IsAbs(target) {
							target = filepath.Join(cur, target)
						}
						gitDir = filepath.Clean(target)
					}
				}
			}
			break
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	if gitDir == "" {
		return
	}
	infoDir := filepath.Join(gitDir, "info")
	_ = os.MkdirAll(infoDir, 0o755)
	excludePath := filepath.Join(infoDir, "exclude")
	existing, _ := os.ReadFile(excludePath)
	for _, line := range strings.Split(string(existing), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == ".conduit" || trimmed == ".conduit/" {
			return
		}
	}
	f, err := os.OpenFile(excludePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	if len(existing) > 0 && existing[len(existing)-1] != '\n' {
		_, _ = f.WriteString("\n")
	}
	_, _ = f.WriteString(".conduit/\n")
}

// resolveInboxDirForSession prefers <WorkspaceRoot>/.conduit/inbox when the session
// has a valid non-broad workspace directory, falling back to ~/.conduit/inbox.
func (g *Gateway) resolveInboxDirForSession(sessionID string) (inboxDir, workspaceRoot string) {
	g.uploadMu.Lock()
	override := g.inboxRoot
	g.uploadMu.Unlock()
	if override != "" {
		return override, ""
	}
	if sessionID != "" && g.store != nil {
		if sess, err := g.store.GetSession(sessionID); err == nil && sess != nil && sess.Project != nil && strings.TrimSpace(sess.Project.WorkspaceRoot) != "" {
			if resolved, err := resolveRealPath(sess.Project.WorkspaceRoot); err == nil && !isUnsafeBroadRoot(resolved) {
				if info, sErr := os.Stat(resolved); sErr == nil && info.IsDir() {
					return filepath.Join(resolved, ".conduit", "inbox"), resolved
				}
			}
		}
	}
	return defaultInboxDir(), ""
}

func (g *Gateway) inboxDir() string {
	g.uploadMu.Lock()
	dir := g.inboxRoot
	g.uploadMu.Unlock()
	if dir != "" {
		return dir
	}
	return defaultInboxDir()
}

// SetInboxDir overrides the attachment inbox directory (used in tests).
func (g *Gateway) SetInboxDir(dir string) {
	g.uploadMu.Lock()
	g.inboxRoot = dir
	g.uploadMu.Unlock()
}

func (g *Gateway) closeActiveUploads() {
	g.uploadMu.Lock()
	uploads := g.uploads
	g.uploads = make(map[string]*activeUpload)
	g.uploadMu.Unlock()

	for _, up := range uploads {
		up.mu.Lock()
		if up.file != nil {
			_ = up.file.Close()
			up.file = nil
		}
		if up.tempPath != "" {
			_ = os.Remove(up.tempPath)
		}
		up.mu.Unlock()
	}
}

// ResolveAttachmentRef implements adapter.EventSink, converting a blob_id to a
// first-class AttachmentRef backed by blob_files_v2.
func (g *Gateway) ResolveAttachmentRef(blobID string) (*conduitv2.AttachmentRef, error) {
	rec, err := g.store.GetBlobFile(blobID)
	if err != nil {
		return nil, err
	}
	return &conduitv2.AttachmentRef{
		BlobId:    rec.BlobID,
		Filename:  rec.Filename,
		MimeType:  rec.MimeType,
		SizeBytes: rec.SizeBytes,
		Sha256Hex: rec.SHA256Hex,
		FilePath:  rec.FilePath,
		IsImage:   strings.HasPrefix(strings.ToLower(rec.MimeType), "image/"),
	}, nil
}

func (g *Gateway) handleUploadBlobChunk(cmdID string, req *conduitv2.UploadBlobChunkRequest) *conduitv2.CommandResult {
	if req == nil || strings.TrimSpace(req.UploadId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing upload_id")
	}
	if len(req.Data) > MaxUploadChunkBytes {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("chunk exceeds max size (%d bytes)", MaxUploadChunkBytes))
	}
	if req.TotalSizeBytes < 0 || req.Offset < 0 {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "negative size or offset")
	}

	// Reap stale uploads and look up / create the activeUpload under g.uploadMu,
	// but release g.uploadMu BEFORE performing disk I/O!
	g.uploadMu.Lock()
	if g.uploads == nil {
		g.uploads = make(map[string]*activeUpload)
	}
	var staleList []*activeUpload
	for id, stale := range g.uploads {
		if id == req.UploadId {
			continue
		}
		if time.Since(stale.lastActiveAt) > 10*time.Minute {
			staleList = append(staleList, stale)
			delete(g.uploads, id)
		}
	}
	up, exists := g.uploads[req.UploadId]
	g.uploadMu.Unlock()

	for _, stale := range staleList {
		stale.mu.Lock()
		if stale.file != nil {
			_ = stale.file.Close()
		}
		if stale.tempPath != "" {
			_ = os.Remove(stale.tempPath)
		}
		stale.mu.Unlock()
	}

	if !exists {
		if req.Offset != 0 {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "initial chunk must have offset=0")
		}
		safeName := sanitizeAttachmentFilename(req.Filename)
		mime := strings.TrimSpace(req.MimeType)
		if mime == "" {
			mime = "application/octet-stream"
		}
		targetInbox, wsRoot := g.resolveInboxDirForSession(req.SessionId)
		dayDir := filepath.Join(targetInbox, time.Now().Format("2006-01-02"))
		if err := os.MkdirAll(dayDir, 0o700); err != nil {
			wsRoot = ""
			dayDir = filepath.Join(defaultInboxDir(), time.Now().Format("2006-01-02"))
			if err2 := os.MkdirAll(dayDir, 0o700); err2 != nil {
				return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, fmt.Sprintf("create inbox dir: %v", err2))
			}
		}
		if wsRoot != "" {
			ensureGitInfoExclude(wsRoot)
		}
		tmpPath := filepath.Join(dayDir, ".tmp_"+uuid.NewString()[:8]+"_"+safeName)
		f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, fmt.Sprintf("create temp upload: %v", err))
		}
		newUp := &activeUpload{
			uploadID:     req.UploadId,
			sessionID:    req.SessionId,
			filename:     safeName,
			mimeType:     mime,
			totalSize:    req.TotalSizeBytes,
			tempPath:     tmpPath,
			file:         f,
			hasher:       sha256.New(),
			lastActiveAt: time.Now(),
		}
		g.uploadMu.Lock()
		if existing, raced := g.uploads[req.UploadId]; raced {
			g.uploadMu.Unlock()
			_ = f.Close()
			_ = os.Remove(tmpPath)
			up = existing
		} else {
			g.uploads[req.UploadId] = newUp
			g.uploadMu.Unlock()
			up = newUp
		}
	}

	// Lock only this single upload during disk I/O so other concurrent uploads proceed freely.
	up.mu.Lock()
	defer up.mu.Unlock()

	if req.Offset != up.received {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("unexpected offset %d (expected %d)", req.Offset, up.received))
	}

	if len(req.Data) > 0 {
		if _, err := up.file.Write(req.Data); err != nil {
			_ = up.file.Close()
			_ = os.Remove(up.tempPath)
			g.uploadMu.Lock()
			delete(g.uploads, req.UploadId)
			g.uploadMu.Unlock()
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, fmt.Sprintf("write chunk: %v", err))
		}
		_, _ = up.hasher.Write(req.Data)
		up.received += int64(len(req.Data))
	}
	up.lastActiveAt = time.Now()

	if !req.IsLast {
		return &conduitv2.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body: &conduitv2.CommandResult_UploadBlobChunk{
				UploadBlobChunk: &conduitv2.UploadBlobChunkResponse{
					UploadId:      req.UploadId,
					ReceivedBytes: up.received,
					Completed:     false,
				},
			},
		}
	}

	_ = up.file.Close()
	up.file = nil
	g.uploadMu.Lock()
	delete(g.uploads, req.UploadId)
	g.uploadMu.Unlock()

	shaHex := hex.EncodeToString(up.hasher.Sum(nil))
	blobID := "blob_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
	finalPath := filepath.Join(filepath.Dir(up.tempPath), shaHex[:8]+"_"+up.filename)
	if err := os.Rename(up.tempPath, finalPath); err != nil {
		_ = os.Remove(finalPath)
		if err2 := os.Rename(up.tempPath, finalPath); err2 != nil {
			_ = os.Remove(up.tempPath)
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, fmt.Sprintf("finalize upload: %v", err2))
		}
	}
	if absPath, err := filepath.Abs(finalPath); err == nil {
		finalPath = absPath
	}

	rec := &store.BlobFileRecord{
		BlobID:      blobID,
		SessionID:   up.sessionID,
		Filename:    up.filename,
		MimeType:    up.mimeType,
		FilePath:    finalPath,
		SizeBytes:   up.received,
		SHA256Hex:   shaHex,
		CreatedAtMs: time.Now().UnixMilli(),
	}
	if err := g.store.PutBlobFile(rec); err != nil {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, fmt.Sprintf("index blob file: %v", err))
	}

	attRef := &conduitv2.AttachmentRef{
		BlobId:    blobID,
		Filename:  up.filename,
		MimeType:  up.mimeType,
		SizeBytes: up.received,
		Sha256Hex: shaHex,
		FilePath:  finalPath,
		IsImage:   strings.HasPrefix(strings.ToLower(up.mimeType), "image/"),
	}

	return &conduitv2.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv2.CommandResult_UploadBlobChunk{
			UploadBlobChunk: &conduitv2.UploadBlobChunkResponse{
				UploadId:      req.UploadId,
				ReceivedBytes: up.received,
				Completed:     true,
				BlobId:        blobID,
				Sha256Hex:     shaHex,
				MimeType:      up.mimeType,
				SizeBytes:     up.received,
				Attachment:    attRef,
			},
		},
	}
}
