package sim

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type engineMethodCall struct {
	position token.Position
	name     string
	public   bool
}

// TestEngineLockedMethodsDoNotReenterPublicAPIs guards against self-deadlocks
// in code paths that run while Engine.mu is already held. A previous random
// tick called a public block-update method from a Locked helper and stalled
// the simulation forever; this source-level check follows calls through
// private Engine helpers so a re-entry cannot be hidden one level deeper.
func TestEngineLockedMethodsDoNotReenterPublicAPIs(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Clean(name), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		files = append(files, file)
	}
	for _, violation := range findLockedEngineAPICalls(fset, files) {
		t.Error(violation)
	}
}

func TestLockedEngineAnalysisFindsTransitivePublicCall(t *testing.T) {
	const source = `package sim
type Engine struct{}
func (e *Engine) tickLocked() { e.nestedHelper() }
func (e *Engine) nestedHelper() { e.SpawnMob() }
func (e *Engine) SpawnMob() {}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "synthetic.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	violations := findLockedEngineAPICalls(fset, []*ast.File{file})
	if len(violations) != 1 || !strings.Contains(violations[0], "tickLocked -> nestedHelper -> SpawnMob") {
		t.Fatalf("transitive re-entry violations = %v, want tickLocked -> nestedHelper -> SpawnMob", violations)
	}
}

func findLockedEngineAPICalls(fset *token.FileSet, files []*ast.File) []string {
	methods := make(map[string][]engineMethodCall)
	for _, file := range files {
		for _, declaration := range file.Decls {
			method, ok := declaration.(*ast.FuncDecl)
			if !ok || method.Recv == nil || method.Body == nil || len(method.Recv.List) != 1 {
				continue
			}
			pointer, ok := method.Recv.List[0].Type.(*ast.StarExpr)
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
				if !ok {
					return true
				}
				root, ok := selector.X.(*ast.Ident)
				if !ok || root.Name != receiverName {
					return true
				}
				methods[method.Name.Name] = append(methods[method.Name.Name], engineMethodCall{
					position: fset.Position(call.Pos()),
					name:     selector.Sel.Name,
					public:   ast.IsExported(selector.Sel.Name) && !strings.HasSuffix(selector.Sel.Name, "Locked"),
				})
				return true
			})
		}
	}

	var violations []string
	for name := range methods {
		if !strings.HasSuffix(name, "Locked") {
			continue
		}
		var visit func(string, []string, map[string]bool)
		visit = func(current string, path []string, seen map[string]bool) {
			if seen[current] {
				return
			}
			seen[current] = true
			for _, call := range methods[current] {
				if call.public {
					chain := append(append([]string(nil), path...), call.name)
					violations = append(violations, fmt.Sprintf("%s: %s calls public Engine API through %s", call.position, name, strings.Join(chain, " -> ")))
					continue
				}
				if _, isEngineMethod := methods[call.name]; isEngineMethod {
					visit(call.name, append(append([]string(nil), path...), call.name), cloneMethodVisitSet(seen))
				}
			}
		}
		visit(name, []string{name}, make(map[string]bool))
	}
	return violations
}

func cloneMethodVisitSet(source map[string]bool) map[string]bool {
	clone := make(map[string]bool, len(source)+1)
	for name, visited := range source {
		clone[name] = visited
	}
	return clone
}
