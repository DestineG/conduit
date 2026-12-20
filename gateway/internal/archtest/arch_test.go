package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const modulePrefix = "github.com/conduit-dev/conduit/gateway/"

// TestArchitectureDAGAndGuards enforces all Conduit v3 package dependency boundaries:
//  1. ONLY internal/platform/procx may import os/exec.
//  2. internal/model has ZERO proto and ZERO IO imports (os, net, database/sql, os/exec).
//  3. internal/driver/** NEVER imports store, kernel, account, projection, vfs, api, or gen/proto.
//  4. internal/access NEVER imports conduit/v3 or business packages (kernel, driver, account, projection, vfs, api).
//  5. internal/api is the ONLY package importing gen/proto/conduit/v3.
//  6. ZERO legacy conduit/v2 or internal/core / internal/adapter imports anywhere.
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
			if name == ".git" || filepath.Clean(path) == filepath.Join(root, "internal", "gen", "proto") {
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

		file, parseErr := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if parseErr != nil {
			t.Errorf("parse %s: %v", relSlash, parseErr)
			return nil
		}

		// Rule 11: observation-only drivers must never implement the reply method.
		if pkgDir == "internal/driver/antigravity" {
			for _, decl := range file.Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv != nil && fn.Name.Name == "RespondInput" {
					t.Errorf("unexpected RespondInput at %s", fset.Position(fn.Pos()))
				}
			}
		}
		if pkgDir == "internal/kernel" {
			checkKernel(file, filepath.Base(path), func(rule string, pos token.Pos) {
				t.Errorf("ARCH VIOLATION [%s]: %s", rule, fset.Position(pos))
			})
		}
		if strings.HasPrefix(relSlash, "internal/") || strings.HasPrefix(relSlash, "cmd/") {
			checkRetiredSurface(t, fset, file)
		}

		for _, imp := range file.Imports {
			impPath, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				t.Errorf("invalid import in %s: %v", relSlash, err)
				continue
			}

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

			// Service dependencies point inward to the driver contract, never
			// to concrete adapters, transports or the composition layer.
			for _, core := range []string{"agent", "usage", "sources", "quota", "kernel"} {
				if pkgDir != "internal/"+core {
					continue
				}
				sub := strings.TrimPrefix(impPath, modulePrefix+"internal/")
				if strings.HasPrefix(sub, "driver/") || sub == "api" || sub == "access" || sub == "account" || core != "kernel" && (sub == "kernel" || sub == "projection" || sub == "usage" || sub == "quota") || core == "agent" && (sub == "store" || sub == "sources" || sub == "vfs") {
					t.Errorf("ARCH VIOLATION [service isolation]: %s imports %s", relSlash, impPath)
				}
			}

			// Rule 3: drivers must be isolated from transport and business logic.
			if pkgDir == "internal/driver" || strings.HasPrefix(pkgDir, "internal/driver/") {
				forbidden := []string{
					modulePrefix + "internal/store",
					modulePrefix + "internal/kernel",
					modulePrefix + "internal/account", modulePrefix + "internal/agent", modulePrefix + "internal/sources", modulePrefix + "internal/quota", modulePrefix + "internal/usage",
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

			// Rule 12: relay code may only forward opaque frames.
			if strings.HasPrefix(pkgDir+"/", "internal/relay/") || strings.HasPrefix(pkgDir+"/", "cmd/conduit-relay/") {
				forbidden := strings.Contains(strings.ToLower(impPath), "sqlite")
				for _, name := range []string{"access", "api", "kernel", "store", "driver", "model", "projection", "vfs", "account", "agent", "usage", "quota", "sources", "gen/proto"} {
					if strings.HasPrefix(impPath+"/", modulePrefix+"internal/"+name+"/") {
						forbidden = true
					}
				}
				if forbidden {
					t.Errorf("ARCH VIOLATION [relay-isolation]: %s imports %s", relSlash, impPath)
				}
			}
			// Rule 4: internal/access and all descendants have zero business imports.
			if strings.HasPrefix(pkgDir+"/", "internal/access/") {
				forbidden := []string{
					modulePrefix + "internal/kernel",
					modulePrefix + "internal/driver",
					modulePrefix + "internal/account", modulePrefix + "internal/agent", modulePrefix + "internal/sources", modulePrefix + "internal/quota", modulePrefix + "internal/usage",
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
