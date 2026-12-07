package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

const (
	teferi = "Teferi, Time Raveler"
	vraska = "Vraska, Betrayal's Sting"
)

// newPlayer1Game starts player 1's turn, in their precombat main phase: the player a test makes act is never always player 0.
func newPlayer1Game(t *testing.T, chooser engine.Chooser) *engine.Game {
	t.Helper()

	g := mustNewGameInMainPhaseWith(t, chooser)
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	if got := g.ActivePlayer(); got != 1 {
		t.Fatalf("ActivePlayer() = %d, want 1", got)
	}
	return g
}

// resolveTop has every player pass priority until the stack is empty.
func resolveStack(t *testing.T, g *engine.Game) {
	t.Helper()

	for range 10 {
		if len(g.Stack()) == 0 {
			return
		}
		passAll(g)
	}
	t.Fatalf("Stack() = %v, want it resolved", g.Stack())
}

// castTeferi has player p cast Teferi, Time Raveler with {1}{W}{U} and lets it resolve, and returns the planeswalker.
func castTeferi(t *testing.T, g *engine.Game, p engine.PlayerID) engine.ObjectID {
	t.Helper()

	mustCastWith(t, g, p, teferi, engine.CastChoices{}, engine.ColorColorless, engine.ColorWhite, engine.ColorBlue)
	resolveStack(t, g)
	for _, id := range g.Permanents(p) {
		if g.Name(id) == teferi {
			return id
		}
	}
	t.Fatalf("Permanents(%d) = %q, want %s", p, permanentNames(g, p), teferi)
	return 0
}

// TestRule306_5b_PlaneswalkerEntersWithLoyaltyCountersEqualToItsPrintedLoyalty checks 306.5b, 306.5c, 209.1: Teferi, Time Raveler, printed with loyalty 4, enters the battlefield
// with four loyalty counters, which are its loyalty.
func TestRule306_5b_PlaneswalkerEntersWithLoyaltyCountersEqualToItsPrintedLoyalty(t *testing.T) {
	t.Parallel()

	g := newPlayer1Game(t, nil)

	walker := castTeferi(t, g, 1)

	if got := g.Counters(walker, engine.CounterKindLoyalty); got != 4 {
		t.Errorf("loyalty counters on Teferi = %d, want 4", got)
	}
}
