package vfs

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestUploadIsolationLimitsAndCleanup(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := NewService(st, dir)
	part := func(device, id string, total int64) error {
		_, err := svc.UploadForDevice(device, "gen", id, "sess", "a.txt", "", total, 0, []byte("a"), false, nil)
		return err
	}
	if part("a", "id", 2) != nil || part("b", "id", 2) != nil || part("a", "id2", 2) != nil || part("a", "id3", 2) == nil {
		t.Fatal("device isolation")
	}
	if part("b", "too-big", MaxUploadSizeBytes+1) == nil || part("b", "bad-final", 1) == nil {
		t.Fatal("size validation")
	}
	for i := range 10 {
		if err := part(fmt.Sprint(i), "x", MaxUploadSizeBytes); err != nil {
			t.Fatal(err)
		}
	}
	if part("more", "x", MaxUploadSizeBytes) == nil {
		t.Fatal("global staging budget ignored")
	}
	finalize := func(device string, check func() error) (*UploadChunkResult, error) {
		return svc.UploadForDevice(device, "gen", "id", "sess", "a.txt", "", 2, 1, []byte("b"), true, check)
	}
	results := make(chan *UploadChunkResult, 2)
	for range 2 {
		go func() { r, _ := finalize("a", nil); results <- r }()
	}
	success := 0
	for range 2 {
		if r := <-results; r != nil {
			success++
			if !r.Completed || r.SizeBytes != 2 || r.ReceivedBytes != 2 || r.BlobID == "" || r.SHA256Hex != fmt.Sprintf("%x", sha256.Sum256([]byte("ab"))) {
				t.Fatal(r)
			}
		}
	}
	if success != 1 {
		t.Fatalf("got %d commits", success)
	}
	if _, err := finalize("b", func() error { return errors.New("retired") }); err == nil {
		t.Fatal("unauthorized commit")
	}
	svc.CleanupUploads(time.Now().Add(31 * time.Minute))
	files, _ := filepath.Glob(filepath.Join(svc.InboxDir(), "*", "*.part"))
	if len(files) != 0 || svc.reserved != 0 || len(svc.uploads) != 0 {
		t.Fatal(files, svc.reserved)
	}
	path := filepath.Join(svc.uploadDir("sess"), "upload-orphan.part")
	if err := os.WriteFile(path, []byte("a"), 0600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	NewService(st, dir)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("stale part survived restart")
	}
}
