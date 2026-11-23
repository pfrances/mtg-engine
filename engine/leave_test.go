package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
)

// TestRule800_4j_TurnContinuesWithoutTheActivePlayer checks 800.4j: a player who leaves the game during their turn doesn't end it; the turn continues without an active player,
// and priority that would go to them goes to the next player in turn order instead.
func TestRule800_4j_TurnContinuesWithoutTheActivePlayer(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 4)
	passAll(g) // player 0 draws from an empty library and loses

	if got, ok := g.PriorityPlayer(); !ok || got != 1 {
		t.Fatalf("PriorityPlayer() in the draw step after player 0 lost = %d, %t, want 1, true", got, ok)
	}
	for range 3 { // the three players left pass
		g.PassPriority()
	}
	if got := g.Step(); got != engine.StepPrecombatMain {
		t.Errorf("Step() after the three remaining players passed = %v, want %v", got, engine.StepPrecombatMain)
	}
	if got, ok := g.PriorityPlayer(); !ok || got != 1 {
		t.Errorf("PriorityPlayer() at the start of %v = %d, %t, want 1, true", g.Step(), got, ok)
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

// TestRule800_4a_PlayerWhoLeftCantAct checks 800.4: a player who has left the game takes no more actions, even with a permanent still on the battlefield
// (removing their objects, 800.4a, is issue #2).
func TestRule800_4a_PlayerWhoLeftCantAct(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 4)
	for _, p := range []int{1, 2, 3} {
		engine.PutOnTopOfLibrary(g, p, "Island")
	}
	island := engine.PutOntoBattlefield(g, 0, "Island")
	engine.PutInHand(g, 0, "Forest", "Opt")
	passAll(g) // player 0 draws from an empty library and loses

	if err := g.TapForMana(0, island); !errors.Is(err, engine.ErrLeftGame) {
		t.Errorf("TapForMana(0, Island) after player 0 lost error = %v, want %v", err, engine.ErrLeftGame)
	}
	passRound(g) // the draw step ends; player 0's main phase goes on without them
	if _, err := g.PlayLand(0, "Forest"); !errors.Is(err, engine.ErrLeftGame) {
		t.Errorf("PlayLand(0, Forest) after player 0 lost error = %v, want %v", err, engine.ErrLeftGame)
	}
	if err := g.CastSpell(0, "Opt"); !errors.Is(err, engine.ErrLeftGame) {
		t.Errorf("CastSpell(0, Opt) after player 0 lost error = %v, want %v", err, engine.ErrLeftGame)
	}
}

// TestRule104_1_NoActionsOnceTheGameIsOver checks 104.1: a game ends immediately when a player wins, so not even the winner acts afterward.
func TestRule104_1_NoActionsOnceTheGameIsOver(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 2)
	engine.PutOnTopOfLibrary(g, 0, "Island")
	island := engine.PutOntoBattlefield(g, 0, "Island")
	engine.PutInHand(g, 0, "Forest", "Opt")
	for g.ActivePlayer() == 0 || g.Step() != engine.StepDraw {
		passAll(g)
	}
	if winner, ok := g.Winner(); !ok || winner != 0 {
		t.Fatalf("Winner() after player 1 drew from an empty library = %d, %t, want 0, true", winner, ok)
	}

	if err := g.TapForMana(0, island); !errors.Is(err, engine.ErrGameOver) {
		t.Errorf("TapForMana(0, Island) after the game ended error = %v, want %v", err, engine.ErrGameOver)
	}
	if _, err := g.PlayLand(0, "Forest"); !errors.Is(err, engine.ErrGameOver) {
		t.Errorf("PlayLand(0, Forest) after the game ended error = %v, want %v", err, engine.ErrGameOver)
	}
	if err := g.CastSpell(0, "Opt"); !errors.Is(err, engine.ErrGameOver) {
		t.Errorf("CastSpell(0, Opt) after the game ended error = %v, want %v", err, engine.ErrGameOver)
	}
}
