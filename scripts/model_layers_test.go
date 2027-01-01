package scripts_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const modelPath = "mtg-engine/model"

// TestConsumersReadWordsOnly holds the layers of model (docs/adr/0004-model-words-and-card-text.md): a consumer of the engine writes words only,
// the public API shows words only but for layerExceptions, the words type-check without the card text, and the card text reads no unexported name of a word.
// A file of model holds the one layer its name says.
func TestConsumersReadWordsOnly(t *testing.T) {
	t.Parallel()
	engine := mustLoad(t, func(path string) bool { return path == modelPath || isPublicEngine(path) })
	tree := layerTree{fset: engine.fset, imports: engine.imports, consumers: mustParseConsumers(t, engine.fset), exceptions: layerExceptions()}
	for _, p := range engine.packages {
		if p.path == modelPath {
			tree.model = p
		} else {
			tree.api = append(tree.api, p)
		}
	}
	writing := slices.ContainsFunc(tree.consumers, func(c consumer) bool { return len(c.writes()) > 0 })
	if tree.model.types == nil || len(tree.api) == 0 || !writing {
		t.Fatalf("found no model, %d public packages or no consumer that writes a name of model", len(tree.api))
	}
	layers := layersOf(tree.model)
	for _, fault := range append(layers.faults(tree), layers.fileFaults(tree.fset)...) {
		t.Error(fault)
	}
	words, cardText := layers.exported()
	t.Logf("%d exported words, %d of the card text", words, cardText)
}

// layerExceptions names the card text the public API may show, each with why.
func layerExceptions() map[string]string {
	return map[string]string{
		"CopiableValues": "Catalog.Card returns it",
		"Cost":           "Action.Cost and TotalCost.Cost: a cost is model.Cost in the public API (docs/engine.md, Packages)",
		"OracleCard":     "NewCatalog is given the cards' text",
		"Token":          "engine.Permanent.Token: a start states what an effect would create (111.3)",
	}
}

