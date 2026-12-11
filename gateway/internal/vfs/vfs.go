package vfs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"image"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"mime"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/fsx"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

const (
	MaxPreviewBytes        = 512 * 1024 // 512 KiB (#375 P0-B)
	MaxThumbnailRawBytes   = 2 * 1024 * 1024
	DefaultChunkBytes      = 256 * 1024
	MaxUploadSizeBytes     = 100 * 1024 * 1024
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

	mu      sync.Mutex
	uploads map[string]*uploadState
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

var (
	angleFileURIRe = regexp.MustCompile(`(?i)<(file://[^<>]+)>`)
	bareFileURIRe  = regexp.MustCompile("(?i)file://[^\\s<>()\\[\\]\"'`]+")
)

func isASCIIAlpha(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}

// NormalizeFileURI normalizes a local file:// URI or local absolute filesystem path into a cleaned
// absolute path. It strips #fragment (e.g. #L10-L20) and ?query, decodes percent-escapes (%20, c%3A, UTF-8),
// and strictly rejects non-localhost file:// hosts, UNC network paths (\\server\share), and relative paths.
func NormalizeFileURI(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", false
	}
	// Strip #fragment (e.g. #L10-L20) and ?query
	if idx := strings.IndexByte(s, '#'); idx >= 0 {
		s = s[:idx]
	}
	if idx := strings.IndexByte(s, '?'); idx >= 0 {
		s = s[:idx]
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return "", false
	}

	low := strings.ToLower(s)
	if strings.HasPrefix(low, "file://") {
		rest := s[len("file://"):]
		var pathPart string
		if strings.HasPrefix(rest, "/") {
			pathPart = rest
		} else if strings.HasPrefix(strings.ToLower(rest), "localhost/") {
			pathPart = rest[len("localhost"):]
		} else {
			// Reject remote/non-localhost host (e.g. file://server/share/file) to prevent SMB/NTLM leaks.
			return "", false
		}
		unescaped, err := url.PathUnescape(pathPart)
		if err != nil {
			return "", false
		}
		// Reject UNC paths disguised after percent-decoding (e.g. file:////server/share or %5C%5Cserver).
		if strings.HasPrefix(unescaped, "//") || strings.HasPrefix(unescaped, `\\`) {
			return "", false
		}
		// Strip leading slash before Windows drive letter (e.g. /C:/Users/... or /c:/Users/...).
		if len(unescaped) >= 3 && unescaped[0] == '/' && isASCIIAlpha(unescaped[1]) && unescaped[2] == ':' {
			unescaped = unescaped[1:]
		}
		s = unescaped
	} else {
		// Reject other URI schemes (http://, https://, etc.) and UNC network paths.
		if strings.HasPrefix(s, `\\`) || strings.HasPrefix(s, "//") {
			return "", false
		}
		if idx := strings.Index(s, "://"); idx > 0 {
			return "", false
		}
	}

	p := filepath.FromSlash(s)
	if strings.HasPrefix(p, `\\`) || strings.HasPrefix(p, "//") {
		return "", false
	}
	cleaned := filepath.Clean(p)
	if strings.HasPrefix(cleaned, `\\`) || strings.HasPrefix(cleaned, "//") {
		return "", false
	}
	if !filepath.IsAbs(cleaned) {
		return "", false
	}
	return cleaned, true
}

// ExtractReferencedFilePaths extracts ONLY explicit file:// links (Markdown links and bare file:// URIs)
// from text and returns deduplicated normalized absolute local file paths.
// Plain non-URI text paths are intentionally NOT extracted to avoid false-positive authorization.
func ExtractReferencedFilePaths(text string) []string {
	if !strings.Contains(strings.ToLower(text), "file://") {
		return nil
	}
	seen := make(map[string]struct{})
	var out []string
	add := func(candidate string) {
		candidate = strings.TrimRight(candidate, ".,;")
		norm, ok := NormalizeFileURI(candidate)
		if !ok {
			return
		}
		key := norm
		if runtime.GOOS == "windows" {
			key = strings.ToLower(key)
		}
		if _, dup := seen[key]; dup {
			return
		}
		seen[key] = struct{}{}
		out = append(out, norm)
	}
	for _, m := range angleFileURIRe.FindAllStringSubmatch(text, -1) {
		if len(m) == 2 {
			add(m[1])
		}
	}
	for _, m := range bareFileURIRe.FindAllString(text, -1) {
		add(m)
	}
	return out
}

