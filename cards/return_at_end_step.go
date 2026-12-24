package cards

import "mtg-engine/model"

// exileUntilNextEndStep exiles the permanents and returns those cards to the battlefield under their owners' control at the beginning of the next end step (603.7, 603.7c).
func exileUntilNextEndStep(ctx model.Ctx, permanents []model.ObjectID) {
	exiled := model.Became(ctx.Exile(permanents...))
	ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), model.Do(func(ctx model.Ctx) {
		ctx.PutOntoBattlefield(model.Entering{Under: model.OwnersControl{}}, exiled...)
	})))
}