// TestModelLayers checks the definition of the two layers of model, and the rules that hold them, over stub sources.
func TestModelLayers(t *testing.T) {
	t.Parallel()
	const prelude = `package model
type View interface{ Turn() int }
type Ctx interface{ Draw() }
type ObjectID int
`
	const cardText = `type Ability interface{ isAbility() }
type Static struct{ applies func(View) }
func (Static) isAbility() {}
`
	tests := []struct {
		name, model, consumer, engine string
		excepted                      []string
		text, words, faults           []string
	}{
		{
			name:  "a_method_of_a_word_returns_a_sealed_interface_of_the_card_text",
			model: cardText + `type Keyword int; func (Keyword) Ability() Ability { return nil }`,
			text:  []string{"Keyword", "Ability"},
		},
		{
			name:  "a_method_of_a_word_names_the_card_text_in_its_body_alone",
			model: `type Filter func(View); type Gift int; func (Gift) Give() { var _ Filter }`,
			text:  []string{"Gift"},
		},
		{
			name:  "a_sealed_interface_that_names_nothing_one_implementer_of_which_reads_the_game",
			model: cardText,
			text:  []string{"Ability", "Static"},
		},
		{
			name: "two_implementers_of_one_sealed_interface_one_taking_a_View",
			model: `type Event interface{ isEvent() }
type Drawn struct{}; func (Drawn) isEvent() {}; func (Drawn) SeenBy(View) {}
type StepBegan struct{}; func (StepBegan) isEvent() {}`,
			text: []string{"Drawn", "Event", "StepBegan"},
		},
		{
			name: "an_interface_with_exported_methods_only_one_implementer_taking_a_View",
			model: `type Named interface{ Name() string }
type Spell struct{}; func (Spell) Name() string { return "" }; func (Spell) SeenBy(View) {}
type Zone struct{}; func (Zone) Name() string { return "" }`,
			text:  []string{"Spell"},
			words: []string{"Named", "Zone"},
		},
		{
			name:  "a_sealed_interface_whose_implementers_hold_ids",
			model: `type Target interface{ isTarget() }; type Object struct{ id ObjectID }; func (Object) isTarget() {}`,
			words: []string{"Target", "Object", "ObjectID"},
		},
		{
			name: "a_constant_in_a_group_that_repeats_the_type_of_a_card_text_type",
			model: `type Filter int; func (Filter) Match(View) {}
const ( you Filter = iota; them )`,
			text: []string{"Filter", "you", "them"},
		},
		{
			name:  "an_unexported_name_only_the_card_text_names_directly_or_through_another",
			model: `const deep = 1; func helper() int { return deep }; func Check(View, ObjectID) { helper() }`,
			text:  []string{"Check", "helper", "deep"},
			words: []string{"ObjectID"},
		},
		{
			name: "unexported_names_that_name_each_other_and_only_the_card_text_names_outside_them",
			model: `func even(n int) bool { return n == 0 || odd(n-1) }; func odd(n int) bool { return even(n-1) }
type node struct{}; func (node) child() node { return newNode() }; func newNode() node { return node{}.child() }
func Check(View) { even(0); newNode() }`,
			text: []string{"Check", "even", "odd", "node", "newNode"},
		},
		{
			name: "an_unexported_name_a_word_names_too",
			model: `const shared = ""; func Check(View) { _ = shared }
type Zone struct{}; func (Zone) Name() string { return shared }`,
			words:  []string{"shared", "Zone"},
			faults: []string{"Check reads shared"},
		},
		{
			name: "the_card_text_writes_and_reads_an_unexported_field_of_a_word",
			model: `type Zone struct{ name string }
func Make(View) Zone { return Zone{name: "exile"} }
type Filter struct{ by func(View) }; func (f Filter) Of(z Zone) string { return z.name }`,
			words:  []string{"Zone"},
			faults: []string{"Filter.Of reads Zone.name", "Make reads Zone.name"},
		},
		{
			name: "the_card_text_calls_an_unexported_method_of_a_word",
			model: `type Zone int; func (Zone) hidden() bool { return true }
var hides = func(_ View, z Zone) bool { return z.hidden() }`,
			faults: []string{"hides reads Zone.hidden"},
		},
		{
			name: "the_card_text_writes_a_literal_without_keys_of_a_word_with_an_unexported_field",
			model: `type Zone struct{ name string }; type Pair struct{ A int }
func Make(View) []*Zone { _ = Pair{1}; _ = Zone{}; return []*Zone{{"exile"}} }`,
			faults: []string{"Make reads Zone.name"},
		},
		{
			name: "the_card_text_converts_a_word_to_a_struct_of_its_own",
			model: `type Zone struct{ name string }; type Scope interface{ isScope() }; func (Zone) isScope() {}
func Name(_ View, z *Zone) string { _ = any(*z); _ = Zone(*z); return (*struct{ name string })(z).name }`,
			faults: []string{"Name reads Zone.name"},
		},
		{
			name: "the_card_text_converts_a_struct_of_its_own_to_a_word",
			model: `type Zone struct{ name string }
func Make(View) Zone { return Zone(struct{ name string }{}) }`,
			faults: []string{"Make reads Zone.name"},
		},
		{
			name: "each_layer_reads_its_own_unexported_fields",
			model: `type Zone struct{ name string }; func (z Zone) Name() string { return z.name }
type Filter struct{ by func(View); n int }; func (f Filter) N() int { return f.n }`,
			words: []string{"Zone"},
		},
		{
			name: "a_constraint_over_a_sealed_interface_of_words",
			model: `type Event interface{ isEvent() }; type Drawn struct{}; func (Drawn) isEvent() {}
type comparableEvent interface{ Event; comparable }; func Each[E comparableEvent](View) {}`,
			text:  []string{"comparableEvent", "Each"},
			words: []string{"Event", "Drawn"},
		},
		{
			name: "a_generic_type_implementing_a_sealed_interface",
			model: `type Scope interface{ isScope() }
type List[T any] struct{ elems []T }; func (List[T]) isScope() {}
type Matching struct{ by func(View) }; func (Matching) isScope() {}`,
			text: []string{"List"},
		},
		{
			name: "a_pointer_receiver_implementer",
			model: `type Scope interface{ isScope() }
type Matching struct{ by func(View) }; func (*Matching) isScope() {}`,
			text: []string{"Scope"},
		},
		{
			name:   "a_generic_sealed_interface",
			model:  `type Of[T any] interface{ of() T }`,
			faults: []string{"Of is a generic sealed interface"},
		},
		{
			name:     "a_consumer_names_a_sealed_interface_through_an_import_alias",
			model:    cardText,
			consumer: `package sim; import m "mtg-engine/model"; var _ m.Ability`,
			faults:   []string{"sim writes model.Ability, which is card text: Ability -[its implementer]-> Static -[its declaration]-> View"},
		},
		{
			name:     "a_consumer_dot_imports_model",
			model:    cardText,
			consumer: `package sim; import . "mtg-engine/model"; var _ ObjectID`,
			faults:   []string{"sim dot-imports model"},
		},
		{
			name:     "a_consumer_writes_words",
			model:    cardText,
			consumer: `package sim; import "mtg-engine/model"; var _ model.ObjectID`,
		},
		{
			name:   "engine_returns_the_card_text_from_an_exported_method",
			model:  cardText,
			engine: `type Game struct{}; func (*Game) Abilities() []model.Ability { return nil }`,
			faults: []string{"the public API shows model.Ability through engine.Game > engine.Game.Abilities"},
		},
		{
			name:   "engine_holds_the_card_text_in_an_embedded_field",
			model:  cardText,
			engine: `type Object struct{ model.Static }`,
			faults: []string{"the public API shows model.Static through engine.Object > engine.Object.Static"},
		},
		{
			name:   "engine_shows_the_card_text_through_a_field_of_another_package_s_type",
			model:  cardText,
			engine: `func Read() layers.Row { return layers.Row{} }`,
			faults: []string{"the public API shows model.Ability through engine.Read > layers.Row.Ability"},
		},
		{
			name:   "engine_shows_the_card_text_through_an_alias",
			model:  cardText,
			engine: `type Ability = model.Ability`,
			faults: []string{"the public API shows model.Ability through engine.Ability"},
		},
		{
			name:   "engine_returns_the_card_text_through_an_unexported_alias",
			model:  cardText,
			engine: `type ability = model.Ability; func Read() ability { return nil }`,
			faults: []string{"the public API shows model.Ability through engine.Read"},
		},
		{
			name:   "engine_constrains_a_type_parameter_by_the_card_text",
			model:  cardText,
			engine: `func Each[T model.Ability](T) {}`,
			faults: []string{"the public API shows model.Ability through engine.Each"},
		},
		{
			name:   "engine_holds_the_card_text_in_an_unexported_field",
			model:  cardText,
			engine: `type Game struct{ ability model.Ability }`,
		},
		{
			name:     "an_exception_no_walk_reaches",
			model:    cardText,
			excepted: []string{"Ability"},
			faults:   []string{"the public API shows no model.Ability: take it out of layerExceptions"},
		},
		{
			name:     "an_exception_that_is_a_word",
			model:    cardText,
			engine:   `type Game struct{}; func (*Game) Object() model.ObjectID { return 0 }`,
			excepted: []string{"ObjectID"},
			faults:   []string{"model.ObjectID is a word: take it out of layerExceptions"},
		},
		{
			name:   "a_word_that_repeats_a_constant_expression_of_the_card_text",
			model:  "type Filter int; func (Filter) Match(View) {}\nconst ( first = int(Filter(1)) + iota; second )",
			text:   []string{"first"},
			words:  []string{"second"},
			faults: []string{"without the card text, model doesn't type-check"},
		},
		{
			name:  "a_variable_whose_value_reads_the_game",
			model: `var read = func(View) {}`,
			text:  []string{"read"},
		},
		{
			name:  "a_variable_whose_written_type_reads_the_game",
			model: `var read func(View)`,
			text:  []string{"read"},
		},
		{
			name:  "a_type_parameter_constrained_by_the_card_text",
			model: cardText + `type Box[T Ability] struct{}`,
			text:  []string{"Box"},
		},
		{
			name: "a_sealed_interface_whose_unexported_method_is_embedded",
			model: `type Scope interface{ interface{ isScope() } }
type Matching struct{ by func(View) }; func (Matching) isScope() {}`,
			text: []string{"Scope"},
		},
		{
			name:   "engine_embeds_an_unexported_type_with_an_exported_field",
			model:  cardText,
			engine: `type held struct{ Ability model.Ability }; type Object struct{ held }`,
			faults: []string{"the public API shows model.Ability through engine.Object > engine.Object.held > engine.held.Ability"},
		},
		{
			name:   "engine_interface_method_returns_the_card_text",
			model:  cardText,
			engine: `type Reader interface{ Ability() model.Ability }`,
			faults: []string{"the public API shows model.Ability through engine.Reader"},
		},
		{
			name:   "engine_interface_embeds_the_card_text",
			model:  cardText,
			engine: `type Reader interface{ model.Ability }`,
			faults: []string{"the public API shows model.Ability through engine.Reader"},
		},
		{
			name:   "engine_constraint_is_a_union_of_card_text",
			model:  cardText,
			engine: `type Any interface{ model.Static | int }`,
			faults: []string{"the public API shows model.Static through engine.Any"},
		},
		{
			name:   "engine_keys_a_map_by_the_card_text",
			model:  cardText,
			engine: `var Uses map[model.Ability]int`,
			faults: []string{"the public API shows model.Ability through engine.Uses"},
		},
		{
			name:   "engine_gives_a_type_argument_of_the_card_text",
			model:  cardText + `type List[T any] struct{ elems []T }`,
			engine: `func All() (l model.List[model.Ability]) { return l }`,
			faults: []string{"the public API shows model.Ability through engine.All"},
		},
		{
			name:   "engine_defines_a_type_over_the_card_text",
			model:  cardText,
			engine: `type Power model.Ability; var Attack Power`,
			faults: []string{"the public API shows model.Ability through engine.Power"},
		},
		{
			name:   "engine_defines_a_type_over_a_struct_with_the_card_text_unexported",
			model:  cardText,
			engine: `type Game struct{ ability model.Ability }; type Other Game`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fset := token.NewFileSet()
			parse := func(src string) []*ast.File {
				f, err := parser.ParseFile(fset, "", src, parser.SkipObjectResolution)
				if err != nil {
					t.Fatal(err)
				}
				return []*ast.File{f}
			}
			tree := layerTree{fset: fset, imports: importer.Default(), exceptions: map[string]string{}}
			tree.model = mustCheck(t, fset, tree.imports, modelPath, parse(prelude+tc.model))
			for _, name := range tc.excepted {
				tree.exceptions[name] = "a test"
			}
			if tc.consumer != "" {
				tree.consumers = []consumer{{name: "sim", files: parse(tc.consumer)}}
			}
			if tc.engine != "" {
				stubs := stubImporter{modelPath: tree.model.types}
				const layers = "mtg-engine/engine/internal/layers"
				stubs[layers] = mustCheck(t, fset, stubs, layers, parse(`package layers; import "mtg-engine/model"; type Row struct{ Ability model.Ability }`)).types
				src := `package engine; import ("mtg-engine/model"; "` + layers + `"); var _ model.ObjectID; var _ layers.Row; ` + tc.engine
				tree.api = []checkedPackage{mustCheck(t, fset, stubs, "mtg-engine/engine", parse(src))}
			}
			l := layersOf(tree.model)
			for _, name := range tc.text {
				if !l.isCardText(name) {
					t.Errorf("%s is a word, want card text", name)
				}
			}
			for _, name := range tc.words {
				if l.isCardText(name) {
					t.Errorf("%s is card text, want a word: %s", name, l.path(name))
				}
			}
			got := l.faults(tree)
			if !slices.EqualFunc(got, tc.faults, strings.Contains) {
				t.Errorf("faults() = %q, want %q", got, tc.faults)
			}
		})
	}
}

