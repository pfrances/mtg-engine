package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestKangConnivesAsHeAttacksAndDrainsOnTheSecondCardDrawn checks "Whenever Kang attacks, he connives." and "Whenever you draw your second card each turn, each opponent
// loses 1 life and you gain 1 life.": the card he connives with is the second one, after the draw step's.
func TestKangConnivesAsHeAttacksAndDrainsOnTheSecondCardDrawn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Forest", "Grizzly Bears", "Island")}, // the Island is drawn in the draw step, the Bears as he connives
			{Life: 20},
		},
		Battlefield: []engine.Permanent{{Card: "Kang, Temporal Tyrant"}},
	})
	mustPassTo(t, g, 3, model.StepPrecombatMain)

	mustAttackWithFirstAndResolve(t, g)

	kang := mustPermanentNamed(t, g, 0, "Kang, Temporal Tyrant")
	if got := []int{mustPlayer(t, g, 0).Life, mustPlayer(t, g, 1).Life}; got[0] != 21 || got[1] != 19 {
		t.Errorf("life totals = %v, want [21 19]", got)
	}
	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Island"}) || kang.Counters.Of(model.CounterKindPlusOnePlusOne) != 0 {
		t.Errorf("Graveyard(0) = %q with %d +1/+1 counters, want the Island discarded and none", got, kang.Counters.Of(model.CounterKindPlusOnePlusOne))
	}
}
