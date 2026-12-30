package cards_test

import (
	"slices"
	"testing"
)

// TestAngelOfFinalityExilesTargetPlayersGraveyard checks "When this creature enters, exile target player's graveyard.": no other graveyard.
func TestAngelOfFinalityExilesTargetPlayersGraveyard(t *testing.T) {
	t.Parallel()

	s := threePlayers(permanentsNamed("Plains", "Plains", "Plains", "Plains")...)
	s.Players[0].Hand = []string{"Angel of Finality"}
	s.Players[0].Graveyard = []string{"Hill Giant"}
	s.Players[1].Graveyard = []string{"Grizzly Bears", "Opt"}
	s.Players[2].Graveyard = []string{"Llanowar Elves"}
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Angel of Finality")

	if got := slices.Sorted(slices.Values(names(g, g.Exile()))); !slices.Equal(got, []string{"Grizzly Bears", "Opt"}) {
		t.Errorf("Exile() = %q, want the targeted graveyard", got)
	}
	if got := len(g.Graveyard(0)) + len(g.Graveyard(2)); got != 2 {
		t.Errorf("the other graveyards hold %d cards, want 2", got)
	}
}
