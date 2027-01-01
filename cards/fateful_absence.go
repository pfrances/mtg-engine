package cards

import "mtg-engine/model"

func fatefulAbsence() *model.OracleCard {
	return model.Instant(face("Fateful Absence", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creatureOrPlaneswalker()), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, id := range targets {
					ctx.Destroy(id)
					ctx.CreateTokensFor(ctx.Object(id).Controller, model.ClueToken(), 1) // "Its controller investigates", as it last existed (608.2h)
				}
			})},
		},
	}))
}
