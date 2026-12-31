package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestBaxterBuildingAddsFourManaInAnyCombinationOfColors checks "{4}, {T}: Add four mana in any combination of colors." (105.4).
func TestBaxterBuildingAddsFourManaInAnyCombinationOfColors(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Baxter Building"), lands("Island", 4)...)...))
	for _, island := range g.Permanents(0)[1:] {
		mustTapAbility(t, g, island, 0)
	}
	combination := model.Mana{model.ColorRed: 3, model.ColorGreen: 1}

	if err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{Ability: 1, Combination: combination}); err != nil {
		t.Fatalf("TapForMana(0, Baxter Building) returned unexpected error: %v", err)
	}

	if got := mustPlayer(t, g, 0).ManaPool; got != combination {
		t.Errorf("player 0's pool = %v, want %v", got, combination)
	}
}

// TestBaxterBuildingDrawsOnlyWithAToughCreature checks "{4}, {T}: Draw a card. Activate only if you control a creature with toughness 4 or greater." (602.5b):
// an opponent's creature, and one of toughness 3, don't count.
func TestBaxterBuildingDrawsOnlyWithAToughCreature(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		creatures []engine.Permanent
		draws     bool
	}{
		{name: "your_toughness_four", creatures: permanentsNamed("Giant Spider"), draws: true},
		{name: "your_toughness_three", creatures: permanentsNamed("Hill Giant")},
		{name: "an_opponents_toughness_four", creatures: opponents("Giant Spider")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			battlefield := append(permanentsNamed("Baxter Building"), lands("Island", 4)...)
			g := mustGameAt(t, mainPhase(nil, append(battlefield, tc.creatures...)...))

			if !tc.draws {
				assertCantActivate(t, g, "Baxter Building", 2, engine.CastChoices{})
				return
			}
			mustActivateAndResolve(t, g, "Baxter Building", 2)
			if got := len(g.Hand(0)); got != 1 {
				t.Errorf("player 0 has %d cards in hand, want 1", got)
			}
		})
	}
}
