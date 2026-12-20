package archtest

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/platform/procx"
)

func TestCoreDriverLiterals(t *testing.T) {
	for _, dir := range []string{"kernel", "agent", "sources", "quota", "usage"} {
		paths, err := filepath.Glob(filepath.Join("..", dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range paths {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(file, func(n ast.Node) bool {
				if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					s, _ := strconv.Unquote(lit.Value)
					switch s {
					case "antigravity", "codex", "agy-project:":
						t.Errorf("%v: driver literal %q in core", fs.Position(lit.Pos()), s)
					}
				}
				return true
			})
		}
	}
}

func TestPersonalPaths(t *testing.T) {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	raw, _, err := procx.RunOutput(t.Context(), procx.Spec{
		Path: "git", Dir: root,
		Args: []string{
			"ls-files", "-z", "--",
			"gateway", "mobile/lib", "mobile/test", "mobile/android", "deploy", "integrations", ".github",
			":(exclude)gateway/internal/archtest/boundaries_test.go",
			":(exclude,glob)**/gen/proto/**", ":(exclude,glob)**/build/**",
			":(exclude,glob)**/.dart_tool/**", ":(exclude,glob)**/.gradle/**",
		},
	})
	if err != nil {
		if _, statErr := os.Stat(filepath.Join(root, ".git")); os.IsNotExist(statErr) {
			t.Skip("source archive")
		}
		t.Fatal(err)
	}
	for _, name := range bytes.Split(raw, []byte{0}) {
		path := string(name)
		if path == "" || filepath.Ext(path) == ".pb" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.IndexByte(b, 0) >= 0 {
			continue // Binary file.
		}
		s := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(string(b), "\\", "/"), "//", "/"))
		for _, bad := range []string{"c:/users/six", "d:/projects/tools/conduit", "phone-clash.yaml", "172.27.0.80"} {
			if strings.Contains(s, bad) {
				t.Errorf("personal fixture in %s", path)
			}
		}
	}
}
