package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestExoticOrchardAddsAColorAnOpponentsLandCouldProduce checks "{T}: Add one mana of any color that a land an opponent controls could produce.":
// the opponent's Swamp lets it add {B}, and your own Forest does not let it add {G}.
func TestExoticOrchardAddsAColorAnOpponentsLandCouldProduce(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		color model.Color
		want  int
	}{{color: model.ColorBlack, want: 1}, {color: model.ColorGreen}} {
		t.Run(tc.color.String(), func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
				Battlefield: []engine.Permanent{
					{Card: "Exotic Orchard"},
					{Card: "Forest"},
					{Card: "Swamp", Owner: 1, EnteredUnder: 1},
				},
			})

			err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{Color: tc.color})
			if (err == nil) != (tc.want == 1) {
				t.Errorf("TapForMana(0, Exotic Orchard, {Color: %v}) error = %v, want an error: %t", tc.color, err, tc.want == 0)
			}
			if got := mustPlayer(t, g, 0).ManaPool[tc.color]; got != tc.want {
				t.Errorf("Player(0).ManaPool[%v] = %d, want %d", tc.color, got, tc.want)
			}
		})
	}
}
