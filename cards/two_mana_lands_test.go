package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTwoManaLandAddsOneManaOfEachColorForOne checks "{1}, {T}: Add {W}{B}." on each land that says it of its two colors: the Swamp's mana pays the {1}, and one mana of each is added.
func TestTwoManaLandAddsOneManaOfEachColorForOne(t *testing.T) {
	t.Parallel()

	for land, want := range map[string][2]model.Color{
		"Desolate Mire":      {model.ColorWhite, model.ColorBlack},
		"Ferrous Lake":       {model.ColorBlue, model.ColorRed},
		"Overflowing Basin":  {model.ColorGreen, model.ColorBlue},
		"Sunscorched Divide": {model.ColorRed, model.ColorWhite},
		"Viridescent Bog":    {model.ColorBlack, model.ColorGreen},
	} {
		t.Run(land, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase(nil, permanentsNamed("Swamp", land)...))
			if err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{}); err != nil {
				t.Fatalf("TapForMana(0, Swamp) returned unexpected error: %v", err)
			}

			mustTapAbility(t, g, g.Permanents(0)[1], 0)

			pool := mustPlayer(t, g, 0).ManaPool
			total := 0
			for _, n := range pool {
				total += n
			}
			if pool[want[0]] != 1 || pool[want[1]] != 1 || total != 2 {
				t.Errorf("Player(0).ManaPool = %v, want one %v and one %v", pool, want[0], want[1])
			}
		})
	}
}
