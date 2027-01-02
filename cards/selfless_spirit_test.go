package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSelflessSpiritGivesYourCreaturesIndestructible checks "Sacrifice this creature: Creatures you control gain indestructible until end of turn.".
func TestSelflessSpiritGivesYourCreaturesIndestructible(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(opponents("Hill Giant"), "Selfless Spirit", "Grizzly Bears")...))

	mustActivate(t, g, "Selfless Spirit", 0, engine.CastChoices{})
	mustResolveStack(t, g)

	if !mustPermanentNamed(t, g, 0, "Grizzly Bears").Keywords.Has(model.KeywordIndestructible) {
		t.Errorf("Grizzly Bears has no indestructible")
	}
	if mustPermanentNamed(t, g, 1, "Hill Giant").Keywords.Has(model.KeywordIndestructible) {
		t.Errorf("the opponent's Hill Giant has indestructible")
	}
}
