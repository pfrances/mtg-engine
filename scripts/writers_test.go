package scripts_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestWritingMethods checks which methods are told to write their receiver.
func TestWritingMethods(t *testing.T) {
	t.Parallel()
	const src = `package state
type object struct{ tapped bool; n int; counters map[string]int }
type Table struct{ objects []object; refs []*object; used map[int]bool; turn int; inner queue }
type queue struct{ ids []int }
func (q *queue) push(id int) { q.ids = append(q.ids, id) }
func (q *queue) first() int { return q.ids[0] }
func (t *Table) object(id int) *object { return &t.objects[id] }
`
	tests := []struct {
		name, method string
		want         bool
	}{
		{name: "read", method: `func (t *Table) M() bool { return t.objects[0].tapped }`},
		{name: "field", method: `func (t *Table) M() { t.turn = 1 }`, want: true},
		{name: "count", method: `func (t *Table) M() { t.turn++ }`, want: true},
		{name: "through_a_method_that_returns_a_reference", method: `func (t *Table) M() { t.object(0).tapped = true }`, want: true},
		{name: "through_a_local_reference", method: `func (t *Table) M() { o := t.object(0); o.tapped = true }`, want: true},
		{name: "through_a_ranged_reference", method: `func (t *Table) M() { for _, o := range t.refs { o.n = 1 } }`, want: true},
		{name: "on_a_local_copy", method: `func (t *Table) M() int { o := t.objects[0]; o.n = 1; return o.n }`},
		{name: "builtin", method: `func (t *Table) M() { delete(t.used, 1) }`, want: true},
		{name: "another_method_that_writes", method: `func (t *Table) M() { t.inner.push(1) }`, want: true},
		{name: "another_method_that_reads", method: `func (t *Table) M() int { return t.inner.first() }`},
		{name: "in_a_returned_closure", method: `func (t *Table) M() func() { was := t.turn; return func() { t.turn = was } }`, want: true},
		{name: "pointer_handed_on", method: `func (t *Table) M() { grow(&t.turn) }; func grow(n *int) { *n++ }`, want: true},
		{name: "local_of_its_own", method: `func (t *Table) M() int { n := []int{0}; n[0] = t.turn; return n[0] }`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "state.go", src+tc.method, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			p := mustCheck(t, fset, importer.Default(), "state", []*ast.File{f})
			var got bool
			for fn := range writingMethods(p.files, p.info) {
				got = got || fn.Name() == "M"
			}
			if got != tc.want {
				t.Errorf("writingMethods() has M = %t, want %t", got, tc.want)
			}
		})
	}
}

// TestOneWriterPerMutator fails on a mutator of the objects, the players or the turn that more than one mechanic calls, but for writerExceptions:
// a mechanic holds the shared state whole, so nothing else keeps a permanent from being tapped past the permanents, with no event and so no trigger (603.2).
// It sees calls of methods: a write through what a method returns, such as a field of an object, and one the rest of engine makes, are review's to see.
func TestOneWriterPerMutator(t *testing.T) {
	t.Parallel()
	writers := mustWriters(t)
	if len(writers) == 0 {
		t.Fatal("no mutator of the shared state found")
	}
	exceptions := writerExceptions()
	for _, name := range slices.Sorted(maps.Keys(writers)) {
		if len(writers[name]) > 1 && exceptions[name] == "" {
			t.Errorf("%s is written by %s: have one of them ask the other, or name it in writerExceptions with its rules", name, strings.Join(writers[name], ", "))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(exceptions)) {
		if len(writers[name]) < 2 {
			t.Errorf("%s has one writer at most: take it out of writerExceptions", name)
		}
	}
}

// writerExceptions names the mutators of the shared state that more than one package writes, with the rules that give each its writers.
func writerExceptions() map[string]string {
	return map[string]string{
		"Players.LoseLife":   "damage makes a player lose life (120.3a), and so does paying life (119.4)",
		"Table.MarkUsed":     "an ability is activated, or triggers, once a turn (602.5b, 603.2h)",
		"Table.NewCard":      "a game starts with its decks (103.3), and zone changes make tokens, emblems and copies (111.1, 114.2, 707.10)",
		"Table.SetTimestamp": "a permanent gets one as it becomes attached, turns face up or down, or transforms (613.7e, 613.7f, 613.7g)",
		"Turn.GivePriority":  "the active player gets it after a declaration, made (508.2, 509.2) or dropped with the player who owed it, who left",
	}
}

// sharedTypes are the types of the shared state whose mutators are each written by one package.
func sharedTypes() map[string]bool {
	return map[string]bool{
		"mtg-engine/engine/internal/objects.Table":   true,
		"mtg-engine/engine/internal/players.Players": true,
		"mtg-engine/engine/internal/turn.Turn":       true,
	}
}

// writingMethods returns the methods of the package that write what their receiver holds: by assigning to it, directly or through a reference taken from it, by a builtin or a pointer that writes it, or by another method that does.
func writingMethods(files []*ast.File, info *types.Info) map[*types.Func]bool {
	writing := map[*types.Func]bool{}
	for found := true; found; {
		found = false
		for _, f := range files {
			for _, d := range f.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok || fd.Recv == nil || len(fd.Recv.List[0].Names) == 0 || fd.Body == nil {
					continue
				}
				method := info.Defs[fd.Name].(*types.Func)
				if !writing[method] && writes(fd, info, writing) {
					writing[method], found = true, true
				}
			}
		}
	}
	return writing
}

