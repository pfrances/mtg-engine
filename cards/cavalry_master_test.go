package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

func TestCavalryMasterGivesTheOtherFlankersAnotherInstanceOfFlanking(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Benalish Cavalry", "Cavalry Master"}, []string{"Hill Giant"})
	mustDeclareBlockers(t, g, engine.Block{Blocker: blockers[0], Attacker: attackers[0]})
	mustResolveStack(t, g)

	if o, _ := g.Object(blockers[0]); o.Power != 1 || o.Toughness != 1 {
		t.Errorf("Hill Giant is %d/%d, want 1/1", o.Power, o.Toughness)
	}
}

func TestCavalryMasterGivesItselfNoSecondInstanceOfFlanking(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Cavalry Master"}, []string{"Hill Giant"})
	mustDeclareBlockers(t, g, engine.Block{Blocker: blockers[0], Attacker: attackers[0]})
	mustResolveStack(t, g)

	if o, _ := g.Object(blockers[0]); o.Power != 2 || o.Toughness != 2 {
		t.Errorf("Hill Giant is %d/%d, want 2/2", o.Power, o.Toughness)
	}
}

func TestCavalryMasterGivesACreatureWithoutFlankingNone(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Grizzly Bears", "Cavalry Master"}, []string{"Hill Giant"})
	mustDeclareBlockers(t, g, engine.Block{Blocker: blockers[0], Attacker: attackers[0]})
	mustResolveStack(t, g)

	if o, _ := g.Object(blockers[0]); o.Power != 3 || o.Toughness != 3 {
		t.Errorf("Hill Giant is %d/%d, want 3/3", o.Power, o.Toughness)
	}
}

func TestCavalryMasterGivesAnOpponentsFlankerNone(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Benalish Cavalry"}, []string{"Hill Giant", "Cavalry Master"})
	mustDeclareBlockers(t, g, engine.Block{Blocker: blockers[0], Attacker: attackers[0]})
	mustResolveStack(t, g)

	if o, _ := g.Object(blockers[0]); o.Power != 2 || o.Toughness != 2 {
		t.Errorf("Hill Giant is %d/%d, want 2/2", o.Power, o.Toughness)
	}
}
