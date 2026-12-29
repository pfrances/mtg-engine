package cards_test

import (
	"testing"

	"mtg-engine/model"
)

func TestBenalishCavalryShrinksWhatBlocksIt(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Benalish Cavalry"}, []string{"Hill Giant"})
	mustDeclareBlockers(t, g, model.Block{Blocker: blockers[0], Attacker: attackers[0]})
	mustResolveStack(t, g)

	if o, _ := g.Object(blockers[0]); o.Power != 2 || o.Toughness != 2 {
		t.Errorf("the blocker is %d/%d, want 2/2", o.Power, o.Toughness)
	}
}
