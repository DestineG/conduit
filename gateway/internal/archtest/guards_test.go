package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func identifier(expr ast.Expr) *ast.Ident {
	switch x := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return x
	case *ast.SelectorExpr:
		return x.Sel
	}
	return nil
}

// Rules 7 and 8. Check references at their source, including a binding
// to a local alias that could otherwise hide a later call or construction.
func checkKernel(file *ast.File, filename string, report func(string, token.Pos)) {
	for _, decl := range file.Decls {
		owner := ""
		dispatchPrimitive := false
		var declaration *ast.Ident
		if fn, ok := decl.(*ast.FuncDecl); ok {
			owner = fn.Name.Name
			declaration = fn.Name
			if owner == "beginDispatchLocked" && fn.Recv != nil && len(fn.Recv.List) == 1 {
				if ptr, ok := fn.Recv.List[0].Type.(*ast.StarExpr); ok {
					recv, ok := ptr.X.(*ast.Ident)
					dispatchPrimitive = ok && recv.Name == "Kernel"
				}
			}
		}
		// Comparing an existing slot with FGDispatching is a read.
		reads := map[*ast.Ident]bool{}
		ast.Inspect(decl, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.GenDecl:
				if x.Tok == token.CONST {
					for _, spec := range x.Specs {
						for _, name := range spec.(*ast.ValueSpec).Names {
							reads[name] = true
						}
					}
				}
			case *ast.BinaryExpr:
				if x.Op == token.EQL || x.Op == token.NEQ {
					reads[identifier(x.X)] = true
					reads[identifier(x.Y)] = true
				}
			case *ast.CaseClause:
				for _, expr := range x.List {
					reads[identifier(expr)] = true
				}
			case *ast.Ident:
				// Rule 12 keeps display-only state out of dispatch gates.
				if filename == "predicates.go" && (x.Name == "LiveTasks" || x.Name == "ChildrenTasks" || x.Name == "DerivePhase") {
					report("predicate-isolation", x.Pos())
				}
				if x.Name == "DerivePhase" && (filename != "reduce.go" || (x != declaration && owner != "updatePhase" && owner != "BuildSessionRow")) {
					report("display-control-isolation", x.Pos())
				}
				if x.Name == "FGDispatching" && !reads[x] && !dispatchPrimitive {
					report("single-dispatch-primitive", x.Pos())
				}
			}
			return true
		})
	}
}

// Rule 9. Codex defines its allowlist in driver.go but enforces it in rpc.go.
func TestVerifiedAPIAllowlist(t *testing.T) {
	for _, rule := range []struct{ driver, definition, outlet, list, method string }{
		{"antigravity", "sidecar.go", "sidecar.go", "VerifiedConversationServiceMethods", "callConversationService"},
		{"antigravity", "sidecar.go", "sidecar.go", "VerifiedAgentAPICommands", "runAgentAPI"},
		{"antigravity", "agy_cli.go", "agy_cli.go", "VerifiedAgyCommands", "runAgy"},
		{"codex", "driver.go", "rpc.go", "VerifiedRPCMethods", "Call"},
	} {
		parse := func(name string) *ast.File {
			path := filepath.Join("..", "driver", rule.driver, name)
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			return file
		}
		if !hasStaticList(parse(rule.definition), rule.list) {
			t.Errorf("[verified-api-allowlist] missing or empty %s", rule.list)
		}
		guarded := false
		for _, decl := range parse(rule.outlet).Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && fn.Name.Name == rule.method && fn.Recv != nil && hasGuard(fn, rule.list) {
				guarded = true
			}
		}
		if !guarded {
			t.Errorf("[verified-api-allowlist] %s must reject unsupported calls via %s", rule.method, rule.list)
		}
	}
}

