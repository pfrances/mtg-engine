package main

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// stubEngine declares what the rewrite reads of engine, as it is once PlayerStart.Library is a Library.
const stubEngine = `package engine
type Library struct{ cards []string }
func NewLibrary(cards ...string) Library { return Library{cards} }
type PlayerStart struct {
	Life    int
	Library Library
	Hand    []string
}
type Start struct{ Players []PlayerStart }
type Deck struct{ Library []string }
`

// TestRewrite checks what the rewrite makes of each way a start's library is written (#246), which leaves alone a deck's and one already a Library.
func TestRewrite(t *testing.T) {
	t.Parallel()

	const head = `package engine_test

import "mtg-engine/engine"

func names() []string { return nil }

`
	tests := []struct {
		name      string
		src, want string
		sites     int
		refused   []string
	}{
		{
			name:  "literal",
			src:   `var _ = engine.PlayerStart{Life: 1, Library: []string{"Island", "Forest"}, Hand: []string{"Opt"}}`,
			want:  `var _ = engine.PlayerStart{Life: 1, Library: engine.NewLibrary("Island", "Forest"), Hand: []string{"Opt"}}`,
			sites: 1,
		},
		{
			name: "literal_over_lines_with_comments",
			src: `var _ = []engine.PlayerStart{{Library: []string{
	"Island", // drawn last
	"Forest",
}}}`,
			want: `var _ = []engine.PlayerStart{{Library: engine.NewLibrary(
	"Island", // drawn last
	"Forest",
)}}`,
			sites: 1,
		},
		{
			name: "variable_and_call",
			src: `var lib = []string{"Opt"}
var _ = []*engine.PlayerStart{{Library: lib}, {Library: names()}}`,
			want: `var lib = []string{"Opt"}
var _ = []*engine.PlayerStart{{Library: engine.NewLibrary(lib...)}, {Library: engine.NewLibrary(names()...)}}`,
			sites: 2,
		},
		{
			name:  "literal_with_index_keys",
			src:   `var _ = engine.PlayerStart{Library: []string{1: "Opt"}}`,
			want:  `var _ = engine.PlayerStart{Library: engine.NewLibrary([]string{1: "Opt"}...)}`,
			sites: 1,
		},
		{
			name: "assignments",
			src: `func f(s engine.Start, lib []string) {
	s.Players[0].Library = []string{}
	s.Players[1].Library = nil
	p := &s.Players[0]
	p.Library, p.Hand = lib, lib
}`,
			want: `func f(s engine.Start, lib []string) {
	s.Players[0].Library = engine.NewLibrary()
	s.Players[1].Library = engine.Library{}
	p := &s.Players[0]
	p.Library, p.Hand = engine.NewLibrary(lib...), lib
}`,
			sites: 3,
		},
		{
			name: "a_deck_and_a_library_are_left",
			src: `var _ = engine.Deck{Library: []string{"Island"}}
var _ = engine.PlayerStart{Library: engine.NewLibrary("Island")}

func f(d engine.Deck, p engine.PlayerStart) { d.Library = nil; p.Library = engine.NewLibrary() }`,
			want: `var _ = engine.Deck{Library: []string{"Island"}}
var _ = engine.PlayerStart{Library: engine.NewLibrary("Island")}

func f(d engine.Deck, p engine.PlayerStart) { d.Library = nil; p.Library = engine.NewLibrary() }`,
		},
		{
			name: "refused",
			src: `func two() (a, b []string) { return nil, nil }

var _ = engine.PlayerStart{1, []string{"Island"}, nil}

func f(p engine.PlayerStart) {
	p.Library, p.Hand = two()
	p.Library = undefined
}`,
			want: `func two() (a, b []string) { return nil, nil }

var _ = engine.PlayerStart{1, []string{"Island"}, nil}

func f(p engine.PlayerStart) {
	p.Library, p.Hand = two()
	p.Library = undefined
}`,
			refused: []string{"x_test.go:9:9: a PlayerStart without field names", "x_test.go:12:2: a library from a call of several values", "x_test.go:13:14: a library of unknown type"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustRewrite(t, "mtg-engine/engine_test", head+tc.src+"\n")

			if diff := cmp.Diff(head+tc.want+"\n", string(got.src)); diff != "" {
				t.Errorf("rewriteFile() source mismatch (-want +got):\n%s", diff)
			}
			if got.sites != tc.sites {
				t.Errorf("rewriteFile() sites = %d, want %d", got.sites, tc.sites)
			}
			if !slices.Equal(got.refused, tc.refused) {
				t.Errorf("rewriteFile() refused = %q, want %q", got.refused, tc.refused)
			}
		})
	}
}

