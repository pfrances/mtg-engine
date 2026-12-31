package cards

import "mtg-engine/model"

func fantasticElasticity() *model.OracleCard {
	returnToHand := func(t model.Targets[model.ObjectID]) model.Effect {
		return model.On(t, func(ctx model.Ctx, targets []model.ObjectID) { ctx.ReturnToHand(targets...) })
	}
	return model.Sorcery(face("Fantastic Elasticity", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordRebound),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.ChooseOne(
				model.NewMode("Return target nonland permanent to its owner's hand.", returnToHand(model.TargetPermanent(nonland()))),
				model.NewMode("Return target instant or sorcery card from your graveyard to your hand.",
					returnToHand(model.TargetCardIn(model.ZoneGraveyard, youOwn(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeInstant, model.CardTypeSorcery)})))),
			)},
		},
	}))
}
