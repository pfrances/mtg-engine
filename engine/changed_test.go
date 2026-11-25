package engine_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"slices"
	"strings"
	"testing"
)

// TestRule613_5_WritersOfWhatAViewReadsCallChanged checks 613.5 on the engine's source: every function that writes a field a method of view reads, directly or through the functions it calls,
// calls changed(), so that what a static ability reads is never stale. What to call it for isn't listed anywhere: a new method of view makes it due where what it reads is written.
// It sees neither whether the call comes after the write nor a write through a pointer to a field, but for what an assignment to *p says.
func TestRule613_5_WritersOfWhatAViewReadsCallChanged(t *testing.T) {
	t.Parallel()

	src := parseEngine(t)
	read := src.readByViews()
	if len(read) < 20 {
		t.Fatalf("views read %v, want more: the test doesn't find what they read", read)
	}
	exempt := map[string]string{
		"NewGame": "no table is computed yet",
		"Clone":   "what it writes is the copy's, which is the same",
		"changed": "it is the one",
	}
	for fn, decl := range src.decls {
		writes, invalidates := src.writes(decl, read)
		if len(writes) > 0 && !invalidates && exempt[fn.Name()] == "" {
			t.Errorf("%s writes %v without calling changed()", fn.Name(), writes)
		}
	}
}

// engineSource is the engine's source, tests left out, with its types.
type engineSource struct {
	info  *types.Info
	decls map[types.Object]*ast.FuncDecl
}

func parseEngine(t *testing.T) *engineSource {
	t.Helper()

	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir returned unexpected error: %v", err)
	}
	var files []*ast.File
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || name == "enginecheck.go" {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatalf("ParseFile(%s) returned unexpected error: %v", name, err)
		}
		files = append(files, f)
	}
	src := &engineSource{
		info:  &types.Info{Selections: map[*ast.SelectorExpr]*types.Selection{}, Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}},
		decls: map[types.Object]*ast.FuncDecl{},
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	if _, err := conf.Check("mtg-engine/engine", fset, files, src.info); err != nil {
		t.Fatalf("type-checking the engine returned unexpected error: %v", err)
	}
	for _, f := range files {
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
				src.decls[src.info.Defs[fn.Name]] = fn
			}
		}
	}
	return src
}

// field returns the field of the game's state the expression selects, as "type.field"; "" for another expression.
func (src *engineSource) field(e ast.Expr) string {
	s, ok := e.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	sel := src.info.Selections[s]
	if sel == nil || sel.Kind() != types.FieldVal {
		return ""
	}
	recv := sel.Recv()
	if p, ok := recv.(*types.Pointer); ok {
		recv = p.Elem()
	}
	n, ok := recv.(*types.Named)
	if !ok || !slices.Contains([]string{"Game", "object", "player", "card", "combat"}, n.Obj().Name()) {
		return ""
	}
	return n.Obj().Name() + "." + sel.Obj().Name()
}

// readByViews returns the fields the methods of view read, themselves or through the functions they call; but for those that are how characteristics are worked out, not what they depend on.
func (src *engineSource) readByViews() map[string]bool {
	var todo []*ast.FuncDecl
	for fn, decl := range src.decls {
		f, ok := fn.(*types.Func)
		if !ok {
			continue
		}
		if recv := f.Signature().Recv(); recv != nil && strings.HasSuffix(recv.Type().String(), "engine.view") {
			todo = append(todo, decl)
		}
	}
	read, seen := map[string]bool{}, map[*ast.FuncDecl]bool{}
	for len(todo) > 0 {
		fn := todo[0]
		todo = todo[1:]
		if seen[fn] {
			continue
		}
		seen[fn] = true
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				if f := src.field(n); f != "" {
					read[f] = true
				}
			case *ast.Ident:
				if d := src.decls[src.info.Uses[n]]; d != nil {
					todo = append(todo, d)
				}
			}
			return true
		})
	}
	for _, own := range []string{"Game.table", "Game.layering", "Game.layeringRead"} {
		delete(read, own)
	}
	return read
}

// writes returns the fields among those read that the function assigns to, and whether it calls changed().
// An assignment to *p counts as one too, as where p points can't be told: it is how the list of a zone is written.
func (src *engineSource) writes(fn *ast.FuncDecl, read map[string]bool) (fields []string, invalidates bool) {
	note := func(e ast.Expr) {
		for {
			if x, ok := e.(*ast.IndexExpr); ok {
				e = x.X
			} else if x, ok := e.(*ast.ParenExpr); ok {
				e = x.X
			} else {
				break
			}
		}
		if f := src.field(e); read[f] {
			fields = append(fields, f)
		}
		if x, ok := e.(*ast.StarExpr); ok {
			fields = append(fields, types.ExprString(x))
		}
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, e := range n.Lhs {
				note(e)
			}
		case *ast.IncDecStmt:
			note(n.X)
		case *ast.CallExpr:
			if s, ok := n.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "changed" {
				invalidates = true
			}
		}
		return true
	})
	return fields, invalidates
}