// TestModelFiles checks that a declaration in a file of the other layer is told, over stub sources.
func TestModelFiles(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, text, words string
		faults            []string
	}{
		{
			name:  "a_subject_in_both_layers_is_a_pair_of_files",
			text:  `type Filter func(View, Zone); func (Filter) Match() {}`,
			words: `type Zone int; func (Zone) Name() string { return "" }`,
		},
		{
			name: "a_word_in_a_file_of_the_card_text",
			text: `type Zone int; const deck Zone = 1`,
			faults: []string{
				"zz.go declares Zone, which is a word: declare it in zz_words.go",
				"zz.go declares deck, which is a word: declare it in zz_words.go",
			},
		},
		{
			name:   "card_text_in_a_file_of_the_words",
			words:  `func Check(View) {}`,
			faults: []string{"zz_words.go declares Check, which is card text: declare it in zz.go"},
		},
		{
			name:  "a_method_that_reads_the_game_added_to_a_word",
			words: `type Zone int; func (Zone) SeenBy(View) {}`,
			faults: []string{
				"zz_words.go declares Zone, which is card text",
				"zz_words.go declares Zone.SeenBy, which is card text",
			},
		},
		{
			name:   "a_method_of_a_word_in_a_file_of_the_card_text",
			text:   `func (Zone) Name() string { return "" }`,
			words:  `type Zone int`,
			faults: []string{"zz.go declares Zone.Name, which is a word"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fset := token.NewFileSet()
			var files []*ast.File
			for _, src := range [][2]string{
				{"view.go", "type View interface{ Turn() int }; type Ctx interface{ Draw() }"},
				{"zz.go", tc.text},
				{"zz_words.go", tc.words},
			} {
				f, err := parser.ParseFile(fset, src[0], "package model\n"+src[1], parser.SkipObjectResolution)
				if err != nil {
					t.Fatal(err)
				}
				files = append(files, f)
			}
			l := layersOf(mustCheck(t, fset, importer.Default(), modelPath, files))
			if got := l.fileFaults(fset); !slices.EqualFunc(got, tc.faults, strings.Contains) {
				t.Errorf("fileFaults() = %q, want %q", got, tc.faults)
			}
		})
	}
}

