package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestScavengerGroundsExilesAllGraveyards checks "{2}, {T}, Sacrifice a Desert: Exile all graveyards.".
func TestScavengerGroundsExilesAllGraveyards(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, with(forests(2), "Scavenger Grounds")...)
	s.Players[0].Graveyard = []string{"Island"}
	s.Players[1].Graveyard = []string{"Hill Giant"}
	g := mustGameAt(t, s)

	grounds := mustPermanentNamed(t, g, 0, "Scavenger Grounds").ID

	if err := g.ActivateAbility(0, grounds, 1, engine.CastChoices{Paid: []model.ObjectID{grounds}}); err != nil {
		t.Fatalf("ActivateAbility(0, Scavenger Grounds) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := len(g.Graveyard(1)); got != 0 {
		t.Errorf("cards in player 1's graveyard = %d, want 0", got)
	}
	if got := len(g.Graveyard(0)); got != 0 { // the Grounds, sacrificed as a cost, is exiled with the Island
		t.Errorf("cards in player 0's graveyard = %d, want 0", got)
	}
}
