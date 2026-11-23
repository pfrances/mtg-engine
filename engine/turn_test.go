package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

// 500.1, 500.2: a turn goes through its steps in a fixed order, and a step ends once every player passes in succession with an empty stack.
// 502.4, 514.3: nobody receives priority during untap and cleanup, so they are never observed.
func TestRule500_StepsProceedInOrderWhenAllPlayersPass(t *testing.T) {
	t.Parallel()

	g := newStockedGame(4)

	want := []engine.Step{
		engine.Upkeep, engine.Draw, engine.PrecombatMain,
		engine.BeginningOfCombat, engine.DeclareAttackers, engine.DeclareBlockers, engine.CombatDamage, engine.EndOfCombat,
		engine.PostcombatMain, engine.End,
	}
	for _, s := range want {
		if got := g.Step(); got != s {
			t.Fatalf("Step() = %v, want %v", got, s)
		}
		if got := g.ActivePlayer(); got != 0 {
			t.Fatalf("ActivePlayer() during %v = %d, want 0", s, got)
		}
		passAll(g)
	}

	if got := g.ActivePlayer(); got != 1 {
		t.Errorf("ActivePlayer() after the first turn = %d, want 1", got)
	}
	if got := g.Step(); got != engine.Upkeep {
		t.Errorf("Step() after the first turn = %v, want %v", got, engine.Upkeep)
	}
	if got := g.Turn(); got != 2 {
		t.Errorf("Turn() after the first turn = %d, want 2", got)
	}
}

// 117.3a, 117.3d: the active player receives priority first, then it moves on in turn order.
func TestRule117_PriorityPassesInTurnOrder(t *testing.T) {
	t.Parallel()

	g := newStockedGame(4)
	for _, p := range []int{0, 1, 2, 3} {
		if got := g.PriorityPlayer(); got != p {
			t.Fatalf("PriorityPlayer() = %d, want %d", got, p)
		}
		g.PassPriority()
	}

	if got := g.Step(); got != engine.Draw {
		t.Errorf("Step() after 4 passes = %v, want %v", got, engine.Draw)
	}
	if got := g.PriorityPlayer(); got != 0 {
		t.Errorf("PriorityPlayer() after 4 passes = %d, want 0", got)
	}
}

// passAll has every player pass priority once, in turn order.
func passAll(g *engine.Game) {
	for range g.PlayerCount() {
		g.PassPriority()
	}
}

// newStockedGame starts a game in which every player has a library to draw from, so nobody loses by drawing.
func newStockedGame(n int) *engine.Game {
	g := engine.NewGame(n)
	for p := range n {
		engine.PutOnTopOfLibrary(g, p, "Island", "Island", "Island", "Island", "Island")
	}
	return g
}
