package cards_test

import (
	"slices"
	"testing"
)

// TestGoForTheThroatDestroysANonartifactCreature checks "Destroy target nonartifact creature.".
func TestGoForTheThroatDestroysANonartifactCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Go for the Throat"}, with(theirs("Hill Giant", "Darksteel Myr"), "Swamp", "Swamp")...))

	if got := targetNames(g, g.Hand(0)[0]); !slices.Equal(got, []string{"Hill Giant"}) {
		t.Fatalf("targets = %q, want Hill Giant", got)
	}
	mustCastAt(t, g, mustPermanentNamed(t, g, 1, "Hill Giant").ID)

	if got := names(g, g.Graveyard(1)); !slices.Equal(got, []string{"Hill Giant"}) {
		t.Errorf("Graveyard(1) = %q, want Hill Giant", got)
	}
}
