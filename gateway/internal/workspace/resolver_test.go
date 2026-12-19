package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolverDenyList(t *testing.T) {
	tmp := canonicalPath(t.TempDir())
	home := filepath.Join(tmp, "homeuser")
	tempDir := filepath.Join(tmp, "temp")
	_ = os.MkdirAll(home, 0o700)
	_ = os.MkdirAll(tempDir, 0o700)

	r := NewResolverWithPaths(home, []string{tempDir})

	denied := []string{
		"",
		home,
		filepath.Join(home, ".conduit"),
		filepath.Join(home, ".conduit", "run", "codex"),
		filepath.Join(home, ".gemini"),
		filepath.Join(home, ".gemini", "antigravity", "sidecars", "conduit"),
		filepath.Join(home, ".codex"),
		filepath.Join(home, ".claude"),
		filepath.Join(home, "Desktop"),
		filepath.Join(home, "Downloads"),
		filepath.Join(home, "Documents"),
		filepath.Join(home, "AppData"),
		filepath.Join(home, "Documents", "Codex", "2026-11-15", "new-chat"),
		tempDir,
		filepath.Join(tempDir, "nested"),
		filepath.Join(home, ".conduit", "sidecars"), filepath.Join(home, ".conduit", "procx"),
	}
	for _, p := range denied {
		if ws := r.Resolve(p); !r.IsDenied(p) || ws != nil {
			t.Errorf("expected path %q to be denied (Unscoped), got %+v", p, ws)
		}
	}
}

func TestResolverGitToplevelAndCaseFold(t *testing.T) {
	tmp := canonicalPath(t.TempDir())
	home := filepath.Join(tmp, "home")
	repo := filepath.Join(tmp, "projects", "conduit")
	sub := filepath.Join(repo, "gateway", "internal")
	_ = os.MkdirAll(filepath.Join(repo, ".git"), 0o700)
	_ = os.WriteFile(filepath.Join(repo, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0o600)
	_ = os.MkdirAll(sub, 0o700)

	r := NewResolverWithPaths(home, nil)
	ws1 := r.Resolve(sub)
	ws2 := r.Resolve(repo)
	if ws1 == nil || ws2 == nil {
		t.Fatalf("expected non-nil workspaces: ws1=%v ws2=%v", ws1, ws2)
	}
	if ws1.WorkspaceID != ws2.WorkspaceID {
		t.Fatalf("expected subdir and repo root to share workspace_id: %s vs %s", ws1.WorkspaceID, ws2.WorkspaceID)
	}
	if ws1.DisplayName != "conduit" {
		t.Fatalf("expected display_name=conduit, got %q", ws1.DisplayName)
	}
	if ws1.GitBranch != "main" {
		t.Fatalf("expected git_branch=main, got %q", ws1.GitBranch)
	}

	// #388 1(b): Codex worktree inside ~/.codex/worktrees/<hash>/new-chat:
	// (1) Without external main repo -> denied (nil / Unscoped)
	orphanWT := filepath.Join(home, ".codex", "worktrees", "abc123", "new-chat")
	_ = os.MkdirAll(orphanWT, 0o700)
	if ws := r.Resolve(orphanWT); ws != nil {
		t.Fatalf("expected orphan ~/.codex/worktrees/*/new-chat to be Unscoped, got %+v", ws)
	}
	// (2) With .git worktree pointing to external real repo -> folds into real repo!
	linkedWT := filepath.Join(home, ".codex", "worktrees", "def456", "new-chat")
	_ = os.MkdirAll(linkedWT, 0o700)
	wtGitDir := filepath.Join(repo, ".git", "worktrees", "def456")
	_ = os.MkdirAll(wtGitDir, 0o700)
	_ = os.WriteFile(filepath.Join(wtGitDir, "HEAD"), []byte("ref: refs/heads/feat\n"), 0o600)
	_ = os.WriteFile(filepath.Join(linkedWT, ".git"), []byte("gitdir: "+wtGitDir+"\n"), 0o600)
	wsFolded := r.Resolve(linkedWT)
	if wsFolded == nil || wsFolded.WorkspaceID != ws2.WorkspaceID {
		t.Fatalf("expected linked worktree to fold into %s, got %+v", ws2.WorkspaceID, wsFolded)
	}
}

func TestMissingWorktreeMain(t *testing.T) {
	dir := t.TempDir()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".git"), []byte("gitdir: "+filepath.Join(root, ".git", "worktrees", "gone")), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := resolveWorktreeMainRepo(dir); ok {
		t.Fatal("missing main .git accepted")
	}
}

func TestProjectNamesAreNotAppData(t *testing.T) {
	root := t.TempDir()
	r := NewResolverWithPaths(root, nil)
	for _, sub := range []string{"sidecars/api", "Documents/Codex/docs", ".conduit/run", ".conduit/procx"} {
		path := filepath.Join(root, "work", "myrepo", sub)
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
		if r.Resolve(path) == nil {
			t.Errorf("rejected project %s", path)
		}
	}
}