// TestLayerPackages checks which packages of the module are held as consumers and which as the public API: a filter narrowed by mistake would go unseen on a clean tree.
func TestLayerPackages(t *testing.T) {
	t.Parallel()
	tests := []struct {
		path             string
		consumer, public bool
	}{
		{path: "mtg-engine/model"},
		{path: "mtg-engine/cards"},
		{path: "mtg-engine/engine", public: true},
		{path: "mtg-engine/engine/choices", consumer: true, public: true},
		{path: "mtg-engine/engine/spellcast", consumer: true, public: true},
		{path: "mtg-engine/engine/internal/rules"},
		{path: "mtg-engine/internal/cardtext"},
		{path: "mtg-engine/sim", consumer: true},
		{path: "mtg-engine/legality", consumer: true},
		{path: "mtg-engine/cmd/simulate", consumer: true},
	}
	for _, tc := range tests {
		t.Run(path.Base(tc.path), func(t *testing.T) {
			t.Parallel()

			if got := isConsumer(tc.path); got != tc.consumer {
				t.Errorf("isConsumer(%q) = %t, want %t", tc.path, got, tc.consumer)
			}
			if got := isPublicEngine(tc.path); got != tc.public {
				t.Errorf("isPublicEngine(%q) = %t, want %t", tc.path, got, tc.public)
			}
		})
	}
}

// layerTree is what the layers of model are held against.
type layerTree struct {
	fset      *token.FileSet
	imports   types.Importer
	model     checkedPackage
	consumers []consumer
	// api are the packages whose exported declarations are the public API.
	api        []checkedPackage
	exceptions map[string]string
}

// layerStep is one edge between two names of model: the name it leads to, and what of the other writes it.
type layerStep struct{ to, via string }

// modelLayers are the two layers of model (ADR 0004): the card text, every name that reaches View or Ctx and every unexported one only those name,
// and the words, every other one.
type modelLayers struct {
	model checkedPackage
	// reaches are the steps from each name to those it writes.
	reaches map[string][]layerStep
	// cardText holds, for each name of the card text, the step that put it there, on a way to View or Ctx.
	cardText map[string]layerStep
	// unplaced are the sealed interfaces the definition can't place.
	unplaced []string
}

// layersOf computes the layers of the package.
func layersOf(model checkedPackage) modelLayers {
	l := modelLayers{model: model, reaches: map[string][]layerStep{}, cardText: map[string]layerStep{}}
	for _, f := range model.files {
		for _, d := range f.Decls {
			l.addDecl(d)
		}
	}
	l.addSealed()
	l.spread()
	l.takeOwn()
	return l
}

// addDecl links each name the declaration declares to those it writes.
func (l *modelLayers) addDecl(d ast.Decl) {
	switch d := d.(type) {
	case *ast.FuncDecl:
		owner, via := l.ownerOf(d), "its signature"
		body := "its body"
		if d.Recv != nil {
			via = "method " + d.Name.Name
			body = via + " (body)"
		}
		l.addWritten(owner, via, d.Type)
		if d.Body != nil {
			l.addWritten(owner, body, d.Body)
		}
	case *ast.GenDecl:
		for _, s := range d.Specs {
			switch s := s.(type) {
			case *ast.TypeSpec:
				if s.TypeParams != nil {
					for _, p := range s.TypeParams.List {
						l.addWritten(s.Name.Name, "its type parameters", p.Type)
					}
				}
				l.addWritten(s.Name.Name, "its declaration", s.Type)
			case *ast.ValueSpec:
				l.addValues(s)
			}
		}
	}
}

// ownerOf returns the name a function declaration belongs to: its receiver's type, or its own.
func (l *modelLayers) ownerOf(fd *ast.FuncDecl) string {
	if fd.Recv == nil {
		return fd.Name.Name
	}
	recv := l.model.info.Defs[fd.Name].(*types.Func).Signature().Recv().Type()
	if p, ok := recv.(*types.Pointer); ok {
		recv = p.Elem()
	}
	return recv.(*types.Named).Obj().Name()
}

func (l *modelLayers) addWritten(from, via string, n ast.Node) {
	for _, to := range l.written(n) {
		l.link(from, to, via)
	}
}

