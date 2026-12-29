package cards

import "mtg-engine/model"

// drainEachOpponent is "each opponent loses 1 life and you gain 1 life".
func drainEachOpponent(ctx model.Ctx) {
	ctx.LoseLife(1, ctx.Opponents()...)
	ctx.GainLife(1, ctx.You())
}
