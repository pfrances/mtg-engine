package cards

import "mtg-engine/model"

// What several cards say of returning cards from your graveyard.

// creatureCardInYourGraveyard is "target creature card from your graveyard".
func creatureCardInYourGraveyard() model.Targets[model.ObjectID] {
	return model.TargetCardIn(model.ZoneGraveyard, youOwn(creature()))
}

// mayReturnACreatureCardFromYourGraveyard is "you may return target creature card from your graveyard to your hand".
func mayReturnACreatureCardFromYourGraveyard() model.Effect {
	return model.On(creatureCardInYourGraveyard(), func(ctx model.Ctx, cards []model.ObjectID) {
		if ctx.May(ctx.You(), model.Purpose{Action: model.ActionReturnToHand}) {
			ctx.ReturnToHand(cards...)
		}
	})
}
