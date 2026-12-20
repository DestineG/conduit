package sources

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func Layout(d driver.Driver) driver.SourceLayout {
	if p, ok := d.(driver.LayoutProvider); ok {
		return p.SourceLayout()
	}
	return driver.SourceLayout{Root: filepath.Join(os.TempDir(), "conduit-virtual", d.ID())}
}

func key(path string) string {
	p := filepath.ToSlash(filepath.Clean(path))
	if runtime.GOOS == "windows" {
		p = strings.ToLower(p)
	}
	return p
}

func candidate(id, p, label string, kind model.SourceKind) model.DataSource {
	k := key(p)
	sid := store.SourceID(id, k)
	if label == "" {
		label = "Local"
	}
	if kind != model.SourceKindStandard {
		label += " · " + sid[4:10]
	}
	return model.DataSource{AgentID: id, SourceID: sid, Kind: kind, PathKey: k, RootPath: p, Label: label, Available: true, ScanState: model.ScanStateIdle}
}

func Hash(parts ...string) string {
	h := sha256.New()
	for _, s := range parts {
		fmt.Fprintf(h, "%d:%s", len(s), s)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func SessionID(agent, source, native string) string {
	return "ses_" + Hash("session-v1", agent, source, native)[:32]
}

func allowed(l driver.SourceLayout, p string) bool {
	if !filepath.IsLocal(p) || filepath.Clean(p) != p || strings.ContainsAny(p, ":\x00") || sensitive(p) {
		return false
	}
	parts := strings.Split(filepath.ToSlash(p), "/")
	if len(parts) < 2 || parts[0] != l.Tree {
		return false
	}
	if !l.Transcript {
		return strings.HasSuffix(p, ".jsonl") && filepath.Base(p) != "session_index.jsonl"
	}
	return len(parts) == 5 && parts[2] == ".system_generated" && parts[3] == "logs" && (parts[4] == "transcript.jsonl" || parts[4] == "transcript_full.jsonl")
}
