package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule104_3e_AnEffectMakesAPlayerLoseTheGameAsItResolves checks 104.3e, 104.5: the target of Door to Nothingness loses and leaves the game, and the others play on.
func TestRule104_3e_AnEffectMakesAPlayerLoseTheGameAsItResolves(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)

	mustOpenDoor(t, g, 2)

	if !g.HasLost(2) {
		t.Errorf("HasLost(2) after Door to Nothingness resolved = false, want true")
	}
	if g.IsOver() {
		t.Errorf("IsOver() with three players left = true, want false")
	}
	if p, ok := engine.PriorityPlayer(g); !ok || p != 0 {
		t.Errorf("PriorityPlayer() = %d, %t, want 0, true", p, ok)
	}
}

// TestRule104_2a_TheGameEndsAsAnEffectLeavesOnePlayerInIt checks 104.1, 104.2a: the only opponent loses to Door to Nothingness, and the game ends at once.
func TestRule104_2a_TheGameEndsAsAnEffectLeavesOnePlayerInIt(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, engine.Start{Turn: 1, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}}})

	mustOpenDoor(t, g, 1)

	if winner, ok := g.Winner(); !ok || winner != 0 || !g.IsOver() {
		t.Errorf("Winner(), IsOver() = %d, %t, %t, want 0, true, true", winner, ok, g.IsOver())
	}
	if _, ok := engine.PriorityPlayer(g); ok {
		t.Errorf("PriorityPlayer() once the game is over = _, true, want false")
	}
}

// TestRule800_4a_AnAbilityThatMakesItsOwnControllerLoseLeavesTheStackWithThem checks 104.3e, 800.4a: player 0 targets themselves with Door to Nothingness.
func TestRule800_4a_AnAbilityThatMakesItsOwnControllerLoseLeavesTheStackWithThem(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)

	mustOpenDoor(t, g, 0)

	if !g.HasLost(0) || len(g.Stack()) != 0 {
		t.Errorf("HasLost(0), Stack() = %t, %v, want true, empty", g.HasLost(0), g.Stack())
	}
	if p, ok := engine.PriorityPlayer(g); !ok || p != 1 {
		t.Errorf("PriorityPlayer() = %d, %t, want 1, true", p, ok)
	}
}

// TestRule104_2b_AnEffectMakesAPlayerWinTheGame checks 104.1, 104.2b: Celestial Convergence's last omen counter is removed and the player with the most life wins,
// though three players are still in the game.
func TestRule104_2b_AnEffectMakesAPlayerWinTheGame(t *testing.T) {
	t.Parallel()

	g := convergenceAtUpkeep(t, 1, 20, 25, 20)

	if winner, ok := g.Winner(); !ok || winner != 1 {
		t.Errorf("Winner() = %d, %t, want 1, true", winner, ok)
	}
	if g.HasLost(0) || g.HasLost(2) {
		t.Errorf("HasLost(0), HasLost(2) = %t, %t, want false, false", g.HasLost(0), g.HasLost(2))
	}
	if err := g.Concede(0); !errors.Is(err, engine.ErrGameOver) {
		t.Errorf("Concede(0) once the game is won error = %v, want %v", err, engine.ErrGameOver)
	}
}

// TestRule104_4c_AnEffectMakesTheGameADraw checks 104.4c: two players are tied for the most life as Celestial Convergence's last omen counter is removed.
func TestRule104_4c_AnEffectMakesTheGameADraw(t *testing.T) {
	t.Parallel()

	g := convergenceAtUpkeep(t, 1, 25, 25, 20)

	if _, won := g.Winner(); won || !g.IsOver() {
		t.Errorf("Winner() ok, IsOver() = %t, %t, want false, true", won, g.IsOver())
	}
	if _, ok := engine.PriorityPlayer(g); ok {
		t.Errorf("PriorityPlayer() once the game is a draw = _, true, want false")
	}
}

// TestRule104_1_NoChoiceIsAskedOnceAnEffectHasEndedTheGame checks 104.1: player 1's Control Magic holds one of player 0's two Tobias Andrion,
// and leaves with them as Door to Nothingness makes them lose. The game is over, so player 0 is never asked to apply the legend rule.
func TestRule104_1_NoChoiceIsAskedOnceAnEffectHasEndedTheGame(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Chooser: engine.Deferring{}}, engine.Start{
		Turn: 1, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
	})
	engine.PutOntoBattlefield(g, 0, "Tobias Andrion")
	second := engine.PutOntoBattlefield(g, 0, "Tobias Andrion")
	engine.Attach(g, engine.PutOntoBattlefield(g, 1, "Control Magic"), second)

	mustOpenDoor(t, g, 1)

	if c, waiting := engine.Waiting(g); waiting {
		t.Errorf("Waiting() once the game is over = %v, true, want false", c.Purpose)
	}
}

// TestRule608_2h_AnExiledConvergenceCountsTheOmenCountersItHad checks 608.2h: Celestial Convergence is exiled with one omen counter and its ability on the stack.
// Nothing can be removed from it, so it last had an omen counter and no player wins.
func TestRule608_2h_AnExiledConvergenceCountsTheOmenCountersItHad(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, engine.Start{
		Turn: 3, Step: model.StepUpkeep, Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 25, Library: engine.NewLibrary("Island")}},
		Battlefield: []engine.Permanent{{Card: "Celestial Convergence", Counters: model.CountersOf(model.CounterKindOmen, 1)}},
	})
	engine.ExilePermanent(g, 1)

	passRound(t, g)

	if g.IsOver() {
		t.Errorf("IsOver() = true, want false")
	}
}

// convergenceAtUpkeep starts a game at player 0's upkeep with Celestial Convergence on their battlefield, with the omen counters on it and the players at the life totals,
// and has its ability resolve.
func convergenceAtUpkeep(t *testing.T, omens int, life ...int) *engine.Game {
	t.Helper()

	players := make([]engine.PlayerStart, len(life))
	for p, l := range life {
		players[p] = engine.PlayerStart{Life: l, Library: engine.NewLibrary("Island", "Island")}
	}
	g := mustStartAt(t, engine.Config{}, engine.Start{
		Turn: 3, Step: model.StepUpkeep, Players: players,
		Battlefield: []engine.Permanent{{Card: "Celestial Convergence", Counters: model.CountersOf(model.CounterKindOmen, omens)}},
	})
	passRound(t, g)
	return g
}
