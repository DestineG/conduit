package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWorktreeAndModule(t *testing.T) {
	base := t.TempDir()
	r := NewResolverWithPaths("", nil)
	if r.Resolve(filepath.Join(base, "gone")) != nil {
		t.Fatal("missing directory resolved")
	}
	repo := filepath.Join(base, "repo")
	for _, kind := range []string{"worktrees", "modules"} {
		gd := filepath.Join(repo, ".git", kind, "topic")
		dir := filepath.Join(base, kind)
		for _, p := range []string{gd, dir} {
			if err := os.MkdirAll(p, 0700); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(dir, ".git"), []byte("gitdir: "+gd), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(gd, "HEAD"), []byte("ref: refs/heads/topic"), 0600); err != nil {
			t.Fatal(err)
		}
		want := dir
		if kind == "worktrees" {
			want = repo
		}
		if w := r.Resolve(dir); w == nil || w.CanonicalPath != canonicalPath(want) || w.GitBranch != "topic" {
			t.Fatalf("%s: %+v", kind, w)
		}
	}
}
