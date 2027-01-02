package scripts_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"testing"
)

// TestSplitNumbers fails when the move of the mechanics to the shared state passes a limit that stops it (docs/adr/0002-shared-state-below-the-mechanics.md):
// world.State gets a field or a tenth derived read, a mechanic calls more than 20 methods of its Asks, those of an embedded interface included, and is not one of
// splitExceptions calling as many as it names, or a method of engine's asks
// is a bare read or write of world.State, which the one asking has and reads itself.
func TestSplitNumbers(t *testing.T) {
	t.Parallel()
	const most = 20
	fields := []string{"Objects", "Players", "Turn", "Layers", "Effects", "Batch", "Checks", "viewer"}
	const mostDerived = 9
	exceptions := splitExceptions()
	asking, states, engines := 0, 0, 0
	derivable, called := []string{}, []string{}
	for _, p := range mustLoadEngine(t) {
		if isMechanic(p.path) && p.path != "mtg-engine/engine/internal/world" {
			called = append(called, calledOfState(p)...)
		}
		if p.path == "mtg-engine/engine/internal/world" {
			states++
			derivable = combiningReads(p)
			for _, name := range stateFields(t, p) {
				if !slices.Contains(fields, name) {
					t.Errorf("world.State has a new field, %s: a field more than these is a new decision", name)
				}
			}
		}
		if p.path == "mtg-engine/engine" {
			engines++
			for _, name := range bareAsks(p) {
				t.Errorf("asks.%s only reads or writes world.State: have whoever asks it take the state and do it there", name)
			}
		}
		if p.types.Scope().Lookup("Asks") == nil {
			continue
		}
		asking++
		asked := calledOfAsks(p)
		e, listed := exceptions[p.path]
		delete(exceptions, p.path)
		switch {
		case !listed && len(asked) > most:
			t.Errorf("%s calls %d methods of its Asks, more than %d, so it is to be split, or listed in splitExceptions with the rules that make it one: %v",
				p.path, len(asked), most, asked)
		case listed && len(asked) <= most:
			t.Errorf("%s calls %d methods of its Asks, %d at most: take it out of splitExceptions", p.path, len(asked), most)
		case listed && len(asked) != e.calls:
			t.Errorf("%s calls %d methods of its Asks and splitExceptions names %d: %v", p.path, len(asked), e.calls, asked)
		}
	}
	for path := range exceptions {
		t.Errorf("splitExceptions names %s, which has no Asks", path)
	}
	derived := slices.DeleteFunc(derivable, func(name string) bool { return !slices.Contains(called, name) })
	if len(derived) == 0 || len(derived) > mostDerived {
		t.Errorf("mechanics call %d derived reads of world.State, not from 1 to %d: %v", len(derived), mostDerived, derived)
	}
	if states != 1 || asking == 0 || engines != 1 {
		t.Fatalf("found %d world packages, %d with an Asks and %d engines", states, asking, engines)
	}
}

// splitException is a mechanic that calls more methods of its Asks than the limit, as the rules make it one mechanic.
type splitException struct {
	calls int
	rules string
}

// splitExceptions names the mechanics over the limit of TestSplitNumbers. Direct calls between mechanics (#654) are what would lower their counts.
func splitExceptions() map[string]splitException {
	return map[string]splitException{
		"mtg-engine/engine/internal/casting": {calls: 23, rules: "what may be cast and the casting of it, which call each other (601.2, 601.3)"},
		"mtg-engine/engine/internal/paying":  {calls: 28, rules: "one payment of a cost, of mana abilities and of every other part of it (118, 601.2g-h, 605)"},
	}
}

