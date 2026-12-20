package sources

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestProfileAndAllowlist(t *testing.T) {
	base, data := t.TempDir(), t.TempDir()
	home := filepath.Join(base, "Container", "example-accounts", "person@example.com", "home")
	l := driver.SourceLayout{Tree: "sessions"}
	if e := os.MkdirAll(filepath.Join(home, l.Tree), 0700); e != nil {
		t.Fatal(e)
	}
	candidates := (ProfileTree{Bases: []string{base}}).Candidates(t.Context(), l)
	if len(candidates) != 1 {
		t.Fatal(candidates)
	}
	d, e := Resolve("driver", l, candidates[0], model.SourceKindDiscovered, data)
	if e != nil || !strings.HasPrefix(d.Label, "Container · ") || strings.Contains(d.Label, "person") {
		t.Fatal(d, e)
	}
	if _, e := Open(d, l, data); e == nil {
		t.Fatal("opened disabled source")
	}
	d.UsageEnabled = true
	r, e := Open(d, l, data)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	for _, p := range []string{"auth.json", "sessions/config.toml", "sessions/session_index.jsonl", "sessions/credentials.jsonl", "sessions/.env", "sessions/foo.jsonl:bar", "../sessions/x.jsonl", "sessions/a.db"} {
		if f, _, err := r.File(filepath.FromSlash(p)); err == nil {
			f.Close()
			t.Fatal(p)
		}
	}
	p := filepath.Join(l.Tree, "file.jsonl")
	if err := os.WriteFile(filepath.Join(home, p), nil, 0600); err != nil {
		t.Fatal(err)
	}
	f, id, e := r.File(p)
	if e != nil || id == "" {
		t.Fatal(e, id)
	}
	f.Close()
	for _, alt := range []string{"hard.jsonl", "link.jsonl"} {
		dest := filepath.Join(home, l.Tree, alt)
		link := os.Link
		if alt == "link.jsonl" {
			link = os.Symlink
		}
		if link(filepath.Join(home, p), dest) == nil {
			if f, _, e := r.File(filepath.Join(l.Tree, alt)); e == nil {
				f.Close()
				t.Fatal(alt)
			}
			if err := os.Remove(dest); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, v := range []string{"relative", home + "/../home", home + "\x00", home + ":stream", data, filepath.Join(data, "cache"), filepath.VolumeName(home) + string(filepath.Separator)} {
		if safe(v, data) {
			t.Error(v)
		}
	}
}

func TestTranscriptOnly(t *testing.T) {
	l := driver.SourceLayout{Tree: "brain", Transcript: true}
	for _, v := range []string{"transcript.jsonl", "transcript_full.jsonl", "output.jsonl", "auth.json", "transcript.jsonl:meta"} {
		if allowed(l, filepath.Join("brain", "conversation", ".system_generated", "logs", v)) != (v == "transcript.jsonl" || v == "transcript_full.jsonl") {
			t.Error(v)
		}
	}
}
