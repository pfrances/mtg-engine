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
	if got := mustPlayer(t, g, 0).Life; got != 18 {
		t.Errorf("Player(0).Life = %d, want 18", got)
	}
	if got := mustPlayer(t, g, 1).Life; got != 20 {
		t.Errorf("Player(1).Life = %d, want 20", got)
	}
}
