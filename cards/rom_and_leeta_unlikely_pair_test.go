package cards_test

import (
	"slices"
	"testing"
)

// TestRomAndLeetaCreateTwoTappedTreasures checks "Seek out — Whenever you draw your second card each turn, create two tapped Treasure tokens." (110.5b).
func TestRomAndLeetaCreateTwoTappedTreasures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, carefulStudyStart("Rom and Leeta, Unlikely Pair"))

	mustCastFromHandAndResolve(t, g)

	if got, want := tappedOf(t, g, "Treasure Token"), []bool{true, true}; !slices.Equal(got, want) {
		t.Errorf("your Treasures are tapped %v, want %v", got, want)
	}
}
