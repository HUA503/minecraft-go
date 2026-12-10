package sim

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestEngineLockedMethodsDoNotReenterPublicAPIs guards against self-deadlocks
// in code paths that run while Engine.mu is already held. A previous random
// tick called a public block-update method from a Locked helper and stalled
// the simulation forever; this source-level check keeps that mistake visible.
func TestEngineLockedMethodsDoNotReenterPublicAPIs(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var violations []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Clean(name), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, declaration := range file.Decls {
			method, ok := declaration.(*ast.FuncDecl)
			if !ok || method.Recv == nil || method.Body == nil || !strings.HasSuffix(method.Name.Name, "Locked") || len(method.Recv.List) != 1 {
				continue
			}
			receiverType := method.Recv.List[0].Type
			pointer, ok := receiverType.(*ast.StarExpr)
			if !ok {
				continue
			}
			engineType, ok := pointer.X.(*ast.Ident)
			if !ok || engineType.Name != "Engine" || len(method.Recv.List[0].Names) == 0 {
				continue
			}
			receiverName := method.Recv.List[0].Names[0].Name
			ast.Inspect(method.Body, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				selector, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || selector.Sel.Name == "" || selector.Sel.Name[0] < 'A' || selector.Sel.Name[0] > 'Z' {
					return true
				}
				root, ok := selector.X.(*ast.Ident)
				if ok && root.Name == receiverName {
					position := fset.Position(call.Pos())
					violations = append(violations, position.String()+": "+method.Name.Name+" calls public Engine method "+selector.Sel.Name)
				}
				return true
			})
		}
	}
	if len(violations) > 0 {
		for _, violation := range violations {
			t.Error(violation)
		}
	}
}
