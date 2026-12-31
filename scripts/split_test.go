package scripts_test

import (
	"go/ast"
	"go/types"
	"slices"
	"testing"
)

// TestSplitNumbers fails when the move of the mechanics to the shared state passes a limit that stops it (docs/adr/0002-shared-state-below-the-mechanics.md):
// world.State gets a field, or a mechanic calls more than 20 methods of its Asks, those of an embedded interface included.
func TestSplitNumbers(t *testing.T) {
	t.Parallel()
	const most = 20
	fields := []string{"Objects", "Players", "Turn", "Layers", "Effects", "Batch", "Checks", "viewer"}
	asking, states := 0, 0
	for _, p := range mustLoadEngine(t) {
		if p.path == "mtg-engine/engine/internal/world" {
			states++
			for _, name := range stateFields(t, p) {
				if !slices.Contains(fields, name) {
					t.Errorf("world.State has a new field, %s: a field more than these is a new decision", name)
				}
			}
		}
		if p.types.Scope().Lookup("Asks") == nil {
			continue
		}
		asking++
		if called := calledOfAsks(p); len(called) > most {
			t.Errorf("%s calls %d methods of its Asks, more than %d, so it is to be split: %v", p.path, len(called), most, called)
		}
	}
	if states != 1 || asking == 0 {
		t.Fatalf("found %d world packages and %d with an Asks", states, asking)
	}
}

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
