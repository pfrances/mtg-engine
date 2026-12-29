package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

func TestKhenraEternalHasTheDefendingPlayerLoseOneLifeAsItBecomesBlocked(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Khenra Eternal"}, []string{"Grizzly Bears"})
	mustDeclareBlockers(t, g, engine.Block{Blocker: blockers[0], Attacker: attackers[0]})
	mustResolveStack(t, g)

	if got, want := mustPlayer(t, g, 1).Life, 19; got != want {
		t.Errorf("Player(1).Life = %d, want %d", got, want)
	}
}
