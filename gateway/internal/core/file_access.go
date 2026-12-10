package core

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/conduit-dev/conduit/gateway/internal/adapter"
	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/google/uuid"
)

var fileURLPattern = regexp.MustCompile(`file://[^\s)\]"'<>]+`)

const (
	MaxInlineTextPreviewBytes = 512 * 1024 // 512 KiB
	DefaultStreamingBlobChunk = 256 * 1024 // 256 KiB
	MaxStreamingBlobChunk     = 256 * 1024 // 256 KiB
	FileBlobTTL               = 30 * time.Minute
)

type fileBlobEntry struct {
	blobID    string
	path      string
	mimeType  string
	sessionID string
	expiresAt time.Time
}

func (g *Gateway) registerFileBlob(sessionID, absPath, mimeType string) string {
	g.fileBlobMu.Lock()
	defer g.fileBlobMu.Unlock()
	if g.fileBlobs == nil {
		g.fileBlobs = make(map[string]*fileBlobEntry)
	}
	now := time.Now()
	for id, e := range g.fileBlobs {
		if now.After(e.expiresAt) {
			delete(g.fileBlobs, id)
		}
	}
	blobID := "fblob_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
	g.fileBlobs[blobID] = &fileBlobEntry{
		blobID:    blobID,
		path:      absPath,
		mimeType:  mimeType,
		sessionID: sessionID,
		expiresAt: now.Add(FileBlobTTL),
	}
	return blobID
}

func (g *Gateway) lookupDiskBlob(blobID string) (path, mimeType string, ok bool) {
	g.fileBlobMu.Lock()
	if e, exists := g.fileBlobs[blobID]; exists {
		if time.Now().After(e.expiresAt) {
			delete(g.fileBlobs, blobID)
		} else {
			path, mimeType, ok = e.path, e.mimeType, true
		}
	}
	g.fileBlobMu.Unlock()
	if ok {
		return path, mimeType, true
	}
	if rec, err := g.store.GetBlobFile(blobID); err == nil && rec != nil && rec.FilePath != "" {
		return rec.FilePath, rec.MimeType, true
	}
	return "", "", false
}

// cleanRequestedFilePath strips file:/// URIs, URL-encoding, and #L10-L20 line anchors.
func cleanRequestedFilePath(raw string) string {
	s := strings.TrimSpace(raw)
	if idx := strings.IndexByte(s, '#'); idx >= 0 {
		s = s[:idx]
	}
	if strings.HasPrefix(strings.ToLower(s), "file://") {
		if u, err := url.Parse(s); err == nil {
			p := u.Path
			if u.Host != "" && u.Host != "localhost" {
				p = "//" + u.Host + p
			}
			if unesc, err := url.PathUnescape(p); err == nil {
				p = unesc
			}
			if runtime.GOOS == "windows" && len(p) >= 3 && p[0] == '/' && p[2] == ':' {
				p = p[1:]
			}
			s = p
		} else {
			s = strings.TrimPrefix(s, "file:///")
		}
	}
	return filepath.FromSlash(strings.TrimSpace(s))
}

func resolveRealPath(p string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}
	return filepath.Clean(resolved), nil
}

func isPathWithinRoot(target, root string) bool {
	if target == "" || root == "" {
		return false
	}
	t := filepath.Clean(target)
	r := filepath.Clean(root)
	if runtime.GOOS == "windows" {
		t = strings.ToLower(t)
		r = strings.ToLower(r)
	}
	if t == r {
		return true
	}
	sep := string(os.PathSeparator)
	if !strings.HasSuffix(r, sep) {
		r += sep
	}
	return strings.HasPrefix(t, r)
}

