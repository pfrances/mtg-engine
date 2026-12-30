package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestBuriedRuinReturnsAnArtifactCardOfYourGraveyard checks "{2}, {T}, Sacrifice this land: Return target artifact card from your graveyard to your hand.".
func TestBuriedRuinReturnsAnArtifactCardOfYourGraveyard(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Buried Ruin", "Forest", "Forest")...)
	s.Players[0].Graveyard = []string{"Grizzly Bears", "Sol Ring"}
	s.Players[1].Graveyard = []string{"Darksteel Myr"}
	g := mustGameAt(t, s)
	for _, id := range []model.ObjectID{g.Graveyard(0)[0], g.Graveyard(1)[0]} {
		if err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, "Buried Ruin").ID, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(id)}}}); err == nil {
			t.Fatalf("ActivateAbility(0, Buried Ruin, %s) returned no error, want the card no target", mustObject(t, g, id).Name)
		}
	}

	mustActivateAndResolve(t, g, "Buried Ruin", 1, model.TargetObject(g.Graveyard(0)[1]))

	if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Sol Ring"}) {
		t.Errorf("Hand(0) = %q, want Sol Ring", got)
	}
}

// TestBuriedRuinReturnsNothingWithOneMana checks "{2}".
func TestBuriedRuinReturnsNothingWithOneMana(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Buried Ruin", "Forest")...)
	s.Players[0].Graveyard = []string{"Sol Ring"}
	g := mustGameAt(t, s)

	assertCantActivate(t, g, "Buried Ruin", 1, targetingObject(g.Graveyard(0)[0]))
}