// written returns the names of model the node writes.
func (l *modelLayers) written(n ast.Node) []string {
	var names []string
	ast.Inspect(n, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if o := l.model.info.Uses[id]; o != nil && o.Parent() == l.scope() {
				names = append(names, o.Name())
			}
		}
		return true
	})
	return names
}

func (l *modelLayers) link(from, to, via string) {
	if from != to && !slices.ContainsFunc(l.reaches[from], func(s layerStep) bool { return s.to == to }) {
		l.reaches[from] = append(l.reaches[from], layerStep{to: to, via: via})
	}
}

func (l *modelLayers) scope() *types.Scope { return l.model.types.Scope() }

// addValues links each variable or constant to what its written type, its value and its checked type name: a constant of a group that repeats the first one's type writes none.
func (l *modelLayers) addValues(s *ast.ValueSpec) {
	for i, n := range s.Names {
		if n.Name == "_" {
			continue
		}
		if s.Type != nil {
			l.addWritten(n.Name, "its type", s.Type)
		}
		l.addType(n.Name, l.model.info.Defs[n].Type())
		for j, v := range s.Values {
			if len(s.Values) != len(s.Names) || i == j {
				l.addWritten(n.Name, "its value", v)
			}
		}
	}
}

// addType links the name to the types of model the type is made of.
func (l *modelLayers) addType(from string, t types.Type) {
	switch t := t.(type) {
	case *types.Named:
		if t.Obj().Pkg() == l.model.types {
			l.link(from, t.Obj().Name(), "its type")
		}
		for arg := range t.TypeArgs().Types() {
			l.addType(from, arg)
		}
	case *types.Map:
		l.addType(from, t.Key())
		l.addType(from, t.Elem())
	case interface{ Elem() types.Type }: // a pointer, a slice, an array, a channel
		l.addType(from, t.Elem())
	}
}

// addSealed links each sealed interface and its implementers both ways: no other package can implement it, so they can't be parted.
func (l *modelLayers) addSealed() {
	all := l.namedTypes()
	for _, n := range all {
		iface, ok := n.Underlying().(*types.Interface)
		// A constraint, such as one that adds comparable, is no type of a value, and another package can declare it: it ties no types together.
		if !ok || !iface.IsMethodSet() || !isSealed(iface) {
			continue
		}
		if n.TypeParams().Len() > 0 {
			l.unplaced = append(l.unplaced, n.Obj().Name())
			continue
		}
		for _, impl := range all {
			if !types.IsInterface(impl) && implements(impl, iface) {
				l.link(n.Obj().Name(), impl.Obj().Name(), "its implementer")
				l.link(impl.Obj().Name(), n.Obj().Name(), "the sealed interface it implements")
			}
		}
	}
}

// namedTypes returns the types the package declares, its aliases left out.
func (l *modelLayers) namedTypes() []*types.Named {
	var named []*types.Named
	for _, name := range l.scope().Names() {
		if tn, ok := l.scope().Lookup(name).(*types.TypeName); ok && !tn.IsAlias() {
			named = append(named, tn.Type().(*types.Named))
		}
	}
	return named
}

// isSealed reports whether the interface has an unexported method, an embedded one included.
func isSealed(iface *types.Interface) bool {
	for m := range iface.Methods() {
		if !m.Exported() {
			return true
		}
	}
	return false
}

// implements reports whether the type, or a pointer to it, implements the interface, a generic one given int for each of its parameters.
func implements(n *types.Named, iface *types.Interface) bool {
	var t types.Type = n
	if n.TypeParams().Len() > 0 {
		args := slices.Repeat([]types.Type{types.Typ[types.Int]}, n.TypeParams().Len())
		instance, err := types.Instantiate(nil, n, args, false)
		if err != nil {
			return false
		}
		t = instance
	}
	return types.Implements(t, iface) || types.Implements(types.NewPointer(t), iface)
}

// spread puts into the card text every name that reaches View or Ctx, breadth-first from them.
func (l *modelLayers) spread() {
	l.cardText["View"], l.cardText["Ctx"] = layerStep{}, layerStep{}
	for found := true; found; {
		next := map[string]layerStep{}
		for _, from := range slices.Sorted(maps.Keys(l.reaches)) {
			if l.isCardText(from) {
				continue
			}
			steps := slices.SortedFunc(slices.Values(l.reaches[from]), func(a, b layerStep) int { return strings.Compare(a.to, b.to) })
			if i := slices.IndexFunc(steps, func(s layerStep) bool { return l.isCardText(s.to) }); i >= 0 {
				next[from] = steps[i]
			}
		}
		maps.Copy(l.cardText, next)
		found = len(next) > 0
	}
}

// takeOwn puts into the card text every unexported name it names and no word does, and so on through those: no other package can name one,
// so it goes where its readers are.
func (l *modelLayers) takeOwn() {
	own := l.unnamedByWords()
	for found := true; found; {
		next := map[string]layerStep{}
		for _, from := range slices.Sorted(maps.Keys(l.reaches)) {
			if !l.isCardText(from) {
				continue
			}
			for _, s := range l.reaches[from] {
				if own[s.to] && !l.isCardText(s.to) {
					next[s.to] = layerStep{to: from, via: "named by the card text alone, as by"}
				}
			}
		}
		maps.Copy(l.cardText, next)
		found = len(next) > 0
	}
}

