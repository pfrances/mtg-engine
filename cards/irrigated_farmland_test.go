package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestIrrigatedFarmlandTapsForTheManaOfItsLandTypes checks "({T}: Add {W} or {U}.)", the abilities of its Plains and Island land types (305.6).
func TestIrrigatedFarmlandTapsForTheManaOfItsLandTypes(t *testing.T) {
	t.Parallel()

	for ability, want := range []model.Color{model.ColorWhite, model.ColorBlue} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
			Battlefield: []engine.Permanent{{Card: "Irrigated Farmland"}},
		})

		if err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{Ability: ability}); err != nil {
			t.Fatalf("TapForMana(0, Irrigated Farmland, %d) returned unexpected error: %v", ability, err)
		}

		if got := mustPlayer(t, g, 0).ManaPool[want]; got != 1 {
			t.Errorf("after ability %d, Player(0).ManaPool[%v] = %d, want 1", ability, want, got)
		}
	}
}

// TestIrrigatedFarmlandCycles checks "Cycling {2}" (702.29a).
func TestIrrigatedFarmlandCycles(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Irrigated Farmland"}, Library: engine.NewLibrary("Swamp")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Forest"}, {Card: "Forest"}},
	})

	if err := g.ActivateAbility(0, g.Hand(0)[0], 3, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Irrigated Farmland, 3) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Swamp"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}