// receiverRefs follows what a method holds of its receiver: the receiver and the references taken from it.
type receiverRefs struct {
	info *types.Info
	held map[types.Object]bool
}

// holds reports whether the expression is reached from the receiver.
func (r receiverRefs) holds(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.Ident:
		return r.held[r.info.ObjectOf(e)]
	case *ast.SelectorExpr:
		return r.holds(e.X)
	case *ast.IndexExpr:
		return r.holds(e.X)
	case *ast.SliceExpr:
		return r.holds(e.X)
	case *ast.StarExpr:
		return r.holds(e.X)
	case *ast.ParenExpr:
		return r.holds(e.X)
	case *ast.UnaryExpr:
		return e.Op == token.AND && r.holds(e.X)
	case *ast.CallExpr:
		sel, ok := e.Fun.(*ast.SelectorExpr)
		return ok && r.info.Selections[sel] != nil && r.holds(sel.X)
	}
	return false
}

// take holds the name as well when it is given a reference reached from the receiver, and not a copy.
func (r receiverRefs) take(name, from ast.Expr) {
	id, ok := name.(*ast.Ident)
	if !ok || from == nil || !r.holds(from) || r.info.ObjectOf(id) == nil {
		return
	}
	switch r.info.ObjectOf(id).Type().Underlying().(type) {
	case *types.Pointer, *types.Slice, *types.Map:
		r.held[r.info.ObjectOf(id)] = true
	}
}

// assigns reports whether assigning to the expression writes what the receiver holds: a name of its own is only the method's.
func (r receiverRefs) assigns(e ast.Expr) bool {
	_, bare := e.(*ast.Ident)
	return !bare && r.holds(e)
}

// writesByCall reports whether the call writes what the receiver holds, writing being the methods known to.
func (r receiverRefs) writesByCall(call *ast.CallExpr, writing map[*types.Func]bool) bool {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		if b, ok := r.info.Uses[fun].(*types.Builtin); ok && slices.Contains([]string{"delete", "clear", "copy"}, b.Name()) {
			return r.holds(call.Args[0])
		}
	case *ast.SelectorExpr:
		if s := r.info.Selections[fun]; s != nil && s.Kind() == types.MethodVal && writing[s.Obj().(*types.Func).Origin()] && r.holds(fun.X) {
			return true
		}
	}
	return slices.ContainsFunc(call.Args, func(a ast.Expr) bool {
		u, ok := a.(*ast.UnaryExpr)
		return ok && r.holds(u)
	})
}

// writes reports whether the method writes what its receiver holds, writing being the methods known to.
func writes(fd *ast.FuncDecl, info *types.Info, writing map[*types.Func]bool) bool {
	r := receiverRefs{info: info, held: map[types.Object]bool{info.Defs[fd.Recv.List[0].Names[0]]: true}}
	found := false
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for i, l := range n.Lhs {
				found = found || r.assigns(l)
				r.take(l, n.Rhs[min(i, len(n.Rhs)-1)])
			}
		case *ast.IncDecStmt:
			found = found || r.assigns(n.X)
		case *ast.RangeStmt:
			r.take(n.Value, n.X)
		case *ast.CallExpr:
			found = found || r.writesByCall(n, writing)
		}
		return true
	})
	return found
}

// checkedPackage is a package of the engine with its types.
type checkedPackage struct {
	path  string
	types *types.Package
	files []*ast.File
	info  *types.Info
}