// IsSensitivePath blocks secret/credential/system paths even inside authorized workspace roots (#375 P0-B, #557).
func IsSensitivePath(p string) bool {
	slashed := strings.ToLower(filepath.ToSlash(filepath.Clean(p)))
	base := strings.ToLower(filepath.Base(p))

	// Hard system & credential directories.
	for _, seg := range []string{
		"/.ssh/",
		"/.aws/",
		"/.gnupg/",
		"/.kube/",
		"/.config/gcloud/",
		"/appdata/roaming/gcloud/",
		"/.azure/",
		"/appdata/local/google/chrome/user data/",
		"/appdata/local/microsoft/edge/user data/",
		"/appdata/roaming/mozilla/firefox/profiles/",
		"c:/windows/",
		"/etc/",
		"/proc/",
		"/sys/",
	} {
		if strings.Contains(slashed, seg) || strings.HasPrefix(slashed, strings.TrimPrefix(seg, "/")) {
			return true
		}
	}

	// Block ~/.conduit/ (master.key, gateway.db, accounts, etc.) EXCEPT ~/.conduit/inbox/.
	if (strings.Contains(slashed, "/.conduit/") && !strings.Contains(slashed, "/.conduit/inbox/")) ||
		(strings.HasPrefix(slashed, ".conduit/") && !strings.HasPrefix(slashed, ".conduit/inbox/")) {
		return true
	}

	// Specific nested credential files.
	if strings.HasSuffix(slashed, "/.codex/auth.json") || strings.HasSuffix(slashed, "/.docker/config.json") {
		return true
	}

	// Sensitive filenames & extensions.
	if base == ".env" || strings.HasPrefix(base, ".env.") ||
		base == "auth.json" || base == "credentials.json" || base == "secrets.json" ||
		base == "master.key" || base == "runtime.json" ||
		base == "key.properties" || base == "credentials.db" ||
		base == "application_default_credentials.json" ||
		base == "token.json" || base == "tokens.json" ||
		base == ".npmrc" || base == ".pypirc" || base == ".netrc" || base == ".git-credentials" ||
		strings.HasPrefix(base, "gateway.db") ||
		strings.HasPrefix(base, "id_rsa") || strings.HasPrefix(base, "id_ed25519") ||
		strings.HasPrefix(base, "id_ecdsa") || strings.HasPrefix(base, "id_dsa") ||
		strings.HasSuffix(base, ".pem") || strings.HasSuffix(base, ".key") ||
		strings.HasSuffix(base, ".p12") || strings.HasSuffix(base, ".pfx") ||
		strings.HasSuffix(base, ".jks") || strings.HasSuffix(base, ".keystore") ||
		strings.HasSuffix(base, ".kdbx") || strings.HasSuffix(base, ".ppk") {
		return true
	}
	return false
}

func sameLocalPath(a, b string) bool {
	ca := filepath.Clean(a)
	cb := filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(ca, cb)
	}
	return ca == cb
}

