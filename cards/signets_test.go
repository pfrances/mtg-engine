package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSignetAddsOneManaOfEachOfItsColorsForOne checks "{1}, {T}: Add" one mana of each color, each Signet naming its own: not without the {1}, and no damage.
func TestSignetAddsOneManaOfEachOfItsColorsForOne(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		want model.Mana
	}{
		{name: "Azorius Signet", want: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1}},
		{name: "Dimir Signet", want: model.Mana{model.ColorBlue: 1, model.ColorBlack: 1}},
		{name: "Izzet Signet", want: model.Mana{model.ColorBlue: 1, model.ColorRed: 1}},
		{name: "Rakdos Signet", want: model.Mana{model.ColorBlack: 1, model.ColorRed: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase(nil, permanentsNamed(tc.name, "Forest")...))
			rock, forest := g.Permanents(0)[0], g.Permanents(0)[1]

			if err := g.TapForMana(0, rock, engine.ManaChoice{}); !errors.Is(err, engine.ErrNotEnoughMana) {
				t.Errorf("TapForMana(0, %s) with an empty pool returned error %v, want %v", tc.name, err, engine.ErrNotEnoughMana)
			}
			if err := g.TapForMana(0, forest, engine.ManaChoice{}); err != nil {
				t.Fatalf("TapForMana(0, Forest) returned unexpected error: %v", err)
			}
			if err := g.TapForMana(0, rock, engine.ManaChoice{}); err != nil {
				t.Fatalf("TapForMana(0, %s) returned unexpected error: %v", tc.name, err)
			}

			if got := mustPlayer(t, g, 0).ManaPool; got != tc.want {
				t.Errorf("Player(0).ManaPool = %v, want %v", got, tc.want)
			}
			if got := mustPlayer(t, g, 0).Life; got != 20 {
				t.Errorf("Player(0).Life = %d, want 20", got)
			}
		})
	}
}
