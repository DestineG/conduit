package vfs

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func fileService(t *testing.T) (*Service, string) {
	t.Helper()
	root := t.TempDir()
	st, err := store.Open(filepath.Join(root, "store.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return NewService(st, root), root
}

func prepareTestFile(t *testing.T, s *Service, path string) *PreparedFile {
	t.Helper()
	p, err := s.PrepareFileAccess("owner", filepath.Base(path), filepath.Dir(path), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func requireFetchError(t *testing.T, s *Service, sid, id string, offset uint64, code model.ErrorCode) {
	t.Helper()
	_, data, _, _, _, err := s.FetchBlob(sid, id, offset, 2)
	de, ok := err.(*model.DomainError)
	if !ok || de.Code != code || len(data) != 0 {
		t.Fatalf("fetch %q: data %q, error %v, want %v", id, data, err, code)
	}
	if code == model.ErrorCodeConflict && de.Message != "文件已更新，请重新下载" {
		t.Fatal(de.Message)
	}
}

func TestPreparedFileVersions(t *testing.T) {
	s, root := fileService(t)
	path := filepath.Join(root, "note.txt")
	stamp := time.Unix(1700000000, 0)
	var base, previous string
	for i, content := range []string{"abcd", "efgh", "efghijkl", ""} {
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		// Only mtime changes for the first edit. The next edit changes size alone.
		if i == 1 {
			stamp = stamp.Add(time.Minute)
		}
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
		p := prepareTestFile(t, s, path)
		if i == 0 {
			base = "file_" + ids.HashString("owner|"+p.ResolvedPath)
		}
		key, tag, versioned, ok := parseFileBlobID(p.BlobID)
		if !ok || !versioned || key != base || len(tag) != 24 || previous == p.BlobID {
			t.Fatalf("unexpected handle %q after %q", p.BlobID, previous)
		}
		if again := prepareTestFile(t, s, path); again.BlobID != p.BlobID {
			t.Fatal("unstable handle")
		}
		if previous != "" {
			requireFetchError(t, s, "owner", previous, 2, model.ErrorCodeConflict)
		}
		if _, err := s.st.GetBlobFile(p.BlobID); err == nil {
			t.Fatal("wire handle persisted")
		}
		row, err := s.st.GetBlobFile(base)
		if err != nil || row.SizeBytes != int64(len(content)) || row.FilePath != p.ResolvedPath {
			t.Fatalf("row %+v: %v", row, err)
		}
		_, data, total, next, eof, err := s.FetchBlob("owner", p.BlobID, 0, 2)
		if err != nil || string(data) != content[:min(2, len(content))] || total != uint64(len(content)) || next != uint64(len(data)) || eof != (len(content) <= 2) {
			t.Fatalf("chunk %q %d %d %t: %v", data, total, next, eof, err)
		}
		_, data, _, _, eof, err = s.FetchBlob("owner", base, 0, 0)
		if err != nil || string(data) != content || !eof {
			t.Fatalf("legacy read %q: %v", data, err)
		}
		previous = p.BlobID
	}
	db, err := sql.Open("sqlite", filepath.Join(root, "store.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM blob_files").Scan(&count); err != nil || count != 1 {
		t.Fatalf("blob_files count %d: %v", count, err)
	}
}

// Mutate the open file deterministically between ReadAt and the post-read Stat.
type changingFile struct{ *os.File }

func (f changingFile) ReadAt(p []byte, off int64) (int, error) {
	n, err := f.File.ReadAt(p, off)
	if err != nil {
		return n, err
	}
	return n, f.Truncate(1)
}

func TestChangeDuringChunk(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "change")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString("original"); err != nil {
		t.Fatal(err)
	}
	info, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	ch, err := readOpenChunk(changingFile{f}, f.Name(), "text/plain", 0, 4, fileVersionTag(info.Size(), info.ModTime().UnixNano()))
	if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeConflict || ch != nil {
		t.Fatalf("chunk %+v: %v", ch, err)
	}
}

func TestFileHandleGuards(t *testing.T) {
	s, root := fileService(t)
	path := filepath.Join(root, "broken.png")
	if err := os.WriteFile(path, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	_, _, _, _, id, err := s.GetImageThumbnail("owner", filepath.Base(path), root, nil, nil, 32)
	if err != nil {
		t.Fatal(err)
	}
	base, ver, versioned, ok := parseFileBlobID(id)
	if !ok || !versioned || id != prepareTestFile(t, s, path).BlobID {
		t.Fatalf("fallback %q", id)
	}
	if b, v, versioned, ok := parseFileBlobID(base); !ok || b != base || v != "" || versioned {
		t.Fatal("invalid legacy parse")
	}
	for _, handle := range []string{base, id} {
		for _, sid := range []string{"", "other"} {
			requireFetchError(t, s, sid, handle, 0, model.ErrorCodeForbidden)
		}
		if _, err := s.ResolveUpload("owner", handle); err == nil {
			t.Fatalf("resolved preview %q as upload", handle)
		}
	}
	for _, bad := range []string{"file_", "file_" + strings.Repeat("A", 24), base + "0", base + ".v1.bad", base + ".v2." + ver, base + ".v1." + strings.Repeat("F", 24), id + "0", id + "/../secret", id + "\n"} {
		requireFetchError(t, s, "owner", bad, 0, model.ErrorCodeForbidden)
	}
	if _, _, _, ok := parseFileBlobID("att_" + strings.Repeat("a", 24)); ok {
		t.Fatal("parsed upload")
	}
	secret := filepath.Join(root, ".env")
	if err := os.WriteFile(secret, []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	for key, target := range map[string]string{
		baseFileBlobID("owner", secret):        secret,
		baseFileBlobID("owner", path+".other"): path,
	} {
		if err := s.st.PutBlobFile(&store.BlobFileRecord{BlobID: key, SessionID: "owner", FilePath: target}); err != nil {
			t.Fatal(err)
		}
		requireFetchError(t, s, "owner", key, 0, model.ErrorCodeForbidden)
	}
	if err := s.st.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PrepareFileAccess("owner", filepath.Base(path), root, nil, nil); err == nil {
		t.Fatal("missing registration error")
	}
	if _, _, _, _, _, err := s.GetImageThumbnail("owner", filepath.Base(path), root, nil, nil, 32); err == nil {
		t.Fatal("missing fallback registration error")
	}
}

func TestExplicitFileMIME(t *testing.T) {
	for ext, want := range map[string]string{
		"apk": "application/vnd.android.package-archive", "pdf": "application/pdf", "zip": "application/zip",
		"csv": "text/csv", "svg": "image/svg+xml", "gif": "image/gif", "md": "text/markdown", "markdown": "text/markdown",
		"json": "application/json", "png": "image/png", "jpg": "image/jpeg", "jpeg": "image/jpeg", "webp": "image/webp",
		"txt": "text/plain", "log": "text/plain",
	} {
		if got := detectMime("file." + strings.ToUpper(ext)); got != want {
			t.Errorf("%s: got %q, want %q", ext, got, want)
		}
	}
}
