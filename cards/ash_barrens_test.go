package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAshBarrensBasicLandcycles checks "Basic landcycling {1}" (702.29e).
func TestAshBarrensBasicLandcycles(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Ash Barrens"}, Library: engine.NewLibrary("Breeding Pool", "Swamp")}, {Life: 20}},
		Battlefield: permanentsNamed("Island"),
	})

	if err := g.ActivateAbility(0, g.Hand(0)[0], 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Ash Barrens, 1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Swamp"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q, the basic land", got, want)
	}
}
