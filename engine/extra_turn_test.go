package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule500_7_AnExtraTurnIsAddedAfterTheCurrentOneAndTheTurnOrderThenResumes checks 500.7, 102.3: in a game of three players, player 0's Time Warp targets player 2,
// who takes turn 2; turn 3 is player 1's, who is next in turn order after player 0.
func TestRule500_7_AnExtraTurnIsAddedAfterTheCurrentOneAndTheTurnOrderThenResumes(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)

	mustTimeWarp(t, g, 0, 2)

	want := []model.PlayerID{2, 1, 2, 0}
	if got := mustActivePlayers(t, g, len(want)); !slices.Equal(got, want) {
		t.Errorf("active players from turn 2 = %v, want %v", got, want)
	}
}

// TestRule500_7_TheExtraTurnCreatedLastIsTakenFirst checks 500.7: player 0's first Time Warp targets player 1 and their second player 2, so player 2 takes the next turn,
// player 1 the one after, and the turn order then resumes with player 1.
func TestRule500_7_TheExtraTurnCreatedLastIsTakenFirst(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)

	mustTimeWarp(t, g, 0, 1)
	mustTimeWarp(t, g, 0, 2)

	want := []model.PlayerID{2, 1, 1, 2}
	if got := mustActivePlayers(t, g, len(want)); !slices.Equal(got, want) {
		t.Errorf("active players from turn 2 = %v, want %v", got, want)
	}
}

// TestRule800_4k_AnExtraTurnOfAPlayerWhoLeftDoesntBegin checks 500.7, 800.4k: player 0's Time Warp targets player 1, who concedes, so turn 2 is player 2's and turn 3 player 0's.
func TestRule800_4k_AnExtraTurnOfAPlayerWhoLeftDoesntBegin(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	mustTimeWarp(t, g, 0, 1)

	mustConcede(t, g, 1)

	want := []model.PlayerID{2, 0, 2}
	if got := mustActivePlayers(t, g, len(want)); !slices.Equal(got, want) {
		t.Errorf("active players from turn 2 = %v, want %v", got, want)
	}
}

// TestRule800_4m_AnEffectOfAPlayerWhoLeftEndsWhereTheirExtraTurnWouldHaveBegun checks 800.4m, 500.7: player 1's Liliana, the Last Hope gives player 0's Hill Giant -2/-1 until
// player 1's next turn, and their Time Warp gives them an extra one. Player 1 concedes on turn 2, and the effect ends as that turn ends, where the extra turn would have begun:
// before the turn of player 2, whether it is the next one of the turn order or an extra turn player 1 gave them earlier.
func TestRule800_4m_AnEffectOfAPlayerWhoLeftEndsWhereTheirExtraTurnWouldHaveBegun(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		warps []model.PlayerID
	}{
		{name: "before_the_turn_order_resumes", warps: []model.PlayerID{1}},
		{name: "before_another_extra_turn", warps: []model.PlayerID{2, 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameOfThreePlayersInMainPhase(t)
			giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
			walker := putWalker(g, 1, "Liliana, the Last Hope", 3)
			mustPassUntil(t, g, 2, model.StepPrecombatMain)
			if err := g.ActivateAbility(1, walker, 0, engine.CastChoices{Targets: oneEach(model.TargetObject(giant))}); err != nil {
				t.Fatalf("ActivateAbility(1, Liliana, +1) returned unexpected error: %v", err)
			}
			resolveStack(t, g)
			for _, p := range tc.warps {
				mustTimeWarp(t, g, 1, p)
			}

			mustConcede(t, g, 1)

			wantPower(t, g, giant, 1, 2, "the Hill Giant once player 1 left")
			mustPassUntil(t, g, 3, model.StepUpkeep)
			wantPower(t, g, giant, 3, 3, "the Hill Giant on turn 3, before which player 1's extra turn would have begun")
		})
	}
}

// TestACloneKeepsItsOwnExtraTurns checks that what a clone does with the turns to come leaves the original's as they were ([engine.Game.Clone], #164): the clone takes the extra turn
// player 0's Time Warp gave player 1, who casts one targeting player 2 in it, and the original's turn 2 is still player 1's.
func TestACloneKeepsItsOwnExtraTurns(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	mustTimeWarp(t, g, 0, 1)
	clone := g.Clone()
	mustPassUntil(t, clone, 2, model.StepPrecombatMain)

	mustTimeWarp(t, clone, 1, 2)

	if got := mustActivePlayers(t, g, 1); got[0] != 1 {
		t.Errorf("active player of the original's turn 2 = %d, want 1", got[0])
	}
}

// mustTimeWarp has player p, who has priority in their main phase, cast Time Warp targeting the player, and lets it resolve.
func mustTimeWarp(t *testing.T, g *engine.Game, p, target model.PlayerID) {
	t.Helper()

	mustCastID(t, g, p, engine.PutInHand(g, p, "Time Warp")[0], engine.CastChoices{Targets: oneEach(model.TargetPlayer(target))}, U, U, U, U, U)
	resolveStack(t, g)
}

// mustActivePlayers passes priority turn after turn and returns the active players of the n turns from turn 2.
func mustActivePlayers(t *testing.T, g *engine.Game, n int) []model.PlayerID {
	t.Helper()

	active := make([]model.PlayerID, n)
	for i := range active {
		mustPassUntil(t, g, i+2, model.StepUpkeep)
		active[i] = g.ActivePlayer()
	}
	return active
}
