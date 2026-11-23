package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
)

// TestRule500_StepsProceedInOrderWhenAllPlayersPass checks 500.1, 500.2: a turn goes through its steps in a fixed order, and a step ends once every player passes in succession with an empty stack.
// 502.4, 514.3: nobody receives priority during untap and cleanup, so they are never observed; 508.8: with no attackers, the declare blockers and combat damage steps are skipped.
func TestRule500_StepsProceedInOrderWhenAllPlayersPass(t *testing.T) {
	t.Parallel()

	g := newStockedGame(t)

	want := []engine.Step{
		engine.StepUpkeep, engine.StepDraw, engine.StepPrecombatMain,
		engine.StepBeginningOfCombat, engine.StepDeclareAttackers, engine.StepEndOfCombat,
		engine.StepPostcombatMain, engine.StepEnd,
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
	if got := g.Step(); got != engine.StepUpkeep {
		t.Errorf("Step() after the first turn = %v, want %v", got, engine.StepUpkeep)
	}
	if got := g.Turn(); got != 2 {
		t.Errorf("Turn() after the first turn = %d, want 2", got)
	}
}

// TestRule117_PriorityPassesInTurnOrder checks 117.3a, 117.3d: the active player receives priority first, then it moves on in turn order.
func TestRule117_PriorityPassesInTurnOrder(t *testing.T) {
	t.Parallel()

	g := newStockedGame(t)
	for _, p := range []engine.PlayerID{0, 1, 2, 3} {
		if got, ok := g.PriorityPlayer(); !ok || got != p {
			t.Fatalf("PriorityPlayer() = %d, %t, want %d, true", got, ok, p)
		}
		g.PassPriority()
	}

	if got := g.Step(); got != engine.StepDraw {
		t.Errorf("Step() after 4 passes = %v, want %v", got, engine.StepDraw)
	}
	if got, ok := g.PriorityPlayer(); !ok || got != 0 {
		t.Errorf("PriorityPlayer() after 4 passes = %d, %t, want 0, true", got, ok)
	}
}

// TestNewGameRejectsFewerThanTwoPlayers checks that a game can't start with nobody to play against.
func TestNewGameRejectsFewerThanTwoPlayers(t *testing.T) {
	t.Parallel()

	cfg := engine.Config{Players: make([]engine.PlayerConfig, 1)}
	if _, err := engine.NewGame(cfg); !errors.Is(err, engine.ErrTooFewPlayers) {
		t.Errorf("NewGame(%+v) error = %v, want %v", cfg, err, engine.ErrTooFewPlayers)
	}
}

// TestRule109_3_CardsOutsideTheCatalogCantStartTheGame checks 109.3: the engine doesn't know the characteristics of a card outside its catalog,
// so a game can't start with one in a library.
func TestRule109_3_CardsOutsideTheCatalogCantStartTheGame(t *testing.T) {
	t.Parallel()

	cfg := engine.Config{Players: []engine.PlayerConfig{{Library: []string{"Island", "Black Lotus"}}, {}}}
	if _, err := engine.NewGame(cfg); !errors.Is(err, engine.ErrUnknownCard) {
		t.Errorf("NewGame(%+v) error = %v, want %v", cfg, err, engine.ErrUnknownCard)
	}
}
