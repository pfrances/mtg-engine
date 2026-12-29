package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestRoLarenDealsTwoDamageToEachOpponent checks "Whenever you draw your second card each turn, Ro Laren deals 2 damage to each opponent.".
func TestRoLarenDealsTwoDamageToEachOpponent(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, carefulStudyStart("Ro Laren, Double Agent"))

	mustCastFromHandAndResolve(t, g)

	if got := []int{mustPlayer(t, g, 0).Life, mustPlayer(t, g, 1).Life}; got[0] != 20 || got[1] != 18 {
		t.Errorf("life totals = %v, want [20 18]", got)
	}
}

// TestRoLarenTradesACardForAnother checks "{1}, {T}, Discard a card: Draw a card.".
func TestRoLarenTradesACardForAnother(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, carefulStudyStart("Ro Laren, Double Agent"))
	ro := mustPermanentNamed(t, g, 0, "Ro Laren, Double Agent")

	paid := engine.CastChoices{Paid: g.Hand(0)}
	if err := g.ActivateAbility(0, ro.ID, 1, paid); err != nil {
		t.Fatalf("ActivateAbility(Ro Laren) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Hand(0)); len(got) != 1 || got[0] != "Forest" {
		t.Errorf("Hand(0) = %v, want [Forest]", got)
	}
	if got := len(g.Graveyard(0)); got != 1 {
		t.Errorf("%d cards in Graveyard(0), want 1", got)
	}
	if ro = mustPermanentNamed(t, g, 0, "Ro Laren, Double Agent"); !ro.Tapped {
		t.Errorf("Ro Laren is untapped after its ability, want tapped")
	}
}
