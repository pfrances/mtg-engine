package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRishkarGivesEachCreatureWithACounterAManaAbility checks "Each creature you control with a counter on it has \"{T}: Add {G}.\"": not one without.
func TestRishkarGivesEachCreatureWithACounterAManaAbility(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Grizzly Bears"}, mainPhase([]string{"Rishkar, Peema Renegade"}, with(append(forests(3), engine.Permanent{Card: "Serra Angel", Owner: 1, EnteredUnder: 1, Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1)}), "Grizzly Bears", "Hill Giant")...))

	mustCastFromHandAndResolve(t, g)

	mustTapForColor(t, g, mustPermanentNamed(t, g, 0, "Grizzly Bears").ID, 0, model.ColorGreen)
	if err := g.TapForMana(0, mustPermanentNamed(t, g, 0, "Hill Giant").ID, engine.ManaChoice{}); err == nil {
		t.Error("TapForMana(0, Hill Giant) returned no error")
	}
	mustPass(t, g, 0) // player 1 gets priority, and could activate a mana ability of theirs
	if err := g.TapForMana(1, mustPermanentNamed(t, g, 1, "Serra Angel").ID, engine.ManaChoice{}); err == nil {
		t.Error("TapForMana(1, Serra Angel) returned no error")
	}
}
