package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule104_3a_APlayerWhoConcedesLeavesTheGameAndLosesIt checks 104.3a, 800.4a: a player without priority concedes, at once; what they own leaves with them,
// and the player with priority keeps it.
func TestRule104_3a_APlayerWhoConcedesLeavesTheGameAndLosesIt(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 2, "Grizzly Bears")

	mustConcede(t, g, 2)

	if !g.HasLost(2) {
		t.Errorf("HasLost(2) after they conceded = false, want true")
	}
	if slices.Contains(g.Permanents(2), bears) {
		t.Errorf("Permanents(2) after they conceded = %q, want none", permanentNames(g, 2))
	}
	if p, ok := engine.PriorityPlayer(g); !ok || p != 0 {
		t.Errorf("PriorityPlayer() = %d, %t, want 0, true", p, ok)
	}
	if _, won := g.Winner(); won {
		t.Errorf("Winner() with three players left = _, true, want false")
	}
}

// TestRule800_4a_PriorityPassesToTheNextPlayerWhenItsHolderConcedes checks 800.4a: the next player in turn order still in the game receives the priority of one who leaves.
func TestRule800_4a_PriorityPassesToTheNextPlayerWhenItsHolderConcedes(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustConcede(t, g, 1)

	mustConcede(t, g, 0)

	if p, ok := engine.PriorityPlayer(g); !ok || p != 2 {
		t.Errorf("PriorityPlayer() = %d, %t, want 2, true", p, ok)
	}
	if got := g.Step(); got != model.StepPrecombatMain {
		t.Errorf("Step() after the player with priority conceded = %v, want %v: the others haven't passed", got, model.StepPrecombatMain)
	}
}

// TestRule800_4a_TheStepEndsWhenThePlayerLeftToPassConcedes checks 800.4a, 117.4: every other player has passed when the one with priority concedes, so the step ends.
func TestRule800_4a_TheStepEndsWhenThePlayerLeftToPassConcedes(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	for range 3 {
		mustPass(t, g, g.WaitsOn().Player)
	}
	if p, ok := engine.PriorityPlayer(g); !ok || p != 3 {
		t.Errorf("PriorityPlayer() = %d, %t, want 3, true", p, ok)
	}

	mustConcede(t, g, 3)

	if got := g.Step(); got != model.StepBeginningOfCombat {
		t.Errorf("Step() after the last player to pass conceded = %v, want %v", got, model.StepBeginningOfCombat)
	}
	if p, ok := engine.PriorityPlayer(g); !ok || p != 0 {
		t.Errorf("PriorityPlayer() = %d, %t, want 0, true", p, ok)
	}
}

// TestRule800_4a_TheSpellResolvesWhenThePlayerLeftToPassConcedes checks 800.4a, 405.5: with a spell on the stack that every other player passed on, it resolves.
func TestRule800_4a_TheSpellResolvesWhenThePlayerLeftToPassConcedes(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustCastWithManaInPool(t, g, 0, "Grizzly Bears", model.ColorGreen, model.ColorGreen)
	for range 3 {
		mustPass(t, g, g.WaitsOn().Player)
	}

	mustConcede(t, g, 3)

	if got, want := permanentNames(g, 0), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) after the last player to pass conceded = %q, want %q", got, want)
	}
}

// TestRule800_4a_WhatComesBeforeAPriorityHappensBeforeTheSpellResolves checks 800.4a, 117.5, 603.3: the last player to pass concedes, and their Glorious Anthem leaves with them.
// Before the next player receives priority, the Grizzly Bears it kept alive dies and Zulaport Cutthroat's ability goes on the stack, above the spell.
func TestRule800_4a_WhatComesBeforeAPriorityHappensBeforeTheSpellResolves(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefieldOwnedBy(g, 3, 0, "Glorious Anthem")
	engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCounters(g, bears, model.CounterKindMinusOneMinusOne, 2)
	mustCastWithManaInPool(t, g, 0, "Grizzly Bears", model.ColorGreen, model.ColorGreen)
	for range 3 {
		mustPass(t, g, g.WaitsOn().Player)
	}

	mustConcede(t, g, 3)

	if got, want := names(g, g.Stack()), []string{"Grizzly Bears", "Zulaport Cutthroat"}; !slices.Equal(got, want) {
		t.Errorf("Stack() after the last player to pass conceded = %q, want %q", got, want)
	}
	if p, ok := engine.PriorityPlayer(g); !ok || p != 0 {
		t.Errorf("PriorityPlayer() = %d, %t, want 0, true", p, ok)
	}
}

// TestRule800_4j_TheTurnOfAPlayerWhoConcedesGoesOn checks 800.4j, 104.3a: the active player concedes, and their turn continues without an active player.
func TestRule800_4j_TheTurnOfAPlayerWhoConcedesGoesOn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)

	mustConcede(t, g, 0)

	if p, ok := engine.PriorityPlayer(g); !ok || p != 1 {
		t.Errorf("PriorityPlayer() = %d, %t, want 1, true", p, ok)
	}
	if got := g.Turn(); got != 1 {
		t.Errorf("Turn() after the active player conceded = %d, want 1", got)
	}
}

