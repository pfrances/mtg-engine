package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestHarmonizeDrawsThreeCards checks "Draw three cards.".
func TestHarmonizeDrawsThreeCards(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Harmonize"}, Library: engine.NewLibrary("Plains", "Island", "Swamp", "Mountain")}, {Life: 20}},
		Battlefield: slices.Repeat([]engine.Permanent{{Card: "Forest"}}, 4),
	})

	mustCastFromHandAndResolve(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Mountain", "Swamp", "Island"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}
