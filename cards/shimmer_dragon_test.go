package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestShimmerDragonHasHexproofWithFourArtifactsOfItsController checks "As long as you control four or more artifacts, this creature has hexproof.", an opponent's artifact not counting.
func TestShimmerDragonHasHexproofWithFourArtifactsOfItsController(t *testing.T) {
	t.Parallel()

	for artifacts, want := range map[int]bool{3: false, 4: true} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
			Battlefield: append(permanentsNamed("Shimmer Dragon", "Sol Ring", "Sol Ring", "Sol Ring", "Sol Ring")[:1+artifacts],
				engine.Permanent{Card: "Sol Ring", Owner: 1, EnteredUnder: 1}),
		})

		o, _ := g.Object(g.Permanents(0)[0])

		if got := o.Keywords.Has(model.KeywordHexproof); got != want {
			t.Errorf("with %d artifacts, hexproof = %t, want %t", artifacts, got, want)
		}
	}
}

// TestShimmerDragonTapsTwoArtifactsForACard checks "Tap two untapped artifacts you control: Draw a card.".
func TestShimmerDragonTapsTwoArtifactsForACard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20}},
		Battlefield: permanentsNamed("Shimmer Dragon", "Sol Ring", "Sol Ring"),
	})
	dragon, rings := g.Permanents(0)[0], g.Permanents(0)[1:]

	if err := g.ActivateAbility(0, dragon, 1, engine.CastChoices{Paid: rings}); err != nil {
		t.Fatalf("ActivateAbility(0, Shimmer Dragon) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := len(g.Hand(0)); got != 1 {
		t.Errorf("len(Hand(0)) = %d, want 1", got)
	}
}
