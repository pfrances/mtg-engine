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

// TestRule608_2n_TriggeredAbilityResolvesThenCeasesToExist checks 608.2, 608.2n, 117.4: once every player passes in succession, the triggered ability on top of the stack resolves,
// following its instructions (Zulaport Cutthroat: each opponent loses 1 life and its controller gains 1 life), then is removed from the stack and ceases to exist.
func TestRule608_2n_TriggeredAbilityResolvesThenCeasesToExist(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	zulaport := engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	engine.PutCounters(g, zulaport, engine.CounterKindMinusOneMinusOne, 1)
	g.PassPriority() // Zulaport Cutthroat dies, and its ability triggers

	passAll(g)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %q, want empty", got)
	}
	if got := g.Life(0); got != 41 {
		t.Errorf("Life(0) = %d, want 41", got)
	}
	for _, p := range []engine.PlayerID{1, 2, 3} {
		if got := g.Life(p); got != 39 {
			t.Errorf("Life(%d) = %d, want 39", p, got)
		}
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Zulaport Cutthroat"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q: the ability goes to no zone", got, want)
	}
}

// TestRule603_10a_DiesTriggersLookBackInTime checks 603.10a, 704.3: a dies ability looks back in time, so Zulaport Cutthroat, dying at the same time as Grizzly Bears
// in one state-based action event, triggers for both: it was on the battlefield immediately before they died.
func TestRule603_10a_DiesTriggersLookBackInTime(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	zulaport := engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCounters(g, bears, engine.CounterKindMinusOneMinusOne, 2)
	engine.PutCounters(g, zulaport, engine.CounterKindMinusOneMinusOne, 1)

	g.PassPriority() // both creatures die simultaneously

	if got := len(g.Stack()); got != 2 {
		t.Fatalf("len(Stack()) = %d, want 2: Zulaport Cutthroat's ability triggers for both deaths", got)
	}
	passAll(g)
	passAll(g)
	if got := g.Life(1); got != 38 {
		t.Errorf("Life(1) after both abilities resolved = %d, want 38", got)
	}
}

// TestRule603_3b_TriggeredAbilitiesGoOnTheStackInAPNAPOrder checks 603.3b, 101.4: the abilities that triggered since a player last received priority go on the stack
// in APNAP order: the active player puts theirs first, so the last player's resolve first.
func TestRule603_3b_TriggeredAbilitiesGoOnTheStackInAPNAPOrder(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	nonactive := engine.PutOntoBattlefield(g, 1, "Zulaport Cutthroat")
	active := engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	engine.PutCounters(g, nonactive, engine.CounterKindMinusOneMinusOne, 1)
	engine.PutCounters(g, active, engine.CounterKindMinusOneMinusOne, 1)

	g.PassPriority() // both die simultaneously

	var sources []engine.ObjectID
	for _, id := range g.Stack() {
		sources = append(sources, g.Source(id))
	}
	if want := []engine.ObjectID{active, nonactive}; !slices.Equal(sources, want) {
		t.Errorf("sources of Stack() = %v, want %v: player 0's ability first, at the bottom", sources, want)
	}
}
