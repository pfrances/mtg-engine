package cards_test

import "testing"

// TestKindredDominanceDestroysTheCreaturesOfOtherTypes checks "Choose a creature type. Destroy all creatures that aren't of the chosen type.".
func TestKindredDominanceDestroysTheCreaturesOfOtherTypes(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, naming("Bear"), mainPhase([]string{"Kindred Dominance"},
		append(theirs("Grizzly Bears", "Hill Giant"), permanentsNamed("Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Grizzly Bears", "Hill Giant", "Mind Stone")...)...))

	mustCastAndResolve(t, g, "Kindred Dominance")

	got := [5]int{
		countNamed(g, 0, "Grizzly Bears"), countNamed(g, 1, "Grizzly Bears"), countNamed(g, 0, "Hill Giant"), countNamed(g, 1, "Hill Giant"),
		countNamed(g, 0, "Mind Stone"),
	}
	if got != [5]int{1, 1, 0, 0, 1} {
		t.Errorf("Bears, Giants of each player and your Mind Stone = %v, want [1 1 0 0 1]", got)
	}
}
