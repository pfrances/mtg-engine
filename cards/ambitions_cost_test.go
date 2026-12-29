package cards_test

import "testing"

// TestAmbitionsCostDrawsThreeAndCostsThreeLife checks "You draw three cards and lose 3 life.".
func TestAmbitionsCostDrawsThreeAndCostsThreeLife(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Ambition's Cost"}, swamps(4)...))

	mustCastAndResolve(t, g, "Ambition's Cost")

	if got := handSize(g); got != 3 {
		t.Errorf("player 0 has %d cards in hand, want 3", got)
	}
	if got := mustPlayer(t, g, 0).Life; got != 17 {
		t.Errorf("Player(0).Life = %d, want 17", got)
	}
}
