package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestPlanForAllOutcomesEmpowersOnTheFirstNoncreatureSpellOfATurn checks "Whenever you cast your first noncreature spell each turn, empower Jace 1.": a creature
// spell before it doesn't count, and the second noncreature spell empowers nothing.
func TestPlanForAllOutcomesEmpowersOnTheFirstNoncreatureSpellOfATurn(t *testing.T) {
	t.Parallel()

	s := threePlayers(permanentsNamed("Plan for All Outcomes", "Forest", "Forest", "Mountain", "Mountain")...)
	s.Players[0].Hand = []string{"Grizzly Bears", "Lightning Bolt", "Lightning Bolt"}
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Grizzly Bears")
	if got := countNamed(g, 0, "Jace Token"); got != 0 {
		t.Fatalf("player 0 controls %d Jace tokens after a creature spell, want none", got)
	}
	for range 2 {
		mustCast(t, g, "Lightning Bolt", model.TargetPlayer(1))
		mustResolveStack(t, g)
	}

	if got := mustPermanentNamed(t, g, 0, "Jace Token").Counters.Of(model.CounterKindLoyalty); got != 1 {
		t.Errorf("the Jace token has %d loyalty, want 1", got)
	}
}

// TestPlanForAllOutcomesUsesUpTheFirstNoncreatureSpellAsItIsCast checks that the Plan's own spell, cast before it could see it, is the turn's first noncreature
// spell, and that its other ability puts an opponent's permanent into their library.
func TestPlanForAllOutcomesUsesUpTheFirstNoncreatureSpellAsItIsCast(t *testing.T) {
	t.Parallel()

	giant := engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1}
	s := threePlayers(with([]engine.Permanent{giant}, "Island", "Island", "Island", "Island", "Mountain")...)
	s.Players[0].Hand = []string{"Plan for All Outcomes", "Lightning Bolt"}
	g := mustGameChoosingAt(t, targeting{"Hill Giant"}, s)

	mustCastAndResolve(t, g, "Plan for All Outcomes")
	mustCast(t, g, "Lightning Bolt", model.TargetPlayer(1))
	mustResolveStack(t, g)

	if got := [2]int{countNamed(g, 1, "Hill Giant"), countNamed(g, 0, "Jace Token")}; got != [2]int{0, 0} {
		t.Errorf("Hill Giants of player 1 and Jace tokens = %v, want [0 0]", got)
	}
}
