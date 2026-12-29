package cards_test

import "testing"

// TestOpenTheGravesCreatesAZombieForEachNontokenCreatureYouControlThatDies checks "Whenever a nontoken creature you control dies, create a 2/2 black Zombie
// creature token.": not for a token, nor a creature of an opponent's.
func TestOpenTheGravesCreatesAZombieForEachNontokenCreatureYouControlThatDies(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, routStart(append(with(theirs("Severed Legion"), "Open the Graves", "Hill Giant", "Grizzly Bears"), severedLegionToken())...))

	mustCastAndResolve(t, g, "Rout")

	if got := countNamed(g, 0, "Zombie Token"); got != 2 {
		t.Errorf("player 0 has %d Zombie tokens, want 2", got)
	}
}
