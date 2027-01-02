package cards_test

import (
	"slices"
	"testing"
)

// TestShatterTheSkyDrawsForPowerfulCreaturesThenDestroysAll checks "Each player who controls a creature with power 4 or greater draws a card. Then destroy all creatures.":
// a creature of power 3 draws its controller nothing.
func TestShatterTheSkyDrawsForPowerfulCreaturesThenDestroysAll(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Shatter the Sky"}, with(opponents("Serra Angel"), "Hill Giant", "Plains", "Plains", "Plains", "Plains")...))

	mustCastFromHandAndResolve(t, g)

	if got := len(g.Hand(0)); got != 0 {
		t.Errorf("len(Hand(0)) = %d, want 0: Hill Giant has power 3", got)
	}
	if got := len(g.Hand(1)); got != 1 {
		t.Errorf("len(Hand(1)) = %d, want 1: Serra Angel has power 4", got)
	}
	if got, want := names(g, g.Permanents(0)), []string{"Plains", "Plains", "Plains", "Plains"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}
	if got := names(g, g.Permanents(1)); len(got) != 0 {
		t.Errorf("Permanents(1) = %q, want none", got)
	}
}
