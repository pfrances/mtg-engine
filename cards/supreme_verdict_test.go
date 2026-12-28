package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSupremeVerdictDestroysAllCreaturesThoughNegated checks "This spell can't be countered." and "Destroy all creatures.": Negate resolves and counters nothing,
// and every player's creatures are destroyed, their lands being none.
func TestSupremeVerdictDestroysAllCreaturesThoughNegated(t *testing.T) {
	t.Parallel()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Supreme Verdict", "Negate"}}, {Life: 20}},
		Battlefield: append(permanentsNamed("Plains", "Plains", "Island", "Island", "Island", "Island", "Grizzly Bears"),
			engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1}),
	}
	g := mustGameAt(t, s)

	mustCast(t, g, "Supreme Verdict")
	mustCast(t, g, "Negate", model.TargetObject(g.Stack()[0]))
	mustResolveStack(t, g)

	graveyard := names(g, g.Graveyard(0))
	slices.Sort(graveyard)
	if want := []string{"Grizzly Bears", "Negate", "Supreme Verdict"}; !slices.Equal(graveyard, want) {
		t.Errorf("Graveyard(0) = %q, want %q", graveyard, want)
	}
	if got, want := names(g, g.Graveyard(1)), []string{"Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
}
