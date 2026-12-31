package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestGenesisUltimatumPutsThePermanentsAmongTheTopFiveOntoTheBattlefield checks "Look at the top five cards of your library. Put any number of permanent cards
// from among them onto the battlefield and the rest into your hand. Exile Genesis Ultimatum.".
func TestGenesisUltimatumPutsThePermanentsAmongTheTopFiveOntoTheBattlefield(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Genesis Ultimatum"}, permanentsNamed("Forest", "Forest", "Island", "Island", "Island", "Mountain", "Mountain")...)
	s.Players[0].Library = engine.NewLibrary("Hill Giant", "Opt", "Sol Ring", "Grizzly Bears", "Opt", "Forest")
	var asked [][2]int
	g := mustGameChoosingAt(t, takingMost{asked: &asked}, s)

	mustCastFromHandAndResolve(t, g)

	for _, name := range []string{"Forest", "Sol Ring", "Grizzly Bears"} {
		mustPermanentNamed(t, g, 0, name)
	}
	if got, want := names(g, g.Hand(0)), []string{"Opt", "Opt"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
	if got := names(g, g.Library(0)); !slices.Equal(got, []string{"Hill Giant"}) {
		t.Errorf("Library(0) = %q, want the sixth card", got)
	}
	wantExiled(t, g, "Genesis Ultimatum")
	if want := [][2]int{{0, 3}}; !slices.Equal(asked, want) {
		t.Errorf("asked for %v permanent cards, want %v", asked, want)
	}
}
