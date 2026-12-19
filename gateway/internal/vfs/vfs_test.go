package vfs

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestUploadIdleTTL(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/transport-limits.json")
	if err != nil {
		t.Fatal(err)
	}
	var limits struct {
		UploadIdleTTLMS int64 `json:"upload_idle_ttl_ms"`
	}
	if err := json.Unmarshal(raw, &limits); err != nil {
		t.Fatal(err)
	}
	if want := time.Duration(limits.UploadIdleTTLMS) * time.Millisecond; UploadIdleTTL != want {
		t.Errorf("UploadIdleTTL = %v, want %v", UploadIdleTTL, want)
	}
}

func TestVFSSensitiveBlacklistAndErrorCodes(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	tmp := t.TempDir()
	wsDir := filepath.Join(tmp, "repo")
	outsideDir := filepath.Join(tmp, "outside")
	_ = os.MkdirAll(wsDir, 0o700)
	_ = os.MkdirAll(outsideDir, 0o700)

	_ = os.WriteFile(filepath.Join(wsDir, "README.md"), []byte("hello"), 0o600)
	_ = os.WriteFile(filepath.Join(wsDir, ".env"), []byte("SECRET=123"), 0o600)
	_ = os.WriteFile(filepath.Join(wsDir, "auth.json"), []byte(`{"token":"x"}`), 0o600)
	_ = os.WriteFile(filepath.Join(wsDir, "id_ed25519"), []byte("PRIVATE"), 0o600)
	_ = os.WriteFile(filepath.Join(outsideDir, "other.txt"), []byte("nope"), 0o600)

	svc := NewService(st, filepath.Join(tmp, "conduit-data"))

	// 1. Authorized normal file succeeds
	pf, err := svc.PrepareFileAccess("s1", "README.md", wsDir, nil, nil)
	if err != nil || pf.PreviewText != "hello" {
		t.Fatalf("PrepareFileAccess(README.md) = %+v, %v", pf, err)
	}

	// 2. Sensitive files inside workspace MUST be blocked with FORBIDDEN
	for _, sens := range []string{".env", "auth.json", "id_ed25519"} {
		_, err := svc.PrepareFileAccess("s1", sens, wsDir, nil, nil)
		de, ok := err.(*model.DomainError)
		if !ok || de.Code != model.ErrorCodeForbidden {
			t.Fatalf("expected FORBIDDEN for %s, got %v", sens, err)
		}
	}

	// 3. Missing file INSIDE authorized root -> NOT_FOUND (not FORBIDDEN!)
	_, err = svc.PrepareFileAccess("s1", "does_not_exist.txt", wsDir, nil, nil)
	de, ok := err.(*model.DomainError)
	if !ok || de.Code != model.ErrorCodeNotFound {
		t.Fatalf("expected NOT_FOUND for missing in-root file, got %v", err)
	}

	// 4. File OUTSIDE authorized root -> FORBIDDEN
	_, err = svc.PrepareFileAccess("s1", filepath.Join(outsideDir, "other.txt"), wsDir, nil, nil)
	de, ok = err.(*model.DomainError)
	if !ok || de.Code != model.ErrorCodeForbidden {
		t.Fatalf("expected FORBIDDEN for outside file, got %v", err)
	}

	if MaxPreviewBytes != 512*1024 {
		t.Fatalf("expected MaxPreviewBytes == 512 KiB, got %d", MaxPreviewBytes)
	}
}

func TestVFSUploadBoundsAndStreamingSHA256(t *testing.T) {
	st, _ := store.Open(":memory:")
	defer st.Close()
	svc := NewService(st, t.TempDir())

	// Negative offset rejected
	if _, err := svc.UploadBlobChunk("u1", "s1", "a.txt", "text/plain", 10, -1, []byte("x"), true); err == nil {
		t.Fatalf("expected error for negative offset")
	}
	// Overflow offset rejected
	if _, err := svc.UploadBlobChunk("u2", "s1", "a.txt", "text/plain", 10, MaxUploadSizeBytes, []byte("x"), true); err == nil {
		t.Fatalf("expected error for overflow offset")
	}

	// Valid 2-chunk upload completes with streaming SHA256
	r1, err := svc.UploadBlobChunk("u3", "s1", "note.txt", "text/plain", 11, 0, []byte("hello "), false)
	if err != nil || r1.Completed {
		t.Fatalf("chunk 1: %+v, %v", r1, err)
	}
	r2, err := svc.UploadBlobChunk("u3", "s1", "note.txt", "text/plain", 11, 6, []byte("world"), true)
	if err != nil || !r2.Completed || r2.Attachment == nil || r2.SizeBytes != 11 || len(r2.SHA256Hex) != 64 {
		t.Fatalf("chunk 2: %+v, %v", r2, err)
	}
}

