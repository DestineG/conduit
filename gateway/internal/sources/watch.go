package sources

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// Watch caches metadata paths only. Every visit revalidates its path under
// the current root. Session and usage readers hold separate instances.
type Watch struct{ bySource sync.Map }
type recent struct {
	gen   uint64
	swept time.Time
	paths []string
}

func (w *Watch) Walk(ctx context.Context, x *Root, d model.DataSource, gen uint64, full bool, visit func(string, os.FileInfo) bool) error {
	cached, _ := w.bySource.Load(d.SourceID)
	prior, _ := cached.(recent)
	if full || prior.gen != gen || time.Since(prior.swept) >= 30*time.Second {
		type stamp struct {
			path string
			ms   int64
		}
		var files []stamp
		e := x.Walk(ctx, func(path string, i os.FileInfo) bool {
			files = append(files, stamp{path, i.ModTime().UnixMilli()})
			return visit(path, i)
		})
		if e != nil || ctx.Err() != nil {
			return e
		}
		sort.Slice(files, func(i, j int) bool { return files[i].ms > files[j].ms })
		next := recent{gen: gen, swept: time.Now()}
		for i, info := range files {
			if i >= 64 && info.ms < next.swept.Add(-time.Hour).UnixMilli() {
				break
			}
			next.paths = append(next.paths, info.path)
		}
		w.bySource.Store(d.SourceID, next)
		return nil
	}
	seen := make(map[string]bool)
	for _, p := range prior.paths {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if i, e := x.check(p, false); e == nil {
			seen[p] = true
			if !visit(p, i) {
				return nil
			}
		}
	}
	if x.l.Transcript {
		return nil
	}
	today := filepath.Join(x.l.Tree, time.Now().Format("2006/01/02"))
	if _, err := x.check(today, true); err != nil {
		return nil
	}
	return x.walk(ctx, today, func(p string, i os.FileInfo) bool { return seen[p] || visit(p, i) })
}