// mustCheck type-checks the files of one package.
func mustCheck(t *testing.T, fset *token.FileSet, imp types.Importer, path string, files []*ast.File) checkedPackage {
	t.Helper()
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	pkg, err := (&types.Config{Importer: imp}).Check(path, fset, files, info)
	if err != nil {
		t.Fatal(err)
	}
	return checkedPackage{path: path, types: pkg, files: files, info: info}
}

// mustLoadEngine type-checks the engine and the packages under it, without their tests.
func mustLoadEngine(t *testing.T) []checkedPackage {
	t.Helper()
	out, err := exec.Command("go", "list", "-export", "-deps", "-json=ImportPath,Export,Dir,GoFiles", "mtg-engine/engine/...").Output()
	if err != nil {
		t.Fatal(err)
	}
	type listed struct {
		ImportPath string   `json:"ImportPath"`
		Export     string   `json:"Export"`
		Dir        string   `json:"Dir"`
		GoFiles    []string `json:"GoFiles"`
	}
	exports := map[string]string{}
	var engine []listed
	for d := json.NewDecoder(bytes.NewReader(out)); ; {
		var p listed
		if err := d.Decode(&p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		exports[p.ImportPath] = p.Export
		if p.ImportPath == "mtg-engine/engine" || strings.HasPrefix(p.ImportPath, "mtg-engine/engine/internal/") {
			engine = append(engine, p)
		}
	}
	fset := token.NewFileSet()
	imp := importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) { return os.Open(exports[path]) })
	var pkgs []checkedPackage
	for _, p := range engine {
		var files []*ast.File
		for _, name := range p.GoFiles {
			f, err := parser.ParseFile(fset, filepath.Join(p.Dir, name), nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, f)
		}
		pkgs = append(pkgs, mustCheck(t, fset, imp, p.ImportPath, files))
	}
	return pkgs
}

// writerOf returns the mechanic a declaration writes for: its package under engine/internal/, or, in engine itself, the one whose port it is a method of.
// The rest of engine, which sets a game up and resolves what the cards say, is no mechanic's.
func writerOf(path string, d ast.Decl) (writer string, ok bool) {
	if path != "mtg-engine/engine" {
		return filepath.Base(path), true
	}
	fd, ok := d.(*ast.FuncDecl)
	if !ok || fd.Recv == nil {
		return "", false
	}
	star, ok := fd.Recv.List[0].Type.(*ast.StarExpr)
	if !ok {
		return "", false
	}
	name := star.X.(*ast.Ident).Name
	return strings.TrimSuffix(name, "Port"), strings.HasSuffix(name, "Port") || name == "asks"
}

// sharedMethod returns the method of a shared type that the selection is of, from another package than the type's.
func sharedMethod(s *types.Selection, from string) (*types.Func, string, bool) {
	if s == nil || s.Kind() == types.FieldVal {
		return nil, "", false
	}
	fn := s.Obj().(*types.Func)
	recv := fn.Type().(*types.Signature).Recv().Type()
	if ptr, ok := recv.(*types.Pointer); ok {
		recv = ptr.Elem()
	}
	named, ok := recv.(*types.Named)
	if !ok || fn.Pkg().Path() == from || !sharedTypes()[fn.Pkg().Path()+"."+named.Obj().Name()] {
		return nil, "", false
	}
	return fn, named.Obj().Name() + "." + fn.Name(), true
}

// mustWriters returns the writers of each mutator of the shared state that a mechanic writes, by the mutator's name.
func mustWriters(t *testing.T) map[string][]string {
	t.Helper()
	pkgs := mustLoadEngine(t)
	mutators := map[string]bool{} // by name, as the shared types' own packages are checked from source
	for _, p := range pkgs {
		for fn := range writingMethods(p.files, p.info) {
			mutators[fn.FullName()] = true
		}
	}
	writers := map[string]map[string]bool{}
	for _, p := range pkgs {
		for _, f := range p.files {
			for _, d := range f.Decls {
				writer, ok := writerOf(p.path, d)
				if !ok {
					continue
				}
				ast.Inspect(d, func(n ast.Node) bool {
					if sel, isSel := n.(*ast.SelectorExpr); isSel {
						if fn, name, shared := sharedMethod(p.info.Selections[sel], p.path); shared && mutators[fn.FullName()] {
							if writers[name] == nil {
								writers[name] = map[string]bool{}
							}
							writers[name][writer] = true
						}
					}
					return true
				})
			}
		}
	}
	sorted := map[string][]string{}
	for name, of := range writers {
		sorted[name] = slices.Sorted(maps.Keys(of))
	}
	return sorted
}
