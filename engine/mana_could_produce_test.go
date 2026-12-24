package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule106_7_ColorsAnOpponentsLandCouldProduceThroughALandThatLooksBack checks 106.7: an opponent's Exotic Orchard "could produce" what the lands its own controller's
// opponents control could, so player 0's Exotic Orchard adds {G} for the Forest beside it, seen through player 1's; Orchards that only look at one another add no mana.
// Only lands the player's opponents control are looked at first: not their own, and no other permanent.
func TestRule106_7_ColorsAnOpponentsLandCouldProduceThroughALandThatLooksBack(t *testing.T) {
	t.Parallel()

	orchard := engine.Permanent{Card: "Exotic Orchard"}
	opposingOrchard := engine.Permanent{Card: "Exotic Orchard", Owner: 1, EnteredUnder: 1}
	for _, tc := range []struct {
		name        string
		tapper      model.PlayerID
		battlefield []engine.Permanent // the tapper's Exotic Orchard first
		want        int
	}{
		{name: "your_forest_through_their_orchard", battlefield: []engine.Permanent{orchard, opposingOrchard, {Card: "Forest"}}, want: 1},
		{name: "orchards_alone", battlefield: []engine.Permanent{orchard, opposingOrchard}},
		{name: "your_own_forest", tapper: 1, battlefield: []engine.Permanent{opposingOrchard, {Card: "Forest", Owner: 1, EnteredUnder: 1}}},
		{name: "their_creature", battlefield: []engine.Permanent{orchard, {Card: "Birds of Paradise", Owner: 1, EnteredUnder: 1}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{}, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
				Battlefield: tc.battlefield,
			})
			mustPassToPlayer(t, g, tc.tapper)

			if err := g.TapForMana(tc.tapper, g.Permanents(tc.tapper)[0], engine.ManaChoice{Color: model.ColorGreen}); err != nil {
				t.Fatalf("TapForMana(%d, Exotic Orchard, {Color: %v}) returned unexpected error: %v", tc.tapper, model.ColorGreen, err)
			}

			if got := g.ManaInPool(tc.tapper, model.ColorGreen); got != tc.want {
				t.Errorf("ManaInPool(%d, %v) = %d, want %d", tc.tapper, model.ColorGreen, got, tc.want)
			}
		})
	}
}