func isBlockedDirectory(absPath string) bool {
	p := filepath.Clean(absPath)
	blocked := []string{
		`C:\Windows`,
		`C:\ProgramData`,
		`/etc`,
		`/proc`,
		`/sys`,
		`/root`,
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		for _, sub := range []string{
			".ssh", ".aws", ".gnupg", ".kube", ".docker",
			filepath.Join(".config", "gh"),
		} {
			blocked = append(blocked, filepath.Join(home, sub))
		}
	}
	for _, root := range blocked {
		if isPathWithinRoot(p, root) {
			return true
		}
	}
	norm := strings.ToLower(filepath.ToSlash(p))
	for _, seg := range []string{"/.ssh/", "/.aws/", "/.gnupg/", "/.kube/", "/.docker/", "/.config/gh/"} {
		if strings.Contains(norm, seg) {
			return true
		}
	}
	return false
}

func isUnsafeBroadRoot(root string) bool {
	c := filepath.Clean(root)
	if c == "" || c == "." || filepath.Dir(c) == c {
		return true
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		hc := filepath.Clean(home)
		if runtime.GOOS == "windows" {
			if strings.EqualFold(c, hc) {
				return true
			}
		} else if c == hc {
			return true
		}
	}
	return false
}

func pathsEqual(a, b string) bool {
	ca := filepath.Clean(a)
	cb := filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(ca, cb)
	}
	return ca == cb
}

func isSensitiveFilename(absPath string) bool {
	base := strings.ToLower(filepath.Base(absPath))
	if base == ".env" || strings.HasPrefix(base, ".env.") {
		return true
	}
	for _, exact := range []string{
		"auth.json", "credentials.json", "secrets.json", "secret.json",
		"runtime.json", ".npmrc", ".netrc", ".pypirc",
	} {
		if base == exact {
			return true
		}
	}
	for _, prefix := range []string{"id_rsa", "id_ed25519", "id_ecdsa", "id_dsa", "gateway.db"} {
		if strings.HasPrefix(base, prefix) {
			return true
		}
	}
	for _, suffix := range []string{".pem", ".key", ".p12", ".pfx", ".jks", ".keystore"} {
		if strings.HasSuffix(base, suffix) {
			return true
		}
	}
	return false
}

func detectFileMimeAndKind(absPath string, sample []byte) (mimeType string, isText, isImage bool) {
	ext := strings.ToLower(filepath.Ext(absPath))
	switch ext {
	case ".md", ".markdown":
		return "text/markdown; charset=utf-8", true, false
	case ".txt", ".log", ".csv", ".ini", ".cfg", ".conf", ".toml", ".yaml", ".yml",
		".go", ".dart", ".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs",
		".py", ".rs", ".java", ".kt", ".kts", ".c", ".h", ".cpp", ".hpp", ".cs",
		".sh", ".bash", ".zsh", ".ps1", ".bat", ".cmd", ".sql", ".proto",
		".html", ".htm", ".css", ".scss", ".gradle", ".dockerfile":
		return "text/plain; charset=utf-8", true, false
	case ".json", ".jsonl":
		return "application/json; charset=utf-8", true, false
	case ".xml", ".svg":
		return "application/xml; charset=utf-8", true, false
	case ".png":
		return "image/png", false, true
	case ".jpg", ".jpeg":
		return "image/jpeg", false, true
	case ".webp":
		return "image/webp", false, true
	case ".gif":
		return "image/gif", false, true
	case ".pdf":
		return "application/pdf", false, false
	case ".apk":
		return "application/vnd.android.package-archive", false, false
	}

	m := mime.TypeByExtension(ext)
	if strings.HasPrefix(m, "image/") {
		return m, false, true
	}
	if strings.HasPrefix(m, "text/") || strings.Contains(m, "json") || strings.Contains(m, "xml") {
		return m, true, false
	}
	if len(sample) > 0 && bytes.IndexByte(sample, 0) < 0 && utf8.Valid(sample) {
		if m == "" {
			m = "text/plain; charset=utf-8"
		}
		return m, true, false
	}
	if m == "" {
		m = "application/octet-stream"
	}
	return m, false, false
}

