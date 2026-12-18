package vfs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/fsx"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

const (
	MaxPreviewBytes      = 512 * 1024 // 512 KiB (#375 P0-B)
	MaxThumbnailRawBytes = 2 * 1024 * 1024
	DefaultChunkBytes    = 256 * 1024
	MaxUploadSizeBytes   = 100 * 1024 * 1024
)

type uploadState struct {
	sessionID  string
	filename   string
	mimeType   string
	tmpPath    string
	totalBytes int64
	received   int64
}

// Service implements zero-trust multi-root file preview, sensitive-file blacklisting,
// chunked reads, raw-byte image thumbnails, and bounded streaming attachment uploads.
type Service struct {
	st         *store.Store
	inboxDir   string
	extraRoots []string

	mu       sync.Mutex
	uploadMu sync.Mutex
	uploads  map[string]*uploadState
}

func NewService(st *store.Store, dataDir string) *Service {
	if dataDir == "" {
		dataDir = fsx.DefaultConduitDir()
	}
	return &Service{
		st:       st,
		inboxDir: filepath.Join(dataDir, "inbox"),
		uploads:  make(map[string]*uploadState),
	}
}

// SetExtraRoots configures optional operator-supplied extra authorized root directories
// (e.g. from -extra-roots or CONDUIT_EXTRA_ROOTS; default empty). Still subject to IsSensitivePath.
func (s *Service) SetExtraRoots(roots []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.extraRoots = nil
	for _, r := range roots {
		r = strings.TrimSpace(r)
		if r != "" && isFilesystemRootCandidate(r) {
			s.extraRoots = append(s.extraRoots, r)
		}
	}
}

func (s *Service) ExtraRoots() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.extraRoots...)
}

func (s *Service) InboxDir() string { return s.inboxDir }

type PreparedFile struct {
	Name         string
	ResolvedPath string
	SizeBytes    int64
	MimeType     string
	IsText       bool
	IsImage      bool
	CanPreview   bool
	BlobID       string
	PreviewText  string
}

func (s *Service) PrepareFileAccess(sessionID, rawPath, wsRoot string, authRoots []string, allowedFiles []string) (*PreparedFile, error) {
	resolved, err := s.ResolveAuthorizedPath(sessionID, rawPath, wsRoot, authRoots, allowedFiles)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(resolved)
	if err != nil || info.IsDir() {
		return nil, model.NewError(model.ErrorCodeNotFound, "file not found")
	}

	mimeType := detectMime(resolved)
	isImg := strings.HasPrefix(mimeType, "image/")
	isTxt := isTextMime(mimeType)
	blobID, err := s.registerPreparedFile(sessionID, resolved, info, mimeType)
	if err != nil {
		return nil, err
	}

	var preview string
	if isTxt {
		if f, err := os.Open(resolved); err == nil {
			buf := make([]byte, MaxPreviewBytes)
			n, _ := f.Read(buf)
			_ = f.Close()
			preview = previewText(buf[:n])
		}
	}

	return &PreparedFile{
		Name:         filepath.Base(resolved),
		ResolvedPath: resolved,
		SizeBytes:    info.Size(),
		MimeType:     mimeType,
		IsText:       isTxt,
		IsImage:      isImg,
		CanPreview:   isTxt || isImg,
		BlobID:       blobID,
		PreviewText:  preview,
	}, nil
}

func previewText(raw []byte) string {
	// Drop only an incomplete rune at the cutoff. Malformed bytes elsewhere
	// must still be represented in the protobuf string.
	if len(raw) == MaxPreviewBytes {
		for i := len(raw) - 1; i > len(raw)-utf8.UTFMax; i-- {
			if utf8.RuneStart(raw[i]) {
				if !utf8.FullRune(raw[i:]) {
					raw = raw[:i]
				}
				break
			}
		}
	}
	return strings.ToValidUTF8(string(raw), "\uFFFD")
}

type FileChunk struct {
	ResolvedPath string
	MimeType     string
	Data         []byte
	TotalSize    uint64
	NextOffset   uint64
	EOF          bool
}

func (s *Service) ReadFileChunk(sessionID, rawPath, wsRoot string, authRoots []string, allowedFiles []string, offset uint64, maxBytes uint32) (*FileChunk, error) {
	resolved, err := s.ResolveAuthorizedPath(sessionID, rawPath, wsRoot, authRoots, allowedFiles)
	if err != nil {
		return nil, err
	}
	return readLocalChunk(resolved, detectMime(resolved), offset, maxBytes, "", nil)
}

