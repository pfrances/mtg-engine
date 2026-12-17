package scripts_test

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// portClashes names the port methods that do something else on one port than on the others, with that port: docs/engine.md, Moving a mechanic to its package.
func portClashes() map[string]string {
	return map[string]string{
		"Recomputes": "triggersPort",    // each mechanic samples the reads of its own fast path
		"SetTapped":  "zoneChangesPort", // the zone changes write the status, which the others have them change
	}
}

// portSource is the declarations of the engine that its ports' methods are compared by.
type portSource struct {
	files   *token.FileSet
	ports   map[string]bool     // the types declared from Game: type payingPort Game
	others  []string            // the types named as ports that aren't declared from Game
	aliases map[string]ast.Expr // the types that are another one's name: type ObjectID = model.ObjectID
	methods []*ast.FuncDecl
}

// mustReadPorts collects the declarations of the sources, by file name.
func mustReadPorts(t *testing.T, sources map[string]string) portSource {
	t.Helper()
	src := portSource{files: token.NewFileSet(), ports: map[string]bool{}, aliases: map[string]ast.Expr{}}
	for _, name := range slices.Sorted(maps.Keys(sources)) {
		f, err := parser.ParseFile(src.files, name, sources[name], parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Recv != nil {
					src.methods = append(src.methods, n)
				}
				return false
			case *ast.TypeSpec:
				src.addType(n)
				return false
			}
			return true
		})
	}
	return src
}

// addType collects the declaration of a type.
func (src *portSource) addType(spec *ast.TypeSpec) {
	name := spec.Name.Name
	from, named := spec.Type.(*ast.Ident)
	switch {
	case !spec.Assign.IsValid() && named && from.Name == "Game":
		src.ports[name] = true
	case strings.HasSuffix(name, "Port"):
		src.others = append(src.others, name)
	case spec.Assign.IsValid():
		src.aliases[name] = spec.Type
	}
}

// mustCode returns the code of the node on one line, whatever the line breaks of its source.
func mustCode(t *testing.T, n ast.Node) string {
	t.Helper()
	var b bytes.Buffer
	if err := printer.Fprint(&b, token.NewFileSet(), n); err != nil {
		t.Fatal(err)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// misdeclared returns what the comparison of the ports would miss: each type named as a port that isn't declared from Game, and each port method whose receiver isn't a pointer.
func (src *portSource) misdeclared() []string {
	found := slices.Clone(src.others)
	for _, m := range src.methods {
		if recv, ok := m.Recv.List[0].Type.(*ast.Ident); ok && src.ports[recv.Name] {
			found = append(found, recv.Name+"."+m.Name.Name)
		}
	}
	return found
}

// portMethod is what a method does on one port.
type portMethod struct {
	Port string
	At   string // its file and line
	Body string
}

// mustGroup returns the methods of the ports, by name, then by signature.
func (src *portSource) mustGroup(t *testing.T) map[string]map[string][]portMethod {
	t.Helper()
	groups := map[string]map[string][]portMethod{}
	for _, m := range src.methods {
		ptr, ok := m.Recv.List[0].Type.(*ast.StarExpr)
		if !ok {
			continue
		}
		port, ok := ptr.X.(*ast.Ident)
		if !ok || !src.ports[port.Name] {
			continue
		}
		name, sig, at := m.Name.Name, src.mustSignature(t, m), src.files.Position(m.Pos())
		if groups[name] == nil {
			groups[name] = map[string][]portMethod{}
		}
		groups[name][sig] = append(groups[name][sig], portMethod{Port: port.Name, At: fmt.Sprintf("%s:%d", at.Filename, at.Line), Body: mustPortBody(t, port.Name, m)})
	}
	return groups
}

// mustSignature returns the method's name and the types it takes and returns, an alias as the type it names, so that Choice and choosing.Choice are one.
func (src *portSource) mustSignature(t *testing.T, m *ast.FuncDecl) string {
	t.Helper()
	list := func(fields *ast.FieldList) string {
		if fields == nil {
			return ""
		}
		var types []string
		for _, f := range fields.List {
			ast.Inspect(f.Type, func(n ast.Node) bool {
				if _, qualified := n.(*ast.SelectorExpr); qualified {
					return false
				}
				if id, ok := n.(*ast.Ident); ok {
					id.Name = mustCode(t, src.named(id))
				}
				return true
			})
			types = append(types, slices.Repeat([]string{mustCode(t, f.Type)}, max(len(f.Names), 1))...)
		}
		return strings.Join(types, ", ")
	}
	return m.Name.Name + "(" + list(m.Type.Params) + ") (" + list(m.Type.Results) + ")"
}

// named returns the type an identifier names, through the aliases.
func (src *portSource) named(id *ast.Ident) ast.Expr {
	var typ ast.Expr = id
	for {
		id, ok := typ.(*ast.Ident)
		if !ok || src.aliases[id.Name] == nil {
			return typ
		}
		typ = src.aliases[id.Name]
	}
}

// mustPortBody returns the body of the port's method, with g, where it hands the port itself over, written as the conversion another port makes:
// payingPort passing g does as the port that passes (*payingPort)(g).
func mustPortBody(t *testing.T, port string, m *ast.FuncDecl) string {
	t.Helper()
	asIs := map[ast.Node]bool{} // where g is the game read through a field, or converted to a port, or a field's name
	ast.Inspect(m.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			asIs[n.X], asIs[n.Sel] = true, true
		case *ast.KeyValueExpr:
			asIs[n.Key] = true
		case *ast.CallExpr:
			if _, conversion := n.Fun.(*ast.ParenExpr); conversion {
				asIs[n.Args[0]] = true
			}
		case *ast.Ident:
			if n.Name == "g" && !asIs[n] {
				n.Name = "(*" + port + ")(g)"
			}
		}
		return true
	})
	return mustCode(t, m.Body)
}

