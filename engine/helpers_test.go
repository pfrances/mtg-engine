package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

func mustNewGame(t *testing.T, n int) *engine.Game {
	t.Helper()

	g, err := engine.NewGame(n)
	if err != nil {
		t.Fatalf("NewGame(%d) returned unexpected error: %v", n, err)
	}
	return g
}

// passAll has every player pass priority once, in turn order.
func passAll(g *engine.Game) {
	for range g.PlayerCount() {
		g.PassPriority()
	}
}

// newStockedGame starts a four-player game in which every player has a library to draw from, so nobody loses by drawing.
func newStockedGame(t *testing.T) *engine.Game {
	t.Helper()

	g := mustNewGame(t, 4)
	for p := range g.PlayerCount() {
		engine.PutOnTopOfLibrary(g, p, "Island", "Island", "Island", "Island", "Island")
	}
	return g
}

// passRound has every player still in the game pass priority once, which ends the current step.
func passRound(g *engine.Game) {
	for p := range g.PlayerCount() {
		if !g.HasLost(p) {
			g.PassPriority()
		}
	}
}

// mustNewGameInMainPhase starts a stocked game and moves it to player 0's first precombat main phase; player 0 holds the Island they drew.
func mustNewGameInMainPhase(t *testing.T) *engine.Game {
	t.Helper()

	g := newStockedGame(t)
	passAll(g) // upkeep
	passAll(g) // draw
	if got := g.Step(); got != engine.StepPrecombatMain {
		t.Fatalf("Step() = %v, want %v", got, engine.StepPrecombatMain)
	}
	return g
}

// mustPlayIsland has the active player play an Island from their hand.
func mustPlayIsland(t *testing.T, g *engine.Game) engine.ObjectID {
	t.Helper()

	p := g.ActivePlayer()
	id, err := g.PlayLand(p, "Island")
	if err != nil {
		t.Fatalf("PlayLand(%d, Island) returned unexpected error: %v", p, err)
	}
	return id
}

// mustTapForMana has the player tap the permanent for mana.
func mustTapForMana(t *testing.T, g *engine.Game, p int, id engine.ObjectID) {
	t.Helper()

	if err := g.TapForMana(p, id); err != nil {
		t.Fatalf("TapForMana(%d, %d) returned unexpected error: %v", p, id, err)
	}
}

// allColors lists every type of mana (106.1b).
func allColors() []engine.Color {
	return []engine.Color{engine.ColorWhite, engine.ColorBlue, engine.ColorBlack, engine.ColorRed, engine.ColorGreen, engine.ColorColorless}
}

// countOf counts the mana of color c in pool.
func countOf(pool []engine.Color, c engine.Color) int {
	n := 0
	for _, m := range pool {
		if m == c {
			n++
		}
	}
	return n
}

// mustCastWithFloatingMana puts the card in the player's hand and the mana in their pool, then has them cast it.
func mustCastWithFloatingMana(t *testing.T, g *engine.Game, p int, name string, mana ...engine.Color) {
	t.Helper()

	engine.PutInHand(g, p, name)
	for _, c := range mana {
		engine.AddMana(g, p, c)
	}
	if err := g.CastSpell(p, name); err != nil {
		t.Fatalf("CastSpell(%d, %s) returned unexpected error: %v", p, name, err)
	}
}
