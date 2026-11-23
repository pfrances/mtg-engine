package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

// 800.4j: a player who leaves the game during their turn doesn't end it; the turn continues without an active player,
// and priority that would go to them goes to the next player in turn order instead.
func TestRule800_4j_TurnContinuesWithoutTheActivePlayer(t *testing.T) {
	t.Parallel()

	g := engine.NewGame(4)
	passAll(g) // player 0 draws from an empty library and loses

	if got := g.PriorityPlayer(); got != 1 {
		t.Fatalf("PriorityPlayer() in the draw step after player 0 lost = %d, want 1", got)
	}
	for range 3 { // the three players left pass
		g.PassPriority()
	}
	if got := g.Step(); got != engine.PrecombatMain {
		t.Errorf("Step() after the three remaining players passed = %v, want %v", got, engine.PrecombatMain)
	}
	if got := g.PriorityPlayer(); got != 1 {
		t.Errorf("PriorityPlayer() at the start of %v = %d, want 1", g.Step(), got)
	}
}

// 800.4k: a turn that a player who has left the game would begin doesn't begin.
func TestRule800_4k_PlayerWhoLeftTakesNoMoreTurns(t *testing.T) {
	t.Parallel()

	g := engine.NewGame(4)
	for _, p := range []int{0, 2, 3} {
		engine.PutOnTopOfLibrary(g, p, "Island", "Island")
	}

	for g.Turn() < 5 {
		passRound(g)
	}
	if got := g.ActivePlayer(); got != 0 {
		t.Fatalf("ActivePlayer() on turn 5 = %d, want 0", got)
	}
	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) = false, want true: player 1 drew from an empty library on turn 2")
	}

	for g.Turn() < 6 {
		passRound(g)
	}
	if got := g.ActivePlayer(); got != 2 {
		t.Errorf("ActivePlayer() on turn 6 = %d, want 2: player 1 has left the game", got)
	}
}

// passRound has every player still in the game pass priority once, which ends the current step.
func passRound(g *engine.Game) {
	for p := range g.PlayerCount() {
		if !g.HasLost(p) {
			g.PassPriority()
		}
	}
}