// ResolveAuthorizedPath validates that rawPath lies inside WorkspaceRoot, AuthorizedRoots, inboxDir,
// optional operator extraRoots, OR matches an exact regular file in allowedFiles (session-referenced single-file whitelist).
// It enforces IsSensitivePath on both the source path and EvalSymlinks target, and distinguishes NOT_FOUND from FORBIDDEN.
func (s *Service) ResolveAuthorizedPath(sessionID, rawPath string, wsRoot string, authRoots []string, allowedFiles []string) (string, error) {
	rawPath = strings.TrimSpace(rawPath)
	if rawPath == "" {
		return "", model.NewError(model.ErrorCodeInvalidArgument, "empty file path")
	}
	if strings.HasPrefix(strings.ToLower(rawPath), "file://") {
		norm, ok := NormalizeFileURI(rawPath)
		if !ok {
			return "", model.NewError(model.ErrorCodeForbidden, "invalid or remote file URI is blocked")
		}
		rawPath = norm
	} else {
		if strings.HasPrefix(rawPath, `\\`) || strings.HasPrefix(rawPath, "//") {
			return "", model.NewError(model.ErrorCodeForbidden, "UNC network path is blocked")
		}
		rawPath = filepath.FromSlash(rawPath)
	}

	extraRoots := s.ExtraRoots()
	roots := make([]string, 0, len(authRoots)+len(extraRoots)+2)
	if wsRoot != "" && isFilesystemRootCandidate(wsRoot) {
		roots = append(roots, wsRoot)
	}
	for _, r := range authRoots {
		if isFilesystemRootCandidate(r) {
			roots = append(roots, r)
		}
	}
	roots = append(roots, s.inboxDir)
	roots = append(roots, extraRoots...)

	var resolvedRoots []string
	for _, r := range roots {
		rAbs, err := filepath.Abs(r)
		if err != nil {
			continue
		}
		if rReal, err := filepath.EvalSymlinks(rAbs); err == nil {
			resolvedRoots = append(resolvedRoots, rReal)
		} else {
			resolvedRoots = append(resolvedRoots, rAbs)
		}
	}

	var candidates []string
	if filepath.IsAbs(rawPath) {
		candidates = append(candidates, rawPath)
	} else {
		for _, r := range resolvedRoots {
			candidates = append(candidates, filepath.Join(r, rawPath))
		}
	}

	inRootButMissing := false
	for _, cand := range candidates {
		abs, err := filepath.Abs(cand)
		if err != nil {
			continue
		}
		realPath, err := filepath.EvalSymlinks(abs)
		if err != nil {
			if os.IsNotExist(err) {
				// Check whether the parent directory (or cleaned abs path) lies inside an authorized root.
				parentReal, pErr := filepath.EvalSymlinks(filepath.Dir(abs))
				checkPath := abs
				if pErr == nil {
					checkPath = filepath.Join(parentReal, filepath.Base(abs))
				}
				for _, rr := range resolvedRoots {
					if isWithinRoot(checkPath, rr) {
						if IsSensitivePath(abs) || IsSensitivePath(checkPath) {
							return "", model.NewError(model.ErrorCodeForbidden, "access to sensitive file is blocked")
						}
						inRootButMissing = true
						break
					}
				}
			}
			continue
		}
		for _, rr := range resolvedRoots {
			if isWithinRoot(realPath, rr) {
				if IsSensitivePath(abs) || IsSensitivePath(realPath) {
					return "", model.NewError(model.ErrorCodeForbidden, "access to sensitive file is blocked")
				}
				return realPath, nil
			}
		}
	}

	// Single-file exact whitelist matching (NEVER merges into directory roots; regular files only; dual IsSensitivePath check).
	if filepath.IsAbs(rawPath) && len(allowedFiles) > 0 {
		if abs, err := filepath.Abs(rawPath); err == nil {
			if realPath, rErr := filepath.EvalSymlinks(abs); rErr == nil {
				info, sErr := os.Stat(realPath)
				if sErr == nil && info.Mode().IsRegular() {
					for _, af := range allowedFiles {
						afNorm, ok := NormalizeFileURI(af)
						if !ok {
							continue
						}
						afReal, afErr := filepath.EvalSymlinks(afNorm)
						if afErr != nil {
							continue
						}
						if sameLocalPath(realPath, afReal) {
							if IsSensitivePath(abs) || IsSensitivePath(realPath) {
								return "", model.NewError(model.ErrorCodeForbidden, "access to sensitive file is blocked")
							}
							return realPath, nil
						}
					}
				}
			} else if os.IsNotExist(rErr) {
				for _, af := range allowedFiles {
					if afNorm, ok := NormalizeFileURI(af); ok && sameLocalPath(abs, afNorm) {
						if IsSensitivePath(abs) {
							return "", model.NewError(model.ErrorCodeForbidden, "access to sensitive file is blocked")
						}
						inRootButMissing = true
						break
					}
				}
			}
		}
	}

	if inRootButMissing {
		return "", model.NewError(model.ErrorCodeNotFound, "file not found")
	}
	return "", model.NewError(model.ErrorCodeForbidden, "path is outside authorized workspace/artifact/inbox roots")
}

