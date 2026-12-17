package archtest

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func isGeneratedProtoDir(path string) bool {
	return filepath.Clean(path) == filepath.Join("..", "gen", "proto")
}

func TestFileSizeExclusion(t *testing.T) {
	for path, want := range map[string]bool{
		"../gen/proto":        true,
		"../gen":              false,
		"../driver/gen":       false,
		"../driver/gen/proto": false,
	} {
		if isGeneratedProtoDir(path) != want {
			t.Errorf("unexpected file size exclusion for %s", path)
		}
	}
}

func TestInternalFileSize(t *testing.T) {
	err := filepath.WalkDir("..", func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if isGeneratedProtoDir(p) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") || p == filepath.Join("..", "store", "migrate.go") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if n := bytes.Count(bytes.TrimSuffix(b, []byte("\n")), []byte("\n")) + 1; n > 700 {
			t.Errorf("%s has %d lines, limit 700", p, n)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
