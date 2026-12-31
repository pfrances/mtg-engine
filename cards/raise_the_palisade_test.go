package cards_test

import "testing"

// TestRaiseThePalisadeReturnsTheCreaturesOfOtherTypes checks "Choose a creature type. Return all creatures that aren't of the chosen type to their owners'
// hands.".
func TestRaiseThePalisadeReturnsTheCreaturesOfOtherTypes(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, naming("Bear"), mainPhase([]string{"Raise the Palisade"},
		append(theirs("Grizzly Bears", "Hill Giant"), permanentsNamed("Island", "Island", "Island", "Island", "Island", "Grizzly Bears", "Hill Giant", "Mind Stone")...)...))

	mustCastAndResolve(t, g, "Raise the Palisade")

	got := [5]int{
		countNamed(g, 0, "Grizzly Bears"), countNamed(g, 1, "Grizzly Bears"), len(g.Hand(0)), len(g.Hand(1)), countNamed(g, 0, "Mind Stone"),
	}
	if got != [5]int{1, 1, 1, 1, 1} {
		t.Errorf("Bears of each player, cards in each hand and your Mind Stone = %v, want all 1", got)
	}
}
