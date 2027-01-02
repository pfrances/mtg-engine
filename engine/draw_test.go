package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule504_1_ActivePlayerDrawsInDrawStep_EvenOnFirstTurn checks 504.1: the active player draws a card at the start of the draw step.
// 103.8c: outside Two-Headed Giant, no player in a multiplayer game skips the draw of their first turn.
func TestRule504_1_ActivePlayerDrawsInDrawStep_EvenOnFirstTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 4)
	engine.PutOnTopOfLibrary(g, 0, "Forest", "Island")

	passAll(t, g) // upkeep ends, the draw step begins

	if got := g.Step(); got != model.StepDraw {
		t.Fatalf("Step() = %v, want %v", got, model.StepDraw)
	}
	if got, want := names(g, g.Hand(0)), []string{"Island"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %v, want %v", got, want)
	}
	if got := g.LibrarySize(0); got != 1 {
		t.Errorf("LibrarySize(0) = %d, want 1", got)
	}
	if got := names(g, g.Hand(1)); len(got) != 0 {
		t.Errorf("Hand(1) during player 0's draw step = %v, want empty", got)
	}
}

// TestRule704_5b_DrawingFromAnEmptyLibraryLoses checks 704.5b: a player who attempted to draw from an empty library since the last check of state-based actions loses the game.
func TestRule704_5b_DrawingFromAnEmptyLibraryLoses(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 4)

	passAll(t, g) // player 0 draws from an empty library

	if !g.HasLost(0) {
		t.Errorf("HasLost(0) after drawing from an empty library = false, want true")
	}
	if g.HasLost(1) {
		t.Errorf("HasLost(1) = true, want false: player 1 has not drawn")
	}
}

// TestRule103_8a_TwoPlayerStarterSkipsFirstDraw checks 103.8a: in a two-player game, the player who plays first skips the draw step of their first turn.
func TestRule103_8a_TwoPlayerStarterSkipsFirstDraw(t *testing.T) {
	t.Parallel()

	g := mustNewGame(t, 2)
	engine.PutOnTopOfLibrary(g, 0, "Island")

	passAll(t, g) // upkeep ends

	if got := g.Step(); got != model.StepPrecombatMain {
		t.Errorf("Step() after the starting player's first upkeep = %v, want %v", got, model.StepPrecombatMain)
	}
	if got := names(g, g.Hand(0)); len(got) != 0 {
		t.Errorf("Hand(0) = %v, want empty: the starting player skips the first draw", got)
	}
}

// TestRule121_2c_TheActivePlayerDrawsFirst checks 121.2c, 101.4: on player 1's turn, a spell has players 0 and 1 each draw a card: player 1, the active player, draws theirs first,
// so it is the older object.
func TestRule121_2c_TheActivePlayerDrawsFirst(t *testing.T) {
	t.Parallel()

	each := model.Instant(model.CopiableValues{Name: "Test Windfall", Abilities: []model.Ability{
		model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(1, 0, 1) })},
	}})
	g := newPlayerGame(t, 1, nil, each)
	mustCastWith(t, g, 1, "Test Windfall", engine.CastChoices{})
	resolveStack(t, g)

	drawn := func(p model.PlayerID) model.ObjectID { return g.Hand(p)[len(g.Hand(p))-1] }
	if active, other := drawn(1), drawn(0); active >= other {
		t.Errorf("player 1 drew object %d and player 0 object %d, want the active player 1's the older", active, other)
	}
}

// TestRule614_11_AReplacedDrawDrawsWhatTheReplacementSays checks 614.11 and 121.2: with Alhammarret's Archive, the card Wall of Omens has its controller draw
// is two cards instead.
func TestRule614_11_AReplacedDrawDrawsWhatTheReplacementSays(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Alhammarret's Archive")
	before := len(g.Hand(0))
	mustCastWithManaInPool(t, g, 0, "Wall of Omens", model.ColorWhite, model.ColorWhite)
	mustResolveStack(t, g)

	if got, want := len(g.Hand(0)), before+2; got != want {
		t.Errorf("len(Hand(0)) = %d, want %d", got, want)
	}
}
