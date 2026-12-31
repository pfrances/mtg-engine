package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSolemnSimulacrumFetchesABasicLandAsItEnters checks "When this creature enters, you may search your library for a basic land card, put that card onto the battlefield
// tapped, then shuffle.".
func TestSolemnSimulacrumFetchesABasicLandAsItEnters(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		chooser engine.Chooser
		lands   int
	}{
		{name: "searched", chooser: engine.DefaultChooser{}, lands: 5},
		{name: "declined", chooser: decliner{declined: []model.Action{model.ActionSearch}}, lands: 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, tc.chooser, mainPhase([]string{"Solemn Simulacrum"}, lands("Mountain", 4)...))

			mustCast(t, g, "Solemn Simulacrum")
			mustResolveStack(t, g)

			if got := len(g.Permanents(0)) - 1; got != tc.lands {
				t.Errorf("player 0 controls %d lands, want %d", got, tc.lands)
			}
		})
	}
}

// TestSolemnSimulacrumDrawsAsItDies checks "When this creature dies, you may draw a card.".
func TestSolemnSimulacrumDrawsAsItDies(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Bedevil"}, append(permanentsNamed("Solemn Simulacrum"), append(lands("Swamp", 2), lands("Mountain", 1)...)...)...))

	mustCast(t, g, "Bedevil", model.TargetObject(mustPermanentNamed(t, g, 0, "Solemn Simulacrum").ID))
	mustResolveStack(t, g)

	if got := handSize(g); got != 1 {
		t.Errorf("player 0 has %d cards in hand, want 1", got)
	}
}
