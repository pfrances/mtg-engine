package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestClifftopLookoutPutsTheFirstLandRevealedOntoTheBattlefieldTapped checks "reveal cards from the top of your library until you reveal a land card.".
func TestClifftopLookoutPutsTheFirstLandRevealedOntoTheBattlefieldTapped(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Clifftop Lookout"}, forests(3)...)
	s.Players[0].Library = engine.NewLibrary("Forest", "Island", "Hill Giant", "Grizzly Bears")
	g := mustGameAt(t, s)

	mustCastFromHandAndResolve(t, g)

	if !mustPermanentNamed(t, g, 0, "Island").Tapped {
		t.Error("Island entered untapped")
	}
	if got := permanentsCount(g, "Island") + permanentsCount(g, "Forest"); got != 4 {
		t.Errorf("lands on the battlefield = %d, want 4", got)
	}
	library := names(g, g.Library(0))
	if len(library) != 3 || library[len(library)-1] != "Forest" {
		t.Errorf("library, the top last = %q, want the Forest on top of the two cards revealed before the Island", library)
	}
}