func (g *Gateway) allowedFileRootsForSession(sess *conduitv2.Session) []string {
	var roots []string
	seen := make(map[string]bool)
	addRoot := func(dir string, allowBroad bool) {
		if strings.TrimSpace(dir) == "" {
			return
		}
		var cand string
		if resolved, err := resolveRealPath(dir); err == nil {
			cand = resolved
		} else if abs, err := filepath.Abs(dir); err == nil {
			cand = filepath.Clean(abs)
		}
		if cand == "" {
			return
		}
		if !allowBroad && isUnsafeBroadRoot(cand) {
			return
		}
		key := cand
		if runtime.GOOS == "windows" {
			key = strings.ToLower(key)
		}
		if seen[key] {
			return
		}
		seen[key] = true
		roots = append(roots, cand)
	}

	g.adaptersMu.RLock()
	adps := make([]adapter.AgentAdapter, 0, len(g.adapters))
	var sessAdapter adapter.AgentAdapter
	for id, a := range g.adapters {
		adps = append(adps, a)
		if sess != nil && id == sess.AgentId {
			sessAdapter = a
		}
	}
	g.adaptersMu.RUnlock()

	// Tier 1: current session workspace, adapter-declared AuthorizedRoots (e.g. brain/<convID>), and Conduit inbox.
	if sess != nil {
		if sess.Project != nil {
			addRoot(sess.Project.WorkspaceRoot, false)
		}
		if sessAdapter != nil {
			if arp, ok := sessAdapter.(adapter.AuthorizedRootsProvider); ok {
				for _, r := range arp.AuthorizedRoots(sess.SessionId) {
					addRoot(r, true)
				}
			}
		}
	}
	addRoot(g.inboxDir(), true)

	// Tier 2: all registered project workspace roots from adapters + existing sessions.
	for _, a := range adps {
		if wrp, ok := a.(adapter.WorkspaceRootsProvider); ok {
			for _, r := range wrp.ListWorkspaceRoots() {
				addRoot(r, false)
			}
		}
	}
	if allSess, err := g.store.ListSessions(true, "", 0, 0); err == nil {
		for _, s := range allSess {
			if s != nil && s.Project != nil && s.Project.WorkspaceRoot != "" {
				addRoot(s.Project.WorkspaceRoot, false)
			}
		}
	}
	return roots
}

// isExplicitlyReferencedInSession checks Tier 3: whether resolvedPath was explicitly
// referenced by a non-user (assistant/tool/artifact/diff) item in sess.SessionId.
// Matches ONLY the exact file path, never its parent directory.
func (g *Gateway) isExplicitlyReferencedInSession(sess *conduitv2.Session, resolvedPath string) bool {
	if sess == nil || sess.SessionId == "" || resolvedPath == "" {
		return false
	}
	headSeq := sess.HeadSeq
	if fresh, err := g.store.GetSession(sess.SessionId); err == nil && fresh != nil && fresh.HeadSeq > headSeq {
		headSeq = fresh.HeadSeq
	}
	var afterSeq uint64
	if headSeq > 1500 {
		afterSeq = headSeq - 1500
	}
	events, err := g.store.ListEventsAfter(sess.SessionId, afterSeq, 0)
	if err != nil {
		return false
	}
	matchCandidate := func(raw string) bool {
		cleaned := cleanRequestedFilePath(raw)
		if cleaned == "" {
			return false
		}
		candResolved, err := resolveRealPath(cleaned)
		if err != nil {
			return false
		}
		return pathsEqual(candResolved, resolvedPath)
	}
	checkItem := func(it *conduitv2.Item) bool {
		if it == nil || it.Kind == conduitv2.ItemKind_ITEM_KIND_USER_MESSAGE {
			return false
		}
		if it.Text != "" {
			for _, m := range fileURLPattern.FindAllString(it.Text, -1) {
				if matchCandidate(m) {
					return true
				}
			}
		}
		if it.Artifact != nil && it.Artifact.RelativePath != "" {
			if matchCandidate(it.Artifact.RelativePath) {
				return true
			}
		}
		if it.FileDiff != nil && it.FileDiff.FilePath != "" {
			if matchCandidate(it.FileDiff.FilePath) {
				return true
			}
		}
		for _, att := range it.Attachments {
			if att != nil && att.FilePath != "" && matchCandidate(att.FilePath) {
				return true
			}
		}
		return false
	}

	for i := len(events) - 1; i >= 0; i-- {
		ev := events[i]
		if ev == nil {
			continue
		}
		if st := ev.GetItemStarted(); st != nil && checkItem(st.GetItem()) {
			return true
		}
		if cp := ev.GetItemCompleted(); cp != nil && checkItem(cp.GetItem()) {
			return true
		}
	}
	return false
}

