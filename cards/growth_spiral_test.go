package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGrowthSpiralDrawsACardThenMayPutALandFromHandOntoTheBattlefield checks "Draw a card. You may put a land card from your hand onto the battlefield.": the land just drawn
// can be put there, and declining leaves it in hand.
func TestGrowthSpiralDrawsACardThenMayPutALandFromHandOntoTheBattlefield(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name        string
		chooser     engine.Chooser
		lands, hand []string
	}{
		{name: "put", lands: []string{"Forest", "Island", "Swamp"}, hand: []string{"Grizzly Bears"}},
		{name: "declined", chooser: decliner{declined: []model.Action{model.ActionPutOntoBattlefield}}, lands: []string{"Forest", "Island"}, hand: []string{"Grizzly Bears", "Swamp"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, test.chooser, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Growth Spiral", "Grizzly Bears"}, Library: engine.NewLibrary("Swamp")}, {Life: 20}},
				Battlefield: []engine.Permanent{{Card: "Forest"}, {Card: "Island"}},
			})

			mustCastFromHandAndResolve(t, g)

			if got := names(g, g.Permanents(0)); !slices.Equal(got, test.lands) {
				t.Errorf("Permanents(0) = %q, want %q", got, test.lands)
			}
			if got := names(g, g.Hand(0)); !slices.Equal(got, test.hand) {
				t.Errorf("Hand(0) = %q, want %q", got, test.hand)
			}
		})
	}
}
