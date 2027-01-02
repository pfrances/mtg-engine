package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestTimelessLotusEntersTappedAndAddsAllFiveColors checks "Timeless Lotus enters tapped." and "{T}: Add {W}{U}{B}{R}{G}.".
func TestTimelessLotusEntersTappedAndAddsAllFiveColors(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Timeless Lotus"}, lands("Forest", 5)...))
	mustCastAndResolve(t, g, "Timeless Lotus")
	if !mustPermanentNamed(t, g, 0, "Timeless Lotus").Tapped {
		t.Fatalf("Timeless Lotus entered untapped")
	}

	g = mustGameAt(t, mainPhase(nil, permanentsNamed("Timeless Lotus")...))
	mustTapAbility(t, g, g.Permanents(0)[0], 1)

	pool := mustPlayer(t, g, 0).ManaPool
	for _, c := range []model.Color{model.ColorWhite, model.ColorBlue, model.ColorBlack, model.ColorRed, model.ColorGreen} {
		if pool[c] != 1 {
			t.Errorf("Player(0).ManaPool[%v] = %d, want 1", c, pool[c])
		}
	}
}