func (g *Gateway) resolveAndAuthorizeFile(cmdID string, sess *conduitv2.Session, rawPath string) (string, os.FileInfo, *conduitv2.CommandResult) {
	cleaned := cleanRequestedFilePath(rawPath)
	if cleaned == "" {
		return "", nil, errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "empty file path")
	}
	if !filepath.IsAbs(cleaned) {
		var baseDirs []string
		if sess != nil {
			if sess.Project != nil && strings.TrimSpace(sess.Project.WorkspaceRoot) != "" {
				baseDirs = append(baseDirs, sess.Project.WorkspaceRoot)
			}
			if adp, ok := g.getAdapter(sess.AgentId); ok {
				if arp, ok := adp.(adapter.AuthorizedRootsProvider); ok {
					baseDirs = append(baseDirs, arp.AuthorizedRoots(sess.SessionId)...)
				}
			}
		}
		if inb := g.inboxDir(); inb != "" {
			baseDirs = append(baseDirs, inb)
		}
		matched := ""
		for _, base := range baseDirs {
			if strings.TrimSpace(base) == "" {
				continue
			}
			cand := filepath.Join(base, cleaned)
			if _, statErr := os.Stat(cand); statErr == nil {
				matched = cand
				break
			}
		}
		if matched != "" {
			cleaned = matched
		} else if len(baseDirs) > 0 {
			cleaned = filepath.Join(baseDirs[0], cleaned)
		}
	}

	resolved, err := resolveRealPath(cleaned)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil, errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, "file not found")
		}
		return "", nil, errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("invalid file path: %v", err))
	}

	info, err := os.Stat(resolved)
	if err != nil {
		return "", nil, errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, "file not accessible")
	}
	if info.IsDir() {
		return "", nil, errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "path is a directory")
	}

	// Hard-deny layer FIRST (cannot be bypassed by any whitelist tier).
	if isBlockedDirectory(resolved) || isSensitiveFilename(resolved) {
		return "", nil, errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_FORBIDDEN, "access denied: sensitive file or system directory blocked by security policy")
	}

	// Tier 1 + Tier 2 root whitelist check.
	allowed := false
	for _, root := range g.allowedFileRootsForSession(sess) {
		if isPathWithinRoot(resolved, root) {
			allowed = true
			break
		}
	}
	// Tier 3: exact single-file reference in non-user events of this session.
	if !allowed && sess != nil {
		allowed = g.isExplicitlyReferencedInSession(sess, resolved)
	}
	if !allowed {
		return "", nil, errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_FORBIDDEN, "access denied: file is outside allowed session workspace/artifacts/inbox roots")
	}
	return resolved, info, nil
}

