package workspace

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
)

// Resolver normalizes raw filesystem paths into canonical gateway Workspace anchors
// and filters out system/sidecar/home/temp directories (returning nil = Unscoped).
type Resolver struct {
	homeDir   string
	tempDirs  []string
	denyExact []string
	denyTrees []string
}

// NewResolver creates a Resolver configured with the current user's home and temp directories.
func NewResolver() *Resolver {
	home, _ := os.UserHomeDir()
	return NewResolverWithPaths(home, []string{os.TempDir(), os.Getenv("TEMP"), os.Getenv("TMP")})
}

// NewResolverWithPaths creates a Resolver with explicit home/temp paths (ideal for unit tests).
func NewResolverWithPaths(homeDir string, tempDirs []string) *Resolver {
	r := &Resolver{}
	if h := canonicalPath(homeDir); h != "" {
		r.homeDir = h
		r.denyExact = append(r.denyExact, normalizeKey(h))
		// #419 Root Cause D: Reject generic home folders as exact workspace roots.
		for _, ex := range []string{"Desktop", "Downloads", "Documents", "AppData"} {
			r.denyExact = append(r.denyExact, normalizeKey(filepath.Join(h, ex)))
		}
		for _, sub := range []string{".conduit", ".gemini", ".codex", ".claude"} {
			r.denyTrees = append(r.denyTrees, normalizeKey(filepath.Join(h, sub)))
		}
		// #419 Root Cause D: Reject Codex desktop temporary directory tree (<Home>/Documents/Codex/**).
		r.denyTrees = append(r.denyTrees, normalizeKey(filepath.Join(h, "Documents", "Codex")))
	}
	seenTemp := make(map[string]bool)
	for _, td := range tempDirs {
		ct := canonicalPath(td)
		if ct == "" {
			continue
		}
		k := normalizeKey(ct)
		if !seenTemp[k] {
			seenTemp[k] = true
			r.tempDirs = append(r.tempDirs, ct)
			r.denyTrees = append(r.denyTrees, k)
		}
	}
	return r
}

// Resolve normalizes rawPath into a Workspace, or returns nil if rawPath is empty
// or matches the deny-list (Unscoped).
func (r *Resolver) Resolve(rawPath string) *model.Workspace {
	rawPath = strings.TrimSpace(rawPath)
	if rawPath == "" {
		return nil
	}
	// Reject virtual/URI paths unless file://
	if strings.HasPrefix(strings.ToLower(rawPath), "file://") {
		rawPath = strings.TrimPrefix(rawPath, "file://")
		if runtime.GOOS == "windows" && strings.HasPrefix(rawPath, "/") && len(rawPath) > 2 && rawPath[2] == ':' {
			rawPath = rawPath[1:]
		}
	}
	clean := canonicalPath(rawPath)
	if clean == "" {
		return nil
	}

	// #388 1(b): If path is inside a denied tree (e.g. ~/.codex/worktrees/<hash>/new-chat),
	// check if it's a git worktree whose parent main repo lies OUTSIDE the deny-list;
	// if so, fold it cleanly into the real main repo; otherwise reject as Unscoped!
	if r.IsDenied(clean) {
		if mainRepo, branch, ok := resolveWorktreeMainRepo(clean); ok && !r.IsDenied(mainRepo) {
			key := normalizeKey(mainRepo)
			display := filepath.Base(mainRepo)
			wsID := "ws_" + ids.HashString(key)
			return &model.Workspace{
				WorkspaceID:   wsID,
				CanonicalPath: mainRepo,
				DisplayName:   display,
				RootDisplay:   shortenDisplay(mainRepo, r.homeDir),
				Kind:          model.WorkspaceKindGit,
				GitBranch:     branch,
				SortKey:       strings.ToLower(display) + "|" + wsID,
			}
		}
		return nil
	}

	kind := model.WorkspaceKindDir
	gitBranch := ""
	if gitTop, branch, ok := findGitToplevel(clean); ok {
		if !r.IsDenied(gitTop) {
			clean = gitTop
			kind = model.WorkspaceKindGit
			gitBranch = branch
		}
	} else if _, err := os.Stat(clean); os.IsNotExist(err) {
		return nil
	}
	if r.IsDenied(clean) {
		return nil
	}

	key := normalizeKey(clean)
	display := filepath.Base(clean)
	if display == "" || display == "." || display == string(filepath.Separator) {
		display = clean
	}
	wsID := "ws_" + ids.HashString(key)

	return &model.Workspace{
		WorkspaceID:   wsID,
		CanonicalPath: clean,
		DisplayName:   display,
		RootDisplay:   shortenDisplay(clean, r.homeDir),
		Kind:          kind,
		GitBranch:     gitBranch,
		SortKey:       strings.ToLower(display) + "|" + wsID,
	}
}

// ResolveVirtual creates a normalized Workspace for a virtual desktop project group
// (e.g. Antigravity "agy-project:<id>" -> "长期维护项目").
func (r *Resolver) ResolveVirtual(virtualID, displayName string) *model.Workspace {
	virtualID = strings.TrimSpace(virtualID)
	displayName = strings.TrimSpace(displayName)
	if virtualID == "" || displayName == "" {
		return nil
	}
	wsID := "ws_" + ids.HashString(strings.ToLower(virtualID))
	return &model.Workspace{
		WorkspaceID:   wsID,
		CanonicalPath: virtualID,
		DisplayName:   displayName,
		RootDisplay:   displayName,
		Kind:          model.WorkspaceKindVirtual,
		SortKey:       strings.ToLower(displayName) + "|" + wsID,
	}
}

