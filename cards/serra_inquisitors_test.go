package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

func TestSerraInquisitorsGetsPlusTwoPlusZeroAsItIsBlockedByBlackCreatures(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Serra Inquisitors"}, []string{"Typhoid Rats"})
	mustDeclareBlockers(t, g, engine.Block{Blocker: blockers[0], Attacker: attackers[0]})
	mustResolveStack(t, g)

	if o, _ := g.Object(attackers[0]); o.Power != 5 || o.Toughness != 3 {
		t.Errorf("Serra Inquisitors is %d/%d, want 5/3", o.Power, o.Toughness)
	}
}
