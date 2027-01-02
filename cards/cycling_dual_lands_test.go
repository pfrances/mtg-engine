package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCyclingDualLandsCycle checks "Cycling {2}" (702.29a).
func TestCyclingDualLandsCycle(t *testing.T) {
	t.Parallel()

	for _, land := range []string{"Coastal Peak", "Fetid Pools", "Sheltered Thicket"} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players:     []engine.PlayerStart{{Life: 20, Hand: []string{land}, Library: engine.NewLibrary("Swamp")}, {Life: 20}},
			Battlefield: []engine.Permanent{{Card: "Forest"}, {Card: "Forest"}},
		})

		if err := g.ActivateAbility(0, g.Hand(0)[0], 3, engine.CastChoices{}); err != nil {
			t.Fatalf("ActivateAbility(0, %s, 3) returned unexpected error: %v", land, err)
		}
		mustResolveStack(t, g)

		if got, want := names(g, g.Hand(0)), []string{"Swamp"}; !slices.Equal(got, want) {
			t.Errorf("after cycling %s, Hand(0) = %q, want %q", land, got, want)
		}
	}
}
