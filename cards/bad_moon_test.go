package cards_test

import "testing"

// TestBadMoonGivesBlackCreaturesPlusOnePlusOne checks "Black creatures get +1/+1.", whoever controls them.
func TestBadMoonGivesBlackCreaturesPlusOnePlusOne(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(theirs("Severed Legion"), "Bad Moon", "Typhoid Rats", "Grizzly Bears")...))

	if got := ptOf(t, g, 0, "Typhoid Rats"); got != [2]int{2, 2} {
		t.Errorf("Typhoid Rats is %v, want [2 2]", got)
	}
	if got := ptOf(t, g, 1, "Severed Legion"); got != [2]int{3, 3} {
		t.Errorf("the opponent's Severed Legion is %v, want [3 3]", got)
	}
	if got := ptOf(t, g, 0, "Grizzly Bears"); got != [2]int{2, 2} {
		t.Errorf("Grizzly Bears, which is green, is %v, want [2 2]", got)
	}
}
