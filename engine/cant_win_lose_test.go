package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule101_2_APlayerWhoCantLoseTheGameStaysAtZeroLife checks 101.2, 704.5a: a player at 0 life with Platinum Angel stays in the game, and loses once it has left.
func TestRule101_2_APlayerWhoCantLoseTheGameStaysAtZeroLife(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	angel := engine.PutOntoBattlefield(g, 1, "Platinum Angel")
	engine.SetLife(g, 1, 0)
	engine.SetLife(g, 2, 0)

	mustPass(t, g, 0)

	if !g.HasLost(2) {
		t.Errorf("HasLost(2) at 0 life without Platinum Angel = false, want true")
	}
	if g.HasLost(1) {
		t.Fatalf("HasLost(1) at 0 life with Platinum Angel = true, want false")
	}
	engine.PutCounters(g, angel, model.CounterKindMinusOneMinusOne, 4)
	mustPass(t, g, 1)
	if !g.HasLost(1) {
		t.Errorf("HasLost(1) at 0 life once Platinum Angel died = false, want true")
	}
}

// TestRule101_2_APlayerWhoCantLoseTheGameDoesntLoseToAnEffect checks 101.2, 104.3e: the target of Door to Nothingness has Platinum Angel.
func TestRule101_2_APlayerWhoCantLoseTheGameDoesntLoseToAnEffect(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 2, "Platinum Angel")

	mustOpenDoor(t, g, 2)

	if g.HasLost(2) {
		t.Errorf("HasLost(2) after Door to Nothingness targeted Platinum Angel's controller = true, want false")
	}
}

// TestRule104_3a_APlayerWhoCantLoseTheGameCanConcede checks 104.3a, 101.1: conceding overrides Platinum Angel.
func TestRule104_3a_APlayerWhoCantLoseTheGameCanConcede(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Platinum Angel")

	mustConcede(t, g, 1)

	if !g.HasLost(1) {
		t.Errorf("HasLost(1) after Platinum Angel's controller conceded = false, want true")
	}
}

// TestRule101_2_APlayerWhoCantWinTheGameDoesntWinByAnEffect checks 101.2, 104.2b: player 0 has the most life, and their opponent's Platinum Angel says they can't win.
func TestRule101_2_APlayerWhoCantWinTheGameDoesntWinByAnEffect(t *testing.T) {
	t.Parallel()

	g := angelAgainstConvergence(t, 25, 20)

	if g.IsOver() {
		t.Errorf("IsOver() after an opponent of Platinum Angel's controller would win = true, want false")
	}
}

// TestRule101_2_PlatinumAngelsControllerCanWin checks 101.2: Platinum Angel says only its controller's opponents can't win.
func TestRule101_2_PlatinumAngelsControllerCanWin(t *testing.T) {
	t.Parallel()

	g := angelAgainstConvergence(t, 20, 25)

	if winner, ok := g.Winner(); !ok || winner != 1 {
		t.Errorf("Winner() = %d, %t, want 1, true", winner, ok)
	}
}

// TestRule104_1_NoStateBasedActionFollowsAnEffectThatEndsTheGame checks 104.1, 104.2a: player 0, at 0 life, is kept in the game by a Platinum Angel player 1 owns,
// which leaves with player 1 as Door to Nothingness makes them lose. Player 0 wins at once, so never loses for their life total.
func TestRule104_1_NoStateBasedActionFollowsAnEffectThatEndsTheGame(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, engine.Start{
		Turn: 1, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 0}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Platinum Angel", Owner: 1}},
	})

	mustOpenDoor(t, g, 1)

	if winner, ok := g.Winner(); !ok || winner != 0 {
		t.Errorf("Winner() = %d, %t, want 0, true", winner, ok)
	}
	if g.HasLost(0) {
		t.Errorf("HasLost(0) of the winner = true, want false")
	}
}

// angelAgainstConvergence starts a game at player 0's upkeep with their Celestial Convergence on its last omen counter and player 1's Platinum Angel,
// and has the Convergence's ability resolve.
func angelAgainstConvergence(t *testing.T, life ...int) *engine.Game {
	t.Helper()

	players := make([]engine.PlayerStart, len(life))
	for p, l := range life {
		players[p] = engine.PlayerStart{Life: l, Library: engine.NewLibrary("Island", "Island")}
	}
	g := mustStartAt(t, engine.Config{}, engine.Start{
		Turn: 3, Step: model.StepUpkeep, Players: players,
		Battlefield: []engine.Permanent{
			{Card: "Celestial Convergence", Counters: model.CountersOf(model.CounterKindOmen, 1)},
			{Card: "Platinum Angel", Owner: 1, EnteredUnder: 1},
		},
	})
	passRound(t, g)
	return g
}
