package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestCastleLocthwainAddsBlack checks "{T}: Add {B}.".
func TestCastleLocthwainAddsBlack(t *testing.T) {
	t.Parallel()

	mustPayTwoBlackWith(t, "Castle Locthwain")
}

// TestCastleLocthwainDrawsThenCostsAsMuchLifeAsYourHandHolds checks "{1}{B}{B}, {T}: Draw a card, then you lose life equal to the number of cards in your hand.".
func TestCastleLocthwainDrawsThenCostsAsMuchLifeAsYourHandHolds(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Opt", "Opt"}, with(swamps(3), "Castle Locthwain")...))

	mustActivate(t, g, "Castle Locthwain", 2, engine.CastChoices{})
	mustResolveStack(t, g)

	if got := handSize(g); got != 3 {
		t.Errorf("player 0 has %d cards in hand, want 3", got)
	}
	if got := mustPlayer(t, g, 0).Life; got != 17 {
		t.Errorf("Player(0).Life = %d, want 17", got)
	}
}
