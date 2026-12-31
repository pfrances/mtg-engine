package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestTerramorphPutsABasicLandCardOntoTheBattlefield checks "Search your library for a basic land card, put it onto the battlefield, then shuffle.": not tapped, and
// no other card.
func TestTerramorphPutsABasicLandCardOntoTheBattlefield(t *testing.T) {
	t.Parallel()

	for _, card := range []string{"Swamp", "Command Tower", "Grizzly Bears"} {
		s := mainPhase([]string{"Terramorph"}, lands("Forest", 4)...)
		s.Players[0].Library = engine.NewLibrary(card)
		g := mustGameAt(t, s)

		mustCastAndResolve(t, g, "Terramorph")

		want := 0
		if card == "Swamp" {
			want = 1
		}
		if got := countNamed(g, 0, card); got != want {
			t.Errorf("%s: %d on the battlefield, want %d", card, got, want)
		}
		if want == 1 && mustPermanentNamed(t, g, 0, card).Tapped {
			t.Errorf("%s entered tapped", card)
		}
	}
}
