package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestBiomassMutationSetsTheBasePowerAndToughnessOfYourCreatures checks "Creatures you control have base power and toughness X/X until end of turn.":
// a +1/+1 counter still adds to it (613.4c), and an opponent's creature is left alone.
func TestBiomassMutationSetsTheBasePowerAndToughnessOfYourCreatures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Biomass Mutation"}, append(opponents("Hill Giant"), append(forests(7),
		engine.Permanent{Card: "Grizzly Bears", Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1)})...)...))

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{X: 5}); err != nil {
		t.Fatalf("CastSpell(0, Biomass Mutation) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if bears := mustPermanentNamed(t, g, 0, "Grizzly Bears"); bears.Power != 6 || bears.Toughness != 6 {
		t.Errorf("Grizzly Bears is %d/%d, want 6/6", bears.Power, bears.Toughness)
	}
	if giant := mustPermanentNamed(t, g, 1, "Hill Giant"); giant.Power != 3 || giant.Toughness != 3 {
		t.Errorf("the opponent's Hill Giant is %d/%d, want 3/3", giant.Power, giant.Toughness)
	}
}
