package cards_test

import "testing"

// TestCrucibleOfFirePumpsItsControllersDragonCreatures checks "Dragon creatures you control get +3/+3.".
func TestCrucibleOfFirePumpsItsControllersDragonCreatures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(opponents("Shimmer Dragon"), "Crucible of Fire", "Shimmer Dragon", "Hill Giant")...))

	theirs := mustPermanentNamed(t, g, 1, "Shimmer Dragon")
	got := [3][2]int{powerToughness(t, g, "Shimmer Dragon"), powerToughness(t, g, "Hill Giant"), {theirs.Power, theirs.Toughness}}

	if want := [3][2]int{{8, 9}, {3, 3}, {5, 6}}; got != want {
		t.Errorf("your Dragon, your Hill Giant and their Dragon = %v, want %v", got, want)
	}
}
