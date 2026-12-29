package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCommandTowerAddsAColorOfYourCommandersColorIdentity checks "{T}: Add one mana of any color in your commander's color identity.": with Tobias Andrion, {U} and not {B}.
func TestCommandTowerAddsAColorOfYourCommandersColorIdentity(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		color model.Color
		want  int
	}{{color: model.ColorBlue, want: 1}, {color: model.ColorBlack}} {
		t.Run(tc.color.String(), func(t *testing.T) {
			t.Parallel()

			g := mustGameOfFormatAt(t, model.FormatCommander, nil, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{
					{Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
					{Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
				},
				Battlefield: []engine.Permanent{{Card: "Command Tower"}},
			})

			err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{Color: tc.color})
			if (err == nil) != (tc.want == 1) {
				t.Errorf("TapForMana(0, Command Tower, {Color: %v}) error = %v, want an error: %t", tc.color, err, tc.want == 0)
			}
			if got := mustPlayer(t, g, 0).ManaPool[tc.color]; got != tc.want {
				t.Errorf("Player(0).ManaPool[%v] = %d, want %d", tc.color, got, tc.want)
			}
		})
	}
}
