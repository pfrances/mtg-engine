package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestMutilateShrinksAllCreaturesForEachSwampYouControl checks "All creatures get -1/-1 until end of turn for each Swamp you control.".
func TestMutilateShrinksAllCreaturesForEachSwampYouControl(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Mutilate"}, with(theirs("Hill Giant", "Swamp"), "Swamp", "Swamp", "Forest", "Forest", "Hill Giant")...))

	mustCastAndResolve(t, g, "Mutilate")

	if got := ptOf(t, g, 0, "Hill Giant"); got != [2]int{1, 1} {
		t.Errorf("your Hill Giant is %v, want [1 1]", got)
	}
	if got := ptOf(t, g, 1, "Hill Giant"); got != [2]int{1, 1} {
		t.Errorf("the opponent's Hill Giant is %v, want [1 1]", got)
	}

	mustPassTo(t, g, 4, model.StepUpkeep)

	if got := ptOf(t, g, 1, "Hill Giant"); got != [2]int{3, 3} {
		t.Errorf("the opponent's Hill Giant is %v in the next turn, want [3 3]", got)
	}
}
