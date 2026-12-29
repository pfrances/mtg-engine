package cards_test

import "testing"

// TestInspiringOverseerGainsOneLifeAndDrawsAsItEnters checks "When this creature enters, you gain 1 life and draw a card.".
func TestInspiringOverseerGainsOneLifeAndDrawsAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Inspiring Overseer"}, permanentsNamed("Plains", "Plains", "Plains")...))

	mustCastAndResolve(t, g, "Inspiring Overseer")

	if got := mustPlayer(t, g, 0).Life; got != 21 {
		t.Errorf("Player(0).Life = %d, want 21", got)
	}
	if got := handSize(g); got != 1 {
		t.Errorf("player 0 has %d cards in hand, want the one drawn", got)
	}
}
