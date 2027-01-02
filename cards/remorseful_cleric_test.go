package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestRemorsefulClericExilesThatPlayersGraveyard checks "Sacrifice this creature: Exile target player's graveyard.": the other graveyard stays, the Cleric in it.
func TestRemorsefulClericExilesThatPlayersGraveyard(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Remorseful Cleric")...)
	s.Players[1].Graveyard = []string{"Hill Giant", "Forest"}
	g := mustGameAt(t, s)

	mustActivateAndResolve(t, g, "Remorseful Cleric", 0, model.TargetPlayer(1))

	if got := len(g.Graveyard(1)); got != 0 {
		t.Errorf("len(Graveyard(1)) = %d, want 0", got)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Remorseful Cleric"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}