func TestVFSDesktopUserUploadedJPEGThumbnailWithVirtualWorkspace(t *testing.T) {
	// #415: Virtual workspace wsRoot="agy-project:long-term" + brain/<convID>/.user_uploaded/media.jpg
	// passed with forward slashes (as in transcript.jsonl USER_INPUT.media[].uri) MUST succeed for both
	// GetImageThumbnail (returning valid JPEG bytes) and PrepareFileAccess (for fullscreen preview)!
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()
	svc := NewService(st, t.TempDir())

	convDir := filepath.Join(t.TempDir(), "brain", "f7c59567-7310-437a-82d7-c42df7297c8c")
	upDir := filepath.Join(convDir, ".user_uploaded")
	if err := os.MkdirAll(upDir, 0o700); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	imgPath := filepath.Join(upDir, "media_1796906930180_773935ef.jpg")
	img := image.NewRGBA(image.Rect(0, 0, 64, 48))
	img.Set(10, 10, color.RGBA{R: 200, G: 100, B: 50, A: 255})
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		t.Fatalf("jpeg.Encode: %v", err)
	}
	if err := os.WriteFile(imgPath, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	slashPath := filepath.ToSlash(imgPath)
	mt, thumb, w, h, _, err := svc.GetImageThumbnail("antigravity:f7c59567", slashPath, "agy-project:long-term", []string{convDir}, nil, 512)
	if err != nil {
		t.Fatalf("GetImageThumbnail failed: %v", err)
	}
	if mt != "image/jpeg" || len(thumb) < 100 || w != 64 || h != 48 {
		t.Fatalf("unexpected thumbnail: mt=%q len=%d w=%d h=%d", mt, len(thumb), w, h)
	}

	pf, err := svc.PrepareFileAccess("antigravity:f7c59567", slashPath, "agy-project:long-term", []string{convDir}, nil)
	if err != nil {
		t.Fatalf("PrepareFileAccess failed: %v", err)
	}
	if !pf.IsImage || !pf.CanPreview || pf.BlobID == "" {
		t.Fatalf("unexpected PreparedFile: %+v", pf)
	}
}

func localFileURL(p string) string {
	path := filepath.ToSlash(p)
	if runtime.GOOS == "windows" {
		path = "/" + path
	}
	return (&url.URL{Scheme: "file", Path: path}).String()
}

func TestVFSNormalizeFileURIAndExtractReferencedFiles(t *testing.T) {
	tmp := t.TempDir()
	first := filepath.Join(tmp, "config.yaml")
	second := filepath.Join(tmp, "My Files", "配置.yaml")
	validCases := []struct{ raw, want string }{
		{localFileURL(first), first},
		{localFileURL(first) + "#L10-L20", first},
		{"file://" + strings.Replace(strings.TrimPrefix(localFileURL(second), "file://"), ":", "%3A", 1), second},
		{strings.Replace(localFileURL(first), "file://", "FILE://localhost", 1), first},
	}
	for _, tc := range validCases {
		got, ok := NormalizeFileURI(tc.raw)
		if !ok || got != tc.want {
			t.Fatalf("NormalizeFileURI(%q) = (%q, %v), want (%q, true)", tc.raw, got, ok, tc.want)
		}
	}

	// 2. Rejected: remote host, UNC paths, relative paths, non-file schemes
	invalidCases := []string{
		"",
		"relative/path.yaml",
		`\\evil-server\share\secret.txt`,
		"//evil-server/share/secret.txt",
		"file://evil-server/share/secret.txt",
		"file:////evil-server/share/secret.txt",
		"https://example.com/a.yaml",
	}
	for _, raw := range invalidCases {
		if got, ok := NormalizeFileURI(raw); ok {
			t.Fatalf("NormalizeFileURI(%q) should fail, got %q", raw, got)
		}
	}

	// 3. ExtractReferencedFilePaths extracts ONLY explicit file:// links (never plain text paths)
	md := "Saved [config](" + localFileURL(first) + "#L1-L5) and bare " + localFileURL(second) + ". Plain " + filepath.Join(tmp, "other.txt") + " file://evil/share/x"
	extracted := ExtractReferencedFilePaths(md)
	if len(extracted) != 2 || extracted[0] != first || extracted[1] != second {
		t.Fatal(extracted)
	}
}