// portDisagreement is two ports whose methods of one name and signature have different bodies.
type portDisagreement struct {
	Signature    string
	First, Other portMethod
}

// portDisagreements returns the ports that differ from the first one with the method, leaving out the port each clash names.
func portDisagreements(groups map[string]map[string][]portMethod, clashes map[string]string) []portDisagreement {
	var found []portDisagreement
	for _, name := range slices.Sorted(maps.Keys(groups)) {
		for _, sig := range slices.Sorted(maps.Keys(groups[name])) {
			compared := slices.DeleteFunc(slices.Clone(groups[name][sig]), func(m portMethod) bool { return clashes[name] == m.Port })
			for _, m := range compared {
				if m.Body != compared[0].Body {
					found = append(found, portDisagreement{Signature: sig, First: compared[0], Other: m})
				}
			}
		}
	}
	return found
}

// endedClashes returns the names of the clashes whose port has no method that differs from another port's.
func endedClashes(groups map[string]map[string][]portMethod, clashes map[string]string) []string {
	var ended []string
	for _, name := range slices.Sorted(maps.Keys(clashes)) {
		differs := false
		for _, methods := range groups[name] {
			i := slices.IndexFunc(methods, func(m portMethod) bool { return m.Port == clashes[name] })
			differs = differs || i >= 0 && slices.ContainsFunc(methods, func(m portMethod) bool { return m.Body != methods[i].Body })
		}
		if !differs {
			ended = append(ended, name)
		}
	}
	return ended
}

