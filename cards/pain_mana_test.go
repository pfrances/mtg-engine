package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestPainManaDealsDamageForColoredManaAlone checks "{T}: Add {C}." and "{T}: Add" either of two colors, "This deals 1 damage to you.", each land or artifact naming its own.
func TestPainManaDealsDamageForColoredManaAlone(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name          string
		first, second model.Color
	}{
		{name: "Battlefield Forge", first: model.ColorRed, second: model.ColorWhite},
		{name: "Caves of Koilos", first: model.ColorWhite, second: model.ColorBlack},
		{name: "Shivan Reef", first: model.ColorBlue, second: model.ColorRed},
		{name: "Sulfurous Springs", first: model.ColorBlack, second: model.ColorRed},
		{name: "Talisman of Progress", first: model.ColorWhite, second: model.ColorBlue},
		{name: "Talisman of Indulgence", first: model.ColorBlack, second: model.ColorRed},
		{name: "Underground River", first: model.ColorBlue, second: model.ColorBlack},
		{name: "Llanowar Wastes", first: model.ColorBlack, second: model.ColorGreen},
		{name: "Yavimaya Coast", first: model.ColorGreen, second: model.ColorBlue},
		{name: "Talisman of Creativity", first: model.ColorBlue, second: model.ColorRed},
		{name: "Talisman of Dominance", first: model.ColorBlue, second: model.ColorBlack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			for ability, want := range []struct {
				color model.Color
				life  int
			}{{model.ColorColorless, 20}, {tc.first, 19}, {tc.second, 19}} {
				g := mustGameAt(t, engine.Start{
					Turn: 3, Step: model.StepPrecombatMain,
					Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
					Battlefield: []engine.Permanent{{Card: tc.name}},
				})

				if err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{Ability: ability}); err != nil {
					t.Fatalf("TapForMana(0, %s, %d) returned unexpected error: %v", tc.name, ability, err)
				}

				if got := mustPlayer(t, g, 0).ManaPool[want.color]; got != 1 {
					t.Errorf("after ability %d, Player(0).ManaPool[%v] = %d, want 1", ability, want.color, got)
				}
				if got := mustPlayer(t, g, 0).Life; got != want.life {
					t.Errorf("after ability %d, Player(0).Life = %d, want %d", ability, got, want.life)
				}
			}
		})
	}
}