// unnamedByWords returns the most unexported names outside the card text that no word outside them names, so that names which name each other stay together.
func (l *modelLayers) unnamedByWords() map[string]bool {
	own := map[string]bool{}
	for _, name := range l.scope().Names() {
		if !token.IsExported(name) && !l.isCardText(name) {
			own[name] = true
		}
	}
	for found := true; found; {
		found = false
		for from, steps := range l.reaches {
			if l.isCardText(from) || own[from] {
				continue
			}
			for _, s := range steps {
				if own[s.to] {
					delete(own, s.to)
					found = true
				}
			}
		}
	}
	return own
}

func (l *modelLayers) isCardText(name string) bool {
	_, ok := l.cardText[name]
	return ok
}

// faults returns what of the tree breaks the rules the layers hold.
func (l *modelLayers) faults(tree layerTree) []string {
	var faults []string
	if l.scope().Lookup("View") == nil || l.scope().Lookup("Ctx") == nil {
		faults = append(faults, "model has no View or no Ctx, which the card text is defined by")
	}
	for _, name := range l.unplaced {
		faults = append(faults, name+" is a generic sealed interface, which the definition can't place (ADR 0004)")
	}
	for _, c := range tree.consumers {
		faults = append(faults, l.consumerFaults(c)...)
	}
	faults = append(faults, l.apiFaults(tree.api, tree.exceptions)...)
	faults = append(faults, l.unexportedFaults()...)
	return append(faults, l.aloneFaults(tree.fset, tree.imports)...)
}

// consumerFaults tells the card text the consumer writes, for which there is no exception.
func (l *modelLayers) consumerFaults(c consumer) []string {
	if slices.ContainsFunc(c.files, func(f *ast.File) bool { return importName(f, modelPath) == "." }) {
		return []string{c.name + " dot-imports model: import it by a name, by which what it writes is read"}
	}
	var faults []string
	for _, name := range c.writes() {
		if l.isCardText(name) {
			faults = append(faults, fmt.Sprintf("%s writes model.%s, which is card text: %s: write a word, or move what the name needs out of the consumer", c.name, name, l.path(name)))
		}
	}
	return faults
}

// path returns a shortest path from the name of the card text to View or Ctx.
func (l *modelLayers) path(name string) string {
	var b strings.Builder
	b.WriteString(name)
	for step := l.cardText[name]; step.to != ""; step = l.cardText[step.to] {
		fmt.Fprintf(&b, " -[%s]-> %s", step.via, step.to)
	}
	return b.String()
}

// apiFaults tells the card text the public API shows but for the exceptions, and the exceptions that aren't needed.
func (l *modelLayers) apiFaults(api []checkedPackage, exceptions map[string]string) []string {
	w := apiWalk{shown: map[string]string{}, seen: map[types.Type]bool{}}
	for _, p := range api {
		for _, name := range p.types.Scope().Names() {
			if o := p.types.Scope().Lookup(name); o.Exported() {
				w.walk(o.Type(), p.types.Name()+"."+name)
			}
		}
		w.apiReads(p)
	}
	var faults []string
	for _, name := range slices.Sorted(maps.Keys(w.shown)) {
		if l.isCardText(name) && exceptions[name] == "" {
			faults = append(faults, fmt.Sprintf("the public API shows model.%s through %s, which is card text: %s: return a word, or take the case to ADR 0004", name, w.shown[name], l.path(name)))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(exceptions)) {
		switch _, shown := w.shown[name]; {
		case !l.isCardText(name):
			faults = append(faults, "model."+name+" is a word: take it out of layerExceptions")
		case !shown:
			faults = append(faults, "the public API shows no model."+name+": take it out of layerExceptions")
		}
	}
	return faults
}

// aloneFaults type-checks model without the declarations of the card text, which checks the edges of the definition against the compiler.
func (l *modelLayers) aloneFaults(fset *token.FileSet, imports types.Importer) []string {
	var words []*ast.File
	for _, f := range l.model.files {
		kept := *f
		kept.Decls = nil
		for _, d := range f.Decls {
			if d = l.wordsOf(d); d != nil {
				kept.Decls = append(kept.Decls, d)
			}
		}
		words = append(words, &kept)
	}
	var faults []string
	conf := types.Config{Importer: imports, Error: func(err error) {
		if !strings.Contains(err.Error(), "imported and not used") {
			faults = append(faults, "without the card text, model doesn't type-check: "+err.Error())
		}
	}}
	_, _ = conf.Check(modelPath, fset, words, nil) // its errors are told to Error
	return faults
}

// wordsOf returns what of the declaration is left once the card text is taken out, nil if nothing is.
func (l *modelLayers) wordsOf(d ast.Decl) ast.Decl {
	switch d := d.(type) {
	case *ast.FuncDecl:
		if l.isCardText(l.ownerOf(d)) {
			return nil
		}
	case *ast.GenDecl:
		if d.Tok == token.IMPORT {
			return d
		}
		kept := *d
		kept.Specs = slices.DeleteFunc(slices.Clone(d.Specs), l.declaresCardText)
		if len(kept.Specs) == 0 {
			return nil
		}
		return &kept
	}
	return d
}

// declaresCardText reports whether the spec declares a name of the card text, or, declaring none, as "var _ I = T{}" does, writes one.
func (l *modelLayers) declaresCardText(s ast.Spec) bool {
	switch s := s.(type) {
	case *ast.TypeSpec:
		return l.isCardText(s.Name.Name)
	case *ast.ValueSpec:
		var named []string
		for _, n := range s.Names {
			if n.Name != "_" {
				named = append(named, n.Name)
			}
		}
		if len(named) == 0 {
			named = l.written(s)
		}
		return slices.ContainsFunc(named, l.isCardText)
	}
	return false
}

// exported counts the exported names of each layer.
func (l *modelLayers) exported() (words, cardText int) {
	for _, name := range l.scope().Names() {
		switch {
		case !token.IsExported(name):
		case l.isCardText(name):
			cardText++
		default:
			words++
		}
	}
	return words, cardText
}

// unexportedFaults tells the unexported names, fields and methods of the words that a declaration of the card text names, or fills or converts without naming,
// which a package of the words alone would not give it.
func (l *modelLayers) unexportedFaults() []string {
	fieldOf := map[*types.Var]string{}
	for _, n := range l.namedTypes() {
		if s, ok := n.Underlying().(*types.Struct); ok && !l.isCardText(n.Obj().Name()) {
			for f := range s.Fields() {
				fieldOf[f] = n.Obj().Name()
			}
		}
	}
	faults := map[string]bool{}
	look := func(reader string, n ast.Node) {
		read := func(name string) {
			faults[fmt.Sprintf("%s reads %s, which is unexported and of a word: export it, move it to the card text, or do without (ADR 0004)", reader, name)] = true
		}
		ast.Inspect(n, func(n ast.Node) bool {
			for _, name := range l.unnamedReads(n, fieldOf) {
				read(name)
			}
			id, ok := n.(*ast.Ident)
			if !ok || token.IsExported(id.Name) {
				return true
			}
			switch o := l.model.info.Uses[id].(type) {
			case *types.Func:
				if recv := o.Signature().Recv(); recv != nil {
					if t := receiverName(recv.Type()); t != "" && !l.isCardText(t) {
						read(t + "." + o.Name())
					}
					return true
				}
			case *types.Var:
				if t, ok := fieldOf[o.Origin()]; ok {
					read(t + "." + o.Name())
				}
			}
			if o := l.model.info.Uses[id]; o != nil && o.Parent() == l.scope() && !l.isCardText(o.Name()) {
				read(o.Name())
			}
			return true
		})
	}
	for _, f := range l.model.files {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if owner := l.ownerOf(d); l.isCardText(owner) {
					if d.Recv != nil {
						owner += "." + d.Name.Name
					}
					look(owner, d)
				}
			case *ast.GenDecl:
				for _, s := range d.Specs {
					if l.declaresCardText(s) {
						look(specName(s), s)
					}
				}
			}
		}
	}
	return slices.Sorted(maps.Keys(faults))
}