// TestRewriteImports checks that the rewrite names engine as the file does, not at all in engine itself, and imports it in a file that doesn't (#246).
func TestRewriteImports(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, path, src, want string
	}{
		{
			name: "another_name",
			path: "mtg-engine/engine_test",
			src:  "package engine_test\n\nimport e \"mtg-engine/engine\"\n\nvar _ = e.PlayerStart{Library: nil}\n",
			want: "package engine_test\n\nimport e \"mtg-engine/engine\"\n\nvar _ = e.PlayerStart{Library: e.Library{}}\n",
		},
		{
			name: "engine_itself",
			path: "mtg-engine/engine",
			src:  "package engine\n\nvar _ = PlayerStart{Library: []string{\"Island\"}}\n",
			want: "package engine\n\nvar _ = PlayerStart{Library: NewLibrary(\"Island\")}\n",
		},
		{
			name: "no_import",
			path: "mtg-engine/engine_test",
			src:  "package engine_test\n\nimport (\n\t\"testing\"\n)\n\nfunc f(_ *testing.T) { s := start(); s.Players[0].Library = nil }\n",
			want: "package engine_test\n\nimport (\n\t\"testing\"\n\n\t\"mtg-engine/engine\"\n)\n\nfunc f(_ *testing.T) { s := start(); s.Players[0].Library = engine.Library{} }\n",
		},
		{
			name: "no_import_beside_a_single_one",
			path: "mtg-engine/engine_test",
			src:  "package engine_test\n\nimport \"testing\"\n\nfunc f(_ *testing.T) { s := start(); s.Players[0].Library = nil }\n",
			want: "package engine_test\n\nimport (\n\t\"testing\"\n\n\t\"mtg-engine/engine\"\n)\n\nfunc f(_ *testing.T) { s := start(); s.Players[0].Library = engine.Library{} }\n",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustRewrite(t, tc.path, tc.src)

			if diff := cmp.Diff(tc.want, string(got.src)); diff != "" {
				t.Errorf("rewriteFile() source mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// mustRewrite rewrites the source of a file of the package of the path, which may import the stub engine; a helper file of the package declares start, which returns its Start.
func mustRewrite(t *testing.T, path, src string) rewritten {
	t.Helper()

	fset := token.NewFileSet()
	parse := func(name, src string) *ast.File {
		f, err := parser.ParseFile(fset, name, src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	stub, err := (&types.Config{}).Check(enginePath, fset, []*ast.File{parse("engine.go", stubEngine)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	file := parse("x_test.go", src)
	var files []*ast.File
	switch path {
	case enginePath:
		files = []*ast.File{file, parse("engine.go", stubEngine)}
	default:
		files = []*ast.File{file, parse("helper_test.go", "package engine_test\n\nimport \"mtg-engine/engine\"\n\nfunc start() engine.Start { return engine.Start{} }\n")}
	}
	_, info := check(fset, stubImporter{stub: stub, fallback: importer.Default()}, path, files)
	got, err := rewriteFile(fset, file, []byte(src), info, path)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// stubImporter imports the stub engine, and every other package as fallback does.
type stubImporter struct {
	stub     *types.Package
	fallback types.Importer
}

func (s stubImporter) Import(path string) (*types.Package, error) {
	if path == enginePath {
		return s.stub, nil
	}
	return s.fallback.Import(path)
}
