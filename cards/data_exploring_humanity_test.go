package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestDataDiscoversFourOnTheSecondCardDrawn checks "Whenever you draw your second card each turn, discover 4." (701.57a): the Macetail Hystrodon, of mana value 5,
// and the lands are passed over, and Hill Giant, of mana value 4, is cast.
func TestDataDiscoversFourOnTheSecondCardDrawn(t *testing.T) {
	t.Parallel()

	s := carefulStudyStart("Data, Exploring Humanity")
	s.Players[0].Library = engine.NewLibrary("Grizzly Bears", "Hill Giant", "Macetail Hystrodon", "Forest", "Forest")
	g := mustGameAt(t, s)

	mustCastFromHandAndResolve(t, g)

	if got, want := names(g, g.Permanents(0))[2:], []string{"Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) beside Island and Data = %q, want %q", got, want)
	}
	if got, want := names(g, g.Library(0)), []string{"Macetail Hystrodon", "Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Library(0) = %q, want %q", got, want)
	}
}
