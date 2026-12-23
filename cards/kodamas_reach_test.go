package cards_test

import (
	"slices"
	"testing"
)

// TestKodamasReachPutsOneBasicLandOntoTheBattlefieldAndOneIntoHand checks "Search your library for up to two basic land cards, reveal those cards,
// put one onto the battlefield tapped and the other into your hand, then shuffle.": of two found, one goes to each.
func TestKodamasReachPutsOneBasicLandOntoTheBattlefieldAndOneIntoHand(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, searchStart("Kodama's Reach", "Plains", "Swamp", "Dryad Arbor"))

	mustCastFromHandAndResolve(t, g)

	if got, want := len(g.Permanents(0)), 4; got != want {
		t.Errorf("len(Permanents(0)) = %d, want %d", got, want)
	}
	if got := len(g.Hand(0)); got != 1 {
		t.Errorf("len(Hand(0)) = %d, want 1", got)
	}
	if got, want := names(g, g.Library(0)), []string{"Dryad Arbor"}; !slices.Equal(got, want) {
		t.Errorf("Library(0) = %q, want %q", got, want)
	}
}
