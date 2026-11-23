package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestRule701_23a_PathToExileLetsItsTargetsControllerSearchForABasicLand checks 701.23a, 701.24a, 608.2h: Path to Exile exiles its target,
// then that creature's controller searches their library for a basic land card, which DefaultChooser finds, and puts it onto the battlefield tapped, then shuffles.
func TestRule701_23a_PathToExileLetsItsTargetsControllerSearchForABasicLand(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	before := g.LibrarySize(1)

	mustCastWith(t, g, 0, "Path to Exile", engine.CastChoices{Targets: []engine.Target{engine.TargetObject(bears)}}, engine.ColorWhite)
	passAll(g)

	if got, want := names(g, g.Exile()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
	lands := g.Permanents(1)
	if got, want := names(g, lands), []string{"Island"}; !slices.Equal(got, want) {
		t.Fatalf("Permanents(1) = %q, want %q", got, want)
	}
	if tapped, _ := g.IsTapped(lands[0]); !tapped {
		t.Errorf("IsTapped(Island) = false, want true: it is put onto the battlefield tapped")
	}
	if got, want := g.LibrarySize(1), before-1; got != want {
		t.Errorf("LibrarySize(1) = %d, want %d", got, want)
	}
}
