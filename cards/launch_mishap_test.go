package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestLaunchMishapCountersACreatureSpellAndCreatesAThopter checks "Counter target creature or planeswalker spell. Create a 1/1 colorless Thopter artifact creature
// token with flying.": an artifact spell that is no creature spell is no target.
func TestLaunchMishapCountersACreatureSpellAndCreatesAThopter(t *testing.T) {
	t.Parallel()

	for spell, countered := range map[string]bool{"Grizzly Bears": true, "Karn, Living Legacy": true, "Sol Ring": false} {
		s := mainPhase([]string{"Launch Mishap"}, append(lands("Island", 3), theirs("Forest", "Forest", "Forest", "Forest")...)...)
		s.Active = 1
		s.Players[1].Hand = []string{spell}
		g := mustGameAt(t, s)
		if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(1, %s) returned unexpected error: %v", spell, err)
		}
		mustPass(t, g, 1) // player 1

		err := g.CastSpell(0, g.Hand(0)[0], targetingObject(g.Stack()[0]))

		if got := err == nil; got != countered {
			t.Errorf("CastSpell(0, Launch Mishap) on %s returned error %v, want a cast spell: %t", spell, err, countered)
			continue
		}
		if !countered {
			continue
		}
		mustResolveStack(t, g)
		if got := len(g.Graveyard(1)); got != 1 {
			t.Errorf("Graveyard(1) holds %d cards, want the countered spell", got)
		}
		if got := countNamed(g, 0, "Thopter Token"); got != 1 {
			t.Errorf("player 0 controls %d Thopters, want 1", got)
		}
	}
}
