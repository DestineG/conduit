package vfs

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	conduitv3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"google.golang.org/protobuf/proto"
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
	ch, err := readOpenChunk(changingFile{f}, f.Name(), "text/plain", 0, 4, fileVersionTag(info.Size(), info.ModTime().UnixNano()), info)
	if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeConflict || ch != nil {
		t.Fatalf("chunk %+v: %v", ch, err)
	}
}

func TestChunkRejectsDifferentOpenedFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "original")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	expected, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	other, err := os.CreateTemp(root, "replacement")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	ch, err := readOpenChunk(other, path, "text/plain", 0, 4, "", expected)
	if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeForbidden || ch != nil {
		t.Fatalf("unexpected file identity accepted: chunk %+v, error %v", ch, err)
	}
}

func TestPreviewTextUTF8(t *testing.T) {
	s, root := fileService(t)
	prefix := strings.Repeat("中", MaxPreviewBytes/3)
	for _, tc := range []struct{ name, raw, want string }{
		{"split", prefix + "文", prefix},
		{"invalid", "before\xffafter", "before\uFFFDafter"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(root, tc.name+".txt")
			if err := os.WriteFile(path, []byte(tc.raw), 0600); err != nil {
				t.Fatal(err)
			}
			p := prepareTestFile(t, s, path)
			if !utf8.ValidString(p.PreviewText) || p.PreviewText != tc.want {
				t.Fatalf("unexpected UTF-8 preview of length %d", len(p.PreviewText))
			}
			if _, err := proto.Marshal(&conduitv3.PrepareFileAccessResponse{PreviewText: p.PreviewText}); err != nil {
				t.Fatal(err)
			}
			var data []byte
			for {
				_, chunk, _, next, eof, err := s.FetchBlob("owner", p.BlobID, uint64(len(data)), uint32(len(tc.raw)))
				if err != nil || len(chunk) > DefaultChunkBytes || next != uint64(len(data)+len(chunk)) || (!eof && len(chunk) == 0) {
					t.Fatalf("invalid chunk: %d, %d, %v", len(chunk), next, err)
				}
				data = append(data, chunk...)
				if eof {
					break
				}
			}
			if string(data) != tc.raw {
				t.Fatal("raw content mismatch")
			}
		})
	}
}

func TestPreparedFileRedirect(t *testing.T) {
	for _, kind := range []string{"leaf", "parent"} {
		t.Run(kind, func(t *testing.T) {
			s, root := fileService(t)
			dir, outside := filepath.Join(root, "docs"), t.TempDir()
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			path, target := filepath.Join(dir, "note.txt"), filepath.Join(outside, "note.txt")
			for _, name := range []string{path, target} {
				if err := os.WriteFile(name, []byte("text"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			p := prepareTestFile(t, s, path)
			if kind == "parent" {
				path, target = dir, outside
			}
			if err := os.Rename(path, path+".old"); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, path); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
			base, _, _, _ := parseFileBlobID(p.BlobID)
			for _, id := range []string{base, p.BlobID} {
				requireFetchError(t, s, "owner", id, 0, model.ErrorCodeForbidden)
			}
		})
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
	if _, _, _, _, _, err := s.FetchBlob("owner", id, 0, 2); err == nil {
		t.Fatal("missing storage error")
	} else if _, ok := err.(*model.DomainError); ok {
		t.Fatalf("masked storage error: %v", err)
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

func TestThumbnailRawBudget(t *testing.T) {
	s, root := fileService(t)
	for _, size := range []int{512 << 10, 512<<10 + 1} {
		if err := os.WriteFile(filepath.Join(root, "bad.png"), make([]byte, size), 0600); err != nil {
			t.Fatal(err)
		}
		_, data, _, _, _, err := s.GetImageThumbnail("s", "bad.png", root, nil, nil, 32)
		if size == 512<<10 && (err != nil || len(data) != size) || size > 512<<10 && (err == nil || len(data) > 0) {
			t.Fatal(size, len(data), err)
		}
	}
}
