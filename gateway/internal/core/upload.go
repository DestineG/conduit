package core

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	conduitv1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v1"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/google/uuid"
)

const (
	MaxUploadChunkBytes    = 256 * 1024 // 256 KiB per chunk (streamed straight to disk)
	MaxAttachmentsPerTurn  = 9
	InboxRetentionDuration = 7 * 24 * time.Hour
)

type activeUpload struct {
	uploadID   string
	sessionID  string
	filename   string
	mimeType   string
	totalSize  int64
	received   int64
	tempPath   string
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
	// Normalize Windows/Unix separators before filepath.Base.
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

// CleanupOldInboxFiles removes uploaded attachments older than maxAge from inboxDir,
// skipping any paths still referenced by queued_messages and pruning empty date subdirs.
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
	// Prune empty date subdirectories (deepest first).
	for i := len(subDirs) - 1; i >= 0; i-- {
		entries, err := os.ReadDir(subDirs[i])
		if err == nil && len(entries) == 0 {
			_ = os.Remove(subDirs[i])
		}
	}
}

// ensureGitInfoExclude idempotently adds ".conduit/" to <gitdir>/info/exclude
// (supporting both standard .git/ directories and worktree/submodule .git pointer files)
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
				// Git worktree / submodule pointer file: "gitdir: <path>"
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

// resolveInboxDirForSessionLocked prefers <WorkspaceRoot>/.conduit/inbox when the session
// has a valid non-broad workspace directory, falling back to ~/.conduit/inbox.
func (g *Gateway) resolveInboxDirForSessionLocked(sessionID string) (inboxDir, workspaceRoot string) {
	if g.inboxRoot != "" {
		return g.inboxRoot, ""
	}
	if sessionID != "" && g.store != nil {
		if sess, err := g.store.GetSession(sessionID); err == nil && sess != nil && strings.TrimSpace(sess.WorkspaceRoot) != "" {
			if resolved, err := resolveRealPath(sess.WorkspaceRoot); err == nil && !isUnsafeBroadRoot(resolved) {
				if info, sErr := os.Stat(resolved); sErr == nil && info.IsDir() {
					return filepath.Join(resolved, ".conduit", "inbox"), resolved
				}
			}
		}
	}
	return defaultInboxDir(), ""
}

func (g *Gateway) inboxDirLocked() string {
	if g.inboxRoot != "" {
		return g.inboxRoot
	}
	return defaultInboxDir()
}

func (g *Gateway) inboxDir() string {
	g.uploadMu.Lock()
	dir := g.inboxDirLocked()
	g.uploadMu.Unlock()
	return dir
}

// SetInboxDir overrides the attachment inbox directory (used in tests).
func (g *Gateway) SetInboxDir(dir string) {
	g.uploadMu.Lock()
	g.inboxRoot = dir
	g.uploadMu.Unlock()
}

// ResolveBlobFile implements adapter.EventSink.
func (g *Gateway) ResolveBlobFile(blobID string) (filePath, filename, mimeType string, err error) {
	rec, err := g.store.GetBlobFile(blobID)
	if err != nil {
		return "", "", "", err
	}
	return rec.FilePath, rec.Filename, rec.MimeType, nil
}

