package cards

import "mtg-engine/model"

// exileUntilNextEndStep exiles the permanents and returns those cards to the battlefield under their owners' control at the beginning of the next end step (603.7, 603.7c).
func exileUntilNextEndStep(ctx model.Ctx, permanents []model.ObjectID) {
	returnAtNextEndStep(ctx, model.Became(ctx.Exile(permanents...)))
}

// returnAtNextEndStep returns the cards to the battlefield under their owners' control at the beginning of the next end step: those still the same objects then (603.7c).
func returnAtNextEndStep(ctx model.Ctx, cards []model.ObjectID) {
	ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), model.Do(func(ctx model.Ctx) {
		ctx.PutOntoBattlefield(model.Entering{Under: model.OwnersControl{}}, cards...)
	})))
}