// TestBareAsks checks which methods of asks are told to be a bare read or write of the state, which whoever asks does itself (docs/adr/0002-shared-state-below-the-mechanics.md).
func TestBareAsks(t *testing.T) {
	t.Parallel()
	const src = `package engine
import (
	"mtg-engine/engine/internal/permanents"
	"mtg-engine/engine/internal/rules"
)
type table struct{ tapped bool; n int }
func (t *table) count() int { return t.n }
func (t *table) with(any) int { return t.n }
type Game struct{ world struct{ objects table }; stopping bool }
type asks Game
func hand(any) {}
var _, _ = permanents.Act, rules.Read
`
	tests := []struct {
		name, method string
		want         bool
	}{
		{name: "read", method: `func (g *asks) M() bool { return g.world.objects.tapped }`, want: true},
		{name: "derived_read", method: `func (g *asks) M() int { return g.world.objects.count() }`, want: true},
		{name: "write", method: `func (g *asks) M() { g.world.objects.tapped = true }`, want: true},
		{name: "another_field_of_the_game", method: `func (g *asks) M() bool { return g.stopping }`},
		{name: "state_handed_to_a_mechanic", method: `func (g *asks) M() { permanents.Act(&g.world) }`},
		{name: "local_alias_handed_to_a_mechanic", method: `func (g *asks) M() { w := &g.world; permanents.Act(w) }`},
		{name: "read_handed_to_a_mechanic", method: `func (g *asks) M() { permanents.Act(g.world.objects.n) }`},
		{name: "state_handed_to_a_package_below", method: `func (g *asks) M() int { return rules.Read(&g.world) }`, want: true},
		{name: "state_handed_to_a_generic_below", method: `func (g *asks) M() int { return rules.Of[int](&g.world) }`, want: true},
		{name: "read_of_the_state_that_takes_it", method: `func (g *asks) M() int { return g.world.objects.with(&g.world) }`, want: true},
		{name: "read_through_the_converted_game", method: `func (g *asks) M() int { return (*Game)(g).world.objects.count() }`, want: true},
		{name: "read_through_a_local_alias", method: `func (g *asks) M() int { w := &g.world; return w.objects.n }`, want: true},
		{name: "game_handed_on", method: `func (g *asks) M() { hand((*Game)(g)) }`},
		{name: "state_read_for_a_call_on_the_game", method: `func (g *asks) M() { hand(g.world.objects.n); hand(g) }`},
		{name: "no_use_of_the_game", method: `func (g *asks) M() bool { return true }`},
		{name: "another_type", method: `func (g *Game) M() bool { return g.world.objects.tapped }`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "engine.go", src+tc.method, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			p := mustCheck(t, fset, mustStubMechanics(t, fset), "engine", []*ast.File{f})
			if got := slices.Contains(bareAsks(p), "M"); got != tc.want {
				t.Errorf("bareAsks() has M = %t, want %t", got, tc.want)
			}
		})
	}
}

// bareAsks returns the methods of asks that do nothing with the game but read or write what world.State holds, however they reach it, and call no mechanic.
func bareAsks(p checkedPackage) []string {
	var bare []string
	for _, f := range p.files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if ok && isAsksMethod(fd) && onlyInState(fd, p.info) {
				bare = append(bare, fd.Name.Name)
			}
		}
	}
	return bare
}

// isAsksMethod reports whether the declaration is a method of *asks that names its receiver.
func isAsksMethod(fd *ast.FuncDecl) bool {
	if fd.Recv == nil || len(fd.Recv.List[0].Names) == 0 {
		return false
	}
	star, ok := fd.Recv.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	id, ok := star.X.(*ast.Ident)
	return ok && id.Name == "asks"
}

// onlyInState reports whether the method uses its receiver, each time to reach into the world field, and calls no mechanic: what it does with the state, under
// whatever name, is then a read or a write of it, a function of a package below the mechanics included.
func onlyInState(fd *ast.FuncDecl, info *types.Info) bool {
	receiver := info.Defs[fd.Recv.List[0].Names[0]]
	isReceiver := func(e ast.Expr) bool {
		id, ok := e.(*ast.Ident)
		return ok && info.Uses[id] == receiver
	}
	uses, inState, calls := 0, 0, false
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			if isReceiver(n) {
				uses++
			}
			if f, ok := info.Uses[n].(*types.Func); ok && f.Pkg() != nil && isMechanic(f.Pkg().Path()) {
				calls = true
			}
		case *ast.SelectorExpr:
			if n.Sel.Name == "world" && isReceiver(converted(n.X)) {
				inState++
			}
		}
		return true
	})
	return uses > 0 && uses == inState && !calls
}

