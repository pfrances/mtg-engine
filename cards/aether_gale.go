package cards

import "mtg-engine/model"

func aetherGale() *model.OracleCard {
	return model.Sorcery(face("Aether Gale", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.Exactly(6, model.TargetPermanent(nonland())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.ReturnToHand(targets...)
			})},
		},
	}))
}