// TestRule104_2a_TheLastPlayerLeftAfterConcessionsWins checks 104.2a, 104.1: the last opponent concedes and the game ends.
func TestRule104_2a_TheLastPlayerLeftAfterConcessionsWins(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	for _, p := range []model.PlayerID{3, 0, 2} {
		mustConcede(t, g, p)
	}

	if winner, ok := g.Winner(); !ok || winner != 1 {
		t.Errorf("Winner() = %d, %t, want 1, true", winner, ok)
	}
	if _, ok := engine.PriorityPlayer(g); ok {
		t.Errorf("PriorityPlayer() once the game is over = _, true, want false")
	}
	if err := g.Concede(1); !errors.Is(err, engine.ErrGameOver) {
		t.Errorf("Concede(1) once the game is over error = %v, want %v", err, engine.ErrGameOver)
	}
}

// TestRule104_3a_OnlyAPlayerInTheGameConcedes checks 104.3a, 800.4: a player who has left can't concede, nor can one who isn't in the game at all.
func TestRule104_3a_OnlyAPlayerInTheGameConcedes(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustConcede(t, g, 2)

	if err := g.Concede(2); !errors.Is(err, engine.ErrLeftGame) {
		t.Errorf("Concede(2) twice error = %v, want %v", err, engine.ErrLeftGame)
	}
	if err := g.Concede(4); !errors.Is(err, engine.ErrUnknownPlayer) {
		t.Errorf("Concede(4) in a game of four error = %v, want %v", err, engine.ErrUnknownPlayer)
	}
}

// TestConcedeIsRefusedWhileTheGameWaitsForAChoice checks that a game stopped in the middle of an act, for a choice, refuses to have a player concede until it is made (#445).
func TestConcedeIsRefusedWhileTheGameWaitsForAChoice(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, engine.Deferring{})
	engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	engine.PutCounters(g, engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), model.CounterKindMinusOneMinusOne, 2)
	mustPass(t, g, 0) // the Cutthroats' abilities wait to be ordered

	if _, ok := engine.Waiting(g); !ok {
		t.Fatalf("Waiting() = _, false, want the order of the triggered abilities")
	}
	if err := g.Concede(1); !errors.Is(err, engine.ErrActUnderWay) {
		t.Errorf("Concede(1) while the game waits for a choice error = %v, want %v", err, engine.ErrActUnderWay)
	}
}

// TestRule800_4j_TheActivePlayerConcedesInsteadOfDeclaringAttackers checks 800.4j: the game waits on the active player to declare attackers when they concede,
// so it waits on nobody, and the next player receives priority.
func TestRule800_4j_TheActivePlayerConcedesInsteadOfDeclaringAttackers(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustPassUntil(t, g, 2, model.StepPrecombatMain) // the Bears have been controlled continuously since player 0's turn
	mustPassUntil(t, g, 5, model.StepDeclareAttackers)
	if p, ok := engine.DeclaringPlayer(g); !ok || p != 0 {
		t.Fatalf("DeclaringPlayer() = %d, %t, want 0, true", p, ok)
	}

	mustConcede(t, g, 0)

	if p, ok := engine.DeclaringPlayer(g); ok {
		t.Errorf("DeclaringPlayer() after the attacking player conceded = %d, true, want false", p)
	}
	if p, ok := engine.PriorityPlayer(g); !ok || p != 1 {
		t.Errorf("PriorityPlayer() = %d, %t, want 1, true", p, ok)
	}
}

// TestRule509_1_TheNextDefendingPlayerDeclaresBlockersWhenOneConcedes checks 802.4, 800.4a: of two defending players, the first concedes instead of declaring blockers, so the second declares.
func TestRule509_1_TheNextDefendingPlayerDeclaresBlockersWhenOneConcedes(t *testing.T) {
	t.Parallel()

	g := attackedByBears(t)

	mustConcede(t, g, 1)

	if p, ok := engine.DeclaringPlayer(g); !ok || p != 2 {
		t.Errorf("DeclaringPlayer() after player 1 conceded = %d, %t, want 2, true", p, ok)
	}
}

// TestRule509_2_TheActivePlayerReceivesPriorityWhenTheLastDefendingPlayerConcedes checks 509.2, 800.4a: every defending player concedes instead of declaring blockers.
func TestRule509_2_TheActivePlayerReceivesPriorityWhenTheLastDefendingPlayerConcedes(t *testing.T) {
	t.Parallel()

	g := attackedByBears(t)

	mustConcede(t, g, 2)
	mustConcede(t, g, 1)

	if p, ok := engine.DeclaringPlayer(g); ok {
		t.Errorf("DeclaringPlayer() after both defending players conceded = %d, true, want false", p)
	}
	if p, ok := engine.PriorityPlayer(g); !ok || p != 0 {
		t.Errorf("PriorityPlayer() = %d, %t, want 0, true", p, ok)
	}
}

// TestRule104_1_NothingHappensOnceTheLastOpponentConcedes checks 104.1, 104.2a: the last opponent concedes instead of passing on a spell, so the game ends and the spell never resolves.
func TestRule104_1_NothingHappensOnceTheLastOpponentConcedes(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, engine.Start{Turn: 1, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}}})
	mustCastWithManaInPool(t, g, 0, "Grizzly Bears", model.ColorGreen, model.ColorGreen)
	mustPass(t, g, 0)

	mustConcede(t, g, 1)

	if got := names(g, g.Stack()); len(got) != 1 || len(g.Permanents(0)) != 0 {
		t.Errorf("Stack(), Permanents(0) after the last opponent conceded = %q, %q, want the spell unresolved", got, permanentNames(g, 0))
	}
}
