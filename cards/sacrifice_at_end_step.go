package cards

import (
	"slices"

	"mtg-engine/model"
)

// sacrificeAtTheNextEndStep creates the delayed trigger that has you sacrifice the tokens at the beginning of the next end step (603.7).
func sacrificeAtTheNextEndStep(ctx model.Ctx, tokens []model.ObjectID) {
	those := where(model.ObjectFilter{}, func(_ model.View, o model.Object) bool { return slices.Contains(tokens, o.ID) })
	ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), model.Do(func(ctx model.Ctx) {
		ctx.SacrificeChosen(len(tokens), those, ctx.You())
	})))
}