func (s *Service) FetchBlob(sessionID, blobID string, offset uint64, maxBytes uint32) (mimeType string, data []byte, total uint64, next uint64, eof bool, err error) {
	if maxBytes == 0 {
		maxBytes = DefaultChunkBytes
	}
	if b, bErr := s.st.GetBlob(blobID); bErr == nil {
		if sessionID == "" || b.SessionID != sessionID {
			return "", nil, 0, 0, true, model.NewError(model.ErrorCodeForbidden, "blob belongs to a different session")
		}
		total = uint64(len(b.Data))
		if offset >= total {
			return b.MimeType, nil, total, total, true, nil
		}
		end := offset + uint64(maxBytes)
		if end > total {
			end = total
		}
		return b.MimeType, b.Data[offset:end], total, end, end >= total, nil
	} else if !errors.Is(bErr, store.ErrNotFound) {
		return "", nil, 0, 0, true, bErr
	}
	base, ver := blobID, ""
	if strings.HasPrefix(blobID, "file_") {
		var ok bool
		base, ver, _, ok = parseFileBlobID(blobID)
		if !ok {
			return "", nil, 0, 0, true, model.NewError(model.ErrorCodeForbidden, "invalid file handle")
		}
	}
	if bf, fErr := s.st.GetBlobFile(base); fErr == nil {
		if sessionID == "" || bf.SessionID != sessionID {
			return "", nil, 0, 0, true, model.NewError(model.ErrorCodeForbidden, "blob belongs to a different session")
		}
		if strings.HasPrefix(blobID, "att_") {
			if err := s.validateUpload(sessionID, bf); err != nil {
				return "", nil, 0, 0, true, err
			}
		} else if base != baseFileBlobID(sessionID, bf.FilePath) {
			return "", nil, 0, 0, true, model.NewError(model.ErrorCodeForbidden, "invalid file reference")
		}
		if IsSensitivePath(bf.FilePath) {
			return "", nil, 0, 0, true, model.NewError(model.ErrorCodeForbidden, "access to sensitive file is blocked")
		}
		ch, err := readBlobChunk(bf, offset, maxBytes, ver)
		if err != nil {
			return "", nil, 0, 0, true, err
		}
		return ch.MimeType, ch.Data, ch.TotalSize, ch.NextOffset, ch.EOF, nil
	} else if !errors.Is(fErr, store.ErrNotFound) {
		return "", nil, 0, 0, true, fErr
	}
	return "", nil, 0, 0, true, model.NewError(model.ErrorCodeNotFound, "blob not found: "+blobID)
}

func readBlobChunk(bf *store.BlobFileRecord, offset uint64, maxBytes uint32, ver string) (*FileChunk, error) {
	linfo, err := os.Lstat(bf.FilePath)
	if err != nil {
		return nil, model.NewError(model.ErrorCodeNotFound, "file not found")
	}
	// SameFile loads the Windows file ID lazily. Capture it before opening.
	if linfo.Mode()&os.ModeSymlink != 0 || !linfo.Mode().IsRegular() || !os.SameFile(linfo, linfo) {
		return nil, model.NewError(model.ErrorCodeForbidden, "invalid blob file")
	}
	realPath, err := filepath.EvalSymlinks(bf.FilePath)
	if err != nil || IsSensitivePath(realPath) {
		return nil, model.NewError(model.ErrorCodeForbidden, "invalid blob target")
	}
	// Uploads have their own controlled directory check and may use an aliased inbox.
	if strings.HasPrefix(bf.BlobID, "file_") && !sameLocalPath(realPath, bf.FilePath) {
		return nil, model.NewError(model.ErrorCodeForbidden, "file target changed")
	}
	return readLocalChunk(realPath, bf.MimeType, offset, maxBytes, ver, linfo)
}

func readLocalChunk(path, mimeType string, offset uint64, maxBytes uint32, ver string, expected os.FileInfo) (*FileChunk, error) {
	if maxBytes == 0 {
		maxBytes = DefaultChunkBytes
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, model.NewError(model.ErrorCodeNotFound, "file not found")
	}
	defer f.Close()
	return readOpenChunk(f, path, mimeType, offset, maxBytes, ver, expected)
}

type chunkFile interface {
	io.ReaderAt
	Stat() (os.FileInfo, error)
}

// An empty version denotes a legacy handle, upload or direct path read.
func readOpenChunk(f chunkFile, path, mimeType string, offset uint64, maxBytes uint32, ver string, expected os.FileInfo) (*FileChunk, error) {
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || (expected != nil && !os.SameFile(expected, info)) {
		return nil, model.NewError(model.ErrorCodeForbidden, "unexpected file identity or type")
	}
	if ver != "" && fileVersionTag(info.Size(), info.ModTime().UnixNano()) != ver {
		return nil, model.NewError(model.ErrorCodeConflict, "文件已更新，请重新下载")
	}
	total := uint64(info.Size())
	if offset >= total {
		return &FileChunk{ResolvedPath: path, MimeType: mimeType, TotalSize: total, NextOffset: total, EOF: true}, nil
	}
	buf := make([]byte, min(uint64(maxBytes), total-offset))
	n, rErr := f.ReadAt(buf, int64(offset))
	if ver != "" {
		postInfo, err := f.Stat()
		if err != nil {
			return nil, err
		}
		if fileVersionTag(postInfo.Size(), postInfo.ModTime().UnixNano()) != ver {
			return nil, model.NewError(model.ErrorCodeConflict, "文件已更新，请重新下载")
		}
	}
	if rErr != nil && rErr != io.EOF {
		return nil, rErr
	}
	next := offset + uint64(n)
	return &FileChunk{
		ResolvedPath: path,
		MimeType:     mimeType,
		Data:         buf[:n],
		TotalSize:    total,
		NextOffset:   next,
		EOF:          next >= total,
	}, nil
}

