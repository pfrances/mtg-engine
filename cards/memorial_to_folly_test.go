package cards_test

import (
	"slices"
	"testing"
)

// TestMemorialToFollyAddsBlack checks "{T}: Add {B}.".
func TestMemorialToFollyAddsBlack(t *testing.T) {
	t.Parallel()

	mustPayTwoBlackWith(t, "Memorial to Folly")
}

// TestMemorialToFollyIsSacrificedToReturnACreatureCard checks "{2}{B}, {T}, Sacrifice this land: Return target creature card from your graveyard to your hand.".
func TestMemorialToFollyIsSacrificedToReturnACreatureCard(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, with(swamps(3), "Memorial to Folly")...)
	s.Players[0].Graveyard = []string{"Hill Giant", "Island"}
	s.Players[1].Graveyard = []string{"Grizzly Bears"}
	g := mustGameAt(t, s)

	memorial := mustPermanentNamed(t, g, 0, "Memorial to Folly").ID
	if err := g.ActivateAbility(0, memorial, 2, targetingObject(mustCardIn(t, g, 0, "Island"))); err == nil {
		t.Error("ActivateAbility(targeting Island, no creature card) returned no error, want one")
	}
	mustActivate(t, g, "Memorial to Folly", 2, targetingObject(mustCardIn(t, g, 0, "Hill Giant")))
	mustResolveStack(t, g)

	if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Hill Giant"}) {
		t.Errorf("Hand(0) = %q, want Hill Giant", got)
	}
	if got := slices.Sorted(slices.Values(names(g, g.Graveyard(0)))); !slices.Equal(got, []string{"Island", "Memorial to Folly"}) {
		t.Errorf("Graveyard(0) = %q, want the Memorial sacrificed", got)
	}
}
