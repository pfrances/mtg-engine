package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMindStoneIsSacrificedToDrawACard checks Mind Stone's "{1}, {T}, Sacrifice this artifact: Draw a card.".
func TestMindStoneIsSacrificedToDrawACard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Swamp")},
			{Life: 20},
		},
		Battlefield: []engine.Permanent{{Card: "Mind Stone"}, {Card: "Forest"}},
	})
	stone := g.Permanents(0)[0]

	if err := g.ActivateAbility(0, stone, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Mind Stone, 1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Swamp"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Mind Stone"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}
