package engine_test

import (
	"testing"

	"mtg-engine/model"
)

// TestDefaultChooserKeepsItsOpeningHand checks 103.5: with the default chooser a player declares no mulligan, so every player starts with seven cards.
func TestDefaultChooserKeepsItsOpeningHand(t *testing.T) {
	t.Parallel()

	cfg, decks := formatConfig(model.FormatNoCommander, 3)
	for p := range decks {
		decks[p].Library = distinctCards()
	}

	g := mustNewGameWithOpeningHands(t, cfg, decks)

	for p := range model.PlayerID(3) {
		if got := len(g.Hand(p)); got != 7 {
			t.Errorf("len(Hand(%d)) = %d, want 7", p, got)
		}
	}
}
