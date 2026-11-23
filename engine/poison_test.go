package engine_test

import (
	"slices"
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

// TestRule702_90c_InfectDamageToACreatureGivesMinusOneCounters checks 702.90c, 120.3d, 122.1a: damage dealt to a creature by a source with infect isn't marked on it;
// it gets that many -1/-1 counters instead, which stay after the cleanup step removes damage.
func TestRule702_90c_InfectDamageToACreatureGivesMinusOneCounters(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	elf := engine.PutOntoBattlefield(g, 0, "Glistener Elf")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: elf, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: giant, Attacker: elf})
	mustPassUntil(t, g, 2, engine.StepUpkeep)

	if !controls(g, 1, giant) {
		t.Fatalf("Permanents(1) = %q, want Hill Giant %d still there", permanentNames(g, 1), giant)
	}
	if got := g.Counters(giant, engine.CounterKindMinusOneMinusOne); got != 1 {
		t.Errorf("Counters(Hill Giant, %v) = %d, want 1", engine.CounterKindMinusOneMinusOne, got)
	}
	if got := g.Damage(giant); got != 0 {
		t.Errorf("Damage(Hill Giant) = %d, want 0: infect damage isn't marked", got)
	}
}

// TestRule704_5f_ZeroToughnessCreatureDies checks 704.5f, 122.1a: a creature whose -1/-1 counters bring its toughness to 0 or less is put into its owner's graveyard.
func TestRule704_5f_ZeroToughnessCreatureDies(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	elf := engine.PutOntoBattlefield(g, 0, "Glistener Elf")
	blocker := engine.PutOntoBattlefield(g, 1, "Glistener Elf")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: elf, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: blocker, Attacker: elf})
	passAll(g)

	for p := range engine.PlayerID(2) {
		if got, want := names(g, g.Graveyard(p)), []string{"Glistener Elf"}; !slices.Equal(got, want) {
			t.Errorf("Graveyard(%d) = %v, want %v", p, got, want)
		}
	}
}
