package cards_test

import (
	"testing"

	"mtg-engine/model"
)

func TestJadeAvengerGetsPlusTwoPlusTwoAsItBecomesBlocked(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Jade Avenger"}, []string{"Grizzly Bears"})
	mustDeclareBlockers(t, g, model.Block{Blocker: blockers[0], Attacker: attackers[0]})
	mustResolveStack(t, g)

	if o, _ := g.Object(attackers[0]); o.Power != 4 || o.Toughness != 4 {
		t.Errorf("Jade Avenger is %d/%d, want 4/4", o.Power, o.Toughness)
	}
}