func downscaleImageBilinear(src image.Image, maxDim int) image.Image {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if sw <= 0 || sh <= 0 || (sw <= maxDim && sh <= maxDim) {
		return src
	}
	var dw, dh int
	if sw >= sh {
		dw = maxDim
		dh = max(1, (sh*maxDim+sw/2)/sw)
	} else {
		dh = maxDim
		dw = max(1, (sw*maxDim+sh/2)/sh)
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		sy := (float64(y)+0.5)*float64(sh)/float64(dh) - 0.5
		y0 := int(sy)
		if y0 < 0 {
			y0 = 0
		}
		y1 := y0 + 1
		if y1 >= sh {
			y1 = sh - 1
		}
		wy := sy - float64(y0)
		if wy < 0 {
			wy = 0
		}
		for x := 0; x < dw; x++ {
			sx := (float64(x)+0.5)*float64(sw)/float64(dw) - 0.5
			x0 := int(sx)
			if x0 < 0 {
				x0 = 0
			}
			x1 := x0 + 1
			if x1 >= sw {
				x1 = sw - 1
			}
			wx := sx - float64(x0)
			if wx < 0 {
				wx = 0
			}

			r00, g00, b00, a00 := src.At(b.Min.X+x0, b.Min.Y+y0).RGBA()
			r10, g10, b10, a10 := src.At(b.Min.X+x1, b.Min.Y+y0).RGBA()
			r01, g01, b01, a01 := src.At(b.Min.X+x0, b.Min.Y+y1).RGBA()
			r11, g11, b11, a11 := src.At(b.Min.X+x1, b.Min.Y+y1).RGBA()

			blend := func(c00, c10, c01, c11 uint32) uint8 {
				top := float64(c00)*(1-wx) + float64(c10)*wx
				bot := float64(c01)*(1-wx) + float64(c11)*wx
				v := top*(1-wy) + bot*wy
				return uint8(uint32(v) >> 8)
			}
			dst.SetRGBA(x, y, color.RGBA{
				R: blend(r00, r10, r01, r11),
				G: blend(g00, g10, g01, g11),
				B: blend(b00, b10, b01, b11),
				A: blend(a00, a10, a01, a11),
			})
		}
	}
	return dst
}

func (g *Gateway) handlePrepareFileAccess(cmdID string, req *conduitv2.PrepareFileAccessRequest) *conduitv2.CommandResult {
	if req == nil || strings.TrimSpace(req.Path) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing path")
	}
	var sess *conduitv2.Session
	if req.SessionId != "" {
		if s, err := g.store.GetSession(req.SessionId); err == nil {
			sess = s
		}
	}

	resolved, info, errRes := g.resolveAndAuthorizeFile(cmdID, sess, req.Path)
	if errRes != nil {
		return errRes
	}

	var sample []byte
	if f, err := os.Open(resolved); err == nil {
		sample, _ = io.ReadAll(io.LimitReader(f, 8192))
		_ = f.Close()
	}
	mimeType, isText, isImage := detectFileMimeAndKind(resolved, sample)
	size := info.Size()

	canPreview := false
	previewText := ""
	if isText && size <= MaxInlineTextPreviewBytes {
		if raw, err := os.ReadFile(resolved); err == nil {
			canPreview = true
			previewText = string(raw)
		}
	} else if isImage {
		canPreview = true
	}

	blobID := g.registerFileBlob(sess.GetSessionId(), resolved, mimeType)

	return &conduitv2.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv2.CommandResult_PrepareFileAccess{
			PrepareFileAccess: &conduitv2.PrepareFileAccessResponse{
				Name:         filepath.Base(resolved),
				ResolvedPath: resolved,
				SizeBytes:    size,
				MimeType:     mimeType,
				IsText:       isText,
				IsImage:      isImage,
				CanPreview:   canPreview,
				BlobId:       blobID,
				PreviewText:  previewText,
			},
		},
	}
}

