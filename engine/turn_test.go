package engine_test

import (
	"errors"
	"slices"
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

	cfg := engine.Config{Format: engine.FormatNoCommander, Players: []engine.PlayerConfig{{Library: []string{"Island", "Black Lotus"}}, {}}}
	if _, err := engine.NewGame(cfg); !errors.Is(err, engine.ErrUnknownCard) {
		t.Errorf("NewGame(%+v) error = %v, want %v", cfg, err, engine.ErrUnknownCard)
	}
}

// TestRule514_3a_PlayersReceivePriorityInCleanupOnlyIfSomethingHappens checks 514.3a: Zulaport Cutthroat dies to state-based actions during the cleanup step,
// so its ability triggers and players receive priority in that step; once it has resolved and everyone passes, another cleanup step begins,
// in which nothing happens, so nobody receives priority and the next turn begins.
func TestRule514_3a_PlayersReceivePriorityInCleanupOnlyIfSomethingHappens(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	zulaport := engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	mustPassUntil(t, g, 1, engine.StepEnd)
	for range 3 {
		g.PassPriority()
	}
	engine.PutCounters(g, zulaport, engine.CounterKindMinusOneMinusOne, 1) // after the last check before cleanup

	g.PassPriority() // the end step ends, and the cleanup step begins

	if got := g.Step(); got != engine.StepCleanup {
		t.Fatalf("Step() = %v, want %v", got, engine.StepCleanup)
	}
	if got := g.Graveyard(0); !slices.Contains(names(g, got), "Zulaport Cutthroat") {
		t.Errorf("Graveyard(0) = %q, want Zulaport Cutthroat", names(g, got))
	}
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1: Zulaport Cutthroat's ability", got)
	}
	if got, ok := g.PriorityPlayer(); !ok || got != 0 {
		t.Errorf("PriorityPlayer() = %d, %t, want 0, true", got, ok)
	}

	passAll(g) // the ability resolves

	if got := g.Life(0); got != 41 {
		t.Errorf("Life(0) = %d, want 41", got)
	}
	if got := g.Step(); got != engine.StepCleanup {
		t.Fatalf("Step() after the ability resolved = %v, want %v", got, engine.StepCleanup)
	}

	passAll(g) // another cleanup step, then the next turn

	if got, want := g.Turn(), 2; got != want {
		t.Errorf("Turn() = %d, want %d", got, want)
	}
	if got := g.Step(); got != engine.StepUpkeep {
		t.Errorf("Step() = %v, want %v", got, engine.StepUpkeep)
	}
}
