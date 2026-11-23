package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestRule704_5c_TenPoisonCountersLose checks 704.5c: a player with ten or more poison counters loses the game the next time state-based actions are checked.
func TestRule704_5c_TenPoisonCountersLose(t *testing.T) {
	t.Parallel()

	g := newStockedGame(t)
	engine.GivePoisonCounters(g, 1, 10)
	engine.GivePoisonCounters(g, 2, 9)

	passAll(g) // the draw step begins, and state-based actions are checked

	if got := g.PoisonCounters(1); got != 10 {
		t.Errorf("PoisonCounters(1) = %d, want 10", got)
	}
	if !g.HasLost(1) {
		t.Errorf("HasLost(1) with 10 poison counters = false, want true")
	}
	if g.HasLost(2) {
		t.Errorf("HasLost(2) with 9 poison counters = true, want false")
	}
}

// TestRule702_90b_InfectDamageToAPlayerGivesPoisonCounters checks 702.90b, 120.3b: combat damage dealt to a player by a source with infect gives them that many poison counters
// instead of making them lose life.
func TestRule702_90b_InfectDamageToAPlayerGivesPoisonCounters(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	elf := engine.PutOntoBattlefield(g, 0, "Glistener Elf")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: elf, Defender: 2})
	mustPassUntil(t, g, 1, engine.StepCombatDamage)

	if got := g.PoisonCounters(2); got != 1 {
		t.Errorf("PoisonCounters(2) = %d, want 1", got)
	}
	if got := g.Life(2); got != 40 {
		t.Errorf("Life(2) = %d, want 40", got)
	}
}