func (g *Gateway) handleUploadBlobChunk(cmdID string, req *conduitv1.UploadBlobChunkRequest) *conduitv1.CommandResult {
	if req == nil || strings.TrimSpace(req.UploadId) == "" {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing upload_id")
	}
	if len(req.Data) > MaxUploadChunkBytes {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("chunk exceeds max size (%d bytes)", MaxUploadChunkBytes))
	}
	if req.TotalSizeBytes < 0 || req.Offset < 0 {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "negative size or offset")
	}

	g.uploadMu.Lock()
	defer g.uploadMu.Unlock()

	if g.uploads == nil {
		g.uploads = make(map[string]*activeUpload)
	}
	// Reap abandoned partial uploads (>10m idle) to prevent FD and temp-file leaks.
	for id, stale := range g.uploads {
		if id == req.UploadId {
			continue
		}
		if time.Since(stale.lastActiveAt) > 10*time.Minute {
			if stale.file != nil {
				_ = stale.file.Close()
			}
			if stale.tempPath != "" {
				_ = os.Remove(stale.tempPath)
			}
			delete(g.uploads, id)
		}
	}
	up, exists := g.uploads[req.UploadId]
	if !exists {
		if req.Offset != 0 {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "initial chunk must have offset=0")
		}
		safeName := sanitizeAttachmentFilename(req.Filename)
		mime := strings.TrimSpace(req.MimeType)
		if mime == "" {
			mime = "application/octet-stream"
		}
		targetInbox, wsRoot := g.resolveInboxDirForSessionLocked(req.SessionId)
		dayDir := filepath.Join(targetInbox, time.Now().Format("2006-01-02"))
		if err := os.MkdirAll(dayDir, 0o700); err != nil {
			// Fallback to default ~/.conduit/inbox if workspace is not writable.
			wsRoot = ""
			dayDir = filepath.Join(defaultInboxDir(), time.Now().Format("2006-01-02"))
			if err2 := os.MkdirAll(dayDir, 0o700); err2 != nil {
				return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, fmt.Sprintf("create inbox dir: %v", err2))
			}
		}
		if wsRoot != "" {
			ensureGitInfoExclude(wsRoot)
		}
		tmpPath := filepath.Join(dayDir, ".tmp_"+uuid.NewString()[:8]+"_"+safeName)
		f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, fmt.Sprintf("create temp upload: %v", err))
		}
		up = &activeUpload{
			uploadID:  req.UploadId,
			sessionID: req.SessionId,
			filename:  safeName,
			mimeType:  mime,
			totalSize: req.TotalSizeBytes,
			tempPath:  tmpPath,
			file:         f,
			hasher:       sha256.New(),
			lastActiveAt: time.Now(),
		}
		g.uploads[req.UploadId] = up
	}

	if req.Offset != up.received {
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("unexpected offset %d (expected %d)", req.Offset, up.received))
	}

	if len(req.Data) > 0 {
		if _, err := up.file.Write(req.Data); err != nil {
			_ = up.file.Close()
			_ = os.Remove(up.tempPath)
			delete(g.uploads, req.UploadId)
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, fmt.Sprintf("write chunk: %v", err))
		}
		_, _ = up.hasher.Write(req.Data)
		up.received += int64(len(req.Data))
	}
	up.lastActiveAt = time.Now()

	if !req.IsLast {
		return &conduitv1.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body: &conduitv1.CommandResult_UploadBlobChunk{
				UploadBlobChunk: &conduitv1.UploadBlobChunkResponse{
					UploadId:      req.UploadId,
					ReceivedBytes: up.received,
					Completed:     false,
				},
			},
		}
	}

	// Finalize upload: close temp file, rename to <blob8>_<safeName>, index in SQLite blob_files.
	_ = up.file.Close()
	delete(g.uploads, req.UploadId)

	shaHex := hex.EncodeToString(up.hasher.Sum(nil))
	blobID := "blob_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
	finalPath := filepath.Join(filepath.Dir(up.tempPath), shaHex[:8]+"_"+up.filename)
	if err := os.Rename(up.tempPath, finalPath); err != nil {
		// On Windows if target already exists (identical content + name), replace cleanly.
		_ = os.Remove(finalPath)
		if err2 := os.Rename(up.tempPath, finalPath); err2 != nil {
			_ = os.Remove(up.tempPath)
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, fmt.Sprintf("finalize upload: %v", err2))
		}
	}
	absPath, err := filepath.Abs(finalPath)
	if err == nil {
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
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, fmt.Sprintf("index blob file: %v", err))
	}

	return &conduitv1.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv1.CommandResult_UploadBlobChunk{
			UploadBlobChunk: &conduitv1.UploadBlobChunkResponse{
				UploadId:      req.UploadId,
				ReceivedBytes: up.received,
				Completed:     true,
				BlobId:        blobID,
				Sha256Hex:     shaHex,
				MimeType:      up.mimeType,
				SizeBytes:     up.received,
			},
		},
	}
}