func (g *Gateway) handleGetImageThumbnail(cmdID string, req *conduitv2.GetImageThumbnailRequest) *conduitv2.CommandResult {
	if req == nil || strings.TrimSpace(req.Path) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing path")
	}
	var sess *conduitv2.Session
	if req.SessionId != "" {
		if s, err := g.store.GetSession(req.SessionId); err == nil {
			sess = s
		}
	}

	maxDim := int(req.MaxDim)
	if maxDim <= 0 {
		maxDim = 360
	}
	if maxDim < 64 {
		maxDim = 64
	}
	if maxDim > 720 {
		maxDim = 720
	}

	resolved, info, errRes := g.resolveAndAuthorizeFile(cmdID, sess, req.Path)
	if errRes != nil {
		return errRes
	}
	mimeType, _, isImage := detectFileMimeAndKind(resolved, nil)
	if !isImage {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "file is not a supported image type")
	}

	f, err := os.Open(resolved)
	if err != nil {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	img, _, decErr := image.Decode(f)
	_ = f.Close()

	if decErr == nil && img != nil {
		scaled := downscaleImageBilinear(img, maxDim)
		var outBuf bytes.Buffer
		if encErr := jpeg.Encode(&outBuf, scaled, &jpeg.Options{Quality: 78}); encErr == nil {
			sb := scaled.Bounds()
			return &conduitv2.CommandResult{
				CmdId: cmdID,
				Ok:    true,
				Body: &conduitv2.CommandResult_GetImageThumbnail{
					GetImageThumbnail: &conduitv2.GetImageThumbnailResponse{
						MimeType:      "image/jpeg",
						ThumbnailData: outBuf.Bytes(),
						Width:         int32(sb.Dx()),
						Height:        int32(sb.Dy()),
					},
				},
			}
		}
	}

	// Fallback for formats not decoded by Go stdlib (e.g. WebP):
	// <= 256 KiB returned directly as raw binary bytes; larger falls back to streaming blob_id.
	if info.Size() <= 256*1024 {
		if raw, err := os.ReadFile(resolved); err == nil {
			return &conduitv2.CommandResult{
				CmdId: cmdID,
				Ok:    true,
				Body: &conduitv2.CommandResult_GetImageThumbnail{
					GetImageThumbnail: &conduitv2.GetImageThumbnailResponse{
						MimeType:      mimeType,
						ThumbnailData: raw,
					},
				},
			}
		}
	}

	blobID := g.registerFileBlob(sess.GetSessionId(), resolved, mimeType)
	return &conduitv2.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv2.CommandResult_GetImageThumbnail{
			GetImageThumbnail: &conduitv2.GetImageThumbnailResponse{
				MimeType:       mimeType,
				FallbackBlobId: blobID,
			},
		},
	}
}

func (g *Gateway) handleFetchDiskBlob(cmdID string, req *conduitv2.FetchBlobRequest, diskPath, mimeType string) *conduitv2.CommandResult {
	f, err := os.Open(diskPath)
	if err != nil {
		if os.IsNotExist(err) {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, "blob file not found on disk")
		}
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
	}
	total := uint64(info.Size())
	offset := req.Offset
	if offset > total {
		offset = total
	}
	maxBytes := uint64(req.MaxBytes)
	if maxBytes == 0 {
		maxBytes = DefaultStreamingBlobChunk
	}
	if maxBytes > MaxStreamingBlobChunk {
		maxBytes = MaxStreamingBlobChunk
	}

	toRead := total - offset
	if toRead > maxBytes {
		toRead = maxBytes
	}
	buf := make([]byte, toRead)
	if toRead > 0 {
		if _, err := f.Seek(int64(offset), io.SeekStart); err != nil {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
		}
		n, rErr := io.ReadFull(f, buf)
		if rErr != nil && !errors.Is(rErr, io.EOF) && !errors.Is(rErr, io.ErrUnexpectedEOF) {
			return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, rErr.Error())
		}
		buf = buf[:n]
	}
	nextOffset := offset + uint64(len(buf))
	return &conduitv2.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv2.CommandResult_FetchBlob{
			FetchBlob: &conduitv2.FetchBlobResponse{
				BlobId:     req.BlobId,
				MimeType:   mimeType,
				Data:       buf,
				TotalSize:  total,
				NextOffset: nextOffset,
				Eof:        nextOffset >= total,
			},
		},
	}
}
