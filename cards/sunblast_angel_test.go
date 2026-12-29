package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestSunblastAngelDestroysTheTappedCreatures checks "When this creature enters, destroy all tapped creatures.": whoever controls them, no untapped
// creature and no tapped artifact.
func TestSunblastAngelDestroysTheTappedCreatures(t *testing.T) {
	t.Parallel()

	permanents := permanentsNamed("Plains", "Plains", "Plains", "Plains", "Plains", "Plains")
	permanents = append(permanents,
		engine.Permanent{Card: "Grizzly Bears", Tapped: true},
		engine.Permanent{Card: "Marble Diamond", Tapped: true},
		engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1, Tapped: true},
		engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
	)
	g := mustGameAt(t, mainPhase([]string{"Sunblast Angel"}, permanents...))

	mustCastAndResolve(t, g, "Sunblast Angel")

	if got, want := names(g, g.Graveyard(0)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	if got, want := names(g, g.Permanents(1)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want %q", got, want)
	}
	if got := countNamed(g, 0, "Marble Diamond") + countNamed(g, 0, "Sunblast Angel"); got != 2 {
		t.Errorf("%d of Marble Diamond and Sunblast Angel remain, want both", got)
	}
}
