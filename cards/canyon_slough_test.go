package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCanyonSloughCycles checks "Cycling {2}" (702.29a).
func TestCanyonSloughCycles(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Canyon Slough"}, Library: engine.NewLibrary("Forest")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Mountain"}, {Card: "Swamp"}},
	})

	if err := g.ActivateAbility(0, g.Hand(0)[0], 3, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Canyon Slough, 3) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Forest"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}
