package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestQuantumMisalignmentCopiesYourCreatureWithoutItsLegendarySupertype checks "Create a token that's a copy of target creature you control, except it isn't
// legendary.": the original stays, as the legend rule sees no two legendary permanents.
func TestQuantumMisalignmentCopiesYourCreatureWithoutItsLegendarySupertype(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Quantum Misalignment"}, with(theirs("Hill Giant"), "Island", "Island", "Island", "Island", "Island", "Tobias Andrion")...))
	cast := func(p model.PlayerID, name string) error {
		return g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(mustPermanentNamed(t, g, p, name).ID)}}})
	}

	if err := cast(1, "Hill Giant"); err == nil {
		t.Fatal("CastSpell targeting an opponent's creature returned no error")
	}
	if err := cast(0, "Tobias Andrion"); err != nil {
		t.Fatalf("CastSpell(0, Quantum Misalignment) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Tobias Andrion"); got != 2 {
		t.Errorf("%d Tobias Andrions, want the original and the token", got)
	}
}
