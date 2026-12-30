package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule119_3_LifeLostAddsUpWhateverIsGainedAndIsCountedAnewEachTurn checks 119.3, 119.9: the life lost and the life gained this turn are told apart,
// neither reducing the other, and a turn later both are none.
func TestRule119_3_LifeLostAddsUpWhateverIsGainedAndIsCountedAnewEachTurn(t *testing.T) {
	t.Parallel()

	var got [2]int
	g := mustNewGameToProbePlayer1(t, func(ctx model.Ctx) {
		ctx.LoseLife(3, 1)
		ctx.GainLife(5, 1)
		ctx.GainLife(2, 1)
		ctx.LoseLife(1, 1)
		got = [2]int{ctx.LifeGained(1), ctx.LifeLost(1)}
	})
	mustCastWith(t, g, 0, "Probe", engine.CastChoices{})
	resolveStack(t, g)
	first := got
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustCastWith(t, g, 1, "Probe", engine.CastChoices{})
	resolveStack(t, g)

	if want := [2]int{7, 4}; first != want || got != want {
		t.Errorf("life gained and lost by player 1, on two turns = %v then %v, want %v each", first, got, want)
	}
}
