package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestRule800_4j_TurnContinuesWithoutTheActivePlayer checks 800.4j: a player who leaves the game during their turn doesn't end it; the turn continues without an active player,
// and priority that would go to them goes to the next player in turn order instead.
func TestRule800_4j_TurnContinuesWithoutTheActivePlayer(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 4)
	passAll(g) // player 0 draws from an empty library and loses

	if got := g.PriorityPlayer(); got != 1 {
		t.Fatalf("PriorityPlayer() in the draw step after player 0 lost = %d, want 1", got)
	}
	for range 3 { // the three players left pass
		g.PassPriority()
	}
	if got := g.Step(); got != engine.StepPrecombatMain {
		t.Errorf("Step() after the three remaining players passed = %v, want %v", got, engine.StepPrecombatMain)
	}
	if got := g.PriorityPlayer(); got != 1 {
		t.Errorf("PriorityPlayer() at the start of %v = %d, want 1", g.Step(), got)
	}
}

// TestRule800_4k_PlayerWhoLeftTakesNoMoreTurns checks 800.4k: a turn that a player who has left the game would begin doesn't begin.
func TestRule800_4k_PlayerWhoLeftTakesNoMoreTurns(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 4)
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

// TestRule104_2a_LastPlayerInTheGameWins checks 104.2a: a player still in the game wins once all of their opponents have left it.
func TestRule104_2a_LastPlayerInTheGameWins(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 4)
	engine.PutOnTopOfLibrary(g, 0, "Island", "Island")

	for range 4 * 12 { // more than enough steps for players 1, 2 and 3 to reach their draw step
		passRound(g)
	}

	winner, ok := g.Winner()
	if !ok {
		t.Fatalf("Winner() after players 1, 2 and 3 lost = _, false, want 0, true")
	}
	if winner != 0 {
		t.Errorf("Winner() = %d, want 0", winner)
	}
}
