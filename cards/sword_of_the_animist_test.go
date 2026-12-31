package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestSwordOfTheAnimistPumpsAndFetchesABasicLandAsItsCreatureAttacks checks "Equipped creature gets +1/+1." and "Whenever equipped creature attacks, you may search your
// library for a basic land card, put it onto the battlefield tapped, then shuffle.".
func TestSwordOfTheAnimistPumpsAndFetchesABasicLandAsItsCreatureAttacks(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Sword of the Animist", AttachedTo: 1}))

	mustAttackWithFirstAndResolve(t, g)

	if got := powerToughness(t, g, "Grizzly Bears"); got != [2]int{3, 3} {
		t.Errorf("Grizzly Bears is %v, want [3 3]", got)
	}
	if got := len(g.Permanents(0)); got != 3 {
		t.Errorf("player 0 has %d permanents, want the Bears, the Sword and a land", got)
	}
}
