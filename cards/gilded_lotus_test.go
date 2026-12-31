package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestGildedLotusAddsThreeManaOfOneColor checks "{T}: Add three mana of any one color.".
func TestGildedLotusAddsThreeManaOfOneColor(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Gilded Lotus")...))

	mustTapForColor(t, g, g.Permanents(0)[0], 0, model.ColorRed)

	if got, want := mustPlayer(t, g, 0).ManaPool, (model.Mana{model.ColorRed: 3}); got != want {
		t.Errorf("player 0's pool = %v, want %v", got, want)
	}
}
