package cards

import "mtg-engine/model"

// sacrificeAtTheNextEndStep creates the delayed trigger that has you sacrifice the tokens at the beginning of the next end step (603.7).
func sacrificeAtTheNextEndStep(ctx model.Ctx, tokens []model.ObjectID) {
	those := among(model.ObjectFilter{}, tokens)
	ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), model.Do(func(ctx model.Ctx) {
		ctx.SacrificeChosen(len(tokens), those, ctx.You())
	})))
}
