package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestSeiferBalambRivalGoadsACreatureOfThePlayerItsControllerAttacks(t *testing.T) {
	t.Parallel()

	g, _, defending := mustAttackedGame(t, []string{"Seifer, Balamb Rival"}, []string{"Grizzly Bears"})

	if !g.IsGoaded(defending[0]) {
		t.Errorf("IsGoaded(Grizzly Bears) = false, want true")
	}
}

func TestSeiferBalambRivalGivesDeathtouchToACreatureTwoCreaturesBlock(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Seifer, Balamb Rival", "Grizzly Bears"}, []string{"Hill Giant", "Hill Giant", "Hill Giant"})
	passRound(g) // Seifer's goad has resolved, as its controller attacks a player
	mustDeclareBlockers(t, g, engine.Block{Blocker: blockers[0], Attacker: attackers[0]},
		engine.Block{Blocker: blockers[1], Attacker: attackers[1]}, engine.Block{Blocker: blockers[2], Attacker: attackers[1]})
	mustResolveStack(t, g)

	for i, want := range []bool{false, true} {
		o, ok := g.Object(attackers[i])
		if got := ok && o.Keywords.Has(model.KeywordDeathtouch); got != want {
			t.Errorf("%s has deathtouch = %t, want %t", o.Name, got, want)
		}
	}
}

func TestSeiferBalambRivalGivesNoDeathtouchToACreatureAttackingItsController(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Grizzly Bears"}, []string{"Seifer, Balamb Rival", "Hill Giant"})
	mustDeclareBlockers(t, g, engine.Block{Blocker: blockers[0], Attacker: attackers[0]}, engine.Block{Blocker: blockers[1], Attacker: attackers[0]})
	mustResolveStack(t, g)

	if o, ok := g.Object(attackers[0]); !ok || o.Keywords.Has(model.KeywordDeathtouch) {
		t.Errorf("Grizzly Bears found, has deathtouch = %t, %t, want true, false", ok, o.Keywords.Has(model.KeywordDeathtouch))
	}
}