// TestPortDisagreements checks what the comparison of the ports reports, each case adding its methods to two ports.
func TestPortDisagreements(t *testing.T) {
	t.Parallel()
	const ports = `package engine
type costsPort Game
type manaPort Game
type ObjectID = model.ObjectID
type cardObject = ObjectID
`
	differ := func(sig, costs, mana string) []portDisagreement {
		return []portDisagreement{{
			Signature: sig,
			First:     portMethod{Port: "costsPort", At: "ports.go:6", Body: costs},
			Other:     portMethod{Port: "manaPort", At: "ports.go:7", Body: mana},
		}}
	}
	tests := []struct {
		name        string
		methods     string
		clashes     map[string]string
		want        []portDisagreement
		ended       []string
		misdeclared []string
	}{
		{name: "same_body", methods: `func (g *costsPort) Life(p PlayerID) int { return g.players.Life(p) }
func (g *manaPort) Life(p PlayerID) int { return g.players.Life(p) }`},
		{name: "another_body", methods: `func (g *costsPort) Life(p PlayerID) int { return g.players.Life(p) }
func (g *manaPort) Life(p PlayerID) int { return g.players.StartingLife(p) }`,
			want: differ("Life(PlayerID) (int)", "{ return g.players.Life(p) }", "{ return g.players.StartingLife(p) }")},
		{name: "another_signature", methods: `func (g *costsPort) Life(p PlayerID) int { return g.players.Life(p) }
func (g *manaPort) Life() int { return g.players.Life(0) }`},
		{name: "another_body_behind_an_alias", methods: `func (g *costsPort) Tap(ids []ObjectID) { g.tap(ids) }
func (g *manaPort) Tap(ids []model.ObjectID) { g.untap(ids) }`,
			want: differ("Tap([]model.ObjectID) ()", "{ g.tap(ids) }", "{ g.untap(ids) }")},
		{name: "another_body_behind_an_alias_of_an_alias", methods: `func (g *costsPort) Tap(id cardObject) { g.tap(id) }
func (g *manaPort) Tap(id model.ObjectID) { g.untap(id) }`,
			want: differ("Tap(model.ObjectID) ()", "{ g.tap(id) }", "{ g.untap(id) }")},
		{name: "same_body_on_several_lines", methods: `func (g *costsPort) Tap(id ObjectID, on bool) { g.tap(id, on) }
func (g *manaPort) Tap(id ObjectID, on bool) {
	g.tap(
		id,
		on,
	)
}`},
		{name: "port_passed_on_by_itself", methods: `func (g *costsPort) Pay(c Cost) { costs.Pay(g, c) }
func (g *manaPort) Pay(c Cost) { costs.Pay((*costsPort)(g), c) }`},
		{name: "each_passes_itself_on", methods: `func (g *costsPort) Pay(c Cost) { costs.Pay(g, c) }
func (g *manaPort) Pay(c Cost) { costs.Pay(g, c) }`,
			want: differ("Pay(Cost) ()", "{ costs.Pay((*costsPort)(g), c) }", "{ costs.Pay((*manaPort)(g), c) }")},
		{name: "each_returns_itself", methods: `func (g *costsPort) Payer() payer { return g }
func (g *manaPort) Payer() payer { return g }`,
			want: differ("Payer() (payer)", "{ return (*costsPort)(g) }", "{ return (*manaPort)(g) }")},
		{name: "each_puts_itself_in_a_field", methods: `func (g *costsPort) Payer() payer { return payer{g: g} }
func (g *manaPort) Payer() payer { return payer{g: g} }`,
			want: differ("Payer() (payer)", "{ return payer{g: (*costsPort)(g)} }", "{ return payer{g: (*manaPort)(g)} }")},
		{name: "declared_clash", methods: `func (g *costsPort) Tap(id ObjectID) { g.tap(id) }
func (g *manaPort) Tap(id ObjectID) { g.objects.Tap(id) }`,
			clashes: map[string]string{"Tap": "manaPort"}},
		{name: "difference_beside_a_declared_clash", methods: `func (g *costsPort) Tap(id ObjectID) { g.tap(id) }
func (g *manaPort) Tap(id ObjectID) { g.untap(id) }
func (g *lifePort) Tap(id ObjectID) { g.objects.Tap(id) }
type lifePort Game`,
			clashes: map[string]string{"Tap": "lifePort"}, want: differ("Tap(model.ObjectID) ()", "{ g.tap(id) }", "{ g.untap(id) }")},
		{name: "declared_clash_that_is_none", methods: `func (g *costsPort) Tap(id ObjectID) { g.tap(id) }
func (g *manaPort) Tap(id ObjectID) { g.tap(id) }`,
			clashes: map[string]string{"Tap": "manaPort"}, ended: []string{"Tap"}},
		{name: "declared_clash_of_no_method", clashes: map[string]string{"Tap": "manaPort"}, ended: []string{"Tap"}},
		{name: "another_type_than_a_port", methods: `func (g *costsPort) Life(p PlayerID) int { return g.players.Life(p) }
func (g *Game) Life(p PlayerID) int { return 0 }`},
		{name: "port_declared_from_another", methods: `type lifePort costsPort`, misdeclared: []string{"lifePort"}},
		{name: "port_embedding_the_game", methods: `type lifePort struct{ *Game }`, misdeclared: []string{"lifePort"}},
		{name: "port_that_is_an_alias", methods: `type lifePort = costsPort`, misdeclared: []string{"lifePort"}},
		{name: "method_of_a_port_by_value", methods: `func (g manaPort) Life(p PlayerID) int { return 0 }`, misdeclared: []string{"manaPort.Life"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			src := mustReadPorts(t, map[string]string{"ports.go": ports + tc.methods})
			groups := src.mustGroup(t)
			if diff := cmp.Diff(tc.want, portDisagreements(groups, tc.clashes)); diff != "" {
				t.Errorf("portDisagreements() mismatch (-want +got):\n%s", diff)
			}
			if got := endedClashes(groups, tc.clashes); !slices.Equal(got, tc.ended) {
				t.Errorf("endedClashes() = %q, want %q", got, tc.ended)
			}
			if got := src.misdeclared(); !slices.Equal(got, tc.misdeclared) {
				t.Errorf("misdeclared() = %q, want %q", got, tc.misdeclared)
			}
		})
	}
}

// TestPortsAgree fails on two ports of the engine whose methods with the same name and signature do different things, but for portClashes:
// a mechanic's question has one answer, whichever mechanic asks it, and the ports of two mechanics can become one (docs/engine.md, Moving a mechanic to its package).
func TestPortsAgree(t *testing.T) {
	t.Parallel()
	paths, err := filepath.Glob(filepath.Join("..", "engine", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	sources := map[string]string{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		sources[path] = string(src)
	}
	src := mustReadPorts(t, sources)
	if len(src.ports) == 0 {
		t.Fatal("no port found in engine")
	}
	for _, name := range src.misdeclared() {
		t.Errorf("%s: declare a port as `type xPort Game`, and its methods on a pointer to it, for its methods to be compared", name)
	}
	groups := src.mustGroup(t)
	for _, d := range portDisagreements(groups, portClashes()) {
		t.Errorf("%s: make them one, or declare the clash in portClashes\n%s: %s does %s\n%s: %s does %s",
			d.Signature, d.First.At, d.First.Port, d.First.Body, d.Other.At, d.Other.Port, d.Other.Body)
	}
	for _, name := range endedClashes(groups, portClashes()) {
		t.Errorf("%s of %s differs from no other port's: take it out of portClashes", name, portClashes()[name])
	}
}
