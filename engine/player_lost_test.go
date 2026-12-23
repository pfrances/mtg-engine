package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule603_9_APlayerConcedingTriggersWhatTriggersOnAPlayerLosing checks 603.9: Blood Tyrant triggers as a player leaves by conceding.
func TestRule603_9_APlayerConcedingTriggersWhatTriggersOnAPlayerLosing(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	tyrant := engine.PutOntoBattlefield(g, 0, "Blood Tyrant")

	mustConcede(t, g, 2)
	g.PassPriority() // player 0 passes, and the ability goes on the stack before player 1 receives priority
	passRound(g)

	if o, _ := g.Object(tyrant); o.Counters.Of(model.CounterKindPlusOnePlusOne) != 5 {
		t.Errorf("+1/+1 counters on Blood Tyrant = %d, want 5", o.Counters.Of(model.CounterKindPlusOnePlusOne))
	}
}

// TestRule603_9_EachPlayerWhoLosesAsStateBasedActionsTriggersIt checks 603.9, 603.2c: two players at 0 life lose at once, and Blood Tyrant triggers once for each.
func TestRule603_9_EachPlayerWhoLosesAsStateBasedActionsTriggersIt(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	tyrant := engine.PutOntoBattlefield(g, 0, "Blood Tyrant")
	engine.SetLife(g, 2, 0)
	engine.SetLife(g, 3, 0)

	g.PassPriority()
	passRound(g)
	passRound(g)

	if o, _ := g.Object(tyrant); o.Counters.Of(model.CounterKindPlusOnePlusOne) != 10 {
		t.Errorf("+1/+1 counters on Blood Tyrant = %d, want 10", o.Counters.Of(model.CounterKindPlusOnePlusOne))
	}
}

// TestRule603_9_APlayerLosingToAnEffectTriggersIt checks 603.9, 104.3e: the ability of Door to Nothingness makes a player lose.
func TestRule603_9_APlayerLosingToAnEffectTriggersIt(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	tyrant := engine.PutOntoBattlefield(g, 0, "Blood Tyrant")

	mustOpenDoor(t, g, 2)
	passRound(g)

	if o, _ := g.Object(tyrant); o.Counters.Of(model.CounterKindPlusOnePlusOne) != 5 {
		t.Errorf("+1/+1 counters on Blood Tyrant = %d, want 5", o.Counters.Of(model.CounterKindPlusOnePlusOne))
	}
}

// TestRule603_10f_APlayerLosingTriggersWhatLeavesWithThem checks 603.10f, 800.4a: player 0 controls a Blood Tyrant that player 1 owns, which leaves the game as player 1 loses it,
// and its ability, which looks back in time, triggers all the same.
func TestRule603_10f_APlayerLosingTriggersWhatLeavesWithThem(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	tyrant := engine.PutOntoBattlefieldOwnedBy(g, 1, 0, "Blood Tyrant")

	mustConcede(t, g, 1)
	g.PassPriority()

	stack := g.Stack()
	if len(stack) != 1 || g.Source(stack[0]) != tyrant {
		t.Errorf("Stack() after Blood Tyrant's owner lost = %q, want the ability of the Tyrant", names(g, stack))
	}
}

// TestRule603_3_APlayerLosingTriggersNothingOntoTheStackBeforeBlockersAreDeclared checks 603.3, 509.1: a defending player concedes while another has blockers to declare,
// so no player receives priority yet and Blood Tyrant's ability waits.
func TestRule603_3_APlayerLosingTriggersNothingOntoTheStackBeforeBlockersAreDeclared(t *testing.T) {
	t.Parallel()

	g := attackedByBears(t)
	engine.PutOntoBattlefield(g, 0, "Blood Tyrant")

	mustConcede(t, g, 1)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() before player 2 declares blockers = %q, want none", got)
	}
}