func TestVFSAllowedFilesSingleFileWhitelistAndHardenedSensitivePaths(t *testing.T) {
	st, _ := store.Open(":memory:")
	defer st.Close()

	tmp := t.TempDir()
	wsDir := filepath.Join(tmp, "repo")
	desktopDir := filepath.Join(tmp, "Desktop")
	extraDir := filepath.Join(tmp, "ExtraRoot")
	_ = os.MkdirAll(wsDir, 0o700)
	_ = os.MkdirAll(desktopDir, 0o700)
	_ = os.MkdirAll(extraDir, 0o700)

	configPath := filepath.Join(desktopDir, "config.yaml")
	siblingPath := filepath.Join(desktopDir, "other.yaml")
	sensDesktopPath := filepath.Join(desktopDir, "release.keystore")
	extraFile := filepath.Join(extraDir, "doc.txt")
	_ = os.WriteFile(configPath, []byte("port: 7890\n"), 0o600)
	_ = os.WriteFile(siblingPath, []byte("sibling\n"), 0o600)
	_ = os.WriteFile(sensDesktopPath, []byte("secret\n"), 0o600)
	_ = os.WriteFile(extraFile, []byte("from-extra\n"), 0o600)

	svc := NewService(st, filepath.Join(tmp, ".conduit"))

	// 1. Exact single file in allowedFiles succeeds via file:/// URI with #L anchor!
	configURI := localFileURL(configPath) + "#L1-L2"
	pf, err := svc.PrepareFileAccess("s1", configURI, wsDir, nil, []string{configPath})
	if err != nil || pf.PreviewText != "port: 7890\n" {
		t.Fatalf("PrepareFileAccess(allowed single file) = %+v, %v", pf, err)
	}
	ch, err := svc.ReadFileChunk("s1", configURI, wsDir, nil, []string{configPath}, 0, 64)
	if err != nil || string(ch.Data) != "port: 7890\n" {
		t.Fatalf("ReadFileChunk(allowed single file) = %+v, %v", ch, err)
	}

	// 2. Sibling file in the SAME Desktop directory MUST be rejected (no parent dir leak!)
	if _, err := svc.PrepareFileAccess("s1", siblingPath, wsDir, nil, []string{configPath}); err == nil {
		t.Fatalf("sibling file in same directory must be FORBIDDEN")
	}

	// 3. Directory itself in allowedFiles MUST be rejected (regular files only!)
	if _, err := svc.ResolveAuthorizedPath("s1", desktopDir, wsDir, nil, []string{desktopDir}); err == nil {
		t.Fatalf("directory in allowedFiles must be FORBIDDEN")
	}

	// 4. Sensitive file even when explicitly listed in allowedFiles MUST be blocked!
	if _, err := svc.PrepareFileAccess("s1", sensDesktopPath, wsDir, nil, []string{sensDesktopPath}); err == nil {
		t.Fatalf("sensitive .keystore file must be FORBIDDEN even in allowedFiles")
	}

	// 5. Hardened IsSensitivePath checks (including .conduit/master.key blocked vs .conduit/inbox/a.png allowed)
	mustBlock := []string{
		filepath.Join(tmp, ".conduit/master.key"),
		filepath.Join(tmp, ".conduit/gateway.db"),
		filepath.Join(tmp, ".conduit/accounts/a.json"),
		filepath.Join(tmp, ".config/gcloud/application_default_credentials.json"),
		filepath.Join(tmp, "AppData/Roaming/gcloud/credentials.db"),
		filepath.Join(tmp, ".codex/auth.json"),
		filepath.Join(tmp, "AppData/Local/Google/Chrome/User Data/Default/Cookies"),
		filepath.Join(tmp, "Desktop/app.jks"),
		filepath.Join(tmp, "Desktop/key.properties"),
		filepath.Join(tmp, "Desktop/vault.kdbx"),
		filepath.Join(tmp, ".docker/config.json"),
		filepath.Join(tmp, ".npmrc"),
		filepath.Join(tmp, ".git-credentials"),
	}
	for _, p := range mustBlock {
		if !IsSensitivePath(p) {
			t.Fatalf("IsSensitivePath(%q) expected true", p)
		}
	}
	mustAllow := []string{
		filepath.Join(tmp, "Desktop/config.yaml"),
		filepath.Join(tmp, ".conduit/inbox/a.png"),
	}
	for _, p := range mustAllow {
		if IsSensitivePath(p) {
			t.Fatalf("IsSensitivePath(%q) expected false", p)
		}
	}

	// 6. Optional SetExtraRoots authorizes extraDir while still blocking sensitive files inside it
	svc.SetExtraRoots([]string{extraDir})
	if pfExtra, err := svc.PrepareFileAccess("s1", extraFile, wsDir, nil, nil); err != nil || pfExtra.PreviewText != "from-extra\n" {
		t.Fatalf("extraRoots file access failed: %+v, %v", pfExtra, err)
	}

	// 7. Symlink escape to sensitive file MUST be blocked (when OS allows symlink creation)
	symPath := filepath.Join(desktopDir, "harmless_link.yaml")
	if err := os.Symlink(sensDesktopPath, symPath); err == nil {
		if _, err := svc.PrepareFileAccess("s1", symPath, wsDir, nil, []string{symPath}); err == nil {
			t.Fatalf("symlink pointing to sensitive .keystore must be FORBIDDEN even in allowedFiles")
		}
	}
}

