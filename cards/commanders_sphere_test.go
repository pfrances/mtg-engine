package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCommandersSphereIsSacrificedToDrawACardEvenTapped checks Commander's Sphere's "Sacrifice this artifact: Draw a card.", which takes no {T}.
func TestCommandersSphereIsSacrificedToDrawACardEvenTapped(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Swamp")},
			{Life: 20},
		},
		Battlefield: []engine.Permanent{{Card: "Commander's Sphere", Tapped: true}},
	})

	if err := g.ActivateAbility(0, g.Permanents(0)[0], 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Commander's Sphere, 1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Swamp"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}