func isWithinRoot(target, root string) bool {
	t := filepath.Clean(target)
	r := filepath.Clean(root)
	if runtime.GOOS == "windows" {
		t = strings.ToLower(t)
		r = strings.ToLower(r)
	}
	if t == r {
		return true
	}
	if !strings.HasSuffix(r, string(filepath.Separator)) {
		r += string(filepath.Separator)
	}
	return strings.HasPrefix(t, r)
}

// isFilesystemRootCandidate rejects virtual workspace IDs like "agy-project:<id>"
// so they never interfere with ResolveAuthorizedPath on Windows (#415).
func isFilesystemRootCandidate(r string) bool {
	r = strings.TrimSpace(r)
	if r == "" || strings.HasPrefix(r, "agy-project:") {
		return false
	}
	if !filepath.IsAbs(r) && strings.Contains(r, ":") {
		return false
	}
	return true
}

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
	blobID := "file_" + ids.HashString(sessionID+"|"+resolved)
	_ = s.st.PutBlobFile(&store.BlobFileRecord{
		BlobID:      blobID,
		SessionID:   sessionID,
		Filename:    filepath.Base(resolved),
		MimeType:    mimeType,
		FilePath:    resolved,
		SizeBytes:   info.Size(),
		CreatedAtMs: time.Now().UnixMilli(),
	})

	var preview string
	if isTxt {
		if f, err := os.Open(resolved); err == nil {
			buf := make([]byte, MaxPreviewBytes)
			n, _ := f.Read(buf)
			_ = f.Close()
			preview = string(buf[:n])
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
	return readLocalChunk(resolved, detectMime(resolved), offset, maxBytes)
}

func (s *Service) FetchBlob(sessionID, blobID string, offset uint64, maxBytes uint32) (mimeType string, data []byte, total uint64, next uint64, eof bool, err error) {
	if maxBytes == 0 {
		maxBytes = DefaultChunkBytes
	}
	if b, bErr := s.st.GetBlob(blobID); bErr == nil {
		total = uint64(len(b.Data))
		if offset >= total {
			return b.MimeType, nil, total, total, true, nil
		}
		end := offset + uint64(maxBytes)
		if end > total {
			end = total
		}
		return b.MimeType, b.Data[offset:end], total, end, end >= total, nil
	}
	if bf, fErr := s.st.GetBlobFile(blobID); fErr == nil {
		if IsSensitivePath(bf.FilePath) {
			return "", nil, 0, 0, true, model.NewError(model.ErrorCodeForbidden, "access to sensitive file is blocked")
		}
		if realPath, rErr := filepath.EvalSymlinks(bf.FilePath); rErr == nil && IsSensitivePath(realPath) {
			return "", nil, 0, 0, true, model.NewError(model.ErrorCodeForbidden, "access to sensitive file is blocked")
		}
		ch, err := readLocalChunk(bf.FilePath, bf.MimeType, offset, maxBytes)
		if err != nil {
			return "", nil, 0, 0, true, err
		}
		return ch.MimeType, ch.Data, ch.TotalSize, ch.NextOffset, ch.EOF, nil
	}
	return "", nil, 0, 0, true, model.NewError(model.ErrorCodeNotFound, "blob not found: "+blobID)
}

func readLocalChunk(path, mimeType string, offset uint64, maxBytes uint32) (*FileChunk, error) {
	if maxBytes == 0 {
		maxBytes = DefaultChunkBytes
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, model.NewError(model.ErrorCodeNotFound, "file not found")
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	total := uint64(info.Size())
	if offset >= total {
		return &FileChunk{ResolvedPath: path, MimeType: mimeType, TotalSize: total, NextOffset: total, EOF: true}, nil
	}
	if _, err := f.Seek(int64(offset), io.SeekStart); err != nil {
		return nil, err
	}
	buf := make([]byte, maxBytes)
	n, rErr := f.Read(buf)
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
		blobID := "file_" + ids.HashString(sessionID+"|"+resolved)
		_ = s.st.PutBlobFile(&store.BlobFileRecord{
			BlobID:      blobID,
			SessionID:   sessionID,
			Filename:    filepath.Base(resolved),
			MimeType:    mt,
			FilePath:    resolved,
			SizeBytes:   info.Size(),
			CreatedAtMs: time.Now().UnixMilli(),
		})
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
	if uploadID == "" {
		uploadID = ids.NewPrefixed("upl")
	}
	if offset < 0 || totalSize < 0 || totalSize > MaxUploadSizeBytes || offset+int64(len(data)) > MaxUploadSizeBytes {
		return nil, model.NewError(model.ErrorCodeInvalidArgument, "upload offset or size out of bounds")
	}
	safeName := filepath.Base(strings.TrimSpace(filename))
	if safeName == "" || safeName == "." || safeName == ".." {
		safeName = "attachment.bin"
	}
	sessDir := filepath.Join(s.inboxDir, sanitizeDirName(sessionID))
	if err := os.MkdirAll(sessDir, 0o700); err != nil {
		return nil, err
	}

	s.mu.Lock()
	st, ok := s.uploads[uploadID]
	if !ok {
		st = &uploadState{
			sessionID:  sessionID,
			filename:   safeName,
			mimeType:   mimeType,
			tmpPath:    filepath.Join(sessDir, uploadID+".part"),
			totalBytes: totalSize,
		}
		s.uploads[uploadID] = st
	}
	s.mu.Unlock()

	f, err := os.OpenFile(st.tmpPath, os.O_CREATE|os.O_WRONLY, 0o600)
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

	s.mu.Lock()
	if offset+int64(n) > st.received {
		st.received = offset + int64(n)
	}
	recv := st.received
	s.mu.Unlock()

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
	blobID := "att_" + shaHex[:16]
	finalPath := filepath.Join(sessDir, blobID+"_"+st.filename)
	if err := os.Rename(st.tmpPath, finalPath); err != nil {
		if runtime.GOOS == "windows" {
			_ = os.Remove(finalPath)
			if err2 := os.Rename(st.tmpPath, finalPath); err2 != nil {
				return nil, err2
			}
		} else {
			return nil, err
		}
	}

	s.mu.Lock()
	delete(s.uploads, uploadID)
	s.mu.Unlock()

	mt := st.mimeType
	if mt == "" {
		mt = detectMime(finalPath)
	}
	isImg := strings.HasPrefix(mt, "image/")
	_ = s.st.PutBlobFile(&store.BlobFileRecord{
		BlobID:      blobID,
		SessionID:   sessionID,
		Filename:    st.filename,
		MimeType:    mt,
		FilePath:    finalPath,
		SizeBytes:   writtenSize,
		SHA256Hex:   shaHex,
		CreatedAtMs: time.Now().UnixMilli(),
	})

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
	if mt := mime.TypeByExtension(ext); mt != "" {
		return mt
	}
	switch ext {
	case ".md", ".markdown":
		return "text/markdown"
	case ".go", ".dart", ".ts", ".js", ".py", ".rs", ".json", ".yaml", ".yml", ".toml", ".proto", ".txt", ".log", ".sh", ".ps1":
		return "text/plain"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	default:
		return "application/octet-stream"
	}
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
