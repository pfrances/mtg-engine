package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestBeverlyCrusherPutsACounterOnEachOfUpToThreeCreatures checks "Whenever you draw your second card each turn, put a +1/+1 counter on each of up to
// three target creatures.".
func TestBeverlyCrusherPutsACounterOnEachOfUpToThreeCreatures(t *testing.T) {
	t.Parallel()

	s := carefulStudyStart("Beverly Crusher, Ship's Doctor", "Grizzly Bears", "Llanowar Elves", "Hill Giant")
	g := mustGameChoosingAt(t, allTargets{}, s)

	mustCastFromHandAndResolve(t, g)

	counters := func(name string) int {
		return mustPermanentNamed(t, g, 0, name).Counters.Of(model.CounterKindPlusOnePlusOne)
	}
	got := []int{counters("Beverly Crusher, Ship's Doctor"), counters("Grizzly Bears"), counters("Llanowar Elves"), counters("Hill Giant")}
	if want := []int{1, 1, 1, 0}; !slices.Equal(got, want) {
		t.Errorf("+1/+1 counters on the creatures = %v, want %v", got, want)
	}
}
