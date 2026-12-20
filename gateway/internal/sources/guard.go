package sources

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/conduit-dev/conduit/gateway/internal/vfs"
)

var ErrUnsafe = errors.New("invalid source path")

func sensitive(p string) bool {
	if vfs.IsSensitivePath(p) {
		return true
	}
	for _, part := range strings.Split(strings.ToLower(filepath.ToSlash(p)), "/") {
		if strings.Contains(part, "credential") || strings.Contains(part, "token") || strings.Contains(part, "secret") || strings.HasSuffix(part, " ") || strings.HasSuffix(part, ".") || part == ".env" || part == "auth.json" || part == "config.toml" || part == "session_index.jsonl" {
			return true
		}
		switch filepath.Ext(part) {
		case ".key", ".db", ".sqlite":
			return true
		}
	}
	return false
}

func within(base, p string) bool {
	if base == "" {
		return false
	}
	rel, e := filepath.Rel(base, p)
	return e == nil && filepath.IsLocal(rel)
}

func safe(p, data string) bool {
	if !filepath.IsAbs(p) || strings.HasPrefix(filepath.ToSlash(p), "//") || strings.ContainsAny(p[len(filepath.VolumeName(p)):], "\x00:") || filepath.Dir(filepath.Clean(p)) == filepath.Clean(p) || sensitive(p) || network(p) {
		return false
	}
	if data != "" {
		if real, e := filepath.EvalSymlinks(data); e == nil && (within(real, p) || within(p, real)) {
			return false
		}
	}
	home, _ := os.UserHomeDir()
	if key(p) == key(home) || within(data, p) || data != "" && within(p, data) {
		return false
	}
	for _, dir := range []string{"/usr", "/bin", "/dev", "/boot", "/sbin", "/etc", "/proc", "/sys", "/System", "/Library", "/Applications", os.Getenv("SystemRoot"), os.Getenv("ProgramFiles"), os.Getenv("ProgramData")} {
		if within(dir, p) {
			return false
		}
	}
	return true
}

type Root struct {
	r *os.Root
	l driver.SourceLayout
}

func Open(d model.DataSource, l driver.SourceLayout, data string) (*Root, error) {
	if !d.SessionsEnabled && !d.UsageEnabled || l.Tree == "" || !safe(d.RootPath, data) {
		return nil, ErrUnsafe
	}
	real, e := filepath.EvalSymlinks(d.RootPath)
	if e != nil || !safe(real, data) || key(real) != d.PathKey {
		return nil, ErrUnsafe
	}
	info, e := os.Lstat(real)
	if e != nil || !info.IsDir() || link(info) {
		return nil, ErrUnsafe
	}
	r, e := os.OpenRoot(real)
	if e != nil {
		return nil, ErrUnsafe
	}
	v, e := r.Stat(".")
	if e != nil || !os.SameFile(v, info) {
		r.Close()
		return nil, ErrUnsafe
	}
	x := &Root{r, l}
	if _, err := x.check(l.Tree, true); err != nil {
		x.Close()
		return nil, ErrUnsafe
	}
	return x, nil
}

func (x *Root) Close() { x.r.Close() }
func (x *Root) check(p string, dir bool) (fs.FileInfo, error) {
	if !filepath.IsLocal(p) || sensitive(p) {
		return nil, ErrUnsafe
	}
	cur := ""
	var i fs.FileInfo
	var err error
	for _, part := range strings.Split(filepath.ToSlash(p), "/") {
		cur = filepath.Join(cur, part)
		i, err = x.r.Lstat(cur)
		if err != nil || link(i) {
			return nil, ErrUnsafe
		}
	}
	if dir != i.IsDir() || !dir && !i.Mode().IsRegular() {
		return nil, ErrUnsafe
	}
	return i, nil
}

func (x *Root) File(p string) (*os.File, string, error) {
	if !allowed(x.l, p) {
		return nil, "", ErrUnsafe
	}
	i, e := x.check(p, false)
	if e != nil {
		return nil, "", ErrUnsafe
	}
	f, e := x.r.Open(p)
	if e != nil {
		return nil, "", ErrUnsafe
	}
	after, e := f.Stat()
	id, err := identity(f)
	if e != nil || err != nil || !os.SameFile(i, after) || !after.Mode().IsRegular() {
		f.Close()
		return nil, "", ErrUnsafe
	}
	return f, id, nil
}

func (x *Root) Walk(ctx context.Context, visit func(string, fs.FileInfo) bool) error {
	return x.walk(ctx, x.l.Tree, visit)
}

func (x *Root) walk(ctx context.Context, start string, visit func(string, fs.FileInfo) bool) error {
	return fs.WalkDir(x.r.FS(), filepath.ToSlash(start), func(p string, d fs.DirEntry, e error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if e != nil {
			return e
		}
		p = filepath.FromSlash(p)
		if d.IsDir() {
			if _, e := x.check(p, true); e != nil {
				return fs.SkipDir
			}
			if x.l.Transcript {
				parts := strings.Split(filepath.ToSlash(p), "/")
				if len(parts) > 4 || len(parts) >= 3 && parts[2] != ".system_generated" || len(parts) == 4 && parts[3] != "logs" {
					return fs.SkipDir
				}
			}
		} else if allowed(x.l, p) {
			if i, e := x.check(p, false); e == nil && !visit(p, i) {
				return fs.SkipAll
			}
		}
		return nil
	})
}

func legacy(st *store.Store, data string, rec model.SessionRecord, l driver.SourceLayout) (*Root, error) {
	loc, e := st.GetHistoryLocator(rec.SessionID, rec.NativeID)
	if e != nil || loc.NativeID != rec.NativeID || loc.SessionID != rec.SessionID || l.Transcript {
		return nil, ErrUnsafe
	}
	r, e := os.OpenRoot(data)
	if e != nil {
		return nil, ErrUnsafe
	}
	defer r.Close()
	p := filepath.Join("accounts", rec.AgentID, loc.HomeLeaf)
	x := Root{r, l}
	if _, e = x.check(p, true); e != nil {
		return nil, ErrUnsafe
	}
	child, e := r.OpenRoot(p)
	if e != nil {
		return nil, ErrUnsafe
	}
	f, e := child.Open(".")
	if e != nil {
		child.Close()
		return nil, ErrUnsafe
	}
	defer f.Close()
	if id, e := store.HistoryRootIdentity(f); e != nil || id != loc.RootIdentity {
		child.Close()
		return nil, ErrUnsafe
	}
	return &Root{child, l}, nil
}