// unnamedReads returns the unexported fields of words that the node reaches with no identifier: by a literal that gives its fields no keys, or by a conversion
// between a word's struct and a struct that is no word's.
func (l *modelLayers) unnamedReads(n ast.Node, fieldOf map[*types.Var]string) []string {
	hidden := func(e ast.Expr) (fields []string, isStruct bool) {
		t := l.model.info.TypeOf(e)
		if p, ok := t.Underlying().(*types.Pointer); ok {
			t = p.Elem()
		}
		s, isStruct := t.Underlying().(*types.Struct)
		if !isStruct {
			return nil, false
		}
		for f := range s.Fields() {
			if word, ok := fieldOf[f.Origin()]; ok && !f.Exported() {
				fields = append(fields, word+"."+f.Name())
			}
		}
		return fields, true
	}
	switch n := n.(type) {
	case *ast.CompositeLit:
		if len(n.Elts) == 0 {
			return nil
		}
		if _, keyed := n.Elts[0].(*ast.KeyValueExpr); keyed {
			return nil
		}
		fields, _ := hidden(n)
		return fields
	case *ast.CallExpr:
		if !l.model.info.Types[n.Fun].IsType() {
			return nil
		}
		from, fromStruct := hidden(n.Args[0])
		to, toStruct := hidden(n.Fun)
		if fromStruct && toStruct && (len(from) == 0) != (len(to) == 0) {
			return append(from, to...)
		}
	}
	return nil
}

// fileFaults tells the declarations in a file of the other layer than theirs: a file named X_words.go declares words, and every other one card text.
func (l *modelLayers) fileFaults(fset *token.FileSet) []string {
	var faults []string
	for _, f := range l.model.files {
		file := filepath.Base(fset.Position(f.Pos()).Filename)
		subject, words := strings.CutSuffix(strings.TrimSuffix(file, ".go"), "_words")
		hold := func(name string, cardText bool) {
			switch {
			case cardText && words:
				faults = append(faults, fmt.Sprintf("%s declares %s, which is card text: declare it in %s.go (ADR 0004)", file, name, subject))
			case !cardText && !words:
				faults = append(faults, fmt.Sprintf("%s declares %s, which is a word: declare it in %s_words.go (ADR 0004)", file, name, subject))
			}
		}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				name := l.ownerOf(d)
				cardText := l.isCardText(name)
				if d.Recv != nil {
					name += "." + d.Name.Name
				}
				hold(name, cardText)
			case *ast.GenDecl:
				if d.Tok == token.IMPORT {
					continue
				}
				for _, s := range d.Specs {
					hold(specName(s), l.declaresCardText(s))
				}
			}
		}
	}
	return faults
}

// specName returns the first name a spec of a type, a variable or a constant declares.
func specName(s ast.Spec) string {
	if t, ok := s.(*ast.TypeSpec); ok {
		return t.Name.Name
	}
	return s.(*ast.ValueSpec).Names[0].Name
}

// receiverName returns the name of the type of a method's receiver, or "" for that of an interface no name declares.
func receiverName(t types.Type) string {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	if named, ok := t.(*types.Named); ok {
		return named.Obj().Name()
	}
	return ""
}

// consumer is a package that reads the engine from outside, as its non-test files are parsed.
type consumer struct {
	name  string
	files []*ast.File
}