// converted returns what a conversion to a pointer type converts, such as g in (*Game)(g), or else the expression, without its parentheses.
func converted(e ast.Expr) ast.Expr {
	e = ast.Unparen(e)
	call, ok := e.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return e
	}
	if _, ok := ast.Unparen(call.Fun).(*ast.StarExpr); !ok {
		return e
	}
	return converted(call.Args[0])
}

// isMechanic reports whether the package is one of engine's mechanics, and not one of those below them, which every mechanic may call.
func isMechanic(path string) bool {
	name, ok := strings.CutPrefix(path, "mtg-engine/engine/internal/")
	below := []string{"choosing", "continuous", "eventbatch", "layers", "objects", "payment", "players", "pricing", "replacement", "rules", "turn", "world"}
	return ok && !slices.Contains(below, name)
}

// mustStubMechanics type-checks a mechanic and a package below the state, as [TestBareAsks] has engine import them.
func mustStubMechanics(t *testing.T, fset *token.FileSet) stubImporter {
	t.Helper()
	stubs := stubImporter{}
	for name, src := range map[string]string{
		"permanents": `package permanents; func Act(any) {}`,
		"rules":      `package rules; func Read(any) int { return 0 }; func Of[T any](any) (t T) { return t }`,
	} {
		path := "mtg-engine/engine/internal/" + name
		f, err := parser.ParseFile(fset, name+".go", src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		stubs[path] = mustCheck(t, fset, importer.Default(), path, []*ast.File{f}).types
	}
	return stubs
}

// stubImporter imports the packages a synthetic source names.
type stubImporter map[string]*types.Package

func (s stubImporter) Import(path string) (*types.Package, error) { return s[path], nil }

// stateFields returns the names of the fields of the package's State.
func stateFields(t *testing.T, p checkedPackage) []string {
	t.Helper()
	state, ok := p.types.Scope().Lookup("State").Type().Underlying().(*types.Struct)
	if !ok {
		t.Fatal("world.State is no struct")
	}
	var names []string
	for f := range state.Fields() {
		names = append(names, f.Name())
	}
	return names
}

// combiningReads returns the methods of world.State that answer from more than one use of the state, which are its derived reads once a mechanic calls one:
// a method that uses the state once forwards one read of a field, and one with no result writes.
func combiningReads(p checkedPackage) []string {
	var reads []string
	for _, f := range p.files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || fd.Type.Results == nil || len(fd.Recv.List[0].Names) == 0 {
				continue
			}
			receiver := p.info.Defs[fd.Recv.List[0].Names[0]]
			if receiver.Type().String() != "*mtg-engine/engine/internal/world.State" {
				continue
			}
			uses := 0
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && p.info.Uses[id] == receiver {
					uses++
				}
				return true
			})
			if uses > 1 {
				reads = append(reads, fd.Name.Name)
			}
		}
	}
	return reads
}

// calledOfState returns the methods of world.State that the package's code calls.
func calledOfState(p checkedPackage) []string {
	var called []string
	for _, f := range p.files {
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			s := p.info.Selections[sel]
			if s != nil && s.Kind() == types.MethodVal && strings.HasSuffix(s.Recv().String(), "engine/internal/world.State") {
				called = append(called, sel.Sel.Name)
			}
			return true
		})
	}
	return called
}

// calledOfAsks returns the methods of the package's Asks that its code calls, on an Asks or on a narrower interface of it.
func calledOfAsks(p checkedPackage) []string {
	asks := types.NewMethodSet(p.types.Scope().Lookup("Asks").Type())
	var called []string
	for _, f := range p.files {
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			s := p.info.Selections[sel]
			if s != nil && types.IsInterface(s.Recv()) && asks.Lookup(p.types, sel.Sel.Name) != nil {
				called = append(called, sel.Sel.Name)
			}
			return true
		})
	}
	slices.Sort(called)
	return slices.Compact(called)
}
