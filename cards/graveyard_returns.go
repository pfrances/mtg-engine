package cards

import "mtg-engine/model"

// What several cards say of returning cards from your graveyard.

// creatureCardInYourGraveyard is "target creature card from your graveyard".
func creatureCardInYourGraveyard() model.Targets[model.ObjectID] {
	return model.TargetCardIn(model.ZoneGraveyard, youOwn(creature()))
}

// returnACreatureCardFromYourGraveyard is "return target creature card from your graveyard to your hand".
func returnACreatureCardFromYourGraveyard() model.Effect {
	return model.On(creatureCardInYourGraveyard(), func(ctx model.Ctx, cards []model.ObjectID) { ctx.ReturnToHand(cards...) })
}

// mayReturnACreatureCardFromYourGraveyard is "you may return target creature card from your graveyard to your hand".
func mayReturnACreatureCardFromYourGraveyard() model.Effect {
	return model.On(creatureCardInYourGraveyard(), func(ctx model.Ctx, cards []model.ObjectID) {
		if ctx.May(ctx.You(), model.Purpose{Action: model.ActionReturnToHand}) {
			ctx.ReturnToHand(cards...)
		}
	})
}

// mayPutOntoTheBattlefield is "you may return target [card] ... to the battlefield".
func mayPutOntoTheBattlefield(card model.Targets[model.ObjectID]) model.Effect {
	return model.On(card, func(ctx model.Ctx, cards []model.ObjectID) {
		if ctx.May(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}) {
			ctx.PutOntoBattlefield(model.Entering{}, cards...)
		}
	})
}
