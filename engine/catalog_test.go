package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestPhyrexianArenaDrawsAndLosesLifeInItsControllersUpkeep checks Phyrexian Arena: at the beginning of its controller's upkeep (603.2b), they draw a card and lose 1 life;
// it doesn't trigger in another player's upkeep.
func TestPhyrexianArenaDrawsAndLosesLifeInItsControllersUpkeep(t *testing.T) {
	t.Parallel()

	g := newStockedGame(t)
	engine.PutOntoBattlefield(g, 0, "Phyrexian Arena")
	mustPassUntil(t, g, 5, engine.StepUpkeep)
	hand := len(g.Hand(0))

	passAll(g) // the ability resolves

	if got := g.Life(0); got != 39 {
		t.Errorf("Life(0) = %d, want 39: the ability triggered in player 0's upkeep only", got)
	}
	if got, want := len(g.Hand(0)), hand+1; got != want {
		t.Errorf("len(Hand(0)) = %d, want %d", got, want)
	}
}

// TestInfectiousBiteHasACreatureYouControlDealDamageAndPoisonsEachOpponent checks Infectious Bite: the targeted creature its caster controls, Glistener Elf,
// deals damage equal to its power to the targeted creature they don't control, Grizzly Bears, as -1/-1 counters since the Elf has infect (120.3d);
// then each opponent gets a poison counter.
func TestInfectiousBiteHasACreatureYouControlDealDamageAndPoisonsEachOpponent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	elf := engine.PutOntoBattlefield(g, 0, "Glistener Elf")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	mustCastWith(t, g, 0, "Infectious Bite", engine.CastChoices{Targets: []engine.Target{engine.TargetObject(elf), engine.TargetObject(bears)}}, engine.ColorGreen, engine.ColorGreen)
	passAll(g)

	if got := g.Counters(bears, engine.CounterKindMinusOneMinusOne); got != 1 {
		t.Errorf("Counters(Grizzly Bears, -1/-1) = %d, want 1", got)
	}
	if got := g.Damage(elf); got != 0 {
		t.Errorf("Damage(Glistener Elf) = %d, want 0: it doesn't fight", got)
	}
	for p := range engine.PlayerID(4) {
		want := 1
		if p == 0 {
			want = 0
		}
		if got := g.PoisonCounters(p); got != want {
			t.Errorf("PoisonCounters(%d) = %d, want %d", p, got, want)
		}
	}
}

// TestInfectiousBiteWithOneIllegalTargetStillPoisons checks 608.2b on Infectious Bite: once the creature it would damage has left the battlefield,
// one of its two targets is still legal, so it resolves, but deals no damage, which needs both; each opponent still gets a poison counter.
func TestInfectiousBiteWithOneIllegalTargetStillPoisons(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	elf := engine.PutOntoBattlefield(g, 0, "Glistener Elf")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastWith(t, g, 0, "Infectious Bite", engine.CastChoices{Targets: []engine.Target{engine.TargetObject(elf), engine.TargetObject(bears)}}, engine.ColorGreen, engine.ColorGreen)
	engine.ExilePermanent(g, bears)

	passAll(g)

	if got := g.PoisonCounters(1); got != 1 {
		t.Errorf("PoisonCounters(1) = %d, want 1", got)
	}
	if got := g.Damage(elf); got != 0 {
		t.Errorf("Damage(Glistener Elf) = %d, want 0", got)
	}
}
