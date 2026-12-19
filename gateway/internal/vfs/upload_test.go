package vfs

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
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

func TestUploadResumeAndReclaim(t *testing.T) {
	svc, _ := fileService(t)
	chunk := func(id string, offset int64, data string) (*UploadChunkResult, error) {
		return svc.UploadForDevice("device", "gen", id, "s", "a.txt", "", 3, offset, []byte(data), offset+int64(len(data)) == 3, nil)
	}
	for _, id := range []string{"old", "active"} {
		if _, err := chunk(id, 0, "a"); err != nil {
			t.Fatal(err)
		}
	}
	old := svc.uploads[uploadKey{"device", "s", "old"}]
	old.updated = time.Now().Add(-2 * time.Minute)
	if _, err := chunk("active", 1, "b"); err != nil {
		t.Fatal(err)
	}
	if r, err := chunk("active", 0, "a"); err != nil || r.ReceivedBytes != 2 {
		t.Fatal(r, err)
	}
	if _, err := chunk("active", 0, "z"); err == nil {
		t.Fatal("changed bytes accepted")
	}
	if _, err := chunk("new", 0, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(old.tmpPath); !os.IsNotExist(err) {
		t.Fatal("stale part not deleted")
	}
	if r, err := chunk("active", 2, "c"); err != nil || !r.Completed || r.SHA256Hex != fmt.Sprintf("%x", sha256.Sum256([]byte("abc"))) {
		t.Fatal(r, err)
	}
	if svc.reserved != 3 || svc.incomplete["device"] != 1 {
		t.Fatal("incorrect staging accounting")
	}
}

func TestUploadStagingLost(t *testing.T) {
	svc, _ := fileService(t)
	chunk := func(offset int64) error {
		_, err := svc.UploadForDevice("device", "gen", "upload", "session", "a.txt", "", 3, offset, []byte("a"), offset == 2, nil)
		return err
	}
	check := func(err error, message string) {
		t.Helper()
		var de *model.DomainError
		if !errors.As(err, &de) || de.Code != model.ErrorCodeConflict || !de.PreEffect || de.Message != message || de.DetailJSON != `{"reason":"upload_staging_lost"}` {
			t.Fatalf("expected staging loss, got %#v", err)
		}
	}
	check(chunk(1), "upload not started")
	if err := chunk(0); err != nil {
		t.Fatal(err)
	}
	check(chunk(2), "inconsistent upload binding or offset")
	if err := chunk(1); err != nil {
		t.Fatal(err)
	}
}