// GetImageThumbnail returns raw binary thumbnail bytes (downscaled nearest-neighbor, zero Base64 bloat).
// For undecodable large files, returns fallback_blob_id instead of reading unbounded bytes into RAM (#375 P0-B).
func (s *Service) GetImageThumbnail(sessionID, rawPath, wsRoot string, authRoots []string, allowedFiles []string, maxDim int) (mimeType string, data []byte, w, h int, fallbackBlobID string, err error) {
	resolved, err := s.ResolveAuthorizedPath(sessionID, rawPath, wsRoot, authRoots, allowedFiles)
	if err != nil {
		return "", nil, 0, 0, "", err
	}
	if maxDim <= 0 {
		maxDim = 320
	}
	info, err := os.Stat(resolved)
	if err != nil || info.IsDir() {
		return "", nil, 0, 0, "", model.NewError(model.ErrorCodeNotFound, "image not found")
	}
	f, err := os.Open(resolved)
	if err != nil {
		return "", nil, 0, 0, "", model.NewError(model.ErrorCodeNotFound, "image not found")
	}
	defer f.Close()

	img, format, decErr := image.Decode(f)
	if decErr != nil {
		mt := detectMime(resolved)
		blobID, err := s.registerPreparedFile(sessionID, resolved, info, mt)
		if err != nil {
			return "", nil, 0, 0, "", err
		}
		if info.Size() <= MaxThumbnailRawBytes {
			raw, _ := os.ReadFile(resolved)
			return mt, raw, 0, 0, blobID, nil
		}
		return mt, nil, 0, 0, blobID, nil
	}
	bounds := img.Bounds()
	ow, oh := bounds.Dx(), bounds.Dy()
	nw, nh := ow, oh
	if ow > maxDim || oh > maxDim {
		if ow >= oh {
			nw = maxDim
			nh = max(1, oh*maxDim/ow)
		} else {
			nh = maxDim
			nw = max(1, ow*maxDim/oh)
		}
		dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
		for y := 0; y < nh; y++ {
			sy := bounds.Min.Y + y*oh/nh
			for x := 0; x < nw; x++ {
				sx := bounds.Min.X + x*ow/nw
				dst.Set(x, y, img.At(sx, sy))
			}
		}
		img = dst
	}
	var out bytes.Buffer
	if format == "png" {
		_ = png.Encode(&out, img)
		return "image/png", out.Bytes(), nw, nh, "", nil
	}
	_ = jpeg.Encode(&out, img, &jpeg.Options{Quality: 80})
	return "image/jpeg", out.Bytes(), nw, nh, "", nil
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
	if strings.TrimSpace(sessionID) == "" {
		return nil, model.NewError(model.ErrorCodeInvalidArgument, "upload requires a session")
	}
	s.uploadMu.Lock()
	defer s.uploadMu.Unlock()
	if uploadID == "" {
		uploadID = ids.NewPrefixed("upl")
	}
	if offset < 0 || totalSize < 0 || totalSize > MaxUploadSizeBytes || offset > MaxUploadSizeBytes-int64(len(data)) {
		return nil, model.NewError(model.ErrorCodeInvalidArgument, "upload offset or size out of bounds")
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
	st, ok := s.uploads[uploadID]
	if !ok {
		if offset != 0 {
			return nil, model.NewError(model.ErrorCodeConflict, "upload not started")
		}
		tmp, err := os.CreateTemp(sessDir, "upload-*.part")
		if err != nil {
			return nil, err
		}
		_ = tmp.Close()
		st = &uploadState{
			sessionID:  sessionID,
			filename:   safeName,
			mimeType:   mimeType,
			tmpPath:    tmp.Name(),
			totalBytes: totalSize,
		}
		s.uploads[uploadID] = st
	}
	if st.sessionID != sessionID {
		return nil, model.NewError(model.ErrorCodeForbidden, "upload belongs to a different session")
	}
	if offset != st.received || totalSize != st.totalBytes || (totalSize > 0 && (offset+int64(len(data)) > totalSize || (isLast && offset+int64(len(data)) != totalSize))) {
		return nil, model.NewError(model.ErrorCodeConflict, "inconsistent upload size or offset")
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
	_ = f.Close()
	if err != nil {
		return nil, err
	}

	if offset+int64(n) > st.received {
		st.received = offset + int64(n)
	}
	recv := st.received

	if !isLast {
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
	shaHex := hex.EncodeToString(hasher.Sum(nil))
	blobID := ids.NewPrefixed("att")
	finalPath := filepath.Join(sessDir, blobID+"_"+st.filename)
	if err := os.Rename(st.tmpPath, finalPath); err != nil {
		return nil, err
	}
	delete(s.uploads, uploadID)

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
		_ = os.Remove(finalPath)
		return nil, err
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

func detectMime(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".apk":
		return "application/vnd.android.package-archive"
	case ".pdf":
		return "application/pdf"
	case ".zip":
		return "application/zip"
	case ".csv":
		return "text/csv"
	case ".svg":
		return "image/svg+xml"
	case ".gif":
		return "image/gif"
	case ".json":
		return "application/json"
	case ".txt", ".log":
		return "text/plain"
	case ".md", ".markdown":
		return "text/markdown"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	}
	if mt := mime.TypeByExtension(ext); mt != "" {
		return mt
	}
	switch ext {
	case ".go", ".dart", ".ts", ".js", ".py", ".rs", ".yaml", ".yml", ".toml", ".proto", ".sh", ".ps1":
		return "text/plain"
	}
	if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
		if f, err := os.Open(path); err == nil {
			defer f.Close()
			var buf [512]byte
			if n, _ := f.Read(buf[:]); n > 0 {
				return http.DetectContentType(buf[:n])
			}
		}
	}
	return "application/octet-stream"
}

func isTextMime(mt string) bool {
	low := strings.ToLower(mt)
	return strings.HasPrefix(low, "text/") || strings.Contains(low, "json") || strings.Contains(low, "xml") || strings.Contains(low, "yaml")
}

func sanitizeDirName(s string) string {
	if s == "" {
		return "global"
	}
	return strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, s)
}

func (s *Service) uploadDir(sessionID string) string {
	return filepath.Join(s.inboxDir, ids.HashString(sessionID))
}

// Directory names alone are insufficient: reject junctions and symlink escapes.
func (s *Service) controlledDirectory(dir string) bool {
	root, err := filepath.EvalSymlinks(s.inboxDir)
	if err != nil {
		return false
	}
	real, err := filepath.EvalSymlinks(dir)
	return err == nil && sameLocalPath(real, filepath.Join(root, filepath.Base(dir)))
}

func (s *Service) validateUpload(sid string, b *store.BlobFileRecord) error {
	denied := model.NewError(model.ErrorCodeForbidden, "附件不属于当前会话或并非受控上传")
	if sid == "" || b.SessionID != sid || !strings.HasPrefix(b.BlobID, "att_") || len(b.SHA256Hex) != 64 || IsSensitivePath(b.FilePath) {
		return denied
	}
	dir := filepath.Dir(b.FilePath)
	// Legacy uploads used sanitized session names. Still require exact record ownership.
	if !sameLocalPath(dir, s.uploadDir(sid)) && !sameLocalPath(dir, filepath.Join(s.inboxDir, sanitizeDirName(sid))) {
		return denied
	}
	if filepath.Base(b.FilePath) != b.BlobID+"_"+b.Filename {
		return denied
	}
	info, err := os.Lstat(b.FilePath)
	if err != nil {
		return model.NewError(model.ErrorCodeNotFound, "附件文件不存在，请重新上传")
	}
	if !s.controlledDirectory(dir) || !info.Mode().IsRegular() || info.Size() != b.SizeBytes {
		return denied
	}
	return nil
}

// ResolveUpload is the sole authority for outbound attachments. Preview
// handles and inline blobs cannot grant a driver a filesystem path.
func (s *Service) ResolveUpload(sid, id string) (model.AttachmentRef, error) {
	b, err := s.st.GetBlobFile(id)
	if err != nil {
		return model.AttachmentRef{}, model.NewError(model.ErrorCodeNotFound, "找不到附件，请重新上传")
	}
	if err := s.validateUpload(sid, b); err != nil {
		return model.AttachmentRef{}, err
	}
	f, err := os.Open(b.FilePath)
	if err != nil {
		return model.AttachmentRef{}, model.NewError(model.ErrorCodeForbidden, "附件不可读，请重新上传")
	}
	_ = f.Close()
	return model.AttachmentRef{BlobID: b.BlobID, Filename: b.Filename, MimeType: b.MimeType, SizeBytes: b.SizeBytes, SHA256Hex: b.SHA256Hex, FilePath: b.FilePath, IsImage: strings.HasPrefix(b.MimeType, "image/")}, nil
}
