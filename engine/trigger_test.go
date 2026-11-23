package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestRule603_3_TriggeredAbilityGoesOnTheStackBeforePriority checks 603.2, 603.3, 700.4, 405.1: a creature put into a graveyard from the battlefield dies,
// which triggers the dies ability of Zulaport Cutthroat; the ability goes on the stack, without any card, the next time a player would receive priority.
func TestRule603_3_TriggeredAbilityGoesOnTheStackBeforePriority(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	zulaport := engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	engine.PutCounters(g, zulaport, engine.CounterKindMinusOneMinusOne, 1)

	g.PassPriority() // state-based actions: Zulaport Cutthroat dies as player 1 would receive priority

	stack := g.Stack()
	if len(stack) != 1 {
		t.Fatalf("Stack() = %q, want Zulaport Cutthroat's triggered ability", names(g, stack))
	}
	if got := g.Source(stack[0]); got != zulaport {
		t.Errorf("Source(%d) = %d, want %d, the Zulaport Cutthroat that died", stack[0], got, zulaport)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Zulaport Cutthroat"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q: the ability on the stack is no card", got, want)
	}
	if got, ok := g.PriorityPlayer(); !ok || got != 1 {
		t.Errorf("PriorityPlayer() = %d, %t, want 1, true", got, ok)
	}
}
