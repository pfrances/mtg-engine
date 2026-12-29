package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestSyphonFleshHasEachOtherPlayerSacrificeAndCreatesAZombieForEach checks "Each other player sacrifices a creature of their choice. You create a 2/2 black
// Zombie creature token for each creature sacrificed this way.".
func TestSyphonFleshHasEachOtherPlayerSacrificeAndCreatesAZombieForEach(t *testing.T) {
	t.Parallel()

	s := threePlayers(append(with(swamps(5), "Grizzly Bears"), theirs("Hill Giant")...)...)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Grizzly Bears", Owner: 2, EnteredUnder: 2})
	s.Players[0].Hand = []string{"Syphon Flesh"}
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Syphon Flesh")

	if got := countNamed(g, 0, "Grizzly Bears"); got != 1 {
		t.Errorf("player 0 has %d Bears, want theirs kept", got)
	}
	if got := len(g.Permanents(1)); got != 0 {
		t.Errorf("player 1 keeps %d creatures, want none", got)
	}
	if got := len(g.Permanents(2)); got != 0 {
		t.Errorf("player 2 keeps %d creatures, want none", got)
	}
	if got := countNamed(g, 0, "Zombie Token"); got != 2 {
		t.Errorf("player 0 has %d Zombie tokens, want one for each of the two creatures sacrificed", got)
	}
}
