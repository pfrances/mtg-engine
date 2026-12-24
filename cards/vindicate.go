package cards

import "mtg-engine/model"

func vindicate() *model.OracleCard {
	return model.Sorcery(face("Vindicate", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{}), func(ctx model.Ctx, permanents []model.ObjectID) { ctx.Destroy(permanents...) })},
		},
	}))
}
