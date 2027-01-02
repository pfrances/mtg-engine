package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// State-based actions are performed as the next player would receive priority (704.3, 117.5), so a player at 0 life leaves then, whoever that next player is.

// TestRule117_4_APlayerWhoLeavesDoesntStartThePassesOver checks 117.4, 800.4a: leaving isn't an action taken between passes, so those who passed aren't asked again.
func TestRule117_4_APlayerWhoLeavesDoesntStartThePassesOver(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustPass(t, g, 0) // player 0
	engine.SetLife(g, 3, 0)
	mustPass(t, g, 1) // player 1, and player 3 leaves
	mustPass(t, g, 2) // player 2, the last still to pass

	if got := g.Step(); got != model.StepBeginningOfCombat {
		t.Errorf("Step() after every player still in the game passed = %v, want %v", got, model.StepBeginningOfCombat)
	}
}

// TestRule117_4_APlayerWhoPassedAndLeftDoesntPassForAnother checks 117.4, 800.4a: the pass of a player who has left stands for nobody, so everyone still to pass does.
func TestRule117_4_APlayerWhoPassedAndLeftDoesntPassForAnother(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustPass(t, g, 0) // player 0
	engine.SetLife(g, 0, 0)
	mustPass(t, g, 1) // player 1, and player 0 leaves
	mustPass(t, g, 2) // player 2

	if p, ok := engine.PriorityPlayer(g); g.Step() != model.StepPrecombatMain || !ok || p != 3 {
		t.Fatalf("Step(), PriorityPlayer() = %v, %d, %t, want %v, 3, true: player 3 hasn't passed", g.Step(), p, ok, model.StepPrecombatMain)
	}
	mustPass(t, g, 3)
	if got := g.Step(); got != model.StepBeginningOfCombat {
		t.Errorf("Step() after player 3 passed = %v, want %v", got, model.StepBeginningOfCombat)
	}
}

// TestRule117_4_AnAbilityPutOnTheStackHasEveryonePassAgain checks 117.4, 117.5, 603.3: the passes made before a triggered ability is put on the stack don't count
// toward resolving it, unlike those made before a player leaves.
func TestRule117_4_AnAbilityPutOnTheStackHasEveryonePassAgain(t *testing.T) {
	t.Parallel()

	mourned := model.Permanent(model.CopiableValues{Name: "Mourned", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.Whenever(model.Dies(model.This()), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))}})
	cfg, decks := testConfig(t, mourned)
	g := mustNewGameFrom(t, cfg, append(decks, decks...))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	creature := engine.PutOntoBattlefield(g, 0, "Mourned")
	mustPass(t, g, 0) // player 0
	engine.PutCounters(g, creature, model.CounterKindMinusOneMinusOne, 1)
	mustPass(t, g, 1) // player 1, and the creature dies
	mustPass(t, g, 2) // player 2
	mustPass(t, g, 3) // player 3

	if got := len(g.Stack()); got != 1 {
		t.Errorf("len(Stack()) before players 0 and 1 passed again = %d, want 1: the ability waits for them", got)
	}
}

// TestRule800_4j_TheStepEndsWhenTheLastPlayerToPassLeaves checks 117.4, 800.4a, 800.4j: the one player still to pass leaves instead of receiving priority,
// so every player in the game has passed, and nobody who has is asked again.
func TestRule800_4j_TheStepEndsWhenTheLastPlayerToPassLeaves(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustPass(t, g, 0) // player 0
	mustPass(t, g, 1) // player 1
	engine.SetLife(g, 3, 0)
	mustPass(t, g, 2) // player 2, and player 3 leaves

	if got := g.Step(); got != model.StepBeginningOfCombat {
		t.Errorf("Step() after every player still in the game passed = %v, want %v", got, model.StepBeginningOfCombat)
	}
}

// TestRule104_2a_NoStepEndsOnceTheLastPlayerToPassLosesTheGame checks 104.2a, 104.1: the one player still to pass leaving ends the game, which nothing goes on in.
func TestRule104_2a_NoStepEndsOnceTheLastPlayerToPassLosesTheGame(t *testing.T) {
	t.Parallel()

	cfg, decks := testConfig(t)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.SetLife(g, 1, 0)
	mustPass(t, g, 0) // player 0, and player 1 leaves

	if winner, ok := g.Winner(); !ok || winner != 0 || g.Step() != model.StepPrecombatMain {
		t.Errorf("Winner(), Step() = %d, %t, %v, want 0, true, %v", winner, ok, g.Step(), model.StepPrecombatMain)
	}
}
