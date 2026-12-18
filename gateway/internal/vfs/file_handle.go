package vfs

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func baseFileBlobID(sessionID, resolved string) string {
	return "file_" + ids.HashString(sessionID+"|"+resolved)
}

func fileVersionTag(size, modTimeNano int64) string {
	return ids.HashString(fmt.Sprintf("%d|%d", size, modTimeNano))
}

func versionedFileBlobID(sessionID, resolved string, size, modTimeNano int64) string {
	return baseFileBlobID(sessionID, resolved) + ".v1." + fileVersionTag(size, modTimeNano)
}

var fileHandlePattern = regexp.MustCompile(`^(file_[0-9a-f]{24})(?:\.v1\.([0-9a-f]{24}))?$`)

func parseFileBlobID(raw string) (base string, ver string, versioned bool, ok bool) {
	parts := fileHandlePattern.FindStringSubmatch(raw)
	if parts == nil {
		return "", "", false, false
	}
	return parts[1], parts[2], parts[2] != "", true
}

// Only the wire handle changes across edits. Legacy clients can still use the stable key.
func (s *Service) registerPreparedFile(sessionID, resolved string, info os.FileInfo, mimeType string) (wireBlobID string, err error) {
	err = s.st.PutBlobFile(&store.BlobFileRecord{
		BlobID:      baseFileBlobID(sessionID, resolved),
		SessionID:   sessionID,
		Filename:    filepath.Base(resolved),
		MimeType:    mimeType,
		FilePath:    resolved,
		SizeBytes:   info.Size(),
		CreatedAtMs: time.Now().UnixMilli(),
	})
	if err != nil {
		return "", err
	}
	return versionedFileBlobID(sessionID, resolved, info.Size(), info.ModTime().UnixNano()), nil
}
