package archtest

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const modulePrefix = "github.com/conduit-dev/conduit/gateway/"

// TestArchitectureDAGAndGuards enforces all Conduit v3 package dependency boundaries:
// 1. ONLY internal/platform/procx may import os/exec.
// 2. internal/model has ZERO proto and ZERO IO imports (os, net, database/sql, os/exec).
// 3. internal/driver/** NEVER imports store, kernel, account, projection, vfs, access, api, or gen/proto.
// 4. internal/access NEVER imports conduit/v3 or business packages (kernel, driver, account, projection, vfs, api).
// 5. internal/api is the ONLY package importing gen/proto/conduit/v3.
// 6. ZERO legacy conduit/v2 or internal/core / internal/adapter imports anywhere.
func TestArchitectureDAGAndGuards(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve gateway root: %v", err)
	}
	fset := token.NewFileSet()

	err = filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "gen" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		rel, _ := filepath.Rel(root, path)
		relSlash := filepath.ToSlash(rel)
		pkgDir := filepath.ToSlash(filepath.Dir(rel))

		file, parseErr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if parseErr != nil {
			t.Errorf("parse %s: %v", relSlash, parseErr)
			return nil
		}

		// Rule 7 (#486): In internal/kernel/*.go (non-test), DerivePhase( is strictly forbidden outside
		// reduce.go (updatePhase / BuildSessionRow) so control-plane logic NEVER branches on display phase!
		if pkgDir == "internal/kernel" && filepath.Base(path) != "reduce.go" {
			if raw, rErr := os.ReadFile(path); rErr == nil {
				if strings.Contains(string(raw), "DerivePhase(") {
					t.Errorf("ARCH VIOLATION [display-control-isolation]: %s calls DerivePhase( directly; use CanDispatchNow / control-plane predicates instead", relSlash)
				}
			}
		}

		// Rule 8 (#520): In internal/kernel/*.go (non-test), constructing Kind: FGDispatching is strictly
		// allowed ONLY inside beginDispatchLocked (single dispatch primitive)!
		if pkgDir == "internal/kernel" {
			if raw, rErr := os.ReadFile(path); rErr == nil {
				content := string(raw)
				lines := strings.Split(content, "\n")
				inBeginDispatch := false
				for idx, line := range lines {
					if strings.HasPrefix(line, "func (k *Kernel) beginDispatchLocked(") {
						inBeginDispatch = true
					} else if inBeginDispatch && strings.HasPrefix(line, "func ") {
						inBeginDispatch = false
					}
					if !inBeginDispatch && strings.Contains(line, "Kind:") && strings.Contains(line, "FGDispatching") {
						t.Errorf("ARCH VIOLATION [single-dispatch-primitive]: %s:%d constructs FGDispatching outside beginDispatchLocked", relSlash, idx+1)
					}
				}
			}
		}

		for _, imp := range file.Imports {
			impPath := strings.Trim(imp.Path.Value, `"`)

			// Rule 1: os/exec allowed ONLY in internal/platform/procx
			if impPath == "os/exec" && pkgDir != "internal/platform/procx" {
				t.Errorf("ARCH VIOLATION [os/exec]: %s imports os/exec (only internal/platform/procx is allowed)", relSlash)
			}

			// Rule 6: Zero legacy imports
			if strings.Contains(impPath, "conduit/v2") ||
				strings.HasPrefix(impPath, modulePrefix+"internal/core") ||
				strings.HasPrefix(impPath, modulePrefix+"internal/adapter") ||
				strings.HasPrefix(impPath, modulePrefix+"internal/transport") {
				t.Errorf("ARCH VIOLATION [legacy]: %s imports legacy package %s", relSlash, impPath)
			}

			// Rule 5: Only internal/api may import gen/proto/conduit/v3
			if strings.Contains(impPath, "gen/proto/conduit/v3") && pkgDir != "internal/api" {
				t.Errorf("ARCH VIOLATION [v3-proto]: %s imports %s (only internal/api is allowed)", relSlash, impPath)
			}

			// Rule 2: internal/model zero IO & zero proto
			if pkgDir == "internal/model" {
				if impPath == "os" || impPath == "net" || impPath == "net/http" || impPath == "database/sql" || strings.Contains(impPath, "gen/proto") {
					t.Errorf("ARCH VIOLATION [model-purity]: %s imports %s", relSlash, impPath)
				}
			}

			// Rule 3: internal/driver/** isolation
			if pkgDir == "internal/driver" || strings.HasPrefix(pkgDir, "internal/driver/") {
				forbidden := []string{
					modulePrefix + "internal/store",
					modulePrefix + "internal/kernel",
					modulePrefix + "internal/account",
					modulePrefix + "internal/projection",
					modulePrefix + "internal/vfs",
					modulePrefix + "internal/access",
					modulePrefix + "internal/api",
					modulePrefix + "internal/gen/proto",
				}
				for _, fb := range forbidden {
					if impPath == fb || strings.HasPrefix(impPath, fb+"/") {
						t.Errorf("ARCH VIOLATION [driver-isolation]: %s imports forbidden %s", relSlash, impPath)
					}
				}
			}

			// Rule 4: internal/access zero business imports
			if pkgDir == "internal/access" {
				forbidden := []string{
					modulePrefix + "internal/kernel",
					modulePrefix + "internal/driver",
					modulePrefix + "internal/account",
					modulePrefix + "internal/projection",
					modulePrefix + "internal/vfs",
					modulePrefix + "internal/api",
					modulePrefix + "internal/gen/proto/conduit/v3",
				}
				for _, fb := range forbidden {
					if impPath == fb || strings.HasPrefix(impPath, fb+"/") {
						t.Errorf("ARCH VIOLATION [access-isolation]: %s imports business package %s", relSlash, impPath)
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk gateway: %v", err)
	}
}
