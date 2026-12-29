package cards_test

import "testing"

// TestDungroveEldersPowerAndToughnessAreTheNumberOfYourForests checks "equal to the number of Forests you control.": not an opponent's.
func TestDungroveEldersPowerAndToughnessAreTheNumberOfYourForests(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(append(forests(3), opponents("Forest", "Forest")...), "Dungrove Elder")...))

	if got := powerToughness(t, g, "Dungrove Elder"); got != [2]int{3, 3} {
		t.Errorf("Dungrove Elder = %v, want 3/3", got)
	}
}
