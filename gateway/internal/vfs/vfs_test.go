package vfs

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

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
	pf, err := svc.PrepareFileAccess("s1", "README.md", wsDir, nil)
	if err != nil || pf.PreviewText != "hello" {
		t.Fatalf("PrepareFileAccess(README.md) = %+v, %v", pf, err)
	}

	// 2. Sensitive files inside workspace MUST be blocked with FORBIDDEN
	for _, sens := range []string{".env", "auth.json", "id_ed25519"} {
		_, err := svc.PrepareFileAccess("s1", sens, wsDir, nil)
		de, ok := err.(*model.DomainError)
		if !ok || de.Code != model.ErrorCodeForbidden {
			t.Fatalf("expected FORBIDDEN for %s, got %v", sens, err)
		}
	}

	// 3. Missing file INSIDE authorized root -> NOT_FOUND (not FORBIDDEN!)
	_, err = svc.PrepareFileAccess("s1", "does_not_exist.txt", wsDir, nil)
	de, ok := err.(*model.DomainError)
	if !ok || de.Code != model.ErrorCodeNotFound {
		t.Fatalf("expected NOT_FOUND for missing in-root file, got %v", err)
	}

	// 4. File OUTSIDE authorized root -> FORBIDDEN
	_, err = svc.PrepareFileAccess("s1", filepath.Join(outsideDir, "other.txt"), wsDir, nil)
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
	mt, thumb, w, h, _, err := svc.GetImageThumbnail("antigravity:f7c59567", slashPath, "agy-project:long-term", []string{convDir}, 512)
	if err != nil {
		t.Fatalf("GetImageThumbnail failed: %v", err)
	}
	if mt != "image/jpeg" || len(thumb) < 100 || w != 64 || h != 48 {
		t.Fatalf("unexpected thumbnail: mt=%q len=%d w=%d h=%d", mt, len(thumb), w, h)
	}

	pf, err := svc.PrepareFileAccess("antigravity:f7c59567", slashPath, "agy-project:long-term", []string{convDir})
	if err != nil {
		t.Fatalf("PrepareFileAccess failed: %v", err)
	}
	if !pf.IsImage || !pf.CanPreview || pf.BlobID == "" {
		t.Fatalf("unexpected PreparedFile: %+v", pf)
	}
}