func hasStaticList(file *ast.File, name string) bool {
	for _, decl := range file.Decls {
		vars, ok := decl.(*ast.GenDecl)
		if !ok || vars.Tok != token.VAR {
			continue
		}
		for _, spec := range vars.Specs {
			v := spec.(*ast.ValueSpec)
			if len(v.Names) != 1 || v.Names[0].Name != name || len(v.Values) != 1 {
				continue
			}
			literal, ok := ast.Unparen(v.Values[0]).(*ast.CompositeLit)
			if !ok || len(literal.Elts) == 0 {
				return false
			}
			_, ok = literal.Type.(*ast.MapType)
			return ok
		}
	}
	return false
}

func named(expr ast.Expr, name string) bool {
	id := identifier(expr)
	return id != nil && id.Name == name
}

func hasGuard(fn *ast.FuncDecl, list string) bool {
	if fn.Body == nil || len(fn.Body.List) == 0 {
		return false
	}
	guard, ok := fn.Body.List[0].(*ast.IfStmt)
	if !ok || len(guard.Body.List) == 0 {
		return false
	}
	cond := ast.Unparen(guard.Cond)
	if or, ok := cond.(*ast.BinaryExpr); ok && or.Op == token.LOR {
		cond = ast.Unparen(or.Y)
	}
	neg, ok := cond.(*ast.UnaryExpr)
	if !ok || neg.Op != token.NOT {
		return false
	}
	lookup, ok := ast.Unparen(neg.X).(*ast.IndexExpr)
	if !ok || !named(lookup.X, list) {
		return false
	}
	if list == "VerifiedAgentAPICommands" {
		arg, ok := ast.Unparen(lookup.Index).(*ast.IndexExpr)
		if !ok || !named(arg.X, "args") {
			return false
		}
		index, ok := ast.Unparen(arg.Index).(*ast.BasicLit)
		if !ok || index.Value != "0" {
			return false
		}
	} else if !named(lookup.Index, "method") {
		return false
	}
	ret, ok := guard.Body.List[len(guard.Body.List)-1].(*ast.ReturnStmt)
	if !ok || len(ret.Results) == 0 {
		return false
	}
	call, ok := ast.Unparen(ret.Results[len(ret.Results)-1]).(*ast.CallExpr)
	return ok && named(call.Fun, "NewError") && len(call.Args) > 0 && named(call.Args[0], "ErrorCodeUnsupported")
}

// Rule 10. The deprecated field exists only in generated protobuf bindings.
func checkRetiredSurface(t *testing.T, fset *token.FileSet, file *ast.File) {
	ast.Inspect(file, func(n ast.Node) bool {
		var value string
		switch x := n.(type) {
		case *ast.Ident:
			value = x.Name
		case *ast.BasicLit:
			if x.Kind == token.STRING {
				value, _ = strconv.Unquote(x.Value)
			}
		}
		value = strings.ToLower(value)
		if strings.Contains(value, "widget-summary") || strings.Contains(value, "widgetsecret") || strings.Contains(value, "widget_secret") || strings.Contains(value, "widget_auth") || strings.Contains(value, "conduit-widget") {
			t.Errorf("[no-widget-surface] %s", fset.Position(n.Pos()))
		}
		return true
	})
}

func TestKernelGuardSyntax(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "fixture.go", `package kernel
        // DerivePhase(s)
        const text = "Kind: FGDispatching"
        func updatePhase(){ (DerivePhase)(s) }
        func (k *Kernel) beginDispatchLocked(){ _ = Slot{Kind: (FGDispatching)} }
        func other(){
            if slot.Kind == (FGDispatching) {}
            (alias.DerivePhase)(
                s,
            )
            f := DerivePhase
            f(s)
            _ = Slot{Kind:
                (alias.FGDispatching)}
            slot.Kind = FGDispatching
        }`, 0)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	checkKernel(file, "reduce.go", func(rule string, _ token.Pos) { counts[rule]++ })
	if counts["display-control-isolation"] != 2 || counts["single-dispatch-primitive"] != 2 {
		t.Fatal(counts)
	}
}