func TestSessionOwnedUploads(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := NewService(st, t.TempDir())
	put := func(sid string) *UploadChunkResult {
		u, err := svc.UploadBlobChunk("", sid, "read.txt", "text/plain", 2, 0, []byte("ok"), true)
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	a, b := put("a:b"), put("a_b")
	if a.BlobID == b.BlobID {
		t.Fatal("cross-session collision")
	}
	if _, _, _, _, _, err := svc.FetchBlob("a_b", a.BlobID, 0, 10); err == nil {
		t.Fatal("foreign upload")
	}
	if _, data, _, _, _, err := svc.FetchBlob("a:b", a.BlobID, 0, 10); err != nil || string(data) != "ok" {
		t.Fatal(err)
	}
	if _, err := svc.ResolveUpload("a_b", a.BlobID); err == nil {
		t.Fatal("wrong attachment owner")
	}
	if _, err := svc.ResolveAuthorizedPath("a_b", a.Attachment.FilePath, "", nil, nil); err == nil {
		t.Fatal("foreign inbox path")
	}
	if _, err := svc.ResolveAuthorizedPath("a:b", a.Attachment.FilePath, "", nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.PutBlob(&store.Blob{SessionID: "a:b", BlobID: "data", Data: []byte("test")}); err != nil {
		t.Fatal(err)
	}
	if _, _, _, _, _, err := svc.FetchBlob("a_b", "data", 0, 10); err == nil {
		t.Fatal("foreign inline blob")
	}
	if _, err := svc.UploadBlobChunk("shared", "one", "a.txt", "text/plain", 2, 0, []byte("1"), false); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UploadBlobChunk("shared", "two", "a.txt", "text/plain", 2, 1, []byte("2"), true); err == nil {
		t.Fatal("cross-session upload continuation")
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "sample.txt")
	if err := os.WriteFile(file, []byte("ok"), 0600); err != nil {
		t.Fatal(err)
	}
	preview, err := svc.PrepareFileAccess("a:b", file, dir, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ResolveUpload("a:b", preview.BlobID); err == nil {
		t.Fatal("preview accepted as upload")
	}
	if err := os.Remove(a.Attachment.FilePath); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ResolveUpload("a:b", a.BlobID); err == nil {
		t.Fatal("missing file")
	}
}

func TestSensitiveSystemAndBrowserPaths(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("SystemRoot", filepath.Join(tmp, "CustomOS"))
	t.Setenv("WINDIR", filepath.Join(tmp, "LegacyOS"))
	for _, sub := range []string{"customOS/system32/file", "LegacyOS/file", "Library/Keychains/login", "Library/Application Support/Google/Chrome/Default/Cookies", "Library/Application Support/Firefox/Profiles/user/logins", "Library/Safari/History.db"} {
		if !IsSensitivePath(filepath.Join(tmp, sub)) {
			t.Errorf("allowed %s", sub)
		}
	}
	for _, path := range []string{"/System/Library/x", "/etc/passwd", "/proc", "/sys/kernel", "/private/etc/passwd", "/var/run/secrets/token", "C:/Windows/System32/cmd.exe"} {
		if !IsSensitivePath(path) {
			t.Errorf("allowed %s", path)
		}
	}
	for _, path := range []string{"src/system/config.go", "D:/Projects/app/src/system/config.go", "/home/dev/repo/lib/system/boot.dart", "repo/etc/nginx.conf", "/work/repo/system", "/systematic/file", "/work/sys/kernel", "/work/proc/config"} {
		if IsSensitivePath(path) {
			t.Errorf("blocked %s", path)
		}
	}
	if IsSensitivePath(filepath.Join(tmp, "CustomOSNotes", "file")) {
		t.Fatal("matched partial prefix")
	}
}
