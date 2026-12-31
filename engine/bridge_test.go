package engine_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"testing"
)

// maxBridgePositionBuilderUses is the most times the tests may use a position builder of the bridge. It only goes down:
// a change that lowers the number of uses may lower it to that number. One that doesn't leaves it: an exact number would be merged wrong from two changes that each remove a use.
const maxBridgePositionBuilderUses = 3550

// The bridge's files. The position builders call one another there, which isn't a test using one.
const (
	bridgeFile      = "export_test.go"
	bridgeReadsFile = "reads_export_test.go"
)

// positionBuilders returns the functions of the bridge that lay down what an [engine.Start] states (#696):
// a test that uses one states a position no game reached, with no state-based check.
// The rest of the bridge isn't counted: reads, acts the public API has no player for, and what a start can't state, such as mana in a pool (500.5).
func positionBuilders() []string {
	return []string{
		"DealCommanderDamage", "EmptyLibrary", "GivePoisonCounters", "MarkDamage", "PutCardInHand", "PutCardOntoBattlefield",
		"PutCommanderInCommandZone", "PutCommanderOnTopOfLibrary", "PutCounters", "PutInGraveyard", "PutInHand",
		"PutOnTopOfLibrary", "PutOntoBattlefield", "PutOntoBattlefieldOwnedBy", "PutTokenCopyOntoBattlefield", "PutTokenOntoBattlefield",
		"SetFormat", "SetLife", "Tap",
	}
}

// TestTheUsesOfTheBridgesPositionBuildersDontRise checks that no test newly lays down with the bridge what a start can state (#696).
// It counts direct uses only: a helper that uses a builder counts once however often it is called, and review holds a new test that lays its position through such a helper.
func TestTheUsesOfTheBridgesPositionBuildersDontRise(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatalf("Glob() returned unexpected error: %v", err)
	}
	builders := positionBuilders()
	uses := 0
	for _, file := range files {
		if file == bridgeFile || file == bridgeReadsFile {
			continue
		}
		for _, name := range namesOfTheEngine(mustParse(t, file)) {
			if slices.Contains(builders, name) {
				uses++
			}
		}
	}
	if uses > maxBridgePositionBuilderUses {
		t.Errorf("the tests use the bridge's position builders %d times, want at most %d: state the position in a Start (startAt, startInMainPhase; docs/testing.md), or reach it by playing",
			uses, maxBridgePositionBuilderUses)
	}
}

// TestThePositionBuildersAreFunctionsOfTheBridge checks that a builder renamed or removed leaves [positionBuilders], so that none drops out of the count (#696).
func TestThePositionBuildersAreFunctionsOfTheBridge(t *testing.T) {
	t.Parallel()

	var declared []string
	for _, decl := range mustParse(t, bridgeFile).Decls {
		if f, ok := decl.(*ast.FuncDecl); ok && f.Recv == nil {
			declared = append(declared, f.Name.Name)
		}
	}
	for _, name := range positionBuilders() {
		if !slices.Contains(declared, name) {
			t.Errorf("positionBuilders() names %s, want only functions of %s", name, bridgeFile)
		}
	}
}

// namesOfTheEngine returns what the test file names of package engine, once per use: of the external test package, each engine.X;
// of the internal one, each name the file doesn't declare, which a field or a local of its own isn't.
func namesOfTheEngine(f *ast.File) []string {
	var names []string
	if f.Name.Name == "engine" {
		for _, id := range f.Unresolved {
			names = append(names, id.Name)
		}
		return names
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if selector, ok := n.(*ast.SelectorExpr); ok {
			if pkg, ok := selector.X.(*ast.Ident); ok && pkg.Name == "engine" {
				names = append(names, selector.Sel.Name)
			}
		}
		return true
	})
	return names
}

func mustParse(t *testing.T, file string) *ast.File {
	t.Helper()

	f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
	if err != nil {
		t.Fatalf("ParseFile(%q) returned unexpected error: %v", file, err)
	}
	return f
}
