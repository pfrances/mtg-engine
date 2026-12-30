package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestPullFromTomorrowDrawsXCardsThenDiscardsOne checks "Draw X cards, then discard a card.".
func TestPullFromTomorrowDrawsXCardsThenDiscardsOne(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Pull from Tomorrow"}, lands("Island", 5)...))
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{X: 3}); err != nil {
		t.Fatalf("CastSpell(0, Pull from Tomorrow) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := handSize(g); got != 2 {
		t.Errorf("hand = %d cards, want 2", got)
	}
	if got := len(g.Graveyard(0)); got != 2 {
		t.Errorf("Graveyard(0) holds %d cards, want the spell and the card discarded", got)
	}
}
