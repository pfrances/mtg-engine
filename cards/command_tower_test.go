package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCommandTowerAddsAColorOfYourCommandersColorIdentity checks "{T}: Add one mana of any color in your commander's color identity.": with Tobias Andrion, {U} and not {B};
// the commander's color identity is its card's, its rules text, color indicator and back face included (903.4, 903.4d), and a colorless one has no color to add.
func TestCommandTowerAddsAColorOfYourCommandersColorIdentity(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		commander string
		color     model.Color
		want      int
	}{
		{name: "a color of its mana cost", commander: "Tobias Andrion", color: model.ColorBlue, want: 1},
		{name: "another color", commander: "Tobias Andrion", color: model.ColorBlack},
		{name: "its color indicator", commander: "Rograkh, Son of Rohgahh", color: model.ColorRed, want: 1},
		{name: "its back face's color indicator", commander: "Archangel Avacyn", color: model.ColorRed, want: 1},
		{name: "its back face's mana cost", commander: "Valentin, Dean of the Vein", color: model.ColorGreen, want: 1},
		{name: "its rules text", commander: "Lieutenant Hikaru Sulu", color: model.ColorBlue, want: 1},
		{name: "a colorless commander", commander: "Graaz, Unstoppable Juggernaut", color: model.ColorWhite},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameOfFormatAt(t, model.FormatCommander, nil, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{
					{Life: 40, Commanders: []engine.Commander{{Card: tc.commander}}},
					{Life: 40, Commanders: []engine.Commander{{Card: "Atraxa, Praetors' Voice"}}},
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
