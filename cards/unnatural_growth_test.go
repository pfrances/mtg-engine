package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestUnnaturalGrowthDoublesYourCreaturesPowerAndToughnessAtEachCombat checks "double the power and toughness of each creature you control": not an opponent's.
func TestUnnaturalGrowthDoublesYourCreaturesPowerAndToughnessAtEachCombat(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(opponents("Grizzly Bears"), "Unnatural Growth", "Hill Giant")...))

	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	mustResolveStack(t, g)

	if got := powerToughness(t, g, "Hill Giant"); got != [2]int{6, 6} {
		t.Errorf("Hill Giant = %v, want 6/6", got)
	}
	if got := mustPermanentNamed(t, g, 1, "Grizzly Bears").Power; got != 2 {
		t.Errorf("an opponent's Grizzly Bears = %d power, want 2", got)
	}
}
