package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestChancellorGorkonExilesUpToTwoCreaturesAsItDies checks "When Chancellor Gorkon dies, exile up to two target creatures.".
func TestChancellorGorkonExilesUpToTwoCreaturesAsItDies(t *testing.T) {
	t.Parallel()

	s := spellStart("Vindicate", []string{"Plains", "Swamp", "Forest"}, engine.Permanent{Card: "Chancellor Gorkon"})
	s.Battlefield = append(s.Battlefield, opponents("Grizzly Bears", "Hill Giant", "Giant Spider")...)
	g := mustGameChoosingAt(t, allTargets{}, s)

	mustCastAt(t, g, mustPermanentNamed(t, g, 0, "Chancellor Gorkon").ID)

	if got, want := names(g, g.Permanents(1)), []string{"Giant Spider"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want %q", got, want)
	}
	if got, want := names(g, g.Exile()), []string{"Grizzly Bears", "Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
}
