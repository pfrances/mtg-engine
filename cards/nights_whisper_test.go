package cards_test

import (
	"testing"
)

// TestNightsWhisperDrawsTwoCardsAndLosesTwoLife checks "You draw two cards and lose 2 life.".
func TestNightsWhisperDrawsTwoCardsAndLosesTwoLife(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Night's Whisper", []string{"Swamp", "Swamp"}))

	mustCastFromHandAndResolve(t, g)

	if got := len(g.Hand(0)); got != 2 {
		t.Errorf("player 0 has %d cards in hand, want 2", got)
	}
	if got := g.Life(0); got != 18 {
		t.Errorf("Life(0) = %d, want 18", got)
	}
	if got := g.Life(1); got != 20 {
		t.Errorf("Life(1) = %d, want 20", got)
	}
}