// resolveWorktreeMainRepo inspects a directory's .git file (if it is a git worktree)
// and resolves "gitdir: <mainRepo>/.git/worktrees/<name>" back to <mainRepo>.
func resolveWorktreeMainRepo(dir string) (mainRepo string, branch string, ok bool) {
	dotGit := filepath.Join(dir, ".git")
	info, err := os.Stat(dotGit)
	if err != nil || info.IsDir() {
		return "", "", false
	}
	b, err := os.ReadFile(dotGit)
	if err != nil {
		return "", "", false
	}
	line := strings.TrimSpace(string(b))
	if !strings.HasPrefix(line, "gitdir:") {
		return "", "", false
	}
	gd := strings.TrimSpace(strings.TrimPrefix(line, "gitdir:"))
	if !filepath.IsAbs(gd) {
		gd = filepath.Join(dir, gd)
	}
	gd = canonicalPath(gd)
	slashed := filepath.ToSlash(gd)
	idx := strings.Index(strings.ToLower(slashed), "/.git/worktrees/")
	if idx <= 0 {
		return "", "", false
	}
	repoRoot := canonicalPath(filepath.FromSlash(slashed[:idx]))
	if repoRoot == "" {
		return "", "", false
	}
	if _, err := os.Stat(filepath.Join(repoRoot, ".git")); err != nil {
		return "", "", false
	}
	return repoRoot, readGitBranch(filepath.Join(gd, "HEAD")), true
}

// IsDenied reports whether a path belongs to the workspace deny-list (Unscoped).
func (r *Resolver) IsDenied(p string) bool {
	clean := canonicalPath(p)
	if clean == "" {
		return true
	}
	// Reject drive roots (e.g. "C:\", "/")
	if isRootPath(clean) {
		return true
	}
	key := normalizeKey(clean)
	for _, ex := range r.denyExact {
		if key == ex {
			return true
		}
	}
	for _, tree := range r.denyTrees {
		if key == tree || strings.HasPrefix(key, tree+"/") {
			return true
		}
	}
	// #419 Root Cause D: Reject any path under /documents/codex (Codex desktop ephemeral chats).
	if strings.Contains(key, "/documents/codex/") || strings.HasSuffix(key, "/documents/codex") {
		return true
	}
	// Reject any path containing sidecars or .conduit/run segments.
	parts := strings.Split(key, "/")
	for i, seg := range parts {
		if seg == "sidecars" {
			return true
		}
		if seg == ".conduit" && i+1 < len(parts) && parts[i+1] == "run" {
			return true
		}
		if seg == "procx" && i > 0 && parts[i-1] == ".conduit" {
			return true
		}
	}
	return false
}

func isRootPath(p string) bool {
	if p == "/" || p == `\` {
		return true
	}
	// Windows drive root: "C:\" or "C:"
	if len(p) == 3 && p[1] == ':' && (p[2] == '\\' || p[2] == '/') {
		return true
	}
	if len(p) == 2 && p[1] == ':' {
		return true
	}
	return filepath.Dir(p) == p
}

func canonicalPath(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	abs, err := filepath.Abs(raw)
	if err != nil {
		abs = filepath.Clean(raw)
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil && resolved != "" {
		abs = resolved
	}
	abs = filepath.Clean(abs)
	// Normalize Windows drive letter to uppercase.
	if len(abs) >= 2 && abs[1] == ':' && abs[0] >= 'a' && abs[0] <= 'z' {
		abs = strings.ToUpper(abs[:1]) + abs[1:]
	}
	return abs
}

func normalizeKey(p string) string {
	slashed := filepath.ToSlash(p)
	slashed = strings.TrimRight(slashed, "/")
	if runtime.GOOS == "windows" {
		slashed = strings.ToLower(slashed)
	}
	return slashed
}

func shortenDisplay(p, home string) string {
	if home != "" {
		hk := normalizeKey(home)
		pk := normalizeKey(p)
		if strings.HasPrefix(pk, hk+"/") {
			rel := p[len(home):]
			return "~" + rel
		}
	}
	return p
}

// findGitToplevel walks upward from dir looking for a .git directory or file.
func findGitToplevel(start string) (toplevel string, branch string, ok bool) {
	cur := start
	if info, err := os.Stat(cur); err == nil && !info.IsDir() {
		cur = filepath.Dir(cur)
	}
	for {
		dotGit := filepath.Join(cur, ".git")
		if info, err := os.Stat(dotGit); err == nil {
			headPath := filepath.Join(dotGit, "HEAD")
			if !info.IsDir() {
				if main, branch, ok := resolveWorktreeMainRepo(cur); ok && main != "" {
					return main, branch, true
				}
				// Git worktree or submodule: ".git" file contains "gitdir: <path>"
				if b, err := os.ReadFile(dotGit); err == nil {
					line := strings.TrimSpace(string(b))
					if strings.HasPrefix(line, "gitdir:") {
						gd := strings.TrimSpace(strings.TrimPrefix(line, "gitdir:"))
						if !filepath.IsAbs(gd) {
							gd = filepath.Join(cur, gd)
						}
						headPath = filepath.Join(gd, "HEAD")
					}
				}
			}
			branch = readGitBranch(headPath)
			return canonicalPath(cur), branch, true
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", "", false
		}
		cur = parent
	}
}

func readGitBranch(headPath string) string {
	raw, err := os.ReadFile(headPath)
	if err != nil {
		return ""
	}
	line := strings.TrimSpace(string(raw))
	const prefix = "ref: refs/heads/"
	if strings.HasPrefix(line, prefix) {
		return strings.TrimPrefix(line, prefix)
	}
	if len(line) >= 7 {
		return line[:7]
	}
	return ""
}
