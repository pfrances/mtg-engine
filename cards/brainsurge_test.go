package cards_test

import (
	"slices"
	"testing"
)

// TestBrainsurgeDrawsFourThenPutsTwoOnTop checks "Draw four cards, then put two cards from your hand on top of your library in any order.": the two may be
// cards held before it.
func TestBrainsurgeDrawsFourThenPutsTwoOnTop(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Brainsurge", "Swamp"}, permanentsNamed("Island", "Island", "Island")...))
	held := []string{"Swamp", "Forest", "Island", "Forest", "Island"} // the card held, then the four on top
	library := len(g.Library(0))

	mustCastAndResolve(t, g, "Brainsurge")

	hand := names(g, g.Hand(0))
	after := g.Library(0)
	if len(hand) != 3 || len(after) != library-2 {
		t.Fatalf("Hand(0) = %q and the library holds %d, want 3 cards and %d", hand, len(after), library-2)
	}
	got := append(names(g, after[len(after)-2:]), hand...)
	slices.Sort(got)
	slices.Sort(held)
	if !slices.Equal(got, held) {
		t.Errorf("the hand and the top two cards are %q, want %q", got, held)
	}
}