// writes returns the names of model the consumer writes, read by syntax: the selectors on what each file calls its import of model.
func (c consumer) writes() []string {
	var names []string
	for _, f := range c.files {
		names = append(names, selected(f, importName(f, modelPath))...)
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// apiWalk walks what exported declarations show, keeping for each type of model the first way that led to it.
type apiWalk struct {
	shown map[string]string
	seen  map[types.Type]bool
}

func (w apiWalk) walk(t types.Type, via string) {
	if w.seen[t] {
		return
	}
	w.seen[t] = true
	switch t := t.(type) {
	case *types.Alias:
		w.walk(types.Unalias(t), via)
	case *types.Named:
		w.walkNamed(t, via)
	case *types.TypeParam:
		w.walk(t.Constraint(), via)
	case *types.Map:
		w.walk(t.Key(), via)
		w.walk(t.Elem(), via)
	case interface{ Elem() types.Type }: // a pointer, a slice, an array, a channel
		w.walk(t.Elem(), via)
	case *types.Signature:
		for p := range t.TypeParams().TypeParams() {
			w.walk(p, via)
		}
		for v := range t.Params().Variables() {
			w.walk(v.Type(), via)
		}
		for v := range t.Results().Variables() {
			w.walk(v.Type(), via)
		}
	case *types.Struct:
		for f := range t.Fields() {
			if f.Exported() || f.Embedded() {
				w.walk(f.Type(), via+"."+f.Name())
			}
		}
	case *types.Interface:
		for e := range t.EmbeddedTypes() {
			w.walk(e, via)
		}
		for m := range t.ExplicitMethods() {
			if m.Exported() {
				w.walk(m.Type(), via+"."+m.Name())
			}
		}
	case *types.Union:
		for term := range t.Terms() {
			w.walk(term.Type(), via)
		}
	}
}

// walkNamed records a type of model without entering it, and enters a type of another package of the module.
func (w apiWalk) walkNamed(t *types.Named, via string) {
	for arg := range t.TypeArgs().Types() {
		w.walk(arg, via)
	}
	switch p := t.Obj().Pkg(); {
	case p == nil || !strings.HasPrefix(p.Path(), "mtg-engine/"):
	case p.Path() == modelPath:
		w.record(t.Obj().Name(), via)
	default:
		via += " > " + p.Name() + "." + t.Obj().Name()
		for param := range t.TypeParams().TypeParams() {
			w.walk(param, via)
		}
		w.walk(t.Underlying(), via)
		for m := range t.Methods() {
			if m.Exported() {
				w.walk(m.Type(), via+"."+m.Name())
			}
		}
	}
}

// record keeps the way that led to the name of model, unless one already did.
func (w apiWalk) record(name, via string) {
	if _, ok := w.shown[name]; !ok {
		w.shown[name] = via
	}
}

// apiReads records the types of model that an exported type of the package is declared over, read by syntax: the checker gives such a type what is under model's, and its name is gone.
// A struct, an interface or a function type written out keeps the names it shows, which walk reads.
func (w apiWalk) apiReads(p checkedPackage) {
	for _, f := range p.files {
		local := importName(f, modelPath)
		for _, d := range f.Decls {
			gen, ok := d.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, s := range gen.Specs {
				spec, ok := s.(*ast.TypeSpec)
				if !ok || !spec.Name.IsExported() {
					continue
				}
				switch spec.Type.(type) {
				case *ast.StructType, *ast.InterfaceType, *ast.FuncType:
				default:
					for _, name := range selected(spec.Type, local) {
						w.record(name, p.types.Name()+"."+spec.Name.Name)
					}
				}
			}
		}
	}
}

// selected returns the names the node selects on the identifier.
func selected(n ast.Node, on string) []string {
	var names []string
	ast.Inspect(n, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == on {
				names = append(names, sel.Sel.Name)
			}
		}
		return true
	})
	return names
}

// importName returns what the file calls the package of the path, or "" if it doesn't import it.
func importName(f *ast.File, path string) string {
	for _, spec := range f.Imports {
		if spec.Path.Value != strconv.Quote(path) {
			continue
		}
		if spec.Name != nil {
			return spec.Name.Name
		}
		return path[strings.LastIndex(path, "/")+1:]
	}
	return ""
}

// isPublicEngine reports whether the package's exported declarations are the engine's public API: engine and the packages under it that aren't internal.
func isPublicEngine(path string) bool {
	return (path == "mtg-engine/engine" || strings.HasPrefix(path, "mtg-engine/engine/")) && !slices.Contains(strings.Split(path, "/"), "internal")
}

// isConsumer reports whether the package reads the engine from outside: it is neither model, the cards, the engine's own package nor under an internal directory.
func isConsumer(path string) bool {
	return path != modelPath && path != "mtg-engine/cards" && path != "mtg-engine/engine" && !slices.Contains(strings.Split(path, "/"), "internal")
}

// mustParseConsumers parses the non-test files of every consumer, which type-checking would need the cards compiled for.
func mustParseConsumers(t *testing.T, fset *token.FileSet) []consumer {
	t.Helper()
	out, err := exec.Command("go", "list", "-json=ImportPath,Dir,GoFiles", "mtg-engine/...").Output()
	if err != nil {
		t.Fatal(err)
	}
	var consumers []consumer
	for d := json.NewDecoder(bytes.NewReader(out)); ; {
		var p listedPackage
		if err := d.Decode(&p); errors.Is(err, io.EOF) {
			return consumers
		} else if err != nil {
			t.Fatal(err)
		}
		if isConsumer(p.ImportPath) {
			consumers = append(consumers, consumer{name: strings.TrimPrefix(p.ImportPath, "mtg-engine/"), files: mustParse(t, fset, p)})
		}
	}
}
