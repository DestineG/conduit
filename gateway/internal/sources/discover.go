package sources

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

type Discoverer interface {
	Candidates(context.Context, driver.SourceLayout) []Candidate
}

type Candidate struct{ Path, Label string }
type Standard struct{}

func (Standard) Candidates(_ context.Context, l driver.SourceLayout) []Candidate {
	return []Candidate{{l.Root, "Standard"}}
}

type Custom struct{ Path, Label string }

func (c Custom) Candidates(_ context.Context, l driver.SourceLayout) []Candidate {
	return []Candidate{{c.Path, c.Label}}
}

type ProfileTree struct{ Bases []string }

func dirs(ctx context.Context, p string) []string {
	if ctx.Err() != nil || !filepath.IsAbs(p) || sensitive(p) {
		return nil
	}
	i, e := os.Lstat(p)
	if e != nil || link(i) || !i.IsDir() {
		return nil
	}
	entries, _ := os.ReadDir(p)
	var out []string
	for _, v := range entries {
		if v.IsDir() {
			if i, e := v.Info(); e == nil && !link(i) {
				out = append(out, v.Name())
			}
		}
	}
	return out
}

func (t ProfileTree) Candidates(ctx context.Context, l driver.SourceLayout) []Candidate {
	bases := t.Bases
	if len(bases) == 0 {
		cfg, _ := os.UserConfigDir()
		bases = []string{cfg}
		if runtime.GOOS == "linux" {
			data := os.Getenv("XDG_DATA_HOME")
			if data == "" {
				h, _ := os.UserHomeDir()
				data = filepath.Join(h, ".local/share")
			}
			bases = append(bases, data)
		}
	}
	var out []Candidate
	for _, base := range bases {
		for _, app := range dirs(ctx, base) {
			dir := filepath.Join(base, app)
			for _, col := range dirs(ctx, dir) {
				if !strings.HasSuffix(col, "-accounts") {
					continue
				}
				p := filepath.Join(dir, col)
				for _, id := range dirs(ctx, p) {
					home := filepath.Join(p, id, "home")
					if i, e := os.Lstat(home); e == nil && i.IsDir() && !link(i) {
						out = append(out, Candidate{home, app})
					}
				}
			}
		}
	}
	for _, p := range filepath.SplitList(os.Getenv(l.ExtraEnv)) {
		out = append(out, Candidate{p, "Local"})
	}
	return out
}

var labelRE = regexp.MustCompile("^[[:alpha:]一-龥][[:alnum:]一-龥 _-]{0,31}$")

func Resolve(id string, l driver.SourceLayout, c Candidate, kind model.SourceKind, data string) (model.DataSource, error) {
	if !safe(c.Path, data) {
		return model.DataSource{}, ErrUnsafe
	}
	if !labelRE.MatchString(c.Label) {
		c.Label = "Local"
	}
	root := filepath.Clean(c.Path)
	if kind != model.SourceKindStandard && filepath.Base(root) == l.Tree {
		root = filepath.Dir(root)
	}
	paths := []string{root}
	if kind != model.SourceKindStandard {
		for _, s := range l.Shapes {
			paths = append(paths, filepath.Join(root, s))
		}
	}
	for _, p := range paths {
		real, e := filepath.EvalSymlinks(p)
		if e != nil || !safe(real, data) {
			continue
		}
		d := candidate(id, real, c.Label, kind)
		d.SessionsEnabled = true
		if x, e := Open(d, l, data); e == nil {
			x.Close()
			d.SessionsEnabled = false
			return d, nil
		}
	}
	if kind == model.SourceKindStandard {
		if real, e := filepath.EvalSymlinks(root); e == nil {
			if !safe(real, data) {
				return model.DataSource{}, ErrUnsafe
			}
			root = real
		}
		d := candidate(id, root, "Standard", kind)
		d.Available = l.Tree == ""
		return d, nil
	}
	return model.DataSource{}, ErrUnsafe
}
